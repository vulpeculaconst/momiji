package srs

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

type userRadicalOverlayInfo struct {
	hasMeaningMnemonic bool
	hasSynonym         bool
	selectedOnly       bool
	allowedByLocale    map[string][]string
}

func (u userRadicalOverlayInfo) hidesCanonical(
	canonicalMeanings []entryoverlay.CanonicalMeaning,
	enabledLocales []string,
) bool {
	if !u.selectedOnly {
		return false
	}
	locales := enabledLocales
	if len(locales) == 0 {
		seen := make(map[string]struct{}, len(canonicalMeanings))
		for _, m := range canonicalMeanings {
			loc := strings.TrimSpace(m.Locale)
			if loc == "" {
				continue
			}
			if _, ok := seen[loc]; ok {
				continue
			}
			seen[loc] = struct{}{}
			locales = append(locales, loc)
		}
	}
	for _, loc := range locales {
		if selectedOnlyHidesCanonical(canonicalMeanings, loc, u.allowedByLocale[loc]) {
			return true
		}
	}
	return false
}

func (u userRadicalOverlayInfo) hasDivergence(
	canonicalMeanings []entryoverlay.CanonicalMeaning,
	enabledLocales []string,
) bool {
	return u.hasMeaningMnemonic || u.hasSynonym || u.hidesCanonical(canonicalMeanings, enabledLocales)
}

type prereqEvaluation struct {
	orderedEntries          []DeckEligibleEntry
	missingByEntry          map[int64][]MissingPrerequisite
	coveredByIdenticalKanji map[int64]bool
}

// evaluateDeckPrerequisites computes the deck-present prerequisite graph across an
// entire root deck tree, enforces Layer 2 identical-glyph equivalence (kanji -> radical),
// orders entries topologically with cycle protection, and reports unsatisfied prerequisites.
func evaluateDeckPrerequisites(
	ctx context.Context,
	q *sqlcgen.Queries,
	userID int64,
	entries []DeckEligibleEntry,
	enabledLocales []string,
	thresholdDays float64,
	cardsByKey map[entryFacetKey]sqlcgen.ListOwnSRSCardsByEntryIDsRow,
	queriedCardEntryIDs map[int64]struct{},
	sharedLayer2 *layer2PrereqContext,
) (prereqEvaluation, error) {
	if len(entries) == 0 {
		return prereqEvaluation{}, nil
	}

	entryByID := make(map[int64]DeckEligibleEntry, len(entries))
	radicalIDs := make([]int64, 0, len(entries))
	kanjiIDs := make([]int64, 0, len(entries))
	vocabIDs := make([]int64, 0, len(entries))
	for _, e := range entries {
		entryByID[e.EntryID] = e
		switch e.EntryKind {
		case entryoverlay.EntryKindRadical:
			radicalIDs = append(radicalIDs, e.EntryID)
		case entryoverlay.EntryKindKanji:
			kanjiIDs = append(kanjiIDs, e.EntryID)
		case entryoverlay.EntryKindVocab:
			vocabIDs = append(vocabIDs, e.EntryID)
		}
	}

	deps, err := buildDeckPrereqGraph(ctx, q, entries, entryByID, kanjiIDs, vocabIDs)
	if err != nil {
		return prereqEvaluation{}, err
	}

	layer2 := sharedLayer2
	if layer2 == nil && len(radicalIDs) > 0 {
		layer2, err = loadLayer2PrereqContext(ctx, q, userID, radicalIDs, queriedCardEntryIDs)
		if err != nil {
			return prereqEvaluation{}, err
		}
	}

	covered := make(map[int64]bool)
	if layer2 != nil {
		for _, rid := range radicalIDs {
			e := entryByID[rid]
			if e.HasRadicalDeckDivergence {
				continue
			}
			if uov, ok := layer2.userOverlaysByRadical[rid]; ok && uov.hasDivergence(e.radicalCanonicalMeanings, enabledLocales) {
				continue
			}
			if layer2.isCoveredByIdenticalKanji(rid, thresholdDays, cardsByKey) {
				covered[rid] = true
			}
		}
	}

	ordered := orderEntriesTopologically(entries, deps)
	missingByEntry := make(map[int64][]MissingPrerequisite)
	for _, entry := range ordered {
		depIDs := deps[entry.EntryID]
		if len(depIDs) == 0 {
			continue
		}
		var missing []MissingPrerequisite
		for _, depID := range depIDs {
			dep, ok := entryByID[depID]
			if !ok {
				continue
			}
			if mp, unsatisfied := checkPrerequisiteSatisfied(dep, thresholdDays, covered[dep.EntryID], cardsByKey); unsatisfied {
				missing = append(missing, mp)
			}
		}
		if len(missing) > 0 {
			missingByEntry[entry.EntryID] = missing
		}
	}

	return prereqEvaluation{
		orderedEntries:          ordered,
		missingByEntry:          missingByEntry,
		coveredByIdenticalKanji: covered,
	}, nil
}

