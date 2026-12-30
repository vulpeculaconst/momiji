package overlays_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/vulpeculaconst/momiji/internal/auth"
	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/overlays"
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

type testAuthenticator struct {
	tokens map[string]authz.Principal
}

func (a testAuthenticator) Authenticate(_ context.Context, creds server.AuthCredentials) (authz.Principal, error) {
	if p, ok := a.tokens[creds.Token]; ok {
		return p, nil
	}
	return authz.Anonymous(), nil
}

func newOverlayTestServer(t *testing.T, withLimiter bool) (http.Handler, *db.DB, map[string]authz.Principal, *bytes.Buffer) {
	t.Helper()
	database := openOverlayTestDB(t)

	alice := seedUser(t, database, "alice", "user")
	bob := seedUser(t, database, "bob", "user")

	uidRotated, err := db.NewUserID(999)
	if err != nil {
		t.Fatalf("NewUserID: %v", err)
	}
	rotated, err := authz.Authenticated(uidRotated, "usrRotated000001", 99, "sesRot01", "bearer", authz.RoleUser, true)
	if err != nil {
		t.Fatalf("Authenticated(rotated): %v", err)
	}

	tokens := map[string]authz.Principal{
		"alice-token":   alice,
		"bob-token":     bob,
		"rotated-token": rotated,
	}

	var logBuf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))

	var limiter overlays.WriteRateLimiter
	if withLimiter {
		rl, err := auth.NewRateLimiter(nil)
		if err != nil {
			t.Fatalf("auth.NewRateLimiter: %v", err)
		}
		limiter = rl
	}

	h := overlays.NewHandler(overlays.NewService(database, logger), limiter, logger)
	srv, err := server.NewServer(server.Options{
		Health:        database,
		Logger:        logger,
		Authenticator: testAuthenticator{tokens: tokens},
		RegisterAPI:   h.Register,
	})
	if err != nil {
		t.Fatalf("server.NewServer: %v", err)
	}
	return srv, database, tokens, &logBuf
}

func doReq(t *testing.T, handler http.Handler, method, target string, payload any, token string) *httptest.ResponseRecorder {
	t.Helper()
	var body *bytes.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			t.Fatalf("marshal payload: %v", err)
		}
		body = bytes.NewReader(raw)
	} else {
		body = bytes.NewReader(nil)
	}

	req := httptest.NewRequest(method, target, body)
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

func doRawReq(t *testing.T, handler http.Handler, method, target, rawJSON, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, strings.NewReader(rawJSON))
	req.Header.Set("Content-Type", "application/json")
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

func TestOpenAPIExportNilHandlerSafe(t *testing.T) {
	t.Parallel()
	mux := http.NewServeMux()
	api := server.NewAPI(mux, server.APIOptions{})
	overlays.NewHandler(nil, nil, nil).Register(api)

	raw, err := api.OpenAPI().YAML()
	if err != nil {
		t.Fatalf("OpenAPI().YAML(): %v", err)
	}
	spec := string(raw)
	for _, needle := range []string{
		"/api/v1/me/overlays:",
		"/api/v1/me/overlays/lookup:",
		"/api/v1/me/overlays/{entryId}:",
		"/api/v1/me/overlay-tags:",
		"getMyOverlay",
		"patchMyOverlay",
		"putMyOverlay",
		"deleteMyOverlay",
		"listMyOverlays",
		"listMyOverlayTags",
		"lookupMyOverlayBadges",
	} {
		if !strings.Contains(spec, needle) {
			t.Errorf("exported OpenAPI missing %q", needle)
		}
	}
}

