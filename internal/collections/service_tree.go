package collections

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
)

// CreateChild creates a new ordered child collection under parentID.
func (s *Service) CreateChild(ctx context.Context, actor authz.Principal, parentID string, input CreateChildInput) (CollectionDetail, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return CollectionDetail{}, err
	}
	if !publicid.IsValid(parentID) {
		return CollectionDetail{}, ErrInvalidID
	}

	var issues []ValidationIssue
	title, tIssues := validateTitle(input.Title)
	issues = append(issues, tIssues...)
	desc, dIssues := validateDescription(input.Description)
	issues = append(issues, dIssues...)
	childSettings, sIssues := resolveChildCreateSettings(input.Settings)
	issues = append(issues, sIssues...)
	if len(issues) > 0 {
		return CollectionDetail{}, &ValidationError{Issues: issues}
	}

	var detail CollectionDetail
	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		parentRes, err := resolveCollectionAccess(ctx, q, actor, parentID)
		if err != nil {
			return err
		}
		if err := authz.CanEditCollection(actor, parentRes.access); err != nil {
			return err
		}
		if parentRes.depth+1 > MaxCollectionDepth {
			return ErrMaxDepthExceeded
		}

		childCount, err := q.CountChildCollections(ctx, parentRes.target.ID)
		if err != nil {
			return fmt.Errorf("collections: count child collections: %w", err)
		}
		if childCount >= MaxChildrenPerCollection {
			return ErrChildrenLimitReached
		}

		maxSort, err := q.GetMaxChildCollectionSortOrder(ctx, parentRes.target.ID)
		if err != nil {
			return fmt.Errorf("collections: get max child sort_order: %w", err)
		}

		pubID, err := publicid.New()
		if err != nil {
			return fmt.Errorf("collections: generate child public id: %w", err)
		}
		nowUnix := s.nowFn().UTC().Unix()

		created, err := q.CreateChildCollection(ctx, sqlcgen.CreateChildCollectionParams{
			PublicID:                 pubID,
			OwnerUserID:              parentRes.target.OwnerUserID,
			ParentCollectionID:       parentRes.target.ID,
			SortOrder:                maxSort + 1,
			Title:                    title,
			Description:              desc.MarshalCanonical(),
			DefaultIncludeComponents: childSettings.defaultIncludeComponents,
			DefaultSkipEarlierItems:  childSettings.defaultSkipEarlierItems,
			CreatedAt:                nowUnix,
			UpdatedAt:                nowUnix,
		})
		if err != nil {
			return fmt.Errorf("collections: insert child collection: %w", err)
		}

		if err := touchAncestorsUpdatedAt(ctx, q, parentRes.chain, nowUnix); err != nil {
			return err
		}

		childRes, err := resolveCollectionAccess(ctx, q, actor, created.PublicID)
		if err != nil {
			return err
		}
		detail, err = s.hydrateDetail(ctx, q, actor, childRes)
		return err
	})
	if err != nil {
		return CollectionDetail{}, err
	}

	s.logger.InfoContext(ctx, "child collection created",
		slog.String("parent_id", parentID),
		slog.String("collection_id", detail.ID),
		slog.Int("depth", detail.Depth),
	)
	return detail, nil
}

