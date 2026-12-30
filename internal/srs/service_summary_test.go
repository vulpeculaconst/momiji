package srs

import (
	"errors"
	"testing"
	"time"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/studycard"
)

func TestSummaryEligibilityExclusionsAndCoverageCounts(t *testing.T) {
	t.Parallel()
	f := newSRSFixture(t)
	ctx := t.Context()
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	svc := NewService(f.database, nil, WithClock(func() time.Time { return now }))

	// Kanji with strokes: meaning + on + kun + writing = 4 facets.
	kWithStrokes := f.seedKanji(t, seedKanjiSpec{
		pub: "kan_strokes0001", char: "水", meaningEn: "water", on: "スイ", kun: "みず",
		strokes: []string{"M10,10 L20,20"},
	})
	// Kanji without strokes: meaning + on = 2 facets (writing skipped).
	kNoStrokes := f.seedKanji(t, seedKanjiSpec{
		pub: "kan_nostroke001", char: "火", meaningEn: "fire", on: "カ",
	})
	// Radical with glyph: name = 1 facet.
	rad := f.seedRadical(t, "rad_water000001", "water", "氵", "water", "")
	// Radical without glyph: 0 facets (excluded from TotalEntries and TotalActiveFacets).
	radGlyphless := f.seedRadical(t, "rad_noglyph0001", "no-glyph", "", "ghost", "")
	// Vocab with kanji (not usually_kana): meaning + reading:vocab = 2 facets.
	vKanji := f.seedVocab(t, seedVocabSpec{
		pub: "voc_kanji000001", displayForm: "水道", reading: "すいどう", glossEn: "water supply",
	})
	// Pure-kana vocab: meaning = 1 facet (reading skipped).
	vPureKana := f.seedVocab(t, seedVocabSpec{
		pub: "voc_kana0000001", displayForm: "ありがとう", reading: "ありがとう", glossEn: "thanks",
	})
	// Usually-kana vocab containing kanji: meaning = 1 facet (reading skipped).
	vUsuallyKana := f.seedVocab(t, seedVocabSpec{
		pub: "voc_uk000000001", displayForm: "有難う", reading: "ありがとう", usuallyKana: true, glossEn: "thank you",
	})

	colID := f.seedRootCollection(t, f.alice, "col_cov00000001", "Coverage Deck", "private", "en", []string{"en"})
	f.addItem(t, colID, kWithStrokes, 0, f.alice)
	f.addItem(t, colID, kNoStrokes, 1, f.alice)
	f.addItem(t, colID, rad, 2, f.alice)
	f.addItem(t, colID, radGlyphless, 3, f.alice)
	f.addItem(t, colID, vKanji, 4, f.alice)
	f.addItem(t, colID, vPureKana, 5, f.alice)
	f.addItem(t, colID, vUsuallyKana, 6, f.alice)

	// Private deck concealed with authz.ErrNotFound.
	if _, err := svc.GetDeckSummary(ctx, f.bob, "col_cov00000001"); !errors.Is(err, authz.ErrNotFound) {
		t.Fatalf("bob GetDeckSummary private deck = %v, want authz.ErrNotFound", err)
	}

	limit := 5
	if _, err := svc.UpsertEnrollment(ctx, f.alice, "col_cov00000001", UpsertEnrollmentInput{
		Status:              EnrollmentActive,
		DailyNewFacetsLimit: &limit,
	}); err != nil {
		t.Fatalf("enroll Coverage Deck: %v", err)
	}

	// Seed card states:
	// - kWithStrokes: meaning due review (graduated today), reading:on learning (graduated yesterday) -> in_progress
	// - rad: known -> known entry
	// - vPureKana: suspended -> suspended entry
	// - vKanji: meaning graduated and buried (due in past, buried in future) -> not due now
	gradToday := now.Add(-1 * time.Hour)
	gradYesterday := now.Add(-24 * time.Hour)
	pastDue := now.Add(-30 * time.Minute)
	futureBuried := now.Add(6 * time.Hour)
	futureDue := now.Add(48 * time.Hour)

	f.seedGraduatedCard(t, f.alice, kWithStrokes, studycard.CardKanjiMeaning, "meaning", "review", pastDue, gradToday, nil, &colID)
	f.seedGraduatedCard(t, f.alice, kWithStrokes, studycard.CardKanjiReading, "reading:on", "learning", futureDue, gradYesterday, nil, &colID)
	f.seedTriageCard(t, f.alice, rad, studycard.CardRadicalNaming, "name", CardKnown)
	f.seedTriageCard(t, f.alice, vPureKana, studycard.CardVocabMeaning, "meaning", CardSuspended)
	f.seedGraduatedCard(t, f.alice, vKanji, studycard.CardVocabMeaning, "meaning", "review", pastDue, gradToday, &futureBuried, &colID)

	ds, err := svc.GetDeckSummary(ctx, f.alice, "col_cov00000001")
	if err != nil {
		t.Fatalf("GetDeckSummary: %v", err)
	}

	// TotalEntries = 6 (radGlyphless excluded because it has 0 eligible facets).
	// TotalActiveFacets = 4 (kWithStrokes) + 2 (kNoStrokes) + 1 (rad) + 2 (vKanji) + 1 (vPureKana) + 1 (vUsuallyKana) = 11.
	if ds.TotalEntries != 6 || ds.TotalActiveFacets != 11 {
		t.Fatalf("totals = (entries=%d facets=%d), want (6, 11)", ds.TotalEntries, ds.TotalActiveFacets)
	}
	if ds.NewEntries != 2 || ds.InProgressEntries != 2 || ds.LearnedEntries != 0 || ds.KnownEntries != 1 || ds.SuspendedEntries != 1 {
		t.Fatalf("entry buckets mismatch: %+v", ds)
	}
	if ds.DueReviewFacets != 1 || ds.ReviewFacets != 2 || ds.LearningFacets != 1 || ds.KnownFacets != 1 || ds.SuspendedFacets != 1 || ds.NewFacets != 6 {
		t.Fatalf("facet buckets mismatch: %+v", ds)
	}
	if ds.UniqueActiveCardCount != 3 {
		t.Fatalf("UniqueActiveCardCount = %d, want 3", ds.UniqueActiveCardCount)
	}
	if ds.DailyNewFacetsUsed != 2 || ds.DailyNewFacetsRemaining == nil || *ds.DailyNewFacetsRemaining != 3 {
		t.Fatalf("daily budget mismatch: used=%d rem=%v", ds.DailyNewFacetsUsed, ds.DailyNewFacetsRemaining)
	}
}

