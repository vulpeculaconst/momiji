package srs

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/internal/furigana"
	"github.com/vulpeculaconst/momiji/internal/studycard"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

type builtLessonEntry struct {
	position                   int
	entryInternalID            int64
	entryPublicID              string
	entryKind                  entryoverlay.EntryKind
	originCollectionInternalID *int64
	originCollectionPublicID   string
	originLocale               string
	payloadVersion             int
	payload                    any
}

type builtLessonBatch struct {
	entries   []builtLessonEntry
	quizCards []studycard.GeneratedCard
}

type normalizedReadingKey struct {
	readingNorm string
	okurigana   string
}

type deckIntroGroup struct {
	rootID     int64
	locale     string
	candidates []LessonCandidateEntry
}

// buildLessonEntries constructs intro-sheet payloads (enriched with StrokePaths,
// deck-attached vocab previews, and read-only vocab_kanji_readings hints) alongside
// quiz cards filtered strictly to each candidate's active unlearned facets.
func buildLessonEntries(
	ctx context.Context,
	q *sqlcgen.Queries,
	builders *studycard.BuilderRegistry,
	candidates []LessonCandidateEntry,
) (builtLessonBatch, error) {
	if len(candidates) == 0 {
		return builtLessonBatch{}, nil
	}
	if builders == nil {
		builders = studycard.DefaultBuilderRegistry()
	}

	type groupKey struct {
		rootID int64
		locale string
	}
	groups := make([]*deckIntroGroup, 0)
	groupByKey := make(map[groupKey]*deckIntroGroup)
	indexByEntryID := make(map[int64]int, len(candidates))

	for i, cand := range candidates {
		indexByEntryID[cand.EntryInternalID] = i
		k := groupKey{rootID: cand.OriginCollectionInternalID, locale: cand.OriginLocale}
		g, ok := groupByKey[k]
		if !ok {
			g = &deckIntroGroup{rootID: k.rootID, locale: k.locale}
			groupByKey[k] = g
			groups = append(groups, g)
		}
		g.candidates = append(g.candidates, cand)
	}

	entries := make([]builtLessonEntry, len(candidates))
	present := make([]bool, len(candidates))
	quizCards := make([]studycard.GeneratedCard, 0, len(candidates)*2)

	for _, g := range groups {
		var (
			built []builtLessonEntry
			cards []studycard.GeneratedCard
			err   error
		)
		if g.rootID > 0 {
			built, cards, err = buildDeckGroupIntroAndCards(ctx, q, builders, g)
		} else {
			built, cards, err = buildCanonicalGroupIntroAndCards(ctx, q, builders, g)
		}
		if err != nil {
			return builtLessonBatch{}, err
		}
		for _, e := range built {
			idx := indexByEntryID[e.entryInternalID]
			e.position = idx
			entries[idx] = e
			present[idx] = true
		}
		quizCards = append(quizCards, cards...)
	}

	compacted := make([]builtLessonEntry, 0, len(entries))
	for i, ok := range present {
		if !ok {
			continue
		}
		e := entries[i]
		e.position = len(compacted)
		compacted = append(compacted, e)
	}

	return builtLessonBatch{
		entries:   compacted,
		quizCards: quizCards,
	}, nil
}