// buildDeckPrereqGraph constructs the deck-present direct dependency map
// (entryID -> deduplicated prerequisite entryIDs present in entryByID).
func buildDeckPrereqGraph(
	ctx context.Context,
	q *sqlcgen.Queries,
	entries []DeckEligibleEntry,
	entryByID map[int64]DeckEligibleEntry,
	kanjiIDs []int64,
	vocabIDs []int64,
) (map[int64][]int64, error) {
	deps := make(map[int64][]int64, len(entries))
	seen := make(map[int64]map[int64]struct{}, len(entries))
	addDep := func(entryID, depID int64) {
		if entryID == depID {
			return
		}
		if _, present := entryByID[entryID]; !present {
			return
		}
		if _, present := entryByID[depID]; !present {
			return
		}
		set := seen[entryID]
		if set == nil {
			set = make(map[int64]struct{})
			seen[entryID] = set
		}
		if _, dup := set[depID]; dup {
			return
		}
		set[depID] = struct{}{}
		deps[entryID] = append(deps[entryID], depID)
	}

	// Preserve deck-tree parent_role links present in this root deck tree.
	for _, e := range entries {
		if e.ParentEntryID == nil || *e.ParentEntryID == e.EntryID {
			continue
		}
		pid := *e.ParentEntryID
		switch e.ParentRole {
		case "component":
			addDep(pid, e.EntryID)
		case "vocab":
			addDep(e.EntryID, pid)
		}
	}

	for chunk := range slices.Chunk(kanjiIDs, sqlBatchChunkSize) {
		compRows, err := q.ListKanjiComponentsByKanjiIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("srs: list kanji components: %w", err)
		}
		for _, row := range compRows {
			addDep(row.KanjiID, row.ComponentID)
		}

		kxRows, err := q.ListKanjiKangxiRadicalsByIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("srs: list kanji kangxi radicals: %w", err)
		}
		for _, row := range kxRows {
			if row.KangxiRadicalID.Valid {
				addDep(row.KanjiID, row.KangxiRadicalID.Int64)
			}
		}
	}

	for chunk := range slices.Chunk(vocabIDs, sqlBatchChunkSize) {
		vkRows, err := q.ListVocabPrimaryKanjiByVocabIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("srs: list vocab primary kanji: %w", err)
		}
		for _, row := range vkRows {
			addDep(row.VocabID, row.KanjiID)
		}
	}

	return deps, nil
}