func TestGlobalSummarySkipsRevokedEnrollmentGracefully(t *testing.T) {
	t.Parallel()
	f := newSRSFixture(t)
	ctx := t.Context()
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	svc := NewService(f.database, nil, WithClock(func() time.Time { return now }))

	k1 := f.seedKanji(t, seedKanjiSpec{pub: "kan_glob0000001", char: "山", meaningEn: "mountain", on: "サン"})
	okCol := f.seedRootCollection(t, f.bob, "col_bobok000001", "Bob Deck", "private", "en", []string{"en"})
	f.addItem(t, okCol, k1, 0, f.bob)

	revokedCol := f.seedRootCollection(t, f.alice, "col_revoked0001", "Alice Revoked", "private", "en", []string{"en"})
	f.addMember(t, revokedCol, f.bob, "viewer")

	if _, err := svc.UpsertEnrollment(ctx, f.bob, "col_bobok000001", UpsertEnrollmentInput{Status: EnrollmentActive}); err != nil {
		t.Fatalf("bob enroll own deck: %v", err)
	}
	if _, err := svc.UpsertEnrollment(ctx, f.bob, "col_revoked0001", UpsertEnrollmentInput{Status: EnrollmentActive}); err != nil {
		t.Fatalf("bob enroll shared deck: %v", err)
	}

	// Revoke access to Alice's deck.
	f.removeMember(t, revokedCol, f.bob)

	// Seed one due card and one buried due card for bob.
	pastDue := now.Add(-15 * time.Minute)
	futureBuried := now.Add(4 * time.Hour)
	gradAt := now.Add(-2 * time.Hour)
	f.seedGraduatedCard(t, f.bob, k1, studycard.CardKanjiMeaning, "meaning", "review", pastDue, gradAt, nil, &okCol)
	f.seedGraduatedCard(t, f.bob, k1, studycard.CardKanjiReading, "reading:on", "learning", pastDue, gradAt, &futureBuried, &okCol)

	gs, err := svc.GetSummary(ctx, f.bob)
	if err != nil {
		t.Fatalf("GetSummary with revoked enrollment failed: %v", err)
	}
	if len(gs.EnrolledDecks) != 1 || gs.EnrolledDecks[0].CollectionID != "col_bobok000001" {
		t.Fatalf("expected only accessible deck in summary, got %+v", gs.EnrolledDecks)
	}
	if gs.DueReviewsCount != 1 || gs.DueReviewCount != 1 || gs.DueLearningCount != 0 || gs.BuriedDueCount != 1 {
		t.Fatalf("unexpected due counts: %+v", gs)
	}
	if gs.TotalLearnedCards != 2 || gs.LessonsTodayCount != 2 {
		t.Fatalf("unexpected learned/today counts: total=%d today=%d", gs.TotalLearnedCards, gs.LessonsTodayCount)
	}
}

