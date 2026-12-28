package srs

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/internal/studycard"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
)

type srsFixture struct {
	database *db.DB
	alice    authz.Principal
	bob      authz.Principal
	viewer   authz.Principal
}

func newSRSFixture(t *testing.T) *srsFixture {
	t.Helper()
	ctx := t.Context()
	database, err := db.Open(ctx, filepath.Join(t.TempDir(), "srs.db"))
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

	return &srsFixture{
		database: database,
		alice:    createUser("usr_alice000001", "alice"),
		bob:      createUser("usr_bob00000002", "bob"),
		viewer:   createUser("usr_viewer00003", "viewer"),
	}
}

func (f *srsFixture) seedRadical(t *testing.T, pub, slug, char, nameEn, nameDe string) int64 {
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
		StrokeCount: 2,
	}); err != nil {
		t.Fatalf("CreateRadical(%s): %v", pub, err)
	}
	if nameEn != "" {
		if _, err := wq.UpsertRadicalTranslation(ctx, sqlcgen.UpsertRadicalTranslationParams{
			RadicalID: le.ID, Locale: "en", Name: nameEn,
		}); err != nil {
			t.Fatalf("UpsertRadicalTranslation(en): %v", err)
		}
	}
	if nameDe != "" {
		if _, err := wq.UpsertRadicalTranslation(ctx, sqlcgen.UpsertRadicalTranslationParams{
			RadicalID: le.ID, Locale: "de", Name: nameDe,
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
	strokes   []string
}

func (f *srsFixture) seedKanji(t *testing.T, spec seedKanjiSpec) int64 {
	t.Helper()
	ctx := t.Context()
	wq := f.database.WriteQueries()
	le, err := wq.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: spec.pub, Kind: "kanji"})
	if err != nil {
		t.Fatalf("CreateLexiconEntry(kanji %s): %v", spec.pub, err)
	}
	strokeCount := int64(len(spec.strokes))
	if strokeCount == 0 {
		strokeCount = 3
	}
	if _, err := wq.CreateKanji(ctx, sqlcgen.CreateKanjiParams{
		ID:          le.ID,
		Character:   spec.char,
		StrokeCount: strokeCount,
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
	for idx, path := range spec.strokes {
		if err := wq.InsertKanjiStrokeIgnore(ctx, sqlcgen.InsertKanjiStrokeIgnoreParams{
			KanjiID: le.ID, StrokeIndex: int64(idx + 1), SvgPath: path,
		}); err != nil {
			t.Fatalf("InsertKanjiStrokeIgnore: %v", err)
		}
	}
	return le.ID
}

type seedVocabSpec struct {
	pub         string
	displayForm string
	reading     string
	usuallyKana bool
	glossEn     string
	glossDe     string
}

func (f *srsFixture) seedVocab(t *testing.T, spec seedVocabSpec) int64 {
	t.Helper()
	ctx := t.Context()
	wq := f.database.WriteQueries()
	le, err := wq.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: spec.pub, Kind: "vocab"})
	if err != nil {
		t.Fatalf("CreateLexiconEntry(vocab %s): %v", spec.pub, err)
	}
	if _, err := wq.CreateVocab(ctx, sqlcgen.CreateVocabParams{
		ID:               le.ID,
		DisplayForm:      spec.displayForm,
		PrimaryReading:   spec.reading,
		IsCommon:         1,
		UsuallyKana:      boolToInt64(spec.usuallyKana),
		FrequencySortKey: 1,
	}); err != nil {
		t.Fatalf("CreateVocab(%s): %v", spec.pub, err)
	}
	if spec.reading != "" {
		if _, err := wq.InsertVocabReading(ctx, sqlcgen.InsertVocabReadingParams{
			VocabID:      le.ID,
			Reading:      spec.reading,
			IsPrimary:    1,
			IsCommon:     1,
			InfoTags:     "[]",
			PriorityTags: "[]",
			SortOrder:    0,
		}); err != nil {
			t.Fatalf("InsertVocabReading(%s): %v", spec.pub, err)
		}
	}
	sense, err := wq.InsertVocabSense(ctx, sqlcgen.InsertVocabSenseParams{
		VocabID:   le.ID,
		SortOrder: 0,
	})
	if err != nil {
		t.Fatalf("InsertVocabSense(%s): %v", spec.pub, err)
	}
	if spec.glossEn != "" {
		if err := wq.InsertVocabSenseGloss(ctx, sqlcgen.InsertVocabSenseGlossParams{
			SenseID:   sense.ID,
			Locale:    "en",
			Gloss:     spec.glossEn,
			GlossNorm: entryoverlay.NormalizeKey(spec.glossEn),
			SortOrder: 0,
		}); err != nil {
			t.Fatalf("InsertVocabSenseGloss(en): %v", err)
		}
	}
	if spec.glossDe != "" {
		if err := wq.InsertVocabSenseGloss(ctx, sqlcgen.InsertVocabSenseGlossParams{
			SenseID:   sense.ID,
			Locale:    "de",
			Gloss:     spec.glossDe,
			GlossNorm: entryoverlay.NormalizeKey(spec.glossDe),
			SortOrder: 0,
		}); err != nil {
			t.Fatalf("InsertVocabSenseGloss(de): %v", err)
		}
	}
	return le.ID
}

