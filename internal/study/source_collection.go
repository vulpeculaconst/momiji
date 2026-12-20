package study

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
)

// CollectionCardSource builds ad-hoc study cards from a collection (and optionally its
// descendant subtree in DFS pre-order) using Base -> Deck overlay resolution.
type CollectionCardSource struct {
	builders *BuilderRegistry
}

func NewCollectionCardSource(builders *BuilderRegistry) *CollectionCardSource {
	if builders == nil {
		builders = DefaultBuilderRegistry()
	}
	return &CollectionCardSource{builders: builders}
}

func (s *CollectionCardSource) Kind() SourceKind {
	return SourceCollection
}

type resolvedCollectionContext struct {
	targetID       int64
	targetPublicID string
	targetTitle    string
	primaryLocale  string
	enabledLocales []string
}

type colEntryKey struct {
	collectionID int64
	entryID      int64
}

type collectionNodeInfo struct {
	id       int64
	publicID string
	title    string
	dfsIndex int
}

type kanjiBundle struct {
	row          sqlcgen.ListKanjiByIDsRow
	readings     []sqlcgen.KanjiReading
	meanings     []sqlcgen.KanjiMeaning
	translations []sqlcgen.KanjiTranslation
	components   []sqlcgen.ListKanjiComponentsResolvedByKanjiIDsRow
}

type deckOverlayBundle struct {
	translations   map[string]sqlcgen.ListCollectionItemOverlayTranslationsByCollectionIDsRow
	synonyms       map[string][]sqlcgen.ListCollectionItemOverlaySynonymsByCollectionIDsRow
	readingRules   []sqlcgen.ListCollectionItemOverlayReadingRulesByCollectionIDsRow
	customReadings []sqlcgen.ListCollectionItemOverlayCustomReadingsByCollectionIDsRow
	meaningRules   map[string][]string
}

