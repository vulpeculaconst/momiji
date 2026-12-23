package study

import (
	"database/sql"
	"errors"
	"math/rand/v2"
	"path/filepath"
	"testing"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
)

type studyFixture struct {
	database *db.DB
	alice    authz.Principal
	bob      authz.Principal
	viewer   authz.Principal
}

func newStudyFixture(t *testing.T) *studyFixture {
	t.Helper()
	ctx := t.Context()
	database, err := db.Open(ctx, filepath.Join(t.TempDir(), "study.db"))
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := database.Migrate(ctx); err != nil {
		t.Fatalf("db.Migrate: %v", err)
	}

	createUser := func(pub, name string) authz.Principal {
		u, err := database.WriteQueries().CreateUser(ctx, sqlcgen.CreateUserParams{
			PublicID:     pub,
			Username:     name,
			UsernameNorm: name,
			DisplayName:  name,
			GlobalRole:   "user",
			PasswordHash: sql.NullString{String: "hash", Valid: true},
		})
		if err != nil {
			t.Fatalf("CreateUser(%s): %v", name, err)
		}
		uid, err := db.NewUserID(u.ID)
		if err != nil {
			t.Fatalf("db.NewUserID(%s): %v", name, err)
		}
		return authz.Principal{
			UserID:          uid,
			PublicID:        pub,
			GlobalRole:      authz.RoleUser,
			IsAuthenticated: true,
		}
	}

	return &studyFixture{
		database: database,
		alice:    createUser("usr_alice000001", "alice"),
		bob:      createUser("usr_bob00000002", "bob"),
		viewer:   createUser("usr_viewer00003", "viewer"),
	}
}

func (f *studyFixture) seedRadical(t *testing.T, pub, slug, char, nameEn, nameDe string) int64 {
	t.Helper()
	ctx := t.Context()
	wq := f.database.WriteQueries()
	le, err := wq.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: pub, Kind: "radical"})
	if err != nil {
		t.Fatalf("CreateLexiconEntry(radical %s): %v", pub, err)
	}
	if _, err := wq.CreateRadical(ctx, sqlcgen.CreateRadicalParams{
		ID:          le.ID,
		Slug:        slug,
		Character:   sql.NullString{String: char, Valid: char != ""},
		StrokeCount: 3,
	}); err != nil {
		t.Fatalf("CreateRadical(%s): %v", pub, err)
	}
	if _, err := wq.UpsertRadicalTranslation(ctx, sqlcgen.UpsertRadicalTranslationParams{
		RadicalID: le.ID, Locale: "en", Name: nameEn, Mnemonic: testDoc(t, "Rad en "+nameEn).MarshalCanonical(),
	}); err != nil {
		t.Fatalf("UpsertRadicalTranslation(en): %v", err)
	}
	if nameDe != "" {
		if _, err := wq.UpsertRadicalTranslation(ctx, sqlcgen.UpsertRadicalTranslationParams{
			RadicalID: le.ID, Locale: "de", Name: nameDe, Mnemonic: testDoc(t, "Rad de "+nameDe).MarshalCanonical(),
		}); err != nil {
			t.Fatalf("UpsertRadicalTranslation(de): %v", err)
		}
	}
	return le.ID
}

type seedKanjiSpec struct {
	pub       string
	char      string
	meaningEn string
	meaningDe string
	on        string
	kun       string
	kunOkuri  string
	nanori    string
	compID    int64
	compRole  string
}