// AttachChild moves or clones an existing collection subtree as a child of parentID.
func (s *Service) AttachChild(ctx context.Context, actor authz.Principal, parentID string, input AttachChildInput) (CollectionDetail, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return CollectionDetail{}, err
	}
	if !publicid.IsValid(parentID) {
		return CollectionDetail{}, ErrInvalidID
	}

	var issues []ValidationIssue
	sourcePubID := strings.TrimSpace(input.SourceCollectionID)
	if !publicid.IsValid(sourcePubID) {
		issues = append(issues, ValidationIssue{Field: "sourceCollectionId", Code: "collection.invalid_id"})
	}
	if !input.Mode.Valid() {
		issues = append(issues, ValidationIssue{Field: "mode", Code: "collection.attach.invalid_mode"})
	}
	if len(issues) > 0 {
		return CollectionDetail{}, &ValidationError{Issues: issues}
	}

	var detail CollectionDetail
	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		targetRes, err := resolveCollectionAccess(ctx, q, actor, parentID)
		if err != nil {
			return err
		}
		if err := authz.CanEditCollection(actor, targetRes.access); err != nil {
			return err
		}

		sourceRes, err := resolveCollectionAccess(ctx, q, actor, sourcePubID)
		if err != nil {
			return err
		}
		if err := authz.CanViewCollection(actor, sourceRes.access); err != nil {
			return err
		}

		sourceSubtree, err := q.ListCollectionSubtree(ctx, sourceRes.target.ID)
		if err != nil {
			return fmt.Errorf("collections: list source subtree: %w", err)
		}
		var maxSubtreeDepth int
		for _, node := range sourceSubtree {
			if int(node.Depth) > maxSubtreeDepth {
				maxSubtreeDepth = int(node.Depth)
			}
		}

		if input.Mode == AttachModeMove {
			if err := authz.CanEditCollection(actor, sourceRes.access); err != nil {
				return err
			}
			if !sourceRes.target.ParentCollectionID.Valid {
				// Moving a root collection turns it into a child (dropping its own root visibility/sharing).
				if err := authz.CanDeleteCollection(actor, sourceRes.access); err != nil {
					return err
				}
			}
			if sourceRes.target.OwnerUserID != targetRes.target.OwnerUserID {
				return ErrMoveRequiresSameOwner
			}
			for _, node := range sourceSubtree {
				if node.ID == targetRes.target.ID {
					return ErrCycleDetected
				}
			}
		} else if err := authz.CanCloneCollection(actor, sourceRes.access); err != nil {
			return err
		}

		if targetRes.depth+1+maxSubtreeDepth > MaxCollectionDepth {
			return ErrMaxDepthExceeded
		}

		alreadyDirectChild := input.Mode == AttachModeMove &&
			sourceRes.target.ParentCollectionID.Valid &&
			sourceRes.target.ParentCollectionID.Int64 == targetRes.target.ID

		if !alreadyDirectChild {
			childCount, err := q.CountChildCollections(ctx, targetRes.target.ID)
			if err != nil {
				return fmt.Errorf("collections: count target children: %w", err)
			}
			if childCount >= MaxChildrenPerCollection {
				return ErrChildrenLimitReached
			}
		}

		nowUnix := s.nowFn().UTC().Unix()

		if input.Mode == AttachModeClone {
			maxSort, err := q.GetMaxChildCollectionSortOrder(ctx, targetRes.target.ID)
			if err != nil {
				return fmt.Errorf("collections: get max target child sort_order: %w", err)
			}
			var addedBy sql.NullInt64
			if actor.UserID.Valid() {
				addedBy = sql.NullInt64{Int64: actor.UserID.Int64(), Valid: true}
			}

			clonedChildPubID, err := cloneSubtree(ctx, q, sourceRes.target.ID, &targetRes.target.ID,
				targetRes.target.OwnerUserID, maxSort+1, nil, nil, nil, sourceRes.effective.EnabledLocales, addedBy, true, nowUnix)
			if err != nil {
				return err
			}
			if err := touchAncestorsUpdatedAt(ctx, q, targetRes.chain, nowUnix); err != nil {
				return err
			}
			attachedRes, err := resolveCollectionAccess(ctx, q, actor, clonedChildPubID)
			if err != nil {
				return err
			}
			detail, err = s.hydrateDetail(ctx, q, actor, attachedRes)
			return err
		}

		// AttachModeMove
		if alreadyDirectChild {
			detail, err = s.hydrateDetail(ctx, q, actor, sourceRes)
			return err
		}

		maxSort, err := q.GetMaxChildCollectionSortOrder(ctx, targetRes.target.ID)
		if err != nil {
			return fmt.Errorf("collections: get max target child sort_order: %w", err)
		}
		if _, err := q.UpdateCollectionParent(ctx, sqlcgen.UpdateCollectionParentParams{
			ParentCollectionID:       sql.NullInt64{Int64: targetRes.target.ID, Valid: true},
			SortOrder:                sql.NullInt64{Int64: maxSort + 1, Valid: true},
			Visibility:               sql.NullString{},
			PublishedAt:              sql.NullInt64{},
			DefaultIncludeComponents: sourceRes.target.DefaultIncludeComponents,
			DefaultSkipEarlierItems:  sourceRes.target.DefaultSkipEarlierItems,
			PrimaryLocale:            sql.NullString{},
			UpdatedAt:                nowUnix,
			ID:                       sourceRes.target.ID,
		}); err != nil {
			return fmt.Errorf("collections: reparent collection: %w", err)
		}

		if !sourceRes.target.ParentCollectionID.Valid {
			if _, err := q.DeleteCollectionLocales(ctx, sourceRes.target.ID); err != nil {
				return fmt.Errorf("collections: delete demoted root locales: %w", err)
			}
			if _, err := q.DeleteCollectionMembersByCollectionID(ctx, sourceRes.target.ID); err != nil {
				return fmt.Errorf("collections: delete demoted root members: %w", err)
			}
			if _, err := q.DeleteCollectionSubscriptionsByCollectionID(ctx, sourceRes.target.ID); err != nil {
				return fmt.Errorf("collections: delete demoted root subscriptions: %w", err)
			}
		}

		if sourceRes.target.ParentCollectionID.Valid {
			if _, err := compactSortOrdersIfNeeded(childSortOrderOps(ctx, q, sourceRes.target.ParentCollectionID.Int64, nowUnix)); err != nil {
				return err
			}
			if err := touchAncestorsUpdatedAt(ctx, q, sourceRes.chain[:len(sourceRes.chain)-1], nowUnix); err != nil {
				return err
			}
		}
		if err := touchAncestorsUpdatedAt(ctx, q, targetRes.chain, nowUnix); err != nil {
			return err
		}

		movedRes, err := resolveCollectionAccess(ctx, q, actor, sourceRes.target.PublicID)
		if err != nil {
			return err
		}
		detail, err = s.hydrateDetail(ctx, q, actor, movedRes)
		return err
	})
	if err != nil {
		return CollectionDetail{}, err
	}

	s.logger.InfoContext(ctx, "collection attached",
		slog.String("parent_id", parentID),
		slog.String("source_id", sourcePubID),
		slog.String("collection_id", detail.ID),
		slog.String("mode", string(input.Mode)),
	)
	return detail, nil
}

