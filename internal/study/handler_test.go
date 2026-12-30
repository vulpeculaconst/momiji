package study

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/server"
	"github.com/vulpeculaconst/momiji/pkg/apierr"
)

type staticTokenAuth map[string]authz.Principal

func (a staticTokenAuth) Authenticate(_ context.Context, creds server.AuthCredentials) (authz.Principal, error) {
	if p, found := a[creds.Token]; found {
		return p, nil
	}
	return authz.Anonymous(), nil
}

type stubRateLimiter struct {
	deny bool
}

func (l stubRateLimiter) CheckUserWrite(string) (time.Duration, bool) {
	if l.deny {
		return 12 * time.Second, false
	}
	return 0, true
}

func newHTTPTestServer(t *testing.T, f *studyFixture, limiter RateLimiter, logBuf *bytes.Buffer) http.Handler {
	t.Helper()
	logger := slog.New(slog.DiscardHandler)
	if logBuf != nil {
		logger = slog.New(slog.NewJSONHandler(logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	}

	rotAlice := f.alice
	rotAlice.MustChangePassword = true

	svc := NewService(f.database, logger)
	h := NewHandler(svc, limiter, logger)

	srv, err := server.NewServer(server.Options{
		Health: f.database,
		Logger: logger,
		Authenticator: staticTokenAuth{
			"alice-tok": f.alice,
			"bob-tok":   f.bob,
			"rot-tok":   rotAlice,
		},
		RegisterAPI: func(api huma.API) {
			h.Register(api)
		},
	})
	if err != nil {
		t.Fatalf("server.NewServer: %v", err)
	}
	return srv
}

func doJSONReq(t *testing.T, srv http.Handler, method, target, body, token, contentType string) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != "" {
		buf.WriteString(body)
	}
	req := httptest.NewRequest(method, target, &buf)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if body != "" {
		if contentType == "" {
			contentType = "application/json"
		}
		req.Header.Set("Content-Type", contentType)
	}
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	return rec
}

func TestStudyHTTPLifecycleAndErrors(t *testing.T) {
	t.Parallel()
	f := newStudyFixture(t)
	var logBuf bytes.Buffer
	srv := newHTTPTestServer(t, f, stubRateLimiter{}, &logBuf)

	k1 := f.seedKanji(t, seedKanjiSpec{pub: "kan_http0000001", char: "山", meaningEn: "mountain", on: "サン"})
	k2 := f.seedKanji(t, seedKanjiSpec{pub: "kan_http0000002", char: "川", meaningEn: "river", on: "セン"})
	col := f.seedRootCollection(t, f.alice, "col_httpdeck001", "Nature", "private", "en", []string{"en"})
	f.addItem(t, col, k1, 0, f.alice, "", "")
	f.addItem(t, col, k2, 1, f.alice, "", "")

	rad := f.seedRadical(t, "rad_http0000001", "drop", "丶", "Drop", "")
	radCol := f.seedRootCollection(t, f.alice, "col_httprad0001", "Radicals", "private", "en", []string{"en"})
	f.addItem(t, radCol, rad, 0, f.alice, "", "")
	glyphlessRad := f.seedRadical(t, "rad_httplss0001", "no-glyph", "", "No Glyph", "")
	emptyRadCol := f.seedRootCollection(t, f.alice, "col_httprad0002", "Glyphless Radicals", "private", "en", []string{"en"})
	f.addItem(t, emptyRadCol, glyphlessRad, 0, f.alice, "", "")

	// 401 unauthenticated.
	if rec := doJSONReq(t, srv, http.MethodGet, "/api/v1/study/sessions", "", "", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauth GET = %d %s, want 401", rec.Code, rec.Body.String())
	}

	// 403 mustChangePassword.
	if rec := doJSONReq(t, srv, http.MethodPost, "/api/v1/study/sessions", `{"source":{"kind":"collection","collectionId":"col_httpdeck001"}}`, "rot-tok", ""); rec.Code != http.StatusForbidden {
		t.Fatalf("mustChangePassword POST = %d %s, want 403", rec.Code, rec.Body.String())
	}

	// 403 CSRF cross-origin request with cookie/no bearer.
	csrfReq := httptest.NewRequest(http.MethodPost, "/api/v1/study/sessions", strings.NewReader(`{}`))
	csrfReq.Host = "momiji.local"
	csrfReq.Header.Set("Origin", "https://evil.example")
	csrfReq.Header.Set("Content-Type", "application/json")
	csrfRec := httptest.NewRecorder()
	srv.ServeHTTP(csrfRec, csrfReq)
	if csrfRec.Code != http.StatusForbidden {
		t.Fatalf("CSRF POST = %d %s, want 403", csrfRec.Code, csrfRec.Body.String())
	}

	// 415 unsupported media type.
	if rec := doJSONReq(t, srv, http.MethodPost, "/api/v1/study/sessions", `{}`, "alice-tok", "text/plain"); rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("non-JSON POST = %d %s, want 415", rec.Code, rec.Body.String())
	}

	// 413 oversized body.
	bigBody := `{"source":{"kind":"collection","collectionId":"` + strings.Repeat("a", 2<<20) + `"}}`
	if rec := doJSONReq(t, srv, http.MethodPost, "/api/v1/study/sessions", bigBody, "alice-tok", ""); rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized POST = %d, want 413", rec.Code)
	}

	// 422 null/unknown source.kind discriminator (defense against Huma silent null-discriminator skip).
	for _, bad := range []string{
		`{"source":null}`,
		`{"source":{"kind":null}}`,
		`{"source":{"kind":"unknown"}}`,
	} {
		rec := doJSONReq(t, srv, http.MethodPost, "/api/v1/study/sessions", bad, "alice-tok", "")
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("POST %s = %d %s, want 422", bad, rec.Code, rec.Body.String())
		}
	}

	// 422 glyphless radical-only deck -> study.session.empty_cards.
	if rec := doJSONReq(t, srv, http.MethodPost, "/api/v1/study/sessions", `{"source":{"kind":"collection","collectionId":"col_httprad0002"}}`, "alice-tok", ""); rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "study.session.empty_cards") {
		t.Fatalf("glyphless radical-only POST = %d %s, want 422 study.session.empty_cards", rec.Code, rec.Body.String())
	}

	// 201 Created for glyph-bearing radical-only deck -> radical_naming card.
	radCreateRec := doJSONReq(t, srv, http.MethodPost, "/api/v1/study/sessions", `{"source":{"kind":"collection","collectionId":"col_httprad0001"}}`, "alice-tok", "")
	if radCreateRec.Code != http.StatusCreated {
		t.Fatalf("radical POST = %d %s, want 201", radCreateRec.Code, radCreateRec.Body.String())
	}
	var radCreated StudySessionDetailDTO
	if err := json.Unmarshal(radCreateRec.Body.Bytes(), &radCreated); err != nil {
		t.Fatalf("unmarshal radical session: %v", err)
	}
	if radCreated.CurrentCard.Card == nil || radCreated.CurrentCard.Card.CardType != string(CardRadicalNaming) {
		t.Fatalf("expected radical_naming card, got %+v", radCreated.CurrentCard.Card)
	}
	_ = doJSONReq(t, srv, http.MethodDelete, "/api/v1/study/sessions/"+radCreated.ID, "", "alice-tok", "")

	// 404 private collection concealment for bob.
	if rec := doJSONReq(t, srv, http.MethodPost, "/api/v1/study/sessions", `{"source":{"kind":"collection","collectionId":"col_httpdeck001"}}`, "bob-tok", ""); rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "collection.not_found") {
		t.Fatalf("bob POST private deck = %d %s, want 404 collection.not_found", rec.Code, rec.Body.String())
	}

	// 201 Created + Location + lookahead window.
	createRec := doJSONReq(t, srv, http.MethodPost, "/api/v1/study/sessions", `{"source":{"kind":"collection","collectionId":"col_httpdeck001"}}`, "alice-tok", "")
	if createRec.Code != http.StatusCreated {
		t.Fatalf("create POST = %d %s, want 201", createRec.Code, createRec.Body.String())
	}
	var created StudySessionDetailDTO
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("unmarshal created: %v\nbody=%s", err, createRec.Body.String())
	}
	if loc := createRec.Header().Get("Location"); loc != "/api/v1/study/sessions/"+created.ID {
		t.Fatalf("Location = %q, want %q", loc, "/api/v1/study/sessions/"+created.ID)
	}
	if created.CurrentCard.Card == nil || len(created.UpcomingCards) != 3 {
		t.Fatalf("expected current + 3 upcoming cards, got current=%v upcoming=%d", created.CurrentCard.Card, len(created.UpcomingCards))
	}
	// Verify empty userSynonyms serializes as [] (never null) on meaning cards.
	var rawCreated map[string]any
	if err := json.Unmarshal(createRec.Body.Bytes(), &rawCreated); err != nil {
		t.Fatalf("unmarshal raw created: %v", err)
	}
	var allRawCards []map[string]any
	if cur, ok := rawCreated["currentCard"].(map[string]any); ok {
		allRawCards = append(allRawCards, cur)
	}
	if ups, ok := rawCreated["upcomingCards"].([]any); ok {
		for _, u := range ups {
			if m, ok := u.(map[string]any); ok {
				allRawCards = append(allRawCards, m)
			}
		}
	}
	checkedMeaningJSON := 0
	for _, rc := range allRawCards {
		if rc["cardType"] != string(CardKanjiMeaning) {
			continue
		}
		payload, ok := rc["payload"].(map[string]any)
		if !ok {
			t.Fatalf("missing payload on kanji_meaning card: %+v", rc)
		}
		syns, exists := payload["userSynonyms"]
		if !exists {
			t.Fatalf("expected userSynonyms field on kanji_meaning payload: %+v", payload)
		}
		if _, isSlice := syns.([]any); !isSlice {
			t.Fatalf("expected userSynonyms JSON array (not null), got %T (%v)", syns, syns)
		}
		checkedMeaningJSON++
	}
	if checkedMeaningJSON == 0 {
		t.Fatalf("expected at least one kanji_meaning card in initial window")
	}

	// Cross-user GET session -> 404 study.session_not_found.
	if rec := doJSONReq(t, srv, http.MethodGet, "/api/v1/study/sessions/"+created.ID, "", "bob-tok", ""); rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "study.session_not_found") {
		t.Fatalf("bob GET alice session = %d %s, want 404", rec.Code, rec.Body.String())
	}

	// Bob filtering list by alice's private collection returns empty list (no leak).
	listBobRec := doJSONReq(t, srv, http.MethodGet, "/api/v1/study/sessions?sourceCollectionId=col_httpdeck001", "", "bob-tok", "")
	if listBobRec.Code != http.StatusOK {
		t.Fatalf("bob list = %d %s", listBobRec.Code, listBobRec.Body.String())
	}
	var bobList ListStudySessionsResponseDTO
	if err := json.Unmarshal(listBobRec.Body.Bytes(), &bobList); err != nil {
		t.Fatalf("unmarshal bob list: %v", err)
	}
	if bobList.Total != 0 || len(bobList.Items) != 0 {
		t.Fatalf("expected empty bob list, got %+v", bobList)
	}

	// Alice list finds 1 active session.
	listAliceRec := doJSONReq(t, srv, http.MethodGet, "/api/v1/study/sessions?sourceCollectionId=col_httpdeck001", "", "alice-tok", "")
	if listAliceRec.Code != http.StatusOK {
		t.Fatalf("alice list = %d %s, want 200", listAliceRec.Code, listAliceRec.Body.String())
	}
	var aliceList ListStudySessionsResponseDTO
	if err := json.Unmarshal(listAliceRec.Body.Bytes(), &aliceList); err != nil || aliceList.Total != 1 {
		t.Fatalf("alice list = (%d, %v, %+v)", listAliceRec.Code, err, aliceList)
	}

	// Missing collection filter returns empty 200 without leaking existence.
	missingListRec := doJSONReq(t, srv, http.MethodGet, "/api/v1/study/sessions?sourceCollectionId=col_missing0001", "", "alice-tok", "")
	if missingListRec.Code != http.StatusOK {
		t.Fatalf("missing col list = %d %s, want 200", missingListRec.Code, missingListRec.Body.String())
	}

	// PATCH partial settings works; explicit null fails 422.
	patchRec := doJSONReq(t, srv, http.MethodPatch, "/api/v1/study/sessions/"+created.ID, `{"settings":{"modality":"flip"}}`, "alice-tok", "")
	if patchRec.Code != http.StatusOK {
		t.Fatalf("PATCH = %d %s, want 200", patchRec.Code, patchRec.Body.String())
	}
	var patched StudySessionDetailDTO
	if err := json.Unmarshal(patchRec.Body.Bytes(), &patched); err != nil || patched.Settings.Modality != "flip" || patched.Settings.MeaningStrictness != "any_one" {
		t.Fatalf("unexpected patched settings: %+v err=%v", patched.Settings, err)
	}
	if rec := doJSONReq(t, srv, http.MethodPatch, "/api/v1/study/sessions/"+created.ID, `{"settings":{"modality":null}}`, "alice-tok", ""); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("PATCH null = %d %s, want 422", rec.Code, rec.Body.String())
	}

	// 409 non-current card submission.
	nonCurrID := created.UpcomingCards[0].ID()
	if rec := doJSONReq(t, srv, http.MethodPost, fmt.Sprintf("/api/v1/study/sessions/%s/cards/%s/result", created.ID, nonCurrID), `{"outcome":"correct"}`, "alice-tok", ""); rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "study.card_not_current") {
		t.Fatalf("non-current result = %d %s, want 409 study.card_not_current", rec.Code, rec.Body.String())
	}

	// Complete session via POST .../result (including miss + retry + HTTP attemptKey replays).
	curr := patched
	missID := curr.CurrentCard.Card.ID()
	missRec := doJSONReq(t, srv, http.MethodPost, fmt.Sprintf("/api/v1/study/sessions/%s/cards/%s/result", created.ID, missID), `{"outcome":"dont_know","attemptKey":"m1"}`, "alice-tok", "")
	if missRec.Code != http.StatusOK {
		t.Fatalf("miss result = %d %s", missRec.Code, missRec.Body.String())
	}
	if err := json.Unmarshal(missRec.Body.Bytes(), &curr); err != nil {
		t.Fatalf("unmarshal miss: %v", err)
	}
	// Replay miss attemptKey over HTTP -> 200 without double-counting attempts.
	missReplayRec := doJSONReq(t, srv, http.MethodPost, fmt.Sprintf("/api/v1/study/sessions/%s/cards/%s/result", created.ID, missID), `{"outcome":"dont_know","attemptKey":"m1"}`, "alice-tok", "")
	if missReplayRec.Code != http.StatusOK {
		t.Fatalf("miss replay = %d %s, want 200", missReplayRec.Code, missReplayRec.Body.String())
	}
	var missReplayed StudySessionDetailDTO
	if err := json.Unmarshal(missReplayRec.Body.Bytes(), &missReplayed); err != nil || missReplayed.Progress.TotalAttempts != curr.Progress.TotalAttempts {
		t.Fatalf("miss replay mutated attempts: got %+v want %+v err=%v", missReplayed.Progress, curr.Progress, err)
	}

	var finalCardID string
	for curr.CurrentCard.Card != nil {
		cid := curr.CurrentCard.Card.ID()
		finalCardID = cid
		resRec := doJSONReq(t, srv, http.MethodPost, fmt.Sprintf("/api/v1/study/sessions/%s/cards/%s/result", created.ID, cid), `{"outcome":"correct","overridden":true,"attemptKey":"ok-`+cid+`"}`, "alice-tok", "")
		if resRec.Code != http.StatusOK {
			t.Fatalf("clear %s = %d %s", cid, resRec.Code, resRec.Body.String())
		}
		if err := json.Unmarshal(resRec.Body.Bytes(), &curr); err != nil {
			t.Fatalf("unmarshal clear: %v", err)
		}
	}
	if curr.Status != "completed" || curr.CurrentCard.Card != nil || len(curr.UpcomingCards) != 0 {
		t.Fatalf("expected completed session with null currentCard, got %+v", curr)
	}
	// Replay final completing card over HTTP -> 200 completed.
	finalReplayRec := doJSONReq(t, srv, http.MethodPost, fmt.Sprintf("/api/v1/study/sessions/%s/cards/%s/result", created.ID, finalCardID), `{"outcome":"correct","overridden":true,"attemptKey":"ok-`+finalCardID+`"}`, "alice-tok", "")
	if finalReplayRec.Code != http.StatusOK || !strings.Contains(finalReplayRec.Body.String(), `"status":"completed"`) {
		t.Fatalf("final replay = %d %s, want 200 completed", finalReplayRec.Code, finalReplayRec.Body.String())
	}

	// Abandon on completed session -> 409.
	if rec := doJSONReq(t, srv, http.MethodPost, "/api/v1/study/sessions/"+created.ID+"/abandon", "", "alice-tok", ""); rec.Code != http.StatusConflict {
		t.Fatalf("abandon completed = %d %s, want 409", rec.Code, rec.Body.String())
	}

	// Create second session and abandon it -> 200 abandoned.
	c2Rec := doJSONReq(t, srv, http.MethodPost, "/api/v1/study/sessions", `{"source":{"kind":"collection","collectionId":"col_httpdeck001"}}`, "alice-tok", "")
	if c2Rec.Code != http.StatusCreated {
		t.Fatalf("c2 POST = %d %s, want 201", c2Rec.Code, c2Rec.Body.String())
	}
	var c2 StudySessionDetailDTO
	if err := json.Unmarshal(c2Rec.Body.Bytes(), &c2); err != nil {
		t.Fatalf("unmarshal c2: %v", err)
	}
	abRec := doJSONReq(t, srv, http.MethodPost, "/api/v1/study/sessions/"+c2.ID+"/abandon", "", "alice-tok", "")
	if abRec.Code != http.StatusOK || !strings.Contains(abRec.Body.String(), `"status":"abandoned"`) {
		t.Fatalf("abandon = %d %s", abRec.Code, abRec.Body.String())
	}

	// DELETE -> 204, second DELETE -> 404.
	if rec := doJSONReq(t, srv, http.MethodDelete, "/api/v1/study/sessions/"+c2.ID, "", "alice-tok", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE = %d %s, want 204", rec.Code, rec.Body.String())
	}
	if rec := doJSONReq(t, srv, http.MethodDelete, "/api/v1/study/sessions/"+c2.ID, "", "alice-tok", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("second DELETE = %d %s, want 404", rec.Code, rec.Body.String())
	}

	// Verify structured logs contain expected levels and request_id, zero PII/answers.
	logs := logBuf.String()
	for _, needle := range []string{
		`"level":"INFO","msg":"study session created"`,
		`"level":"INFO","msg":"study session completed"`,
		`"level":"DEBUG","msg":"study card result recorded"`,
		`"level":"DEBUG","msg":"study request rejected"`,
		`"request_id"`,
	} {
		if !strings.Contains(logs, needle) {
			t.Fatalf("expected structured log containing %s, got:\n%s", needle, logs)
		}
	}
	for _, forbidden := range []string{`"alice"`, `"mountain"`, `"サン"`, `"attemptKey"`, `"ok-`} {
		if strings.Contains(logs, forbidden) {
			t.Fatalf("structured logs leaked forbidden value %s:\n%s", forbidden, logs)
		}
	}

	// 429 Rate limited with Retry-After header.
	rlSrv := newHTTPTestServer(t, f, stubRateLimiter{deny: true}, nil)
	rlRec := doJSONReq(t, rlSrv, http.MethodPost, "/api/v1/study/sessions", `{"source":{"kind":"collection","collectionId":"col_httpdeck001"}}`, "alice-tok", "")
	if rlRec.Code != http.StatusTooManyRequests {
		t.Fatalf("rate-limited POST = %d %s, want 429", rlRec.Code, rlRec.Body.String())
	}
	if rlRec.Header().Get("Retry-After") != "12" {
		t.Fatalf("Retry-After = %q, want 12", rlRec.Header().Get("Retry-After"))
	}
	var rlErr apierr.APIError
	if err := json.Unmarshal(rlRec.Body.Bytes(), &rlErr); err != nil || rlErr.Code != "rate_limited" {
		t.Fatalf("unexpected 429 body: %s err=%v", rlRec.Body.String(), err)
	}
}

