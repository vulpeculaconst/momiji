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
}

type expandedCandidate struct {
	EntryID           int64
	Note              string
	AddedAsComponent  bool
	EquivalentKanjiID int64
}

// expandComponentClosure resolves per-entry direct or recursive component dependencies
// with immediate node capping, deterministic post-order DFS emission (components
// precede their parent kanji; cycle-safe via inStack), and same-batch identical-glyph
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
	maxBudget := make(map[int64]int, len(submitted))
	var frontier []int64

	for _, t := range submitted {
		discovered[t.EntryID] = struct{}{}
		entryKindByID[t.EntryID] = t.Kind
		explicitSet[t.EntryID] = true
		if len(discovered) > MaxExpandedEntriesPerRequest {
			return nil, ErrExpansionLimitExceeded
		}
		if t.Kind != EntryKindKanji {
			continue
		}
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
	}

	expandedBudget := make(map[int64]int, len(frontier))
	childrenOf := make(map[int64][]int64, len(frontier))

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

		kangxiRows, err := q.ListKanjiKangxiRadicalsByIDs(ctx, batch)
		if err != nil {
			return nil, fmt.Errorf("collections: list kanji kangxi radicals: %w", err)
		}
		compRows, err := q.ListKanjiComponentsByKanjiIDs(ctx, batch)
		if err != nil {
			return nil, fmt.Errorf("collections: list kanji components: %w", err)
		}

		kangxiByKanji := make(map[int64]int64, len(kangxiRows))
		for _, r := range kangxiRows {
			if r.KangxiRadicalID.Valid {
				kangxiByKanji[r.KanjiID] = r.KangxiRadicalID.Int64
			}
		}

		compsByKanji := make(map[int64][]sqlcgen.ListKanjiComponentsByKanjiIDsRow, len(batch))
		for _, c := range compRows {
			compsByKanji[c.KanjiID] = append(compsByKanji[c.KanjiID], c)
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

			if radID, ok := kangxiByKanji[kID]; ok {
				if err := addChild(radID, EntryKindRadical); err != nil {
					return nil, err
				}
			}
			for _, comp := range compsByKanji[kID] {
				if err := addChild(comp.ComponentID, EntryKind(comp.ComponentKind)); err != nil {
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
		eqRows, err := q.ListIdenticalGlyphKanjiByRadicalIDs(ctx, autoRadicalIDs)
		if err != nil {
			return nil, fmt.Errorf("collections: list identical glyph kanji by radical ids: %w", err)
		}
		eqKanjiByRad = make(map[int64]int64, len(eqRows))
		replaceRadWithKanji := make(map[int64]int64, len(eqRows))
		for _, row := range eqRows {
			eqKanjiByRad[row.RadicalID] = row.KanjiID
			if entryKindByID[row.KanjiID] == EntryKindKanji {
				replaceRadWithKanji[row.RadicalID] = row.KanjiID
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

	var visit func(id int64)
	visit = func(id int64) {
		if _, ok := emittedIdx[id]; ok {
			return
		}
		if inStack[id] {
			return
		}
		inStack[id] = true
		for _, childID := range childrenOf[id] {
			visit(childID)
		}
		delete(inStack, id)
		emittedIdx[id] = len(ordered)
		ordered = append(ordered, expandedCandidate{
			EntryID:           id,
			AddedAsComponent:  true,
			EquivalentKanjiID: eqKanjiByRad[id],
		})
	}

	for _, t := range submitted {
		visit(t.EntryID)
		idx := emittedIdx[t.EntryID]
		ordered[idx].AddedAsComponent = false
		ordered[idx].Note = t.Note
		ordered[idx].EquivalentKanjiID = 0
	}

	return ordered, nil
}
