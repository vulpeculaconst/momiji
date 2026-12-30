package study

import (
	"database/sql"
	"encoding/json"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/internal/studycard"
)

func TestDefaultCardTypesAndBuilderRegistryOrder(t *testing.T) {
	t.Parallel()
	want := []CardType{
		CardRadicalNaming,
		CardKanjiMeaning,
		CardKanjiReading,
		CardKanjiWriting,
		CardVocabMeaning,
		CardVocabReading,
	}
	if !slices.Equal(DefaultCardTypes, want) {
		t.Fatalf("DefaultCardTypes = %v, want %v", DefaultCardTypes, want)
	}
	for _, ct := range want {
		if !ct.Valid() {
			t.Fatalf("expected %q to be valid", ct)
		}
	}
	reg := DefaultBuilderRegistry()
	if !slices.Equal(reg.Order(), want) {
		t.Fatalf("DefaultBuilderRegistry order = %v, want %v", reg.Order(), want)
	}
}

func TestRadicalNamingBuilder(t *testing.T) {
	t.Parallel()
	kx := 72
	colID := int64(7)
	origin := &RadicalOriginKanjiRef{
		EntryID:        "kan_sun00000001",
		Character:      "日",
		PrimaryMeaning: "sun",
	}
	subject := SubjectContext{
		EntryID:                  11,
		EntryPublicID:            "rad_sun00000001",
		EntryKind:                entryoverlay.EntryKindRadical,
		Character:                "日",
		Slug:                     "sun",
		JapaneseName:             "ひ",
		StrokeCount:              4,
		KangxiNumber:             &kx,
		Positions:                []string{"hen", "standalone"},
		OriginKanji:              origin,
		SourceCollectionID:       &colID,
		SourceCollectionPublicID: "col_rad00000001",
		SourceCollectionTitle:    "Radicals 1",
		Effective: entryoverlay.EffectiveDeckResult{
			ActiveLocale:          "de",
			ResolvedMeaningLocale: "en",
			Meanings: []entryoverlay.EffectiveMeaning{
				{Locale: "en", Meaning: "Sun", IsPrimary: true, Source: entryoverlay.SourceBase},
				{Locale: "en", Meaning: "Day", IsPrimary: false, Source: entryoverlay.SourceCollection},
			},
			MeaningMnemonic:       testDoc(t, "A window to the sun."),
			MeaningMnemonicLocale: "en",
			MeaningMnemonicSource: entryoverlay.SourceBase,
			DeckNote:              testDoc(t, "Watch narrow form."),
		},
	}

	b := RadicalNamingBuilder{}
	cards := b.Build(subject)
	if len(cards) != 1 {
		t.Fatalf("len(cards) = %d, want 1", len(cards))
	}
	c := cards[0]
	if c.CardType != CardRadicalNaming || c.FacetKey != "name" || c.PayloadVersion != PayloadVersionV1 {
		t.Fatalf("unexpected envelope: %+v", c)
	}
	p, ok := c.Payload.(RadicalNamingPayload)
	if !ok {
		t.Fatalf("unexpected payload type %T", c.Payload)
	}
	if p.Character != "日" || p.Slug != "sun" || p.JapaneseName != "ひ" || p.StrokeCount != 4 {
		t.Fatalf("unexpected radical metadata: %+v", p)
	}
	if p.KangxiNumber == nil || *p.KangxiNumber != 72 {
		t.Fatalf("unexpected kangxiNumber: %v", p.KangxiNumber)
	}
	if !slices.Equal(p.Positions, []string{"hen", "standalone"}) {
		t.Fatalf("unexpected positions: %v", p.Positions)
	}
	if p.OriginKanji == nil || p.OriginKanji.EntryID != "kan_sun00000001" || p.OriginKanji.PrimaryMeaning != "sun" {
		t.Fatalf("unexpected originKanji: %+v", p.OriginKanji)
	}
	if p.ActiveLocale != "de" || p.ResolvedMeaningLocale != "en" || len(p.Meanings) != 2 {
		t.Fatalf("unexpected locale/meanings: %+v", p)
	}
	if docText(p.DeckNote) != "Watch narrow form." || p.SourceCollectionTitle != "Radicals 1" {
		t.Fatalf("missing deck fields: %+v", p)
	}

	// Mutating input slices/pointers does not alias emitted payload.
	subject.Positions[0] = "changed"
	*subject.KangxiNumber = 99
	subject.OriginKanji.PrimaryMeaning = "changed"
	if p.Positions[0] != "hen" || *p.KangxiNumber != 72 || p.OriginKanji.PrimaryMeaning != "sun" {
		t.Fatalf("payload aliased input mutable fields: %+v", p)
	}

	// Glyphless radicals (empty and whitespace-only) are skipped.
	for _, ch := range []string{"", "   "} {
		s := subject
		s.Character = ch
		if got := b.Build(s); len(got) != 0 {
			t.Fatalf("expected glyphless radical %q skipped, got %d", ch, len(got))
		}
	}

	// Empty meanings skipped.
	noMean := subject
	noMean.Effective.Meanings = nil
	if got := b.Build(noMean); len(got) != 0 {
		t.Fatalf("expected 0 cards for empty meanings, got %d", len(got))
	}

	// Non-radical skipped.
	kanjiSubj := subject
	kanjiSubj.EntryKind = entryoverlay.EntryKindKanji
	if got := b.Build(kanjiSubj); len(got) != 0 {
		t.Fatalf("expected 0 cards for non-radical, got %d", len(got))
	}

	// Nil positions becomes non-nil empty slice; nil origin kanji stays nil.
	noPos := subject
	noPos.Positions = nil
	noPos.OriginKanji = nil
	gotNoPos := b.Build(noPos)
	if len(gotNoPos) != 1 {
		t.Fatalf("expected 1 card for noPos, got %+v", gotNoPos)
	}
	noPosPayload := gotNoPos[0].Payload.(RadicalNamingPayload)
	if noPosPayload.Positions == nil || len(noPosPayload.Positions) != 0 {
		t.Fatalf("expected non-nil empty positions slice, got %+v", noPosPayload.Positions)
	}
	if noPosPayload.OriginKanji != nil {
		t.Fatalf("expected nil OriginKanji, got %+v", noPosPayload.OriginKanji)
	}
}