func buildDeckGroupIntroAndCards(
	ctx context.Context,
	q *sqlcgen.Queries,
	builders *studycard.BuilderRegistry,
	group *deckIntroGroup,
) ([]builtLessonEntry, []studycard.GeneratedCard, error) {
	rootRow, err := q.GetCollectionByID(ctx, group.rootID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return buildCanonicalGroupIntroAndCards(ctx, q, builders, group)
		}
		return nil, nil, fmt.Errorf("srs: get root collection for intro: %w", err)
	}
	locales, err := q.ListCollectionLocales(ctx, rootRow.ID)
	if err != nil {
		return nil, nil, fmt.Errorf("srs: list collection locales for intro: %w", err)
	}
	primaryLocale := rootRow.PrimaryLocale.String
	if primaryLocale == "" {
		primaryLocale = "en"
	}
	if len(locales) == 0 {
		locales = []string{primaryLocale}
	}
	rootColCtx := studycard.ResolvedCollectionContext{
		TargetID:       rootRow.ID,
		TargetPublicID: rootRow.PublicID,
		TargetTitle:    rootRow.Title,
		PrimaryLocale:  primaryLocale,
		EnabledLocales: locales,
	}
	activeLocale := entryoverlay.ResolveActiveDeckLocale(group.locale, rootColCtx.EnabledLocales, rootColCtx.PrimaryLocale)

	orderedCols, err := studycard.CollectOrderedCollections(ctx, q, rootColCtx, true)
	if err != nil {
		return nil, nil, err
	}
	if len(orderedCols) > MaxSubtreeCollections {
		return nil, nil, newValidationError(ValidationIssue{
			Field: "collectionId",
			Code:  "srs.deck.too_large",
			Params: map[string]any{
				"collections": len(orderedCols),
				"max":         MaxSubtreeCollections,
			},
		})
	}
	colIDs := make([]int64, len(orderedCols))
	colByID := make(map[int64]studycard.CollectionNodeInfo, len(orderedCols))
	for _, c := range orderedCols {
		colIDs[c.DFSIndex] = c.ID
		colByID[c.ID] = c
	}

	var rawItems []sqlcgen.ListCollectionItemsByCollectionIDsRow
	for chunk := range slices.Chunk(colIDs, sqlBatchChunkSize) {
		part, err := q.ListCollectionItemsByCollectionIDs(ctx, chunk)
		if err != nil {
			return nil, nil, fmt.Errorf("srs: list collection items for intro: %w", err)
		}
		rawItems = append(rawItems, part...)
	}
	slices.SortFunc(rawItems, func(a, b sqlcgen.ListCollectionItemsByCollectionIDsRow) int {
		if c := cmp.Compare(colByID[a.CollectionID].DFSIndex, colByID[b.CollectionID].DFSIndex); c != 0 {
			return c
		}
		if c := cmp.Compare(a.SortOrder, b.SortOrder); c != 0 {
			return c
		}
		return cmp.Compare(a.EntryPublicID, b.EntryPublicID)
	})
	rawItems = studycard.GroupCollectionItemsParentFirst(rawItems)

	winItemByEntry := make(map[int64]sqlcgen.ListCollectionItemsByCollectionIDsRow, len(rawItems))
	for _, item := range rawItems {
		if _, exists := winItemByEntry[item.EntryID]; !exists {
			winItemByEntry[item.EntryID] = item
		}
	}

	var (
		allEntryIDs     = make([]int64, 0, len(group.candidates))
		allEntrySet     = make(map[int64]struct{}, len(group.candidates))
		radicalIDs      []int64
		kanjiIDs        []int64
		vocabIDs        []int64
		selectedKanjiID = make(map[int64]struct{})
		usedColSet      = make(map[int64]struct{})
		fallbackCands   []LessonCandidateEntry
	)
	for _, cand := range group.candidates {
		item, ok := winItemByEntry[cand.EntryInternalID]
		if !ok {
			fallbackCands = append(fallbackCands, cand)
			continue
		}
		allEntryIDs = append(allEntryIDs, cand.EntryInternalID)
		allEntrySet[cand.EntryInternalID] = struct{}{}
		usedColSet[item.CollectionID] = struct{}{}
		switch cand.EntryKind {
		case entryoverlay.EntryKindRadical:
			radicalIDs = append(radicalIDs, cand.EntryInternalID)
		case entryoverlay.EntryKindKanji:
			kanjiIDs = append(kanjiIDs, cand.EntryInternalID)
			selectedKanjiID[cand.EntryInternalID] = struct{}{}
		case entryoverlay.EntryKindVocab:
			vocabIDs = append(vocabIDs, cand.EntryInternalID)
		}
	}

	// Collect attached vocab IDs for selected kanji in deck DFS order.
	attachedVocabByKanji := make(map[int64][]int64, len(selectedKanjiID))
	seenAttached := make(map[int64]map[int64]struct{}, len(selectedKanjiID))
	attachedVocabIDSet := make(map[int64]struct{})
	for _, item := range rawItems {
		if entryoverlay.EntryKind(item.EntryKind) != entryoverlay.EntryKindVocab {
			continue
		}
		if !item.ParentEntryID.Valid || item.ParentRole.String != "vocab" {
			continue
		}
		kid := item.ParentEntryID.Int64
		if _, wanted := selectedKanjiID[kid]; !wanted {
			continue
		}
		seen := seenAttached[kid]
		if seen == nil {
			seen = make(map[int64]struct{})
			seenAttached[kid] = seen
		}
		if _, dup := seen[item.EntryID]; dup {
			continue
		}
		seen[item.EntryID] = struct{}{}
		attachedVocabByKanji[kid] = append(attachedVocabByKanji[kid], item.EntryID)
		attachedVocabIDSet[item.EntryID] = struct{}{}
	}

	usedColIDs := make([]int64, 0, len(usedColSet))
	for cid := range usedColSet {
		usedColIDs = append(usedColIDs, cid)
	}

	var radicalBundles map[int64]*studycard.RadicalBundle
	if len(radicalIDs) > 0 {
		radicalBundles, err = studycard.LoadRadicalBundles(ctx, q, radicalIDs, activeLocale)
		if err != nil {
			return nil, nil, err
		}
	}
	var kanjiBundles map[int64]*studycard.KanjiBundle
	if len(kanjiIDs) > 0 {
		// Always load stroke paths for Kanji Intro progressive-fade guided trace.
		kanjiBundles, err = studycard.LoadKanjiBundles(ctx, q, kanjiIDs, true)
		if err != nil {
			return nil, nil, err
		}
	}
	var vocabBundles map[int64]*studycard.VocabBundle
	if len(vocabIDs) > 0 {
		vocabBundles, err = studycard.LoadVocabBundles(ctx, q, vocabIDs, activeLocale)
		if err != nil {
			return nil, nil, err
		}
	}

	var overlays map[studycard.ColEntryKey]*studycard.DeckOverlayBundle
	if len(usedColIDs) > 0 && len(allEntryIDs) > 0 {
		overlays, err = studycard.LoadDeckOverlaysByCollectionIDs(ctx, q, usedColIDs, allEntryIDs, rootColCtx.EnabledLocales)
		if err != nil {
			return nil, nil, err
		}
	}

	chipMeanings, err := studycard.ResolveChipDisplayMeanings(
		ctx,
		q,
		rootColCtx,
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
		return nil, nil, err
	}

	// Build SubjectContext map for all deck candidates.
	subjects := make(map[int64]studycard.SubjectContext, len(allEntryIDs))
	parentKanjiByVocab := make(map[int64]*string, len(vocabIDs))
	for _, cand := range group.candidates {
		item, ok := winItemByEntry[cand.EntryInternalID]
		if !ok {
			continue
		}
		colInfo := colByID[item.CollectionID]
		srcColID := colInfo.ID
		deckOv, err := studycard.BuildDeckOverlayForItem(
			item,
			overlays[studycard.ColEntryKey{CollectionID: item.CollectionID, EntryID: item.EntryID}],
			rootColCtx.EnabledLocales,
		)
		if err != nil {
			return nil, nil, err
		}

		switch cand.EntryKind {
		case entryoverlay.EntryKindRadical:
			rb, ok := radicalBundles[cand.EntryInternalID]
			if !ok {
				continue
			}
			canonical, err := studycard.BuildCanonicalRadicalEntry(rb)
			if err != nil {
				return nil, nil, err
			}
			resolved := entryoverlay.ResolveDeck(canonical, deckOv, activeLocale, rootColCtx.PrimaryLocale, rootColCtx.EnabledLocales)
			positions := make([]string, 0, len(rb.Positions))
			for _, pos := range rb.Positions {
				positions = append(positions, pos.Position)
			}
			var originKanji *studycard.RadicalOriginKanjiRef
			if rb.OriginKanji != nil {
				primaryMeaning := rb.OriginKanji.PrimaryMeaning
				if rm, ok := chipMeanings[rb.OriginKanji.KanjiID]; ok && rm != "" {
					primaryMeaning = rm
				}
				originKanji = &studycard.RadicalOriginKanjiRef{
					EntryID:        rb.OriginKanji.KanjiPublicID,
					Character:      rb.OriginKanji.Character,
					PrimaryMeaning: primaryMeaning,
				}
			}
			subjects[rb.Row.ID] = studycard.SubjectContext{
				EntryID:                  rb.Row.ID,
				EntryPublicID:            rb.Row.PublicID,
				EntryKind:                entryoverlay.EntryKindRadical,
				Character:                rb.Row.Character.String,
				Slug:                     rb.Row.Slug,
				JapaneseName:             rb.Row.JapaneseName,
				StrokeCount:              int(rb.Row.StrokeCount),
				KangxiNumber:             studycard.NullInt64ToPtr(rb.Row.KangxiNumber),
				Positions:                positions,
				OriginKanji:              originKanji,
				SourceCollectionID:       &srcColID,
				SourceCollectionPublicID: colInfo.PublicID,
				SourceCollectionTitle:    colInfo.Title,
				Effective:                resolved,
			}

		case entryoverlay.EntryKindKanji:
			kb, ok := kanjiBundles[cand.EntryInternalID]
			if !ok {
				continue
			}
			canonical, err := studycard.BuildCanonicalKanjiEntry(kb)
			if err != nil {
				return nil, nil, err
			}
			resolved := entryoverlay.ResolveDeck(canonical, deckOv, activeLocale, rootColCtx.PrimaryLocale, rootColCtx.EnabledLocales)
			subjects[kb.Row.ID] = studycard.SubjectContext{
				EntryID:                  kb.Row.ID,
				EntryPublicID:            kb.Row.PublicID,
				EntryKind:                entryoverlay.EntryKindKanji,
				Character:                kb.Row.Character,
				StrokeCount:              int(kb.Row.StrokeCount),
				StrokePaths:              kb.Strokes,
				JLPTLevel:                studycard.NullInt64ToPtr(kb.Row.JlptLevel),
				JoyoGrade:                studycard.NullInt64ToPtr(kb.Row.JoyoGrade),
				SourceCollectionID:       &srcColID,
				SourceCollectionPublicID: colInfo.PublicID,
				SourceCollectionTitle:    colInfo.Title,
				Effective:                resolved,
				Components:               studycard.MapCardComponents(kb.Components, activeLocale, rootColCtx.PrimaryLocale, chipMeanings),
			}

		case entryoverlay.EntryKindVocab:
			vb, ok := vocabBundles[cand.EntryInternalID]
			if !ok {
				continue
			}
			canonical, err := studycard.BuildCanonicalVocabEntry(vb)
			if err != nil {
				return nil, nil, err
			}
			resolved := entryoverlay.ResolveDeck(canonical, deckOv, activeLocale, rootColCtx.PrimaryLocale, rootColCtx.EnabledLocales)
			if !studycard.HasExplicitVocabReadingOverlay(deckOv) {
				resolved.Readings = studycard.SelectVocabAnchorReading(vb, resolved.Readings)
			}
			var parentKanjiID *string
			if item.ParentRole.String == "vocab" {
				parentKanjiID = studycard.NullStringToPtr(item.ParentEntryPublicID)
			}
			parentKanjiByVocab[vb.Row.ID] = parentKanjiID
			subjects[vb.Row.ID] = studycard.SubjectContext{
				EntryID:                  vb.Row.ID,
				EntryPublicID:            vb.Row.PublicID,
				EntryKind:                entryoverlay.EntryKindVocab,
				DisplayForm:              vb.Row.DisplayForm,
				PrimaryReading:           vb.Row.PrimaryReading,
				UsuallyKana:              vb.Row.UsuallyKana != 0,
				FuriganaSegments:         studycard.PickVocabFuriganaSegments(vb),
				VocabSenses:              studycard.MapVocabSenseRefs(vb, resolved),
				VocabKanji:               studycard.MapVocabKanjiChipRefs(vb.Kanji, chipMeanings),
				ParentKanjiID:            parentKanjiID,
				SourceCollectionID:       &srcColID,
				SourceCollectionPublicID: colInfo.PublicID,
				SourceCollectionTitle:    colInfo.Title,
				Effective:                resolved,
			}
		}
	}

	// Load read-only vocab_kanji_readings hints for selected vocab + attached vocab.
	allHintVocabIDs := make([]int64, 0, len(vocabIDs)+len(attachedVocabIDSet))
	seenHintVocab := make(map[int64]struct{}, len(vocabIDs)+len(attachedVocabIDSet))
	for _, vid := range vocabIDs {
		if _, dup := seenHintVocab[vid]; !dup {
			seenHintVocab[vid] = struct{}{}
			allHintVocabIDs = append(allHintVocabIDs, vid)
		}
	}
	attachedVocabIDs := make([]int64, 0, len(attachedVocabIDSet))
	for vid := range attachedVocabIDSet {
		attachedVocabIDs = append(attachedVocabIDs, vid)
		if _, dup := seenHintVocab[vid]; !dup {
			seenHintVocab[vid] = struct{}{}
			allHintVocabIDs = append(allHintVocabIDs, vid)
		}
	}

	vkrByVocab, err := loadPrimaryVocabKanjiReadings(ctx, q, allHintVocabIDs)
	if err != nil {
		return nil, nil, err
	}

	// Determine active reading sets for all kanji referenced by vocab_kanji_readings hints.
	kanjiReadingSets := make(map[int64]map[normalizedReadingKey]bool, len(kanjiIDs))
	for _, kid := range kanjiIDs {
		if subj, ok := subjects[kid]; ok {
			kanjiReadingSets[kid] = buildNormalizedReadingSet(subj.Effective.Readings)
		}
	}
	extraHintKanjiIDs := make([]int64, 0)
	seenExtraKanji := make(map[int64]struct{})
	for _, vid := range vocabIDs {
		for _, r := range vkrByVocab[vid] {
			if _, exists := kanjiReadingSets[r.KanjiID]; exists {
				continue
			}
			if _, dup := seenExtraKanji[r.KanjiID]; dup {
				continue
			}
			seenExtraKanji[r.KanjiID] = struct{}{}
			extraHintKanjiIDs = append(extraHintKanjiIDs, r.KanjiID)
		}
	}
	if err := populateExtraKanjiReadingSets(ctx, q, rootColCtx, activeLocale, winItemByEntry, extraHintKanjiIDs, kanjiReadingSets); err != nil {
		return nil, nil, err
	}

	attachedPreviews, err := buildAttachedVocabPreviews(ctx, q, rootColCtx, activeLocale, winItemByEntry, attachedVocabByKanji, attachedVocabIDs, vkrByVocab, kanjiReadingSets)
	if err != nil {
		return nil, nil, err
	}

	built := make([]builtLessonEntry, 0, len(group.candidates))
	quizCards := make([]studycard.GeneratedCard, 0, len(group.candidates)*2)

	for _, cand := range group.candidates {
		subj, ok := subjects[cand.EntryInternalID]
		if !ok {
			continue
		}
		originID := rootColCtx.TargetID
		var introPayload any
		switch cand.EntryKind {
		case entryoverlay.EntryKindRadical:
			introPayload = buildRadicalIntroPayload(subj)
		case entryoverlay.EntryKindKanji:
			introPayload = buildKanjiIntroPayload(subj, attachedPreviews[cand.EntryInternalID])
		case entryoverlay.EntryKindVocab:
			hints := mapVocabKanjiReadingHints(vkrByVocab[cand.EntryInternalID], 0, kanjiReadingSets)
			introPayload = buildVocabIntroPayload(subj, hints, parentKanjiByVocab[cand.EntryInternalID])
		}
		built = append(built, builtLessonEntry{
			entryInternalID:            cand.EntryInternalID,
			entryPublicID:              cand.EntryID,
			entryKind:                  cand.EntryKind,
			originCollectionInternalID: &originID,
			originCollectionPublicID:   rootColCtx.TargetPublicID,
			originLocale:               activeLocale,
			payloadVersion:             PayloadVersionV1,
			payload:                    introPayload,
		})
		quizCards = append(quizCards, buildFilteredQuizCards(builders, subj, cand.Facets)...)
	}

	if len(fallbackCands) > 0 {
		fbGroup := &deckIntroGroup{rootID: 0, locale: activeLocale, candidates: fallbackCands}
		fbBuilt, fbCards, err := buildCanonicalGroupIntroAndCards(ctx, q, builders, fbGroup)
		if err != nil {
			return nil, nil, err
		}
		built = append(built, fbBuilt...)
		quizCards = append(quizCards, fbCards...)
	}

	return built, quizCards, nil
}