func TestStudyHTTPKanjiWritingSession(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := newStudyFixture(t)
	srv := newHTTPTestServer(t, f, stubRateLimiter{}, nil)

	kTen := f.seedKanji(t, seedKanjiSpec{
		pub:       "kan_httpwri0001",
		char:      "十",
		meaningEn: "ten",
		on:        "ジュウ",
		kun:       "とお",
	})
	wantPaths := []string{"M10,50 L90,50", "M50,10 L50,90"}
	wq := f.database.WriteQueries()
	for idx, path := range wantPaths {
		if err := wq.InsertKanjiStrokeIgnore(ctx, sqlcgen.InsertKanjiStrokeIgnoreParams{
			KanjiID:     kTen,
			StrokeIndex: int64(idx + 1),
			SvgPath:     path,
		}); err != nil {
			t.Fatalf("InsertKanjiStrokeIgnore(%d): %v", idx+1, err)
		}
	}

	col := f.seedRootCollection(t, f.alice, "col_httpwri0001", "Writing Deck", "private", "en", []string{"en"})
	f.addItem(t, col, kTen, 0, f.alice, "", "")

	createBody := `{"source":{"kind":"collection","collectionId":"col_httpwri0001"},"options":{"cardTypes":["kanji_writing"]}}`
	createRec := doJSONReq(t, srv, http.MethodPost, "/api/v1/study/sessions", createBody, "alice-tok", "")
	if createRec.Code != http.StatusCreated {
		t.Fatalf("POST kanji_writing session = %d %s, want 201", createRec.Code, createRec.Body.String())
	}

	var created StudySessionDetailDTO
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("unmarshal kanji_writing session: %v\nbody=%s", err, createRec.Body.String())
	}
	if created.CurrentCard.Card == nil || created.CurrentCard.Card.CardType != string(CardKanjiWriting) || created.CurrentCard.Card.KanjiWriting == nil {
		t.Fatalf("expected kanji_writing currentCard, got %+v", created.CurrentCard.Card)
	}
	kwCard := created.CurrentCard.Card.KanjiWriting
	if kwCard.Payload.Character != "十" || kwCard.Payload.StrokeCount != 5 {
		t.Fatalf("unexpected kanji_writing character/strokeCount: %+v", kwCard.Payload)
	}
	if len(kwCard.Payload.StrokePaths) != 2 || kwCard.Payload.StrokePaths[0] != wantPaths[0] || kwCard.Payload.StrokePaths[1] != wantPaths[1] {
		t.Fatalf("unexpected strokePaths: %v, want %v", kwCard.Payload.StrokePaths, wantPaths)
	}
	if len(kwCard.Payload.Meanings) != 1 || kwCard.Payload.Meanings[0] != "ten" {
		t.Fatalf("unexpected meanings: %v, want [ten]", kwCard.Payload.Meanings)
	}
	var sawOn, sawKun bool
	for _, r := range kwCard.Payload.Readings {
		if r.ReadingType == "on" && r.Reading == "ジュウ" {
			sawOn = true
		}
		if r.ReadingType == "kun" && r.Reading == "とお" {
			sawKun = true
		}
	}
	if len(kwCard.Payload.Readings) != 2 || !sawOn || !sawKun {
		t.Fatalf("unexpected readings: %+v", kwCard.Payload.Readings)
	}

	// Verify wire JSON exposes strokePaths, meanings, and readings arrays on payload.
	var rawResp map[string]any
	if err := json.Unmarshal(createRec.Body.Bytes(), &rawResp); err != nil {
		t.Fatalf("unmarshal raw response: %v", err)
	}
	rawCard, ok := rawResp["currentCard"].(map[string]any)
	if !ok {
		t.Fatalf("missing currentCard object in raw JSON: %v", rawResp)
	}
	rawPayload, ok := rawCard["payload"].(map[string]any)
	if !ok {
		t.Fatalf("missing payload object in raw JSON: %v", rawCard)
	}
	for _, field := range []string{"strokePaths", "meanings", "readings"} {
		arr, ok := rawPayload[field].([]any)
		if !ok || len(arr) == 0 {
			t.Fatalf("expected non-empty JSON array %q in kanji_writing payload, got %#v", field, rawPayload[field])
		}
	}

	// Record a result on the kanji_writing card and verify session completion.
	resRec := doJSONReq(
		t,
		srv,
		http.MethodPost,
		fmt.Sprintf("/api/v1/study/sessions/%s/cards/%s/result", created.ID, kwCard.ID),
		`{"outcome":"correct","attemptKey":"kw-http-1"}`,
		"alice-tok",
		"",
	)
	if resRec.Code != http.StatusOK {
		t.Fatalf("POST kanji_writing result = %d %s, want 200", resRec.Code, resRec.Body.String())
	}
	var completed StudySessionDetailDTO
	if err := json.Unmarshal(resRec.Body.Bytes(), &completed); err != nil {
		t.Fatalf("unmarshal kanji_writing result: %v", err)
	}
	if completed.Status != "completed" || completed.CurrentCard.Card != nil ||
		completed.Progress.ClearedCards != 1 || completed.Progress.TotalAttempts != 1 {
		t.Fatalf("expected completed kanji_writing session, got %+v", completed)
	}
}

