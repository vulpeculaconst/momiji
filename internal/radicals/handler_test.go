package radicals_test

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
	"strings"
	"testing"
	"time"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/radicals"
	"github.com/vulpeculaconst/momiji/internal/server"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

type radicalsTestAuthenticator struct{}

func (radicalsTestAuthenticator) Authenticate(_ context.Context, creds server.AuthCredentials) (authz.Principal, error) {
	uid, _ := db.NewUserID(1)
	switch creds.Token {
	case "user-token":
		return authz.Authenticated(uid, "usrRadUser000001", 1, "ses001", "bearer", authz.RoleUser, false)
	case "curator-token":
		return authz.Authenticated(uid, "usrRadCur0000001", 2, "ses002", "bearer", authz.RoleCurator, false)
	case "admin-token":
		return authz.Authenticated(uid, "usrRadAdm0000001", 3, "ses003", "bearer", authz.RoleAdmin, false)
	default:
		return authz.Anonymous(), nil
	}
}

func newRadicalsTestServer(t *testing.T) (http.Handler, *db.DB) {
	return newRadicalsTestServerWithPublicRead(t, false)
}

func newRadicalsTestServerWithPublicRead(t *testing.T, publicRead bool) (http.Handler, *db.DB) {
	t.Helper()
	ctx := t.Context()

	dbPath := filepath.Join(t.TempDir(), "radicals_test.db")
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
	h := radicals.NewHandler(radicals.NewService(database, publicRead), logger)
	srv, err := server.NewServer(server.Options{
		Health:        database,
		Logger:        logger,
		Authenticator: radicalsTestAuthenticator{},
		RegisterAPI:   h.Register,
	})
	if err != nil {
		t.Fatalf("server.NewServer: %v", err)
	}
	return srv, database
}

func doJSON(t *testing.T, h http.Handler, method, target, body string) *httptest.ResponseRecorder {
	return doJSONWithToken(t, h, method, target, body, "admin-token")
}

func doJSONWithToken(t *testing.T, h http.Handler, method, target, body, token string) *httptest.ResponseRecorder {
	t.Helper()
	var req *http.Request
	if body != "" {
		req = httptest.NewRequest(method, target, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req = httptest.NewRequest(method, target, nil)
	}
	if method != http.MethodGet && method != http.MethodHead {
		req.Header.Set("Sec-Fetch-Site", "same-origin")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func seedKanji(t *testing.T, database *db.DB, character string, strokeCount int64, kangxiRadicalPublicID string) (int64, string) {
	t.Helper()
	ctx := t.Context()

	var kanjiID int64
	var kanjiPubID string
	err := database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		var kangxiID sql.NullInt64
		if kangxiRadicalPublicID != "" {
			r, err := q.GetRadicalByPublicID(ctx, kangxiRadicalPublicID)
			if err != nil {
				return err
			}
			kangxiID = sql.NullInt64{Int64: r.ID, Valid: true}
		}

		pubID, err := publicid.New()
		if err != nil {
			return err
		}
		entry, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{
			PublicID: pubID,
			Kind:     "kanji",
		})
		if err != nil {
			return err
		}
		if _, err := q.CreateKanji(ctx, sqlcgen.CreateKanjiParams{
			ID:              entry.ID,
			Character:       character,
			StrokeCount:     strokeCount,
			KangxiRadicalID: kangxiID,
		}); err != nil {
			return err
		}
		kanjiID = entry.ID
		kanjiPubID = entry.PublicID
		return nil
	})
	if err != nil {
		t.Fatalf("seedKanji(%s): %v", character, err)
	}
	return kanjiID, kanjiPubID
}

