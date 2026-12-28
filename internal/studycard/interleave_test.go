package studycard

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"
)

func TestSeparateSiblings(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		got := SeparateSiblings([]string{}, func(s string) string { return s })
		if len(got) != 0 {
			t.Fatalf("len(got) = %d, want 0", len(got))
		}
	})

	t.Run("single item", func(t *testing.T) {
		in := []string{"a"}
		got := SeparateSiblings(in, func(s string) string { return s })
		if !slices.Equal(got, []string{"a"}) {
			t.Fatalf("got %v, want [a]", got)
		}
	})

	t.Run("all same entry", func(t *testing.T) {
		in := []string{"a", "a", "a"}
		got := SeparateSiblings(in, func(s string) string { return s })
		if !slices.Equal(got, []string{"a", "a", "a"}) {
			t.Fatalf("got %v, want [a a a]", got)
		}
	})

	t.Run("tail collision repaired by backward pass", func(t *testing.T) {
		in := []string{"b", "c", "a", "a"}
		got := SeparateSiblings(in, func(s string) string { return s })
		if len(got) != len(in) {
			t.Fatalf("len(got) = %d, want %d", len(got), len(in))
		}
		for i := 1; i < len(got); i++ {
			if got[i] == got[i-1] {
				t.Fatalf("adjacent duplicate at %d in %v", i, got)
			}
		}
		// Original slice must not be mutated.
		if !slices.Equal(in, []string{"b", "c", "a", "a"}) {
			t.Fatalf("input mutated: %v", in)
		}
	})

	t.Run("preserves multiset of items", func(t *testing.T) {
		type item struct {
			key string
			id  int
		}
		in := []item{
			{"a", 1}, {"a", 2}, {"b", 3}, {"c", 4}, {"a", 5},
		}
		got := SeparateSiblings(in, func(x item) string { return x.key })
		if len(got) != len(in) {
			t.Fatalf("len(got) = %d, want %d", len(got), len(in))
		}
		wantCounts := make(map[item]int, len(in))
		gotCounts := make(map[item]int, len(got))
		for _, x := range in {
			wantCounts[x]++
		}
		for _, x := range got {
			gotCounts[x]++
		}
		if !reflect.DeepEqual(gotCounts, wantCounts) {
			t.Fatalf("multiset mismatch: got %+v, want %+v", got, in)
		}
		for i := 1; i < len(got); i++ {
			if got[i].key == got[i-1].key {
				t.Fatalf("adjacent duplicate key %q in %+v", got[i].key, got)
			}
		}
	})

	t.Run("nil keyFn returns clone", func(t *testing.T) {
		in := []string{"a", "a", "b"}
		got := SeparateSiblings(in, nil)
		if !slices.Equal(got, in) {
			t.Fatalf("got %v, want %v", got, in)
		}
	})
}

func TestPlanQueueAndReinsert(t *testing.T) {
	var cards []GeneratedCard
	for e := range 7 {
		pub := fmt.Sprintf("kan_%03d", e)
		for f := range 3 {
			cards = append(cards, GeneratedCard{
				CardType:      CardKanjiMeaning,
				FacetKey:      fmt.Sprintf("f%d", f),
				EntryID:       int64(e + 1),
				EntryPublicID: pub,
			})
		}
	}

	deck := PlanQueue(cards, OrderDeckInterleaved, nil)
	for i := 1; i < len(deck); i++ {
		if deck[i].EntryPublicID == deck[i-1].EntryPublicID {
			t.Fatalf("deck interleaved had adjacent same entry at %d", i)
		}
	}

	shuf := PlanQueue(cards, OrderShuffledInterleaved, rand.New(rand.NewPCG(42, 99)))
	for i := 1; i < len(shuf); i++ {
		if shuf[i].EntryPublicID == shuf[i-1].EntryPublicID {
			t.Fatalf("shuffled interleaved had adjacent same entry at %d", i)
		}
	}

	upd := ComputeReinsertUpdates([]int64{10, 20, 30, 40}, 10, 2)
	want := []QueuePositionUpdate{{CardID: 20, QueuePosition: 0}, {CardID: 30, QueuePosition: 1}, {CardID: 10, QueuePosition: 2}}
	if !reflect.DeepEqual(upd, want) {
		t.Fatalf("ComputeReinsertUpdates = %+v, want %+v", upd, want)
	}
}
