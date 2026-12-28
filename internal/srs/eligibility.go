package srs

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/internal/studycard"
)

var canonicalKanjiReadingOrder = []entryoverlay.ReadingType{
	entryoverlay.ReadingTypeOn,
	entryoverlay.ReadingTypeKun,
	entryoverlay.ReadingTypeNanori,
}

type radicalEligibilityInfo struct {
	character string
	meanings  []entryoverlay.CanonicalMeaning
}

type kanjiEligibilityInfo struct {
	readings []entryoverlay.CanonicalReading
	meanings []entryoverlay.CanonicalMeaning
}

type vocabEligibilityInfo struct {
	displayForm string
	usuallyKana bool
	readings    []entryoverlay.CanonicalReading
	meanings    []entryoverlay.CanonicalMeaning
}

// loadDeckEligibleEntries resolves ordered, deduplicated entries and their exact
// eligible FacetDescriptors for an accessible collection subtree without loading
// heavy KanjiVG stroke SVGs or rich mnemonics.
func loadDeckEligibleEntries(
	ctx context.Context,
	q *sqlcgen.Queries,
	colCtx studycard.ResolvedCollectionContext,
	activeLocale string,
	enabledCardTypes []studycard.CardType,
) ([]DeckEligibleEntry, error) {
	orderedCols, err := studycard.CollectOrderedCollections(ctx, q, colCtx, true)
	if err != nil {
		return nil, err
	}
	if len(orderedCols) > MaxSubtreeCollections {
		return nil, newValidationError(ValidationIssue{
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
			return nil, fmt.Errorf("srs: list collection items: %w", err)
		}
		rawItems = append(rawItems, part...)
	}
	if len(rawItems) == 0 {
		return nil, nil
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

	seenEntries := make(map[int64]struct{}, len(rawItems))
	items := make([]sqlcgen.ListCollectionItemsByCollectionIDsRow, 0, len(rawItems))
	for _, item := range rawItems {
		if _, dup := seenEntries[item.EntryID]; dup {
			continue
		}
		seenEntries[item.EntryID] = struct{}{}
		switch entryoverlay.EntryKind(item.EntryKind) {
		case entryoverlay.EntryKindRadical, entryoverlay.EntryKindKanji, entryoverlay.EntryKindVocab:
			items = append(items, item)
		}
	}
	if len(items) == 0 {
		return nil, nil
	}

	allEntryIDs := make([]int64, len(items))
	radicalIDs := make([]int64, 0, len(items))
	kanjiIDs := make([]int64, 0, len(items))
	vocabIDs := make([]int64, 0, len(items))
	usedColSet := make(map[int64]struct{}, len(orderedCols))
	for i, item := range items {
		allEntryIDs[i] = item.EntryID
		usedColSet[item.CollectionID] = struct{}{}
		switch entryoverlay.EntryKind(item.EntryKind) {
		case entryoverlay.EntryKindRadical:
			radicalIDs = append(radicalIDs, item.EntryID)
		case entryoverlay.EntryKindKanji:
			kanjiIDs = append(kanjiIDs, item.EntryID)
		case entryoverlay.EntryKindVocab:
			vocabIDs = append(vocabIDs, item.EntryID)
		}
	}
	usedColIDs := make([]int64, 0, len(usedColSet))
	for cid := range usedColSet {
		usedColIDs = append(usedColIDs, cid)
	}

	includeKanjiWriting := slices.Contains(enabledCardTypes, studycard.CardKanjiWriting)

	radicals, err := loadRadicalEligibility(ctx, q, radicalIDs)
	if err != nil {
		return nil, err
	}
	kanji, hasStrokes, err := loadKanjiEligibility(ctx, q, kanjiIDs, includeKanjiWriting)
	if err != nil {
		return nil, err
	}
	vocab, err := loadVocabEligibility(ctx, q, vocabIDs)
	if err != nil {
		return nil, err
	}
	overlays, err := studycard.LoadDeckOverlaysByCollectionIDs(ctx, q, usedColIDs, allEntryIDs, colCtx.EnabledLocales)
	if err != nil {
		return nil, err
	}

	out := make([]DeckEligibleEntry, 0, len(items))
	for _, item := range items {
		colInfo := colByID[item.CollectionID]
		deckOv, err := studycard.BuildDeckOverlayForItem(
			item,
			overlays[studycard.ColEntryKey{CollectionID: item.CollectionID, EntryID: item.EntryID}],
			colCtx.EnabledLocales,
		)
		if err != nil {
			return nil, err
		}
		hasDivergence := deckOv != nil && !deckOv.IsEmpty(colCtx.EnabledLocales...)

		kind := entryoverlay.EntryKind(item.EntryKind)
		var (
			facets                   []FacetDescriptor
			primaryMeaning           string
			hasRadicalDeckDiv        bool
			radicalCanonicalMeanings []entryoverlay.CanonicalMeaning
		)
		switch kind {
		case entryoverlay.EntryKindRadical:
			info, ok := radicals[item.EntryID]
			if ok {
				canonical := entryoverlay.CanonicalEntry{
					Kind:     entryoverlay.EntryKindRadical,
					Meanings: info.meanings,
				}
				resolved := entryoverlay.ResolveDeck(canonical, deckOv, activeLocale, colCtx.PrimaryLocale, colCtx.EnabledLocales)
				facets = eligibleRadicalFacets(info.character, resolved.Meanings, enabledCardTypes)
				primaryMeaning = entryoverlay.PrimaryDisplayMeaning(resolved.Meanings)
				hasRadicalDeckDiv = hasRadicalDeckOverlayDivergence(deckOv, info.meanings, colCtx.EnabledLocales)
				radicalCanonicalMeanings = info.meanings
			}
		case entryoverlay.EntryKindKanji:
			info, ok := kanji[item.EntryID]
			if ok {
				canonical := entryoverlay.CanonicalEntry{
					Kind:     entryoverlay.EntryKindKanji,
					Meanings: info.meanings,
					Readings: info.readings,
				}
				resolved := entryoverlay.ResolveDeck(canonical, deckOv, activeLocale, colCtx.PrimaryLocale, colCtx.EnabledLocales)
				facets = eligibleKanjiFacets(resolved, hasStrokes[item.EntryID], enabledCardTypes)
				primaryMeaning = entryoverlay.PrimaryDisplayMeaning(resolved.Meanings)
			}
		case entryoverlay.EntryKindVocab:
			info, ok := vocab[item.EntryID]
			if ok {
				canonical := entryoverlay.CanonicalEntry{
					Kind:     entryoverlay.EntryKindVocab,
					Meanings: info.meanings,
					Readings: info.readings,
				}
				resolved := entryoverlay.ResolveDeck(canonical, deckOv, activeLocale, colCtx.PrimaryLocale, colCtx.EnabledLocales)
				facets = eligibleVocabFacets(info.displayForm, info.usuallyKana, resolved, enabledCardTypes)
				primaryMeaning = entryoverlay.PrimaryDisplayMeaning(resolved.Meanings)
			}
		}

		var parentEntryID *int64
		if item.ParentEntryID.Valid {
			pid := item.ParentEntryID.Int64
			parentEntryID = &pid
		}
		out = append(out, DeckEligibleEntry{
			EntryID:                  item.EntryID,
			EntryPublicID:            item.EntryPublicID,
			EntryKind:                kind,
			SourceCollectionID:       colInfo.ID,
			SourceCollectionPublicID: colInfo.PublicID,
			ParentEntryID:            parentEntryID,
			ParentRole:               item.ParentRole.String,
			ActiveLocale:             activeLocale,
			PrimaryMeaning:           primaryMeaning,
			Facets:                   facets,
			HasDeckOverlayDivergence: hasDivergence,
			HasRadicalDeckDivergence: hasRadicalDeckDiv,
			radicalCanonicalMeanings: radicalCanonicalMeanings,
		})
	}
	return out, nil
}

func loadRadicalEligibility(
	ctx context.Context,
	q *sqlcgen.Queries,
	radicalIDs []int64,
) (map[int64]*radicalEligibilityInfo, error) {
	if len(radicalIDs) == 0 {
		return nil, nil
	}
	out := make(map[int64]*radicalEligibilityInfo, len(radicalIDs))
	for chunk := range slices.Chunk(radicalIDs, sqlBatchChunkSize) {
		rows, err := q.ListRadicalEligibilityByIDs(ctx, sqlcgen.ListRadicalEligibilityByIDsParams{
			Locale:     "",
			RadicalIds: chunk,
		})
		if err != nil {
			return nil, fmt.Errorf("srs: list radical eligibility: %w", err)
		}
		for _, row := range rows {
			info, ok := out[row.RadicalID]
			if !ok {
				info = &radicalEligibilityInfo{character: row.Character.String}
				out[row.RadicalID] = info
			}
			if row.Locale.Valid && row.Name.Valid && row.Name.String != "" {
				info.meanings = append(info.meanings, entryoverlay.CanonicalMeaning{
					Locale:    row.Locale.String,
					Meaning:   row.Name.String,
					IsPrimary: true,
					SortOrder: len(info.meanings),
				})
			}
		}
	}
	return out, nil
}

func loadKanjiEligibility(
	ctx context.Context,
	q *sqlcgen.Queries,
	kanjiIDs []int64,
	includeStrokes bool,
) (map[int64]*kanjiEligibilityInfo, map[int64]bool, error) {
	if len(kanjiIDs) == 0 {
		return nil, nil, nil
	}
	out := make(map[int64]*kanjiEligibilityInfo, len(kanjiIDs))
	get := func(id int64) *kanjiEligibilityInfo {
		info, ok := out[id]
		if !ok {
			info = &kanjiEligibilityInfo{}
			out[id] = info
		}
		return info
	}
	var hasStrokes map[int64]bool
	if includeStrokes {
		hasStrokes = make(map[int64]bool, len(kanjiIDs))
	}

	for chunk := range slices.Chunk(kanjiIDs, sqlBatchChunkSize) {
		readings, err := q.ListKanjiReadingTypesByIDs(ctx, chunk)
		if err != nil {
			return nil, nil, fmt.Errorf("srs: list kanji reading types: %w", err)
		}
		for _, r := range readings {
			info := get(r.KanjiID)
			info.readings = append(info.readings, entryoverlay.CanonicalReading{
				ReadingType: entryoverlay.ReadingType(r.ReadingType),
				Reading:     r.Reading,
				Okurigana:   r.Okurigana,
				SortOrder:   len(info.readings),
			})
		}

		meanings, err := q.ListKanjiMeaningSummaryByIDs(ctx, chunk)
		if err != nil {
			return nil, nil, fmt.Errorf("srs: list kanji meaning summary: %w", err)
		}
		for _, m := range meanings {
			info := get(m.KanjiID)
			info.meanings = append(info.meanings, entryoverlay.CanonicalMeaning{
				Locale:    m.Locale,
				Meaning:   m.Meaning,
				IsPrimary: m.IsPrimary != 0,
				SortOrder: len(info.meanings),
			})
		}

		if includeStrokes {
			strokeIDs, err := q.ListKanjiIDsWithStrokes(ctx, chunk)
			if err != nil {
				return nil, nil, fmt.Errorf("srs: list kanji ids with strokes: %w", err)
			}
			for _, id := range strokeIDs {
				hasStrokes[id] = true
				get(id)
			}
		}
	}
	return out, hasStrokes, nil
}

func loadVocabEligibility(
	ctx context.Context,
	q *sqlcgen.Queries,
	vocabIDs []int64,
) (map[int64]*vocabEligibilityInfo, error) {
	if len(vocabIDs) == 0 {
		return nil, nil
	}
	out := make(map[int64]*vocabEligibilityInfo, len(vocabIDs))
	for chunk := range slices.Chunk(vocabIDs, sqlBatchChunkSize) {
		rows, err := q.ListVocabEligibilityByIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("srs: list vocab eligibility: %w", err)
		}
		for _, row := range rows {
			out[row.ID] = &vocabEligibilityInfo{
				displayForm: row.DisplayForm,
				usuallyKana: row.UsuallyKana != 0,
			}
		}

		readings, err := q.ListVocabReadingsByVocabIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("srs: list vocab readings: %w", err)
		}
		for _, r := range readings {
			info, ok := out[r.VocabID]
			if !ok {
				continue
			}
			if r.IsSearchOnly != 0 {
				continue
			}
			if !info.usuallyKana && r.NoKanji != 0 {
				continue
			}
			info.readings = append(info.readings, entryoverlay.CanonicalReading{
				ReadingType: entryoverlay.ReadingTypeVocab,
				Reading:     r.Reading,
				IsPrimary:   r.IsPrimary != 0,
				SortOrder:   int(r.SortOrder),
			})
		}

		glosses, err := q.ListVocabSenseGlossesByVocabIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("srs: list vocab sense glosses: %w", err)
		}
		minSenseByVocabLoc := make(map[vocabLocaleKey]int64, len(chunk))
		for _, g := range glosses {
			k := vocabLocaleKey{vocabID: g.VocabID, locale: g.Locale}
			if cur, ok := minSenseByVocabLoc[k]; !ok || g.SenseSortOrder < cur {
				minSenseByVocabLoc[k] = g.SenseSortOrder
			}
		}
		seenGloss := make(map[vocabGlossKey]struct{}, len(glosses))
		for _, g := range glosses {
			info, ok := out[g.VocabID]
			if !ok {
				continue
			}
			norm := entryoverlay.NormalizeKey(g.Gloss)
			if norm == "" {
				continue
			}
			gk := vocabGlossKey{vocabID: g.VocabID, locale: g.Locale, norm: norm}
			if _, dup := seenGloss[gk]; dup {
				continue
			}
			seenGloss[gk] = struct{}{}
			info.meanings = append(info.meanings, entryoverlay.CanonicalMeaning{
				Locale:    g.Locale,
				Meaning:   g.Gloss,
				IsPrimary: g.SenseSortOrder == minSenseByVocabLoc[vocabLocaleKey{vocabID: g.VocabID, locale: g.Locale}] && g.IsExpl == 0,
				SortOrder: len(info.meanings),
			})
		}
	}
	return out, nil
}