type apiErrorEnvelope struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"requestId"`
	Issues    []struct {
		Field  string         `json:"field"`
		Code   string         `json:"code"`
		Params map[string]any `json:"params"`
	} `json:"issues"`
}

func decodeAPIError(t *testing.T, rec *httptest.ResponseRecorder) apiErrorEnvelope {
	t.Helper()
	var env apiErrorEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("unmarshal error body %q: %v", rec.Body.String(), err)
	}
	if len(env.RequestID) != 32 {
		t.Errorf("expected 32-char requestId in error envelope, got %q", env.RequestID)
	}
	return env
}

func TestRadicalsOpenAPISchemaGeneration(t *testing.T) {
	mux := http.NewServeMux()
	api := server.NewAPI(mux, server.APIOptions{})
	radicals.NewHandler(nil, nil).Register(api)

	raw, err := api.OpenAPI().YAML()
	if err != nil {
		t.Fatalf("OpenAPI().YAML(): %v", err)
	}
	spec := string(raw)

	for _, want := range []string{
		"/api/v1/radicals:",
		"/api/v1/radicals/{radicalId}:",
		"listRadicals",
		"createRadical",
		"getRadical",
		"patchRadical",
		"deleteRadical",
		"PatchRadicalBody:",
	} {
		if !strings.Contains(spec, want) {
			t.Errorf("OpenAPI spec missing %q", want)
		}
	}

	// Verify OpenAPI 3.1 nullable schema for optionalField[T] in PatchRadicalBody.
	var doc map[string]any
	specJSON, err := api.OpenAPI().MarshalJSON()
	if err != nil {
		t.Fatalf("OpenAPI().MarshalJSON(): %v", err)
	}
	if err := json.Unmarshal(specJSON, &doc); err != nil {
		t.Fatalf("unmarshal OpenAPI JSON: %v", err)
	}
	components := doc["components"].(map[string]any)
	schemas := components["schemas"].(map[string]any)
	patchSchema := schemas["PatchRadicalBody"].(map[string]any)
	props := patchSchema["properties"].(map[string]any)

	for field, wantBase := range map[string]string{
		"character":          "string",
		"kangxiNumber":       "integer",
		"canonicalRadicalId": "string",
		"originKanjiId":      "string",
	} {
		prop := props[field].(map[string]any)
		types, ok := prop["type"].([]any)
		if !ok || len(types) != 2 || types[0] != wantBase || types[1] != "null" {
			t.Errorf("PatchRadicalBody.%s type = %#v, want [%q, \"null\"]", field, prop["type"], wantBase)
		}
	}

	// Non-nullable patch fields should not advertise null.
	slugProp := props["slug"].(map[string]any)
	if slugProp["type"] != "string" {
		t.Errorf("PatchRadicalBody.slug type = %#v, want \"string\"", slugProp["type"])
	}
}

func TestRadicalsCRUDVariantsOriginKanjiAndLocaleFallback(t *testing.T) {
	handler, database := newRadicalsTestServer(t)

	// 1. Initial empty list returns non-null items array and Cache-Control header.
	emptyRec := doJSON(t, handler, http.MethodGet, "/api/v1/radicals", "")
	if emptyRec.Code != http.StatusOK {
		t.Fatalf("initial GET status = %d, want 200; body=%s", emptyRec.Code, emptyRec.Body.String())
	}
	if cc := emptyRec.Header().Get("Cache-Control"); cc != "private, no-store" {
		t.Errorf("Cache-Control = %q, want private, no-store", cc)
	}
	if !strings.Contains(emptyRec.Body.String(), `"items":[]`) {
		t.Fatalf("expected non-null empty items array, got %s", emptyRec.Body.String())
	}

	// Seed standalone kanji 水 so both 水 and 氵 radicals can point to it (many-to-one originKanji).
	kanjiMizuID, kanjiMizuPubID := seedKanji(t, database, "水", 4, "")

	// 2. Create canonical radical 水 (both en & de translations, originKanji 水, tags).
	createMizuBody := fmt.Sprintf(`{
		"slug": "water",
		"character": "水",
		"kangxiNumber": 85,
		"originKanjiId": %q,
		"strokeCount": 4,
		"japaneseName": "みず",
		"positions": ["standalone", "ashi", "standalone"],
		"translations": {
			"en": {"name": "Water", "mnemonic": "Flowing river streams"},
			"de": {"name": "Wasser", "mnemonic": "Fließendes Wasser"}
		},
		"tags": [
			{"key": "genki", "value": "ch5"},
			{"key": "genki", "value": "ch5"},
			{"key": "jlpt-core"}
		]
	}`, kanjiMizuPubID)
	mizuRec := doJSON(t, handler, http.MethodPost, "/api/v1/radicals", createMizuBody)
	if mizuRec.Code != http.StatusCreated {
		t.Fatalf("POST 水 status = %d, want 201; body=%s", mizuRec.Code, mizuRec.Body.String())
	}
	var mizu radicals.RadicalDetailDTO
	if err := json.Unmarshal(mizuRec.Body.Bytes(), &mizu); err != nil {
		t.Fatalf("unmarshal 水: %v", err)
	}
	if !publicid.IsValid(mizu.ID) {
		t.Fatalf("expected valid public_id, got %q", mizu.ID)
	}
	wantLoc := "/api/v1/radicals/" + mizu.ID
	if loc := mizuRec.Header().Get("Location"); loc != wantLoc {
		t.Errorf("Location = %q, want %q", loc, wantLoc)
	}
	if mizu.Character == nil || *mizu.Character != "水" || mizu.KangxiNumber == nil || *mizu.KangxiNumber != 85 {
		t.Fatalf("unexpected 水 scalar fields: %+v", mizu)
	}
	if !slices.Equal(mizu.Positions, []string{"ashi", "standalone"}) {
		t.Errorf("水 positions = %v, want [ashi standalone]", mizu.Positions)
	}
	if mizu.OriginKanji == nil || mizu.OriginKanji.ID != kanjiMizuPubID || mizu.OriginKanji.Character != "水" || mizu.OriginKanji.StrokeCount != 4 {
		t.Errorf("unexpected 水 originKanji: %+v", mizu.OriginKanji)
	}
	if len(mizu.Tags) != 2 || mizu.Tags[0].Key != "genki" || mizu.Tags[0].Value != "ch5" || mizu.Tags[1].Key != "jlpt-core" || mizu.Tags[1].Value != "" {
		t.Errorf("unexpected deduped tags: %+v", mizu.Tags)
	}
	if mizu.CreatedAt.IsZero() || mizu.UpdatedAt.IsZero() || mizu.CreatedAt.Location() != time.UTC {
		t.Errorf("expected UTC timestamps, got created=%v updated=%v", mizu.CreatedAt, mizu.UpdatedAt)
	}

	// 3. Create variant radical 氵 (en-only translation to verify de -> en fallback, canonical 水, originKanji 水).
	createSanzuiBody := fmt.Sprintf(`{
		"slug": "sanzui",
		"character": "氵",
		"canonicalRadicalId": %q,
		"originKanjiId": %q,
		"strokeCount": 3,
		"japaneseName": "さんずい",
		"positions": ["hen"],
		"translations": {
			"en": {"name": "Three-drop water", "mnemonic": "Three splashes on the left"}
		},
		"tags": [{"key": "genki", "value": "ch6"}]
	}`, mizu.ID, kanjiMizuPubID)
	sanzuiRec := doJSON(t, handler, http.MethodPost, "/api/v1/radicals", createSanzuiBody)
	if sanzuiRec.Code != http.StatusCreated {
		t.Fatalf("POST 氵 status = %d, want 201; body=%s", sanzuiRec.Code, sanzuiRec.Body.String())
	}
	var sanzui radicals.RadicalDetailDTO
	if err := json.Unmarshal(sanzuiRec.Body.Bytes(), &sanzui); err != nil {
		t.Fatalf("unmarshal 氵: %v", err)
	}
	if sanzui.CanonicalRadicalID == nil || *sanzui.CanonicalRadicalID != mizu.ID {
		t.Errorf("氵 canonicalRadicalId = %v, want %q", sanzui.CanonicalRadicalID, mizu.ID)
	}
	if sanzui.OriginKanji == nil || sanzui.OriginKanji.ID != kanjiMizuPubID {
		t.Errorf("氵 originKanji = %+v, want %q", sanzui.OriginKanji, kanjiMizuPubID)
	}

	// 4. Create multi-position radical 木 (hen, ashi, kanmuri, standalone).
	createKiBody := `{
		"slug": "tree",
		"character": "木",
		"kangxiNumber": 75,
		"strokeCount": 4,
		"japaneseName": "き",
		"positions": ["hen", "ashi", "kanmuri", "standalone"],
		"translations": {
			"en": {"name": "Tree"},
			"de": {"name": "Baum", "mnemonic": "Ein großer Baum"}
		},
		"tags": [{"key": "genki", "value": "ch5"}]
	}`
	kiRec := doJSON(t, handler, http.MethodPost, "/api/v1/radicals", createKiBody)
	if kiRec.Code != http.StatusCreated {
		t.Fatalf("POST 木 status = %d, want 201; body=%s", kiRec.Code, kiRec.Body.String())
	}
	var ki radicals.RadicalDetailDTO
	if err := json.Unmarshal(kiRec.Body.Bytes(), &ki); err != nil {
		t.Fatalf("unmarshal 木: %v", err)
	}
	if !slices.Equal(ki.Positions, []string{"ashi", "hen", "kanmuri", "standalone"}) {
		t.Errorf("木 positions = %v, want [ashi hen kanmuri standalone]", ki.Positions)
	}

	// Link Kanji 海 with kangxi_radical_id = 水 and component 氵 to verify usedInKanjiCount & in_use.
	kanjiUmiID, _ := seedKanji(t, database, "海", 9, mizu.ID)
	if err := database.WriteTx(t.Context(), func(q *sqlcgen.Queries) error {
		sanzuiRow, err := q.GetRadicalByPublicID(t.Context(), sanzui.ID)
		if err != nil {
			return err
		}
		return q.InsertKanjiComponent(t.Context(), sqlcgen.InsertKanjiComponentParams{
			KanjiID:     kanjiUmiID,
			ComponentID: sanzuiRow.ID,
			Role:        "semantic",
			Position:    sql.NullString{String: "hen", Valid: true},
			SortOrder:   0,
		})
	}); err != nil {
		t.Fatalf("insert kanji component: %v", err)
	}
	_ = kanjiMizuID

	// 5. GET 水 with ?locale=de -> German name + variant 氵 falling back to en + full translations map + usedInKanjiCount=1.
	getMizuDE := doJSON(t, handler, http.MethodGet, "/api/v1/radicals/"+mizu.ID+"?locale=de", "")
	if getMizuDE.Code != http.StatusOK {
		t.Fatalf("GET 水 ?locale=de status = %d, want 200; body=%s", getMizuDE.Code, getMizuDE.Body.String())
	}
	var mizuDE radicals.RadicalDetailDTO
	if err := json.Unmarshal(getMizuDE.Body.Bytes(), &mizuDE); err != nil {
		t.Fatalf("unmarshal GET 水 de: %v", err)
	}
	if mizuDE.ResolvedLocale != "de" || mizuDE.Name != "Wasser" || richtext.PlainText(mizuDE.Mnemonic.ToDocument()) != "Fließendes Wasser" {
		t.Errorf("unexpected de resolution on 水: locale=%q name=%q mnemonic=%q", mizuDE.ResolvedLocale, mizuDE.Name, richtext.PlainText(mizuDE.Mnemonic.ToDocument()))
	}
	if len(mizuDE.Translations) != 2 || mizuDE.Translations["en"].Name != "Water" || mizuDE.Translations["de"].Name != "Wasser" {
		t.Errorf("expected full translations map on detail, got %+v", mizuDE.Translations)
	}
	if len(mizuDE.Variants) != 1 || mizuDE.Variants[0].ID != sanzui.ID || mizuDE.Variants[0].ResolvedLocale != "en" || mizuDE.Variants[0].Name != "Three-drop water" {
		t.Errorf("expected variant 氵 with de->en fallback, got %+v", mizuDE.Variants)
	}
	if mizuDE.UsedInKanjiCount != 1 {
		t.Errorf("水 usedInKanjiCount = %d, want 1", mizuDE.UsedInKanjiCount)
	}

	// 6. GET 氵 with ?locale=de -> falls back cleanly to en.
	getSanzuiDE := doJSON(t, handler, http.MethodGet, "/api/v1/radicals/"+sanzui.ID+"?locale=de", "")
	if getSanzuiDE.Code != http.StatusOK {
		t.Fatalf("GET 氵 ?locale=de status = %d, want 200; body=%s", getSanzuiDE.Code, getSanzuiDE.Body.String())
	}
	var sanzuiDE radicals.RadicalDetailDTO
	if err := json.Unmarshal(getSanzuiDE.Body.Bytes(), &sanzuiDE); err != nil {
		t.Fatalf("unmarshal GET 氵 de: %v", err)
	}
	if sanzuiDE.ResolvedLocale != "en" || sanzuiDE.Name != "Three-drop water" {
		t.Errorf("expected de->en fallback on 氵, got locale=%q name=%q", sanzuiDE.ResolvedLocale, sanzuiDE.Name)
	}
	if sanzuiDE.UsedInKanjiCount != 1 {
		t.Errorf("氵 usedInKanjiCount = %d, want 1", sanzuiDE.UsedInKanjiCount)
	}

	// 7. List filters: locale=de, kangxiOnly, kangxiNumber, strokes, position, canonicalRadicalId, q, tagKey/tagValue.
	listDE := doJSON(t, handler, http.MethodGet, "/api/v1/radicals?locale=de", "")
	if listDE.Code != http.StatusOK {
		t.Fatalf("GET list ?locale=de status = %d; body=%s", listDE.Code, listDE.Body.String())
	}
	var listRes radicals.RadicalListDTO
	if err := json.Unmarshal(listDE.Body.Bytes(), &listRes); err != nil {
		t.Fatalf("unmarshal list: %v", err)
	}
	if listRes.Total != 3 || len(listRes.Items) != 3 {
		t.Fatalf("expected 3 items, got total=%d len=%d", listRes.Total, len(listRes.Items))
	}
	bySlug := make(map[string]radicals.RadicalListItemDTO, 3)
	for _, it := range listRes.Items {
		bySlug[it.Slug] = it
	}
	if bySlug["water"].ResolvedLocale != "de" || bySlug["water"].Name != "Wasser" {
		t.Errorf("list water de mismatch: %+v", bySlug["water"])
	}
	if bySlug["sanzui"].ResolvedLocale != "en" || bySlug["sanzui"].Name != "Three-drop water" {
		t.Errorf("list sanzui de->en fallback mismatch: %+v", bySlug["sanzui"])
	}

	// Filter kangxiOnly=true -> water & tree (not sanzui).
	recKangxiOnly := doJSON(t, handler, http.MethodGet, "/api/v1/radicals?kangxiOnly=true", "")
	var resKangxiOnly radicals.RadicalListDTO
	_ = json.Unmarshal(recKangxiOnly.Body.Bytes(), &resKangxiOnly)
	if resKangxiOnly.Total != 2 {
		t.Errorf("kangxiOnly total = %d, want 2", resKangxiOnly.Total)
	}

	// Filter kangxiNumber=75 -> tree.
	recKangxi75 := doJSON(t, handler, http.MethodGet, "/api/v1/radicals?kangxiNumber=75", "")
	var resKangxi75 radicals.RadicalListDTO
	_ = json.Unmarshal(recKangxi75.Body.Bytes(), &resKangxi75)
	if resKangxi75.Total != 1 || resKangxi75.Items[0].Slug != "tree" {
		t.Errorf("kangxiNumber=75 got %+v", resKangxi75)
	}

	// Filter strokes=3 -> sanzui.
	recStrokes := doJSON(t, handler, http.MethodGet, "/api/v1/radicals?strokes=3", "")
	var resStrokes radicals.RadicalListDTO
	_ = json.Unmarshal(recStrokes.Body.Bytes(), &resStrokes)
	if resStrokes.Total != 1 || resStrokes.Items[0].Slug != "sanzui" {
		t.Errorf("strokes=3 got %+v", resStrokes)
	}

	// Filter position=kanmuri -> tree; position=hen -> sanzui + tree.
	recKanmuri := doJSON(t, handler, http.MethodGet, "/api/v1/radicals?position=kanmuri", "")
	var resKanmuri radicals.RadicalListDTO
	_ = json.Unmarshal(recKanmuri.Body.Bytes(), &resKanmuri)
	if resKanmuri.Total != 1 || resKanmuri.Items[0].Slug != "tree" {
		t.Errorf("position=kanmuri got %+v", resKanmuri)
	}
	recHen := doJSON(t, handler, http.MethodGet, "/api/v1/radicals?position=hen", "")
	var resHen radicals.RadicalListDTO
	_ = json.Unmarshal(recHen.Body.Bytes(), &resHen)
	if resHen.Total != 2 {
		t.Errorf("position=hen total = %d, want 2", resHen.Total)
	}

	// Filter canonicalRadicalId=<水> -> sanzui; nonexistent valid publicId -> empty list.
	recCanon := doJSON(t, handler, http.MethodGet, "/api/v1/radicals?canonicalRadicalId="+mizu.ID, "")
	var resCanon radicals.RadicalListDTO
	_ = json.Unmarshal(recCanon.Body.Bytes(), &resCanon)
	if resCanon.Total != 1 || resCanon.Items[0].ID != sanzui.ID {
		t.Errorf("canonicalRadicalId filter got %+v", resCanon)
	}
	recMissingCanon := doJSON(t, handler, http.MethodGet, "/api/v1/radicals?canonicalRadicalId=ZZZZZZZZ12345678", "")
	var resMissingCanon radicals.RadicalListDTO
	_ = json.Unmarshal(recMissingCanon.Body.Bytes(), &resMissingCanon)
	if recMissingCanon.Code != http.StatusOK || resMissingCanon.Total != 0 || len(resMissingCanon.Items) != 0 {
		t.Errorf("missing canonicalRadicalId filter = (%d, %+v), want 200 empty", recMissingCanon.Code, resMissingCanon)
	}

	// Filter q across Japanese name and localized name.
	recQ := doJSON(t, handler, http.MethodGet, "/api/v1/radicals?q=さんずい", "")
	var resQ radicals.RadicalListDTO
	_ = json.Unmarshal(recQ.Body.Bytes(), &resQ)
	if resQ.Total != 1 || resQ.Items[0].Slug != "sanzui" {
		t.Errorf("q=さんずい got %+v", resQ)
	}
	recQDe := doJSON(t, handler, http.MethodGet, "/api/v1/radicals?q=Baum", "")
	var resQDe radicals.RadicalListDTO
	_ = json.Unmarshal(recQDe.Body.Bytes(), &resQDe)
	if resQDe.Total != 1 || resQDe.Items[0].Slug != "tree" {
		t.Errorf("q=Baum got %+v", resQDe)
	}

	// Filter tagKey & tagKey+tagValue.
	recTagKey := doJSON(t, handler, http.MethodGet, "/api/v1/radicals?tagKey=genki", "")
	var resTagKey radicals.RadicalListDTO
	_ = json.Unmarshal(recTagKey.Body.Bytes(), &resTagKey)
	if resTagKey.Total != 3 {
		t.Errorf("tagKey=genki total = %d, want 3", resTagKey.Total)
	}
	recTagKV := doJSON(t, handler, http.MethodGet, "/api/v1/radicals?tagKey=genki&tagValue=ch5", "")
	var resTagKV radicals.RadicalListDTO
	_ = json.Unmarshal(recTagKV.Body.Bytes(), &resTagKV)
	if resTagKV.Total != 2 {
		t.Errorf("tagKey=genki&tagValue=ch5 total = %d, want 2", resTagKV.Total)
	}
	recTagKV6 := doJSON(t, handler, http.MethodGet, "/api/v1/radicals?tagKey=genki&tagValue=ch6", "")
	var resTagKV6 radicals.RadicalListDTO
	_ = json.Unmarshal(recTagKV6.Body.Bytes(), &resTagKV6)
	if resTagKV6.Total != 1 || resTagKV6.Items[0].Slug != "sanzui" {
		t.Errorf("tagKey=genki&tagValue=ch6 got %+v", resTagKV6)
	}

	// 8. Delete protection (409 radical.in_use) for both 水 (variant + kangxi ref) and 氵 (kanji_components ref).
	delMizu := doJSON(t, handler, http.MethodDelete, "/api/v1/radicals/"+mizu.ID, "")
	if delMizu.Code != http.StatusConflict {
		t.Fatalf("DELETE referenced 水 status = %d, want 409; body=%s", delMizu.Code, delMizu.Body.String())
	}
	if env := decodeAPIError(t, delMizu); env.Code != "radical.in_use" {
		t.Errorf("DELETE 水 error code = %q, want radical.in_use", env.Code)
	}

	delSanzui := doJSON(t, handler, http.MethodDelete, "/api/v1/radicals/"+sanzui.ID, "")
	if delSanzui.Code != http.StatusConflict {
		t.Fatalf("DELETE referenced 氵 status = %d, want 409; body=%s", delSanzui.Code, delSanzui.Body.String())
	}
	if env := decodeAPIError(t, delSanzui); env.Code != "radical.in_use" {
		t.Errorf("DELETE 氵 error code = %q, want radical.in_use", env.Code)
	}

	// Delete unreferenced 木 -> 204 No Content, second DELETE -> 404 radical.not_found.
	delKi := doJSON(t, handler, http.MethodDelete, "/api/v1/radicals/"+ki.ID, "")
	if delKi.Code != http.StatusNoContent || delKi.Body.Len() != 0 {
		t.Fatalf("DELETE 木 = (%d, %q), want (204, empty)", delKi.Code, delKi.Body.String())
	}
	delKiAgain := doJSON(t, handler, http.MethodDelete, "/api/v1/radicals/"+ki.ID, "")
	if delKiAgain.Code != http.StatusNotFound {
		t.Fatalf("second DELETE 木 status = %d, want 404", delKiAgain.Code)
	}
	if env := decodeAPIError(t, delKiAgain); env.Code != "radical.not_found" {
		t.Errorf("second DELETE 木 error code = %q, want radical.not_found", env.Code)
	}
}

func TestRadicalsPatchOmitNullClearAndCycleDetection(t *testing.T) {
	handler, database := newRadicalsTestServer(t)

	_, kanjiPubID := seedKanji(t, database, "火", 4, "")

	// Create three radicals A, B, C to test omit vs null-clear and self + multi-hop cycles.
	recA := doJSON(t, handler, http.MethodPost, "/api/v1/radicals", fmt.Sprintf(`{
		"slug": "fire",
		"character": "火",
		"kangxiNumber": 86,
		"originKanjiId": %q,
		"strokeCount": 4,
		"japaneseName": "ひ",
		"positions": ["hen", "standalone"],
		"translations": {
			"en": {"name": "Fire", "mnemonic": "Sparks flying"},
			"de": {"name": "Feuer", "mnemonic": "Funken fliegen"}
		},
		"tags": [{"key": "deck", "value": "n5"}]
	}`, kanjiPubID))
	if recA.Code != http.StatusCreated {
		t.Fatalf("POST A status = %d; body=%s", recA.Code, recA.Body.String())
	}
	var radA radicals.RadicalDetailDTO
	_ = json.Unmarshal(recA.Body.Bytes(), &radA)

	recB := doJSON(t, handler, http.MethodPost, "/api/v1/radicals", fmt.Sprintf(`{
		"slug": "fire-dots",
		"character": "灬",
		"canonicalRadicalId": %q,
		"strokeCount": 4,
		"japaneseName": "れっか",
		"positions": ["ashi"],
		"translations": {"en": {"name": "Four fire dots"}}
	}`, radA.ID))
	if recB.Code != http.StatusCreated {
		t.Fatalf("POST B status = %d; body=%s", recB.Code, recB.Body.String())
	}
	var radB radicals.RadicalDetailDTO
	_ = json.Unmarshal(recB.Body.Bytes(), &radB)

	recC := doJSON(t, handler, http.MethodPost, "/api/v1/radicals", fmt.Sprintf(`{
		"slug": "fire-variant-c",
		"canonicalRadicalId": %q,
		"strokeCount": 4,
		"translations": {"en": {"name": "Fire variant C"}}
	}`, radB.ID))
	if recC.Code != http.StatusCreated {
		t.Fatalf("POST C status = %d; body=%s", recC.Code, recC.Body.String())
	}
	var radC radicals.RadicalDetailDTO
	_ = json.Unmarshal(recC.Body.Bytes(), &radC)

	// 1. Self-reference cycle: A -> A => 409 radical.canonical_cycle.
	selfCycle := doJSON(t, handler, http.MethodPatch, "/api/v1/radicals/"+radA.ID, fmt.Sprintf(`{"canonicalRadicalId": %q}`, radA.ID))
	if selfCycle.Code != http.StatusConflict {
		t.Fatalf("self-cycle PATCH status = %d, want 409; body=%s", selfCycle.Code, selfCycle.Body.String())
	}
	if env := decodeAPIError(t, selfCycle); env.Code != "radical.canonical_cycle" {
		t.Errorf("self-cycle code = %q, want radical.canonical_cycle", env.Code)
	}

	// 2. Direct 2-hop cycle: A -> B (where B -> A) => 409 radical.canonical_cycle.
	twoHop := doJSON(t, handler, http.MethodPatch, "/api/v1/radicals/"+radA.ID, fmt.Sprintf(`{"canonicalRadicalId": %q}`, radB.ID))
	if twoHop.Code != http.StatusConflict {
		t.Fatalf("2-hop cycle PATCH status = %d, want 409; body=%s", twoHop.Code, twoHop.Body.String())
	}
	if env := decodeAPIError(t, twoHop); env.Code != "radical.canonical_cycle" {
		t.Errorf("2-hop cycle code = %q, want radical.canonical_cycle", env.Code)
	}

	// 3. Multi-hop 3-node cycle: A -> C (where C -> B -> A) => 409 radical.canonical_cycle.
	threeHop := doJSON(t, handler, http.MethodPatch, "/api/v1/radicals/"+radA.ID, fmt.Sprintf(`{"canonicalRadicalId": %q}`, radC.ID))
	if threeHop.Code != http.StatusConflict {
		t.Fatalf("3-hop cycle PATCH status = %d, want 409; body=%s", threeHop.Code, threeHop.Body.String())
	}
	if env := decodeAPIError(t, threeHop); env.Code != "radical.canonical_cycle" {
		t.Errorf("3-hop cycle code = %q, want radical.canonical_cycle", env.Code)
	}

	// 4. PATCH with omitted sections leaves positions, translations, tags, originKanji, character, kangxiNumber untouched.
	patchOmit := doJSON(t, handler, http.MethodPatch, "/api/v1/radicals/"+radA.ID, `{"japaneseName": "ひへん"}`)
	if patchOmit.Code != http.StatusOK {
		t.Fatalf("PATCH omit status = %d, want 200; body=%s", patchOmit.Code, patchOmit.Body.String())
	}
	var afterOmit radicals.RadicalDetailDTO
	_ = json.Unmarshal(patchOmit.Body.Bytes(), &afterOmit)
	if afterOmit.JapaneseName != "ひへん" {
		t.Errorf("japaneseName = %q, want ひへん", afterOmit.JapaneseName)
	}
	if afterOmit.Character == nil || *afterOmit.Character != "火" {
		t.Errorf("omitted character should remain 火, got %v", afterOmit.Character)
	}
	if afterOmit.KangxiNumber == nil || *afterOmit.KangxiNumber != 86 {
		t.Errorf("omitted kangxiNumber should remain 86, got %v", afterOmit.KangxiNumber)
	}
	if afterOmit.OriginKanji == nil || afterOmit.OriginKanji.ID != kanjiPubID {
		t.Errorf("omitted originKanji should remain %q, got %+v", kanjiPubID, afterOmit.OriginKanji)
	}
	if !slices.Equal(afterOmit.Positions, []string{"hen", "standalone"}) {
		t.Errorf("omitted positions should remain [hen standalone], got %v", afterOmit.Positions)
	}
	if len(afterOmit.Translations) != 2 || len(afterOmit.Tags) != 1 {
		t.Errorf("omitted translations/tags changed unexpectedly: tr=%+v tags=%+v", afterOmit.Translations, afterOmit.Tags)
	}

	// 5. PATCH explicit null clears nullable fields (character, kangxiNumber, originKanjiId) and atomic replace of nested collections.
	patchNull := doJSON(t, handler, http.MethodPatch, "/api/v1/radicals/"+radA.ID, `{
		"character": null,
		"kangxiNumber": null,
		"originKanjiId": null,
		"positions": ["ashi"],
		"translations": {
			"en": {"name": "Flame", "mnemonic": "Bright flame"}
		},
		"tags": []
	}`)
	if patchNull.Code != http.StatusOK {
		t.Fatalf("PATCH null-clear status = %d, want 200; body=%s", patchNull.Code, patchNull.Body.String())
	}
	var afterNull radicals.RadicalDetailDTO
	_ = json.Unmarshal(patchNull.Body.Bytes(), &afterNull)
	if afterNull.Character != nil || afterNull.KangxiNumber != nil || afterNull.OriginKanji != nil {
		t.Errorf("expected null-cleared scalar/origin fields, got char=%v kangxi=%v origin=%+v", afterNull.Character, afterNull.KangxiNumber, afterNull.OriginKanji)
	}
	if !slices.Equal(afterNull.Positions, []string{"ashi"}) {
		t.Errorf("replaced positions = %v, want [ashi]", afterNull.Positions)
	}
	if len(afterNull.Translations) != 1 || afterNull.Translations["en"].Name != "Flame" {
		t.Errorf("replaced translations = %+v, want en=Flame only", afterNull.Translations)
	}
	if len(afterNull.Tags) != 0 {
		t.Errorf("replaced tags = %+v, want empty", afterNull.Tags)
	}
	if !strings.Contains(patchNull.Body.String(), `"tags":[]`) {
		t.Errorf("expected non-null empty tags array, got %s", patchNull.Body.String())
	}

	// 6. PATCH explicit null on canonicalRadicalId clears variant link on C so B can be deleted or unlinked cleanly.
	clearCanon := doJSON(t, handler, http.MethodPatch, "/api/v1/radicals/"+radC.ID, `{"canonicalRadicalId": null}`)
	if clearCanon.Code != http.StatusOK {
		t.Fatalf("PATCH clear canonicalRadicalId status = %d, want 200; body=%s", clearCanon.Code, clearCanon.Body.String())
	}
	var afterClearC radicals.RadicalDetailDTO
	_ = json.Unmarshal(clearCanon.Body.Bytes(), &afterClearC)
	if afterClearC.CanonicalRadicalID != nil {
		t.Errorf("expected canonicalRadicalId cleared to nil, got %v", afterClearC.CanonicalRadicalID)
	}

	// 7. PATCH explicit null on non-nullable fields (slug, strokeCount, translations) -> 422.
	nullNonNull := doJSON(t, handler, http.MethodPatch, "/api/v1/radicals/"+radA.ID, `{"slug": null, "strokeCount": null, "translations": null}`)
	if nullNonNull.Code != http.StatusUnprocessableEntity {
		t.Fatalf("PATCH null on non-nullable fields status = %d, want 422; body=%s", nullNonNull.Code, nullNonNull.Body.String())
	}
	env := decodeAPIError(t, nullNonNull)
	if env.Code != "validation.failed" || len(env.Issues) < 3 {
		t.Errorf("expected >=3 validation issues, got %+v", env)
	}
}

func TestRadicalsCursorPaginationAndNoIntegerIDLeak(t *testing.T) {
	handler, _ := newRadicalsTestServer(t)

	// Create 5 radicals.
	slugs := []string{"rad-one", "rad-two", "rad-three", "rad-four", "rad-five"}
	createdIDs := make([]string, 0, len(slugs))
	for i, slug := range slugs {
		body := fmt.Sprintf(`{
			"slug": %q,
			"strokeCount": %d,
			"translations": {"en": {"name": "Radical %d"}}
		}`, slug, i+1, i+1)
		rec := doJSON(t, handler, http.MethodPost, "/api/v1/radicals", body)
		if rec.Code != http.StatusCreated {
			t.Fatalf("POST %s status = %d; body=%s", slug, rec.Code, rec.Body.String())
		}
		var detail radicals.RadicalDetailDTO
		_ = json.Unmarshal(rec.Body.Bytes(), &detail)
		createdIDs = append(createdIDs, detail.ID)
	}

	var collected []string
	cursor := ""
	pages := 0
	for {
		pages++
		if pages > 10 {
			t.Fatal("pagination loop did not terminate")
		}
		url := "/api/v1/radicals?limit=2"
		if cursor != "" {
			url += "&cursor=" + cursor
		}
		rec := doJSON(t, handler, http.MethodGet, url, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("GET page %d status = %d; body=%s", pages, rec.Code, rec.Body.String())
		}

		// Verify raw JSON never exposes an internal integer ID field.
		var rawObj map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &rawObj); err != nil {
			t.Fatalf("unmarshal raw page: %v", err)
		}
		rawItems := rawObj["items"].([]any)
		for _, rawIt := range rawItems {
			m := rawIt.(map[string]any)
			idVal, ok := m["id"].(string)
			if !ok || !publicid.IsValid(idVal) {
				t.Fatalf("expected string public_id, got %#v", m["id"])
			}
			if _, hasInternal := m["internalId"]; hasInternal {
				t.Fatalf("unexpected internalId field in response")
			}
		}

		var page radicals.RadicalListDTO
		_ = json.Unmarshal(rec.Body.Bytes(), &page)
		if page.Total != 5 {
			t.Fatalf("page %d total = %d, want 5", pages, page.Total)
		}
		for _, item := range page.Items {
			collected = append(collected, item.ID)
		}

		if page.NextCursor == "" {
			break
		}

		// Verify opaque v3 cursor encodes public_id (not raw integer id).
		decoded, err := base64.RawURLEncoding.Strict().DecodeString(page.NextCursor)
		if err != nil {
			t.Fatalf("cursor not valid raw base64url: %v", err)
		}
		lastItem := page.Items[len(page.Items)-1]
		wantDecoded := fmt.Sprintf("v3|kangxi|asc|||%d|%s", lastItem.StrokeCount, lastItem.ID)
		if string(decoded) != wantDecoded {
			t.Fatalf("decoded cursor = %q, want %q", string(decoded), wantDecoded)
		}
		cursor = page.NextCursor
	}

	if pages != 3 {
		t.Errorf("expected 3 pages for 5 items at limit=2, got %d", pages)
	}
	if !slices.Equal(collected, createdIDs) {
		t.Errorf("paginated IDs (default kangxi/strokes order) = %v, want %v", collected, createdIDs)
	}

	// Verify explicit sort=id paginates in ascending public_id order and order=desc reverses it.
	sortedByPubID := slices.Clone(createdIDs)
	slices.Sort(sortedByPubID)
	var idCollected []string
	cursor = ""
	for range 10 {
		u := "/api/v1/radicals?sort=id&limit=2"
		if cursor != "" {
			u += "&cursor=" + cursor
		}
		rec := doJSON(t, handler, http.MethodGet, u, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("GET sort=id status = %d; body=%s", rec.Code, rec.Body.String())
		}
		var page radicals.RadicalListDTO
		_ = json.Unmarshal(rec.Body.Bytes(), &page)
		for _, it := range page.Items {
			idCollected = append(idCollected, it.ID)
		}
		if page.NextCursor == "" {
			break
		}
		decoded, _ := base64.RawURLEncoding.Strict().DecodeString(page.NextCursor)
		lastItem := page.Items[len(page.Items)-1]
		if string(decoded) != "v3|id|asc||||"+lastItem.ID {
			t.Fatalf("decoded id cursor = %q, want %q", string(decoded), "v3|id|asc||||"+lastItem.ID)
		}
		cursor = page.NextCursor
	}
	if !slices.Equal(idCollected, sortedByPubID) {
		t.Errorf("sort=id paginated IDs = %v, want %v", idCollected, sortedByPubID)
	}

	// Verify explicit sort=id&order=desc reverses public_id order across pages.
	wantDescByPubID := slices.Clone(sortedByPubID)
	slices.Reverse(wantDescByPubID)
	var idDescCollected []string
	var idDescCursors []string
	cursor = ""
	for range 10 {
		u := "/api/v1/radicals?sort=id&order=desc&limit=2"
		if cursor != "" {
			u += "&cursor=" + url.QueryEscape(cursor)
		}
		rec := doJSON(t, handler, http.MethodGet, u, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("GET sort=id&order=desc status = %d; body=%s", rec.Code, rec.Body.String())
		}
		var page radicals.RadicalListDTO
		_ = json.Unmarshal(rec.Body.Bytes(), &page)
		for _, it := range page.Items {
			idDescCollected = append(idDescCollected, it.ID)
		}
		if page.NextCursor == "" {
			break
		}
		decoded, _ := base64.RawURLEncoding.Strict().DecodeString(page.NextCursor)
		lastItem := page.Items[len(page.Items)-1]
		if string(decoded) != "v3|id|desc||||"+lastItem.ID {
			t.Fatalf("decoded id desc cursor = %q, want %q", string(decoded), "v3|id|desc||||"+lastItem.ID)
		}
		idDescCursors = append(idDescCursors, page.NextCursor)
		cursor = page.NextCursor
	}
	if !slices.Equal(idDescCollected, wantDescByPubID) {
		t.Errorf("sort=id&order=desc paginated IDs = %v, want %v", idDescCollected, wantDescByPubID)
	}

	// Passing order=desc cursor to order=asc must return 400 pagination.invalid_cursor.
	mismatchRec := doJSON(t, handler, http.MethodGet, "/api/v1/radicals?sort=id&order=asc&cursor="+url.QueryEscape(idDescCursors[0]), "")
	if mismatchRec.Code != http.StatusBadRequest {
		t.Fatalf("id order mismatch status = %d, want 400; body=%s", mismatchRec.Code, mismatchRec.Body.String())
	}
	if env := decodeAPIError(t, mismatchRec); env.Code != "pagination.invalid_cursor" {
		t.Fatalf("id order mismatch code = %q, want pagination.invalid_cursor", env.Code)
	}
}

func TestRadicalsConflictsValidationAndErrors(t *testing.T) {
	handler, database := newRadicalsTestServer(t)

	// Seed one radical to test 409 conflicts.
	rec1 := doJSON(t, handler, http.MethodPost, "/api/v1/radicals", `{
		"slug": "sun",
		"character": "日",
		"strokeCount": 4,
		"translations": {"en": {"name": "Sun"}}
	}`)
	if rec1.Code != http.StatusCreated {
		t.Fatalf("POST sun status = %d; body=%s", rec1.Code, rec1.Body.String())
	}
	var sun radicals.RadicalDetailDTO
	_ = json.Unmarshal(rec1.Body.Bytes(), &sun)

	rec2 := doJSON(t, handler, http.MethodPost, "/api/v1/radicals", `{
		"slug": "moon",
		"character": "月",
		"strokeCount": 4,
		"translations": {"en": {"name": "Moon"}}
	}`)
	if rec2.Code != http.StatusCreated {
		t.Fatalf("POST moon status = %d; body=%s", rec2.Code, rec2.Body.String())
	}
	var moon radicals.RadicalDetailDTO
	_ = json.Unmarshal(rec2.Body.Bytes(), &moon)

	// 1. 409 radical.slug_conflict on POST and PATCH.
	dupSlug := doJSON(t, handler, http.MethodPost, "/api/v1/radicals", `{
		"slug": "sun",
		"character": "曰",
		"strokeCount": 4,
		"translations": {"en": {"name": "Say"}}
	}`)
	if dupSlug.Code != http.StatusConflict {
		t.Fatalf("duplicate slug POST status = %d, want 409; body=%s", dupSlug.Code, dupSlug.Body.String())
	}
	if env := decodeAPIError(t, dupSlug); env.Code != "radical.slug_conflict" {
		t.Errorf("duplicate slug code = %q, want radical.slug_conflict", env.Code)
	}

	patchDupSlug := doJSON(t, handler, http.MethodPatch, "/api/v1/radicals/"+moon.ID, `{"slug": "sun"}`)
	if patchDupSlug.Code != http.StatusConflict {
		t.Fatalf("duplicate slug PATCH status = %d, want 409; body=%s", patchDupSlug.Code, patchDupSlug.Body.String())
	}
	if env := decodeAPIError(t, patchDupSlug); env.Code != "radical.slug_conflict" {
		t.Errorf("duplicate slug PATCH code = %q, want radical.slug_conflict", env.Code)
	}

	// 2. 409 radical.character_conflict on POST and PATCH.
	dupChar := doJSON(t, handler, http.MethodPost, "/api/v1/radicals", `{
		"slug": "sun-alt",
		"character": "日",
		"strokeCount": 4,
		"translations": {"en": {"name": "Sun alt"}}
	}`)
	if dupChar.Code != http.StatusConflict {
		t.Fatalf("duplicate char POST status = %d, want 409; body=%s", dupChar.Code, dupChar.Body.String())
	}
	if env := decodeAPIError(t, dupChar); env.Code != "radical.character_conflict" {
		t.Errorf("duplicate char code = %q, want radical.character_conflict", env.Code)
	}

	patchDupChar := doJSON(t, handler, http.MethodPatch, "/api/v1/radicals/"+moon.ID, `{"character": "日"}`)
	if patchDupChar.Code != http.StatusConflict {
		t.Fatalf("duplicate char PATCH status = %d, want 409; body=%s", patchDupChar.Code, patchDupChar.Body.String())
	}
	if env := decodeAPIError(t, patchDupChar); env.Code != "radical.character_conflict" {
		t.Errorf("duplicate char PATCH code = %q, want radical.character_conflict", env.Code)
	}

	// 3. 422 validation.failed with structured issues[].
	badCreate := doJSON(t, handler, http.MethodPost, "/api/v1/radicals", `{
		"slug": "Bad_Slug!",
		"character": "日月",
		"kangxiNumber": 215,
		"strokeCount": 33,
		"positions": ["invalid-pos"],
		"translations": {
			"fr": {"name": "Soleil"},
			"en": {"name": "   "}
		},
		"tags": [{"key": "   ", "value": "v"}]
	}`)
	if badCreate.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid POST status = %d, want 422; body=%s", badCreate.Code, badCreate.Body.String())
	}
	valEnv := decodeAPIError(t, badCreate)
	if valEnv.Code != "validation.failed" {
		t.Errorf("422 code = %q, want validation.failed", valEnv.Code)
	}
	issueByField := make(map[string]string, len(valEnv.Issues))
	for _, iss := range valEnv.Issues {
		issueByField[iss.Field] = iss.Code
	}
	for field, wantCode := range map[string]string{
		"slug":                 "radical.slug.invalid_format",
		"character":            "radical.character.must_be_single_rune",
		"kangxiNumber":         "radical.kangxi_number.out_of_range",
		"strokeCount":          "radical.stroke_count.out_of_range",
		"positions[0]":         "radical.position.invalid",
		"translations.en.name": "radical.translation.name_required",
		"translations.fr":      "radical.translation.invalid_locale",
		"tags[0].key":          "radical.tag.key_required",
	} {
		if got := issueByField[field]; got != wantCode {
			t.Errorf("issue[%q] = %q, want %q (all=%+v)", field, got, wantCode, valEnv.Issues)
		}
	}

	// Nonexistent canonicalRadicalId & originKanjiId -> 422 validation issues.
	badCanonRef := doJSON(t, handler, http.MethodPost, "/api/v1/radicals", `{
		"slug": "orphan-variant",
		"canonicalRadicalId": "AbCdEfGh12345678",
		"strokeCount": 2,
		"translations": {"en": {"name": "Orphan"}}
	}`)
	if badCanonRef.Code != http.StatusUnprocessableEntity {
		t.Fatalf("missing canonical ref status = %d, want 422; body=%s", badCanonRef.Code, badCanonRef.Body.String())
	}
	if env := decodeAPIError(t, badCanonRef); len(env.Issues) != 1 || env.Issues[0].Field != "canonicalRadicalId" || env.Issues[0].Code != "radical.canonical_not_found" {
		t.Errorf("unexpected missing canonical issue: %+v", env)
	}

	badOriginRef := doJSON(t, handler, http.MethodPost, "/api/v1/radicals", fmt.Sprintf(`{
		"slug": "bad-origin",
		"originKanjiId": %q,
		"strokeCount": 2,
		"translations": {"en": {"name": "Bad origin"}}
	}`, sun.ID)) // passing a radical ID as originKanjiId must fail with origin_kanji_not_found
	if badOriginRef.Code != http.StatusUnprocessableEntity {
		t.Fatalf("radical-as-originKanji status = %d, want 422; body=%s", badOriginRef.Code, badOriginRef.Body.String())
	}
	if env := decodeAPIError(t, badOriginRef); len(env.Issues) != 1 || env.Issues[0].Field != "originKanjiId" || env.Issues[0].Code != "radical.origin_kanji_not_found" {
		t.Errorf("unexpected bad originKanji issue: %+v", env)
	}

	// 4. 404 radical.not_found on GET, PATCH, DELETE (including kanji publicId).
	_, kanjiPubID := seedKanji(t, database, "山", 3, "")
	for _, missingID := range []string{"NotFound12345678", kanjiPubID} {
		getMissing := doJSON(t, handler, http.MethodGet, "/api/v1/radicals/"+missingID, "")
		if getMissing.Code != http.StatusNotFound {
			t.Fatalf("GET %s status = %d, want 404; body=%s", missingID, getMissing.Code, getMissing.Body.String())
		}
		if env := decodeAPIError(t, getMissing); env.Code != "radical.not_found" {
			t.Errorf("GET %s error code = %q, want radical.not_found", missingID, env.Code)
		}

		patchMissing := doJSON(t, handler, http.MethodPatch, "/api/v1/radicals/"+missingID, `{"japaneseName":"やま"}`)
		if patchMissing.Code != http.StatusNotFound {
			t.Fatalf("PATCH %s status = %d, want 404; body=%s", missingID, patchMissing.Code, patchMissing.Body.String())
		}
		if env := decodeAPIError(t, patchMissing); env.Code != "radical.not_found" {
			t.Errorf("PATCH %s error code = %q, want radical.not_found", missingID, env.Code)
		}

		delMissing := doJSON(t, handler, http.MethodDelete, "/api/v1/radicals/"+missingID, "")
		if delMissing.Code != http.StatusNotFound {
			t.Fatalf("DELETE %s status = %d, want 404; body=%s", missingID, delMissing.Code, delMissing.Body.String())
		}
		if env := decodeAPIError(t, delMissing); env.Code != "radical.not_found" {
			t.Errorf("DELETE %s error code = %q, want radical.not_found", missingID, env.Code)
		}
	}

	// 5. 400 pagination.invalid_cursor.
	for _, badCursor := range []string{"!!!not-base64!!!", base64.RawURLEncoding.EncodeToString([]byte("42")), base64.RawURLEncoding.EncodeToString([]byte("v1:123"))} {
		rec := doJSON(t, handler, http.MethodGet, "/api/v1/radicals?cursor="+badCursor, "")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("GET cursor=%q status = %d, want 400; body=%s", badCursor, rec.Code, rec.Body.String())
		}
		if env := decodeAPIError(t, rec); env.Code != "pagination.invalid_cursor" {
			t.Errorf("GET cursor=%q error code = %q, want pagination.invalid_cursor", badCursor, env.Code)
		}
	}

	// 6. 400 radical.invalid_id on GET, PATCH, DELETE.
	for _, badID := range []string{"123", "short", "bad!char$12345"} {
		for _, method := range []string{http.MethodGet, http.MethodPatch, http.MethodDelete} {
			body := ""
			if method == http.MethodPatch {
				body = `{}`
			}
			rec := doJSON(t, handler, method, "/api/v1/radicals/"+badID, body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("%s /api/v1/radicals/%s status = %d, want 400; body=%s", method, badID, rec.Code, rec.Body.String())
			}
			if env := decodeAPIError(t, rec); env.Code != "radical.invalid_id" {
				t.Errorf("%s /api/v1/radicals/%s code = %q, want radical.invalid_id", method, badID, env.Code)
			}
		}
	}
}

func TestRadicalsStructuredLogging(t *testing.T) {
	ctx := t.Context()
	dbPath := filepath.Join(t.TempDir(), "radicals_log_test.db")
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
	h := radicals.NewHandler(radicals.NewService(database, false), handlerLogger)
	srv, err := server.NewServer(server.Options{
		Health:        database,
		Logger:        slog.New(slog.DiscardHandler),
		Authenticator: radicalsTestAuthenticator{},
		RegisterAPI:   h.Register,
	})
	if err != nil {
		t.Fatalf("server.NewServer: %v", err)
	}

	parseLogs := func() []map[string]any {
		lines := strings.Split(strings.TrimSpace(logBuf.String()), "\n")
		out := make([]map[string]any, 0, len(lines))
		for _, line := range lines {
			if strings.TrimSpace(line) == "" {
				continue
			}
			var entry map[string]any
			if err := json.Unmarshal([]byte(line), &entry); err != nil {
				t.Fatalf("unmarshal log line %q: %v", line, err)
			}
			out = append(out, entry)
		}
		return out
	}

	// 1. POST creates radical -> INFO "radical created" with radical_id, slug, request_id.
	createRec := doJSON(t, srv, http.MethodPost, "/api/v1/radicals", `{
		"slug": "earth",
		"character": "土",
		"strokeCount": 3,
		"translations": {"en": {"name": "Earth"}}
	}`)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("POST earth status = %d; body=%s", createRec.Code, createRec.Body.String())
	}
	var created radicals.RadicalDetailDTO
	_ = json.Unmarshal(createRec.Body.Bytes(), &created)

	// 2. GET list & detail -> zero handler logs on success.
	if rec := doJSON(t, srv, http.MethodGet, "/api/v1/radicals", ""); rec.Code != http.StatusOK {
		t.Fatalf("GET list status = %d", rec.Code)
	}
	if rec := doJSON(t, srv, http.MethodGet, "/api/v1/radicals/"+created.ID, ""); rec.Code != http.StatusOK {
		t.Fatalf("GET detail status = %d", rec.Code)
	}

	// 3. PATCH -> INFO "radical updated" with radical_id, request_id.
	if rec := doJSON(t, srv, http.MethodPatch, "/api/v1/radicals/"+created.ID, `{"japaneseName":"つち"}`); rec.Code != http.StatusOK {
		t.Fatalf("PATCH status = %d; body=%s", rec.Code, rec.Body.String())
	}

	// 4. 422 rejection -> DEBUG "radical request rejected" with operation, code, status, issue_count, request_id.
	if rec := doJSON(t, srv, http.MethodPost, "/api/v1/radicals", `{"slug":"Bad_Slug","strokeCount":99,"translations":{}}`); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid POST status = %d", rec.Code)
	}

	// 5. 404 rejection -> DEBUG "radical request rejected" without issue_count.
	if rec := doJSON(t, srv, http.MethodGet, "/api/v1/radicals/NotFound12345678", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("GET missing status = %d", rec.Code)
	}

	// 6. DELETE -> INFO "radical deleted" with radical_id, request_id.
	if rec := doJSON(t, srv, http.MethodDelete, "/api/v1/radicals/"+created.ID, ""); rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE status = %d", rec.Code)
	}

	entries := parseLogs()
	if len(entries) != 5 {
		t.Fatalf("expected exactly 5 handler log entries (3 mutations + 2 rejections, 0 GET success), got %d: %+v", len(entries), entries)
	}

	if entries[0]["level"] != "INFO" || entries[0]["msg"] != "radical created" || entries[0]["radical_id"] != created.ID || entries[0]["slug"] != "earth" || entries[0]["request_id"] == "" {
		t.Errorf("unexpected create log: %+v", entries[0])
	}
	if entries[1]["level"] != "INFO" || entries[1]["msg"] != "radical updated" || entries[1]["radical_id"] != created.ID || entries[1]["request_id"] == "" {
		t.Errorf("unexpected update log: %+v", entries[1])
	}
	if entries[2]["level"] != "DEBUG" || entries[2]["msg"] != "radical request rejected" || entries[2]["operation"] != "createRadical" || entries[2]["code"] != "validation.failed" || entries[2]["status"] != float64(422) || entries[2]["issue_count"] != float64(3) || entries[2]["request_id"] == "" {
		t.Errorf("unexpected 422 rejection log: %+v", entries[2])
	}
	if _, hasIssueCount := entries[3]["issue_count"]; hasIssueCount || entries[3]["level"] != "DEBUG" || entries[3]["msg"] != "radical request rejected" || entries[3]["operation"] != "getRadical" || entries[3]["code"] != "radical.not_found" || entries[3]["status"] != float64(404) {
		t.Errorf("unexpected 404 rejection log: %+v", entries[3])
	}
	if entries[4]["level"] != "INFO" || entries[4]["msg"] != "radical deleted" || entries[4]["radical_id"] != created.ID || entries[4]["request_id"] == "" {
		t.Errorf("unexpected delete log: %+v", entries[4])
	}
}

func TestRadicalsUnicodeNFCNormalization(t *testing.T) {
	srv, _ := newRadicalsTestServer(t)

	// Send NFD decomposed Japanese kana ("さんす\u3099い") and verify NFC ("さんずい") is stored and searchable.
	body := `{
		"slug": "sanzui-nfc",
		"character": "氵",
		"strokeCount": 3,
		"japaneseName": "さんす\u3099い",
		"positions": ["hen"],
		"translations": {
			"en": {"name": "Water", "mnemonic": "Drops"},
			"de": {"name": "Wasser", "mnemonic": "Tropfen"}
		}
	}`
	rec := doJSON(t, srv, http.MethodPost, "/api/v1/radicals", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST status = %d, want 201: %s", rec.Code, rec.Body.String())
	}

	var created radicals.RadicalDetailDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if created.JapaneseName != "さんずい" {
		t.Fatalf("JapaneseName = %q, want NFC %q", created.JapaneseName, "さんずい")
	}

	// Search using NFD query parameter -> matches NFC-stored row.
	qRec := doJSON(t, srv, http.MethodGet, "/api/v1/radicals?q="+url.QueryEscape("さんす\u3099い"), "")
	if qRec.Code != http.StatusOK {
		t.Fatalf("GET ?q= status = %d, want 200: %s", qRec.Code, qRec.Body.String())
	}
	var list radicals.RadicalListDTO
	if err := json.Unmarshal(qRec.Body.Bytes(), &list); err != nil {
		t.Fatalf("unmarshal list: %v", err)
	}
	if list.Total != 1 || len(list.Items) != 1 || list.Items[0].ID != created.ID {
		t.Fatalf("unexpected NFC search list: %+v", list)
	}
}

func TestRadicalsAuthzMatrix(t *testing.T) {
	srvPrivate, _ := newRadicalsTestServerWithPublicRead(t, false)
	if rec := doJSONWithToken(t, srvPrivate, http.MethodGet, "/api/v1/radicals", "", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("anon GET /radicals (public=false) = %d, want 401", rec.Code)
	}
	if rec := doJSONWithToken(t, srvPrivate, http.MethodGet, "/api/v1/radicals", "", "user-token"); rec.Code != http.StatusOK {
		t.Fatalf("user GET /radicals = %d, want 200", rec.Code)
	}

	body := `{
		"slug": "earth-authz",
		"character": "土",
		"strokeCount": 3,
		"japaneseName": "つち",
		"positions": ["hen"],
		"translations": {"en": {"name": "Earth"}}
	}`
	if rec := doJSONWithToken(t, srvPrivate, http.MethodPost, "/api/v1/radicals", body, "user-token"); rec.Code != http.StatusForbidden {
		t.Fatalf("user POST /radicals = %d, want 403", rec.Code)
	}
	if rec := doJSONWithToken(t, srvPrivate, http.MethodPost, "/api/v1/radicals", body, "curator-token"); rec.Code != http.StatusCreated {
		t.Fatalf("curator POST /radicals = %d, want 201: %s", rec.Code, rec.Body.String())
	}

	srvPublic, _ := newRadicalsTestServerWithPublicRead(t, true)
	if rec := doJSONWithToken(t, srvPublic, http.MethodGet, "/api/v1/radicals", "", ""); rec.Code != http.StatusOK {
		t.Fatalf("anon GET /radicals (public=true) = %d, want 200", rec.Code)
	}
}

func TestRadicalsFTSSearchStructuredAndPagination(t *testing.T) {
	handler, _ := newRadicalsTestServer(t)

	createRad := func(body string) radicals.RadicalDetailDTO {
		t.Helper()
		rec := doJSON(t, handler, http.MethodPost, "/api/v1/radicals", body)
		if rec.Code != http.StatusCreated {
			t.Fatalf("POST radical status = %d; body=%s", rec.Code, rec.Body.String())
		}
		var out radicals.RadicalDetailDTO
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return out
	}

	// Create radicals out of Kangxi order to verify default Kangxi sorting + FTS relevance tiers.
	rWater := createRad(`{
		"slug": "water",
		"character": "水",
		"kangxiNumber": 85,
		"strokeCount": 4,
		"japaneseName": "みず",
		"positions": ["standalone", "ashi"],
		"translations": {
			"en": {"name": "Water", "mnemonic": "A flowing water stream."}
		},
		"tags": [{"key": "element", "value": "water"}]
	}`)
	rSanzui := createRad(fmt.Sprintf(`{
		"slug": "water-left",
		"character": "氵",
		"canonicalRadicalId": %q,
		"strokeCount": 3,
		"japaneseName": "さんずい",
		"positions": ["hen"],
		"translations": {
			"en": {"name": "Three-drop water", "mnemonic": "Water drops along the left side."}
		},
		"tags": [{"key": "variant", "value": "water"}]
	}`, rWater.ID))
	rPerson := createRad(`{
		"slug": "person",
		"character": "人",
		"kangxiNumber": 9,
		"strokeCount": 2,
		"japaneseName": "ひと",
		"positions": ["standalone"],
		"translations": {
			"en": {"name": "Person", "mnemonic": "A walking person."}
		}
	}`)
	rWaterDrop := createRad(`{
		"slug": "waterdrop",
		"strokeCount": 5,
		"japaneseName": "みずたま",
		"positions": ["hen"],
		"translations": {
			"en": {"name": "Waterdrop", "mnemonic": "Tiny drop."}
		}
	}`)
	rIce := createRad(`{
		"slug": "ice",
		"character": "氷",
		"kangxiNumber": 15,
		"strokeCount": 5,
		"japaneseName": "こおり",
		"positions": ["hen"],
		"translations": {
			"en": {"name": "Ice", "mnemonic": "Frozen water crystals."}
		}
	}`)

	extractSlugs := func(items []radicals.RadicalListItemDTO) []string {
		out := make([]string, len(items))
		for i, it := range items {
			out[i] = it.Slug
		}
		return out
	}

	// 1. Default Kangxi sort (no q, no sort): Kangxi 9 (person), 15 (ice), 85 (water), then NULLs by strokes (water-left=3, waterdrop=5).
	browseRec := doJSON(t, handler, http.MethodGet, "/api/v1/radicals", "")
	if browseRec.Code != http.StatusOK {
		t.Fatalf("browse GET status = %d; body=%s", browseRec.Code, browseRec.Body.String())
	}
	var browseList radicals.RadicalListDTO
	_ = json.Unmarshal(browseRec.Body.Bytes(), &browseList)
	wantBrowse := []string{"person", "ice", "water", "water-left", "waterdrop"}
	if got := extractSlugs(browseList.Items); !slices.Equal(got, wantBrowse) {
		t.Fatalf("default kangxi browse order = %v, want %v", got, wantBrowse)
	}

	// Explicit ?sort=relevance without FTS falls back cleanly to kangxi.
	relBrowseRec := doJSON(t, handler, http.MethodGet, "/api/v1/radicals?sort=relevance", "")
	var relBrowse radicals.RadicalListDTO
	_ = json.Unmarshal(relBrowseRec.Body.Bytes(), &relBrowse)
	if got := extractSlugs(relBrowse.Items); !slices.Equal(got, wantBrowse) {
		t.Fatalf("sort=relevance without q order = %v, want %v", got, wantBrowse)
	}

	// 2. Romaji, ja:, pos:, kangxi:, and structured queries.
	for _, tc := range []struct {
		query string
		want  []string
	}{
		{"sanzui", []string{"water-left"}},
		{"ja:さんずい", []string{"water-left"}},
		{"ja:sanzui", []string{"water-left"}},
		{"pos:hen", []string{"ice", "water-left", "waterdrop"}},
		{"kangxi:85", []string{"water"}},
		{"pos:hen strokes:3", []string{"water-left"}},
	} {
		rec := doJSON(t, handler, http.MethodGet, "/api/v1/radicals?q="+url.QueryEscape(tc.query), "")
		if rec.Code != http.StatusOK {
			t.Fatalf("q=%q status = %d; body=%s", tc.query, rec.Code, rec.Body.String())
		}
		var list radicals.RadicalListDTO
		_ = json.Unmarshal(rec.Body.Bytes(), &list)
		if got := extractSlugs(list.Items); !slices.Equal(got, tc.want) {
			t.Fatalf("q=%q got %v, want %v", tc.query, got, tc.want)
		}
	}

	// 3. Foreign prefix suppression & filter intersection conflicts -> 200 empty.
	for _, target := range []string{
		"/api/v1/radicals?q=" + url.QueryEscape("on:ichi"),
		"/api/v1/radicals?q=" + url.QueryEscape("jlpt:n5"),
		"/api/v1/radicals?kangxiNumber=9&q=" + url.QueryEscape("kangxi:85"),
		"/api/v1/radicals?strokes=4&q=" + url.QueryEscape("strokes:3"),
		"/api/v1/radicals?position=ashi&q=" + url.QueryEscape("pos:hen"),
	} {
		rec := doJSON(t, handler, http.MethodGet, target, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d, want 200; body=%s", target, rec.Code, rec.Body.String())
		}
		var list radicals.RadicalListDTO
		_ = json.Unmarshal(rec.Body.Bytes(), &list)
		if list.Total != 0 || len(list.Items) != 0 {
			t.Fatalf("%s expected empty result, got %+v", target, list)
		}
	}

	// 4. Relevance tiers + multi-page cursor pagination for q=water:
	// - water: exact slug/name "water" (tier 1)
	// - water-left: prefix slug "water-left" (tier 2, strokes 3)
	// - waterdrop: prefix slug/name "waterdrop" (tier 2, strokes 5)
	// - ice: mnemonic "Frozen water crystals." (tier 3)
	wantWaterRel := []string{"water", "water-left", "waterdrop", "ice"}
	var pagedWater []string
	var relCursors []string
	cursor := ""
	for page := range 5 {
		u := "/api/v1/radicals?q=water&limit=2"
		if cursor != "" {
			u += "&cursor=" + url.QueryEscape(cursor)
		}
		rec := doJSON(t, handler, http.MethodGet, u, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("q=water page %d status = %d; body=%s", page, rec.Code, rec.Body.String())
		}
		var res radicals.RadicalListDTO
		_ = json.Unmarshal(rec.Body.Bytes(), &res)
		if res.Total != len(wantWaterRel) {
			t.Fatalf("q=water page %d total = %d, want %d", page, res.Total, len(wantWaterRel))
		}
		for _, it := range res.Items {
			pagedWater = append(pagedWater, it.Slug)
		}
		if res.NextCursor == "" {
			break
		}
		rawCur, err := base64.RawURLEncoding.Strict().DecodeString(res.NextCursor)
		if err != nil {
			t.Fatalf("decode radical cursor: %v", err)
		}
		parts := strings.Split(string(rawCur), "|")
		if len(parts) != 7 || parts[0] != "v3" || parts[1] != "relevance" || parts[2] != "" || parts[3] == "" || parts[5] == "" || !publicid.IsValid(parts[6]) {
			t.Fatalf("unexpected v3 relevance cursor: %q", string(rawCur))
		}
		relCursors = append(relCursors, res.NextCursor)
		cursor = res.NextCursor
	}
	if !slices.Equal(pagedWater, wantWaterRel) {
		t.Fatalf("q=water relevance paged = %v, want %v", pagedWater, wantWaterRel)
	}

	// Relevance ignores order=desc (always best-first) and accepts relevance cursors.
	relDescRec := doJSON(t, handler, http.MethodGet, "/api/v1/radicals?q=water&sort=relevance&order=desc&limit=2&cursor="+url.QueryEscape(relCursors[0]), "")
	if relDescRec.Code != http.StatusOK {
		t.Fatalf("q=water relevance order=desc status = %d; body=%s", relDescRec.Code, relDescRec.Body.String())
	}
	var relDescList radicals.RadicalListDTO
	_ = json.Unmarshal(relDescRec.Body.Bytes(), &relDescList)
	if got := extractSlugs(relDescList.Items); !slices.Equal(got, wantWaterRel[2:4]) {
		t.Fatalf("q=water relevance order=desc page 2 = %v, want %v", got, wantWaterRel[2:4])
	}

	// Exact character match ranks tier 0.
	charRec := doJSON(t, handler, http.MethodGet, "/api/v1/radicals?q="+url.QueryEscape("氵"), "")
	var charList radicals.RadicalListDTO
	_ = json.Unmarshal(charRec.Body.Bytes(), &charList)
	if len(charList.Items) != 1 || charList.Items[0].ID != rSanzui.ID {
		t.Fatalf("exact char search got %+v, want %s", charList.Items, rSanzui.ID)
	}

	// 5. Multi-page pagination for kangxi, strokes, and id in both asc and desc (browse + FTS),
	// verifying NULLs-last placement for kangxi_number and deterministic tie-breaking.
	collectPaged := func(baseURL string) ([]radicals.RadicalListItemDTO, []string) {
		var items []radicals.RadicalListItemDTO
		var cursors []string
		seen := map[string]bool{}
		cur := ""
		for range 10 {
			u := baseURL + "&limit=2"
			if cur != "" {
				u += "&cursor=" + url.QueryEscape(cur)
			}
			rec := doJSON(t, handler, http.MethodGet, u, "")
			if rec.Code != http.StatusOK {
				t.Fatalf("%s status = %d; body=%s", u, rec.Code, rec.Body.String())
			}
			var res radicals.RadicalListDTO
			_ = json.Unmarshal(rec.Body.Bytes(), &res)
			for _, it := range res.Items {
				if seen[it.ID] {
					t.Fatalf("%s duplicate item %s", baseURL, it.ID)
				}
				seen[it.ID] = true
				items = append(items, it)
			}
			if res.NextCursor == "" {
				break
			}
			cursors = append(cursors, res.NextCursor)
			cur = res.NextCursor
		}
		return items, cursors
	}

	// Browse kangxi asc (default & explicit): #9(person), #15(ice), #85(water), then NULLs by strokes ASC (water-left=3, waterdrop=5).
	kangxiDefaultItems, kangxiAscCursors := collectPaged("/api/v1/radicals?sort=kangxi")
	kangxiAscItems, _ := collectPaged("/api/v1/radicals?sort=kangxi&order=asc")
	kangxiDescItems, kangxiDescCursors := collectPaged("/api/v1/radicals?sort=kangxi&order=desc")
	if got := extractSlugs(kangxiDefaultItems); !slices.Equal(got, wantBrowse) {
		t.Fatalf("sort=kangxi default = %v, want %v", got, wantBrowse)
	}
	if !slices.Equal(extractSlugs(kangxiDefaultItems), extractSlugs(kangxiAscItems)) {
		t.Fatalf("sort=kangxi default != order=asc")
	}
	// Browse kangxi desc: #85(water), #15(ice), #9(person), then NULLs STILL LAST by strokes ASC (water-left=3, waterdrop=5).
	wantKangxiDesc := []string{"water", "ice", "person", "water-left", "waterdrop"}
	if got := extractSlugs(kangxiDescItems); !slices.Equal(got, wantKangxiDesc) {
		t.Fatalf("sort=kangxi&order=desc = %v, want %v", got, wantKangxiDesc)
	}

	// Browse strokes asc vs desc (with 5-stroke tie between waterdrop & ice broken by public_id ASC).
	strokesAscItems, strokesAscCursors := collectPaged("/api/v1/radicals?sort=strokes")
	strokesDescItems, strokesDescCursors := collectPaged("/api/v1/radicals?sort=strokes&order=desc")
	if got := extractSlugs(strokesAscItems); len(got) != 5 || got[0] != "person" || got[1] != "water-left" || got[2] != "water" {
		t.Fatalf("sort=strokes asc = %v, want [person water-left water ...]", got)
	}
	if strokesAscItems[3].StrokeCount != 5 || strokesAscItems[4].StrokeCount != 5 || strokesAscItems[3].ID >= strokesAscItems[4].ID {
		t.Fatalf("sort=strokes asc 5-stroke tie unexpected: %+v", strokesAscItems[3:])
	}
	if len(strokesDescItems) != 5 ||
		strokesDescItems[0].StrokeCount != 5 || strokesDescItems[1].StrokeCount != 5 ||
		strokesDescItems[2].Slug != "water" || strokesDescItems[3].Slug != "water-left" || strokesDescItems[4].Slug != "person" {
		t.Fatalf("sort=strokes&order=desc = %v, want [5-stroke, 5-stroke, water, water-left, person]", extractSlugs(strokesDescItems))
	}
	if strokesDescItems[0].ID >= strokesDescItems[1].ID {
		t.Fatalf("sort=strokes&order=desc 5-stroke tie expected public_id ASC: %q >= %q", strokesDescItems[0].ID, strokesDescItems[1].ID)
	}

	// FTS search with sort=strokes&order=desc (limit=2): waterdrop/ice (5, tied by public_id ASC), water (4), water-left (3).
	ftsStrokesDescItems, ftsStrokesDescCursors := collectPaged("/api/v1/radicals?q=water&sort=strokes&order=desc")
	if len(ftsStrokesDescItems) != 4 ||
		ftsStrokesDescItems[0].StrokeCount != 5 || ftsStrokesDescItems[1].StrokeCount != 5 ||
		ftsStrokesDescItems[2].Slug != "water" || ftsStrokesDescItems[3].Slug != "water-left" {
		t.Fatalf("q=water sort=strokes&order=desc = %v", extractSlugs(ftsStrokesDescItems))
	}
	if ftsStrokesDescItems[0].ID >= ftsStrokesDescItems[1].ID {
		t.Fatalf("q=water sort=strokes&order=desc tie expected public_id ASC: %q >= %q", ftsStrokesDescItems[0].ID, ftsStrokesDescItems[1].ID)
	}

	// FTS search with sort=kangxi&order=desc (limit=2): #85(water), #15(ice), then NULLs LAST (water-left=3, waterdrop=5).
	ftsKangxiDescItems, _ := collectPaged("/api/v1/radicals?q=water&sort=kangxi&order=desc")
	wantFTSKangxiDesc := []string{"water", "ice", "water-left", "waterdrop"}
	if got := extractSlugs(ftsKangxiDescItems); !slices.Equal(got, wantFTSKangxiDesc) {
		t.Fatalf("q=water sort=kangxi&order=desc = %v, want %v", got, wantFTSKangxiDesc)
	}

	// FTS search with sort=id&order=desc reverses sort=id&order=asc.
	ftsIDAscItems, _ := collectPaged("/api/v1/radicals?q=water&sort=id&order=asc")
	ftsIDDescItems, _ := collectPaged("/api/v1/radicals?q=water&sort=id&order=desc")
	wantFTSIDDesc := slices.Clone(extractSlugs(ftsIDAscItems))
	slices.Reverse(wantFTSIDDesc)
	if got := extractSlugs(ftsIDDescItems); !slices.Equal(got, wantFTSIDDesc) {
		t.Fatalf("q=water sort=id&order=desc = %v, want %v", got, wantFTSIDDesc)
	}

	// Invalid order query parameter is rejected with 422.
	badOrderRec := doJSON(t, handler, http.MethodGet, "/api/v1/radicals?sort=kangxi&order=sideways", "")
	if badOrderRec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid order status = %d, want 422; body=%s", badOrderRec.Code, badOrderRec.Body.String())
	}

	// 6. Malformed & sort/order-mismatched cursors return 400 pagination.invalid_cursor.
	badCursorCases := []struct {
		target string
		cursor string
	}{
		{"/api/v1/radicals?q=water", base64.RawURLEncoding.EncodeToString([]byte("v2|relevance|1|85|4|" + rWater.ID))},
		{"/api/v1/radicals?q=water", base64.RawURLEncoding.EncodeToString([]byte("v3|relevance||9|85|4|" + rWater.ID))},
		{"/api/v1/radicals?q=water", base64.RawURLEncoding.EncodeToString([]byte("v3|relevance|asc|1|85|4|" + rWater.ID))},
		{"/api/v1/radicals?q=water&sort=kangxi", base64.RawURLEncoding.EncodeToString([]byte("v3|kangxi|asc|1|85|4|" + rWater.ID))},
		{"/api/v1/radicals?q=water&sort=strokes", base64.RawURLEncoding.EncodeToString([]byte("v3|strokes|asc||4|99|" + rWater.ID))},
		{"/api/v1/radicals?q=water&sort=kangxi", relCursors[0]},
		{"/api/v1/radicals?sort=kangxi&order=desc", kangxiAscCursors[0]},
		{"/api/v1/radicals?sort=kangxi&order=asc", kangxiDescCursors[0]},
		{"/api/v1/radicals?sort=strokes&order=desc", strokesAscCursors[0]},
		{"/api/v1/radicals?sort=strokes&order=asc", strokesDescCursors[0]},
		{"/api/v1/radicals?q=water&sort=strokes&order=asc", ftsStrokesDescCursors[0]},
	}
	for i, tc := range badCursorCases {
		target := tc.target + "&cursor=" + url.QueryEscape(tc.cursor)
		rec := doJSON(t, handler, http.MethodGet, target, "")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("bad cursor[%d] (%s) status = %d, want 400; body=%s", i, target, rec.Code, rec.Body.String())
		}
		if env := decodeAPIError(t, rec); env.Code != "pagination.invalid_cursor" {
			t.Fatalf("bad cursor[%d] (%s) code = %q, want pagination.invalid_cursor", i, target, env.Code)
		}
	}

	// 7. Patch & Delete update radicals_fts atomically.
	patchRec := doJSON(t, handler, http.MethodPatch, "/api/v1/radicals/"+rIce.ID, `{
		"japaneseName": "ひょう",
		"translations": {"en": {"name": "Glacier", "mnemonic": "Solid glacial ice."}}
	}`)
	if patchRec.Code != http.StatusOK {
		t.Fatalf("PATCH ice status = %d; body=%s", patchRec.Code, patchRec.Body.String())
	}
	afterPatchWater := doJSON(t, handler, http.MethodGet, "/api/v1/radicals?q=water", "")
	var afterPatchWaterList radicals.RadicalListDTO
	_ = json.Unmarshal(afterPatchWater.Body.Bytes(), &afterPatchWaterList)
	if slices.Contains(extractSlugs(afterPatchWaterList.Items), "ice") {
		t.Fatalf("patched ice should no longer match q=water: %v", extractSlugs(afterPatchWaterList.Items))
	}
	afterPatchHyou := doJSON(t, handler, http.MethodGet, "/api/v1/radicals?q=hyou", "")
	var hyouList radicals.RadicalListDTO
	_ = json.Unmarshal(afterPatchHyou.Body.Bytes(), &hyouList)
	if got := extractSlugs(hyouList.Items); !slices.Equal(got, []string{"ice"}) {
		t.Fatalf("patched ice q=hyou got %v, want [ice]", got)
	}

	delRec := doJSON(t, handler, http.MethodDelete, "/api/v1/radicals/"+rIce.ID, "")
	if delRec.Code != http.StatusNoContent {
		t.Fatalf("DELETE ice status = %d", delRec.Code)
	}
	afterDel := doJSON(t, handler, http.MethodGet, "/api/v1/radicals?q=glacier", "")
	var afterDelList radicals.RadicalListDTO
	_ = json.Unmarshal(afterDel.Body.Bytes(), &afterDelList)
	if afterDelList.Total != 0 || len(afterDelList.Items) != 0 {
		t.Fatalf("deleted ice still returned in search: %+v", afterDelList)
	}
	_ = rPerson
	_ = rWaterDrop
}

func TestRadicalsRichTextSecurityAndAutoWrap(t *testing.T) {
	handler, _ := newRadicalsTestServer(t)

	// Plain-string auto-wrap returns canonical RichDoc v1.
	createRec := doJSON(t, handler, http.MethodPost, "/api/v1/radicals", `{
		"slug": "rt-peak",
		"character": "山",
		"strokeCount": 3,
		"translations": {"en": {"name": "Mountain", "mnemonic": "Three tall peaks."}}
	}`)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("POST /api/v1/radicals = %d; body=%s", createRec.Code, createRec.Body.String())
	}
	var created radicals.RadicalDetailDTO
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("unmarshal created radical: %v", err)
	}
	if richtext.PlainText(created.Translations["en"].Mnemonic.ToDocument()) != "Three tall peaks." {
		t.Fatalf("expected auto-wrapped RichDoc v1 mnemonic, got %+v", created.Translations["en"].Mnemonic)
	}

	// Negative security / limit checks return 422 with exact richtext.* codes.
	badCases := []struct {
		name     string
		mnemonic string
		wantCode string
	}{
		{"javascript_url", `{"type":"doc","version":1,"content":[{"type":"paragraph","content":[{"type":"text","text":"bad","marks":[{"type":"link","attrs":{"href":"javascript:alert(1)"}}]}]}]}`, "richtext.invalid_url"},
		{"protocol_relative_url", `{"type":"doc","version":1,"content":[{"type":"paragraph","content":[{"type":"text","text":"bad","marks":[{"type":"link","attrs":{"href":"//evil.com"}}]}]}]}`, "richtext.invalid_url"},
		{"bidi_override", `"abc\u202edef"`, "richtext.control_char_disallowed"},
		{"unknown_node", `{"type":"doc","version":1,"content":[{"type":"script"}]}`, "richtext.unsupported_node"},
		{"unknown_mark", `{"type":"doc","version":1,"content":[{"type":"paragraph","content":[{"type":"text","text":"x","marks":[{"type":"blink"}]}]}]}`, "richtext.unsupported_mark"},
		{"unknown_attr", `{"type":"doc","version":1,"content":[{"type":"paragraph","attrs":{"style":"color:red"},"content":[{"type":"text","text":"x"}]}]}`, "richtext.invalid_attrs"},
		{"visible_rune_cap", `"` + strings.Repeat("a", 4001) + `"`, "richtext.too_long"},
		{"raw_byte_ceiling", `"` + strings.Repeat("a", 65537) + `"`, "richtext.payload_too_large"},
	}
	for _, tc := range badCases {
		t.Run(tc.name, func(t *testing.T) {
			rec := doJSON(t, handler, http.MethodPatch, "/api/v1/radicals/"+created.ID,
				`{"translations":{"en":{"name":"Mountain","mnemonic":`+tc.mnemonic+`}}}`)
			if rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("%s status = %d body = %s, want 422", tc.name, rec.Code, rec.Body.String())
			}
			var errResp struct {
				Issues []struct {
					Field string `json:"field"`
					Code  string `json:"code"`
				} `json:"issues"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &errResp); err != nil {
				t.Fatalf("%s unmarshal error body: %v (body=%s)", tc.name, err, rec.Body.String())
			}
			found := false
			for _, iss := range errResp.Issues {
				if iss.Field == "translations.en.mnemonic" && iss.Code == tc.wantCode {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("%s issues = %+v, want field=%q code=%q", tc.name, errResp.Issues, "translations.en.mnemonic", tc.wantCode)
			}
		})
	}

	// Authz must run before RichDoc validation: unauthenticated -> 401, non-curator -> 403 (never 422).
	invalidRichBody := `{"slug":"rt-authz","character":"川","strokeCount":3,"translations":{"en":{"name":"River","mnemonic":{"type":"doc","version":1,"content":[{"type":"paragraph","content":[{"type":"text","text":"bad","marks":[{"type":"link","attrs":{"href":"javascript:alert(1)"}}]}]}]}}}}`
	if rec := doJSONWithToken(t, handler, http.MethodPost, "/api/v1/radicals", invalidRichBody, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated invalid RichDoc POST = %d, want 401; body=%s", rec.Code, rec.Body.String())
	}
	if rec := doJSONWithToken(t, handler, http.MethodPost, "/api/v1/radicals", invalidRichBody, "user-token"); rec.Code != http.StatusForbidden {
		t.Fatalf("non-curator invalid RichDoc POST = %d, want 403; body=%s", rec.Code, rec.Body.String())
	}
	if rec := doJSONWithToken(t, handler, http.MethodPatch, "/api/v1/radicals/"+created.ID, invalidRichBody, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated invalid RichDoc PATCH = %d, want 401; body=%s", rec.Code, rec.Body.String())
	}
	if rec := doJSONWithToken(t, handler, http.MethodPatch, "/api/v1/radicals/"+created.ID, invalidRichBody, "user-token"); rec.Code != http.StatusForbidden {
		t.Fatalf("non-curator invalid RichDoc PATCH = %d, want 403; body=%s", rec.Code, rec.Body.String())
	}

	// PATCH null clears mnemonic cleanly.
	clearRec := doJSON(t, handler, http.MethodPatch, "/api/v1/radicals/"+created.ID,
		`{"translations":{"en":{"name":"Mountain","mnemonic":null}}}`)
	if clearRec.Code != http.StatusOK {
		t.Fatalf("PATCH null clear = %d; body=%s", clearRec.Code, clearRec.Body.String())
	}
	var cleared radicals.RadicalDetailDTO
	if err := json.Unmarshal(clearRec.Body.Bytes(), &cleared); err != nil {
		t.Fatalf("unmarshal cleared radical: %v", err)
	}
	if cleared.Translations["en"].Mnemonic.Doc != nil {
		t.Fatalf("expected cleared radical mnemonic nil, got %+v", cleared.Translations["en"].Mnemonic.Doc)
	}
}
