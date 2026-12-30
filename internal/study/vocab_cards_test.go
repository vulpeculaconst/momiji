package study

import (
	"database/sql"
	"encoding/json"
	"math/rand/v2"
	"testing"

	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/internal/studycard"
)

func TestVocabBuildersAndAutoSkipRules(t *testing.T) {
	t.Parallel()
	reg := DefaultBuilderRegistry()
	parentID := "k_gaku001"

	baseVocab := SubjectContext{
		EntryID:                  10,
		EntryPublicID:            "v_gakusei1",
		EntryKind:                entryoverlay.EntryKindVocab,
		DisplayForm:              "学生",
		PrimaryReading:           "がくせい",
		FuriganaSegments:         []FuriganaSegment{{Text: "学", Ruby: "がく"}, {Text: "生", Ruby: "せい"}},
		VocabSenses:              []VocabSenseRef{{SortOrder: 0, POS: []string{"n"}, Glosses: []string{"student"}}},
		VocabKanji:               []VocabKanjiChipRef{{EntryID: parentID, Character: "学", PrimaryMeaning: "study"}},
		ParentKanjiID:            &parentID,
		SourceCollectionPublicID: "col_1",
		SourceCollectionTitle:    "Lesson 1",
		Effective: entryoverlay.EffectiveDeckResult{
			ActiveLocale:          "en",
			ResolvedMeaningLocale: "en",
			Meanings:              []entryoverlay.EffectiveMeaning{{Meaning: "student", IsPrimary: true, Source: entryoverlay.SourceBase}},
			Readings:              []entryoverlay.EffectiveReading{{ReadingType: entryoverlay.ReadingTypeVocab, Reading: "がくせい", IsPrimary: true, Source: entryoverlay.SourceBase}},
		},
	}

	cards := reg.BuildForSubject(baseVocab, nil)
	if len(cards) != 2 {
		t.Fatalf("kanji vocab cards = %d, want 2 (meaning + reading)", len(cards))
	}
	if cards[0].CardType != CardVocabMeaning || cards[0].FacetKey != "meaning" {
		t.Fatalf("card[0] = (%s, %s), want (vocab_meaning, meaning)", cards[0].CardType, cards[0].FacetKey)
	}
	if cards[1].CardType != CardVocabReading || cards[1].FacetKey != "reading:vocab" {
		t.Fatalf("card[1] = (%s, %s), want (vocab_reading, reading:vocab)", cards[1].CardType, cards[1].FacetKey)
	}

	// usually_kana auto-skips vocab_reading while keeping vocab_meaning.
	usuallyKana := baseVocab
	usuallyKana.UsuallyKana = true
	ukCards := reg.BuildForSubject(usuallyKana, nil)
	if len(ukCards) != 1 || ukCards[0].CardType != CardVocabMeaning {
		t.Fatalf("usually_kana cards = %+v, want [vocab_meaning]", ukCards)
	}

	// Pure-kana displayForm auto-skips vocab_reading even when usually_kana=false.
	pureKana := baseVocab
	pureKana.DisplayForm = "おいしい"
	pkCards := reg.BuildForSubject(pureKana, nil)
	if len(pkCards) != 1 || pkCards[0].CardType != CardVocabMeaning {
		t.Fatalf("pure-kana cards = %+v, want [vocab_meaning]", pkCards)
	}

	// 0 active readings auto-skips vocab_reading.
	noRead := baseVocab
	noRead.Effective.Readings = nil
	nrCards := reg.BuildForSubject(noRead, nil)
	if len(nrCards) != 1 || nrCards[0].CardType != CardVocabMeaning {
		t.Fatalf("0-reading vocab cards = %+v, want [vocab_meaning]", nrCards)
	}

	// Kanji with 0 active readings ("Via vocab only") emits kanji_meaning only.
	kanjiZero := SubjectContext{
		EntryID:       20,
		EntryPublicID: "k_zero001",
		EntryKind:     entryoverlay.EntryKindKanji,
		Character:     "生",
		Effective: entryoverlay.EffectiveDeckResult{
			ActiveLocale:          "en",
			ResolvedMeaningLocale: "en",
			Meanings:              []entryoverlay.EffectiveMeaning{{Meaning: "life", IsPrimary: true, Source: entryoverlay.SourceBase}},
			Readings:              nil,
		},
	}
	kzCards := reg.BuildForSubject(kanjiZero, nil)
	if len(kzCards) != 1 || kzCards[0].CardType != CardKanjiMeaning {
		t.Fatalf("0-reading kanji cards = %+v, want [kanji_meaning]", kzCards)
	}
}

