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
	"github.com/vulpeculaconst/momiji/internal/fsrs"
	"github.com/vulpeculaconst/momiji/internal/studycard"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

func TestTriageLessons(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := newSRSFixture(t)
	now := time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC)
	svc := NewService(f.database, nil, WithClock(func() time.Time { return now }))

	k1 := f.seedKanji(t, seedKanjiSpec{
		pub:       "kan_tri_one0001",
		char:      "山",
		meaningEn: "mountain",
		on:        "サン",
		kun:       "やま",
		strokes:   []string{"M10,10 L10,90"},
	})
	k2 := f.seedKanji(t, seedKanjiSpec{
		pub:       "kan_tri_two0002",
		char:      "川",
		meaningEn: "river",
		on:        "セン",
		kun:       "かわ",
	})
	k3 := f.seedKanji(t, seedKanjiSpec{
		pub:       "kan_tri_three03",
		char:      "火",
		meaningEn: "fire",
		on:        "カ",
	})
	rad := f.seedRadical(t, "rad_tri_one0001", "tri-rad", "口", "mouth", "")

	colPub := "col_tri_deck001"
	colID := f.seedRootCollection(t, f.alice, colPub, "Triage Deck", "private", "en", []string{"en"})
	f.addItem(t, colID, k1, 0, f.alice)
	f.addItem(t, colID, k2, 1, f.alice)
	f.addItem(t, colID, rad, 2, f.alice)

	if _, err := svc.UpsertEnrollment(ctx, f.alice, colPub, UpsertEnrollmentInput{
		Status: EnrollmentActive,
	}); err != nil {
		t.Fatalf("UpsertEnrollment: %v", err)
	}

	// Private deck concealment for unauthorized user.
	if _, err := svc.TriageLessons(ctx, f.bob, TriageLessonsInput{
		CollectionID: colPub,
		Action:       TriageMarkKnown,
		Items:        []TriageItemInput{{EntryID: "kan_tri_one0001"}},
	}); !errors.Is(err, authz.ErrNotFound) {
		t.Fatalf("expected authz.ErrNotFound for bob on private deck, got %v", err)
	}

	// Entry-level mark_known + missing valid entry ID + duplicate entry in same batch.
	res, err := svc.TriageLessons(ctx, f.alice, TriageLessonsInput{
		CollectionID: colPub,
		Action:       TriageMarkKnown,
		Items: []TriageItemInput{
			{EntryID: "kan_tri_one0001"},
			{EntryID: "kan_tri_one0001"},
			{EntryID: "kan_missing0001"},
			{EntryID: "kan_tri_three03"}, // not in deck -> skipped missing
		},
	})
	if err != nil {
		t.Fatalf("TriageLessons mark_known: %v", err)
	}
	// k1 has 4 active facets: meaning, reading:on, reading:kun, writing.
	if res.UpdatedCount != 4 || res.SkippedGraduatedCount != 0 || res.SkippedMissingCount != 2 {
		t.Fatalf("unexpected triage result: %+v", res)
	}

	// Verify origin_collection_id and status on k1's facets.
	for _, fk := range []string{"meaning", "reading:on", "reading:kun", "writing"} {
		card, err := f.database.ReadQueries().GetOwnSRSCardByEntryFacet(ctx, sqlcgen.GetOwnSRSCardByEntryFacetParams{
			UserID:   f.alice.UserID.Int64(),
			EntryID:  k1,
			FacetKey: fk,
		})
		if err != nil {
			t.Fatalf("GetOwnSRSCardByEntryFacet(%s): %v", fk, err)
		}
		if CardStatus(card.Status) != CardKnown || !card.OriginCollectionID.Valid || card.OriginCollectionID.Int64 != colID {
			t.Fatalf("unexpected card state for %s: %+v", fk, card)
		}
	}

	// Facet-level suspend + canonical fallback when CollectionID omitted.
	res, err = svc.TriageLessons(ctx, f.alice, TriageLessonsInput{
		Action: TriageSuspend,
		Items: []TriageItemInput{
			{EntryID: "kan_tri_two0002", FacetKeys: []string{"reading:kun", "reading:kun"}},
			{EntryID: "kan_tri_three03"}, // canonical fallback
		},
	})
	if err != nil {
		t.Fatalf("TriageLessons suspend: %v", err)
	}
	// k2: 1 facet (reading:kun), k3: 2 facets (meaning, reading:on).
	if res.UpdatedCount != 3 || res.SkippedMissingCount != 0 {
		t.Fatalf("unexpected suspend triage result: %+v", res)
	}
	k3Meaning, err := f.database.ReadQueries().GetOwnSRSCardByEntryFacet(ctx, sqlcgen.GetOwnSRSCardByEntryFacetParams{
		UserID:   f.alice.UserID.Int64(),
		EntryID:  k3,
		FacetKey: "meaning",
	})
	if err != nil {
		t.Fatalf("GetOwnSRSCardByEntryFacet(k3 meaning): %v", err)
	}
	if CardStatus(k3Meaning.Status) != CardSuspended || k3Meaning.OriginCollectionID.Valid {
		t.Fatalf("expected k3 canonical fallback suspended with NULL origin, got %+v", k3Meaning)
	}
	k2Kun, err := f.database.ReadQueries().GetOwnSRSCardByEntryFacet(ctx, sqlcgen.GetOwnSRSCardByEntryFacetParams{
		UserID:   f.alice.UserID.Int64(),
		EntryID:  k2,
		FacetKey: "reading:kun",
	})
	if err != nil {
		t.Fatalf("GetOwnSRSCardByEntryFacet(k2 kun): %v", err)
	}
	if CardStatus(k2Kun.Status) != CardSuspended {
		t.Fatalf("expected k2 reading:kun suspended, got %s", k2Kun.Status)
	}

	// Invalid facet key for entry kind must fail validation.
	var vErr *ValidationError
	if _, err := svc.TriageLessons(ctx, f.alice, TriageLessonsInput{
		Action: TriageSuspend,
		Items:  []TriageItemInput{{EntryID: "rad_tri_one0001", FacetKeys: []string{"writing"}}},
	}); !errors.As(err, &vErr) {
		t.Fatalf("expected ValidationError for radical writing facet, got %v", err)
	}

	// Graduated card protection: IncludeGraduated=false preserves graduated card.
	gradAt := now.Add(-24 * time.Hour)
	dueAt := now.Add(48 * time.Hour)
	f.seedGraduatedCard(t, f.alice, k2, studycard.CardKanjiMeaning, "meaning", "review", dueAt, gradAt, nil, &colID)

	res, err = svc.TriageLessons(ctx, f.alice, TriageLessonsInput{
		CollectionID:     colPub,
		Action:           TriageSuspend,
		IncludeGraduated: false,
		Items:            []TriageItemInput{{EntryID: "kan_tri_two0002", FacetKeys: []string{"meaning", "reading:on"}}},
	})
	if err != nil {
		t.Fatalf("TriageLessons protect graduated: %v", err)
	}
	if res.UpdatedCount != 1 || res.SkippedGraduatedCount != 1 {
		t.Fatalf("expected 1 updated + 1 skipped graduated, got %+v", res)
	}
	k2Meaning, err := f.database.ReadQueries().GetOwnSRSCardByEntryFacet(ctx, sqlcgen.GetOwnSRSCardByEntryFacetParams{
		UserID:   f.alice.UserID.Int64(),
		EntryID:  k2,
		FacetKey: "meaning",
	})
	if err != nil {
		t.Fatalf("GetOwnSRSCardByEntryFacet(k2 meaning): %v", err)
	}
	if CardStatus(k2Meaning.Status) != CardActive || k2Meaning.Stability != 2.5 || k2Meaning.Reps != 1 {
		t.Fatalf("graduated card should be preserved, got %+v", k2Meaning)
	}

	// IncludeGraduated=true updates status while preserving FSRS state.
	res, err = svc.TriageLessons(ctx, f.alice, TriageLessonsInput{
		CollectionID:     colPub,
		Action:           TriageSuspend,
		IncludeGraduated: true,
		Items:            []TriageItemInput{{EntryID: "kan_tri_two0002", FacetKeys: []string{"meaning"}}},
	})
	if err != nil {
		t.Fatalf("TriageLessons include graduated: %v", err)
	}
	if res.UpdatedCount != 1 || res.SkippedGraduatedCount != 0 {
		t.Fatalf("expected 1 updated with includeGraduated=true, got %+v", res)
	}
	k2Meaning, err = f.database.ReadQueries().GetOwnSRSCardByEntryFacet(ctx, sqlcgen.GetOwnSRSCardByEntryFacetParams{
		UserID:   f.alice.UserID.Int64(),
		EntryID:  k2,
		FacetKey: "meaning",
	})
	if err != nil {
		t.Fatalf("GetOwnSRSCardByEntryFacet(k2 meaning after): %v", err)
	}
	if CardStatus(k2Meaning.Status) != CardSuspended || k2Meaning.Stability != 2.5 || k2Meaning.Difficulty != 5.0 || k2Meaning.Reps != 1 || !k2Meaning.GraduatedAt.Valid {
		t.Fatalf("expected suspended with preserved FSRS state, got %+v", k2Meaning)
	}
}

