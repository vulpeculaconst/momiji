package overlays_test

import (
	"database/sql"
	"errors"
	"log/slog"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/overlays"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
)

func openOverlayTestDB(t *testing.T) *db.DB {
	t.Helper()
	ctx := t.Context()
	database, err := db.Open(ctx, filepath.Join(t.TempDir(), "overlays_test.db"))
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() {
		_ = database.Close()
	})
	if err := database.Migrate(ctx); err != nil {
		t.Fatalf("db.Migrate: %v", err)
	}
	return database
}

func seedUser(t *testing.T, database *db.DB, username, role string) authz.Principal {
	t.Helper()
	ctx := t.Context()
	pubID, err := publicid.New()
	if err != nil {
		t.Fatalf("publicid.New: %v", err)
	}
	var created sqlcgen.CreateUserRow
	err = database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		var createErr error
		created, createErr = q.CreateUser(ctx, sqlcgen.CreateUserParams{
			PublicID:           pubID,
			Username:           username,
			UsernameNorm:       strings.ToLower(username),
			DisplayName:        username,
			GlobalRole:         role,
			PasswordHash:       sql.NullString{String: "$argon2id$v=19$m=65536,t=2,p=1$salt$hash", Valid: true},
			PasswordUpdatedAt:  sql.NullInt64{Int64: 1000, Valid: true},
			MustChangePassword: 0,
		})
		return createErr
	})
	if err != nil {
		t.Fatalf("CreateUser(%s): %v", username, err)
	}
	uid, err := db.NewUserID(created.ID)
	if err != nil {
		t.Fatalf("db.NewUserID: %v", err)
	}
	p, err := authz.Authenticated(uid, pubID, 1, "ses"+pubID, "bearer", authz.GlobalRole(role), false)
	if err != nil {
		t.Fatalf("authz.Authenticated: %v", err)
	}
	return p
}

type seededKanji struct {
	id       int64
	publicID string
}

func seedKanji(t *testing.T, database *db.DB, char, meaningEn, meaningDe string, readings []sqlcgen.InsertKanjiReadingParams) seededKanji {
	t.Helper()
	ctx := t.Context()
	pubID, err := publicid.New()
	if err != nil {
		t.Fatalf("publicid.New: %v", err)
	}
	var internalID int64
	err = database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		le, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{
			PublicID: pubID,
			Kind:     "kanji",
		})
		if err != nil {
			return err
		}
		internalID = le.ID
		if _, err := q.CreateKanji(ctx, sqlcgen.CreateKanjiParams{
			ID:          le.ID,
			Character:   char,
			StrokeCount: 4,
		}); err != nil {
			return err
		}
		if meaningEn != "" {
			if _, err := q.InsertKanjiMeaning(ctx, sqlcgen.InsertKanjiMeaningParams{
				KanjiID:   le.ID,
				Locale:    "en",
				Meaning:   meaningEn,
				IsPrimary: 1,
				SortOrder: 0,
			}); err != nil {
				return err
			}
		}
		if meaningDe != "" {
			if _, err := q.InsertKanjiMeaning(ctx, sqlcgen.InsertKanjiMeaningParams{
				KanjiID:   le.ID,
				Locale:    "de",
				Meaning:   meaningDe,
				IsPrimary: 1,
				SortOrder: 0,
			}); err != nil {
				return err
			}
		}
		for _, r := range readings {
			r.KanjiID = le.ID
			if _, err := q.InsertKanjiReading(ctx, r); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("seedKanji(%s): %v", char, err)
	}
	return seededKanji{id: internalID, publicID: pubID}
}