func buildCanonicalGroupIntroAndCards(
	ctx context.Context,
	q *sqlcgen.Queries,
	builders *studycard.BuilderRegistry,
	group *deckIntroGroup,
) ([]builtLessonEntry, []studycard.GeneratedCard, error) {
	entryIDs := make([]int64, len(group.candidates))
	vocabIDs := make([]int64, 0, len(group.candidates))
	for i, c := range group.candidates {
		entryIDs[i] = c.EntryInternalID
		if c.EntryKind == entryoverlay.EntryKindVocab {
			vocabIDs = append(vocabIDs, c.EntryInternalID)
		}
	}
	activeLocale := entryoverlay.ResolveActiveDeckLocale(group.locale, entryoverlay.SupportedLocales, "en")

	subjects, err := studycard.ResolveCanonicalSubjects(ctx, q, entryIDs, activeLocale, true)
	if err != nil {
		return nil, nil, err
	}

	vkrByVocab, err := loadPrimaryVocabKanjiReadings(ctx, q, vocabIDs)
	if err != nil {
		return nil, nil, err
	}

	kanjiReadingSets := make(map[int64]map[normalizedReadingKey]bool)
	extraKanjiIDs := make([]int64, 0)
	seenExtra := make(map[int64]struct{})
	for _, cand := range group.candidates {
		if cand.EntryKind == entryoverlay.EntryKindKanji {
			if subj, ok := subjects[cand.EntryInternalID]; ok {
				kanjiReadingSets[cand.EntryInternalID] = buildNormalizedReadingSet(subj.Effective.Readings)
			}
		}
	}
	for _, vid := range vocabIDs {
		for _, r := range vkrByVocab[vid] {
			if _, ok := kanjiReadingSets[r.KanjiID]; ok {
				continue
			}
			if _, dup := seenExtra[r.KanjiID]; dup {
				continue
			}
			seenExtra[r.KanjiID] = struct{}{}
			extraKanjiIDs = append(extraKanjiIDs, r.KanjiID)
		}
	}
	if err := populateCanonicalPrimaryKanjiReadingSets(ctx, q, extraKanjiIDs, kanjiReadingSets); err != nil {
		return nil, nil, err
	}

	built := make([]builtLessonEntry, 0, len(group.candidates))
	quizCards := make([]studycard.GeneratedCard, 0, len(group.candidates)*2)

	for _, cand := range group.candidates {
		subj, ok := subjects[cand.EntryInternalID]
		if !ok {
			continue
		}
		var introPayload any
		switch cand.EntryKind {
		case entryoverlay.EntryKindRadical:
			introPayload = buildRadicalIntroPayload(subj)
		case entryoverlay.EntryKindKanji:
			introPayload = buildKanjiIntroPayload(subj, make([]AttachedVocabPreview, 0))
		case entryoverlay.EntryKindVocab:
			hints := mapVocabKanjiReadingHints(vkrByVocab[cand.EntryInternalID], 0, kanjiReadingSets)
			introPayload = buildVocabIntroPayload(subj, hints, nil)
		}
		built = append(built, builtLessonEntry{
			entryInternalID:            cand.EntryInternalID,
			entryPublicID:              cand.EntryID,
			entryKind:                  cand.EntryKind,
			originCollectionInternalID: nil,
			originCollectionPublicID:   "",
			originLocale:               activeLocale,
			payloadVersion:             PayloadVersionV1,
			payload:                    introPayload,
		})
		quizCards = append(quizCards, buildFilteredQuizCards(builders, subj, cand.Facets)...)
	}
	return built, quizCards, nil
}