// orderEntriesTopologically orders entries so deck-present prerequisites precede
// dependents while preserving the deck's DFS pre-order as tie-breaker.
// The visiting + visited sets guarantee termination on cyclic component graphs.
func orderEntriesTopologically(entries []DeckEligibleEntry, deps map[int64][]int64) []DeckEligibleEntry {
	if len(entries) <= 1 || len(deps) == 0 {
		return entries
	}
	entryByID := make(map[int64]DeckEligibleEntry, len(entries))
	for _, e := range entries {
		entryByID[e.EntryID] = e
	}

	visiting := make(map[int64]bool, len(entries))
	visited := make(map[int64]bool, len(entries))
	ordered := make([]DeckEligibleEntry, 0, len(entries))

	var visit func(id int64)
	visit = func(id int64) {
		if visited[id] || visiting[id] {
			return
		}
		entry, ok := entryByID[id]
		if !ok {
			return
		}
		visiting[id] = true
		for _, depID := range deps[id] {
			visit(depID)
		}
		delete(visiting, id)
		visited[id] = true
		ordered = append(ordered, entry)
	}

	for _, e := range entries {
		visit(e.EntryID)
	}
	return ordered
}

// checkPrerequisiteSatisfied checks whether prerequisite entry dep is satisfied
// for the learner under thresholdDays (0 = Learned-first, > 0 = core stability gating).
func checkPrerequisiteSatisfied(
	dep DeckEligibleEntry,
	thresholdDays float64,
	coveredByIdenticalKanji bool,
	cardsByKey map[entryFacetKey]sqlcgen.ListOwnSRSCardsByEntryIDsRow,
) (MissingPrerequisite, bool) {
	if len(dep.Facets) == 0 {
		return MissingPrerequisite{}, false
	}
	if dep.EntryKind == entryoverlay.EntryKindRadical && coveredByIdenticalKanji {
		return MissingPrerequisite{}, false
	}

	if thresholdDays <= 0 {
		for _, f := range dep.Facets {
			card, exists := cardsByKey[entryFacetKey{entryID: dep.EntryID, facetKey: f.FacetKey}]
			if !exists {
				return MissingPrerequisite{
					EntryID:   dep.EntryPublicID,
					EntryKind: dep.EntryKind,
					Reason:    PrereqUnlearned,
				}, true
			}
			switch CardStatus(card.Status) {
			case CardKnown, CardSuspended:
				continue
			case CardActive:
				if !card.GraduatedAt.Valid {
					return MissingPrerequisite{
						EntryID:   dep.EntryPublicID,
						EntryKind: dep.EntryKind,
						Reason:    PrereqUnlearned,
					}, true
				}
			}
		}
		return MissingPrerequisite{}, false
	}

	coreKey := coreRecognitionFacetKey(dep.EntryKind)
	if coreKey == "" || !hasFacetKey(dep.Facets, coreKey) {
		return MissingPrerequisite{}, false
	}
	card, exists := cardsByKey[entryFacetKey{entryID: dep.EntryID, facetKey: coreKey}]
	if !exists {
		return MissingPrerequisite{
			EntryID:   dep.EntryPublicID,
			EntryKind: dep.EntryKind,
			Reason:    PrereqUnlearned,
		}, true
	}
	switch CardStatus(card.Status) {
	case CardKnown, CardSuspended:
		return MissingPrerequisite{}, false
	case CardActive:
		if !card.GraduatedAt.Valid {
			return MissingPrerequisite{
				EntryID:   dep.EntryPublicID,
				EntryKind: dep.EntryKind,
				Reason:    PrereqUnlearned,
			}, true
		}
		if card.Stability < thresholdDays {
			cur := card.Stability
			req := thresholdDays
			return MissingPrerequisite{
				EntryID:           dep.EntryPublicID,
				EntryKind:         dep.EntryKind,
				Reason:            PrereqBelowStability,
				CurrentStability:  &cur,
				RequiredStability: &req,
			}, true
		}
		return MissingPrerequisite{}, false
	default:
		return MissingPrerequisite{
			EntryID:   dep.EntryPublicID,
			EntryKind: dep.EntryKind,
			Reason:    PrereqUnlearned,
		}, true
	}
}

