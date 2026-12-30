package srs

import (
	"database/sql"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/internal/studycard"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
)

const (
	emptyValidRichDoc = `{"version":1,"type":"doc","content":[]}`
	nonEmptyRichDoc   = `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"custom mnemonic"}]}]}`
)

func (f *srsFixture) addItemWithParent(t *testing.T, colID, entryID, sortOrder int64, parentEntryID int64, parentRole string, addedBy authz.Principal) {
	t.Helper()
	now := time.Now().UTC().Unix()
	if _, err := f.database.WriteQueries().InsertCollectionItem(t.Context(), sqlcgen.InsertCollectionItemParams{
		CollectionID:         colID,
		EntryID:              entryID,
		ParentEntryID:        sql.NullInt64{Int64: parentEntryID, Valid: true},
		ParentRole:           sql.NullString{String: parentRole, Valid: true},
		SortOrder:            sortOrder,
		Note:                 "",
		ReadingSelectionMode: "all_except_hidden",
		AddedByUserID:        sql.NullInt64{Int64: addedBy.UserID.Int64(), Valid: true},
		CreatedAt:            now,
		UpdatedAt:            now,
	}); err != nil {
		t.Fatalf("InsertCollectionItem(parent %d -> %d): %v", parentEntryID, entryID, err)
	}
}

func (f *srsFixture) linkKanjiComponent(t *testing.T, kanjiID, componentID int64, sortOrder int64) {
	t.Helper()
	if err := f.database.WriteQueries().InsertKanjiComponent(t.Context(), sqlcgen.InsertKanjiComponentParams{
		KanjiID:     kanjiID,
		ComponentID: componentID,
		Role:        "component",
		SortOrder:   sortOrder,
	}); err != nil {
		t.Fatalf("InsertKanjiComponent(%d, %d): %v", kanjiID, componentID, err)
	}
}

func (f *srsFixture) setKanjiKangxiRadical(t *testing.T, kanjiID, radicalID int64) {
	t.Helper()
	ctx := t.Context()
	wq := f.database.WriteQueries()
	rows, err := wq.ListKanjiByIDs(ctx, []int64{kanjiID})
	if err != nil || len(rows) != 1 {
		t.Fatalf("ListKanjiByIDs(%d): len=%d err=%v", kanjiID, len(rows), err)
	}
	k := rows[0]
	n, err := wq.UpdateKanji(ctx, sqlcgen.UpdateKanjiParams{
		Character:       k.Character,
		StrokeCount:     k.StrokeCount,
		KangxiRadicalID: sql.NullInt64{Int64: radicalID, Valid: true},
		JlptLevel:       k.JlptLevel,
		JoyoGrade:       k.JoyoGrade,
		FrequencyRank:   k.FrequencyRank,
		CompositionType: k.CompositionType,
		ID:              kanjiID,
	})
	if err != nil || n != 1 {
		t.Fatalf("UpdateKanji(kangxi_radical_id): n=%d err=%v", n, err)
	}
}

func (f *srsFixture) linkVocabKanji(t *testing.T, vocabID, kanjiID int64, inPrimaryForm bool) {
	t.Helper()
	if err := f.database.WriteQueries().InsertVocabKanji(t.Context(), sqlcgen.InsertVocabKanjiParams{
		VocabID:       vocabID,
		KanjiID:       kanjiID,
		InPrimaryForm: boolToInt64(inPrimaryForm),
		SortOrder:     0,
	}); err != nil {
		t.Fatalf("InsertVocabKanji(%d, %d): %v", vocabID, kanjiID, err)
	}
}

func (f *srsFixture) seedGraduatedCardWithStability(
	t *testing.T,
	user authz.Principal,
	entryID int64,
	cardType studycard.CardType,
	facetKey string,
	stability float64,
	graduatedAt time.Time,
	originColID *int64,
) {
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
	dueAt := graduatedAt.Add(24 * time.Hour)
	if _, err := f.database.WriteQueries().UpsertOwnSRSCardOnGraduation(ctx, sqlcgen.UpsertOwnSRSCardOnGraduationParams{
		PublicID:           "sc_" + pub,
		UserID:             user.UserID.Int64(),
		EntryID:            entryID,
		CardType:           string(cardType),
		FacetKey:           facetKey,
		FsrsState:          "review",
		Stability:          stability,
		Difficulty:         5.0,
		ElapsedDays:        1,
		ScheduledDays:      stability,
		Reps:               2,
		Lapses:             0,
		Step:               0,
		DueAt:              sql.NullInt64{Int64: dueAt.UTC().Unix(), Valid: true},
		LastReviewAt:       sql.NullInt64{Int64: graduatedAt.UTC().Unix(), Valid: true},
		GraduatedAt:        sql.NullInt64{Int64: graduatedAt.UTC().Unix(), Valid: true},
		OriginCollectionID: origin,
		OriginLocale:       "en",
		LearnedTargetsJson: `{"version":1}`,
		Now:                graduatedAt.UTC().Unix(),
	}); err != nil {
		t.Fatalf("UpsertOwnSRSCardOnGraduation: %v", err)
	}
}

func (f *srsFixture) setCardStability(t *testing.T, user authz.Principal, entryID int64, facetKey string, stability float64, now time.Time) {
	t.Helper()
	ctx := t.Context()
	wq := f.database.WriteQueries()
	card, err := wq.GetOwnSRSCardByEntryFacet(ctx, sqlcgen.GetOwnSRSCardByEntryFacetParams{
		UserID:   user.UserID.Int64(),
		EntryID:  entryID,
		FacetKey: facetKey,
	})
	if err != nil {
		t.Fatalf("GetOwnSRSCardByEntryFacet: %v", err)
	}
	n, err := wq.UpdateOwnSRSCardAfterGrade(ctx, sqlcgen.UpdateOwnSRSCardAfterGradeParams{
		FsrsState:       card.FsrsState,
		Stability:       stability,
		Difficulty:      card.Difficulty,
		ElapsedDays:     card.ElapsedDays,
		ScheduledDays:   stability,
		Reps:            card.Reps + 1,
		Lapses:          card.Lapses,
		Step:            card.Step,
		DueAt:           card.DueAt,
		LastReviewAt:    sql.NullInt64{Int64: now.UTC().Unix(), Valid: true},
		BuriedUntil:     card.BuriedUntil,
		UpdatedAt:       now.UTC().Unix(),
		ID:              card.ID,
		UserID:          user.UserID.Int64(),
		ExpectedVersion: card.Version,
	})
	if err != nil || n != 1 {
		t.Fatalf("UpdateOwnSRSCardAfterGrade: n=%d err=%v", n, err)
	}
}

func candidateIDs(entries []LessonCandidateEntry) []string {
	out := make([]string, len(entries))
	for i, e := range entries {
		out[i] = e.EntryID
	}
	return out
}

