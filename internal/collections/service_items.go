package collections

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
)

// ListItems returns a filtered, cursor-paginated list of enriched items inside a collection.
func (s *Service) ListItems(ctx context.Context, actor authz.Principal, collectionID string, filter ListItemsFilter) (ListItemsResult, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return ListItemsResult{}, err
	}
	if !publicid.IsValid(collectionID) {
		return ListItemsResult{}, ErrInvalidID
	}

	normFilter, issues := validateListItemsFilter(filter)
	if len(issues) > 0 {
		return ListItemsResult{}, &ValidationError{Issues: issues}
	}

	var cursorPub sql.NullString
	var cursorSort sql.NullInt64
	if normFilter.cursor != "" {
		pub, pos, err := decodeItemsCursor(normFilter.cursor)
		if err != nil {
			return ListItemsResult{}, err
		}
		cursorPub = sql.NullString{String: pub, Valid: true}
		cursorSort = sql.NullInt64{Int64: pos, Valid: true}
	}

	rq := s.db.ReadQueries()
	res, err := resolveCollectionAccess(ctx, rq, actor, collectionID)
	if err != nil {
		return ListItemsResult{}, err
	}
	if err := authz.CanViewCollection(actor, res.access); err != nil {
		return ListItemsResult{}, err
	}

	total, err := rq.CountCollectionItemsFiltered(ctx, sqlcgen.CountCollectionItemsFilteredParams{
		CollectionID:     res.target.ID,
		RootCollectionID: res.root.ID,
		Kind:             normFilter.kind,
		Q:                normFilter.query,
	})
	if err != nil {
		return ListItemsResult{}, fmt.Errorf("collections: count items: %w", err)
	}
	if total == 0 {
		return ListItemsResult{Items: make([]CollectionItem, 0), Total: 0}, nil
	}

	effectiveLocale := entryoverlay.ResolveActiveDeckLocale(
		normFilter.locale,
		res.effective.EnabledLocales,
		res.effective.PrimaryLocale,
	)

	rows, err := rq.ListCollectionItems(ctx, sqlcgen.ListCollectionItemsParams{
		Locale:           effectiveLocale,
		PrimaryLocale:    res.effective.PrimaryLocale,
		RootCollectionID: res.root.ID,
		CollectionID:     res.target.ID,
		Kind:             normFilter.kind,
		Q:                normFilter.query,
		CursorPublicID:   cursorPub,
		CursorSortOrder:  cursorSort,
		Limit:            int64(normFilter.limit + 1),
	})
	if err != nil {
		return ListItemsResult{}, fmt.Errorf("collections: list items: %w", err)
	}

	hasMore := len(rows) > normFilter.limit
	if hasMore {
		rows = rows[:normFilter.limit]
	}

	items, err := hydrateCollectionItemRows(ctx, rq, res.target.ID, rows, effectiveLocale, res.effective.EnabledLocales)
	if err != nil {
		return ListItemsResult{}, err
	}

	var nextCursor string
	if hasMore {
		last := rows[len(rows)-1]
		nextCursor = encodeItemsCursor(last.SortOrder, last.EntryPublicID)
	}

	return ListItemsResult{
		Items:      items,
		Total:      int(total),
		NextCursor: nextCursor,
	}, nil
}

// AddItems batch-adds entries with effectiveSettings defaults, optional request/per-entry
// component expansion overrides, and pre-order earlier-tree coverage skipping.
func (s *Service) AddItems(ctx context.Context, actor authz.Principal, collectionID string, input AddItemsInput) (AddItemsResult, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return AddItemsResult{}, err
	}
	if !publicid.IsValid(collectionID) {
		return AddItemsResult{}, ErrInvalidID
	}

	var result AddItemsResult
	var suppressedEquivalentCount int
	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		suppressedEquivalentCount = 0
		res, err := resolveCollectionAccess(ctx, q, actor, collectionID)
		if err != nil {
			return err
		}
		if err := authz.CanEditCollection(actor, res.access); err != nil {
			return err
		}

		normIn, issues := validateAddItemsInput(input, res.effective)
		if len(issues) > 0 {
			return &ValidationError{Issues: issues}
		}

		submitted, missingIssues, err := resolveSubmittedEntries(ctx, q, normIn.entries)
		if err != nil {
			return err
		}
		if len(missingIssues) > 0 {
			return &ValidationError{Issues: missingIssues}
		}

		ordered, err := expandComponentClosure(ctx, q, submitted)
		if err != nil {
			return err
		}

		existingRows, err := q.ListCollectionItemEntryIDs(ctx, res.target.ID)
		if err != nil {
			return fmt.Errorf("collections: list existing item ids: %w", err)
		}
		existingSet := make(map[int64]bool, len(existingRows))
		maxSort := int64(-1)
		for _, er := range existingRows {
			existingSet[er.EntryID] = true
			if er.SortOrder > maxSort {
				maxSort = er.SortOrder
			}
		}

		coveredBy, err := loadEarlierTreeCoverage(ctx, q, res.target.ID, ordered, existingSet, normIn.skipEarlierItems)
		if err != nil {
			return err
		}

		var toInsert []expandedCandidate
		var skippedPresentIDs []int64
		type coveredItemPair struct {
			entryID int64
			col     CollectionNavRef
		}
		var skippedCovered []coveredItemPair

		for _, cand := range ordered {
			if existingSet[cand.EntryID] {
				skippedPresentIDs = append(skippedPresentIDs, cand.EntryID)
				continue
			}
			if isSuppressedByExistingKanji(cand, existingSet) {
				suppressedEquivalentCount++
				continue
			}
			if colRef, covered := coveredBy[cand.EntryID]; covered {
				skippedCovered = append(skippedCovered, coveredItemPair{entryID: cand.EntryID, col: colRef})
				continue
			}
			toInsert = append(toInsert, cand)
		}

		totalAfter := len(existingRows) + len(toInsert)
		if totalAfter > MaxCollectionItems {
			return ErrItemsLimitReached
		}

		nowUnix := s.nowFn().UTC().Unix()
		var addedBy sql.NullInt64
		if actor.UserID.Valid() {
			addedBy = sql.NullInt64{Int64: actor.UserID.Int64(), Valid: true}
		}

		type insertedRecord struct {
			entryID          int64
			position         int
			addedAsComponent bool
		}
		inserted := make([]insertedRecord, 0, len(toInsert))
		nextSort := maxSort + 1
		for _, item := range toInsert {
			row, err := q.InsertCollectionItem(ctx, sqlcgen.InsertCollectionItemParams{
				CollectionID:         res.target.ID,
				EntryID:              item.EntryID,
				SortOrder:            nextSort,
				Note:                 item.Note,
				ReadingSelectionMode: string(entryoverlay.SelectionAllExceptHidden),
				AddedByUserID:        addedBy,
				CreatedAt:            nowUnix,
				UpdatedAt:            nowUnix,
			})
			if err != nil {
				return fmt.Errorf("collections: insert collection item: %w", err)
			}
			inserted = append(inserted, insertedRecord{
				entryID:          item.EntryID,
				position:         int(row.SortOrder),
				addedAsComponent: item.AddedAsComponent,
			})
			nextSort++
		}

		if len(inserted) > 0 {
			if err := touchAncestorsUpdatedAt(ctx, q, res.chain, nowUnix); err != nil {
				return err
			}
		}

		summaryIDs := make([]int64, 0, len(inserted)+len(skippedPresentIDs)+len(skippedCovered))
		for _, ins := range inserted {
			summaryIDs = append(summaryIDs, ins.entryID)
		}
		summaryIDs = append(summaryIDs, skippedPresentIDs...)
		for _, cov := range skippedCovered {
			summaryIDs = append(summaryIDs, cov.entryID)
		}
		summariesByID, err := loadLexiconSummariesByID(ctx, q, summaryIDs, normIn.locale)
		if err != nil {
			return err
		}

		addedDTOs := make([]AddedCollectionItem, 0, len(inserted))
		for _, ins := range inserted {
			sm := summariesByID[ins.entryID]
			displayForm := ""
			if sm.Vocab != nil {
				displayForm = sm.Vocab.DisplayForm
			}
			addedDTOs = append(addedDTOs, AddedCollectionItem{
				EntryID:          sm.ID,
				Kind:             sm.Kind,
				Character:        sm.Character,
				Slug:             sm.Slug,
				DisplayForm:      displayForm,
				DisplayName:      sm.DisplayName,
				Position:         ins.position,
				AddedAsComponent: ins.addedAsComponent,
			})
		}

		presentDTOs := make([]SkippedCollectionItem, 0, len(skippedPresentIDs))
		for _, id := range skippedPresentIDs {
			sm := summariesByID[id]
			displayForm := ""
			if sm.Vocab != nil {
				displayForm = sm.Vocab.DisplayForm
			}
			presentDTOs = append(presentDTOs, SkippedCollectionItem{
				EntryID:     sm.ID,
				Kind:        sm.Kind,
				Character:   sm.Character,
				Slug:        sm.Slug,
				DisplayForm: displayForm,
				DisplayName: sm.DisplayName,
			})
		}

		coveredDTOs := make([]CoveredCollectionItem, 0, len(skippedCovered))
		for _, cov := range skippedCovered {
			sm := summariesByID[cov.entryID]
			displayForm := ""
			if sm.Vocab != nil {
				displayForm = sm.Vocab.DisplayForm
			}
			coveredDTOs = append(coveredDTOs, CoveredCollectionItem{
				EntryID:             sm.ID,
				Kind:                sm.Kind,
				Character:           sm.Character,
				Slug:                sm.Slug,
				DisplayForm:         displayForm,
				DisplayName:         sm.DisplayName,
				CoveredByCollection: cov.col,
			})
		}

		result = AddItemsResult{
			Added:                        addedDTOs,
			SkippedAlreadyPresent:        presentDTOs,
			SkippedCoveredByEarlierItems: coveredDTOs,
			TotalItems:                   totalAfter,
		}
		return nil
	})
	if err != nil {
		return AddItemsResult{}, err
	}

	s.logger.InfoContext(ctx, "collection items added",
		slog.String("collection_id", collectionID),
		slog.Int("added_count", len(result.Added)),
		slog.Int("skipped_present_count", len(result.SkippedAlreadyPresent)),
		slog.Int("skipped_earlier_items_count", len(result.SkippedCoveredByEarlierItems)),
		slog.Int("suppressed_equivalent_radicals_count", suppressedEquivalentCount),
	)
	return result, nil
}

