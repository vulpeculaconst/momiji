package collections

import (
	"context"
	"fmt"

	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
)

type sortOrderItem struct {
	id        int64
	pubID     string
	sortOrder int64
}

type sortOrderOps struct {
	entity     string
	list       func() ([]sortOrderItem, error)
	shiftAll   func(delta int64) error
	shiftRange func(delta, minSort, maxSort int64) error
	updateOne  func(id, sortOrder int64) error
}

func childSortOrderOps(ctx context.Context, q *sqlcgen.Queries, parentID, nowUnix int64) sortOrderOps {
	return sortOrderOps{
		entity: "child",
		list: func() ([]sortOrderItem, error) {
			children, err := q.ListChildCollections(ctx, parentID)
			if err != nil {
				return nil, fmt.Errorf("collections: list child collections: %w", err)
			}
			out := make([]sortOrderItem, 0, len(children))
			for _, c := range children {
				out = append(out, sortOrderItem{id: c.ID, pubID: c.PublicID, sortOrder: c.SortOrder})
			}
			return out, nil
		},
		shiftAll: func(delta int64) error {
			_, err := q.ShiftAllChildCollectionSortOrders(ctx, sqlcgen.ShiftAllChildCollectionSortOrdersParams{
				Delta:              delta,
				ParentCollectionID: parentID,
			})
			return err
		},
		shiftRange: func(delta, minSort, maxSort int64) error {
			_, err := q.ShiftChildCollectionSortOrderRange(ctx, sqlcgen.ShiftChildCollectionSortOrderRangeParams{
				Delta:              delta,
				ParentCollectionID: parentID,
				MinSortOrder:       minSort,
				MaxSortOrder:       maxSort,
			})
			return err
		},
		updateOne: func(id, sortOrder int64) error {
			_, err := q.UpdateChildCollectionSortOrder(ctx, sqlcgen.UpdateChildCollectionSortOrderParams{
				SortOrder:          sortOrder,
				UpdatedAt:          nowUnix,
				ID:                 id,
				ParentCollectionID: parentID,
			})
			return err
		},
	}
}

func itemSortOrderOps(ctx context.Context, q *sqlcgen.Queries, collectionID, nowUnix int64) sortOrderOps {
	return sortOrderOps{
		entity: "item",
		list: func() ([]sortOrderItem, error) {
			items, err := q.ListCollectionItemEntryIDs(ctx, collectionID)
			if err != nil {
				return nil, fmt.Errorf("collections: list collection item ids: %w", err)
			}
			out := make([]sortOrderItem, 0, len(items))
			for _, it := range items {
				out = append(out, sortOrderItem{id: it.EntryID, pubID: it.EntryPublicID, sortOrder: it.SortOrder})
			}
			return out, nil
		},
		shiftAll: func(delta int64) error {
			_, err := q.ShiftAllCollectionItemSortOrders(ctx, sqlcgen.ShiftAllCollectionItemSortOrdersParams{
				Delta:        delta,
				CollectionID: collectionID,
			})
			return err
		},
		shiftRange: func(delta, minSort, maxSort int64) error {
			_, err := q.ShiftCollectionItemSortOrderRange(ctx, sqlcgen.ShiftCollectionItemSortOrderRangeParams{
				Delta:        delta,
				CollectionID: collectionID,
				MinSortOrder: minSort,
				MaxSortOrder: maxSort,
			})
			return err
		},
		updateOne: func(id, sortOrder int64) error {
			_, err := q.UpdateCollectionItemSortOrder(ctx, sqlcgen.UpdateCollectionItemSortOrderParams{
				SortOrder:    sortOrder,
				UpdatedAt:    nowUnix,
				CollectionID: collectionID,
				EntryID:      id,
			})
			return err
		},
	}
}