func TestVocabCodecAndDTORoundTrip(t *testing.T) {
	t.Parallel()
	parentID := "k_gaku001"
	mPayload := VocabMeaningPayload{
		DisplayForm:           "学生",
		PrimaryReading:        "がくせい",
		FuriganaSegments:      []FuriganaSegment{{Text: "学", Ruby: "がく"}, {Text: "生", Ruby: "せい"}},
		UsuallyKana:           false,
		ActiveLocale:          "en",
		ResolvedMeaningLocale: "en",
		Meanings:              []MeaningItem{{Text: "student", IsPrimary: true, Source: entryoverlay.SourceBase}},
		Senses:                []VocabSenseRef{{SortOrder: 0, POS: []string{"n"}, Glosses: []string{"student"}}},
		MeaningMnemonicSource: entryoverlay.SourceBase,
		Kanji:                 []VocabKanjiChipRef{{EntryID: parentID, Character: "学", PrimaryMeaning: "study"}},
		ParentKanjiID:         &parentID,
		SourceCollectionID:    "col_1",
		SourceCollectionTitle: "L1",
	}

	encM, err := encodeCardPayload(CardVocabMeaning, mPayload)
	if err != nil {
		t.Fatalf("encode vocab_meaning: %v", err)
	}
	decM, err := DecodeCardPayload(CardVocabMeaning, PayloadVersionV1, []byte(encM))
	if err != nil {
		t.Fatalf("decode vocab_meaning: %v", err)
	}
	gotM := decM.(VocabMeaningPayload)
	if gotM.DisplayForm != "学生" || len(gotM.FuriganaSegments) != 2 || gotM.ParentKanjiID == nil || *gotM.ParentKanjiID != parentID {
		t.Fatalf("unexpected decoded vocab_meaning: %+v", gotM)
	}

	rPayload := VocabReadingPayload{
		DisplayForm:           "学生",
		PrimaryReading:        "がくせい",
		FuriganaSegments:      []FuriganaSegment{{Text: "学", Ruby: "がく"}, {Text: "生", Ruby: "せい"}},
		ActiveLocale:          "en",
		Readings:              []ReadingItem{{Reading: "がくせい", IsPrimary: true, Source: entryoverlay.SourceBase}},
		ReadingMnemonicSource: entryoverlay.SourceBase,
		Meanings:              []string{"student"},
		Senses:                []VocabSenseRef{{SortOrder: 0, POS: []string{"n"}, Glosses: []string{"student"}}},
		Kanji:                 []VocabKanjiChipRef{{EntryID: parentID, Character: "学", PrimaryMeaning: "study"}},
		ParentKanjiID:         &parentID,
	}
	encR, err := encodeCardPayload(CardVocabReading, rPayload)
	if err != nil {
		t.Fatalf("encode vocab_reading: %v", err)
	}
	decR, err := DecodeCardPayload(CardVocabReading, PayloadVersionV1, []byte(encR))
	if err != nil {
		t.Fatalf("decode vocab_reading: %v", err)
	}
	gotR := decR.(VocabReadingPayload)
	if len(gotR.Readings) != 1 || gotR.Readings[0].Reading != "がくせい" {
		t.Fatalf("unexpected decoded vocab_reading: %+v", gotR)
	}

	// Verify StudyCardDTO JSON round-trip for both new union variants.
	for _, card := range []Card{
		{ID: "crd_vm", CardType: CardVocabMeaning, FacetKey: "meaning", EntryID: "v_1", EntryKind: entryoverlay.EntryKindVocab, Status: CardPending, Payload: gotM},
		{ID: "crd_vr", CardType: CardVocabReading, FacetKey: "reading:vocab", EntryID: "v_1", EntryKind: entryoverlay.EntryKindVocab, Status: CardPending, Payload: gotR},
	} {
		dto, err := toCardDTO(card)
		if err != nil {
			t.Fatalf("toCardDTO(%s): %v", card.CardType, err)
		}
		raw, err := json.Marshal(dto)
		if err != nil {
			t.Fatalf("marshal %s DTO: %v", card.CardType, err)
		}
		var roundTrip StudyCardDTO
		if err := json.Unmarshal(raw, &roundTrip); err != nil {
			t.Fatalf("unmarshal %s DTO: %v", card.CardType, err)
		}
		if roundTrip.CardType != string(card.CardType) {
			t.Fatalf("roundTrip CardType = %q, want %q", roundTrip.CardType, card.CardType)
		}
	}
}

