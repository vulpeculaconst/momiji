package srs

import (
	"database/sql"
	"encoding/base64"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/fsrs"
	"github.com/vulpeculaconst/momiji/internal/studycard"
)

func TestListCardsFiltersPaginationAndRedaction(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := newSRSFixture(t)
	now := time.Date(2026, 6, 10, 9, 0, 0, 0, time.UTC)
	svc := NewService(f.database, nil, WithClock(func() time.Time { return now }))

	k1 := f.seedKanji(t, seedKanjiSpec{
		pub:       "kan_lst_one0001",
		char:      "山",
		meaningEn: "mountain",
		on:        "サン",
		kun:       "やま",
		strokes:   []string{"M10,10 L10,90"},
	})
	k2 := f.seedKanji(t, seedKanjiSpec{
		pub:       "kan_lst_two0002",
		char:      "川",
		meaningEn: "river",
		on:        "セン",
	})
	r1 := f.seedRadical(t, "rad_lst_one0001", "lst-rad", "口", "mouth", "")

	sharedPub := "col_lst_shared1"
	sharedID := f.seedRootCollection(t, f.bob, sharedPub, "Secret Shared Deck", "private", "en", []string{"en"})
	f.addMember(t, sharedID, f.alice, "viewer")

	ownPub := "col_lst_own0001"
	ownID := f.seedRootCollection(t, f.alice, ownPub, "Alice Own Deck", "private", "en", []string{"en"})

	// Seed 5 cards with overlapping updated_at timestamps to exercise keyset tie-breaking.
	t1 := now.Add(-10 * time.Minute)
	t2 := now.Add(-5 * time.Minute)
	c1 := f.seedDueSRSCard(t, f.alice, k1, studycard.CardKanjiMeaning, "meaning", fsrs.StateReview, 3.0, 5.0, 2, 0, 0, now, t1, t1, nil, &sharedID, "en")
	c2 := f.seedDueSRSCard(t, f.alice, k1, studycard.CardKanjiReading, "reading:on", fsrs.StateReview, 3.0, 5.0, 2, 0, 0, now, t2, t2, nil, &ownID, "en")
	c3 := f.seedDueSRSCard(t, f.alice, k1, studycard.CardKanjiReading, "reading:kun", fsrs.StateReview, 3.0, 5.0, 2, 0, 0, now, t2, t2, nil, &ownID, "en")
	c4 := f.seedDueSRSCard(t, f.alice, k2, studycard.CardKanjiMeaning, "meaning", fsrs.StateReview, 3.0, 5.0, 2, 0, 0, now, t2, t2, nil, &ownID, "en")
	c5 := f.seedDueSRSCard(t, f.alice, r1, studycard.CardRadicalNaming, "name", fsrs.StateReview, 3.0, 5.0, 2, 0, 0, now, t1, t1, nil, nil, "en")

	// Suspend c2 and mark c3 known at distinct later timestamps.
	now = now.Add(1 * time.Second)
	if _, err := svc.UpdateCard(ctx, f.alice, c2, UpdateCardInput{Action: CardActionSuspend}); err != nil {
		t.Fatalf("suspend c2: %v", err)
	}
	now = now.Add(1 * time.Second)
	if _, err := svc.UpdateCard(ctx, f.alice, c3, UpdateCardInput{Action: CardActionMarkKnown}); err != nil {
		t.Fatalf("mark_known c3: %v", err)
	}

	// Revoke Alice's access to shared deck -> title must be redacted to nil!
	f.removeMember(t, sharedID, f.alice)

	// Paginate across all 5 cards with limit=2: zero duplicates, zero gaps!
	var collected []string
	var cursor string
	for page := range 10 {
		res, err := svc.ListCards(ctx, f.alice, ListCardsInput{
			Status: "all",
			Cursor: cursor,
			Limit:  2,
		})
		if err != nil {
			t.Fatalf("ListCards(page %d): %v", page, err)
		}
		if res.Total != 5 {
			t.Fatalf("expected Total=5, got %d", res.Total)
		}
		for _, item := range res.Items {
			if slices.Contains(collected, item.CardID) {
				t.Fatalf("duplicate card %s across pages", item.CardID)
			}
			collected = append(collected, item.CardID)
			if item.CardID == c1 {
				if item.OriginCollectionID == nil || *item.OriginCollectionID != sharedPub {
					t.Fatalf("expected c1 OriginCollectionID=%s, got %v", sharedPub, item.OriginCollectionID)
				}
				if item.OriginCollectionTitle != nil {
					t.Fatalf("expected revoked deck title redacted to nil, got %q", *item.OriginCollectionTitle)
				}
			}
			if item.CardID == c4 {
				if item.OriginCollectionTitle == nil || *item.OriginCollectionTitle != "Alice Own Deck" {
					t.Fatalf("expected c4 OriginCollectionTitle='Alice Own Deck', got %v", item.OriginCollectionTitle)
				}
				if item.Display != "川" || item.PrimaryMeaning != "river" {
					t.Fatalf("unexpected c4 display/meaning: %q / %q", item.Display, item.PrimaryMeaning)
				}
			}
			if item.CardID == c5 {
				if item.Display != "口" || item.PrimaryMeaning != "mouth" || item.OriginCollectionID != nil {
					t.Fatalf("unexpected c5 summary: %+v", item)
				}
			}
		}
		if res.NextCursor == "" {
			break
		}
		cursor = res.NextCursor
	}
	if len(collected) != 5 {
		t.Fatalf("expected 5 total unique cards across pages, got %d (%v)", len(collected), collected)
	}

	// Filters: status, cardType, entryId, collectionId.
	suspRes, err := svc.ListCards(ctx, f.alice, ListCardsInput{Status: "suspended"})
	if err != nil || suspRes.Total != 1 || suspRes.Items[0].CardID != c2 {
		t.Fatalf("unexpected suspended filter result: %+v err=%v", suspRes, err)
	}
	knownRes, err := svc.ListCards(ctx, f.alice, ListCardsInput{Status: "known"})
	if err != nil || knownRes.Total != 1 || knownRes.Items[0].CardID != c3 {
		t.Fatalf("unexpected known filter result: %+v err=%v", knownRes, err)
	}
	typeRes, err := svc.ListCards(ctx, f.alice, ListCardsInput{CardType: string(studycard.CardRadicalNaming)})
	if err != nil || typeRes.Total != 1 || typeRes.Items[0].CardID != c5 {
		t.Fatalf("unexpected cardType filter result: %+v err=%v", typeRes, err)
	}
	entryRes, err := svc.ListCards(ctx, f.alice, ListCardsInput{EntryID: "kan_lst_one0001"})
	if err != nil || entryRes.Total != 3 {
		t.Fatalf("unexpected entryId filter result: total=%d err=%v", entryRes.Total, err)
	}
	colRes, err := svc.ListCards(ctx, f.alice, ListCardsInput{CollectionID: ownPub})
	if err != nil || colRes.Total != 3 {
		t.Fatalf("unexpected collectionId filter result: total=%d err=%v", colRes.Total, err)
	}
	// Revoked/private collectionId filter returns authz.ErrNotFound.
	if _, err := svc.ListCards(ctx, f.alice, ListCardsInput{CollectionID: sharedPub}); !errors.Is(err, authz.ErrNotFound) {
		t.Fatalf("expected authz.ErrNotFound for revoked collection filter, got %v", err)
	}

	// Validation: "unlearned" rejected (SQL only supports active|suspended|known), invalid/oversized cursor rejected.
	for _, tc := range []struct {
		name     string
		input    ListCardsInput
		wantCode string
	}{
		{name: "unlearned status", input: ListCardsInput{Status: "unlearned"}, wantCode: "srs.card.invalid_status"},
		{name: "bad cardType", input: ListCardsInput{CardType: "bogus"}, wantCode: "srs.card.invalid_card_type"},
		{name: "malformed cursor", input: ListCardsInput{Cursor: "not-valid-base64!!!"}, wantCode: "pagination.invalid_cursor"},
		{name: "unknown cursor field", input: ListCardsInput{Cursor: base64.RawURLEncoding.EncodeToString([]byte(`{"u":1,"p":"validpub01","id":42}`))}, wantCode: "pagination.invalid_cursor"},
		{name: "oversized cursor", input: ListCardsInput{Cursor: strings.Repeat("a", MaxCardCursorLength+1)}, wantCode: "pagination.invalid_cursor"},
	} {
		_, err := svc.ListCards(ctx, f.alice, tc.input)
		var vErr *ValidationError
		if !errors.As(err, &vErr) {
			t.Fatalf("%s: expected ValidationError, got %v", tc.name, err)
		}
		if len(vErr.Issues) == 0 || vErr.Issues[0].Code != tc.wantCode {
			t.Fatalf("%s: expected code %q, got %+v", tc.name, tc.wantCode, vErr.Issues)
		}
	}
}