func (f *studyFixture) seedKanji(t *testing.T, spec seedKanjiSpec) int64 {
	t.Helper()
	ctx := t.Context()
	wq := f.database.WriteQueries()
	le, err := wq.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: spec.pub, Kind: "kanji"})
	if err != nil {
		t.Fatalf("CreateLexiconEntry(kanji %s): %v", spec.pub, err)
	}
	if _, err := wq.CreateKanji(ctx, sqlcgen.CreateKanjiParams{
		ID:          le.ID,
		Character:   spec.char,
		StrokeCount: 5,
		JlptLevel:   sql.NullInt64{Int64: 5, Valid: true},
		JoyoGrade:   sql.NullInt64{Int64: 1, Valid: true},
	}); err != nil {
		t.Fatalf("CreateKanji(%s): %v", spec.pub, err)
	}
	if spec.meaningEn != "" {
		if _, err := wq.InsertKanjiMeaning(ctx, sqlcgen.InsertKanjiMeaningParams{
			KanjiID: le.ID, Locale: "en", Meaning: spec.meaningEn, IsPrimary: 1, SortOrder: 0,
		}); err != nil {
			t.Fatalf("InsertKanjiMeaning(en): %v", err)
		}
	}
	if spec.meaningDe != "" {
		if _, err := wq.InsertKanjiMeaning(ctx, sqlcgen.InsertKanjiMeaningParams{
			KanjiID: le.ID, Locale: "de", Meaning: spec.meaningDe, IsPrimary: 1, SortOrder: 0,
		}); err != nil {
			t.Fatalf("InsertKanjiMeaning(de): %v", err)
		}
	}
	if _, err := wq.UpsertKanjiTranslation(ctx, sqlcgen.UpsertKanjiTranslationParams{
		KanjiID: le.ID, Locale: "en", MeaningMnemonic: testDoc(t, "EN meaning "+spec.char).MarshalCanonical(), ReadingMnemonic: testDoc(t, "EN reading "+spec.char).MarshalCanonical(),
	}); err != nil {
		t.Fatalf("UpsertKanjiTranslation(en): %v", err)
	}
	sortIdx := int64(0)
	if spec.on != "" {
		if _, err := wq.InsertKanjiReading(ctx, sqlcgen.InsertKanjiReadingParams{
			KanjiID: le.ID, ReadingType: "on", Reading: spec.on, IsPrimary: 1, IsJoyo: 1, SortOrder: sortIdx,
		}); err != nil {
			t.Fatalf("InsertKanjiReading(on): %v", err)
		}
		sortIdx++
	}
	if spec.kun != "" {
		if _, err := wq.InsertKanjiReading(ctx, sqlcgen.InsertKanjiReadingParams{
			KanjiID: le.ID, ReadingType: "kun", Reading: spec.kun, Okurigana: spec.kunOkuri, IsPrimary: 1, IsJoyo: 1, SortOrder: sortIdx,
		}); err != nil {
			t.Fatalf("InsertKanjiReading(kun): %v", err)
		}
		sortIdx++
	}
	if spec.nanori != "" {
		if _, err := wq.InsertKanjiReading(ctx, sqlcgen.InsertKanjiReadingParams{
			KanjiID: le.ID, ReadingType: "nanori", Reading: spec.nanori, IsPrimary: 0, IsJoyo: 0, SortOrder: sortIdx,
		}); err != nil {
			t.Fatalf("InsertKanjiReading(nanori): %v", err)
		}
	}
	if spec.compID != 0 {
		role := spec.compRole
		if role == "" {
			role = "component"
		}
		if err := wq.InsertKanjiComponent(ctx, sqlcgen.InsertKanjiComponentParams{
			KanjiID: le.ID, ComponentID: spec.compID, Role: role, SortOrder: 0,
		}); err != nil {
			t.Fatalf("InsertKanjiComponent: %v", err)
		}
	}
	return le.ID
}

func (f *studyFixture) seedRootCollection(t *testing.T, owner authz.Principal, pub, title, vis, primaryLocale string, locales []string) int64 {
	t.Helper()
	ctx := t.Context()
	wq := f.database.WriteQueries()
	var pubAt sql.NullInt64
	if vis == "published" {
		pubAt = sql.NullInt64{Int64: 1_760_000_000, Valid: true}
	}
	col, err := wq.CreateCollection(ctx, sqlcgen.CreateCollectionParams{
		PublicID:                 pub,
		OwnerUserID:              owner.UserID.Int64(),
		Title:                    title,
		Visibility:               sql.NullString{String: vis, Valid: true},
		PublishedAt:              pubAt,
		DefaultIncludeComponents: sql.NullString{String: "none", Valid: true},
		DefaultSkipEarlierItems:  sql.NullInt64{Int64: 1, Valid: true},
		PrimaryLocale:            sql.NullString{String: primaryLocale, Valid: true},
	})
	if err != nil {
		t.Fatalf("CreateCollection(%s): %v", pub, err)
	}
	if len(locales) == 0 {
		locales = []string{primaryLocale}
	}
	for _, loc := range locales {
		if err := wq.InsertCollectionLocale(ctx, sqlcgen.InsertCollectionLocaleParams{
			CollectionID: col.ID,
			Locale:       loc,
		}); err != nil {
			t.Fatalf("InsertCollectionLocale(%s, %s): %v", pub, loc, err)
		}
	}
	return col.ID
}

