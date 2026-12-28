package studycard

import (
	"math/rand/v2"
	"slices"
)

const InterleaveWindowSize = 5

type QueueOrder string

const (
	OrderDeckInterleaved     QueueOrder = "deck_interleaved"
	OrderShuffledInterleaved QueueOrder = "shuffled_interleaved"
)

func (o QueueOrder) Valid() bool {
	switch o {
	case OrderDeckInterleaved, OrderShuffledInterleaved:
		return true
	default:
		return false
	}
}

// QueuePositionUpdate pairs a queued card primary ID with its new dense queue_position.
type QueuePositionUpdate struct {
	CardID        int64
	QueuePosition int
}

// PlanQueue orders generated cards according to order using rng when shuffling.
// It never mutates the input slice.
func PlanQueue(cards []GeneratedCard, order QueueOrder, rng *rand.Rand) []GeneratedCard {
	if len(cards) <= 1 {
		return slices.Clone(cards)
	}
	switch order {
	case OrderShuffledInterleaved:
		return PlanShuffledInterleaved(cards, rng)
	default:
		return PlanDeckInterleaved(cards, InterleaveWindowSize)
	}
}

// PlanDeckInterleaved groups cards by entry in encounter order, then round-robins facets
// across entries inside sliding windows so facets of the same entry stay spaced apart
// while still respecting overall deck progression.
func PlanDeckInterleaved(cards []GeneratedCard, windowSize int) []GeneratedCard {
	if len(cards) <= 1 || windowSize <= 1 {
		return slices.Clone(cards)
	}
	type entryBucket struct {
		cards []GeneratedCard
	}
	buckets := make([]entryBucket, 0)
	indexByEntry := make(map[string]int)
	for _, c := range cards {
		idx, exists := indexByEntry[c.EntryPublicID]
		if !exists {
			idx = len(buckets)
			indexByEntry[c.EntryPublicID] = idx
			buckets = append(buckets, entryBucket{})
		}
		buckets[idx].cards = append(buckets[idx].cards, c)
	}

	out := make([]GeneratedCard, 0, len(cards))
	for start := 0; start < len(buckets); start += windowSize {
		end := min(start+windowSize, len(buckets))
		window := buckets[start:end]
		maxFacets := 0
		for _, b := range window {
			if len(b.cards) > maxFacets {
				maxFacets = len(b.cards)
			}
		}
		for round := range maxFacets {
			for _, b := range window {
				if round < len(b.cards) {
					out = append(out, b.cards[round])
				}
			}
		}
	}
	return out
}

// PlanShuffledInterleaved shuffles cards then performs a greedy repair pass to avoid
// adjacent cards sharing the same EntryPublicID wherever possible.
func PlanShuffledInterleaved(cards []GeneratedCard, rng *rand.Rand) []GeneratedCard {
	out := slices.Clone(cards)
	if rng != nil {
		rng.Shuffle(len(out), func(i, j int) {
			out[i], out[j] = out[j], out[i]
		})
	}
	return SeparateSiblings(out, func(c GeneratedCard) string {
		return c.EntryPublicID
	})
}

// SeparateSiblings clones items and performs forward and backward greedy repair passes
// to avoid adjacent items sharing the same key returned by keyFn wherever possible.
// It never mutates the input slice.
func SeparateSiblings[T any](items []T, keyFn func(T) string) []T {
	out := slices.Clone(items)
	if len(out) <= 1 || keyFn == nil {
		return out
	}
	// Forward greedy pass: if out[i] matches out[i-1], swap with the first later item
	// that differs from out[i-1] (preferring one that also avoids collisions at both ends).
	for i := 1; i < len(out); i++ {
		curKey := keyFn(out[i])
		prevKey := keyFn(out[i-1])
		if curKey != prevKey {
			continue
		}
		swapIdx := -1
		for j := i + 1; j < len(out); j++ {
			candKey := keyFn(out[j])
			if candKey == prevKey {
				continue
			}
			if swapIdx == -1 {
				swapIdx = j
			}
			srcOK := i+1 >= len(out) || candKey != keyFn(out[i+1]) || j == i+1
			dstPrevOK := j == i+1 || curKey != keyFn(out[j-1])
			dstNextOK := j+1 >= len(out) || curKey != keyFn(out[j+1])
			if srcOK && dstPrevOK && dstNextOK {
				swapIdx = j
				break
			}
		}
		if swapIdx == -1 {
			continue
		}
		out[i], out[swapIdx] = out[swapIdx], out[i]
	}
	// Backward pass for any collision stranded at the tail.
	for i := len(out) - 1; i >= 1; i-- {
		curKey := keyFn(out[i])
		prevKeyAtI := keyFn(out[i-1])
		if curKey != prevKeyAtI {
			continue
		}
		for j := 0; j < i-1; j++ {
			jKey := keyFn(out[j])
			if jKey == curKey {
				continue
			}
			prevOK := j == 0 || curKey != keyFn(out[j-1])
			nextOK := curKey != keyFn(out[j+1])
			dstOK := jKey != prevKeyAtI && (i+1 >= len(out) || jKey != keyFn(out[i+1]))
			if prevOK && nextOK && dstOK {
				out[i], out[j] = out[j], out[i]
				break
			}
		}
	}
	return out
}

// ComputeReinsertUpdates moves currentID from the head of pendingIDs to min(offset, len-1)
// and returns the dense queue_position updates for the affected prefix.
func ComputeReinsertUpdates(pendingIDs []int64, currentID int64, offset int) []QueuePositionUpdate {
	if len(pendingIDs) <= 1 || pendingIDs[0] != currentID || offset <= 0 {
		return nil
	}
	targetIdx := min(offset, len(pendingIDs)-1)
	updates := make([]QueuePositionUpdate, 0, targetIdx+1)
	for i := range targetIdx {
		updates = append(updates, QueuePositionUpdate{
			CardID:        pendingIDs[i+1],
			QueuePosition: i,
		})
	}
	updates = append(updates, QueuePositionUpdate{
		CardID:        currentID,
		QueuePosition: targetIdx,
	})
	return updates
}