// ReorderChildren atomically reorders all direct children of parentID to match childIDs.
func (s *Service) ReorderChildren(ctx context.Context, actor authz.Principal, parentID string, childIDs []string) (int, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return 0, err
	}
	if !publicid.IsValid(parentID) {
		return 0, ErrInvalidID
	}

	var total int
	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		parentRes, err := resolveCollectionAccess(ctx, q, actor, parentID)
		if err != nil {
			return err
		}
		if err := authz.CanEditCollection(actor, parentRes.access); err != nil {
			return err
		}
		if len(childIDs) > MaxChildrenPerCollection {
			return ErrChildrenReorderMismatch
		}

		nowUnix := s.nowFn().UTC().Unix()
		total, err = reorderSortOrders(childSortOrderOps(ctx, q, parentRes.target.ID, nowUnix), childIDs, ErrChildrenReorderMismatch)
		if err != nil {
			return err
		}

		return touchAncestorsUpdatedAt(ctx, q, parentRes.chain, nowUnix)
	})
	if err != nil {
		return 0, err
	}

	s.logger.InfoContext(ctx, "child collections reordered",
		slog.String("parent_id", parentID),
		slog.Int("child_count", total),
	)
	return total, nil
}

// cloneSubtree recursively duplicates sourceRootID (including items and item overlays) either as a new
// private root collection (when newParentID == nil, requiring effectiveRootSettings != nil) or as a
// child subtree under *newParentID. Returns the public ID of the cloned subtree root.
func cloneSubtree(
	ctx context.Context,
	q *sqlcgen.Queries,
	sourceRootID int64,
	newParentID *int64,
	ownerUserID int64,
	childSortOrder int64,
	overrideTitle *string,
	overrideDesc *string,
	effectiveRootSettings *EffectiveCollectionSettings,
	allowedLocales []string,
	addedBy sql.NullInt64,
	includeNotes bool,
	nowUnix int64,
) (string, error) {
	nodes, err := q.ListCollectionSubtree(ctx, sourceRootID)
	if err != nil {
		return "", fmt.Errorf("collections: list subtree for clone: %w", err)
	}
	if len(nodes) == 0 {
		return "", authz.ErrNotFound
	}

	idMap := make(map[int64]int64, len(nodes))
	var rootPubID string

	for i, n := range nodes {
		pubID, err := publicid.New()
		if err != nil {
			return "", fmt.Errorf("collections: generate clone public id: %w", err)
		}

		title := n.Title
		desc := n.Description
		if i == 0 {
			if overrideTitle != nil {
				title = *overrideTitle
			}
			if overrideDesc != nil {
				desc = *overrideDesc
			}
			rootPubID = pubID
		}

		var createdID int64
		if i == 0 && newParentID == nil {
			var eff EffectiveCollectionSettings
			if effectiveRootSettings != nil {
				eff = *effectiveRootSettings
			} else {
				eff = EffectiveCollectionSettings{
					DefaultIncludeComponents: IncludeComponentsNone,
					DefaultSkipEarlierItems:  true,
					EnabledLocales:           []string{DefaultLocale},
					PrimaryLocale:            DefaultLocale,
				}
			}
			primaryLoc := eff.PrimaryLocale
			if primaryLoc == "" {
				primaryLoc = DefaultLocale
			}
			enabledLocs := eff.EnabledLocales
			if len(enabledLocs) == 0 {
				enabledLocs = []string{primaryLoc}
			}
			created, err := q.CreateCollection(ctx, sqlcgen.CreateCollectionParams{
				PublicID:                 pubID,
				OwnerUserID:              ownerUserID,
				Title:                    title,
				Description:              desc,
				Visibility:               sql.NullString{String: string(authz.VisibilityPrivate), Valid: true},
				PublishedAt:              sql.NullInt64{},
				DefaultIncludeComponents: sql.NullString{String: string(eff.DefaultIncludeComponents), Valid: true},
				DefaultSkipEarlierItems:  sql.NullInt64{Int64: boolToInt64(eff.DefaultSkipEarlierItems), Valid: true},
				PrimaryLocale:            sql.NullString{String: primaryLoc, Valid: true},
				CreatedAt:                nowUnix,
				UpdatedAt:                nowUnix,
			})
			if err != nil {
				return "", fmt.Errorf("collections: insert cloned root: %w", err)
			}
			for _, loc := range enabledLocs {
				if err := q.InsertCollectionLocale(ctx, sqlcgen.InsertCollectionLocaleParams{
					CollectionID: created.ID,
					Locale:       loc,
					CreatedAt:    nowUnix,
				}); err != nil {
					return "", fmt.Errorf("collections: insert cloned root locale: %w", err)
				}
			}
			createdID = created.ID
		} else {
			var parentID int64
			var sortOrder int64
			if i == 0 {
				parentID = *newParentID
				sortOrder = childSortOrder
			} else {
				parentID = idMap[n.ParentCollectionID.Int64]
				sortOrder = n.SortOrder.Int64
			}
			created, err := q.CreateChildCollection(ctx, sqlcgen.CreateChildCollectionParams{
				PublicID:                 pubID,
				OwnerUserID:              ownerUserID,
				ParentCollectionID:       parentID,
				SortOrder:                sortOrder,
				Title:                    title,
				Description:              desc,
				DefaultIncludeComponents: n.DefaultIncludeComponents,
				DefaultSkipEarlierItems:  n.DefaultSkipEarlierItems,
				CreatedAt:                nowUnix,
				UpdatedAt:                nowUnix,
			})
			if err != nil {
				return "", fmt.Errorf("collections: insert cloned child: %w", err)
			}
			createdID = created.ID
		}

		idMap[n.ID] = createdID
		if err := cloneCollectionItemsAndOverlays(ctx, q, n.ID, createdID, allowedLocales, addedBy, includeNotes, nowUnix); err != nil {
			return "", err
		}
	}

	return rootPubID, nil
}