func TestPrereqDeckPresentScopeNoDeadlockAndChildTreeScope(t *testing.T) {
	t.Parallel()
	f := newSRSFixture(t)
	ctx := t.Context()
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	svc := NewService(f.database, nil, WithClock(func() time.Time { return now }))

	radTree := f.seedRadical(t, "rad_tree0000001", "tree", "木", "tree", "")
	radEvening := f.seedRadical(t, "rad_eve00000001", "evening", "夕", "evening", "")
	kanForest := f.seedKanji(t, seedKanjiSpec{pub: "kan_forest00001", char: "林", meaningEn: "grove", on: "リン"})
	f.linkKanjiComponent(t, kanForest, radTree, 0)
	f.setKanjiKangxiRadical(t, kanForest, radEvening)

	// Deck 1: missing both radTree and radEvening -> kanForest must NOT deadlock.
	colMissing := f.seedRootCollection(t, f.alice, "col_missing0001", "No Components", "private", "en", []string{"en"})
	f.addItem(t, colMissing, kanForest, 0, f.alice)

	res, err := svc.GetLessonCandidates(ctx, f.alice, GetLessonCandidatesInput{
		CollectionID:  "col_missing0001",
		IncludeLocked: true,
	})
	if err != nil {
		t.Fatalf("GetLessonCandidates: %v", err)
	}
	if res.EligibleEntryCount != 1 || res.LockedEntryCount != 0 || len(res.RecommendedBatch) != 1 || res.RecommendedBatch[0].EntryID != "kan_forest00001" {
		t.Fatalf("missing prereqs deadlocked kanji: %+v", res)
	}

	// Deck 2: root deck tree with child C1 (radTree) and child C2 (kanForest).
	// Querying C2 directly must still see radTree across the entire root deck tree and lock kanForest.
	rootCol := f.seedRootCollection(t, f.alice, "col_root0000001", "Tree Deck", "private", "en", []string{"en"})
	child1 := f.seedChildCollection(t, f.alice, rootCol, 0, "col_child000001", "Chapter 1")
	child2 := f.seedChildCollection(t, f.alice, rootCol, 1, "col_child000002", "Chapter 2")
	f.addItem(t, child1, radTree, 0, f.alice)
	f.addItem(t, child2, kanForest, 0, f.alice)

	childRes, err := svc.GetLessonCandidates(ctx, f.alice, GetLessonCandidatesInput{
		CollectionID:  "col_child000002",
		IncludeLocked: true,
	})
	if err != nil {
		t.Fatalf("GetLessonCandidates(child): %v", err)
	}
	if childRes.EligibleEntryCount != 0 || childRes.LockedEntryCount != 1 || len(childRes.LockedEntries) != 1 {
		t.Fatalf("expected kanForest locked by sibling child radTree, got %+v", childRes)
	}
	if got := childRes.LockedEntries[0]; !got.Locked || got.EntryID != "kan_forest00001" || len(got.MissingPrerequisites) != 1 || got.MissingPrerequisites[0].EntryID != "rad_tree0000001" {
		t.Fatalf("unexpected locked child entry: %+v", got)
	}
	if got := childRes.LockedEntries[0].MissingPrerequisites[0]; got.Display != "木" || got.Reason != PrereqUnlearned {
		t.Fatalf("unexpected missing prerequisite metadata: %+v", got)
	}
	if childRes.LockedEntries[0].OriginCollectionID != "col_root0000001" || childRes.LockedEntries[0].OriginCollectionInternalID != rootCol {
		t.Fatalf("expected root origin collection on child candidate, got %s (%d)", childRes.LockedEntries[0].OriginCollectionID, childRes.LockedEntries[0].OriginCollectionInternalID)
	}
}

func TestPrereqRadicalKanjiVocabOrderAndLearnedFirst(t *testing.T) {
	t.Parallel()
	f := newSRSFixture(t)
	ctx := t.Context()
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	svc := NewService(f.database, nil, WithClock(func() time.Time { return now }))

	radPart := f.seedRadical(t, "rad_part0000001", "sun-part", "日", "sun", "")
	radAttach := f.seedRadical(t, "rad_attach00001", "stand", "立", "stand", "")
	kanBright := f.seedKanji(t, seedKanjiSpec{pub: "kan_bright00001", char: "音", meaningEn: "sound", on: "オン"})
	vocMusic := f.seedVocab(t, seedVocabSpec{pub: "voc_sound000001", displayForm: "音楽", reading: "おんがく", glossEn: "music"})
	vocAttached := f.seedVocab(t, seedVocabSpec{pub: "voc_tone0000001", displayForm: "音色", reading: "ねいろ", glossEn: "tone"})

	f.linkKanjiComponent(t, kanBright, radPart, 0)
	f.linkVocabKanji(t, vocMusic, kanBright, true)

	colID := f.seedRootCollection(t, f.alice, "col_order000001", "Order Deck", "private", "en", []string{"en"})
	// Insert out of order: standalone vocab first, kanji second, radical third.
	f.addItem(t, colID, vocMusic, 0, f.alice)
	f.addItem(t, colID, kanBright, 1, f.alice)
	f.addItem(t, colID, radPart, 2, f.alice)
	// Also test collection_items parent_role edges without DB component/vocab_kanji rows.
	f.addItemWithParent(t, colID, radAttach, 3, kanBright, "component", f.alice)
	f.addItemWithParent(t, colID, vocAttached, 4, kanBright, "vocab", f.alice)

	if _, err := svc.UpsertEnrollment(ctx, f.alice, "col_order000001", UpsertEnrollmentInput{Status: EnrollmentActive}); err != nil {
		t.Fatalf("enroll: %v", err)
	}

	// Step 1: Only the two radicals are unlocked; kanji + both vocab are locked.
	res, err := svc.GetLessonCandidates(ctx, f.alice, GetLessonCandidatesInput{IncludeLocked: true})
	if err != nil {
		t.Fatalf("GetLessonCandidates step 1: %v", err)
	}
	if res.EligibleEntryCount != 2 || res.EligibleFacetCount != 2 || res.LockedEntryCount != 3 {
		t.Fatalf("step 1 counts mismatch: %+v", res)
	}
	gs, err := svc.GetSummary(ctx, f.alice)
	if err != nil {
		t.Fatalf("GetSummary step 1: %v", err)
	}
	if gs.AvailableLessonsCount != 2 {
		t.Fatalf("step 1 AvailableLessonsCount = %d, want 2", gs.AvailableLessonsCount)
	}

	// Step 2: Learn both radicals -> kanji unlocks; both vocab stay locked.
	f.seedGraduatedCardWithStability(t, f.alice, radPart, studycard.CardRadicalNaming, "name", 2.0, now.Add(-time.Hour), &colID)
	f.seedGraduatedCardWithStability(t, f.alice, radAttach, studycard.CardRadicalNaming, "name", 2.0, now.Add(-time.Hour), &colID)

	res, err = svc.GetLessonCandidates(ctx, f.alice, GetLessonCandidatesInput{IncludeLocked: true})
	if err != nil {
		t.Fatalf("GetLessonCandidates step 2: %v", err)
	}
	if got := candidateIDs(res.RecommendedBatch); len(got) != 1 || got[0] != "kan_bright00001" {
		t.Fatalf("step 2 batch = %v, want [kan_bright00001]", got)
	}
	if res.LockedEntryCount != 2 || res.EligibleFacetCount != 2 {
		t.Fatalf("step 2 counts mismatch: %+v", res)
	}

	// Step 3: Under threshold=0 (Learned-first), graduating ONLY meaning keeps vocab locked.
	f.seedGraduatedCardWithStability(t, f.alice, kanBright, studycard.CardKanjiMeaning, "meaning", 2.0, now.Add(-time.Hour), &colID)
	res, err = svc.GetLessonCandidates(ctx, f.alice, GetLessonCandidatesInput{IncludeLocked: true})
	if err != nil {
		t.Fatalf("GetLessonCandidates step 3: %v", err)
	}
	if res.EligibleEntryCount != 1 || len(res.RecommendedBatch) == 0 || res.RecommendedBatch[0].EntryID != "kan_bright00001" || len(res.RecommendedBatch[0].Facets) != 1 || res.RecommendedBatch[0].Facets[0].FacetKey != "reading:on" {
		t.Fatalf("step 3 expected only reading:on left on kanji, got %+v", res.RecommendedBatch)
	}
	if res.LockedEntryCount != 2 {
		t.Fatalf("step 3 expected both vocab still locked, got %d", res.LockedEntryCount)
	}

	// Step 4: Graduate remaining reading:on facet -> both vocab unlock!
	f.seedGraduatedCardWithStability(t, f.alice, kanBright, studycard.CardKanjiReading, "reading:on", 2.0, now.Add(-time.Hour), &colID)
	res, err = svc.GetLessonCandidates(ctx, f.alice, GetLessonCandidatesInput{IncludeLocked: true})
	if err != nil {
		t.Fatalf("GetLessonCandidates step 4: %v", err)
	}
	if res.EligibleEntryCount != 2 || res.EligibleFacetCount != 4 || res.LockedEntryCount != 0 {
		t.Fatalf("step 4 expected both vocab unlocked (4 facets), got %+v", res)
	}
	gs, err = svc.GetSummary(ctx, f.alice)
	if err != nil {
		t.Fatalf("GetSummary step 4: %v", err)
	}
	if gs.AvailableLessonsCount != 4 {
		t.Fatalf("step 4 AvailableLessonsCount = %d, want 4", gs.AvailableLessonsCount)
	}
}

