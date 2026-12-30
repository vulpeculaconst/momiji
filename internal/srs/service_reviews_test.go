package srs

import (
	"database/sql"
	"errors"
	"math"
	"testing"
	"time"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/internal/fsrs"
	"github.com/vulpeculaconst/momiji/internal/studycard"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

func (f *srsFixture) seedDueSRSCard(
	t *testing.T,
	user authz.Principal,
	entryID int64,
	cardType studycard.CardType,
	facetKey string,
	fsrsState fsrs.State,
	stability, difficulty float64,
	reps, lapses, step int64,
	dueAt, lastReviewAt, graduatedAt time.Time,
	buriedUntil *time.Time,
	originColID *int64,
	originLocale string,
) string {
	t.Helper()
	ctx := t.Context()
	pub, err := publicid.New()
	if err != nil {
		t.Fatalf("publicid.New: %v", err)
	}
	var origin sql.NullInt64
	if originColID != nil {
		origin = sql.NullInt64{Int64: *originColID, Valid: true}
	}
	if originLocale == "" {
		originLocale = "en"
	}
	if _, err := f.database.WriteQueries().UpsertOwnSRSCardOnGraduation(ctx, sqlcgen.UpsertOwnSRSCardOnGraduationParams{
		PublicID:           pub,
		UserID:             user.UserID.Int64(),
		EntryID:            entryID,
		CardType:           string(cardType),
		FacetKey:           facetKey,
		FsrsState:          string(fsrsState),
		Stability:          stability,
		Difficulty:         difficulty,
		ElapsedDays:        0,
		ScheduledDays:      1.0,
		Reps:               reps,
		Lapses:             lapses,
		Step:               step,
		DueAt:              sql.NullInt64{Int64: dueAt.UTC().Unix(), Valid: true},
		LastReviewAt:       sql.NullInt64{Int64: lastReviewAt.UTC().Unix(), Valid: true},
		GraduatedAt:        sql.NullInt64{Int64: graduatedAt.UTC().Unix(), Valid: true},
		OriginCollectionID: origin,
		OriginLocale:       originLocale,
		LearnedTargetsJson: `{"version":1}`,
		Now:                graduatedAt.UTC().Unix(),
	}); err != nil {
		t.Fatalf("UpsertOwnSRSCardOnGraduation: %v", err)
	}
	if buriedUntil != nil {
		card, err := f.database.WriteQueries().GetOwnSRSCardByEntryFacet(ctx, sqlcgen.GetOwnSRSCardByEntryFacetParams{
			UserID:   user.UserID.Int64(),
			EntryID:  entryID,
			FacetKey: facetKey,
		})
		if err != nil {
			t.Fatalf("GetOwnSRSCardByEntryFacet: %v", err)
		}
		if _, err := f.database.WriteQueries().UpdateOwnSRSCardStatus(ctx, sqlcgen.UpdateOwnSRSCardStatusParams{
			Status:      string(CardActive),
			BuriedUntil: sql.NullInt64{Int64: buriedUntil.UTC().Unix(), Valid: true},
			UpdatedAt:   graduatedAt.UTC().Unix(),
			ID:          card.ID,
			UserID:      user.UserID.Int64(),
		}); err != nil {
			t.Fatalf("UpdateOwnSRSCardStatus(bury): %v", err)
		}
	}
	return pub
}

func (f *srsFixture) seedUnlearnedCard(
	t *testing.T,
	user authz.Principal,
	entryID int64,
	cardType studycard.CardType,
	facetKey string,
	status CardStatus,
) string {
	t.Helper()
	ctx := t.Context()
	pub, err := publicid.New()
	if err != nil {
		t.Fatalf("publicid.New: %v", err)
	}
	if _, err := f.database.WriteQueries().UpsertOwnSRSCardOnTriage(ctx, sqlcgen.UpsertOwnSRSCardOnTriageParams{
		PublicID:     pub,
		UserID:       user.UserID.Int64(),
		EntryID:      entryID,
		CardType:     string(cardType),
		FacetKey:     facetKey,
		Status:       string(status),
		OriginLocale: "en",
		Now:          time.Now().UTC().Unix(),
	}); err != nil {
		t.Fatalf("UpsertOwnSRSCardOnTriage: %v", err)
	}
	return pub
}

func (f *srsFixture) mustGetCard(
	t *testing.T,
	user authz.Principal,
	entryID int64,
	facetKey string,
) sqlcgen.GetOwnSRSCardByEntryFacetRow {
	t.Helper()
	card, err := f.database.ReadQueries().GetOwnSRSCardByEntryFacet(t.Context(), sqlcgen.GetOwnSRSCardByEntryFacetParams{
		UserID:   user.UserID.Int64(),
		EntryID:  entryID,
		FacetKey: facetKey,
	})
	if err != nil {
		t.Fatalf("GetOwnSRSCardByEntryFacet(%d, %s): %v", entryID, facetKey, err)
	}
	return card
}

func TestReviewQueueFilteringOrderingAndSeparation(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := newSRSFixture(t)
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	svc := NewService(f.database, nil, WithClock(func() time.Time { return now }))

	k1 := f.seedKanji(t, seedKanjiSpec{
		pub:       "kan_rev_one0001",
		char:      "山",
		meaningEn: "mountain",
		on:        "サン",
		kun:       "やま",
		strokes:   []string{"M10,10 L10,90"},
	})
	k2 := f.seedKanji(t, seedKanjiSpec{
		pub:       "kan_rev_two0002",
		char:      "川",
		meaningEn: "river",
		on:        "セン",
	})
	k3 := f.seedKanji(t, seedKanjiSpec{
		pub:       "kan_rev_three03",
		char:      "火",
		meaningEn: "fire",
		on:        "カ",
	})

	gradAt := now.Add(-48 * time.Hour)
	// Due review cards: 2 siblings on k1 (both overdue earliest), 1 on k2.
	cK1Meaning := f.seedDueSRSCard(t, f.alice, k1, studycard.CardKanjiMeaning, "meaning", fsrs.StateReview, 3.0, 5.0, 2, 0, 0, now.Add(-5*time.Hour), gradAt, gradAt, nil, nil, "en")
	cK1On := f.seedDueSRSCard(t, f.alice, k1, studycard.CardKanjiReading, "reading:on", fsrs.StateReview, 3.0, 5.0, 2, 0, 0, now.Add(-4*time.Hour), gradAt, gradAt, nil, nil, "en")
	cK2Meaning := f.seedDueSRSCard(t, f.alice, k2, studycard.CardKanjiMeaning, "meaning", fsrs.StateReview, 3.0, 5.0, 2, 0, 0, now.Add(-2*time.Hour), gradAt, gradAt, nil, nil, "en")
	// Intraday learning & relearning due later than overdue review -> MUST sort first!
	cK2OnLearn := f.seedDueSRSCard(t, f.alice, k2, studycard.CardKanjiReading, "reading:on", fsrs.StateLearning, 2.0, 5.0, 1, 0, 0, now.Add(-30*time.Minute), now.Add(-45*time.Minute), gradAt, nil, nil, "en")
	cK3OnRelearn := f.seedDueSRSCard(t, f.alice, k3, studycard.CardKanjiReading, "reading:on", fsrs.StateRelearning, 1.5, 6.0, 3, 1, 0, now.Add(-10*time.Minute), now.Add(-25*time.Minute), gradAt, nil, nil, "en")

	// Excluded cards:
	// - unlearned (triage)
	f.seedUnlearnedCard(t, f.alice, k3, studycard.CardKanjiMeaning, "meaning", CardActive)
	// - known (graduated then marked known)
	cKnown := f.seedDueSRSCard(t, f.alice, k1, studycard.CardKanjiReading, "reading:kun", fsrs.StateReview, 4.0, 4.0, 3, 0, 0, now.Add(-1*time.Hour), gradAt, gradAt, nil, nil, "en")
	if _, err := svc.UpdateCard(ctx, f.alice, cKnown, UpdateCardInput{Action: CardActionMarkKnown}); err != nil {
		t.Fatalf("mark_known: %v", err)
	}
	// - suspended
	cSusp := f.seedDueSRSCard(t, f.alice, k1, studycard.CardKanjiWriting, "writing", fsrs.StateReview, 4.0, 4.0, 3, 0, 0, now.Add(-1*time.Hour), gradAt, gradAt, nil, nil, "en")
	if _, err := svc.UpdateCard(ctx, f.alice, cSusp, UpdateCardInput{Action: CardActionSuspend}); err != nil {
		t.Fatalf("suspend: %v", err)
	}
	// - buried (due now, buried_until in future)
	buriedUntil := now.Add(6 * time.Hour)
	f.seedDueSRSCard(t, f.alice, k3, studycard.CardKanjiMeaning, "meaning", fsrs.StateReview, 3.0, 5.0, 2, 0, 0, now.Add(-1*time.Hour), gradAt, gradAt, &buriedUntil, nil, "en")
	// - future due
	futureDue := now.Add(3 * time.Hour)
	f.seedDueSRSCard(t, f.alice, k3, studycard.CardKanjiWriting, "writing", fsrs.StateReview, 5.0, 4.0, 2, 0, 0, futureDue, gradAt, gradAt, nil, nil, "en")

	// Also verify bob sees an empty queue (tenant isolation).
	bobQueue, err := svc.GetReviewQueue(ctx, f.bob, GetReviewQueueInput{})
	if err != nil {
		t.Fatalf("bob GetReviewQueue: %v", err)
	}
	if bobQueue.Total != 0 || bobQueue.BuriedCount != 0 || bobQueue.NextDueAt != nil || len(bobQueue.Items) != 0 {
		t.Fatalf("expected empty queue for bob, got %+v", bobQueue)
	}

	qRes, err := svc.GetReviewQueue(ctx, f.alice, GetReviewQueueInput{})
	if err != nil {
		t.Fatalf("GetReviewQueue: %v", err)
	}
	if qRes.Total != 5 {
		t.Fatalf("expected Total=5, got %d", qRes.Total)
	}
	if qRes.BuriedCount != 1 {
		t.Fatalf("expected BuriedCount=1, got %d", qRes.BuriedCount)
	}
	if qRes.NextDueAt == nil || !qRes.NextDueAt.Equal(futureDue) {
		t.Fatalf("expected NextDueAt=%v, got %v", futureDue, qRes.NextDueAt)
	}
	if len(qRes.Items) != 5 {
		t.Fatalf("expected 5 items, got %d", len(qRes.Items))
	}

	// First two items must be the intraday learning/relearning cards.
	if qRes.Items[0].CardID != cK2OnLearn || qRes.Items[1].CardID != cK3OnRelearn {
		t.Fatalf("expected intraday learning/relearning first, got %s, %s", qRes.Items[0].CardID, qRes.Items[1].CardID)
	}
	// Siblings must never appear back-to-back across the whole queue!
	for i := 1; i < len(qRes.Items); i++ {
		if qRes.Items[i].EntryID == qRes.Items[i-1].EntryID {
			t.Fatalf("adjacent sibling cards at %d and %d for entry %s", i-1, i, qRes.Items[i].EntryID)
		}
	}
	// Verify all expected review cards are present and separated (cK1Meaning, cK2Meaning, cK1On).
	if qRes.Items[2].CardID != cK1Meaning || qRes.Items[3].CardID != cK2Meaning || qRes.Items[4].CardID != cK1On {
		t.Fatalf("expected separated review order [%s, %s, %s], got [%s, %s, %s]",
			cK1Meaning, cK2Meaning, cK1On,
			qRes.Items[2].CardID, qRes.Items[3].CardID, qRes.Items[4].CardID)
	}

	// Verify 4-rating IntervalPreviews are populated on every item.
	for _, item := range qRes.Items {
		previews := item.IntervalPreviews.Slice()
		if len(previews) != 4 {
			t.Fatalf("expected 4 previews, got %d", len(previews))
		}
		for _, p := range previews {
			if !p.Rating.Valid() || !p.NextState.Valid() || p.DueAt.IsZero() {
				t.Fatalf("invalid interval preview %+v on card %s", p, item.CardID)
			}
		}
		if item.IntervalPreviews.Easy.IntervalSeconds <= item.IntervalPreviews.Again.IntervalSeconds {
			t.Fatalf("expected Easy interval > Again interval on card %s, got easy=%d again=%d",
				item.CardID, item.IntervalPreviews.Easy.IntervalSeconds, item.IntervalPreviews.Again.IntervalSeconds)
		}
	}

	// Deck filter: private deck concealment for bob, empty deck returns empty queue, child subcollection filters cleanly.
	privPub := "col_rev_priv001"
	privID := f.seedRootCollection(t, f.alice, privPub, "Private Deck", "private", "en", []string{"en"})
	if _, err := svc.GetReviewQueue(ctx, f.bob, GetReviewQueueInput{CollectionID: privPub}); !errors.Is(err, authz.ErrNotFound) {
		t.Fatalf("expected authz.ErrNotFound for bob on private deck, got %v", err)
	}
	emptyRes, err := svc.GetReviewQueue(ctx, f.alice, GetReviewQueueInput{CollectionID: privPub})
	if err != nil {
		t.Fatalf("empty deck GetReviewQueue: %v", err)
	}
	if emptyRes.Total != 0 || emptyRes.BuriedCount != 0 || emptyRes.NextDueAt != nil || len(emptyRes.Items) != 0 {
		t.Fatalf("expected empty result for empty deck, got %+v", emptyRes)
	}

	childPub := "col_rev_chld001"
	childID := f.seedChildCollection(t, f.alice, privID, 0, childPub, "Child")
	f.addItem(t, childID, k3, 0, f.alice)
	childRes, err := svc.GetReviewQueue(ctx, f.alice, GetReviewQueueInput{CollectionID: childPub})
	if err != nil {
		t.Fatalf("child deck GetReviewQueue: %v", err)
	}
	if childRes.Total != 1 || childRes.BuriedCount != 1 || childRes.NextDueAt == nil || !childRes.NextDueAt.Equal(futureDue) {
		t.Fatalf("unexpected child deck counts: total=%d buried=%d next=%v", childRes.Total, childRes.BuriedCount, childRes.NextDueAt)
	}
	if len(childRes.Items) != 1 || childRes.Items[0].CardID != cK3OnRelearn {
		t.Fatalf("unexpected child deck items: %+v", childRes.Items)
	}
}

func TestReviewQueueThreeTierOverlayFallbackAndUserOverlays(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := newSRSFixture(t)
	wq := f.database.WriteQueries()
	now := time.Date(2026, 6, 2, 10, 0, 0, 0, time.UTC)
	svc := NewService(f.database, nil, WithClock(func() time.Time { return now }))

	k := f.seedKanji(t, seedKanjiSpec{
		pub:       "kan_tier_one001",
		char:      "日",
		meaningEn: "sun",
		on:        "ニチ",
		kun:       "ひ",
	})

	deckAPub := "col_tier_deck_a"
	deckAID := f.seedRootCollection(t, f.bob, deckAPub, "Deck A (Shared)", "private", "en", []string{"en"})
	f.addMember(t, deckAID, f.alice, "viewer")
	f.addItem(t, deckAID, k, 0, f.bob)

	deckBPub := "col_tier_deck_b"
	deckBID := f.seedRootCollection(t, f.alice, deckBPub, "Deck B (Enrolled High)", "private", "en", []string{"en"})
	f.addItem(t, deckBID, k, 0, f.alice)

	deckCPub := "col_tier_deck_c"
	deckCID := f.seedRootCollection(t, f.alice, deckCPub, "Deck C (Enrolled Low)", "private", "en", []string{"en"})
	f.addItem(t, deckCID, k, 0, f.alice)

	docA, _ := richtext.FromPlainText("Deck A mnemonic", richtext.LimitsNote)
	docB, _ := richtext.FromPlainText("Deck B mnemonic", richtext.LimitsNote)
	docC, _ := richtext.FromPlainText("Deck C mnemonic", richtext.LimitsNote)
	for _, spec := range []struct {
		colID int64
		doc   *richtext.Document
	}{
		{deckAID, docA},
		{deckBID, docB},
		{deckCID, docC},
	} {
		if err := wq.UpsertCollectionItemOverlayTranslation(ctx, sqlcgen.UpsertCollectionItemOverlayTranslationParams{
			CollectionID:         spec.colID,
			EntryID:              k,
			Locale:               "en",
			MeaningSelectionMode: "all_except_hidden",
			MeaningMnemonic:      spec.doc.MarshalCanonical(),
			ReadingMnemonic:      "",
			CreatedAt:            now.Unix(),
			UpdatedAt:            now.Unix(),
		}); err != nil {
			t.Fatalf("UpsertCollectionItemOverlayTranslation(%d): %v", spec.colID, err)
		}
	}

	// Enroll Deck B at priority 1 and Deck C at priority 5.
	pB, pC := 1, 5
	if _, err := svc.UpsertEnrollment(ctx, f.alice, deckBPub, UpsertEnrollmentInput{
		Status:   EnrollmentActive,
		Priority: &pB,
	}); err != nil {
		t.Fatalf("UpsertEnrollment(B): %v", err)
	}
	if _, err := svc.UpsertEnrollment(ctx, f.alice, deckCPub, UpsertEnrollmentInput{
		Status:   EnrollmentActive,
		Priority: &pC,
	}); err != nil {
		t.Fatalf("UpsertEnrollment(C): %v", err)
	}

	// Attach live personal user_overlays.
	userMM, _ := richtext.FromPlainText("Personal sun mnemonic", richtext.LimitsNote)
	if _, err := wq.UpsertOwnOverlay(ctx, sqlcgen.UpsertOwnOverlayParams{
		UserID:               f.alice.UserID.Int64(),
		EntryID:              k,
		MeaningMnemonic:      userMM.MarshalCanonical(),
		ReadingMnemonic:      "",
		PersonalNote:         "",
		ReadingSelectionMode: "all_except_hidden",
		MeaningSelectionMode: "all_except_hidden",
		CreatedAt:            now.Unix(),
		UpdatedAt:            now.Unix(),
	}); err != nil {
		t.Fatalf("UpsertOwnOverlay: %v", err)
	}
	if err := wq.InsertOwnOverlaySynonym(ctx, sqlcgen.InsertOwnOverlaySynonymParams{
		UserID:      f.alice.UserID.Int64(),
		EntryID:     k,
		Synonym:     "day",
		SynonymNorm: entryoverlay.NormalizeKey("day"),
		SortOrder:   0,
		CreatedAt:   now.Unix(),
	}); err != nil {
		t.Fatalf("InsertOwnOverlaySynonym: %v", err)
	}

	gradAt := now.Add(-48 * time.Hour)
	f.seedDueSRSCard(t, f.alice, k, studycard.CardKanjiMeaning, "meaning", fsrs.StateReview, 3.0, 5.0, 2, 0, 0, now.Add(-1*time.Hour), gradAt, gradAt, nil, &deckAID, "en")
	// Also seed a kun reading card so we can verify hidden-facet fallback to canonical!
	f.seedDueSRSCard(t, f.alice, k, studycard.CardKanjiReading, "reading:kun", fsrs.StateReview, 3.0, 5.0, 2, 0, 0, now.Add(-30*time.Minute), gradAt, gradAt, nil, &deckAID, "en")

	// Hide kun reading on Deck A so the reading:kun card MUST fall back to canonical without dropping.
	if _, err := wq.UpdateCollectionItemOverlay(ctx, sqlcgen.UpdateCollectionItemOverlayParams{
		Note:                 "",
		ReadingSelectionMode: "selected_only",
		UpdatedAt:            now.Unix(),
		CollectionID:         deckAID,
		EntryID:              k,
	}); err != nil {
		t.Fatalf("UpdateCollectionItemOverlay: %v", err)
	}
	if err := wq.InsertCollectionItemOverlayReadingRule(ctx, sqlcgen.InsertCollectionItemOverlayReadingRuleParams{
		CollectionID: deckAID,
		EntryID:      k,
		ReadingType:  "on",
		Reading:      "ニチ",
		Okurigana:    "",
		CreatedAt:    now.Unix(),
	}); err != nil {
		t.Fatalf("InsertCollectionItemOverlayReadingRule: %v", err)
	}

	assertCard := func(res ReviewQueueResult, facet string, wantFrom *string, wantDeckDoc *richtext.Document) {
		t.Helper()
		for _, item := range res.Items {
			if item.FacetKey != facet {
				continue
			}
			switch {
			case wantFrom == nil && item.ResolvedFromCollectionID != nil:
				t.Fatalf("facet %s: expected nil ResolvedFromCollectionID, got %s", facet, *item.ResolvedFromCollectionID)
			case wantFrom != nil && (item.ResolvedFromCollectionID == nil || *item.ResolvedFromCollectionID != *wantFrom):
				t.Fatalf("facet %s: expected ResolvedFromCollectionID=%s, got %v", facet, *wantFrom, item.ResolvedFromCollectionID)
			}
			switch facet {
			case "meaning":
				p := item.Payload.(studycard.KanjiMeaningPayload)
				if wantDeckDoc == nil {
					if p.MeaningMnemonic != nil {
						t.Fatalf("facet %s: expected nil deck mnemonic on canonical fallback, got %+v", facet, p.MeaningMnemonic)
					}
				} else if p.MeaningMnemonic == nil || p.MeaningMnemonic.MarshalCanonical() != wantDeckDoc.MarshalCanonical() {
					t.Fatalf("facet %s: expected deck mnemonic %s, got %+v", facet, wantDeckDoc.MarshalCanonical(), p.MeaningMnemonic)
				}
				if len(p.UserSynonyms) != 1 || p.UserSynonyms[0] != "day" {
					t.Fatalf("facet %s: expected live user synonym 'day', got %+v", facet, p.UserSynonyms)
				}
				if p.UserMeaningMnemonic == nil || p.UserMeaningMnemonic.MarshalCanonical() != userMM.MarshalCanonical() {
					t.Fatalf("facet %s: expected live user mnemonic, got %+v", facet, p.UserMeaningMnemonic)
				}
			case "reading:kun":
				p := item.Payload.(studycard.KanjiReadingPayload)
				if len(p.Readings) != 1 || p.Readings[0].Reading != "ひ" {
					t.Fatalf("facet %s: expected canonical kun reading 'ひ', got %+v", facet, p.Readings)
				}
			}
			return
		}
		t.Fatalf("facet %s not found in review queue (%d items)", facet, len(res.Items))
	}

	// Tier 1: Deck A is accessible and contains k -> meaning uses Deck A; reading:kun hidden -> falls back to canonical!
	res1, err := svc.GetReviewQueue(ctx, f.alice, GetReviewQueueInput{})
	if err != nil {
		t.Fatalf("GetReviewQueue(tier1): %v", err)
	}
	assertCard(res1, "meaning", &deckAPub, docA)
	assertCard(res1, "reading:kun", nil, nil)

	// Revoke Alice's membership on Deck A -> Tier 2 falls back to higher-priority active enrolled Deck B!
	f.removeMember(t, deckAID, f.alice)
	res2, err := svc.GetReviewQueue(ctx, f.alice, GetReviewQueueInput{})
	if err != nil {
		t.Fatalf("GetReviewQueue(tier2): %v", err)
	}
	assertCard(res2, "meaning", &deckBPub, docB)
	assertCard(res2, "reading:kun", &deckBPub, nil)

	// Pause Deck B -> Tier 2 falls back to Deck C!
	if _, err := svc.UpsertEnrollment(ctx, f.alice, deckBPub, UpsertEnrollmentInput{
		Status:   EnrollmentPaused,
		Priority: &pB,
	}); err != nil {
		t.Fatalf("pause Deck B: %v", err)
	}
	res2c, err := svc.GetReviewQueue(ctx, f.alice, GetReviewQueueInput{})
	if err != nil {
		t.Fatalf("GetReviewQueue(tier2c): %v", err)
	}
	assertCard(res2c, "meaning", &deckCPub, docC)

	// Remove k from Deck C -> Tier 3 canonical fallback with live user_overlays preserved!
	if _, err := wq.DeleteCollectionItem(ctx, sqlcgen.DeleteCollectionItemParams{
		CollectionID: deckCID,
		EntryID:      k,
	}); err != nil {
		t.Fatalf("DeleteCollectionItem(C): %v", err)
	}
	res3, err := svc.GetReviewQueue(ctx, f.alice, GetReviewQueueInput{})
	if err != nil {
		t.Fatalf("GetReviewQueue(tier3): %v", err)
	}
	assertCard(res3, "meaning", nil, nil)
}

func TestGradeReviewCardProgressionIdempotencyAndConcurrency(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := newSRSFixture(t)
	wq := f.database.WriteQueries()
	now := time.Date(2026, 6, 3, 10, 0, 0, 0, time.UTC)
	svc := NewService(f.database, nil, WithClock(func() time.Time { return now }))

	// Disable fuzz so intervals and assertions are deterministic.
	noFuzz := false
	stepMin := 15
	if _, err := svc.UpdateSettings(ctx, f.alice, UpdateSettingsInput{
		EnableFuzz:          &noFuzz,
		LearningStepMinutes: &stepMin,
	}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}

	k := f.seedKanji(t, seedKanjiSpec{
		pub:       "kan_grd_one0001",
		char:      "水",
		meaningEn: "water",
		on:        "スイ",
	})
	gradAt := now.Add(-15 * time.Minute)
	sched, err := fsrs.New(fsrs.Config{
		Weights:             fsrs.DefaultWeights(),
		DesiredRetention:    fsrs.DefaultDesiredRetention,
		MaxIntervalDays:     fsrs.DefaultMaxIntervalDays,
		EnableFuzz:          false,
		LearningStepMinutes: 15,
	})
	if err != nil {
		t.Fatalf("fsrs.New: %v", err)
	}
	initState, err := sched.GraduateNew(gradAt)
	if err != nil {
		t.Fatalf("GraduateNew: %v", err)
	}

	cardPub := f.seedDueSRSCard(
		t, f.alice, k, studycard.CardKanjiMeaning, "meaning",
		initState.State, initState.Stability, initState.Difficulty,
		int64(initState.Reps), int64(initState.Lapses), int64(initState.Step),
		initState.DueAt, *initState.LastReviewAt, gradAt, nil, nil, "en",
	)

	// Bob cannot grade Alice's card.
	if _, err := svc.GradeReviewCard(ctx, f.bob, cardPub, GradeReviewInput{
		Rating:   fsrs.RatingGood,
		Modality: ModalityTyped,
	}); !errors.Is(err, ErrCardNotFound) {
		t.Fatalf("expected ErrCardNotFound for bob, got %v", err)
	}

	// Private sourceCollectionId concealment.
	bobPrivPub := "col_grd_bobpriv"
	f.seedRootCollection(t, f.bob, bobPrivPub, "Bob Private", "private", "en", []string{"en"})
	if _, err := svc.GradeReviewCard(ctx, f.alice, cardPub, GradeReviewInput{
		Rating:             fsrs.RatingGood,
		Modality:           ModalityTyped,
		SourceCollectionID: bobPrivPub,
	}); !errors.Is(err, authz.ErrNotFound) {
		t.Fatalf("expected authz.ErrNotFound for private sourceCollectionId, got %v", err)
	}

	// Validation errors.
	badDur := -5
	badVer := 0
	_, err = svc.GradeReviewCard(ctx, f.alice, cardPub, GradeReviewInput{
		Rating:          fsrs.Rating("great"),
		Modality:        ReviewModality("voice"),
		DurationMs:      &badDur,
		AttemptKey:      "   ",
		ExpectedVersion: &badVer,
	})
	var vErr *ValidationError
	if !errors.As(err, &vErr) {
		t.Fatalf("expected *ValidationError, got %v", err)
	}
	gotFields := make(map[string]bool, len(vErr.Issues))
	for _, issue := range vErr.Issues {
		gotFields[issue.Field] = true
	}
	for _, wantField := range []string{"rating", "modality", "durationMs", "attemptKey", "expectedVersion"} {
		if !gotFields[wantField] {
			t.Fatalf("missing validation issue for field %q in %+v", wantField, vErr.Issues)
		}
	}

	// Stale expectedVersion mismatch returns ErrCardStale.
	wrongVer := 99
	if _, err := svc.GradeReviewCard(ctx, f.alice, cardPub, GradeReviewInput{
		Rating:          fsrs.RatingGood,
		Modality:        ModalityTyped,
		ExpectedVersion: &wrongVer,
	}); !errors.Is(err, ErrCardStale) {
		t.Fatalf("expected ErrCardStale, got %v", err)
	}

	// Grade 1: Good on 15m intraday learning step -> advances to review with fractional elapsed_days (~15/1440)!
	durMs := 3200
	v1 := 1
	res1, err := svc.GradeReviewCard(ctx, f.alice, cardPub, GradeReviewInput{
		Rating:          fsrs.RatingGood,
		Modality:        ModalityTyped,
		Overridden:      false,
		DurationMs:      &durMs,
		AttemptKey:      "attempt-good-1",
		ExpectedVersion: &v1,
	})
	if err != nil {
		t.Fatalf("GradeReviewCard(Good): %v", err)
	}
	if res1.Replayed || res1.FSRSState != fsrs.StateReview || res1.Version != 2 {
		t.Fatalf("unexpected res1: %+v", res1)
	}
	wantElapsed := 15.0 / 1440.0
	if math.Abs(res1.ElapsedDays-wantElapsed) > 1e-6 {
		t.Fatalf("expected fractional elapsed_days=%g, got %g", wantElapsed, res1.ElapsedDays)
	}

	// Idempotent replay with same attemptKey and stale expectedVersion=1 -> Replayed=true, no duplicate row!
	replay1, err := svc.GradeReviewCard(ctx, f.alice, cardPub, GradeReviewInput{
		Rating:          fsrs.RatingAgain, // different rating ignored on replay
		Modality:        ModalityFlip,
		AttemptKey:      "  attempt-good-1  ",
		ExpectedVersion: &v1,
	})
	if err != nil {
		t.Fatalf("GradeReviewCard(replay): %v", err)
	}
	if !replay1.Replayed || replay1.ReviewLogID != res1.ReviewLogID || replay1.FSRSState != fsrs.StateReview {
		t.Fatalf("unexpected replay1: %+v (want log=%s)", replay1, res1.ReviewLogID)
	}

	// Advance clock to next due time and grade Again -> enters relearning, then Easy -> review, then Hard -> review.
	now = res1.DueAt
	resAgain, err := svc.GradeReviewCard(ctx, f.alice, cardPub, GradeReviewInput{
		Rating:     fsrs.RatingAgain,
		Modality:   ModalityFlip,
		Overridden: true,
		AttemptKey: "attempt-again-2",
	})
	if err != nil {
		t.Fatalf("GradeReviewCard(Again): %v", err)
	}
	if resAgain.FSRSState != fsrs.StateRelearning || resAgain.Lapses != 1 || resAgain.Version != 3 {
		t.Fatalf("unexpected resAgain: %+v", resAgain)
	}
	wantScheduledRelearn := 15.0 / 1440.0
	if math.Abs(resAgain.ScheduledDays-wantScheduledRelearn) > 1e-6 {
		t.Fatalf("expected fractional scheduled_days=%g on relearning step, got %g", wantScheduledRelearn, resAgain.ScheduledDays)
	}

	// Replay attempt-good-1 STILL succeeds after subsequent grades incremented version,
	// returning the strictly historical logged receipt DueAt (never leaking resAgain.DueAt).
	replayOld, err := svc.GradeReviewCard(ctx, f.alice, cardPub, GradeReviewInput{
		Rating:     fsrs.RatingGood,
		Modality:   ModalityTyped,
		AttemptKey: "attempt-good-1",
	})
	if err != nil || !replayOld.Replayed || replayOld.ReviewLogID != res1.ReviewLogID {
		t.Fatalf("expected old attemptKey replay to succeed, got res=%+v err=%v", replayOld, err)
	}
	wantReplayDue := replayOld.LastReviewAt.Add(time.Duration(math.Round(replayOld.ScheduledDays*86400)) * time.Second)
	if !replayOld.DueAt.Equal(wantReplayDue) {
		t.Fatalf("replayOld.DueAt = %v, want historical %v (lastReviewAt=%v scheduledDays=%g)",
			replayOld.DueAt, wantReplayDue, replayOld.LastReviewAt, replayOld.ScheduledDays)
	}
	if replayOld.DueAt.Equal(resAgain.DueAt) {
		t.Fatalf("replayOld.DueAt leaked later grade DueAt %v", resAgain.DueAt)
	}

	// Grade Easy from relearning -> jumps straight back to review.
	now = resAgain.DueAt
	resEasy, err := svc.GradeReviewCard(ctx, f.alice, cardPub, GradeReviewInput{
		Rating:   fsrs.RatingEasy,
		Modality: ModalityFlip,
	})
	if err != nil {
		t.Fatalf("GradeReviewCard(Easy): %v", err)
	}
	if resEasy.FSRSState != fsrs.StateReview {
		t.Fatalf("expected review after Easy, got %s", resEasy.FSRSState)
	}

	// Grade Hard on review -> stays in review.
	now = resEasy.DueAt
	resHard, err := svc.GradeReviewCard(ctx, f.alice, cardPub, GradeReviewInput{
		Rating:   fsrs.RatingHard,
		Modality: ModalityTyped,
	})
	if err != nil {
		t.Fatalf("GradeReviewCard(Hard): %v", err)
	}
	if resHard.FSRSState != fsrs.StateReview || resHard.Version != 5 {
		t.Fatalf("unexpected resHard: %+v", resHard)
	}

	// Confirm exact review log count (no duplicate from replays) and fractional elapsed_days persisted.
	logsCount, err := wq.CountOwnReviewsSince(ctx, sqlcgen.CountOwnReviewsSinceParams{
		UserID: f.alice.UserID.Int64(),
		Since:  0,
	})
	if err != nil {
		t.Fatalf("CountOwnReviewsSince: %v", err)
	}
	if logsCount != 4 {
		t.Fatalf("expected exactly 4 review logs, got %d", logsCount)
	}
	logRow, err := wq.GetOwnSRSReviewLogByAttemptKey(ctx, sqlcgen.GetOwnSRSReviewLogByAttemptKeyParams{
		UserID:     f.alice.UserID.Int64(),
		SrsCardID:  f.mustGetCard(t, f.alice, k, "meaning").ID,
		AttemptKey: sql.NullString{String: "attempt-good-1", Valid: true},
	})
	if err != nil {
		t.Fatalf("GetOwnSRSReviewLogByAttemptKey: %v", err)
	}
	if math.Abs(logRow.ElapsedDays-wantElapsed) > 1e-6 || logRow.DurationMs.Int64 != 3200 {
		t.Fatalf("unexpected persisted log row: %+v", logRow)
	}

	// Grading suspended, known, or ungraduated cards returns ErrCardNotReviewable.
	if _, err := svc.UpdateCard(ctx, f.alice, cardPub, UpdateCardInput{Action: CardActionSuspend}); err != nil {
		t.Fatalf("suspend: %v", err)
	}
	if _, err := svc.GradeReviewCard(ctx, f.alice, cardPub, GradeReviewInput{
		Rating:   fsrs.RatingGood,
		Modality: ModalityTyped,
	}); !errors.Is(err, ErrCardNotReviewable) {
		t.Fatalf("expected ErrCardNotReviewable on suspended card, got %v", err)
	}
	if _, err := svc.UpdateCard(ctx, f.alice, cardPub, UpdateCardInput{Action: CardActionMarkKnown}); err != nil {
		t.Fatalf("mark_known: %v", err)
	}
	if _, err := svc.GradeReviewCard(ctx, f.alice, cardPub, GradeReviewInput{
		Rating:   fsrs.RatingGood,
		Modality: ModalityTyped,
	}); !errors.Is(err, ErrCardNotReviewable) {
		t.Fatalf("expected ErrCardNotReviewable on known card, got %v", err)
	}
	k2 := f.seedKanji(t, seedKanjiSpec{
		pub:       "kan_grd_ungrad1",
		char:      "木",
		meaningEn: "tree",
	})
	ungradPub := f.seedUnlearnedCard(t, f.alice, k2, studycard.CardKanjiMeaning, "meaning", CardActive)
	if _, err := svc.GradeReviewCard(ctx, f.alice, ungradPub, GradeReviewInput{
		Rating:   fsrs.RatingGood,
		Modality: ModalityTyped,
	}); !errors.Is(err, ErrCardNotReviewable) {
		t.Fatalf("expected ErrCardNotReviewable on ungraduated card, got %v", err)
	}
}

func TestGradeReviewCardSiblingBuryingToggle(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := newSRSFixture(t)
	now := time.Date(2026, 6, 4, 15, 0, 0, 0, time.UTC)
	svc := NewService(f.database, nil, WithClock(func() time.Time { return now }))

	tz := "Europe/Berlin"
	rolloverHour := 4
	noFuzz := false
	buryOn := true
	if _, err := svc.UpdateSettings(ctx, f.alice, UpdateSettingsInput{
		Timezone:     &tz,
		RolloverHour: &rolloverHour,
		EnableFuzz:   &noFuzz,
		BurySiblings: &buryOn,
	}); err != nil {
		t.Fatalf("UpdateSettings(bury=true): %v", err)
	}
	loc, _ := ValidateTimezone(tz)
	wantRollover := NextRolloverBoundary(now, rolloverHour, loc)

	k := f.seedKanji(t, seedKanjiSpec{
		pub:       "kan_bury_one001",
		char:      "金",
		meaningEn: "gold",
		on:        "キン",
		kun:       "かね",
		nanori:    "かな",
		strokes:   []string{"M10,10 L90,90"},
	})
	gradAt := now.Add(-72 * time.Hour)
	// Graded card (review, due now).
	cMeaning := f.seedDueSRSCard(t, f.alice, k, studycard.CardKanjiMeaning, "meaning", fsrs.StateReview, 4.0, 5.0, 2, 0, 0, now.Add(-1*time.Hour), gradAt, gradAt, nil, nil, "en")
	// Sibling 1: due review (MUST be buried until wantRollover).
	f.seedDueSRSCard(t, f.alice, k, studycard.CardKanjiReading, "reading:on", fsrs.StateReview, 4.0, 5.0, 2, 0, 0, now.Add(-30*time.Minute), gradAt, gradAt, nil, nil, "en")
	// Sibling 2: intraday learning (MUST NOT be buried).
	f.seedDueSRSCard(t, f.alice, k, studycard.CardKanjiReading, "reading:kun", fsrs.StateLearning, 2.0, 5.0, 1, 0, 0, now.Add(-10*time.Minute), now.Add(-25*time.Minute), gradAt, nil, nil, "en")
	// Sibling 3: intraday relearning (MUST NOT be buried).
	f.seedDueSRSCard(t, f.alice, k, studycard.CardKanjiReading, "reading:nanori", fsrs.StateRelearning, 1.5, 6.0, 3, 1, 0, now.Add(-5*time.Minute), now.Add(-20*time.Minute), gradAt, nil, nil, "en")
	// Sibling 4: future review due AFTER rollover (MUST NOT be buried).
	futureAfterRollover := wantRollover.Add(2 * time.Hour)
	f.seedDueSRSCard(t, f.alice, k, studycard.CardKanjiWriting, "writing", fsrs.StateReview, 6.0, 4.0, 3, 0, 0, futureAfterRollover, gradAt, gradAt, nil, nil, "en")

	res, err := svc.GradeReviewCard(ctx, f.alice, cMeaning, GradeReviewInput{
		Rating:   fsrs.RatingGood,
		Modality: ModalityTyped,
	})
	if err != nil {
		t.Fatalf("GradeReviewCard: %v", err)
	}
	if res.BuriedSiblingCount != 1 {
		t.Fatalf("expected BuriedSiblingCount=1, got %d", res.BuriedSiblingCount)
	}

	// Reviewing a second unburied sibling when the first sibling is already buried must return 0.
	resSib2, err := svc.GradeReviewCard(ctx, f.alice, f.mustGetCard(t, f.alice, k, "reading:kun").PublicID, GradeReviewInput{
		Rating:   fsrs.RatingGood,
		Modality: ModalityTyped,
	})
	if err != nil {
		t.Fatalf("GradeReviewCard(sibling #2): %v", err)
	}
	if resSib2.BuriedSiblingCount != 0 {
		t.Fatalf("expected BuriedSiblingCount=0 when sibling is already buried, got %d", resSib2.BuriedSiblingCount)
	}

	onCard := f.mustGetCard(t, f.alice, k, "reading:on")
	if !onCard.BuriedUntil.Valid || onCard.BuriedUntil.Int64 != wantRollover.Unix() {
		t.Fatalf("expected reading:on buried until %d, got %+v", wantRollover.Unix(), onCard.BuriedUntil)
	}
	kunCard := f.mustGetCard(t, f.alice, k, "reading:kun")
	if kunCard.BuriedUntil.Valid {
		t.Fatalf("expected learning sibling reading:kun unburied, got %+v", kunCard.BuriedUntil)
	}
	nanoriCard := f.mustGetCard(t, f.alice, k, "reading:nanori")
	if nanoriCard.BuriedUntil.Valid {
		t.Fatalf("expected relearning sibling reading:nanori unburied, got %+v", nanoriCard.BuriedUntil)
	}
	writingCard := f.mustGetCard(t, f.alice, k, "writing")
	if writingCard.BuriedUntil.Valid {
		t.Fatalf("expected future review sibling writing unburied, got %+v", writingCard.BuriedUntil)
	}

	// Verify bury_siblings = false leaves due review siblings unburied.
	buryOff := false
	if _, err := svc.UpdateSettings(ctx, f.alice, UpdateSettingsInput{
		BurySiblings: &buryOff,
	}); err != nil {
		t.Fatalf("UpdateSettings(bury=false): %v", err)
	}
	k2 := f.seedKanji(t, seedKanjiSpec{
		pub:       "kan_bury_two002",
		char:      "土",
		meaningEn: "earth",
		on:        "ド",
	})
	c2Meaning := f.seedDueSRSCard(t, f.alice, k2, studycard.CardKanjiMeaning, "meaning", fsrs.StateReview, 4.0, 5.0, 2, 0, 0, now.Add(-1*time.Hour), gradAt, gradAt, nil, nil, "en")
	f.seedDueSRSCard(t, f.alice, k2, studycard.CardKanjiReading, "reading:on", fsrs.StateReview, 4.0, 5.0, 2, 0, 0, now.Add(-1*time.Hour), gradAt, gradAt, nil, nil, "en")

	resOff, err := svc.GradeReviewCard(ctx, f.alice, c2Meaning, GradeReviewInput{
		Rating:   fsrs.RatingGood,
		Modality: ModalityTyped,
	})
	if err != nil {
		t.Fatalf("GradeReviewCard(bury=false): %v", err)
	}
	if resOff.BuriedSiblingCount != 0 {
		t.Fatalf("expected BuriedSiblingCount=0 when bury_siblings=false, got %d", resOff.BuriedSiblingCount)
	}
	if f.mustGetCard(t, f.alice, k2, "reading:on").BuriedUntil.Valid {
		t.Fatalf("expected reading:on unburied when bury_siblings=false")
	}
}