// CheckItemPresence batch-checks which entryIDs are present in collectionID and which are covered
// by earlier collections in pre-order traversal of the collection's tree.
func (s *Service) CheckItemPresence(ctx context.Context, actor authz.Principal, collectionID string, entryIDs []string) (ItemPresenceResult, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return ItemPresenceResult{}, err
	}
	if !publicid.IsValid(collectionID) {
		return ItemPresenceResult{}, ErrInvalidID
	}
	if len(entryIDs) == 0 {
		return ItemPresenceResult{}, &ValidationError{
			Issues: []ValidationIssue{{Field: "entryIds", Code: "collection.presence.empty"}},
		}
	}

	var issues []ValidationIssue
	seen := make(map[string]struct{}, len(entryIDs))
	deduped := make([]string, 0, len(entryIDs))
	for i, raw := range entryIDs {
		id := strings.TrimSpace(raw)
		if !publicid.IsValid(id) {
			issues = append(issues, ValidationIssue{
				Field: fmt.Sprintf("entryIds[%d]", i),
				Code:  "collection.item.invalid_entry_id",
			})
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		deduped = append(deduped, id)
	}
	if len(deduped) > MaxPresenceEntryIDs {
		issues = append(issues, ValidationIssue{
			Field:  "entryIds",
			Code:   "collection.presence.too_many",
			Params: map[string]any{"max": MaxPresenceEntryIDs},
		})
	}
	if len(issues) > 0 {
		return ItemPresenceResult{}, &ValidationError{Issues: issues}
	}

	rq := s.db.ReadQueries()
	res, err := resolveCollectionAccess(ctx, rq, actor, collectionID)
	if err != nil {
		return ItemPresenceResult{}, err
	}
	if err := authz.CanViewCollection(actor, res.access); err != nil {
		return ItemPresenceResult{}, err
	}

	entries, err := rq.ListLexiconEntriesByPublicIDs(ctx, deduped)
	if err != nil {
		return ItemPresenceResult{}, fmt.Errorf("collections: lookup presence entries: %w", err)
	}
	if len(entries) == 0 {
		return ItemPresenceResult{
			PresentIDs:       make([]string, 0),
			CoveredByEarlier: make(map[string]CollectionNavRef),
		}, nil
	}

	pubByInternal := make(map[int64]string, len(entries))
	internalIDs := make([]int64, 0, len(entries))
	for _, e := range entries {
		pubByInternal[e.ID] = e.PublicID
		internalIDs = append(internalIDs, e.ID)
	}

	presentInternal, err := rq.ListCollectionEntryPresence(ctx, sqlcgen.ListCollectionEntryPresenceParams{
		CollectionID: res.target.ID,
		EntryIds:     internalIDs,
	})
	if err != nil {
		return ItemPresenceResult{}, fmt.Errorf("collections: list entry presence: %w", err)
	}
	presentSet := make(map[int64]bool, len(presentInternal))
	presentIDs := make([]string, 0, len(presentInternal))
	for _, id := range presentInternal {
		presentSet[id] = true
		if pub, ok := pubByInternal[id]; ok {
			presentIDs = append(presentIDs, pub)
		}
	}

	candidates := make([]expandedCandidate, 0, len(internalIDs))
	for _, id := range internalIDs {
		candidates = append(candidates, expandedCandidate{EntryID: id})
	}
	covByInternal, err := loadEarlierTreeCoverage(ctx, rq, res.target.ID, candidates, presentSet, true)
	if err != nil {
		return ItemPresenceResult{}, err
	}
	coveredMap := make(map[string]CollectionNavRef, len(covByInternal))
	for id, ref := range covByInternal {
		if pub, ok := pubByInternal[id]; ok {
			coveredMap[pub] = ref
		}
	}

	return ItemPresenceResult{
		PresentIDs:       presentIDs,
		CoveredByEarlier: coveredMap,
	}, nil
}

// MoveItem atomically moves an item and all of its deck-item overlay rows to targetCollectionID.
// Returns 404 concealment if targetCollectionID is unviewable or uneditable, and 409 if already present.
func (s *Service) MoveItem(ctx context.Context, actor authz.Principal, collectionID, entryID, targetCollectionID, locale string) (CollectionItem, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return CollectionItem{}, err
	}
	if !publicid.IsValid(collectionID) || !publicid.IsValid(entryID) {
		return CollectionItem{}, ErrInvalidID
	}
	targetPubID := strings.TrimSpace(targetCollectionID)
	if !publicid.IsValid(targetPubID) {
		return CollectionItem{}, &ValidationError{
			Issues: []ValidationIssue{{Field: "targetCollectionId", Code: "collection.invalid_id"}},
		}
	}
	loc, err := normalizeLocale(locale)
	if err != nil {
		return CollectionItem{}, err
	}

	var moved CollectionItem
	err = s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		sourceRes, err := resolveCollectionAccess(ctx, q, actor, collectionID)
		if err != nil {
			return err
		}
		if err := authz.CanEditCollection(actor, sourceRes.access); err != nil {
			return err
		}

		targetRes, err := resolveCollectionAccess(ctx, q, actor, targetPubID)
		if err != nil {
			return err
		}
		// 404 concealment if target is unviewable OR uneditable.
		if err := authz.CanEditCollection(actor, targetRes.access); err != nil {
			return authz.ErrNotFound
		}

		entryRow, err := q.GetLexiconEntryByPublicID(ctx, entryID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrItemNotFound
			}
			return fmt.Errorf("collections: get entry by public id: %w", err)
		}
		srcItem, err := q.GetCollectionItem(ctx, sqlcgen.GetCollectionItemParams{
			CollectionID: sourceRes.target.ID,
			EntryID:      entryRow.ID,
		})
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrItemNotFound
			}
			return fmt.Errorf("collections: get source collection item: %w", err)
		}

		if sourceRes.target.ID == targetRes.target.ID {
			return ErrItemAlreadyPresent
		}

		if _, err := q.GetCollectionItem(ctx, sqlcgen.GetCollectionItemParams{
			CollectionID: targetRes.target.ID,
			EntryID:      entryRow.ID,
		}); err == nil {
			return ErrItemAlreadyPresent
		} else if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("collections: check target item existence: %w", err)
		}

		targetCount, err := q.CountCollectionItems(ctx, targetRes.target.ID)
		if err != nil {
			return fmt.Errorf("collections: count target collection items: %w", err)
		}
		if targetCount >= MaxCollectionItems {
			return ErrItemsLimitReached
		}

		targetMaxSort, err := q.GetMaxCollectionItemSortOrder(ctx, targetRes.target.ID)
		if err != nil {
			return fmt.Errorf("collections: get target max item sort_order: %w", err)
		}

		translations, err := q.ListCollectionItemOverlayTranslations(ctx, sqlcgen.ListCollectionItemOverlayTranslationsParams{
			CollectionID: sourceRes.target.ID, EntryID: entryRow.ID,
		})
		if err != nil {
			return fmt.Errorf("collections: list item overlay translations: %w", err)
		}
		syns, err := q.ListCollectionItemOverlaySynonyms(ctx, sqlcgen.ListCollectionItemOverlaySynonymsParams{
			CollectionID: sourceRes.target.ID, EntryID: entryRow.ID,
		})
		if err != nil {
			return fmt.Errorf("collections: list item overlay synonyms: %w", err)
		}
		readingRules, err := q.ListCollectionItemOverlayReadingRules(ctx, sqlcgen.ListCollectionItemOverlayReadingRulesParams{
			CollectionID: sourceRes.target.ID, EntryID: entryRow.ID,
		})
		if err != nil {
			return fmt.Errorf("collections: list item overlay reading rules: %w", err)
		}
		customReadings, err := q.ListCollectionItemOverlayCustomReadings(ctx, sqlcgen.ListCollectionItemOverlayCustomReadingsParams{
			CollectionID: sourceRes.target.ID, EntryID: entryRow.ID,
		})
		if err != nil {
			return fmt.Errorf("collections: list item overlay custom readings: %w", err)
		}
		meaningRules, err := q.ListCollectionItemOverlayMeaningRules(ctx, sqlcgen.ListCollectionItemOverlayMeaningRulesParams{
			CollectionID: sourceRes.target.ID, EntryID: entryRow.ID,
		})
		if err != nil {
			return fmt.Errorf("collections: list item overlay meaning rules: %w", err)
		}

		nowUnix := s.nowFn().UTC().Unix()
		if _, err := q.InsertCollectionItem(ctx, sqlcgen.InsertCollectionItemParams{
			CollectionID:         targetRes.target.ID,
			EntryID:              entryRow.ID,
			SortOrder:            targetMaxSort + 1,
			Note:                 srcItem.Note,
			ReadingSelectionMode: srcItem.ReadingSelectionMode,
			AddedByUserID:        srcItem.AddedByUserID,
			CreatedAt:            srcItem.CreatedAt,
			UpdatedAt:            nowUnix,
		}); err != nil {
			return fmt.Errorf("collections: insert moved item: %w", err)
		}

		crossOwnerMove := sourceRes.target.OwnerUserID != targetRes.target.OwnerUserID
		for _, tr := range translations {
			if crossOwnerMove && !slices.Contains(sourceRes.effective.EnabledLocales, tr.Locale) {
				continue
			}
			if err := q.UpsertCollectionItemOverlayTranslation(ctx, sqlcgen.UpsertCollectionItemOverlayTranslationParams{
				CollectionID:         targetRes.target.ID,
				EntryID:              entryRow.ID,
				Locale:               tr.Locale,
				MeaningSelectionMode: tr.MeaningSelectionMode,
				MeaningMnemonic:      tr.MeaningMnemonic,
				ReadingMnemonic:      tr.ReadingMnemonic,
				CreatedAt:            tr.CreatedAt,
				UpdatedAt:            nowUnix,
			}); err != nil {
				return fmt.Errorf("collections: move overlay translation: %w", err)
			}
		}
		for _, syn := range syns {
			if crossOwnerMove && !slices.Contains(sourceRes.effective.EnabledLocales, syn.Locale) {
				continue
			}
			if err := q.InsertCollectionItemOverlaySynonym(ctx, sqlcgen.InsertCollectionItemOverlaySynonymParams{
				CollectionID: targetRes.target.ID,
				EntryID:      entryRow.ID,
				Locale:       syn.Locale,
				SynonymNorm:  syn.SynonymNorm,
				Synonym:      syn.Synonym,
				SortOrder:    syn.SortOrder,
				CreatedAt:    syn.CreatedAt,
			}); err != nil {
				return fmt.Errorf("collections: move overlay synonym: %w", err)
			}
		}
		for _, rr := range readingRules {
			if err := q.InsertCollectionItemOverlayReadingRule(ctx, sqlcgen.InsertCollectionItemOverlayReadingRuleParams{
				CollectionID: targetRes.target.ID,
				EntryID:      entryRow.ID,
				ReadingType:  rr.ReadingType,
				Reading:      rr.Reading,
				Okurigana:    rr.Okurigana,
				CreatedAt:    rr.CreatedAt,
			}); err != nil {
				return fmt.Errorf("collections: move overlay reading rule: %w", err)
			}
		}
		for _, cr := range customReadings {
			if err := q.InsertCollectionItemOverlayCustomReading(ctx, sqlcgen.InsertCollectionItemOverlayCustomReadingParams{
				CollectionID: targetRes.target.ID,
				EntryID:      entryRow.ID,
				ReadingType:  cr.ReadingType,
				Reading:      cr.Reading,
				Okurigana:    cr.Okurigana,
				IsPrimary:    cr.IsPrimary,
				SortOrder:    cr.SortOrder,
				CreatedAt:    cr.CreatedAt,
			}); err != nil {
				return fmt.Errorf("collections: move overlay custom reading: %w", err)
			}
		}
		for _, mr := range meaningRules {
			if crossOwnerMove && !slices.Contains(sourceRes.effective.EnabledLocales, mr.Locale) {
				continue
			}
			if err := q.InsertCollectionItemOverlayMeaningRule(ctx, sqlcgen.InsertCollectionItemOverlayMeaningRuleParams{
				CollectionID: targetRes.target.ID,
				EntryID:      entryRow.ID,
				Locale:       mr.Locale,
				MeaningNorm:  mr.MeaningNorm,
				CreatedAt:    mr.CreatedAt,
			}); err != nil {
				return fmt.Errorf("collections: move overlay meaning rule: %w", err)
			}
		}

		affected, err := q.DeleteCollectionItem(ctx, sqlcgen.DeleteCollectionItemParams{
			CollectionID: sourceRes.target.ID,
			EntryID:      entryRow.ID,
		})
		if err != nil {
			return fmt.Errorf("collections: delete moved source item: %w", err)
		}
		if affected == 0 {
			return ErrItemNotFound
		}

		if _, err := compactSortOrdersIfNeeded(itemSortOrderOps(ctx, q, sourceRes.target.ID, nowUnix)); err != nil {
			return err
		}
		if err := touchAncestorsUpdatedAt(ctx, q, sourceRes.chain, nowUnix); err != nil {
			return err
		}
		if err := touchAncestorsUpdatedAt(ctx, q, targetRes.chain, nowUnix); err != nil {
			return err
		}

		effectiveLoc := entryoverlay.ResolveActiveDeckLocale(loc, targetRes.effective.EnabledLocales, targetRes.effective.PrimaryLocale)
		moved, err = loadCollectionItemByEntry(ctx, q, targetRes.target.ID, entryRow, effectiveLoc, targetRes.effective.EnabledLocales)
		return err
	})
	if err != nil {
		return CollectionItem{}, err
	}

	s.logger.InfoContext(ctx, "collection item moved",
		slog.String("source_collection_id", collectionID),
		slog.String("target_collection_id", targetPubID),
		slog.String("entry_id", entryID),
	)
	return moved, nil
}