func TestUpdateCardIdempotencyStatePreservationAndResetGeneration(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := newSRSFixture(t)
	wq := f.database.WriteQueries()
	now := time.Date(2026, 6, 11, 10, 0, 0, 0, time.UTC)
	svc := NewService(f.database, nil, WithClock(func() time.Time { return now }))

	noFuzz := false
	if _, err := svc.UpdateSettings(ctx, f.alice, UpdateSettingsInput{
		EnableFuzz: &noFuzz,
	}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}

	k := f.seedKanji(t, seedKanjiSpec{
		pub:       "kan_upd_one0001",
		char:      "火",
		meaningEn: "fire",
		on:        "カ",
	})
	gradAt := now.Add(-24 * time.Hour)
	dueAt := now.Add(-2 * time.Hour)
	cardPub := f.seedDueSRSCard(t, f.alice, k, studycard.CardKanjiMeaning, "meaning", fsrs.StateReview, 4.25, 5.5, 3, 1, 0, dueAt, gradAt, gradAt, nil, nil, "en")

	// Bob cannot update Alice's card; invalid action returns ValidationError.
	if _, err := svc.UpdateCard(ctx, f.bob, cardPub, UpdateCardInput{Action: CardActionSuspend}); !errors.Is(err, ErrCardNotFound) {
		t.Fatalf("expected ErrCardNotFound for bob, got %v", err)
	}
	_, err := svc.UpdateCard(ctx, f.alice, cardPub, UpdateCardInput{Action: CardAction("archive")})
	var vErr *ValidationError
	if !errors.As(err, &vErr) {
		t.Fatalf("expected *ValidationError for invalid action, got %v", err)
	}
	if len(vErr.Issues) != 1 || vErr.Issues[0].Code != "srs.card.invalid_action" {
		t.Fatalf("expected srs.card.invalid_action, got %+v", vErr.Issues)
	}

	// Grade once under generation 1 so historical review log exists.
	g1, err := svc.GradeReviewCard(ctx, f.alice, cardPub, GradeReviewInput{
		Rating:     fsrs.RatingGood,
		Modality:   ModalityTyped,
		AttemptKey: "gen1-review",
	})
	if err != nil {
		t.Fatalf("GradeReviewCard(gen1): %v", err)
	}

	// Suspend (twice = idempotent) -> preserves FSRS state!
	s1, err := svc.UpdateCard(ctx, f.alice, cardPub, UpdateCardInput{Action: CardActionSuspend})
	if err != nil {
		t.Fatalf("suspend 1: %v", err)
	}
	if s1.Status != CardSuspended || !s1.Graduated || s1.Stability != g1.Stability || s1.Reps != g1.Reps || s1.DueAt == nil || !s1.DueAt.Equal(g1.DueAt) {
		t.Fatalf("suspend did not preserve FSRS state: %+v", s1)
	}
	s2, err := svc.UpdateCard(ctx, f.alice, cardPub, UpdateCardInput{Action: CardActionSuspend})
	if err != nil || s2.Version != s1.Version {
		t.Fatalf("expected idempotent suspend keeping version=%d, got %+v err=%v", s1.Version, s2, err)
	}

	// Mark known (twice = idempotent) -> preserves FSRS state!
	k1, err := svc.UpdateCard(ctx, f.alice, cardPub, UpdateCardInput{Action: CardActionMarkKnown})
	if err != nil {
		t.Fatalf("mark_known 1: %v", err)
	}
	if k1.Status != CardKnown || !k1.Graduated || k1.Stability != g1.Stability {
		t.Fatalf("mark_known did not preserve FSRS state: %+v", k1)
	}
	k2, err := svc.UpdateCard(ctx, f.alice, cardPub, UpdateCardInput{Action: CardActionMarkKnown})
	if err != nil || k2.Version != k1.Version {
		t.Fatalf("expected idempotent mark_known keeping version=%d, got %+v err=%v", k1.Version, k2, err)
	}

	// Unsuspend (twice = idempotent) -> restores active preserving FSRS state!
	u1, err := svc.UpdateCard(ctx, f.alice, cardPub, UpdateCardInput{Action: CardActionUnsuspend})
	if err != nil {
		t.Fatalf("unsuspend 1: %v", err)
	}
	if u1.Status != CardActive || !u1.Graduated || u1.Stability != g1.Stability || u1.DueAt == nil || !u1.DueAt.Equal(g1.DueAt) {
		t.Fatalf("unsuspend did not preserve FSRS state: %+v", u1)
	}
	u2, err := svc.UpdateCard(ctx, f.alice, cardPub, UpdateCardInput{Action: CardActionUnsuspend})
	if err != nil || u2.Version != u1.Version {
		t.Fatalf("expected idempotent unsuspend keeping version=%d, got %+v err=%v", u1.Version, u2, err)
	}

	// Reset -> unlearned, card_generation incremented to 2, historical review log preserved!
	reset, err := svc.UpdateCard(ctx, f.alice, cardPub, UpdateCardInput{Action: CardActionReset})
	if err != nil {
		t.Fatalf("reset: %v", err)
	}
	if reset.Status != CardActive || reset.Graduated || reset.DueAt != nil || reset.LastReviewAt != nil ||
		reset.FSRSState != fsrs.StateNew || reset.Stability != 0 || reset.Difficulty != 0 ||
		reset.Reps != 0 || reset.Lapses != 0 || reset.Step != 0 || reset.CardGeneration != 2 {
		t.Fatalf("unexpected reset card summary: %+v", reset)
	}

	cardRow := f.mustGetCard(t, f.alice, k, "meaning")
	gen1Log, err := wq.GetOwnSRSReviewLogByAttemptKey(ctx, sqlcgen.GetOwnSRSReviewLogByAttemptKeyParams{
		UserID:     f.alice.UserID.Int64(),
		SrsCardID:  cardRow.ID,
		AttemptKey: sql.NullString{String: "gen1-review", Valid: true},
	})
	if err != nil {
		t.Fatalf("historical gen1 review log missing after reset: %v", err)
	}
	if gen1Log.CardGeneration != 1 {
		t.Fatalf("expected gen1Log.CardGeneration=1, got %d", gen1Log.CardGeneration)
	}

	// Re-graduate via UpsertOwnSRSCardOnGraduation and grade again -> new log MUST record card_generation = 2!
	regradAt := now.Add(1 * time.Hour)
	now = regradAt.Add(15 * time.Minute)
	if _, err := wq.UpsertOwnSRSCardOnGraduation(ctx, sqlcgen.UpsertOwnSRSCardOnGraduationParams{
		PublicID:           "unused_on_conflict",
		UserID:             f.alice.UserID.Int64(),
		EntryID:            k,
		CardType:           string(studycard.CardKanjiMeaning),
		FacetKey:           "meaning",
		FsrsState:          string(fsrs.StateLearning),
		Stability:          2.5,
		Difficulty:         5.0,
		ElapsedDays:        0,
		ScheduledDays:      15.0 / 1440.0,
		Reps:               1,
		Lapses:             0,
		Step:               0,
		DueAt:              sql.NullInt64{Int64: now.Unix(), Valid: true},
		LastReviewAt:       sql.NullInt64{Int64: regradAt.Unix(), Valid: true},
		GraduatedAt:        sql.NullInt64{Int64: regradAt.Unix(), Valid: true},
		OriginCollectionID: sql.NullInt64{},
		OriginLocale:       "en",
		LearnedTargetsJson: `{"version":1}`,
		Now:                regradAt.Unix(),
	}); err != nil {
		t.Fatalf("re-graduate after reset: %v", err)
	}

	if _, err := svc.GradeReviewCard(ctx, f.alice, cardPub, GradeReviewInput{
		Rating:     fsrs.RatingGood,
		Modality:   ModalityTyped,
		AttemptKey: "gen2-review",
	}); err != nil {
		t.Fatalf("GradeReviewCard(gen2): %v", err)
	}
	gen2Log, err := wq.GetOwnSRSReviewLogByAttemptKey(ctx, sqlcgen.GetOwnSRSReviewLogByAttemptKeyParams{
		UserID:     f.alice.UserID.Int64(),
		SrsCardID:  cardRow.ID,
		AttemptKey: sql.NullString{String: "gen2-review", Valid: true},
	})
	if err != nil {
		t.Fatalf("gen2 review log missing: %v", err)
	}
	if gen2Log.CardGeneration != 2 {
		t.Fatalf("expected gen2Log.CardGeneration=2, got %d", gen2Log.CardGeneration)
	}
}