func loadPrimaryVocabKanjiReadings(
	ctx context.Context,
	q *sqlcgen.Queries,
	vocabIDs []int64,
) (map[int64][]sqlcgen.ListVocabKanjiReadingsByVocabIDsRow, error) {
	out := make(map[int64][]sqlcgen.ListVocabKanjiReadingsByVocabIDsRow, len(vocabIDs))
	if len(vocabIDs) == 0 {
		return out, nil
	}
	for chunk := range slices.Chunk(vocabIDs, sqlBatchChunkSize) {
		rows, err := q.ListVocabKanjiReadingsByVocabIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("srs: list vocab kanji readings: %w", err)
		}
		for _, r := range rows {
			if r.InPrimaryPair != 1 {
				continue
			}
			out[r.VocabID] = append(out[r.VocabID], r)
		}
	}
	return out, nil
}

func populateExtraKanjiReadingSets(
	ctx context.Context,
	q *sqlcgen.Queries,
	rootColCtx studycard.ResolvedCollectionContext,
	activeLocale string,
	winItemByEntry map[int64]sqlcgen.ListCollectionItemsByCollectionIDsRow,
	kanjiIDs []int64,
	dst map[int64]map[normalizedReadingKey]bool,
) error {
	if len(kanjiIDs) == 0 {
		return nil
	}
	var inDeckIDs []int64
	var canonicalIDs []int64
	inDeckColSet := make(map[int64]struct{})
	for _, kid := range kanjiIDs {
		if item, ok := winItemByEntry[kid]; ok {
			inDeckIDs = append(inDeckIDs, kid)
			inDeckColSet[item.CollectionID] = struct{}{}
		} else {
			canonicalIDs = append(canonicalIDs, kid)
		}
	}

	if len(inDeckIDs) > 0 {
		colIDs := make([]int64, 0, len(inDeckColSet))
		for cid := range inDeckColSet {
			colIDs = append(colIDs, cid)
		}
		infoByID, _, err := loadKanjiEligibility(ctx, q, inDeckIDs, false)
		if err != nil {
			return err
		}
		overlays, err := studycard.LoadDeckOverlaysByCollectionIDs(ctx, q, colIDs, inDeckIDs, rootColCtx.EnabledLocales)
		if err != nil {
			return err
		}
		for _, kid := range inDeckIDs {
			item := winItemByEntry[kid]
			info := infoByID[kid]
			if info == nil {
				dst[kid] = make(map[normalizedReadingKey]bool)
				continue
			}
			deckOv, err := studycard.BuildDeckOverlayForItem(
				item,
				overlays[studycard.ColEntryKey{CollectionID: item.CollectionID, EntryID: kid}],
				rootColCtx.EnabledLocales,
			)
			if err != nil {
				return err
			}
			canonical := entryoverlay.CanonicalEntry{
				Kind:     entryoverlay.EntryKindKanji,
				Meanings: info.meanings,
				Readings: info.readings,
			}
			resolved := entryoverlay.ResolveDeck(canonical, deckOv, activeLocale, rootColCtx.PrimaryLocale, rootColCtx.EnabledLocales)
			// Respect explicit deck reading selection (even empty "via vocab only") without falling back to canonical.
			dst[kid] = buildNormalizedReadingSet(resolved.Readings)
		}
	}

	return populateCanonicalPrimaryKanjiReadingSets(ctx, q, canonicalIDs, dst)
}

