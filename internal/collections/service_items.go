package collections

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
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

	items, err := hydrateCollectionItemRows(ctx, rq, res.target.ID, rows, effectiveLocale, res.effective.PrimaryLocale, res.effective.EnabledLocales)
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
// component expansion overrides, 1-anchor-reading defaults for newly added kanji,
// atomic parent attachment / insertBefore placement, and pre-order earlier-tree coverage skipping.
func (s *Service) AddItems(ctx context.Context, actor authz.Principal, collectionID string, input AddItemsInput) (AddItemsResult, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return AddItemsResult{}, err
	}
	if !publicid.IsValid(collectionID) {
		return AddItemsResult{}, ErrInvalidID
	}

	var result AddItemsResult
	var suppressedEquivalentCount int
	var attachedCount int
	var anchorDefaultedCount int
	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		suppressedEquivalentCount = 0
		attachedCount = 0
		anchorDefaultedCount = 0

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
		existingByPubID := make(map[string]int64, len(existingRows))
		existingPubByID := make(map[int64]string, len(existingRows))
		existingKindByID := make(map[int64]EntryKind, len(existingRows))
		existingParentByID := make(map[int64]sql.NullInt64, len(existingRows))
		maxSort := int64(-1)
		for _, er := range existingRows {
			existingSet[er.EntryID] = true
			existingByPubID[er.EntryPublicID] = er.EntryID
			existingPubByID[er.EntryID] = er.EntryPublicID
			existingKindByID[er.EntryID] = EntryKind(er.EntryKind)
			existingParentByID[er.EntryID] = er.ParentEntryID
			if er.SortOrder > maxSort {
				maxSort = er.SortOrder
			}
		}

		excludedSet := make(map[int64]bool, len(normIn.excludeComponentIDs))
		if len(normIn.excludeComponentIDs) > 0 {
			for chunk := range slices.Chunk(normIn.excludeComponentIDs, sqlChunkSize) {
				exRows, err := q.ListLexiconEntriesByPublicIDs(ctx, chunk)
				if err != nil {
					return fmt.Errorf("collections: resolve excluded component ids: %w", err)
				}
				for _, er := range exRows {
					excludedSet[er.ID] = true
				}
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
			if cand.AddedAsComponent && excludedSet[cand.EntryID] {
				continue
			}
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

		// Map submitted entry metadata by internal entry ID so explicit attachment,
		// placement, and reading-overlay overrides apply strictly to submitted entries.
		submittedMetaByID, metaIssues, err := resolveAddItemMeta(ctx, q, normIn.entries, existingByPubID, existingSet, toInsert, existingKindByID)
		if err != nil {
			return err
		}
		if len(metaIssues) > 0 {
			return &ValidationError{Issues: metaIssues}
		}

		// Preload canonical entry metadata needed for reading defaults/overrides and parent checks.
		toInsertIDs := make([]int64, 0, len(toInsert))
		toInsertSet := make(map[int64]bool, len(toInsert))
		for _, item := range toInsert {
			toInsertIDs = append(toInsertIDs, item.EntryID)
			toInsertSet[item.EntryID] = true
		}
		entryRowsByID := make(map[int64]sqlcgen.LexiconEntry, len(toInsertIDs))
		for chunk := range slices.Chunk(toInsertIDs, sqlChunkSize) {
			eRows, err := q.ListLexiconEntrySummariesByIDs(ctx, chunk)
			if err != nil {
				return fmt.Errorf("collections: list entries to insert: %w", err)
			}
			for _, er := range eRows {
				entryRowsByID[er.ID] = sqlcgen.LexiconEntry{
					ID:       er.ID,
					PublicID: er.PublicID,
					Kind:     er.Kind,
				}
			}
		}

		// Validate explicit parent attachments (vocab -> kanji or component -> kanji, strict depth-1 acyclic).
		parentByEntryID := make(map[int64]int64)
		parentRoleByEntryID := make(map[int64]ParentRole)
		parentPubByEntryID := make(map[int64]string)
		insertBeforeByEntryID := make(map[int64]int64)
		toInsertKanjiIDs := make(map[int64]bool)
		explicitParentByEntryID := make(map[int64]int64)
		var attachedVocabIDs []int64
		type componentAttachCheck struct {
			entryID   int64
			childKind EntryKind
			parentID  int64
			origIndex int
		}
		var attachedCompChecks []componentAttachCheck
		for _, item := range toInsert {
			er := entryRowsByID[item.EntryID]
			if EntryKind(er.Kind) == EntryKindKanji {
				toInsertKanjiIDs[item.EntryID] = true
			}
			if meta, ok := submittedMetaByID[item.EntryID]; ok && !item.AddedAsComponent && meta.parentInternalID != 0 {
				explicitParentByEntryID[item.EntryID] = meta.parentInternalID
			}
		}
		// Collect internal IDs of all potential parents (existing or batch) to verify kind == kanji.
		var parentCheckIDs []int64
		for _, item := range toInsert {
			meta, ok := submittedMetaByID[item.EntryID]
			if !ok || item.AddedAsComponent {
				continue
			}
			if meta.parentInternalID != 0 {
				parentCheckIDs = append(parentCheckIDs, meta.parentInternalID)
			}
		}
		parentEntryRows := make(map[int64]sqlcgen.LexiconEntry, len(parentCheckIDs))
		if len(parentCheckIDs) > 0 {
			for chunk := range slices.Chunk(parentCheckIDs, sqlChunkSize) {
				pRows, err := q.ListLexiconEntrySummariesByIDs(ctx, chunk)
				if err != nil {
					return fmt.Errorf("collections: list parent entries: %w", err)
				}
				for _, pr := range pRows {
					parentEntryRows[pr.ID] = sqlcgen.LexiconEntry{
						ID:       pr.ID,
						PublicID: pr.PublicID,
						Kind:     pr.Kind,
					}
				}
			}
		}

		var attachIssues []ValidationIssue
		for _, item := range toInsert {
			meta, ok := submittedMetaByID[item.EntryID]
			if !ok || item.AddedAsComponent {
				continue
			}
			if meta.insertBeforeInternalID != 0 {
				insertBeforeByEntryID[item.EntryID] = meta.insertBeforeInternalID
			}
			if meta.parentEntryID == "" {
				continue
			}
			fieldPrefix := fmt.Sprintf("entries[%d].parentEntryId", meta.origIndex)
			roleField := fmt.Sprintf("entries[%d].parentRole", meta.origIndex)
			if meta.parentInternalID == 0 || (!existingSet[meta.parentInternalID] && !toInsertSet[meta.parentInternalID]) {
				attachIssues = append(attachIssues, ValidationIssue{
					Field: fieldPrefix,
					Code:  "collection.item.parent_not_in_collection",
				})
				continue
			}
			if meta.parentInternalID == item.EntryID {
				attachIssues = append(attachIssues, ValidationIssue{
					Field: fieldPrefix,
					Code:  "collection.item.parent_not_in_collection",
				})
				continue
			}
			parentRow, pOK := parentEntryRows[meta.parentInternalID]
			if !pOK || EntryKind(parentRow.Kind) != EntryKindKanji {
				attachIssues = append(attachIssues, ValidationIssue{
					Field: fieldPrefix,
					Code:  "collection.item.parent_must_be_kanji",
				})
				continue
			}
			if (existingSet[meta.parentInternalID] && existingParentByID[meta.parentInternalID].Valid) || explicitParentByEntryID[meta.parentInternalID] != 0 {
				attachIssues = append(attachIssues, ValidationIssue{
					Field: fieldPrefix,
					Code:  "collection.item.parent_must_be_top_level",
				})
				continue
			}
			childKind := EntryKind(entryRowsByID[item.EntryID].Kind)
			role := meta.parentRole
			if role == "" {
				if childKind == EntryKindVocab {
					role = ParentRoleVocab
				} else {
					role = ParentRoleComponent
				}
			}
			if childKind == EntryKindVocab {
				if role != ParentRoleVocab {
					attachIssues = append(attachIssues, ValidationIssue{
						Field: roleField,
						Code:  "collection.item.parent_role_invalid",
					})
					continue
				}
			} else {
				if role == ParentRoleVocab {
					attachIssues = append(attachIssues, ValidationIssue{
						Field: roleField,
						Code:  "collection.item.parent_vocab_only",
					})
					continue
				}
				if role != ParentRoleComponent {
					attachIssues = append(attachIssues, ValidationIssue{
						Field: roleField,
						Code:  "collection.item.parent_role_invalid",
					})
					continue
				}
			}
			parentByEntryID[item.EntryID] = meta.parentInternalID
			parentRoleByEntryID[item.EntryID] = role
			parentPubByEntryID[item.EntryID] = parentRow.PublicID
			if role == ParentRoleVocab {
				attachedVocabIDs = append(attachedVocabIDs, item.EntryID)
			} else {
				attachedCompChecks = append(attachedCompChecks, componentAttachCheck{
					entryID:   item.EntryID,
					childKind: childKind,
					parentID:  meta.parentInternalID,
					origIndex: meta.origIndex,
				})
			}
		}
		if len(attachedVocabIDs) > 0 {
			vkSetByVocab, err := loadVocabKanjiIDSet(ctx, q, attachedVocabIDs)
			if err != nil {
				return err
			}
			for _, vID := range attachedVocabIDs {
				pid := parentByEntryID[vID]
				if !vkSetByVocab[vID][pid] {
					meta := submittedMetaByID[vID]
					attachIssues = append(attachIssues, ValidationIssue{
						Field: fmt.Sprintf("entries[%d].parentEntryId", meta.origIndex),
						Code:  "collection.item.parent_kanji_not_in_vocab",
					})
				}
			}
		}
		if len(attachedCompChecks) > 0 {
			compParentIDs := make([]int64, 0, len(attachedCompChecks))
			compRadicalChildIDs := make([]int64, 0, len(attachedCompChecks))
			for _, chk := range attachedCompChecks {
				compParentIDs = append(compParentIDs, chk.parentID)
				if chk.childKind == EntryKindRadical {
					compRadicalChildIDs = append(compRadicalChildIDs, chk.entryID)
				}
			}
			validCompsByParent, eqKanjiByRad, err := loadKanjiValidComponentIDSet(ctx, q, compParentIDs, compRadicalChildIDs)
			if err != nil {
				return err
			}
			for _, chk := range attachedCompChecks {
				if !isValidComponentOfKanji(chk.entryID, chk.childKind, chk.parentID, validCompsByParent, eqKanjiByRad) {
					attachIssues = append(attachIssues, ValidationIssue{
						Field: fmt.Sprintf("entries[%d].parentEntryId", chk.origIndex),
						Code:  "collection.item.parent_component_mismatch",
					})
				}
			}
		}
		if len(attachIssues) > 0 {
			return &ValidationError{Issues: attachIssues}
		}

		// Auto-nest newly inserted AddedAsComponent entries under their first introducing
		// top-level kanji when that kanji is top-level in the deck or batch and the component
		// itself has no children in the batch (strict depth-1 acyclic).
		hasChildInBatch := make(map[int64]bool, len(parentByEntryID))
		for _, pid := range parentByEntryID {
			hasChildInBatch[pid] = true
		}
		for _, item := range toInsert {
			if !item.AddedAsComponent || item.IntroducedByEntryID == 0 {
				continue
			}
			pid := item.IntroducedByEntryID
			if pid == item.EntryID || hasChildInBatch[item.EntryID] {
				continue
			}
			var parentPub string
			switch {
			case existingSet[pid] && !existingParentByID[pid].Valid && existingKindByID[pid] == EntryKindKanji:
				parentPub = existingPubByID[pid]
			case toInsertKanjiIDs[pid] && parentByEntryID[pid] == 0:
				parentPub = entryRowsByID[pid].PublicID
			default:
				continue
			}
			parentByEntryID[item.EntryID] = pid
			parentRoleByEntryID[item.EntryID] = ParentRoleComponent
			parentPubByEntryID[item.EntryID] = parentPub
			hasChildInBatch[pid] = true
		}

		// Resolve reading_selection_mode and initial reading_rules for every inserted item.
		// Newly inserted kanji without explicit overrides default to selected_only with 1 anchor reading.
		type initialReadingConfig struct {
			mode            entryoverlay.SelectionMode
			rules           []entryoverlay.ReadingKey
			anchorDefaulted bool
		}
		readingCfgByID := make(map[int64]initialReadingConfig, len(toInsert))
		var anchorKanjiIDs []int64
		for _, item := range toInsert {
			er := entryRowsByID[item.EntryID]
			kind := EntryKind(er.Kind)
			meta, hasMeta := submittedMetaByID[item.EntryID]
			hasExplicit := hasMeta && !item.AddedAsComponent && (meta.hasReadingMode || meta.hasReadingRules)
			if hasExplicit {
				canonical, err := loadCanonicalEntryForOverlay(ctx, q, er)
				if err != nil {
					return err
				}
				mode := meta.readingSelectionMode
				if mode == "" {
					if kind == EntryKindKanji {
						mode = entryoverlay.SelectionSelectedOnly
					} else {
						mode = entryoverlay.SelectionAllExceptHidden
					}
				}
				validatedOv, valErr := entryoverlay.NormalizeAndValidateDeck(
					entryoverlay.DeckOverlay{
						ReadingSelectionMode: mode,
						ReadingRules:         meta.readingRules,
					},
					canonical,
					res.effective.EnabledLocales,
				)
				if valErr != nil {
					if ve, ok := errors.AsType[*entryoverlay.ValidationError](valErr); ok {
						prefix := fmt.Sprintf("entries[%d].", meta.origIndex)
						valIssues := make([]ValidationIssue, 0, len(ve.Issues))
						for _, iss := range ve.Issues {
							valIssues = append(valIssues, ValidationIssue{
								Field:  prefix + iss.Field,
								Code:   iss.Code,
								Params: iss.Params,
							})
						}
						return &ValidationError{Issues: valIssues}
					}
					return valErr
				}
				readingCfgByID[item.EntryID] = initialReadingConfig{
					mode:  validatedOv.ReadingSelectionMode,
					rules: validatedOv.ReadingRules,
				}
				continue
			}
			if kind == EntryKindKanji {
				anchorKanjiIDs = append(anchorKanjiIDs, item.EntryID)
			} else {
				readingCfgByID[item.EntryID] = initialReadingConfig{
					mode: entryoverlay.SelectionAllExceptHidden,
				}
			}
		}

		if len(anchorKanjiIDs) > 0 {
			kanjiReadingsByID := make(map[int64][]entryoverlay.CanonicalReading, len(anchorKanjiIDs))
			for chunk := range slices.Chunk(anchorKanjiIDs, sqlChunkSize) {
				rRows, err := q.ListKanjiReadingsByKanjiIDs(ctx, chunk)
				if err != nil {
					return fmt.Errorf("collections: list kanji readings for anchor default: %w", err)
				}
				for _, rr := range rRows {
					kanjiReadingsByID[rr.KanjiID] = append(kanjiReadingsByID[rr.KanjiID], entryoverlay.CanonicalReading{
						ReadingType: entryoverlay.ReadingType(rr.ReadingType),
						Reading:     rr.Reading,
						Okurigana:   rr.Okurigana,
						IsPrimary:   rr.IsPrimary != 0,
						IsJoyo:      rr.IsJoyo != 0,
						SortOrder:   int(rr.SortOrder),
					})
				}
			}
			for _, kID := range anchorKanjiIDs {
				cfg := initialReadingConfig{
					mode:            entryoverlay.SelectionSelectedOnly,
					anchorDefaulted: true,
				}
				if anchor, ok := entryoverlay.SelectAnchorReading(kanjiReadingsByID[kID]); ok {
					cfg.rules = []entryoverlay.ReadingKey{anchor}
				}
				readingCfgByID[kID] = cfg
			}
		}

		nowUnix := s.nowFn().UTC().Unix()
		var addedBy sql.NullInt64
		if actor.UserID.Valid() {
			addedBy = sql.NullInt64{Int64: actor.UserID.Int64(), Valid: true}
		}

		// Insert top-level items before attached children so the composite self-FK
		// (collection_id, parent_entry_id) is always satisfied. Use temporary sort_order
		// slots above maxSort when any item uses insertBeforeEntryId or parentEntryId.
		needsReposition := len(insertBeforeByEntryID) > 0 || len(parentByEntryID) > 0
		nextTempSort := maxSort + 1
		posByEntryID := make(map[int64]int, len(toInsert))

		for _, attachPass := range []bool{false, true} {
			for _, item := range toInsert {
				parentInternalID, isAttached := parentByEntryID[item.EntryID]
				if isAttached != attachPass {
					continue
				}
				var parentNull sql.NullInt64
				var parentRoleNull sql.NullString
				if isAttached {
					parentNull = sql.NullInt64{Int64: parentInternalID, Valid: true}
					parentRoleNull = sql.NullString{String: string(parentRoleByEntryID[item.EntryID]), Valid: true}
					attachedCount++
				}
				rcfg := readingCfgByID[item.EntryID]
				if rcfg.anchorDefaulted {
					anchorDefaultedCount++
				}
				row, err := q.InsertCollectionItem(ctx, sqlcgen.InsertCollectionItemParams{
					CollectionID:         res.target.ID,
					EntryID:              item.EntryID,
					ParentEntryID:        parentNull,
					ParentRole:           parentRoleNull,
					SortOrder:            nextTempSort,
					Note:                 item.Note,
					ReadingSelectionMode: string(rcfg.mode),
					AddedByUserID:        addedBy,
					CreatedAt:            nowUnix,
					UpdatedAt:            nowUnix,
				})
				if err != nil {
					return fmt.Errorf("collections: insert collection item: %w", err)
				}
				for _, rule := range rcfg.rules {
					if err := q.InsertCollectionItemOverlayReadingRule(ctx, sqlcgen.InsertCollectionItemOverlayReadingRuleParams{
						CollectionID: res.target.ID,
						EntryID:      item.EntryID,
						ReadingType:  string(rule.ReadingType),
						Reading:      rule.Reading,
						Okurigana:    rule.Okurigana,
						CreatedAt:    nowUnix,
					}); err != nil {
						return fmt.Errorf("collections: insert initial reading rule: %w", err)
					}
				}
				posByEntryID[item.EntryID] = int(row.SortOrder)
				nextTempSort++
			}
		}

		if needsReposition && len(toInsert) > 0 {
			live := make([]liveDeckItem, 0, len(existingRows)+len(toInsert))
			for _, er := range existingRows {
				live = append(live, liveDeckItem{
					entryID:   er.EntryID,
					parentID:  er.ParentEntryID,
					sortOrder: er.SortOrder,
				})
			}

			// Propagate insertBeforeEntryId from a submitted entry to its directly
			// preceding auto-added components so prerequisites land together before the target.
			inheritedInsertBefore := make(map[int64]int64, len(toInsert))
			var pendingBefore int64
			for i, cand := range slices.Backward(toInsert) {
				if !cand.AddedAsComponent {
					pendingBefore = insertBeforeByEntryID[cand.EntryID]
					if pendingBefore != 0 {
						inheritedInsertBefore[cand.EntryID] = pendingBefore
					}
				} else if pendingBefore != 0 {
					inheritedInsertBefore[cand.EntryID] = pendingBefore
				}
				_ = i
			}

			// Place top-level new items first.
			for _, item := range toInsert {
				if _, isAttached := parentByEntryID[item.EntryID]; isAttached {
					continue
				}
				node := liveDeckItem{entryID: item.EntryID, sortOrder: -1}
				if beforeID, ok := inheritedInsertBefore[item.EntryID]; ok && beforeID != 0 {
					idx := findLiveItemIndex(live, beforeID)
					if idx < 0 {
						live = append(live, node)
					} else {
						live = slices.Insert(live, idx, node)
					}
				} else {
					live = append(live, node)
				}
			}
			// Place attached items at the end of their parent kanji's contiguous child block.
			for _, item := range toInsert {
				parentID, isAttached := parentByEntryID[item.EntryID]
				if !isAttached {
					continue
				}
				insertIdx := findParentBlockEnd(live, parentID)
				live = slices.Insert(live, insertIdx, liveDeckItem{
					entryID:   item.EntryID,
					parentID:  sql.NullInt64{Int64: parentID, Valid: true},
					sortOrder: -1,
				})
			}

			if err := applyLiveDeckOrder(ctx, q, res.target.ID, live, nextTempSort, nowUnix); err != nil {
				return err
			}
			for i, li := range live {
				posByEntryID[li.entryID] = i
			}
		}

		type insertedRecord struct {
			entryID          int64
			parentEntryID    *string
			parentRole       *ParentRole
			position         int
			addedAsComponent bool
		}
		inserted := make([]insertedRecord, 0, len(toInsert))
		for _, item := range toInsert {
			var pPtr *string
			var rPtr *ParentRole
			if pPub, ok := parentPubByEntryID[item.EntryID]; ok {
				p := pPub
				pPtr = &p
				if r, rOK := parentRoleByEntryID[item.EntryID]; rOK && r != "" {
					rv := r
					rPtr = &rv
				}
			}
			inserted = append(inserted, insertedRecord{
				entryID:          item.EntryID,
				parentEntryID:    pPtr,
				parentRole:       rPtr,
				position:         posByEntryID[item.EntryID],
				addedAsComponent: item.AddedAsComponent,
			})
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
				ParentEntryID:    ins.parentEntryID,
				ParentRole:       ins.parentRole,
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
		slog.Int("attached_count", attachedCount),
		slog.Int("kanji_anchor_defaulted_count", anchorDefaultedCount),
		slog.Int("skipped_present_count", len(result.SkippedAlreadyPresent)),
		slog.Int("skipped_earlier_items_count", len(result.SkippedCoveredByEarlierItems)),
		slog.Int("suppressed_equivalent_radicals_count", suppressedEquivalentCount),
	)
	return result, nil
}

// PreviewComponents runs a read-only dry-run of component expansion for a batch of entries
// sharing the exact pipeline as AddItems (resolveSubmittedEntries -> expandComponentClosure ->
// existingSet -> isSuppressedByExistingKanji -> loadEarlierTreeCoverage) with zero DB mutation.
func (s *Service) PreviewComponents(ctx context.Context, actor authz.Principal, collectionID string, input PreviewComponentsInput) (PreviewComponentsResult, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return PreviewComponentsResult{}, err
	}
	if !publicid.IsValid(collectionID) {
		return PreviewComponentsResult{}, ErrInvalidID
	}

	rq := s.db.ReadQueries()
	res, err := resolveCollectionAccess(ctx, rq, actor, collectionID)
	if err != nil {
		return PreviewComponentsResult{}, err
	}
	if err := authz.CanEditCollection(actor, res.access); err != nil {
		return PreviewComponentsResult{}, err
	}

	normIn, issues := validatePreviewComponentsInput(input, res.effective)
	if len(issues) > 0 {
		return PreviewComponentsResult{}, &ValidationError{Issues: issues}
	}

	submitted, missingIssues, err := resolveSubmittedEntries(ctx, rq, normIn.entries)
	if err != nil {
		return PreviewComponentsResult{}, err
	}
	if len(missingIssues) > 0 {
		return PreviewComponentsResult{}, &ValidationError{Issues: missingIssues}
	}

	ordered, err := expandComponentClosure(ctx, rq, submitted)
	if err != nil {
		return PreviewComponentsResult{}, err
	}

	existingRows, err := rq.ListCollectionItemEntryIDs(ctx, res.target.ID)
	if err != nil {
		return PreviewComponentsResult{}, fmt.Errorf("collections: list existing item ids for preview: %w", err)
	}
	existingSet := make(map[int64]bool, len(existingRows))
	existingPubByID := make(map[int64]string, len(existingRows))
	existingKindByID := make(map[int64]EntryKind, len(existingRows))
	existingParentByID := make(map[int64]sql.NullInt64, len(existingRows))
	for _, er := range existingRows {
		existingSet[er.EntryID] = true
		existingPubByID[er.EntryID] = er.EntryPublicID
		existingKindByID[er.EntryID] = EntryKind(er.EntryKind)
		existingParentByID[er.EntryID] = er.ParentEntryID
	}

	coveredBy, err := loadEarlierTreeCoverage(ctx, rq, res.target.ID, ordered, existingSet, normIn.skipEarlierItems)
	if err != nil {
		return PreviewComponentsResult{}, err
	}

	submittedKindByID := make(map[int64]EntryKind, len(submitted))
	for _, t := range submitted {
		submittedKindByID[t.EntryID] = t.Kind
	}

	type coveredItemPair struct {
		entryID int64
		col     CollectionNavRef
	}
	willInsertTopLevelKanji := make(map[int64]bool)
	var previewCands []expandedCandidate
	skippedAlreadyPresentCount := 0
	var skippedCovered []coveredItemPair

	for _, cand := range ordered {
		if existingSet[cand.EntryID] {
			if cand.AddedAsComponent {
				skippedAlreadyPresentCount++
			}
			continue
		}
		if isSuppressedByExistingKanji(cand, existingSet) {
			continue
		}
		if colRef, covered := coveredBy[cand.EntryID]; covered {
			if cand.AddedAsComponent {
				skippedCovered = append(skippedCovered, coveredItemPair{entryID: cand.EntryID, col: colRef})
			}
			continue
		}
		if !cand.AddedAsComponent {
			if submittedKindByID[cand.EntryID] == EntryKindKanji {
				willInsertTopLevelKanji[cand.EntryID] = true
			}
			continue
		}
		previewCands = append(previewCands, cand)
	}

	summaryIDSet := make(map[int64]struct{}, len(previewCands)*2+len(skippedCovered))
	summaryIDs := make([]int64, 0, len(previewCands)*2+len(skippedCovered))
	addSummaryID := func(id int64) {
		if id == 0 {
			return
		}
		if _, dup := summaryIDSet[id]; dup {
			return
		}
		summaryIDSet[id] = struct{}{}
		summaryIDs = append(summaryIDs, id)
	}
	for _, c := range previewCands {
		addSummaryID(c.EntryID)
		if c.IntroducedByEntryID != 0 {
			addSummaryID(c.IntroducedByEntryID)
		}
	}
	for _, cov := range skippedCovered {
		addSummaryID(cov.entryID)
	}

	summariesByID, err := loadLexiconSummariesByID(ctx, rq, summaryIDs, normIn.locale)
	if err != nil {
		return PreviewComponentsResult{}, err
	}

	components := make([]PreviewComponentItem, 0, len(previewCands))
	for _, c := range previewCands {
		sm := summariesByID[c.EntryID]
		var parentPubPtr *string
		if pid := c.IntroducedByEntryID; pid != 0 && pid != c.EntryID {
			switch {
			case existingSet[pid] && !existingParentByID[pid].Valid && existingKindByID[pid] == EntryKindKanji:
				p := existingPubByID[pid]
				parentPubPtr = &p
			case willInsertTopLevelKanji[pid]:
				if psm, ok := summariesByID[pid]; ok && psm.ID != "" {
					p := psm.ID
					parentPubPtr = &p
				}
			}
		}
		components = append(components, PreviewComponentItem{
			EntryID:       sm.ID,
			Kind:          sm.Kind,
			Character:     sm.Character,
			Slug:          sm.Slug,
			DisplayName:   sm.DisplayName,
			ParentEntryID: parentPubPtr,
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

	return PreviewComponentsResult{
		Components:                   components,
		SkippedAlreadyPresentCount:   skippedAlreadyPresentCount,
		SkippedCoveredByEarlierItems: coveredDTOs,
	}, nil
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
		if _, err := q.DetachCollectionItemChildren(ctx, sqlcgen.DetachCollectionItemChildrenParams{
			UpdatedAt:     nowUnix,
			CollectionID:  sourceRes.target.ID,
			ParentEntryID: sql.NullInt64{Int64: entryRow.ID, Valid: true},
		}); err != nil {
			return fmt.Errorf("collections: detach children on move: %w", err)
		}
		if _, err := q.InsertCollectionItem(ctx, sqlcgen.InsertCollectionItemParams{
			CollectionID:         targetRes.target.ID,
			EntryID:              entryRow.ID,
			ParentEntryID:        sql.NullInt64{},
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
		moved, err = loadCollectionItemByEntry(ctx, q, targetRes.target.ID, entryRow, effectiveLoc, targetRes.effective.PrimaryLocale, targetRes.effective.EnabledLocales)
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

// PatchItem updates a collection item's note, parent attachment, and/or position inside its collection.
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
	var parentChanged bool
	err = s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		parentChanged = false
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
				nextNote = ""
			} else {
				cleanNote, nIssues := validateItemNote("note", input.Note)
				issues = append(issues, nIssues...)
				nextNote = cleanNote.MarshalCanonical()
			}
		}
		if input.HasPosition && input.PositionNull {
			issues = append(issues, ValidationIssue{Field: "position", Code: "collection.item.position_invalid"})
		}

		nextParent := itemRow.ParentEntryID
		nextRole := itemRow.ParentRole
		if input.HasParentEntryID {
			if input.ParentEntryIDNull {
				if input.HasParentRole && !input.ParentRoleNull {
					issues = append(issues, ValidationIssue{Field: "parentRole", Code: "collection.item.parent_role_invalid"})
				} else {
					nextParent = sql.NullInt64{}
					nextRole = sql.NullString{}
				}
			} else {
				parentPub := strings.TrimSpace(input.ParentEntryID)
				if !publicid.IsValid(parentPub) {
					issues = append(issues, ValidationIssue{Field: "parentEntryId", Code: "collection.item.invalid_parent_entry_id"})
				} else {
					pRow, pErr := q.GetLexiconEntryByPublicID(ctx, parentPub)
					if pErr != nil {
						if errors.Is(pErr, sql.ErrNoRows) {
							issues = append(issues, ValidationIssue{Field: "parentEntryId", Code: "collection.item.parent_not_in_collection"})
						} else {
							return fmt.Errorf("collections: lookup parent entry: %w", pErr)
						}
					} else {
						switch {
						case pRow.ID == entryRow.ID:
							issues = append(issues, ValidationIssue{Field: "parentEntryId", Code: "collection.item.parent_not_in_collection"})
						case EntryKind(pRow.Kind) != EntryKindKanji:
							issues = append(issues, ValidationIssue{Field: "parentEntryId", Code: "collection.item.parent_must_be_kanji"})
						default:
							parentItemRow, ciErr := q.GetCollectionItem(ctx, sqlcgen.GetCollectionItemParams{
								CollectionID: res.target.ID, EntryID: pRow.ID,
							})
							switch {
							case ciErr != nil && errors.Is(ciErr, sql.ErrNoRows):
								issues = append(issues, ValidationIssue{Field: "parentEntryId", Code: "collection.item.parent_not_in_collection"})
							case ciErr != nil:
								return fmt.Errorf("collections: check parent in collection: %w", ciErr)
							case parentItemRow.ParentEntryID.Valid:
								issues = append(issues, ValidationIssue{Field: "parentEntryId", Code: "collection.item.parent_must_be_top_level"})
							default:
								childCounts, cntErr := q.CountCollectionItemChildrenByParentIDs(ctx, sqlcgen.CountCollectionItemChildrenByParentIDsParams{
									CollectionID:   res.target.ID,
									ParentEntryIds: []sql.NullInt64{{Int64: entryRow.ID, Valid: true}},
								})
								if cntErr != nil {
									return fmt.Errorf("collections: count child items for depth check: %w", cntErr)
								}
								if len(childCounts) > 0 && childCounts[0].ChildCount > 0 {
									issues = append(issues, ValidationIssue{Field: "parentEntryId", Code: "collection.item.parent_has_children"})
								} else {
									childKind := EntryKind(entryRow.Kind)
									roleValid := true
									var role ParentRole
									switch {
									case input.HasParentRole && (input.ParentRoleNull || !input.ParentRole.Valid()):
										issues = append(issues, ValidationIssue{Field: "parentRole", Code: "collection.item.parent_role_invalid"})
										roleValid = false
									case input.HasParentRole:
										role = input.ParentRole
									case childKind == EntryKindVocab:
										role = ParentRoleVocab
									default:
										role = ParentRoleComponent
									}
									if roleValid {
										switch {
										case childKind == EntryKindVocab && role != ParentRoleVocab:
											issues = append(issues, ValidationIssue{Field: "parentRole", Code: "collection.item.parent_role_invalid"})
											roleValid = false
										case childKind != EntryKindVocab && role == ParentRoleVocab:
											issues = append(issues, ValidationIssue{Field: "parentRole", Code: "collection.item.parent_vocab_only"})
											roleValid = false
										case childKind != EntryKindVocab && role != ParentRoleComponent:
											issues = append(issues, ValidationIssue{Field: "parentRole", Code: "collection.item.parent_role_invalid"})
											roleValid = false
										}
									}
									if roleValid {
										if role == ParentRoleVocab {
											vkSets, vkErr := loadVocabKanjiIDSet(ctx, q, []int64{entryRow.ID})
											if vkErr != nil {
												return vkErr
											}
											if !vkSets[entryRow.ID][pRow.ID] {
												issues = append(issues, ValidationIssue{Field: "parentEntryId", Code: "collection.item.parent_kanji_not_in_vocab"})
											} else {
												nextParent = sql.NullInt64{Int64: pRow.ID, Valid: true}
												nextRole = sql.NullString{String: string(role), Valid: true}
											}
										} else {
											var radIDs []int64
											if childKind == EntryKindRadical {
												radIDs = []int64{entryRow.ID}
											}
											validComps, eqKanjiByRad, compErr := loadKanjiValidComponentIDSet(ctx, q, []int64{pRow.ID}, radIDs)
											if compErr != nil {
												return compErr
											}
											if !isValidComponentOfKanji(entryRow.ID, childKind, pRow.ID, validComps, eqKanjiByRad) {
												issues = append(issues, ValidationIssue{Field: "parentEntryId", Code: "collection.item.parent_component_mismatch"})
											} else {
												nextParent = sql.NullInt64{Int64: pRow.ID, Valid: true}
												nextRole = sql.NullString{String: string(role), Valid: true}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		} else if input.HasParentRole {
			if !itemRow.ParentEntryID.Valid {
				if !input.ParentRoleNull {
					issues = append(issues, ValidationIssue{Field: "parentRole", Code: "collection.item.parent_role_invalid"})
				}
			} else {
				if input.ParentRoleNull || !input.ParentRole.Valid() {
					issues = append(issues, ValidationIssue{Field: "parentRole", Code: "collection.item.parent_role_invalid"})
				} else {
					childKind := EntryKind(entryRow.Kind)
					switch {
					case childKind == EntryKindVocab && input.ParentRole != ParentRoleVocab:
						issues = append(issues, ValidationIssue{Field: "parentRole", Code: "collection.item.parent_role_invalid"})
					case childKind != EntryKindVocab && input.ParentRole == ParentRoleVocab:
						issues = append(issues, ValidationIssue{Field: "parentRole", Code: "collection.item.parent_vocab_only"})
					case childKind != EntryKindVocab && input.ParentRole != ParentRoleComponent:
						issues = append(issues, ValidationIssue{Field: "parentRole", Code: "collection.item.parent_role_invalid"})
					default:
						nextRole = sql.NullString{String: string(input.ParentRole), Valid: true}
					}
				}
			}
		}

		if len(issues) > 0 {
			return &ValidationError{Issues: issues}
		}

		parentChanged = itemRow.ParentEntryID != nextParent || itemRow.ParentRole != nextRole
		nowUnix := s.nowFn().UTC().Unix()

		if parentChanged || input.HasPosition {
			existingRows, err := q.ListCollectionItemEntryIDs(ctx, res.target.ID)
			if err != nil {
				return fmt.Errorf("collections: list items for patch: %w", err)
			}
			live := make([]liveDeckItem, 0, len(existingRows))
			maxSort := int64(-1)
			for _, er := range existingRows {
				live = append(live, liveDeckItem{
					entryID:   er.EntryID,
					parentID:  er.ParentEntryID,
					sortOrder: er.SortOrder,
				})
				if er.SortOrder > maxSort {
					maxSort = er.SortOrder
				}
			}

			if input.HasPosition && (input.Position < 0 || input.Position >= len(live)) {
				return &ValidationError{
					Issues: []ValidationIssue{{
						Field:  "position",
						Code:   "collection.item.position_invalid",
						Params: map[string]any{"min": 0, "max": max(0, len(live)-1)},
					}},
				}
			}

			nextLive, posErr := computePatchedLiveOrder(live, entryRow.ID, itemRow.ParentEntryID, nextParent, input.HasPosition, input.Position)
			if posErr != nil {
				return posErr
			}

			if parentChanged {
				if _, err := q.UpdateCollectionItemParent(ctx, sqlcgen.UpdateCollectionItemParentParams{
					ParentEntryID: nextParent,
					ParentRole:    nextRole,
					UpdatedAt:     nowUnix,
					CollectionID:  res.target.ID,
					EntryID:       entryRow.ID,
				}); err != nil {
					return fmt.Errorf("collections: update item parent: %w", err)
				}
			}

			if err := applyLiveDeckOrder(ctx, q, res.target.ID, nextLive, maxSort+1, nowUnix); err != nil {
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

		if input.HasNote || input.HasPosition || parentChanged {
			if err := touchAncestorsUpdatedAt(ctx, q, res.chain, nowUnix); err != nil {
				return err
			}
		}

		effectiveLoc := entryoverlay.ResolveActiveDeckLocale(loc, res.effective.EnabledLocales, res.effective.PrimaryLocale)
		out, err = loadCollectionItemByEntry(ctx, q, res.target.ID, entryRow, effectiveLoc, res.effective.PrimaryLocale, res.effective.EnabledLocales)
		return err
	})
	if err != nil {
		return CollectionItem{}, err
	}

	if input.HasNote || input.HasPosition || parentChanged {
		s.logger.InfoContext(ctx, "collection item updated",
			slog.String("collection_id", collectionID),
			slog.String("entry_id", entryID),
			slog.Bool("parent_changed", parentChanged),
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
			Note:                 validated.Note.MarshalCanonical(),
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
			if mode != entryoverlay.SelectionAllExceptHidden || tr.MeaningMnemonic != nil || tr.ReadingMnemonic != nil {
				if err := q.UpsertCollectionItemOverlayTranslation(ctx, sqlcgen.UpsertCollectionItemOverlayTranslationParams{
					CollectionID:         res.target.ID,
					EntryID:              entryRow.ID,
					Locale:               loc,
					MeaningSelectionMode: string(mode),
					MeaningMnemonic:      tr.MeaningMnemonic.MarshalCanonical(),
					ReadingMnemonic:      tr.ReadingMnemonic.MarshalCanonical(),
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

// PatchItemOverlay partially updates a deck item's reading overlay and/or note inside WriteTx.
// Omitted fields are preserved untouched — including enabled and dormant translations, synonyms,
// meaning rules, customReadings, and nanori reading rules when not supplied.
func (s *Service) PatchItemOverlay(
	ctx context.Context,
	actor authz.Principal,
	collectionID string,
	entryID string,
	input PatchItemOverlayInput,
) (entryoverlay.DeckOverlay, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return entryoverlay.DeckOverlay{}, err
	}
	if !publicid.IsValid(collectionID) || !publicid.IsValid(entryID) {
		return entryoverlay.DeckOverlay{}, ErrInvalidID
	}

	var (
		validated          entryoverlay.DeckOverlay
		readingModeChanged bool
		mutated            bool
	)
	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		readingModeChanged = false
		mutated = false
		res, err := resolveCollectionAccess(ctx, q, actor, collectionID)
		if err != nil {
			return err
		}
		if err := authz.CanEditCollection(actor, res.access); err != nil {
			return err
		}

		var nullIssues []ValidationIssue
		if input.HasReadingSelectionMode && input.ReadingSelectionModeNull {
			nullIssues = append(nullIssues, ValidationIssue{Field: "readingSelectionMode", Code: "validation.not_null"})
		}
		if input.HasReadingRules && input.ReadingRulesNull {
			nullIssues = append(nullIssues, ValidationIssue{Field: "readingRules", Code: "validation.not_null"})
		}
		if input.HasCustomReadings && input.CustomReadingsNull {
			nullIssues = append(nullIssues, ValidationIssue{Field: "customReadings", Code: "validation.not_null"})
		}
		if len(nullIssues) > 0 {
			return &ValidationError{Issues: nullIssues}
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

		current, err := loadDeckOverlay(ctx, q, res.target.ID, itemRow, res.effective.EnabledLocales)
		if err != nil {
			return err
		}

		merged := current
		if input.HasReadingSelectionMode {
			readingModeChanged = current.ReadingSelectionMode != input.ReadingSelectionMode
			merged.ReadingSelectionMode = input.ReadingSelectionMode
		}
		if input.HasReadingRules {
			merged.ReadingRules = input.ReadingRules
		}
		if input.HasCustomReadings {
			merged.CustomReadings = input.CustomReadings
		}
		if input.HasNote {
			if input.NoteNull {
				merged.Note = nil
			} else {
				merged.Note = input.Note
			}
		}

		mutated = input.HasReadingSelectionMode || input.HasReadingRules || input.HasCustomReadings || input.HasNote
		if !mutated {
			validated = current
			return nil
		}

		canonical, err := loadCanonicalEntryForOverlay(ctx, q, entryRow)
		if err != nil {
			return err
		}

		var valErr error
		validated, valErr = entryoverlay.NormalizeAndValidateDeck(merged, canonical, res.effective.EnabledLocales)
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
		if input.HasNote || input.HasReadingSelectionMode {
			if _, err := q.UpdateCollectionItemOverlay(ctx, sqlcgen.UpdateCollectionItemOverlayParams{
				Note:                 validated.Note.MarshalCanonical(),
				ReadingSelectionMode: string(validated.ReadingSelectionMode),
				UpdatedAt:            nowUnix,
				CollectionID:         res.target.ID,
				EntryID:              entryRow.ID,
			}); err != nil {
				return fmt.Errorf("collections: patch collection item overlay: %w", err)
			}
		}
		if input.HasReadingRules {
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
		}
		if input.HasCustomReadings {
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
		}
		return touchAncestorsUpdatedAt(ctx, q, res.chain, nowUnix)
	})
	if err != nil {
		return entryoverlay.DeckOverlay{}, err
	}

	if mutated {
		s.logger.InfoContext(ctx, "collection item overlay patched",
			slog.String("collection_id", collectionID),
			slog.String("entry_id", entryID),
			slog.Bool("reading_mode_changed", readingModeChanged),
			slog.Bool("reading_rules_set", input.HasReadingRules),
			slog.Bool("custom_readings_set", input.HasCustomReadings),
			slog.Bool("note_set", input.HasNote),
		)
	}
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

	parentEntryID, err := lookupParentEntryPublicID(ctx, rq, itemRow.ParentEntryID)
	if err != nil {
		return EffectiveCollectionItem{}, err
	}

	return EffectiveCollectionItem{
		Entry:          summaries[entryRow.ID],
		ParentEntryID:  parentEntryID,
		ParentRole:     nullParentRolePtr(itemRow.ParentRole),
		EnabledLocales: res.effective.EnabledLocales,
		PrimaryLocale:  res.effective.PrimaryLocale,
		Resolved:       resolved,
		DeckOverlay:    deckOverlay,
		VocabSenses:    vocabSenses,
	}, nil
}

// RemoveItem removes an entry from a collection, non-destructively detaching any attached
// child vocab rows to top-level first, and compacts remaining sort orders.
func (s *Service) RemoveItem(ctx context.Context, actor authz.Principal, collectionID, entryID string) error {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return err
	}
	if !publicid.IsValid(collectionID) || !publicid.IsValid(entryID) {
		return ErrInvalidID
	}

	var detachedCount int64
	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		detachedCount = 0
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

		nowUnix := s.nowFn().UTC().Unix()
		detached, err := q.DetachCollectionItemChildren(ctx, sqlcgen.DetachCollectionItemChildrenParams{
			UpdatedAt:     nowUnix,
			CollectionID:  res.target.ID,
			ParentEntryID: sql.NullInt64{Int64: entryRow.ID, Valid: true},
		})
		if err != nil {
			return fmt.Errorf("collections: detach child items: %w", err)
		}
		detachedCount = detached

		affected, err := q.DeleteCollectionItem(ctx, sqlcgen.DeleteCollectionItemParams{
			CollectionID: res.target.ID, EntryID: entryRow.ID,
		})
		if err != nil {
			return fmt.Errorf("collections: delete collection item: %w", err)
		}
		if affected == 0 {
			return ErrItemNotFound
		}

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
		slog.Int64("detached_children_count", detachedCount),
	)
	return nil
}

// ReorderItems atomically reorders all items in a collection to match entryIDs,
// enforcing that attached vocab items stay contiguous immediately beneath their parent kanji.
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

		existingRows, err := q.ListCollectionItemEntryIDs(ctx, res.target.ID)
		if err != nil {
			return fmt.Errorf("collections: list items for reorder: %w", err)
		}
		if err := validateContiguousGroupOrder(existingRows, entryIDs); err != nil {
			return err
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
			HasExplicitParent: e.parentEntryID != "",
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
	primaryLocale string,
	enabledLocales []string,
) ([]CollectionItem, error) {
	if len(rows) == 0 {
		return make([]CollectionItem, 0), nil
	}

	allIDs := make([]int64, 0, len(rows))
	kanjiIDs := make([]int64, 0, len(rows))
	radicalIDs := make([]int64, 0, len(rows))
	vocabIDs := make([]int64, 0, len(rows))
	for _, r := range rows {
		allIDs = append(allIDs, r.EntryID)
		switch EntryKind(r.EntryKind) {
		case EntryKindKanji:
			kanjiIDs = append(kanjiIDs, r.EntryID)
		case EntryKindRadical:
			radicalIDs = append(radicalIDs, r.EntryID)
		case EntryKindVocab:
			vocabIDs = append(vocabIDs, r.EntryID)
		}
	}

	meaningsByID, kanjiCanonicalMeaningsByID, readingsByID, err := loadKanjiMeaningsAndReadingsByID(ctx, q, kanjiIDs, locale)
	if err != nil {
		return nil, err
	}
	radicalMeaningsByID, radicalCanonicalMeaningsByID, err := loadRadicalMeaningsByID(ctx, q, radicalIDs, locale)
	if err != nil {
		return nil, err
	}
	vocabMetaByID, vocabCanonicalMeaningsByID, vocabReadingsByID, vocabKanjiIDsByID, err := loadVocabOverlayDataByID(ctx, q, vocabIDs, locale)
	if err != nil {
		return nil, err
	}

	rrByID := make(map[int64][]entryoverlay.ReadingKey, len(rows))
	crByID := make(map[int64][]entryoverlay.CustomReading, len(rows))
	trOverlayByID := make(map[int64]map[string]entryoverlay.DeckLocaleOverlay, len(rows))
	enabledSet := make(map[string]bool, len(enabledLocales))
	for _, loc := range enabledLocales {
		enabledSet[loc] = true
	}
	includeLocale := func(loc string) bool {
		return len(enabledSet) == 0 || enabledSet[loc]
	}
	getOrInitTr := func(entryID int64, loc string) entryoverlay.DeckLocaleOverlay {
		byLoc := trOverlayByID[entryID]
		if byLoc == nil {
			byLoc = make(map[string]entryoverlay.DeckLocaleOverlay, 2)
			trOverlayByID[entryID] = byLoc
		}
		tr, ok := byLoc[loc]
		if !ok {
			tr = entryoverlay.DeckLocaleOverlay{
				MeaningSelectionMode: entryoverlay.SelectionAllExceptHidden,
				MeaningRules:         make([]string, 0),
				Synonyms:             make([]string, 0),
			}
		}
		return tr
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
			if !includeLocale(tr.Locale) {
				continue
			}
			mm, err := richtext.ParseStored(tr.MeaningMnemonic)
			if err != nil {
				return nil, fmt.Errorf("collections: parse item overlay meaning mnemonic: %w", err)
			}
			rm, err := richtext.ParseStored(tr.ReadingMnemonic)
			if err != nil {
				return nil, fmt.Errorf("collections: parse item overlay reading mnemonic: %w", err)
			}
			locTr := getOrInitTr(tr.EntryID, tr.Locale)
			locTr.MeaningSelectionMode = entryoverlay.SelectionMode(tr.MeaningSelectionMode)
			locTr.MeaningMnemonic = mm
			locTr.ReadingMnemonic = rm
			trOverlayByID[tr.EntryID][tr.Locale] = locTr
			if mm != nil || rm != nil {
				hasEnabledMnemonic[tr.EntryID] = true
				hasEnabledTrOverlay[tr.EntryID] = true
			}
			if tr.MeaningSelectionMode != string(entryoverlay.SelectionAllExceptHidden) {
				hasEnabledTrOverlay[tr.EntryID] = true
			}
		}

		mrRows, err := q.ListCollectionItemOverlayMeaningRulesByEntryIDs(ctx, sqlcgen.ListCollectionItemOverlayMeaningRulesByEntryIDsParams{
			CollectionID: collectionID,
			EntryIds:     chunk,
		})
		if err != nil {
			return nil, fmt.Errorf("collections: batch list item overlay meaning rules: %w", err)
		}
		for _, mr := range mrRows {
			if !includeLocale(mr.Locale) {
				continue
			}
			locTr := getOrInitTr(mr.EntryID, mr.Locale)
			locTr.MeaningRules = append(locTr.MeaningRules, mr.MeaningNorm)
			trOverlayByID[mr.EntryID][mr.Locale] = locTr
		}

		synRows, err := q.ListCollectionItemOverlaySynonymsByEntryIDs(ctx, sqlcgen.ListCollectionItemOverlaySynonymsByEntryIDsParams{
			CollectionID: collectionID,
			EntryIds:     chunk,
		})
		if err != nil {
			return nil, fmt.Errorf("collections: batch list item overlay synonyms: %w", err)
		}
		for _, syn := range synRows {
			if !includeLocale(syn.Locale) {
				continue
			}
			locTr := getOrInitTr(syn.EntryID, syn.Locale)
			locTr.Synonyms = append(locTr.Synonyms, syn.Synonym)
			trOverlayByID[syn.EntryID][syn.Locale] = locTr
		}
	}

	items := make([]CollectionItem, 0, len(rows))
	for _, r := range rows {
		kind := EntryKind(r.EntryKind)
		var entry LexiconEntrySummary
		var activeReadingCount, totalReadingCount int
		var effectiveDisplayName string
		var effectiveMeanings []string
		activeReadings := make([]entryoverlay.EffectiveReading, 0)
		customReadings := crByID[r.EntryID]
		if customReadings == nil {
			customReadings = make([]entryoverlay.CustomReading, 0)
		}
		deckOverlay := entryoverlay.DeckOverlay{
			ReadingSelectionMode: entryoverlay.SelectionMode(r.ReadingSelectionMode),
			ReadingRules:         rrByID[r.EntryID],
			CustomReadings:       customReadings,
			Translations:         trOverlayByID[r.EntryID],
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
			meanings := radicalMeaningsByID[r.EntryID]
			if meanings == nil {
				meanings = make([]KanjiMeaning, 0)
			}
			entry = LexiconEntrySummary{
				ID:           r.EntryPublicID,
				Kind:         EntryKindRadical,
				Character:    nullStringPtr(r.RadicalCharacter),
				Slug:         nullStringPtr(r.RadicalSlug),
				DisplayName:  displayName,
				StrokeCount:  strokeCount,
				Meanings:     meanings,
				Readings:     make([]KanjiReading, 0),
				JapaneseName: nullStringPtr(r.RadicalJapaneseName),
				KangxiNumber: nullIntPtr(r.RadicalKangxiNumber),
				Positions:    positions,
			}
			effectiveDisplayName, effectiveMeanings = resolveDeckMeaningSummary(
				entryoverlay.EntryKindRadical,
				radicalCanonicalMeaningsByID[r.EntryID],
				&deckOverlay,
				locale,
				primaryLocale,
				enabledLocales,
			)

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
			kanjiIDs := vocabKanjiIDsByID[r.EntryID]
			if kanjiIDs == nil {
				kanjiIDs = make([]string, 0)
			}
			meanings := meta.meanings
			if meanings == nil {
				meanings = make([]KanjiMeaning, 0)
			}
			entry = LexiconEntrySummary{
				ID:          r.EntryPublicID,
				Kind:        EntryKindVocab,
				DisplayName: displayName,
				JLPTLevel:   nullIntPtr(r.VocabJlptLevel),
				Meanings:    meanings,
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
					KanjiIDs:       kanjiIDs,
				},
			}
			activeReadings, activeReadingCount, totalReadingCount = resolveDeckReadingSummary(entryoverlay.EntryKindVocab, readings, &deckOverlay)
			effectiveDisplayName, effectiveMeanings = resolveDeckMeaningSummary(
				entryoverlay.EntryKindVocab,
				vocabCanonicalMeaningsByID[r.EntryID],
				&deckOverlay,
				locale,
				primaryLocale,
				enabledLocales,
			)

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
			activeReadings, activeReadingCount, totalReadingCount = resolveDeckReadingSummary(entryoverlay.EntryKindKanji, readings, &deckOverlay)
			effectiveDisplayName, effectiveMeanings = resolveDeckMeaningSummary(
				entryoverlay.EntryKindKanji,
				kanjiCanonicalMeaningsByID[r.EntryID],
				&deckOverlay,
				locale,
				primaryLocale,
				enabledLocales,
			)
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

		noteDoc, err := richtext.ParseStored(r.Note)
		if err != nil {
			return nil, fmt.Errorf("collections: parse item note: %w", err)
		}
		items = append(items, CollectionItem{
			Entry:         entry,
			ParentEntryID: nullStringPtr(r.ParentEntryPublicID),
			ParentRole:    nullParentRolePtr(r.ParentRole),
			Note:          noteDoc,
			Position:      int(r.SortOrder),
			OverlaySummary: ItemOverlaySummary{
				HasOverlay:           hasOverlay,
				EffectiveDisplayName: effectiveDisplayName,
				EffectiveMeanings:    effectiveMeanings,
				ReadingSelectionMode: entryoverlay.SelectionMode(r.ReadingSelectionMode),
				ActiveReadingCount:   activeReadingCount,
				TotalReadingCount:    totalReadingCount,
				ActiveReadings:       activeReadings,
				CustomReadings:       customReadings,
				HasNote:              hasNote,
				HasMnemonic:          hasMnemonic,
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
	primaryLocale string,
	enabledLocales []string,
) (CollectionItem, error) {
	itemRow, err := q.GetCollectionItem(ctx, sqlcgen.GetCollectionItemParams{
		CollectionID: collectionID, EntryID: entryRow.ID,
	})
	if err != nil {
		return CollectionItem{}, fmt.Errorf("collections: reload collection item: %w", err)
	}
	summaries, canonicalMeaningsByID, err := loadLexiconSummariesAndCanonicalMeaningsByID(ctx, q, []int64{entryRow.ID}, locale)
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
	effectiveDisplayName, effectiveMeanings := resolveDeckMeaningSummary(
		entryoverlay.EntryKind(summary.Kind),
		canonicalMeaningsByID[entryRow.ID],
		&deckOverlay,
		locale,
		primaryLocale,
		enabledLocales,
	)

	parentEntryID, err := lookupParentEntryPublicID(ctx, q, itemRow.ParentEntryID)
	if err != nil {
		return CollectionItem{}, err
	}

	return CollectionItem{
		Entry:         summary,
		ParentEntryID: parentEntryID,
		ParentRole:    nullParentRolePtr(itemRow.ParentRole),
		Note:          deckOverlay.Note,
		Position:      int(itemRow.SortOrder),
		OverlaySummary: ItemOverlaySummary{
			HasOverlay:           !deckOverlay.IsEmpty(enabledLocales...),
			EffectiveDisplayName: effectiveDisplayName,
			EffectiveMeanings:    effectiveMeanings,
			ReadingSelectionMode: entryoverlay.SelectionMode(itemRow.ReadingSelectionMode),
			ActiveReadingCount:   activeReadingCount,
			TotalReadingCount:    totalReadingCount,
			ActiveReadings:       activeReadings,
			CustomReadings:       deckOverlay.CustomReadings,
			HasNote:              deckOverlay.Note != nil,
			HasMnemonic:          deckOverlay.HasMnemonic(enabledLocales),
		},
		CreatedAt: time.Unix(itemRow.CreatedAt, 0).UTC(),
		UpdatedAt: time.Unix(itemRow.UpdatedAt, 0).UTC(),
	}, nil
}

const maxEffectiveDisplayMeanings = 4

func resolveDeckMeaningSummary(
	kind entryoverlay.EntryKind,
	canonicalMeanings []entryoverlay.CanonicalMeaning,
	deckOverlay *entryoverlay.DeckOverlay,
	locale, primaryLocale string,
	enabledLocales []string,
) (string, []string) {
	resolved := entryoverlay.ResolveDeck(
		entryoverlay.CanonicalEntry{Kind: kind, Meanings: canonicalMeanings},
		deckOverlay,
		locale,
		primaryLocale,
		enabledLocales,
	)
	return entryoverlay.PrimaryDisplayMeaning(resolved.Meanings),
		entryoverlay.ConciseDisplayMeanings(kind, resolved.Meanings, maxEffectiveDisplayMeanings)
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
		mm, err := richtext.ParseStored(r.MeaningMnemonic)
		if err != nil {
			return entryoverlay.DeckOverlay{}, fmt.Errorf("collections: parse overlay meaning mnemonic: %w", err)
		}
		rm, err := richtext.ParseStored(r.ReadingMnemonic)
		if err != nil {
			return entryoverlay.DeckOverlay{}, fmt.Errorf("collections: parse overlay reading mnemonic: %w", err)
		}
		tr := getOrInit(r.Locale)
		tr.MeaningSelectionMode = entryoverlay.SelectionMode(r.MeaningSelectionMode)
		tr.MeaningMnemonic = mm
		tr.ReadingMnemonic = rm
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

	noteDoc, err := richtext.ParseStored(itemRow.Note)
	if err != nil {
		return entryoverlay.DeckOverlay{}, fmt.Errorf("collections: parse item overlay note: %w", err)
	}
	return entryoverlay.DeckOverlay{
		ReadingSelectionMode: entryoverlay.SelectionMode(itemRow.ReadingSelectionMode),
		ReadingRules:         readingRules,
		CustomReadings:       customReadings,
		Note:                 noteDoc,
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
		mmByLoc := make(map[string]*richtext.Document, len(trRows))
		for i, tr := range trRows {
			mm, err := richtext.ParseStored(tr.Mnemonic)
			if err != nil {
				return entryoverlay.CanonicalEntry{}, fmt.Errorf("collections: parse radical mnemonic: %w", err)
			}
			if mm != nil {
				mmByLoc[tr.Locale] = mm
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
		mmByLoc := make(map[string]*richtext.Document, len(trRows))
		rmByLoc := make(map[string]*richtext.Document, len(trRows))
		for _, tr := range trRows {
			mm, err := richtext.ParseStored(tr.MeaningMnemonic)
			if err != nil {
				return entryoverlay.CanonicalEntry{}, fmt.Errorf("collections: parse vocab meaning mnemonic: %w", err)
			}
			rm, err := richtext.ParseStored(tr.ReadingMnemonic)
			if err != nil {
				return entryoverlay.CanonicalEntry{}, fmt.Errorf("collections: parse vocab reading mnemonic: %w", err)
			}
			if mm != nil {
				mmByLoc[tr.Locale] = mm
			}
			if rm != nil {
				rmByLoc[tr.Locale] = rm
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
		mmByLoc := make(map[string]*richtext.Document, len(trRows))
		rmByLoc := make(map[string]*richtext.Document, len(trRows))
		for _, tr := range trRows {
			mm, err := richtext.ParseStored(tr.MeaningMnemonic)
			if err != nil {
				return entryoverlay.CanonicalEntry{}, fmt.Errorf("collections: parse kanji meaning mnemonic: %w", err)
			}
			rm, err := richtext.ParseStored(tr.ReadingMnemonic)
			if err != nil {
				return entryoverlay.CanonicalEntry{}, fmt.Errorf("collections: parse kanji reading mnemonic: %w", err)
			}
			if mm != nil {
				mmByLoc[tr.Locale] = mm
			}
			if rm != nil {
				rmByLoc[tr.Locale] = rm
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
	summaries, _, err := loadLexiconSummariesAndCanonicalMeaningsByID(ctx, q, entryIDs, locale)
	return summaries, err
}

func loadLexiconSummariesAndCanonicalMeaningsByID(
	ctx context.Context,
	q *sqlcgen.Queries,
	entryIDs []int64,
	locale string,
) (map[int64]LexiconEntrySummary, map[int64][]entryoverlay.CanonicalMeaning, error) {
	if len(entryIDs) == 0 {
		return make(map[int64]LexiconEntrySummary), make(map[int64][]entryoverlay.CanonicalMeaning), nil
	}
	var rows []sqlcgen.ListLexiconEntrySummariesByIDsRow
	for chunk := range slices.Chunk(entryIDs, sqlChunkSize) {
		cRows, err := q.ListLexiconEntrySummariesByIDs(ctx, chunk)
		if err != nil {
			return nil, nil, fmt.Errorf("collections: batch list lexicon summaries: %w", err)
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

	meaningsByID, kanjiCanonicalByID, readingsByID, err := loadKanjiMeaningsAndReadingsByID(ctx, q, kanjiIDs, locale)
	if err != nil {
		return nil, nil, err
	}
	radicalMeaningsByID, radicalCanonicalByID, err := loadRadicalMeaningsByID(ctx, q, radicalIDs, locale)
	if err != nil {
		return nil, nil, err
	}
	vocabMetaByID, vocabCanonicalByID, vocabReadingsByID, vocabKanjiIDsByID, err := loadVocabOverlayDataByID(ctx, q, vocabIDs, locale)
	if err != nil {
		return nil, nil, err
	}

	positionsByID := make(map[int64][]string, len(radicalIDs))
	for chunk := range slices.Chunk(radicalIDs, sqlChunkSize) {
		posRows, err := q.ListRadicalPositionsByIDs(ctx, chunk)
		if err != nil {
			return nil, nil, fmt.Errorf("collections: batch list radical positions: %w", err)
		}
		for _, pr := range posRows {
			positionsByID[pr.RadicalID] = append(positionsByID[pr.RadicalID], pr.Position)
		}
	}

	out := make(map[int64]LexiconEntrySummary, len(rows))
	canonicalByID := make(map[int64][]entryoverlay.CanonicalMeaning, len(rows))
	for _, r := range rows {
		kind := EntryKind(r.Kind)
		switch kind {
		case EntryKindRadical:
			canonicalByID[r.ID] = radicalCanonicalByID[r.ID]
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
			meanings := radicalMeaningsByID[r.ID]
			if meanings == nil {
				meanings = make([]KanjiMeaning, 0)
			}
			out[r.ID] = LexiconEntrySummary{
				ID:           r.PublicID,
				Kind:         EntryKindRadical,
				Character:    nullStringPtr(r.RadicalCharacter),
				Slug:         nullStringPtr(r.RadicalSlug),
				DisplayName:  displayName,
				StrokeCount:  strokeCount,
				Meanings:     meanings,
				Readings:     make([]KanjiReading, 0),
				JapaneseName: nullStringPtr(r.RadicalJapaneseName),
				KangxiNumber: nullIntPtr(r.RadicalKangxiNumber),
				Positions:    positions,
			}

		case EntryKindVocab:
			canonicalByID[r.ID] = vocabCanonicalByID[r.ID]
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
			kanjiIDs := vocabKanjiIDsByID[r.ID]
			if kanjiIDs == nil {
				kanjiIDs = make([]string, 0)
			}
			meanings := meta.meanings
			if meanings == nil {
				meanings = make([]KanjiMeaning, 0)
			}
			out[r.ID] = LexiconEntrySummary{
				ID:          r.PublicID,
				Kind:        EntryKindVocab,
				DisplayName: displayName,
				JLPTLevel:   nullIntPtr(r.VocabJlptLevel),
				Meanings:    meanings,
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
					KanjiIDs:       kanjiIDs,
				},
			}

		default:
			canonicalByID[r.ID] = kanjiCanonicalByID[r.ID]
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
	return out, canonicalByID, nil
}

type vocabOverlayMeta struct {
	primaryGlosses []string
	pos            []string
	meanings       []KanjiMeaning
}

func loadVocabOverlayDataByID(
	ctx context.Context,
	q *sqlcgen.Queries,
	vocabIDs []int64,
	locale string,
) (map[int64]vocabOverlayMeta, map[int64][]entryoverlay.CanonicalMeaning, map[int64][]KanjiReading, map[int64][]string, error) {
	metaByID := make(map[int64]vocabOverlayMeta, len(vocabIDs))
	canonicalByID := make(map[int64][]entryoverlay.CanonicalMeaning, len(vocabIDs))
	readingsByID := make(map[int64][]KanjiReading, len(vocabIDs))
	kanjiIDsByID := make(map[int64][]string, len(vocabIDs))
	if len(vocabIDs) == 0 {
		return metaByID, canonicalByID, readingsByID, kanjiIDsByID, nil
	}

	usuallyKanaByID := make(map[int64]bool, len(vocabIDs))
	glossByID := make(map[int64][]sqlcgen.ListVocabSenseGlossesByVocabIDsRow, len(vocabIDs))
	posByID := make(map[int64][]string, len(vocabIDs))

	for chunk := range slices.Chunk(vocabIDs, sqlChunkSize) {
		vRows, err := q.ListVocabByIDs(ctx, chunk)
		if err != nil {
			return nil, nil, nil, nil, fmt.Errorf("collections: batch list vocab rows: %w", err)
		}
		for _, vr := range vRows {
			usuallyKanaByID[vr.ID] = vr.UsuallyKana != 0
		}
		rRows, err := q.ListVocabReadingsByVocabIDs(ctx, chunk)
		if err != nil {
			return nil, nil, nil, nil, fmt.Errorf("collections: batch list vocab readings: %w", err)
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
			return nil, nil, nil, nil, fmt.Errorf("collections: batch list vocab glosses: %w", err)
		}
		for _, gr := range gRows {
			glossByID[gr.VocabID] = append(glossByID[gr.VocabID], gr)
		}
		tRows, err := q.ListVocabSenseTagsByVocabIDs(ctx, chunk)
		if err != nil {
			return nil, nil, nil, nil, fmt.Errorf("collections: batch list vocab sense tags: %w", err)
		}
		for _, tr := range tRows {
			if tr.TagKind == "pos" && len(posByID[tr.VocabID]) < 4 && !slices.Contains(posByID[tr.VocabID], tr.Code) {
				posByID[tr.VocabID] = append(posByID[tr.VocabID], tr.Code)
			}
		}
		vkRows, err := q.ListVocabKanjiResolvedByVocabIDs(ctx, sqlcgen.ListVocabKanjiResolvedByVocabIDsParams{
			Locale:   locale,
			VocabIds: chunk,
		})
		if err != nil {
			return nil, nil, nil, nil, fmt.Errorf("collections: batch list vocab kanji: %w", err)
		}
		for _, vk := range vkRows {
			if !slices.Contains(kanjiIDsByID[vk.VocabID], vk.KanjiPublicID) {
				kanjiIDsByID[vk.VocabID] = append(kanjiIDsByID[vk.VocabID], vk.KanjiPublicID)
			}
		}
	}

	chain := localeFallbackChain(locale)
	for _, id := range vocabIDs {
		gRows := glossByID[id]
		minSenseByLoc := make(map[string]int64, 4)
		for _, g := range gRows {
			if cur, ok := minSenseByLoc[g.Locale]; !ok || g.SenseSortOrder < cur {
				minSenseByLoc[g.Locale] = g.SenseSortOrder
			}
		}
		canonical := make([]entryoverlay.CanonicalMeaning, 0, len(gRows))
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
			canonical = append(canonical, entryoverlay.CanonicalMeaning{
				Locale:    g.Locale,
				Meaning:   g.Gloss,
				IsPrimary: g.SenseSortOrder == minSenseByLoc[g.Locale] && g.IsExpl == 0,
				SortOrder: len(canonical),
			})
		}
		canonicalByID[id] = canonical

		var meanings []KanjiMeaning
		for _, loc := range chain {
			for _, cm := range canonical {
				if cm.Locale != loc {
					continue
				}
				meanings = append(meanings, KanjiMeaning{
					Text:      cm.Meaning,
					IsPrimary: cm.IsPrimary,
					SortOrder: len(meanings),
				})
			}
			if len(meanings) > 0 {
				break
			}
		}

		var glosses []string
		for _, loc := range chain {
			minNonExpl := -1
			minAny := -1
			for _, g := range gRows {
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
			for _, g := range gRows {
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
			meanings:       meanings,
		}
	}

	return metaByID, canonicalByID, readingsByID, kanjiIDsByID, nil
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
) (map[int64][]KanjiMeaning, map[int64][]entryoverlay.CanonicalMeaning, map[int64][]KanjiReading, error) {
	meaningsByID := make(map[int64][]KanjiMeaning, len(kanjiIDs))
	canonicalByID := make(map[int64][]entryoverlay.CanonicalMeaning, len(kanjiIDs))
	readingsByID := make(map[int64][]KanjiReading, len(kanjiIDs))
	if len(kanjiIDs) == 0 {
		return meaningsByID, canonicalByID, readingsByID, nil
	}

	byIDLocale := make(map[int64]map[string][]KanjiMeaning, len(kanjiIDs))
	for chunk := range slices.Chunk(kanjiIDs, sqlChunkSize) {
		mRows, err := q.ListKanjiMeaningsByKanjiIDs(ctx, chunk)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("collections: batch list kanji meanings: %w", err)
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
			canonicalByID[mr.KanjiID] = append(canonicalByID[mr.KanjiID], entryoverlay.CanonicalMeaning{
				Locale:    mr.Locale,
				Meaning:   mr.Meaning,
				IsPrimary: mr.IsPrimary != 0,
				SortOrder: int(mr.SortOrder),
			})
		}

		rRows, err := q.ListKanjiReadingsByKanjiIDs(ctx, chunk)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("collections: batch list kanji readings: %w", err)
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

	return meaningsByID, canonicalByID, readingsByID, nil
}

func loadRadicalMeaningsByID(
	ctx context.Context,
	q *sqlcgen.Queries,
	radicalIDs []int64,
	locale string,
) (map[int64][]KanjiMeaning, map[int64][]entryoverlay.CanonicalMeaning, error) {
	meaningsByID := make(map[int64][]KanjiMeaning, len(radicalIDs))
	canonicalByID := make(map[int64][]entryoverlay.CanonicalMeaning, len(radicalIDs))
	if len(radicalIDs) == 0 {
		return meaningsByID, canonicalByID, nil
	}

	byIDLocale := make(map[int64]map[string][]KanjiMeaning, len(radicalIDs))
	for chunk := range slices.Chunk(radicalIDs, sqlChunkSize) {
		trRows, err := q.ListRadicalTranslationsByIDs(ctx, chunk)
		if err != nil {
			return nil, nil, fmt.Errorf("collections: batch list radical translations: %w", err)
		}
		for _, tr := range trRows {
			if tr.Name == "" {
				continue
			}
			byLoc := byIDLocale[tr.RadicalID]
			if byLoc == nil {
				byLoc = make(map[string][]KanjiMeaning, 2)
				byIDLocale[tr.RadicalID] = byLoc
			}
			sortOrder := len(byLoc[tr.Locale])
			byLoc[tr.Locale] = append(byLoc[tr.Locale], KanjiMeaning{
				Text:      tr.Name,
				IsPrimary: true,
				SortOrder: sortOrder,
			})
			canonicalByID[tr.RadicalID] = append(canonicalByID[tr.RadicalID], entryoverlay.CanonicalMeaning{
				Locale:    tr.Locale,
				Meaning:   tr.Name,
				IsPrimary: true,
				SortOrder: sortOrder,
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

	return meaningsByID, canonicalByID, nil
}

func localeFallbackChain(locale string) []string {
	if locale != "" && locale != "en" {
		return []string{locale, "en"}
	}
	return []string{"en"}
}

type addItemMeta struct {
	origIndex              int
	parentEntryID          string
	parentRole             ParentRole
	parentInternalID       int64
	insertBeforeInternalID int64
	hasReadingMode         bool
	readingSelectionMode   entryoverlay.SelectionMode
	hasReadingRules        bool
	readingRules           []entryoverlay.ReadingKey
}

func resolveAddItemMeta(
	ctx context.Context,
	q *sqlcgen.Queries,
	entries []normalizedAddItemEntry,
	existingByPubID map[string]int64,
	existingSet map[int64]bool,
	toInsert []expandedCandidate,
	_ map[int64]EntryKind,
) (map[int64]addItemMeta, []ValidationIssue, error) {
	pubSet := make(map[string]struct{}, len(entries)*3)
	pubIDs := make([]string, 0, len(entries)*3)
	addPub := func(id string) {
		if id == "" {
			return
		}
		if _, ok := pubSet[id]; ok {
			return
		}
		pubSet[id] = struct{}{}
		pubIDs = append(pubIDs, id)
	}
	for _, e := range entries {
		addPub(e.entryID)
		addPub(e.parentEntryID)
		addPub(e.insertBeforeEntryID)
	}

	internalByPub := make(map[string]int64, len(pubIDs))
	maps.Copy(internalByPub, existingByPubID)
	var missing []string
	for _, pub := range pubIDs {
		if _, ok := internalByPub[pub]; !ok {
			missing = append(missing, pub)
		}
	}
	if len(missing) > 0 {
		for chunk := range slices.Chunk(missing, sqlChunkSize) {
			rows, err := q.ListLexiconEntriesByPublicIDs(ctx, chunk)
			if err != nil {
				return nil, nil, fmt.Errorf("collections: resolve add-item metadata entries: %w", err)
			}
			for _, r := range rows {
				internalByPub[r.PublicID] = r.ID
			}
		}
	}

	toInsertSet := make(map[int64]bool, len(toInsert))
	for _, item := range toInsert {
		toInsertSet[item.EntryID] = true
	}

	var issues []ValidationIssue
	out := make(map[int64]addItemMeta, len(entries))
	for _, e := range entries {
		entryID := internalByPub[e.entryID]
		if entryID == 0 {
			continue
		}
		var insertBeforeID int64
		if e.insertBeforeEntryID != "" && toInsertSet[entryID] {
			beforeID := internalByPub[e.insertBeforeEntryID]
			if beforeID == 0 || !existingSet[beforeID] {
				issues = append(issues, ValidationIssue{
					Field: fmt.Sprintf("entries[%d].insertBeforeEntryId", e.origIndex),
					Code:  "collection.item.insert_before_not_in_collection",
				})
				continue
			}
			insertBeforeID = beforeID
		}
		if _, exists := out[entryID]; exists {
			continue
		}
		out[entryID] = addItemMeta{
			origIndex:              e.origIndex,
			parentEntryID:          e.parentEntryID,
			parentRole:             e.parentRole,
			parentInternalID:       internalByPub[e.parentEntryID],
			insertBeforeInternalID: insertBeforeID,
			hasReadingMode:         e.hasReadingMode,
			readingSelectionMode:   e.readingSelectionMode,
			hasReadingRules:        e.hasReadingRules,
			readingRules:           e.readingRules,
		}
	}
	return out, issues, nil
}

func loadVocabKanjiIDSet(ctx context.Context, q *sqlcgen.Queries, vocabIDs []int64) (map[int64]map[int64]bool, error) {
	out := make(map[int64]map[int64]bool, len(vocabIDs))
	if len(vocabIDs) == 0 {
		return out, nil
	}
	for chunk := range slices.Chunk(vocabIDs, sqlChunkSize) {
		rows, err := q.ListVocabKanjiResolvedByVocabIDs(ctx, sqlcgen.ListVocabKanjiResolvedByVocabIDsParams{
			Locale:   DefaultLocale,
			VocabIds: chunk,
		})
		if err != nil {
			return nil, fmt.Errorf("collections: list vocab kanji for attach validation: %w", err)
		}
		for _, r := range rows {
			set := out[r.VocabID]
			if set == nil {
				set = make(map[int64]bool, 4)
				out[r.VocabID] = set
			}
			set[r.KanjiID] = true
		}
	}
	return out, nil
}

// loadKanjiValidComponentIDSet resolves the set of valid direct/recursive component IDs
// (via kanji_components up to MaxComponentDepth, Kangxi radicals, and identical-glyph
// radical<->kanji equivalents) for every requested parent kanji ID.
func loadKanjiValidComponentIDSet(
	ctx context.Context,
	q *sqlcgen.Queries,
	parentKanjiIDs []int64,
	extraRadicalIDs []int64,
) (map[int64]map[int64]bool, map[int64]int64, error) {
	validByParent := make(map[int64]map[int64]bool, len(parentKanjiIDs))
	eqKanjiByRad := make(map[int64]int64)
	if len(parentKanjiIDs) == 0 {
		return validByParent, eqKanjiByRad, nil
	}

	uniqueParents := make([]int64, 0, len(parentKanjiIDs))
	seenParent := make(map[int64]struct{}, len(parentKanjiIDs))
	for _, id := range parentKanjiIDs {
		if _, dup := seenParent[id]; dup {
			continue
		}
		seenParent[id] = struct{}{}
		uniqueParents = append(uniqueParents, id)
	}

	type compEdge struct {
		id   int64
		kind EntryKind
	}
	edges := make(map[int64][]compEdge)
	expanded := make(map[int64]bool)
	discoveredRadicals := make(map[int64]struct{})
	for _, rID := range extraRadicalIDs {
		discoveredRadicals[rID] = struct{}{}
	}

	frontier := uniqueParents
	for depth := 0; depth < MaxComponentDepth && len(frontier) > 0; depth++ {
		batch := make([]int64, 0, len(frontier))
		for _, kID := range frontier {
			if expanded[kID] {
				continue
			}
			expanded[kID] = true
			batch = append(batch, kID)
		}
		if len(batch) == 0 {
			break
		}

		var nextFrontier []int64
		for chunk := range slices.Chunk(batch, sqlChunkSize) {
			kangxiRows, err := q.ListKanjiKangxiRadicalsByIDs(ctx, chunk)
			if err != nil {
				return nil, nil, fmt.Errorf("collections: list kanji kangxi radicals for component check: %w", err)
			}
			for _, kr := range kangxiRows {
				if kr.KangxiRadicalID.Valid {
					radID := kr.KangxiRadicalID.Int64
					edges[kr.KanjiID] = append(edges[kr.KanjiID], compEdge{id: radID, kind: EntryKindRadical})
					discoveredRadicals[radID] = struct{}{}
				}
			}

			compRows, err := q.ListKanjiComponentsByKanjiIDs(ctx, chunk)
			if err != nil {
				return nil, nil, fmt.Errorf("collections: list kanji components for component check: %w", err)
			}
			for _, cr := range compRows {
				cKind := EntryKind(cr.ComponentKind)
				edges[cr.KanjiID] = append(edges[cr.KanjiID], compEdge{id: cr.ComponentID, kind: cKind})
				if cKind == EntryKindRadical {
					discoveredRadicals[cr.ComponentID] = struct{}{}
				} else if cKind == EntryKindKanji && !expanded[cr.ComponentID] {
					nextFrontier = append(nextFrontier, cr.ComponentID)
				}
			}
		}
		frontier = nextFrontier
	}

	if len(discoveredRadicals) > 0 {
		radIDs := make([]int64, 0, len(discoveredRadicals))
		for rID := range discoveredRadicals {
			radIDs = append(radIDs, rID)
		}
		slices.Sort(radIDs)
		for chunk := range slices.Chunk(radIDs, sqlChunkSize) {
			eqRows, err := q.ListIdenticalGlyphKanjiByRadicalIDs(ctx, chunk)
			if err != nil {
				return nil, nil, fmt.Errorf("collections: list identical glyph kanji for component check: %w", err)
			}
			for _, eq := range eqRows {
				eqKanjiByRad[eq.RadicalID] = eq.KanjiID
			}
		}
	}

	for _, rootID := range uniqueParents {
		valid := make(map[int64]bool)
		visitedKanji := map[int64]bool{rootID: true}
		level := []int64{rootID}
		for depth := 0; depth < MaxComponentDepth && len(level) > 0; depth++ {
			var nextLevel []int64
			for _, kID := range level {
				for _, edge := range edges[kID] {
					if edge.id != rootID {
						valid[edge.id] = true
					}
					if edge.kind == EntryKindRadical {
						if eqKanjiID := eqKanjiByRad[edge.id]; eqKanjiID != 0 && eqKanjiID != rootID {
							valid[eqKanjiID] = true
						}
					} else if edge.kind == EntryKindKanji && !visitedKanji[edge.id] {
						visitedKanji[edge.id] = true
						nextLevel = append(nextLevel, edge.id)
					}
				}
			}
			level = nextLevel
		}
		validByParent[rootID] = valid
	}

	return validByParent, eqKanjiByRad, nil
}

func isValidComponentOfKanji(
	childID int64,
	childKind EntryKind,
	parentID int64,
	validByParent map[int64]map[int64]bool,
	eqKanjiByRad map[int64]int64,
) bool {
	valid := validByParent[parentID]
	if valid[childID] {
		return true
	}
	if childKind == EntryKindRadical {
		if eqKanjiID := eqKanjiByRad[childID]; eqKanjiID != 0 && eqKanjiID != parentID && valid[eqKanjiID] {
			return true
		}
	}
	return false
}

func lookupParentEntryPublicID(ctx context.Context, q *sqlcgen.Queries, parentID sql.NullInt64) (*string, error) {
	if !parentID.Valid {
		return nil, nil
	}
	rows, err := q.ListLexiconEntrySummariesByIDs(ctx, []int64{parentID.Int64})
	if err != nil {
		return nil, fmt.Errorf("collections: lookup parent entry public id: %w", err)
	}
	if len(rows) == 0 {
		return nil, nil
	}
	pub := rows[0].PublicID
	return &pub, nil
}

type liveDeckItem struct {
	entryID   int64
	parentID  sql.NullInt64
	sortOrder int64
}

func findLiveItemIndex(live []liveDeckItem, entryID int64) int {
	for i, item := range live {
		if item.entryID == entryID {
			return i
		}
	}
	return -1
}

// findParentBlockEnd returns the insertion index immediately after parentID and its
// contiguous attached children. Falls back to len(live) if parentID is not found.
func findParentBlockEnd(live []liveDeckItem, parentID int64) int {
	pIdx := findLiveItemIndex(live, parentID)
	if pIdx < 0 {
		return len(live)
	}
	end := pIdx + 1
	for end < len(live) && live[end].parentID.Valid && live[end].parentID.Int64 == parentID {
		end++
	}
	return end
}

// applyLiveDeckOrder writes dense 0..N-1 sort_order values using a 2-phase shift so
// UNIQUE(collection_id, sort_order) never collides.
func applyLiveDeckOrder(
	ctx context.Context,
	q *sqlcgen.Queries,
	collectionID int64,
	live []liveDeckItem,
	tempBase int64,
	nowUnix int64,
) error {
	if len(live) == 0 {
		return nil
	}
	needsWrite := false
	maxCurrent := tempBase - 1
	for i, it := range live {
		if it.sortOrder != int64(i) {
			needsWrite = true
		}
		if it.sortOrder > maxCurrent {
			maxCurrent = it.sortOrder
		}
	}
	if !needsWrite {
		return nil
	}
	if _, err := q.ShiftAllCollectionItemSortOrders(ctx, sqlcgen.ShiftAllCollectionItemSortOrdersParams{
		Delta:        maxCurrent + 1,
		CollectionID: collectionID,
	}); err != nil {
		return fmt.Errorf("collections: shift collection item sort_orders: %w", err)
	}
	for i, it := range live {
		if _, err := q.UpdateCollectionItemSortOrder(ctx, sqlcgen.UpdateCollectionItemSortOrderParams{
			SortOrder:    int64(i),
			UpdatedAt:    nowUnix,
			CollectionID: collectionID,
			EntryID:      it.entryID,
		}); err != nil {
			return fmt.Errorf("collections: write collection item sort_order: %w", err)
		}
	}
	return nil
}

func checkLiveGroupOrder(live []liveDeckItem) error {
	seenIdx := make(map[int64]int, len(live))
	for i, it := range live {
		seenIdx[it.entryID] = i
	}
	for i, it := range live {
		if !it.parentID.Valid {
			continue
		}
		pIdx, ok := seenIdx[it.parentID.Int64]
		if !ok || pIdx >= i {
			return ErrInvalidGroupOrder
		}
		for j := pIdx + 1; j < i; j++ {
			if !live[j].parentID.Valid || live[j].parentID.Int64 != it.parentID.Int64 {
				return ErrInvalidGroupOrder
			}
		}
	}
	return nil
}

func computePatchedLiveOrder(
	live []liveDeckItem,
	targetID int64,
	prevParent sql.NullInt64,
	nextParent sql.NullInt64,
	hasPos bool,
	newPos int,
) ([]liveDeckItem, error) {
	idx := findLiveItemIndex(live, targetID)
	if idx < 0 {
		return nil, ErrItemNotFound
	}

	parentChanged := prevParent != nextParent

	// If this item is a top-level item moving with children, move its contiguous block atomically.
	if !parentChanged && !nextParent.Valid {
		if !hasPos {
			return live, nil
		}
		blockEnd := findParentBlockEnd(live, targetID)
		block := slices.Clone(live[idx:blockEnd])
		rem := make([]liveDeckItem, 0, len(live)-len(block))
		rem = append(rem, live[:idx]...)
		rem = append(rem, live[blockEnd:]...)

		insertAt := min(max(newPos, 0), len(rem))
		// Reject splitting another kanji's contiguous parent+child block.
		if insertAt > 0 && insertAt < len(rem) && rem[insertAt].parentID.Valid {
			return nil, ErrInvalidGroupOrder
		}

		out := make([]liveDeckItem, 0, len(live))
		out = append(out, rem[:insertAt]...)
		out = append(out, block...)
		out = append(out, rem[insertAt:]...)
		if err := checkLiveGroupOrder(out); err != nil {
			return nil, err
		}
		return out, nil
	}

	// Single item (detach, attach, re-parent, or reposition within same parent block).
	moved := live[idx]
	moved.parentID = nextParent
	rem := make([]liveDeckItem, 0, len(live)-1)
	rem = append(rem, live[:idx]...)
	rem = append(rem, live[idx+1:]...)

	var insertAt int
	switch {
	case hasPos:
		insertAt = min(max(newPos, 0), len(rem))
	case nextParent.Valid:
		insertAt = findParentBlockEnd(rem, nextParent.Int64)
	case prevParent.Valid:
		// Non-destructive detach lands directly below the former parent kanji's remaining children.
		insertAt = findParentBlockEnd(rem, prevParent.Int64)
	default:
		insertAt = idx
	}

	out := make([]liveDeckItem, 0, len(live))
	out = append(out, rem[:insertAt]...)
	out = append(out, moved)
	out = append(out, rem[insertAt:]...)
	if err := checkLiveGroupOrder(out); err != nil {
		return nil, err
	}
	return out, nil
}

func validateContiguousGroupOrder(existing []sqlcgen.ListCollectionItemEntryIDsRow, requestedPubIDs []string) error {
	if len(requestedPubIDs) != len(existing) {
		return ErrReorderMismatch
	}
	byPub := make(map[string]sqlcgen.ListCollectionItemEntryIDsRow, len(existing))
	for _, r := range existing {
		byPub[r.EntryPublicID] = r
	}
	seen := make(map[string]struct{}, len(requestedPubIDs))
	live := make([]liveDeckItem, 0, len(requestedPubIDs))
	for _, pubID := range requestedPubIDs {
		if !publicid.IsValid(pubID) {
			return ErrReorderMismatch
		}
		if _, dup := seen[pubID]; dup {
			return ErrReorderMismatch
		}
		row, ok := byPub[pubID]
		if !ok {
			return ErrReorderMismatch
		}
		seen[pubID] = struct{}{}
		live = append(live, liveDeckItem{
			entryID:   row.EntryID,
			parentID:  row.ParentEntryID,
			sortOrder: row.SortOrder,
		})
	}
	return checkLiveGroupOrder(live)
}