func (f *studyFixture) seedChildCollection(t *testing.T, owner authz.Principal, parentID int64, sortOrder int64, pub, title string) int64 {
	t.Helper()
	ctx := t.Context()
	col, err := f.database.WriteQueries().CreateChildCollection(ctx, sqlcgen.CreateChildCollectionParams{
		PublicID:           pub,
		OwnerUserID:        owner.UserID.Int64(),
		ParentCollectionID: parentID,
		SortOrder:          sortOrder,
		Title:              title,
	})
	if err != nil {
		t.Fatalf("CreateChildCollection(%s): %v", pub, err)
	}
	return col.ID
}

func (f *studyFixture) addItem(t *testing.T, colID, entryID, sortOrder int64, owner authz.Principal, mode, note string) {
	t.Helper()
	if mode == "" {
		mode = "all_except_hidden"
	}
	if _, err := f.database.WriteQueries().InsertCollectionItem(t.Context(), sqlcgen.InsertCollectionItemParams{
		CollectionID:         colID,
		EntryID:              entryID,
		SortOrder:            sortOrder,
		Note:                 testDoc(t, note).MarshalCanonical(),
		ReadingSelectionMode: mode,
		AddedByUserID:        sql.NullInt64{Int64: owner.UserID.Int64(), Valid: true},
	}); err != nil {
		t.Fatalf("InsertCollectionItem: %v", err)
	}
}