func populateCanonicalPrimaryKanjiReadingSets(
	ctx context.Context,
	q *sqlcgen.Queries,
	kanjiIDs []int64,
	dst map[int64]map[normalizedReadingKey]bool,
) error {
	if len(kanjiIDs) == 0 {
		return nil
	}
	for chunk := range slices.Chunk(kanjiIDs, sqlBatchChunkSize) {
		rows, err := q.ListKanjiReadingsByKanjiIDs(ctx, chunk)
		if err != nil {
			return fmt.Errorf("srs: list canonical kanji readings for hints: %w", err)
		}
		for _, r := range rows {
			if r.IsPrimary == 0 {
				continue
			}
			set := dst[r.KanjiID]
			if set == nil {
				set = make(map[normalizedReadingKey]bool)
				dst[r.KanjiID] = set
			}
			set[normalizedReadingKey{
				readingNorm: furigana.NormalizeReadingKana(r.Reading),
				okurigana:   furigana.NormalizeReadingKana(r.Okurigana),
			}] = true
		}
	}
	return nil
}

func buildNormalizedReadingSet(readings []entryoverlay.EffectiveReading) map[normalizedReadingKey]bool {
	set := make(map[normalizedReadingKey]bool, len(readings))
	for _, r := range readings {
		norm := furigana.NormalizeReadingKana(r.Reading)
		if norm == "" {
			continue
		}
		set[normalizedReadingKey{
			readingNorm: norm,
			okurigana:   furigana.NormalizeReadingKana(r.Okurigana),
		}] = true
	}
	return set
}