// PatchItem updates a collection item's note and/or position inside its collection.
func (s *Service) PatchItem(ctx context.Context, actor authz.Principal, collectionID, entryID string, input PatchItemInput) (CollectionItem, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return CollectionItem{}, err
	}
	if !publicid.IsValid(collectionID) || !publicid.IsValid(entryID) {
		return CollectionItem{}, ErrInvalidID
	}
	loc, err := normalizeLocale(input.Locale)
	if err != nil {
		return CollectionItem{}, err
	}

	var out CollectionItem
	err = s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		res, err := resolveCollectionAccess(ctx, q, actor, collectionID)
		if err != nil {
			return err
		}
		if err := authz.CanEditCollection(actor, res.access); err != nil {
			return err
		}

		entryRow, err := q.GetLexiconEntryByPublicID(ctx, entryID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrItemNotFound
			}
			return fmt.Errorf("collections: get entry by public id: %w", err)
		}
		itemRow, err := q.GetCollectionItem(ctx, sqlcgen.GetCollectionItemParams{
			CollectionID: res.target.ID, EntryID: entryRow.ID,
		})
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrItemNotFound
			}
			return fmt.Errorf("collections: get collection item: %w", err)
		}

		var issues []ValidationIssue
		nextNote := itemRow.Note
		if input.HasNote {
			if input.NoteNull {
				issues = append(issues, ValidationIssue{Field: "note", Code: "collection.item.note_invalid"})
			} else {
				cleanNote, nIssues := validateItemNote("note", input.Note)
				issues = append(issues, nIssues...)
				nextNote = cleanNote
			}
		}
		if input.HasPosition && input.PositionNull {
			issues = append(issues, ValidationIssue{Field: "position", Code: "collection.item.position_invalid"})
		}
		if len(issues) > 0 {
			return &ValidationError{Issues: issues}
		}

		nowUnix := s.nowFn().UTC().Unix()

		if input.HasPosition {
			if err := moveSortOrderPosition(
				itemSortOrderOps(ctx, q, res.target.ID, nowUnix),
				entryRow.ID,
				input.Position,
				ErrItemNotFound,
				"collection.item.position_invalid",
			); err != nil {
				return err
			}
		}

		if input.HasNote {
			if _, err := q.UpdateCollectionItemNote(ctx, sqlcgen.UpdateCollectionItemNoteParams{
				Note: nextNote, UpdatedAt: nowUnix, CollectionID: res.target.ID, EntryID: entryRow.ID,
			}); err != nil {
				return fmt.Errorf("collections: update item note: %w", err)
			}
		}

		if input.HasNote || input.HasPosition {
			if err := touchAncestorsUpdatedAt(ctx, q, res.chain, nowUnix); err != nil {
				return err
			}
		}

		effectiveLoc := entryoverlay.ResolveActiveDeckLocale(loc, res.effective.EnabledLocales, res.effective.PrimaryLocale)
		out, err = loadCollectionItemByEntry(ctx, q, res.target.ID, entryRow, effectiveLoc, res.effective.EnabledLocales)
		return err
	})
	if err != nil {
		return CollectionItem{}, err
	}

	if input.HasNote || input.HasPosition {
		s.logger.InfoContext(ctx, "collection item updated",
			slog.String("collection_id", collectionID),
			slog.String("entry_id", entryID),
		)
	}
	return out, nil
}

// PutItemOverlay validates and replaces a deck-item's DeckOverlay atomically inside WriteTx.
// Only translations for the deck's currently enabled locales are replaced; any dormant
// translations from previously disabled locales are preserved untouched.
func (s *Service) PutItemOverlay(
	ctx context.Context,
	actor authz.Principal,
	collectionID string,
	entryID string,
	input entryoverlay.DeckOverlay,
) (entryoverlay.DeckOverlay, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return entryoverlay.DeckOverlay{}, err
	}
	if !publicid.IsValid(collectionID) || !publicid.IsValid(entryID) {
		return entryoverlay.DeckOverlay{}, ErrInvalidID
	}

	var validated entryoverlay.DeckOverlay
	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		res, err := resolveCollectionAccess(ctx, q, actor, collectionID)
		if err != nil {
			return err
		}
		if err := authz.CanEditCollection(actor, res.access); err != nil {
			return err
		}

		entryRow, err := q.GetLexiconEntryByPublicID(ctx, entryID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrItemNotFound
			}
			return fmt.Errorf("collections: get entry by public id: %w", err)
		}
		if _, err := q.GetCollectionItem(ctx, sqlcgen.GetCollectionItemParams{
			CollectionID: res.target.ID, EntryID: entryRow.ID,
		}); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrItemNotFound
			}
			return fmt.Errorf("collections: get collection item: %w", err)
		}

		canonical, err := loadCanonicalEntryForOverlay(ctx, q, entryRow)
		if err != nil {
			return err
		}

		var valErr error
		validated, valErr = entryoverlay.NormalizeAndValidateDeck(input, canonical, res.effective.EnabledLocales)
		if valErr != nil {
			if ve, ok := errors.AsType[*entryoverlay.ValidationError](valErr); ok {
				issues := make([]ValidationIssue, 0, len(ve.Issues))
				for _, iss := range ve.Issues {
					issues = append(issues, ValidationIssue(iss))
				}
				return &ValidationError{Issues: issues}
			}
			return valErr
		}

		nowUnix := s.nowFn().UTC().Unix()
		if _, err := q.UpdateCollectionItemOverlay(ctx, sqlcgen.UpdateCollectionItemOverlayParams{
			Note:                 validated.Note,
			ReadingSelectionMode: string(validated.ReadingSelectionMode),
			UpdatedAt:            nowUnix,
			CollectionID:         res.target.ID,
			EntryID:              entryRow.ID,
		}); err != nil {
			return fmt.Errorf("collections: update collection item overlay: %w", err)
		}

		if _, err := q.DeleteCollectionItemOverlayReadingRules(ctx, sqlcgen.DeleteCollectionItemOverlayReadingRulesParams{
			CollectionID: res.target.ID, EntryID: entryRow.ID,
		}); err != nil {
			return fmt.Errorf("collections: delete item overlay reading rules: %w", err)
		}
		for _, rr := range validated.ReadingRules {
			if err := q.InsertCollectionItemOverlayReadingRule(ctx, sqlcgen.InsertCollectionItemOverlayReadingRuleParams{
				CollectionID: res.target.ID,
				EntryID:      entryRow.ID,
				ReadingType:  string(rr.ReadingType),
				Reading:      rr.Reading,
				Okurigana:    rr.Okurigana,
				CreatedAt:    nowUnix,
			}); err != nil {
				return fmt.Errorf("collections: insert item overlay reading rule: %w", err)
			}
		}

		if _, err := q.DeleteCollectionItemOverlayCustomReadings(ctx, sqlcgen.DeleteCollectionItemOverlayCustomReadingsParams{
			CollectionID: res.target.ID, EntryID: entryRow.ID,
		}); err != nil {
			return fmt.Errorf("collections: delete item overlay custom readings: %w", err)
		}
		for _, cr := range validated.CustomReadings {
			if err := q.InsertCollectionItemOverlayCustomReading(ctx, sqlcgen.InsertCollectionItemOverlayCustomReadingParams{
				CollectionID: res.target.ID,
				EntryID:      entryRow.ID,
				ReadingType:  string(cr.ReadingType),
				Reading:      cr.Reading,
				Okurigana:    cr.Okurigana,
				IsPrimary:    boolToInt64(cr.IsPrimary),
				SortOrder:    int64(cr.SortOrder),
				CreatedAt:    nowUnix,
			}); err != nil {
				return fmt.Errorf("collections: insert item overlay custom reading: %w", err)
			}
		}

		// Replace per-locale translations, synonyms, and meaning rules only for enabled locales
		// so dormant data from previously disabled locales is preserved.
		for _, loc := range res.effective.EnabledLocales {
			if _, err := q.DeleteCollectionItemOverlaySynonymsByLocale(ctx, sqlcgen.DeleteCollectionItemOverlaySynonymsByLocaleParams{
				CollectionID: res.target.ID, EntryID: entryRow.ID, Locale: loc,
			}); err != nil {
				return fmt.Errorf("collections: delete item overlay synonyms (%s): %w", loc, err)
			}
			if _, err := q.DeleteCollectionItemOverlayMeaningRulesByLocale(ctx, sqlcgen.DeleteCollectionItemOverlayMeaningRulesByLocaleParams{
				CollectionID: res.target.ID, EntryID: entryRow.ID, Locale: loc,
			}); err != nil {
				return fmt.Errorf("collections: delete item overlay meaning rules (%s): %w", loc, err)
			}

			tr, hasTr := validated.Translations[loc]
			if !hasTr || tr.IsEmpty() {
				if _, err := q.DeleteCollectionItemOverlayTranslationByLocale(ctx, sqlcgen.DeleteCollectionItemOverlayTranslationByLocaleParams{
					CollectionID: res.target.ID, EntryID: entryRow.ID, Locale: loc,
				}); err != nil {
					return fmt.Errorf("collections: delete item overlay translation (%s): %w", loc, err)
				}
				continue
			}

			mode := tr.MeaningSelectionMode
			if mode == "" {
				mode = entryoverlay.SelectionAllExceptHidden
			}
			if mode != entryoverlay.SelectionAllExceptHidden || tr.MeaningMnemonic != "" || tr.ReadingMnemonic != "" {
				if err := q.UpsertCollectionItemOverlayTranslation(ctx, sqlcgen.UpsertCollectionItemOverlayTranslationParams{
					CollectionID:         res.target.ID,
					EntryID:              entryRow.ID,
					Locale:               loc,
					MeaningSelectionMode: string(mode),
					MeaningMnemonic:      tr.MeaningMnemonic,
					ReadingMnemonic:      tr.ReadingMnemonic,
					CreatedAt:            nowUnix,
					UpdatedAt:            nowUnix,
				}); err != nil {
					return fmt.Errorf("collections: upsert item overlay translation (%s): %w", loc, err)
				}
			} else {
				if _, err := q.DeleteCollectionItemOverlayTranslationByLocale(ctx, sqlcgen.DeleteCollectionItemOverlayTranslationByLocaleParams{
					CollectionID: res.target.ID, EntryID: entryRow.ID, Locale: loc,
				}); err != nil {
					return fmt.Errorf("collections: delete default item overlay translation (%s): %w", loc, err)
				}
			}

			for i, syn := range tr.Synonyms {
				if err := q.InsertCollectionItemOverlaySynonym(ctx, sqlcgen.InsertCollectionItemOverlaySynonymParams{
					CollectionID: res.target.ID,
					EntryID:      entryRow.ID,
					Locale:       loc,
					SynonymNorm:  entryoverlay.NormalizeKey(syn),
					Synonym:      syn,
					SortOrder:    int64(i),
					CreatedAt:    nowUnix,
				}); err != nil {
					return fmt.Errorf("collections: insert item overlay synonym (%s): %w", loc, err)
				}
			}
			for _, normKey := range tr.MeaningRules {
				if err := q.InsertCollectionItemOverlayMeaningRule(ctx, sqlcgen.InsertCollectionItemOverlayMeaningRuleParams{
					CollectionID: res.target.ID,
					EntryID:      entryRow.ID,
					Locale:       loc,
					MeaningNorm:  normKey,
					CreatedAt:    nowUnix,
				}); err != nil {
					return fmt.Errorf("collections: insert item overlay meaning rule (%s): %w", loc, err)
				}
			}
		}

		return touchAncestorsUpdatedAt(ctx, q, res.chain, nowUnix)
	})
	if err != nil {
		return entryoverlay.DeckOverlay{}, err
	}

	s.logger.InfoContext(ctx, "collection item overlay updated",
		slog.String("collection_id", collectionID),
		slog.String("entry_id", entryID),
		slog.Int("reading_rule_count", len(validated.ReadingRules)),
		slog.Int("custom_reading_count", len(validated.CustomReadings)),
		slog.Int("translation_count", len(validated.Translations)),
	)
	return validated, nil
}