func TestCollectionSourceVocabCardsAndParentFirstOrdering(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := newStudyFixture(t)
	wq := f.database.WriteQueries()

	col, err := wq.CreateCollection(ctx, sqlcgen.CreateCollectionParams{
		PublicID:                 "colVocabStudy01",
		OwnerUserID:              f.alice.UserID.Int64(),
		Title:                    "Vocab Study Deck",
		Visibility:               sql.NullString{String: "private", Valid: true},
		DefaultIncludeComponents: sql.NullString{String: "none", Valid: true},
		DefaultSkipEarlierItems:  sql.NullInt64{Int64: 0, Valid: true},
		PrimaryLocale:            sql.NullString{String: "en", Valid: true},
	})
	if err != nil {
		t.Fatalf("CreateCollection: %v", err)
	}
	if err := wq.InsertCollectionLocale(ctx, sqlcgen.InsertCollectionLocaleParams{
		CollectionID: col.ID, Locale: "en",
	}); err != nil {
		t.Fatalf("InsertCollectionLocale: %v", err)
	}

	// Seed kanji 学 (with 1 anchor reading) and vocab 学生 (attached), 学ぶ (attached), おいしい (usually_kana standalone).
	kEntry, err := wq.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: "kGakuStudy0001", Kind: "kanji"})
	if err != nil {
		t.Fatalf("CreateLexiconEntry(kanji): %v", err)
	}
	if _, err := wq.CreateKanji(ctx, sqlcgen.CreateKanjiParams{ID: kEntry.ID, Character: "学", StrokeCount: 8}); err != nil {
		t.Fatalf("CreateKanji: %v", err)
	}
	if _, err := wq.InsertKanjiMeaning(ctx, sqlcgen.InsertKanjiMeaningParams{KanjiID: kEntry.ID, Locale: "en", Meaning: "study", IsPrimary: 1, SortOrder: 0}); err != nil {
		t.Fatalf("InsertKanjiMeaning: %v", err)
	}
	if _, err := wq.InsertKanjiReading(ctx, sqlcgen.InsertKanjiReadingParams{KanjiID: kEntry.ID, ReadingType: "on", Reading: "ガク", IsPrimary: 1, IsJoyo: 1, SortOrder: 0}); err != nil {
		t.Fatalf("InsertKanjiReading: %v", err)
	}

	seedV := func(pub, form, reading, gloss, furi string, usuallyKana int64, linkKanji bool) sqlcgen.LexiconEntry {
		e, err := wq.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: pub, Kind: "vocab"})
		if err != nil {
			t.Fatalf("CreateLexiconEntry(%s): %v", form, err)
		}
		if _, err := wq.CreateVocab(ctx, sqlcgen.CreateVocabParams{
			ID: e.ID, DisplayForm: form, PrimaryReading: reading, IsCommon: 1, UsuallyKana: usuallyKana, FrequencySortKey: 100,
		}); err != nil {
			t.Fatalf("CreateVocab(%s): %v", form, err)
		}
		vf, err := wq.InsertVocabForm(ctx, sqlcgen.InsertVocabFormParams{
			VocabID: e.ID, Form: form, IsPrimary: 1, IsCommon: 1, InfoTags: "[]", PriorityTags: "[]", SortOrder: 0,
		})
		if err != nil {
			t.Fatalf("InsertVocabForm(%s): %v", form, err)
		}
		vr, err := wq.InsertVocabReading(ctx, sqlcgen.InsertVocabReadingParams{
			VocabID: e.ID, Reading: reading, IsPrimary: 1, IsCommon: 1, InfoTags: "[]", PriorityTags: "[]", SortOrder: 0,
		})
		if err != nil {
			t.Fatalf("InsertVocabReading(%s): %v", form, err)
		}
		s, err := wq.InsertVocabSense(ctx, sqlcgen.InsertVocabSenseParams{VocabID: e.ID, SortOrder: 0})
		if err != nil {
			t.Fatalf("InsertVocabSense(%s): %v", form, err)
		}
		if err := wq.InsertVocabSenseGloss(ctx, sqlcgen.InsertVocabSenseGlossParams{
			SenseID: s.ID, Locale: "en", Gloss: gloss, GlossNorm: gloss, SortOrder: 0,
		}); err != nil {
			t.Fatalf("InsertVocabSenseGloss(%s): %v", form, err)
		}
		if err := wq.InsertVocabSenseTag(ctx, sqlcgen.InsertVocabSenseTagParams{
			SenseID: s.ID, TagKind: "pos", Code: "n", SortOrder: 0,
		}); err != nil {
			t.Fatalf("InsertVocabSenseTag(%s): %v", form, err)
		}
		if furi != "" {
			if err := wq.UpsertVocabFurigana(ctx, sqlcgen.UpsertVocabFuriganaParams{
				VocabID: e.ID, FormID: vf.ID, ReadingID: vr.ID, SegmentsJson: furi, Source: "jmdict_furigana",
			}); err != nil {
				t.Fatalf("UpsertVocabFurigana(%s): %v", form, err)
			}
		}
		if linkKanji {
			if err := wq.InsertVocabKanji(ctx, sqlcgen.InsertVocabKanjiParams{
				VocabID: e.ID, KanjiID: kEntry.ID, InPrimaryForm: 1, SortOrder: 0,
			}); err != nil {
				t.Fatalf("InsertVocabKanji(%s): %v", form, err)
			}
		}
		return e
	}

	vGakusei := seedV("vGakuseiStudy1", "学生", "がくせい", "student", `[{"ruby":"学","rt":"がく"},{"ruby":"生","rt":"せい"}]`, 0, true)
	vOishii := seedV("vOishiiStudy01", "おいしい", "おいしい", "delicious", "", 1, false)

	// Intentionally put parent kanji 学 at sort_order=2 AFTER standalone/child check to verify defensive grouping!
	if _, err := wq.InsertCollectionItem(ctx, sqlcgen.InsertCollectionItemParams{
		CollectionID: col.ID, EntryID: kEntry.ID, SortOrder: 2, ReadingSelectionMode: "selected_only",
	}); err != nil {
		t.Fatalf("InsertCollectionItem(kanji): %v", err)
	}
	if err := wq.InsertCollectionItemOverlayReadingRule(ctx, sqlcgen.InsertCollectionItemOverlayReadingRuleParams{
		CollectionID: col.ID, EntryID: kEntry.ID, ReadingType: "on", Reading: "ガク",
	}); err != nil {
		t.Fatalf("InsertCollectionItemOverlayReadingRule: %v", err)
	}
	if _, err := wq.InsertCollectionItem(ctx, sqlcgen.InsertCollectionItemParams{
		CollectionID: col.ID, EntryID: vGakusei.ID, ParentEntryID: sql.NullInt64{Int64: kEntry.ID, Valid: true}, ParentRole: sql.NullString{String: "vocab", Valid: true}, SortOrder: 0, ReadingSelectionMode: "all_except_hidden",
	}); err != nil {
		t.Fatalf("InsertCollectionItem(gakusei): %v", err)
	}
	if _, err := wq.InsertCollectionItem(ctx, sqlcgen.InsertCollectionItemParams{
		CollectionID: col.ID, EntryID: vOishii.ID, SortOrder: 1, ReadingSelectionMode: "all_except_hidden",
	}); err != nil {
		t.Fatalf("InsertCollectionItem(oishii): %v", err)
	}

	src := NewCollectionCardSource(nil)
	batch, err := src.BuildCards(ctx, f.database.ReadQueries(), f.alice, CreateSessionInput{
		SourceKind: SourceCollection,
		Collection: &CollectionSourceRequest{CollectionID: col.PublicID},
		Order:      OrderDeckInterleaved,
	}, rand.New(rand.NewPCG(1, 2)))
	if err != nil {
		t.Fatalf("BuildCards: %v", err)
	}

	// Expected: おいしい(meaning=1), 学(meaning+reading=2), 学生(meaning+reading=2) => 5 cards total!
	if len(batch.Cards) != 5 {
		t.Fatalf("len(batch.Cards) = %d, want 5: %+v", len(batch.Cards), batch.Cards)
	}
	planned := PlanQueue(batch.Cards, OrderDeckInterleaved, nil)
	firstKanjiIdx, firstGakuseiIdx := -1, -1
	for i, c := range planned {
		if c.EntryPublicID == kEntry.PublicID && firstKanjiIdx < 0 {
			firstKanjiIdx = i
		}
		if c.EntryPublicID == vGakusei.PublicID && firstGakuseiIdx < 0 {
			firstGakuseiIdx = i
		}
	}
	if firstKanjiIdx < 0 || firstGakuseiIdx < 0 || firstKanjiIdx >= firstGakuseiIdx {
		t.Fatalf("expected parent kanji 学 (idx=%d) before attached vocab 学生 (idx=%d)", firstKanjiIdx, firstGakuseiIdx)
	}

	// Verify hydrated vocab payload fields.
	var foundVM bool
	for _, c := range batch.Cards {
		if c.CardType == CardVocabMeaning && c.EntryPublicID == vGakusei.PublicID {
			foundVM = true
			p := c.Payload.(VocabMeaningPayload)
			if len(p.FuriganaSegments) != 2 || p.FuriganaSegments[0].Ruby != "がく" {
				t.Fatalf("unexpected furigana: %+v", p.FuriganaSegments)
			}
			if len(p.Senses) != 1 || p.Senses[0].POS[0] != "n" || p.Senses[0].Glosses[0] != "student" {
				t.Fatalf("unexpected senses: %+v", p.Senses)
			}
			if len(p.Kanji) != 1 || p.Kanji[0].EntryID != kEntry.PublicID {
				t.Fatalf("unexpected kanji chips: %+v", p.Kanji)
			}
			if p.ParentKanjiID == nil || *p.ParentKanjiID != kEntry.PublicID {
				t.Fatalf("unexpected parentKanjiId: %v", p.ParentKanjiID)
			}
		}
	}
	if !foundVM {
		t.Fatal("missing vocab_meaning card for 学生")
	}
}

