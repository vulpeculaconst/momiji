package vocab_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/kanji"
	"github.com/vulpeculaconst/momiji/internal/server"
	"github.com/vulpeculaconst/momiji/internal/vocab"
)

type staticAuth struct {
	principal authz.Principal
}

func (a staticAuth) Authenticate(_ context.Context, _ server.AuthCredentials) (authz.Principal, error) {
	return a.principal, nil
}

func newVocabTestServer(t *testing.T, publicRead bool, role authz.GlobalRole) (http.Handler, *db.DB) {
	t.Helper()
	ctx := t.Context()
	database, err := db.Open(ctx, filepath.Join(t.TempDir(), "vocab_api.db"))
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := database.Migrate(ctx); err != nil {
		t.Fatalf("db.Migrate: %v", err)
	}

	var authAdapter server.Authenticator
	if role != "" {
		uid, _ := db.NewUserID(1)
		p, pErr := authz.Authenticated(uid, "usrVocabTest0001", 1, "sesVocab01", "bearer", role, false)
		if pErr != nil {
			t.Fatalf("authz.Authenticated: %v", pErr)
		}
		authAdapter = staticAuth{principal: p}
	}

	vocabHandler := vocab.NewHandler(vocab.NewService(database, publicRead), nil)
	kanjiHandler := kanji.NewHandler(kanji.NewService(database, publicRead), nil)

	srv, err := server.NewServer(server.Options{
		Authenticator: authAdapter,
		RegisterAPI: func(api huma.API) {
			vocabHandler.Register(api)
			kanjiHandler.Register(api)
		},
	})
	if err != nil {
		t.Fatalf("server.NewServer: %v", err)
	}
	return srv, database
}