func (s *CollectionCardSource) BuildCards(
	ctx context.Context,
	q *sqlcgen.Queries,
	actor authz.Principal,
	req CreateSessionInput,
	rng *rand.Rand,
) (ResolvedCardBatch, error) {
	if req.Collection == nil {
		return ResolvedCardBatch{}, newValidationError(ValidationIssue{
			Field: "source.collectionId",
			Code:  "validation.required",
		})
	}

	colCtx, err := resolveAccessibleCollection(ctx, q, actor, req.Collection.CollectionID)
	if err != nil {
		return ResolvedCardBatch{}, err
	}

	activeLocale := entryoverlay.ResolveActiveDeckLocale(req.Locale, colCtx.enabledLocales, colCtx.primaryLocale)

	orderedCols, err := collectOrderedCollections(ctx, q, colCtx, req.Collection.IncludeSubcollections)
	if err != nil {
		return ResolvedCardBatch{}, err
	}

	if len(orderedCols) > MaxSubtreeCollections {
		return ResolvedCardBatch{}, newValidationError(ValidationIssue{
			Field: "source",
			Code:  "study.session.too_large",
			Params: map[string]any{
				"cardCount": len(orderedCols),
				"maxCards":  MaxSessionCards,
			},
		})
	}

	colIDs := make([]int64, len(orderedCols))
	colByID := make(map[int64]collectionNodeInfo, len(orderedCols))
	for _, c := range orderedCols {
		colIDs[c.dfsIndex] = c.id
		colByID[c.id] = c
	}

	var rawItems []sqlcgen.ListCollectionItemsByCollectionIDsRow
	for chunk := range slices.Chunk(colIDs, sqlBatchChunkSize) {
		part, err := q.ListCollectionItemsByCollectionIDs(ctx, chunk)
		if err != nil {
			return ResolvedCardBatch{}, fmt.Errorf("study: list collection items: %w", err)
		}
		rawItems = append(rawItems, part...)
	}

	slices.SortFunc(rawItems, func(a, b sqlcgen.ListCollectionItemsByCollectionIDsRow) int {
		if c := cmp.Compare(colByID[a.CollectionID].dfsIndex, colByID[b.CollectionID].dfsIndex); c != 0 {
			return c
		}
		if c := cmp.Compare(a.SortOrder, b.SortOrder); c != 0 {
			return c
		}
		return cmp.Compare(a.EntryPublicID, b.EntryPublicID)
	})

	// Deduplicate by entry_id keeping first DFS encounter so repeated kanji across chapters
	// are neither duplicated nor overwritten by later chapters' overlays.
	seenEntries := make(map[int64]struct{}, len(rawItems))
	var stats SourceBuildStats
	kanjiItems := make([]sqlcgen.ListCollectionItemsByCollectionIDsRow, 0, len(rawItems))
	for _, item := range rawItems {
		if _, dup := seenEntries[item.EntryID]; dup {
			continue
		}
		seenEntries[item.EntryID] = struct{}{}
		stats.TotalEntries++
		if item.EntryKind != string(entryoverlay.EntryKindKanji) {
			stats.SkippedUnsupportedEntries++
			continue
		}
		kanjiItems = append(kanjiItems, item)
	}

	if req.MaxEntries != nil && len(kanjiItems) > *req.MaxEntries {
		if req.Order == OrderShuffledInterleaved && rng != nil {
			rng.Shuffle(len(kanjiItems), func(i, j int) {
				kanjiItems[i], kanjiItems[j] = kanjiItems[j], kanjiItems[i]
			})
		}
		kanjiItems = kanjiItems[:*req.MaxEntries]
	}

	targetID := colCtx.targetID
	meta := SourceMeta{
		Kind:                  SourceCollection,
		CollectionID:          colCtx.targetPublicID,
		CollectionTitle:       colCtx.targetTitle,
		IncludeSubcollections: req.Collection.IncludeSubcollections,
		ActiveLocale:          activeLocale,
	}

	if len(kanjiItems) == 0 {
		return ResolvedCardBatch{
			SourceMeta:         meta,
			SourceCollectionID: &targetID,
			Cards:              nil,
			Stats:              stats,
		}, nil
	}

	// Fast-fail before loading kanji bundles/overlays if the entry count already guarantees
	// exceeding MaxSessionCards (allowing a 2x buffer for entries that may lack matching facets).
	if len(kanjiItems) > MaxSessionCards*2 {
		return ResolvedCardBatch{}, newValidationError(ValidationIssue{
			Field: "source",
			Code:  "study.session.too_large",
			Params: map[string]any{
				"cardCount": len(kanjiItems),
				"maxCards":  MaxSessionCards,
			},
		})
	}

	kanjiIDs := make([]int64, len(kanjiItems))
	usedColSet := make(map[int64]struct{}, len(orderedCols))
	for i, item := range kanjiItems {
		kanjiIDs[i] = item.EntryID
		usedColSet[item.CollectionID] = struct{}{}
	}
	usedColIDs := make([]int64, 0, len(usedColSet))
	for cid := range usedColSet {
		usedColIDs = append(usedColIDs, cid)
	}

	kanjiBundles, err := loadKanjiBundles(ctx, q, kanjiIDs)
	if err != nil {
		return ResolvedCardBatch{}, err
	}
	overlays, err := loadDeckOverlaysByCollectionIDs(ctx, q, usedColIDs, kanjiIDs, colCtx.enabledLocales)
	if err != nil {
		return ResolvedCardBatch{}, err
	}

	enabledCardTypes := req.CardTypes
	if len(enabledCardTypes) == 0 {
		enabledCardTypes = DefaultCardTypes
	}

	cards := make([]GeneratedCard, 0, len(kanjiItems)*2)
	for _, item := range kanjiItems {
		kb, ok := kanjiBundles[item.EntryID]
		if !ok {
			stats.SkippedNoMatchingFacetEntries++
			continue
		}
		canonical := buildCanonicalKanjiEntry(kb)
		deckOv := buildDeckOverlayForItem(item, overlays[colEntryKey{collectionID: item.CollectionID, entryID: item.EntryID}], colCtx.enabledLocales)
		resolved := entryoverlay.ResolveDeck(canonical, deckOv, activeLocale, colCtx.primaryLocale, colCtx.enabledLocales)

		colInfo := colByID[item.CollectionID]
		srcColID := colInfo.id
		subj := SubjectContext{
			EntryID:                  kb.row.ID,
			EntryPublicID:            kb.row.PublicID,
			EntryKind:                entryoverlay.EntryKindKanji,
			Character:                kb.row.Character,
			StrokeCount:              int(kb.row.StrokeCount),
			JLPTLevel:                nullInt64ToPtr(kb.row.JlptLevel),
			JoyoGrade:                nullInt64ToPtr(kb.row.JoyoGrade),
			SourceCollectionID:       &srcColID,
			SourceCollectionPublicID: colInfo.publicID,
			SourceCollectionTitle:    colInfo.title,
			Effective:                resolved,
			Components:               mapCardComponents(kb.components, activeLocale, colCtx.primaryLocale),
		}

		built := s.builders.BuildForSubject(subj, enabledCardTypes)
		if len(built) == 0 {
			stats.SkippedNoMatchingFacetEntries++
			continue
		}
		cards = append(cards, built...)
	}

	return ResolvedCardBatch{
		SourceMeta:         meta,
		SourceCollectionID: &targetID,
		Cards:              cards,
		Stats:              stats,
	}, nil
}