// GetItemEffective returns the Base -> Deck resolved view for a collection item in the deck's
// resolved locale (requestedLocale if enabled on the deck, otherwise primaryLocale).
func (s *Service) GetItemEffective(ctx context.Context, actor authz.Principal, collectionID, entryID, locale string) (EffectiveCollectionItem, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return EffectiveCollectionItem{}, err
	}
	if !publicid.IsValid(collectionID) || !publicid.IsValid(entryID) {
		return EffectiveCollectionItem{}, ErrInvalidID
	}
	loc, err := normalizeLocale(locale)
	if err != nil {
		return EffectiveCollectionItem{}, err
	}

	rq := s.db.ReadQueries()
	res, err := resolveCollectionAccess(ctx, rq, actor, collectionID)
	if err != nil {
		return EffectiveCollectionItem{}, err
	}
	if err := authz.CanViewCollection(actor, res.access); err != nil {
		return EffectiveCollectionItem{}, err
	}

	entryRow, err := rq.GetLexiconEntryByPublicID(ctx, entryID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return EffectiveCollectionItem{}, ErrItemNotFound
		}
		return EffectiveCollectionItem{}, fmt.Errorf("collections: get entry by public id: %w", err)
	}
	itemRow, err := rq.GetCollectionItem(ctx, sqlcgen.GetCollectionItemParams{
		CollectionID: res.target.ID, EntryID: entryRow.ID,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return EffectiveCollectionItem{}, ErrItemNotFound
		}
		return EffectiveCollectionItem{}, fmt.Errorf("collections: get collection item: %w", err)
	}

	deckOverlay, err := loadDeckOverlay(ctx, rq, res.target.ID, itemRow, res.effective.EnabledLocales)
	if err != nil {
		return EffectiveCollectionItem{}, err
	}

	canonical, err := loadCanonicalEntryForOverlay(ctx, rq, entryRow)
	if err != nil {
		return EffectiveCollectionItem{}, err
	}

	var deckOverlayPtr *entryoverlay.DeckOverlay
	if !deckOverlay.IsEmpty(res.effective.EnabledLocales...) {
		deckOverlayPtr = &deckOverlay
	}
	resolved := entryoverlay.ResolveDeck(
		canonical,
		deckOverlayPtr,
		loc,
		res.effective.PrimaryLocale,
		res.effective.EnabledLocales,
	)

	summaries, err := loadLexiconSummariesByID(ctx, rq, []int64{entryRow.ID}, resolved.ActiveLocale)
	if err != nil {
		return EffectiveCollectionItem{}, err
	}

	var vocabSenses []VocabSenseSummary
	if EntryKind(entryRow.Kind) == EntryKindVocab {
		vocabSenses, err = loadVocabSenseSummaries(ctx, rq, entryRow.ID, resolved.ResolvedMeaningLocale, res.effective.PrimaryLocale)
		if err != nil {
			return EffectiveCollectionItem{}, err
		}
	}

	return EffectiveCollectionItem{
		Entry:          summaries[entryRow.ID],
		EnabledLocales: res.effective.EnabledLocales,
		PrimaryLocale:  res.effective.PrimaryLocale,
		Resolved:       resolved,
		DeckOverlay:    deckOverlay,
		VocabSenses:    vocabSenses,
	}, nil
}

// RemoveItem removes an entry from a collection and compacts remaining sort orders.
func (s *Service) RemoveItem(ctx context.Context, actor authz.Principal, collectionID, entryID string) error {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return err
	}
	if !publicid.IsValid(collectionID) || !publicid.IsValid(entryID) {
		return ErrInvalidID
	}

	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		res, err := resolveCollectionAccess(ctx, q, actor, collectionID)
		if err != nil {
			return err
		}
		if err := authz.CanEditCollection(actor, res.access); err != nil {
			return err
		}

		entryRow, err := q.GetLexiconEntryByPublicID(ctx, entryID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrItemNotFound
			}
			return fmt.Errorf("collections: get entry by public id: %w", err)
		}

		affected, err := q.DeleteCollectionItem(ctx, sqlcgen.DeleteCollectionItemParams{
			CollectionID: res.target.ID, EntryID: entryRow.ID,
		})
		if err != nil {
			return fmt.Errorf("collections: delete collection item: %w", err)
		}
		if affected == 0 {
			return ErrItemNotFound
		}

		nowUnix := s.nowFn().UTC().Unix()
		if _, err := compactSortOrdersIfNeeded(itemSortOrderOps(ctx, q, res.target.ID, nowUnix)); err != nil {
			return err
		}
		return touchAncestorsUpdatedAt(ctx, q, res.chain, nowUnix)
	})
	if err != nil {
		return err
	}

	s.logger.InfoContext(ctx, "collection item removed",
		slog.String("collection_id", collectionID),
		slog.String("entry_id", entryID),
	)
	return nil
}

// ReorderItems atomically reorders all items in a collection to match entryIDs.
func (s *Service) ReorderItems(ctx context.Context, actor authz.Principal, collectionID string, entryIDs []string) (int, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return 0, err
	}
	if !publicid.IsValid(collectionID) {
		return 0, ErrInvalidID
	}

	var total int
	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		res, err := resolveCollectionAccess(ctx, q, actor, collectionID)
		if err != nil {
			return err
		}
		if err := authz.CanEditCollection(actor, res.access); err != nil {
			return err
		}
		if len(entryIDs) > MaxCollectionItems {
			return ErrReorderMismatch
		}

		nowUnix := s.nowFn().UTC().Unix()
		total, err = reorderSortOrders(itemSortOrderOps(ctx, q, res.target.ID, nowUnix), entryIDs, ErrReorderMismatch)
		if err != nil {
			return err
		}

		return touchAncestorsUpdatedAt(ctx, q, res.chain, nowUnix)
	})
	if err != nil {
		return 0, err
	}

	s.logger.InfoContext(ctx, "collection items reordered",
		slog.String("collection_id", collectionID),
		slog.Int("item_count", total),
	)
	return total, nil
}

// --- Item & Overlay Helpers ---

func resolveSubmittedEntries(
	ctx context.Context,
	q *sqlcgen.Queries,
	entries []normalizedAddItemEntry,
) ([]resolvedTarget, []ValidationIssue, error) {
	pubIDs := make([]string, 0, len(entries))
	seen := make(map[string]struct{}, len(entries))
	for _, e := range entries {
		if _, dup := seen[e.entryID]; dup {
			continue
		}
		seen[e.entryID] = struct{}{}
		pubIDs = append(pubIDs, e.entryID)
	}

	foundRows, err := q.ListLexiconEntriesByPublicIDs(ctx, pubIDs)
	if err != nil {
		return nil, nil, fmt.Errorf("collections: resolve lexicon entries: %w", err)
	}
	byPubID := make(map[string]sqlcgen.LexiconEntry, len(foundRows))
	for _, row := range foundRows {
		byPubID[row.PublicID] = row
	}

	var issues []ValidationIssue
	for _, e := range entries {
		if _, ok := byPubID[e.entryID]; !ok {
			issues = append(issues, ValidationIssue{
				Field: fmt.Sprintf("entries[%d].entryId", e.origIndex),
				Code:  "collection.item.entry_not_found",
			})
		}
	}
	if len(issues) > 0 {
		return nil, issues, nil
	}

	deduped := make([]resolvedTarget, 0, len(pubIDs))
	added := make(map[int64]int, len(pubIDs))
	for _, e := range entries {
		row := byPubID[e.entryID]
		if idx, exists := added[row.ID]; exists {
			if deduped[idx].Note == "" && e.note != "" {
				deduped[idx].Note = e.note
			}
			if componentRank(e.includeComponents) > componentRank(deduped[idx].IncludeComponents) {
				deduped[idx].IncludeComponents = e.includeComponents
			}
			continue
		}
		added[row.ID] = len(deduped)
		deduped = append(deduped, resolvedTarget{
			EntryID:           row.ID,
			Kind:              EntryKind(row.Kind),
			Note:              e.note,
			IncludeComponents: e.includeComponents,
		})
	}
	return deduped, nil, nil
}

func componentRank(m IncludeComponentsMode) int {
	switch m {
	case IncludeComponentsRecursive:
		return 2
	case IncludeComponentsDirect:
		return 1
	default:
		return 0
	}
}

func isSuppressedByExistingKanji(cand expandedCandidate, existingSet map[int64]bool) bool {
	return cand.AddedAsComponent && cand.EquivalentKanjiID != 0 && existingSet[cand.EquivalentKanjiID]
}