func TestPrereqStabilityGating(t *testing.T) {
	t.Parallel()
	f := newSRSFixture(t)
	ctx := t.Context()
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	svc := NewService(f.database, nil, WithClock(func() time.Time { return now }))

	threshold := 7.0
	if _, err := svc.UpdateSettings(ctx, f.alice, UpdateSettingsInput{PrereqThresholdDays: &threshold}); err != nil {
		t.Fatalf("UpdateSettings threshold: %v", err)
	}

	rad := f.seedRadical(t, "rad_stab0000001", "stab-rad", "口", "mouth", "")
	kan := f.seedKanji(t, seedKanjiSpec{pub: "kan_stab0000001", char: "品", meaningEn: "goods", on: "ヒン"})
	voc := f.seedVocab(t, seedVocabSpec{pub: "voc_stab0000001", displayForm: "商品", reading: "しょうひん", glossEn: "product"})
	f.linkKanjiComponent(t, kan, rad, 0)
	f.linkVocabKanji(t, voc, kan, true)

	colID := f.seedRootCollection(t, f.alice, "col_stab0000001", "Stability Deck", "private", "en", []string{"en"})
	f.addItem(t, colID, rad, 0, f.alice)
	f.addItem(t, colID, kan, 1, f.alice)
	f.addItem(t, colID, voc, 2, f.alice)

	// Rad graduated at S=3.0 -> blocks kan with PrereqBelowStability.
	f.seedGraduatedCardWithStability(t, f.alice, rad, studycard.CardRadicalNaming, "name", 3.0, now.Add(-48*time.Hour), &colID)
	// Kan meaning graduated at S=3.0 (reading:on unlearned) -> blocks voc with PrereqBelowStability.
	f.seedGraduatedCardWithStability(t, f.alice, kan, studycard.CardKanjiMeaning, "meaning", 3.0, now.Add(-48*time.Hour), &colID)

	res, err := svc.GetLessonCandidates(ctx, f.alice, GetLessonCandidatesInput{
		CollectionID:  "col_stab0000001",
		IncludeLocked: true,
	})
	if err != nil {
		t.Fatalf("GetLessonCandidates below stability: %v", err)
	}
	if res.EligibleEntryCount != 0 || res.LockedEntryCount != 2 {
		t.Fatalf("expected both kan & voc locked at S=3.0, got %+v", res)
	}
	for _, le := range res.LockedEntries {
		if len(le.MissingPrerequisites) != 1 {
			t.Fatalf("expected 1 missing prereq for %s, got %+v", le.EntryID, le.MissingPrerequisites)
		}
		mp := le.MissingPrerequisites[0]
		if mp.Reason != PrereqBelowStability || mp.CurrentStability == nil || *mp.CurrentStability != 3.0 || mp.RequiredStability == nil || *mp.RequiredStability != 7.0 {
			t.Fatalf("unexpected missing prereq for %s: %+v", le.EntryID, mp)
		}
	}

	// Raise stability to 8.0 on both core facets (even with kan reading:on still unlearned!) -> both unlock.
	f.setCardStability(t, f.alice, rad, "name", 8.0, now)
	f.setCardStability(t, f.alice, kan, "meaning", 8.0, now)

	res, err = svc.GetLessonCandidates(ctx, f.alice, GetLessonCandidatesInput{
		CollectionID:  "col_stab0000001",
		IncludeLocked: true,
	})
	if err != nil {
		t.Fatalf("GetLessonCandidates above stability: %v", err)
	}
	if res.EligibleEntryCount != 2 || res.LockedEntryCount != 0 {
		t.Fatalf("expected kan & voc unlocked at S=8.0, got %+v", res)
	}

	// Known unlocks regardless of stability (no stability required).
	kan2 := f.seedKanji(t, seedKanjiSpec{pub: "kan_stabknown01", char: "名", meaningEn: "name", on: "メイ"})
	voc2 := f.seedVocab(t, seedVocabSpec{pub: "voc_stabknown01", displayForm: "名前", reading: "なまえ", glossEn: "name"})
	f.linkVocabKanji(t, voc2, kan2, true)
	f.addItem(t, colID, kan2, 3, f.alice)
	f.addItem(t, colID, voc2, 4, f.alice)
	f.seedTriageCard(t, f.alice, kan2, studycard.CardKanjiMeaning, "meaning", CardKnown)

	res, err = svc.GetLessonCandidates(ctx, f.alice, GetLessonCandidatesInput{
		CollectionID:  "col_stab0000001",
		IncludeLocked: true,
	})
	if err != nil {
		t.Fatalf("GetLessonCandidates known: %v", err)
	}
	if res.LockedEntryCount != 0 {
		t.Fatalf("known core facet should unlock dependent vocab regardless of stability, got %+v", res.LockedEntries)
	}
	if !slices.Contains(candidateIDs(res.RecommendedBatch), "voc_stabknown01") {
		t.Fatalf("expected voc_stabknown01 eligible in RecommendedBatch after marking kan2 known, got %v", candidateIDs(res.RecommendedBatch))
	}
}