func resolveAccessibleCollection(ctx context.Context, q *sqlcgen.Queries, actor authz.Principal, publicID string) (resolvedCollectionContext, error) {
	target, err := q.GetCollectionByPublicID(ctx, publicID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return resolvedCollectionContext{}, authz.ErrNotFound
		}
		return resolvedCollectionContext{}, fmt.Errorf("study: get collection: %w", err)
	}

	var (
		rootID        int64
		primaryLocale string
		parentNodePtr *authz.CollectionNode
	)

	if !target.ParentCollectionID.Valid {
		rootID = target.ID
		primaryLocale = target.PrimaryLocale.String
	} else {
		ancestors, err := q.ListCollectionAncestors(ctx, target.ID)
		if err != nil {
			return resolvedCollectionContext{}, fmt.Errorf("study: list collection ancestors: %w", err)
		}
		if len(ancestors) == 0 {
			return resolvedCollectionContext{}, authz.ErrNotFound
		}
		rootAnc := ancestors[len(ancestors)-1]
		if rootAnc.ParentCollectionID.Valid {
			return resolvedCollectionContext{}, authz.ErrNotFound
		}
		rootRow, err := q.GetCollectionByID(ctx, rootAnc.ID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return resolvedCollectionContext{}, authz.ErrNotFound
			}
			return resolvedCollectionContext{}, fmt.Errorf("study: get root collection: %w", err)
		}
		if rootRow.ParentCollectionID.Valid {
			return resolvedCollectionContext{}, authz.ErrNotFound
		}
		rootID = rootRow.ID
		primaryLocale = rootRow.PrimaryLocale.String
		rootOwnerUID, err := db.NewUserID(rootRow.OwnerUserID)
		if err != nil {
			return resolvedCollectionContext{}, fmt.Errorf("study: invalid root owner user id: %w", err)
		}
		parentNode := authz.CollectionNode{
			OwnerUserID: rootOwnerUID,
			Kind:        authz.CollectionKindCourse,
			Visibility:  authz.CollectionVisibility(rootRow.Visibility.String),
		}
		parentNodePtr = &parentNode
	}

	memberRole := authz.CollectionRoleNone
	if actor.UserID.Valid() {
		roleStr, err := q.GetCollectionMemberRole(ctx, sqlcgen.GetCollectionMemberRoleParams{
			CollectionID: rootID,
			UserID:       actor.UserID.Int64(),
		})
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return resolvedCollectionContext{}, fmt.Errorf("study: get collection member role: %w", err)
		}
		if err == nil {
			memberRole = authz.CollectionMemberRole(roleStr)
		}
	}

	var targetParentID *int64
	if target.ParentCollectionID.Valid {
		pid := target.ParentCollectionID.Int64
		targetParentID = &pid
	}
	targetOwnerUID, err := db.NewUserID(target.OwnerUserID)
	if err != nil {
		return resolvedCollectionContext{}, fmt.Errorf("study: invalid collection owner user id: %w", err)
	}
	targetNode := authz.CollectionNode{
		OwnerUserID:        targetOwnerUID,
		Kind:               authz.CollectionKindDeck,
		Visibility:         authz.CollectionVisibility(target.Visibility.String),
		ParentCollectionID: targetParentID,
	}
	access := authz.ResolveEffectiveRoot(targetNode, parentNodePtr, memberRole)
	if err := authz.CanViewCollection(actor, access); err != nil {
		return resolvedCollectionContext{}, err
	}

	locales, err := q.ListCollectionLocales(ctx, rootID)
	if err != nil {
		return resolvedCollectionContext{}, fmt.Errorf("study: list collection locales: %w", err)
	}
	if primaryLocale == "" {
		primaryLocale = "en"
	}
	if len(locales) == 0 {
		locales = []string{primaryLocale}
	}

	return resolvedCollectionContext{
		targetID:       target.ID,
		targetPublicID: target.PublicID,
		targetTitle:    target.Title,
		primaryLocale:  primaryLocale,
		enabledLocales: locales,
	}, nil
}