func loadEarlierTreeCoverage(
	ctx context.Context,
	q *sqlcgen.Queries,
	targetID int64,
	ordered []expandedCandidate,
	existingSet map[int64]bool,
	skipEarlierItems bool,
) (map[int64]CollectionNavRef, error) {
	coveredBy := make(map[int64]CollectionNavRef)
	if !skipEarlierItems {
		return coveredBy, nil
	}

	earlierCols, err := q.ListEarlierTreeCollections(ctx, targetID)
	if err != nil {
		return nil, fmt.Errorf("collections: list earlier tree collections: %w", err)
	}
	if len(earlierCols) == 0 {
		return coveredBy, nil
	}

	seenCandID := make(map[int64]struct{}, len(ordered))
	candidateIDs := make([]int64, 0, len(ordered))
	for _, c := range ordered {
		if existingSet[c.EntryID] || isSuppressedByExistingKanji(c, existingSet) {
			continue
		}
		if _, ok := seenCandID[c.EntryID]; !ok {
			seenCandID[c.EntryID] = struct{}{}
			candidateIDs = append(candidateIDs, c.EntryID)
		}
		if c.AddedAsComponent && c.EquivalentKanjiID != 0 {
			if _, ok := seenCandID[c.EquivalentKanjiID]; !ok {
				seenCandID[c.EquivalentKanjiID] = struct{}{}
				candidateIDs = append(candidateIDs, c.EquivalentKanjiID)
			}
		}
	}
	if len(candidateIDs) == 0 {
		return coveredBy, nil
	}

	earlierIDs := make([]int64, 0, len(earlierCols))
	orderByColID := make(map[int64]int, len(earlierCols))
	refByColID := make(map[int64]CollectionNavRef, len(earlierCols))
	for idx, ec := range earlierCols {
		earlierIDs = append(earlierIDs, ec.ID)
		orderByColID[ec.ID] = idx
		refByColID[ec.ID] = CollectionNavRef{
			ID:       ec.PublicID,
			Title:    ec.Title,
			Depth:    int(ec.Depth),
			Position: nullIntPtr(ec.SortOrder),
		}
	}

	covRows, err := q.ListCoveredEntriesInEarlierCollections(ctx, sqlcgen.ListCoveredEntriesInEarlierCollectionsParams{
		EarlierCollectionIds: earlierIDs,
		EntryIds:             candidateIDs,
	})
	if err != nil {
		return nil, fmt.Errorf("collections: list covered entries in earlier collections: %w", err)
	}

	earliestOrderByEntryID := make(map[int64]int, len(covRows))
	earliestColByEntryID := make(map[int64]CollectionNavRef, len(covRows))
	for _, cr := range covRows {
		ord := orderByColID[cr.CollectionID]
		prevOrd, exists := earliestOrderByEntryID[cr.EntryID]
		if !exists || ord < prevOrd {
			earliestOrderByEntryID[cr.EntryID] = ord
			earliestColByEntryID[cr.EntryID] = refByColID[cr.CollectionID]
		}
	}

	for _, c := range ordered {
		if existingSet[c.EntryID] || isSuppressedByExistingKanji(c, existingSet) {
			continue
		}
		bestOrd, ok := earliestOrderByEntryID[c.EntryID]
		var bestRef CollectionNavRef
		if ok {
			bestRef = earliestColByEntryID[c.EntryID]
		}
		if c.AddedAsComponent && c.EquivalentKanjiID != 0 {
			if eqOrd, eqOk := earliestOrderByEntryID[c.EquivalentKanjiID]; eqOk && (!ok || eqOrd < bestOrd) {
				bestRef = earliestColByEntryID[c.EquivalentKanjiID]
				ok = true
			}
		}
		if ok {
			coveredBy[c.EntryID] = bestRef
		}
	}
	return coveredBy, nil
}

func hydrateCollectionItemRows(
	ctx context.Context,
	q *sqlcgen.Queries,
	collectionID int64,
	rows []sqlcgen.ListCollectionItemsRow,
	locale string,
	enabledLocales []string,
) ([]CollectionItem, error) {
	if len(rows) == 0 {
		return make([]CollectionItem, 0), nil
	}

	allIDs := make([]int64, 0, len(rows))
	kanjiIDs := make([]int64, 0, len(rows))
	vocabIDs := make([]int64, 0, len(rows))
	for _, r := range rows {
		allIDs = append(allIDs, r.EntryID)
		switch EntryKind(r.EntryKind) {
		case EntryKindKanji:
			kanjiIDs = append(kanjiIDs, r.EntryID)
		case EntryKindVocab:
			vocabIDs = append(vocabIDs, r.EntryID)
		}
	}

	meaningsByID, readingsByID, err := loadKanjiMeaningsAndReadingsByID(ctx, q, kanjiIDs, locale)
	if err != nil {
		return nil, err
	}
	vocabMetaByID, vocabReadingsByID, err := loadVocabOverlayDataByID(ctx, q, vocabIDs, locale)
	if err != nil {
		return nil, err
	}

	rrByID := make(map[int64][]entryoverlay.ReadingKey, len(rows))
	crByID := make(map[int64][]entryoverlay.CustomReading, len(rows))
	enabledSet := make(map[string]bool, len(enabledLocales))
	for _, loc := range enabledLocales {
		enabledSet[loc] = true
	}
	hasEnabledTrOverlay := make(map[int64]bool, len(rows))
	hasEnabledMnemonic := make(map[int64]bool, len(rows))
	for chunk := range slices.Chunk(allIDs, sqlChunkSize) {
		rrRows, err := q.ListCollectionItemOverlayReadingRulesByEntryIDs(ctx, sqlcgen.ListCollectionItemOverlayReadingRulesByEntryIDsParams{
			CollectionID: collectionID,
			EntryIds:     chunk,
		})
		if err != nil {
			return nil, fmt.Errorf("collections: batch list item overlay reading rules: %w", err)
		}
		for _, rr := range rrRows {
			rrByID[rr.EntryID] = append(rrByID[rr.EntryID], entryoverlay.ReadingKey{
				ReadingType: entryoverlay.ReadingType(rr.ReadingType),
				Reading:     rr.Reading,
				Okurigana:   rr.Okurigana,
			})
		}

		crRows, err := q.ListCollectionItemOverlayCustomReadingsByEntryIDs(ctx, sqlcgen.ListCollectionItemOverlayCustomReadingsByEntryIDsParams{
			CollectionID: collectionID,
			EntryIds:     chunk,
		})
		if err != nil {
			return nil, fmt.Errorf("collections: batch list item overlay custom readings: %w", err)
		}
		for _, cr := range crRows {
			crByID[cr.EntryID] = append(crByID[cr.EntryID], entryoverlay.CustomReading{
				ReadingType: entryoverlay.ReadingType(cr.ReadingType),
				Reading:     cr.Reading,
				Okurigana:   cr.Okurigana,
				IsPrimary:   cr.IsPrimary != 0,
				SortOrder:   int(cr.SortOrder),
			})
		}

		trRows, err := q.ListCollectionItemOverlayTranslationsByEntryIDs(ctx, sqlcgen.ListCollectionItemOverlayTranslationsByEntryIDsParams{
			CollectionID: collectionID,
			EntryIds:     chunk,
		})
		if err != nil {
			return nil, fmt.Errorf("collections: batch list item overlay translations: %w", err)
		}
		for _, tr := range trRows {
			if len(enabledSet) > 0 && !enabledSet[tr.Locale] {
				continue
			}
			if tr.MeaningMnemonic != "" || tr.ReadingMnemonic != "" {
				hasEnabledMnemonic[tr.EntryID] = true
				hasEnabledTrOverlay[tr.EntryID] = true
			}
			if tr.MeaningSelectionMode != string(entryoverlay.SelectionAllExceptHidden) {
				hasEnabledTrOverlay[tr.EntryID] = true
			}
		}
	}

	items := make([]CollectionItem, 0, len(rows))
	for _, r := range rows {
		kind := EntryKind(r.EntryKind)
		var entry LexiconEntrySummary
		var activeReadingCount, totalReadingCount int
		activeReadings := make([]entryoverlay.EffectiveReading, 0)
		customReadings := crByID[r.EntryID]
		if customReadings == nil {
			customReadings = make([]entryoverlay.CustomReading, 0)
		}

		switch kind {
		case EntryKindRadical:
			fallback := r.RadicalSlug.String
			if fallback == "" {
				fallback = r.RadicalCharacter.String
			}
			if fallback == "" {
				fallback = r.RadicalJapaneseName.String
			}
			displayName := r.RadicalName
			if displayName == "" {
				displayName = fallback
			}
			var strokeCount *int
			if r.RadicalStrokeCount.Valid {
				sc := int(r.RadicalStrokeCount.Int64)
				strokeCount = &sc
			}
			positions := make([]string, 0)
			if r.RadicalPositions != "" {
				positions = strings.Split(r.RadicalPositions, ",")
			}
			entry = LexiconEntrySummary{
				ID:           r.EntryPublicID,
				Kind:         EntryKindRadical,
				Character:    nullStringPtr(r.RadicalCharacter),
				Slug:         nullStringPtr(r.RadicalSlug),
				DisplayName:  displayName,
				StrokeCount:  strokeCount,
				Meanings:     make([]KanjiMeaning, 0),
				Readings:     make([]KanjiReading, 0),
				JapaneseName: nullStringPtr(r.RadicalJapaneseName),
				KangxiNumber: nullIntPtr(r.RadicalKangxiNumber),
				Positions:    positions,
			}

		case EntryKindVocab:
			meta := vocabMetaByID[r.EntryID]
			displayForm := r.VocabDisplayForm.String
			readings := vocabReadingsByID[r.EntryID]
			if readings == nil {
				readings = make([]KanjiReading, 0)
			}
			glosses := meta.primaryGlosses
			if glosses == nil {
				glosses = make([]string, 0)
			}
			pos := meta.pos
			if pos == nil {
				pos = make([]string, 0)
			}
			displayName := displayForm
			if r.VocabPrimaryGloss != "" {
				displayName = r.VocabPrimaryGloss
			}
			entry = LexiconEntrySummary{
				ID:          r.EntryPublicID,
				Kind:        EntryKindVocab,
				DisplayName: displayName,
				JLPTLevel:   nullIntPtr(r.VocabJlptLevel),
				Meanings:    make([]KanjiMeaning, 0),
				Readings:    readings,
				Positions:   make([]string, 0),
				Vocab: &VocabSummary{
					DisplayForm:    displayForm,
					PrimaryReading: r.VocabPrimaryReading.String,
					IsCommon:       r.VocabIsCommon.Int64 != 0,
					UsuallyKana:    r.VocabUsuallyKana.Int64 != 0,
					FrequencyRank:  nullIntPtr(r.VocabFrequencyRank),
					JLPTLevel:      nullIntPtr(r.VocabJlptLevel),
					PrimaryGlosses: glosses,
					POS:            pos,
				},
			}
			deckOverlay := entryoverlay.DeckOverlay{
				ReadingSelectionMode: entryoverlay.SelectionMode(r.ReadingSelectionMode),
				ReadingRules:         rrByID[r.EntryID],
				CustomReadings:       customReadings,
			}
			activeReadings, activeReadingCount, totalReadingCount = resolveDeckReadingSummary(entryoverlay.EntryKindVocab, readings, &deckOverlay)

		default:
			displayName := r.KanjiPrimaryMeaning
			if displayName == "" {
				displayName = r.KanjiCharacter.String
			}
			var strokeCount *int
			if r.KanjiStrokeCount.Valid {
				sc := int(r.KanjiStrokeCount.Int64)
				strokeCount = &sc
			}
			meanings := meaningsByID[r.EntryID]
			if meanings == nil {
				meanings = make([]KanjiMeaning, 0)
			}
			readings := readingsByID[r.EntryID]
			if readings == nil {
				readings = make([]KanjiReading, 0)
			}
			entry = LexiconEntrySummary{
				ID:          r.EntryPublicID,
				Kind:        EntryKindKanji,
				Character:   nullStringPtr(r.KanjiCharacter),
				DisplayName: displayName,
				StrokeCount: strokeCount,
				JLPTLevel:   nullIntPtr(r.KanjiJlptLevel),
				JoyoGrade:   nullIntPtr(r.KanjiJoyoGrade),
				Meanings:    meanings,
				Readings:    readings,
				Positions:   make([]string, 0),
			}

			deckOverlay := entryoverlay.DeckOverlay{
				ReadingSelectionMode: entryoverlay.SelectionMode(r.ReadingSelectionMode),
				ReadingRules:         rrByID[r.EntryID],
				CustomReadings:       customReadings,
			}
			activeReadings, activeReadingCount, totalReadingCount = resolveDeckReadingSummary(entryoverlay.EntryKindKanji, readings, &deckOverlay)
		}

		hasNote := r.HasNote != 0
		hasMnemonic := hasEnabledMnemonic[r.EntryID]
		hasOverlay := r.ReadingSelectionMode != string(entryoverlay.SelectionAllExceptHidden) ||
			r.ReadingRuleCount > 0 ||
			r.CustomReadingCount > 0 ||
			r.MeaningRuleCount > 0 ||
			r.SynonymCount > 0 ||
			hasEnabledTrOverlay[r.EntryID] ||
			hasNote ||
			hasMnemonic

		items = append(items, CollectionItem{
			Entry:    entry,
			Note:     r.Note,
			Position: int(r.SortOrder),
			OverlaySummary: ItemOverlaySummary{
				HasOverlay:         hasOverlay,
				ActiveReadingCount: activeReadingCount,
				TotalReadingCount:  totalReadingCount,
				ActiveReadings:     activeReadings,
				CustomReadings:     customReadings,
				HasNote:            hasNote,
				HasMnemonic:        hasMnemonic,
			},
			CreatedAt: time.Unix(r.CreatedAt, 0).UTC(),
			UpdatedAt: time.Unix(r.UpdatedAt, 0).UTC(),
		})
	}

	return items, nil
}