func TestPrereqDisabledAndSuspendedCoreFacetNoDeadlock(t *testing.T) {
	t.Parallel()
	f := newSRSFixture(t)
	ctx := t.Context()
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	svc := NewService(f.database, nil, WithClock(func() time.Time { return now }))

	rad := f.seedRadical(t, "rad_dis00000001", "dis-rad", "土", "earth", "")
	kan := f.seedKanji(t, seedKanjiSpec{pub: "kan_dis00000001", char: "地", meaningEn: "ground", on: "チ"})
	voc := f.seedVocab(t, seedVocabSpec{pub: "voc_dis00000001", displayForm: "地図", reading: "ちず", glossEn: "map"})
	f.linkKanjiComponent(t, kan, rad, 0)
	f.linkVocabKanji(t, voc, kan, true)

	colID := f.seedRootCollection(t, f.alice, "col_dis00000001", "Disabled Facet Deck", "private", "en", []string{"en"})
	f.addItem(t, colID, rad, 0, f.alice)
	f.addItem(t, colID, kan, 1, f.alice)
	f.addItem(t, colID, voc, 2, f.alice)

	// Disable radical_naming via enrollment override -> rad has 0 active facets -> kan must unlock.
	if _, err := svc.UpsertEnrollment(ctx, f.alice, "col_dis00000001", UpsertEnrollmentInput{
		Status:            EnrollmentActive,
		OverrideCardTypes: true,
		EnabledCardTypes: []studycard.CardType{
			studycard.CardKanjiMeaning,
			studycard.CardKanjiReading,
			studycard.CardVocabMeaning,
			studycard.CardVocabReading,
		},
	}); err != nil {
		t.Fatalf("enroll without radical_naming: %v", err)
	}

	res, err := svc.GetLessonCandidates(ctx, f.alice, GetLessonCandidatesInput{
		CollectionID:  "col_dis00000001",
		IncludeLocked: true,
	})
	if err != nil {
		t.Fatalf("GetLessonCandidates disabled radical: %v", err)
	}
	if res.EligibleEntryCount != 1 || len(res.RecommendedBatch) == 0 || res.RecommendedBatch[0].EntryID != "kan_dis00000001" {
		t.Fatalf("disabled radical should not deadlock kanji, got %+v", res)
	}

	// Under threshold=7.0, suspending kanji's core meaning facet unlocks vocab immediately.
	threshold := 7.0
	if _, err := svc.UpdateSettings(ctx, f.alice, UpdateSettingsInput{PrereqThresholdDays: &threshold}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	f.seedTriageCard(t, f.alice, kan, studycard.CardKanjiMeaning, "meaning", CardSuspended)
	res, err = svc.GetLessonCandidates(ctx, f.alice, GetLessonCandidatesInput{
		CollectionID:  "col_dis00000001",
		IncludeLocked: true,
	})
	if err != nil {
		t.Fatalf("GetLessonCandidates suspended core: %v", err)
	}
	if res.LockedEntryCount != 0 {
		t.Fatalf("suspended core facet should not deadlock vocab under stability gating, got %+v", res.LockedEntries)
	}

	// Under threshold=0, suspending ALL active facets of kanji unlocks vocab immediately.
	zero := 0.0
	if _, err := svc.UpdateSettings(ctx, f.alice, UpdateSettingsInput{PrereqThresholdDays: &zero}); err != nil {
		t.Fatalf("UpdateSettings zero: %v", err)
	}
	f.seedTriageCard(t, f.alice, kan, studycard.CardKanjiReading, "reading:on", CardSuspended)
	res, err = svc.GetLessonCandidates(ctx, f.alice, GetLessonCandidatesInput{
		CollectionID:  "col_dis00000001",
		IncludeLocked: true,
	})
	if err != nil {
		t.Fatalf("GetLessonCandidates all suspended: %v", err)
	}
	if res.LockedEntryCount != 0 || res.EligibleEntryCount != 1 || len(res.RecommendedBatch) == 0 || res.RecommendedBatch[0].EntryID != "voc_dis00000001" {
		t.Fatalf("all-suspended kanji should not deadlock vocab, got %+v", res)
	}
}

func TestPrereqCyclicComponentGraphTerminates(t *testing.T) {
	t.Parallel()
	f := newSRSFixture(t)
	ctx := t.Context()
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	svc := NewService(f.database, nil, WithClock(func() time.Time { return now }))

	kA := f.seedKanji(t, seedKanjiSpec{pub: "kan_cyc_a000001", char: "甲", meaningEn: "first", on: "コウ"})
	kB := f.seedKanji(t, seedKanjiSpec{pub: "kan_cyc_b000001", char: "乙", meaningEn: "second", on: "オツ"})
	kC := f.seedKanji(t, seedKanjiSpec{pub: "kan_cyc_c000001", char: "丙", meaningEn: "third", on: "ヘイ"})
	f.linkKanjiComponent(t, kA, kB, 0)
	f.linkKanjiComponent(t, kB, kA, 0)

	colID := f.seedRootCollection(t, f.alice, "col_cycle000001", "Cycle Deck", "private", "en", []string{"en"})
	f.addItem(t, colID, kA, 0, f.alice)
	f.addItem(t, colID, kB, 1, f.alice)
	f.addItem(t, colID, kC, 2, f.alice)

	res, err := svc.GetLessonCandidates(ctx, f.alice, GetLessonCandidatesInput{
		CollectionID:  "col_cycle000001",
		IncludeLocked: true,
	})
	if err != nil {
		t.Fatalf("GetLessonCandidates cycle: %v", err)
	}
	if res.EligibleEntryCount != 1 || len(res.RecommendedBatch) == 0 || res.RecommendedBatch[0].EntryID != "kan_cyc_c000001" {
		t.Fatalf("expected only acyclic kan_cyc_c000001 eligible, got %+v", res)
	}
	if res.LockedEntryCount != 2 || len(res.LockedEntries) != 2 {
		t.Fatalf("expected cyclic A & B reported locked, got %+v", res)
	}
}

func TestPrereqLayer2IdenticalGlyphEquivalence(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)

	setupBase := func(t *testing.T) (*srsFixture, *Service, int64, int64, int64, int64, int64) {
		t.Helper()
		f := newSRSFixture(t)
		svc := NewService(f.database, nil, WithClock(func() time.Time { return now }))

		radTree := f.seedRadical(t, "rad_l2tree00001", "l2-tree", "木", "tree", "Baum")
		kanTree := f.seedKanji(t, seedKanjiSpec{pub: "kan_l2tree00001", char: "木", meaningEn: "tree", on: "モク"})
		kanForest := f.seedKanji(t, seedKanjiSpec{pub: "kan_l2forest001", char: "林", meaningEn: "grove", on: "リン"})
		f.linkKanjiComponent(t, kanForest, radTree, 0)

		colA := f.seedRootCollection(t, f.alice, "col_l2a00000001", "Deck A", "private", "en", []string{"en"})
		f.addItem(t, colA, kanTree, 0, f.alice)

		colB := f.seedRootCollection(t, f.alice, "col_l2b00000001", "Deck B", "private", "en", []string{"en"})
		f.addItem(t, colB, radTree, 0, f.alice)
		f.addItem(t, colB, kanForest, 1, f.alice)

		if _, err := svc.UpsertEnrollment(t.Context(), f.alice, "col_l2b00000001", UpsertEnrollmentInput{Status: EnrollmentActive}); err != nil {
			t.Fatalf("enroll Deck B: %v", err)
		}
		return f, svc, radTree, kanTree, kanForest, colA, colB
	}

	t.Run("global_kanji_auto_satisfies_and_skips_radical", func(t *testing.T) {
		t.Parallel()
		f, svc, _, kanTree, _, colA, _ := setupBase(t)
		ctx := t.Context()
		// Learn kanji 木 in unenrolled Deck A -> must still auto-satisfy & skip radical 木 in Deck B.
		f.seedGraduatedCardWithStability(t, f.alice, kanTree, studycard.CardKanjiMeaning, "meaning", 5.0, now.Add(-time.Hour), &colA)

		res, err := svc.GetLessonCandidates(ctx, f.alice, GetLessonCandidatesInput{
			CollectionID:  "col_l2b00000001",
			IncludeLocked: true,
		})
		if err != nil {
			t.Fatalf("GetLessonCandidates: %v", err)
		}
		if res.EligibleEntryCount != 1 || res.LockedEntryCount != 0 || len(res.RecommendedBatch) == 0 || res.RecommendedBatch[0].EntryID != "kan_l2forest001" {
			t.Fatalf("expected radical skipped and kanji forest unlocked, got %+v", res)
		}
		gs, err := svc.GetSummary(ctx, f.alice)
		if err != nil {
			t.Fatalf("GetSummary: %v", err)
		}
		if gs.AvailableLessonsCount != 2 {
			t.Fatalf("AvailableLessonsCount = %d, want 2 (only forest meaning + on)", gs.AvailableLessonsCount)
		}
	})

	t.Run("deck_meaning_mnemonic_diverges_empty_richdoc_does_not", func(t *testing.T) {
		t.Parallel()
		f, svc, radTree, kanTree, _, colA, colB := setupBase(t)
		ctx := t.Context()
		wq := f.database.WriteQueries()
		f.seedGraduatedCardWithStability(t, f.alice, kanTree, studycard.CardKanjiMeaning, "meaning", 5.0, now.Add(-time.Hour), &colA)

		// Empty valid RichDoc must NOT count as divergent.
		if err := wq.UpsertCollectionItemOverlayTranslation(ctx, sqlcgen.UpsertCollectionItemOverlayTranslationParams{
			CollectionID:         colB,
			EntryID:              radTree,
			Locale:               "en",
			MeaningSelectionMode: "all_except_hidden",
			MeaningMnemonic:      emptyValidRichDoc,
			CreatedAt:            now.Unix(),
			UpdatedAt:            now.Unix(),
		}); err != nil {
			t.Fatalf("upsert empty deck mnemonic: %v", err)
		}
		res, err := svc.GetLessonCandidates(ctx, f.alice, GetLessonCandidatesInput{CollectionID: "col_l2b00000001", IncludeLocked: true})
		if err != nil {
			t.Fatalf("GetLessonCandidates empty richdoc: %v", err)
		}
		if res.EligibleEntryCount != 1 || len(res.RecommendedBatch) == 0 || res.RecommendedBatch[0].EntryID != "kan_l2forest001" || res.LockedEntryCount != 0 {
			t.Fatalf("empty valid RichDoc must not count as divergent, got %+v", res)
		}

		// Non-empty RichDoc MUST count as divergent.
		if err := wq.UpsertCollectionItemOverlayTranslation(ctx, sqlcgen.UpsertCollectionItemOverlayTranslationParams{
			CollectionID:         colB,
			EntryID:              radTree,
			Locale:               "en",
			MeaningSelectionMode: "all_except_hidden",
			MeaningMnemonic:      nonEmptyRichDoc,
			CreatedAt:            now.Unix(),
			UpdatedAt:            now.Unix(),
		}); err != nil {
			t.Fatalf("upsert non-empty deck mnemonic: %v", err)
		}
		res, err = svc.GetLessonCandidates(ctx, f.alice, GetLessonCandidatesInput{CollectionID: "col_l2b00000001", IncludeLocked: true})
		if err != nil {
			t.Fatalf("GetLessonCandidates non-empty deck mnemonic: %v", err)
		}
		if res.EligibleEntryCount != 1 || len(res.RecommendedBatch) == 0 || res.RecommendedBatch[0].EntryID != "rad_l2tree00001" || res.LockedEntryCount != 1 {
			t.Fatalf("non-empty deck mnemonic must keep radical & lock dependent kanji, got %+v", res)
		}
	})

	t.Run("deck_synonym_diverges", func(t *testing.T) {
		t.Parallel()
		f, svc, radTree, kanTree, _, colA, colB := setupBase(t)
		ctx := t.Context()
		f.seedGraduatedCardWithStability(t, f.alice, kanTree, studycard.CardKanjiMeaning, "meaning", 5.0, now.Add(-time.Hour), &colA)
		if err := f.database.WriteQueries().InsertCollectionItemOverlaySynonym(ctx, sqlcgen.InsertCollectionItemOverlaySynonymParams{
			CollectionID: colB,
			EntryID:      radTree,
			Locale:       "en",
			SynonymNorm:  "lumber",
			Synonym:      "lumber",
			SortOrder:    0,
			CreatedAt:    now.Unix(),
		}); err != nil {
			t.Fatalf("insert deck synonym: %v", err)
		}
		res, err := svc.GetLessonCandidates(ctx, f.alice, GetLessonCandidatesInput{CollectionID: "col_l2b00000001", IncludeLocked: true})
		if err != nil {
			t.Fatalf("GetLessonCandidates deck synonym: %v", err)
		}
		if len(res.RecommendedBatch) == 0 || res.RecommendedBatch[0].EntryID != "rad_l2tree00001" || res.LockedEntryCount != 1 {
			t.Fatalf("deck synonym must block Layer 2 auto-satisfy, got %+v", res)
		}
	})

	t.Run("user_overlay_mnemonic_and_synonym_diverge", func(t *testing.T) {
		t.Parallel()
		f, svc, radTree, kanTree, _, colA, _ := setupBase(t)
		ctx := t.Context()
		wq := f.database.WriteQueries()
		f.seedGraduatedCardWithStability(t, f.alice, kanTree, studycard.CardKanjiMeaning, "meaning", 5.0, now.Add(-time.Hour), &colA)

		// Empty valid RichDoc in user_overlays must NOT diverge.
		if _, err := wq.UpsertOwnOverlay(ctx, sqlcgen.UpsertOwnOverlayParams{
			UserID:               f.alice.UserID.Int64(),
			EntryID:              radTree,
			MeaningMnemonic:      emptyValidRichDoc,
			ReadingSelectionMode: "all_except_hidden",
			MeaningSelectionMode: "all_except_hidden",
			CreatedAt:            now.Unix(),
			UpdatedAt:            now.Unix(),
		}); err != nil {
			t.Fatalf("upsert empty user overlay: %v", err)
		}
		res, err := svc.GetLessonCandidates(ctx, f.alice, GetLessonCandidatesInput{CollectionID: "col_l2b00000001", IncludeLocked: true})
		if err != nil {
			t.Fatalf("GetLessonCandidates empty user overlay: %v", err)
		}
		if len(res.RecommendedBatch) == 0 || res.RecommendedBatch[0].EntryID != "kan_l2forest001" || res.LockedEntryCount != 0 {
			t.Fatalf("empty user overlay RichDoc must not diverge, got %+v", res)
		}

		// Personal synonym MUST diverge.
		if err := wq.InsertOwnOverlaySynonym(ctx, sqlcgen.InsertOwnOverlaySynonymParams{
			UserID:      f.alice.UserID.Int64(),
			EntryID:     radTree,
			Synonym:     "timber",
			SynonymNorm: "timber",
			SortOrder:   0,
			CreatedAt:   now.Unix(),
		}); err != nil {
			t.Fatalf("insert user synonym: %v", err)
		}
		res, err = svc.GetLessonCandidates(ctx, f.alice, GetLessonCandidatesInput{CollectionID: "col_l2b00000001", IncludeLocked: true})
		if err != nil {
			t.Fatalf("GetLessonCandidates user synonym: %v", err)
		}
		if len(res.RecommendedBatch) == 0 || res.RecommendedBatch[0].EntryID != "rad_l2tree00001" || res.LockedEntryCount != 1 {
			t.Fatalf("user synonym must block Layer 2 auto-satisfy, got %+v", res)
		}

		// Clear synonym, set non-empty user meaning_mnemonic -> MUST diverge.
		if _, err := wq.DeleteOwnOverlaySynonyms(ctx, sqlcgen.DeleteOwnOverlaySynonymsParams{
			UserID: f.alice.UserID.Int64(), EntryID: radTree,
		}); err != nil {
			t.Fatalf("delete user synonyms: %v", err)
		}
		if _, err := wq.UpsertOwnOverlay(ctx, sqlcgen.UpsertOwnOverlayParams{
			UserID:               f.alice.UserID.Int64(),
			EntryID:              radTree,
			MeaningMnemonic:      nonEmptyRichDoc,
			ReadingSelectionMode: "all_except_hidden",
			MeaningSelectionMode: "all_except_hidden",
			CreatedAt:            now.Unix(),
			UpdatedAt:            now.Unix(),
		}); err != nil {
			t.Fatalf("upsert non-empty user overlay mnemonic: %v", err)
		}
		res, err = svc.GetLessonCandidates(ctx, f.alice, GetLessonCandidatesInput{CollectionID: "col_l2b00000001", IncludeLocked: true})
		if err != nil {
			t.Fatalf("GetLessonCandidates user mnemonic: %v", err)
		}
		if len(res.RecommendedBatch) == 0 || res.RecommendedBatch[0].EntryID != "rad_l2tree00001" || res.LockedEntryCount != 1 {
			t.Fatalf("user meaning_mnemonic must block Layer 2 auto-satisfy, got %+v", res)
		}
	})

	t.Run("selected_only_hiding_canonical_name_diverges", func(t *testing.T) {
		t.Parallel()
		f := newSRSFixture(t)
		ctx := t.Context()
		wq := f.database.WriteQueries()
		svc := NewService(f.database, nil, WithClock(func() time.Time { return now }))

		radTree := f.seedRadical(t, "rad_l2sel000001", "l2-sel-tree", "木", "tree", "Baum")
		kanTree := f.seedKanji(t, seedKanjiSpec{pub: "kan_l2sel000001", char: "木", meaningEn: "tree", meaningDe: "Baum", on: "モク"})
		kanForest := f.seedKanji(t, seedKanjiSpec{pub: "kan_l2selfor001", char: "林", meaningEn: "grove", meaningDe: "Hain", on: "リン"})
		f.linkKanjiComponent(t, kanForest, radTree, 0)

		colA := f.seedRootCollection(t, f.alice, "col_l2sela00001", "Deck A", "private", "en", []string{"en"})
		f.addItem(t, colA, kanTree, 0, f.alice)
		// Bilingual deck with primary locale "de" keeps radical facet active via "Baum"
		// while deck overlay on "en" tests selected_only independently of synonyms/mnemonics.
		colB := f.seedRootCollection(t, f.alice, "col_l2selb00001", "Deck B", "private", "de", []string{"en", "de"})
		f.addItem(t, colB, radTree, 0, f.alice)
		f.addItem(t, colB, kanForest, 1, f.alice)
		if _, err := svc.UpsertEnrollment(ctx, f.alice, "col_l2selb00001", UpsertEnrollmentInput{Status: EnrollmentActive}); err != nil {
			t.Fatalf("enroll Deck B: %v", err)
		}
		f.seedGraduatedCardWithStability(t, f.alice, kanTree, studycard.CardKanjiMeaning, "meaning", 5.0, now.Add(-time.Hour), &colA)

		// Deck selected_only on "en" with NO matching rule hides canonical "tree" -> divergent.
		if err := wq.UpsertCollectionItemOverlayTranslation(ctx, sqlcgen.UpsertCollectionItemOverlayTranslationParams{
			CollectionID:         colB,
			EntryID:              radTree,
			Locale:               "en",
			MeaningSelectionMode: "selected_only",
			CreatedAt:            now.Unix(),
			UpdatedAt:            now.Unix(),
		}); err != nil {
			t.Fatalf("upsert deck selected_only: %v", err)
		}
		res, err := svc.GetLessonCandidates(ctx, f.alice, GetLessonCandidatesInput{CollectionID: "col_l2selb00001", IncludeLocked: true})
		if err != nil {
			t.Fatalf("GetLessonCandidates deck selected_only: %v", err)
		}
		if len(res.RecommendedBatch) == 0 || res.RecommendedBatch[0].EntryID != "rad_l2sel000001" || res.LockedEntryCount != 1 {
			t.Fatalf("deck selected_only hiding canonical name must diverge, got %+v", res)
		}

		// Selecting the canonical name "tree" on deck overlay -> NOT divergent.
		if err := wq.InsertCollectionItemOverlayMeaningRule(ctx, sqlcgen.InsertCollectionItemOverlayMeaningRuleParams{
			CollectionID: colB, EntryID: radTree, Locale: "en", MeaningNorm: "tree", CreatedAt: now.Unix(),
		}); err != nil {
			t.Fatalf("insert deck meaning rule: %v", err)
		}
		res, err = svc.GetLessonCandidates(ctx, f.alice, GetLessonCandidatesInput{CollectionID: "col_l2selb00001", IncludeLocked: true})
		if err != nil {
			t.Fatalf("GetLessonCandidates deck selected_only kept: %v", err)
		}
		if len(res.RecommendedBatch) == 0 || res.RecommendedBatch[0].EntryID != "kan_l2selfor001" || res.LockedEntryCount != 0 {
			t.Fatalf("deck selected_only keeping canonical name must not diverge, got %+v", res)
		}

		// User overlay selected_only hiding canonical names -> divergent.
		if _, err := wq.UpsertOwnOverlay(ctx, sqlcgen.UpsertOwnOverlayParams{
			UserID:               f.alice.UserID.Int64(),
			EntryID:              radTree,
			ReadingSelectionMode: "all_except_hidden",
			MeaningSelectionMode: "selected_only",
			CreatedAt:            now.Unix(),
			UpdatedAt:            now.Unix(),
		}); err != nil {
			t.Fatalf("upsert user selected_only: %v", err)
		}
		res, err = svc.GetLessonCandidates(ctx, f.alice, GetLessonCandidatesInput{CollectionID: "col_l2selb00001", IncludeLocked: true})
		if err != nil {
			t.Fatalf("GetLessonCandidates user selected_only: %v", err)
		}
		if len(res.RecommendedBatch) == 0 || res.RecommendedBatch[0].EntryID != "rad_l2sel000001" || res.LockedEntryCount != 1 {
			t.Fatalf("user selected_only hiding canonical name must diverge, got %+v", res)
		}

		// Selecting all canonical names ("tree" in en, "baum" in de) -> NOT divergent.
		if err := wq.InsertOwnOverlayMeaningRule(ctx, sqlcgen.InsertOwnOverlayMeaningRuleParams{
			UserID: f.alice.UserID.Int64(), EntryID: radTree, Locale: "en", MeaningNorm: "tree", CreatedAt: now.Unix(),
		}); err != nil {
			t.Fatalf("insert user en meaning rule: %v", err)
		}
		if err := wq.InsertOwnOverlayMeaningRule(ctx, sqlcgen.InsertOwnOverlayMeaningRuleParams{
			UserID: f.alice.UserID.Int64(), EntryID: radTree, Locale: "de", MeaningNorm: "baum", CreatedAt: now.Unix(),
		}); err != nil {
			t.Fatalf("insert user de meaning rule: %v", err)
		}
		res, err = svc.GetLessonCandidates(ctx, f.alice, GetLessonCandidatesInput{CollectionID: "col_l2selb00001", IncludeLocked: true})
		if err != nil {
			t.Fatalf("GetLessonCandidates user selected_only kept: %v", err)
		}
		if len(res.RecommendedBatch) == 0 || res.RecommendedBatch[0].EntryID != "kan_l2selfor001" || res.LockedEntryCount != 0 {
			t.Fatalf("user selected_only keeping canonical names must not diverge, got %+v", res)
		}
	})

	t.Run("reverse_radical_to_kanji_never_applies", func(t *testing.T) {
		t.Parallel()
		f, svc, radTree, _, _, _, colB := setupBase(t)
		ctx := t.Context()
		f.seedGraduatedCardWithStability(t, f.alice, radTree, studycard.CardRadicalNaming, "name", 10.0, now.Add(-time.Hour), &colB)

		res, err := svc.GetLessonCandidates(ctx, f.alice, GetLessonCandidatesInput{CollectionID: "col_l2a00000001", IncludeLocked: true})
		if err != nil {
			t.Fatalf("GetLessonCandidates reverse: %v", err)
		}
		if res.EligibleEntryCount != 1 || len(res.RecommendedBatch) == 0 || res.RecommendedBatch[0].EntryID != "kan_l2tree00001" {
			t.Fatalf("learning radical must NEVER satisfy or skip identical-glyph kanji, got %+v", res)
		}
	})

	t.Run("stability_threshold_and_suspended_kanji", func(t *testing.T) {
		t.Parallel()
		f, svc, _, kanTree, _, colA, _ := setupBase(t)
		ctx := t.Context()
		threshold := 7.0
		if _, err := svc.UpdateSettings(ctx, f.alice, UpdateSettingsInput{PrereqThresholdDays: &threshold}); err != nil {
			t.Fatalf("UpdateSettings: %v", err)
		}

		// S=3.0 < 7.0 -> must NOT auto-satisfy radical 木.
		f.seedGraduatedCardWithStability(t, f.alice, kanTree, studycard.CardKanjiMeaning, "meaning", 3.0, now.Add(-time.Hour), &colA)
		res, err := svc.GetLessonCandidates(ctx, f.alice, GetLessonCandidatesInput{CollectionID: "col_l2b00000001", IncludeLocked: true})
		if err != nil {
			t.Fatalf("GetLessonCandidates low stability: %v", err)
		}
		if len(res.RecommendedBatch) == 0 || res.RecommendedBatch[0].EntryID != "rad_l2tree00001" || res.LockedEntryCount != 1 {
			t.Fatalf("identical kanji below threshold must not skip radical, got %+v", res)
		}

		// Suspended kanji must NOT auto-satisfy radical 木 even at threshold=0.
		zero := 0.0
		if _, err := svc.UpdateSettings(ctx, f.alice, UpdateSettingsInput{PrereqThresholdDays: &zero}); err != nil {
			t.Fatalf("UpdateSettings zero: %v", err)
		}
		card, err := f.database.WriteQueries().GetOwnSRSCardByEntryFacet(ctx, sqlcgen.GetOwnSRSCardByEntryFacetParams{
			UserID: f.alice.UserID.Int64(), EntryID: kanTree, FacetKey: "meaning",
		})
		if err != nil {
			t.Fatalf("get card: %v", err)
		}
		if _, err := f.database.WriteQueries().UpdateOwnSRSCardStatus(ctx, sqlcgen.UpdateOwnSRSCardStatusParams{
			Status: "suspended", UpdatedAt: now.Unix(), ID: card.ID, UserID: f.alice.UserID.Int64(),
		}); err != nil {
			t.Fatalf("suspend card: %v", err)
		}
		res, err = svc.GetLessonCandidates(ctx, f.alice, GetLessonCandidatesInput{CollectionID: "col_l2b00000001", IncludeLocked: true})
		if err != nil {
			t.Fatalf("GetLessonCandidates suspended kanji: %v", err)
		}
		if len(res.RecommendedBatch) == 0 || res.RecommendedBatch[0].EntryID != "rad_l2tree00001" || res.LockedEntryCount != 1 {
			t.Fatalf("suspended identical kanji must not skip radical, got %+v", res)
		}
	})
}