// collectOrderedCollections returns either the single target node or the full subtree in
// deterministic DFS pre-order (ListCollectionSubtree itself returns BFS order).
func collectOrderedCollections(
	ctx context.Context,
	q *sqlcgen.Queries,
	colCtx resolvedCollectionContext,
	includeSubcollections bool,
) ([]collectionNodeInfo, error) {
	if !includeSubcollections {
		return []collectionNodeInfo{
			{
				id:       colCtx.targetID,
				publicID: colCtx.targetPublicID,
				title:    colCtx.targetTitle,
				dfsIndex: 0,
			},
		}, nil
	}

	rows, err := q.ListCollectionSubtree(ctx, colCtx.targetID)
	if err != nil {
		return nil, fmt.Errorf("study: list collection subtree: %w", err)
	}
	if len(rows) == 0 {
		return []collectionNodeInfo{
			{
				id:       colCtx.targetID,
				publicID: colCtx.targetPublicID,
				title:    colCtx.targetTitle,
				dfsIndex: 0,
			},
		}, nil
	}

	byID := make(map[int64]sqlcgen.ListCollectionSubtreeRow, len(rows))
	children := make(map[int64][]sqlcgen.ListCollectionSubtreeRow, len(rows))
	for _, row := range rows {
		byID[row.ID] = row
		if row.ID != colCtx.targetID && row.ParentCollectionID.Valid {
			pid := row.ParentCollectionID.Int64
			children[pid] = append(children[pid], row)
		}
	}
	for pid := range children {
		slices.SortFunc(children[pid], func(a, b sqlcgen.ListCollectionSubtreeRow) int {
			if c := cmp.Compare(a.SortOrder.Int64, b.SortOrder.Int64); c != 0 {
				return c
			}
			return cmp.Compare(a.PublicID, b.PublicID)
		})
	}

	ordered := make([]collectionNodeInfo, 0, len(rows))
	visited := make(map[int64]bool, len(rows))
	var walk func(id int64)
	walk = func(id int64) {
		if visited[id] {
			return
		}
		visited[id] = true
		node, ok := byID[id]
		if !ok {
			return
		}
		ordered = append(ordered, collectionNodeInfo{
			id:       node.ID,
			publicID: node.PublicID,
			title:    node.Title,
			dfsIndex: len(ordered),
		})
		for _, child := range children[id] {
			walk(child.ID)
		}
	}
	walk(colCtx.targetID)
	return ordered, nil
}