func TestHandlerAuthAndCrossUserIsolation(t *testing.T) {
	t.Parallel()
	srv, database, _, _ := newOverlayTestServer(t, false)
	k := seedKanji(t, database, "森", "forest", "Wald", []sqlcgen.InsertKanjiReadingParams{
		{ReadingType: "on", Reading: "シン", IsPrimary: 1, IsJoyo: 1, SortOrder: 0},
	})

	// All overlay routes reject unauthenticated requests with 401.
	unauthCalls := []struct {
		method string
		path   string
		body   any
	}{
		{http.MethodGet, "/api/v1/me/overlays", nil},
		{http.MethodGet, "/api/v1/me/overlay-tags", nil},
		{http.MethodPost, "/api/v1/me/overlays/lookup", map[string]any{"entryIds": []string{k.publicID}}},
		{http.MethodGet, "/api/v1/me/overlays/" + k.publicID, nil},
		{http.MethodPut, "/api/v1/me/overlays/" + k.publicID, map[string]any{"bookmarked": true}},
		{http.MethodPatch, "/api/v1/me/overlays/" + k.publicID, map[string]any{"bookmarked": true}},
		{http.MethodDelete, "/api/v1/me/overlays/" + k.publicID, nil},
	}
	for _, tc := range unauthCalls {
		rec := doReq(t, srv, tc.method, tc.path, tc.body, "")
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s %s unauthenticated = %d, want 401; body=%s", tc.method, tc.path, rec.Code, rec.Body.String())
		}
		var errResp apiErrorResp
		if err := json.Unmarshal(rec.Body.Bytes(), &errResp); err != nil || errResp.Code != "auth.unauthorized" {
			t.Fatalf("%s %s error resp = (%+v, %v)", tc.method, tc.path, errResp, err)
		}
	}

	// MustChangePassword returns 403 auth.password_change_required.
	recRot := doReq(t, srv, http.MethodGet, "/api/v1/me/overlays/"+k.publicID, nil, "rotated-token")
	if recRot.Code != http.StatusForbidden {
		t.Fatalf("rotated GET = %d, want 403", recRot.Code)
	}

	// Missing entry -> 404 lexicon.entry.not_found.
	missingID, _ := publicid.New()
	recMissing := doReq(t, srv, http.MethodGet, "/api/v1/me/overlays/"+missingID, nil, "alice-token")
	if recMissing.Code != http.StatusNotFound {
		t.Fatalf("GET missing entry = %d, want 404; body=%s", recMissing.Code, recMissing.Body.String())
	}
	var errResp apiErrorResp
	if err := json.Unmarshal(recMissing.Body.Bytes(), &errResp); err != nil || errResp.Code != "lexicon.entry.not_found" {
		t.Fatalf("GET missing code = %q, want lexicon.entry.not_found", errResp.Code)
	}

	// Alice creates overlay; Bob cannot see or delete it.
	patchRec := doReq(t, srv, http.MethodPatch, "/api/v1/me/overlays/"+k.publicID, map[string]any{
		"bookmarked": true,
		"note":       "Alice secret note",
		"tags":       []string{"AliceTag"},
	}, "alice-token")
	if patchRec.Code != http.StatusOK {
		t.Fatalf("Alice PATCH = %d, want 200; body=%s", patchRec.Code, patchRec.Body.String())
	}

	bobGet := doReq(t, srv, http.MethodGet, "/api/v1/me/overlays/"+k.publicID, nil, "bob-token")
	if bobGet.Code != http.StatusOK {
		t.Fatalf("Bob GET = %d, want 200", bobGet.Code)
	}
	var bobDTO overlays.OverlayDTO
	if err := json.Unmarshal(bobGet.Body.Bytes(), &bobDTO); err != nil || bobDTO.Exists || bobDTO.Note.Doc != nil {
		t.Fatalf("Bob leaked Alice overlay: %+v (err=%v)", bobDTO, err)
	}

	bobDel := doReq(t, srv, http.MethodDelete, "/api/v1/me/overlays/"+k.publicID, nil, "bob-token")
	if bobDel.Code != http.StatusNoContent {
		t.Fatalf("Bob DELETE = %d, want 204", bobDel.Code)
	}

	aliceGet := doReq(t, srv, http.MethodGet, "/api/v1/me/overlays/"+k.publicID, nil, "alice-token")
	var aliceDTO overlays.OverlayDTO
	if err := json.Unmarshal(aliceGet.Body.Bytes(), &aliceDTO); err != nil || !aliceDTO.Exists || richtext.PlainText(aliceDTO.Note.ToDocument()) != "Alice secret note" {
		t.Fatalf("Alice overlay unexpectedly changed: %+v (err=%v)", aliceDTO, err)
	}
}