func loadCollectionItemByEntry(
	ctx context.Context,
	q *sqlcgen.Queries,
	collectionID int64,
	entryRow sqlcgen.LexiconEntry,
	locale string,
	enabledLocales []string,
) (CollectionItem, error) {
	itemRow, err := q.GetCollectionItem(ctx, sqlcgen.GetCollectionItemParams{
		CollectionID: collectionID, EntryID: entryRow.ID,
	})
	if err != nil {
		return CollectionItem{}, fmt.Errorf("collections: reload collection item: %w", err)
	}
	summaries, err := loadLexiconSummariesByID(ctx, q, []int64{entryRow.ID}, locale)
	if err != nil {
		return CollectionItem{}, err
	}
	summary := summaries[entryRow.ID]

	deckOverlay, err := loadDeckOverlay(ctx, q, collectionID, itemRow, enabledLocales)
	if err != nil {
		return CollectionItem{}, err
	}

	var activeReadingCount, totalReadingCount int
	activeReadings := make([]entryoverlay.EffectiveReading, 0)
	if summary.Kind == EntryKindKanji || summary.Kind == EntryKindVocab {
		activeReadings, activeReadingCount, totalReadingCount = resolveDeckReadingSummary(entryoverlay.EntryKind(summary.Kind), summary.Readings, &deckOverlay)
	}

	return CollectionItem{
		Entry:    summary,
		Note:     itemRow.Note,
		Position: int(itemRow.SortOrder),
		OverlaySummary: ItemOverlaySummary{
			HasOverlay:         !deckOverlay.IsEmpty(enabledLocales...),
			ActiveReadingCount: activeReadingCount,
			TotalReadingCount:  totalReadingCount,
			ActiveReadings:     activeReadings,
			CustomReadings:     deckOverlay.CustomReadings,
			HasNote:            itemRow.Note != "",
			HasMnemonic:        deckOverlay.HasMnemonic(enabledLocales),
		},
		CreatedAt: time.Unix(itemRow.CreatedAt, 0).UTC(),
		UpdatedAt: time.Unix(itemRow.UpdatedAt, 0).UTC(),
	}, nil
}

func resolveDeckReadingSummary(
	kind entryoverlay.EntryKind,
	readings []KanjiReading,
	deckOverlay *entryoverlay.DeckOverlay,
) ([]entryoverlay.EffectiveReading, int, int) {
	canonicalReadings := make([]entryoverlay.CanonicalReading, 0, len(readings))
	for _, rd := range readings {
		canonicalReadings = append(canonicalReadings, entryoverlay.CanonicalReading{
			ReadingType: entryoverlay.ReadingType(rd.Type),
			Reading:     rd.Reading,
			Okurigana:   rd.Okurigana,
			IsPrimary:   rd.IsPrimary,
			IsJoyo:      rd.IsJoyo,
			SortOrder:   rd.SortOrder,
		})
	}
	resolved := entryoverlay.ResolveDeck(
		entryoverlay.CanonicalEntry{Kind: kind, Readings: canonicalReadings},
		deckOverlay,
		DefaultLocale,
		DefaultLocale,
		nil,
	)
	activeReadings := resolved.Readings
	if activeReadings == nil {
		activeReadings = make([]entryoverlay.EffectiveReading, 0)
	}
	activeReadingCount := len(activeReadings)
	totalReadingCount := activeReadingCount + countNonNanoriHiddenReadings(resolved.HiddenCanonicalReadings)
	return activeReadings, activeReadingCount, totalReadingCount
}

func countNonNanoriHiddenReadings(hidden []entryoverlay.CanonicalReading) int {
	count := 0
	for _, r := range hidden {
		if r.ReadingType != entryoverlay.ReadingTypeNanori {
			count++
		}
	}
	return count
}

func loadDeckOverlay(
	ctx context.Context,
	q *sqlcgen.Queries,
	collectionID int64,
	itemRow sqlcgen.CollectionItem,
	enabledLocales []string,
) (entryoverlay.DeckOverlay, error) {
	trRows, err := q.ListCollectionItemOverlayTranslations(ctx, sqlcgen.ListCollectionItemOverlayTranslationsParams{
		CollectionID: collectionID, EntryID: itemRow.EntryID,
	})
	if err != nil {
		return entryoverlay.DeckOverlay{}, fmt.Errorf("collections: list item overlay translations: %w", err)
	}
	synRows, err := q.ListCollectionItemOverlaySynonyms(ctx, sqlcgen.ListCollectionItemOverlaySynonymsParams{
		CollectionID: collectionID, EntryID: itemRow.EntryID,
	})
	if err != nil {
		return entryoverlay.DeckOverlay{}, fmt.Errorf("collections: list item overlay synonyms: %w", err)
	}
	rrRows, err := q.ListCollectionItemOverlayReadingRules(ctx, sqlcgen.ListCollectionItemOverlayReadingRulesParams{
		CollectionID: collectionID, EntryID: itemRow.EntryID,
	})
	if err != nil {
		return entryoverlay.DeckOverlay{}, fmt.Errorf("collections: list item overlay reading rules: %w", err)
	}
	crRows, err := q.ListCollectionItemOverlayCustomReadings(ctx, sqlcgen.ListCollectionItemOverlayCustomReadingsParams{
		CollectionID: collectionID, EntryID: itemRow.EntryID,
	})
	if err != nil {
		return entryoverlay.DeckOverlay{}, fmt.Errorf("collections: list item overlay custom readings: %w", err)
	}
	mrRows, err := q.ListCollectionItemOverlayMeaningRules(ctx, sqlcgen.ListCollectionItemOverlayMeaningRulesParams{
		CollectionID: collectionID, EntryID: itemRow.EntryID,
	})
	if err != nil {
		return entryoverlay.DeckOverlay{}, fmt.Errorf("collections: list item overlay meaning rules: %w", err)
	}

	readingRules := make([]entryoverlay.ReadingKey, 0, len(rrRows))
	for _, rr := range rrRows {
		readingRules = append(readingRules, entryoverlay.ReadingKey{
			ReadingType: entryoverlay.ReadingType(rr.ReadingType),
			Reading:     rr.Reading,
			Okurigana:   rr.Okurigana,
		})
	}
	customReadings := make([]entryoverlay.CustomReading, 0, len(crRows))
	for _, cr := range crRows {
		customReadings = append(customReadings, entryoverlay.CustomReading{
			ReadingType: entryoverlay.ReadingType(cr.ReadingType),
			Reading:     cr.Reading,
			Okurigana:   cr.Okurigana,
			IsPrimary:   cr.IsPrimary != 0,
			SortOrder:   int(cr.SortOrder),
		})
	}

	enabledSet := make(map[string]bool, len(enabledLocales))
	for _, loc := range enabledLocales {
		enabledSet[loc] = true
	}
	includeLocale := func(loc string) bool {
		return len(enabledSet) == 0 || enabledSet[loc]
	}

	translations := make(map[string]entryoverlay.DeckLocaleOverlay)
	getOrInit := func(loc string) entryoverlay.DeckLocaleOverlay {
		tr, ok := translations[loc]
		if !ok {
			tr = entryoverlay.DeckLocaleOverlay{
				MeaningSelectionMode: entryoverlay.SelectionAllExceptHidden,
				MeaningRules:         make([]string, 0),
				Synonyms:             make([]string, 0),
			}
		}
		return tr
	}

	for _, r := range trRows {
		if !includeLocale(r.Locale) {
			continue
		}
		tr := getOrInit(r.Locale)
		tr.MeaningSelectionMode = entryoverlay.SelectionMode(r.MeaningSelectionMode)
		tr.MeaningMnemonic = r.MeaningMnemonic
		tr.ReadingMnemonic = r.ReadingMnemonic
		translations[r.Locale] = tr
	}
	for _, s := range synRows {
		if !includeLocale(s.Locale) {
			continue
		}
		tr := getOrInit(s.Locale)
		tr.Synonyms = append(tr.Synonyms, s.Synonym)
		translations[s.Locale] = tr
	}
	for _, mr := range mrRows {
		if !includeLocale(mr.Locale) {
			continue
		}
		tr := getOrInit(mr.Locale)
		tr.MeaningRules = append(tr.MeaningRules, mr.MeaningNorm)
		translations[mr.Locale] = tr
	}

	return entryoverlay.DeckOverlay{
		ReadingSelectionMode: entryoverlay.SelectionMode(itemRow.ReadingSelectionMode),
		ReadingRules:         readingRules,
		CustomReadings:       customReadings,
		Note:                 itemRow.Note,
		Translations:         translations,
	}, nil
}