func TestLessonIntroEnrichmentAndUserOverlays(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := newSRSFixture(t)
	now := time.Date(2026, 5, 2, 12, 0, 0, 0, time.UTC)
	svc := NewService(f.database, nil, WithClock(func() time.Time { return now }))
	wq := f.database.WriteQueries()

	// Disable kanji_writing so we verify StrokePaths still populate on Kanji Intro!
	if _, err := svc.UpdateSettings(ctx, f.alice, UpdateSettingsInput{
		EnabledCardTypes: []studycard.CardType{
			studycard.CardKanjiMeaning,
			studycard.CardKanjiReading,
			studycard.CardVocabMeaning,
			studycard.CardVocabReading,
		},
		HasEnabledCardTypes: true,
	}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}

	kEat := f.seedKanji(t, seedKanjiSpec{
		pub:       "kan_eat00000001",
		char:      "食",
		meaningEn: "eat",
		on:        "ショク",
		kun:       "た",
		kunOkuri:  "べる",
		strokes:   []string{"M10,10 L50,50", "M50,10 L90,50"},
	})
	kThing := f.seedKanji(t, seedKanjiSpec{
		pub:       "kan_thing000001",
		char:      "物",
		meaningEn: "thing",
		on:        "ブツ",
		kun:       "もの",
	})
	vFood := f.seedVocab(t, seedVocabSpec{
		pub:         "voc_tabemono001",
		displayForm: "食べ物",
		reading:     "たべもの",
		glossEn:     "food",
	})

	// Seed vocab_forms, furigana, and vocab_kanji_readings (including one non-primary pair row to verify filtering).
	form, err := wq.InsertVocabForm(ctx, sqlcgen.InsertVocabFormParams{
		VocabID:      vFood,
		Form:         "食べ物",
		IsPrimary:    1,
		IsCommon:     1,
		InfoTags:     "[]",
		PriorityTags: "[]",
		SortOrder:    0,
	})
	if err != nil {
		t.Fatalf("InsertVocabForm: %v", err)
	}
	readings, err := wq.ListVocabReadingsByVocabIDs(ctx, []int64{vFood})
	if err != nil || len(readings) == 0 {
		t.Fatalf("ListVocabReadingsByVocabIDs: %v len=%d", err, len(readings))
	}
	readingID := readings[0].ID
	if err := wq.UpsertVocabFurigana(ctx, sqlcgen.UpsertVocabFuriganaParams{
		VocabID:      vFood,
		FormID:       form.ID,
		ReadingID:    readingID,
		SegmentsJson: `[{"ruby":"食","rt":"た"},{"ruby":"べ"},{"ruby":"物","rt":"もの"}]`,
		Source:       "jmdict_furigana",
		IsIrregular:  0,
	}); err != nil {
		t.Fatalf("UpsertVocabFurigana: %v", err)
	}
	// Primary pair: 食 -> た/べる (matches active deck reading た/べる -> ReusedFromKanji = true)
	if err := wq.InsertVocabKanjiReading(ctx, sqlcgen.InsertVocabKanjiReadingParams{
		VocabID:       vFood,
		FormID:        form.ID,
		ReadingID:     readingID,
		KanjiID:       kEat,
		CharIndex:     0,
		ReadingKana:   "た",
		ReadingNorm:   "た",
		Okurigana:     "べる",
		ReadingType:   sql.NullString{String: "kun", Valid: true},
		IsIrregular:   0,
		InPrimaryPair: 1,
		Source:        "jmdict_furigana",
	}); err != nil {
		t.Fatalf("InsertVocabKanjiReading(kEat): %v", err)
	}
	// Primary pair: 物 -> もの (canonical primary kun reading on kThing which is NOT in deck -> ReusedFromKanji = true)
	if err := wq.InsertVocabKanjiReading(ctx, sqlcgen.InsertVocabKanjiReadingParams{
		VocabID:       vFood,
		FormID:        form.ID,
		ReadingID:     readingID,
		KanjiID:       kThing,
		CharIndex:     2,
		ReadingKana:   "もの",
		ReadingNorm:   "もの",
		Okurigana:     "",
		ReadingType:   sql.NullString{String: "kun", Valid: true},
		IsIrregular:   0,
		InPrimaryPair: 1,
		Source:        "jmdict_furigana",
	}); err != nil {
		t.Fatalf("InsertVocabKanjiReading(kThing): %v", err)
	}
	// Non-primary pair row (distinct reading_id + furigana row) MUST be filtered out.
	altReading, err := wq.InsertVocabReading(ctx, sqlcgen.InsertVocabReadingParams{
		VocabID:      vFood,
		Reading:      "じきもの",
		IsPrimary:    0,
		IsCommon:     0,
		InfoTags:     "[]",
		PriorityTags: "[]",
		SortOrder:    1,
	})
	if err != nil {
		t.Fatalf("InsertVocabReading(alt): %v", err)
	}
	if err := wq.UpsertVocabFurigana(ctx, sqlcgen.UpsertVocabFuriganaParams{
		VocabID:      vFood,
		FormID:       form.ID,
		ReadingID:    altReading.ID,
		SegmentsJson: `[{"ruby":"食","rt":"じき"},{"ruby":"物","rt":"もの"}]`,
		Source:       "heuristic",
		IsIrregular:  1,
	}); err != nil {
		t.Fatalf("UpsertVocabFurigana(alt): %v", err)
	}
	if err := wq.InsertVocabKanjiReading(ctx, sqlcgen.InsertVocabKanjiReadingParams{
		VocabID:       vFood,
		FormID:        form.ID,
		ReadingID:     altReading.ID,
		KanjiID:       kEat,
		CharIndex:     0,
		ReadingKana:   "じき",
		ReadingNorm:   "じき",
		Okurigana:     "",
		ReadingType:   sql.NullString{String: "on", Valid: true},
		IsIrregular:   1,
		InPrimaryPair: 0,
		Source:        "heuristic",
	}); err != nil {
		t.Fatalf("InsertVocabKanjiReading(non-primary): %v", err)
	}

	colPub := "col_intro000001"
	colID := f.seedRootCollection(t, f.alice, colPub, "Intro Deck", "private", "en", []string{"en"})
	f.addItem(t, colID, kEat, 0, f.alice)
	// Attach vFood to kEat via parent_entry_id + parent_role='vocab'.
	if _, err := wq.InsertCollectionItem(ctx, sqlcgen.InsertCollectionItemParams{
		CollectionID:         colID,
		EntryID:              vFood,
		ParentEntryID:        sql.NullInt64{Int64: kEat, Valid: true},
		ParentRole:           sql.NullString{String: "vocab", Valid: true},
		SortOrder:            1,
		Note:                 "",
		ReadingSelectionMode: "all_except_hidden",
		AddedByUserID:        sql.NullInt64{Int64: f.alice.UserID.Int64(), Valid: true},
		CreatedAt:            now.Unix(),
		UpdatedAt:            now.Unix(),
	}); err != nil {
		t.Fatalf("InsertCollectionItem(vFood attached): %v", err)
	}

	// Verify deck-selected kanji readings are untouched even if vocab_kanji_readings only uses kun.
	sess, err := svc.CreateLessonSession(ctx, f.alice, CreateLessonSessionInput{
		CollectionID: colPub,
		EntryIDs:     []string{"kan_eat00000001", "voc_tabemono001"},
	})
	if err != nil {
		t.Fatalf("CreateLessonSession: %v", err)
	}
	if len(sess.IntroEntries) != 2 {
		t.Fatalf("expected 2 intro entries, got %d", len(sess.IntroEntries))
	}

	// Verify TargetFacets are deterministically ordered and reflect only active unlearned facets.
	wantKanjiFacets := []LessonTargetFacet{
		{CardType: studycard.CardKanjiMeaning, FacetKey: "meaning"},
		{CardType: studycard.CardKanjiReading, FacetKey: "reading:kun"},
		{CardType: studycard.CardKanjiReading, FacetKey: "reading:on"},
	}
	if !slices.Equal(sess.IntroEntries[0].TargetFacets, wantKanjiFacets) {
		t.Fatalf("kanji TargetFacets = %+v, want %+v", sess.IntroEntries[0].TargetFacets, wantKanjiFacets)
	}
	wantVocabFacets := []LessonTargetFacet{
		{CardType: studycard.CardVocabMeaning, FacetKey: "meaning"},
		{CardType: studycard.CardVocabReading, FacetKey: "reading:vocab"},
	}
	if !slices.Equal(sess.IntroEntries[1].TargetFacets, wantVocabFacets) {
		t.Fatalf("vocab TargetFacets = %+v, want %+v", sess.IntroEntries[1].TargetFacets, wantVocabFacets)
	}

	kp, ok := sess.IntroEntries[0].Payload.(KanjiIntroPayload)
	if !ok {
		t.Fatalf("expected KanjiIntroPayload, got %T", sess.IntroEntries[0].Payload)
	}
	if len(kp.StrokePaths) != 2 {
		t.Fatalf("expected 2 stroke paths even when kanji_writing disabled, got %d", len(kp.StrokePaths))
	}
	if len(kp.Readings) != 2 || kp.Readings[0].Reading != "ショク" || kp.Readings[1].Reading != "た" {
		t.Fatalf("expected on then kun readings preserved untouched, got %+v", kp.Readings)
	}
	if len(kp.AttachedVocab) != 1 || kp.AttachedVocab[0].DisplayForm != "食べ物" || kp.AttachedVocab[0].PrimaryMeaning != "food" {
		t.Fatalf("unexpected attached vocab: %+v", kp.AttachedVocab)
	}
	if len(kp.AttachedVocab[0].Readings) != 1 || !kp.AttachedVocab[0].Readings[0].ReusedFromKanji {
		t.Fatalf("expected attached vocab reading hint reused=true, got %+v", kp.AttachedVocab[0].Readings)
	}

	vp, ok := sess.IntroEntries[1].Payload.(VocabIntroPayload)
	if !ok {
		t.Fatalf("expected VocabIntroPayload, got %T", sess.IntroEntries[1].Payload)
	}
	if len(vp.KanjiReadingHints) != 2 {
		t.Fatalf("expected 2 primary-pair kanji reading hints (filtering out non-primary), got %+v", vp.KanjiReadingHints)
	}
	if !vp.KanjiReadingHints[0].ReusedFromKanji || !vp.KanjiReadingHints[1].ReusedFromKanji {
		t.Fatalf("expected both hints reused=true, got %+v", vp.KanjiReadingHints)
	}

	// Hide 食's kun reading in the deck overlay and create a new session: ReusedFromKanji MUST flip to false!
	if _, err := wq.UpdateCollectionItemOverlay(ctx, sqlcgen.UpdateCollectionItemOverlayParams{
		Note:                 "",
		ReadingSelectionMode: "selected_only",
		UpdatedAt:            now.Unix(),
		CollectionID:         colID,
		EntryID:              kEat,
	}); err != nil {
		t.Fatalf("UpdateCollectionItemOverlay: %v", err)
	}
	if err := wq.InsertCollectionItemOverlayReadingRule(ctx, sqlcgen.InsertCollectionItemOverlayReadingRuleParams{
		CollectionID: colID,
		EntryID:      kEat,
		ReadingType:  "on",
		Reading:      "ショク",
		Okurigana:    "",
		CreatedAt:    now.Unix(),
	}); err != nil {
		t.Fatalf("InsertCollectionItemOverlayReadingRule: %v", err)
	}

	sess2, err := svc.CreateLessonSession(ctx, f.alice, CreateLessonSessionInput{
		CollectionID: colPub,
		EntryIDs:     []string{"kan_eat00000001", "voc_tabemono001"},
	})
	if err != nil {
		t.Fatalf("CreateLessonSession(sess2): %v", err)
	}
	vp2 := sess2.IntroEntries[1].Payload.(VocabIntroPayload)
	if vp2.KanjiReadingHints[0].ReusedFromKanji {
		t.Fatalf("expected 食 hint reused=false when deck overlay selected only 'on', got %+v", vp2.KanjiReadingHints[0])
	}
	if !vp2.KanjiReadingHints[1].ReusedFromKanji {
		t.Fatalf("expected 物 hint still reused=true via canonical primary fallback, got %+v", vp2.KanjiReadingHints[1])
	}

	// Add live user_overlays AFTER session creation and verify live hydration on BOTH intro and quiz cards!
	mmDoc, err := richtext.FromPlainText("My eat mnemonic", richtext.LimitsNote)
	if err != nil {
		t.Fatalf("FromPlainText(mm): %v", err)
	}
	rmDoc, err := richtext.FromPlainText("My shock reading mnemonic", richtext.LimitsNote)
	if err != nil {
		t.Fatalf("FromPlainText(rm): %v", err)
	}
	if _, err := wq.UpsertOwnOverlay(ctx, sqlcgen.UpsertOwnOverlayParams{
		UserID:               f.alice.UserID.Int64(),
		EntryID:              kEat,
		MeaningMnemonic:      mmDoc.MarshalCanonical(),
		ReadingMnemonic:      rmDoc.MarshalCanonical(),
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
		EntryID:     kEat,
		Synonym:     "consume",
		SynonymNorm: entryoverlay.NormalizeKey("consume"),
		SortOrder:   0,
		CreatedAt:   now.Unix(),
	}); err != nil {
		t.Fatalf("InsertOwnOverlaySynonym: %v", err)
	}

	fetched, err := svc.GetLessonSession(ctx, f.alice, sess2.ID)
	if err != nil {
		t.Fatalf("GetLessonSession: %v", err)
	}
	fetchedKP := fetched.IntroEntries[0].Payload.(KanjiIntroPayload)
	if len(fetchedKP.UserSynonyms) != 1 || fetchedKP.UserSynonyms[0] != "consume" {
		t.Fatalf("expected live user synonym on kanji intro, got %+v", fetchedKP.UserSynonyms)
	}
	if fetchedKP.UserMeaningMnemonic == nil || fetchedKP.UserReadingMnemonic == nil {
		t.Fatalf("expected live user mnemonics on kanji intro, got mm=%v rm=%v", fetchedKP.UserMeaningMnemonic, fetchedKP.UserReadingMnemonic)
	}

	// Verify quiz card for kEat also hydrated live user overlay.
	foundHydratedQuiz := false
	allQuiz := append([]LessonCard{}, fetched.UpcomingCards...)
	if fetched.CurrentCard != nil {
		allQuiz = append(allQuiz, *fetched.CurrentCard)
	}
	for _, qc := range allQuiz {
		if qc.CardType == studycard.CardKanjiMeaning && qc.EntryID == "kan_eat00000001" {
			km := qc.Payload.(studycard.KanjiMeaningPayload)
			if len(km.UserSynonyms) == 1 && km.UserSynonyms[0] == "consume" && km.UserMeaningMnemonic != nil {
				foundHydratedQuiz = true
			}
		}
	}
	if !foundHydratedQuiz {
		t.Fatalf("expected hydrated user overlay on kanji_meaning quiz card")
	}

	// Verify intro_payload_json itself was NOT mutated with personal overlay data.
	entryRows, err := f.database.ReadQueries().ListOwnSRSLessonSessionEntries(ctx, sqlcgen.ListOwnSRSLessonSessionEntriesParams{
		SessionID: func() int64 {
			s, err := f.database.ReadQueries().GetOwnSRSLessonSessionByPublicID(ctx, sqlcgen.GetOwnSRSLessonSessionByPublicIDParams{
				UserID:   f.alice.UserID.Int64(),
				PublicID: sess2.ID,
			})
			if err != nil {
				t.Fatalf("GetOwnSRSLessonSessionByPublicID: %v", err)
			}
			return s.ID
		}(),
		UserID: f.alice.UserID.Int64(),
	})
	if err != nil {
		t.Fatalf("ListOwnSRSLessonSessionEntries: %v", err)
	}
	decodedSnap, err := decodeIntroPayload(entryoverlay.EntryKindKanji, PayloadVersionV1, []byte(entryRows[0].IntroPayloadJson))
	if err != nil {
		t.Fatalf("decodeIntroPayload: %v", err)
	}
	snapKP := decodedSnap.(KanjiIntroPayload)
	if len(snapKP.UserSynonyms) != 0 || snapKP.UserMeaningMnemonic != nil || snapKP.UserReadingMnemonic != nil {
		t.Fatalf("persisted intro snapshot must not contain user overlays, got %+v", snapKP)
	}
}

