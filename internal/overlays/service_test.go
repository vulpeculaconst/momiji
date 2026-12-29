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
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/internal/overlays"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

func testDoc(s string) *richtext.Document {
	doc, err := richtext.FromPlainText(s, richtext.LimitsNote)
	if err != nil {
		panic(err)
	}
	return doc
}

func rawTextDoc(s string) *richtext.Document {
	return &richtext.Document{
		Version: richtext.Version,
		Type:    "doc",
		Content: []richtext.Node{{
			Type:    richtext.NodeParagraph,
			Content: []richtext.Node{{Type: richtext.NodeText, Text: s}},
		}},
	}
}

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

	// Zero-state Get returns Exists=false, default selection modes, and non-nil slices.
	emptyRes, err := svc.Get(ctx, alice, kSun.publicID)
	if err != nil {
		t.Fatalf("Get(empty): %v", err)
	}
	if emptyRes.Exists || emptyRes.EntryKind != entryoverlay.EntryKindKanji || emptyRes.CreatedAt != nil || emptyRes.UpdatedAt != nil {
		t.Fatalf("unexpected zero-state overlay: %+v", emptyRes)
	}
	if emptyRes.Content.ReadingSelectionMode != entryoverlay.SelectionAllExceptHidden ||
		emptyRes.Content.MeaningSelectionMode != entryoverlay.SelectionAllExceptHidden ||
		emptyRes.Content.ReadingRules == nil || emptyRes.Content.CustomReadings == nil ||
		emptyRes.Content.MeaningRules == nil || emptyRes.Content.Synonyms == nil || emptyRes.Tags == nil {
		t.Fatalf("expected non-nil slices and default modes on zero-state overlay: %+v", emptyRes)
	}
	if contentPtr, err := svc.GetUserContentOverlay(ctx, alice, kSun.publicID); err != nil || contentPtr != nil {
		t.Fatalf("GetUserContentOverlay(empty) = (%+v, %v), want (nil, nil)", contentPtr, err)
	}

	// Alice patches kanji overlay with bookmark, mnemonics, note, rules, custom readings, synonyms, and tags.
	patched, err := svc.Patch(ctx, alice, kSun.publicID, overlays.PatchInput{
		HasReadingSelectionMode: true,
		ReadingSelectionMode:    entryoverlay.SelectionSelectedOnly,
		HasReadingRules:         true,
		ReadingRules: []entryoverlay.ReadingKey{
			{ReadingType: entryoverlay.ReadingTypeKun, Reading: "ひ"},
			{ReadingType: entryoverlay.ReadingTypeKun, Reading: "ひ"},
		},
		HasCustomReadings: true,
		CustomReadings: []entryoverlay.CustomReading{
			{ReadingType: entryoverlay.ReadingTypeKun, Reading: "か", Okurigana: "", IsPrimary: false, SortOrder: 1},
		},
		HasMeaningSelectionMode: true,
		MeaningSelectionMode:    entryoverlay.SelectionSelectedOnly,
		HasMeaningRules:         true,
		MeaningRules: []entryoverlay.MeaningRule{
			{Locale: "en", MeaningNorm: "Sun"},
			{Locale: "de", MeaningNorm: "sonne"},
		},
		HasMeaningMnemonic: true,
		MeaningMnemonic:    testDoc("  Bright sun\r\nover the horizon  "),
		HasReadingMnemonic: true,
		ReadingMnemonic:    testDoc("Hi!"),
		HasNote:            true,
		Note:               testDoc("Check stroke\torder"),
		HasBookmarked:      true,
		Bookmarked:         true,
		HasSynonyms:        true,
		Synonyms:           []string{"Day", "day", "Solar"},
		HasTags:            true,
		Tags:               []string{"JLPT-N5", "jlpt-n5", "Core"},
	})
	if err != nil {
		t.Fatalf("Patch(alice): %v", err)
	}
	if !patched.Exists || !patched.Bookmarked {
		t.Fatalf("patched overlay expected Exists=true, Bookmarked=true, got %+v", patched)
	}
	if richtext.PlainText(patched.Content.MeaningMnemonic) != "Bright sun\nover the horizon" {
		t.Fatalf("MeaningMnemonic = %q, want normalized LF", richtext.PlainText(patched.Content.MeaningMnemonic))
	}
	if patched.Content.ReadingSelectionMode != entryoverlay.SelectionSelectedOnly ||
		patched.Content.MeaningSelectionMode != entryoverlay.SelectionSelectedOnly {
		t.Fatalf("selection modes = (%q, %q)", patched.Content.ReadingSelectionMode, patched.Content.MeaningSelectionMode)
	}
	if !slices.Equal(patched.Content.Synonyms, []string{"Day", "Solar"}) {
		t.Fatalf("Synonyms = %v, want [Day Solar]", patched.Content.Synonyms)
	}
	if !slices.Equal(patched.Tags, []string{"Core", "JLPT-N5"}) {
		t.Fatalf("Tags = %v, want [Core JLPT-N5]", patched.Tags)
	}
	if len(patched.Content.ReadingRules) != 1 || patched.Content.ReadingRules[0].Reading != "ひ" {
		t.Fatalf("ReadingRules = %+v, want [kun ひ]", patched.Content.ReadingRules)
	}
	if len(patched.Content.CustomReadings) != 1 || patched.Content.CustomReadings[0].Reading != "か" {
		t.Fatalf("CustomReadings = %+v, want [kun か]", patched.Content.CustomReadings)
	}
	if len(patched.Content.MeaningRules) != 2 {
		t.Fatalf("MeaningRules = %+v, want 2", patched.Content.MeaningRules)
	}
	if contentPtr, err := svc.GetUserContentOverlay(ctx, alice, kSun.publicID); err != nil || contentPtr == nil || richtext.PlainText(contentPtr.Note) != "Check stroke order" {
		t.Fatalf("GetUserContentOverlay(saved) = (%+v, %v)", contentPtr, err)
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

	// Radical rejects readingMnemonic, readingSelectionMode=selected_only, readingRules, customReadings;
	// accepts meaningRules matching radical translations.
	_, err = svc.Patch(ctx, alice, radFirePub, overlays.PatchInput{
		HasReadingSelectionMode: true,
		ReadingSelectionMode:    entryoverlay.SelectionSelectedOnly,
		HasReadingMnemonic:      true,
		ReadingMnemonic:         testDoc("not allowed"),
		HasReadingRules:         true,
		ReadingRules:            []entryoverlay.ReadingKey{{ReadingType: entryoverlay.ReadingTypeOn, Reading: "カ"}},
		HasCustomReadings:       true,
		CustomReadings:          []entryoverlay.CustomReading{{ReadingType: entryoverlay.ReadingTypeOn, Reading: "カ"}},
	})
	if !hasValidationCode(err, "readingMnemonic", "overlay.reading_mnemonic.kanji_only") ||
		!hasValidationCode(err, "readingSelectionMode", "overlay.reading_selection_mode.kanji_only") ||
		!hasValidationCode(err, "readingRules", "overlay.reading_rules.kanji_only") ||
		!hasValidationCode(err, "customReadings", "overlay.custom_readings.kanji_only") {
		t.Fatalf("expected kanji_only issues on radical, got %v", err)
	}

	radOverlay, err := svc.Put(ctx, alice, radFirePub, overlays.PutInput{
		Content: entryoverlay.ContentOverlay{
			MeaningMnemonic: testDoc("Roaring flames"),
			MeaningRules:    []entryoverlay.MeaningRule{{Locale: "en", MeaningNorm: "fire"}},
		},
		Bookmarked: false,
	})
	if err != nil || !radOverlay.Exists || radOverlay.EntryKind != entryoverlay.EntryKindRadical || len(radOverlay.Content.MeaningRules) != 1 {
		t.Fatalf("Put(radical) = (%+v, %v)", radOverlay, err)
	}

	// Auto-prune when PATCH clears all remaining fields.
	pruned, err := svc.Patch(ctx, alice, radFirePub, overlays.PatchInput{
		HasMeaningMnemonic: true,
		MeaningMnemonic:    testDoc("   "),
		HasMeaningRules:    true,
		MeaningRules:       nil,
	})
	if err != nil {
		t.Fatalf("Patch(prune radical): %v", err)
	}
	if pruned.Exists || pruned.CreatedAt != nil || pruned.UpdatedAt != nil {
		t.Fatalf("expected pruned overlay Exists=false, got %+v", pruned)
	}
	rowCount, err := database.ReadQueries().CountOwnOverlays(ctx, sqlcgen.CountOwnOverlaysParams{
		UserID: alice.UserID.Int64(),
		Kind:   sql.NullString{String: "radical", Valid: true},
	})
	if err != nil || rowCount != 0 {
		t.Fatalf("CountOwnOverlays after prune = (%d, %v), want (0, nil)", rowCount, err)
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

func TestServiceReadingAndMeaningRulesReplaceSyncSurvival(t *testing.T) {
	ctx := t.Context()
	database := openOverlayTestDB(t)
	svc := overlays.NewService(database, slog.New(slog.DiscardHandler))
	alice := seedUser(t, database, "alice", "user")

	k := seedKanji(t, database, "海", "ocean", "Meer", []sqlcgen.InsertKanjiReadingParams{
		{ReadingType: "on", Reading: "カイ", IsPrimary: 1, IsJoyo: 1, SortOrder: 0},
		{ReadingType: "kun", Reading: "うみ", IsPrimary: 1, IsJoyo: 1, SortOrder: 1},
	})

	// Non-existent canonical reading rule fails with 422 overlay.reading_rule.not_found.
	_, err := svc.Patch(ctx, alice, k.publicID, overlays.PatchInput{
		HasReadingRules: true,
		ReadingRules:    []entryoverlay.ReadingKey{{ReadingType: entryoverlay.ReadingTypeKun, Reading: "やま"}},
	})
	if !hasValidationCode(err, "readingRules[0]", "overlay.reading_rule.not_found") {
		t.Fatalf("expected overlay.reading_rule.not_found, got %v", err)
	}

	// Non-existent canonical meaning rule fails with 422 overlay.meaning_rule.not_found.
	_, err = svc.Patch(ctx, alice, k.publicID, overlays.PatchInput{
		HasMeaningRules: true,
		MeaningRules:    []entryoverlay.MeaningRule{{Locale: "en", MeaningNorm: "mountain"}},
	})
	if !hasValidationCode(err, "meaningRules[0]", "overlay.meaning_rule.not_found") {
		t.Fatalf("expected overlay.meaning_rule.not_found, got %v", err)
	}

	// Save valid reading rule and meaning rule.
	saved, err := svc.Patch(ctx, alice, k.publicID, overlays.PatchInput{
		HasReadingRules: true,
		ReadingRules:    []entryoverlay.ReadingKey{{ReadingType: entryoverlay.ReadingTypeKun, Reading: "うみ"}},
		HasMeaningRules: true,
		MeaningRules:    []entryoverlay.MeaningRule{{Locale: "en", MeaningNorm: "ocean"}},
	})
	if err != nil || len(saved.Content.ReadingRules) != 1 || len(saved.Content.MeaningRules) != 1 {
		t.Fatalf("save rules = (%+v, %v)", saved, err)
	}

	// Simulate lexicon replace-sync removing canonical kanji_readings & kanji_meanings!
	if err := database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		if _, err := q.DeleteKanjiReadingsForSync(ctx, k.id); err != nil {
			return err
		}
		_, err := q.DeleteKanjiMeanings(ctx, k.id)
		return err
	}); err != nil {
		t.Fatalf("delete canonical readings/meanings: %v", err)
	}

	// #46 Guardrail: Patching bookmark/note without touching rules MUST succeed and preserve existing rules!
	updated, err := svc.Patch(ctx, alice, k.publicID, overlays.PatchInput{
		HasBookmarked: true,
		Bookmarked:    true,
		HasNote:       true,
		Note:          testDoc("Still works after replace sync"),
	})
	if err != nil {
		t.Fatalf("Patch note/bookmark after replace sync failed: %v", err)
	}
	if !updated.Bookmarked || richtext.PlainText(updated.Content.Note) != "Still works after replace sync" ||
		len(updated.Content.ReadingRules) != 1 || len(updated.Content.MeaningRules) != 1 {
		t.Fatalf("unexpected overlay after replace sync patch: %+v", updated)
	}

	// Clearing rules explicitly also succeeds.
	cleared, err := svc.Patch(ctx, alice, k.publicID, overlays.PatchInput{
		HasReadingRules: true,
		ReadingRules:    nil,
		HasMeaningRules: true,
		MeaningRules:    nil,
	})
	if err != nil || len(cleared.Content.ReadingRules) != 0 || len(cleared.Content.MeaningRules) != 0 || !cleared.Bookmarked {
		t.Fatalf("clear rules = (%+v, %v)", cleared, err)
	}
}

