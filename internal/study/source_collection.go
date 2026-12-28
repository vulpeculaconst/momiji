package study

import (
	"cmp"
	"context"
	"fmt"
	"math/rand/v2"
	"slices"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/internal/studycard"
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

	colCtx, err := studycard.ResolveAccessibleCollection(ctx, q, actor, req.Collection.CollectionID)
	if err != nil {
		return ResolvedCardBatch{}, err
	}

	activeLocale := entryoverlay.ResolveActiveDeckLocale(req.Locale, colCtx.EnabledLocales, colCtx.PrimaryLocale)

	orderedCols, err := studycard.CollectOrderedCollections(ctx, q, colCtx, req.Collection.IncludeSubcollections)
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
	colByID := make(map[int64]studycard.CollectionNodeInfo, len(orderedCols))
	for _, c := range orderedCols {
		colIDs[c.DFSIndex] = c.ID
		colByID[c.ID] = c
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
		if c := cmp.Compare(colByID[a.CollectionID].DFSIndex, colByID[b.CollectionID].DFSIndex); c != 0 {
			return c
		}
		if c := cmp.Compare(a.SortOrder, b.SortOrder); c != 0 {
			return c
		}
		return cmp.Compare(a.EntryPublicID, b.EntryPublicID)
	})
	rawItems = studycard.GroupCollectionItemsParentFirst(rawItems)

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

	targetID := colCtx.TargetID
	meta := SourceMeta{
		Kind:                  SourceCollection,
		CollectionID:          colCtx.TargetPublicID,
		CollectionTitle:       colCtx.TargetTitle,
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

	var radicalBundles map[int64]*studycard.RadicalBundle
	if len(radicalIDs) > 0 {
		radicalBundles, err = studycard.LoadRadicalBundles(ctx, q, radicalIDs, activeLocale)
		if err != nil {
			return ResolvedCardBatch{}, err
		}
	}
	var kanjiBundles map[int64]*studycard.KanjiBundle
	if len(kanjiIDs) > 0 {
		kanjiBundles, err = studycard.LoadKanjiBundles(ctx, q, kanjiIDs, includeKanjiStrokes)
		if err != nil {
			return ResolvedCardBatch{}, err
		}
	}
	var vocabBundles map[int64]*studycard.VocabBundle
	if len(vocabIDs) > 0 {
		vocabBundles, err = studycard.LoadVocabBundles(ctx, q, vocabIDs, activeLocale)
		if err != nil {
			return ResolvedCardBatch{}, err
		}
	}
	overlays, err := studycard.LoadDeckOverlaysByCollectionIDs(ctx, q, usedColIDs, allEntryIDs, colCtx.EnabledLocales)
	if err != nil {
		return ResolvedCardBatch{}, err
	}
	chipMeanings, err := studycard.ResolveChipDisplayMeanings(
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
		srcColID := colInfo.ID
		deckOv, err := studycard.BuildDeckOverlayForItem(item, overlays[studycard.ColEntryKey{CollectionID: item.CollectionID, EntryID: item.EntryID}], colCtx.EnabledLocales)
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
			canonical, err := studycard.BuildCanonicalRadicalEntry(rb)
			if err != nil {
				return ResolvedCardBatch{}, err
			}
			resolved := entryoverlay.ResolveDeck(canonical, deckOv, activeLocale, colCtx.PrimaryLocale, colCtx.EnabledLocales)
			positions := make([]string, 0, len(rb.Positions))
			for _, pos := range rb.Positions {
				positions = append(positions, pos.Position)
			}
			var originKanji *RadicalOriginKanjiRef
			if rb.OriginKanji != nil {
				primaryMeaning := rb.OriginKanji.PrimaryMeaning
				if resolvedMeaning, ok := chipMeanings[rb.OriginKanji.KanjiID]; ok && resolvedMeaning != "" {
					primaryMeaning = resolvedMeaning
				}
				originKanji = &RadicalOriginKanjiRef{
					EntryID:        rb.OriginKanji.KanjiPublicID,
					Character:      rb.OriginKanji.Character,
					PrimaryMeaning: primaryMeaning,
				}
			}
			subj = SubjectContext{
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
		case entryoverlay.EntryKindVocab:
			vb, ok := vocabBundles[item.EntryID]
			if !ok {
				stats.SkippedNoMatchingFacetEntries++
				continue
			}
			canonical, err := studycard.BuildCanonicalVocabEntry(vb)
			if err != nil {
				return ResolvedCardBatch{}, err
			}
			resolved := entryoverlay.ResolveDeck(canonical, deckOv, activeLocale, colCtx.PrimaryLocale, colCtx.EnabledLocales)
			if !studycard.HasExplicitVocabReadingOverlay(deckOv) {
				resolved.Readings = studycard.SelectVocabAnchorReading(vb, resolved.Readings)
			}
			subj = SubjectContext{
				EntryID:                  vb.Row.ID,
				EntryPublicID:            vb.Row.PublicID,
				EntryKind:                entryoverlay.EntryKindVocab,
				DisplayForm:              vb.Row.DisplayForm,
				PrimaryReading:           vb.Row.PrimaryReading,
				UsuallyKana:              vb.Row.UsuallyKana != 0,
				FuriganaSegments:         studycard.PickVocabFuriganaSegments(vb),
				VocabSenses:              studycard.MapVocabSenseRefs(vb, resolved),
				VocabKanji:               studycard.MapVocabKanjiChipRefs(vb.Kanji, chipMeanings),
				ParentKanjiID:            studycard.NullStringToPtr(item.ParentEntryPublicID),
				SourceCollectionID:       &srcColID,
				SourceCollectionPublicID: colInfo.PublicID,
				SourceCollectionTitle:    colInfo.Title,
				Effective:                resolved,
			}
		case entryoverlay.EntryKindKanji:
			kb, ok := kanjiBundles[item.EntryID]
			if !ok {
				stats.SkippedNoMatchingFacetEntries++
				continue
			}
			canonical, err := studycard.BuildCanonicalKanjiEntry(kb)
			if err != nil {
				return ResolvedCardBatch{}, err
			}
			resolved := entryoverlay.ResolveDeck(canonical, deckOv, activeLocale, colCtx.PrimaryLocale, colCtx.EnabledLocales)
			subj = SubjectContext{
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
				Components:               studycard.MapCardComponents(kb.Components, activeLocale, colCtx.PrimaryLocale, chipMeanings),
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