func TestLessonCandidatesWholeEntryFacetBudgeting(t *testing.T) {
	t.Parallel()
	f := newSRSFixture(t)
	ctx := t.Context()
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	svc := NewService(f.database, nil, WithClock(func() time.Time { return now }))

	// Case 1: budget=4 with 3-facet kanji, 2-facet kanji, and 1-facet radical -> ONLY first 3-facet kanji (no split, no leapfrog).
	k3 := f.seedKanji(t, seedKanjiSpec{pub: "kan_bud30000001", char: "水", meaningEn: "water", on: "スイ", kun: "みず"})
	k2 := f.seedKanji(t, seedKanjiSpec{pub: "kan_bud20000001", char: "火", meaningEn: "fire", on: "カ"})
	r1 := f.seedRadical(t, "rad_bud10000001", "bud-rad", "丶", "drop", "")
	col1 := f.seedRootCollection(t, f.alice, "col_bud10000001", "Budget Deck 1", "private", "en", []string{"en"})
	f.addItem(t, col1, k3, 0, f.alice)
	f.addItem(t, col1, k2, 1, f.alice)
	f.addItem(t, col1, r1, 2, f.alice)

	budget := 4
	res, err := svc.GetLessonCandidates(ctx, f.alice, GetLessonCandidatesInput{
		CollectionID: "col_bud10000001",
		FacetBudget:  &budget,
	})
	if err != nil {
		t.Fatalf("GetLessonCandidates budget=4: %v", err)
	}
	if len(res.RecommendedBatch) != 1 || res.RecommendedBatch[0].EntryID != "kan_bud30000001" || res.RecommendedFacetCount != 3 {
		t.Fatalf("expected only first 3-facet kanji (no split, no leapfrog), got %+v", res)
	}
	if res.EligibleEntryCount != 3 || res.EligibleFacetCount != 6 || res.FacetBudget != 4 {
		t.Fatalf("unexpected totals/budget: %+v", res)
	}

	// Case 2: budget=4 with a single 5-facet entry first -> still includes that whole first entry!
	k5 := f.seedKanji(t, seedKanjiSpec{
		pub: "kan_bud50000001", char: "生", meaningEn: "life", on: "セイ", kun: "い", kunOkuri: "きる", nanori: "なま",
		strokes: []string{"M1,1 L2,2"},
	})
	col2 := f.seedRootCollection(t, f.alice, "col_bud20000001", "Budget Deck 2", "private", "en", []string{"en"})
	f.addItem(t, col2, k5, 0, f.alice)
	f.addItem(t, col2, r1, 1, f.alice)
	if err := f.database.WriteQueries().InsertCollectionItemOverlayReadingRule(ctx, sqlcgen.InsertCollectionItemOverlayReadingRuleParams{
		CollectionID: col2,
		EntryID:      k5,
		ReadingType:  "nanori",
		Reading:      "なま",
		Okurigana:    "",
		CreatedAt:    now.Unix(),
	}); err != nil {
		t.Fatalf("enable nanori rule: %v", err)
	}

	res2, err := svc.GetLessonCandidates(ctx, f.alice, GetLessonCandidatesInput{
		CollectionID: "col_bud20000001",
		FacetBudget:  &budget,
	})
	if err != nil {
		t.Fatalf("GetLessonCandidates 5-facet: %v", err)
	}
	if len(res2.RecommendedBatch) != 1 || res2.RecommendedBatch[0].EntryID != "kan_bud50000001" || res2.RecommendedFacetCount != 5 {
		t.Fatalf("expected whole 5-facet first entry even when > budget=4, got %+v", res2)
	}
}