func loadCanonicalEntryForOverlay(ctx context.Context, q *sqlcgen.Queries, entryRow sqlcgen.LexiconEntry) (entryoverlay.CanonicalEntry, error) {
	kind := entryoverlay.EntryKind(entryRow.Kind)
	switch kind {
	case entryoverlay.EntryKindRadical:
		trRows, err := q.ListRadicalTranslations(ctx, entryRow.ID)
		if err != nil {
			return entryoverlay.CanonicalEntry{}, fmt.Errorf("collections: list radical translations: %w", err)
		}
		meanings := make([]entryoverlay.CanonicalMeaning, 0, len(trRows))
		mmByLoc := make(map[string]string, len(trRows))
		for i, tr := range trRows {
			if tr.Mnemonic != "" {
				mmByLoc[tr.Locale] = tr.Mnemonic
			}
			if tr.Name == "" {
				continue
			}
			meanings = append(meanings, entryoverlay.CanonicalMeaning{
				Locale:    tr.Locale,
				Meaning:   tr.Name,
				IsPrimary: true,
				SortOrder: i,
			})
		}
		return entryoverlay.CanonicalEntry{
			Kind:             kind,
			Meanings:         meanings,
			MeaningMnemonics: mmByLoc,
		}, nil

	case entryoverlay.EntryKindVocab:
		vRows, err := q.ListVocabByIDs(ctx, []int64{entryRow.ID})
		if err != nil {
			return entryoverlay.CanonicalEntry{}, fmt.Errorf("collections: get vocab: %w", err)
		}
		if len(vRows) == 0 {
			return entryoverlay.CanonicalEntry{}, fmt.Errorf("collections: vocab %d not found", entryRow.ID)
		}
		vRow := vRows[0]
		rRows, err := q.ListVocabReadingsByVocabIDs(ctx, []int64{entryRow.ID})
		if err != nil {
			return entryoverlay.CanonicalEntry{}, fmt.Errorf("collections: list vocab readings: %w", err)
		}
		readings := make([]entryoverlay.CanonicalReading, 0, len(rRows))
		for _, r := range rRows {
			if r.IsSearchOnly != 0 {
				continue
			}
			if vRow.UsuallyKana == 0 && r.NoKanji != 0 {
				continue
			}
			readings = append(readings, entryoverlay.CanonicalReading{
				ReadingType: entryoverlay.ReadingTypeVocab,
				Reading:     r.Reading,
				Okurigana:   "",
				IsPrimary:   r.IsPrimary != 0,
				SortOrder:   int(r.SortOrder),
			})
		}
		gRows, err := q.ListVocabSenseGlossesByVocabIDs(ctx, []int64{entryRow.ID})
		if err != nil {
			return entryoverlay.CanonicalEntry{}, fmt.Errorf("collections: list vocab glosses: %w", err)
		}
		minSenseByLoc := make(map[string]int64, 4)
		for _, g := range gRows {
			if cur, ok := minSenseByLoc[g.Locale]; !ok || g.SenseSortOrder < cur {
				minSenseByLoc[g.Locale] = g.SenseSortOrder
			}
		}
		meanings := make([]entryoverlay.CanonicalMeaning, 0, len(gRows))
		seenGloss := make(map[entryoverlay.MeaningRule]struct{}, len(gRows))
		for _, g := range gRows {
			key := entryoverlay.MeaningRule{Locale: g.Locale, MeaningNorm: entryoverlay.NormalizeKey(g.Gloss)}
			if key.MeaningNorm == "" {
				continue
			}
			if _, dup := seenGloss[key]; dup {
				continue
			}
			seenGloss[key] = struct{}{}
			meanings = append(meanings, entryoverlay.CanonicalMeaning{
				Locale:    g.Locale,
				Meaning:   g.Gloss,
				IsPrimary: g.SenseSortOrder == minSenseByLoc[g.Locale] && g.IsExpl == 0,
				SortOrder: len(meanings),
			})
		}
		trRows, err := q.ListVocabTranslationsByVocabIDs(ctx, []int64{entryRow.ID})
		if err != nil {
			return entryoverlay.CanonicalEntry{}, fmt.Errorf("collections: list vocab translations: %w", err)
		}
		mmByLoc := make(map[string]string, len(trRows))
		rmByLoc := make(map[string]string, len(trRows))
		for _, tr := range trRows {
			if tr.MeaningMnemonic != "" {
				mmByLoc[tr.Locale] = tr.MeaningMnemonic
			}
			if tr.ReadingMnemonic != "" {
				rmByLoc[tr.Locale] = tr.ReadingMnemonic
			}
		}
		return entryoverlay.CanonicalEntry{
			Kind:             kind,
			Readings:         readings,
			Meanings:         meanings,
			MeaningMnemonics: mmByLoc,
			ReadingMnemonics: rmByLoc,
		}, nil

	default:
		rRows, err := q.ListKanjiReadings(ctx, entryRow.ID)
		if err != nil {
			return entryoverlay.CanonicalEntry{}, fmt.Errorf("collections: list kanji readings: %w", err)
		}
		readings := make([]entryoverlay.CanonicalReading, 0, len(rRows))
		for _, r := range rRows {
			readings = append(readings, entryoverlay.CanonicalReading{
				ReadingType: entryoverlay.ReadingType(r.ReadingType),
				Reading:     r.Reading,
				Okurigana:   r.Okurigana,
				IsPrimary:   r.IsPrimary != 0,
				IsJoyo:      r.IsJoyo != 0,
				SortOrder:   int(r.SortOrder),
			})
		}

		mRows, err := q.ListKanjiMeanings(ctx, entryRow.ID)
		if err != nil {
			return entryoverlay.CanonicalEntry{}, fmt.Errorf("collections: list kanji meanings: %w", err)
		}
		meanings := make([]entryoverlay.CanonicalMeaning, 0, len(mRows))
		for _, m := range mRows {
			meanings = append(meanings, entryoverlay.CanonicalMeaning{
				Locale:    m.Locale,
				Meaning:   m.Meaning,
				IsPrimary: m.IsPrimary != 0,
				SortOrder: int(m.SortOrder),
			})
		}

		trRows, err := q.ListKanjiTranslations(ctx, entryRow.ID)
		if err != nil {
			return entryoverlay.CanonicalEntry{}, fmt.Errorf("collections: list kanji translations: %w", err)
		}
		mmByLoc := make(map[string]string, len(trRows))
		rmByLoc := make(map[string]string, len(trRows))
		for _, tr := range trRows {
			if tr.MeaningMnemonic != "" {
				mmByLoc[tr.Locale] = tr.MeaningMnemonic
			}
			if tr.ReadingMnemonic != "" {
				rmByLoc[tr.Locale] = tr.ReadingMnemonic
			}
		}

		return entryoverlay.CanonicalEntry{
			Kind:             kind,
			Readings:         readings,
			Meanings:         meanings,
			MeaningMnemonics: mmByLoc,
			ReadingMnemonics: rmByLoc,
		}, nil
	}
}

func loadLexiconSummariesByID(ctx context.Context, q *sqlcgen.Queries, entryIDs []int64, locale string) (map[int64]LexiconEntrySummary, error) {
	if len(entryIDs) == 0 {
		return make(map[int64]LexiconEntrySummary), nil
	}
	var rows []sqlcgen.ListLexiconEntrySummariesByIDsRow
	for chunk := range slices.Chunk(entryIDs, sqlChunkSize) {
		cRows, err := q.ListLexiconEntrySummariesByIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("collections: batch list lexicon summaries: %w", err)
		}
		rows = append(rows, cRows...)
	}

	kanjiIDs := make([]int64, 0, len(rows))
	radicalIDs := make([]int64, 0, len(rows))
	vocabIDs := make([]int64, 0, len(rows))
	for _, r := range rows {
		switch EntryKind(r.Kind) {
		case EntryKindKanji:
			kanjiIDs = append(kanjiIDs, r.ID)
		case EntryKindRadical:
			radicalIDs = append(radicalIDs, r.ID)
		case EntryKindVocab:
			vocabIDs = append(vocabIDs, r.ID)
		}
	}

	meaningsByID, readingsByID, err := loadKanjiMeaningsAndReadingsByID(ctx, q, kanjiIDs, locale)
	if err != nil {
		return nil, err
	}
	vocabMetaByID, vocabReadingsByID, err := loadVocabOverlayDataByID(ctx, q, vocabIDs, locale)
	if err != nil {
		return nil, err
	}

	positionsByID := make(map[int64][]string, len(radicalIDs))
	for chunk := range slices.Chunk(radicalIDs, sqlChunkSize) {
		posRows, err := q.ListRadicalPositionsByIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("collections: batch list radical positions: %w", err)
		}
		for _, pr := range posRows {
			positionsByID[pr.RadicalID] = append(positionsByID[pr.RadicalID], pr.Position)
		}
	}

	out := make(map[int64]LexiconEntrySummary, len(rows))
	for _, r := range rows {
		kind := EntryKind(r.Kind)
		switch kind {
		case EntryKindRadical:
			fallback := r.RadicalSlug.String
			if fallback == "" {
				fallback = r.RadicalCharacter.String
			}
			if fallback == "" {
				fallback = r.RadicalJapaneseName.String
			}
			displayName := resolvePairName(locale, r.RadicalNameDe, r.RadicalNameEn, fallback)
			var strokeCount *int
			if r.RadicalStrokeCount.Valid {
				sc := int(r.RadicalStrokeCount.Int64)
				strokeCount = &sc
			}
			positions := positionsByID[r.ID]
			if positions == nil {
				positions = make([]string, 0)
			}
			out[r.ID] = LexiconEntrySummary{
				ID:           r.PublicID,
				Kind:         EntryKindRadical,
				Character:    nullStringPtr(r.RadicalCharacter),
				Slug:         nullStringPtr(r.RadicalSlug),
				DisplayName:  displayName,
				StrokeCount:  strokeCount,
				Meanings:     make([]KanjiMeaning, 0),
				Readings:     make([]KanjiReading, 0),
				JapaneseName: nullStringPtr(r.RadicalJapaneseName),
				KangxiNumber: nullIntPtr(r.RadicalKangxiNumber),
				Positions:    positions,
			}

		case EntryKindVocab:
			meta := vocabMetaByID[r.ID]
			displayForm := r.VocabDisplayForm.String
			deGloss := sql.NullString{String: r.VocabPrimaryGlossDe, Valid: r.VocabPrimaryGlossDe != ""}
			enGloss := sql.NullString{String: r.VocabPrimaryGlossEn, Valid: r.VocabPrimaryGlossEn != ""}
			displayName := resolvePairName(locale, deGloss, enGloss, displayForm)
			readings := vocabReadingsByID[r.ID]
			if readings == nil {
				readings = make([]KanjiReading, 0)
			}
			glosses := meta.primaryGlosses
			if glosses == nil {
				glosses = make([]string, 0)
			}
			pos := meta.pos
			if pos == nil {
				pos = make([]string, 0)
			}
			out[r.ID] = LexiconEntrySummary{
				ID:          r.PublicID,
				Kind:        EntryKindVocab,
				DisplayName: displayName,
				JLPTLevel:   nullIntPtr(r.VocabJlptLevel),
				Meanings:    make([]KanjiMeaning, 0),
				Readings:    readings,
				Positions:   make([]string, 0),
				Vocab: &VocabSummary{
					DisplayForm:    displayForm,
					PrimaryReading: r.VocabPrimaryReading.String,
					IsCommon:       r.VocabIsCommon.Int64 != 0,
					UsuallyKana:    r.VocabUsuallyKana.Int64 != 0,
					FrequencyRank:  nullIntPtr(r.VocabFrequencyRank),
					JLPTLevel:      nullIntPtr(r.VocabJlptLevel),
					PrimaryGlosses: glosses,
					POS:            pos,
				},
			}

		default:
			deMeaning := sql.NullString{String: r.KanjiPrimaryMeaningDe, Valid: r.KanjiPrimaryMeaningDe != ""}
			enMeaning := sql.NullString{String: r.KanjiPrimaryMeaningEn, Valid: r.KanjiPrimaryMeaningEn != ""}
			displayName := resolvePairName(locale, deMeaning, enMeaning, r.KanjiCharacter.String)
			var strokeCount *int
			if r.KanjiStrokeCount.Valid {
				sc := int(r.KanjiStrokeCount.Int64)
				strokeCount = &sc
			}
			meanings := meaningsByID[r.ID]
			if meanings == nil {
				meanings = make([]KanjiMeaning, 0)
			}
			readings := readingsByID[r.ID]
			if readings == nil {
				readings = make([]KanjiReading, 0)
			}
			out[r.ID] = LexiconEntrySummary{
				ID:          r.PublicID,
				Kind:        EntryKindKanji,
				Character:   nullStringPtr(r.KanjiCharacter),
				DisplayName: displayName,
				StrokeCount: strokeCount,
				JLPTLevel:   nullIntPtr(r.KanjiJlptLevel),
				JoyoGrade:   nullIntPtr(r.KanjiJoyoGrade),
				Meanings:    meanings,
				Readings:    readings,
				Positions:   make([]string, 0),
			}
		}
	}
	return out, nil
}

