package kanji_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/kanji"
	"github.com/vulpeculaconst/momiji/internal/server"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

type apiErrorResp struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"requestId"`
	Issues    []struct {
		Field  string         `json:"field"`
		Code   string         `json:"code"`
		Params map[string]any `json:"params"`
	} `json:"issues"`
}

type kanjiTestAuthenticator struct{}

func (kanjiTestAuthenticator) Authenticate(_ context.Context, creds server.AuthCredentials) (authz.Principal, error) {
	uid, _ := db.NewUserID(1)
	switch creds.Token {
	case "user-token":
		return authz.Authenticated(uid, "usrKanjiUser0001", 1, "ses001", "bearer", authz.RoleUser, false)
	case "curator-token":
		return authz.Authenticated(uid, "usrKanjiCur00001", 2, "ses002", "bearer", authz.RoleCurator, false)
	case "admin-token":
		return authz.Authenticated(uid, "usrKanjiAdm00001", 3, "ses003", "bearer", authz.RoleAdmin, false)
	default:
		return authz.Anonymous(), nil
	}
}

func newKanjiTestServer(t *testing.T) (http.Handler, *db.DB) {
	return newKanjiTestServerWithPublicRead(t, false)
}

func newKanjiTestServerWithPublicRead(t *testing.T, publicRead bool) (http.Handler, *db.DB) {
	t.Helper()
	ctx := t.Context()

	dbPath := filepath.Join(t.TempDir(), "kanji_test.db")
	database, err := db.Open(ctx, dbPath)
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() {
		_ = database.Close()
	})
	if err := database.Migrate(ctx); err != nil {
		t.Fatalf("db.Migrate: %v", err)
	}

	logger := slog.New(slog.DiscardHandler)
	h := kanji.NewHandler(kanji.NewService(database, publicRead), logger)
	srv, err := server.NewServer(server.Options{
		Health:        database,
		Logger:        logger,
		Authenticator: kanjiTestAuthenticator{},
		RegisterAPI:   h.Register,
	})
	if err != nil {
		t.Fatalf("server.NewServer: %v", err)
	}
	return srv, database
}

func doJSON(t *testing.T, handler http.Handler, method, target string, payload any) *httptest.ResponseRecorder {
	return doJSONWithToken(t, handler, method, target, payload, "admin-token")
}

func doJSONWithToken(t *testing.T, handler http.Handler, method, target string, payload any, token string) *httptest.ResponseRecorder {
	t.Helper()
	var bodyReader *bytes.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			t.Fatalf("marshal payload: %v", err)
		}
		bodyReader = bytes.NewReader(raw)
	} else {
		bodyReader = bytes.NewReader(nil)
	}

	req := httptest.NewRequest(method, target, bodyReader)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if method != http.MethodGet && method != http.MethodHead {
		req.Header.Set("Sec-Fetch-Site", "same-origin")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func doRawJSON(t *testing.T, handler http.Handler, method, target, rawJSON string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, strings.NewReader(rawJSON))
	req.Header.Set("Content-Type", "application/json")
	if method != http.MethodGet && method != http.MethodHead {
		req.Header.Set("Sec-Fetch-Site", "same-origin")
	}
	req.Header.Set("Authorization", "Bearer admin-token")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

type seedRadicalOpts struct {
	slug         string
	char         string
	kangxiNum    int64
	canonicalID  int64
	strokeCount  int64
	japaneseName string
	nameEn       string
	nameDe       string
}

func seedRadical(t *testing.T, database *db.DB, opts seedRadicalOpts) (int64, string) {
	t.Helper()
	pubID, err := publicid.New()
	if err != nil {
		t.Fatalf("publicid.New: %v", err)
	}
	var internalID int64
	err = database.WriteTx(t.Context(), func(q *sqlcgen.Queries) error {
		le, err := q.CreateLexiconEntry(t.Context(), sqlcgen.CreateLexiconEntryParams{
			PublicID: pubID,
			Kind:     "radical",
		})
		if err != nil {
			return err
		}
		internalID = le.ID

		var char sql.NullString
		if opts.char != "" {
			char = sql.NullString{String: opts.char, Valid: true}
		}
		var kangxi sql.NullInt64
		if opts.kangxiNum > 0 {
			kangxi = sql.NullInt64{Int64: opts.kangxiNum, Valid: true}
		}
		var canonical sql.NullInt64
		if opts.canonicalID > 0 {
			canonical = sql.NullInt64{Int64: opts.canonicalID, Valid: true}
		}

		if _, err := q.CreateRadical(t.Context(), sqlcgen.CreateRadicalParams{
			ID:                 le.ID,
			Slug:               opts.slug,
			Character:          char,
			KangxiNumber:       kangxi,
			CanonicalRadicalID: canonical,
			StrokeCount:        opts.strokeCount,
			JapaneseName:       opts.japaneseName,
		}); err != nil {
			return err
		}
		if opts.nameEn != "" {
			if _, err := q.UpsertRadicalTranslation(t.Context(), sqlcgen.UpsertRadicalTranslationParams{
				RadicalID: le.ID,
				Locale:    "en",
				Name:      opts.nameEn,
				Mnemonic:  "",
			}); err != nil {
				return err
			}
		}
		if opts.nameDe != "" {
			if _, err := q.UpsertRadicalTranslation(t.Context(), sqlcgen.UpsertRadicalTranslationParams{
				RadicalID: le.ID,
				Locale:    "de",
				Name:      opts.nameDe,
				Mnemonic:  "",
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("seedRadical(%s): %v", opts.slug, err)
	}
	return internalID, pubID
}

func linkRadicalOriginKanji(t *testing.T, database *db.DB, radicalID int64, kanjiPublicID string) {
	t.Helper()
	err := database.WriteTx(t.Context(), func(q *sqlcgen.Queries) error {
		k, err := q.GetKanjiByPublicID(t.Context(), kanjiPublicID)
		if err != nil {
			return err
		}
		_, err = q.UpsertRadicalOriginKanji(t.Context(), sqlcgen.UpsertRadicalOriginKanjiParams{
			RadicalID: radicalID,
			KanjiID:   k.ID,
		})
		return err
	})
	if err != nil {
		t.Fatalf("linkRadicalOriginKanji: %v", err)
	}
}

func mustCreateKanji(t *testing.T, handler http.Handler, payload map[string]any) kanji.KanjiDetailDTO {
	t.Helper()
	rec := doJSON(t, handler, http.MethodPost, "/api/v1/kanji", payload)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /api/v1/kanji status = %d, want 201; body=%s", rec.Code, rec.Body.String())
	}
	var dto kanji.KanjiDetailDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &dto); err != nil {
		t.Fatalf("unmarshal 201 kanji: %v", err)
	}
	wantLoc := "/api/v1/kanji/" + dto.ID
	if loc := rec.Header().Get("Location"); loc != wantLoc {
		t.Fatalf("Location = %q, want %q", loc, wantLoc)
	}
	if !publicid.IsValid(dto.ID) {
		t.Fatalf("created kanji ID %q is not a valid publicid", dto.ID)
	}
	return dto
}

func TestKanjiCRUDDecompositionBilingualAndFilters(t *testing.T) {
	handler, database := newKanjiTestServer(t)

	// 1. Initial empty list returns non-null items array and total 0.
	emptyRec := doJSON(t, handler, http.MethodGet, "/api/v1/kanji", nil)
	if emptyRec.Code != http.StatusOK {
		t.Fatalf("initial GET /api/v1/kanji status = %d, want 200; body=%s", emptyRec.Code, emptyRec.Body.String())
	}
	if cc := emptyRec.Header().Get("Cache-Control"); cc != "private, no-store" {
		t.Errorf("Cache-Control = %q, want private, no-store", cc)
	}
	if !strings.Contains(emptyRec.Body.String(), `"items":[]`) {
		t.Fatalf("expected non-null empty items array, got %s", emptyRec.Body.String())
	}

	// Seed radicals: 水 (canonical, Kangxi #85), 氵 (variant of 水), 木 (Kangxi #75).
	radWaterID, radWaterPub := seedRadical(t, database, seedRadicalOpts{
		slug:         "water",
		char:         "水",
		kangxiNum:    85,
		strokeCount:  4,
		japaneseName: "みず",
		nameEn:       "Water",
		nameDe:       "Wasser",
	})
	radSanzuiID, radSanzuiPub := seedRadical(t, database, seedRadicalOpts{
		slug:         "sanzui",
		char:         "氵",
		canonicalID:  radWaterID,
		strokeCount:  3,
		japaneseName: "さんずい",
		nameEn:       "Water (left)",
		nameDe:       "Wasser (links)",
	})
	_, radTreePub := seedRadical(t, database, seedRadicalOpts{
		slug:         "tree",
		char:         "木",
		kangxiNum:    75,
		strokeCount:  4,
		japaneseName: "き",
		nameEn:       "Tree",
		nameDe:       "Baum",
	})

	// Create Kanji fixtures:
	// 水 (pictograph, derived radicals: 水 & 氵)
	kWater := mustCreateKanji(t, handler, map[string]any{
		"character":       "水",
		"strokeCount":     4,
		"kangxiRadicalId": radWaterPub,
		"jlptLevel":       5,
		"joyoGrade":       1,
		"frequencyRank":   223,
		"compositionType": "pictograph",
		"readings": []map[string]any{
			{"type": "on", "reading": "スイ", "isPrimary": true, "sortOrder": 0},
			{"type": "kun", "reading": "みず", "isPrimary": true, "sortOrder": 0},
			{"type": "nanori", "reading": "み", "isJoyo": false, "sortOrder": 0},
			// Duplicate reading should be deduplicated cleanly.
			{"type": "on", "reading": "スイ", "isPrimary": false, "sortOrder": 5},
		},
		"translations": map[string]any{
			"en": map[string]any{
				"meanings":        []map[string]any{{"text": "water", "isPrimary": true, "sortOrder": 0}},
				"meaningMnemonic": "Flowing stream.",
			},
			"de": map[string]any{
				"meanings": []map[string]any{{"text": "Wasser", "isPrimary": true, "sortOrder": 0}},
			},
		},
		"tags": []map[string]any{
			{"key": "genki", "value": "ch5"},
			{"key": "genki", "value": "ch5"}, // duplicate deduped
		},
	})
	linkRadicalOriginKanji(t, database, radWaterID, kWater.ID)
	linkRadicalOriginKanji(t, database, radSanzuiID, kWater.ID)

	if kWater.Codepoint != "U+6C34" {
		t.Fatalf("水 codepoint = %q, want U+6C34", kWater.Codepoint)
	}
	if len(kWater.Readings) != 3 {
		t.Fatalf("水 readings count = %d (want 3 after dedupe): %+v", len(kWater.Readings), kWater.Readings)
	}
	if len(kWater.Tags) != 1 {
		t.Fatalf("水 tags count = %d (want 1 after dedupe): %+v", len(kWater.Tags), kWater.Tags)
	}

	// Verify Water's German-only-meanings locale did NOT need a placeholder kanji_translations row.
	waterRow, err := database.ReadQueries().GetKanjiByPublicID(t.Context(), kWater.ID)
	if err != nil {
		t.Fatalf("GetKanjiByPublicID(水): %v", err)
	}
	waterTransRows, err := database.ReadQueries().ListKanjiTranslations(t.Context(), waterRow.ID)
	if err != nil {
		t.Fatalf("ListKanjiTranslations(水): %v", err)
	}
	if len(waterTransRows) != 1 || waterTransRows[0].Locale != "en" {
		t.Fatalf("expected only en row in kanji_translations when de has empty mnemonics, got %+v", waterTransRows)
	}

	// 毎 (every)
	kEvery := mustCreateKanji(t, handler, map[string]any{
		"character":     "毎",
		"strokeCount":   6,
		"jlptLevel":     5,
		"joyoGrade":     2,
		"frequencyRank": 436,
		"readings": []map[string]any{
			{"type": "on", "reading": "マイ", "isPrimary": true},
			{"type": "kun", "reading": "ごと", "okurigana": "に", "isPrimary": false},
		},
		"translations": map[string]any{
			"en": map[string]any{
				"meanings": []map[string]any{{"text": "every", "isPrimary": true}},
			},
		},
		"tags": []map[string]any{
			{"key": "genki", "value": "ch4"},
		},
	})

	// 海 (sea): components 氵 (variant of 水, semantic, hen) + 毎 (phonetic, tsukuri).
	// Intentionally omit kangxiRadicalId so ?radicalId=<水> proves variant matching via kanji_components!
	kSea := mustCreateKanji(t, handler, map[string]any{
		"character":       "海",
		"strokeCount":     9,
		"jlptLevel":       4,
		"joyoGrade":       2,
		"frequencyRank":   200,
		"compositionType": "phono_semantic",
		"readings": []map[string]any{
			{"type": "on", "reading": "カイ", "isPrimary": true},
			{"type": "kun", "reading": "うみ", "isPrimary": true},
		},
		"components": []map[string]any{
			{"componentId": radSanzuiPub, "role": "semantic", "position": "hen", "sortOrder": 0},
			{"componentId": kEvery.ID, "role": "phonetic", "position": "tsukuri", "sortOrder": 1},
		},
		"translations": map[string]any{
			"en": map[string]any{
				"meanings":        []map[string]any{{"text": "sea", "isPrimary": true, "sortOrder": 0}, {"text": "ocean", "sortOrder": 1}},
				"meaningMnemonic": "Every day by the water is the sea.",
				"readingMnemonic": "Kai swims in the umi.",
				"etymologyNote":   "氵 (water) + 毎 (phonetic)",
			},
			"de": map[string]any{
				"meanings":        []map[string]any{{"text": "Meer", "isPrimary": true, "sortOrder": 0}},
				"meaningMnemonic": "Jeden Tag am Wasser ist das Meer.",
			},
		},
		"tags": []map[string]any{
			{"key": "genki", "value": "ch5"},
			{"key": "theme", "value": "nature"},
		},
	})

	// 音 (sound)
	kSound := mustCreateKanji(t, handler, map[string]any{
		"character":     "音",
		"strokeCount":   9,
		"jlptLevel":     4,
		"joyoGrade":     1,
		"frequencyRank": 491,
		"readings": []map[string]any{
			{"type": "on", "reading": "オン", "isPrimary": true},
			{"type": "kun", "reading": "おと", "isPrimary": true},
		},
		"translations": map[string]any{
			"en": map[string]any{
				"meanings": []map[string]any{{"text": "sound", "isPrimary": true}},
			},
		},
	})

	// 郷 (hometown)
	kHometown := mustCreateKanji(t, handler, map[string]any{
		"character":     "郷",
		"strokeCount":   11,
		"jlptLevel":     1,
		"joyoGrade":     8,
		"frequencyRank": 1200,
		"readings": []map[string]any{
			{"type": "on", "reading": "キョウ", "isPrimary": true},
			{"type": "kun", "reading": "さと"},
		},
		"translations": map[string]any{
			"en": map[string]any{
				"meanings": []map[string]any{{"text": "hometown", "isPrimary": true}},
			},
		},
	})

	// 響 (echo): phono_semantic, components 郷 (phonetic, kanmuri) + 音 (semantic, ashi).
	// English-only translation to verify de -> en fallback!
	kEcho := mustCreateKanji(t, handler, map[string]any{
		"character":       "響",
		"strokeCount":     20,
		"jlptLevel":       1,
		"joyoGrade":       8,
		"compositionType": "phono_semantic",
		"readings": []map[string]any{
			{"type": "on", "reading": "キョウ", "isPrimary": true},
			{"type": "kun", "reading": "ひび", "okurigana": "く", "isPrimary": true},
		},
		"components": []map[string]any{
			{"componentId": kHometown.ID, "role": "phonetic", "position": "kanmuri", "sortOrder": 0},
			{"componentId": kSound.ID, "role": "semantic", "position": "ashi", "sortOrder": 1},
		},
		"translations": map[string]any{
			"en": map[string]any{
				"meanings":        []map[string]any{{"text": "echo", "isPrimary": true}, {"text": "resound", "sortOrder": 1}},
				"meaningMnemonic": "Sound echoing across your hometown.",
			},
		},
		"tags": []map[string]any{
			{"key": "book", "value": "tobira"},
		},
	})

	// 木 & 林 (compound_ideograph, component without position)
	kTree := mustCreateKanji(t, handler, map[string]any{
		"character":       "木",
		"strokeCount":     4,
		"kangxiRadicalId": radTreePub,
		"jlptLevel":       5,
		"joyoGrade":       1,
		"frequencyRank":   317,
		"compositionType": "pictograph",
		"readings": []map[string]any{
			{"type": "on", "reading": "モク", "isPrimary": true},
			{"type": "kun", "reading": "き", "isPrimary": true},
		},
		"translations": map[string]any{
			"en": map[string]any{"meanings": []map[string]any{{"text": "tree", "isPrimary": true}}},
			"de": map[string]any{"meanings": []map[string]any{{"text": "Baum", "isPrimary": true}}},
		},
	})

	kGrove := mustCreateKanji(t, handler, map[string]any{
		"character":       "林",
		"strokeCount":     8,
		"kangxiRadicalId": radTreePub,
		"jlptLevel":       3,
		"joyoGrade":       1,
		"compositionType": "compound_ideograph",
		"readings": []map[string]any{
			{"type": "on", "reading": "リン", "isPrimary": true},
			{"type": "kun", "reading": "はやし", "isPrimary": true},
		},
		"components": []map[string]any{
			{"componentId": kTree.ID, "role": "component", "sortOrder": 0}, // no position
		},
		"translations": map[string]any{
			"en": map[string]any{"meanings": []map[string]any{{"text": "grove", "isPrimary": true}}},
		},
	})

	// 2. Detail check on 水 (locale=de): kangxiRadical + derivedRadicals[] + full translations map.
	waterDeRec := doJSON(t, handler, http.MethodGet, "/api/v1/kanji/"+kWater.ID+"?locale=de", nil)
	if waterDeRec.Code != http.StatusOK {
		t.Fatalf("GET 水?locale=de status = %d; body=%s", waterDeRec.Code, waterDeRec.Body.String())
	}
	var waterDetail kanji.KanjiDetailDTO
	if err := json.Unmarshal(waterDeRec.Body.Bytes(), &waterDetail); err != nil {
		t.Fatalf("unmarshal 水 detail: %v", err)
	}
	if waterDetail.ResolvedLocale != "de" || len(waterDetail.Meanings) != 1 || waterDetail.Meanings[0].Text != "Wasser" {
		t.Fatalf("unexpected 水 de resolved meanings: locale=%q meanings=%+v", waterDetail.ResolvedLocale, waterDetail.Meanings)
	}
	if waterDetail.KangxiRadical == nil || waterDetail.KangxiRadical.ID != radWaterPub || waterDetail.KangxiRadical.Name != "Wasser" {
		t.Fatalf("unexpected 水 kangxiRadical: %+v", waterDetail.KangxiRadical)
	}
	if len(waterDetail.DerivedRadicals) != 2 {
		t.Fatalf("expected 2 derivedRadicals on 水 (水 and 氵), got %+v", waterDetail.DerivedRadicals)
	}
	if _, hasEn := waterDetail.Translations["en"]; !hasEn {
		t.Fatalf("expected en in 水 translations map: %+v", waterDetail.Translations)
	}
	if _, hasDe := waterDetail.Translations["de"]; !hasDe {
		t.Fatalf("expected de in 水 translations map: %+v", waterDetail.Translations)
	}

	// 3. Bilingual de -> en fallback on 響 (detail + list).
	echoDeRec := doJSON(t, handler, http.MethodGet, "/api/v1/kanji/"+kEcho.ID+"?locale=de", nil)
	if echoDeRec.Code != http.StatusOK {
		t.Fatalf("GET 響?locale=de status = %d; body=%s", echoDeRec.Code, echoDeRec.Body.String())
	}
	var echoDetail kanji.KanjiDetailDTO
	if err := json.Unmarshal(echoDeRec.Body.Bytes(), &echoDetail); err != nil {
		t.Fatalf("unmarshal 響 detail: %v", err)
	}
	if echoDetail.ResolvedLocale != "en" || len(echoDetail.Meanings) != 2 || echoDetail.Meanings[0].Text != "echo" {
		t.Fatalf("expected de->en fallback on 響 detail, got locale=%q meanings=%+v", echoDetail.ResolvedLocale, echoDetail.Meanings)
	}
	if richtext.PlainText(echoDetail.MeaningMnemonic.ToDocument()) != "Sound echoing across your hometown." {
		t.Fatalf("expected fallback meaningMnemonic on 響, got %q", richtext.PlainText(echoDetail.MeaningMnemonic.ToDocument()))
	}
	if len(echoDetail.Components) != 2 {
		t.Fatalf("expected 2 components on 響, got %+v", echoDetail.Components)
	}
	if echoDetail.Components[0].ComponentID != kHometown.ID || echoDetail.Components[0].Role != "phonetic" ||
		echoDetail.Components[0].Position == nil || *echoDetail.Components[0].Position != "kanmuri" ||
		echoDetail.Components[0].DisplayName != "hometown" {
		t.Fatalf("unexpected first component on 響: %+v", echoDetail.Components[0])
	}
	if echoDetail.Components[1].ComponentID != kSound.ID || echoDetail.Components[1].Role != "semantic" ||
		echoDetail.Components[1].Position == nil || *echoDetail.Components[1].Position != "ashi" {
		t.Fatalf("unexpected second component on 響: %+v", echoDetail.Components[1])
	}

	// Verify 林 component has nil position.
	groveRec := doJSON(t, handler, http.MethodGet, "/api/v1/kanji/"+kGrove.ID+"?locale=de", nil)
	var groveDetail kanji.KanjiDetailDTO
	_ = json.Unmarshal(groveRec.Body.Bytes(), &groveDetail)
	if len(groveDetail.Components) != 1 || groveDetail.Components[0].Position != nil || groveDetail.Components[0].DisplayName != "Baum" {
		t.Fatalf("unexpected 林 component: %+v", groveDetail.Components)
	}

	// Verify usedInKanjiCount on 郷 == 1.
	hometownRec := doJSON(t, handler, http.MethodGet, "/api/v1/kanji/"+kHometown.ID, nil)
	var hometownDetail kanji.KanjiDetailDTO
	_ = json.Unmarshal(hometownRec.Body.Bytes(), &hometownDetail)
	if hometownDetail.UsedInKanjiCount != 1 {
		t.Fatalf("郷 usedInKanjiCount = %d, want 1", hometownDetail.UsedInKanjiCount)
	}

	// 4. Decomposition & phonetic queries:
	// ?radicalId=<水> must match BOTH 水 (Kangxi) and 海 (via variant 氵 component).
	byRadRec := doJSON(t, handler, http.MethodGet, "/api/v1/kanji?radicalId="+radWaterPub, nil)
	var byRad kanji.KanjiListDTO
	_ = json.Unmarshal(byRadRec.Body.Bytes(), &byRad)
	radChars := extractChars(byRad.Items)
	if !slices.Contains(radChars, "水") || !slices.Contains(radChars, "海") || len(radChars) != 2 {
		t.Fatalf("?radicalId=<水> got %v, want [水, 海]", radChars)
	}

	// ?phoneticId=<郷> must match 響 only.
	byPhonRec := doJSON(t, handler, http.MethodGet, "/api/v1/kanji?phoneticId="+kHometown.ID, nil)
	var byPhon kanji.KanjiListDTO
	_ = json.Unmarshal(byPhonRec.Body.Bytes(), &byPhon)
	if got := extractChars(byPhon.Items); !slices.Equal(got, []string{"響"}) {
		t.Fatalf("?phoneticId=<郷> got %v, want [響]", got)
	}

	// ?componentId=<音> must match 響 only.
	byCompRec := doJSON(t, handler, http.MethodGet, "/api/v1/kanji?componentId="+kSound.ID, nil)
	var byComp kanji.KanjiListDTO
	_ = json.Unmarshal(byCompRec.Body.Bytes(), &byComp)
	if got := extractChars(byComp.Items); !slices.Equal(got, []string{"響"}) {
		t.Fatalf("?componentId=<音> got %v, want [響]", got)
	}

	// 5. q search across character, reading+okurigana, and English/German meanings + list de->en fallback.
	for _, tc := range []struct {
		name     string
		query    string
		wantChar string
	}{
		{"character", "q=" + url.QueryEscape("海"), "海"},
		{"reading with okurigana", "q=" + url.QueryEscape("ひびく"), "響"},
		{"english meaning", "q=resound", "響"},
		{"german meaning", "q=Meer", "海"},
		{"exact character", "character=" + url.QueryEscape("林"), "林"},
		{"compositionType", "compositionType=compound_ideograph", "林"},
		{"strokes range", "minStrokes=15&maxStrokes=25", "響"},
		{"jlpt and grade", "jlpt=4&grade=2", "海"},
	} {
		rec := doJSON(t, handler, http.MethodGet, "/api/v1/kanji?"+tc.query+"&locale=de", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status = %d; body=%s", tc.name, rec.Code, rec.Body.String())
		}
		var list kanji.KanjiListDTO
		_ = json.Unmarshal(rec.Body.Bytes(), &list)
		if !slices.Contains(extractChars(list.Items), tc.wantChar) {
			t.Fatalf("%s: expected %q in %v", tc.name, tc.wantChar, extractChars(list.Items))
		}
		if tc.wantChar == "響" {
			if list.Items[0].ResolvedLocale != "en" {
				t.Fatalf("%s: expected list de->en fallback for 響, got %q", tc.name, list.Items[0].ResolvedLocale)
			}
		}
	}

	// 6. Split key/value tag filtering: ?tagKey=genki&tagValue=ch5 vs ?tagKey=genki.
	tagKVRec := doJSON(t, handler, http.MethodGet, "/api/v1/kanji?tagKey=genki&tagValue=ch5", nil)
	var tagKV kanji.KanjiListDTO
	_ = json.Unmarshal(tagKVRec.Body.Bytes(), &tagKV)
	kvChars := extractChars(tagKV.Items)
	slices.Sort(kvChars)
	if !slices.Equal(kvChars, []string{"水", "海"}) {
		t.Fatalf("?tagKey=genki&tagValue=ch5 got %v, want [水 海]", kvChars)
	}

	tagKeyOnlyRec := doJSON(t, handler, http.MethodGet, "/api/v1/kanji?tagKey=genki", nil)
	var tagKeyOnly kanji.KanjiListDTO
	_ = json.Unmarshal(tagKeyOnlyRec.Body.Bytes(), &tagKeyOnly)
	keyOnlyChars := extractChars(tagKeyOnly.Items)
	slices.Sort(keyOnlyChars)
	if !slices.Equal(keyOnlyChars, []string{"毎", "水", "海"}) {
		t.Fatalf("?tagKey=genki got %v, want [毎 水 海]", keyOnlyChars)
	}

	// 7. 409 kanji.in_use when 郷 is deleted while referenced by 響.
	delInUseRec := doJSON(t, handler, http.MethodDelete, "/api/v1/kanji/"+kHometown.ID, nil)
	if delInUseRec.Code != http.StatusConflict {
		t.Fatalf("DELETE 郷 in-use status = %d, want 409; body=%s", delInUseRec.Code, delInUseRec.Body.String())
	}
	var inUseErr apiErrorResp
	_ = json.Unmarshal(delInUseRec.Body.Bytes(), &inUseErr)
	if inUseErr.Code != "kanji.in_use" || len(inUseErr.RequestID) != 32 {
		t.Fatalf("unexpected 409 in_use error: %+v", inUseErr)
	}

	// Delete 響 (succeeds 204), then delete 郷 (now unreferenced, succeeds 204), then second delete -> 404.
	delEchoRec := doJSON(t, handler, http.MethodDelete, "/api/v1/kanji/"+kEcho.ID, nil)
	if delEchoRec.Code != http.StatusNoContent || delEchoRec.Body.Len() != 0 {
		t.Fatalf("DELETE 響 status=%d body=%q, want 204 empty", delEchoRec.Code, delEchoRec.Body.String())
	}
	delHometownRec := doJSON(t, handler, http.MethodDelete, "/api/v1/kanji/"+kHometown.ID, nil)
	if delHometownRec.Code != http.StatusNoContent {
		t.Fatalf("DELETE 郷 after removing 響 status=%d, want 204; body=%s", delHometownRec.Code, delHometownRec.Body.String())
	}
	delAgainRec := doJSON(t, handler, http.MethodDelete, "/api/v1/kanji/"+kHometown.ID, nil)
	if delAgainRec.Code != http.StatusNotFound {
		t.Fatalf("second DELETE 郷 status=%d, want 404", delAgainRec.Code)
	}
	var notFoundErr apiErrorResp
	_ = json.Unmarshal(delAgainRec.Body.Bytes(), &notFoundErr)
	if notFoundErr.Code != "kanji.not_found" {
		t.Fatalf("expected kanji.not_found, got %+v", notFoundErr)
	}

	// Ensure unused Sea variable is asserted on.
	if kSea.Codepoint != "U+6D77" {
		t.Fatalf("海 codepoint = %q, want U+6D77", kSea.Codepoint)
	}
}

func TestKanjiPatchNullClearNestedReplacementAndCycles(t *testing.T) {
	handler, database := newKanjiTestServer(t)

	_, radWaterPub := seedRadical(t, database, seedRadicalOpts{
		slug:        "water",
		char:        "水",
		kangxiNum:   85,
		strokeCount: 4,
		nameEn:      "Water",
	})

	kSound := mustCreateKanji(t, handler, map[string]any{
		"character":   "音",
		"strokeCount": 9,
		"readings":    []map[string]any{{"type": "on", "reading": "オン", "isPrimary": true}},
		"translations": map[string]any{
			"en": map[string]any{"meanings": []map[string]any{{"text": "sound", "isPrimary": true}}},
		},
	})
	kHometown := mustCreateKanji(t, handler, map[string]any{
		"character":       "郷",
		"strokeCount":     11,
		"kangxiRadicalId": radWaterPub,
		"jlptLevel":       1,
		"joyoGrade":       8,
		"frequencyRank":   1200,
		"compositionType": "ideograph",
		"readings":        []map[string]any{{"type": "on", "reading": "キョウ", "isPrimary": true}},
		"components": []map[string]any{
			{"componentId": kSound.ID, "role": "component", "sortOrder": 0},
		},
		"translations": map[string]any{
			"en": map[string]any{
				"meanings":        []map[string]any{{"text": "hometown", "isPrimary": true}},
				"meaningMnemonic": "Initial mnemonic",
			},
		},
		"tags": []map[string]any{{"key": "level", "value": "advanced"}},
	})
	kEcho := mustCreateKanji(t, handler, map[string]any{
		"character":   "響",
		"strokeCount": 20,
		"readings":    []map[string]any{{"type": "on", "reading": "キョウ", "isPrimary": true}},
		"components": []map[string]any{
			{"componentId": kHometown.ID, "role": "phonetic", "position": "kanmuri", "sortOrder": 0},
		},
		"translations": map[string]any{
			"en": map[string]any{"meanings": []map[string]any{{"text": "echo", "isPrimary": true}}},
		},
	})

	// 1. PATCH scalar update + explicit null clears, leaving omitted nested collections untouched.
	patchRec := doRawJSON(t, handler, http.MethodPatch, "/api/v1/kanji/"+kHometown.ID, `{
		"strokeCount": 12,
		"kangxiRadicalId": null,
		"jlptLevel": null,
		"frequencyRank": null,
		"compositionType": null
	}`)
	if patchRec.Code != http.StatusOK {
		t.Fatalf("PATCH scalar+null status = %d, want 200; body=%s", patchRec.Code, patchRec.Body.String())
	}
	var patched kanji.KanjiDetailDTO
	_ = json.Unmarshal(patchRec.Body.Bytes(), &patched)
	if patched.StrokeCount != 12 {
		t.Fatalf("strokeCount = %d, want 12", patched.StrokeCount)
	}
	if patched.KangxiRadical != nil || patched.JLPTLevel != nil || patched.FrequencyRank != nil || patched.CompositionType != nil {
		t.Fatalf("expected nullable scalars cleared to nil, got %+v", patched)
	}
	if patched.JoyoGrade == nil || *patched.JoyoGrade != 8 {
		t.Fatalf("omitted joyoGrade should remain 8, got %v", patched.JoyoGrade)
	}
	if len(patched.Readings) != 1 || len(patched.Components) != 1 || len(patched.Tags) != 1 || richtext.PlainText(patched.MeaningMnemonic.ToDocument()) != "Initial mnemonic" {
		t.Fatalf("omitted nested collections should remain untouched: %+v", patched)
	}

	// 2. PATCH atomic nested replacement (readings, translations, tags).
	nestRec := doJSON(t, handler, http.MethodPatch, "/api/v1/kanji/"+kHometown.ID, map[string]any{
		"readings": []map[string]any{
			{"type": "on", "reading": "ゴウ", "isPrimary": true},
			{"type": "kun", "reading": "さと", "isPrimary": false},
		},
		"translations": map[string]any{
			"en": map[string]any{
				"meanings":        []map[string]any{{"text": "village", "isPrimary": true}},
				"meaningMnemonic": "Updated mnemonic",
			},
			"de": map[string]any{
				"meanings": []map[string]any{{"text": "Heimat", "isPrimary": true}},
			},
		},
		"tags": []map[string]any{},
	})
	if nestRec.Code != http.StatusOK {
		t.Fatalf("PATCH nested status = %d, want 200; body=%s", nestRec.Code, nestRec.Body.String())
	}
	var nestPatched kanji.KanjiDetailDTO
	_ = json.Unmarshal(nestRec.Body.Bytes(), &nestPatched)
	if len(nestPatched.Readings) != 2 || len(nestPatched.Tags) != 0 || nestPatched.Meanings[0].Text != "village" || richtext.PlainText(nestPatched.MeaningMnemonic.ToDocument()) != "Updated mnemonic" {
		t.Fatalf("unexpected nested replacement result: %+v", nestPatched)
	}
	if _, hasDe := nestPatched.Translations["de"]; !hasDe {
		t.Fatalf("expected de translation after replacement: %+v", nestPatched.Translations)
	}

	// 3. Self-component cycle rejection (郷 -> 郷) -> 409 kanji.component_cycle.
	selfRec := doJSON(t, handler, http.MethodPatch, "/api/v1/kanji/"+kHometown.ID, map[string]any{
		"components": []map[string]any{
			{"componentId": kHometown.ID, "role": "component"},
		},
	})
	if selfRec.Code != http.StatusConflict {
		t.Fatalf("self-component PATCH status = %d, want 409; body=%s", selfRec.Code, selfRec.Body.String())
	}
	var selfErr apiErrorResp
	_ = json.Unmarshal(selfRec.Body.Bytes(), &selfErr)
	if selfErr.Code != "kanji.component_cycle" {
		t.Fatalf("expected kanji.component_cycle for self-component, got %+v", selfErr)
	}

	// 4. Multi-hop component cycle rejection: currently 響 -> 郷 -> 音; patching 音 -> 響 forms 3-hop cycle!
	cycleRec := doJSON(t, handler, http.MethodPatch, "/api/v1/kanji/"+kSound.ID, map[string]any{
		"components": []map[string]any{
			{"componentId": kEcho.ID, "role": "component"},
		},
	})
	if cycleRec.Code != http.StatusConflict {
		t.Fatalf("multi-hop cycle PATCH status = %d, want 409; body=%s", cycleRec.Code, cycleRec.Body.String())
	}
	var cycleErr apiErrorResp
	_ = json.Unmarshal(cycleRec.Body.Bytes(), &cycleErr)
	if cycleErr.Code != "kanji.component_cycle" {
		t.Fatalf("expected kanji.component_cycle for 3-hop cycle, got %+v", cycleErr)
	}

	// 5. Valid diamond DAG (響 -> [郷, 音] where 郷 -> 音) must succeed.
	diamondRec := doJSON(t, handler, http.MethodPatch, "/api/v1/kanji/"+kEcho.ID, map[string]any{
		"components": []map[string]any{
			{"componentId": kHometown.ID, "role": "phonetic", "position": "kanmuri", "sortOrder": 0},
			{"componentId": kSound.ID, "role": "semantic", "position": "ashi", "sortOrder": 1},
		},
	})
	if diamondRec.Code != http.StatusOK {
		t.Fatalf("valid diamond DAG PATCH status = %d, want 200; body=%s", diamondRec.Code, diamondRec.Body.String())
	}
}

func TestKanjiSortingAndCursorPagination(t *testing.T) {
	handler, database := newKanjiTestServer(t)

	fixtures := []map[string]any{
		{
			"character": "木", "strokeCount": 4, "jlptLevel": 5, "frequencyRank": 300,
			"readings":     []map[string]any{{"type": "kun", "reading": "き"}},
			"translations": map[string]any{"en": map[string]any{"meanings": []map[string]any{{"text": "tree"}}}},
		},
		{
			"character": "水", "strokeCount": 4, "jlptLevel": 5, "frequencyRank": 100,
			"readings":     []map[string]any{{"type": "kun", "reading": "みず"}},
			"translations": map[string]any{"en": map[string]any{"meanings": []map[string]any{{"text": "water"}}}},
		},
		{
			"character": "海", "strokeCount": 9, "jlptLevel": 4, "frequencyRank": 200,
			"readings":     []map[string]any{{"type": "kun", "reading": "うみ"}},
			"translations": map[string]any{"en": map[string]any{"meanings": []map[string]any{{"text": "sea"}}}},
		},
		{
			"character": "響", "strokeCount": 20, "jlptLevel": 1,
			"readings":     []map[string]any{{"type": "on", "reading": "キョウ"}},
			"translations": map[string]any{"en": map[string]any{"meanings": []map[string]any{{"text": "echo"}}}},
		},
		{
			"character": "林", "strokeCount": 8,
			"readings":     []map[string]any{{"type": "kun", "reading": "はやし"}},
			"translations": map[string]any{"en": map[string]any{"meanings": []map[string]any{{"text": "grove"}}}},
		},
	}

	internalIDs := make([]int64, 0, len(fixtures))
	for _, f := range fixtures {
		created := mustCreateKanji(t, handler, f)
		row, err := database.ReadQueries().GetKanjiByPublicID(t.Context(), created.ID)
		if err != nil {
			t.Fatalf("GetKanjiByPublicID: %v", err)
		}
		internalIDs = append(internalIDs, row.ID)
	}

	collectAllPages := func(sortBy, order string) ([]kanji.KanjiListItemDTO, []string) {
		var all []kanji.KanjiListItemDTO
		var cursors []string
		cursor := ""
		seenIDs := map[string]bool{}
		wantOrder := order
		if wantOrder == "" {
			wantOrder = string(kanji.SortBy(sortBy).DefaultOrder())
		}
		for page := range 10 {
			u := fmt.Sprintf("/api/v1/kanji?sort=%s&limit=2", sortBy)
			if order != "" {
				u += "&order=" + url.QueryEscape(order)
			}
			if cursor != "" {
				u += "&cursor=" + url.QueryEscape(cursor)
			}
			rec := doJSON(t, handler, http.MethodGet, u, nil)
			if rec.Code != http.StatusOK {
				t.Fatalf("sort=%s order=%s page=%d status=%d body=%s", sortBy, order, page, rec.Code, rec.Body.String())
			}
			var res kanji.KanjiListDTO
			if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
				t.Fatalf("unmarshal list: %v", err)
			}
			if res.Total != len(fixtures) {
				t.Fatalf("sort=%s order=%s total=%d, want %d", sortBy, order, res.Total, len(fixtures))
			}
			for _, item := range res.Items {
				if seenIDs[item.ID] {
					t.Fatalf("sort=%s order=%s duplicate item %q across pages", sortBy, order, item.ID)
				}
				seenIDs[item.ID] = true
				all = append(all, item)
			}
			if res.NextCursor == "" {
				break
			}
			cursors = append(cursors, res.NextCursor)
			// Verify cursor decodes cleanly and uses public_id (never internal integer ID).
			rawCursor, err := base64.RawURLEncoding.Strict().DecodeString(res.NextCursor)
			if err != nil {
				t.Fatalf("cursor not valid raw base64url: %v", err)
			}
			parts := strings.Split(string(rawCursor), "|")
			if len(parts) != 6 || parts[0] != "v3" || parts[1] != sortBy || parts[2] != wantOrder || !publicid.IsValid(parts[5]) {
				t.Fatalf("unexpected decoded cursor structure: %q", string(rawCursor))
			}
			for _, iid := range internalIDs {
				if parts[5] == strconv.FormatInt(iid, 10) {
					t.Fatalf("cursor leaked internal integer ID %d: %q", iid, string(rawCursor))
				}
			}
			cursor = res.NextCursor
		}
		if len(all) != len(fixtures) {
			t.Fatalf("sort=%s order=%s collected %d items, want %d", sortBy, order, len(all), len(fixtures))
		}
		return all, cursors
	}

	// sort=id: default (asc) and explicit order=asc vs order=desc.
	idItems, idCursors := collectAllPages("id", "")
	idAscItems, _ := collectAllPages("id", "asc")
	idDescItems, idDescCursors := collectAllPages("id", "desc")
	if !slices.Equal(extractChars(idItems), extractChars(idAscItems)) {
		t.Fatalf("sort=id default %v != order=asc %v", extractChars(idItems), extractChars(idAscItems))
	}
	for i := 1; i < len(idItems); i++ {
		if idItems[i-1].ID >= idItems[i].ID {
			t.Fatalf("sort=id asc not ascending: %q >= %q", idItems[i-1].ID, idItems[i].ID)
		}
		if idDescItems[i-1].ID <= idDescItems[i].ID {
			t.Fatalf("sort=id desc not descending: %q <= %q", idDescItems[i-1].ID, idDescItems[i].ID)
		}
	}
	wantIDDesc := slices.Clone(extractChars(idItems))
	slices.Reverse(wantIDDesc)
	if !slices.Equal(extractChars(idDescItems), wantIDDesc) {
		t.Fatalf("sort=id desc = %v, want reverse %v", extractChars(idDescItems), wantIDDesc)
	}

	// sort=strokes: default (asc) = [4, 4, 8, 9, 20], desc = [20, 9, 8, 4, 4] (ties broken by public_id ASC).
	strokeItems, strokeCursors := collectAllPages("strokes", "")
	strokeAscItems, strokeAscCursors := collectAllPages("strokes", "asc")
	strokeDescItems, _ := collectAllPages("strokes", "desc")
	if !slices.Equal(extractChars(strokeItems), extractChars(strokeAscItems)) {
		t.Fatalf("sort=strokes default %v != order=asc %v", extractChars(strokeItems), extractChars(strokeAscItems))
	}
	gotStrokes := make([]int, len(strokeItems))
	gotStrokesDesc := make([]int, len(strokeDescItems))
	for i := range strokeItems {
		gotStrokes[i] = strokeItems[i].StrokeCount
		gotStrokesDesc[i] = strokeDescItems[i].StrokeCount
	}
	if !slices.Equal(gotStrokes, []int{4, 4, 8, 9, 20}) {
		t.Fatalf("sort=strokes asc got %v, want [4 4 8 9 20]", gotStrokes)
	}
	if strokeItems[0].ID >= strokeItems[1].ID {
		t.Fatalf("sort=strokes asc tie-break expected public_id ASC: %q >= %q", strokeItems[0].ID, strokeItems[1].ID)
	}
	if !slices.Equal(gotStrokesDesc, []int{20, 9, 8, 4, 4}) {
		t.Fatalf("sort=strokes desc got %v, want [20 9 8 4 4]", gotStrokesDesc)
	}
	if strokeDescItems[3].ID >= strokeDescItems[4].ID {
		t.Fatalf("sort=strokes desc tie-break expected public_id ASC: %q >= %q", strokeDescItems[3].ID, strokeDescItems[4].ID)
	}

	// sort=jlpt: default (desc) = N5(5), N5(5), N4(4), N1(1), NULL(林);
	// order=asc = N1(1), N4(4), N5(5), N5(5), NULL(林) (NULL still LAST!).
	jlptItems, jlptDefaultCursors := collectAllPages("jlpt", "")
	jlptDescItems, _ := collectAllPages("jlpt", "desc")
	jlptAscItems, _ := collectAllPages("jlpt", "asc")
	if !slices.Equal(extractChars(jlptItems), extractChars(jlptDescItems)) {
		t.Fatalf("sort=jlpt default %v != order=desc %v", extractChars(jlptItems), extractChars(jlptDescItems))
	}
	if jlptItems[0].JLPTLevel == nil || *jlptItems[0].JLPTLevel != 5 ||
		jlptItems[1].JLPTLevel == nil || *jlptItems[1].JLPTLevel != 5 ||
		jlptItems[2].JLPTLevel == nil || *jlptItems[2].JLPTLevel != 4 ||
		jlptItems[3].JLPTLevel == nil || *jlptItems[3].JLPTLevel != 1 ||
		jlptItems[4].JLPTLevel != nil || jlptItems[4].Character != "林" {
		t.Fatalf("sort=jlpt default(desc) unexpected order: %+v", extractChars(jlptItems))
	}
	if jlptItems[0].ID >= jlptItems[1].ID {
		t.Fatalf("sort=jlpt desc tie-break expected public_id ASC: %q >= %q", jlptItems[0].ID, jlptItems[1].ID)
	}
	if jlptAscItems[0].JLPTLevel == nil || *jlptAscItems[0].JLPTLevel != 1 ||
		jlptAscItems[1].JLPTLevel == nil || *jlptAscItems[1].JLPTLevel != 4 ||
		jlptAscItems[2].JLPTLevel == nil || *jlptAscItems[2].JLPTLevel != 5 ||
		jlptAscItems[3].JLPTLevel == nil || *jlptAscItems[3].JLPTLevel != 5 ||
		jlptAscItems[4].JLPTLevel != nil || jlptAscItems[4].Character != "林" {
		t.Fatalf("sort=jlpt asc unexpected order (NULL must stay last): %+v", extractChars(jlptAscItems))
	}
	if jlptAscItems[2].ID >= jlptAscItems[3].ID {
		t.Fatalf("sort=jlpt asc tie-break expected public_id ASC: %q >= %q", jlptAscItems[2].ID, jlptAscItems[3].ID)
	}

	// sort=frequency: default (asc) = 100(水), 200(海), 300(木), NULLs last;
	// order=desc = 300(木), 200(海), 100(水), NULLs STILL last!
	freqItems, freqAscCursors := collectAllPages("frequency", "")
	freqAscItems, _ := collectAllPages("frequency", "asc")
	freqDescItems, _ := collectAllPages("frequency", "desc")
	if !slices.Equal(extractChars(freqItems), extractChars(freqAscItems)) {
		t.Fatalf("sort=frequency default %v != order=asc %v", extractChars(freqItems), extractChars(freqAscItems))
	}
	if freqItems[0].Character != "水" || freqItems[1].Character != "海" || freqItems[2].Character != "木" ||
		freqItems[3].FrequencyRank != nil || freqItems[4].FrequencyRank != nil {
		t.Fatalf("sort=frequency default(asc) unexpected order: %+v", extractChars(freqItems))
	}
	if freqItems[3].ID >= freqItems[4].ID {
		t.Fatalf("sort=frequency asc NULL tie-break expected public_id ASC: %q >= %q", freqItems[3].ID, freqItems[4].ID)
	}
	if freqDescItems[0].Character != "木" || freqDescItems[1].Character != "海" || freqDescItems[2].Character != "水" ||
		freqDescItems[3].FrequencyRank != nil || freqDescItems[4].FrequencyRank != nil {
		t.Fatalf("sort=frequency desc unexpected order (NULLs must stay last): %+v", extractChars(freqDescItems))
	}
	if freqDescItems[3].ID >= freqDescItems[4].ID {
		t.Fatalf("sort=frequency desc NULL tie-break expected public_id ASC: %q >= %q", freqDescItems[3].ID, freqDescItems[4].ID)
	}

	// Omitting both sort and order defaults to frequency asc.
	defaultRec := doJSON(t, handler, http.MethodGet, "/api/v1/kanji", nil)
	if defaultRec.Code != http.StatusOK {
		t.Fatalf("default GET status = %d; body=%s", defaultRec.Code, defaultRec.Body.String())
	}
	var defaultRes kanji.KanjiListDTO
	_ = json.Unmarshal(defaultRec.Body.Bytes(), &defaultRes)
	if !slices.Equal(extractChars(defaultRes.Items), extractChars(freqItems)) {
		t.Fatalf("default browse %v != frequency asc %v", extractChars(defaultRes.Items), extractChars(freqItems))
	}

	// Cursor mismatches (sort mismatch and order mismatch) must return 400 pagination.invalid_cursor.
	if len(strokeCursors) == 0 || len(idCursors) == 0 || len(idDescCursors) == 0 ||
		len(strokeAscCursors) == 0 || len(jlptDefaultCursors) == 0 || len(freqAscCursors) == 0 {
		t.Fatalf("expected non-empty cursors")
	}
	mismatchTargets := []string{
		"/api/v1/kanji?sort=jlpt&cursor=" + url.QueryEscape(strokeCursors[0]),
		"/api/v1/kanji?sort=strokes&order=desc&cursor=" + url.QueryEscape(strokeAscCursors[0]),
		"/api/v1/kanji?sort=frequency&order=desc&cursor=" + url.QueryEscape(freqAscCursors[0]),
		"/api/v1/kanji?sort=jlpt&order=asc&cursor=" + url.QueryEscape(jlptDefaultCursors[0]),
		"/api/v1/kanji?sort=id&order=asc&cursor=" + url.QueryEscape(idDescCursors[0]),
	}
	for _, target := range mismatchTargets {
		mismatchRec := doJSON(t, handler, http.MethodGet, target, nil)
		if mismatchRec.Code != http.StatusBadRequest {
			t.Fatalf("mismatched cursor %s status = %d, want 400; body=%s", target, mismatchRec.Code, mismatchRec.Body.String())
		}
		var curErr apiErrorResp
		_ = json.Unmarshal(mismatchRec.Body.Bytes(), &curErr)
		if curErr.Code != "pagination.invalid_cursor" {
			t.Fatalf("mismatched cursor %s expected pagination.invalid_cursor, got %+v", target, curErr)
		}
	}

	// Invalid order query parameter is rejected with 422.
	badOrderRec := doJSON(t, handler, http.MethodGet, "/api/v1/kanji?sort=frequency&order=sideways", nil)
	if badOrderRec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid order status = %d, want 422; body=%s", badOrderRec.Code, badOrderRec.Body.String())
	}
}

func TestKanjiErrorsValidationAndOpenAPIContract(t *testing.T) {
	handler, database := newKanjiTestServer(t)

	_, radPub := seedRadical(t, database, seedRadicalOpts{
		slug:        "water",
		char:        "水",
		kangxiNum:   85,
		strokeCount: 4,
		nameEn:      "Water",
	})

	kWater := mustCreateKanji(t, handler, map[string]any{
		"character":   "水",
		"strokeCount": 4,
		"readings":    []map[string]any{{"type": "kun", "reading": "みず"}},
		"translations": map[string]any{
			"en": map[string]any{"meanings": []map[string]any{{"text": "water"}}},
		},
	})

	// 1. 409 kanji.character_conflict on duplicate character create.
	dupRec := doJSON(t, handler, http.MethodPost, "/api/v1/kanji", map[string]any{
		"character":   "水",
		"strokeCount": 4,
		"readings":    []map[string]any{{"type": "on", "reading": "スイ"}},
		"translations": map[string]any{
			"en": map[string]any{"meanings": []map[string]any{{"text": "water"}}},
		},
	})
	if dupRec.Code != http.StatusConflict {
		t.Fatalf("duplicate character status = %d, want 409; body=%s", dupRec.Code, dupRec.Body.String())
	}
	var dupErr apiErrorResp
	_ = json.Unmarshal(dupRec.Body.Bytes(), &dupErr)
	if dupErr.Code != "kanji.character_conflict" {
		t.Fatalf("expected kanji.character_conflict, got %+v", dupErr)
	}

	// 2. 422 validation.failed with issues[] for multi-rune character, empty readings, duplicate componentId, invalid locale.
	badValRec := doJSON(t, handler, http.MethodPost, "/api/v1/kanji", map[string]any{
		"character":   "海水",
		"strokeCount": 9,
		"readings":    []map[string]any{},
		"components": []map[string]any{
			{"componentId": radPub, "role": "semantic"},
			{"componentId": radPub, "role": "phonetic"},
		},
		"translations": map[string]any{
			"fr": map[string]any{"meanings": []map[string]any{{"text": "mer"}}},
		},
		"tags": []map[string]any{
			{"key": "   ", "value": "x"},
		},
	})
	if badValRec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("validation failure status = %d, want 422; body=%s", badValRec.Code, badValRec.Body.String())
	}
	var valErr apiErrorResp
	_ = json.Unmarshal(badValRec.Body.Bytes(), &valErr)
	if valErr.Code != "validation.failed" || len(valErr.Issues) < 4 {
		t.Fatalf("expected >=4 validation issues, got %+v", valErr)
	}

	// 422 on nonexistent kangxiRadicalId & nonexistent componentId.
	nonexistentPub := "ZZZZZZZZZZZZZZZZ"
	missingRadRec := doJSON(t, handler, http.MethodPost, "/api/v1/kanji", map[string]any{
		"character":       "海",
		"strokeCount":     9,
		"kangxiRadicalId": nonexistentPub,
		"readings":        []map[string]any{{"type": "on", "reading": "カイ"}},
		"translations": map[string]any{
			"en": map[string]any{"meanings": []map[string]any{{"text": "sea"}}},
		},
	})
	if missingRadRec.Code != http.StatusUnprocessableEntity || !strings.Contains(missingRadRec.Body.String(), `"kanji.kangxi_radical_not_found"`) {
		t.Fatalf("missing kangxiRadicalId = (%d, %s), want 422 kanji.kangxi_radical_not_found", missingRadRec.Code, missingRadRec.Body.String())
	}

	missingCompRec := doJSON(t, handler, http.MethodPost, "/api/v1/kanji", map[string]any{
		"character":   "海",
		"strokeCount": 9,
		"readings":    []map[string]any{{"type": "on", "reading": "カイ"}},
		"components":  []map[string]any{{"componentId": nonexistentPub, "role": "component"}},
		"translations": map[string]any{
			"en": map[string]any{"meanings": []map[string]any{{"text": "sea"}}},
		},
	})
	if missingCompRec.Code != http.StatusUnprocessableEntity || !strings.Contains(missingCompRec.Body.String(), `"kanji.component_not_found"`) {
		t.Fatalf("missing componentId = (%d, %s), want 422 kanji.component_not_found", missingCompRec.Code, missingCompRec.Body.String())
	}

	// 422 on minStrokes > maxStrokes.
	badRangeRec := doJSON(t, handler, http.MethodGet, "/api/v1/kanji?minStrokes=10&maxStrokes=5", nil)
	if badRangeRec.Code != http.StatusUnprocessableEntity || !strings.Contains(badRangeRec.Body.String(), `"kanji.stroke_range.invalid"`) {
		t.Fatalf("minStrokes>maxStrokes = (%d, %s), want 422", badRangeRec.Code, badRangeRec.Body.String())
	}

	// 3. 400 bad cursor & 400 invalid ID across GET / PATCH / DELETE.
	badCurRec := doJSON(t, handler, http.MethodGet, "/api/v1/kanji?cursor=!!!not-base64!!!", nil)
	if badCurRec.Code != http.StatusBadRequest || !strings.Contains(badCurRec.Body.String(), `"pagination.invalid_cursor"`) {
		t.Fatalf("bad cursor = (%d, %s), want 400 pagination.invalid_cursor", badCurRec.Code, badCurRec.Body.String())
	}

	for _, method := range []string{http.MethodGet, http.MethodPatch, http.MethodDelete} {
		var payload any
		if method == http.MethodPatch {
			payload = map[string]any{"strokeCount": 5}
		}
		badIDRec := doJSON(t, handler, method, "/api/v1/kanji/bad", payload)
		if badIDRec.Code != http.StatusBadRequest || !strings.Contains(badIDRec.Body.String(), `"kanji.invalid_id"`) {
			t.Fatalf("%s /api/v1/kanji/bad = (%d, %s), want 400 kanji.invalid_id", method, badIDRec.Code, badIDRec.Body.String())
		}
	}

	// 4. 404 kanji.not_found on valid-format missing ID and on radical public ID.
	for _, targetID := range []string{nonexistentPub, radPub} {
		getRec := doJSON(t, handler, http.MethodGet, "/api/v1/kanji/"+targetID, nil)
		if getRec.Code != http.StatusNotFound || !strings.Contains(getRec.Body.String(), `"kanji.not_found"`) {
			t.Fatalf("GET %s = (%d, %s), want 404 kanji.not_found", targetID, getRec.Code, getRec.Body.String())
		}
		delRec := doJSON(t, handler, http.MethodDelete, "/api/v1/kanji/"+targetID, nil)
		if delRec.Code != http.StatusNotFound || !strings.Contains(delRec.Body.String(), `"kanji.not_found"`) {
			t.Fatalf("DELETE %s = (%d, %s), want 404 kanji.not_found", targetID, delRec.Code, delRec.Body.String())
		}
	}

	// 5. OpenAPI 3.1 schema check: PatchKanjiBody nullable optionalField[T] emits [type, "null"] and has no required fields.
	mux := http.NewServeMux()
	api := server.NewAPI(mux, server.APIOptions{})
	kanji.NewHandler(nil, nil).Register(api)
	patchSchema := api.OpenAPI().Components.Schemas.Map()["PatchKanjiBody"]
	if patchSchema == nil {
		t.Fatalf("expected PatchKanjiBody schema in OpenAPI components")
	}
	if len(patchSchema.Required) != 0 {
		t.Fatalf("PatchKanjiBody.Required = %v, want empty", patchSchema.Required)
	}
	for _, field := range []string{"kangxiRadicalId", "jlptLevel", "joyoGrade", "frequencyRank", "compositionType"} {
		prop := patchSchema.Properties[field]
		if prop == nil || !prop.Nullable {
			t.Fatalf("PatchKanjiBody.%s expected nullable OpenAPI 3.1 schema, got %+v", field, prop)
		}
	}
	rawYAML, err := api.OpenAPI().YAML()
	if err != nil {
		t.Fatalf("OpenAPI YAML export: %v", err)
	}
	spec := string(rawYAML)
	if !strings.Contains(spec, "operationId: listKanji") ||
		!strings.Contains(spec, "operationId: createKanji") ||
		!strings.Contains(spec, "operationId: getKanji") ||
		!strings.Contains(spec, "operationId: patchKanji") ||
		!strings.Contains(spec, "operationId: deleteKanji") {
		t.Fatalf("OpenAPI spec missing expected kanji operationIds")
	}
	if !strings.Contains(spec, "- \"null\"") && !strings.Contains(spec, "- 'null'") && !strings.Contains(spec, "- null") {
		t.Fatalf("expected OpenAPI 3.1 nullable type array in spec")
	}

	// Verify GET /api/v1/kanji jlpt query parameter emits exploded integer array with 1..5 item bounds.
	listOp := api.OpenAPI().Paths["/api/v1/kanji"].Get
	var jlptParamFound bool
	for _, p := range listOp.Parameters {
		if p.Name == "jlpt" && p.In == "query" {
			jlptParamFound = true
			if p.Explode == nil || !*p.Explode {
				t.Fatalf("jlpt param Explode = %v, want true", p.Explode)
			}
			if p.Schema == nil || p.Schema.Type != "array" || p.Schema.Nullable || p.Schema.Items == nil {
				t.Fatalf("jlpt param schema unexpected: %+v", p.Schema)
			}
			if p.Schema.Items.Type != "integer" ||
				p.Schema.Items.Minimum == nil || *p.Schema.Items.Minimum != 1 ||
				p.Schema.Items.Maximum == nil || *p.Schema.Items.Maximum != 5 {
				t.Fatalf("jlpt param items schema unexpected: %+v", p.Schema.Items)
			}
		}
	}
	if !jlptParamFound {
		t.Fatalf("expected jlpt query param on GET /api/v1/kanji")
	}

	// Ensure kWater is still reachable.
	okRec := doJSON(t, handler, http.MethodGet, "/api/v1/kanji/"+kWater.ID, nil)
	if okRec.Code != http.StatusOK {
		t.Fatalf("GET 水 = %d, want 200", okRec.Code)
	}
}

func TestKanjiHandlerStructuredLogging(t *testing.T) {
	ctx := t.Context()
	dbPath := filepath.Join(t.TempDir(), "kanji_log_test.db")
	database, err := db.Open(ctx, dbPath)
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() {
		_ = database.Close()
	})
	if err := database.Migrate(ctx); err != nil {
		t.Fatalf("db.Migrate: %v", err)
	}

	var logBuf bytes.Buffer
	handlerLogger := slog.New(slog.NewJSONHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	h := kanji.NewHandler(kanji.NewService(database, false), handlerLogger)
	srv, err := server.NewServer(server.Options{
		Health:        database,
		Logger:        slog.New(slog.DiscardHandler),
		Authenticator: kanjiTestAuthenticator{},
		RegisterAPI:   h.Register,
	})
	if err != nil {
		t.Fatalf("server.NewServer: %v", err)
	}

	created := mustCreateKanji(t, srv, map[string]any{
		"character":   "山",
		"strokeCount": 3,
		"readings":    []map[string]any{{"type": "kun", "reading": "やま", "isPrimary": true}},
		"translations": map[string]any{
			"en": map[string]any{"meanings": []map[string]any{{"text": "mountain", "isPrimary": true}}},
		},
	})

	// GET success should emit zero handler logs.
	if rec := doJSON(t, srv, http.MethodGet, "/api/v1/kanji/"+created.ID, nil); rec.Code != http.StatusOK {
		t.Fatalf("GET status = %d", rec.Code)
	}
	if rec := doJSON(t, srv, http.MethodGet, "/api/v1/kanji", nil); rec.Code != http.StatusOK {
		t.Fatalf("LIST status = %d", rec.Code)
	}

	// PATCH and DELETE mutations emit INFO logs.
	if rec := doJSON(t, srv, http.MethodPatch, "/api/v1/kanji/"+created.ID, map[string]any{"strokeCount": 4}); rec.Code != http.StatusOK {
		t.Fatalf("PATCH status = %d; body=%s", rec.Code, rec.Body.String())
	}
	if rec := doJSON(t, srv, http.MethodDelete, "/api/v1/kanji/"+created.ID, nil); rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE status = %d", rec.Code)
	}

	// 404 and 422 domain rejections emit DEBUG logs.
	if rec := doJSON(t, srv, http.MethodGet, "/api/v1/kanji/ZZZZZZZZZZZZZZZZ", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("missing GET status = %d", rec.Code)
	}
	if rec := doJSON(t, srv, http.MethodPost, "/api/v1/kanji", map[string]any{
		"character":    "山川",
		"strokeCount":  3,
		"readings":     []map[string]any{},
		"translations": map[string]any{"en": map[string]any{"meanings": []map[string]any{{"text": "mountain"}}}},
	}); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid POST status = %d", rec.Code)
	}

	type logEntry struct {
		Level      string `json:"level"`
		Msg        string `json:"msg"`
		KanjiID    string `json:"kanji_id"`
		Operation  string `json:"operation"`
		Code       string `json:"code"`
		Status     int    `json:"status"`
		IssueCount int    `json:"issue_count"`
		RequestID  string `json:"request_id"`
	}

	var entries []logEntry
	for line := range strings.SplitSeq(strings.TrimSpace(logBuf.String()), "\n") {
		if line == "" {
			continue
		}
		var e logEntry
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			t.Fatalf("unmarshal log line %q: %v", line, err)
		}
		entries = append(entries, e)
	}

	if len(entries) != 5 {
		t.Fatalf("expected exactly 5 handler log records (3 mutations + 2 rejections, 0 for GETs), got %d: %+v", len(entries), entries)
	}

	if entries[0].Level != "INFO" || entries[0].Msg != "kanji created" || entries[0].KanjiID != created.ID || len(entries[0].RequestID) != 32 {
		t.Fatalf("unexpected create log: %+v", entries[0])
	}
	if entries[1].Level != "INFO" || entries[1].Msg != "kanji updated" || entries[1].KanjiID != created.ID || len(entries[1].RequestID) != 32 {
		t.Fatalf("unexpected update log: %+v", entries[1])
	}
	if entries[2].Level != "INFO" || entries[2].Msg != "kanji deleted" || entries[2].KanjiID != created.ID || len(entries[2].RequestID) != 32 {
		t.Fatalf("unexpected delete log: %+v", entries[2])
	}
	if entries[3].Level != "DEBUG" || entries[3].Msg != "kanji request rejected" || entries[3].Operation != "getKanji" || entries[3].Code != "kanji.not_found" || entries[3].Status != http.StatusNotFound || len(entries[3].RequestID) != 32 {
		t.Fatalf("unexpected 404 debug log: %+v", entries[3])
	}
	if entries[4].Level != "DEBUG" || entries[4].Msg != "kanji request rejected" || entries[4].Operation != "createKanji" || entries[4].Code != "validation.failed" || entries[4].Status != http.StatusUnprocessableEntity || entries[4].IssueCount != 2 || len(entries[4].RequestID) != 32 {
		t.Fatalf("unexpected 422 debug log: %+v", entries[4])
	}
}

func extractChars(items []kanji.KanjiListItemDTO) []string {
	out := make([]string, 0, len(items))
	for _, it := range items {
		out = append(out, it.Character)
	}
	return out
}

func TestKanjiUnicodeNFCNormalization(t *testing.T) {
	srv, _ := newKanjiTestServer(t)

	// Create kanji using CJK Compatibility Ideograph U+FA45 (海 -> NFC U+6D77 海)
	// and NFD reading ("か\u3099く" -> NFC "がく").
	body := `{
		"character": "\uFA45",
		"strokeCount": 9,
		"readings": [
			{"type": "kun", "reading": "か\u3099く", "okurigana": "す\u3099", "isPrimary": true}
		],
		"translations": {
			"en": {"meanings": [{"text": "sea", "isPrimary": true}]}
		}
	}`
	rec := doRawJSON(t, srv, http.MethodPost, "/api/v1/kanji", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST status = %d, want 201: %s", rec.Code, rec.Body.String())
	}

	var created kanji.KanjiDetailDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if created.Character != "海" || created.Codepoint != "U+6D77" {
		t.Fatalf("Character/Codepoint = (%q, %q), want (海, U+6D77)", created.Character, created.Codepoint)
	}
	if len(created.Readings) != 1 || created.Readings[0].Reading != "がく" || created.Readings[0].Okurigana != "ず" {
		t.Fatalf("Readings = %+v, want NFC がく + ず", created.Readings)
	}

	// Duplicate creation using canonical "海" must return 409 kanji.character_conflict.
	dupBody := `{
		"character": "海",
		"strokeCount": 9,
		"readings": [{"type": "on", "reading": "カイ", "isPrimary": true}],
		"translations": {"en": {"meanings": [{"text": "ocean", "isPrimary": true}]}}
	}`
	dupRec := doRawJSON(t, srv, http.MethodPost, "/api/v1/kanji", dupBody)
	if dupRec.Code != http.StatusConflict {
		t.Fatalf("duplicate POST status = %d, want 409: %s", dupRec.Code, dupRec.Body.String())
	}

	// ?character= using U+FA45 and ?q= using NFD "か\u3099く" both find the NFC-stored entry.
	for _, target := range []string{
		"/api/v1/kanji?character=" + url.QueryEscape("\uFA45"),
		"/api/v1/kanji?q=" + url.QueryEscape("か\u3099く"),
	} {
		getRec := doJSON(t, srv, http.MethodGet, target, nil)
		if getRec.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d, want 200: %s", target, getRec.Code, getRec.Body.String())
		}
		var list kanji.KanjiListDTO
		if err := json.Unmarshal(getRec.Body.Bytes(), &list); err != nil {
			t.Fatalf("unmarshal list: %v", err)
		}
		if list.Total != 1 || len(list.Items) != 1 || list.Items[0].ID != created.ID {
			t.Fatalf("GET %s unexpected result: %+v", target, list)
		}
	}
}

func TestKanjiAuthzMatrix(t *testing.T) {
	srvPrivate, _ := newKanjiTestServerWithPublicRead(t, false)
	if rec := doJSONWithToken(t, srvPrivate, http.MethodGet, "/api/v1/kanji", nil, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("anon GET /kanji (public=false) = %d, want 401", rec.Code)
	}
	if rec := doJSONWithToken(t, srvPrivate, http.MethodGet, "/api/v1/kanji", nil, "user-token"); rec.Code != http.StatusOK {
		t.Fatalf("user GET /kanji = %d, want 200", rec.Code)
	}

	payload := map[string]any{
		"character":   "山",
		"strokeCount": 3,
		"readings":    []map[string]any{{"type": "kun", "reading": "やま", "isPrimary": true}},
		"translations": map[string]any{
			"en": map[string]any{"meanings": []map[string]any{{"text": "mountain", "isPrimary": true}}},
		},
	}
	if rec := doJSONWithToken(t, srvPrivate, http.MethodPost, "/api/v1/kanji", payload, "user-token"); rec.Code != http.StatusForbidden {
		t.Fatalf("user POST /kanji = %d, want 403", rec.Code)
	}
	if rec := doJSONWithToken(t, srvPrivate, http.MethodPost, "/api/v1/kanji", payload, "curator-token"); rec.Code != http.StatusCreated {
		t.Fatalf("curator POST /kanji = %d, want 201: %s", rec.Code, rec.Body.String())
	}

	srvPublic, _ := newKanjiTestServerWithPublicRead(t, true)
	if rec := doJSONWithToken(t, srvPublic, http.MethodGet, "/api/v1/kanji", nil, ""); rec.Code != http.StatusOK {
		t.Fatalf("anon GET /kanji (public=true) = %d, want 200", rec.Code)
	}
	if rec := doJSONWithToken(t, srvPublic, http.MethodPost, "/api/v1/kanji", payload, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("anon POST /kanji (public=true) = %d, want 401", rec.Code)
	}
}

func TestKanjiFTSSearchStructuredQueriesAndRelevancePagination(t *testing.T) {
	handler, _ := newKanjiTestServer(t)

	// Seed rich kanji fixtures for romaji, kana scope, structured fields, and relevance tiers.
	kOne := mustCreateKanji(t, handler, map[string]any{
		"character":       "一",
		"strokeCount":     1,
		"jlptLevel":       5,
		"joyoGrade":       1,
		"frequencyRank":   2,
		"compositionType": "ideograph",
		"readings": []map[string]any{
			{"type": "on", "reading": "イチ", "isPrimary": true},
			{"type": "kun", "reading": "ひと", "okurigana": "つ", "isPrimary": true},
		},
		"translations": map[string]any{
			"en": map[string]any{
				"meanings":        []map[string]any{{"text": "one", "isPrimary": true}},
				"meaningMnemonic": "A single horizontal stroke.",
			},
		},
		"tags": []map[string]any{{"key": "jlpt", "value": "core5"}},
	})
	kWater := mustCreateKanji(t, handler, map[string]any{
		"character":       "水",
		"strokeCount":     4,
		"jlptLevel":       5,
		"joyoGrade":       1,
		"frequencyRank":   223,
		"compositionType": "pictograph",
		"readings": []map[string]any{
			{"type": "on", "reading": "スイ", "isPrimary": true},
			{"type": "kun", "reading": "みず", "isPrimary": true},
		},
		"translations": map[string]any{
			"en": map[string]any{
				"meanings":        []map[string]any{{"text": "water", "isPrimary": true}},
				"meaningMnemonic": "A flowing stream of water.",
			},
		},
		"tags": []map[string]any{{"key": "element", "value": "nature"}},
	})
	kEat := mustCreateKanji(t, handler, map[string]any{
		"character":       "食",
		"strokeCount":     9,
		"jlptLevel":       5,
		"joyoGrade":       2,
		"frequencyRank":   328,
		"compositionType": "compound_ideograph",
		"readings": []map[string]any{
			{"type": "on", "reading": "ショク", "isPrimary": true},
			{"type": "kun", "reading": "た", "okurigana": "べる", "isPrimary": true},
		},
		"translations": map[string]any{
			"en": map[string]any{
				"meanings": []map[string]any{{"text": "eat", "isPrimary": true}},
			},
		},
	})
	kMoon := mustCreateKanji(t, handler, map[string]any{
		"character":       "月",
		"strokeCount":     4,
		"jlptLevel":       5,
		"joyoGrade":       1,
		"frequencyRank":   23,
		"compositionType": "pictograph",
		"readings": []map[string]any{
			{"type": "on", "reading": "ゲツ", "isPrimary": true},
			{"type": "kun", "reading": "つき", "isPrimary": true},
		},
		"translations": map[string]any{
			"en": map[string]any{
				"meanings": []map[string]any{{"text": "moon", "isPrimary": true}},
			},
		},
	})
	kSun := mustCreateKanji(t, handler, map[string]any{
		"character":       "日",
		"strokeCount":     4,
		"jlptLevel":       5,
		"joyoGrade":       1,
		"frequencyRank":   1,
		"compositionType": "pictograph",
		"readings": []map[string]any{
			{"type": "on", "reading": "ニチ", "isPrimary": true},
			{"type": "kun", "reading": "ひ", "isPrimary": true},
		},
		"translations": map[string]any{
			"en": map[string]any{
				"meanings":        []map[string]any{{"text": "sun", "isPrimary": true}, {"text": "day", "sortOrder": 1}},
				"meaningMnemonic": "Picture of the rising sun.",
			},
		},
	})

	// 1. Default browse sort (no q, no sort) -> frequency ascending (日=1, 一=2, 月=23, 水=223, 食=328).
	browseRec := doJSON(t, handler, http.MethodGet, "/api/v1/kanji", nil)
	if browseRec.Code != http.StatusOK {
		t.Fatalf("browse GET status = %d; body=%s", browseRec.Code, browseRec.Body.String())
	}
	var browseList kanji.KanjiListDTO
	_ = json.Unmarshal(browseRec.Body.Bytes(), &browseList)
	if got := extractChars(browseList.Items); !slices.Equal(got, []string{"日", "一", "月", "水", "食"}) {
		t.Fatalf("default browse order = %v, want [日 一 月 水 食]", got)
	}

	// Explicit ?sort=relevance without FTS falls back cleanly to frequency.
	relBrowseRec := doJSON(t, handler, http.MethodGet, "/api/v1/kanji?sort=relevance", nil)
	if relBrowseRec.Code != http.StatusOK {
		t.Fatalf("sort=relevance browse GET status = %d; body=%s", relBrowseRec.Code, relBrowseRec.Body.String())
	}
	var relBrowseList kanji.KanjiListDTO
	_ = json.Unmarshal(relBrowseRec.Body.Bytes(), &relBrowseList)
	if got := extractChars(relBrowseList.Items); !slices.Equal(got, []string{"日", "一", "月", "水", "食"}) {
		t.Fatalf("sort=relevance without q order = %v, want [日 一 月 水 食]", got)
	}

	// 2. Romaji queries: ichi, mizu, miz (prefix), taberu (kun+okurigana), tu (kunrei -> つ).
	for _, tc := range []struct {
		query string
		want  []string
	}{
		{"ichi", []string{"一"}},
		{"mizu", []string{"水"}},
		{"miz", []string{"水"}},
		{"taberu", []string{"食"}},
		{"tu", []string{"月"}},
	} {
		rec := doJSON(t, handler, http.MethodGet, "/api/v1/kanji?q="+url.QueryEscape(tc.query), nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("q=%q status = %d; body=%s", tc.query, rec.Code, rec.Body.String())
		}
		var list kanji.KanjiListDTO
		_ = json.Unmarshal(rec.Body.Bytes(), &list)
		if got := extractChars(list.Items); !slices.Equal(got, tc.want) {
			t.Fatalf("q=%q got %v, want %v", tc.query, got, tc.want)
		}
	}

	// 3. Katakana->on vs hiragana->kun separation.
	for _, tc := range []struct {
		query string
		want  []string
	}{
		{"on:スイ", []string{"水"}},
		{"kun:スイ", []string{}},
		{"kun:みず", []string{"水"}},
		{"on:みず", []string{}},
		{"on:ichi", []string{"一"}},
		{"kun:hito", []string{"一"}},
		{`mnemonic:"rising sun"`, []string{"日"}},
		{"jlpt:n5 strokes:4..8", []string{"日", "月", "水"}},
		{"tag:nature", []string{"水"}},
	} {
		rec := doJSON(t, handler, http.MethodGet, "/api/v1/kanji?q="+url.QueryEscape(tc.query), nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("q=%q status = %d; body=%s", tc.query, rec.Code, rec.Body.String())
		}
		var list kanji.KanjiListDTO
		_ = json.Unmarshal(rec.Body.Bytes(), &list)
		if got := extractChars(list.Items); !slices.Equal(got, tc.want) {
			t.Fatalf("q=%q got %v, want %v", tc.query, got, tc.want)
		}
	}

	// 4. Foreign prefix suppression and filter intersection conflicts return 200 empty.
	for _, target := range []string{
		"/api/v1/kanji?q=" + url.QueryEscape("kangxi:85"),
		"/api/v1/kanji?jlpt=4&q=" + url.QueryEscape("jlpt:n5"),
		"/api/v1/kanji?minStrokes=10&q=" + url.QueryEscape("strokes:4..8"),
		"/api/v1/kanji?compositionType=ideograph&q=" + url.QueryEscape("type:pictograph"),
	} {
		rec := doJSON(t, handler, http.MethodGet, target, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d, want 200; body=%s", target, rec.Code, rec.Body.String())
		}
		var list kanji.KanjiListDTO
		_ = json.Unmarshal(rec.Body.Bytes(), &list)
		if list.Total != 0 || len(list.Items) != 0 {
			t.Fatalf("%s expected empty result, got %+v", target, list)
		}
	}

	// 5. Relevance ranking across tiers + frequency tie-breaking + multi-page relevance cursor pagination.
	// Seed kanji that all match "river" across distinct tiers:
	// - "川": exact primary meaning "river" (tier 1, freq 181)
	// - "河": exact primary meaning "river" (tier 1, freq 1050) -> after 川 by frequency
	// - "江": secondary meaning "river" (tier 2, freq 900)
	// - "流": prefix meaning "riverbed" (tier 3, freq 250)
	// - "泊": mnemonic-only "river" (tier 4, freq 50)
	// - "渓": mnemonic-only "river" (tier 4, freq nil) -> NULL frequency last
	_ = mustCreateKanji(t, handler, map[string]any{
		"character": "泊", "strokeCount": 8, "frequencyRank": 50,
		"readings":     []map[string]any{{"type": "on", "reading": "ハク", "isPrimary": true}},
		"translations": map[string]any{"en": map[string]any{"meanings": []map[string]any{{"text": "overnight", "isPrimary": true}}, "meaningMnemonic": "Sleep by the river."}},
	})
	_ = mustCreateKanji(t, handler, map[string]any{
		"character": "河", "strokeCount": 8, "frequencyRank": 1050,
		"readings":     []map[string]any{{"type": "on", "reading": "カ", "isPrimary": true}},
		"translations": map[string]any{"en": map[string]any{"meanings": []map[string]any{{"text": "river", "isPrimary": true}}}},
	})
	_ = mustCreateKanji(t, handler, map[string]any{
		"character": "江", "strokeCount": 6, "frequencyRank": 900,
		"readings":     []map[string]any{{"type": "on", "reading": "コウ", "isPrimary": true}},
		"translations": map[string]any{"en": map[string]any{"meanings": []map[string]any{{"text": "inlet", "isPrimary": true}, {"text": "river", "sortOrder": 1}}}},
	})
	_ = mustCreateKanji(t, handler, map[string]any{
		"character": "流", "strokeCount": 10, "frequencyRank": 250,
		"readings":     []map[string]any{{"type": "on", "reading": "リュウ", "isPrimary": true}},
		"translations": map[string]any{"en": map[string]any{"meanings": []map[string]any{{"text": "riverbed", "isPrimary": true}}}},
	})
	_ = mustCreateKanji(t, handler, map[string]any{
		"character": "川", "strokeCount": 3, "frequencyRank": 181,
		"readings":     []map[string]any{{"type": "kun", "reading": "かわ", "isPrimary": true}},
		"translations": map[string]any{"en": map[string]any{"meanings": []map[string]any{{"text": "river", "isPrimary": true}}}},
	})
	kValley := mustCreateKanji(t, handler, map[string]any{
		"character": "渓", "strokeCount": 11,
		"readings":     []map[string]any{{"type": "on", "reading": "ケイ", "isPrimary": true}},
		"translations": map[string]any{"en": map[string]any{"meanings": []map[string]any{{"text": "gorge", "isPrimary": true}}, "meaningMnemonic": "A mountain river valley."}},
	})

	wantOrder := []string{"川", "河", "江", "流", "泊", "渓"}
	var gotPaged []string
	var relevanceCursors []string
	cursor := ""
	for page := range 5 {
		u := "/api/v1/kanji?q=river&limit=2"
		if cursor != "" {
			u += "&cursor=" + url.QueryEscape(cursor)
		}
		rec := doJSON(t, handler, http.MethodGet, u, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("relevance page %d status = %d; body=%s", page, rec.Code, rec.Body.String())
		}
		var res kanji.KanjiListDTO
		_ = json.Unmarshal(rec.Body.Bytes(), &res)
		if res.Total != len(wantOrder) {
			t.Fatalf("relevance page %d total = %d, want %d", page, res.Total, len(wantOrder))
		}
		for _, it := range res.Items {
			gotPaged = append(gotPaged, it.Character)
		}
		if res.NextCursor == "" {
			break
		}
		rawCur, err := base64.RawURLEncoding.Strict().DecodeString(res.NextCursor)
		if err != nil {
			t.Fatalf("decode relevance cursor: %v", err)
		}
		parts := strings.Split(string(rawCur), "|")
		if len(parts) != 6 || parts[0] != "v3" || parts[1] != "relevance" || parts[2] != "" || parts[3] == "" || !publicid.IsValid(parts[5]) {
			t.Fatalf("unexpected relevance cursor format: %q", string(rawCur))
		}
		relevanceCursors = append(relevanceCursors, res.NextCursor)
		cursor = res.NextCursor
	}
	if !slices.Equal(gotPaged, wantOrder) {
		t.Fatalf("relevance paged order = %v, want %v", gotPaged, wantOrder)
	}

	// Relevance ignores order=desc (always best-first) and accepts relevance cursors.
	relDescRec := doJSON(t, handler, http.MethodGet, "/api/v1/kanji?q=river&sort=relevance&order=desc&limit=2&cursor="+url.QueryEscape(relevanceCursors[0]), nil)
	if relDescRec.Code != http.StatusOK {
		t.Fatalf("relevance with order=desc status = %d; body=%s", relDescRec.Code, relDescRec.Body.String())
	}
	var relDescRes kanji.KanjiListDTO
	_ = json.Unmarshal(relDescRec.Body.Bytes(), &relDescRes)
	if got := extractChars(relDescRes.Items); !slices.Equal(got, wantOrder[2:4]) {
		t.Fatalf("relevance with order=desc page 2 = %v, want %v", got, wantOrder[2:4])
	}

	// FTS search with sort=strokes&order=desc multi-page cursor pagination (limit=2):
	// 渓(11), 流(10), 泊/河(8, tied by public_id ASC), 江(6), 川(3).
	var ftsStrokesDesc []kanji.KanjiListItemDTO
	var ftsStrokesDescCursors []string
	cursor = ""
	for range 5 {
		u := "/api/v1/kanji?q=river&sort=strokes&order=desc&limit=2"
		if cursor != "" {
			u += "&cursor=" + url.QueryEscape(cursor)
		}
		rec := doJSON(t, handler, http.MethodGet, u, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("fts sort=strokes&order=desc status = %d; body=%s", rec.Code, rec.Body.String())
		}
		var res kanji.KanjiListDTO
		_ = json.Unmarshal(rec.Body.Bytes(), &res)
		ftsStrokesDesc = append(ftsStrokesDesc, res.Items...)
		if res.NextCursor == "" {
			break
		}
		ftsStrokesDescCursors = append(ftsStrokesDescCursors, res.NextCursor)
		cursor = res.NextCursor
	}
	gotFTSSc := make([]int, len(ftsStrokesDesc))
	for i, it := range ftsStrokesDesc {
		gotFTSSc[i] = it.StrokeCount
	}
	if !slices.Equal(gotFTSSc, []int{11, 10, 8, 8, 6, 3}) {
		t.Fatalf("fts sort=strokes&order=desc strokes = %v, want [11 10 8 8 6 3]", gotFTSSc)
	}
	if ftsStrokesDesc[2].ID >= ftsStrokesDesc[3].ID {
		t.Fatalf("fts sort=strokes&order=desc tie-break expected public_id ASC: %q >= %q", ftsStrokesDesc[2].ID, ftsStrokesDesc[3].ID)
	}

	// FTS search with sort=frequency&order=desc multi-page pagination keeps NULL frequency (渓) LAST.
	var ftsFreqDesc []string
	cursor = ""
	for range 5 {
		u := "/api/v1/kanji?q=river&sort=frequency&order=desc&limit=2"
		if cursor != "" {
			u += "&cursor=" + url.QueryEscape(cursor)
		}
		rec := doJSON(t, handler, http.MethodGet, u, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("fts sort=frequency&order=desc status = %d; body=%s", rec.Code, rec.Body.String())
		}
		var res kanji.KanjiListDTO
		_ = json.Unmarshal(rec.Body.Bytes(), &res)
		for _, it := range res.Items {
			ftsFreqDesc = append(ftsFreqDesc, it.Character)
		}
		if res.NextCursor == "" {
			break
		}
		cursor = res.NextCursor
	}
	wantFTSFreqDesc := []string{"河", "江", "流", "川", "泊", "渓"}
	if !slices.Equal(ftsFreqDesc, wantFTSFreqDesc) {
		t.Fatalf("fts sort=frequency&order=desc = %v, want %v", ftsFreqDesc, wantFTSFreqDesc)
	}

	// Exact kanji character match ranks tier 0 ahead of mnemonic-only hits.
	// Create a kanji whose mnemonic contains "水" to ensure 水 (tier 0) ranks first.
	_ = mustCreateKanji(t, handler, map[string]any{
		"character": "氷", "strokeCount": 5, "frequencyRank": 10,
		"readings":     []map[string]any{{"type": "on", "reading": "ヒョウ", "isPrimary": true}},
		"translations": map[string]any{"en": map[string]any{"meanings": []map[string]any{{"text": "ice", "isPrimary": true}}, "meaningMnemonic": "Frozen 水."}},
	})
	charSearchRec := doJSON(t, handler, http.MethodGet, "/api/v1/kanji?q="+url.QueryEscape("水"), nil)
	var charSearch kanji.KanjiListDTO
	_ = json.Unmarshal(charSearchRec.Body.Bytes(), &charSearch)
	if len(charSearch.Items) < 1 || charSearch.Items[0].ID != kWater.ID {
		t.Fatalf("exact char search top hit = %+v, want 水 (%s)", extractChars(charSearch.Items), kWater.ID)
	}

	// 6. Invalid / mismatched cursor rejections.
	badCursorCases := []struct {
		target string
		cursor string
	}{
		{"/api/v1/kanji?q=river", base64.RawURLEncoding.EncodeToString([]byte("v1|id||" + kOne.ID))},
		{"/api/v1/kanji?q=river", base64.RawURLEncoding.EncodeToString([]byte("v2|relevance|1|10|" + kOne.ID))},
		{"/api/v1/kanji?q=river", base64.RawURLEncoding.EncodeToString([]byte("v3|relevance||9|10|" + kOne.ID))},
		{"/api/v1/kanji?q=river", base64.RawURLEncoding.EncodeToString([]byte("v3|relevance|asc|1|10|" + kOne.ID))},
		{"/api/v1/kanji?q=river&sort=frequency", base64.RawURLEncoding.EncodeToString([]byte("v3|frequency|asc|1|10|" + kOne.ID))},
		{"/api/v1/kanji?q=river", base64.RawURLEncoding.EncodeToString([]byte("v3|relevance|||10|" + kOne.ID))},
		{"/api/v1/kanji?q=river&sort=frequency", relevanceCursors[0]},
		{"/api/v1/kanji?q=river&sort=strokes&order=asc", ftsStrokesDescCursors[0]},
	}
	for i, tc := range badCursorCases {
		target := tc.target + "&cursor=" + url.QueryEscape(tc.cursor)
		rec := doJSON(t, handler, http.MethodGet, target, nil)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("bad cursor[%d] status = %d, want 400; body=%s", i, rec.Code, rec.Body.String())
		}
		var curErr apiErrorResp
		_ = json.Unmarshal(rec.Body.Bytes(), &curErr)
		if curErr.Code != "pagination.invalid_cursor" {
			t.Fatalf("bad cursor[%d] code = %q, want pagination.invalid_cursor", i, curErr.Code)
		}
	}

	// 7. Patch and Delete immediately keep kanji_fts in sync.
	patchRec := doJSON(t, handler, http.MethodPatch, "/api/v1/kanji/"+kValley.ID, map[string]any{
		"translations": map[string]any{
			"en": map[string]any{
				"meanings":        []map[string]any{{"text": "ravine", "isPrimary": true}},
				"meaningMnemonic": "Deep mountain ravine.",
			},
		},
	})
	if patchRec.Code != http.StatusOK {
		t.Fatalf("PATCH 渓 status = %d; body=%s", patchRec.Code, patchRec.Body.String())
	}
	afterPatchRiver := doJSON(t, handler, http.MethodGet, "/api/v1/kanji?q=river", nil)
	var afterPatchList kanji.KanjiListDTO
	_ = json.Unmarshal(afterPatchRiver.Body.Bytes(), &afterPatchList)
	if slices.Contains(extractChars(afterPatchList.Items), "渓") {
		t.Fatalf("patched 渓 should no longer match q=river: %v", extractChars(afterPatchList.Items))
	}
	afterPatchRavine := doJSON(t, handler, http.MethodGet, "/api/v1/kanji?q=ravine", nil)
	var ravineList kanji.KanjiListDTO
	_ = json.Unmarshal(afterPatchRavine.Body.Bytes(), &ravineList)
	if got := extractChars(ravineList.Items); !slices.Equal(got, []string{"渓"}) {
		t.Fatalf("patched 渓 q=ravine got %v, want [渓]", got)
	}

	delRec := doJSON(t, handler, http.MethodDelete, "/api/v1/kanji/"+kValley.ID, nil)
	if delRec.Code != http.StatusNoContent {
		t.Fatalf("DELETE 渓 status = %d", delRec.Code)
	}
	afterDelRavine := doJSON(t, handler, http.MethodGet, "/api/v1/kanji?q=ravine", nil)
	var afterDelList kanji.KanjiListDTO
	_ = json.Unmarshal(afterDelRavine.Body.Bytes(), &afterDelList)
	if afterDelList.Total != 0 || len(afterDelList.Items) != 0 {
		t.Fatalf("deleted 渓 still returned in search: %+v", afterDelList)
	}
	_ = kMoon
	_ = kSun
	_ = kEat
}

func TestKanjiMultiJLPTFilteringAndPagination(t *testing.T) {
	handler, database := newKanjiTestServer(t)

	fixtures := []map[string]any{
		{
			"character": "水", "strokeCount": 4, "jlptLevel": 5, "frequencyRank": 100,
			"readings":     []map[string]any{{"type": "kun", "reading": "みず", "isPrimary": true}},
			"translations": map[string]any{"en": map[string]any{"meanings": []map[string]any{{"text": "element", "isPrimary": true}}}},
		},
		{
			"character": "海", "strokeCount": 9, "jlptLevel": 4, "frequencyRank": 150,
			"readings":     []map[string]any{{"type": "kun", "reading": "うみ", "isPrimary": true}},
			"translations": map[string]any{"en": map[string]any{"meanings": []map[string]any{{"text": "element", "isPrimary": true}}}},
		},
		{
			"character": "林", "strokeCount": 8, "jlptLevel": 3, "frequencyRank": 180,
			"readings":     []map[string]any{{"type": "kun", "reading": "はやし", "isPrimary": true}},
			"translations": map[string]any{"en": map[string]any{"meanings": []map[string]any{{"text": "element", "isPrimary": true}}}},
		},
		{
			"character": "木", "strokeCount": 4, "jlptLevel": 5, "frequencyRank": 200,
			"readings":     []map[string]any{{"type": "kun", "reading": "き", "isPrimary": true}},
			"translations": map[string]any{"en": map[string]any{"meanings": []map[string]any{{"text": "element", "isPrimary": true}}}},
		},
		{
			"character": "湖", "strokeCount": 12, "jlptLevel": 2, "frequencyRank": 220,
			"readings":     []map[string]any{{"type": "kun", "reading": "みずうみ", "isPrimary": true}},
			"translations": map[string]any{"en": map[string]any{"meanings": []map[string]any{{"text": "element", "isPrimary": true}}}},
		},
		{
			"character": "森", "strokeCount": 12, "jlptLevel": 4, "frequencyRank": 250,
			"readings":     []map[string]any{{"type": "kun", "reading": "もり", "isPrimary": true}},
			"translations": map[string]any{"en": map[string]any{"meanings": []map[string]any{{"text": "element", "isPrimary": true}}}},
		},
		{
			"character": "火", "strokeCount": 4, "jlptLevel": 5, "frequencyRank": 300,
			"readings":     []map[string]any{{"type": "kun", "reading": "ひ", "isPrimary": true}},
			"translations": map[string]any{"en": map[string]any{"meanings": []map[string]any{{"text": "element", "isPrimary": true}}}},
		},
		{
			"character": "曖", "strokeCount": 17, "frequencyRank": 400, // NULL JLPT
			"readings":     []map[string]any{{"type": "on", "reading": "アイ", "isPrimary": true}},
			"translations": map[string]any{"en": map[string]any{"meanings": []map[string]any{{"text": "element", "isPrimary": true}}}},
		},
		{
			"character": "響", "strokeCount": 20, "jlptLevel": 1, "frequencyRank": 500,
			"readings":     []map[string]any{{"type": "on", "reading": "キョウ", "isPrimary": true}},
			"translations": map[string]any{"en": map[string]any{"meanings": []map[string]any{{"text": "element", "isPrimary": true}}}},
		},
	}
	for _, f := range fixtures {
		_ = mustCreateKanji(t, handler, f)
	}

	// 1. Single, repeated multi, deduplicated repeated, FTS+multi, q-only multi, and intersections.
	for _, tc := range []struct {
		name      string
		target    string
		wantChars []string
	}{
		{
			name:      "single jlpt=5",
			target:    "/api/v1/kanji?jlpt=5",
			wantChars: []string{"水", "木", "火"},
		},
		{
			name:      "repeated multi jlpt=5&jlpt=4",
			target:    "/api/v1/kanji?jlpt=5&jlpt=4",
			wantChars: []string{"水", "海", "木", "森", "火"},
		},
		{
			name:      "deduplicated repeated jlpt=5&jlpt=4&jlpt=5",
			target:    "/api/v1/kanji?jlpt=5&jlpt=4&jlpt=5",
			wantChars: []string{"水", "海", "木", "森", "火"},
		},
		{
			name:      "multi jlpt in q without FTS",
			target:    "/api/v1/kanji?q=" + url.QueryEscape("jlpt:n5 jlpt:n4"),
			wantChars: []string{"水", "海", "木", "森", "火"},
		},
		{
			name:      "multi jlpt in q with FTS text",
			target:    "/api/v1/kanji?q=" + url.QueryEscape("element jlpt:n5 jlpt:n3"),
			wantChars: []string{"水", "林", "木", "火"},
		},
		{
			name:      "HTTP multi jlpt with FTS text",
			target:    "/api/v1/kanji?jlpt=5&jlpt=4&q=element",
			wantChars: []string{"水", "海", "木", "森", "火"},
		},
		{
			name:      "intersection of HTTP multi jlpt and q multi jlpt",
			target:    "/api/v1/kanji?jlpt=5&jlpt=4&q=" + url.QueryEscape("jlpt:n4 jlpt:n3"),
			wantChars: []string{"海", "森"},
		},
		{
			name:      "intersection with FTS text",
			target:    "/api/v1/kanji?jlpt=5&jlpt=4&q=" + url.QueryEscape("element jlpt:n4 jlpt:n2"),
			wantChars: []string{"海", "森"},
		},
		{
			name:      "conflicting single jlpt=4 and q=jlpt:n5",
			target:    "/api/v1/kanji?jlpt=4&q=" + url.QueryEscape("jlpt:n5"),
			wantChars: []string{},
		},
		{
			name:      "conflicting multi jlpt=5&jlpt=4 and q=jlpt:n1",
			target:    "/api/v1/kanji?jlpt=5&jlpt=4&q=" + url.QueryEscape("jlpt:n1"),
			wantChars: []string{},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := doJSON(t, handler, http.MethodGet, tc.target, nil)
			if rec.Code != http.StatusOK {
				t.Fatalf("GET %s status = %d, want 200; body=%s", tc.target, rec.Code, rec.Body.String())
			}
			var list kanji.KanjiListDTO
			if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
				t.Fatalf("unmarshal list: %v", err)
			}
			if list.Total != len(tc.wantChars) {
				t.Fatalf("GET %s total = %d, want %d (items=%v)", tc.target, list.Total, len(tc.wantChars), extractChars(list.Items))
			}
			if got := extractChars(list.Items); !slices.Equal(got, tc.wantChars) {
				t.Fatalf("GET %s chars = %v, want %v", tc.target, got, tc.wantChars)
			}
		})
	}

	// 2. Cursor pagination with multi-JLPT across browse (sort=jlpt) and FTS (sort=relevance).
	for _, tc := range []struct {
		name      string
		baseQuery string
		wantTotal int
		check     func(t *testing.T, items []kanji.KanjiListItemDTO)
	}{
		{
			name:      "browse multi-jlpt sort=jlpt",
			baseQuery: "/api/v1/kanji?jlpt=5&jlpt=4&sort=jlpt&limit=2",
			wantTotal: 5,
			check: func(t *testing.T, items []kanji.KanjiListItemDTO) {
				t.Helper()
				// First 3 items must be N5, next 2 items must be N4.
				for i := range 3 {
					if items[i].JLPTLevel == nil || *items[i].JLPTLevel != 5 {
						t.Fatalf("items[%d] JLPTLevel = %v, want 5", i, items[i].JLPTLevel)
					}
				}
				for i := 3; i < 5; i++ {
					if items[i].JLPTLevel == nil || *items[i].JLPTLevel != 4 {
						t.Fatalf("items[%d] JLPTLevel = %v, want 4", i, items[i].JLPTLevel)
					}
				}
			},
		},
		{
			name:      "fts multi-jlpt relevance pagination",
			baseQuery: "/api/v1/kanji?jlpt=5&jlpt=3&q=element&limit=2",
			wantTotal: 4,
			check: func(t *testing.T, items []kanji.KanjiListItemDTO) {
				t.Helper()
				if got := extractChars(items); !slices.Equal(got, []string{"水", "林", "木", "火"}) {
					t.Fatalf("fts multi-jlpt paged chars = %v, want [水 林 木 火]", got)
				}
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var all []kanji.KanjiListItemDTO
			seen := map[string]bool{}
			cursor := ""
			for range 10 {
				target := tc.baseQuery
				if cursor != "" {
					target += "&cursor=" + url.QueryEscape(cursor)
				}
				rec := doJSON(t, handler, http.MethodGet, target, nil)
				if rec.Code != http.StatusOK {
					t.Fatalf("GET %s status = %d; body=%s", target, rec.Code, rec.Body.String())
				}
				var page kanji.KanjiListDTO
				if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
					t.Fatalf("unmarshal page: %v", err)
				}
				if page.Total != tc.wantTotal {
					t.Fatalf("GET %s total = %d, want %d", target, page.Total, tc.wantTotal)
				}
				for _, it := range page.Items {
					if seen[it.ID] {
						t.Fatalf("duplicate item %q across pages", it.ID)
					}
					seen[it.ID] = true
					all = append(all, it)
				}
				if page.NextCursor == "" {
					break
				}
				cursor = page.NextCursor
			}
			if len(all) != tc.wantTotal {
				t.Fatalf("collected %d items, want %d", len(all), tc.wantTotal)
			}
			tc.check(t, all)
		})
	}

	// 3. Invalid JLPT values rejected by Huma schema validation (422 validation.failed).
	// Note: with explode:true, comma-separated ?jlpt=5,4 is also rejected as a non-integer.
	for _, target := range []string{
		"/api/v1/kanji?jlpt=0",
		"/api/v1/kanji?jlpt=6",
		"/api/v1/kanji?jlpt=5&jlpt=6",
		"/api/v1/kanji?jlpt=5,4",
		"/api/v1/kanji?jlpt=abc",
	} {
		rec := doJSON(t, handler, http.MethodGet, target, nil)
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("GET %s status = %d, want 422; body=%s", target, rec.Code, rec.Body.String())
		}
		var errResp apiErrorResp
		if err := json.Unmarshal(rec.Body.Bytes(), &errResp); err != nil {
			t.Fatalf("unmarshal error for %s: %v", target, err)
		}
		if errResp.Code != "validation.failed" {
			t.Fatalf("GET %s code = %q, want validation.failed; body=%s", target, errResp.Code, rec.Body.String())
		}
	}

	// 4. Service-layer bounds validation returns kanji.jlpt_level.out_of_range directly.
	svc := kanji.NewService(database, true)
	for _, bad := range [][]int{{0}, {6}, {5, 6}} {
		_, err := svc.List(t.Context(), authz.Anonymous(), kanji.ListFilter{JLPTLevels: bad})
		if err == nil {
			t.Fatalf("svc.List(JLPTLevels=%v) unexpectedly succeeded", bad)
		}
		if !strings.Contains(err.Error(), "kanji.jlpt_level.out_of_range") {
			t.Fatalf("svc.List(JLPTLevels=%v) err = %v, want kanji.jlpt_level.out_of_range", bad, err)
		}
	}
}

func TestGetKanjiDetailStrokePaths(t *testing.T) {
	handler, database := newKanjiTestServerWithPublicRead(t, true)
	ctx := t.Context()

	createRec := doJSONWithToken(t, handler, http.MethodPost, "/api/v1/kanji", map[string]any{
		"character":   "木",
		"strokeCount": 4,
		"readings": []map[string]any{
			{"type": "kun", "reading": "き", "isPrimary": true},
		},
		"translations": map[string]any{
			"en": map[string]any{
				"meanings": []map[string]any{
					{"text": "tree", "isPrimary": true},
				},
			},
		},
	}, "curator-token")
	if createRec.Code != http.StatusCreated {
		t.Fatalf("POST /api/v1/kanji = %d; body=%s", createRec.Code, createRec.Body.String())
	}
	var created kanji.KanjiDetailDTO
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("unmarshal created kanji: %v", err)
	}
	if created.StrokePaths == nil || len(created.StrokePaths) != 0 {
		t.Fatalf("expected non-nil empty strokePaths before sync, got %#v", created.StrokePaths)
	}

	// Verify raw JSON emits "strokePaths":[] rather than null.
	getEmptyRec := doJSON(t, handler, http.MethodGet, "/api/v1/kanji/"+created.ID, nil)
	if getEmptyRec.Code != http.StatusOK || !strings.Contains(getEmptyRec.Body.String(), `"strokePaths":[]`) {
		t.Fatalf("GET detail empty strokePaths = %d %s", getEmptyRec.Code, getEmptyRec.Body.String())
	}

	// Seed kanji_strokes rows (insert out of order to verify ORDER BY stroke_index ASC).
	entry, err := database.ReadQueries().GetLexiconEntryByPublicID(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetLexiconEntryByPublicID: %v", err)
	}
	wantPaths := []string{
		"M19.75,38.11L86.5,34.76",
		"M52.5,11.5V89.5",
		"M51.75,38.25L16,77",
		"M55.25,38.25L94.75,74.75",
	}
	for _, idx := range []int{4, 2, 1, 3} {
		if err := database.WriteQueries().InsertKanjiStrokeIgnore(ctx, sqlcgen.InsertKanjiStrokeIgnoreParams{
			KanjiID:     entry.ID,
			StrokeIndex: int64(idx),
			SvgPath:     wantPaths[idx-1],
		}); err != nil {
			t.Fatalf("InsertKanjiStrokeIgnore(%d): %v", idx, err)
		}
	}

	getPopulatedRec := doJSON(t, handler, http.MethodGet, "/api/v1/kanji/"+created.ID, nil)
	if getPopulatedRec.Code != http.StatusOK {
		t.Fatalf("GET detail with strokes = %d; body=%s", getPopulatedRec.Code, getPopulatedRec.Body.String())
	}
	var detail kanji.KanjiDetailDTO
	if err := json.Unmarshal(getPopulatedRec.Body.Bytes(), &detail); err != nil {
		t.Fatalf("unmarshal detail with strokes: %v", err)
	}
	if !slices.Equal(detail.StrokePaths, wantPaths) {
		t.Fatalf("detail.StrokePaths = %v, want %v", detail.StrokePaths, wantPaths)
	}

	// Verify GET /api/v1/kanji list endpoint remains lean without strokePaths.
	listRec := doJSON(t, handler, http.MethodGet, "/api/v1/kanji?character="+url.QueryEscape("木"), nil)
	if listRec.Code != http.StatusOK || strings.Contains(listRec.Body.String(), "strokePaths") {
		t.Fatalf("GET list unexpectedly contained strokePaths or failed: %d %s", listRec.Code, listRec.Body.String())
	}

	// Verify PATCH preserves existing kanji_strokes and returns populated strokePaths.
	patchRec := doJSONWithToken(t, handler, http.MethodPatch, "/api/v1/kanji/"+created.ID, map[string]any{
		"jlptLevel": 5,
	}, "curator-token")
	if patchRec.Code != http.StatusOK {
		t.Fatalf("PATCH /api/v1/kanji/%s = %d; body=%s", created.ID, patchRec.Code, patchRec.Body.String())
	}
	var patched kanji.KanjiDetailDTO
	if err := json.Unmarshal(patchRec.Body.Bytes(), &patched); err != nil {
		t.Fatalf("unmarshal patched kanji: %v", err)
	}
	if !slices.Equal(patched.StrokePaths, wantPaths) {
		t.Fatalf("patched.StrokePaths = %v, want %v", patched.StrokePaths, wantPaths)
	}

	// Verify DELETE on a kanji with kanji_strokes succeeds with 204 (ON DELETE CASCADE, not 409).
	delRec := doJSONWithToken(t, handler, http.MethodDelete, "/api/v1/kanji/"+created.ID, nil, "curator-token")
	if delRec.Code != http.StatusNoContent {
		t.Fatalf("DELETE /api/v1/kanji/%s = %d, want 204; body=%s", created.ID, delRec.Code, delRec.Body.String())
	}
}

func TestKanjiRichTextSecurityAndAutoWrap(t *testing.T) {
	handler, _ := newKanjiTestServer(t)

	// Plain-string auto-wrap returns canonical RichDoc v1.
	createRec := doJSON(t, handler, http.MethodPost, "/api/v1/kanji", map[string]any{
		"character":   "山",
		"strokeCount": 3,
		"readings":    []map[string]any{{"type": "on", "reading": "サン"}},
		"translations": map[string]any{
			"en": map[string]any{
				"meanings":        []map[string]any{{"text": "mountain"}},
				"meaningMnemonic": "Three peaks rising.",
				"readingMnemonic": "Sun on the peak.",
				"etymologyNote":   "Pictograph of a mountain.",
			},
		},
	})
	if createRec.Code != http.StatusCreated {
		t.Fatalf("POST /api/v1/kanji = %d; body=%s", createRec.Code, createRec.Body.String())
	}
	var created kanji.KanjiDetailDTO
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("unmarshal created kanji: %v", err)
	}
	en := created.Translations["en"]
	if richtext.PlainText(en.MeaningMnemonic.ToDocument()) != "Three peaks rising." ||
		richtext.PlainText(en.ReadingMnemonic.ToDocument()) != "Sun on the peak." ||
		richtext.PlainText(en.EtymologyNote.ToDocument()) != "Pictograph of a mountain." {
		t.Fatalf("expected auto-wrapped RichDoc v1 fields, got %+v", en)
	}

	// Negative security / limit checks return 422 with exact richtext.* codes.
	badCases := []struct {
		name     string
		field    string
		value    any
		wantCode string
	}{
		{"javascript_url", "meaningMnemonic", map[string]any{
			"type": "doc", "version": 1,
			"content": []any{map[string]any{"type": "paragraph", "content": []any{
				map[string]any{"type": "text", "text": "bad", "marks": []any{
					map[string]any{"type": "link", "attrs": map[string]any{"href": "javascript:alert(1)"}},
				}},
			}}},
		}, "richtext.invalid_url"},
		{"protocol_relative_url", "readingMnemonic", map[string]any{
			"type": "doc", "version": 1,
			"content": []any{map[string]any{"type": "paragraph", "content": []any{
				map[string]any{"type": "text", "text": "bad", "marks": []any{
					map[string]any{"type": "link", "attrs": map[string]any{"href": "//evil.com"}},
				}},
			}}},
		}, "richtext.invalid_url"},
		{"bidi_override", "etymologyNote", "abc\u202edef", "richtext.control_char_disallowed"},
		{"unknown_node", "meaningMnemonic", map[string]any{
			"type": "doc", "version": 1,
			"content": []any{map[string]any{"type": "script"}},
		}, "richtext.unsupported_node"},
		{"unknown_mark", "meaningMnemonic", map[string]any{
			"type": "doc", "version": 1,
			"content": []any{map[string]any{"type": "paragraph", "content": []any{
				map[string]any{"type": "text", "text": "x", "marks": []any{map[string]any{"type": "blink"}}},
			}}},
		}, "richtext.unsupported_mark"},
		{"unknown_attr", "meaningMnemonic", map[string]any{
			"type": "doc", "version": 1,
			"content": []any{map[string]any{"type": "paragraph", "attrs": map[string]any{"style": "color:red"}, "content": []any{
				map[string]any{"type": "text", "text": "x"},
			}}},
		}, "richtext.invalid_attrs"},
		{"visible_rune_cap", "meaningMnemonic", strings.Repeat("a", 4001), "richtext.too_long"},
		{"raw_byte_ceiling", "meaningMnemonic", strings.Repeat("a", 65537), "richtext.payload_too_large"},
	}
	for _, tc := range badCases {
		t.Run(tc.name, func(t *testing.T) {
			rec := doJSON(t, handler, http.MethodPatch, "/api/v1/kanji/"+created.ID, map[string]any{
				"translations": map[string]any{
					"en": map[string]any{
						"meanings": []map[string]any{{"text": "mountain"}},
						tc.field:   tc.value,
					},
				},
			})
			if rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("%s status = %d body = %s, want 422", tc.name, rec.Code, rec.Body.String())
			}
			var errResp apiErrorResp
			if err := json.Unmarshal(rec.Body.Bytes(), &errResp); err != nil {
				t.Fatalf("%s unmarshal error body: %v (body=%s)", tc.name, err, rec.Body.String())
			}
			wantField := "translations.en." + tc.field
			found := false
			for _, iss := range errResp.Issues {
				if iss.Field == wantField && iss.Code == tc.wantCode {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("%s issues = %+v, want field=%q code=%q", tc.name, errResp.Issues, wantField, tc.wantCode)
			}
		})
	}

	// Authz must run before RichDoc validation: unauthenticated -> 401, non-curator -> 403 (never 422).
	invalidRichBody := map[string]any{
		"character":   "川",
		"strokeCount": 3,
		"readings":    []map[string]any{{"type": "on", "reading": "セン"}},
		"translations": map[string]any{
			"en": map[string]any{
				"meanings": []map[string]any{{"text": "river"}},
				"meaningMnemonic": map[string]any{
					"type": "doc", "version": 1,
					"content": []any{map[string]any{"type": "paragraph", "content": []any{
						map[string]any{"type": "text", "text": "bad", "marks": []any{
							map[string]any{"type": "link", "attrs": map[string]any{"href": "javascript:alert(1)"}},
						}},
					}}},
				},
			},
		},
	}
	if rec := doJSONWithToken(t, handler, http.MethodPost, "/api/v1/kanji", invalidRichBody, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated invalid RichDoc POST = %d, want 401; body=%s", rec.Code, rec.Body.String())
	}
	if rec := doJSONWithToken(t, handler, http.MethodPost, "/api/v1/kanji", invalidRichBody, "user-token"); rec.Code != http.StatusForbidden {
		t.Fatalf("non-curator invalid RichDoc POST = %d, want 403; body=%s", rec.Code, rec.Body.String())
	}
	if rec := doJSONWithToken(t, handler, http.MethodPatch, "/api/v1/kanji/"+created.ID, invalidRichBody, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated invalid RichDoc PATCH = %d, want 401; body=%s", rec.Code, rec.Body.String())
	}
	if rec := doJSONWithToken(t, handler, http.MethodPatch, "/api/v1/kanji/"+created.ID, invalidRichBody, "user-token"); rec.Code != http.StatusForbidden {
		t.Fatalf("non-curator invalid RichDoc PATCH = %d, want 403; body=%s", rec.Code, rec.Body.String())
	}

	// PATCH null clears prose fields cleanly.
	clearRec := doJSON(t, handler, http.MethodPatch, "/api/v1/kanji/"+created.ID, map[string]any{
		"translations": map[string]any{
			"en": map[string]any{
				"meanings":        []map[string]any{{"text": "mountain"}},
				"meaningMnemonic": nil,
				"readingMnemonic": nil,
				"etymologyNote":   nil,
			},
		},
	})
	if clearRec.Code != http.StatusOK {
		t.Fatalf("PATCH null clear = %d; body=%s", clearRec.Code, clearRec.Body.String())
	}
	var cleared kanji.KanjiDetailDTO
	if err := json.Unmarshal(clearRec.Body.Bytes(), &cleared); err != nil {
		t.Fatalf("unmarshal cleared kanji: %v", err)
	}
	clearedEn := cleared.Translations["en"]
	if clearedEn.MeaningMnemonic.Doc != nil || clearedEn.ReadingMnemonic.Doc != nil || clearedEn.EtymologyNote.Doc != nil {
		t.Fatalf("expected all cleared kanji prose fields nil, got %+v", clearedEn)
	}
}