func compactSortOrdersIfNeeded(ops sortOrderOps) ([]sortOrderItem, error) {
	items, err := ops.list()
	if err != nil {
		return nil, err
	}
	needsCompact := false
	maxSort := int64(-1)
	for i, it := range items {
		if it.sortOrder != int64(i) {
			needsCompact = true
		}
		if it.sortOrder > maxSort {
			maxSort = it.sortOrder
		}
	}
	if !needsCompact || len(items) == 0 {
		return items, nil
	}
	if err := ops.shiftAll(maxSort + 1); err != nil {
		return nil, fmt.Errorf("collections: shift %s for compaction: %w", ops.entity, err)
	}
	for i := range items {
		if err := ops.updateOne(items[i].id, int64(i)); err != nil {
			return nil, fmt.Errorf("collections: compact %s sort_order: %w", ops.entity, err)
		}
		items[i].sortOrder = int64(i)
	}
	return items, nil
}

func moveSortOrderPosition(ops sortOrderOps, targetID int64, newPos int, notFoundErr error, invalidPosCode string) error {
	items, err := compactSortOrdersIfNeeded(ops)
	if err != nil {
		return err
	}
	if newPos < 0 || newPos >= len(items) {
		return &ValidationError{
			Issues: []ValidationIssue{{
				Field:  "position",
				Code:   invalidPosCode,
				Params: map[string]any{"min": 0, "max": max(0, len(items)-1)},
			}},
		}
	}
	oldPos := -1
	for i, it := range items {
		if it.id == targetID {
			oldPos = i
			break
		}
	}
	if oldPos < 0 {
		return notFoundErr
	}
	if oldPos == newPos || len(items) <= 1 {
		return nil
	}

	tempSlot := int64(len(items))
	if err := ops.updateOne(targetID, tempSlot); err != nil {
		return fmt.Errorf("collections: move %s to temp slot: %w", ops.entity, err)
	}

	delta1 := tempSlot + 1
	var minRange, maxRange, delta2 int64
	if newPos < oldPos {
		minRange = int64(newPos)
		maxRange = int64(oldPos - 1)
		delta2 = -delta1 + 1
	} else {
		minRange = int64(oldPos + 1)
		maxRange = int64(newPos)
		delta2 = -delta1 - 1
	}

	if err := ops.shiftRange(delta1, minRange, maxRange); err != nil {
		return fmt.Errorf("collections: shift %s range phase 1: %w", ops.entity, err)
	}
	if err := ops.shiftRange(delta2, minRange+delta1, maxRange+delta1); err != nil {
		return fmt.Errorf("collections: shift %s range phase 2: %w", ops.entity, err)
	}
	if err := ops.updateOne(targetID, int64(newPos)); err != nil {
		return fmt.Errorf("collections: move %s to final slot: %w", ops.entity, err)
	}
	return nil
}

func reorderSortOrders(ops sortOrderOps, requestedPubIDs []string, mismatchErr error) (int, error) {
	existing, err := ops.list()
	if err != nil {
		return 0, err
	}
	if len(requestedPubIDs) != len(existing) {
		return 0, mismatchErr
	}

	byPubID := make(map[string]sortOrderItem, len(existing))
	maxSort := int64(-1)
	for _, it := range existing {
		byPubID[it.pubID] = it
		if it.sortOrder > maxSort {
			maxSort = it.sortOrder
		}
	}

	seen := make(map[string]struct{}, len(requestedPubIDs))
	ordered := make([]sortOrderItem, 0, len(requestedPubIDs))
	alreadyOrdered := true
	for i, pubID := range requestedPubIDs {
		if !publicid.IsValid(pubID) {
			return 0, mismatchErr
		}
		if _, dup := seen[pubID]; dup {
			return 0, mismatchErr
		}
		it, ok := byPubID[pubID]
		if !ok {
			return 0, mismatchErr
		}
		seen[pubID] = struct{}{}
		ordered = append(ordered, it)
		if it.sortOrder != int64(i) {
			alreadyOrdered = false
		}
	}

	total := len(ordered)
	if total > 0 && !alreadyOrdered {
		if err := ops.shiftAll(maxSort + 1); err != nil {
			return 0, fmt.Errorf("collections: shift %s sort_orders: %w", ops.entity, err)
		}
		for i, it := range ordered {
			if err := ops.updateOne(it.id, int64(i)); err != nil {
				return 0, fmt.Errorf("collections: set %s sort_order: %w", ops.entity, err)
			}
		}
	}
	return total, nil
}
