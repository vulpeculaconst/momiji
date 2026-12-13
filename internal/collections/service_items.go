package collections

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
)

// ListItems returns a filtered, cursor-paginated list of items inside a deck or course unit.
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
	target, _, access, err := resolveCollectionAccess(ctx, rq, actor, collectionID)
	if err != nil {
		return ListItemsResult{}, err
	}
	if err := authz.CanViewCollection(actor, access); err != nil {
		return ListItemsResult{}, err
	}
	if target.Kind != string(authz.CollectionKindDeck) {
		return ListItemsResult{}, ErrItemsDeckOnly
	}

	total, err := rq.CountCollectionItemsFiltered(ctx, sqlcgen.CountCollectionItemsFilteredParams{
		CollectionID: target.ID,
		Kind:         normFilter.kind,
		Q:            normFilter.query,
	})
	if err != nil {
		return ListItemsResult{}, fmt.Errorf("collections: count items: %w", err)
	}
	if total == 0 {
		return ListItemsResult{Items: make([]CollectionItem, 0), Total: 0}, nil
	}

	rows, err := rq.ListCollectionItems(ctx, sqlcgen.ListCollectionItemsParams{
		CollectionID:    target.ID,
		Kind:            normFilter.kind,
		Q:               normFilter.query,
		CursorPublicID:  cursorPub,
		CursorSortOrder: cursorSort,
		Limit:           int64(normFilter.limit + 1),
	})
	if err != nil {
		return ListItemsResult{}, fmt.Errorf("collections: list items: %w", err)
	}

	hasMore := len(rows) > normFilter.limit
	if hasMore {
		rows = rows[:normFilter.limit]
	}

	entryIDs := make([]int64, 0, len(rows))
	for _, r := range rows {
		entryIDs = append(entryIDs, r.EntryID)
	}

	summariesByID, err := loadLexiconSummariesByID(ctx, rq, entryIDs, normFilter.locale)
	if err != nil {
		return ListItemsResult{}, err
	}

	items := make([]CollectionItem, 0, len(rows))
	for _, r := range rows {
		summary := summariesByID[r.EntryID]
		items = append(items, CollectionItem{
			Entry:     summary,
			Note:      r.Note,
			Position:  int(r.SortOrder),
			CreatedAt: time.Unix(r.CreatedAt, 0).UTC(),
			UpdatedAt: time.Unix(r.UpdatedAt, 0).UTC(),
		})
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

// AddItems batch-adds entries (with optional direct/recursive component pre-insertion and earlier-unit coverage skipping).
func (s *Service) AddItems(ctx context.Context, actor authz.Principal, collectionID string, input AddItemsInput) (AddItemsResult, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return AddItemsResult{}, err
	}
	if !publicid.IsValid(collectionID) {
		return AddItemsResult{}, ErrInvalidID
	}

	var result AddItemsResult
	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		target, root, access, err := resolveCollectionAccess(ctx, q, actor, collectionID)
		if err != nil {
			return err
		}
		if err := authz.CanEditCollection(actor, access); err != nil {
			return err
		}
		if target.Kind != string(authz.CollectionKindDeck) {
			return ErrItemsDeckOnly
		}

		normIn, issues := validateAddItemsInput(input)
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

		ordered, err := expandComponentClosure(ctx, q, submitted, normIn.includeComponents)
		if err != nil {
			return err
		}

		existingRows, err := q.ListCollectionItemEntryIDs(ctx, target.ID)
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

		coveredBy, err := loadEarlierUnitCoverage(ctx, q, target, ordered, existingSet, normIn.skipEarlierUnits)
		if err != nil {
			return err
		}

		var toInsert []expandedCandidate
		var skippedPresentIDs []int64
		type coveredItemPair struct {
			entryID int64
			unit    UnitNavRef
		}
		var skippedCovered []coveredItemPair

		for _, cand := range ordered {
			if existingSet[cand.EntryID] {
				skippedPresentIDs = append(skippedPresentIDs, cand.EntryID)
				continue
			}
			if unitRef, covered := coveredBy[cand.EntryID]; covered {
				skippedCovered = append(skippedCovered, coveredItemPair{entryID: cand.EntryID, unit: unitRef})
				continue
			}
			toInsert = append(toInsert, cand)
		}

		totalAfter := len(existingRows) + len(toInsert)
		if totalAfter > MaxCollectionItems {
			return ErrItemsLimitReached
		}
		if target.ParentCollectionID.Valid {
			courseTotal, err := q.CountCourseTotalItems(ctx, root.ID)
			if err != nil {
				return fmt.Errorf("collections: count course total items: %w", err)
			}
			if int(courseTotal)+len(toInsert) > MaxTotalItemsPerCourse {
				return ErrCourseItemsLimitReached
			}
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
				CollectionID:  target.ID,
				EntryID:       item.EntryID,
				SortOrder:     nextSort,
				Note:          item.Note,
				AddedByUserID: addedBy,
				CreatedAt:     nowUnix,
				UpdatedAt:     nowUnix,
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
			if _, err := q.TouchCollectionUpdatedAt(ctx, sqlcgen.TouchCollectionUpdatedAtParams{
				UpdatedAt: nowUnix, ID: target.ID,
			}); err != nil {
				return fmt.Errorf("collections: touch collection updated_at: %w", err)
			}
			if target.ParentCollectionID.Valid {
				if _, err := q.TouchCollectionUpdatedAt(ctx, sqlcgen.TouchCollectionUpdatedAtParams{
					UpdatedAt: nowUnix, ID: root.ID,
				}); err != nil {
					return fmt.Errorf("collections: touch parent course updated_at: %w", err)
				}
			}
		}

		summaryIDs := make([]int64, 0, len(ordered))
		for _, c := range ordered {
			summaryIDs = append(summaryIDs, c.EntryID)
		}
		summariesByID, err := loadLexiconSummariesByID(ctx, q, summaryIDs, normIn.locale)
		if err != nil {
			return err
		}

		addedDTOs := make([]AddedCollectionItem, 0, len(inserted))
		for _, ins := range inserted {
			sm := summariesByID[ins.entryID]
			addedDTOs = append(addedDTOs, AddedCollectionItem{
				EntryID:          sm.ID,
				Kind:             sm.Kind,
				Character:        sm.Character,
				Slug:             sm.Slug,
				DisplayName:      sm.DisplayName,
				Position:         ins.position,
				AddedAsComponent: ins.addedAsComponent,
			})
		}

		presentDTOs := make([]SkippedCollectionItem, 0, len(skippedPresentIDs))
		for _, id := range skippedPresentIDs {
			sm := summariesByID[id]
			presentDTOs = append(presentDTOs, SkippedCollectionItem{
				EntryID:     sm.ID,
				Kind:        sm.Kind,
				Character:   sm.Character,
				Slug:        sm.Slug,
				DisplayName: sm.DisplayName,
			})
		}

		coveredDTOs := make([]CoveredCollectionItem, 0, len(skippedCovered))
		for _, cov := range skippedCovered {
			sm := summariesByID[cov.entryID]
			coveredDTOs = append(coveredDTOs, CoveredCollectionItem{
				EntryID:       sm.ID,
				Kind:          sm.Kind,
				Character:     sm.Character,
				Slug:          sm.Slug,
				DisplayName:   sm.DisplayName,
				CoveredByUnit: cov.unit,
			})
		}

		result = AddItemsResult{
			Added:                        addedDTOs,
			SkippedAlreadyPresent:        presentDTOs,
			SkippedCoveredByEarlierUnits: coveredDTOs,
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
		slog.Int("skipped_earlier_units_count", len(result.SkippedCoveredByEarlierUnits)),
	)
	return result, nil
}