func TestServiceValidationCaps(t *testing.T) {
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
			in:    overlays.PatchInput{HasMeaningMnemonic: true, MeaningMnemonic: rawTextDoc(strings.Repeat("あ", 4001))},
			field: "meaningMnemonic",
			code:  richtext.CodeTooLong,
		},
		{
			name:  "readingMnemonic too long",
			in:    overlays.PatchInput{HasReadingMnemonic: true, ReadingMnemonic: rawTextDoc(strings.Repeat("あ", 4001))},
			field: "readingMnemonic",
			code:  richtext.CodeTooLong,
		},
		{
			name:  "note too long",
			in:    overlays.PatchInput{HasNote: true, Note: rawTextDoc(strings.Repeat("a", 8001))},
			field: "note",
			code:  richtext.CodeTooLong,
		},
		{
			name:  "newline in synonym rejected",
			in:    overlays.PatchInput{HasSynonyms: true, Synonyms: []string{"line1\nline2"}},
			field: "synonyms[0]",
			code:  "overlay.text.control_characters",
		},
		{
			name:  "empty synonym rejected",
			in:    overlays.PatchInput{HasSynonyms: true, Synonyms: []string{"   "}},
			field: "synonyms[0]",
			code:  "overlay.synonym.empty",
		},
		{
			name:  "synonym too long",
			in:    overlays.PatchInput{HasSynonyms: true, Synonyms: []string{strings.Repeat("x", 81)}},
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
				return overlays.PatchInput{HasSynonyms: true, Synonyms: syns}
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
			name: "invalid reading rule type",
			in: overlays.PatchInput{
				HasReadingRules: true,
				ReadingRules:    []entryoverlay.ReadingKey{{ReadingType: "other", Reading: "やま"}},
			},
			field: "readingRules[0].readingType",
			code:  "overlay.reading_rule.invalid_type",
		},
		{
			name: "invalid custom reading script",
			in: overlays.PatchInput{
				HasCustomReadings: true,
				CustomReadings:    []entryoverlay.CustomReading{{ReadingType: entryoverlay.ReadingTypeKun, Reading: "yama"}},
			},
			field: "customReadings[0].reading",
			code:  "overlay.custom_reading.invalid_script",
		},
		{
			name: "invalid meaning rule locale",
			in: overlays.PatchInput{
				HasMeaningRules: true,
				MeaningRules:    []entryoverlay.MeaningRule{{Locale: "fr", MeaningNorm: "montagne"}},
			},
			field: "meaningRules[0].locale",
			code:  "overlay.meaning_rule.invalid_locale",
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

	if _, err := svc.Patch(ctx, alice, k1.publicID, overlays.PatchInput{
		HasMeaningMnemonic: true,
		MeaningMnemonic:    testDoc("100% flame_burst"),
		HasBookmarked:      true,
		Bookmarked:         true,
		HasTags:            true,
		Tags:               []string{"Elements", "N5"},
	}); err != nil {
		t.Fatalf("Patch k1: %v", err)
	}
	if _, err := svc.Patch(ctx, alice, k2.publicID, overlays.PatchInput{
		HasNote:       true,
		Note:          testDoc("Flows downhill"),
		HasBookmarked: true,
		Bookmarked:    false,
		HasTags:       true,
		Tags:          []string{"elements"},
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
				UserID:               row.UserID,
				EntryID:              row.EntryID,
				MeaningMnemonic:      row.MeaningMnemonic,
				ReadingMnemonic:      row.ReadingMnemonic,
				PersonalNote:         row.PersonalNote,
				Bookmarked:           row.Bookmarked,
				ReadingSelectionMode: row.ReadingSelectionMode,
				MeaningSelectionMode: row.MeaningSelectionMode,
				CreatedAt:            row.CreatedAt,
				UpdatedAt:            pair.ts,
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
	radKind := entryoverlay.EntryKindRadical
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

func TestVocabOverlayRoundTripAndCrossKindValidation(t *testing.T) {
	ctx := t.Context()
	database := openOverlayTestDB(t)
	svc := overlays.NewService(database, slog.New(slog.DiscardHandler))
	alice := seedUser(t, database, "vocabovl1", "user")

	vPub, err := publicid.New()
	if err != nil {
		t.Fatalf("publicid.New: %v", err)
	}
	if err := database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		le, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: vPub, Kind: "vocab"})
		if err != nil {
			return err
		}
		if _, err := q.CreateVocab(ctx, sqlcgen.CreateVocabParams{
			ID: le.ID, DisplayForm: "食べる", PrimaryReading: "たべる", IsCommon: 1, UsuallyKana: 0, FrequencySortKey: 100,
		}); err != nil {
			return err
		}
		if _, err := q.InsertVocabReading(ctx, sqlcgen.InsertVocabReadingParams{
			VocabID: le.ID, Reading: "たべる", IsPrimary: 1, IsCommon: 1, IsSearchOnly: 0, NoKanji: 0, PriorityTags: "[]", InfoTags: "[]", SortOrder: 0,
		}); err != nil {
			return err
		}
		if _, err := q.InsertVocabReading(ctx, sqlcgen.InsertVocabReadingParams{
			VocabID: le.ID, Reading: "たべーる", IsPrimary: 0, IsCommon: 0, IsSearchOnly: 1, NoKanji: 0, PriorityTags: "[]", InfoTags: "[]", SortOrder: 1,
		}); err != nil {
			return err
		}
		s, err := q.InsertVocabSense(ctx, sqlcgen.InsertVocabSenseParams{VocabID: le.ID, SortOrder: 0})
		if err != nil {
			return err
		}
		if err := q.InsertVocabSenseGloss(ctx, sqlcgen.InsertVocabSenseGlossParams{
			SenseID: s.ID, Locale: "en", Gloss: "to eat", GlossNorm: "to eat", IsExpl: 0, SortOrder: 0,
		}); err != nil {
			return err
		}
		return q.InsertVocabSenseGloss(ctx, sqlcgen.InsertVocabSenseGlossParams{
			SenseID: s.ID, Locale: "de", Gloss: "essen", GlossNorm: "essen", IsExpl: 0, SortOrder: 0,
		})
	}); err != nil {
		t.Fatalf("seed vocab: %v", err)
	}

	// Put valid vocab overlay.
	saved, err := svc.Put(ctx, alice, vPub, overlays.PutInput{
		Content: entryoverlay.ContentOverlay{
			ReadingSelectionMode: entryoverlay.SelectionAllExceptHidden,
			ReadingRules:         []entryoverlay.ReadingKey{{ReadingType: entryoverlay.ReadingTypeVocab, Reading: "たべる"}},
			CustomReadings:       []entryoverlay.CustomReading{{ReadingType: entryoverlay.ReadingTypeVocab, Reading: "たべ", IsPrimary: false, SortOrder: 0}},
			MeaningSelectionMode: entryoverlay.SelectionAllExceptHidden,
			MeaningRules:         []entryoverlay.MeaningRule{{Locale: "en", MeaningNorm: "to eat"}},
			MeaningMnemonic:      testDoc("Eat at the table"),
			ReadingMnemonic:      testDoc("Sounds like ta-bear"),
		},
		Bookmarked: true,
		Tags:       []string{"verbs"},
	})
	if err != nil {
		t.Fatalf("Put vocab overlay: %v", err)
	}
	if !saved.Exists || saved.EntryKind != entryoverlay.EntryKindVocab || len(saved.Content.ReadingRules) != 1 {
		t.Fatalf("unexpected saved vocab overlay: %+v", saved)
	}

	// List with kind=vocab & locale=de populates nested Vocab summary.
	vKind := entryoverlay.EntryKindVocab
	list, err := svc.List(ctx, alice, overlays.ListFilter{EntryKind: &vKind, Locale: "de"})
	if err != nil || list.Total != 1 || list.Items[0].Entry.Vocab == nil || list.Items[0].Entry.PrimaryMeaning != "essen" || list.Items[0].Entry.DisplayName != "食べる" {
		t.Fatalf("List(kind=vocab, de) = (%+v, %v)", list, err)
	}

	// Reject search-only reading rule and cross-kind ReadingTypeOn on vocab.
	if _, err := svc.Put(ctx, alice, vPub, overlays.PutInput{
		Content: entryoverlay.ContentOverlay{
			ReadingRules: []entryoverlay.ReadingKey{{ReadingType: entryoverlay.ReadingTypeVocab, Reading: "たべーる"}},
		},
	}); err == nil {
		t.Fatal("expected search-only vocab reading rule to be rejected")
	}
	if _, err := svc.Put(ctx, alice, vPub, overlays.PutInput{
		Content: entryoverlay.ContentOverlay{
			ReadingRules: []entryoverlay.ReadingKey{{ReadingType: entryoverlay.ReadingTypeOn, Reading: "たべる"}},
		},
	}); err == nil {
		t.Fatal("expected ReadingTypeOn on vocab to be rejected")
	}
}

