package vocab_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/db/dbtest"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/kanji"
	"github.com/vulpeculaconst/momiji/internal/server"
	"github.com/vulpeculaconst/momiji/internal/vocab"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

type vocabTokenAuth struct{}

func (vocabTokenAuth) Authenticate(_ context.Context, creds server.AuthCredentials) (authz.Principal, error) {
	uid, _ := db.NewUserID(1)
	switch creds.Token {
	case "user-token":
		return authz.Authenticated(uid, "usrVocabUser0001", 1, "sesVocab01", "bearer", authz.RoleUser, false)
	case "curator-token":
		return authz.Authenticated(uid, "usrVocabCur00001", 2, "sesVocab02", "bearer", authz.RoleCurator, false)
	case "admin-token":
		return authz.Authenticated(uid, "usrVocabAdm00001", 3, "sesVocab03", "bearer", authz.RoleAdmin, false)
	case "pw-change-token":
		return authz.Authenticated(uid, "usrVocabPw000001", 4, "sesVocab04", "bearer", authz.RoleAdmin, true)
	default:
		return authz.Anonymous(), nil
	}
}

func newVocabTestServerWithPublicRead(t *testing.T, publicRead bool) (http.Handler, *db.DB) {
	t.Helper()
	database := dbtest.Open(t)

	vocabHandler := vocab.NewHandler(vocab.NewService(database, publicRead), nil)
	kanjiHandler := kanji.NewHandler(kanji.NewService(database, publicRead), nil)

	srv, err := server.NewServer(server.Options{
		Authenticator: vocabTokenAuth{},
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

func newVocabTestServer(t *testing.T, publicRead bool, _ authz.GlobalRole) (http.Handler, *db.DB) {
	t.Helper()
	return newVocabTestServerWithPublicRead(t, publicRead)
}

func doJSONWithToken(t *testing.T, h http.Handler, method, target, body, token string) *httptest.ResponseRecorder {
	t.Helper()
	var req *http.Request
	if body != "" {
		req = httptest.NewRequest(method, target, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req = httptest.NewRequest(method, target, nil)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func doJSON(t *testing.T, h http.Handler, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	return doJSONWithToken(t, h, method, target, body, "admin-token")
}

func TestVocabCRUDFiltersAndKanjiCrossLinks(t *testing.T) {
	t.Parallel()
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

func TestVocabAuthzNegativeAndAdminWrite(t *testing.T) {
	t.Parallel()
	validBody := `{
		"readings": [{"text": "テスト", "isPrimary": true}],
		"senses": [{"pos": ["n"], "glosses": {"en": [{"text": "test"}]}}]
	}`

	// publicLexiconRead=false: anonymous read, mustChangePassword, and admin write share one DB/server.
	srvPriv, _ := newVocabTestServerWithPublicRead(t, false)
	if rec := doJSONWithToken(t, srvPriv, http.MethodGet, "/api/v1/vocab", "", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("private anon list = %d, want 401", rec.Code)
	}
	if rec := doJSONWithToken(t, srvPriv, http.MethodGet, "/api/v1/vocab/vocMissing000001", "", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("private anon get = %d, want 401", rec.Code)
	}
	if rec := doJSONWithToken(t, srvPriv, http.MethodGet, "/api/v1/vocab", "", "pw-change-token"); rec.Code != http.StatusForbidden {
		t.Fatalf("pw-change list = %d, want 403", rec.Code)
	}
	if rec := doJSONWithToken(t, srvPriv, http.MethodPost, "/api/v1/vocab", validBody, "pw-change-token"); rec.Code != http.StatusForbidden {
		t.Fatalf("pw-change POST = %d, want 403", rec.Code)
	}

	// publicLexiconRead=true: anonymous write and RoleUser write share one DB/server.
	srvPub, _ := newVocabTestServerWithPublicRead(t, true)
	if rec := doJSONWithToken(t, srvPub, http.MethodPost, "/api/v1/vocab", validBody, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("public anon POST = %d, want 401", rec.Code)
	}
	if rec := doJSONWithToken(t, srvPub, http.MethodPatch, "/api/v1/vocab/vocMissing000001", `{"isCommon":true}`, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("public anon PATCH = %d, want 401", rec.Code)
	}
	if rec := doJSONWithToken(t, srvPub, http.MethodDelete, "/api/v1/vocab/vocMissing000001", "", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("public anon DELETE = %d, want 401", rec.Code)
	}
	if rec := doJSONWithToken(t, srvPub, http.MethodPost, "/api/v1/vocab", validBody, "user-token"); rec.Code != http.StatusForbidden {
		t.Fatalf("user POST = %d, want 403", rec.Code)
	}
	if rec := doJSONWithToken(t, srvPub, http.MethodPatch, "/api/v1/vocab/vocMissing000001", `{"isCommon":true}`, "user-token"); rec.Code != http.StatusForbidden {
		t.Fatalf("user PATCH = %d, want 403", rec.Code)
	}
	if rec := doJSONWithToken(t, srvPub, http.MethodDelete, "/api/v1/vocab/vocMissing000001", "", "user-token"); rec.Code != http.StatusForbidden {
		t.Fatalf("user DELETE = %d, want 403", rec.Code)
	}

	// RoleAdmin write -> 201 / 200 / 204
	createRec := doJSONWithToken(t, srvPriv, http.MethodPost, "/api/v1/vocab", validBody, "admin-token")
	if createRec.Code != http.StatusCreated {
		t.Fatalf("admin POST = %d, want 201: %s", createRec.Code, createRec.Body.String())
	}
	var created vocab.VocabDetailDTO
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	patchRec := doJSONWithToken(t, srvPriv, http.MethodPatch, "/api/v1/vocab/"+created.ID, `{"isCommon":true}`, "admin-token")
	if patchRec.Code != http.StatusOK {
		t.Fatalf("admin PATCH = %d, want 200: %s", patchRec.Code, patchRec.Body.String())
	}
	delRec := doJSONWithToken(t, srvPriv, http.MethodDelete, "/api/v1/vocab/"+created.ID, "", "admin-token")
	if delRec.Code != http.StatusNoContent {
		t.Fatalf("admin DELETE = %d, want 204: %s", delRec.Code, delRec.Body.String())
	}
}

func TestVocabSearchSortPaginationAndValidation(t *testing.T) {
	t.Parallel()
	srv, _ := newVocabTestServer(t, true, authz.RoleAdmin)

	fixtures := []string{
		`{"forms":[{"text":"水"}],"readings":[{"text":"みず"}],"senses":[{"pos":["n"],"glosses":{"en":[{"text":"water"},{"text":"aqua"}],"de":[{"text":"Wasser"},{"text":"Nass"}]}}],"isCommon":true,"frequencyRank":50,"jlptLevel":5}`,
		`{"forms":[{"text":"氷水"}],"readings":[{"text":"こおりみず"}],"senses":[{"pos":["n"],"glosses":{"en":[{"text":"ice water"}]}}],"isCommon":true,"frequencyRank":200,"jlptLevel":4}`,
		`{"forms":[{"text":"水道"}],"readings":[{"text":"すいどう"}],"senses":[{"pos":["n"],"glosses":{"en":[{"text":"water supply"}]}}],"isCommon":true,"frequencyRank":100,"jlptLevel":3}`,
		`{"forms":[{"text":"水量"}],"readings":[{"text":"すいりょう"}],"senses":[{"pos":["n"],"glosses":{"en":[{"text":"water volume"}]}}],"isCommon":true}`,
		`{"forms":[{"text":"雨水"}],"readings":[{"text":"あまみず"}],"senses":[{"pos":["n"],"glosses":{"en":[{"text":"rain water"}]}}],"isCommon":false,"frequencyRank":500}`,
		`{"forms":[{"text":"水圧"}],"readings":[{"text":"すいあつ"}],"senses":[{"pos":["n"],"glosses":{"en":[{"text":"water pressure"}]}}],"isCommon":false}`,
	}
	var createdIDs []string
	var firstCreated vocab.VocabDetailDTO
	for i, body := range fixtures {
		rec := doJSON(t, srv, http.MethodPost, "/api/v1/vocab", body)
		if rec.Code != http.StatusCreated {
			t.Fatalf("POST fixture %d = %d: %s", i, rec.Code, rec.Body.String())
		}
		var d vocab.VocabDetailDTO
		if err := json.Unmarshal(rec.Body.Bytes(), &d); err != nil {
			t.Fatalf("unmarshal fixture %d: %v", i, err)
		}
		if i == 0 {
			firstCreated = d
		}
		createdIDs = append(createdIDs, d.ID)
	}

	// Verify per-locale gloss sortOrder resets to 0 for each locale.
	enGlosses := firstCreated.Senses[0].GlossesByLocale["en"]
	deGlosses := firstCreated.Senses[0].GlossesByLocale["de"]
	if len(enGlosses) != 2 || enGlosses[0].SortOrder != 0 || enGlosses[1].SortOrder != 1 {
		t.Fatalf("unexpected en gloss sortOrder: %+v", enGlosses)
	}
	if len(deGlosses) != 2 || deGlosses[0].SortOrder != 0 || deGlosses[1].SortOrder != 1 {
		t.Fatalf("unexpected de gloss sortOrder: %+v", deGlosses)
	}

	collect := func(query string, limit int) []string {
		t.Helper()
		var ids []string
		cursor := ""
		for range 20 {
			u := fmt.Sprintf("/api/v1/vocab?limit=%d&%s", limit, query)
			if cursor != "" {
				u += "&cursor=" + url.QueryEscape(cursor)
			}
			rec := doJSON(t, srv, http.MethodGet, u, "")
			if rec.Code != http.StatusOK {
				t.Fatalf("GET %s = %d: %s", u, rec.Code, rec.Body.String())
			}
			var dto vocab.VocabListDTO
			if err := json.Unmarshal(rec.Body.Bytes(), &dto); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			for _, it := range dto.Items {
				if slices.Contains(ids, it.ID) {
					t.Fatalf("duplicate ID %s across pages for %q", it.ID, query)
				}
				ids = append(ids, it.ID)
			}
			if dto.NextCursor == "" {
				return ids
			}
			cursor = dto.NextCursor
		}
		t.Fatalf("pagination did not terminate for %q", query)
		return ids
	}

	for _, sortQuery := range []string{
		"q=water&sort=frequency&order=desc",
		"q=water&sort=jlpt&order=asc",
		"q=water&sort=jlpt&order=desc",
		"q=water&sort=id&order=asc",
		"q=water&sort=id&order=desc",
	} {
		t.Run(sortQuery, func(t *testing.T) {
			want := collect(sortQuery, 50)
			if len(want) != len(createdIDs) {
				t.Fatalf("%s total=%d, want %d", sortQuery, len(want), len(createdIDs))
			}
			got := collect(sortQuery, 2)
			if !slices.Equal(got, want) {
				t.Fatalf("%s paginated = %v, want %v", sortQuery, got, want)
			}
		})
	}

	// Control characters in q -> 422
	if rec := doJSON(t, srv, http.MethodGet, "/api/v1/vocab?q="+url.QueryEscape("water\x00drop"), ""); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("control char query status = %d, want 422: %s", rec.Code, rec.Body.String())
	}

	// Overlong cursor -> 400 on service layer (and 400 or 422 on HTTP depending on Huma schema tag)
	svc := vocab.NewService(nil, true)
	if _, err := svc.List(t.Context(), authz.Anonymous(), vocab.ListFilter{Cursor: strings.Repeat("A", vocab.MaxCursorLength+1)}); !errors.Is(err, vocab.ErrInvalidCursor) {
		t.Fatalf("overlong service cursor err = %v, want ErrInvalidCursor", err)
	}
}

func TestVocabSeparatePerLocaleSensesJMdictStyle(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	srv, database := newVocabTestServer(t, true, authz.RoleAdmin)

	var sepID, enOnlyID string
	if err := database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		// Entry 1: JMdict-style separate EN-only senses (0..2) and DE-only senses (3..6), no translations.
		e1, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: "vocSepLoc0000001", Kind: "vocab"})
		if err != nil {
			return err
		}
		sepID = e1.PublicID
		if _, err := q.CreateVocab(ctx, sqlcgen.CreateVocabParams{
			ID: e1.ID, DisplayForm: "安保", PrimaryReading: "あんぽ", IsCommon: 1, FrequencySortKey: 10, PosMask: 1,
		}); err != nil {
			return err
		}
		if _, err := q.InsertVocabForm(ctx, sqlcgen.InsertVocabFormParams{
			VocabID: e1.ID, Form: "安保", IsPrimary: 1, IsCommon: 1, InfoTags: "[]", PriorityTags: "[]", SortOrder: 0,
		}); err != nil {
			return err
		}
		if _, err := q.InsertVocabReading(ctx, sqlcgen.InsertVocabReadingParams{
			VocabID: e1.ID, Reading: "あんぽ", IsPrimary: 1, IsCommon: 1, InfoTags: "[]", PriorityTags: "[]", SortOrder: 0,
		}); err != nil {
			return err
		}
		enSenses := []string{"security", "security treaty", "guarantee"}
		for i, g := range enSenses {
			s, err := q.InsertVocabSense(ctx, sqlcgen.InsertVocabSenseParams{VocabID: e1.ID, SortOrder: int64(i)})
			if err != nil {
				return err
			}
			if err := q.InsertVocabSenseGloss(ctx, sqlcgen.InsertVocabSenseGlossParams{
				SenseID: s.ID, Locale: "en", Gloss: g, GlossNorm: strings.ToLower(g), SortOrder: 0,
			}); err != nil {
				return err
			}
		}
		deSenses := [][]string{
			{"Sicherheit", "Schutz"},
			{"Sicherheitsvertrag"},
			{"Garantie"},
			{"Bürgschaft"},
		}
		for i, glosses := range deSenses {
			s, err := q.InsertVocabSense(ctx, sqlcgen.InsertVocabSenseParams{VocabID: e1.ID, SortOrder: int64(len(enSenses) + i)})
			if err != nil {
				return err
			}
			for j, g := range glosses {
				if err := q.InsertVocabSenseGloss(ctx, sqlcgen.InsertVocabSenseGlossParams{
					SenseID: s.ID, Locale: "de", Gloss: g, GlossNorm: strings.ToLower(g), SortOrder: int64(j),
				}); err != nil {
					return err
				}
			}
		}

		// Entry 2: EN-only entry.
		e2, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: "vocEnOnly0000002", Kind: "vocab"})
		if err != nil {
			return err
		}
		enOnlyID = e2.PublicID
		if _, err := q.CreateVocab(ctx, sqlcgen.CreateVocabParams{
			ID: e2.ID, DisplayForm: "山", PrimaryReading: "やま", IsCommon: 1, FrequencySortKey: 20, PosMask: 1,
		}); err != nil {
			return err
		}
		if _, err := q.InsertVocabForm(ctx, sqlcgen.InsertVocabFormParams{
			VocabID: e2.ID, Form: "山", IsPrimary: 1, IsCommon: 1, InfoTags: "[]", PriorityTags: "[]", SortOrder: 0,
		}); err != nil {
			return err
		}
		if _, err := q.InsertVocabReading(ctx, sqlcgen.InsertVocabReadingParams{
			VocabID: e2.ID, Reading: "やま", IsPrimary: 1, IsCommon: 1, InfoTags: "[]", PriorityTags: "[]", SortOrder: 0,
		}); err != nil {
			return err
		}
		s2, err := q.InsertVocabSense(ctx, sqlcgen.InsertVocabSenseParams{VocabID: e2.ID, SortOrder: 0})
		if err != nil {
			return err
		}
		return q.InsertVocabSenseGloss(ctx, sqlcgen.InsertVocabSenseGlossParams{
			SenseID: s2.ID, Locale: "en", Gloss: "mountain", GlossNorm: "mountain", SortOrder: 0,
		})
	}); err != nil {
		t.Fatalf("seed separate locale vocab: %v", err)
	}

	// EN detail: only 3 EN senses, zero empty senses, resolvedLocale == "en".
	enRec := doJSON(t, srv, http.MethodGet, "/api/v1/vocab/"+sepID+"?locale=en", "")
	if enRec.Code != http.StatusOK {
		t.Fatalf("GET EN detail = %d: %s", enRec.Code, enRec.Body.String())
	}
	var enDetail vocab.VocabDetailDTO
	if err := json.Unmarshal(enRec.Body.Bytes(), &enDetail); err != nil {
		t.Fatalf("unmarshal EN detail: %v", err)
	}
	if enDetail.ResolvedLocale != "en" || len(enDetail.Senses) != 3 {
		t.Fatalf("EN detail resolvedLocale=%q len(senses)=%d, want (en, 3)", enDetail.ResolvedLocale, len(enDetail.Senses))
	}
	for i, s := range enDetail.Senses {
		if len(s.Glosses) == 0 || s.ResolvedLocale != "en" {
			t.Fatalf("EN sense[%d] invalid: %+v", i, s)
		}
	}

	// DE detail: only 4 DE senses, zero EN duplicates, zero empty senses, resolvedLocale == "de".
	deRec := doJSON(t, srv, http.MethodGet, "/api/v1/vocab/"+sepID+"?locale=de", "")
	if deRec.Code != http.StatusOK {
		t.Fatalf("GET DE detail = %d: %s", deRec.Code, deRec.Body.String())
	}
	var deDetail vocab.VocabDetailDTO
	if err := json.Unmarshal(deRec.Body.Bytes(), &deDetail); err != nil {
		t.Fatalf("unmarshal DE detail: %v", err)
	}
	if deDetail.ResolvedLocale != "de" || len(deDetail.Senses) != 4 {
		t.Fatalf("DE detail resolvedLocale=%q len(senses)=%d, want (de, 4)", deDetail.ResolvedLocale, len(deDetail.Senses))
	}
	if deDetail.Senses[0].Glosses[0].Text != "Sicherheit" || deDetail.Senses[0].Glosses[1].Text != "Schutz" {
		t.Fatalf("DE sense[0] glosses = %+v, want [Sicherheit, Schutz]", deDetail.Senses[0].Glosses)
	}
	for i, s := range deDetail.Senses {
		if len(s.Glosses) == 0 || s.ResolvedLocale != "de" {
			t.Fatalf("DE sense[%d] invalid: %+v", i, s)
		}
	}

	// DE list preview: first DE sense glosses for JMdict-style entry, EN fallback for EN-only entry.
	listRec := doJSON(t, srv, http.MethodGet, "/api/v1/vocab?locale=de", "")
	if listRec.Code != http.StatusOK {
		t.Fatalf("GET DE list = %d: %s", listRec.Code, listRec.Body.String())
	}
	var list vocab.VocabListDTO
	if err := json.Unmarshal(listRec.Body.Bytes(), &list); err != nil {
		t.Fatalf("unmarshal DE list: %v", err)
	}
	if len(list.Items) != 2 {
		t.Fatalf("DE list len = %d, want 2", len(list.Items))
	}
	if list.Items[0].ID != sepID || list.Items[0].ResolvedLocale != "de" || !slices.Equal(list.Items[0].PrimaryGlosses, []string{"Sicherheit", "Schutz"}) {
		t.Fatalf("DE list[0] = %+v, want DE primaryGlosses [Sicherheit Schutz]", list.Items[0])
	}
	if list.Items[1].ID != enOnlyID || list.Items[1].ResolvedLocale != "en" || !slices.Equal(list.Items[1].PrimaryGlosses, []string{"mountain"}) {
		t.Fatalf("DE list[1] = %+v, want EN fallback [mountain]", list.Items[1])
	}

	// EN-only detail queried with ?locale=de falls back cleanly to EN.
	fbRec := doJSON(t, srv, http.MethodGet, "/api/v1/vocab/"+enOnlyID+"?locale=de", "")
	if fbRec.Code != http.StatusOK {
		t.Fatalf("GET EN-only detail with locale=de = %d: %s", fbRec.Code, fbRec.Body.String())
	}
	var fbDetail vocab.VocabDetailDTO
	if err := json.Unmarshal(fbRec.Body.Bytes(), &fbDetail); err != nil {
		t.Fatalf("unmarshal fallback detail: %v", err)
	}
	if fbDetail.ResolvedLocale != "en" || len(fbDetail.Senses) != 1 || fbDetail.Senses[0].ResolvedLocale != "en" || fbDetail.Senses[0].Glosses[0].Text != "mountain" {
		t.Fatalf("fallback detail = %+v, want resolvedLocale=en with [mountain]", fbDetail)
	}
}