func loadKanjiBundles(ctx context.Context, q *sqlcgen.Queries, kanjiIDs []int64) (map[int64]*kanjiBundle, error) {
	bundles := make(map[int64]*kanjiBundle, len(kanjiIDs))
	for chunk := range slices.Chunk(kanjiIDs, sqlBatchChunkSize) {
		kanjiRows, err := q.ListKanjiByIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("study: list kanji: %w", err)
		}
		for _, r := range kanjiRows {
			bundles[r.ID] = &kanjiBundle{row: r}
		}
		readings, err := q.ListKanjiReadingsByKanjiIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("study: list kanji readings: %w", err)
		}
		for _, r := range readings {
			if b, ok := bundles[r.KanjiID]; ok {
				b.readings = append(b.readings, r)
			}
		}
		meanings, err := q.ListKanjiMeaningsByKanjiIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("study: list kanji meanings: %w", err)
		}
		for _, m := range meanings {
			if b, ok := bundles[m.KanjiID]; ok {
				b.meanings = append(b.meanings, m)
			}
		}
		translations, err := q.ListKanjiTranslationsByKanjiIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("study: list kanji translations: %w", err)
		}
		for _, tr := range translations {
			if b, ok := bundles[tr.KanjiID]; ok {
				b.translations = append(b.translations, tr)
			}
		}
		components, err := q.ListKanjiComponentsResolvedByKanjiIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("study: list kanji components: %w", err)
		}
		for _, c := range components {
			if b, ok := bundles[c.KanjiID]; ok {
				b.components = append(b.components, c)
			}
		}
	}
	return bundles, nil
}

func loadDeckOverlaysByCollectionIDs(
	ctx context.Context,
	q *sqlcgen.Queries,
	colIDs []int64,
	entryIDs []int64,
	enabledLocales []string,
) (map[colEntryKey]*deckOverlayBundle, error) {
	enabledSet := make(map[string]struct{}, len(enabledLocales))
	for _, loc := range enabledLocales {
		enabledSet[loc] = struct{}{}
	}
	bundles := make(map[colEntryKey]*deckOverlayBundle)
	get := func(cid, eid int64) *deckOverlayBundle {
		key := colEntryKey{collectionID: cid, entryID: eid}
		b, ok := bundles[key]
		if !ok {
			b = &deckOverlayBundle{
				translations: make(map[string]sqlcgen.ListCollectionItemOverlayTranslationsByCollectionIDsRow),
				synonyms:     make(map[string][]sqlcgen.ListCollectionItemOverlaySynonymsByCollectionIDsRow),
				meaningRules: make(map[string][]string),
			}
			bundles[key] = b
		}
		return b
	}

	for colChunk := range slices.Chunk(colIDs, sqlBatchChunkSize) {
		for entryChunk := range slices.Chunk(entryIDs, sqlBatchChunkSize) {
			trs, err := q.ListCollectionItemOverlayTranslationsByCollectionIDs(ctx, sqlcgen.ListCollectionItemOverlayTranslationsByCollectionIDsParams{
				CollectionIds: colChunk,
				EntryIds:      entryChunk,
			})
			if err != nil {
				return nil, fmt.Errorf("study: list overlay translations: %w", err)
			}
			for _, row := range trs {
				if _, ok := enabledSet[row.Locale]; !ok {
					continue
				}
				get(row.CollectionID, row.EntryID).translations[row.Locale] = row
			}

			syns, err := q.ListCollectionItemOverlaySynonymsByCollectionIDs(ctx, sqlcgen.ListCollectionItemOverlaySynonymsByCollectionIDsParams{
				CollectionIds: colChunk,
				EntryIds:      entryChunk,
			})
			if err != nil {
				return nil, fmt.Errorf("study: list overlay synonyms: %w", err)
			}
			for _, row := range syns {
				if _, ok := enabledSet[row.Locale]; !ok {
					continue
				}
				b := get(row.CollectionID, row.EntryID)
				b.synonyms[row.Locale] = append(b.synonyms[row.Locale], row)
			}

			rrs, err := q.ListCollectionItemOverlayReadingRulesByCollectionIDs(ctx, sqlcgen.ListCollectionItemOverlayReadingRulesByCollectionIDsParams{
				CollectionIds: colChunk,
				EntryIds:      entryChunk,
			})
			if err != nil {
				return nil, fmt.Errorf("study: list overlay reading rules: %w", err)
			}
			for _, row := range rrs {
				b := get(row.CollectionID, row.EntryID)
				b.readingRules = append(b.readingRules, row)
			}

			crs, err := q.ListCollectionItemOverlayCustomReadingsByCollectionIDs(ctx, sqlcgen.ListCollectionItemOverlayCustomReadingsByCollectionIDsParams{
				CollectionIds: colChunk,
				EntryIds:      entryChunk,
			})
			if err != nil {
				return nil, fmt.Errorf("study: list overlay custom readings: %w", err)
			}
			for _, row := range crs {
				b := get(row.CollectionID, row.EntryID)
				b.customReadings = append(b.customReadings, row)
			}

			mrs, err := q.ListCollectionItemOverlayMeaningRulesByCollectionIDs(ctx, sqlcgen.ListCollectionItemOverlayMeaningRulesByCollectionIDsParams{
				CollectionIds: colChunk,
				EntryIds:      entryChunk,
			})
			if err != nil {
				return nil, fmt.Errorf("study: list overlay meaning rules: %w", err)
			}
			for _, row := range mrs {
				if _, ok := enabledSet[row.Locale]; !ok {
					continue
				}
				b := get(row.CollectionID, row.EntryID)
				b.meaningRules[row.Locale] = append(b.meaningRules[row.Locale], row.MeaningNorm)
			}
		}
	}

	return bundles, nil
}

