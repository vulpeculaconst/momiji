package collections

import (
	"context"
	"fmt"

	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
)

type resolvedTarget struct {
	EntryID int64
	Kind    EntryKind
	Note    string
}

type expandedCandidate struct {
	EntryID          int64
	Note             string
	AddedAsComponent bool
}

// expandComponentClosure resolves direct or recursive component dependencies for submitted
// targets with immediate per-frontier node capping and deterministic post-order DFS emission
// (components always precede their parent kanji; cycle-safe via inStack). Self-radical edges
// (linked via radical_origin_kanji or matching character) are excluded by the component queries.
func expandComponentClosure(
	ctx context.Context,
	q *sqlcgen.Queries,
	submitted []resolvedTarget,
	mode IncludeComponentsMode,
) ([]expandedCandidate, error) {
	if len(submitted) == 0 {
		return make([]expandedCandidate, 0), nil
	}
	if mode == IncludeComponentsNone {
		out := make([]expandedCandidate, 0, len(submitted))
		for _, t := range submitted {
			out = append(out, expandedCandidate{
				EntryID:          t.EntryID,
				Note:             t.Note,
				AddedAsComponent: false,
			})
		}
		return out, nil
	}

	maxDepth := 1
	if mode == IncludeComponentsRecursive {
		maxDepth = MaxComponentDepth
	}

	discovered := make(map[int64]struct{}, len(submitted))
	frontier := make([]int64, 0, len(submitted))
	for _, t := range submitted {
		discovered[t.EntryID] = struct{}{}
		if len(discovered) > MaxExpandedEntriesPerRequest {
			return nil, ErrExpansionLimitExceeded
		}
		if t.Kind == EntryKindKanji {
			frontier = append(frontier, t.EntryID)
		}
	}

	expandedKanji := make(map[int64]bool, len(frontier))
	childrenOf := make(map[int64][]int64, len(frontier))

	for depth := 0; depth < maxDepth && len(frontier) > 0; depth++ {
		batch := make([]int64, 0, len(frontier))
		for _, id := range frontier {
			if expandedKanji[id] {
				continue
			}
			expandedKanji[id] = true
			batch = append(batch, id)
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
			seenChild := make(map[int64]struct{})
			var children []int64

			addChild := func(childID int64, childKind EntryKind) error {
				if _, dup := seenChild[childID]; dup {
					return nil
				}
				seenChild[childID] = struct{}{}
				children = append(children, childID)

				if _, ok := discovered[childID]; !ok {
					discovered[childID] = struct{}{}
					if len(discovered) > MaxExpandedEntriesPerRequest {
						return ErrExpansionLimitExceeded
					}
				}
				if childKind == EntryKindKanji && !expandedKanji[childID] {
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
			EntryID:          id,
			AddedAsComponent: true,
		})
	}

	for _, t := range submitted {
		visit(t.EntryID)
		idx := emittedIdx[t.EntryID]
		ordered[idx].AddedAsComponent = false
		ordered[idx].Note = t.Note
	}

	return ordered, nil
}
