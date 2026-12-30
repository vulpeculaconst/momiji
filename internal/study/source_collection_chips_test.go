package study

import (
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
)

func seedVocabWithKanji(t *testing.T, f *studyFixture, pub, form, reading, glossDe, glossEn string, kanjiIDs ...int64) int64 {
	t.Helper()
	ctx := t.Context()
	wq := f.database.WriteQueries()

	vEntry, err := wq.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: pub, Kind: "vocab"})
	if err != nil {
		t.Fatalf("CreateLexiconEntry(%s): %v", pub, err)
	}
	if _, err := wq.CreateVocab(ctx, sqlcgen.CreateVocabParams{
		ID: vEntry.ID, DisplayForm: form, PrimaryReading: reading, IsCommon: 1, FrequencySortKey: 1,
	}); err != nil {
		t.Fatalf("CreateVocab(%s): %v", pub, err)
	}
	if _, err := wq.InsertVocabForm(ctx, sqlcgen.InsertVocabFormParams{
		VocabID: vEntry.ID, Form: form, IsPrimary: 1, IsCommon: 1, InfoTags: "[]", PriorityTags: "[]", SortOrder: 0,
	}); err != nil {
		t.Fatalf("InsertVocabForm(%s): %v", pub, err)
	}
	if _, err := wq.InsertVocabReading(ctx, sqlcgen.InsertVocabReadingParams{
		VocabID: vEntry.ID, Reading: reading, IsPrimary: 1, IsCommon: 1, InfoTags: "[]", PriorityTags: "[]", SortOrder: 0,
	}); err != nil {
		t.Fatalf("InsertVocabReading(%s): %v", pub, err)
	}
	sense, err := wq.InsertVocabSense(ctx, sqlcgen.InsertVocabSenseParams{VocabID: vEntry.ID, SortOrder: 0})
	if err != nil {
		t.Fatalf("InsertVocabSense(%s): %v", pub, err)
	}
	if glossDe != "" {
		if err := wq.InsertVocabSenseGloss(ctx, sqlcgen.InsertVocabSenseGlossParams{
			SenseID: sense.ID, Locale: "de", Gloss: glossDe, GlossNorm: strings.ToLower(strings.TrimSpace(glossDe)), SortOrder: 0,
		}); err != nil {
			t.Fatalf("InsertVocabSenseGloss(de %s): %v", pub, err)
		}
	}
	if glossEn != "" {
		if err := wq.InsertVocabSenseGloss(ctx, sqlcgen.InsertVocabSenseGlossParams{
			SenseID: sense.ID, Locale: "en", Gloss: glossEn, GlossNorm: strings.ToLower(strings.TrimSpace(glossEn)), SortOrder: 0,
		}); err != nil {
			t.Fatalf("InsertVocabSenseGloss(en %s): %v", pub, err)
		}
	}
	for i, kid := range kanjiIDs {
		if err := wq.InsertVocabKanji(ctx, sqlcgen.InsertVocabKanjiParams{
			VocabID: vEntry.ID, KanjiID: kid, InPrimaryForm: 1, SortOrder: int64(i),
		}); err != nil {
			t.Fatalf("InsertVocabKanji(%s, %d): %v", pub, i, err)
		}
	}
	return vEntry.ID
}

func setSelectedOnlySynonym(t *testing.T, f *studyFixture, colID, entryID int64, locale, synNorm, syn string) {
	t.Helper()
	ctx := t.Context()
	wq := f.database.WriteQueries()
	if err := wq.UpsertCollectionItemOverlayTranslation(ctx, sqlcgen.UpsertCollectionItemOverlayTranslationParams{
		CollectionID:         colID,
		EntryID:              entryID,
		Locale:               locale,
		MeaningSelectionMode: "selected_only",
	}); err != nil {
		t.Fatalf("UpsertCollectionItemOverlayTranslation: %v", err)
	}
	if err := wq.InsertCollectionItemOverlaySynonym(ctx, sqlcgen.InsertCollectionItemOverlaySynonymParams{
		CollectionID: colID,
		EntryID:      entryID,
		Locale:       locale,
		SynonymNorm:  synNorm,
		Synonym:      syn,
		SortOrder:    0,
	}); err != nil {
		t.Fatalf("InsertCollectionItemOverlaySynonym: %v", err)
	}
}