func TestLessonCandidatesDailyRolloverCap(t *testing.T) {
	t.Parallel()
	f := newSRSFixture(t)
	ctx := t.Context()
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	svc := NewService(f.database, nil, WithClock(func() time.Time { return now }))

	r1 := f.seedRadical(t, "rad_cap10000001", "cap-1", "一", "one", "")
	r2 := f.seedRadical(t, "rad_cap20000001", "cap-2", "二", "two", "")
	r3 := f.seedRadical(t, "rad_cap30000001", "cap-3", "三", "three", "")
	r4 := f.seedRadical(t, "rad_cap40000001", "cap-4", "四", "four", "")
	r5 := f.seedRadical(t, "rad_cap50000001", "cap-5", "五", "five", "")

	colID := f.seedRootCollection(t, f.alice, "col_cap00000001", "Cap Deck", "private", "en", []string{"en"})
	for i, id := range []int64{r1, r2, r3, r4, r5} {
		f.addItem(t, colID, id, int64(i), f.alice)
	}

	limit := 3
	if _, err := svc.UpsertEnrollment(ctx, f.alice, "col_cap00000001", UpsertEnrollmentInput{
		Status:              EnrollmentActive,
		DailyNewFacetsLimit: &limit,
	}); err != nil {
		t.Fatalf("enroll Cap Deck: %v", err)
	}

	// Graduate 2 facets today (after 04:00 UTC rollover).
	gradToday := time.Date(2026, 12, 20, 6, 0, 0, 0, time.UTC)
	f.seedGraduatedCardWithStability(t, f.alice, r1, studycard.CardRadicalNaming, "name", 2.0, gradToday, &colID)
	f.seedGraduatedCardWithStability(t, f.alice, r2, studycard.CardRadicalNaming, "name", 2.0, gradToday, &colID)

	res, err := svc.GetLessonCandidates(ctx, f.alice, GetLessonCandidatesInput{CollectionID: "col_cap00000001"})
	if err != nil {
		t.Fatalf("GetLessonCandidates rem=1: %v", err)
	}
	if res.DailyNewFacetsRemaining == nil || *res.DailyNewFacetsRemaining != 1 {
		t.Fatalf("DailyNewFacetsRemaining = %v, want 1", res.DailyNewFacetsRemaining)
	}
	if got := candidateIDs(res.RecommendedBatch); len(got) != 1 || got[0] != "rad_cap30000001" {
		t.Fatalf("batch = %v, want [rad_cap30000001]", got)
	}
	gs, err := svc.GetSummary(ctx, f.alice)
	if err != nil {
		t.Fatalf("GetSummary rem=1: %v", err)
	}
	if gs.AvailableLessonsCount != 1 {
		t.Fatalf("AvailableLessonsCount = %d, want 1", gs.AvailableLessonsCount)
	}

	// Graduate 3rd facet today -> remaining=0, batch empty.
	f.seedGraduatedCardWithStability(t, f.alice, r3, studycard.CardRadicalNaming, "name", 2.0, gradToday, &colID)
	res, err = svc.GetLessonCandidates(ctx, f.alice, GetLessonCandidatesInput{CollectionID: "col_cap00000001"})
	if err != nil {
		t.Fatalf("GetLessonCandidates rem=0: %v", err)
	}
	if res.DailyNewFacetsRemaining == nil || *res.DailyNewFacetsRemaining != 0 || len(res.RecommendedBatch) != 0 {
		t.Fatalf("expected 0 remaining and empty batch, got %+v", res)
	}

	// Advance clock past next rollover (2026-12-21 04:00 UTC) -> cap resets to 3!
	now = time.Date(2026, 12, 21, 5, 0, 0, 0, time.UTC)
	res, err = svc.GetLessonCandidates(ctx, f.alice, GetLessonCandidatesInput{CollectionID: "col_cap00000001"})
	if err != nil {
		t.Fatalf("GetLessonCandidates after rollover: %v", err)
	}
	if res.DailyNewFacetsRemaining == nil || *res.DailyNewFacetsRemaining != 3 {
		t.Fatalf("after rollover DailyNewFacetsRemaining = %v, want 3", res.DailyNewFacetsRemaining)
	}
	if got := candidateIDs(res.RecommendedBatch); len(got) != 2 || got[0] != "rad_cap40000001" || got[1] != "rad_cap50000001" {
		t.Fatalf("after rollover batch = %v, want [rad_cap40000001 rad_cap50000001]", got)
	}
}