func TestLessonSessionCreationAndInterleaving(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := newSRSFixture(t)
	now := time.Date(2026, 5, 3, 9, 0, 0, 0, time.UTC)
	svc := NewService(f.database, nil, WithClock(func() time.Time { return now }))

	// Mutually exclusive facetBudget + entryIds must be rejected.
	budget := 8
	var vErr *ValidationError
	if _, err := svc.CreateLessonSession(ctx, f.alice, CreateLessonSessionInput{
		FacetBudget: &budget,
		EntryIDs:    []string{"kan_cre_one0001"},
	}); !errors.As(err, &vErr) {
		t.Fatalf("expected ValidationError for mutually exclusive facetBudget+entryIds, got %v", err)
	}

	rad := f.seedRadical(t, "rad_cre_tree001", "cre-tree", "木", "tree", "")
	kForest := f.seedKanji(t, seedKanjiSpec{
		pub:       "kan_cre_for0001",
		char:      "林",
		meaningEn: "grove",
		on:        "リン",
		kun:       "はやし",
		strokes:   []string{"M0,0 L1,1"},
	})
	if err := f.database.WriteQueries().InsertKanjiComponent(ctx, sqlcgen.InsertKanjiComponentParams{
		KanjiID:     kForest,
		ComponentID: rad,
		Role:        "semantic",
		SortOrder:   0,
	}); err != nil {
		t.Fatalf("InsertKanjiComponent: %v", err)
	}

	colPub := "col_cre_deck001"
	colID := f.seedRootCollection(t, f.alice, colPub, "Creation Deck", "private", "en", []string{"en"})
	f.addItem(t, colID, rad, 0, f.alice)
	f.addItem(t, colID, kForest, 1, f.alice)

	// Mark kForest's reading:on already known so only meaning, reading:kun, writing should appear in quiz!
	f.seedTriageCard(t, f.alice, kForest, studycard.CardKanjiReading, "reading:on", CardKnown)

	if _, err := svc.UpsertEnrollment(ctx, f.alice, colPub, UpsertEnrollmentInput{Status: EnrollmentActive}); err != nil {
		t.Fatalf("UpsertEnrollment: %v", err)
	}

	// Auto-batch skips locked kForest; picker mode bypasses prereq lock!
	autoSess, err := svc.CreateLessonSession(ctx, f.alice, CreateLessonSessionInput{
		CollectionID: colPub,
	})
	if err != nil {
		t.Fatalf("CreateLessonSession(auto): %v", err)
	}
	if len(autoSess.IntroEntries) != 1 || autoSess.IntroEntries[0].EntryID != "rad_cre_tree001" {
		t.Fatalf("expected auto-batch to pick unlocked radical only, got %+v", autoSess.IntroEntries)
	}

	pickerSess, err := svc.CreateLessonSession(ctx, f.alice, CreateLessonSessionInput{
		CollectionID: colPub,
		EntryIDs:     []string{"kan_cre_for0001", "rad_cre_tree001"},
	})
	if err != nil {
		t.Fatalf("CreateLessonSession(picker): %v", err)
	}
	if len(pickerSess.IntroEntries) != 2 || pickerSess.IntroEntries[0].EntryID != "kan_cre_for0001" {
		t.Fatalf("expected picker to include locked kForest first, got %+v", pickerSess.IntroEntries)
	}

	// Verify only unlearned active facets exist (reading:on excluded!).
	sessRow, err := f.database.ReadQueries().GetOwnSRSLessonSessionByPublicID(ctx, sqlcgen.GetOwnSRSLessonSessionByPublicIDParams{
		UserID:   f.alice.UserID.Int64(),
		PublicID: pickerSess.ID,
	})
	if err != nil {
		t.Fatalf("GetOwnSRSLessonSessionByPublicID: %v", err)
	}
	cardRows, err := f.database.ReadQueries().ListOwnSRSLessonSessionCards(ctx, sqlcgen.ListOwnSRSLessonSessionCardsParams{
		SessionID: sessRow.ID,
		UserID:    f.alice.UserID.Int64(),
	})
	if err != nil {
		t.Fatalf("ListOwnSRSLessonSessionCards: %v", err)
	}
	// kForest: meaning, reading:kun, writing (3) + rad: name (1) = 4 cards.
	if len(cardRows) != 4 {
		t.Fatalf("expected 4 unlearned quiz cards, got %d", len(cardRows))
	}
	for _, cr := range cardRows {
		if cr.EntryPublicID == "kan_cre_for0001" && cr.FacetKey == "reading:on" {
			t.Fatalf("already-known facet reading:on must not be quizzed")
		}
	}

	// Verify strict interleaving across 6 entries (crossing windowSize=5!).
	col2Pub := "col_interleave1"
	col2ID := f.seedRootCollection(t, f.alice, col2Pub, "Interleave Deck", "private", "en", []string{"en"})
	entryPubs := make([]string, 0, 6)
	for i := range 6 {
		pub := "kan_intlv00000" + string(rune('a'+i))
		char := string(rune('一' + i))
		kid := f.seedKanji(t, seedKanjiSpec{
			pub:       pub,
			char:      char,
			meaningEn: "num",
			on:        "イチ",
			kun:       "ひと",
			strokes:   []string{"M0,0 L1,1"},
		})
		f.addItem(t, col2ID, kid, int64(i), f.alice)
		entryPubs = append(entryPubs, pub)
	}
	interSess, err := svc.CreateLessonSession(ctx, f.alice, CreateLessonSessionInput{
		CollectionID: col2Pub,
		EntryIDs:     entryPubs,
	})
	if err != nil {
		t.Fatalf("CreateLessonSession(interleave): %v", err)
	}
	intRow, err := f.database.ReadQueries().GetOwnSRSLessonSessionByPublicID(ctx, sqlcgen.GetOwnSRSLessonSessionByPublicIDParams{
		UserID:   f.alice.UserID.Int64(),
		PublicID: interSess.ID,
	})
	if err != nil {
		t.Fatalf("GetOwnSRSLessonSessionByPublicID(inter): %v", err)
	}
	intCards, err := f.database.ReadQueries().ListOwnSRSLessonSessionCards(ctx, sqlcgen.ListOwnSRSLessonSessionCardsParams{
		SessionID: intRow.ID,
		UserID:    f.alice.UserID.Int64(),
	})
	if err != nil {
		t.Fatalf("ListOwnSRSLessonSessionCards(inter): %v", err)
	}
	for i := 1; i < len(intCards); i++ {
		if intCards[i].EntryPublicID == intCards[i-1].EntryPublicID {
			t.Fatalf("adjacent cards %d and %d share entry %s", i-1, i, intCards[i].EntryPublicID)
		}
	}
}