func buildCanonicalKanjiEntry(kb *kanjiBundle) entryoverlay.CanonicalEntry {
	readings := make([]entryoverlay.CanonicalReading, 0, len(kb.readings))
	for _, r := range kb.readings {
		readings = append(readings, entryoverlay.CanonicalReading{
			ReadingType: entryoverlay.ReadingType(r.ReadingType),
			Reading:     r.Reading,
			Okurigana:   r.Okurigana,
			IsPrimary:   r.IsPrimary != 0,
			IsJoyo:      r.IsJoyo != 0,
			SortOrder:   int(r.SortOrder),
		})
	}
	meanings := make([]entryoverlay.CanonicalMeaning, 0, len(kb.meanings))
	for _, m := range kb.meanings {
		meanings = append(meanings, entryoverlay.CanonicalMeaning{
			Locale:    m.Locale,
			Meaning:   m.Meaning,
			IsPrimary: m.IsPrimary != 0,
			SortOrder: int(m.SortOrder),
		})
	}
	meaningMnemonics := make(map[string]string, len(kb.translations))
	readingMnemonics := make(map[string]string, len(kb.translations))
	for _, tr := range kb.translations {
		if tr.MeaningMnemonic != "" {
			meaningMnemonics[tr.Locale] = tr.MeaningMnemonic
		}
		if tr.ReadingMnemonic != "" {
			readingMnemonics[tr.Locale] = tr.ReadingMnemonic
		}
	}
	return entryoverlay.CanonicalEntry{
		Kind:             entryoverlay.EntryKindKanji,
		Readings:         readings,
		Meanings:         meanings,
		MeaningMnemonics: meaningMnemonics,
		ReadingMnemonics: readingMnemonics,
	}
}