func TestLessonCandidatesGlobalPriorityDeduplicationAndDailyCapNullable(t *testing.T) {
	t.Parallel()
	f := newSRSFixture(t)
	ctx := t.Context()
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	svc := NewService(f.database, nil, WithClock(func() time.Time { return now }))

	kShared := f.seedKanji(t, seedKanjiSpec{pub: "kan_shared00001", char: "人", meaningEn: "person", on: "ジン"})
	kOnlyA := f.seedKanji(t, seedKanjiSpec{pub: "kan_onlya000001", char: "大", meaningEn: "big", on: "ダイ"})
	kOnlyB := f.seedKanji(t, seedKanjiSpec{pub: "kan_onlyb000001", char: "小", meaningEn: "small", on: "ショウ"})

	colA := f.seedRootCollection(t, f.alice, "col_prioa000001", "Deck A", "private", "en", []string{"en"})
	colB := f.seedRootCollection(t, f.alice, "col_priob000001", "Deck B", "private", "en", []string{"en"})
	f.addItem(t, colA, kOnlyA, 0, f.alice)
	f.addItem(t, colA, kShared, 1, f.alice)
	f.addItem(t, colB, kShared, 0, f.alice)
	f.addItem(t, colB, kOnlyB, 1, f.alice)

	p0, p1 := 0, 1
	limA, limB := 5, 10
	// Enroll B first (priority 1), then A (priority 0) -> A must win ordering & dedup.
	if _, err := svc.UpsertEnrollment(ctx, f.alice, "col_priob000001", UpsertEnrollmentInput{
		Status: EnrollmentActive, Priority: &p1, DailyNewFacetsLimit: &limB,
	}); err != nil {
		t.Fatalf("enroll B: %v", err)
	}
	if _, err := svc.UpsertEnrollment(ctx, f.alice, "col_prioa000001", UpsertEnrollmentInput{
		Status: EnrollmentActive, Priority: &p0, DailyNewFacetsLimit: &limA,
	}); err != nil {
		t.Fatalf("enroll A: %v", err)
	}

	res, err := svc.GetLessonCandidates(ctx, f.alice, GetLessonCandidatesInput{})
	if err != nil {
		t.Fatalf("GetLessonCandidates global: %v", err)
	}
	wantOrder := []string{"kan_onlya000001", "kan_shared00001", "kan_onlyb000001"}
	gotOrder := candidateIDs(res.RecommendedBatch)
	if len(gotOrder) != len(wantOrder) {
		t.Fatalf("global batch = %v, want %v", gotOrder, wantOrder)
	}
	for i := range wantOrder {
		if gotOrder[i] != wantOrder[i] {
			t.Fatalf("global batch[%d] = %s, want %s", i, gotOrder[i], wantOrder[i])
		}
	}
	if res.RecommendedBatch[1].OriginCollectionID != "col_prioa000001" || res.RecommendedBatch[1].OriginCollectionInternalID != colA {
		t.Fatalf("shared entry must keep highest-priority deck A origin, got %s", res.RecommendedBatch[1].OriginCollectionID)
	}
	if res.DailyNewFacetsRemaining == nil || *res.DailyNewFacetsRemaining != 15 {
		t.Fatalf("expected sum daily remaining 15 when all active decks capped, got %v", res.DailyNewFacetsRemaining)
	}

	// Make Deck B uncapped -> global DailyNewFacetsRemaining must become nil.
	if _, err := svc.PatchEnrollment(ctx, f.alice, "col_priob000001", PatchEnrollmentInput{
		DailyNewFacetsLimit: FieldPatch[int]{Set: true, Null: true},
	}); err != nil {
		t.Fatalf("uncap B: %v", err)
	}
	res, err = svc.GetLessonCandidates(ctx, f.alice, GetLessonCandidatesInput{})
	if err != nil {
		t.Fatalf("GetLessonCandidates uncapped: %v", err)
	}
	if res.DailyNewFacetsRemaining != nil {
		t.Fatalf("expected nil DailyNewFacetsRemaining when any active deck is uncapped, got %d", *res.DailyNewFacetsRemaining)
	}
}