func buildAttachedVocabPreviews(
	ctx context.Context,
	q *sqlcgen.Queries,
	rootColCtx studycard.ResolvedCollectionContext,
	activeLocale string,
	winItemByEntry map[int64]sqlcgen.ListCollectionItemsByCollectionIDsRow,
	attachedVocabByKanji map[int64][]int64,
	attachedVocabIDs []int64,
	vkrByVocab map[int64][]sqlcgen.ListVocabKanjiReadingsByVocabIDsRow,
	kanjiReadingSets map[int64]map[normalizedReadingKey]bool,
) (map[int64][]AttachedVocabPreview, error) {
	out := make(map[int64][]AttachedVocabPreview, len(attachedVocabByKanji))
	if len(attachedVocabIDs) == 0 {
		return out, nil
	}

	vocabInfo, err := loadVocabEligibility(ctx, q, attachedVocabIDs)
	if err != nil {
		return nil, err
	}
	colSet := make(map[int64]struct{})
	for _, vid := range attachedVocabIDs {
		if item, ok := winItemByEntry[vid]; ok {
			colSet[item.CollectionID] = struct{}{}
		}
	}
	colIDs := make([]int64, 0, len(colSet))
	for cid := range colSet {
		colIDs = append(colIDs, cid)
	}
	var overlays map[studycard.ColEntryKey]*studycard.DeckOverlayBundle
	if len(colIDs) > 0 {
		overlays, err = studycard.LoadDeckOverlaysByCollectionIDs(ctx, q, colIDs, attachedVocabIDs, rootColCtx.EnabledLocales)
		if err != nil {
			return nil, err
		}
	}

	resolvedByVocab := make(map[int64]AttachedVocabPreview, len(attachedVocabIDs))
	for _, vid := range attachedVocabIDs {
		item, hasItem := winItemByEntry[vid]
		info := vocabInfo[vid]
		if !hasItem || info == nil {
			continue
		}
		deckOv, err := studycard.BuildDeckOverlayForItem(
			item,
			overlays[studycard.ColEntryKey{CollectionID: item.CollectionID, EntryID: vid}],
			rootColCtx.EnabledLocales,
		)
		if err != nil {
			return nil, err
		}
		canonical := entryoverlay.CanonicalEntry{
			Kind:     entryoverlay.EntryKindVocab,
			Meanings: info.meanings,
			Readings: info.readings,
		}
		resolved := entryoverlay.ResolveDeck(canonical, deckOv, activeLocale, rootColCtx.PrimaryLocale, rootColCtx.EnabledLocales)
		primaryReading := ""
		if len(info.readings) > 0 {
			for _, r := range info.readings {
				if r.IsPrimary {
					primaryReading = r.Reading
					break
				}
			}
			if primaryReading == "" {
				primaryReading = info.readings[0].Reading
			}
		}
		resolvedByVocab[vid] = AttachedVocabPreview{
			EntryID:        item.EntryPublicID,
			DisplayForm:    info.displayForm,
			PrimaryReading: primaryReading,
			PrimaryMeaning: entryoverlay.PrimaryDisplayMeaning(resolved.Meanings),
		}
	}

	for kid, vids := range attachedVocabByKanji {
		previews := make([]AttachedVocabPreview, 0, len(vids))
		for _, vid := range vids {
			base, ok := resolvedByVocab[vid]
			if !ok {
				continue
			}
			base.Readings = mapVocabKanjiReadingHints(vkrByVocab[vid], kid, kanjiReadingSets)
			previews = append(previews, base)
		}
		out[kid] = previews
	}
	return out, nil
}

func mapVocabKanjiReadingHints(
	rows []sqlcgen.ListVocabKanjiReadingsByVocabIDsRow,
	filterKanjiID int64,
	kanjiReadingSets map[int64]map[normalizedReadingKey]bool,
) []VocabKanjiReadingHint {
	out := make([]VocabKanjiReadingHint, 0, len(rows))
	for _, r := range rows {
		if filterKanjiID > 0 && r.KanjiID != filterKanjiID {
			continue
		}
		var rt *entryoverlay.ReadingType
		if r.ReadingType.Valid && r.ReadingType.String != "" {
			v := entryoverlay.ReadingType(r.ReadingType.String)
			rt = &v
		}
		key := normalizedReadingKey{
			readingNorm: furigana.NormalizeReadingKana(r.ReadingNorm),
			okurigana:   furigana.NormalizeReadingKana(r.Okurigana),
		}
		reused := kanjiReadingSets[r.KanjiID][key]
		out = append(out, VocabKanjiReadingHint{
			KanjiEntryID:    r.KanjiPublicID,
			KanjiCharacter:  r.KanjiCharacter,
			CharIndex:       int(r.CharIndex),
			ReadingKana:     r.ReadingKana,
			ReadingType:     rt,
			IsIrregular:     r.IsIrregular != 0,
			ReusedFromKanji: reused,
			Source:          r.Source,
		})
	}
	return out
}