func TestHandlerValidationNullRejectionAndRateLimit(t *testing.T) {
	srv, database, _, logBuf := newOverlayTestServer(t, true)
	k := seedKanji(t, database, "木", "tree", "Baum", []sqlcgen.InsertKanjiReadingParams{
		{ReadingType: "kun", Reading: "き", IsPrimary: 1, IsJoyo: 1, SortOrder: 0},
	})
	_, radPub := seedRadical(t, database, "water", "水", "Water", "Wasser")

	// Explicit null in PATCH body is rejected with 422 validation.invalid (uses bob-token so alice's burst stays at 10).
	nullRec := doRawReq(t, srv, http.MethodPatch, "/api/v1/me/overlays/"+k.publicID, `{"bookmarked":null,"tags":null}`, "bob-token")
	if nullRec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("explicit null PATCH = %d, want 422; body=%s", nullRec.Code, nullRec.Body.String())
	}
	var errResp apiErrorResp
	if err := json.Unmarshal(nullRec.Body.Bytes(), &errResp); err != nil || len(errResp.Issues) != 2 {
		t.Fatalf("explicit null issues = (%+v, %v)", errResp, err)
	}

	// Radical rejects readingMnemonic, readingSelectionMode=selected_only, readingRules, and customReadings.
	radErrRec := doReq(t, srv, http.MethodPatch, "/api/v1/me/overlays/"+radPub, map[string]any{
		"readingMnemonic":      "forbidden",
		"readingSelectionMode": "selected_only",
		"readingRules": []map[string]any{
			{"readingType": "on", "reading": "スイ", "okurigana": ""},
		},
		"customReadings": []map[string]any{
			{"readingType": "kun", "reading": "みず", "okurigana": "", "isPrimary": true, "sortOrder": 0},
		},
	}, "bob-token")
	if radErrRec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("radical PATCH = %d, want 422; body=%s", radErrRec.Code, radErrRec.Body.String())
	}

	// Write rate limit: CheckUserWrite allows burst 10, rejects 11th with 429 rate_limited + Retry-After.
	for i := range 10 {
		rec := doReq(t, srv, http.MethodPatch, "/api/v1/me/overlays/"+k.publicID, map[string]any{
			"bookmarked": i%2 == 0,
			"note":       "SensitiveNoteSecretXYZ",
		}, "alice-token")
		if rec.Code != http.StatusOK {
			t.Fatalf("burst write %d = %d, want 200; body=%s", i+1, rec.Code, rec.Body.String())
		}
	}

	rlRec := doReq(t, srv, http.MethodDelete, "/api/v1/me/overlays/"+k.publicID, nil, "alice-token")
	if rlRec.Code != http.StatusTooManyRequests {
		t.Fatalf("11th write = %d, want 429; body=%s", rlRec.Code, rlRec.Body.String())
	}
	var rlErrResp apiErrorResp
	if err := json.Unmarshal(rlRec.Body.Bytes(), &rlErrResp); err != nil || rlErrResp.Code != "rate_limited" {
		t.Fatalf("rate limit error = (%+v, %v), want code=rate_limited", rlErrResp, err)
	}
	retryAfter, err := strconv.Atoi(rlRec.Header().Get("Retry-After"))
	if err != nil || retryAfter < 1 {
		t.Fatalf("Retry-After = %q, want integer >= 1", rlRec.Header().Get("Retry-After"))
	}

	// Read endpoints remain available even when write bucket is exhausted.
	getRec := doReq(t, srv, http.MethodGet, "/api/v1/me/overlays/"+k.publicID, nil, "alice-token")
	if getRec.Code != http.StatusOK {
		t.Fatalf("GET while write-limited = %d, want 200", getRec.Code)
	}

	// Bob's write bucket is completely independent (2 used above, 3rd still succeeds).
	bobRec := doReq(t, srv, http.MethodPatch, "/api/v1/me/overlays/"+k.publicID, map[string]any{
		"bookmarked": true,
	}, "bob-token")
	if bobRec.Code != http.StatusOK {
		t.Fatalf("Bob PATCH while Alice limited = %d, want 200", bobRec.Code)
	}

	// Verify logs never leak personal notes or user text.
	if strings.Contains(logBuf.String(), "SensitiveNoteSecretXYZ") {
		t.Fatalf("log output leaked personalNote content: %s", logBuf.String())
	}
}