func coreRecognitionFacetKey(kind entryoverlay.EntryKind) string {
	switch kind {
	case entryoverlay.EntryKindRadical:
		return "name"
	case entryoverlay.EntryKindKanji, entryoverlay.EntryKindVocab:
		return "meaning"
	default:
		return ""
	}
}

func hasFacetKey(facets []FacetDescriptor, target string) bool {
	for _, f := range facets {
		if f.FacetKey == target {
			return true
		}
	}
	return false
}

type layer2PrereqContext struct {
	identicalKanjiByRadical map[int64][]int64
	extraKanjiCards         map[entryFacetKey]sqlcgen.ListOwnSRSCardsByEntryIDsRow
	userOverlaysByRadical   map[int64]userRadicalOverlayInfo
}

func (c *layer2PrereqContext) isCoveredByIdenticalKanji(
	radicalID int64,
	thresholdDays float64,
	cardsByKey map[entryFacetKey]sqlcgen.ListOwnSRSCardsByEntryIDsRow,
) bool {
	for _, kanjiID := range c.identicalKanjiByRadical[radicalID] {
		k := entryFacetKey{entryID: kanjiID, facetKey: "meaning"}
		card, ok := cardsByKey[k]
		if !ok {
			card, ok = c.extraKanjiCards[k]
		}
		if !ok {
			continue
		}
		if isIdenticalKanjiCardSatisfied(card, thresholdDays) {
			return true
		}
	}
	return false
}

// isIdenticalKanjiCardSatisfied checks whether a kanji's core "meaning" card satisfies
// Layer 2 equivalence. Suspended kanji never satisfy an equivalent radical.
func isIdenticalKanjiCardSatisfied(card sqlcgen.ListOwnSRSCardsByEntryIDsRow, thresholdDays float64) bool {
	switch CardStatus(card.Status) {
	case CardKnown:
		return true
	case CardActive:
		if !card.GraduatedAt.Valid {
			return false
		}
		return thresholdDays <= 0 || card.Stability >= thresholdDays
	default:
		return false
	}
}

func loadLayer2PrereqContext(
	ctx context.Context,
	q *sqlcgen.Queries,
	userID int64,
	radicalIDs []int64,
	queriedCardEntryIDs map[int64]struct{},
) (*layer2PrereqContext, error) {
	uniqueRadIDs := deduplicateInt64s(radicalIDs)
	if len(uniqueRadIDs) == 0 {
		return nil, nil
	}

	identicalByRad := make(map[int64][]int64, len(uniqueRadIDs))
	missingKanjiIDs := make([]int64, 0)
	seenMissingKanji := make(map[int64]struct{})
	for chunk := range slices.Chunk(uniqueRadIDs, sqlBatchChunkSize) {
		rows, err := q.ListIdenticalGlyphKanjiByRadicalIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("srs: list identical glyph kanji: %w", err)
		}
		for _, row := range rows {
			identicalByRad[row.RadicalID] = append(identicalByRad[row.RadicalID], row.KanjiID)
			if _, queried := queriedCardEntryIDs[row.KanjiID]; !queried {
				if _, dup := seenMissingKanji[row.KanjiID]; !dup {
					seenMissingKanji[row.KanjiID] = struct{}{}
					missingKanjiIDs = append(missingKanjiIDs, row.KanjiID)
				}
			}
		}
	}

	var extraCards map[entryFacetKey]sqlcgen.ListOwnSRSCardsByEntryIDsRow
	if len(missingKanjiIDs) > 0 {
		var err error
		extraCards, _, err = loadSRSCardsByEntryIDs(ctx, q, userID, missingKanjiIDs)
		if err != nil {
			return nil, err
		}
	}
	return buildLayer2Context(ctx, q, userID, uniqueRadIDs, identicalByRad, extraCards)
}