func buildRadicalIntroPayload(subj studycard.SubjectContext) RadicalIntroPayload {
	positions := slices.Clone(subj.Positions)
	if positions == nil {
		positions = make([]string, 0)
	}
	var origin *studycard.RadicalOriginKanjiRef
	if subj.OriginKanji != nil {
		cp := *subj.OriginKanji
		origin = &cp
	}
	return RadicalIntroPayload{
		Character:             subj.Character,
		Slug:                  subj.Slug,
		JapaneseName:          subj.JapaneseName,
		StrokeCount:           subj.StrokeCount,
		KangxiNumber:          cloneIntPtr(subj.KangxiNumber),
		Positions:             positions,
		OriginKanji:           origin,
		ActiveLocale:          subj.Effective.ActiveLocale,
		ResolvedMeaningLocale: subj.Effective.ResolvedMeaningLocale,
		Meanings:              buildUniqueMeaningItems(subj.Effective.Meanings),
		MeaningMnemonic:       subj.Effective.MeaningMnemonic,
		MeaningMnemonicLocale: subj.Effective.MeaningMnemonicLocale,
		MeaningMnemonicSource: subj.Effective.MeaningMnemonicSource,
		DeckNote:              subj.Effective.DeckNote,
		SourceCollectionID:    subj.SourceCollectionPublicID,
		SourceCollectionTitle: subj.SourceCollectionTitle,
	}
}

func buildKanjiIntroPayload(subj studycard.SubjectContext, attached []AttachedVocabPreview) KanjiIntroPayload {
	strokePaths := slices.Clone(subj.StrokePaths)
	if strokePaths == nil {
		strokePaths = make([]string, 0)
	}
	components := slices.Clone(subj.Components)
	if components == nil {
		components = make([]studycard.CardComponentRef, 0)
	}
	if attached == nil {
		attached = make([]AttachedVocabPreview, 0)
	}
	grouped := make(map[entryoverlay.ReadingType][]studycard.ReadingItem, len(canonicalKanjiReadingOrder))
	for _, r := range subj.Effective.Readings {
		grouped[r.ReadingType] = append(grouped[r.ReadingType], studycard.ReadingItem{
			Reading:   r.Reading,
			Okurigana: r.Okurigana,
			IsPrimary: r.IsPrimary,
			IsJoyo:    r.IsJoyo,
			Source:    r.Source,
		})
	}
	readings := make([]studycard.ReadingItem, 0, len(subj.Effective.Readings))
	for _, rt := range canonicalKanjiReadingOrder {
		readings = append(readings, grouped[rt]...)
	}
	return KanjiIntroPayload{
		Character:             subj.Character,
		StrokeCount:           subj.StrokeCount,
		StrokePaths:           strokePaths,
		JLPTLevel:             cloneIntPtr(subj.JLPTLevel),
		JoyoGrade:             cloneIntPtr(subj.JoyoGrade),
		Components:            components,
		ActiveLocale:          subj.Effective.ActiveLocale,
		ResolvedMeaningLocale: subj.Effective.ResolvedMeaningLocale,
		Meanings:              buildUniqueMeaningItems(subj.Effective.Meanings),
		Readings:              readings,
		MeaningMnemonic:       subj.Effective.MeaningMnemonic,
		MeaningMnemonicLocale: subj.Effective.MeaningMnemonicLocale,
		MeaningMnemonicSource: subj.Effective.MeaningMnemonicSource,
		ReadingMnemonic:       subj.Effective.ReadingMnemonic,
		ReadingMnemonicLocale: subj.Effective.ReadingMnemonicLocale,
		ReadingMnemonicSource: subj.Effective.ReadingMnemonicSource,
		DeckNote:              subj.Effective.DeckNote,
		AttachedVocab:         attached,
		SourceCollectionID:    subj.SourceCollectionPublicID,
		SourceCollectionTitle: subj.SourceCollectionTitle,
	}
}

func buildVocabIntroPayload(
	subj studycard.SubjectContext,
	hints []VocabKanjiReadingHint,
	parentKanjiID *string,
) VocabIntroPayload {
	furiganaSegs := slices.Clone(subj.FuriganaSegments)
	if furiganaSegs == nil {
		furiganaSegs = make([]studycard.FuriganaSegment, 0)
	}
	senses := slices.Clone(subj.VocabSenses)
	if senses == nil {
		senses = make([]studycard.VocabSenseRef, 0)
	}
	kanji := slices.Clone(subj.VocabKanji)
	if kanji == nil {
		kanji = make([]studycard.VocabKanjiChipRef, 0)
	}
	if hints == nil {
		hints = make([]VocabKanjiReadingHint, 0)
	}
	readings := make([]studycard.ReadingItem, 0, len(subj.Effective.Readings))
	for _, r := range subj.Effective.Readings {
		readings = append(readings, studycard.ReadingItem{
			Reading:   r.Reading,
			Okurigana: r.Okurigana,
			IsPrimary: r.IsPrimary,
			IsJoyo:    r.IsJoyo,
			Source:    r.Source,
		})
	}
	var parentCopy *string
	if parentKanjiID != nil {
		v := *parentKanjiID
		parentCopy = &v
	}
	return VocabIntroPayload{
		DisplayForm:           subj.DisplayForm,
		PrimaryReading:        subj.PrimaryReading,
		FuriganaSegments:      furiganaSegs,
		UsuallyKana:           subj.UsuallyKana,
		ActiveLocale:          subj.Effective.ActiveLocale,
		ResolvedMeaningLocale: subj.Effective.ResolvedMeaningLocale,
		Meanings:              buildUniqueMeaningItems(subj.Effective.Meanings),
		Senses:                senses,
		Readings:              readings,
		Kanji:                 kanji,
		KanjiReadingHints:     hints,
		MeaningMnemonic:       subj.Effective.MeaningMnemonic,
		MeaningMnemonicLocale: subj.Effective.MeaningMnemonicLocale,
		MeaningMnemonicSource: subj.Effective.MeaningMnemonicSource,
		ReadingMnemonic:       subj.Effective.ReadingMnemonic,
		ReadingMnemonicLocale: subj.Effective.ReadingMnemonicLocale,
		ReadingMnemonicSource: subj.Effective.ReadingMnemonicSource,
		DeckNote:              subj.Effective.DeckNote,
		ParentKanjiID:         parentCopy,
		SourceCollectionID:    subj.SourceCollectionPublicID,
		SourceCollectionTitle: subj.SourceCollectionTitle,
	}
}