func TestHandlerListLookupAndTagsEndpoints(t *testing.T) {
	t.Parallel()
	srv, database, _, _ := newOverlayTestServer(t, false)
	k1 := seedKanji(t, database, "桜", "cherry blossom", "Kirschblüte", []sqlcgen.InsertKanjiReadingParams{
		{ReadingType: "kun", Reading: "さくら", IsPrimary: 1, IsJoyo: 1, SortOrder: 0},
	})
	k2 := seedKanji(t, database, "花", "flower", "Blume", nil)

	// Patch k1 with all fields.
	rec1 := doReq(t, srv, http.MethodPatch, "/api/v1/me/overlays/"+k1.publicID, map[string]any{
		"bookmarked":           true,
		"meaningMnemonic":      "Spring petals",
		"note":                 "Classic kanji",
		"synonyms":             []string{"Sakura"},
		"tags":                 []string{"Spring", "Favorite"},
		"readingSelectionMode": "selected_only",
		"readingRules": []map[string]any{
			{"readingType": "kun", "reading": "さくら", "okurigana": ""},
		},
		"customReadings": []map[string]any{
			{"readingType": "kun", "reading": "はな", "okurigana": "み", "isPrimary": false, "sortOrder": 0},
		},
		"meaningSelectionMode": "all_except_hidden",
		"meaningRules": []map[string]any{
			{"locale": "en", "meaningNorm": "cherry blossom"},
		},
	}, "alice-token")
	if rec1.Code != http.StatusOK {
		t.Fatalf("PATCH k1 = %d; body=%s", rec1.Code, rec1.Body.String())
	}

	// List with filters.
	listRec := doReq(t, srv, http.MethodGet, "/api/v1/me/overlays?locale=de&bookmarked=true&tag=spring&kind=kanji", nil, "alice-token")
	if listRec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/me/overlays = %d; body=%s", listRec.Code, listRec.Body.String())
	}
	var listDTO overlays.OverlayListDTO
	if err := json.Unmarshal(listRec.Body.Bytes(), &listDTO); err != nil || listDTO.Total != 1 || len(listDTO.Items) != 1 {
		t.Fatalf("listDTO = (%+v, %v)", listDTO, err)
	}
	if listDTO.Items[0].Entry.PrimaryMeaning != "Kirschblüte" {
		t.Fatalf("PrimaryMeaning = %q, want Kirschblüte", listDTO.Items[0].Entry.PrimaryMeaning)
	}

	// List tags.
	tagsRec := doReq(t, srv, http.MethodGet, "/api/v1/me/overlay-tags", nil, "alice-token")
	if tagsRec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/me/overlay-tags = %d; body=%s", tagsRec.Code, tagsRec.Body.String())
	}
	var tagsDTO overlays.OverlayTagListDTO
	if err := json.Unmarshal(tagsRec.Body.Bytes(), &tagsDTO); err != nil || tagsDTO.Total != 2 {
		t.Fatalf("tagsDTO = (%+v, %v)", tagsDTO, err)
	}

	// Lookup badges (k1 has overlay, k2 does not).
	lookupRec := doReq(t, srv, http.MethodPost, "/api/v1/me/overlays/lookup", map[string]any{
		"entryIds": []string{k1.publicID, k2.publicID},
	}, "alice-token")
	if lookupRec.Code != http.StatusOK {
		t.Fatalf("POST /api/v1/me/overlays/lookup = %d; body=%s", lookupRec.Code, lookupRec.Body.String())
	}
	var badgesDTO overlays.OverlayBadgeListDTO
	if err := json.Unmarshal(lookupRec.Body.Bytes(), &badgesDTO); err != nil || badgesDTO.Total != 1 || len(badgesDTO.Items) != 1 {
		t.Fatalf("badgesDTO = (%+v, %v)", badgesDTO, err)
	}
	b := badgesDTO.Items[0]
	if b.EntryID != k1.publicID || !b.Bookmarked || !b.HasNote || !b.HasMnemonic ||
		b.ReadingSelectionMode != "selected_only" || b.MeaningSelectionMode != "all_except_hidden" ||
		b.SynonymCount != 1 || b.ReadingRuleCount != 1 || b.CustomReadingCount != 1 || b.MeaningRuleCount != 1 || len(b.Tags) != 2 {
		t.Fatalf("unexpected badge: %+v", b)
	}

	// Empty lookup fails with 422 overlay.lookup.empty.
	emptyLookup := doReq(t, srv, http.MethodPost, "/api/v1/me/overlays/lookup", map[string]any{
		"entryIds": []string{},
	}, "alice-token")
	if emptyLookup.Code != http.StatusUnprocessableEntity {
		t.Fatalf("empty lookup = %d, want 422", emptyLookup.Code)
	}
}

