package study

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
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

type radicalBundle struct {
	row          sqlcgen.ListRadicalsByIDsRow
	translations []sqlcgen.RadicalTranslation
	positions    []sqlcgen.RadicalPosition
	originKanji  *sqlcgen.ListRadicalOriginKanjiByRadicalIDsRow
}

type kanjiBundle struct {
	row          sqlcgen.ListKanjiByIDsRow
	readings     []sqlcgen.KanjiReading
	meanings     []sqlcgen.KanjiMeaning
	translations []sqlcgen.KanjiTranslation
	components   []sqlcgen.ListKanjiComponentsResolvedByKanjiIDsRow
	strokes      []string
}

type vocabBundle struct {
	row          sqlcgen.ListVocabByIDsRow
	readings     []sqlcgen.VocabReading
	senses       []sqlcgen.VocabSense
	glosses      []sqlcgen.ListVocabSenseGlossesByVocabIDsRow
	tags         []sqlcgen.ListVocabSenseTagsByVocabIDsRow
	translations []sqlcgen.VocabTranslation
	kanji        []sqlcgen.ListVocabKanjiResolvedByVocabIDsRow
	furigana     []sqlcgen.VocabFurigana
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
	rawItems = groupCollectionItemsParentFirst(rawItems)

	// Deduplicate by entry_id keeping first DFS encounter so repeated entries across chapters
	// are neither duplicated nor overwritten by later chapters' overlays.
	seenEntries := make(map[int64]struct{}, len(rawItems))
	var stats SourceBuildStats
	studyItems := make([]sqlcgen.ListCollectionItemsByCollectionIDsRow, 0, len(rawItems))
	for _, item := range rawItems {
		if _, dup := seenEntries[item.EntryID]; dup {
			continue
		}
		seenEntries[item.EntryID] = struct{}{}
		stats.TotalEntries++
		switch entryoverlay.EntryKind(item.EntryKind) {
		case entryoverlay.EntryKindRadical, entryoverlay.EntryKindKanji, entryoverlay.EntryKindVocab:
			studyItems = append(studyItems, item)
		default:
			stats.SkippedUnsupportedEntries++
		}
	}

	if req.MaxEntries != nil && len(studyItems) > *req.MaxEntries {
		if req.Order == OrderShuffledInterleaved && rng != nil {
			rng.Shuffle(len(studyItems), func(i, j int) {
				studyItems[i], studyItems[j] = studyItems[j], studyItems[i]
			})
		}
		studyItems = studyItems[:*req.MaxEntries]
	}

	targetID := colCtx.targetID
	meta := SourceMeta{
		Kind:                  SourceCollection,
		CollectionID:          colCtx.targetPublicID,
		CollectionTitle:       colCtx.targetTitle,
		IncludeSubcollections: req.Collection.IncludeSubcollections,
		ActiveLocale:          activeLocale,
	}

	if len(studyItems) == 0 {
		return ResolvedCardBatch{
			SourceMeta:         meta,
			SourceCollectionID: &targetID,
			Cards:              nil,
			Stats:              stats,
		}, nil
	}

	// Fast-fail before loading entry bundles/overlays if the entry count already guarantees
	// exceeding MaxSessionCards (allowing a 2x buffer for entries that may lack matching facets).
	if len(studyItems) > MaxSessionCards*2 {
		return ResolvedCardBatch{}, newValidationError(ValidationIssue{
			Field: "source",
			Code:  "study.session.too_large",
			Params: map[string]any{
				"cardCount": len(studyItems),
				"maxCards":  MaxSessionCards,
			},
		})
	}

	enabledCardTypes := req.CardTypes
	if len(enabledCardTypes) == 0 {
		enabledCardTypes = DefaultCardTypes
	}
	includeKanjiStrokes := slices.Contains(enabledCardTypes, CardKanjiWriting)

	allEntryIDs := make([]int64, len(studyItems))
	allEntrySet := make(map[int64]struct{}, len(studyItems))
	radicalIDs := make([]int64, 0, len(studyItems))
	kanjiIDs := make([]int64, 0, len(studyItems))
	vocabIDs := make([]int64, 0, len(studyItems))
	usedColSet := make(map[int64]struct{}, len(orderedCols))
	for i, item := range studyItems {
		allEntryIDs[i] = item.EntryID
		allEntrySet[item.EntryID] = struct{}{}
		switch entryoverlay.EntryKind(item.EntryKind) {
		case entryoverlay.EntryKindRadical:
			radicalIDs = append(radicalIDs, item.EntryID)
		case entryoverlay.EntryKindVocab:
			vocabIDs = append(vocabIDs, item.EntryID)
		case entryoverlay.EntryKindKanji:
			kanjiIDs = append(kanjiIDs, item.EntryID)
		}
		usedColSet[item.CollectionID] = struct{}{}
	}
	usedColIDs := make([]int64, 0, len(usedColSet))
	for cid := range usedColSet {
		usedColIDs = append(usedColIDs, cid)
	}

	var radicalBundles map[int64]*radicalBundle
	if len(radicalIDs) > 0 {
		radicalBundles, err = loadRadicalBundles(ctx, q, radicalIDs, activeLocale)
		if err != nil {
			return ResolvedCardBatch{}, err
		}
	}
	var kanjiBundles map[int64]*kanjiBundle
	if len(kanjiIDs) > 0 {
		kanjiBundles, err = loadKanjiBundles(ctx, q, kanjiIDs, includeKanjiStrokes)
		if err != nil {
			return ResolvedCardBatch{}, err
		}
	}
	var vocabBundles map[int64]*vocabBundle
	if len(vocabIDs) > 0 {
		vocabBundles, err = loadVocabBundles(ctx, q, vocabIDs, activeLocale)
		if err != nil {
			return ResolvedCardBatch{}, err
		}
	}
	overlays, err := loadDeckOverlaysByCollectionIDs(ctx, q, usedColIDs, allEntryIDs, colCtx.enabledLocales)
	if err != nil {
		return ResolvedCardBatch{}, err
	}
	chipMeanings, err := resolveChipDisplayMeanings(
		ctx,
		q,
		colCtx,
		activeLocale,
		rawItems,
		radicalBundles,
		kanjiBundles,
		vocabBundles,
		usedColSet,
		allEntrySet,
		overlays,
	)
	if err != nil {
		return ResolvedCardBatch{}, err
	}

	cards := make([]GeneratedCard, 0, len(studyItems)*2)
	for _, item := range studyItems {
		colInfo := colByID[item.CollectionID]
		srcColID := colInfo.id
		deckOv, err := buildDeckOverlayForItem(item, overlays[colEntryKey{collectionID: item.CollectionID, entryID: item.EntryID}], colCtx.enabledLocales)
		if err != nil {
			return ResolvedCardBatch{}, err
		}

		var subj SubjectContext
		switch entryoverlay.EntryKind(item.EntryKind) {
		case entryoverlay.EntryKindRadical:
			rb, ok := radicalBundles[item.EntryID]
			if !ok {
				stats.SkippedNoMatchingFacetEntries++
				continue
			}
			canonical, err := buildCanonicalRadicalEntry(rb)
			if err != nil {
				return ResolvedCardBatch{}, err
			}
			resolved := entryoverlay.ResolveDeck(canonical, deckOv, activeLocale, colCtx.primaryLocale, colCtx.enabledLocales)
			positions := make([]string, 0, len(rb.positions))
			for _, pos := range rb.positions {
				positions = append(positions, pos.Position)
			}
			var originKanji *RadicalOriginKanjiRef
			if rb.originKanji != nil {
				primaryMeaning := rb.originKanji.PrimaryMeaning
				if resolvedMeaning, ok := chipMeanings[rb.originKanji.KanjiID]; ok && resolvedMeaning != "" {
					primaryMeaning = resolvedMeaning
				}
				originKanji = &RadicalOriginKanjiRef{
					EntryID:        rb.originKanji.KanjiPublicID,
					Character:      rb.originKanji.Character,
					PrimaryMeaning: primaryMeaning,
				}
			}
			subj = SubjectContext{
				EntryID:                  rb.row.ID,
				EntryPublicID:            rb.row.PublicID,
				EntryKind:                entryoverlay.EntryKindRadical,
				Character:                rb.row.Character.String,
				Slug:                     rb.row.Slug,
				JapaneseName:             rb.row.JapaneseName,
				StrokeCount:              int(rb.row.StrokeCount),
				KangxiNumber:             nullInt64ToPtr(rb.row.KangxiNumber),
				Positions:                positions,
				OriginKanji:              originKanji,
				SourceCollectionID:       &srcColID,
				SourceCollectionPublicID: colInfo.publicID,
				SourceCollectionTitle:    colInfo.title,
				Effective:                resolved,
			}
		case entryoverlay.EntryKindVocab:
			vb, ok := vocabBundles[item.EntryID]
			if !ok {
				stats.SkippedNoMatchingFacetEntries++
				continue
			}
			canonical, err := buildCanonicalVocabEntry(vb)
			if err != nil {
				return ResolvedCardBatch{}, err
			}
			resolved := entryoverlay.ResolveDeck(canonical, deckOv, activeLocale, colCtx.primaryLocale, colCtx.enabledLocales)
			if !hasExplicitVocabReadingOverlay(deckOv) {
				resolved.Readings = selectVocabAnchorReading(vb, resolved.Readings)
			}
			subj = SubjectContext{
				EntryID:                  vb.row.ID,
				EntryPublicID:            vb.row.PublicID,
				EntryKind:                entryoverlay.EntryKindVocab,
				DisplayForm:              vb.row.DisplayForm,
				PrimaryReading:           vb.row.PrimaryReading,
				UsuallyKana:              vb.row.UsuallyKana != 0,
				FuriganaSegments:         pickVocabFuriganaSegments(vb),
				VocabSenses:              mapVocabSenseRefs(vb, resolved),
				VocabKanji:               mapVocabKanjiChipRefs(vb.kanji, chipMeanings),
				ParentKanjiID:            nullStringToPtr(item.ParentEntryPublicID),
				SourceCollectionID:       &srcColID,
				SourceCollectionPublicID: colInfo.publicID,
				SourceCollectionTitle:    colInfo.title,
				Effective:                resolved,
			}
		case entryoverlay.EntryKindKanji:
			kb, ok := kanjiBundles[item.EntryID]
			if !ok {
				stats.SkippedNoMatchingFacetEntries++
				continue
			}
			canonical, err := buildCanonicalKanjiEntry(kb)
			if err != nil {
				return ResolvedCardBatch{}, err
			}
			resolved := entryoverlay.ResolveDeck(canonical, deckOv, activeLocale, colCtx.primaryLocale, colCtx.enabledLocales)
			subj = SubjectContext{
				EntryID:                  kb.row.ID,
				EntryPublicID:            kb.row.PublicID,
				EntryKind:                entryoverlay.EntryKindKanji,
				Character:                kb.row.Character,
				StrokeCount:              int(kb.row.StrokeCount),
				StrokePaths:              kb.strokes,
				JLPTLevel:                nullInt64ToPtr(kb.row.JlptLevel),
				JoyoGrade:                nullInt64ToPtr(kb.row.JoyoGrade),
				SourceCollectionID:       &srcColID,
				SourceCollectionPublicID: colInfo.publicID,
				SourceCollectionTitle:    colInfo.title,
				Effective:                resolved,
				Components:               mapCardComponents(kb.components, activeLocale, colCtx.primaryLocale, chipMeanings),
			}
		default:
			stats.SkippedUnsupportedEntries++
			continue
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

func loadRadicalBundles(ctx context.Context, q *sqlcgen.Queries, radicalIDs []int64, activeLocale string) (map[int64]*radicalBundle, error) {
	bundles := make(map[int64]*radicalBundle, len(radicalIDs))
	for chunk := range slices.Chunk(radicalIDs, sqlBatchChunkSize) {
		radRows, err := q.ListRadicalsByIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("study: list radicals: %w", err)
		}
		for _, r := range radRows {
			bundles[r.ID] = &radicalBundle{row: r}
		}
		translations, err := q.ListRadicalTranslationsByIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("study: list radical translations: %w", err)
		}
		for _, tr := range translations {
			if b, ok := bundles[tr.RadicalID]; ok {
				b.translations = append(b.translations, tr)
			}
		}
		positions, err := q.ListRadicalPositionsByIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("study: list radical positions: %w", err)
		}
		for _, pos := range positions {
			if b, ok := bundles[pos.RadicalID]; ok {
				b.positions = append(b.positions, pos)
			}
		}
		origins, err := q.ListRadicalOriginKanjiByRadicalIDs(ctx, sqlcgen.ListRadicalOriginKanjiByRadicalIDsParams{
			ActiveLocale: activeLocale,
			RadicalIds:   chunk,
		})
		if err != nil {
			return nil, fmt.Errorf("study: list radical origin kanji: %w", err)
		}
		for _, orig := range origins {
			if b, ok := bundles[orig.RadicalID]; ok {
				origCopy := orig
				b.originKanji = &origCopy
			}
		}
	}
	return bundles, nil
}