func TestVocabRichTextSecurityAndAutoWrap(t *testing.T) {
	t.Parallel()
	srv, _ := newVocabTestServer(t, true, authz.RoleAdmin)

	rec := doJSON(t, srv, http.MethodPost, "/api/v1/vocab", `{
		"readings": [{"text": "ほし", "isPrimary": true}],
		"senses": [{"pos": ["n"], "glosses": {"en": [{"text": "star"}]}}],
		"translations": {
			"en": {
				"meaningMnemonic": "Bright star",
				"usageNote": "Line one\n\nLine two"
			}
		}
	}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST vocab plain-string wrap = %d, want 201; body=%s", rec.Code, rec.Body.String())
	}
	var created vocab.VocabDetailDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("unmarshal created vocab: %v", err)
	}
	if created.MeaningMnemonic.Doc == nil || created.MeaningMnemonic.Doc.Version != 1 || richtext.PlainText(created.MeaningMnemonic.ToDocument()) != "Bright star" {
		t.Fatalf("expected canonical RichDoc v1 meaningMnemonic, got %+v", created.MeaningMnemonic.Doc)
	}
	if created.UsageNote.Doc == nil || len(created.UsageNote.Doc.Content) != 2 {
		t.Fatalf("expected 2-paragraph usageNote, got %+v", created.UsageNote.Doc)
	}
	if created.ReadingMnemonic.Doc != nil {
		t.Fatalf("expected null readingMnemonic, got %+v", created.ReadingMnemonic.Doc)
	}

	// Negative security & limit checks return 422 with exact field + richtext.* codes.
	badCases := []struct {
		name     string
		field    string
		rawValue string
		wantCode string
	}{
		{"javascript_url", "usageNote", `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"x","marks":[{"type":"link","attrs":{"href":"javascript:alert(1)"}}]}]}]}`, richtext.CodeInvalidURL},
		{"protocol_relative_url", "meaningMnemonic", `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"x","marks":[{"type":"link","attrs":{"href":"//evil.com"}}]}]}]}`, richtext.CodeInvalidURL},
		{"bidi_override", "readingMnemonic", `"abc\u202edef"`, richtext.CodeControlCharDisallowed},
		{"unknown_node", "meaningMnemonic", `{"version":1,"type":"doc","content":[{"type":"script"}]}`, richtext.CodeUnsupportedNode},
		{"unknown_mark", "meaningMnemonic", `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"x","marks":[{"type":"blink"}]}]}]}`, richtext.CodeUnsupportedMark},
		{"unknown_attr", "usageNote", `{"version":1,"type":"doc","content":[{"type":"paragraph","attrs":{"style":"color:red"},"content":[{"type":"text","text":"x"}]}]}`, richtext.CodeInvalidAttrs},
		{"mnemonic_visible_rune_cap", "meaningMnemonic", `"` + strings.Repeat("a", 4001) + `"`, richtext.CodeTooLong},
		{"note_visible_rune_cap", "usageNote", `"` + strings.Repeat("a", 8001) + `"`, richtext.CodeTooLong},
		{"mnemonic_raw_byte_ceiling", "readingMnemonic", `"` + strings.Repeat("a", 65537) + `"`, richtext.CodePayloadTooLarge},
		{"note_raw_byte_ceiling", "usageNote", `"` + strings.Repeat("a", 131073) + `"`, richtext.CodePayloadTooLarge},
	}
	for _, tc := range badCases {
		t.Run(tc.name, func(t *testing.T) {
			badRec := doJSON(t, srv, http.MethodPatch, "/api/v1/vocab/"+created.ID,
				`{"translations":{"en":{"`+tc.field+`":`+tc.rawValue+`}}}`)
			if badRec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("%s PATCH = %d, want 422; body=%s", tc.name, badRec.Code, badRec.Body.String())
			}
			var errResp struct {
				Issues []struct {
					Field string `json:"field"`
					Code  string `json:"code"`
				} `json:"issues"`
			}
			if err := json.Unmarshal(badRec.Body.Bytes(), &errResp); err != nil {
				t.Fatalf("%s unmarshal error body: %v (body=%s)", tc.name, err, badRec.Body.String())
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

	// PATCH null clears prose fields cleanly.
	clearRec := doJSON(t, srv, http.MethodPatch, "/api/v1/vocab/"+created.ID, `{
		"translations": {
			"en": {
				"meaningMnemonic": null,
				"readingMnemonic": null,
				"usageNote": null
			}
		}
	}`)
	if clearRec.Code != http.StatusOK {
		t.Fatalf("PATCH null clear = %d; body=%s", clearRec.Code, clearRec.Body.String())
	}
	var cleared vocab.VocabDetailDTO
	if err := json.Unmarshal(clearRec.Body.Bytes(), &cleared); err != nil {
		t.Fatalf("unmarshal cleared vocab: %v", err)
	}
	if cleared.MeaningMnemonic.Doc != nil || cleared.ReadingMnemonic.Doc != nil || cleared.UsageNote.Doc != nil {
		t.Fatalf("expected all cleared vocab prose fields nil, got mm=%v rm=%v un=%v",
			cleared.MeaningMnemonic.Doc, cleared.ReadingMnemonic.Doc, cleared.UsageNote.Doc)
	}

	// Authz must run before RichDoc validation: non-curator -> 403, unauthenticated -> 401 (never 422).
	invalidRichBody := `{
		"readings": [{"text": "かわ", "isPrimary": true}],
		"senses": [{"pos": ["n"], "glosses": {"en": [{"text": "river"}]}}],
		"translations": {"en": {"usageNote": {"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"x","marks":[{"type":"link","attrs":{"href":"javascript:alert(1)"}}]}]}]}}}
	}`
	if rec := doJSONWithToken(t, srv, http.MethodPost, "/api/v1/vocab", invalidRichBody, "user-token"); rec.Code != http.StatusForbidden {
		t.Fatalf("non-curator invalid RichDoc POST = %d, want 403; body=%s", rec.Code, rec.Body.String())
	}
	if rec := doJSONWithToken(t, srv, http.MethodPatch, "/api/v1/vocab/"+created.ID, invalidRichBody, "user-token"); rec.Code != http.StatusForbidden {
		t.Fatalf("non-curator invalid RichDoc PATCH = %d, want 403; body=%s", rec.Code, rec.Body.String())
	}
	if rec := doJSONWithToken(t, srv, http.MethodPost, "/api/v1/vocab", invalidRichBody, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated invalid RichDoc POST = %d, want 401; body=%s", rec.Code, rec.Body.String())
	}
	if rec := doJSONWithToken(t, srv, http.MethodPatch, "/api/v1/vocab/"+created.ID, invalidRichBody, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated invalid RichDoc PATCH = %d, want 401; body=%s", rec.Code, rec.Body.String())
	}
}