func TestHandlerRichTextSecurityAndAutoWrap(t *testing.T) {
	t.Parallel()
	srv, database, _, _ := newOverlayTestServer(t, false)
	k := seedKanji(t, database, "星", "star", "Stern", []sqlcgen.InsertKanjiReadingParams{
		{ReadingType: "on", Reading: "セイ", IsPrimary: 1, IsJoyo: 1, SortOrder: 0},
	})

	// Plain string auto-wrap returns canonical RichDoc v1.
	wrapRec := doReq(t, srv, http.MethodPut, "/api/v1/me/overlays/"+k.publicID, map[string]any{
		"meaningMnemonic": "First paragraph\nline two\n\nSecond paragraph",
		"note":            "Remember star",
	}, "alice-token")
	if wrapRec.Code != http.StatusOK {
		t.Fatalf("plain-string PUT = %d, want 200; body=%s", wrapRec.Code, wrapRec.Body.String())
	}
	var dto overlays.OverlayDTO
	if err := json.Unmarshal(wrapRec.Body.Bytes(), &dto); err != nil {
		t.Fatalf("unmarshal wrapped DTO: %v", err)
	}
	if dto.MeaningMnemonic.Doc == nil || dto.MeaningMnemonic.Doc.Version != 1 || dto.MeaningMnemonic.Doc.Type != "doc" || len(dto.MeaningMnemonic.Doc.Content) != 2 {
		t.Fatalf("expected canonical RichDoc v1 with 2 paragraphs, got %+v", dto.MeaningMnemonic.Doc)
	}
	if dto.ReadingMnemonic.Doc != nil {
		t.Fatalf("expected null readingMnemonic, got %+v", dto.ReadingMnemonic.Doc)
	}

	// Null clears rich text fields cleanly on PATCH.
	clearRec := doRawReq(t, srv, http.MethodPatch, "/api/v1/me/overlays/"+k.publicID, `{"meaningMnemonic":null,"note":null}`, "alice-token")
	if clearRec.Code != http.StatusOK {
		t.Fatalf("null clear PATCH = %d, want 200; body=%s", clearRec.Code, clearRec.Body.String())
	}
	var cleared overlays.OverlayDTO
	if err := json.Unmarshal(clearRec.Body.Bytes(), &cleared); err != nil || cleared.Exists || cleared.Note.Doc != nil || cleared.MeaningMnemonic.Doc != nil {
		t.Fatalf("expected cleared/pruned overlay, got %+v (err=%v)", cleared, err)
	}

	// Build depth-17 nested blockquote payload.
	nested := `{"type":"paragraph","content":[{"type":"text","text":"deep"}]}`
	for range 16 {
		nested = `{"type":"blockquote","content":[` + nested + `]}`
	}
	depth17 := `{"version":1,"type":"doc","content":[` + nested + `]}`

	// Build 2001-node payload.
	var manyNodes strings.Builder
	manyNodes.WriteString(`{"version":1,"type":"doc","content":[`)
	for i := range 2001 {
		if i > 0 {
			manyNodes.WriteByte(',')
		}
		manyNodes.WriteString(`{"type":"horizontalRule"}`)
	}
	manyNodes.WriteString(`]}`)

	// Build visible-rune overflow (>4000 runes for meaningMnemonic).
	runeOverflow := `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"` + strings.Repeat("a", 4001) + `"}]}]}`

	// Build raw byte ceiling overflow (>65536 bytes for meaningMnemonic).
	byteOverflow := `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"` + strings.Repeat("a", 65537) + `"}]}]}`

	secCases := []struct {
		name     string
		field    string
		rawDoc   string
		wantCode string
	}{
		{
			name:     "javascript url",
			field:    "note",
			rawDoc:   `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"x","marks":[{"type":"link","attrs":{"href":"javascript:alert(1)"}}]}]}]}`,
			wantCode: richtext.CodeInvalidURL,
		},
		{
			name:     "protocol relative url",
			field:    "note",
			rawDoc:   `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"x","marks":[{"type":"link","attrs":{"href":"//evil.com/x"}}]}]}]}`,
			wantCode: richtext.CodeInvalidURL,
		},
		{
			name:     "bidi override",
			field:    "note",
			rawDoc:   `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"abc\u202Edef"}]}]}`,
			wantCode: richtext.CodeControlCharDisallowed,
		},
		{
			name:     "unknown node",
			field:    "note",
			rawDoc:   `{"version":1,"type":"doc","content":[{"type":"script","text":"alert(1)"}]}`,
			wantCode: richtext.CodeUnsupportedNode,
		},
		{
			name:     "unknown mark",
			field:    "note",
			rawDoc:   `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"x","marks":[{"type":"textStyle"}]}]}]}`,
			wantCode: richtext.CodeUnsupportedMark,
		},
		{
			name:     "unknown attr",
			field:    "note",
			rawDoc:   `{"version":1,"type":"doc","content":[{"type":"paragraph","attrs":{"style":"color:red"},"content":[{"type":"text","text":"x"}]}]}`,
			wantCode: richtext.CodeInvalidAttrs,
		},
		{
			name:     "excessive depth",
			field:    "note",
			rawDoc:   depth17,
			wantCode: richtext.CodeNestingTooDeep,
		},
		{
			name:     "excessive nodes",
			field:    "note",
			rawDoc:   manyNodes.String(),
			wantCode: richtext.CodeTooManyNodes,
		},
		{
			name:     "raw byte ceiling",
			field:    "meaningMnemonic",
			rawDoc:   byteOverflow,
			wantCode: richtext.CodePayloadTooLarge,
		},
		{
			name:     "visible rune cap",
			field:    "meaningMnemonic",
			rawDoc:   runeOverflow,
			wantCode: richtext.CodeTooLong,
		},
	}

	for _, tc := range secCases {
		t.Run(tc.name, func(t *testing.T) {
			rawBody := `{"` + tc.field + `":` + tc.rawDoc + `}`
			rec := doRawReq(t, srv, http.MethodPatch, "/api/v1/me/overlays/"+k.publicID, rawBody, "alice-token")
			if rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("%s = %d, want 422; body=%s", tc.name, rec.Code, rec.Body.String())
			}
			var errResp apiErrorResp
			if err := json.Unmarshal(rec.Body.Bytes(), &errResp); err != nil {
				t.Fatalf("%s unmarshal error: %v", tc.name, err)
			}
			found := false
			for _, iss := range errResp.Issues {
				if iss.Field == tc.field && iss.Code == tc.wantCode {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("%s issues = %+v, want field=%q code=%q", tc.name, errResp.Issues, tc.field, tc.wantCode)
			}
		})
	}
}