type vocabLocaleKey struct {
	vocabID int64
	locale  string
}

type vocabGlossKey struct {
	vocabID int64
	locale  string
	norm    string
}

func eligibleRadicalFacets(
	character string,
	meanings []entryoverlay.EffectiveMeaning,
	enabledCardTypes []studycard.CardType,
) []FacetDescriptor {
	if !slices.Contains(enabledCardTypes, studycard.CardRadicalNaming) {
		return nil
	}
	if strings.TrimSpace(character) == "" || !hasNonEmptyMeaning(meanings) {
		return nil
	}
	return []FacetDescriptor{{
		CardType: studycard.CardRadicalNaming,
		FacetKey: "name",
	}}
}

func eligibleKanjiFacets(
	resolved entryoverlay.EffectiveDeckResult,
	hasStrokes bool,
	enabledCardTypes []studycard.CardType,
) []FacetDescriptor {
	var out []FacetDescriptor
	for _, ct := range enabledCardTypes {
		switch ct {
		case studycard.CardKanjiMeaning:
			if hasNonEmptyMeaning(resolved.Meanings) {
				out = append(out, FacetDescriptor{
					CardType: studycard.CardKanjiMeaning,
					FacetKey: "meaning",
				})
			}
		case studycard.CardKanjiReading:
			if len(resolved.Readings) == 0 {
				continue
			}
			present := make(map[entryoverlay.ReadingType]bool, len(canonicalKanjiReadingOrder))
			for _, r := range resolved.Readings {
				present[r.ReadingType] = true
			}
			for _, rt := range canonicalKanjiReadingOrder {
				if present[rt] {
					out = append(out, FacetDescriptor{
						CardType: studycard.CardKanjiReading,
						FacetKey: "reading:" + string(rt),
					})
				}
			}
		case studycard.CardKanjiWriting:
			if hasStrokes {
				out = append(out, FacetDescriptor{
					CardType: studycard.CardKanjiWriting,
					FacetKey: "writing",
				})
			}
		}
	}
	return out
}