func TestLessonSessionLifecycle(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := newSRSFixture(t)
	now := time.Date(2026, 5, 4, 8, 0, 0, 0, time.UTC)
	svc := NewService(f.database, nil, WithClock(func() time.Time { return now }))

	k1 := f.seedKanji(t, seedKanjiSpec{pub: "kan_lif_one0001", char: "日", meaningEn: "sun", on: "ニチ"})
	k2 := f.seedKanji(t, seedKanjiSpec{pub: "kan_lif_two0002", char: "月", meaningEn: "moon", on: "ゲツ"})

	colPub := "col_lif_deck001"
	colID := f.seedRootCollection(t, f.alice, colPub, "Lifecycle Deck", "private", "en", []string{"en"})
	f.addItem(t, colID, k1, 0, f.alice)
	f.addItem(t, colID, k2, 1, f.alice)
	f.addMember(t, colID, f.viewer, "viewer")

	sess, err := svc.CreateLessonSession(ctx, f.viewer, CreateLessonSessionInput{
		CollectionID: colPub,
		EntryIDs:     []string{"kan_lif_one0001", "kan_lif_two0002"},
	})
	if err != nil {
		t.Fatalf("CreateLessonSession: %v", err)
	}
	if sess.Phase != LessonPhaseIntro || sess.IntroIndex != 0 || sess.EntryCount != 2 {
		t.Fatalf("unexpected initial session: %+v", sess.LessonSessionSummary)
	}

	// introIndex bounds validation.
	neg := -1
	tooHigh := 2
	var vErr *ValidationError
	if _, err := svc.UpdateLessonSession(ctx, f.viewer, sess.ID, UpdateLessonSessionInput{IntroIndex: &neg}); !errors.As(err, &vErr) {
		t.Fatalf("expected ValidationError for introIndex=-1, got %v", err)
	}
	if _, err := svc.UpdateLessonSession(ctx, f.viewer, sess.ID, UpdateLessonSessionInput{IntroIndex: &tooHigh}); !errors.As(err, &vErr) {
		t.Fatalf("expected ValidationError for introIndex=2, got %v", err)
	}

	// Valid update slides expires_at.
	now = now.Add(2 * time.Hour)
	idx := 1
	flip := LessonModalityFlip
	updated, err := svc.UpdateLessonSession(ctx, f.viewer, sess.ID, UpdateLessonSessionInput{
		IntroIndex: &idx,
		Settings:   &UpdateLessonSettingsInput{Modality: &flip},
	})
	if err != nil {
		t.Fatalf("UpdateLessonSession: %v", err)
	}
	if updated.IntroIndex != 1 || updated.Settings.Modality != LessonModalityFlip || !updated.ExpiresAt.After(sess.ExpiresAt) {
		t.Fatalf("unexpected updated session: %+v", updated.LessonSessionSummary)
	}

	// StartLessonQuiz before recording card result; repeat is idempotent.
	if _, err := svc.RecordLessonCardResult(ctx, f.viewer, sess.ID, sess.CurrentCard.ID, RecordLessonCardResultInput{
		Outcome: LessonOutcomeCorrect,
	}); !errors.Is(err, ErrLessonQuizNotStarted) {
		t.Fatalf("expected ErrLessonQuizNotStarted, got %v", err)
	}

	q1, err := svc.StartLessonQuiz(ctx, f.viewer, sess.ID)
	if err != nil || q1.Phase != LessonPhaseQuiz {
		t.Fatalf("StartLessonQuiz: err=%v phase=%s", err, q1.Phase)
	}
	q2, err := svc.StartLessonQuiz(ctx, f.viewer, sess.ID)
	if err != nil || q2.Phase != LessonPhaseQuiz {
		t.Fatalf("StartLessonQuiz idempotent repeat: err=%v phase=%s", err, q2.Phase)
	}

	// Revoked deck access conceals session with ErrLessonSessionNotFound and omits from list.
	f.removeMember(t, colID, f.viewer)
	if _, err := svc.GetLessonSession(ctx, f.viewer, sess.ID); !errors.Is(err, ErrLessonSessionNotFound) {
		t.Fatalf("expected ErrLessonSessionNotFound after deck revoke, got %v", err)
	}
	listAfterRevoke, totalAfterRevoke, err := svc.ListLessonSessions(ctx, f.viewer, ListLessonSessionsInput{})
	if err != nil {
		t.Fatalf("ListLessonSessions: %v", err)
	}
	if len(listAfterRevoke) != 0 || totalAfterRevoke != 0 {
		t.Fatalf("expected revoked session omitted from list, got len=%d total=%d", len(listAfterRevoke), totalAfterRevoke)
	}
	f.addMember(t, colID, f.viewer, "viewer")

	// Abandon mutates zero srs_cards and rejects subsequent start-quiz.
	abandoned, err := svc.AbandonLessonSession(ctx, f.viewer, sess.ID)
	if err != nil || abandoned.Status != LessonSessionAbandoned {
		t.Fatalf("AbandonLessonSession: err=%v status=%s", err, abandoned.Status)
	}
	if _, err := svc.StartLessonQuiz(ctx, f.viewer, sess.ID); !errors.Is(err, ErrLessonSessionNotActive) {
		t.Fatalf("expected ErrLessonSessionNotActive on abandoned session, got %v", err)
	}
	cardCount, err := f.database.ReadQueries().CountOwnSRSCards(ctx, sqlcgen.CountOwnSRSCardsParams{
		UserID: f.viewer.UserID.Int64(),
	})
	if err != nil || cardCount != 0 {
		t.Fatalf("expected 0 srs_cards after abandon, got %d (err=%v)", cardCount, err)
	}

	// Delete cascades entries and cards.
	if err := svc.DeleteLessonSession(ctx, f.viewer, sess.ID); err != nil {
		t.Fatalf("DeleteLessonSession: %v", err)
	}
	if _, err := svc.GetLessonSession(ctx, f.viewer, sess.ID); !errors.Is(err, ErrLessonSessionNotFound) {
		t.Fatalf("expected ErrLessonSessionNotFound after delete, got %v", err)
	}

	// PruneExpiredLessonSessions deletes expired sessions.
	expSess, err := svc.CreateLessonSession(ctx, f.alice, CreateLessonSessionInput{
		CollectionID: colPub,
		EntryIDs:     []string{"kan_lif_one0001"},
	})
	if err != nil {
		t.Fatalf("CreateLessonSession(exp): %v", err)
	}
	now = now.Add(LessonActiveIdleTTL + time.Minute)
	pruned, err := svc.PruneExpiredLessonSessions(ctx)
	if err != nil || pruned != 1 {
		t.Fatalf("expected 1 pruned expired lesson session, got %d (err=%v)", pruned, err)
	}
	if _, err := svc.GetLessonSession(ctx, f.alice, expSess.ID); !errors.Is(err, ErrLessonSessionNotFound) {
		t.Fatalf("expected ErrLessonSessionNotFound after prune, got %v", err)
	}
}