func TestVocabSensesLocaleFilteringAndFallback(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := newStudyFixture(t)
	wq := f.database.WriteQueries()

	colID := f.seedRootCollection(t, f.alice, "colVocabLoc0001", "Bilingual Vocab", "private", "en", []string{"en", "de"})

	seedBilingualVocab := func(pub, form, reading string, enGlosses, deGlosses []string) int64 {
		e, err := wq.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: pub, Kind: "vocab"})
		if err != nil {
			t.Fatalf("CreateLexiconEntry(%s): %v", form, err)
		}
		if _, err := wq.CreateVocab(ctx, sqlcgen.CreateVocabParams{
			ID: e.ID, DisplayForm: form, PrimaryReading: reading, IsCommon: 1, FrequencySortKey: 10,
		}); err != nil {
			t.Fatalf("CreateVocab(%s): %v", form, err)
		}
		if _, err := wq.InsertVocabReading(ctx, sqlcgen.InsertVocabReadingParams{
			VocabID: e.ID, Reading: reading, IsPrimary: 1, IsCommon: 1, InfoTags: "[]", PriorityTags: "[]", SortOrder: 0,
		}); err != nil {
			t.Fatalf("InsertVocabReading(%s): %v", form, err)
		}
		sortOrder := int64(0)
		for _, g := range enGlosses {
			s, err := wq.InsertVocabSense(ctx, sqlcgen.InsertVocabSenseParams{VocabID: e.ID, SortOrder: sortOrder})
			if err != nil {
				t.Fatalf("InsertVocabSense(en): %v", err)
			}
			if err := wq.InsertVocabSenseGloss(ctx, sqlcgen.InsertVocabSenseGlossParams{
				SenseID: s.ID, Locale: "en", Gloss: g, GlossNorm: g, SortOrder: 0,
			}); err != nil {
				t.Fatalf("InsertVocabSenseGloss(en): %v", err)
			}
			sortOrder++
		}
		for _, g := range deGlosses {
			s, err := wq.InsertVocabSense(ctx, sqlcgen.InsertVocabSenseParams{VocabID: e.ID, SortOrder: sortOrder})
			if err != nil {
				t.Fatalf("InsertVocabSense(de): %v", err)
			}
			if err := wq.InsertVocabSenseGloss(ctx, sqlcgen.InsertVocabSenseGlossParams{
				SenseID: s.ID, Locale: "de", Gloss: g, GlossNorm: g, SortOrder: 0,
			}); err != nil {
				t.Fatalf("InsertVocabSenseGloss(de): %v", err)
			}
			sortOrder++
		}
		return e.ID
	}

	vKyou := seedBilingualVocab("vKyouLocale0001", "今日", "きょう", []string{"today", "these days"}, []string{"heute", "heutzutage"})
	vEnOnly := seedBilingualVocab("vEnOnlyLoc00001", "学校", "がっこう", []string{"school"}, nil)
	vEnFallback := seedBilingualVocab("vEnFallback0001", "先生", "せんせい", []string{"teacher"}, nil)

	f.addItem(t, colID, vKyou, 0, f.alice, "all_except_hidden", "")
	f.addItem(t, colID, vEnOnly, 1, f.alice, "all_except_hidden", "")
	f.addItem(t, colID, vEnFallback, 2, f.alice, "all_except_hidden", "")
	// Add a DE deck synonym on vEnOnly so resolved.ResolvedMeaningLocale becomes "de"
	// even though vEnOnly has zero canonical DE sense glosses.
	if err := wq.InsertCollectionItemOverlaySynonym(ctx, sqlcgen.InsertCollectionItemOverlaySynonymParams{
		CollectionID: colID, EntryID: vEnOnly, Locale: "de", SynonymNorm: "schule", Synonym: "Schule", SortOrder: 0,
	}); err != nil {
		t.Fatalf("InsertCollectionItemOverlaySynonym: %v", err)
	}

	src := NewCollectionCardSource(nil)
	findVM := func(batch ResolvedCardBatch, entryPub string) VocabMeaningPayload {
		t.Helper()
		for _, c := range batch.Cards {
			if c.CardType == CardVocabMeaning && c.EntryPublicID == entryPub {
				return c.Payload.(VocabMeaningPayload)
			}
		}
		t.Fatalf("vocab_meaning card not found for %s", entryPub)
		return VocabMeaningPayload{}
	}

	enBatch, err := src.BuildCards(ctx, f.database.ReadQueries(), f.alice, CreateSessionInput{
		SourceKind: SourceCollection,
		Collection: &CollectionSourceRequest{CollectionID: "colVocabLoc0001"},
		Locale:     "en",
		CardTypes:  []CardType{CardVocabMeaning},
	}, nil)
	if err != nil {
		t.Fatalf("BuildCards(en): %v", err)
	}
	kyouEN := findVM(enBatch, "vKyouLocale0001")
	if len(kyouEN.Senses) != 2 || kyouEN.Senses[0].Glosses[0] != "today" || kyouEN.Senses[1].Glosses[0] != "these days" {
		t.Fatalf("EN 今日 senses = %+v, want strictly 2 EN senses with no blank trailing items", kyouEN.Senses)
	}

	deBatch, err := src.BuildCards(ctx, f.database.ReadQueries(), f.alice, CreateSessionInput{
		SourceKind: SourceCollection,
		Collection: &CollectionSourceRequest{CollectionID: "colVocabLoc0001"},
		Locale:     "de",
		CardTypes:  []CardType{CardVocabMeaning},
	}, nil)
	if err != nil {
		t.Fatalf("BuildCards(de): %v", err)
	}
	kyouDE := findVM(deBatch, "vKyouLocale0001")
	if len(kyouDE.Senses) != 2 || kyouDE.Senses[0].Glosses[0] != "heute" || kyouDE.Senses[1].Glosses[0] != "heutzutage" {
		t.Fatalf("DE 今日 senses = %+v, want strictly 2 DE senses with no EN bleed", kyouDE.Senses)
	}

	// Fallback: vEnFallback has zero DE glosses and zero DE synonyms, so DE card falls back to EN senses.
	enFallbackDE := findVM(deBatch, "vEnFallback0001")
	if len(enFallbackDE.Senses) != 1 || enFallbackDE.Senses[0].Glosses[0] != "teacher" {
		t.Fatalf("DE 先生 fallback senses = %+v, want EN fallback [teacher]", enFallbackDE.Senses)
	}

	// Synonym-only locale override: vEnOnly has zero DE glosses WITH a DE synonym, so
	// Senses must be empty (no EN bleed) and Meanings contains strictly "Schule" (collection).
	enOnlyDE := findVM(deBatch, "vEnOnlyLoc00001")
	if len(enOnlyDE.Senses) != 0 {
		t.Fatalf("DE 学校 senses = %+v, want empty (synonym-only DE)", enOnlyDE.Senses)
	}
	if len(enOnlyDE.Meanings) != 1 || enOnlyDE.Meanings[0].Text != "Schule" || enOnlyDE.Meanings[0].Source != entryoverlay.SourceCollection {
		t.Fatalf("DE 学校 meanings = %+v, want strictly [{Text:Schule Source:collection}]", enOnlyDE.Meanings)
	}

	// Unit edge cases: whitespace-only glosses skipped; active base meanings filter; zero glosses returns empty slice.
	vbBlankAndPrimary := &studycard.VocabBundle{
		Senses: []sqlcgen.VocabSense{
			{ID: 1, SortOrder: 0},
			{ID: 2, SortOrder: 1},
		},
		Glosses: []sqlcgen.ListVocabSenseGlossesByVocabIDsRow{
			{SenseID: 1, Locale: "en", Gloss: "   "},
			{SenseID: 2, Locale: "de", Gloss: "Schule"},
		},
	}
	gotPrimaryFallback := studycard.MapVocabSenseRefs(vbBlankAndPrimary, entryoverlay.EffectiveDeckResult{
		ActiveLocale:          "en",
		ResolvedMeaningLocale: "de",
		Meanings: []entryoverlay.EffectiveMeaning{
			{Locale: "de", Meaning: "Schule", Source: entryoverlay.SourceBase},
		},
	})
	if len(gotPrimaryFallback) != 1 || gotPrimaryFallback[0].Glosses[0] != "Schule" {
		t.Fatalf("primaryLocale fallback senses = %+v, want [Schule]", gotPrimaryFallback)
	}
	vbEmpty := &studycard.VocabBundle{
		Senses: []sqlcgen.VocabSense{{ID: 1, SortOrder: 0}},
		Glosses: []sqlcgen.ListVocabSenseGlossesByVocabIDsRow{
			{SenseID: 1, Locale: "en", Gloss: "  "},
		},
	}
	if got := studycard.MapVocabSenseRefs(vbEmpty, entryoverlay.EffectiveDeckResult{
		ActiveLocale:          "en",
		ResolvedMeaningLocale: "en",
	}); len(got) != 0 {
		t.Fatalf("empty glosses senses = %+v, want empty", got)
	}
}