func seedRadical(t *testing.T, database *db.DB, slug, char, nameEn, nameDe string) (int64, string) {
	t.Helper()
	ctx := t.Context()
	pubID, err := publicid.New()
	if err != nil {
		t.Fatalf("publicid.New: %v", err)
	}
	var internalID int64
	err = database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		le, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{
			PublicID: pubID,
			Kind:     "radical",
		})
		if err != nil {
			return err
		}
		internalID = le.ID
		if _, err := q.CreateRadical(ctx, sqlcgen.CreateRadicalParams{
			ID:           le.ID,
			Slug:         slug,
			Character:    sql.NullString{String: char, Valid: char != ""},
			StrokeCount:  4,
			JapaneseName: "テスト",
		}); err != nil {
			return err
		}
		if nameEn != "" {
			if _, err := q.UpsertRadicalTranslation(ctx, sqlcgen.UpsertRadicalTranslationParams{
				RadicalID: le.ID,
				Locale:    "en",
				Name:      nameEn,
			}); err != nil {
				return err
			}
		}
		if nameDe != "" {
			if _, err := q.UpsertRadicalTranslation(ctx, sqlcgen.UpsertRadicalTranslationParams{
				RadicalID: le.ID,
				Locale:    "de",
				Name:      nameDe,
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("seedRadical(%s): %v", slug, err)
	}
	return internalID, pubID
}

func hasValidationCode(err error, field, code string) bool {
	valErr, ok := errors.AsType[*overlays.ValidationError](err)
	if !ok {
		return false
	}
	for _, iss := range valErr.Issues {
		if (field == "" || iss.Field == field) && iss.Code == code {
			return true
		}
	}
	return false
}

func TestServiceGetPatchDeleteIsolationAndPrune(t *testing.T) {
	ctx := t.Context()
	database := openOverlayTestDB(t)
	svc := overlays.NewService(database, slog.New(slog.DiscardHandler))

	alice := seedUser(t, database, "alice", "user")
	bob := seedUser(t, database, "bob", "user")

	kSun := seedKanji(t, database, "日", "sun", "Sonne", []sqlcgen.InsertKanjiReadingParams{
		{ReadingType: "on", Reading: "ニチ", IsPrimary: 1, IsJoyo: 1, SortOrder: 0},
		{ReadingType: "kun", Reading: "ひ", IsPrimary: 1, IsJoyo: 1, SortOrder: 1},
	})
	_, radFirePub := seedRadical(t, database, "fire", "火", "Fire", "Feuer")

	// Missing entry -> ErrEntryNotFound.
	missingID, err := publicid.New()
	if err != nil {
		t.Fatalf("publicid.New: %v", err)
	}
	if _, err := svc.Get(ctx, alice, missingID); !errors.Is(err, overlays.ErrEntryNotFound) {
		t.Fatalf("Get(missing) = %v, want ErrEntryNotFound", err)
	}
	if _, err := svc.Get(ctx, alice, "bad-id"); !errors.Is(err, overlays.ErrInvalidEntryID) {
		t.Fatalf("Get(bad-id) = %v, want ErrInvalidEntryID", err)
	}

	// Zero-state Get returns Exists=false and non-nil slices.
	emptyRes, err := svc.Get(ctx, alice, kSun.publicID)
	if err != nil {
		t.Fatalf("Get(empty): %v", err)
	}
	if emptyRes.Exists || emptyRes.EntryKind != overlays.EntryKindKanji || emptyRes.CreatedAt != nil || emptyRes.UpdatedAt != nil {
		t.Fatalf("unexpected zero-state overlay: %+v", emptyRes)
	}
	if emptyRes.Synonyms == nil || emptyRes.Tags == nil || emptyRes.HiddenReadings == nil {
		t.Fatalf("expected non-nil slices on zero-state overlay: %+v", emptyRes)
	}

	// Alice patches kanji overlay with bookmark, mnemonics, note, deduped synonyms/tags, and hidden reading.
	patched, err := svc.Patch(ctx, alice, kSun.publicID, overlays.PatchInput{
		HasMeaningMnemonic: true,
		MeaningMnemonic:    "  Bright sun\r\nover the horizon  ",
		HasReadingMnemonic: true,
		ReadingMnemonic:    "Hi!",
		HasPersonalNote:    true,
		PersonalNote:       "Check stroke\torder",
		HasBookmarked:      true,
		Bookmarked:         true,
		HasCustomSynonyms:  true,
		CustomSynonyms:     []string{"Day", "day", "Solar"},
		HasTags:            true,
		Tags:               []string{"JLPT-N5", "jlpt-n5", "Core"},
		HasHiddenReadings:  true,
		HiddenReadings: []overlays.HiddenReading{
			{Type: overlays.ReadingTypeKun, Reading: "ひ"},
			{Type: overlays.ReadingTypeKun, Reading: "ひ"},
		},
	})
	if err != nil {
		t.Fatalf("Patch(alice): %v", err)
	}
	if !patched.Exists || !patched.Bookmarked {
		t.Fatalf("patched overlay expected Exists=true, Bookmarked=true, got %+v", patched)
	}
	if patched.MeaningMnemonic != "Bright sun\nover the horizon" {
		t.Fatalf("MeaningMnemonic = %q, want normalized LF", patched.MeaningMnemonic)
	}
	if !slices.Equal(patched.Synonyms, []string{"Day", "Solar"}) {
		t.Fatalf("Synonyms = %v, want [Day Solar]", patched.Synonyms)
	}
	if !slices.Equal(patched.Tags, []string{"Core", "JLPT-N5"}) {
		t.Fatalf("Tags = %v, want [Core JLPT-N5]", patched.Tags)
	}
	if len(patched.HiddenReadings) != 1 || patched.HiddenReadings[0].Reading != "ひ" {
		t.Fatalf("HiddenReadings = %+v, want [kun ひ]", patched.HiddenReadings)
	}

	// Cross-user isolation: Bob still sees Exists=false, empty List, empty ListTags, empty LookupBadges,
	// and Bob's Delete does not affect Alice's overlay.
	bobGet, err := svc.Get(ctx, bob, kSun.publicID)
	if err != nil || bobGet.Exists {
		t.Fatalf("Get(bob) = (%+v, %v), want Exists=false", bobGet, err)
	}
	bobList, err := svc.List(ctx, bob, overlays.ListFilter{})
	if err != nil || bobList.Total != 0 || len(bobList.Items) != 0 {
		t.Fatalf("List(bob) = (%+v, %v), want empty", bobList, err)
	}
	bobTags, err := svc.ListTags(ctx, bob)
	if err != nil || len(bobTags) != 0 {
		t.Fatalf("ListTags(bob) = (%+v, %v), want empty", bobTags, err)
	}
	bobBadges, err := svc.LookupBadges(ctx, bob, []string{kSun.publicID})
	if err != nil || len(bobBadges) != 0 {
		t.Fatalf("LookupBadges(bob) = (%+v, %v), want empty", bobBadges, err)
	}
	if err := svc.Delete(ctx, bob, kSun.publicID); err != nil {
		t.Fatalf("Delete(bob) idempotent failed: %v", err)
	}
	aliceAfterBobDelete, err := svc.Get(ctx, alice, kSun.publicID)
	if err != nil || !aliceAfterBobDelete.Exists || !aliceAfterBobDelete.Bookmarked {
		t.Fatalf("Alice overlay affected by Bob delete: (%+v, %v)", aliceAfterBobDelete, err)
	}

	// Radical accepts meaningMnemonic/note/bookmark, rejects non-empty readingMnemonic and hiddenReadings,
	// and allows empty readingMnemonic/hiddenReadings.
	_, err = svc.Patch(ctx, alice, radFirePub, overlays.PatchInput{
		HasReadingMnemonic: true,
		ReadingMnemonic:    "not allowed",
		HasHiddenReadings:  true,
		HiddenReadings:     []overlays.HiddenReading{{Type: overlays.ReadingTypeOn, Reading: "カ"}},
	})
	if !hasValidationCode(err, "readingMnemonic", "overlay.reading_mnemonic.kanji_only") ||
		!hasValidationCode(err, "hiddenReadings", "overlay.hidden_readings.kanji_only") {
		t.Fatalf("expected kanji_only issues on radical, got %v", err)
	}
	radOverlay, err := svc.Put(ctx, alice, radFirePub, overlays.PutInput{
		MeaningMnemonic: "Roaring flames",
		ReadingMnemonic: "",
		HiddenReadings:  nil,
		Bookmarked:      false,
	})
	if err != nil || !radOverlay.Exists || radOverlay.EntryKind != overlays.EntryKindRadical {
		t.Fatalf("Put(radical) = (%+v, %v)", radOverlay, err)
	}

	// Auto-prune when PATCH clears all remaining fields.
	pruned, err := svc.Patch(ctx, alice, radFirePub, overlays.PatchInput{
		HasMeaningMnemonic: true,
		MeaningMnemonic:    "   ",
	})
	if err != nil {
		t.Fatalf("Patch(prune radical): %v", err)
	}
	if pruned.Exists || pruned.CreatedAt != nil || pruned.UpdatedAt != nil {
		t.Fatalf("expected pruned overlay Exists=false, got %+v", pruned)
	}
	// Verify DB row actually removed.
	rowCount, err := database.ReadQueries().CountOwnOverlays(ctx, sqlcgen.CountOwnOverlaysParams{
		UserID: alice.UserID.Int64(),
		Kind:   sql.NullString{String: "radical", Valid: true},
	})
	if err != nil {
		t.Fatalf("CountOwnOverlays: %v", err)
	}
	if rowCount != 0 {
		t.Fatalf("CountOwnOverlays after prune = %d, want 0", rowCount)
	}

	// Idempotent Delete on Alice's kanji overlay.
	if err := svc.Delete(ctx, alice, kSun.publicID); err != nil {
		t.Fatalf("Delete(alice): %v", err)
	}
	if err := svc.Delete(ctx, alice, kSun.publicID); err != nil {
		t.Fatalf("Delete(alice second time): %v", err)
	}
	afterDel, err := svc.Get(ctx, alice, kSun.publicID)
	if err != nil || afterDel.Exists {
		t.Fatalf("Get after delete = (%+v, %v), want Exists=false", afterDel, err)
	}
}

func TestServiceHiddenReadingsReplaceSyncSurvival(t *testing.T) {
	ctx := t.Context()
	database := openOverlayTestDB(t)
	svc := overlays.NewService(database, slog.New(slog.DiscardHandler))
	alice := seedUser(t, database, "alice", "user")

	k := seedKanji(t, database, "海", "ocean", "Meer", []sqlcgen.InsertKanjiReadingParams{
		{ReadingType: "on", Reading: "カイ", IsPrimary: 1, IsJoyo: 1, SortOrder: 0},
		{ReadingType: "kun", Reading: "うみ", IsPrimary: 1, IsJoyo: 1, SortOrder: 1},
	})

	// Attempting to hide a non-existent canonical reading fails with 422 overlay.hidden_reading.not_found.
	_, err := svc.Patch(ctx, alice, k.publicID, overlays.PatchInput{
		HasHiddenReadings: true,
		HiddenReadings:    []overlays.HiddenReading{{Type: overlays.ReadingTypeKun, Reading: "やま"}},
	})
	if !hasValidationCode(err, "hiddenReadings[0]", "overlay.hidden_reading.not_found") {
		t.Fatalf("expected overlay.hidden_reading.not_found, got %v", err)
	}

	// Hide valid reading "うみ".
	saved, err := svc.Patch(ctx, alice, k.publicID, overlays.PatchInput{
		HasHiddenReadings: true,
		HiddenReadings:    []overlays.HiddenReading{{Type: overlays.ReadingTypeKun, Reading: "うみ"}},
	})
	if err != nil || len(saved.HiddenReadings) != 1 {
		t.Fatalf("save hidden reading = (%+v, %v)", saved, err)
	}

	// Simulate lexicon replace-sync removing canonical kanji_readings!
	if _, err := database.WriteQueries().DeleteKanjiReadingsForSync(ctx, k.id); err != nil {
		t.Fatalf("DeleteKanjiReadingsForSync: %v", err)
	}

	// #46 Guardrail: Patching bookmark/note/synonyms/tags (HasHiddenReadings == false) MUST succeed
	// without failing on the now-stale hidden reading, and MUST preserve the hidden reading!
	updated, err := svc.Patch(ctx, alice, k.publicID, overlays.PatchInput{
		HasBookmarked:   true,
		Bookmarked:      true,
		HasPersonalNote: true,
		PersonalNote:    "Still works after replace sync",
	})
	if err != nil {
		t.Fatalf("Patch note/bookmark after replace sync failed: %v", err)
	}
	if !updated.Bookmarked || updated.PersonalNote != "Still works after replace sync" || len(updated.HiddenReadings) != 1 {
		t.Fatalf("unexpected overlay after replace sync patch: %+v", updated)
	}

	// Clearing hiddenReadings (HasHiddenReadings == true, empty slice) also succeeds.
	cleared, err := svc.Patch(ctx, alice, k.publicID, overlays.PatchInput{
		HasHiddenReadings: true,
		HiddenReadings:    nil,
	})
	if err != nil || len(cleared.HiddenReadings) != 0 || !cleared.Bookmarked {
		t.Fatalf("clear hiddenReadings = (%+v, %v)", cleared, err)
	}
}

func TestServiceValidationCapsAndUnicodeExpansion(t *testing.T) {
	ctx := t.Context()
	database := openOverlayTestDB(t)
	svc := overlays.NewService(database, slog.New(slog.DiscardHandler))
	alice := seedUser(t, database, "alice", "user")

	k := seedKanji(t, database, "山", "mountain", "Berg", []sqlcgen.InsertKanjiReadingParams{
		{ReadingType: "kun", Reading: "やま", IsPrimary: 1, IsJoyo: 1, SortOrder: 0},
	})

	cases := []struct {
		name  string
		in    overlays.PatchInput
		field string
		code  string
	}{
		{
			name:  "meaningMnemonic too long",
			in:    overlays.PatchInput{HasMeaningMnemonic: true, MeaningMnemonic: strings.Repeat("あ", 4001)},
			field: "meaningMnemonic",
			code:  "overlay.meaning_mnemonic.too_long",
		},
		{
			name:  "readingMnemonic too long",
			in:    overlays.PatchInput{HasReadingMnemonic: true, ReadingMnemonic: strings.Repeat("あ", 4001)},
			field: "readingMnemonic",
			code:  "overlay.reading_mnemonic.too_long",
		},
		{
			name:  "personalNote too long",
			in:    overlays.PatchInput{HasPersonalNote: true, PersonalNote: strings.Repeat("a", 8001)},
			field: "personalNote",
			code:  "overlay.personal_note.too_long",
		},
		{
			name:  "bidi override rejected",
			in:    overlays.PatchInput{HasPersonalNote: true, PersonalNote: "hello\u202Eworld"},
			field: "personalNote",
			code:  "overlay.text.invalid",
		},
		{
			name:  "newline in synonym rejected",
			in:    overlays.PatchInput{HasCustomSynonyms: true, CustomSynonyms: []string{"line1\nline2"}},
			field: "synonyms[0]",
			code:  "overlay.text.invalid",
		},
		{
			name:  "leading tab in synonym rejected",
			in:    overlays.PatchInput{HasCustomSynonyms: true, CustomSynonyms: []string{"\tflow"}},
			field: "synonyms[0]",
			code:  "overlay.text.invalid",
		},
		{
			name:  "empty synonym rejected",
			in:    overlays.PatchInput{HasCustomSynonyms: true, CustomSynonyms: []string{"   "}},
			field: "synonyms[0]",
			code:  "overlay.synonym.empty",
		},
		{
			name:  "synonym too long",
			in:    overlays.PatchInput{HasCustomSynonyms: true, CustomSynonyms: []string{strings.Repeat("x", 81)}},
			field: "synonyms[0]",
			code:  "overlay.synonym.too_long",
		},
		{
			name: "too many synonyms",
			in: func() overlays.PatchInput {
				syns := make([]string, 21)
				for i := range syns {
					syns[i] = string(rune('a' + i))
				}
				return overlays.PatchInput{HasCustomSynonyms: true, CustomSynonyms: syns}
			}(),
			field: "synonyms",
			code:  "overlay.synonyms.too_many",
		},
		{
			name:  "tag too long",
			in:    overlays.PatchInput{HasTags: true, Tags: []string{strings.Repeat("t", 49)}},
			field: "tags[0]",
			code:  "overlay.tag.too_long",
		},
		{
			name: "too many tags",
			in: func() overlays.PatchInput {
				tags := make([]string, 21)
				for i := range tags {
					tags[i] = string(rune('a' + i))
				}
				return overlays.PatchInput{HasTags: true, Tags: tags}
			}(),
			field: "tags",
			code:  "overlay.tags.too_many",
		},
		{
			name: "invalid hidden reading type",
			in: overlays.PatchInput{
				HasHiddenReadings: true,
				HiddenReadings:    []overlays.HiddenReading{{Type: "other", Reading: "やま"}},
			},
			field: "hiddenReadings[0].type",
			code:  "overlay.hidden_reading.invalid_type",
		},
		{
			name: "missing hidden reading stem",
			in: overlays.PatchInput{
				HasHiddenReadings: true,
				HiddenReadings:    []overlays.HiddenReading{{Type: overlays.ReadingTypeKun, Reading: "  "}},
			},
			field: "hiddenReadings[0].reading",
			code:  "overlay.hidden_reading.reading_required",
		},
		{
			name: "hidden reading stem > 64 runes",
			in: overlays.PatchInput{
				HasHiddenReadings: true,
				HiddenReadings:    []overlays.HiddenReading{{Type: overlays.ReadingTypeKun, Reading: strings.Repeat("あ", 65)}},
			},
			field: "hiddenReadings[0].reading",
			code:  "overlay.hidden_reading.reading_too_long",
		},
		{
			name: "hidden reading okurigana > 64 runes",
			in: overlays.PatchInput{
				HasHiddenReadings: true,
				HiddenReadings:    []overlays.HiddenReading{{Type: overlays.ReadingTypeKun, Reading: "やま", Okurigana: strings.Repeat("る", 65)}},
			},
			field: "hiddenReadings[0].okurigana",
			code:  "overlay.hidden_reading.okurigana_too_long",
		},
		{
			name: "too many hidden readings",
			in: func() overlays.PatchInput {
				hrs := make([]overlays.HiddenReading, 51)
				for i := range hrs {
					hrs[i] = overlays.HiddenReading{
						Type:    overlays.ReadingTypeKun,
						Reading: "あ" + string(rune('a'+i%26)) + string(rune('0'+i/26)),
					}
				}
				return overlays.PatchInput{HasHiddenReadings: true, HiddenReadings: hrs}
			}(),
			field: "hiddenReadings",
			code:  "overlay.hidden_readings.too_many",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.Patch(ctx, alice, k.publicID, tc.in)
			if !hasValidationCode(err, tc.field, tc.code) {
				t.Fatalf("Patch(%s) err = %v, want field=%q code=%q", tc.name, err, tc.field, tc.code)
			}
		})
	}
}