func eligibleVocabFacets(
	displayForm string,
	usuallyKana bool,
	resolved entryoverlay.EffectiveDeckResult,
	enabledCardTypes []studycard.CardType,
) []FacetDescriptor {
	var out []FacetDescriptor
	for _, ct := range enabledCardTypes {
		switch ct {
		case studycard.CardVocabMeaning:
			if hasNonEmptyMeaning(resolved.Meanings) {
				out = append(out, FacetDescriptor{
					CardType: studycard.CardVocabMeaning,
					FacetKey: "meaning",
				})
			}
		case studycard.CardVocabReading:
			if !usuallyKana && containsHan(displayForm) && len(resolved.Readings) > 0 {
				out = append(out, FacetDescriptor{
					CardType: studycard.CardVocabReading,
					FacetKey: "reading:vocab",
				})
			}
		}
	}
	return out
}

func hasNonEmptyMeaning(meanings []entryoverlay.EffectiveMeaning) bool {
	for _, m := range meanings {
		fields := strings.Fields(m.Meaning)
		if len(fields) == 0 {
			continue
		}
		if entryoverlay.NormalizeKey(strings.Join(fields, " ")) != "" {
			return true
		}
	}
	return false
}

func containsHan(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}

// hasRadicalDeckOverlayDivergence reports whether a radical's deck overlay carries
// semantic divergence that blocks Layer 2 identical-glyph equivalence (kanji -> radical):
// non-empty meaning_mnemonic, any synonym, or selected_only hiding a canonical name.
func hasRadicalDeckOverlayDivergence(
	deckOv *entryoverlay.DeckOverlay,
	canonicalMeanings []entryoverlay.CanonicalMeaning,
	enabledLocales []string,
) bool {
	if deckOv == nil {
		return false
	}
	locales := enabledLocales
	if len(locales) == 0 {
		locales = make([]string, 0, len(deckOv.Translations))
		for loc := range deckOv.Translations {
			locales = append(locales, loc)
		}
	}
	for _, loc := range locales {
		tr, ok := deckOv.Translations[loc]
		if !ok {
			continue
		}
		if tr.MeaningMnemonic != nil {
			return true
		}
		for _, syn := range tr.Synonyms {
			if entryoverlay.NormalizeKey(syn) != "" {
				return true
			}
		}
		if tr.MeaningSelectionMode == entryoverlay.SelectionSelectedOnly &&
			selectedOnlyHidesCanonical(canonicalMeanings, loc, tr.MeaningRules) {
			return true
		}
	}
	return false
}

func selectedOnlyHidesCanonical(
	canonicalMeanings []entryoverlay.CanonicalMeaning,
	locale string,
	rules []string,
) bool {
	allowed := make(map[string]struct{}, len(rules))
	for _, r := range rules {
		if k := entryoverlay.NormalizeKey(r); k != "" {
			allowed[k] = struct{}{}
		}
	}
	for _, m := range canonicalMeanings {
		if strings.TrimSpace(m.Locale) != locale {
			continue
		}
		norm := entryoverlay.NormalizeKey(m.Meaning)
		if norm == "" {
			continue
		}
		if _, ok := allowed[norm]; !ok {
			return true
		}
	}
	return false
}