func addKanjiStroke(t *testing.T, f *studyFixture, kanjiID int64, path string) {
	t.Helper()
	if err := f.database.WriteQueries().InsertKanjiStrokeIgnore(t.Context(), sqlcgen.InsertKanjiStrokeIgnoreParams{
		KanjiID: kanjiID, StrokeIndex: 1, SvgPath: path,
	}); err != nil {
		t.Fatalf("InsertKanjiStrokeIgnore: %v", err)
	}
}

func addKanjiComponent(t *testing.T, f *studyFixture, kanjiID, compID int64, role string, sortOrder int64) {
	t.Helper()
	if err := f.database.WriteQueries().InsertKanjiComponent(t.Context(), sqlcgen.InsertKanjiComponentParams{
		KanjiID: kanjiID, ComponentID: compID, Role: role, SortOrder: sortOrder,
	}); err != nil {
		t.Fatalf("InsertKanjiComponent: %v", err)
	}
}

func TestCollectionCardChipsUseDeckResolvedMeanings(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := newStudyFixture(t)
	wq := f.database.WriteQueries()

	// Canonical entries:
	// - Radical 又 ("again" / "Wieder") with origin kanji 又 ("again" / "wieder")
	// - Kanji 寺 ("Buddhist temple" / "Buddhistischer Tempel") with secondary canonical meaning "Tempel"
	// - Kanji 自 ("oneself" / "eigen")
	// - Kanji 持 ("hold" / "halten") composed of 又 (radical) and 寺 (sub-kanji) and 自 (sub-kanji)
	// - Vocab 自分 ("self" / "selbst") referencing 自
	radAgain := f.seedRadical(t, "rad_chip_again1", "again", "又", "again", "Wieder")
	kTemple := f.seedKanji(t, seedKanjiSpec{pub: "kan_chip_templ1", char: "寺", meaningEn: "Buddhist temple", meaningDe: "Buddhistischer Tempel", on: "ジ", kun: "てら"})
	if _, err := wq.InsertKanjiMeaning(ctx, sqlcgen.InsertKanjiMeaningParams{
		KanjiID: kTemple, Locale: "de", Meaning: "Tempel", IsPrimary: 0, SortOrder: 1,
	}); err != nil {
		t.Fatalf("InsertKanjiMeaning(Tempel): %v", err)
	}
	kSelf := f.seedKanji(t, seedKanjiSpec{pub: "kan_chip_self01", char: "自", meaningEn: "oneself", meaningDe: "eigen", on: "ジ"})
	kHold := f.seedKanji(t, seedKanjiSpec{pub: "kan_chip_hold01", char: "持", meaningEn: "hold", meaningDe: "halten", on: "ジ", kun: "も", kunOkuri: "つ"})
	addKanjiComponent(t, f, kHold, radAgain, "component", 0)
	addKanjiComponent(t, f, kHold, kTemple, "phonetic", 1)
	addKanjiComponent(t, f, kHold, kSelf, "semantic", 2)
	addKanjiStroke(t, f, kHold, "M10,10 L90,90")

	if _, err := wq.UpsertRadicalOriginKanji(ctx, sqlcgen.UpsertRadicalOriginKanjiParams{
		RadicalID: radAgain, KanjiID: kSelf,
	}); err != nil {
		t.Fatalf("UpsertRadicalOriginKanji: %v", err)
	}

	vSelf := seedVocabWithKanji(t, f, "voc_chip_self01", "自分", "じぶん", "selbst", "oneself", kSelf)

	course := f.seedRootCollection(t, f.alice, "col_chip_course", "Course DE", "private", "de", []string{"de", "en"})
	f.addItem(t, course, radAgain, 0, f.alice, "all_except_hidden", "")
	f.addItem(t, course, kTemple, 1, f.alice, "all_except_hidden", "")
	f.addItem(t, course, kSelf, 2, f.alice, "all_except_hidden", "")
	f.addItem(t, course, kHold, 3, f.alice, "all_except_hidden", "")
	f.addItem(t, course, vSelf, 4, f.alice, "all_except_hidden", "")

	// Radical 又 -> synonym-only "rechte Hand"
	setSelectedOnlySynonym(t, f, course, radAgain, "de", "rechte hand", "rechte Hand")
	// Kanji 寺 -> selected_only picking secondary canonical meaning "Tempel"
	if err := wq.UpsertCollectionItemOverlayTranslation(ctx, sqlcgen.UpsertCollectionItemOverlayTranslationParams{
		CollectionID: course, EntryID: kTemple, Locale: "de", MeaningSelectionMode: "selected_only",
	}); err != nil {
		t.Fatalf("UpsertCollectionItemOverlayTranslation(kTemple): %v", err)
	}
	if err := wq.InsertCollectionItemOverlayMeaningRule(ctx, sqlcgen.InsertCollectionItemOverlayMeaningRuleParams{
		CollectionID: course, EntryID: kTemple, Locale: "de", MeaningNorm: "tempel",
	}); err != nil {
		t.Fatalf("InsertCollectionItemOverlayMeaningRule(kTemple): %v", err)
	}
	// Kanji 自 -> synonym-only "selbst"
	setSelectedOnlySynonym(t, f, course, kSelf, "de", "selbst", "selbst")

	src := NewCollectionCardSource(DefaultBuilderRegistry())
	batch, err := src.BuildCards(ctx, f.database.ReadQueries(), f.alice, CreateSessionInput{
		SourceKind: SourceCollection,
		Collection: &CollectionSourceRequest{CollectionID: "col_chip_course"},
		Locale:     "de",
		CardTypes: []CardType{
			CardRadicalNaming,
			CardKanjiMeaning,
			CardKanjiReading,
			CardKanjiWriting,
			CardVocabMeaning,
			CardVocabReading,
		},
	}, nil)
	if err != nil {
		t.Fatalf("BuildCards: %v", err)
	}

	assertHoldComponents := func(cardType CardType, comps []CardComponentRef) {
		t.Helper()
		if len(comps) != 3 {
			t.Fatalf("%s components len = %d, want 3 (%+v)", cardType, len(comps), comps)
		}
		if comps[0].DisplayName != "rechte Hand" {
			t.Fatalf("%s radical chip 又 = %q, want %q", cardType, comps[0].DisplayName, "rechte Hand")
		}
		if comps[1].DisplayName != "Tempel" {
			t.Fatalf("%s sub-kanji chip 寺 = %q, want %q", cardType, comps[1].DisplayName, "Tempel")
		}
		if comps[2].DisplayName != "selbst" {
			t.Fatalf("%s sub-kanji chip 自 = %q, want %q", cardType, comps[2].DisplayName, "selbst")
		}
	}

	var sawRadNaming, sawHoldMeaning, sawHoldReading, sawHoldWriting, sawVocabMeaning, sawVocabReading bool
	for _, c := range batch.Cards {
		switch p := c.Payload.(type) {
		case RadicalNamingPayload:
			if c.EntryPublicID == "rad_chip_again1" {
				sawRadNaming = true
				if p.OriginKanji == nil || p.OriginKanji.PrimaryMeaning != "selbst" {
					t.Fatalf("RadicalNaming OriginKanji = %+v, want PrimaryMeaning=selbst", p.OriginKanji)
				}
			}
		case KanjiMeaningPayload:
			if c.EntryPublicID == "kan_chip_hold01" {
				sawHoldMeaning = true
				assertHoldComponents(c.CardType, p.Components)
			}
		case KanjiReadingPayload:
			if c.EntryPublicID == "kan_chip_hold01" {
				sawHoldReading = true
				assertHoldComponents(c.CardType, p.Components)
			}
		case KanjiWritingPayload:
			if c.EntryPublicID == "kan_chip_hold01" {
				sawHoldWriting = true
				assertHoldComponents(c.CardType, p.Components)
			}
		case VocabMeaningPayload:
			if c.EntryPublicID == "voc_chip_self01" {
				sawVocabMeaning = true
				if len(p.Kanji) != 1 || p.Kanji[0].PrimaryMeaning != "selbst" {
					t.Fatalf("VocabMeaning Kanji chips = %+v, want [selbst]", p.Kanji)
				}
			}
		case VocabReadingPayload:
			if c.EntryPublicID == "voc_chip_self01" {
				sawVocabReading = true
				if len(p.Kanji) != 1 || p.Kanji[0].PrimaryMeaning != "selbst" {
					t.Fatalf("VocabReading Kanji chips = %+v, want [selbst]", p.Kanji)
				}
			}
		}
	}

	if !sawRadNaming || !sawHoldMeaning || !sawHoldReading || !sawHoldWriting || !sawVocabMeaning || !sawVocabReading {
		t.Fatalf("missing expected cards: rad=%v km=%v kr=%v kw=%v vm=%v vr=%v",
			sawRadNaming, sawHoldMeaning, sawHoldReading, sawHoldWriting, sawVocabMeaning, sawVocabReading)
	}
}