func TestServiceListFiltersCursorTagsAndBadges(t *testing.T) {
	ctx := t.Context()
	database := openOverlayTestDB(t)
	svc := overlays.NewService(database, slog.New(slog.DiscardHandler))

	alice := seedUser(t, database, "alice", "user")
	k1 := seedKanji(t, database, "火", "fire", "Feuer", nil)
	k2 := seedKanji(t, database, "水", "water", "Wasser", nil)
	_, r1Pub := seedRadical(t, database, "tree", "木", "Tree", "Baum")

	// Control updated_at timestamps for deterministic sorting & cursor pagination.
	// Note: timestamps are stored directly in Patch via time.Unix(..., 0).
	if _, err := svc.Patch(ctx, alice, k1.publicID, overlays.PatchInput{
		HasMeaningMnemonic: true,
		MeaningMnemonic:    "100% flame_burst",
		HasBookmarked:      true,
		Bookmarked:         true,
		HasTags:            true,
		Tags:               []string{"Elements", "N5"},
	}); err != nil {
		t.Fatalf("Patch k1: %v", err)
	}
	if _, err := svc.Patch(ctx, alice, k2.publicID, overlays.PatchInput{
		HasPersonalNote: true,
		PersonalNote:    "Flows downhill",
		HasBookmarked:   true,
		Bookmarked:      false,
		HasTags:         true,
		Tags:            []string{"elements"},
	}); err != nil {
		t.Fatalf("Patch k2: %v", err)
	}
	if _, err := svc.Patch(ctx, alice, r1Pub, overlays.PatchInput{
		HasBookmarked: true,
		Bookmarked:    true,
		HasTags:       true,
		Tags:          []string{"Nature"},
	}); err != nil {
		t.Fatalf("Patch r1: %v", err)
	}

	// Set deterministic updated_at values for cursor tests.
	if err := database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		for _, pair := range []struct {
			id int64
			ts int64
		}{
			{k1.id, 1000},
			{k2.id, 2000},
		} {
			row, err := q.GetOwnOverlayByEntryID(ctx, sqlcgen.GetOwnOverlayByEntryIDParams{
				UserID:  alice.UserID.Int64(),
				EntryID: pair.id,
			})
			if err != nil {
				return err
			}
			if _, err := q.UpsertOwnOverlay(ctx, sqlcgen.UpsertOwnOverlayParams{
				UserID:          row.UserID,
				EntryID:         row.EntryID,
				MeaningMnemonic: row.MeaningMnemonic,
				ReadingMnemonic: row.ReadingMnemonic,
				PersonalNote:    row.PersonalNote,
				Bookmarked:      row.Bookmarked,
				CreatedAt:       row.CreatedAt,
				UpdatedAt:       pair.ts,
			}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("adjust updated_at: %v", err)
	}

	// Filter by bookmarked=true.
	bookmarkedTrue := true
	bmList, err := svc.List(ctx, alice, overlays.ListFilter{Bookmarked: &bookmarkedTrue, Locale: "de"})
	if err != nil || bmList.Total != 2 || len(bmList.Items) != 2 {
		t.Fatalf("List(bookmarked=true) = (%+v, %v), want 2", bmList, err)
	}

	// Filter by kind=radical + locale=de.
	radKind := overlays.EntryKindRadical
	radList, err := svc.List(ctx, alice, overlays.ListFilter{EntryKind: &radKind, Locale: "de"})
	if err != nil || radList.Total != 1 || radList.Items[0].Entry.PrimaryMeaning != "Baum" {
		t.Fatalf("List(kind=radical, de) = (%+v, %v), want Baum", radList, err)
	}

	// Filter by tag case-insensitively.
	tagList, err := svc.List(ctx, alice, overlays.ListFilter{Tag: "ELEMENTS"})
	if err != nil || tagList.Total != 2 {
		t.Fatalf("List(tag=ELEMENTS) = (%+v, %v), want 2", tagList, err)
	}

	// Escaped LIKE query: "100%" matches k1 only, while "100x" matches nothing.
	qHit, err := svc.List(ctx, alice, overlays.ListFilter{Query: "100%"})
	if err != nil || qHit.Total != 1 || qHit.Items[0].Entry.EntryID != k1.publicID {
		t.Fatalf("List(q=100%%) = (%+v, %v), want k1", qHit, err)
	}
	qMiss, err := svc.List(ctx, alice, overlays.ListFilter{Query: "100x"})
	if err != nil || qMiss.Total != 0 {
		t.Fatalf("List(q=100x) = (%+v, %v), want 0", qMiss, err)
	}

	// Cursor pagination (updated_asc, limit=1).
	p1, err := svc.List(ctx, alice, overlays.ListFilter{Sort: overlays.SortByUpdatedAsc, Limit: 1})
	if err != nil || len(p1.Items) != 1 || p1.Items[0].Entry.EntryID != k1.publicID || p1.NextCursor == "" {
		t.Fatalf("page 1 = (%+v, %v)", p1, err)
	}
	// Cursor mismatch with sort order fails.
	if _, err := svc.List(ctx, alice, overlays.ListFilter{Sort: overlays.SortByUpdatedDesc, Cursor: p1.NextCursor}); !errors.Is(err, overlays.ErrInvalidCursor) {
		t.Fatalf("mismatched cursor = %v, want ErrInvalidCursor", err)
	}
	p2, err := svc.List(ctx, alice, overlays.ListFilter{Sort: overlays.SortByUpdatedAsc, Limit: 1, Cursor: p1.NextCursor})
	if err != nil || len(p2.Items) != 1 || p2.Items[0].Entry.EntryID != k2.publicID {
		t.Fatalf("page 2 = (%+v, %v)", p2, err)
	}

	// ListTags: "elements" has count 2, "n5" and "nature" have count 1.
	tagCounts, err := svc.ListTags(ctx, alice)
	if err != nil || len(tagCounts) != 3 || tagCounts[0].Count != 2 {
		t.Fatalf("ListTags = (%+v, %v)", tagCounts, err)
	}

	// LookupBadges: returns badges only for entries that have overlays.
	unknownID, _ := publicid.New()
	badges, err := svc.LookupBadges(ctx, alice, []string{k1.publicID, k1.publicID, unknownID, r1Pub})
	if err != nil || len(badges) != 2 {
		t.Fatalf("LookupBadges = (%+v, %v), want 2", badges, err)
	}
}