func buildCanonicalRadicalMeanings(rows []sqlcgen.RadicalTranslation) []entryoverlay.CanonicalMeaning {
	meanings := make([]entryoverlay.CanonicalMeaning, 0, len(rows))
	for i, tr := range rows {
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
	return meanings
}

func buildCanonicalRadicalEntry(rb *radicalBundle) (entryoverlay.CanonicalEntry, error) {
	mmByLoc := make(map[string]*richtext.Document, len(rb.translations))
	for _, tr := range rb.translations {
		mm, err := richtext.ParseStored(tr.Mnemonic)
		if err != nil {
			return entryoverlay.CanonicalEntry{}, fmt.Errorf("study: parse radical mnemonic: %w", err)
		}
		if mm != nil {
			mmByLoc[tr.Locale] = mm
		}
	}
	return entryoverlay.CanonicalEntry{
		Kind:             entryoverlay.EntryKindRadical,
		Meanings:         buildCanonicalRadicalMeanings(rb.translations),
		MeaningMnemonics: mmByLoc,
	}, nil
}

func loadKanjiBundles(ctx context.Context, q *sqlcgen.Queries, kanjiIDs []int64, includeStrokes bool) (map[int64]*kanjiBundle, error) {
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
		if includeStrokes {
			strokes, err := q.ListKanjiStrokesByKanjiIDs(ctx, chunk)
			if err != nil {
				return nil, fmt.Errorf("study: list kanji strokes: %w", err)
			}
			for _, st := range strokes {
				if b, ok := bundles[st.KanjiID]; ok {
					b.strokes = append(b.strokes, st.SvgPath)
				}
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

func buildCanonicalKanjiMeanings(rows []sqlcgen.KanjiMeaning) []entryoverlay.CanonicalMeaning {
	meanings := make([]entryoverlay.CanonicalMeaning, 0, len(rows))
	for _, m := range rows {
		meanings = append(meanings, entryoverlay.CanonicalMeaning{
			Locale:    m.Locale,
			Meaning:   m.Meaning,
			IsPrimary: m.IsPrimary != 0,
			SortOrder: int(m.SortOrder),
		})
	}
	return meanings
}

func buildCanonicalKanjiEntry(kb *kanjiBundle) (entryoverlay.CanonicalEntry, error) {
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
	meaningMnemonics := make(map[string]*richtext.Document, len(kb.translations))
	readingMnemonics := make(map[string]*richtext.Document, len(kb.translations))
	for _, tr := range kb.translations {
		mm, err := richtext.ParseStored(tr.MeaningMnemonic)
		if err != nil {
			return entryoverlay.CanonicalEntry{}, fmt.Errorf("study: parse kanji meaning mnemonic: %w", err)
		}
		rm, err := richtext.ParseStored(tr.ReadingMnemonic)
		if err != nil {
			return entryoverlay.CanonicalEntry{}, fmt.Errorf("study: parse kanji reading mnemonic: %w", err)
		}
		if mm != nil {
			meaningMnemonics[tr.Locale] = mm
		}
		if rm != nil {
			readingMnemonics[tr.Locale] = rm
		}
	}
	return entryoverlay.CanonicalEntry{
		Kind:             entryoverlay.EntryKindKanji,
		Readings:         readings,
		Meanings:         buildCanonicalKanjiMeanings(kb.meanings),
		MeaningMnemonics: meaningMnemonics,
		ReadingMnemonics: readingMnemonics,
	}, nil
}

func buildDeckOverlayForItem(
	item sqlcgen.ListCollectionItemsByCollectionIDsRow,
	ov *deckOverlayBundle,
	enabledLocales []string,
) (*entryoverlay.DeckOverlay, error) {
	noteDoc, err := richtext.ParseStored(item.Note)
	if err != nil {
		return nil, fmt.Errorf("study: parse item note: %w", err)
	}
	if ov == nil && noteDoc == nil && item.ReadingSelectionMode == string(entryoverlay.SelectionAllExceptHidden) {
		return nil, nil
	}
	out := &entryoverlay.DeckOverlay{
		ReadingSelectionMode: entryoverlay.SelectionMode(item.ReadingSelectionMode),
		Note:                 noteDoc,
		Translations:         make(map[string]entryoverlay.DeckLocaleOverlay, len(enabledLocales)),
	}
	if ov == nil {
		return out, nil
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
			mm, err := richtext.ParseStored(trRow.MeaningMnemonic)
			if err != nil {
				return nil, fmt.Errorf("study: parse overlay meaning mnemonic: %w", err)
			}
			rm, err := richtext.ParseStored(trRow.ReadingMnemonic)
			if err != nil {
				return nil, fmt.Errorf("study: parse overlay reading mnemonic: %w", err)
			}
			locOv.MeaningSelectionMode = entryoverlay.SelectionMode(trRow.MeaningSelectionMode)
			locOv.MeaningMnemonic = mm
			locOv.ReadingMnemonic = rm
		}
		if len(synRows) > 0 {
			locOv.Synonyms = make([]string, 0, len(synRows))
			for _, s := range synRows {
				locOv.Synonyms = append(locOv.Synonyms, s.Synonym)
			}
		}
		out.Translations[loc] = locOv
	}
	return out, nil
}

func resolveChipDisplayMeanings(
	ctx context.Context,
	q *sqlcgen.Queries,
	colCtx resolvedCollectionContext,
	activeLocale string,
	rawItems []sqlcgen.ListCollectionItemsByCollectionIDsRow,
	radicalBundles map[int64]*radicalBundle,
	kanjiBundles map[int64]*kanjiBundle,
	vocabBundles map[int64]*vocabBundle,
	loadedCols map[int64]struct{},
	loadedEntries map[int64]struct{},
	existingOverlays map[colEntryKey]*deckOverlayBundle,
) (map[int64]string, error) {
	chipKinds := make(map[int64]entryoverlay.EntryKind)
	for _, kb := range kanjiBundles {
		for _, comp := range kb.components {
			switch entryoverlay.EntryKind(comp.ComponentKind) {
			case entryoverlay.EntryKindRadical:
				chipKinds[comp.ComponentID] = entryoverlay.EntryKindRadical
			case entryoverlay.EntryKindKanji:
				chipKinds[comp.ComponentID] = entryoverlay.EntryKindKanji
			}
		}
	}
	for _, rb := range radicalBundles {
		if rb.originKanji != nil {
			chipKinds[rb.originKanji.KanjiID] = entryoverlay.EntryKindKanji
		}
	}
	for _, vb := range vocabBundles {
		for _, kr := range vb.kanji {
			if kr.InPrimaryForm == 1 {
				chipKinds[kr.KanjiID] = entryoverlay.EntryKindKanji
			}
		}
	}
	if len(chipKinds) == 0 {
		return nil, nil
	}

	// First DFS encounter in rawItems (before MaxEntries truncation) wins.
	winColByEntry := make(map[int64]int64, len(chipKinds))
	for _, item := range rawItems {
		if _, needed := chipKinds[item.EntryID]; !needed {
			continue
		}
		if _, already := winColByEntry[item.EntryID]; !already {
			winColByEntry[item.EntryID] = item.CollectionID
		}
	}

	// For chip entries absent from rawItems, inherit the earliest DFS encounter in earlier tree collections.
	missingEntryIDs := make([]int64, 0, len(chipKinds)-len(winColByEntry))
	for entryID := range chipKinds {
		if _, ok := winColByEntry[entryID]; !ok {
			missingEntryIDs = append(missingEntryIDs, entryID)
		}
	}
	if len(missingEntryIDs) > 0 {
		slices.Sort(missingEntryIDs)
		earlierCols, err := q.ListEarlierTreeCollections(ctx, colCtx.targetID)
		if err != nil {
			return nil, fmt.Errorf("study: list earlier tree collections: %w", err)
		}
		if len(earlierCols) > 0 {
			earlierColIDs := make([]int64, len(earlierCols))
			earlierDFS := make(map[int64]int, len(earlierCols))
			for i, c := range earlierCols {
				earlierColIDs[i] = c.ID
				earlierDFS[c.ID] = i
			}
			bestDFS := make(map[int64]int, len(missingEntryIDs))
			for colChunk := range slices.Chunk(earlierColIDs, sqlBatchChunkSize) {
				for entryChunk := range slices.Chunk(missingEntryIDs, sqlBatchChunkSize) {
					rows, err := q.ListCoveredEntriesInEarlierCollections(ctx, sqlcgen.ListCoveredEntriesInEarlierCollectionsParams{
						EarlierCollectionIds: colChunk,
						EntryIds:             entryChunk,
					})
					if err != nil {
						return nil, fmt.Errorf("study: list covered entries in earlier collections: %w", err)
					}
					for _, row := range rows {
						dfsIdx, ok := earlierDFS[row.CollectionID]
						if !ok {
							continue
						}
						if prev, seen := bestDFS[row.EntryID]; !seen || dfsIdx < prev {
							bestDFS[row.EntryID] = dfsIdx
							winColByEntry[row.EntryID] = row.CollectionID
						}
					}
				}
			}
		}
	}

	extraColSet := make(map[int64]struct{})
	extraEntrySet := make(map[int64]struct{})
	for entryID, winColID := range winColByEntry {
		_, colLoaded := loadedCols[winColID]
		_, entryLoaded := loadedEntries[entryID]
		if colLoaded && entryLoaded {
			continue
		}
		extraColSet[winColID] = struct{}{}
		extraEntrySet[entryID] = struct{}{}
	}
	var extraOverlays map[colEntryKey]*deckOverlayBundle
	if len(extraColSet) > 0 && len(extraEntrySet) > 0 {
		extraColIDs := make([]int64, 0, len(extraColSet))
		for cid := range extraColSet {
			extraColIDs = append(extraColIDs, cid)
		}
		extraEntryIDs := make([]int64, 0, len(extraEntrySet))
		for eid := range extraEntrySet {
			extraEntryIDs = append(extraEntryIDs, eid)
		}
		slices.Sort(extraColIDs)
		slices.Sort(extraEntryIDs)
		var err error
		extraOverlays, err = loadDeckOverlaysByCollectionIDs(ctx, q, extraColIDs, extraEntryIDs, colCtx.enabledLocales)
		if err != nil {
			return nil, err
		}
	}

	var missingKanjiIDs []int64
	var missingRadicalIDs []int64
	for entryID, kind := range chipKinds {
		switch kind {
		case entryoverlay.EntryKindKanji:
			if _, ok := kanjiBundles[entryID]; !ok {
				missingKanjiIDs = append(missingKanjiIDs, entryID)
			}
		case entryoverlay.EntryKindRadical:
			if _, ok := radicalBundles[entryID]; !ok {
				missingRadicalIDs = append(missingRadicalIDs, entryID)
			}
		}
	}
	slices.Sort(missingKanjiIDs)
	slices.Sort(missingRadicalIDs)

	extraKanjiMeanings := make(map[int64][]sqlcgen.KanjiMeaning, len(missingKanjiIDs))
	for chunk := range slices.Chunk(missingKanjiIDs, sqlBatchChunkSize) {
		rows, err := q.ListKanjiMeaningsByKanjiIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("study: list chip kanji meanings: %w", err)
		}
		for _, m := range rows {
			extraKanjiMeanings[m.KanjiID] = append(extraKanjiMeanings[m.KanjiID], m)
		}
	}

	extraRadicalTranslations := make(map[int64][]sqlcgen.RadicalTranslation, len(missingRadicalIDs))
	for chunk := range slices.Chunk(missingRadicalIDs, sqlBatchChunkSize) {
		rows, err := q.ListRadicalTranslationsByIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("study: list chip radical translations: %w", err)
		}
		for _, tr := range rows {
			extraRadicalTranslations[tr.RadicalID] = append(extraRadicalTranslations[tr.RadicalID], tr)
		}
	}

	chipMeanings := make(map[int64]string, len(chipKinds))
	for entryID, kind := range chipKinds {
		canonical := entryoverlay.CanonicalEntry{Kind: kind}
		switch kind {
		case entryoverlay.EntryKindKanji:
			if kb, ok := kanjiBundles[entryID]; ok {
				canonical.Meanings = buildCanonicalKanjiMeanings(kb.meanings)
			} else {
				canonical.Meanings = buildCanonicalKanjiMeanings(extraKanjiMeanings[entryID])
			}
		case entryoverlay.EntryKindRadical:
			if rb, ok := radicalBundles[entryID]; ok {
				canonical.Meanings = buildCanonicalRadicalMeanings(rb.translations)
			} else {
				canonical.Meanings = buildCanonicalRadicalMeanings(extraRadicalTranslations[entryID])
			}
		}
		var deckOv *entryoverlay.DeckOverlay
		if winColID, hasCol := winColByEntry[entryID]; hasCol {
			key := colEntryKey{collectionID: winColID, entryID: entryID}
			bundle := existingOverlays[key]
			if bundle == nil && extraOverlays != nil {
				bundle = extraOverlays[key]
			}
			deckOv = buildDeckOverlayForChipMeanings(bundle, colCtx.enabledLocales)
		}
		resolved := entryoverlay.ResolveDeck(canonical, deckOv, activeLocale, colCtx.primaryLocale, colCtx.enabledLocales)
		if primary := entryoverlay.PrimaryDisplayMeaning(resolved.Meanings); primary != "" {
			chipMeanings[entryID] = primary
		}
	}
	return chipMeanings, nil
}

func buildDeckOverlayForChipMeanings(ov *deckOverlayBundle, enabledLocales []string) *entryoverlay.DeckOverlay {
	if ov == nil {
		return nil
	}
	translations := make(map[string]entryoverlay.DeckLocaleOverlay, len(enabledLocales))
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
		}
		if len(synRows) > 0 {
			locOv.Synonyms = make([]string, 0, len(synRows))
			for _, s := range synRows {
				locOv.Synonyms = append(locOv.Synonyms, s.Synonym)
			}
		}
		translations[loc] = locOv
	}
	if len(translations) == 0 {
		return nil
	}
	return &entryoverlay.DeckOverlay{
		Translations: translations,
	}
}