func TestCollectionCardChipsInheritEarlierUnitAndRespectLocalOverride(t *testing.T) {
	t.Parallel()
	f := newStudyFixture(t)

	radHand := f.seedRadical(t, "rad_inh_hand001", "hand", "又", "again", "Wieder")
	kSelf := f.seedKanji(t, seedKanjiSpec{pub: "kan_inh_self001", char: "自", meaningEn: "oneself", meaningDe: "eigen", on: "ジ"})
	kTarget := f.seedKanji(t, seedKanjiSpec{pub: "kan_inh_targ001", char: "臭", meaningEn: "smell", meaningDe: "riechen", on: "シュウ"})
	addKanjiComponent(t, f, kTarget, radHand, "component", 0)
	addKanjiComponent(t, f, kTarget, kSelf, "semantic", 1)

	course := f.seedRootCollection(t, f.alice, "col_inh_course1", "Course", "private", "de", []string{"de"})
	unit1 := f.seedChildCollection(t, f.alice, course, 0, "col_inh_unit001", "Unit 1")
	unit2 := f.seedChildCollection(t, f.alice, course, 1, "col_inh_unit002", "Unit 2")

	// Unit 1 defines overrides for both 又 and 自.
	f.addItem(t, unit1, radHand, 0, f.alice, "all_except_hidden", "")
	setSelectedOnlySynonym(t, f, unit1, radHand, "de", "rechte hand", "rechte Hand")
	f.addItem(t, unit1, kSelf, 1, f.alice, "all_except_hidden", "")
	setSelectedOnlySynonym(t, f, unit1, kSelf, "de", "selbst", "selbst")

	// Unit 2 only contains kTarget + its own override for 自 ("ich selbst"), NOT 又.
	f.addItem(t, unit2, kSelf, 0, f.alice, "all_except_hidden", "")
	setSelectedOnlySynonym(t, f, unit2, kSelf, "de", "ich selbst", "ich selbst")
	f.addItem(t, unit2, kTarget, 1, f.alice, "all_except_hidden", "")

	src := NewCollectionCardSource(DefaultBuilderRegistry())
	batch, err := src.BuildCards(t.Context(), f.database.ReadQueries(), f.alice, CreateSessionInput{
		SourceKind: SourceCollection,
		Collection: &CollectionSourceRequest{CollectionID: "col_inh_unit002", IncludeSubcollections: false},
		Locale:     "de",
		CardTypes:  []CardType{CardKanjiMeaning},
	}, nil)
	if err != nil {
		t.Fatalf("BuildCards unit2: %v", err)
	}

	var targetPayload *KanjiMeaningPayload
	for _, c := range batch.Cards {
		if c.EntryPublicID == "kan_inh_targ001" && c.CardType == CardKanjiMeaning {
			p := c.Payload.(KanjiMeaningPayload)
			targetPayload = &p
		}
	}
	if targetPayload == nil || len(targetPayload.Components) != 2 {
		t.Fatalf("expected 2 components on kTarget, got %+v", targetPayload)
	}
	if targetPayload.Components[0].DisplayName != "rechte Hand" {
		t.Fatalf("expected 又 inherited from Unit 1 ('rechte Hand'), got %q", targetPayload.Components[0].DisplayName)
	}
	if targetPayload.Components[1].DisplayName != "ich selbst" {
		t.Fatalf("expected 自 overridden by Unit 2 ('ich selbst'), got %q", targetPayload.Components[1].DisplayName)
	}
}