func TestKanjiWritingBuilder(t *testing.T) {
	t.Parallel()
	jlpt := 5
	grade := 1
	radChar := "一"
	paths := []string{"M10,20 L90,20", "M50,10 L50,90"}
	subject := SubjectContext{
		EntryID:                  21,
		EntryPublicID:            "kan_ten00000001",
		EntryKind:                entryoverlay.EntryKindKanji,
		Character:                "十",
		StrokeCount:              0, // Must fall back to len(StrokePaths).
		StrokePaths:              paths,
		JLPTLevel:                &jlpt,
		JoyoGrade:                &grade,
		SourceCollectionPublicID: "col_wri00000001",
		SourceCollectionTitle:    "Writing 1",
		Effective: entryoverlay.EffectiveDeckResult{
			ActiveLocale:          "en",
			ResolvedMeaningLocale: "en",
			Meanings: []entryoverlay.EffectiveMeaning{
				{Locale: "en", Meaning: "ten", IsPrimary: true, Source: entryoverlay.SourceBase},
			},
			Readings: []entryoverlay.EffectiveReading{
				{ReadingType: entryoverlay.ReadingTypeOn, Reading: "ジュウ", Okurigana: "", IsPrimary: true, Source: entryoverlay.SourceBase},
				{ReadingType: entryoverlay.ReadingTypeKun, Reading: "とお", Okurigana: "か", IsPrimary: true, Source: entryoverlay.SourceBase},
			},
			MeaningMnemonic:       testDoc(t, "Cross two lines to make ten."),
			MeaningMnemonicLocale: "en",
			MeaningMnemonicSource: entryoverlay.SourceCollection,
			DeckNote:              testDoc(t, "Horizontal first."),
		},
		Components: []CardComponentRef{
			{ComponentID: "rad_one00000001", Kind: entryoverlay.EntryKindRadical, Character: &radChar, DisplayName: "One", Role: "component", SortOrder: 0},
		},
	}

	b := KanjiWritingBuilder{}
	cards := b.Build(subject)
	if len(cards) != 1 {
		t.Fatalf("len(cards) = %d, want 1", len(cards))
	}
	c := cards[0]
	if c.CardType != CardKanjiWriting || c.FacetKey != "writing" || c.PayloadVersion != PayloadVersionV1 {
		t.Fatalf("unexpected envelope: %+v", c)
	}
	p, ok := c.Payload.(KanjiWritingPayload)
	if !ok {
		t.Fatalf("unexpected payload type %T", c.Payload)
	}
	if p.StrokeCount != 2 || !slices.Equal(p.StrokePaths, paths) {
		t.Fatalf("expected strokeCount fallback 2 and paths preserved, got %+v", p)
	}
	if !slices.Equal(p.Meanings, []string{"ten"}) {
		t.Fatalf("unexpected meanings: %v", p.Meanings)
	}
	if len(p.Readings) != 2 ||
		p.Readings[0] != (WritingReadingCue{ReadingType: entryoverlay.ReadingTypeOn, Reading: "ジュウ", Okurigana: ""}) ||
		p.Readings[1] != (WritingReadingCue{ReadingType: entryoverlay.ReadingTypeKun, Reading: "とお", Okurigana: "か"}) {
		t.Fatalf("unexpected readings: %+v", p.Readings)
	}
	if len(p.Components) != 1 || p.Components[0].DisplayName != "One" {
		t.Fatalf("unexpected components: %+v", p.Components)
	}
	if p.JLPTLevel == nil || *p.JLPTLevel != 5 || p.JoyoGrade == nil || *p.JoyoGrade != 1 {
		t.Fatalf("unexpected jlpt/grade: %+v", p)
	}

	// Explicit positive StrokeCount preserved.
	explicit := subject
	explicit.StrokeCount = 9
	if got := b.Build(explicit)[0].Payload.(KanjiWritingPayload).StrokeCount; got != 9 {
		t.Fatalf("expected explicit strokeCount 9 preserved, got %d", got)
	}

	// Strokeless kanji skipped (no freehand fallback).
	strokeless := subject
	strokeless.StrokePaths = nil
	if got := b.Build(strokeless); len(got) != 0 {
		t.Fatalf("expected 0 cards for strokeless kanji, got %d", len(got))
	}

	// Non-kanji skipped.
	radSubj := subject
	radSubj.EntryKind = entryoverlay.EntryKindRadical
	if got := b.Build(radSubj); len(got) != 0 {
		t.Fatalf("expected 0 cards for non-kanji, got %d", len(got))
	}
}