func buildUniqueMeaningItems(in []entryoverlay.EffectiveMeaning) []studycard.MeaningItem {
	seen := make(map[string]struct{}, len(in))
	out := make([]studycard.MeaningItem, 0, len(in))
	for _, m := range in {
		text := strings.TrimSpace(m.Meaning)
		fields := strings.Fields(text)
		if len(fields) == 0 {
			continue
		}
		key := entryoverlay.NormalizeKey(strings.Join(fields, " "))
		if key == "" {
			continue
		}
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, studycard.MeaningItem{
			Text:      text,
			IsPrimary: m.IsPrimary,
			Source:    m.Source,
		})
	}
	return out
}

func buildFilteredQuizCards(
	builders *studycard.BuilderRegistry,
	subj studycard.SubjectContext,
	facets []LessonCandidateFacet,
) []studycard.GeneratedCard {
	if len(facets) == 0 {
		return nil
	}
	type facetPair struct {
		cardType studycard.CardType
		facetKey string
	}
	allowed := make(map[facetPair]struct{}, len(facets))
	enabledTypes := make([]studycard.CardType, 0, len(facets))
	seenTypes := make(map[studycard.CardType]struct{}, len(facets))
	for _, f := range facets {
		allowed[facetPair{cardType: f.CardType, facetKey: f.FacetKey}] = struct{}{}
		if _, dup := seenTypes[f.CardType]; !dup {
			seenTypes[f.CardType] = struct{}{}
			enabledTypes = append(enabledTypes, f.CardType)
		}
	}
	built := builders.BuildForSubject(subj, enabledTypes)
	out := make([]studycard.GeneratedCard, 0, len(allowed))
	for _, card := range built {
		if _, ok := allowed[facetPair{cardType: card.CardType, facetKey: card.FacetKey}]; ok {
			out = append(out, card)
		}
	}
	return out
}

// hydrateIntroUserOverlays attaches live personal synonyms and mnemonics from
// user_overlays onto decoded lesson intro payloads without mutating stored snapshots.
func hydrateIntroUserOverlays(
	ctx context.Context,
	q *sqlcgen.Queries,
	userID int64,
	entryIDs []int64,
	intros []LessonEntryIntro,
) error {
	if len(entryIDs) != len(intros) {
		return fmt.Errorf("srs: hydrate intro overlay length mismatch: %d intros vs %d entryIDs", len(intros), len(entryIDs))
	}
	if len(intros) == 0 {
		return nil
	}

	uniqueIDs := deduplicateInt64s(entryIDs)
	filtered := make([]int64, 0, len(uniqueIDs))
	for _, id := range uniqueIDs {
		if id > 0 {
			filtered = append(filtered, id)
		}
	}
	if len(filtered) == 0 {
		return nil
	}

	meaningMnemonicByEntry := make(map[int64]*richtext.Document, len(filtered))
	readingMnemonicByEntry := make(map[int64]*richtext.Document, len(filtered))
	synonymsByEntry := make(map[int64][]string, len(filtered))

	for chunk := range slices.Chunk(filtered, sqlBatchChunkSize) {
		overlays, err := q.ListOwnOverlaysByEntryIDs(ctx, sqlcgen.ListOwnOverlaysByEntryIDsParams{
			UserID:   userID,
			EntryIds: chunk,
		})
		if err != nil {
			return fmt.Errorf("srs: list own overlays for intro: %w", err)
		}
		for _, ov := range overlays {
			mm, err := parseStoredRichDoc(ov.MeaningMnemonic)
			if err != nil {
				return err
			}
			rm, err := parseStoredRichDoc(ov.ReadingMnemonic)
			if err != nil {
				return err
			}
			meaningMnemonicByEntry[ov.EntryID] = mm
			readingMnemonicByEntry[ov.EntryID] = rm
		}
		if len(overlays) > 0 {
			syns, err := q.ListOwnOverlaySynonymsByEntryIDs(ctx, sqlcgen.ListOwnOverlaySynonymsByEntryIDsParams{
				UserID:   userID,
				EntryIds: chunk,
			})
			if err != nil {
				return fmt.Errorf("srs: list own overlay synonyms for intro: %w", err)
			}
			for _, syn := range syns {
				synonymsByEntry[syn.EntryID] = append(synonymsByEntry[syn.EntryID], syn.Synonym)
			}
		}
	}

	for i := range intros {
		eid := entryIDs[i]
		if eid <= 0 {
			continue
		}
		switch p := intros[i].Payload.(type) {
		case RadicalIntroPayload:
			p.UserSynonyms = studycard.NonNilStrings(synonymsByEntry[eid])
			p.UserMeaningMnemonic = meaningMnemonicByEntry[eid]
			intros[i].Payload = p
		case KanjiIntroPayload:
			p.UserSynonyms = studycard.NonNilStrings(synonymsByEntry[eid])
			p.UserMeaningMnemonic = meaningMnemonicByEntry[eid]
			p.UserReadingMnemonic = readingMnemonicByEntry[eid]
			intros[i].Payload = p
		case VocabIntroPayload:
			p.UserSynonyms = studycard.NonNilStrings(synonymsByEntry[eid])
			p.UserMeaningMnemonic = meaningMnemonicByEntry[eid]
			p.UserReadingMnemonic = readingMnemonicByEntry[eid]
			intros[i].Payload = p
		}
	}
	return nil
}

func cloneIntPtr(v *int) *int {
	if v == nil {
		return nil
	}
	c := *v
	return &c
}