func TestCollectionCardChipsSurviveMaxEntriesTruncation(t *testing.T) {
	t.Parallel()
	f := newStudyFixture(t)

	radAgain := f.seedRadical(t, "rad_max_again01", "again-max", "又", "again", "Wieder")
	kParent := f.seedKanji(t, seedKanjiSpec{pub: "kan_max_parent1", char: "取", meaningEn: "take", meaningDe: "nehmen", on: "シュ", compID: radAgain, compRole: "component"})

	course := f.seedRootCollection(t, f.alice, "col_max_course1", "Course Max", "private", "de", []string{"de"})
	// Put kParent FIRST (sort_order=0) and radAgain SECOND (sort_order=1).
	// With MaxEntries=1 in deck order, radAgain is truncated from studyItems,
	// yet its deck overlay MUST still resolve for kParent's component chip.
	f.addItem(t, course, kParent, 0, f.alice, "all_except_hidden", "")
	f.addItem(t, course, radAgain, 1, f.alice, "all_except_hidden", "")
	setSelectedOnlySynonym(t, f, course, radAgain, "de", "rechte hand", "rechte Hand")

	maxEntries := 1
	src := NewCollectionCardSource(DefaultBuilderRegistry())
	batch, err := src.BuildCards(t.Context(), f.database.ReadQueries(), f.alice, CreateSessionInput{
		SourceKind: SourceCollection,
		Collection: &CollectionSourceRequest{CollectionID: "col_max_course1"},
		Locale:     "de",
		MaxEntries: &maxEntries,
		Order:      OrderDeckInterleaved,
		CardTypes:  []CardType{CardKanjiMeaning},
	}, rand.New(rand.NewPCG(1, 2)))
	if err != nil {
		t.Fatalf("BuildCards capped: %v", err)
	}
	if len(batch.Cards) != 1 || batch.Cards[0].EntryPublicID != "kan_max_parent1" {
		t.Fatalf("expected only kParent card, got %+v", batch.Cards)
	}
	p := batch.Cards[0].Payload.(KanjiMeaningPayload)
	if len(p.Components) != 1 || p.Components[0].DisplayName != "rechte Hand" {
		t.Fatalf("expected truncated component overlay 'rechte Hand', got %+v", p.Components)
	}
}

