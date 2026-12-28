package study

import (
	"math/rand/v2"

	"github.com/vulpeculaconst/momiji/internal/studycard"
)

// QueuePositionUpdate pairs a study_session_cards primary ID with its new dense queue_position.
type QueuePositionUpdate = studycard.QueuePositionUpdate

// PlanQueue orders generated cards according to order using rng when shuffling.
// It never mutates the input slice.
func PlanQueue(cards []GeneratedCard, order QueueOrder, rng *rand.Rand) []GeneratedCard {
	return studycard.PlanQueue(cards, order, rng)
}

// ComputeReinsertUpdates moves currentID from the head of pendingIDs to min(offset, len-1)
// and returns the dense queue_position updates for the affected prefix.
func ComputeReinsertUpdates(pendingIDs []int64, currentID int64, offset int) []QueuePositionUpdate {
	return studycard.ComputeReinsertUpdates(pendingIDs, currentID, offset)
}