func mapCardComponents(rows []sqlcgen.ListKanjiComponentsResolvedByKanjiIDsRow, activeLocale, primaryLocale string, chipMeanings map[int64]string) []CardComponentRef {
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
		if resolvedMeaning, ok := chipMeanings[r.ComponentID]; ok && resolvedMeaning != "" {
			ref.DisplayName = resolvedMeaning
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

// groupCollectionItemsParentFirst performs a defensive per-collection grouping pass so
// each top-level parent kanji emits its attached component children first (in sort_order),
// then the parent kanji itself, then its attached vocab children (in sort_order):
// Radical/Component -> Kanji -> Vocab.
// Orphan children whose parent is absent from the same collection stay at their original slot.
func groupCollectionItemsParentFirst(rows []sqlcgen.ListCollectionItemsByCollectionIDsRow) []sqlcgen.ListCollectionItemsByCollectionIDsRow {
	if len(rows) <= 1 {
		return rows
	}
	out := make([]sqlcgen.ListCollectionItemsByCollectionIDsRow, 0, len(rows))
	for start := 0; start < len(rows); {
		colID := rows[start].CollectionID
		end := start + 1
		for end < len(rows) && rows[end].CollectionID == colID {
			end++
		}
		group := rows[start:end]
		present := make(map[int64]bool, len(group))
		for _, r := range group {
			present[r.EntryID] = true
		}
		componentsByParent := make(map[int64][]sqlcgen.ListCollectionItemsByCollectionIDsRow)
		vocabByParent := make(map[int64][]sqlcgen.ListCollectionItemsByCollectionIDsRow)
		isAttached := make(map[int64]bool)
		for _, r := range group {
			if r.ParentEntryID.Valid && r.ParentEntryID.Int64 != r.EntryID && present[r.ParentEntryID.Int64] {
				pid := r.ParentEntryID.Int64
				if r.ParentRole.Valid && r.ParentRole.String == "component" {
					componentsByParent[pid] = append(componentsByParent[pid], r)
				} else {
					vocabByParent[pid] = append(vocabByParent[pid], r)
				}
				isAttached[r.EntryID] = true
			}
		}
		for _, r := range group {
			if isAttached[r.EntryID] {
				continue
			}
			if comps := componentsByParent[r.EntryID]; len(comps) > 0 {
				out = append(out, comps...)
			}
			out = append(out, r)
			if vocabs := vocabByParent[r.EntryID]; len(vocabs) > 0 {
				out = append(out, vocabs...)
			}
		}
		start = end
	}
	return out
}

func loadVocabBundles(ctx context.Context, q *sqlcgen.Queries, vocabIDs []int64, locale string) (map[int64]*vocabBundle, error) {
	bundles := make(map[int64]*vocabBundle, len(vocabIDs))
	for chunk := range slices.Chunk(vocabIDs, sqlBatchChunkSize) {
		vRows, err := q.ListVocabByIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("study: list vocab: %w", err)
		}
		for _, r := range vRows {
			bundles[r.ID] = &vocabBundle{row: r}
		}
		readings, err := q.ListVocabReadingsByVocabIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("study: list vocab readings: %w", err)
		}
		for _, r := range readings {
			if b, ok := bundles[r.VocabID]; ok {
				b.readings = append(b.readings, r)
			}
		}
		senses, err := q.ListVocabSensesByVocabIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("study: list vocab senses: %w", err)
		}
		for _, s := range senses {
			if b, ok := bundles[s.VocabID]; ok {
				b.senses = append(b.senses, s)
			}
		}
		glosses, err := q.ListVocabSenseGlossesByVocabIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("study: list vocab sense glosses: %w", err)
		}
		for _, g := range glosses {
			if b, ok := bundles[g.VocabID]; ok {
				b.glosses = append(b.glosses, g)
			}
		}
		tags, err := q.ListVocabSenseTagsByVocabIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("study: list vocab sense tags: %w", err)
		}
		for _, t := range tags {
			if b, ok := bundles[t.VocabID]; ok {
				b.tags = append(b.tags, t)
			}
		}
		translations, err := q.ListVocabTranslationsByVocabIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("study: list vocab translations: %w", err)
		}
		for _, tr := range translations {
			if b, ok := bundles[tr.VocabID]; ok {
				b.translations = append(b.translations, tr)
			}
		}
		kanjiRows, err := q.ListVocabKanjiResolvedByVocabIDs(ctx, sqlcgen.ListVocabKanjiResolvedByVocabIDsParams{
			Locale:   locale,
			VocabIds: chunk,
		})
		if err != nil {
			return nil, fmt.Errorf("study: list vocab kanji: %w", err)
		}
		for _, kr := range kanjiRows {
			if b, ok := bundles[kr.VocabID]; ok {
				b.kanji = append(b.kanji, kr)
			}
		}
		fRows, err := q.ListVocabFuriganaByVocabIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("study: list vocab furigana: %w", err)
		}
		for _, fr := range fRows {
			if b, ok := bundles[fr.VocabID]; ok {
				b.furigana = append(b.furigana, fr)
			}
		}
	}
	return bundles, nil
}