func doJSON(t *testing.T, h http.Handler, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	var req *http.Request
	if body != "" {
		req = httptest.NewRequest(method, target, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req = httptest.NewRequest(method, target, nil)
	}
	req.Header.Set("Authorization", "Bearer test-token")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestVocabCRUDFiltersAndKanjiCrossLinks(t *testing.T) {
	ctx := t.Context()
	srv, database := newVocabTestServer(t, true, authz.RoleCurator)

	// Seed kanji 食 so auto-linking vocab_kanji and UsedInVocabCount work.
	kEntry, err := database.WriteQueries().CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{
		PublicID: "kanEat0000000001", Kind: "kanji",
	})
	if err != nil {
		t.Fatalf("seed kanji entry: %v", err)
	}
	if _, err := database.WriteQueries().CreateKanji(ctx, sqlcgen.CreateKanjiParams{
		ID: kEntry.ID, Character: "食", StrokeCount: 9,
	}); err != nil {
		t.Fatalf("seed kanji: %v", err)
	}

	// POST create vocab (201 + Location + vendor-agnostic DTO with no jmdictEntSeq).
	createBody := `{
		"forms": [{"text": "食べる", "isPrimary": true, "isCommon": true}],
		"readings": [{"text": "たべる", "isPrimary": true, "isCommon": true}],
		"senses": [{"pos": ["v1", "vt"], "glosses": {"en": [{"text": "to eat"}], "de": [{"text": "essen"}]}}],
		"translations": {"en": {"meaningMnemonic": "eat food", "usageNote": "ichidan verb"}},
		"isCommon": true,
		"frequencyRank": 120,
		"jlptLevel": 5
	}`
	rec := doJSON(t, srv, http.MethodPost, "/api/v1/vocab", createBody)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /api/v1/vocab = %d, body=%s", rec.Code, rec.Body.String())
	}
	if loc := rec.Header().Get("Location"); !strings.HasPrefix(loc, "/api/v1/vocab/") {
		t.Fatalf("Location = %q", loc)
	}
	if strings.Contains(rec.Body.String(), "jmdict") {
		t.Fatalf("vocab DTO leaked vendor field: %s", rec.Body.String())
	}

	var created vocab.VocabDetailDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("unmarshal created vocab: %v", err)
	}
	if created.DisplayForm != "食べる" || created.PrimaryReading != "たべる" || created.UsuallyKana {
		t.Fatalf("unexpected created header: %+v", created)
	}
	if len(created.Kanji) != 1 || created.Kanji[0].Character != "食" || !created.Kanji[0].InPrimaryForm {
		t.Fatalf("expected 食 auto-linked, got %+v", created.Kanji)
	}

	// GET kanji detail exposes usedInVocabCount = 1.
	kRec := doJSON(t, srv, http.MethodGet, "/api/v1/kanji/kanEat0000000001", "")
	if kRec.Code != http.StatusOK {
		t.Fatalf("GET kanji = %d, body=%s", kRec.Code, kRec.Body.String())
	}
	var kDetail kanji.KanjiDetailDTO
	if err := json.Unmarshal(kRec.Body.Bytes(), &kDetail); err != nil {
		t.Fatalf("unmarshal kanji detail: %v", err)
	}
	if kDetail.UsedInVocabCount != 1 {
		t.Fatalf("UsedInVocabCount = %d, want 1", kDetail.UsedInVocabCount)
	}

	// Create kana-only vocab (forms omitted -> usuallyKana=true, displayForm=primaryReading).
	kanaBody := `{
		"readings": [{"text": "ありがとう", "isPrimary": true}],
		"senses": [{"pos": ["int"], "glosses": {"en": [{"text": "thank you"}]}}],
		"isCommon": true
	}`
	kCreate := doJSON(t, srv, http.MethodPost, "/api/v1/vocab", kanaBody)
	if kCreate.Code != http.StatusCreated {
		t.Fatalf("POST kana-only vocab = %d, body=%s", kCreate.Code, kCreate.Body.String())
	}
	var kanaVocab vocab.VocabDetailDTO
	_ = json.Unmarshal(kCreate.Body.Bytes(), &kanaVocab)
	if !kanaVocab.UsuallyKana || kanaVocab.DisplayForm != "ありがとう" {
		t.Fatalf("expected kana-only usuallyKana=true displayForm=ありがとう, got %+v", kanaVocab)
	}

	// Filter by pos=verb&jlpt=5&kanjiId=kanEat0000000001.
	listRec := doJSON(t, srv, http.MethodGet, "/api/v1/vocab?pos=verb&jlpt=5&kanjiId=kanEat0000000001&locale=de", "")
	if listRec.Code != http.StatusOK {
		t.Fatalf("GET filtered vocab = %d, body=%s", listRec.Code, listRec.Body.String())
	}
	var list vocab.VocabListDTO
	_ = json.Unmarshal(listRec.Body.Bytes(), &list)
	if list.Total != 1 || len(list.Items) != 1 || list.Items[0].ID != created.ID || list.Items[0].PrimaryGlosses[0] != "essen" {
		t.Fatalf("unexpected filtered vocab list: %+v", list)
	}

	// Malformed kanjiId -> 422; unknown valid kanjiId -> 200 [].
	if badRec := doJSON(t, srv, http.MethodGet, "/api/v1/vocab?kanjiId=bad!", ""); badRec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("malformed kanjiId status = %d, want 422", badRec.Code)
	}
	if missRec := doJSON(t, srv, http.MethodGet, "/api/v1/vocab?kanjiId=missingKanji0001", ""); missRec.Code != http.StatusOK {
		t.Fatalf("unknown kanjiId status = %d, want 200", missRec.Code)
	}

	// PATCH: clear nullable jlptLevel, reject explicit null on non-nullable isCommon.
	if nullRec := doJSON(t, srv, http.MethodPatch, "/api/v1/vocab/"+created.ID, `{"isCommon":null}`); nullRec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("PATCH isCommon:null status = %d, want 422 (body=%s)", nullRec.Code, nullRec.Body.String())
	}
	patchRec := doJSON(t, srv, http.MethodPatch, "/api/v1/vocab/"+created.ID, `{"jlptLevel":null,"frequencyRank":50}`)
	if patchRec.Code != http.StatusOK {
		t.Fatalf("PATCH clear jlptLevel = %d, body=%s", patchRec.Code, patchRec.Body.String())
	}
	var patched vocab.VocabDetailDTO
	_ = json.Unmarshal(patchRec.Body.Bytes(), &patched)
	if patched.JLPTLevel != nil || patched.FrequencyRank == nil || *patched.FrequencyRank != 50 {
		t.Fatalf("unexpected patched scalars: %+v", patched)
	}

	// Search by romaji hits 食べる.
	searchRec := doJSON(t, srv, http.MethodGet, "/api/v1/vocab?q=taberu", "")
	if searchRec.Code != http.StatusOK {
		t.Fatalf("GET search taberu = %d, body=%s", searchRec.Code, searchRec.Body.String())
	}
	var searchList vocab.VocabListDTO
	_ = json.Unmarshal(searchRec.Body.Bytes(), &searchList)
	if searchList.Total != 1 || searchList.Items[0].ID != created.ID {
		t.Fatalf("search taberu = %+v, want [%s]", searchList, created.ID)
	}

	// Reject vocab as a kanji component (integrity guard).
	badCompBody := `{"character":"飲","strokeCount":12,"components":[{"componentId":"` + created.ID + `","role":"component"}],"translations":{"en":{"meanings":[{"text":"drink"}]}}}`
	if compRec := doJSON(t, srv, http.MethodPost, "/api/v1/kanji", badCompBody); compRec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected vocab rejected as kanji component (422), got %d (%s)", compRec.Code, compRec.Body.String())
	}

	// DELETE 204 -> GET 404.
	if delRec := doJSON(t, srv, http.MethodDelete, "/api/v1/vocab/"+created.ID, ""); delRec.Code != http.StatusNoContent {
		t.Fatalf("DELETE vocab = %d, want 204", delRec.Code)
	}
	if getRec := doJSON(t, srv, http.MethodGet, "/api/v1/vocab/"+created.ID, ""); getRec.Code != http.StatusNotFound {
		t.Fatalf("GET deleted vocab = %d, want 404", getRec.Code)
	}
}
