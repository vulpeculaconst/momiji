package study

import (
	"errors"
	"math/rand/v2"
	"testing"
	"time"
)

func TestServiceLifecycleRetryAndCompletion(t *testing.T) {
	f := newStudyFixture(t)
	ctx := t.Context()

	k1 := f.seedKanji(t, seedKanjiSpec{pub: "kan_one00000001", char: "一", meaningEn: "one", on: "イチ"})
	k2 := f.seedKanji(t, seedKanjiSpec{pub: "kan_two00000002", char: "二", meaningEn: "two", on: "ニ"})
	k3 := f.seedKanji(t, seedKanjiSpec{pub: "kan_three000003", char: "三", meaningEn: "three", on: "サン"})
	col := f.seedRootCollection(t, f.alice, "col_deck0000001", "Numbers", "private", "en", []string{"en"})
	f.addItem(t, col, k1, 0, f.alice, "", "")
	f.addItem(t, col, k2, 1, f.alice, "", "")
	f.addItem(t, col, k3, 2, f.alice, "", "")

	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	svc := NewService(f.database, nil,
		WithClock(func() time.Time { return now }),
		WithRand(rand.New(rand.NewPCG(1, 2))),
	)

	// Create session (6 cards total: 3 meaning + 3 reading:on, interleaved).
	detail, err := svc.CreateSession(ctx, f.alice, CreateSessionInput{
		SourceKind: SourceCollection,
		Collection: &CollectionSourceRequest{CollectionID: "col_deck0000001"},
	})
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	if detail.Progress.TotalCards != 6 || detail.Progress.RemainingCards != 6 || detail.Progress.Accuracy != nil {
		t.Fatalf("unexpected initial progress: %+v", detail.Progress)
	}
	if detail.CurrentCard == nil || len(detail.UpcomingCards) != 3 {
		t.Fatalf("expected current + 3 upcoming cards, got current=%v upcoming=%d", detail.CurrentCard, len(detail.UpcomingCards))
	}

	// Cross-user isolation: bob gets ErrSessionNotFound.
	if _, err := svc.GetSession(ctx, f.bob, detail.ID); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("bob GetSession = %v, want ErrSessionNotFound", err)
	}
	// Non-current card rejected.
	if _, err := svc.RecordCardResult(ctx, f.alice, detail.ID, detail.UpcomingCards[0].ID, RecordResultInput{Outcome: OutcomeCorrect}); !errors.Is(err, ErrCardNotCurrent) {
		t.Fatalf("non-current RecordCardResult = %v, want ErrCardNotCurrent", err)
	}

	// Miss card #0 with retryMissed=true -> re-inserted at index 3 (after the 3 upcoming cards).
	firstCardID := detail.CurrentCard.ID
	expectedNextID := detail.UpcomingCards[0].ID
	afterMiss, err := svc.RecordCardResult(ctx, f.alice, detail.ID, firstCardID, RecordResultInput{
		Outcome:    OutcomeDontKnow,
		AttemptKey: "att-miss-1",
	})
	if err != nil {
		t.Fatalf("RecordCardResult(miss): %v", err)
	}
	if afterMiss.CurrentCard == nil || afterMiss.CurrentCard.ID != expectedNextID {
		t.Fatalf("expected next card %s, got %+v", expectedNextID, afterMiss.CurrentCard)
	}
	if len(afterMiss.UpcomingCards) != 3 || afterMiss.UpcomingCards[2].ID != firstCardID {
		t.Fatalf("expected missed card %s re-inserted at +3 (upcoming[2]), got %+v", firstCardID, afterMiss.UpcomingCards)
	}
	if afterMiss.UpcomingCards[2].WrongCount != 1 || afterMiss.UpcomingCards[2].AttemptCount != 1 {
		t.Fatalf("expected wrongCount=1 attemptCount=1, got %+v", afterMiss.UpcomingCards[2])
	}

	// Idempotent replay of the exact same attemptKey returns 200 without double-counting.
	replayed, err := svc.RecordCardResult(ctx, f.alice, detail.ID, firstCardID, RecordResultInput{
		Outcome:    OutcomeDontKnow,
		AttemptKey: "att-miss-1",
	})
	if err != nil {
		t.Fatalf("replay RecordCardResult: %v", err)
	}
	if replayed.Progress.TotalAttempts != afterMiss.Progress.TotalAttempts {
		t.Fatalf("replay mutated TotalAttempts: got %d want %d", replayed.Progress.TotalAttempts, afterMiss.Progress.TotalAttempts)
	}

	// Update settings mid-session.
	mod := ModalityFlip
	ms := MeaningAllShown
	patched, err := svc.UpdateSessionSettings(ctx, f.alice, detail.ID, UpdateSettingsInput{
		Modality:          &mod,
		MeaningStrictness: &ms,
	})
	if err != nil {
		t.Fatalf("UpdateSessionSettings: %v", err)
	}
	if patched.Settings.Modality != ModalityFlip || patched.Settings.MeaningStrictness != MeaningAllShown {
		t.Fatalf("unexpected patched settings: %+v", patched.Settings)
	}

	// Clear all remaining 6 cards.
	curr := patched
	var finalCardID string
	for curr.CurrentCard != nil {
		finalCardID = curr.CurrentCard.ID
		curr, err = svc.RecordCardResult(ctx, f.alice, detail.ID, finalCardID, RecordResultInput{
			Outcome:    OutcomeCorrect,
			AttemptKey: "clear-" + finalCardID,
		})
		if err != nil {
			t.Fatalf("RecordCardResult(clear %s): %v", finalCardID, err)
		}
	}
	if curr.Status != StatusCompleted || curr.CompletedAt == nil {
		t.Fatalf("expected completed session, got status=%s completedAt=%v", curr.Status, curr.CompletedAt)
	}
	if curr.Progress.ClearedCards != 6 || curr.Progress.FailedCards != 0 || curr.Progress.RemainingCards != 0 {
		t.Fatalf("unexpected final counts: %+v", curr.Progress)
	}
	// 5 of 6 cleared on first try.
	if curr.Progress.FirstTryCorrectCards != 5 || curr.Progress.TotalAttempts != 7 {
		t.Fatalf("expected 5 first-try / 7 attempts, got %+v", curr.Progress)
	}
	if curr.Progress.Accuracy == nil || *curr.Progress.Accuracy < 0.83 || *curr.Progress.Accuracy > 0.84 {
		t.Fatalf("expected accuracy ~5/6, got %v", curr.Progress.Accuracy)
	}

	// Idempotent replay on the session-completing card MUST succeed cleanly.
	replayFinal, err := svc.RecordCardResult(ctx, f.alice, detail.ID, finalCardID, RecordResultInput{
		Outcome:    OutcomeCorrect,
		AttemptKey: "clear-" + finalCardID,
	})
	if err != nil {
		t.Fatalf("replay final card failed: %v", err)
	}
	if replayFinal.Status != StatusCompleted {
		t.Fatalf("expected completed on replay, got %s", replayFinal.Status)
	}

	// Different attempt on completed session returns ErrSessionNotActive.
	if _, err := svc.RecordCardResult(ctx, f.alice, detail.ID, finalCardID, RecordResultInput{
		Outcome:    OutcomeCorrect,
		AttemptKey: "new-key",
	}); !errors.Is(err, ErrSessionNotActive) {
		t.Fatalf("expected ErrSessionNotActive on completed session, got %v", err)
	}
}