func TestVocabSensesMeaningSelectionFiltering(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := newStudyFixture(t)
	wq := f.database.WriteQueries()

	colID := f.seedRootCollection(t, f.alice, "colVocabSel0001", "Vocab Meaning Selection", "private", "en", []string{"en"})

	type senseSeed struct {
		sortOrder int64
		pos       []string
		glosses   []string
	}
	kakeruSenses := []senseSeed{
		{sortOrder: 0, pos: []string{"v1", "vt"}, glosses: []string{"to hang", "to hoist"}},
		{sortOrder: 1, pos: []string{"v1", "vi"}, glosses: []string{"to sit", "to take time"}},
		{sortOrder: 2, pos: []string{"exp"}, glosses: []string{"to make a call"}},
	}
	seedKakeru := func(pub string) int64 {
		e, err := wq.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: pub, Kind: "vocab"})
		if err != nil {
			t.Fatalf("CreateLexiconEntry(%s): %v", pub, err)
		}
		if _, err := wq.CreateVocab(ctx, sqlcgen.CreateVocabParams{
			ID: e.ID, DisplayForm: "掛ける", PrimaryReading: "かける", IsCommon: 1, FrequencySortKey: 10,
		}); err != nil {
			t.Fatalf("CreateVocab(%s): %v", pub, err)
		}
		if _, err := wq.InsertVocabReading(ctx, sqlcgen.InsertVocabReadingParams{
			VocabID: e.ID, Reading: "かける", IsPrimary: 1, IsCommon: 1, InfoTags: "[]", PriorityTags: "[]", SortOrder: 0,
		}); err != nil {
			t.Fatalf("InsertVocabReading(%s): %v", pub, err)
		}
		for _, sd := range kakeruSenses {
			s, err := wq.InsertVocabSense(ctx, sqlcgen.InsertVocabSenseParams{VocabID: e.ID, SortOrder: sd.sortOrder})
			if err != nil {
				t.Fatalf("InsertVocabSense(%s): %v", pub, err)
			}
			for i, p := range sd.pos {
				if err := wq.InsertVocabSenseTag(ctx, sqlcgen.InsertVocabSenseTagParams{
					SenseID: s.ID, TagKind: "pos", Code: p, SortOrder: int64(i),
				}); err != nil {
					t.Fatalf("InsertVocabSenseTag(%s): %v", pub, err)
				}
			}
			for i, g := range sd.glosses {
				if err := wq.InsertVocabSenseGloss(ctx, sqlcgen.InsertVocabSenseGlossParams{
					SenseID: s.ID, Locale: "en", Gloss: g, GlossNorm: entryoverlay.NormalizeKey(g), SortOrder: int64(i),
				}); err != nil {
					t.Fatalf("InsertVocabSenseGloss(%s): %v", pub, err)
				}
			}
		}
		return e.ID
	}

	setMeaningOverlay := func(entryID int64, mode string, rules []string, synonyms []string) {
		if err := wq.UpsertCollectionItemOverlayTranslation(ctx, sqlcgen.UpsertCollectionItemOverlayTranslationParams{
			CollectionID:         colID,
			EntryID:              entryID,
			Locale:               "en",
			MeaningSelectionMode: mode,
		}); err != nil {
			t.Fatalf("UpsertCollectionItemOverlayTranslation: %v", err)
		}
		for _, r := range rules {
			if err := wq.InsertCollectionItemOverlayMeaningRule(ctx, sqlcgen.InsertCollectionItemOverlayMeaningRuleParams{
				CollectionID: colID,
				EntryID:      entryID,
				Locale:       "en",
				MeaningNorm:  entryoverlay.NormalizeKey(r),
			}); err != nil {
				t.Fatalf("InsertCollectionItemOverlayMeaningRule(%s): %v", r, err)
			}
		}
		for i, syn := range synonyms {
			if err := wq.InsertCollectionItemOverlaySynonym(ctx, sqlcgen.InsertCollectionItemOverlaySynonymParams{
				CollectionID: colID,
				EntryID:      entryID,
				Locale:       "en",
				SynonymNorm:  entryoverlay.NormalizeKey(syn),
				Synonym:      syn,
				SortOrder:    int64(i),
			}); err != nil {
				t.Fatalf("InsertCollectionItemOverlaySynonym(%s): %v", syn, err)
			}
		}
	}

	// 1. selected_only with "to hang"
	vSelHang := seedKakeru("vSelHang0000001")
	f.addItem(t, colID, vSelHang, 0, f.alice, "all_except_hidden", "")
	setMeaningOverlay(vSelHang, "selected_only", []string{"to hang"}, nil)

	// 2. selected_only with "to make a call" (Sense 2 only)
	vSelCall := seedKakeru("vSelCall0000001")
	f.addItem(t, colID, vSelCall, 1, f.alice, "all_except_hidden", "")
	setMeaningOverlay(vSelCall, "selected_only", []string{"to make a call"}, nil)

	// 3. all_except_hidden hiding "to hoist", "to sit", "to take time"
	vHide := seedKakeru("vHideSome000001")
	f.addItem(t, colID, vHide, 2, f.alice, "all_except_hidden", "")
	setMeaningOverlay(vHide, "all_except_hidden", []string{"to hoist", "to sit", "to take time"}, nil)

	// 4. selected_only with "to hang" + deck synonym "to drape"
	vSelPlusSyn := seedKakeru("vSelPlusSyn0001")
	f.addItem(t, colID, vSelPlusSyn, 3, f.alice, "all_except_hidden", "")
	setMeaningOverlay(vSelPlusSyn, "selected_only", []string{"to hang"}, []string{"to drape"})

	// 5. Synonym-only (selected_only with 0 rules + deck synonym "to drape")
	vSynOnly := seedKakeru("vSynOnly0000001")
	f.addItem(t, colID, vSynOnly, 4, f.alice, "all_except_hidden", "")
	setMeaningOverlay(vSynOnly, "selected_only", nil, []string{"to drape"})

	// 6. Zero active meanings (selected_only with 0 rules and 0 synonyms)
	vZero := seedKakeru("vZeroMean000001")
	f.addItem(t, colID, vZero, 5, f.alice, "all_except_hidden", "")
	setMeaningOverlay(vZero, "selected_only", nil, nil)

	src := NewCollectionCardSource(nil)
	batch, err := src.BuildCards(ctx, f.database.ReadQueries(), f.alice, CreateSessionInput{
		SourceKind: SourceCollection,
		Collection: &CollectionSourceRequest{CollectionID: "colVocabSel0001"},
		Locale:     "en",
		CardTypes:  []CardType{CardVocabMeaning, CardVocabReading},
	}, nil)
	if err != nil {
		t.Fatalf("BuildCards: %v", err)
	}

	findVM := func(entryPub string) (VocabMeaningPayload, bool) {
		for _, c := range batch.Cards {
			if c.CardType == CardVocabMeaning && c.EntryPublicID == entryPub {
				return c.Payload.(VocabMeaningPayload), true
			}
		}
		return VocabMeaningPayload{}, false
	}
	findVR := func(entryPub string) (VocabReadingPayload, bool) {
		for _, c := range batch.Cards {
			if c.CardType == CardVocabReading && c.EntryPublicID == entryPub {
				return c.Payload.(VocabReadingPayload), true
			}
		}
		return VocabReadingPayload{}, false
	}
	assertSenses := func(label string, got []VocabSenseRef, want []VocabSenseRef) {
		t.Helper()
		if got == nil {
			t.Fatalf("%s: senses is nil, want non-nil slice", label)
		}
		if len(got) != len(want) {
			t.Fatalf("%s: len(senses) = %d (%+v), want %d (%+v)", label, len(got), got, len(want), want)
		}
		for i := range want {
			if got[i].SortOrder != want[i].SortOrder {
				t.Fatalf("%s: senses[%d].SortOrder = %d, want %d", label, i, got[i].SortOrder, want[i].SortOrder)
			}
			if len(got[i].POS) != len(want[i].POS) {
				t.Fatalf("%s: senses[%d].POS = %v, want %v", label, i, got[i].POS, want[i].POS)
			}
			for j := range want[i].POS {
				if got[i].POS[j] != want[i].POS[j] {
					t.Fatalf("%s: senses[%d].POS[%d] = %q, want %q", label, i, j, got[i].POS[j], want[i].POS[j])
				}
			}
			if len(got[i].Glosses) != len(want[i].Glosses) {
				t.Fatalf("%s: senses[%d].Glosses = %v, want %v", label, i, got[i].Glosses, want[i].Glosses)
			}
			for j := range want[i].Glosses {
				if got[i].Glosses[j] != want[i].Glosses[j] {
					t.Fatalf("%s: senses[%d].Glosses[%d] = %q, want %q", label, i, j, got[i].Glosses[j], want[i].Glosses[j])
				}
			}
		}
	}

	// 1. selected_only "to hang"
	hangOnly := []VocabSenseRef{{SortOrder: 0, POS: []string{"v1", "vt"}, Glosses: []string{"to hang"}}}
	vm1, ok := findVM("vSelHang0000001")
	if !ok {
		t.Fatal("missing vocab_meaning for vSelHang0000001")
	}
	vr1, ok := findVR("vSelHang0000001")
	if !ok {
		t.Fatal("missing vocab_reading for vSelHang0000001")
	}
	assertSenses("selHang VM", vm1.Senses, hangOnly)
	assertSenses("selHang VR", vr1.Senses, hangOnly)

	// 2. selected_only "to make a call"
	callOnly := []VocabSenseRef{{SortOrder: 2, POS: []string{"exp"}, Glosses: []string{"to make a call"}}}
	vm2, ok := findVM("vSelCall0000001")
	if !ok {
		t.Fatal("missing vocab_meaning for vSelCall0000001")
	}
	vr2, ok := findVR("vSelCall0000001")
	if !ok {
		t.Fatal("missing vocab_reading for vSelCall0000001")
	}
	assertSenses("selCall VM", vm2.Senses, callOnly)
	assertSenses("selCall VR", vr2.Senses, callOnly)

	// 3. all_except_hidden hiding "to hoist", "to sit", "to take time"
	hangAndCall := []VocabSenseRef{
		{SortOrder: 0, POS: []string{"v1", "vt"}, Glosses: []string{"to hang"}},
		{SortOrder: 2, POS: []string{"exp"}, Glosses: []string{"to make a call"}},
	}
	vm3, ok := findVM("vHideSome000001")
	if !ok {
		t.Fatal("missing vocab_meaning for vHideSome000001")
	}
	vr3, ok := findVR("vHideSome000001")
	if !ok {
		t.Fatal("missing vocab_reading for vHideSome000001")
	}
	assertSenses("hideSome VM", vm3.Senses, hangAndCall)
	assertSenses("hideSome VR", vr3.Senses, hangAndCall)

	// 4. selected_only "to hang" + deck synonym "to drape"
	vm4, ok := findVM("vSelPlusSyn0001")
	if !ok {
		t.Fatal("missing vocab_meaning for vSelPlusSyn0001")
	}
	assertSenses("selPlusSyn VM", vm4.Senses, hangOnly)
	if len(vm4.Meanings) != 2 ||
		vm4.Meanings[0].Text != "to hang" || vm4.Meanings[0].Source != entryoverlay.SourceBase ||
		vm4.Meanings[1].Text != "to drape" || vm4.Meanings[1].Source != entryoverlay.SourceCollection {
		t.Fatalf("selPlusSyn VM Meanings = %+v, want [to hang (base), to drape (collection)]", vm4.Meanings)
	}

	// 5. Synonym-only
	vm5, ok := findVM("vSynOnly0000001")
	if !ok {
		t.Fatal("missing vocab_meaning for vSynOnly0000001")
	}
	vr5, ok := findVR("vSynOnly0000001")
	if !ok {
		t.Fatal("missing vocab_reading for vSynOnly0000001")
	}
	assertSenses("synOnly VM", vm5.Senses, []VocabSenseRef{})
	assertSenses("synOnly VR", vr5.Senses, []VocabSenseRef{})
	if len(vm5.Meanings) != 1 || vm5.Meanings[0].Text != "to drape" || vm5.Meanings[0].Source != entryoverlay.SourceCollection {
		t.Fatalf("synOnly VM Meanings = %+v, want [to drape (collection)]", vm5.Meanings)
	}

	// 6. Zero active meanings
	if _, ok := findVM("vZeroMean000001"); ok {
		t.Fatal("expected no vocab_meaning card for vZeroMean000001")
	}
	vr6, ok := findVR("vZeroMean000001")
	if !ok {
		t.Fatal("missing vocab_reading for vZeroMean000001")
	}
	assertSenses("zeroMean VR", vr6.Senses, []VocabSenseRef{})
	if len(vr6.Meanings) != 0 {
		t.Fatalf("zeroMean VR Meanings = %+v, want empty", vr6.Meanings)
	}
}