func TestRadicalAndWritingCodecAndDTORoundTrip(t *testing.T) {
	t.Parallel()
	kx := 85
	jlpt := 4
	rnPayload := RadicalNamingPayload{
		Character:             "水",
		Slug:                  "water",
		JapaneseName:          "みず",
		StrokeCount:           4,
		KangxiNumber:          &kx,
		Positions:             []string{"standalone"},
		OriginKanji:           &RadicalOriginKanjiRef{EntryID: "kan_water000001", Character: "水", PrimaryMeaning: "water"},
		ActiveLocale:          "en",
		ResolvedMeaningLocale: "en",
		Meanings:              []MeaningItem{{Text: "Water", IsPrimary: true, Source: entryoverlay.SourceBase}},
		UserSynonyms:          []string{"ShouldNotPersist"},
		MeaningMnemonic:       testDoc(t, "Splashing water."),
		MeaningMnemonicLocale: "en",
		MeaningMnemonicSource: entryoverlay.SourceBase,
		UserMeaningMnemonic:   testDoc(t, "ShouldNotPersistEither"),
		DeckNote:              testDoc(t, "Watch variant."),
		SourceCollectionID:    "col_1",
		SourceCollectionTitle: "Radicals",
	}

	encRN, err := encodeCardPayload(CardRadicalNaming, rnPayload)
	if err != nil {
		t.Fatalf("encode radical_naming: %v", err)
	}
	for _, forbidden := range []string{"userSynonyms", "userMeaningMnemonic", "ShouldNotPersist"} {
		if strings.Contains(encRN, forbidden) {
			t.Fatalf("encoded radical_naming unexpectedly contains %q: %s", forbidden, encRN)
		}
	}
	decRN, err := DecodeCardPayload(CardRadicalNaming, PayloadVersionV1, []byte(encRN))
	if err != nil {
		t.Fatalf("decode radical_naming: %v", err)
	}
	gotRN := decRN.(RadicalNamingPayload)
	if gotRN.Character != "水" || gotRN.KangxiNumber == nil || *gotRN.KangxiNumber != 85 || gotRN.OriginKanji == nil || gotRN.OriginKanji.EntryID != "kan_water000001" {
		t.Fatalf("unexpected decoded radical_naming: %+v", gotRN)
	}
	if gotRN.UserSynonyms != nil || gotRN.UserMeaningMnemonic != nil {
		t.Fatalf("expected live user overlay fields empty after decode, got %+v", gotRN)
	}

	kwPayload := KanjiWritingPayload{
		Character:             "水",
		StrokeCount:           4,
		StrokePaths:           []string{"M52,15 L52,85", "M20,45 L35,45"},
		ActiveLocale:          "en",
		ResolvedMeaningLocale: "en",
		Meanings:              []string{"water"},
		Readings:              []WritingReadingCue{{ReadingType: entryoverlay.ReadingTypeKun, Reading: "みず", Okurigana: ""}},
		MeaningMnemonic:       testDoc(t, "River flow."),
		MeaningMnemonicLocale: "en",
		MeaningMnemonicSource: entryoverlay.SourceBase,
		UserMeaningMnemonic:   testDoc(t, "ShouldNotPersist"),
		Components:            []CardComponentRef{},
		JLPTLevel:             &jlpt,
		SourceCollectionID:    "col_1",
		SourceCollectionTitle: "Nature",
	}
	encKW, err := encodeCardPayload(CardKanjiWriting, kwPayload)
	if err != nil {
		t.Fatalf("encode kanji_writing: %v", err)
	}
	for _, forbidden := range []string{"userMeaningMnemonic", "ShouldNotPersist"} {
		if strings.Contains(encKW, forbidden) {
			t.Fatalf("encoded kanji_writing unexpectedly contains %q: %s", forbidden, encKW)
		}
	}
	decKW, err := DecodeCardPayload(CardKanjiWriting, PayloadVersionV1, []byte(encKW))
	if err != nil {
		t.Fatalf("decode kanji_writing: %v", err)
	}
	gotKW := decKW.(KanjiWritingPayload)
	if len(gotKW.StrokePaths) != 2 || len(gotKW.Readings) != 1 || gotKW.Readings[0].ReadingType != entryoverlay.ReadingTypeKun {
		t.Fatalf("unexpected decoded kanji_writing: %+v", gotKW)
	}
	if gotKW.Components == nil {
		t.Fatalf("expected non-nil Components slice on decoded kanji_writing")
	}

	// Verify StudyCardDTO and NullableStudyCardDTO round-trip and non-null empty arrays.
	for _, card := range []Card{
		{ID: "crd_rn1", CardType: CardRadicalNaming, FacetKey: "name", EntryID: "rad_1", EntryKind: entryoverlay.EntryKindRadical, Status: CardPending, Payload: gotRN},
		{ID: "crd_kw1", CardType: CardKanjiWriting, FacetKey: "writing", EntryID: "kan_1", EntryKind: entryoverlay.EntryKindKanji, Status: CardPending, Payload: gotKW},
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
		var nullableRT NullableStudyCardDTO
		if err := json.Unmarshal(raw, &nullableRT); err != nil || nullableRT.Card == nil || nullableRT.Card.CardType != string(card.CardType) {
			t.Fatalf("NullableStudyCardDTO round-trip failed for %s: %+v err=%v", card.CardType, nullableRT, err)
		}
		if card.CardType == CardRadicalNaming {
			if !strings.Contains(string(raw), `"userSynonyms":[]`) {
				t.Fatalf("expected empty userSynonyms serialized as [], got %s", string(raw))
			}
		}
		if card.CardType == CardKanjiWriting {
			if !strings.Contains(string(raw), `"components":[]`) {
				t.Fatalf("expected empty components serialized as [], got %s", string(raw))
			}
		}
	}
}