func TestOverlayListQueryMatchesRubyBaseAndReadingWithoutLeakingKeys(t *testing.T) {
	ctx := t.Context()
	database := openOverlayTestDB(t)
	svc := overlays.NewService(database, slog.New(slog.DiscardHandler))
	alice := seedUser(t, database, "alice_ruby", "user")
	k1 := seedKanji(t, database, "曜", "weekday", "Wochentag", []sqlcgen.InsertKanjiReadingParams{
		{ReadingType: "on", Reading: "ヨウ", Okurigana: "", IsPrimary: 1, SortOrder: 0},
	})

	rubyDoc, err := richtext.ParseAndValidate(
		[]byte(`{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"ruby","attrs":{"base":"紅葉","rt":"もみじ"}}]}]}`),
		richtext.LimitsNote,
	)
	if err != nil {
		t.Fatalf("ParseAndValidate ruby doc: %v", err)
	}
	if _, err := svc.Put(ctx, alice, k1.publicID, overlays.PutInput{
		Content: entryoverlay.ContentOverlay{
			Note: rubyDoc,
		},
	}); err != nil {
		t.Fatalf("Put ruby overlay: %v", err)
	}

	for _, hit := range []string{"紅葉", "もみじ", "紅葉(もみじ)"} {
		res, err := svc.List(ctx, alice, overlays.ListFilter{Query: hit})
		if err != nil || res.Total != 1 || res.Items[0].Entry.EntryID != k1.publicID {
			t.Fatalf("List(q=%q) = (%+v, %v), want k1", hit, res, err)
		}
	}
	for _, miss := range []string{"ruby", "attrs", "base"} {
		res, err := svc.List(ctx, alice, overlays.ListFilter{Query: miss})
		if err != nil || res.Total != 0 {
			t.Fatalf("List(q=%q) leaked JSON key = (%+v, %v), want 0", miss, res, err)
		}
	}
}