func TestVocabReadingAnchorDefaultAndExplicitOverride(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := newStudyFixture(t)
	wq := f.database.WriteQueries()

	colID := f.seedRootCollection(t, f.alice, "colVocabRead001", "Vocab Reading Deck", "private", "en", []string{"en"})

	seedKyou := func(pub string) int64 {
		e, err := wq.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: pub, Kind: "vocab"})
		if err != nil {
			t.Fatalf("CreateLexiconEntry(%s): %v", pub, err)
		}
		if _, err := wq.CreateVocab(ctx, sqlcgen.CreateVocabParams{
			ID: e.ID, DisplayForm: "今日", PrimaryReading: "きょう", IsCommon: 1, FrequencySortKey: 1,
		}); err != nil {
			t.Fatalf("CreateVocab(%s): %v", pub, err)
		}
		readings := []struct {
			reading   string
			isPrimary int64
			isCommon  int64
			sortOrder int64
		}{
			{"きょう", 1, 1, 0},
			{"こんにち", 0, 1, 1},
			{"こんち", 0, 0, 2},
			{"こんじつ", 0, 0, 3},
		}
		for _, r := range readings {
			if _, err := wq.InsertVocabReading(ctx, sqlcgen.InsertVocabReadingParams{
				VocabID: e.ID, Reading: r.reading, IsPrimary: r.isPrimary, IsCommon: r.isCommon, InfoTags: "[]", PriorityTags: "[]", SortOrder: r.sortOrder,
			}); err != nil {
				t.Fatalf("InsertVocabReading(%s): %v", r.reading, err)
			}
		}
		s, err := wq.InsertVocabSense(ctx, sqlcgen.InsertVocabSenseParams{VocabID: e.ID, SortOrder: 0})
		if err != nil {
			t.Fatalf("InsertVocabSense: %v", err)
		}
		if err := wq.InsertVocabSenseGloss(ctx, sqlcgen.InsertVocabSenseGlossParams{
			SenseID: s.ID, Locale: "en", Gloss: "today", GlossNorm: "today", SortOrder: 0,
		}); err != nil {
			t.Fatalf("InsertVocabSenseGloss: %v", err)
		}
		return e.ID
	}

	vDefault := seedKyou("vKyouDefault001")
	vWithNote := seedKyou("vKyouNoteOnly01")
	vSelectedMulti := seedKyou("vKyouSelMulti01")
	vSelectedNone := seedKyou("vKyouSelNone001")
	vHiddenOne := seedKyou("vKyouHideOne001")
	vCustomReading := seedKyou("vKyouCustom0001")

	f.addItem(t, colID, vDefault, 0, f.alice, "all_except_hidden", "")
	f.addItem(t, colID, vWithNote, 1, f.alice, "all_except_hidden", "read as whole word")
	f.addItem(t, colID, vSelectedMulti, 2, f.alice, "selected_only", "")
	for _, r := range []string{"きょう", "こんにち"} {
		if err := wq.InsertCollectionItemOverlayReadingRule(ctx, sqlcgen.InsertCollectionItemOverlayReadingRuleParams{
			CollectionID: colID, EntryID: vSelectedMulti, ReadingType: "vocab", Reading: r,
		}); err != nil {
			t.Fatalf("InsertCollectionItemOverlayReadingRule(multi %s): %v", r, err)
		}
	}
	f.addItem(t, colID, vSelectedNone, 3, f.alice, "selected_only", "")
	f.addItem(t, colID, vHiddenOne, 4, f.alice, "all_except_hidden", "")
	if err := wq.InsertCollectionItemOverlayReadingRule(ctx, sqlcgen.InsertCollectionItemOverlayReadingRuleParams{
		CollectionID: colID, EntryID: vHiddenOne, ReadingType: "vocab", Reading: "こんち",
	}); err != nil {
		t.Fatalf("InsertCollectionItemOverlayReadingRule(hide): %v", err)
	}
	f.addItem(t, colID, vCustomReading, 5, f.alice, "all_except_hidden", "")
	if err := wq.InsertCollectionItemOverlayCustomReading(ctx, sqlcgen.InsertCollectionItemOverlayCustomReadingParams{
		CollectionID: colID, EntryID: vCustomReading, ReadingType: "vocab", Reading: "きょー", SortOrder: 10,
	}); err != nil {
		t.Fatalf("InsertCollectionItemOverlayCustomReading: %v", err)
	}

	src := NewCollectionCardSource(nil)
	batch, err := src.BuildCards(ctx, f.database.ReadQueries(), f.alice, CreateSessionInput{
		SourceKind: SourceCollection,
		Collection: &CollectionSourceRequest{CollectionID: "colVocabRead001"},
		CardTypes:  []CardType{CardVocabMeaning, CardVocabReading},
	}, nil)
	if err != nil {
		t.Fatalf("BuildCards: %v", err)
	}

	readingsFor := func(entryPub string) ([]string, bool) {
		for _, c := range batch.Cards {
			if c.CardType == CardVocabReading && c.EntryPublicID == entryPub {
				p := c.Payload.(VocabReadingPayload)
				out := make([]string, len(p.Readings))
				for i, r := range p.Readings {
					out[i] = r.Reading
				}
				return out, true
			}
		}
		return nil, false
	}
	assertReadings := func(entryPub string, want []string) {
		t.Helper()
		got, ok := readingsFor(entryPub)
		if !ok {
			t.Fatalf("missing vocab_reading card for %s", entryPub)
		}
		if len(got) != len(want) {
			t.Fatalf("%s readings = %v, want %v", entryPub, got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("%s readings[%d] = %q, want %q", entryPub, i, got[i], want[i])
			}
		}
	}

	assertReadings("vKyouDefault001", []string{"きょう"})
	assertReadings("vKyouNoteOnly01", []string{"きょう"})
	assertReadings("vKyouSelMulti01", []string{"きょう", "こんにち"})
	if got, ok := readingsFor("vKyouSelNone001"); ok {
		t.Fatalf("expected no vocab_reading card for selected_only empty override, got %v", got)
	}
	assertReadings("vKyouHideOne001", []string{"きょう", "こんにち", "こんじつ"})
	assertReadings("vKyouCustom0001", []string{"きょう", "こんにち", "こんち", "こんじつ", "きょー"})
}