func TestServiceSinglePassFailedAndCapAndExpiry(t *testing.T) {
	f := newStudyFixture(t)
	ctx := t.Context()

	rad := f.seedRadical(t, "rad_only0000001", "sun", "日", "Sun", "")
	radCol := f.seedRootCollection(t, f.alice, "col_radonly0001", "Radicals Only", "private", "en", []string{"en"})
	f.addItem(t, radCol, rad, 0, f.alice, "", "")

	k1 := f.seedKanji(t, seedKanjiSpec{pub: "kan_fire0000001", char: "火", meaningEn: "fire", on: "カ"})
	col := f.seedRootCollection(t, f.alice, "col_fire0000001", "Fire", "private", "en", []string{"en"})
	f.addItem(t, col, k1, 0, f.alice, "", "")

	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	svc := NewService(f.database, nil, WithClock(func() time.Time { return now }))

	// Radical-only deck -> ValidationError study.session.empty_cards with skipped stats.
	_, err := svc.CreateSession(ctx, f.alice, CreateSessionInput{
		SourceKind: SourceCollection,
		Collection: &CollectionSourceRequest{CollectionID: "col_radonly0001"},
	})
	var valErr *ValidationError
	if !errors.As(err, &valErr) || len(valErr.Issues) != 1 || valErr.Issues[0].Code != "study.session.empty_cards" {
		t.Fatalf("expected study.session.empty_cards ValidationError, got %v", err)
	}
	if valErr.Issues[0].Params["skippedUnsupportedEntries"] != 1 {
		t.Fatalf("expected skippedUnsupportedEntries=1, got %+v", valErr.Issues[0].Params)
	}

	// Single-pass (retryMissed=false): miss marks card as failed.
	retryFalse := false
	sp, err := svc.CreateSession(ctx, f.alice, CreateSessionInput{
		SourceKind:  SourceCollection,
		Collection:  &CollectionSourceRequest{CollectionID: "col_fire0000001"},
		RetryMissed: &retryFalse,
		CardTypes:   []CardType{CardKanjiMeaning},
	})
	if err != nil {
		t.Fatalf("CreateSession(single-pass): %v", err)
	}
	spDone, err := svc.RecordCardResult(ctx, f.alice, sp.ID, sp.CurrentCard.ID, RecordResultInput{Outcome: OutcomeIncorrect})
	if err != nil {
		t.Fatalf("RecordCardResult(fail): %v", err)
	}
	if spDone.Status != StatusCompleted || spDone.Progress.FailedCards != 1 || spDone.Progress.ClearedCards != 0 {
		t.Fatalf("unexpected single-pass result: %+v", spDone)
	}
	if spDone.Progress.Accuracy == nil || *spDone.Progress.Accuracy != 0 {
		t.Fatalf("expected accuracy=0, got %v", spDone.Progress.Accuracy)
	}

	// Active concurrency cap: creating 6 active sessions keeps only the 5 newest.
	ids := make([]string, 6)
	for i := range 6 {
		now = now.Add(time.Minute)
		d, err := svc.CreateSession(ctx, f.alice, CreateSessionInput{
			SourceKind: SourceCollection,
			Collection: &CollectionSourceRequest{CollectionID: "col_fire0000001"},
			CardTypes:  []CardType{CardKanjiMeaning},
		})
		if err != nil {
			t.Fatalf("CreateSession #%d: %v", i, err)
		}
		ids[i] = d.ID
	}
	if _, err := svc.GetSession(ctx, f.alice, ids[0]); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("expected oldest active session %s to be pruned, got %v", ids[0], err)
	}
	listed, total, err := svc.ListSessions(ctx, f.alice, ListSessionsInput{Status: "active"})
	if err != nil || total != 5 || len(listed) != 5 {
		t.Fatalf("ListSessions(active) = (%d, %d, %v), want 5", len(listed), total, err)
	}

	// Abandon transitions to abandoned with 24h TTL.
	abandoned, err := svc.AbandonSession(ctx, f.alice, ids[5])
	if err != nil || abandoned.Status != StatusAbandoned {
		t.Fatalf("AbandonSession = (%+v, %v)", abandoned.Status, err)
	}

	// Advance 25 hours -> terminal sessions expired inline and pruned by PruneExpired.
	now = now.Add(25 * time.Hour)
	if _, err := svc.GetSession(ctx, f.alice, ids[5]); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("expected abandoned session expired inline after 25h, got %v", err)
	}
	pruned, err := svc.PruneExpired(ctx)
	if err != nil || pruned < 2 {
		t.Fatalf("PruneExpired = (%d, %v), want >= 2 (completed + abandoned)", pruned, err)
	}

	// Advance past 7d idle -> remaining active sessions expire too.
	now = now.Add(ActiveIdleTTL)
	pruned, err = svc.PruneExpired(ctx)
	if err != nil || pruned != 4 {
		t.Fatalf("PruneExpired after 7d = (%d, %v), want 4", pruned, err)
	}

	// Explicit DELETE works and returns ErrSessionNotFound on second delete.
	fresh, err := svc.CreateSession(ctx, f.alice, CreateSessionInput{
		SourceKind: SourceCollection,
		Collection: &CollectionSourceRequest{CollectionID: "col_fire0000001"},
		CardTypes:  []CardType{CardKanjiMeaning},
	})
	if err != nil {
		t.Fatalf("CreateSession(fresh): %v", err)
	}
	if err := svc.DeleteSession(ctx, f.alice, fresh.ID); err != nil {
		t.Fatalf("DeleteSession: %v", err)
	}
	if err := svc.DeleteSession(ctx, f.alice, fresh.ID); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("second DeleteSession = %v, want ErrSessionNotFound", err)
	}
}