func TestOverlayListQueryMatchesCalloutTitleAndBodyWithoutMatchingTone(t *testing.T) {
	ctx := t.Context()
	database := openOverlayTestDB(t)
	svc := overlays.NewService(database, slog.New(slog.DiscardHandler))
	alice := seedUser(t, database, "alice_callout", "user")
	k1 := seedKanji(t, database, "火", "fire", "Feuer", []sqlcgen.InsertKanjiReadingParams{
		{ReadingType: "on", Reading: "カ", Okurigana: "", IsPrimary: 1, SortOrder: 0},
	})

	calloutDoc, err := richtext.ParseAndValidate(
		[]byte(`{"version":1,"type":"doc","content":[{"type":"callout","attrs":{"tone":"warning","title":"Watch stroke order"},"content":[{"type":"paragraph","content":[{"type":"text","text":"Inner flames first."}]}]}]}`),
		richtext.LimitsNote,
	)
	if err != nil {
		t.Fatalf("ParseAndValidate callout doc: %v", err)
	}
	if _, err := svc.Put(ctx, alice, k1.publicID, overlays.PutInput{
		Content: entryoverlay.ContentOverlay{
			Note: calloutDoc,
		},
	}); err != nil {
		t.Fatalf("Put callout overlay: %v", err)
	}

	for _, hit := range []string{"stroke order", "Inner flames"} {
		res, err := svc.List(ctx, alice, overlays.ListFilter{Query: hit})
		if err != nil || res.Total != 1 || res.Items[0].Entry.EntryID != k1.publicID {
			t.Fatalf("List(q=%q) = (%+v, %v), want k1", hit, res, err)
		}
	}
	for _, miss := range []string{"warning", "callout", "tone"} {
		res, err := svc.List(ctx, alice, overlays.ListFilter{Query: miss})
		if err != nil || res.Total != 0 {
			t.Fatalf("List(q=%q) leaked callout metadata = (%+v, %v), want 0", miss, res, err)
		}
	}
}