type vocabOverlayMeta struct {
	primaryGlosses []string
	pos            []string
}

func loadVocabOverlayDataByID(
	ctx context.Context,
	q *sqlcgen.Queries,
	vocabIDs []int64,
	locale string,
) (map[int64]vocabOverlayMeta, map[int64][]KanjiReading, error) {
	metaByID := make(map[int64]vocabOverlayMeta, len(vocabIDs))
	readingsByID := make(map[int64][]KanjiReading, len(vocabIDs))
	if len(vocabIDs) == 0 {
		return metaByID, readingsByID, nil
	}

	usuallyKanaByID := make(map[int64]bool, len(vocabIDs))
	glossByID := make(map[int64][]sqlcgen.ListVocabSenseGlossesByVocabIDsRow, len(vocabIDs))
	posByID := make(map[int64][]string, len(vocabIDs))

	for chunk := range slices.Chunk(vocabIDs, sqlChunkSize) {
		vRows, err := q.ListVocabByIDs(ctx, chunk)
		if err != nil {
			return nil, nil, fmt.Errorf("collections: batch list vocab rows: %w", err)
		}
		for _, vr := range vRows {
			usuallyKanaByID[vr.ID] = vr.UsuallyKana != 0
		}
		rRows, err := q.ListVocabReadingsByVocabIDs(ctx, chunk)
		if err != nil {
			return nil, nil, fmt.Errorf("collections: batch list vocab readings: %w", err)
		}
		for _, rr := range rRows {
			if rr.IsSearchOnly != 0 {
				continue
			}
			if !usuallyKanaByID[rr.VocabID] && rr.NoKanji != 0 {
				continue
			}
			readingsByID[rr.VocabID] = append(readingsByID[rr.VocabID], KanjiReading{
				Type:      string(entryoverlay.ReadingTypeVocab),
				Reading:   rr.Reading,
				Okurigana: "",
				IsPrimary: rr.IsPrimary != 0,
				SortOrder: int(rr.SortOrder),
			})
		}
		gRows, err := q.ListVocabSenseGlossesByVocabIDs(ctx, chunk)
		if err != nil {
			return nil, nil, fmt.Errorf("collections: batch list vocab glosses: %w", err)
		}
		for _, gr := range gRows {
			glossByID[gr.VocabID] = append(glossByID[gr.VocabID], gr)
		}
		tRows, err := q.ListVocabSenseTagsByVocabIDs(ctx, chunk)
		if err != nil {
			return nil, nil, fmt.Errorf("collections: batch list vocab sense tags: %w", err)
		}
		for _, tr := range tRows {
			if tr.TagKind == "pos" && len(posByID[tr.VocabID]) < 4 && !slices.Contains(posByID[tr.VocabID], tr.Code) {
				posByID[tr.VocabID] = append(posByID[tr.VocabID], tr.Code)
			}
		}
	}

	chain := localeFallbackChain(locale)
	for _, id := range vocabIDs {
		var glosses []string
		for _, loc := range chain {
			minNonExpl := -1
			minAny := -1
			for _, g := range glossByID[id] {
				if g.Locale != loc {
					continue
				}
				so := int(g.SenseSortOrder)
				if minAny < 0 || so < minAny {
					minAny = so
				}
				if g.IsExpl == 0 && (minNonExpl < 0 || so < minNonExpl) {
					minNonExpl = so
				}
			}
			if minAny < 0 {
				continue
			}
			targetSense := minAny
			if minNonExpl >= 0 {
				targetSense = minNonExpl
			}
			for _, g := range glossByID[id] {
				if int(g.SenseSortOrder) != targetSense || g.Locale != loc {
					continue
				}
				if minNonExpl >= 0 && g.IsExpl == 1 {
					continue
				}
				glosses = append(glosses, g.Gloss)
				if len(glosses) >= 4 {
					break
				}
			}
			if len(glosses) > 0 {
				break
			}
		}
		metaByID[id] = vocabOverlayMeta{
			primaryGlosses: glosses,
			pos:            posByID[id],
		}
	}

	return metaByID, readingsByID, nil
}

func loadVocabSenseSummaries(
	ctx context.Context,
	q *sqlcgen.Queries,
	vocabID int64,
	preferredLocale string,
	primaryLocale string,
) ([]VocabSenseSummary, error) {
	sRows, err := q.ListVocabSensesByVocabIDs(ctx, []int64{vocabID})
	if err != nil {
		return nil, fmt.Errorf("collections: list vocab senses: %w", err)
	}
	if len(sRows) == 0 {
		return nil, nil
	}
	gRows, err := q.ListVocabSenseGlossesByVocabIDs(ctx, []int64{vocabID})
	if err != nil {
		return nil, fmt.Errorf("collections: list vocab sense glosses: %w", err)
	}
	tRows, err := q.ListVocabSenseTagsByVocabIDs(ctx, []int64{vocabID})
	if err != nil {
		return nil, fmt.Errorf("collections: list vocab sense tags: %w", err)
	}

	posBySense := make(map[int64][]string, len(sRows))
	for _, tr := range tRows {
		if tr.TagKind == "pos" {
			posBySense[tr.SenseID] = append(posBySense[tr.SenseID], tr.Code)
		}
	}
	glossBySenseLoc := make(map[int64]map[string][]string, len(sRows))
	for _, gr := range gRows {
		byLoc := glossBySenseLoc[gr.SenseID]
		if byLoc == nil {
			byLoc = make(map[string][]string)
			glossBySenseLoc[gr.SenseID] = byLoc
		}
		byLoc[gr.Locale] = append(byLoc[gr.Locale], gr.Gloss)
	}
	chain := []string{preferredLocale}
	if primaryLocale != "" && !slices.Contains(chain, primaryLocale) {
		chain = append(chain, primaryLocale)
	}
	if !slices.Contains(chain, "en") {
		chain = append(chain, "en")
	}

	out := make([]VocabSenseSummary, 0, len(sRows))
	for _, s := range sRows {
		var glosses []string
		for _, loc := range chain {
			if gl := glossBySenseLoc[s.ID][loc]; len(gl) > 0 {
				glosses = gl
				break
			}
		}
		if glosses == nil {
			glosses = make([]string, 0)
		}
		pos := posBySense[s.ID]
		if pos == nil {
			pos = make([]string, 0)
		}
		out = append(out, VocabSenseSummary{
			SortOrder: int(s.SortOrder),
			POS:       pos,
			Glosses:   glosses,
		})
	}
	return out, nil
}

func loadKanjiMeaningsAndReadingsByID(
	ctx context.Context,
	q *sqlcgen.Queries,
	kanjiIDs []int64,
	locale string,
) (map[int64][]KanjiMeaning, map[int64][]KanjiReading, error) {
	meaningsByID := make(map[int64][]KanjiMeaning, len(kanjiIDs))
	readingsByID := make(map[int64][]KanjiReading, len(kanjiIDs))
	if len(kanjiIDs) == 0 {
		return meaningsByID, readingsByID, nil
	}

	byIDLocale := make(map[int64]map[string][]KanjiMeaning, len(kanjiIDs))
	for chunk := range slices.Chunk(kanjiIDs, sqlChunkSize) {
		mRows, err := q.ListKanjiMeaningsByKanjiIDs(ctx, chunk)
		if err != nil {
			return nil, nil, fmt.Errorf("collections: batch list kanji meanings: %w", err)
		}
		for _, mr := range mRows {
			byLoc := byIDLocale[mr.KanjiID]
			if byLoc == nil {
				byLoc = make(map[string][]KanjiMeaning, 2)
				byIDLocale[mr.KanjiID] = byLoc
			}
			byLoc[mr.Locale] = append(byLoc[mr.Locale], KanjiMeaning{
				Text:      mr.Meaning,
				IsPrimary: mr.IsPrimary != 0,
				SortOrder: int(mr.SortOrder),
			})
		}

		rRows, err := q.ListKanjiReadingsByKanjiIDs(ctx, chunk)
		if err != nil {
			return nil, nil, fmt.Errorf("collections: batch list kanji readings: %w", err)
		}
		for _, rr := range rRows {
			readingsByID[rr.KanjiID] = append(readingsByID[rr.KanjiID], KanjiReading{
				Type:      rr.ReadingType,
				Reading:   rr.Reading,
				Okurigana: rr.Okurigana,
				IsPrimary: rr.IsPrimary != 0,
				IsJoyo:    rr.IsJoyo != 0,
				SortOrder: int(rr.SortOrder),
			})
		}
	}
	chain := localeFallbackChain(locale)
	for id, byLoc := range byIDLocale {
		for _, loc := range chain {
			if ms := byLoc[loc]; len(ms) > 0 {
				meaningsByID[id] = ms
				break
			}
		}
	}

	return meaningsByID, readingsByID, nil
}

func localeFallbackChain(locale string) []string {
	if locale != "" && locale != "en" {
		return []string{locale, "en"}
	}
	return []string{"en"}
}