// PatchItem updates a collection item's note and/or position inside its deck or unit.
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
		target, root, access, err := resolveCollectionAccess(ctx, q, actor, collectionID)
		if err != nil {
			return err
		}
		if err := authz.CanEditCollection(actor, access); err != nil {
			return err
		}
		if target.Kind != string(authz.CollectionKindDeck) {
			return ErrItemsDeckOnly
		}

		entryRow, err := q.GetLexiconEntryByPublicID(ctx, entryID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrItemNotFound
			}
			return fmt.Errorf("collections: get entry by public id: %w", err)
		}
		itemRow, err := q.GetCollectionItem(ctx, sqlcgen.GetCollectionItemParams{
			CollectionID: target.ID, EntryID: entryRow.ID,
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
				itemSortOrderOps(ctx, q, target.ID, nowUnix),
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
				Note: nextNote, UpdatedAt: nowUnix, CollectionID: target.ID, EntryID: entryRow.ID,
			}); err != nil {
				return fmt.Errorf("collections: update item note: %w", err)
			}
		}

		if input.HasNote || input.HasPosition {
			if _, err := q.TouchCollectionUpdatedAt(ctx, sqlcgen.TouchCollectionUpdatedAtParams{
				UpdatedAt: nowUnix, ID: target.ID,
			}); err != nil {
				return fmt.Errorf("collections: touch collection updated_at: %w", err)
			}
			if target.ParentCollectionID.Valid {
				if _, err := q.TouchCollectionUpdatedAt(ctx, sqlcgen.TouchCollectionUpdatedAtParams{
					UpdatedAt: nowUnix, ID: root.ID,
				}); err != nil {
					return fmt.Errorf("collections: touch parent course updated_at: %w", err)
				}
			}
		}

		updatedRow, err := q.GetCollectionItem(ctx, sqlcgen.GetCollectionItemParams{
			CollectionID: target.ID, EntryID: entryRow.ID,
		})
		if err != nil {
			return fmt.Errorf("collections: reload collection item: %w", err)
		}
		summaries, err := loadLexiconSummariesByID(ctx, q, []int64{entryRow.ID}, loc)
		if err != nil {
			return err
		}
		out = CollectionItem{
			Entry:     summaries[entryRow.ID],
			Note:      updatedRow.Note,
			Position:  int(updatedRow.SortOrder),
			CreatedAt: time.Unix(updatedRow.CreatedAt, 0).UTC(),
			UpdatedAt: time.Unix(updatedRow.UpdatedAt, 0).UTC(),
		}
		return nil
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