func TestOverlaysSearchMatchesPlainTextOnly(t *testing.T) {
	t.Parallel()
	srv, d, _, _ := newOverlayTestServer(t, false)
	k := seedKanji(t, d, "水", "aqua", "Wasser", []sqlcgen.InsertKanjiReadingParams{
		{ReadingType: "on", Reading: "スイ", IsPrimary: 1, IsJoyo: 1, SortOrder: 0},
	})

	putBody := `{"meaningMnemonic":{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Remember "},{"type":"text","text":"river","marks":[{"type":"bold"},{"type":"link","attrs":{"href":"https://example.invalid/secret"}}]},{"type":"text","text":" flow"}]}]},"readingMnemonic":{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"wa"},{"type":"text","text":"ter","marks":[{"type":"bold"}]}]}]},"note":{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Deep blue"}]}]}}`
	putRec := doRawReq(t, srv, http.MethodPut, "/api/v1/me/overlays/"+k.publicID, putBody, "alice-token")
	if putRec.Code != http.StatusOK {
		t.Fatalf("PUT overlay = %d; body=%s", putRec.Code, putRec.Body.String())
	}

	searchCount := func(q string) int {
		t.Helper()
		rec := doRawReq(t, srv, http.MethodGet, "/api/v1/me/overlays?q="+q, "", "alice-token")
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /me/overlays?q=%s = %d; body=%s", q, rec.Code, rec.Body.String())
		}
		var out overlays.OverlayListDTO
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("unmarshal overlay list: %v", err)
		}
		if out.Total != len(out.Items) {
			t.Fatalf("q=%q total=%d != len(items)=%d", q, out.Total, len(out.Items))
		}
		return out.Total
	}

	for _, meta := range []string{"paragraph", "marks", "href", "https", "secret", "bold"} {
		if got := searchCount(meta); got != 0 {
			t.Fatalf("GET /me/overlays?q=%s returned %d hits, want 0 (leaked RichDoc JSON/URL)", meta, got)
		}
	}
	for _, prose := range []string{"Remember%20river%20flow", "water", "Deep%20blue"} {
		if got := searchCount(prose); got != 1 {
			t.Fatalf("GET /me/overlays?q=%s returned %d hits, want 1", prose, got)
		}
	}
}