func TestGetDeckSummaryChildInheritsRootEnrollmentOverrides(t *testing.T) {
	t.Parallel()
	f := newSRSFixture(t)
	ctx := t.Context()
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	svc := NewService(f.database, nil, WithClock(func() time.Time { return now }))

	k1 := f.seedKanji(t, seedKanjiSpec{
		pub:       "kan_chsum000001",
		char:      "星",
		meaningEn: "star",
		meaningDe: "Stern",
		on:        "セイ",
		kun:       "ほし",
		strokes:   []string{"M10,10 L20,20"},
	})
	rootID := f.seedRootCollection(t, f.alice, "col_chroot00001", "Root Deck", "private", "en", []string{"en", "de"})
	childID := f.seedChildCollection(t, f.alice, rootID, 0, "col_chchild0001", "Chapter 1")
	f.addItem(t, childID, k1, 0, f.alice)

	loc := "de"
	if _, err := svc.UpsertEnrollment(ctx, f.alice, "col_chroot00001", UpsertEnrollmentInput{
		Status:            EnrollmentActive,
		OverrideCardTypes: true,
		EnabledCardTypes:  []studycard.CardType{studycard.CardKanjiMeaning},
		LocaleOverride:    &loc,
	}); err != nil {
		t.Fatalf("enroll root deck: %v", err)
	}

	ds, err := svc.GetDeckSummary(ctx, f.alice, "col_chchild0001")
	if err != nil {
		t.Fatalf("GetDeckSummary(child): %v", err)
	}
	cands, err := svc.GetLessonCandidates(ctx, f.alice, GetLessonCandidatesInput{CollectionID: "col_chchild0001"})
	if err != nil {
		t.Fatalf("GetLessonCandidates(child): %v", err)
	}
	if ds.ActiveLocale != "de" {
		t.Fatalf("child GetDeckSummary ActiveLocale = %q, want de", ds.ActiveLocale)
	}
	if ds.TotalActiveFacets != 1 || ds.TotalActiveFacets != cands.EligibleFacetCount {
		t.Fatalf("child GetDeckSummary facets = %d, GetLessonCandidates eligible facets = %d, want both 1",
			ds.TotalActiveFacets, cands.EligibleFacetCount)
	}
	if len(cands.RecommendedBatch) != 1 || cands.RecommendedBatch[0].OriginLocale != ds.ActiveLocale || cands.RecommendedBatch[0].PrimaryMeaning != "Stern" {
		t.Fatalf("child summary/candidates locale mismatch: ds=%+v cands=%+v", ds, cands.RecommendedBatch)
	}
}
