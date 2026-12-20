package study

import (
	"math/rand/v2"
	"slices"
)

// QueuePositionUpdate pairs a study_session_cards primary ID with its new dense queue_position.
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
		return planShuffledInterleaved(cards, rng)
	default:
		return planDeckInterleaved(cards, interleaveWindowSize)
	}
}

// planDeckInterleaved groups cards by entry in encounter order, then round-robins facets
// across entries inside sliding windows so facets of the same kanji stay spaced apart
// while still respecting overall deck progression.
func planDeckInterleaved(cards []GeneratedCard, windowSize int) []GeneratedCard {
	if windowSize <= 1 {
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

// planShuffledInterleaved shuffles cards then performs a greedy repair pass to avoid
// adjacent cards sharing the same EntryPublicID wherever possible.
func planShuffledInterleaved(cards []GeneratedCard, rng *rand.Rand) []GeneratedCard {
	out := slices.Clone(cards)
	if rng != nil {
		rng.Shuffle(len(out), func(i, j int) {
			out[i], out[j] = out[j], out[i]
		})
	}
	// Forward greedy pass: if out[i] matches out[i-1], swap with the first later card
	// that differs from out[i-1] (preferring one that also differs from out[i+1]).
	for i := 1; i < len(out); i++ {
		if out[i].EntryPublicID != out[i-1].EntryPublicID {
			continue
		}
		swapIdx := -1
		for j := i + 1; j < len(out); j++ {
			if out[j].EntryPublicID == out[i-1].EntryPublicID {
				continue
			}
			swapIdx = j
			if i+1 >= len(out) || out[j].EntryPublicID != out[i+1].EntryPublicID {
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
		if out[i].EntryPublicID != out[i-1].EntryPublicID {
			continue
		}
		for j := 0; j < i-1; j++ {
			if out[j].EntryPublicID == out[i].EntryPublicID {
				continue
			}
			prevOK := j == 0 || out[i].EntryPublicID != out[j-1].EntryPublicID
			nextOK := out[i].EntryPublicID != out[j+1].EntryPublicID
			dstOK := out[j].EntryPublicID != out[i-1].EntryPublicID && (i+1 >= len(out) || out[j].EntryPublicID != out[i+1].EntryPublicID)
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