func TestCollectionCardSourceDFSAndDedupeAndOverlays(t *testing.T) {
	f := newStudyFixture(t)
	ctx := t.Context()
	wq := f.database.WriteQueries()

	radMouth := f.seedRadical(t, "rad_mouth000001", "mouth", "口", "Mouth", "Mund")
	kEat := f.seedKanji(t, seedKanjiSpec{pub: "kan_eat00000001", char: "食", meaningEn: "eat", on: "ショク", kun: "た", kunOkuri: "べる", nanori: "ぐ", compID: radMouth, compRole: "phonetic"})
	kSun := f.seedKanji(t, seedKanjiSpec{pub: "kan_sun00000001", char: "日", meaningEn: "sun", meaningDe: "Sonne", on: "ニチ", kun: "ひ"})
	kMoon := f.seedKanji(t, seedKanjiSpec{pub: "kan_moon0000001", char: "月", meaningEn: "moon", on: "ゲツ", kun: "つき", compID: kSun, compRole: "semantic"})
	kWater := f.seedKanji(t, seedKanjiSpec{pub: "kan_water000001", char: "水", meaningEn: "water", on: "スイ", kun: "みず"})

	// Course -> Ch1(L1, L2) -> Ch2(Empty, L3).
	// BFS would visit Ch1, Ch2, L1, L2, L3; DFS pre-order must visit Course, Ch1, L1, L2, Ch2, Empty, L3.
	course := f.seedRootCollection(t, f.alice, "col_course00001", "Course", "private", "en", []string{"en", "de"})
	ch1 := f.seedChildCollection(t, f.alice, course, 0, "col_ch100000001", "Chapter 1")
	ch2 := f.seedChildCollection(t, f.alice, course, 1, "col_ch200000002", "Chapter 2")
	l1 := f.seedChildCollection(t, f.alice, ch1, 0, "col_l1000000001", "Lesson 1")
	l2 := f.seedChildCollection(t, f.alice, ch1, 1, "col_l2000000002", "Lesson 2")
	_ = f.seedChildCollection(t, f.alice, ch2, 0, "col_empty000001", "Empty Lesson")
	l3 := f.seedChildCollection(t, f.alice, ch2, 1, "col_l3000000003", "Lesson 3")

	// Add viewer as member on root course.
	if _, err := wq.InsertCollectionMember(ctx, sqlcgen.InsertCollectionMemberParams{
		CollectionID: course, UserID: f.viewer.UserID.Int64(), Role: "viewer", AddedByUserID: sql.NullInt64{Int64: f.alice.UserID.Int64(), Valid: true},
	}); err != nil {
		t.Fatalf("InsertCollectionMember: %v", err)
	}

	// Put kEat in L1 with deck overlay activating nanori + synonym + custom note; also add kEat again in L3 (must dedupe).
	f.addItem(t, l1, radMouth, 0, f.alice, "all_except_hidden", "") // Radical supported, filtered out by CardTypes below.
	f.addItem(t, l1, kEat, 1, f.alice, "all_except_hidden", "First chapter note")
	if err := wq.InsertCollectionItemOverlayReadingRule(ctx, sqlcgen.InsertCollectionItemOverlayReadingRuleParams{
		CollectionID: l1, EntryID: kEat, ReadingType: "nanori", Reading: "ぐ", Okurigana: "",
	}); err != nil {
		t.Fatalf("InsertCollectionItemOverlayReadingRule: %v", err)
	}
	if err := wq.InsertCollectionItemOverlaySynonym(ctx, sqlcgen.InsertCollectionItemOverlaySynonymParams{
		CollectionID: l1, EntryID: kEat, Locale: "en", SynonymNorm: "consume", Synonym: "consume", SortOrder: 0,
	}); err != nil {
		t.Fatalf("InsertCollectionItemOverlaySynonym: %v", err)
	}

	f.addItem(t, l2, kSun, 0, f.alice, "all_except_hidden", "")
	f.addItem(t, ch2, kMoon, 0, f.alice, "all_except_hidden", "")
	f.addItem(t, l3, kEat, 0, f.alice, "all_except_hidden", "Duplicate chapter note")
	f.addItem(t, l3, kWater, 1, f.alice, "all_except_hidden", "")

	src := NewCollectionCardSource(DefaultBuilderRegistry())

	// 1. Bob cannot see alice's private course (404 concealment).
	if _, err := src.BuildCards(ctx, f.database.ReadQueries(), f.bob, CreateSessionInput{
		SourceKind: SourceCollection,
		Collection: &CollectionSourceRequest{CollectionID: "col_course00001", IncludeSubcollections: true},
	}, nil); !errors.Is(err, authz.ErrNotFound) {
		t.Fatalf("bob BuildCards error = %v, want authz.ErrNotFound", err)
	}

	// 2. Viewer CAN study the subtree in DFS pre-order.
	batch, err := src.BuildCards(ctx, f.database.ReadQueries(), f.viewer, CreateSessionInput{
		SourceKind: SourceCollection,
		Collection: &CollectionSourceRequest{CollectionID: "col_course00001", IncludeSubcollections: true},
		Locale:     "de",
		CardTypes:  []CardType{CardKanjiMeaning, CardKanjiReading},
	}, nil)
	if err != nil {
		t.Fatalf("viewer BuildCards: %v", err)
	}
	if batch.Stats.TotalEntries != 5 || batch.Stats.SkippedUnsupportedEntries != 0 || batch.Stats.SkippedNoMatchingFacetEntries != 1 {
		t.Fatalf("unexpected stats: %+v", batch.Stats)
	}
	// Verify DFS order of distinct kanji encountered: kEat (L1), kSun (L2), kMoon (Ch2), kWater (L3).
	var seenOrder []string
	seenMap := map[string]bool{}
	for _, c := range batch.Cards {
		if !seenMap[c.EntryPublicID] {
			seenMap[c.EntryPublicID] = true
			seenOrder = append(seenOrder, c.EntryPublicID)
		}
	}
	wantOrder := []string{"kan_eat00000001", "kan_sun00000001", "kan_moon0000001", "kan_water000001"}
	if len(seenOrder) != len(wantOrder) {
		t.Fatalf("seenOrder = %v, want %v", seenOrder, wantOrder)
	}
	for i := range wantOrder {
		if seenOrder[i] != wantOrder[i] {
			t.Fatalf("seenOrder = %v, want %v", seenOrder, wantOrder)
		}
	}

	// Verify kEat kept L1 overlay (active nanori 'ぐ', deck note, fallback 'en' meaning with synonym 'consume', German phonetic component name).
	var eatMeaning *KanjiMeaningPayload
	eatReadingFacets := []string{}
	for _, c := range batch.Cards {
		if c.EntryPublicID != "kan_eat00000001" {
			continue
		}
		if c.CardType == CardKanjiMeaning {
			p := c.Payload.(KanjiMeaningPayload)
			eatMeaning = &p
		} else {
			eatReadingFacets = append(eatReadingFacets, c.FacetKey)
		}
	}
	if eatMeaning == nil {
		t.Fatal("missing eat meaning card")
	}
	if eatMeaning.ActiveLocale != "de" || eatMeaning.ResolvedMeaningLocale != "en" {
		t.Fatalf("expected active=de fallback=en, got %+v", eatMeaning)
	}
	if docText(eatMeaning.DeckNote) != "First chapter note" || eatMeaning.SourceCollectionTitle != "Lesson 1" {
		t.Fatalf("expected L1 note/title kept on dedupe, got %+v", eatMeaning)
	}
	if len(eatMeaning.Meanings) != 2 || eatMeaning.Meanings[1].Text != "consume" || eatMeaning.Meanings[1].Source != entryoverlay.SourceCollection {
		t.Fatalf("expected synonym merged, got %+v", eatMeaning.Meanings)
	}
	if len(eatMeaning.Components) != 1 || eatMeaning.Components[0].DisplayName != "Mund" || eatMeaning.Components[0].Role != "phonetic" {
		t.Fatalf("expected German phonetic component Mund, got %+v", eatMeaning.Components)
	}
	if len(eatReadingFacets) != 3 {
		t.Fatalf("expected 3 reading cards (on, kun, activated nanori), got %v", eatReadingFacets)
	}

	// 3. Child deck directly inherits root locales even with IncludeSubcollections=false.
	childBatch, err := src.BuildCards(ctx, f.database.ReadQueries(), f.alice, CreateSessionInput{
		SourceKind: SourceCollection,
		Collection: &CollectionSourceRequest{CollectionID: "col_l2000000002", IncludeSubcollections: false},
		Locale:     "de",
		CardTypes:  []CardType{CardKanjiMeaning},
	}, nil)
	if err != nil {
		t.Fatalf("child BuildCards: %v", err)
	}
	if len(childBatch.Cards) != 1 {
		t.Fatalf("childBatch len = %d, want 1", len(childBatch.Cards))
	}
	sunP := childBatch.Cards[0].Payload.(KanjiMeaningPayload)
	if sunP.ActiveLocale != "de" || sunP.ResolvedMeaningLocale != "de" || sunP.Meanings[0].Text != "Sonne" {
		t.Fatalf("child deck did not inherit root 'de' locale: %+v", sunP)
	}

	// Verify kanji-component chip branch (mapCardComponents else path) on kMoon.
	var moonMeaning *KanjiMeaningPayload
	for _, c := range batch.Cards {
		if c.EntryPublicID == "kan_moon0000001" && c.CardType == CardKanjiMeaning {
			p := c.Payload.(KanjiMeaningPayload)
			moonMeaning = &p
		}
	}
	if moonMeaning == nil || len(moonMeaning.Components) != 1 || moonMeaning.Components[0].Kind != entryoverlay.EntryKindKanji || moonMeaning.Components[0].DisplayName != "Sonne" || *moonMeaning.Components[0].Character != "日" {
		t.Fatalf("expected kanji component chip Sonne/日 on kMoon, got %+v", moonMeaning)
	}

	// 4. MaxEntries caps distinct kanji BEFORE card expansion (each kanji emits >= 2 cards).
	maxE := 2
	capped, err := src.BuildCards(ctx, f.database.ReadQueries(), f.alice, CreateSessionInput{
		SourceKind: SourceCollection,
		Collection: &CollectionSourceRequest{CollectionID: "col_course00001", IncludeSubcollections: true},
		MaxEntries: &maxE,
		Order:      OrderShuffledInterleaved,
		CardTypes:  []CardType{CardKanjiMeaning, CardKanjiReading},
	}, rand.New(rand.NewPCG(42, 99)))
	if err != nil {
		t.Fatalf("capped BuildCards: %v", err)
	}
	distinctCapped := map[string]bool{}
	for _, c := range capped.Cards {
		distinctCapped[c.EntryPublicID] = true
	}
	if len(distinctCapped) != 2 || len(capped.Cards) < 4 {
		t.Fatalf("expected 2 distinct entries expanded into >= 4 cards, got entries=%d cards=%d", len(distinctCapped), len(capped.Cards))
	}
}