func TestCollectionSourceRadicalsAndConditionalStrokes(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := newStudyFixture(t)
	wq := f.database.WriteQueries()

	// Seed origin kanji with EN + DE meanings and 2 strokes.
	kSun := f.seedKanji(t, seedKanjiSpec{pub: "kan_origsun0001", char: "日", meaningEn: "sun", meaningDe: "Sonne", on: "ニチ", kun: "ひ"})
	for idx, path := range []string{"M10,10 L10,90", "M10,10 L90,10"} {
		if err := wq.InsertKanjiStrokeIgnore(ctx, sqlcgen.InsertKanjiStrokeIgnoreParams{
			KanjiID:     kSun,
			StrokeIndex: int64(idx + 1),
			SvgPath:     path,
		}); err != nil {
			t.Fatalf("InsertKanjiStrokeIgnore: %v", err)
		}
	}

	// Seed radical with character, Kangxi number, japanese_name, positions, origin kanji.
	radEntry, err := wq.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: "rad_origsun0001", Kind: "radical"})
	if err != nil {
		t.Fatalf("CreateLexiconEntry(rad): %v", err)
	}
	if _, err := wq.CreateRadical(ctx, sqlcgen.CreateRadicalParams{
		ID:           radEntry.ID,
		Slug:         "sun",
		Character:    sql.NullString{String: "日", Valid: true},
		KangxiNumber: sql.NullInt64{Int64: 72, Valid: true},
		StrokeCount:  4,
		JapaneseName: "ひ",
	}); err != nil {
		t.Fatalf("CreateRadical: %v", err)
	}
	if _, err := wq.UpsertRadicalTranslation(ctx, sqlcgen.UpsertRadicalTranslationParams{
		RadicalID: radEntry.ID, Locale: "en", Name: "Sun", Mnemonic: testDoc(t, "Bright sun.").MarshalCanonical(),
	}); err != nil {
		t.Fatalf("UpsertRadicalTranslation(en): %v", err)
	}
	if err := wq.InsertRadicalPosition(ctx, sqlcgen.InsertRadicalPositionParams{RadicalID: radEntry.ID, Position: "hen"}); err != nil {
		t.Fatalf("InsertRadicalPosition(hen): %v", err)
	}
	if err := wq.InsertRadicalPosition(ctx, sqlcgen.InsertRadicalPositionParams{RadicalID: radEntry.ID, Position: "standalone"}); err != nil {
		t.Fatalf("InsertRadicalPosition(standalone): %v", err)
	}
	if _, err := wq.UpsertRadicalOriginKanji(ctx, sqlcgen.UpsertRadicalOriginKanjiParams{RadicalID: radEntry.ID, KanjiID: kSun}); err != nil {
		t.Fatalf("UpsertRadicalOriginKanji: %v", err)
	}

	// Seed glyphless radical (must be skipped as no-matching-facet, NOT unsupported).
	radNoGlyph := f.seedRadical(t, "rad_noglyph0001", "noglyph", "", "No Glyph", "")

	// Seed strokeless kanji (must emit meaning/reading, skip kanji_writing).
	kNoStroke := f.seedKanji(t, seedKanjiSpec{pub: "kan_nostrk00001", char: "月", meaningEn: "moon", on: "ゲツ"})

	col := f.seedRootCollection(t, f.alice, "col_radwri00001", "Radicals and Writing", "published", "en", []string{"en", "de"})
	f.addItem(t, col, radEntry.ID, 0, f.alice, "", "radical deck note")
	if err := wq.InsertCollectionItemOverlaySynonym(ctx, sqlcgen.InsertCollectionItemOverlaySynonymParams{
		CollectionID: col, EntryID: radEntry.ID, Locale: "en", SynonymNorm: "daylight", Synonym: "daylight", SortOrder: 0,
	}); err != nil {
		t.Fatalf("InsertCollectionItemOverlaySynonym: %v", err)
	}
	f.addItem(t, col, radNoGlyph, 1, f.alice, "", "")
	f.addItem(t, col, kSun, 2, f.alice, "", "")
	f.addItem(t, col, kNoStroke, 3, f.alice, "", "")

	// Verify conditional stroke loading directly via studycard.LoadKanjiBundles.
	rq := f.database.ReadQueries()
	noStrokeBundles, err := studycard.LoadKanjiBundles(ctx, rq, []int64{kSun}, false)
	if err != nil {
		t.Fatalf("LoadKanjiBundles(false): %v", err)
	}
	if len(noStrokeBundles[kSun].Strokes) != 0 {
		t.Fatalf("expected 0 strokes loaded when includeStrokes=false, got %v", noStrokeBundles[kSun].Strokes)
	}
	withStrokeBundles, err := studycard.LoadKanjiBundles(ctx, rq, []int64{kSun}, true)
	if err != nil {
		t.Fatalf("LoadKanjiBundles(true): %v", err)
	}
	if !slices.Equal(withStrokeBundles[kSun].Strokes, []string{"M10,10 L10,90", "M10,10 L90,10"}) {
		t.Fatalf("unexpected strokes loaded: %v", withStrokeBundles[kSun].Strokes)
	}

	src := NewCollectionCardSource(DefaultBuilderRegistry())

	// Session with DE locale: radical falls back to EN name + deck synonym, origin kanji resolves DE meaning "Sonne".
	batch, err := src.BuildCards(ctx, rq, f.alice, CreateSessionInput{
		SourceKind: SourceCollection,
		Collection: &CollectionSourceRequest{CollectionID: "col_radwri00001"},
		Locale:     "de",
		CardTypes:  []CardType{CardRadicalNaming, CardKanjiWriting},
	}, nil)
	if err != nil {
		t.Fatalf("BuildCards: %v", err)
	}
	if batch.Stats.TotalEntries != 4 || batch.Stats.SkippedUnsupportedEntries != 0 || batch.Stats.SkippedNoMatchingFacetEntries != 2 {
		t.Fatalf("unexpected stats: %+v (want total=4 unsupported=0 noMatchingFacet=2)", batch.Stats)
	}
	if len(batch.Cards) != 2 {
		t.Fatalf("len(batch.Cards) = %d, want 2 (1 radical_naming + 1 kanji_writing)", len(batch.Cards))
	}

	var rn *RadicalNamingPayload
	var kw *KanjiWritingPayload
	for _, c := range batch.Cards {
		switch p := c.Payload.(type) {
		case RadicalNamingPayload:
			cp := p
			rn = &cp
		case KanjiWritingPayload:
			cp := p
			kw = &cp
		}
	}
	if rn == nil || kw == nil {
		t.Fatalf("expected both radical_naming and kanji_writing cards, got rn=%v kw=%v", rn, kw)
	}
	if rn.ActiveLocale != "de" || rn.ResolvedMeaningLocale != "en" || docText(rn.DeckNote) != "radical deck note" {
		t.Fatalf("unexpected radical locale/note: %+v", rn)
	}
	if len(rn.Meanings) != 2 || rn.Meanings[1].Text != "daylight" || rn.Meanings[1].Source != entryoverlay.SourceCollection {
		t.Fatalf("expected deck synonym merged on radical, got %+v", rn.Meanings)
	}
	if !slices.Equal(rn.Positions, []string{"hen", "standalone"}) {
		t.Fatalf("unexpected positions: %v", rn.Positions)
	}
	if rn.OriginKanji == nil || rn.OriginKanji.EntryID != "kan_origsun0001" || rn.OriginKanji.PrimaryMeaning != "Sonne" {
		t.Fatalf("expected DE originKanji meaning Sonne, got %+v", rn.OriginKanji)
	}
	if rn.KangxiNumber == nil || *rn.KangxiNumber != 72 || rn.JapaneseName != "ひ" {
		t.Fatalf("unexpected radical metadata: %+v", rn)
	}
	if !slices.Equal(kw.StrokePaths, []string{"M10,10 L10,90", "M10,10 L90,10"}) || len(kw.Readings) != 2 {
		t.Fatalf("unexpected kanji_writing payload: %+v", kw)
	}

	// Mixed deck with both kanji_meaning and kanji_writing: kNoStroke emits kanji_meaning while skipping kanji_writing.
	mixedBatch, err := src.BuildCards(ctx, rq, f.alice, CreateSessionInput{
		SourceKind: SourceCollection,
		Collection: &CollectionSourceRequest{CollectionID: "col_radwri00001"},
		Locale:     "en",
		CardTypes:  []CardType{CardKanjiMeaning, CardKanjiWriting},
	}, nil)
	if err != nil {
		t.Fatalf("BuildCards(kanji_meaning+kanji_writing): %v", err)
	}
	if mixedBatch.Stats.TotalEntries != 4 || mixedBatch.Stats.SkippedUnsupportedEntries != 0 || mixedBatch.Stats.SkippedNoMatchingFacetEntries != 2 {
		t.Fatalf("unexpected mixed stats: %+v (want total=4 unsupported=0 noMatchingFacet=2)", mixedBatch.Stats)
	}
	if len(mixedBatch.Cards) != 3 {
		t.Fatalf("len(mixedBatch.Cards) = %d, want 3 (kSun meaning+writing, kNoStroke meaning only)", len(mixedBatch.Cards))
	}
	var sunMeaning, sunWriting, noStrokeMeaning, noStrokeWriting int
	for _, c := range mixedBatch.Cards {
		switch {
		case c.EntryPublicID == "kan_origsun0001" && c.CardType == CardKanjiMeaning:
			sunMeaning++
		case c.EntryPublicID == "kan_origsun0001" && c.CardType == CardKanjiWriting:
			sunWriting++
		case c.EntryPublicID == "kan_nostrk00001" && c.CardType == CardKanjiMeaning:
			noStrokeMeaning++
		case c.EntryPublicID == "kan_nostrk00001" && c.CardType == CardKanjiWriting:
			noStrokeWriting++
		default:
			t.Fatalf("unexpected card in mixed kanji batch: entry=%s type=%s", c.EntryPublicID, c.CardType)
		}
	}
	if sunMeaning != 1 || sunWriting != 1 || noStrokeMeaning != 1 || noStrokeWriting != 0 {
		t.Fatalf("unexpected card breakdown: sun(meaning=%d writing=%d) noStroke(meaning=%d writing=%d), want 1/1/1/0",
			sunMeaning, sunWriting, noStrokeMeaning, noStrokeWriting)
	}

	// Verify live user_overlays hydration + non-leak across users for radical_naming and kanji_writing.
	svc := NewService(f.database, nil, WithRand(rand.New(rand.NewPCG(3, 4))))
	detail, err := svc.CreateSession(ctx, f.alice, CreateSessionInput{
		SourceKind: SourceCollection,
		Collection: &CollectionSourceRequest{CollectionID: "col_radwri00001"},
		CardTypes:  []CardType{CardRadicalNaming, CardKanjiWriting},
		Order:      OrderDeckInterleaved,
	})
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	if err := f.database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		if _, err := q.UpsertOwnOverlay(ctx, sqlcgen.UpsertOwnOverlayParams{
			UserID: f.alice.UserID.Int64(), EntryID: radEntry.ID,
			MeaningMnemonic: testDoc(t, "alice sun rad story").MarshalCanonical(), ReadingSelectionMode: "all_except_hidden", MeaningSelectionMode: "all_except_hidden",
			CreatedAt: 100, UpdatedAt: 100,
		}); err != nil {
			return err
		}
		if err := q.InsertOwnOverlaySynonym(ctx, sqlcgen.InsertOwnOverlaySynonymParams{
			UserID: f.alice.UserID.Int64(), EntryID: radEntry.ID, Synonym: "Solar", SynonymNorm: "solar", SortOrder: 0, CreatedAt: 100,
		}); err != nil {
			return err
		}
		_, err := q.UpsertOwnOverlay(ctx, sqlcgen.UpsertOwnOverlayParams{
			UserID: f.alice.UserID.Int64(), EntryID: kSun,
			MeaningMnemonic: testDoc(t, "alice write sun story").MarshalCanonical(), ReadingSelectionMode: "all_except_hidden", MeaningSelectionMode: "all_except_hidden",
			CreatedAt: 100, UpdatedAt: 100,
		})
		return err
	}); err != nil {
		t.Fatalf("seed alice overlays: %v", err)
	}

	reloaded, err := svc.GetSession(ctx, f.alice, detail.ID)
	if err != nil {
		t.Fatalf("GetSession(alice): %v", err)
	}
	var seenRN, seenKW bool
	for _, c := range append([]Card{*reloaded.CurrentCard}, reloaded.UpcomingCards...) {
		switch p := c.Payload.(type) {
		case RadicalNamingPayload:
			seenRN = true
			if !slices.Equal(p.UserSynonyms, []string{"Solar"}) || docText(p.UserMeaningMnemonic) != "alice sun rad story" {
				t.Fatalf("unexpected alice radical_naming overlay: %+v", p)
			}
		case KanjiWritingPayload:
			seenKW = true
			if docText(p.UserMeaningMnemonic) != "alice write sun story" {
				t.Fatalf("unexpected alice kanji_writing overlay: %+v", p)
			}
		}
	}
	if !seenRN || !seenKW {
		t.Fatalf("expected both card types hydrated: rn=%v kw=%v", seenRN, seenKW)
	}

	// Verify persisted study_session_cards.payload_json never stores personal overlay fields.
	sessRow, err := rq.GetOwnStudySessionByPublicID(ctx, sqlcgen.GetOwnStudySessionByPublicIDParams{
		UserID:   f.alice.UserID.Int64(),
		PublicID: detail.ID,
	})
	if err != nil {
		t.Fatalf("get session row: %v", err)
	}
	cardRows, err := rq.ListOwnPendingStudySessionCardsWindow(ctx, sqlcgen.ListOwnPendingStudySessionCardsWindowParams{
		SessionID: sessRow.ID,
		UserID:    f.alice.UserID.Int64(),
		Limit:     10,
	})
	if err != nil {
		t.Fatalf("list pending card rows: %v", err)
	}
	for _, cr := range cardRows {
		for _, forbidden := range []string{"userSynonyms", "userMeaningMnemonic", "Solar", "alice sun rad story", "alice write sun story"} {
			if strings.Contains(cr.PayloadJson, forbidden) {
				t.Fatalf("persisted payload_json unexpectedly contains %q: %s", forbidden, cr.PayloadJson)
			}
		}
	}

	// Bob studying the same published deck must NOT see Alice's overlays.
	bobDetail, err := svc.CreateSession(ctx, f.bob, CreateSessionInput{
		SourceKind: SourceCollection,
		Collection: &CollectionSourceRequest{CollectionID: "col_radwri00001"},
		CardTypes:  []CardType{CardRadicalNaming, CardKanjiWriting},
		Order:      OrderDeckInterleaved,
	})
	if err != nil {
		t.Fatalf("CreateSession(bob): %v", err)
	}
	var bobSeenRN, bobSeenKW bool
	for _, c := range append([]Card{*bobDetail.CurrentCard}, bobDetail.UpcomingCards...) {
		switch p := c.Payload.(type) {
		case RadicalNamingPayload:
			bobSeenRN = true
			if p.UserSynonyms == nil || len(p.UserSynonyms) != 0 || p.UserMeaningMnemonic != nil {
				t.Fatalf("alice radical_naming overlay leaked to bob: %+v", p)
			}
		case KanjiWritingPayload:
			bobSeenKW = true
			if p.UserMeaningMnemonic != nil {
				t.Fatalf("alice kanji_writing overlay leaked to bob: %+v", p)
			}
		}
	}
	if !bobSeenRN || !bobSeenKW {
		t.Fatalf("expected bob session to contain both card types: rn=%v kw=%v", bobSeenRN, bobSeenKW)
	}
	// Deleting Alice's overlays resets live fields back to [] / "".
	if err := f.database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		if _, err := q.DeleteOwnOverlay(ctx, sqlcgen.DeleteOwnOverlayParams{UserID: f.alice.UserID.Int64(), EntryID: radEntry.ID}); err != nil {
			return err
		}
		_, err := q.DeleteOwnOverlay(ctx, sqlcgen.DeleteOwnOverlayParams{UserID: f.alice.UserID.Int64(), EntryID: kSun})
		return err
	}); err != nil {
		t.Fatalf("delete alice overlays: %v", err)
	}
	cleared, err := svc.GetSession(ctx, f.alice, detail.ID)
	if err != nil {
		t.Fatalf("GetSession after delete: %v", err)
	}
	var clearedSeenRN, clearedSeenKW bool
	for _, c := range append([]Card{*cleared.CurrentCard}, cleared.UpcomingCards...) {
		switch p := c.Payload.(type) {
		case RadicalNamingPayload:
			clearedSeenRN = true
			if p.UserSynonyms == nil || len(p.UserSynonyms) != 0 || p.UserMeaningMnemonic != nil {
				t.Fatalf("expected cleared radical_naming overlay, got %+v", p)
			}
		case KanjiWritingPayload:
			clearedSeenKW = true
			if p.UserMeaningMnemonic != nil {
				t.Fatalf("expected cleared kanji_writing overlay, got %+v", p)
			}
		}
	}
	if !clearedSeenRN || !clearedSeenKW {
		t.Fatalf("expected cleared alice session to contain both card types: rn=%v kw=%v", clearedSeenRN, clearedSeenKW)
	}
}