func buildCanonicalVocabEntry(vb *vocabBundle) (entryoverlay.CanonicalEntry, error) {
	usuallyKana := vb.row.UsuallyKana != 0
	readings := make([]entryoverlay.CanonicalReading, 0, len(vb.readings))
	for _, r := range vb.readings {
		if r.IsSearchOnly != 0 {
			continue
		}
		if !usuallyKana && r.NoKanji != 0 {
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
	minSenseByLoc := make(map[string]int64, 4)
	for _, g := range vb.glosses {
		if cur, ok := minSenseByLoc[g.Locale]; !ok || g.SenseSortOrder < cur {
			minSenseByLoc[g.Locale] = g.SenseSortOrder
		}
	}
	meanings := make([]entryoverlay.CanonicalMeaning, 0, len(vb.glosses))
	seenGloss := make(map[entryoverlay.MeaningRule]struct{}, len(vb.glosses))
	for _, g := range vb.glosses {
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
	meaningMnemonics := make(map[string]*richtext.Document, len(vb.translations))
	readingMnemonics := make(map[string]*richtext.Document, len(vb.translations))
	for _, tr := range vb.translations {
		mm, err := richtext.ParseStored(tr.MeaningMnemonic)
		if err != nil {
			return entryoverlay.CanonicalEntry{}, fmt.Errorf("study: parse vocab meaning mnemonic: %w", err)
		}
		rm, err := richtext.ParseStored(tr.ReadingMnemonic)
		if err != nil {
			return entryoverlay.CanonicalEntry{}, fmt.Errorf("study: parse vocab reading mnemonic: %w", err)
		}
		if mm != nil {
			meaningMnemonics[tr.Locale] = mm
		}
		if rm != nil {
			readingMnemonics[tr.Locale] = rm
		}
	}
	return entryoverlay.CanonicalEntry{
		Kind:             entryoverlay.EntryKindVocab,
		Readings:         readings,
		Meanings:         meanings,
		MeaningMnemonics: meaningMnemonics,
		ReadingMnemonics: readingMnemonics,
	}, nil
}

func pickVocabFuriganaSegments(vb *vocabBundle) []FuriganaSegment {
	if len(vb.furigana) > 0 {
		return decodeVocabFuriganaSegments(vb.furigana[0].SegmentsJson, vb.row.DisplayForm)
	}
	return decodeVocabFuriganaSegments("", vb.row.DisplayForm)
}

func hasExplicitVocabReadingOverlay(ov *entryoverlay.DeckOverlay) bool {
	if ov == nil {
		return false
	}
	if ov.ReadingSelectionMode == entryoverlay.SelectionSelectedOnly {
		return true
	}
	return len(ov.ReadingRules) > 0 || len(ov.CustomReadings) > 0
}

func selectVocabAnchorReading(vb *vocabBundle, resolved []entryoverlay.EffectiveReading) []entryoverlay.EffectiveReading {
	if len(resolved) <= 1 {
		return resolved
	}

	if primary := entryoverlay.NormalizeKey(vb.row.PrimaryReading); primary != "" {
		for _, r := range resolved {
			if entryoverlay.NormalizeKey(r.Reading) == primary {
				return []entryoverlay.EffectiveReading{r}
			}
		}
	}

	usuallyKana := vb.row.UsuallyKana != 0
	commonByReading := make(map[string]bool, len(vb.readings))
	for _, vr := range vb.readings {
		if vr.IsSearchOnly != 0 || (!usuallyKana && vr.NoKanji != 0) {
			continue
		}
		if vr.IsCommon != 0 {
			commonByReading[entryoverlay.NormalizeKey(vr.Reading)] = true
		}
	}

	best := resolved[0]
	bestRank := vocabReadingAnchorRank(best, commonByReading)
	for _, r := range resolved[1:] {
		rank := vocabReadingAnchorRank(r, commonByReading)
		if rank < bestRank ||
			(rank == bestRank && (r.SortOrder < best.SortOrder ||
				(r.SortOrder == best.SortOrder && r.Reading < best.Reading))) {
			best = r
			bestRank = rank
		}
	}
	return []entryoverlay.EffectiveReading{best}
}

func vocabReadingAnchorRank(r entryoverlay.EffectiveReading, commonByReading map[string]bool) int {
	if r.IsPrimary {
		return 0
	}
	if commonByReading[entryoverlay.NormalizeKey(r.Reading)] {
		return 1
	}
	return 2
}

func mapVocabSenseRefs(vb *vocabBundle, resolved entryoverlay.EffectiveDeckResult) []VocabSenseRef {
	if len(vb.senses) == 0 {
		return make([]VocabSenseRef, 0)
	}
	activeBaseNorms := make(map[string]struct{}, len(resolved.Meanings))
	for _, m := range resolved.Meanings {
		if m.Source != entryoverlay.SourceBase {
			continue
		}
		if key := entryoverlay.NormalizeKey(m.Meaning); key != "" {
			activeBaseNorms[key] = struct{}{}
		}
	}
	if len(activeBaseNorms) == 0 {
		return make([]VocabSenseRef, 0)
	}

	chosenLocale := resolved.ResolvedMeaningLocale
	if chosenLocale == "" {
		chosenLocale = resolved.ActiveLocale
	}

	posBySense := make(map[int64][]string, len(vb.senses))
	for _, tr := range vb.tags {
		if tr.TagKind == "pos" {
			posBySense[tr.SenseID] = append(posBySense[tr.SenseID], tr.Code)
		}
	}
	glossBySense := make(map[int64][]string, len(vb.senses))
	seenPerSense := make(map[int64]map[string]struct{}, len(vb.senses))
	for _, gr := range vb.glosses {
		if strings.TrimSpace(gr.Locale) != chosenLocale {
			continue
		}
		gloss := strings.TrimSpace(gr.Gloss)
		if gloss == "" {
			continue
		}
		normKey := entryoverlay.NormalizeKey(gloss)
		if _, active := activeBaseNorms[normKey]; !active {
			continue
		}
		seen := seenPerSense[gr.SenseID]
		if seen == nil {
			seen = make(map[string]struct{})
			seenPerSense[gr.SenseID] = seen
		}
		if _, dup := seen[normKey]; dup {
			continue
		}
		seen[normKey] = struct{}{}
		glossBySense[gr.SenseID] = append(glossBySense[gr.SenseID], gloss)
	}

	out := make([]VocabSenseRef, 0, len(vb.senses))
	for _, s := range vb.senses {
		glosses := glossBySense[s.ID]
		if len(glosses) == 0 {
			continue
		}
		pos := posBySense[s.ID]
		if pos == nil {
			pos = make([]string, 0)
		}
		out = append(out, VocabSenseRef{
			SortOrder: int(s.SortOrder),
			POS:       pos,
			Glosses:   glosses,
		})
	}
	return out
}

func mapVocabKanjiChipRefs(rows []sqlcgen.ListVocabKanjiResolvedByVocabIDsRow, chipMeanings map[int64]string) []VocabKanjiChipRef {
	if len(rows) == 0 {
		return make([]VocabKanjiChipRef, 0)
	}
	out := make([]VocabKanjiChipRef, 0, len(rows))
	for _, r := range rows {
		if r.InPrimaryForm != 1 {
			continue
		}
		primaryMeaning := r.PrimaryMeaning
		if resolvedMeaning, ok := chipMeanings[r.KanjiID]; ok && resolvedMeaning != "" {
			primaryMeaning = resolvedMeaning
		}
		out = append(out, VocabKanjiChipRef{
			EntryID:        r.KanjiPublicID,
			Character:      r.Character,
			PrimaryMeaning: primaryMeaning,
		})
	}
	return out
}