// RemoveItem removes an entry from a deck or course unit and compacts remaining sort orders.
func (s *Service) RemoveItem(ctx context.Context, actor authz.Principal, collectionID, entryID string) error {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return err
	}
	if !publicid.IsValid(collectionID) || !publicid.IsValid(entryID) {
		return ErrInvalidID
	}

	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		target, root, access, err := resolveCollectionAccess(ctx, q, actor, collectionID)
		if err != nil {
			return err
		}
		if err := authz.CanEditCollection(actor, access); err != nil {
			return err
		}
		if target.Kind != string(authz.CollectionKindDeck) {
			return ErrItemsDeckOnly
		}

		entryRow, err := q.GetLexiconEntryByPublicID(ctx, entryID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrItemNotFound
			}
			return fmt.Errorf("collections: get entry by public id: %w", err)
		}

		affected, err := q.DeleteCollectionItem(ctx, sqlcgen.DeleteCollectionItemParams{
			CollectionID: target.ID, EntryID: entryRow.ID,
		})
		if err != nil {
			return fmt.Errorf("collections: delete collection item: %w", err)
		}
		if affected == 0 {
			return ErrItemNotFound
		}

		nowUnix := s.nowFn().UTC().Unix()
		if _, err := compactSortOrdersIfNeeded(itemSortOrderOps(ctx, q, target.ID, nowUnix)); err != nil {
			return err
		}
		if _, err := q.TouchCollectionUpdatedAt(ctx, sqlcgen.TouchCollectionUpdatedAtParams{
			UpdatedAt: nowUnix, ID: target.ID,
		}); err != nil {
			return fmt.Errorf("collections: touch collection updated_at: %w", err)
		}
		if target.ParentCollectionID.Valid {
			if _, err := q.TouchCollectionUpdatedAt(ctx, sqlcgen.TouchCollectionUpdatedAtParams{
				UpdatedAt: nowUnix, ID: root.ID,
			}); err != nil {
				return fmt.Errorf("collections: touch parent course updated_at: %w", err)
			}
		}
		return nil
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

// ReorderItems atomically reorders all items in a deck or course unit to match entryIDs.
func (s *Service) ReorderItems(ctx context.Context, actor authz.Principal, collectionID string, entryIDs []string) (int, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return 0, err
	}
	if !publicid.IsValid(collectionID) {
		return 0, ErrInvalidID
	}

	var total int
	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		target, root, access, err := resolveCollectionAccess(ctx, q, actor, collectionID)
		if err != nil {
			return err
		}
		if err := authz.CanEditCollection(actor, access); err != nil {
			return err
		}
		if target.Kind != string(authz.CollectionKindDeck) {
			return ErrItemsDeckOnly
		}
		if len(entryIDs) > MaxCollectionItems {
			return ErrReorderMismatch
		}

		nowUnix := s.nowFn().UTC().Unix()
		total, err = reorderSortOrders(itemSortOrderOps(ctx, q, target.ID, nowUnix), entryIDs, ErrReorderMismatch)
		if err != nil {
			return err
		}

		if _, err := q.TouchCollectionUpdatedAt(ctx, sqlcgen.TouchCollectionUpdatedAtParams{
			UpdatedAt: nowUnix, ID: target.ID,
		}); err != nil {
			return fmt.Errorf("collections: touch collection updated_at: %w", err)
		}
		if target.ParentCollectionID.Valid {
			if _, err := q.TouchCollectionUpdatedAt(ctx, sqlcgen.TouchCollectionUpdatedAtParams{
				UpdatedAt: nowUnix, ID: root.ID,
			}); err != nil {
				return fmt.Errorf("collections: touch parent course updated_at: %w", err)
			}
		}
		return nil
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

// --- Item Helpers ---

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
			continue
		}
		added[row.ID] = len(deduped)
		deduped = append(deduped, resolvedTarget{
			EntryID: row.ID,
			Kind:    EntryKind(row.Kind),
			Note:    e.note,
		})
	}
	return deduped, nil, nil
}

