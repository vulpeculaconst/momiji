package study

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"testing"
)

func makeTestCards(entries int, facetsPerEntry int) []GeneratedCard {
	cards := make([]GeneratedCard, 0, entries*facetsPerEntry)
	for e := range entries {
		entryPub := fmt.Sprintf("kan_%03d", e)
		for f := range facetsPerEntry {
			cards = append(cards, GeneratedCard{
				CardType:      CardKanjiMeaning,
				FacetKey:      fmt.Sprintf("f%d", f),
				EntryID:       int64(e + 1),
				EntryPublicID: entryPub,
			})
		}
	}
	return cards
}

func countAdjacentSameEntry(cards []GeneratedCard) int {
	adj := 0
	for i := 1; i < len(cards); i++ {
		if cards[i].EntryPublicID == cards[i-1].EntryPublicID {
			adj++
		}
	}
	return adj
}

func TestPlanQueueDeckInterleaved(t *testing.T) {
	t.Parallel()
	// 7 entries x 3 facets -> window 1: entries 0..4, window 2: entries 5..6.
	input := makeTestCards(7, 3)
	got := PlanQueue(input, OrderDeckInterleaved, nil)
	if len(got) != len(input) {
		t.Fatalf("len(got) = %d, want %d", len(got), len(input))
	}
	if adj := countAdjacentSameEntry(got); adj != 0 {
		t.Fatalf("expected 0 adjacent same-entry cards, got %d", adj)
	}
	// First round of window 1 must be f0 for entries 0..4 in encounter order.
	for i := range 5 {
		wantEntry := fmt.Sprintf("kan_%03d", i)
		if got[i].EntryPublicID != wantEntry || got[i].FacetKey != "f0" {
			t.Fatalf("got[%d] = (%s, %s), want (%s, f0)", i, got[i].EntryPublicID, got[i].FacetKey, wantEntry)
		}
	}
	// Window 2 begins at index 15 with entry 5.
	if got[15].EntryPublicID != "kan_005" || got[15].FacetKey != "f0" {
		t.Fatalf("got[15] = (%s, %s), want (kan_005, f0)", got[15].EntryPublicID, got[15].FacetKey)
	}
}

func TestPlanQueueShuffledInterleavedDeterministic(t *testing.T) {
	t.Parallel()
	input := makeTestCards(6, 3)
	rng1 := rand.New(rand.NewPCG(1, 2))
	rng2 := rand.New(rand.NewPCG(1, 2))

	got1 := PlanQueue(input, OrderShuffledInterleaved, rng1)
	got2 := PlanQueue(input, OrderShuffledInterleaved, rng2)
	if !reflect.DeepEqual(got1, got2) {
		t.Fatal("expected deterministic output for identical PCG seeds")
	}
	if len(got1) != len(input) {
		t.Fatalf("len(got1) = %d, want %d", len(got1), len(input))
	}
	if adj := countAdjacentSameEntry(got1); adj != 0 {
		t.Fatalf("expected 0 adjacent same-entry cards for 6x3 deck, got %d", adj)
	}

	// Verify input slice was not mutated.
	if input[0].EntryPublicID != "kan_000" || input[1].EntryPublicID != "kan_000" {
		t.Fatal("input slice was mutated by PlanQueue")
	}
}

func TestPlanQueueTinyDecks(t *testing.T) {
	t.Parallel()
	single := makeTestCards(1, 3)
	got := PlanQueue(single, OrderDeckInterleaved, nil)
	if len(got) != 3 {
		t.Fatalf("single entry len = %d, want 3", len(got))
	}
	two := makeTestCards(2, 2)
	gotTwo := PlanQueue(two, OrderShuffledInterleaved, rand.New(rand.NewPCG(7, 9)))
	if adj := countAdjacentSameEntry(gotTwo); adj != 0 {
		t.Fatalf("expected 0 adjacent same-entry cards for 2x2 deck, got %d", adj)
	}
}

func TestComputeReinsertUpdates(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		pending []int64
		current int64
		offset  int
		want    []QueuePositionUpdate
	}{
		{name: "single card", pending: []int64{10}, current: 10, offset: 3, want: nil},
		{name: "two cards", pending: []int64{10, 20}, current: 10, offset: 3, want: []QueuePositionUpdate{{CardID: 20, QueuePosition: 0}, {CardID: 10, QueuePosition: 1}}},
		{name: "three cards", pending: []int64{10, 20, 30}, current: 10, offset: 3, want: []QueuePositionUpdate{{CardID: 20, QueuePosition: 0}, {CardID: 30, QueuePosition: 1}, {CardID: 10, QueuePosition: 2}}},
		{name: "four cards", pending: []int64{10, 20, 30, 40}, current: 10, offset: 3, want: []QueuePositionUpdate{{CardID: 20, QueuePosition: 0}, {CardID: 30, QueuePosition: 1}, {CardID: 40, QueuePosition: 2}, {CardID: 10, QueuePosition: 3}}},
		{name: "ten cards", pending: []int64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, current: 1, offset: 3, want: []QueuePositionUpdate{{CardID: 2, QueuePosition: 0}, {CardID: 3, QueuePosition: 1}, {CardID: 4, QueuePosition: 2}, {CardID: 1, QueuePosition: 3}}},
		{name: "non-head noop", pending: []int64{10, 20, 30}, current: 20, offset: 3, want: nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ComputeReinsertUpdates(tc.pending, tc.current, tc.offset)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}