func TestSelectVocabAnchorReadingPriority(t *testing.T) {
	t.Parallel()
	// 1. PrimaryReading column match wins even if another reading has IsPrimary=true.
	got := studycard.SelectVocabAnchorReading(
		&studycard.VocabBundle{Row: sqlcgen.ListVocabByIDsRow{PrimaryReading: "きょう"}},
		[]entryoverlay.EffectiveReading{
			{Reading: "こんにち", IsPrimary: true, SortOrder: 0},
			{Reading: "きょう", IsPrimary: false, SortOrder: 1},
		},
	)
	if len(got) != 1 || got[0].Reading != "きょう" {
		t.Fatalf("PrimaryReading match = %+v, want きょう", got)
	}

	// 2. IsPrimary beats IsCommon when PrimaryReading is not in resolved.
	got = studycard.SelectVocabAnchorReading(
		&studycard.VocabBundle{
			Row: sqlcgen.ListVocabByIDsRow{PrimaryReading: "missing"},
			Readings: []sqlcgen.VocabReading{
				{Reading: "こんにち", IsCommon: 1},
			},
		},
		[]entryoverlay.EffectiveReading{
			{Reading: "こんにち", IsPrimary: false, SortOrder: 0},
			{Reading: "きょう", IsPrimary: true, SortOrder: 1},
		},
	)
	if len(got) != 1 || got[0].Reading != "きょう" {
		t.Fatalf("IsPrimary priority = %+v, want きょう", got)
	}

	// 3. IsCommon (ignoring search_only) beats non-common when no reading is IsPrimary.
	got = studycard.SelectVocabAnchorReading(
		&studycard.VocabBundle{
			Row: sqlcgen.ListVocabByIDsRow{},
			Readings: []sqlcgen.VocabReading{
				{Reading: "こんち", IsCommon: 1, IsSearchOnly: 1},
				{Reading: "こんにち", IsCommon: 1, IsSearchOnly: 0},
			},
		},
		[]entryoverlay.EffectiveReading{
			{Reading: "こんち", SortOrder: 0},
			{Reading: "こんにち", SortOrder: 1},
		},
	)
	if len(got) != 1 || got[0].Reading != "こんにち" {
		t.Fatalf("IsCommon priority = %+v, want こんにち", got)
	}

	// 4. Tie-breaks by SortOrder then lexical Reading when none are primary/common.
	got = studycard.SelectVocabAnchorReading(
		&studycard.VocabBundle{Row: sqlcgen.ListVocabByIDsRow{}},
		[]entryoverlay.EffectiveReading{
			{Reading: "こんじつ", SortOrder: 2},
			{Reading: "こんち", SortOrder: 1},
		},
	)
	if len(got) != 1 || got[0].Reading != "こんち" {
		t.Fatalf("SortOrder tie-break = %+v, want こんち", got)
	}
}