func TestLessonQuizRetryGraduationAndIdempotency(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := newSRSFixture(t)
	now := time.Date(2026, 5, 5, 14, 0, 0, 0, time.UTC)
	svc := NewService(f.database, nil, WithClock(func() time.Time { return now }))

	k1 := f.seedKanji(t, seedKanjiSpec{pub: "kan_grd_one0001", char: "水", meaningEn: "water", on: "スイ"})
	k2 := f.seedKanji(t, seedKanjiSpec{pub: "kan_grd_two0002", char: "土", meaningEn: "earth", on: "ド"})
	colPub := "col_grd_deck001"
	colID := f.seedRootCollection(t, f.alice, colPub, "Grad Deck", "private", "en", []string{"en"})
	f.addItem(t, colID, k1, 0, f.alice)
	f.addItem(t, colID, k2, 1, f.alice)

	// Case 1: learning_step_minutes = 15 (default) + retry-until-pass + concurrent triage + attemptKey replay.
	sess, err := svc.CreateLessonSession(ctx, f.alice, CreateLessonSessionInput{
		CollectionID: colPub,
		EntryIDs:     []string{"kan_grd_one0001", "kan_grd_two0002"},
	})
	if err != nil {
		t.Fatalf("CreateLessonSession: %v", err)
	}
	sess, err = svc.StartLessonQuiz(ctx, f.alice, sess.ID)
	if err != nil {
		t.Fatalf("StartLessonQuiz: %v", err)
	}
	if sess.Progress.TotalCards != 4 {
		t.Fatalf("expected 4 quiz cards, got %d", sess.Progress.TotalCards)
	}

	// Non-current card check.
	if _, err := svc.RecordLessonCardResult(ctx, f.alice, sess.ID, sess.UpcomingCards[0].ID, RecordLessonCardResultInput{
		Outcome: LessonOutcomeCorrect,
	}); !errors.Is(err, ErrLessonCardNotCurrent) {
		t.Fatalf("expected ErrLessonCardNotCurrent, got %v", err)
	}

	// Miss the first card -> it must be re-inserted at offset 3 (tail of 4-card queue!).
	missedCardID := sess.CurrentCard.ID
	sess, err = svc.RecordLessonCardResult(ctx, f.alice, sess.ID, missedCardID, RecordLessonCardResultInput{
		Outcome:    LessonOutcomeIncorrect,
		AttemptKey: "miss-1",
	})
	if err != nil {
		t.Fatalf("RecordLessonCardResult(incorrect): %v", err)
	}
	if sess.CurrentCard.ID == missedCardID || sess.UpcomingCards[2].ID != missedCardID {
		t.Fatalf("expected missed card %s reinserted at index 3, got head=%s upcoming=%+v", missedCardID, sess.CurrentCard.ID, sess.UpcomingCards)
	}

	// Concurrently triage k2's reading:on card as known mid-lesson -> graduation MUST skip without clobbering!
	if _, err := svc.TriageLessons(ctx, f.alice, TriageLessonsInput{
		CollectionID: colPub,
		Action:       TriageMarkKnown,
		Items:        []TriageItemInput{{EntryID: "kan_grd_two0002", FacetKeys: []string{"reading:on"}}},
	}); err != nil {
		t.Fatalf("concurrent TriageLessons: %v", err)
	}

	// Clear all remaining cards; record the final attemptKey for idempotent replay test.
	var lastCardID string
	for step := range 10 {
		if sess.Status == LessonSessionCompleted {
			break
		}
		lastCardID = sess.CurrentCard.ID
		key := "clear-" + string(rune('a'+step))
		sess, err = svc.RecordLessonCardResult(ctx, f.alice, sess.ID, lastCardID, RecordLessonCardResultInput{
			Outcome:    LessonOutcomeCorrect,
			AttemptKey: key,
		})
		if err != nil {
			t.Fatalf("RecordLessonCardResult(clear %d): %v", step, err)
		}
	}
	if sess.Status != LessonSessionCompleted || sess.Graduation == nil {
		t.Fatalf("expected completed session with graduation summary, got status=%s grad=%+v", sess.Status, sess.Graduation)
	}
	if sess.Graduation.GraduatedCount != 3 || sess.Graduation.SkippedCount != 1 {
		t.Fatalf("expected 3 graduated + 1 skipped, got %+v", sess.Graduation)
	}
	if sess.Progress.FirstTryCorrectCards != 3 || sess.Progress.TotalAttempts != 5 {
		t.Fatalf("unexpected progress: %+v", sess.Progress)
	}

	// Verify 15-minute learning step and learned_targets_json persisted, and skipped card remained known.
	wantDue := now.Add(15 * time.Minute).Unix()
	var sawSkipped bool
	for _, g := range sess.Graduation.Cards {
		if g.EntryID == "kan_grd_two0002" && g.FacetKey == "reading:on" {
			if !g.SkippedAlreadyLearned || g.CardID != "" {
				t.Fatalf("expected concurrent known card skipped, got %+v", g)
			}
			sawSkipped = true
			continue
		}
		if g.CardID == "" || g.DueAt == nil || g.DueAt.Unix() != wantDue {
			t.Fatalf("expected graduated card due at %d, got %+v", wantDue, g)
		}
	}
	if !sawSkipped {
		t.Fatalf("expected skipped summary for kan_grd_two0002 reading:on")
	}
	k1Meaning, err := f.database.ReadQueries().GetOwnSRSCardByEntryFacet(ctx, sqlcgen.GetOwnSRSCardByEntryFacetParams{
		UserID:   f.alice.UserID.Int64(),
		EntryID:  k1,
		FacetKey: "meaning",
	})
	if err != nil {
		t.Fatalf("GetOwnSRSCardByEntryFacet(k1 meaning): %v", err)
	}
	if fsrs.State(k1Meaning.FsrsState) != fsrs.StateLearning || !k1Meaning.DueAt.Valid || k1Meaning.DueAt.Int64 != wantDue {
		t.Fatalf("expected StateLearning due %d, got state=%s due=%v", wantDue, k1Meaning.FsrsState, k1Meaning.DueAt)
	}
	targets, err := decodeLearnedTargets(k1Meaning.LearnedTargetsJson)
	if err != nil || len(targets.Meanings) != 1 || targets.Meanings[0] != "water" {
		t.Fatalf("unexpected learned_targets_json: %s (err=%v)", k1Meaning.LearnedTargetsJson, err)
	}
	k2On, err := f.database.ReadQueries().GetOwnSRSCardByEntryFacet(ctx, sqlcgen.GetOwnSRSCardByEntryFacetParams{
		UserID:   f.alice.UserID.Int64(),
		EntryID:  k2,
		FacetKey: "reading:on",
	})
	if err != nil || CardStatus(k2On.Status) != CardKnown || k2On.GraduatedAt.Valid {
		t.Fatalf("concurrent known card must not be clobbered: %+v (err=%v)", k2On, err)
	}

	// Zero synthetic srs_review_logs rows created on graduation!
	revCount, err := f.database.ReadQueries().CountOwnReviewsSince(ctx, sqlcgen.CountOwnReviewsSinceParams{
		UserID: f.alice.UserID.Int64(),
		Since:  0,
	})
	if err != nil || revCount != 0 {
		t.Fatalf("expected 0 srs_review_logs after graduation, got %d (err=%v)", revCount, err)
	}

	// AttemptKey replay on the graduating card returns cleanly without double-graduation or 409!
	replayed, err := svc.RecordLessonCardResult(ctx, f.alice, sess.ID, lastCardID, RecordLessonCardResultInput{
		Outcome:    LessonOutcomeCorrect,
		AttemptKey: "clear-d",
	})
	if err != nil {
		t.Fatalf("expected clean idempotent replay on graduating card, got %v", err)
	}
	if replayed.Status != LessonSessionCompleted || replayed.Progress.ClearedCards != 4 {
		t.Fatalf("unexpected replay response: %+v", replayed.LessonSessionSummary)
	}
	// Different attempt key on completed session returns ErrLessonSessionNotActive.
	if _, err := svc.RecordLessonCardResult(ctx, f.alice, sess.ID, lastCardID, RecordLessonCardResultInput{
		Outcome:    LessonOutcomeCorrect,
		AttemptKey: "different-key",
	}); !errors.Is(err, ErrLessonSessionNotActive) {
		t.Fatalf("expected ErrLessonSessionNotActive for new attemptKey on completed session, got %v", err)
	}

	// Case 2: learning_step_minutes = 0 graduates directly into StateReview!
	zeroStep := 0
	if _, err := svc.UpdateSettings(ctx, f.bob, UpdateSettingsInput{
		LearningStepMinutes: &zeroStep,
	}); err != nil {
		t.Fatalf("UpdateSettings(bob learning_step_minutes=0): %v", err)
	}
	k3 := f.seedKanji(t, seedKanjiSpec{pub: "kan_grd_zero001", char: "金", meaningEn: "gold", on: "キン"})
	col2Pub := "col_grd_zero001"
	col2ID := f.seedRootCollection(t, f.bob, col2Pub, "Zero Step Deck", "private", "en", []string{"en"})
	f.addItem(t, col2ID, k3, 0, f.bob)

	bobSess, err := svc.CreateLessonSession(ctx, f.bob, CreateLessonSessionInput{
		CollectionID: col2Pub,
		EntryIDs:     []string{"kan_grd_zero001"},
	})
	if err != nil {
		t.Fatalf("CreateLessonSession(bob): %v", err)
	}
	bobSess, err = svc.StartLessonQuiz(ctx, f.bob, bobSess.ID)
	if err != nil {
		t.Fatalf("StartLessonQuiz(bob): %v", err)
	}
	for bobSess.Status == LessonSessionActive {
		bobSess, err = svc.RecordLessonCardResult(ctx, f.bob, bobSess.ID, bobSess.CurrentCard.ID, RecordLessonCardResultInput{
			Outcome: LessonOutcomeCorrect,
		})
		if err != nil {
			t.Fatalf("RecordLessonCardResult(bob): %v", err)
		}
	}
	k3Card, err := f.database.ReadQueries().GetOwnSRSCardByEntryFacet(ctx, sqlcgen.GetOwnSRSCardByEntryFacetParams{
		UserID:   f.bob.UserID.Int64(),
		EntryID:  k3,
		FacetKey: "meaning",
	})
	if err != nil {
		t.Fatalf("GetOwnSRSCardByEntryFacet(bob k3): %v", err)
	}
	if fsrs.State(k3Card.FsrsState) != fsrs.StateReview || !k3Card.DueAt.Valid || k3Card.DueAt.Int64 <= now.Add(12*time.Hour).Unix() {
		t.Fatalf("expected StateReview inter-day due when learning_step_minutes=0, got state=%s due=%v", k3Card.FsrsState, k3Card.DueAt)
	}
}