func buildLayer2Context(
	ctx context.Context,
	q *sqlcgen.Queries,
	userID int64,
	uniqueRadIDs []int64,
	identicalByRad map[int64][]int64,
	extraCards map[entryFacetKey]sqlcgen.ListOwnSRSCardsByEntryIDsRow,
) (*layer2PrereqContext, error) {
	// Only radicals that actually have an identical-glyph kanji need user overlay
	// divergence inspection.
	radIDsToCheck := make([]int64, 0, len(identicalByRad))
	for _, rid := range uniqueRadIDs {
		if len(identicalByRad[rid]) > 0 {
			radIDsToCheck = append(radIDsToCheck, rid)
		}
	}
	userOverlays, err := loadUserRadicalOverlays(ctx, q, userID, radIDsToCheck)
	if err != nil {
		return nil, err
	}
	return &layer2PrereqContext{
		identicalKanjiByRadical: identicalByRad,
		extraKanjiCards:         extraCards,
		userOverlaysByRadical:   userOverlays,
	}, nil
}

func loadUserRadicalOverlays(
	ctx context.Context,
	q *sqlcgen.Queries,
	userID int64,
	radicalIDs []int64,
) (map[int64]userRadicalOverlayInfo, error) {
	if len(radicalIDs) == 0 {
		return nil, nil
	}
	out := make(map[int64]userRadicalOverlayInfo)
	selectedOnlyIDs := make([]int64, 0)

	for chunk := range slices.Chunk(radicalIDs, sqlBatchChunkSize) {
		overlays, err := q.ListOwnOverlaysByEntryIDs(ctx, sqlcgen.ListOwnOverlaysByEntryIDsParams{
			UserID:   userID,
			EntryIds: chunk,
		})
		if err != nil {
			return nil, fmt.Errorf("srs: list user overlays for radicals: %w", err)
		}
		if len(overlays) == 0 {
			continue
		}
		for _, ov := range overlays {
			mm, err := richtext.ParseStored(ov.MeaningMnemonic)
			if err != nil {
				return nil, fmt.Errorf("srs: parse user overlay meaning mnemonic: %w", err)
			}
			selectedOnly := ov.MeaningSelectionMode == string(entryoverlay.SelectionSelectedOnly)
			out[ov.EntryID] = userRadicalOverlayInfo{
				hasMeaningMnemonic: mm != nil,
				selectedOnly:       selectedOnly,
			}
			if selectedOnly {
				selectedOnlyIDs = append(selectedOnlyIDs, ov.EntryID)
			}
		}

		// user_overlay_synonyms cascades from user_overlays, so only query when rows exist.
		syns, err := q.ListOwnOverlaySynonymsByEntryIDs(ctx, sqlcgen.ListOwnOverlaySynonymsByEntryIDsParams{
			UserID:   userID,
			EntryIds: chunk,
		})
		if err != nil {
			return nil, fmt.Errorf("srs: list user overlay synonyms for radicals: %w", err)
		}
		for _, syn := range syns {
			if entryoverlay.NormalizeKey(syn.Synonym) == "" {
				continue
			}
			info := out[syn.EntryID]
			info.hasSynonym = true
			out[syn.EntryID] = info
		}
	}

	for chunk := range slices.Chunk(selectedOnlyIDs, sqlBatchChunkSize) {
		rules, err := q.ListOwnOverlayMeaningRulesByEntryIDs(ctx, sqlcgen.ListOwnOverlayMeaningRulesByEntryIDsParams{
			UserID:   userID,
			EntryIds: chunk,
		})
		if err != nil {
			return nil, fmt.Errorf("srs: list user overlay meaning rules for radicals: %w", err)
		}
		for _, r := range rules {
			info := out[r.EntryID]
			if info.allowedByLocale == nil {
				info.allowedByLocale = make(map[string][]string)
			}
			info.allowedByLocale[r.Locale] = append(info.allowedByLocale[r.Locale], r.MeaningNorm)
			out[r.EntryID] = info
		}
	}

	return out, nil
}

func deduplicateInt64s(ids []int64) []int64 {
	if len(ids) == 0 {
		return nil
	}
	seen := make(map[int64]struct{}, len(ids))
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}
