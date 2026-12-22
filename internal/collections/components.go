package collections

import (
	"context"
	"fmt"
	"slices"

	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
)

type resolvedTarget struct {
	EntryID           int64
	Kind              EntryKind
	Note              string
	IncludeComponents IncludeComponentsMode
	HasExplicitParent bool
}

type expandedCandidate struct {
	EntryID             int64
	Note                string
	AddedAsComponent    bool
	EquivalentKanjiID   int64
	IntroducedByEntryID int64
}

const sqlChunkSize = 400

// expandComponentClosure resolves per-entry direct or recursive component dependencies
// with immediate node capping, deterministic post-order DFS emission (components
// precede their parent kanji/vocab; cycle-safe via inStack), and same-batch identical-glyph
// kanji->radical equivalence. Self-radical edges are excluded by the component queries.
func expandComponentClosure(
	ctx context.Context,
	q *sqlcgen.Queries,
	submitted []resolvedTarget,
) ([]expandedCandidate, error) {
	if len(submitted) == 0 {
		return make([]expandedCandidate, 0), nil
	}

	discovered := make(map[int64]struct{}, len(submitted))
	entryKindByID := make(map[int64]EntryKind, len(submitted))
	explicitSet := make(map[int64]bool, len(submitted))
	topLevelSubmittedKanji := make(map[int64]bool, len(submitted))
	maxBudget := make(map[int64]int, len(submitted))
	var frontier []int64
	var vocabFrontier []int64
	vocabBudget := make(map[int64]int)

	for _, t := range submitted {
		discovered[t.EntryID] = struct{}{}
		entryKindByID[t.EntryID] = t.Kind
		explicitSet[t.EntryID] = true
		if t.Kind == EntryKindKanji && !t.HasExplicitParent {
			topLevelSubmittedKanji[t.EntryID] = true
		}
		if len(discovered) > MaxExpandedEntriesPerRequest {
			return nil, ErrExpansionLimitExceeded
		}
		switch t.Kind {
		case EntryKindKanji:
			budget := 0
			switch t.IncludeComponents {
			case IncludeComponentsDirect:
				budget = 1
			case IncludeComponentsRecursive:
				budget = MaxComponentDepth
			}
			if budget > maxBudget[t.EntryID] {
				maxBudget[t.EntryID] = budget
				frontier = append(frontier, t.EntryID)
			}
		case EntryKindVocab:
			budget := 0
			switch t.IncludeComponents {
			case IncludeComponentsDirect:
				budget = 1
			case IncludeComponentsRecursive:
				budget = MaxComponentDepth + 1
			}
			if budget > vocabBudget[t.EntryID] {
				vocabBudget[t.EntryID] = budget
				vocabFrontier = append(vocabFrontier, t.EntryID)
			}
		}
	}

	childrenOf := make(map[int64][]int64, len(frontier)+len(vocabFrontier))

	// Expand vocab -> primary-form constituent kanji (skipping usually_kana = 1 words in SQL).
	if len(vocabFrontier) > 0 {
		kanjiByVocab := make(map[int64][]int64, len(vocabFrontier))
		for chunk := range slices.Chunk(vocabFrontier, sqlChunkSize) {
			vkRows, err := q.ListVocabPrimaryKanjiByVocabIDs(ctx, chunk)
			if err != nil {
				return nil, fmt.Errorf("collections: list vocab primary kanji: %w", err)
			}
			for _, vk := range vkRows {
				kanjiByVocab[vk.VocabID] = append(kanjiByVocab[vk.VocabID], vk.KanjiID)
			}
		}
		for _, vID := range vocabFrontier {
			childBudget := vocabBudget[vID] - 1
			var children []int64
			seenChild := make(map[int64]struct{})
			for _, kID := range kanjiByVocab[vID] {
				if _, dup := seenChild[kID]; dup {
					continue
				}
				seenChild[kID] = struct{}{}
				children = append(children, kID)
				entryKindByID[kID] = EntryKindKanji
				if _, ok := discovered[kID]; !ok {
					discovered[kID] = struct{}{}
					if len(discovered) > MaxExpandedEntriesPerRequest {
						return nil, ErrExpansionLimitExceeded
					}
				}
				if childBudget > maxBudget[kID] {
					maxBudget[kID] = childBudget
					frontier = append(frontier, kID)
				}
			}
			if len(children) > 0 {
				childrenOf[vID] = children
			}
		}
	}

	expandedBudget := make(map[int64]int, len(frontier))

	for len(frontier) > 0 {
		batchSet := make(map[int64]int, len(frontier))
		batch := make([]int64, 0, len(frontier))
		for _, id := range frontier {
			b := maxBudget[id]
			if b <= 0 || b <= expandedBudget[id] {
				continue
			}
			if _, seen := batchSet[id]; !seen {
				batch = append(batch, id)
			}
			batchSet[id] = b
			expandedBudget[id] = b
		}
		if len(batch) == 0 {
			break
		}

		kangxiByKanji := make(map[int64]int64, len(batch))
		compsByKanji := make(map[int64][]sqlcgen.ListKanjiComponentsByKanjiIDsRow, len(batch))
		for chunk := range slices.Chunk(batch, sqlChunkSize) {
			kangxiRows, err := q.ListKanjiKangxiRadicalsByIDs(ctx, chunk)
			if err != nil {
				return nil, fmt.Errorf("collections: list kanji kangxi radicals: %w", err)
			}
			for _, r := range kangxiRows {
				if r.KangxiRadicalID.Valid {
					kangxiByKanji[r.KanjiID] = r.KangxiRadicalID.Int64
				}
			}
			compRows, err := q.ListKanjiComponentsByKanjiIDs(ctx, chunk)
			if err != nil {
				return nil, fmt.Errorf("collections: list kanji components: %w", err)
			}
			for _, c := range compRows {
				compsByKanji[c.KanjiID] = append(compsByKanji[c.KanjiID], c)
			}
		}

		var nextFrontier []int64
		for _, kID := range batch {
			parentBudget := batchSet[kID]
			childBudget := parentBudget - 1

			seenChild := make(map[int64]struct{})
			var children []int64

			addChild := func(childID int64, childKind EntryKind) error {
				if _, dup := seenChild[childID]; dup {
					return nil
				}
				seenChild[childID] = struct{}{}
				children = append(children, childID)
				entryKindByID[childID] = childKind

				if _, ok := discovered[childID]; !ok {
					discovered[childID] = struct{}{}
					if len(discovered) > MaxExpandedEntriesPerRequest {
						return ErrExpansionLimitExceeded
					}
				}
				if childKind == EntryKindKanji && childBudget > maxBudget[childID] {
					maxBudget[childID] = childBudget
					nextFrontier = append(nextFrontier, childID)
				}
				return nil
			}

			if len(compsByKanji[kID]) > 0 {
				for _, comp := range compsByKanji[kID] {
					if err := addChild(comp.ComponentID, EntryKind(comp.ComponentKind)); err != nil {
						return nil, err
					}
				}
			} else if radID, ok := kangxiByKanji[kID]; ok {
				// Fall back to the historical Kangxi classifier only when no visual
				// kanji_components rows exist, avoiding redundant pairs (e.g. 母 + 毋 on 海).
				if err := addChild(radID, EntryKindRadical); err != nil {
					return nil, err
				}
			}
			if len(children) > 0 {
				childrenOf[kID] = children
			}
		}
		frontier = nextFrontier
	}

	autoRadicalIDs := make([]int64, 0)
	for id := range discovered {
		if entryKindByID[id] == EntryKindRadical && !explicitSet[id] {
			autoRadicalIDs = append(autoRadicalIDs, id)
		}
	}
	slices.Sort(autoRadicalIDs)

	var eqKanjiByRad map[int64]int64
	if len(autoRadicalIDs) > 0 {
		eqKanjiByRad = make(map[int64]int64, len(autoRadicalIDs))
		replaceRadWithKanji := make(map[int64]int64, len(autoRadicalIDs))
		for chunk := range slices.Chunk(autoRadicalIDs, sqlChunkSize) {
			eqRows, err := q.ListIdenticalGlyphKanjiByRadicalIDs(ctx, chunk)
			if err != nil {
				return nil, fmt.Errorf("collections: list identical glyph kanji by radical ids: %w", err)
			}
			for _, row := range eqRows {
				eqKanjiByRad[row.RadicalID] = row.KanjiID
				if entryKindByID[row.KanjiID] == EntryKindKanji {
					replaceRadWithKanji[row.RadicalID] = row.KanjiID
				}
			}
		}
		if len(replaceRadWithKanji) > 0 {
			for parentID, children := range childrenOf {
				seenRewritten := make(map[int64]struct{}, len(children))
				rewritten := make([]int64, 0, len(children))
				for _, childID := range children {
					nextID := childID
					if eqKanjiID, ok := replaceRadWithKanji[childID]; ok {
						nextID = eqKanjiID
					}
					if nextID == parentID {
						continue
					}
					if _, dup := seenRewritten[nextID]; dup {
						continue
					}
					seenRewritten[nextID] = struct{}{}
					rewritten = append(rewritten, nextID)
				}
				childrenOf[parentID] = rewritten
			}
		}
	}

	inStack := make(map[int64]bool, len(discovered))
	emittedIdx := make(map[int64]int, len(discovered))
	ordered := make([]expandedCandidate, 0, len(discovered))

	var visit func(id int64, introducerID int64)
	visit = func(id int64, introducerID int64) {
		if _, ok := emittedIdx[id]; ok {
			return
		}
		if inStack[id] {
			return
		}
		inStack[id] = true
		childIntroducer := introducerID
		if topLevelSubmittedKanji[id] {
			childIntroducer = id
		}
		for _, childID := range childrenOf[id] {
			visit(childID, childIntroducer)
		}
		delete(inStack, id)
		emittedIdx[id] = len(ordered)
		ordered = append(ordered, expandedCandidate{
			EntryID:             id,
			AddedAsComponent:    true,
			EquivalentKanjiID:   eqKanjiByRad[id],
			IntroducedByEntryID: introducerID,
		})
	}

	for _, t := range submitted {
		introducer := int64(0)
		if topLevelSubmittedKanji[t.EntryID] {
			introducer = t.EntryID
		}
		visit(t.EntryID, introducer)
		idx := emittedIdx[t.EntryID]
		ordered[idx].AddedAsComponent = false
		ordered[idx].Note = t.Note
		ordered[idx].EquivalentKanjiID = 0
		ordered[idx].IntroducedByEntryID = 0
	}

	return ordered, nil
}