func TestCollectionSourceSupportsVocabEntriesAndFiltersByCardTypes(t *testing.T) {
	ctx := t.Context()
	f := newStudyFixture(t)
	wq := f.database.WriteQueries()

	kSun := f.seedKanji(t, seedKanjiSpec{pub: "kan_mixed_sun01", char: "日", meaningEn: "sun", on: "ニチ"})

	vEntry, err := wq.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{
		PublicID: "voc_mixed_00001", Kind: "vocab",
	})
	if err != nil {
		t.Fatalf("CreateLexiconEntry(vocab): %v", err)
	}
	if _, err := wq.CreateVocab(ctx, sqlcgen.CreateVocabParams{
		ID: vEntry.ID, DisplayForm: "日本", PrimaryReading: "にほん", IsCommon: 1, FrequencySortKey: 1,
	}); err != nil {
		t.Fatalf("CreateVocab: %v", err)
	}

	colID := f.seedRootCollection(t, f.alice, "col_mixed000001", "Mixed Kanji + Vocab", "private", "en", []string{"en"})
	f.addItem(t, colID, kSun, 0, f.alice, "", "")
	f.addItem(t, colID, vEntry.ID, 1, f.alice, "", "")

	src := NewCollectionCardSource(DefaultBuilderRegistry())
	batch, err := src.BuildCards(ctx, f.database.ReadQueries(), f.alice, CreateSessionInput{
		SourceKind: SourceCollection,
		Collection: &CollectionSourceRequest{CollectionID: "col_mixed000001"},
		CardTypes:  []CardType{CardKanjiMeaning},
	}, nil)
	if err != nil {
		t.Fatalf("BuildCards mixed deck failed: %v", err)
	}
	if len(batch.Cards) != 1 || batch.Cards[0].EntryPublicID != "kan_mixed_sun01" {
		t.Fatalf("expected 1 kanji card, got %+v", batch.Cards)
	}
	if batch.Stats.SkippedUnsupportedEntries != 0 || batch.Stats.SkippedNoMatchingFacetEntries != 1 {
		t.Fatalf("stats = %+v, want unsupported=0 noMatchingFacet=1", batch.Stats)
	}
}