func TestGlobalLessonSessionConcealedWhenAnyEntryDeckRevoked(t *testing.T) {
	t.Parallel()
	f := newSRSFixture(t)
	ctx := t.Context()
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	svc := NewService(f.database, nil, WithClock(func() time.Time { return now }))

	kA := f.seedKanji(t, seedKanjiSpec{pub: "kan_revsesa0001", char: "日", meaningEn: "sun", on: "ニチ"})
	kB := f.seedKanji(t, seedKanjiSpec{pub: "kan_revsesb0001", char: "月", meaningEn: "moon", on: "ゲツ"})
	kC := f.seedKanji(t, seedKanjiSpec{pub: "kan_revsesc0001", char: "火", meaningEn: "fire", on: "カ"})

	colA := f.seedRootCollection(t, f.bob, "col_revsesa0001", "Bob Deck A", "private", "en", []string{"en"})
	colB := f.seedRootCollection(t, f.alice, "col_revsesb0001", "Alice Shared B", "private", "en", []string{"en"})
	colC := f.seedRootCollection(t, f.alice, "col_revsesc0001", "Alice Public C", "published", "en", []string{"en"})
	f.addItem(t, colA, kA, 0, f.bob)
	f.addItem(t, colB, kB, 0, f.alice)
	f.addItem(t, colC, kC, 0, f.alice)
	f.addMember(t, colB, f.bob, "viewer")

	for i, pub := range []string{"col_revsesa0001", "col_revsesb0001", "col_revsesc0001"} {
		prio := i + 1
		if _, err := svc.UpsertEnrollment(ctx, f.bob, pub, UpsertEnrollmentInput{
			Status:   EnrollmentActive,
			Priority: &prio,
		}); err != nil {
			t.Fatalf("bob enroll %s: %v", pub, err)
		}
	}

	// Global session spanning Deck A (bob owned) + Deck B (shared private member).
	revSess, err := svc.CreateLessonSession(ctx, f.bob, CreateLessonSessionInput{
		EntryIDs: []string{"kan_revsesa0001", "kan_revsesb0001"},
	})
	if err != nil {
		t.Fatalf("CreateLessonSession(revSess): %v", err)
	}
	revSess, err = svc.StartLessonQuiz(ctx, f.bob, revSess.ID)
	if err != nil {
		t.Fatalf("StartLessonQuiz(revSess): %v", err)
	}
	cardID := revSess.CurrentCard.ID

	// Also create a second global session referencing only Deck A and Deck C (accessible),
	// and a third session referencing Deck C only so we verify List total & LIMIT accuracy.
	okSess, err := svc.CreateLessonSession(ctx, f.bob, CreateLessonSessionInput{
		EntryIDs: []string{"kan_revsesa0001"},
	})
	if err != nil {
		t.Fatalf("CreateLessonSession(okSess): %v", err)
	}
	unpubSess, err := svc.CreateLessonSession(ctx, f.bob, CreateLessonSessionInput{
		EntryIDs: []string{"kan_revsesc0001"},
	})
	if err != nil {
		t.Fatalf("CreateLessonSession(unpubSess): %v", err)
	}

	// Revoke Deck B by removing bob's membership and unpublish Deck C to private.
	f.removeMember(t, colB, f.bob)
	if _, err := f.database.WriteQueries().UpdateCollection(ctx, sqlcgen.UpdateCollectionParams{
		ID:                       colC,
		Title:                    "Alice Now Private C",
		Description:              "",
		Visibility:               sql.NullString{String: "private", Valid: true},
		PublishedAt:              sql.NullInt64{},
		DefaultIncludeComponents: sql.NullString{String: "none", Valid: true},
		DefaultSkipEarlierItems:  sql.NullInt64{Int64: 1, Valid: true},
		PrimaryLocale:            sql.NullString{String: "en", Valid: true},
		UpdatedAt:                now.Unix(),
	}); err != nil {
		t.Fatalf("unpublish colC: %v", err)
	}

	// ListLessonSessions with limit=1 must return ONLY okSess and exact total=1 (neither revoked session counted).
	listed, total, err := svc.ListLessonSessions(ctx, f.bob, ListLessonSessionsInput{Limit: 1})
	if err != nil {
		t.Fatalf("ListLessonSessions: %v", err)
	}
	if total != 1 || len(listed) != 1 || listed[0].ID != okSess.ID {
		t.Fatalf("ListLessonSessions = (total=%d, items=%+v), want total=1 [%s]", total, listed, okSess.ID)
	}

	// Invalid/private collectionId filter must return authz.ErrNotFound.
	if _, _, err := svc.ListLessonSessions(ctx, f.bob, ListLessonSessionsInput{CollectionID: "col_revsesb0001"}); !errors.Is(err, authz.ErrNotFound) {
		t.Fatalf("ListLessonSessions private collectionId = %v, want authz.ErrNotFound", err)
	}

	// Both member-removed (revSess) and unpublished (unpubSess) global sessions must return ErrLessonSessionNotFound across every route.
	introIdx := 0
	for _, tc := range []struct {
		name string
		id   string
		card string
	}{
		{"member_removed", revSess.ID, cardID},
		{"unpublished", unpubSess.ID, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := svc.GetLessonSession(ctx, f.bob, tc.id); !errors.Is(err, ErrLessonSessionNotFound) {
				t.Fatalf("GetLessonSession = %v, want ErrLessonSessionNotFound", err)
			}
			if _, err := svc.UpdateLessonSession(ctx, f.bob, tc.id, UpdateLessonSessionInput{IntroIndex: &introIdx}); !errors.Is(err, ErrLessonSessionNotFound) {
				t.Fatalf("UpdateLessonSession = %v, want ErrLessonSessionNotFound", err)
			}
			if _, err := svc.StartLessonQuiz(ctx, f.bob, tc.id); !errors.Is(err, ErrLessonSessionNotFound) {
				t.Fatalf("StartLessonQuiz = %v, want ErrLessonSessionNotFound", err)
			}
			if _, err := svc.AbandonLessonSession(ctx, f.bob, tc.id); !errors.Is(err, ErrLessonSessionNotFound) {
				t.Fatalf("AbandonLessonSession = %v, want ErrLessonSessionNotFound", err)
			}
			if tc.card != "" {
				if _, err := svc.RecordLessonCardResult(ctx, f.bob, tc.id, tc.card, RecordLessonCardResultInput{Outcome: LessonOutcomeCorrect}); !errors.Is(err, ErrLessonSessionNotFound) {
					t.Fatalf("RecordLessonCardResult = %v, want ErrLessonSessionNotFound", err)
				}
			}
		})
	}
}