func TestLessonCandidatesPrivateDeckConcealmentAndValidation(t *testing.T) {
	t.Parallel()
	f := newSRSFixture(t)
	ctx := t.Context()
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	svc := NewService(f.database, nil, WithClock(func() time.Time { return now }))

	colID := f.seedRootCollection(t, f.alice, "col_priv0000001", "Alice Private", "private", "en", []string{"en", "de"})
	k1 := f.seedKanji(t, seedKanjiSpec{pub: "kan_priv0000001", char: "月", meaningEn: "moon", meaningDe: "Mond", on: "ゲツ"})
	f.addItem(t, colID, k1, 0, f.alice)

	if _, err := svc.GetLessonCandidates(ctx, f.bob, GetLessonCandidatesInput{CollectionID: "col_priv0000001"}); !errors.Is(err, authz.ErrNotFound) {
		t.Fatalf("bob GetLessonCandidates private deck = %v, want authz.ErrNotFound", err)
	}

	smallBudget := 3
	if _, err := svc.GetLessonCandidates(ctx, f.alice, GetLessonCandidatesInput{FacetBudget: &smallBudget}); err == nil {
		t.Fatal("expected validation error for facetBudget=3")
	}
	if _, err := svc.GetLessonCandidates(ctx, f.alice, GetLessonCandidatesInput{Locale: "fr"}); err == nil {
		t.Fatal("expected validation error for locale=fr")
	}

	// Verify Display and locale-overridden PrimaryMeaning.
	res, err := svc.GetLessonCandidates(ctx, f.alice, GetLessonCandidatesInput{
		CollectionID: "col_priv0000001",
		Locale:       "de",
	})
	if err != nil {
		t.Fatalf("GetLessonCandidates de: %v", err)
	}
	if len(res.RecommendedBatch) != 1 {
		t.Fatalf("expected 1 candidate, got %+v", res.RecommendedBatch)
	}
	got := res.RecommendedBatch[0]
	if got.Display != "月" || got.PrimaryMeaning != "Mond" || got.OriginLocale != "de" || got.EntryKind != entryoverlay.EntryKindKanji {
		t.Fatalf("unexpected candidate metadata: %+v", got)
	}
}

func TestLessonCandidatesGlobalKeepsDivergentIdenticalGlyphRadicalFromLowerPriorityDeck(t *testing.T) {
	t.Parallel()
	f := newSRSFixture(t)
	ctx := t.Context()
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	svc := NewService(f.database, nil, WithClock(func() time.Time { return now }))

	// Both decks contain identical-glyph radical 木 and kanji 木; Deck A has no divergence
	// (so Layer 2 covers 木 in Deck A), while Deck B adds a deck synonym on radical 木.
	radTree := f.seedRadical(t, "rad_glbl2tree01", "glb-tree", "木", "tree", "")
	kanTree := f.seedKanji(t, seedKanjiSpec{pub: "kan_glbl2tree01", char: "木", meaningEn: "tree", on: "モク"})

	colA := f.seedRootCollection(t, f.alice, "col_glbl2a00001", "Deck A", "private", "en", []string{"en"})
	colB := f.seedRootCollection(t, f.alice, "col_glbl2b00001", "Deck B", "private", "en", []string{"en"})
	f.addItem(t, colA, radTree, 0, f.alice)
	f.addItem(t, colB, radTree, 0, f.alice)
	f.seedGraduatedCardWithStability(t, f.alice, kanTree, studycard.CardKanjiMeaning, "meaning", 5.0, now.Add(-time.Hour), &colA)

	if err := f.database.WriteQueries().InsertCollectionItemOverlaySynonym(ctx, sqlcgen.InsertCollectionItemOverlaySynonymParams{
		CollectionID: colB,
		EntryID:      radTree,
		Locale:       "en",
		SynonymNorm:  "timber",
		Synonym:      "timber",
		SortOrder:    0,
		CreatedAt:    now.Unix(),
	}); err != nil {
		t.Fatalf("insert deck B synonym: %v", err)
	}

	prioA, prioB := 1, 2
	if _, err := svc.UpsertEnrollment(ctx, f.alice, "col_glbl2a00001", UpsertEnrollmentInput{Status: EnrollmentActive, Priority: &prioA}); err != nil {
		t.Fatalf("enroll Deck A: %v", err)
	}
	if _, err := svc.UpsertEnrollment(ctx, f.alice, "col_glbl2b00001", UpsertEnrollmentInput{Status: EnrollmentActive, Priority: &prioB}); err != nil {
		t.Fatalf("enroll Deck B: %v", err)
	}

	res, err := svc.GetLessonCandidates(ctx, f.alice, GetLessonCandidatesInput{})
	if err != nil {
		t.Fatalf("GetLessonCandidates global: %v", err)
	}
	if len(res.RecommendedBatch) != 1 || res.RecommendedBatch[0].EntryID != "rad_glbl2tree01" {
		t.Fatalf("expected Deck B divergent radical in global batch, got %+v", res.RecommendedBatch)
	}
	if res.RecommendedBatch[0].OriginCollectionID != "col_glbl2b00001" {
		t.Fatalf("expected origin col_glbl2b00001, got %s", res.RecommendedBatch[0].OriginCollectionID)
	}
}