func (f *srsFixture) seedRootCollection(t *testing.T, owner authz.Principal, pub, title, vis, primaryLocale string, locales []string) int64 {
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

func (f *srsFixture) seedChildCollection(t *testing.T, owner authz.Principal, parentID, sortOrder int64, pub, title string) int64 {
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

func (f *srsFixture) addItem(t *testing.T, colID, entryID, sortOrder int64, addedBy authz.Principal) {
	t.Helper()
	ctx := t.Context()
	now := time.Now().UTC().Unix()
	if _, err := f.database.WriteQueries().InsertCollectionItem(ctx, sqlcgen.InsertCollectionItemParams{
		CollectionID:         colID,
		EntryID:              entryID,
		SortOrder:            sortOrder,
		Note:                 "",
		ReadingSelectionMode: "all_except_hidden",
		AddedByUserID:        sql.NullInt64{Int64: addedBy.UserID.Int64(), Valid: true},
		CreatedAt:            now,
		UpdatedAt:            now,
	}); err != nil {
		t.Fatalf("InsertCollectionItem(%d, %d): %v", colID, entryID, err)
	}
}

func (f *srsFixture) addMember(t *testing.T, colID int64, user authz.Principal, role string) {
	t.Helper()
	ctx := t.Context()
	now := time.Now().UTC().Unix()
	if _, err := f.database.WriteQueries().InsertCollectionMember(ctx, sqlcgen.InsertCollectionMemberParams{
		CollectionID: colID,
		UserID:       user.UserID.Int64(),
		Role:         role,
		CreatedAt:    now,
		UpdatedAt:    now,
	}); err != nil {
		t.Fatalf("InsertCollectionMember: %v", err)
	}
}

func (f *srsFixture) removeMember(t *testing.T, colID int64, user authz.Principal) {
	t.Helper()
	ctx := t.Context()
	if _, err := f.database.WriteQueries().DeleteCollectionMember(ctx, sqlcgen.DeleteCollectionMemberParams{
		CollectionID: colID,
		UserID:       user.UserID.Int64(),
	}); err != nil {
		t.Fatalf("DeleteCollectionMember: %v", err)
	}
}

func (f *srsFixture) seedGraduatedCard(
	t *testing.T,
	user authz.Principal,
	entryID int64,
	cardType studycard.CardType,
	facetKey string,
	fsrsState string,
	dueAt time.Time,
	graduatedAt time.Time,
	buriedUntil *time.Time,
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
	if _, err := f.database.WriteQueries().UpsertOwnSRSCardOnGraduation(ctx, sqlcgen.UpsertOwnSRSCardOnGraduationParams{
		PublicID:           "sc_" + pub,
		UserID:             user.UserID.Int64(),
		EntryID:            entryID,
		CardType:           string(cardType),
		FacetKey:           facetKey,
		FsrsState:          fsrsState,
		Stability:          2.5,
		Difficulty:         5.0,
		ElapsedDays:        0,
		ScheduledDays:      1.0,
		Reps:               1,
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
			Status:      "active",
			BuriedUntil: sql.NullInt64{Int64: buriedUntil.UTC().Unix(), Valid: true},
			UpdatedAt:   graduatedAt.UTC().Unix(),
			ID:          card.ID,
			UserID:      user.UserID.Int64(),
		}); err != nil {
			t.Fatalf("UpdateOwnSRSCardStatus(buried): %v", err)
		}
	}
}

func (f *srsFixture) seedTriageCard(
	t *testing.T,
	user authz.Principal,
	entryID int64,
	cardType studycard.CardType,
	facetKey string,
	status CardStatus,
) {
	t.Helper()
	ctx := t.Context()
	pub, err := publicid.New()
	if err != nil {
		t.Fatalf("publicid.New: %v", err)
	}
	if _, err := f.database.WriteQueries().UpsertOwnSRSCardOnTriage(ctx, sqlcgen.UpsertOwnSRSCardOnTriageParams{
		PublicID:     "sc_" + pub,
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
}