func buildDeckOverlayForItem(
	item sqlcgen.ListCollectionItemsByCollectionIDsRow,
	ov *deckOverlayBundle,
	enabledLocales []string,
) *entryoverlay.DeckOverlay {
	if ov == nil && item.Note == "" && item.ReadingSelectionMode == string(entryoverlay.SelectionAllExceptHidden) {
		return nil
	}
	out := &entryoverlay.DeckOverlay{
		ReadingSelectionMode: entryoverlay.SelectionMode(item.ReadingSelectionMode),
		Note:                 item.Note,
		Translations:         make(map[string]entryoverlay.DeckLocaleOverlay, len(enabledLocales)),
	}
	if ov == nil {
		return out
	}

	for _, r := range ov.readingRules {
		out.ReadingRules = append(out.ReadingRules, entryoverlay.ReadingKey{
			ReadingType: entryoverlay.ReadingType(r.ReadingType),
			Reading:     r.Reading,
			Okurigana:   r.Okurigana,
		})
	}
	for _, cr := range ov.customReadings {
		out.CustomReadings = append(out.CustomReadings, entryoverlay.CustomReading{
			ReadingType: entryoverlay.ReadingType(cr.ReadingType),
			Reading:     cr.Reading,
			Okurigana:   cr.Okurigana,
			IsPrimary:   cr.IsPrimary != 0,
			SortOrder:   int(cr.SortOrder),
		})
	}
	for _, loc := range enabledLocales {
		trRow, hasTr := ov.translations[loc]
		synRows := ov.synonyms[loc]
		mRules := ov.meaningRules[loc]
		if !hasTr && len(synRows) == 0 && len(mRules) == 0 {
			continue
		}
		locOv := entryoverlay.DeckLocaleOverlay{
			MeaningSelectionMode: entryoverlay.SelectionAllExceptHidden,
			MeaningRules:         mRules,
		}
		if hasTr {
			locOv.MeaningSelectionMode = entryoverlay.SelectionMode(trRow.MeaningSelectionMode)
			locOv.MeaningMnemonic = trRow.MeaningMnemonic
			locOv.ReadingMnemonic = trRow.ReadingMnemonic
		}
		if len(synRows) > 0 {
			locOv.Synonyms = make([]string, 0, len(synRows))
			for _, s := range synRows {
				locOv.Synonyms = append(locOv.Synonyms, s.Synonym)
			}
		}
		out.Translations[loc] = locOv
	}
	return out
}

func mapCardComponents(rows []sqlcgen.ListKanjiComponentsResolvedByKanjiIDsRow, activeLocale, primaryLocale string) []CardComponentRef {
	if len(rows) == 0 {
		return make([]CardComponentRef, 0)
	}
	out := make([]CardComponentRef, 0, len(rows))
	for _, r := range rows {
		ref := CardComponentRef{
			ComponentID: r.ComponentPublicID,
			Kind:        entryoverlay.EntryKind(r.ComponentKind),
			Role:        r.Role,
			Position:    nullStringToPtr(r.Position),
			SortOrder:   int(r.SortOrder),
		}
		if r.ComponentKind == string(entryoverlay.EntryKindRadical) {
			ref.Character = nullStringToPtr(r.RadicalCharacter)
			ref.Slug = nullStringToPtr(r.RadicalSlug)
			ref.DisplayName = pickLocalizedPair(activeLocale, primaryLocale, r.RadicalNameEn.String, r.RadicalNameDe.String)
		} else {
			ref.Character = nullStringToPtr(r.KanjiCharacter)
			ref.DisplayName = pickLocalizedPair(activeLocale, primaryLocale, r.KanjiPrimaryMeaningEn, r.KanjiPrimaryMeaningDe)
		}
		out = append(out, ref)
	}
	return out
}

func pickLocalizedPair(activeLocale, primaryLocale, en, de string) string {
	byLoc := func(loc string) string {
		if loc == "de" {
			return de
		}
		if loc == "en" {
			return en
		}
		return ""
	}
	for _, loc := range []string{activeLocale, primaryLocale, "en", "de"} {
		if val := byLoc(loc); val != "" {
			return val
		}
	}
	return ""
}

func nullInt64ToPtr(n sql.NullInt64) *int {
	if !n.Valid {
		return nil
	}
	v := int(n.Int64)
	return &v
}

func nullStringToPtr(s sql.NullString) *string {
	if !s.Valid || s.String == "" {
		return nil
	}
	v := s.String
	return &v
}