func cloneCollectionItemsAndOverlays(
	ctx context.Context,
	q *sqlcgen.Queries,
	srcCollectionID, dstCollectionID int64,
	allowedLocales []string,
	addedBy sql.NullInt64,
	includeNotes bool,
	nowUnix int64,
) error {
	items, err := q.ListCollectionItemsForClone(ctx, srcCollectionID)
	if err != nil {
		return fmt.Errorf("collections: list items for clone: %w", err)
	}
	if len(items) == 0 {
		return nil
	}

	translations, err := q.ListCollectionItemOverlayTranslationsByCollectionID(ctx, srcCollectionID)
	if err != nil {
		return fmt.Errorf("collections: list item overlay translations for clone: %w", err)
	}
	syns, err := q.ListCollectionItemOverlaySynonymsByCollectionID(ctx, srcCollectionID)
	if err != nil {
		return fmt.Errorf("collections: list item overlay synonyms for clone: %w", err)
	}
	readingRules, err := q.ListCollectionItemOverlayReadingRulesByCollectionID(ctx, srcCollectionID)
	if err != nil {
		return fmt.Errorf("collections: list item overlay reading rules for clone: %w", err)
	}
	customReadings, err := q.ListCollectionItemOverlayCustomReadingsByCollectionID(ctx, srcCollectionID)
	if err != nil {
		return fmt.Errorf("collections: list item overlay custom readings for clone: %w", err)
	}
	meaningRules, err := q.ListCollectionItemOverlayMeaningRulesByCollectionID(ctx, srcCollectionID)
	if err != nil {
		return fmt.Errorf("collections: list item overlay meaning rules for clone: %w", err)
	}

	// Insert top-level items before attached children so the composite self-FK
	// (collection_id, parent_entry_id) is satisfied on every row while keeping dense sort_order.
	for _, attachPass := range []bool{false, true} {
		for i, it := range items {
			if it.ParentEntryID.Valid != attachPass {
				continue
			}
			note := ""
			if includeNotes {
				note = it.Note
			}
			if _, err := q.InsertCollectionItem(ctx, sqlcgen.InsertCollectionItemParams{
				CollectionID:         dstCollectionID,
				EntryID:              it.EntryID,
				ParentEntryID:        it.ParentEntryID,
				ParentRole:           it.ParentRole,
				SortOrder:            int64(i),
				Note:                 note,
				ReadingSelectionMode: it.ReadingSelectionMode,
				AddedByUserID:        addedBy,
				CreatedAt:            nowUnix,
				UpdatedAt:            nowUnix,
			}); err != nil {
				return fmt.Errorf("collections: insert cloned item: %w", err)
			}
		}
	}

	for _, tr := range translations {
		if len(allowedLocales) > 0 && !slices.Contains(allowedLocales, tr.Locale) {
			continue
		}
		if err := q.UpsertCollectionItemOverlayTranslation(ctx, sqlcgen.UpsertCollectionItemOverlayTranslationParams{
			CollectionID:         dstCollectionID,
			EntryID:              tr.EntryID,
			Locale:               tr.Locale,
			MeaningSelectionMode: tr.MeaningSelectionMode,
			MeaningMnemonic:      tr.MeaningMnemonic,
			ReadingMnemonic:      tr.ReadingMnemonic,
			CreatedAt:            nowUnix,
			UpdatedAt:            nowUnix,
		}); err != nil {
			return fmt.Errorf("collections: insert cloned item overlay translation: %w", err)
		}
	}
	for _, syn := range syns {
		if len(allowedLocales) > 0 && !slices.Contains(allowedLocales, syn.Locale) {
			continue
		}
		if err := q.InsertCollectionItemOverlaySynonym(ctx, sqlcgen.InsertCollectionItemOverlaySynonymParams{
			CollectionID: dstCollectionID,
			EntryID:      syn.EntryID,
			Locale:       syn.Locale,
			SynonymNorm:  syn.SynonymNorm,
			Synonym:      syn.Synonym,
			SortOrder:    syn.SortOrder,
			CreatedAt:    nowUnix,
		}); err != nil {
			return fmt.Errorf("collections: insert cloned item overlay synonym: %w", err)
		}
	}
	for _, rr := range readingRules {
		if err := q.InsertCollectionItemOverlayReadingRule(ctx, sqlcgen.InsertCollectionItemOverlayReadingRuleParams{
			CollectionID: dstCollectionID,
			EntryID:      rr.EntryID,
			ReadingType:  rr.ReadingType,
			Reading:      rr.Reading,
			Okurigana:    rr.Okurigana,
			CreatedAt:    nowUnix,
		}); err != nil {
			return fmt.Errorf("collections: insert cloned item overlay reading rule: %w", err)
		}
	}
	for _, cr := range customReadings {
		if err := q.InsertCollectionItemOverlayCustomReading(ctx, sqlcgen.InsertCollectionItemOverlayCustomReadingParams{
			CollectionID: dstCollectionID,
			EntryID:      cr.EntryID,
			ReadingType:  cr.ReadingType,
			Reading:      cr.Reading,
			Okurigana:    cr.Okurigana,
			IsPrimary:    cr.IsPrimary,
			SortOrder:    cr.SortOrder,
			CreatedAt:    nowUnix,
		}); err != nil {
			return fmt.Errorf("collections: insert cloned item overlay custom reading: %w", err)
		}
	}
	for _, mr := range meaningRules {
		if len(allowedLocales) > 0 && !slices.Contains(allowedLocales, mr.Locale) {
			continue
		}
		if err := q.InsertCollectionItemOverlayMeaningRule(ctx, sqlcgen.InsertCollectionItemOverlayMeaningRuleParams{
			CollectionID: dstCollectionID,
			EntryID:      mr.EntryID,
			Locale:       mr.Locale,
			MeaningNorm:  mr.MeaningNorm,
			CreatedAt:    nowUnix,
		}); err != nil {
			return fmt.Errorf("collections: insert cloned item overlay meaning rule: %w", err)
		}
	}

	return nil
}