func TestCollectionStudyOrderComponentKanjiVocab(t *testing.T) {
	ctx := t.Context()
	f := newStudyFixture(t)
	wq := f.database.WriteQueries()

	radSanzui := f.seedRadical(t, "rad_sanzui00001", "sanzui", "氵", "Water", "")
	kEvery := f.seedKanji(t, seedKanjiSpec{pub: "kan_every000001", char: "毎", meaningEn: "every", on: "マイ"})
	kSea := f.seedKanji(t, seedKanjiSpec{pub: "kan_sea00000001", char: "海", meaningEn: "sea", on: "カイ", kun: "うみ", compID: radSanzui})
	kSun := f.seedKanji(t, seedKanjiSpec{pub: "kan_sun_ord0001", char: "日", meaningEn: "sun", on: "ニチ"})

	seedVocabEntry := func(pub, form, reading, gloss string, kanjiID int64) int64 {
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
		if err := wq.InsertVocabSenseGloss(ctx, sqlcgen.InsertVocabSenseGlossParams{
			SenseID: sense.ID, Locale: "en", Gloss: gloss, GlossNorm: gloss, SortOrder: 0,
		}); err != nil {
			t.Fatalf("InsertVocabSenseGloss(%s): %v", pub, err)
		}
		if err := wq.InsertVocabKanji(ctx, sqlcgen.InsertVocabKanjiParams{
			VocabID: vEntry.ID, KanjiID: kanjiID, InPrimaryForm: 1, SortOrder: 0,
		}); err != nil {
			t.Fatalf("InsertVocabKanji(%s): %v", pub, err)
		}
		return vEntry.ID
	}

	vKaigai := seedVocabEntry("voc_kaigai00001", "海外", "かいがい", "overseas", kSea)
	vNihon := seedVocabEntry("voc_nihon000001", "日本", "にほん", "japan", kSun)

	colID := f.seedRootCollection(t, f.alice, "col_ped_ord0001", "Pedagogical Order", "private", "en", []string{"en"})

	// Insert top-level kanji first, then attached children with vocab interleaved before components
	// to verify groupCollectionItemsParentFirst strictly emits: component(s) -> kanji -> vocab(s)!
	f.addItem(t, colID, kSea, 0, f.alice, "all_except_hidden", "")
	if _, err := wq.InsertCollectionItem(ctx, sqlcgen.InsertCollectionItemParams{
		CollectionID: colID, EntryID: vKaigai,
		ParentEntryID: sql.NullInt64{Int64: kSea, Valid: true},
		ParentRole:    sql.NullString{String: "vocab", Valid: true},
		SortOrder:     1, ReadingSelectionMode: "all_except_hidden",
	}); err != nil {
		t.Fatalf("insert 海外: %v", err)
	}
	if _, err := wq.InsertCollectionItem(ctx, sqlcgen.InsertCollectionItemParams{
		CollectionID: colID, EntryID: radSanzui,
		ParentEntryID: sql.NullInt64{Int64: kSea, Valid: true},
		ParentRole:    sql.NullString{String: "component", Valid: true},
		SortOrder:     2, ReadingSelectionMode: "all_except_hidden",
	}); err != nil {
		t.Fatalf("insert 氵: %v", err)
	}
	if _, err := wq.InsertCollectionItem(ctx, sqlcgen.InsertCollectionItemParams{
		CollectionID: colID, EntryID: kEvery,
		ParentEntryID: sql.NullInt64{Int64: kSea, Valid: true},
		ParentRole:    sql.NullString{String: "component", Valid: true},
		SortOrder:     3, ReadingSelectionMode: "all_except_hidden",
	}); err != nil {
		t.Fatalf("insert 毎: %v", err)
	}
	f.addItem(t, colID, kSun, 4, f.alice, "all_except_hidden", "")
	if _, err := wq.InsertCollectionItem(ctx, sqlcgen.InsertCollectionItemParams{
		CollectionID: colID, EntryID: vNihon,
		ParentEntryID: sql.NullInt64{Int64: kSun, Valid: true},
		ParentRole:    sql.NullString{String: "vocab", Valid: true},
		SortOrder:     5, ReadingSelectionMode: "all_except_hidden",
	}); err != nil {
		t.Fatalf("insert 日本: %v", err)
	}

	src := NewCollectionCardSource(DefaultBuilderRegistry())
	batch, err := src.BuildCards(ctx, f.database.ReadQueries(), f.alice, CreateSessionInput{
		SourceKind: SourceCollection,
		Collection: &CollectionSourceRequest{CollectionID: "col_ped_ord0001"},
		Order:      OrderDeckInterleaved,
		CardTypes:  []CardType{CardRadicalNaming, CardKanjiMeaning, CardVocabMeaning},
	}, nil)
	if err != nil {
		t.Fatalf("BuildCards: %v", err)
	}

	gotOrder := make([]string, 0, len(batch.Cards))
	for _, c := range batch.Cards {
		gotOrder = append(gotOrder, c.EntryPublicID)
	}
	wantOrder := []string{
		"rad_sanzui00001", // 氵 (component under 海)
		"kan_every000001", // 毎 (component under 海)
		"kan_sea00000001", // 海 (parent kanji)
		"voc_kaigai00001", // 海外 (vocab under 海)
		"kan_sun_ord0001", // 日 (next top-level kanji)
		"voc_nihon000001", // 日本 (vocab under 日)
	}
	if len(gotOrder) != len(wantOrder) {
		t.Fatalf("gotOrder = %v, want %v", gotOrder, wantOrder)
	}
	for i := range wantOrder {
		if gotOrder[i] != wantOrder[i] {
			t.Fatalf("gotOrder[%d] = %s, want %s (full=%v)", i, gotOrder[i], wantOrder[i], gotOrder)
		}
	}
}