func TestCollectionCardChipsPrimaryLocaleFallbackAndEmptyOverlayGuard(t *testing.T) {
	t.Parallel()
	f := newStudyFixture(t)
	wq := f.database.WriteQueries()
	ctx := t.Context()

	// Kanji only has a DE meaning (no EN meaning).
	kDeOnly := f.seedKanji(t, seedKanjiSpec{pub: "kan_fb_deonly01", char: "森", meaningDe: "Wald", on: "シン"})
	// Radical with origin kanji kDeOnly.
	radDe := f.seedRadical(t, "rad_fb_de000001", "de-rad", "木", "tree", "Baum")
	if _, err := wq.UpsertRadicalOriginKanji(ctx, sqlcgen.UpsertRadicalOriginKanjiParams{
		RadicalID: radDe, KanjiID: kDeOnly,
	}); err != nil {
		t.Fatalf("UpsertRadicalOriginKanji: %v", err)
	}
	// Vocab referencing kDeOnly.
	vForest := seedVocabWithKanji(t, f, "voc_fb_forest01", "森林", "しんりん", "Waldgebiet", "forest", kDeOnly)

	// Radical with an empty selected_only overlay (no rules, no synonyms) must fall back to canonical name.
	radEmptyOv := f.seedRadical(t, "rad_fb_emptyov1", "empty-ov", "口", "mouth", "Mund")
	kWithEmptyRad := f.seedKanji(t, seedKanjiSpec{pub: "kan_fb_empcomp1", char: "古", meaningEn: "old", meaningDe: "alt", on: "コ", compID: radEmptyOv})

	// Primary locale is "de", both "de" and "en" enabled, requested locale is "en".
	course := f.seedRootCollection(t, f.alice, "col_fb_course01", "Fallback Course", "private", "de", []string{"de", "en"})
	f.addItem(t, course, radDe, 0, f.alice, "all_except_hidden", "")
	f.addItem(t, course, vForest, 1, f.alice, "all_except_hidden", "")
	f.addItem(t, course, radEmptyOv, 2, f.alice, "all_except_hidden", "")
	f.addItem(t, course, kWithEmptyRad, 3, f.alice, "all_except_hidden", "")
	if err := wq.UpsertCollectionItemOverlayTranslation(ctx, sqlcgen.UpsertCollectionItemOverlayTranslationParams{
		CollectionID: course, EntryID: radEmptyOv, Locale: "en", MeaningSelectionMode: "selected_only",
	}); err != nil {
		t.Fatalf("UpsertCollectionItemOverlayTranslation(empty): %v", err)
	}

	src := NewCollectionCardSource(DefaultBuilderRegistry())
	batch, err := src.BuildCards(ctx, f.database.ReadQueries(), f.alice, CreateSessionInput{
		SourceKind: SourceCollection,
		Collection: &CollectionSourceRequest{CollectionID: "col_fb_course01"},
		Locale:     "en",
		CardTypes:  []CardType{CardRadicalNaming, CardVocabMeaning, CardKanjiMeaning},
	}, nil)
	if err != nil {
		t.Fatalf("BuildCards fallback: %v", err)
	}

	var sawRad, sawVocab, sawKanji bool
	for _, c := range batch.Cards {
		switch p := c.Payload.(type) {
		case RadicalNamingPayload:
			if c.EntryPublicID == "rad_fb_de000001" {
				sawRad = true
				if p.OriginKanji == nil || p.OriginKanji.PrimaryMeaning != "Wald" {
					t.Fatalf("OriginKanji primaryLocale fallback = %+v, want Wald", p.OriginKanji)
				}
			}
		case VocabMeaningPayload:
			if c.EntryPublicID == "voc_fb_forest01" {
				sawVocab = true
				if len(p.Kanji) != 1 || p.Kanji[0].PrimaryMeaning != "Wald" {
					t.Fatalf("VocabKanji primaryLocale fallback = %+v, want [Wald]", p.Kanji)
				}
			}
		case KanjiMeaningPayload:
			if c.EntryPublicID == "kan_fb_empcomp1" {
				sawKanji = true
				if len(p.Components) != 1 || p.Components[0].DisplayName != "mouth" {
					t.Fatalf("empty overlay component chip = %+v, want canonical 'mouth'", p.Components)
				}
			}
		}
	}
	if !sawRad || !sawVocab || !sawKanji {
		t.Fatalf("missing expected cards: rad=%v vocab=%v kanji=%v", sawRad, sawVocab, sawKanji)
	}
}