func loadEarlierUnitCoverage(
	ctx context.Context,
	q *sqlcgen.Queries,
	target collectionRecord,
	ordered []expandedCandidate,
	existingSet map[int64]bool,
	skipEarlierUnits bool,
) (map[int64]UnitNavRef, error) {
	coveredBy := make(map[int64]UnitNavRef)
	if !skipEarlierUnits || !target.ParentCollectionID.Valid || !target.SortOrder.Valid {
		return coveredBy, nil
	}

	earlierUnits, err := q.ListEarlierCourseUnits(ctx, sqlcgen.ListEarlierCourseUnitsParams{
		ParentCollectionID: target.ParentCollectionID.Int64,
		SortOrder:          target.SortOrder.Int64,
	})
	if err != nil {
		return nil, fmt.Errorf("collections: list earlier course units: %w", err)
	}
	if len(earlierUnits) == 0 {
		return coveredBy, nil
	}

	candidateIDs := make([]int64, 0, len(ordered))
	for _, c := range ordered {
		if !existingSet[c.EntryID] {
			candidateIDs = append(candidateIDs, c.EntryID)
		}
	}
	if len(candidateIDs) == 0 {
		return coveredBy, nil
	}

	unitIDs := make([]int64, 0, len(earlierUnits))
	unitByID := make(map[int64]sqlcgen.ListEarlierCourseUnitsRow, len(earlierUnits))
	for _, u := range earlierUnits {
		unitIDs = append(unitIDs, u.ID)
		unitByID[u.ID] = u
	}

	covRows, err := q.ListCoveredEntriesInEarlierUnits(ctx, sqlcgen.ListCoveredEntriesInEarlierUnitsParams{
		EarlierUnitIds: unitIDs,
		EntryIds:       candidateIDs,
	})
	if err != nil {
		return nil, fmt.Errorf("collections: list covered entries in earlier units: %w", err)
	}
	for _, cr := range covRows {
		u := unitByID[cr.CollectionID]
		ref := UnitNavRef{ID: u.PublicID, Title: u.Title, Position: int(u.SortOrder)}
		prev, exists := coveredBy[cr.EntryID]
		if !exists || ref.Position < prev.Position || (ref.Position == prev.Position && ref.ID < prev.ID) {
			coveredBy[cr.EntryID] = ref
		}
	}
	return coveredBy, nil
}

func loadLexiconSummariesByID(ctx context.Context, q *sqlcgen.Queries, entryIDs []int64, locale string) (map[int64]LexiconEntrySummary, error) {
	if len(entryIDs) == 0 {
		return make(map[int64]LexiconEntrySummary), nil
	}
	rows, err := q.ListLexiconEntrySummariesByIDs(ctx, entryIDs)
	if err != nil {
		return nil, fmt.Errorf("collections: batch list lexicon summaries: %w", err)
	}
	out := make(map[int64]LexiconEntrySummary, len(rows))
	for _, r := range rows {
		kind := EntryKind(r.Kind)
		var character *string
		var slug *string
		var displayName string
		var strokeCount int
		var jlptLevel *int
		var joyoGrade *int

		if kind == EntryKindRadical {
			character = nullStringPtr(r.RadicalCharacter)
			slug = nullStringPtr(r.RadicalSlug)
			fallback := r.RadicalSlug.String
			if fallback == "" {
				fallback = r.RadicalCharacter.String
			}
			if fallback == "" {
				fallback = r.RadicalJapaneseName.String
			}
			displayName = resolvePairName(locale, r.RadicalNameDe, r.RadicalNameEn, fallback)
			if r.RadicalStrokeCount.Valid {
				strokeCount = int(r.RadicalStrokeCount.Int64)
			}
		} else {
			character = nullStringPtr(r.KanjiCharacter)
			deMeaning := sql.NullString{String: r.KanjiPrimaryMeaningDe, Valid: r.KanjiPrimaryMeaningDe != ""}
			enMeaning := sql.NullString{String: r.KanjiPrimaryMeaningEn, Valid: r.KanjiPrimaryMeaningEn != ""}
			displayName = resolvePairName(locale, deMeaning, enMeaning, r.KanjiCharacter.String)
			if r.KanjiStrokeCount.Valid {
				strokeCount = int(r.KanjiStrokeCount.Int64)
			}
			jlptLevel = nullIntPtr(r.KanjiJlptLevel)
			joyoGrade = nullIntPtr(r.KanjiJoyoGrade)
		}

		out[r.ID] = LexiconEntrySummary{
			ID:          r.PublicID,
			Kind:        kind,
			Character:   character,
			Slug:        slug,
			DisplayName: displayName,
			StrokeCount: strokeCount,
			JLPTLevel:   jlptLevel,
			JoyoGrade:   joyoGrade,
		}
	}
	return out, nil
}