func TestRecordLessonCardResultValidation(t *testing.T) {
	t.Parallel()
	f := newSRSFixture(t)
	ctx := t.Context()
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	svc := NewService(f.database, nil, WithClock(func() time.Time { return now }))

	k1 := f.seedKanji(t, seedKanjiSpec{pub: "kan_lval0000001", char: "水", meaningEn: "water", on: "スイ"})
	colA := f.seedRootCollection(t, f.alice, "col_lval0000001", "Val Deck", "private", "en", []string{"en"})
	f.addItem(t, colA, k1, 0, f.alice)
	sess, err := svc.CreateLessonSession(ctx, f.alice, CreateLessonSessionInput{
		CollectionID: "col_lval0000001",
		EntryIDs:     []string{"kan_lval0000001"},
	})
	if err != nil {
		t.Fatalf("CreateLessonSession: %v", err)
	}
	sess, err = svc.StartLessonQuiz(ctx, f.alice, sess.ID)
	if err != nil {
		t.Fatalf("StartLessonQuiz: %v", err)
	}

	// Whitespace-only attemptKey rejected with 422 srs.lesson.invalid_attempt_key.
	_, err = svc.RecordLessonCardResult(ctx, f.alice, sess.ID, sess.CurrentCard.ID, RecordLessonCardResultInput{
		Outcome:    LessonOutcomeCorrect,
		AttemptKey: "   ",
	})
	var vErr *ValidationError
	if !errors.As(err, &vErr) || len(vErr.Issues) == 0 || vErr.Issues[0].Code != "srs.lesson.invalid_attempt_key" {
		t.Fatalf("whitespace attemptKey err = %v, want srs.lesson.invalid_attempt_key", err)
	}

	// Malformed cardId returns ErrLessonCardNotFound (never ErrCardNotFound).
	if _, err := svc.RecordLessonCardResult(ctx, f.alice, sess.ID, "not-a-valid-card-id", RecordLessonCardResultInput{
		Outcome: LessonOutcomeCorrect,
	}); !errors.Is(err, ErrLessonCardNotFound) {
		t.Fatalf("malformed cardId err = %v, want ErrLessonCardNotFound", err)
	}
}