func TestCollectionCardChipsIsolateOtherUsersOtherTreesAndPersonalOverlays(t *testing.T) {
	t.Parallel()
	f := newStudyFixture(t)
	wq := f.database.WriteQueries()
	ctx := t.Context()

	radMouth := f.seedRadical(t, "rad_iso_mouth01", "iso-mouth", "口", "mouth", "Mund")
	kOrigin := f.seedKanji(t, seedKanjiSpec{pub: "kan_iso_origin1", char: "古", meaningEn: "old", meaningDe: "alt", on: "コ", compID: radMouth})
	if _, err := wq.UpsertRadicalOriginKanji(ctx, sqlcgen.UpsertRadicalOriginKanjiParams{
		RadicalID: radMouth, KanjiID: kOrigin,
	}); err != nil {
		t.Fatalf("UpsertRadicalOriginKanji: %v", err)
	}
	vWord := seedVocabWithKanji(t, f, "voc_iso_word001", "古い", "ふるい", "alt", "old", kOrigin)

	// Target deck owned by Alice with NO overlays of its own.
	targetDeck := f.seedRootCollection(t, f.alice, "col_iso_target1", "Alice Target", "private", "de", []string{"de"})
	f.addItem(t, targetDeck, radMouth, 0, f.alice, "all_except_hidden", "")
	f.addItem(t, targetDeck, kOrigin, 1, f.alice, "all_except_hidden", "")
	f.addItem(t, targetDeck, vWord, 2, f.alice, "all_except_hidden", "")

	// 1. Bob's private deck with overlays for the exact same entries.
	bobDeck := f.seedRootCollection(t, f.bob, "col_iso_bob0001", "Bob Private", "private", "de", []string{"de"})
	f.addItem(t, bobDeck, radMouth, 0, f.bob, "all_except_hidden", "")
	setSelectedOnlySynonym(t, f, bobDeck, radMouth, "de", "bob-mouth", "Bob-Mund")
	f.addItem(t, bobDeck, kOrigin, 1, f.bob, "all_except_hidden", "")
	setSelectedOnlySynonym(t, f, bobDeck, kOrigin, "de", "bob-old", "Bob-Alt")

	// 2. Alice's UNRELATED deck tree with overlays for the exact same entries.
	otherAliceDeck := f.seedRootCollection(t, f.alice, "col_iso_other01", "Alice Other", "private", "de", []string{"de"})
	f.addItem(t, otherAliceDeck, radMouth, 0, f.alice, "all_except_hidden", "")
	setSelectedOnlySynonym(t, f, otherAliceDeck, radMouth, "de", "other-mouth", "Other-Mund")
	f.addItem(t, otherAliceDeck, kOrigin, 1, f.alice, "all_except_hidden", "")
	setSelectedOnlySynonym(t, f, otherAliceDeck, kOrigin, "de", "other-old", "Other-Alt")

	// 3. Alice's personal user_overlays for the exact same entries.
	for _, entryID := range []int64{radMouth, kOrigin} {
		if _, err := wq.UpsertOwnOverlay(ctx, sqlcgen.UpsertOwnOverlayParams{
			UserID:               f.alice.UserID.Int64(),
			EntryID:              entryID,
			ReadingSelectionMode: "all_except_hidden",
			MeaningSelectionMode: "selected_only",
			CreatedAt:            1,
			UpdatedAt:            1,
		}); err != nil {
			t.Fatalf("UpsertOwnOverlay(%d): %v", entryID, err)
		}
		if err := wq.InsertOwnOverlaySynonym(ctx, sqlcgen.InsertOwnOverlaySynonymParams{
			UserID:      f.alice.UserID.Int64(),
			EntryID:     entryID,
			Synonym:     "Personal-Leak",
			SynonymNorm: "personal-leak",
			SortOrder:   0,
			CreatedAt:   1,
		}); err != nil {
			t.Fatalf("InsertOwnOverlaySynonym(%d): %v", entryID, err)
		}
	}

	src := NewCollectionCardSource(DefaultBuilderRegistry())
	batch, err := src.BuildCards(ctx, f.database.ReadQueries(), f.alice, CreateSessionInput{
		SourceKind: SourceCollection,
		Collection: &CollectionSourceRequest{CollectionID: "col_iso_target1"},
		Locale:     "de",
		CardTypes:  []CardType{CardKanjiMeaning, CardRadicalNaming, CardVocabMeaning},
	}, nil)
	if err != nil {
		t.Fatalf("BuildCards target: %v", err)
	}

	var sawKanji, sawRad, sawVocab bool
	for _, c := range batch.Cards {
		switch p := c.Payload.(type) {
		case KanjiMeaningPayload:
			if c.EntryPublicID == "kan_iso_origin1" {
				sawKanji = true
				if len(p.Components) != 1 || p.Components[0].DisplayName != "Mund" {
					t.Fatalf("kanji component chip leaked overlay: got %+v, want canonical 'Mund'", p.Components)
				}
			}
		case RadicalNamingPayload:
			if c.EntryPublicID == "rad_iso_mouth01" {
				sawRad = true
				if p.OriginKanji == nil || p.OriginKanji.PrimaryMeaning != "alt" {
					t.Fatalf("radical OriginKanji leaked overlay: got %+v, want canonical 'alt'", p.OriginKanji)
				}
			}
		case VocabMeaningPayload:
			if c.EntryPublicID == "voc_iso_word001" {
				sawVocab = true
				if len(p.Kanji) != 1 || p.Kanji[0].PrimaryMeaning != "alt" {
					t.Fatalf("vocab constituent kanji chip leaked overlay: got %+v, want canonical 'alt'", p.Kanji)
				}
			}
		}
	}
	if !sawKanji || !sawRad || !sawVocab {
		t.Fatalf("missing expected cards: kanji=%v rad=%v vocab=%v", sawKanji, sawRad, sawVocab)
	}
}
