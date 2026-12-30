package study

import (
	"context"
	"database/sql"
	"errors"
	"math/rand/v2"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
)

func TestServiceLifecycleRetryAndCompletion(t *testing.T) {
	t.Parallel()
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

	// Idempotent replay of the exact same attemptKey returns 200 without mutating state or re-queueing.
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
	if replayed.CurrentCard == nil || replayed.CurrentCard.ID != afterMiss.CurrentCard.ID {
		t.Fatalf("replay mutated CurrentCard: got %+v want %+v", replayed.CurrentCard, afterMiss.CurrentCard)
	}
	if len(replayed.UpcomingCards) != 3 || replayed.UpcomingCards[2].ID != firstCardID {
		t.Fatalf("replay mutated UpcomingCards order: %+v", replayed.UpcomingCards)
	}
	if replayed.UpcomingCards[2].WrongCount != 1 || replayed.UpcomingCards[2].AttemptCount != 1 {
		t.Fatalf("replay mutated card attempt/wrong counts: %+v", replayed.UpcomingCards[2])
	}
	if replayed.UpcomingCards[2].LastOutcome == nil || *replayed.UpcomingCards[2].LastOutcome != OutcomeDontKnow {
		t.Fatalf("expected LastOutcome=dont_know preserved, got %+v", replayed.UpcomingCards[2].LastOutcome)
	}

	// Whitespace-only attemptKey rejected with validation error.
	if _, err := svc.RecordCardResult(ctx, f.alice, detail.ID, expectedNextID, RecordResultInput{
		Outcome:    OutcomeCorrect,
		AttemptKey: "   ",
	}); err == nil {
		t.Fatal("expected validation error for whitespace-only attemptKey")
	}

	// Clear one card with Overridden=true, then verify ErrCardAlreadyResolved on non-matching key.
	clearedOne, err := svc.RecordCardResult(ctx, f.alice, detail.ID, expectedNextID, RecordResultInput{
		Outcome:    OutcomeCorrect,
		Overridden: true,
		AttemptKey: "clear-override",
	})
	if err != nil {
		t.Fatalf("clear with override: %v", err)
	}
	if _, err := svc.RecordCardResult(ctx, f.alice, detail.ID, expectedNextID, RecordResultInput{
		Outcome:    OutcomeCorrect,
		AttemptKey: "different-key",
	}); !errors.Is(err, ErrCardAlreadyResolved) {
		t.Fatalf("expected ErrCardAlreadyResolved, got %v", err)
	}
	if _, err := svc.RecordCardResult(ctx, f.alice, detail.ID, "scd_missing00001", RecordResultInput{
		Outcome: OutcomeCorrect,
	}); !errors.Is(err, ErrCardNotFound) {
		t.Fatalf("expected ErrCardNotFound, got %v", err)
	}
	// Verify card row preserved LastOverridden=1 and LastOutcome='correct'.
	cardRow, err := f.database.ReadQueries().GetOwnStudySessionCardByPublicID(ctx, sqlcgen.GetOwnStudySessionCardByPublicIDParams{
		SessionID: func() int64 {
			s, err := f.database.ReadQueries().GetOwnStudySessionByPublicID(ctx, sqlcgen.GetOwnStudySessionByPublicIDParams{
				UserID:   f.alice.UserID.Int64(),
				PublicID: detail.ID,
			})
			if err != nil {
				t.Fatalf("get session row: %v", err)
			}
			return s.ID
		}(),
		UserID:   f.alice.UserID.Int64(),
		PublicID: expectedNextID,
	})
	if err != nil || cardRow.LastOverridden != 1 || cardRow.LastOutcome.String != string(OutcomeCorrect) {
		t.Fatalf("expected LastOverridden=1 LastOutcome=correct, got (%+v, %v)", cardRow, err)
	}
	_ = clearedOne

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

func TestServiceConcurrentCreateSessionNoRNGDeadlock(t *testing.T) {
	t.Parallel()
	f := newStudyFixture(t)
	ctx := t.Context()

	entered := make(chan struct{}, 1)
	release := make(chan struct{})
	first := true

	src := &blockingCardSource{
		fn: func() {
			if first {
				first = false
				entered <- struct{}{}
				<-release
			}
		},
	}
	svc := NewService(f.database, nil, WithSourceRegistry(NewSourceRegistry(src)))

	done1 := make(chan error, 1)
	go func() {
		_, err := svc.CreateSession(ctx, f.alice, CreateSessionInput{
			SourceKind: SourceCollection,
			Collection: &CollectionSourceRequest{CollectionID: "col_block000001"},
		})
		done1 <- err
	}()
	<-entered

	// Second caller MUST finish immediately even while first BuildCards is blocked.
	done2 := make(chan error, 1)
	go func() {
		_, err := svc.CreateSession(ctx, f.bob, CreateSessionInput{
			SourceKind: SourceCollection,
			Collection: &CollectionSourceRequest{CollectionID: "col_block000002"},
		})
		done2 <- err
	}()
	select {
	case err := <-done2:
		if err != nil {
			t.Fatalf("second CreateSession failed: %v", err)
		}
	case <-time.After(3 * time.Second):
		close(release)
		t.Fatal("second CreateSession blocked on first BuildCards (rngMu held across I/O?)")
	}
	close(release)
	if err := <-done1; err != nil {
		t.Fatalf("first CreateSession failed: %v", err)
	}
}

type stubCardSource struct {
	cards []GeneratedCard
}

func (s stubCardSource) Kind() SourceKind { return SourceCollection }

func (s stubCardSource) BuildCards(_ context.Context, _ *sqlcgen.Queries, _ authz.Principal, _ CreateSessionInput, _ *rand.Rand) (ResolvedCardBatch, error) {
	return ResolvedCardBatch{
		SourceMeta: SourceMeta{Kind: SourceCollection, CollectionID: "col_stub0000001"},
		Cards:      s.cards,
	}, nil
}

type blockingCardSource struct {
	mu sync.Mutex
	fn func()
}

func (s *blockingCardSource) Kind() SourceKind { return SourceCollection }

func (s *blockingCardSource) BuildCards(_ context.Context, _ *sqlcgen.Queries, _ authz.Principal, _ CreateSessionInput, _ *rand.Rand) (ResolvedCardBatch, error) {
	s.mu.Lock()
	fn := s.fn
	s.fn = nil
	s.mu.Unlock()
	if fn != nil {
		fn()
	}
	return ResolvedCardBatch{
		SourceMeta: SourceMeta{Kind: SourceCollection, CollectionID: "col_block000001"},
		Cards: []GeneratedCard{
			{
				CardType:       CardKanjiMeaning,
				FacetKey:       "meaning",
				EntryID:        0,
				EntryPublicID:  "kan_one00000001",
				EntryKind:      "kanji",
				PayloadVersion: PayloadVersionV1,
				Payload:        KanjiMeaningPayload{Character: "一"},
			},
		},
	}, nil
}

func TestServiceSinglePassFailedAndCapAndExpiry(t *testing.T) {
	t.Parallel()
	f := newStudyFixture(t)
	ctx := t.Context()

	rad := f.seedRadical(t, "rad_only0000001", "sun-glyphless", "", "Sun", "")
	radCol := f.seedRootCollection(t, f.alice, "col_radonly0001", "Radicals Only", "private", "en", []string{"en"})
	f.addItem(t, radCol, rad, 0, f.alice, "", "")

	k1 := f.seedKanji(t, seedKanjiSpec{pub: "kan_fire0000001", char: "火", meaningEn: "fire", on: "カ"})
	col := f.seedRootCollection(t, f.alice, "col_fire0000001", "Fire", "private", "en", []string{"en"})
	f.addItem(t, col, k1, 0, f.alice, "", "")

	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	svc := NewService(f.database, nil, WithClock(func() time.Time { return now }))

	// Glyphless radical-only deck -> ValidationError study.session.empty_cards with skippedNoMatchingFacetEntries=1.
	_, err := svc.CreateSession(ctx, f.alice, CreateSessionInput{
		SourceKind: SourceCollection,
		Collection: &CollectionSourceRequest{CollectionID: "col_radonly0001"},
	})
	var valErr *ValidationError
	if !errors.As(err, &valErr) || len(valErr.Issues) != 1 || valErr.Issues[0].Code != "study.session.empty_cards" {
		t.Fatalf("expected study.session.empty_cards ValidationError, got %v", err)
	}
	if valErr.Issues[0].Params["skippedUnsupportedEntries"] != 0 || valErr.Issues[0].Params["skippedNoMatchingFacetEntries"] != 1 {
		t.Fatalf("expected skippedUnsupportedEntries=0 skippedNoMatchingFacetEntries=1, got %+v", valErr.Issues[0].Params)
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

	// Verify negative lifecycle checks on completed session.
	mod := ModalityFlip
	if _, err := svc.UpdateSessionSettings(ctx, f.alice, spDone.ID, UpdateSettingsInput{Modality: &mod}); !errors.Is(err, ErrSessionNotActive) {
		t.Fatalf("expected ErrSessionNotActive on UpdateSessionSettings(completed), got %v", err)
	}
	if _, err := svc.AbandonSession(ctx, f.alice, spDone.ID); !errors.Is(err, ErrSessionNotActive) {
		t.Fatalf("expected ErrSessionNotActive on AbandonSession(completed), got %v", err)
	}
	if err := svc.DeleteSession(ctx, f.bob, spDone.ID); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("expected ErrSessionNotFound on bob DeleteSession, got %v", err)
	}

	// Revoked deck access: publish -> bob creates session -> unpublish -> bob gets ErrSessionNotFound.
	pubCol := f.seedRootCollection(t, f.alice, "col_pubrev00001", "Public Deck", "published", "en", []string{"en"})
	f.addItem(t, pubCol, k1, 0, f.alice, "", "")
	bobSess, err := svc.CreateSession(ctx, f.bob, CreateSessionInput{
		SourceKind: SourceCollection,
		Collection: &CollectionSourceRequest{CollectionID: "col_pubrev00001"},
		CardTypes:  []CardType{CardKanjiMeaning},
	})
	if err != nil {
		t.Fatalf("bob CreateSession(published): %v", err)
	}
	if _, err := f.database.WriteQueries().UpdateCollection(ctx, sqlcgen.UpdateCollectionParams{
		ID:                       pubCol,
		Title:                    "Public Deck",
		Description:              "",
		Visibility:               sql.NullString{String: "private", Valid: true},
		PublishedAt:              sql.NullInt64{},
		DefaultIncludeComponents: sql.NullString{String: "none", Valid: true},
		DefaultSkipEarlierItems:  sql.NullInt64{Int64: 1, Valid: true},
		PrimaryLocale:            sql.NullString{String: "en", Valid: true},
		UpdatedAt:                now.Unix(),
	}); err != nil {
		t.Fatalf("unpublish col: %v", err)
	}
	if _, err := svc.GetSession(ctx, f.bob, bobSess.ID); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("expected ErrSessionNotFound after deck unpublish, got %v", err)
	}
	if _, err := svc.UpdateSessionSettings(ctx, f.bob, bobSess.ID, UpdateSettingsInput{Modality: &mod}); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("expected ErrSessionNotFound on PATCH after unpublish, got %v", err)
	}
	if _, err := svc.AbandonSession(ctx, f.bob, bobSess.ID); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("expected ErrSessionNotFound on abandon after unpublish, got %v", err)
	}
	if _, err := svc.RecordCardResult(ctx, f.bob, bobSess.ID, bobSess.CurrentCard.ID, RecordResultInput{Outcome: OutcomeCorrect}); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("expected ErrSessionNotFound on result after unpublish, got %v", err)
	}

	// Empty deck (0 entries) returns study.session.empty_cards with totalEntries=0.
	_ = f.seedRootCollection(t, f.alice, "col_emptydeck01", "Empty", "private", "en", []string{"en"})
	_, err = svc.CreateSession(ctx, f.alice, CreateSessionInput{
		SourceKind: SourceCollection,
		Collection: &CollectionSourceRequest{CollectionID: "col_emptydeck01"},
	})
	var emptyValErr *ValidationError
	if !errors.As(err, &emptyValErr) || len(emptyValErr.Issues) != 1 || emptyValErr.Issues[0].Code != "study.session.empty_cards" || emptyValErr.Issues[0].Params["totalEntries"] != 0 {
		t.Fatalf("expected empty_cards totalEntries=0, got %v", err)
	}

	// selected_only overlay with 0 meanings skips kanji cleanly.
	selCol := f.seedRootCollection(t, f.alice, "col_selonly0001", "Selected Only", "private", "en", []string{"en"})
	f.addItem(t, selCol, k1, 0, f.alice, "", "")
	if err := f.database.WriteQueries().UpsertCollectionItemOverlayTranslation(ctx, sqlcgen.UpsertCollectionItemOverlayTranslationParams{
		CollectionID:         selCol,
		EntryID:              k1,
		Locale:               "en",
		MeaningSelectionMode: "selected_only",
	}); err != nil {
		t.Fatalf("UpsertCollectionItemOverlayTranslation: %v", err)
	}
	_, err = svc.CreateSession(ctx, f.alice, CreateSessionInput{
		SourceKind: SourceCollection,
		Collection: &CollectionSourceRequest{CollectionID: "col_selonly0001"},
		CardTypes:  []CardType{CardKanjiMeaning},
	})
	var selValErr *ValidationError
	if !errors.As(err, &selValErr) || len(selValErr.Issues) != 1 || selValErr.Issues[0].Code != "study.session.empty_cards" || selValErr.Issues[0].Params["skippedNoMatchingFacetEntries"] != 1 {
		t.Fatalf("expected empty_cards skippedNoMatchingFacetEntries=1, got %v", err)
	}

	// study.session.too_large via stub source returning MaxSessionCards + 1 cards.
	bigCards := make([]GeneratedCard, MaxSessionCards+1)
	for i := range bigCards {
		bigCards[i] = GeneratedCard{
			CardType:       CardKanjiMeaning,
			FacetKey:       "meaning",
			EntryID:        int64(i + 1),
			EntryPublicID:  "kan_big",
			EntryKind:      "kanji",
			PayloadVersion: PayloadVersionV1,
			Payload:        KanjiMeaningPayload{Character: "一"},
		}
	}
	bigSvc := NewService(f.database, nil, WithSourceRegistry(NewSourceRegistry(stubCardSource{cards: bigCards})))
	_, err = bigSvc.CreateSession(ctx, f.alice, CreateSessionInput{
		SourceKind: SourceCollection,
		Collection: &CollectionSourceRequest{CollectionID: "col_fire0000001"},
	})
	var bigValErr *ValidationError
	if !errors.As(err, &bigValErr) || len(bigValErr.Issues) != 1 || bigValErr.Issues[0].Code != "study.session.too_large" {
		t.Fatalf("expected study.session.too_large, got %v", err)
	}

	// Advance 25 hours -> exact 2 terminal sessions expired (completed + abandoned), 4 active remain.
	now = now.Add(25 * time.Hour)
	if _, err := svc.GetSession(ctx, f.alice, ids[5]); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("expected abandoned session expired inline after 25h, got %v", err)
	}
	pruned, err := svc.PruneExpired(ctx)
	if err != nil || pruned != 2 {
		t.Fatalf("PruneExpired = (%d, %v), want exactly 2 (completed + abandoned)", pruned, err)
	}

	// Advance past 7d idle -> remaining active sessions (4 alice + 1 bob) expire too.
	now = now.Add(ActiveIdleTTL)
	pruned, err = svc.PruneExpired(ctx)
	if err != nil || pruned != 5 {
		t.Fatalf("PruneExpired after 7d = (%d, %v), want 5", pruned, err)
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

func TestServiceHydratesLiveUserOverlaysAcrossCardTypes(t *testing.T) {
	t.Parallel()
	f := newStudyFixture(t)
	ctx := t.Context()

	k1 := f.seedKanji(t, seedKanjiSpec{
		pub:       "kan_hyd00000001",
		char:      "火",
		meaningEn: "fire",
		on:        "カ",
	})
	var v1 int64
	if err := f.database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		if _, err := q.UpsertKanjiTranslation(ctx, sqlcgen.UpsertKanjiTranslationParams{
			KanjiID:         k1,
			Locale:          "en",
			MeaningMnemonic: testDoc(t, "deck fire meaning mnemonic").MarshalCanonical(),
			ReadingMnemonic: testDoc(t, "deck fire reading mnemonic").MarshalCanonical(),
		}); err != nil {
			return err
		}
		entry, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{
			PublicID: "voc_hyd00000001",
			Kind:     "vocab",
		})
		if err != nil {
			return err
		}
		v1 = entry.ID
		if _, err := q.CreateVocab(ctx, sqlcgen.CreateVocabParams{
			ID:               v1,
			DisplayForm:      "火山",
			PrimaryReading:   "かざん",
			IsCommon:         1,
			UsuallyKana:      0,
			FrequencySortKey: 100,
		}); err != nil {
			return err
		}
		if _, err := q.InsertVocabForm(ctx, sqlcgen.InsertVocabFormParams{
			VocabID: v1, Form: "火山", IsPrimary: 1, IsCommon: 1, InfoTags: "[]", PriorityTags: "[]", SortOrder: 0,
		}); err != nil {
			return err
		}
		if _, err := q.InsertVocabReading(ctx, sqlcgen.InsertVocabReadingParams{
			VocabID: v1, Reading: "かざん", IsPrimary: 1, IsCommon: 1, InfoTags: "[]", PriorityTags: "[]", SortOrder: 0,
		}); err != nil {
			return err
		}
		sense, err := q.InsertVocabSense(ctx, sqlcgen.InsertVocabSenseParams{
			VocabID: v1, SortOrder: 0,
		})
		if err != nil {
			return err
		}
		if err := q.InsertVocabSenseGloss(ctx, sqlcgen.InsertVocabSenseGlossParams{
			SenseID: sense.ID, Locale: "en", Gloss: "volcano", GlossNorm: "volcano", SortOrder: 0,
		}); err != nil {
			return err
		}
		return q.UpsertVocabTranslation(ctx, sqlcgen.UpsertVocabTranslationParams{
			VocabID: v1, Locale: "en", MeaningMnemonic: testDoc(t, "deck volcano meaning mnemonic").MarshalCanonical(), ReadingMnemonic: testDoc(t, "deck volcano reading mnemonic").MarshalCanonical(),
		})
	}); err != nil {
		t.Fatalf("seed vocab: %v", err)
	}

	col := f.seedRootCollection(t, f.alice, "col_hyd00000001", "Volcanoes", "published", "en", []string{"en"})
	f.addItem(t, col, k1, 0, f.alice, "", "deck note stays intact")
	f.addItem(t, col, v1, 1, f.alice, "", "vocab deck note")

	// Seed bob's overlay on k1 to verify strict user_id isolation.
	if err := f.database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		if _, err := q.UpsertOwnOverlay(ctx, sqlcgen.UpsertOwnOverlayParams{
			UserID: f.bob.UserID.Int64(), EntryID: k1,
			MeaningMnemonic: testDoc(t, "bob secret meaning").MarshalCanonical(), ReadingMnemonic: testDoc(t, "bob secret reading").MarshalCanonical(),
			ReadingSelectionMode: "all_except_hidden", MeaningSelectionMode: "all_except_hidden",
			CreatedAt: 100, UpdatedAt: 100,
		}); err != nil {
			return err
		}
		return q.InsertOwnOverlaySynonym(ctx, sqlcgen.InsertOwnOverlaySynonymParams{
			UserID: f.bob.UserID.Int64(), EntryID: k1, Synonym: "BobFlame", SynonymNorm: "bobflame", SortOrder: 0, CreatedAt: 100,
		})
	}); err != nil {
		t.Fatalf("seed bob overlay: %v", err)
	}

	svc := NewService(f.database, nil, WithRand(rand.New(rand.NewPCG(7, 8))))
	detail, err := svc.CreateSession(ctx, f.alice, CreateSessionInput{
		SourceKind: SourceCollection,
		Collection: &CollectionSourceRequest{CollectionID: "col_hyd00000001"},
		Order:      OrderDeckInterleaved,
	})
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	allCards := append([]Card{*detail.CurrentCard}, detail.UpcomingCards...)
	if len(allCards) != 4 {
		t.Fatalf("expected all 4 cards in initial window, got %d", len(allCards))
	}
	for _, c := range allCards {
		switch p := c.Payload.(type) {
		case KanjiMeaningPayload:
			if p.UserSynonyms == nil || len(p.UserSynonyms) != 0 || p.UserMeaningMnemonic != nil {
				t.Fatalf("expected clean empty alice kanji_meaning overlay (non-nil slice), got %+v", p)
			}
		case KanjiReadingPayload:
			if p.UserReadingMnemonic != nil {
				t.Fatalf("expected empty alice kanji_reading mnemonic, got %q", docText(p.UserReadingMnemonic))
			}
		case VocabMeaningPayload:
			if p.UserSynonyms == nil || len(p.UserSynonyms) != 0 || p.UserMeaningMnemonic != nil {
				t.Fatalf("expected clean empty alice vocab_meaning overlay (non-nil slice), got %+v", p)
			}
		case VocabReadingPayload:
			if p.UserReadingMnemonic != nil {
				t.Fatalf("expected empty alice vocab_reading mnemonic, got %q", docText(p.UserReadingMnemonic))
			}
		}
	}

	// Alice updates personal overlays mid-session on both kanji and vocab.
	if err := f.database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		if _, err := q.UpsertOwnOverlay(ctx, sqlcgen.UpsertOwnOverlayParams{
			UserID: f.alice.UserID.Int64(), EntryID: k1,
			MeaningMnemonic: testDoc(t, "alice fire story").MarshalCanonical(), ReadingMnemonic: testDoc(t, "alice ka story").MarshalCanonical(),
			ReadingSelectionMode: "all_except_hidden", MeaningSelectionMode: "all_except_hidden",
			CreatedAt: 200, UpdatedAt: 200,
		}); err != nil {
			return err
		}
		if err := q.InsertOwnOverlaySynonym(ctx, sqlcgen.InsertOwnOverlaySynonymParams{
			UserID: f.alice.UserID.Int64(), EntryID: k1, Synonym: "Blaze", SynonymNorm: "blaze", SortOrder: 0, CreatedAt: 200,
		}); err != nil {
			return err
		}
		if _, err := q.UpsertOwnOverlay(ctx, sqlcgen.UpsertOwnOverlayParams{
			UserID: f.alice.UserID.Int64(), EntryID: v1,
			MeaningMnemonic: testDoc(t, "alice volcano story").MarshalCanonical(), ReadingMnemonic: testDoc(t, "alice kazan story").MarshalCanonical(),
			ReadingSelectionMode: "all_except_hidden", MeaningSelectionMode: "all_except_hidden",
			CreatedAt: 200, UpdatedAt: 200,
		}); err != nil {
			return err
		}
		return q.InsertOwnOverlaySynonym(ctx, sqlcgen.InsertOwnOverlaySynonymParams{
			UserID: f.alice.UserID.Int64(), EntryID: v1, Synonym: "Mount Fire", SynonymNorm: "mount fire", SortOrder: 0, CreatedAt: 200,
		})
	}); err != nil {
		t.Fatalf("seed alice overlays: %v", err)
	}

	reloaded, err := svc.GetSession(ctx, f.alice, detail.ID)
	if err != nil {
		t.Fatalf("GetSession: %v", err)
	}
	reloadedCards := append([]Card{*reloaded.CurrentCard}, reloaded.UpcomingCards...)
	var seenKM, seenKR, seenVM, seenVR bool
	for _, c := range reloadedCards {
		switch p := c.Payload.(type) {
		case KanjiMeaningPayload:
			seenKM = true
			if len(p.UserSynonyms) != 1 || p.UserSynonyms[0] != "Blaze" || docText(p.UserMeaningMnemonic) != "alice fire story" {
				t.Fatalf("unexpected kanji_meaning user overlay: %+v", p)
			}
			if docText(p.MeaningMnemonic) != "deck fire meaning mnemonic" || docText(p.DeckNote) != "deck note stays intact" {
				t.Fatalf("deck author fields mutated: %+v", p)
			}
		case KanjiReadingPayload:
			seenKR = true
			if docText(p.UserReadingMnemonic) != "alice ka story" || docText(p.ReadingMnemonic) != "deck fire reading mnemonic" {
				t.Fatalf("unexpected kanji_reading overlay: %+v", p)
			}
		case VocabMeaningPayload:
			seenVM = true
			if len(p.UserSynonyms) != 1 || p.UserSynonyms[0] != "Mount Fire" || docText(p.UserMeaningMnemonic) != "alice volcano story" {
				t.Fatalf("unexpected vocab_meaning user overlay: %+v", p)
			}
			if docText(p.MeaningMnemonic) != "deck volcano meaning mnemonic" || docText(p.DeckNote) != "vocab deck note" {
				t.Fatalf("deck vocab fields mutated: %+v", p)
			}
		case VocabReadingPayload:
			seenVR = true
			if docText(p.UserReadingMnemonic) != "alice kazan story" || docText(p.ReadingMnemonic) != "deck volcano reading mnemonic" {
				t.Fatalf("unexpected vocab_reading overlay: %+v", p)
			}
		}
	}
	if !seenKM || !seenKR || !seenVM || !seenVR {
		t.Fatalf("expected all 4 card types hydrated, got km=%v kr=%v vm=%v vr=%v", seenKM, seenKR, seenVM, seenVR)
	}

	// Verify persisted study_session_cards.payload_json never stores personal overlay fields.
	sessRow, err := f.database.ReadQueries().GetOwnStudySessionByPublicID(ctx, sqlcgen.GetOwnStudySessionByPublicIDParams{
		UserID:   f.alice.UserID.Int64(),
		PublicID: detail.ID,
	})
	if err != nil {
		t.Fatalf("get session row: %v", err)
	}
	cardRows, err := f.database.ReadQueries().ListOwnPendingStudySessionCardsWindow(ctx, sqlcgen.ListOwnPendingStudySessionCardsWindowParams{
		SessionID: sessRow.ID,
		UserID:    f.alice.UserID.Int64(),
		Limit:     10,
	})
	if err != nil {
		t.Fatalf("list pending card rows: %v", err)
	}
	for _, cr := range cardRows {
		for _, forbidden := range []string{"userSynonyms", "userMeaningMnemonic", "userReadingMnemonic", "Blaze", "alice fire story"} {
			if strings.Contains(cr.PayloadJson, forbidden) {
				t.Fatalf("persisted payload_json unexpectedly contains %q: %s", forbidden, cr.PayloadJson)
			}
		}
	}

	// Verify Alice's overlay never leaks to Bob when Bob studies the same public deck.
	bobDetail, err := svc.CreateSession(ctx, f.bob, CreateSessionInput{
		SourceKind: SourceCollection,
		Collection: &CollectionSourceRequest{CollectionID: "col_hyd00000001"},
		Order:      OrderDeckInterleaved,
	})
	if err != nil {
		t.Fatalf("bob CreateSession: %v", err)
	}
	bobReloaded, err := svc.GetSession(ctx, f.bob, bobDetail.ID)
	if err != nil {
		t.Fatalf("bob GetSession: %v", err)
	}
	for _, c := range append([]Card{*bobReloaded.CurrentCard}, bobReloaded.UpcomingCards...) {
		switch p := c.Payload.(type) {
		case KanjiMeaningPayload:
			if len(p.UserSynonyms) != 1 || p.UserSynonyms[0] != "BobFlame" || docText(p.UserMeaningMnemonic) != "bob secret meaning" {
				t.Fatalf("unexpected bob kanji_meaning overlay: %+v", p)
			}
		case KanjiReadingPayload:
			if docText(p.UserReadingMnemonic) != "bob secret reading" {
				t.Fatalf("unexpected bob kanji_reading overlay: %+v", p)
			}
		case VocabMeaningPayload:
			if len(p.UserSynonyms) != 0 || p.UserMeaningMnemonic != nil {
				t.Fatalf("alice vocab_meaning overlay leaked to bob: %+v", p)
			}
		case VocabReadingPayload:
			if p.UserReadingMnemonic != nil {
				t.Fatalf("alice vocab_reading overlay leaked to bob: %+v", p)
			}
		}
	}

	// Verify RecordCardResult also hydrates live overlays on the returned window.
	afterResult, err := svc.RecordCardResult(ctx, f.alice, detail.ID, reloaded.CurrentCard.ID, RecordResultInput{
		Outcome: OutcomeDontKnow,
	})
	if err != nil {
		t.Fatalf("RecordCardResult: %v", err)
	}
	if afterResult.CurrentCard != nil {
		switch p := afterResult.CurrentCard.Payload.(type) {
		case KanjiMeaningPayload:
			if len(p.UserSynonyms) != 1 || p.UserSynonyms[0] != "Blaze" || docText(p.UserMeaningMnemonic) != "alice fire story" {
				t.Fatalf("expected live hydration after RecordCardResult, got %+v", p)
			}
		case KanjiReadingPayload:
			if docText(p.UserReadingMnemonic) != "alice ka story" {
				t.Fatalf("expected live hydration after RecordCardResult, got %+v", p)
			}
		case VocabMeaningPayload:
			if len(p.UserSynonyms) != 1 || p.UserSynonyms[0] != "Mount Fire" || docText(p.UserMeaningMnemonic) != "alice volcano story" {
				t.Fatalf("expected live hydration after RecordCardResult, got %+v", p)
			}
		case VocabReadingPayload:
			if docText(p.UserReadingMnemonic) != "alice kazan story" {
				t.Fatalf("expected live hydration after RecordCardResult, got %+v", p)
			}
		}
	}

	// Deleting Alice's overlay row cleanly returns [] / "" on reload.
	if err := f.database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		if _, err := q.DeleteOwnOverlay(ctx, sqlcgen.DeleteOwnOverlayParams{UserID: f.alice.UserID.Int64(), EntryID: k1}); err != nil {
			return err
		}
		_, err := q.DeleteOwnOverlay(ctx, sqlcgen.DeleteOwnOverlayParams{UserID: f.alice.UserID.Int64(), EntryID: v1})
		return err
	}); err != nil {
		t.Fatalf("delete alice overlays: %v", err)
	}
	cleared, err := svc.GetSession(ctx, f.alice, detail.ID)
	if err != nil {
		t.Fatalf("GetSession after delete: %v", err)
	}
	for _, c := range append([]Card{*cleared.CurrentCard}, cleared.UpcomingCards...) {
		switch p := c.Payload.(type) {
		case KanjiMeaningPayload:
			if p.UserSynonyms == nil || len(p.UserSynonyms) != 0 || p.UserMeaningMnemonic != nil {
				t.Fatalf("expected cleared kanji_meaning overlay, got %+v", p)
			}
		case KanjiReadingPayload:
			if p.UserReadingMnemonic != nil {
				t.Fatalf("expected cleared kanji_reading overlay, got %q", docText(p.UserReadingMnemonic))
			}
		case VocabMeaningPayload:
			if p.UserSynonyms == nil || len(p.UserSynonyms) != 0 || p.UserMeaningMnemonic != nil {
				t.Fatalf("expected cleared vocab_meaning overlay, got %+v", p)
			}
		case VocabReadingPayload:
			if p.UserReadingMnemonic != nil {
				t.Fatalf("expected cleared vocab_reading overlay, got %q", docText(p.UserReadingMnemonic))
			}
		}
	}
}
