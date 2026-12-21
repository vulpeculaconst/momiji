package study

import (
	"database/sql"
	"encoding/json"
	"math/rand/v2"
	"testing"

	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
)

func TestVocabBuildersAndAutoSkipRules(t *testing.T) {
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
		CollectionID: col.ID, EntryID: vGakusei.ID, ParentEntryID: sql.NullInt64{Int64: kEntry.ID, Valid: true}, SortOrder: 0, ReadingSelectionMode: "all_except_hidden",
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