func (c StudyCardDTO) ID() string {
	switch {
	case c.RadicalNaming != nil:
		return c.RadicalNaming.ID
	case c.KanjiMeaning != nil:
		return c.KanjiMeaning.ID
	case c.KanjiReading != nil:
		return c.KanjiReading.ID
	case c.KanjiWriting != nil:
		return c.KanjiWriting.ID
	case c.VocabMeaning != nil:
		return c.VocabMeaning.ID
	case c.VocabReading != nil:
		return c.VocabReading.ID
	default:
		return ""
	}
}

func TestOpenAPIDiscriminatorRefsResolve(t *testing.T) {
	t.Parallel()
	mux := http.NewServeMux()
	api := server.NewAPI(mux, server.APIOptions{})
	NewHandler(nil, nil, nil).Register(api)

	spec := api.OpenAPI()
	var checked int
	var checkSchema func(s *huma.Schema)
	checkSchema = func(s *huma.Schema) {
		if s == nil {
			return
		}
		if s.Discriminator != nil {
			if len(s.OneOf) == 0 {
				t.Fatalf("discriminator on %q has empty oneOf", s.Discriminator.PropertyName)
			}
			for key, ref := range s.Discriminator.Mapping {
				name, ok := strings.CutPrefix(ref, "#/components/schemas/")
				if !ok {
					t.Fatalf("discriminator mapping %q -> %q must use #/components/schemas/ prefix", key, ref)
				}
				if _, exists := spec.Components.Schemas.Map()[name]; !exists {
					t.Fatalf("discriminator mapping %q -> %q not found in components.schemas", key, ref)
				}
				checked++
			}
		}
		for _, sub := range s.OneOf {
			checkSchema(sub)
		}
		checkSchema(s.Items)
		for _, prop := range s.Properties {
			checkSchema(prop)
		}
	}
	for _, s := range spec.Components.Schemas.Map() {
		checkSchema(s)
	}
	for _, pathItem := range spec.Paths {
		for _, op := range []*huma.Operation{pathItem.Get, pathItem.Post, pathItem.Patch, pathItem.Delete} {
			if op == nil {
				continue
			}
			if op.RequestBody != nil {
				for _, mt := range op.RequestBody.Content {
					checkSchema(mt.Schema)
				}
			}
			for _, resp := range op.Responses {
				for _, mt := range resp.Content {
					checkSchema(mt.Schema)
				}
			}
		}
	}
	if checked < 14 {
		t.Fatalf("expected >= 14 verified discriminator mapping refs across study API, got %d", checked)
	}
}
