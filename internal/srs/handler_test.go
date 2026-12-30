package srs

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/server"
	"github.com/vulpeculaconst/momiji/internal/studycard"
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
	denyWrite bool
	denyGrade bool
}

func (l stubRateLimiter) CheckUserWrite(string) (time.Duration, bool) {
	if l.denyWrite {
		return 7 * time.Second, false
	}
	return 0, true
}

func (l stubRateLimiter) CheckUserSRSGrade(string) (time.Duration, bool) {
	if l.denyGrade {
		return 15 * time.Second, false
	}
	return 0, true
}

type testClock struct {
	mu  sync.RWMutex
	now time.Time
}

func newTestClock(t time.Time) *testClock {
	return &testClock{now: t.UTC()}
}

func (c *testClock) Now() time.Time {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.now
}

func (c *testClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func newHTTPTestServer(t *testing.T, f *srsFixture, limiter RateLimiter, clock *testClock, logBuf *bytes.Buffer) http.Handler {
	t.Helper()
	logger := slog.New(slog.DiscardHandler)
	if logBuf != nil {
		logger = slog.New(slog.NewJSONHandler(logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	}

	rotAlice := f.alice
	rotAlice.MustChangePassword = true

	var opts []Option
	if clock != nil {
		opts = append(opts, WithClock(clock.Now))
	}
	svc := NewService(f.database, logger, opts...)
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

func (c SRSLessonCardDTO) ID() string {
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

func (c SRSReviewCardDTO) CardID() string {
	switch {
	case c.RadicalNaming != nil:
		return c.RadicalNaming.CardID
	case c.KanjiMeaning != nil:
		return c.KanjiMeaning.CardID
	case c.KanjiReading != nil:
		return c.KanjiReading.CardID
	case c.KanjiWriting != nil:
		return c.KanjiWriting.CardID
	case c.VocabMeaning != nil:
		return c.VocabMeaning.CardID
	case c.VocabReading != nil:
		return c.VocabReading.CardID
	default:
		return ""
	}
}

func (c SRSReviewCardDTO) Version() int {
	switch {
	case c.RadicalNaming != nil:
		return c.RadicalNaming.Version
	case c.KanjiMeaning != nil:
		return c.KanjiMeaning.Version
	case c.KanjiReading != nil:
		return c.KanjiReading.Version
	case c.KanjiWriting != nil:
		return c.KanjiWriting.Version
	case c.VocabMeaning != nil:
		return c.VocabMeaning.Version
	case c.VocabReading != nil:
		return c.VocabReading.Version
	default:
		return 0
	}
}

func (c SRSReviewCardDTO) IntervalPreviews() SRSIntervalPreviewSetDTO {
	switch {
	case c.RadicalNaming != nil:
		return c.RadicalNaming.IntervalPreviews
	case c.KanjiMeaning != nil:
		return c.KanjiMeaning.IntervalPreviews
	case c.KanjiReading != nil:
		return c.KanjiReading.IntervalPreviews
	case c.KanjiWriting != nil:
		return c.KanjiWriting.IntervalPreviews
	case c.VocabMeaning != nil:
		return c.VocabMeaning.IntervalPreviews
	case c.VocabReading != nil:
		return c.VocabReading.IntervalPreviews
	default:
		return SRSIntervalPreviewSetDTO{}
	}
}

func assertJSONArrayField(t *testing.T, obj map[string]any, field string, path string) {
	t.Helper()
	val, exists := obj[field]
	if !exists {
		t.Fatalf("%s missing field %q in JSON: %+v", path, field, obj)
	}
	if _, ok := val.([]any); !ok {
		t.Fatalf("%s field %q expected JSON array (not null), got %T (%v)", path, field, val, val)
	}
}

func assertErrCode(t *testing.T, rec *httptest.ResponseRecorder, wantStatus int, wantCode string) apierr.APIError {
	t.Helper()
	if rec.Code != wantStatus {
		t.Fatalf("status = %d, want %d; body=%s", rec.Code, wantStatus, rec.Body.String())
	}
	var e apierr.APIError
	if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil {
		t.Fatalf("unmarshal APIError (status=%d body=%s): %v", rec.Code, rec.Body.String(), err)
	}
	if e.Code != wantCode {
		t.Fatalf("error code = %q, want %q; body=%s", e.Code, wantCode, rec.Body.String())
	}
	return e
}

func TestHandlerSRSFullLifecycle(t *testing.T) {
	t.Parallel()
	f := newSRSFixture(t)
	clock := newTestClock(time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC))
	var logBuf bytes.Buffer
	srv := newHTTPTestServer(t, f, stubRateLimiter{}, clock, &logBuf)

	// Seed radical, two kanji (with strokes), and vocab in primary private deck,
	// plus a second deck sharing k2 so suspendUnique=true leaves shared cards active.
	radID := f.seedRadical(t, "rad_http0000001", "drop", "丶", "Drop", "Tropfen")
	k1ID := f.seedKanji(t, seedKanjiSpec{
		pub:       "kan_http0000001",
		char:      "山",
		meaningEn: "mountain",
		meaningDe: "Berg",
		on:        "サン",
		kun:       "やま",
		strokes:   []string{"M50,10 L50,90", "M10,50 L90,50"},
	})
	k2ID := f.seedKanji(t, seedKanjiSpec{
		pub:       "kan_http0000002",
		char:      "川",
		meaningEn: "river",
		on:        "セン",
		kun:       "かわ",
		strokes:   []string{"M20,10 L20,90"},
	})
	v1ID := f.seedVocab(t, seedVocabSpec{
		pub:         "voc_http0000001",
		displayForm: "山川",
		reading:     "やまかわ",
		glossEn:     "mountains and rivers",
	})

	colA := f.seedRootCollection(t, f.alice, "col_httpsrsa001", "Core SRS Deck", "private", "en", []string{"en", "de"})
	f.addItem(t, colA, radID, 0, f.alice)
	f.addItem(t, colA, k1ID, 1, f.alice)
	f.addItem(t, colA, k2ID, 2, f.alice)
	f.addItem(t, colA, v1ID, 3, f.alice)

	colB := f.seedRootCollection(t, f.alice, "col_httpsrsb002", "Shared Deck", "private", "en", []string{"en"})
	f.addItem(t, colB, k2ID, 0, f.alice)

	// 1. GET /api/v1/me/settings/srs (read-only defaults) -> PATCH persist.
	getDefRec := doJSONReq(t, srv, http.MethodGet, "/api/v1/me/settings/srs", "", "alice-tok", "")
	if getDefRec.Code != http.StatusOK {
		t.Fatalf("GET default settings = %d %s", getDefRec.Code, getDefRec.Body.String())
	}
	var defSettings SRSSettingsDTO
	if err := json.Unmarshal(getDefRec.Body.Bytes(), &defSettings); err != nil {
		t.Fatalf("unmarshal default settings: %v", err)
	}
	if !defSettings.IsDefault || defSettings.CreatedAt != nil || defSettings.UpdatedAt != nil || len(defSettings.FSRSWeights) != 21 {
		t.Fatalf("unexpected default settings: %+v", defSettings)
	}

	patchSettingsBody := `{
		"desiredRetention": 0.92,
		"defaultLessonFacetBudget": 12,
		"learningStepMinutes": 10,
		"timezone": "Europe/Berlin",
		"enabledCardTypes": ["radical_naming", "kanji_meaning", "kanji_reading", "kanji_writing", "vocab_meaning", "vocab_reading"]
	}`
	patchSettingsRec := doJSONReq(t, srv, http.MethodPatch, "/api/v1/me/settings/srs", patchSettingsBody, "alice-tok", "")
	if patchSettingsRec.Code != http.StatusOK {
		t.Fatalf("PATCH settings = %d %s", patchSettingsRec.Code, patchSettingsRec.Body.String())
	}
	var savedSettings SRSSettingsDTO
	if err := json.Unmarshal(patchSettingsRec.Body.Bytes(), &savedSettings); err != nil {
		t.Fatalf("unmarshal saved settings: %v", err)
	}
	if savedSettings.IsDefault || savedSettings.DesiredRetention != 0.92 ||
		savedSettings.DefaultLessonFacetBudget != 12 || savedSettings.LearningStepMinutes != 10 ||
		savedSettings.Timezone != "Europe/Berlin" || savedSettings.CreatedAt == nil {
		t.Fatalf("unexpected saved settings: %+v", savedSettings)
	}

	// 2. Enrollments: PUT (idempotent full replace) -> PATCH (including enabledCardTypes: null!) -> GET list.
	putBody := `{
		"status": "active",
		"priority": 1,
		"overrideCardTypes": true,
		"enabledCardTypes": ["radical_naming", "kanji_meaning"],
		"dailyNewFacetsLimit": 25,
		"localeOverride": "de"
	}`
	putRec := doJSONReq(t, srv, http.MethodPut, "/api/v1/srs/enrollments/col_httpsrsa001", putBody, "alice-tok", "")
	if putRec.Code != http.StatusOK {
		t.Fatalf("PUT enrollment = %d %s", putRec.Code, putRec.Body.String())
	}
	var enrA SRSEnrollmentDTO
	if err := json.Unmarshal(putRec.Body.Bytes(), &enrA); err != nil {
		t.Fatalf("unmarshal PUT enrollment: %v", err)
	}
	if !enrA.OverrideCardTypes || !slices.Equal(enrA.EnabledCardTypes, []string{"kanji_meaning", "radical_naming"}) ||
		enrA.DailyNewFacetsLimit == nil || *enrA.DailyNewFacetsLimit != 25 ||
		enrA.LocaleOverride == nil || *enrA.LocaleOverride != "de" {
		t.Fatalf("unexpected PUT enrollment: %+v", enrA)
	}

	// PATCH with enabledCardTypes: null must clear the override (overrideCardTypes=false, inherit global settings).
	patchClearOverrideRec := doJSONReq(t, srv, http.MethodPatch, "/api/v1/srs/enrollments/col_httpsrsa001",
		`{"enabledCardTypes":null,"dailyNewFacetsLimit":null,"localeOverride":null}`, "alice-tok", "")
	if patchClearOverrideRec.Code != http.StatusOK {
		t.Fatalf("PATCH enrollment clear null override = %d %s, want 200", patchClearOverrideRec.Code, patchClearOverrideRec.Body.String())
	}
	var clearedEnr SRSEnrollmentDTO
	if err := json.Unmarshal(patchClearOverrideRec.Body.Bytes(), &clearedEnr); err != nil {
		t.Fatalf("unmarshal cleared enrollment: %v", err)
	}
	if clearedEnr.OverrideCardTypes || len(clearedEnr.EnabledCardTypes) != 0 ||
		len(clearedEnr.EffectiveCardTypes) != 6 ||
		clearedEnr.DailyNewFacetsLimit != nil || clearedEnr.LocaleOverride != nil {
		t.Fatalf("PATCH enabledCardTypes:null did not clear override cleanly: %+v", clearedEnr)
	}

	// Re-apply override then verify standalone PATCH {"enabledCardTypes":null} clears it.
	if rec := doJSONReq(t, srv, http.MethodPatch, "/api/v1/srs/enrollments/col_httpsrsa001",
		`{"overrideCardTypes":true,"enabledCardTypes":["kanji_meaning"]}`, "alice-tok", ""); rec.Code != http.StatusOK {
		t.Fatalf("PATCH re-enable override for standalone null test = %d %s", rec.Code, rec.Body.String())
	}
	standaloneClearRec := doJSONReq(t, srv, http.MethodPatch, "/api/v1/srs/enrollments/col_httpsrsa001",
		`{"enabledCardTypes":null}`, "alice-tok", "")
	if standaloneClearRec.Code != http.StatusOK {
		t.Fatalf("PATCH standalone enabledCardTypes:null = %d %s, want 200", standaloneClearRec.Code, standaloneClearRec.Body.String())
	}
	var standaloneCleared SRSEnrollmentDTO
	if err := json.Unmarshal(standaloneClearRec.Body.Bytes(), &standaloneCleared); err != nil {
		t.Fatalf("unmarshal standalone cleared enrollment: %v", err)
	}
	if standaloneCleared.OverrideCardTypes || len(standaloneCleared.EnabledCardTypes) != 0 || len(standaloneCleared.EffectiveCardTypes) != 6 {
		t.Fatalf("standalone PATCH enabledCardTypes:null did not clear override: %+v", standaloneCleared)
	}

	// Re-apply override then clear using explicit overrideCardTypes:false + enabledCardTypes:null.
	if rec := doJSONReq(t, srv, http.MethodPatch, "/api/v1/srs/enrollments/col_httpsrsa001",
		`{"overrideCardTypes":true,"enabledCardTypes":["kanji_meaning"]}`, "alice-tok", ""); rec.Code != http.StatusOK {
		t.Fatalf("PATCH re-enable override = %d %s", rec.Code, rec.Body.String())
	}
	if rec := doJSONReq(t, srv, http.MethodPatch, "/api/v1/srs/enrollments/col_httpsrsa001",
		`{"overrideCardTypes":false,"enabledCardTypes":null}`, "alice-tok", ""); rec.Code != http.StatusOK {
		t.Fatalf("PATCH overrideCardTypes:false + enabledCardTypes:null = %d %s", rec.Code, rec.Body.String())
	}

	// Enroll deck B too (shares k2).
	if rec := doJSONReq(t, srv, http.MethodPut, "/api/v1/srs/enrollments/col_httpsrsb002", `{"status":"active","priority":2}`, "alice-tok", ""); rec.Code != http.StatusOK {
		t.Fatalf("PUT enrollment B = %d %s", rec.Code, rec.Body.String())
	}

	listEnrRec := doJSONReq(t, srv, http.MethodGet, "/api/v1/srs/enrollments", "", "alice-tok", "")
	if listEnrRec.Code != http.StatusOK {
		t.Fatalf("GET enrollments = %d %s", listEnrRec.Code, listEnrRec.Body.String())
	}
	var enrList ListSRSEnrollmentsResponseDTO
	if err := json.Unmarshal(listEnrRec.Body.Bytes(), &enrList); err != nil || enrList.Total != 2 || len(enrList.Items) != 2 {
		t.Fatalf("unexpected enrollments list: code=%d err=%v body=%s", listEnrRec.Code, err, listEnrRec.Body.String())
	}

	// 3. Global summary & deck summary (verify uniqueActiveCardCount initially 0).
	sumRec := doJSONReq(t, srv, http.MethodGet, "/api/v1/srs/summary", "", "alice-tok", "")
	if sumRec.Code != http.StatusOK {
		t.Fatalf("GET summary = %d %s", sumRec.Code, sumRec.Body.String())
	}
	var globalSum SRSGlobalSummaryDTO
	if err := json.Unmarshal(sumRec.Body.Bytes(), &globalSum); err != nil {
		t.Fatalf("unmarshal global summary: %v", err)
	}
	if globalSum.AvailableLessonsCount == 0 || len(globalSum.EnrolledDecks) != 2 {
		t.Fatalf("unexpected global summary: %+v", globalSum)
	}

	deckSumRec := doJSONReq(t, srv, http.MethodGet, "/api/v1/srs/decks/col_httpsrsa001/summary", "", "alice-tok", "")
	if deckSumRec.Code != http.StatusOK {
		t.Fatalf("GET deck summary = %d %s", deckSumRec.Code, deckSumRec.Body.String())
	}
	var deckSum SRSDeckCoverageSummaryDTO
	if err := json.Unmarshal(deckSumRec.Body.Bytes(), &deckSum); err != nil {
		t.Fatalf("unmarshal deck summary: %v", err)
	}
	if !deckSum.Enrolled || deckSum.TotalEntries != 4 || deckSum.UniqueActiveCardCount != 0 {
		t.Fatalf("unexpected deck summary: %+v", deckSum)
	}

	// 4. Lesson candidates (?includeLocked=true).
	candRec := doJSONReq(t, srv, http.MethodGet, "/api/v1/srs/lessons/candidates?includeLocked=true", "", "alice-tok", "")
	if candRec.Code != http.StatusOK {
		t.Fatalf("GET candidates = %d %s", candRec.Code, candRec.Body.String())
	}
	var cands SRSLessonCandidatesResponseDTO
	if err := json.Unmarshal(candRec.Body.Bytes(), &cands); err != nil {
		t.Fatalf("unmarshal candidates: %v", err)
	}
	if cands.EligibleEntryCount != 4 || len(cands.RecommendedBatch) == 0 {
		t.Fatalf("unexpected candidates: %+v", cands)
	}
	var rawCands map[string]any
	if err := json.Unmarshal(candRec.Body.Bytes(), &rawCands); err != nil {
		t.Fatalf("unmarshal raw candidates: %v", err)
	}
	assertJSONArrayField(t, rawCands, "lockedEntries", "candidates")

	// 5. Create lesson session (201 + Location) covering radical, kanji, and vocab intros.
	createSessionBody := `{
		"collectionId": "col_httpsrsa001",
		"entryIds": ["rad_http0000001", "kan_http0000001", "voc_http0000001"]
	}`
	createRec := doJSONReq(t, srv, http.MethodPost, "/api/v1/srs/lessons/sessions", createSessionBody, "alice-tok", "")
	if createRec.Code != http.StatusCreated {
		t.Fatalf("POST lesson session = %d %s, want 201", createRec.Code, createRec.Body.String())
	}
	var sess SRSLessonSessionDetailDTO
	if err := json.Unmarshal(createRec.Body.Bytes(), &sess); err != nil {
		t.Fatalf("unmarshal created lesson session: %v\nbody=%s", err, createRec.Body.String())
	}
	wantLoc := "/api/v1/srs/lessons/sessions/" + sess.ID
	if loc := createRec.Header().Get("Location"); loc != wantLoc {
		t.Fatalf("Location = %q, want %q", loc, wantLoc)
	}
	if sess.Phase != "intro" || sess.Status != "active" || len(sess.IntroEntries) != 3 {
		t.Fatalf("unexpected created session: phase=%s status=%s intros=%d", sess.Phase, sess.Status, len(sess.IntroEntries))
	}

	// Verify GET returns flat entryKind payload union on introEntries.
	getSessRec := doJSONReq(t, srv, http.MethodGet, "/api/v1/srs/lessons/sessions/"+sess.ID, "", "alice-tok", "")
	if getSessRec.Code != http.StatusOK {
		t.Fatalf("GET lesson session = %d %s", getSessRec.Code, getSessRec.Body.String())
	}
	var rawSess map[string]any
	if err := json.Unmarshal(getSessRec.Body.Bytes(), &rawSess); err != nil {
		t.Fatalf("unmarshal raw lesson session: %v", err)
	}
	rawIntros, ok := rawSess["introEntries"].([]any)
	if !ok || len(rawIntros) != 3 {
		t.Fatalf("expected 3 introEntries, got %#v", rawSess["introEntries"])
	}
	seenKinds := make(map[string]bool)
	for _, item := range rawIntros {
		entry := item.(map[string]any)
		payload := entry["payload"].(map[string]any)
		kind, _ := payload["entryKind"].(string)
		seenKinds[kind] = true
		if kind == "" || kind != entry["entryKind"] {
			t.Fatalf("flat entryKind mismatch: entry=%v payload=%v", entry["entryKind"], payload["entryKind"])
		}
		rawFacets, ok := entry["targetFacets"].([]any)
		if !ok || len(rawFacets) == 0 {
			t.Fatalf("expected non-empty targetFacets array on intro entry %v, got %#v", entry["entryId"], entry["targetFacets"])
		}
		for _, rf := range rawFacets {
			fm, ok := rf.(map[string]any)
			if !ok || fm["cardType"] == "" || fm["facetKey"] == "" {
				t.Fatalf("invalid targetFacet item: %#v", rf)
			}
		}
	}
	for _, wantKind := range []string{"radical", "kanji", "vocab"} {
		if !seenKinds[wantKind] {
			t.Fatalf("missing intro entryKind %q in %v", wantKind, seenKinds)
		}
	}

	// PATCH introIndex -> 200.
	patchSessRec := doJSONReq(t, srv, http.MethodPatch, "/api/v1/srs/lessons/sessions/"+sess.ID, `{"introIndex":1}`, "alice-tok", "")
	if patchSessRec.Code != http.StatusOK {
		t.Fatalf("PATCH lesson session = %d %s", patchSessRec.Code, patchSessRec.Body.String())
	}
	var patchedSess SRSLessonSessionDetailDTO
	if err := json.Unmarshal(patchSessRec.Body.Bytes(), &patchedSess); err != nil || patchedSess.IntroIndex != 1 {
		t.Fatalf("unexpected PATCH lesson session: err=%v introIndex=%d", err, patchedSess.IntroIndex)
	}

	// Submitting a quiz card before start-quiz -> 409 srs.lesson_quiz_not_started.
	earlyCardID := sess.CurrentCard.Card.ID()
	earlyRec := doJSONReq(t, srv, http.MethodPost,
		fmt.Sprintf("/api/v1/srs/lessons/sessions/%s/cards/%s/result", sess.ID, earlyCardID),
		`{"outcome":"correct"}`, "alice-tok", "")
	assertErrCode(t, earlyRec, http.StatusConflict, "srs.lesson_quiz_not_started")

	// POST /start-quiz twice (idempotent repeat).
	for attempt := range 2 {
		sqRec := doJSONReq(t, srv, http.MethodPost, "/api/v1/srs/lessons/sessions/"+sess.ID+"/start-quiz", "", "alice-tok", "")
		if sqRec.Code != http.StatusOK {
			t.Fatalf("start-quiz attempt %d = %d %s", attempt+1, sqRec.Code, sqRec.Body.String())
		}
		if err := json.Unmarshal(sqRec.Body.Bytes(), &sess); err != nil {
			t.Fatalf("unmarshal start-quiz: %v", err)
		}
		if sess.Phase != "quiz" {
			t.Fatalf("expected phase=quiz after start-quiz attempt %d, got %q", attempt+1, sess.Phase)
		}
	}

	// Non-current card submission -> 409 srs.lesson_card_not_current.
	if len(sess.UpcomingCards) == 0 {
		t.Fatal("expected upcomingCards in lesson session")
	}
	nonCurrID := sess.UpcomingCards[0].ID()
	nonCurrRec := doJSONReq(t, srv, http.MethodPost,
		fmt.Sprintf("/api/v1/srs/lessons/sessions/%s/cards/%s/result", sess.ID, nonCurrID),
		`{"outcome":"correct"}`, "alice-tok", "")
	assertErrCode(t, nonCurrRec, http.StatusConflict, "srs.lesson_card_not_current")

	// Incorrect answer triggers retry re-insertion.
	wrongCardID := sess.CurrentCard.Card.ID()
	totalBefore := sess.Progress.TotalCards
	wrongRec := doJSONReq(t, srv, http.MethodPost,
		fmt.Sprintf("/api/v1/srs/lessons/sessions/%s/cards/%s/result", sess.ID, wrongCardID),
		`{"outcome":"incorrect","attemptKey":"l-miss-1"}`, "alice-tok", "")
	if wrongRec.Code != http.StatusOK {
		t.Fatalf("incorrect lesson result = %d %s", wrongRec.Code, wrongRec.Body.String())
	}
	if err := json.Unmarshal(wrongRec.Body.Bytes(), &sess); err != nil {
		t.Fatalf("unmarshal incorrect lesson result: %v", err)
	}
	if sess.Progress.ClearedCards != 0 || sess.Progress.RemainingCards != totalBefore {
		t.Fatalf("expected retry to keep remainingCards=%d cleared=0, got %+v", totalBefore, sess.Progress)
	}

	// Clear remaining cards to graduate.
	var finalCardID, finalAttemptKey string
	step := 0
	for sess.CurrentCard.Card != nil {
		cid := sess.CurrentCard.Card.ID()
		step++
		key := fmt.Sprintf("l-ok-%d", step)
		finalCardID = cid
		finalAttemptKey = key
		resRec := doJSONReq(t, srv, http.MethodPost,
			fmt.Sprintf("/api/v1/srs/lessons/sessions/%s/cards/%s/result", sess.ID, cid),
			fmt.Sprintf(`{"outcome":"correct","attemptKey":"%s"}`, key), "alice-tok", "")
		if resRec.Code != http.StatusOK {
			t.Fatalf("lesson card %s result = %d %s", cid, resRec.Code, resRec.Body.String())
		}
		if err := json.Unmarshal(resRec.Body.Bytes(), &sess); err != nil {
			t.Fatalf("unmarshal lesson result: %v", err)
		}
	}
	if sess.Status != "completed" || sess.CurrentCard.Card != nil || sess.Graduation == nil || sess.Graduation.GraduatedCount != 7 {
		t.Fatalf("expected completed session graduating 7 cards, got status=%s grad=%+v", sess.Status, sess.Graduation)
	}

	// AttemptKey replay on final completing card -> 200 completed without double graduation.
	replayLessonRec := doJSONReq(t, srv, http.MethodPost,
		fmt.Sprintf("/api/v1/srs/lessons/sessions/%s/cards/%s/result", sess.ID, finalCardID),
		fmt.Sprintf(`{"outcome":"correct","attemptKey":"%s"}`, finalAttemptKey), "alice-tok", "")
	if replayLessonRec.Code != http.StatusOK {
		t.Fatalf("replay final lesson result = %d %s", replayLessonRec.Code, replayLessonRec.Body.String())
	}
	var replayedSess SRSLessonSessionDetailDTO
	if err := json.Unmarshal(replayLessonRec.Body.Bytes(), &replayedSess); err != nil {
		t.Fatalf("unmarshal replayed lesson result: %v", err)
	}
	if replayedSess.Status != "completed" || replayedSess.Progress.TotalAttempts != sess.Progress.TotalAttempts {
		t.Fatalf("final lesson replay mutated progress: got %+v want %+v", replayedSess.Progress, sess.Progress)
	}

	// Abandon on completed session -> 409 srs.lesson_session_not_active.
	abandonDoneRec := doJSONReq(t, srv, http.MethodPost, "/api/v1/srs/lessons/sessions/"+sess.ID+"/abandon", "", "alice-tok", "")
	assertErrCode(t, abandonDoneRec, http.StatusConflict, "srs.lesson_session_not_active")

	// List lesson sessions & delete completed session.
	listSessRec := doJSONReq(t, srv, http.MethodGet, "/api/v1/srs/lessons/sessions?status=all", "", "alice-tok", "")
	if listSessRec.Code != http.StatusOK {
		t.Fatalf("GET lesson sessions = %d %s", listSessRec.Code, listSessRec.Body.String())
	}
	var sessList ListSRSLessonSessionsResponseDTO
	if err := json.Unmarshal(listSessRec.Body.Bytes(), &sessList); err != nil || sessList.Total != 1 {
		t.Fatalf("unexpected lesson sessions list: err=%v total=%d", err, sessList.Total)
	}
	if rec := doJSONReq(t, srv, http.MethodDelete, "/api/v1/srs/lessons/sessions/"+sess.ID, "", "alice-tok", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE lesson session = %d %s, want 204", rec.Code, rec.Body.String())
	}
	if rec := doJSONReq(t, srv, http.MethodDelete, "/api/v1/srs/lessons/sessions/"+sess.ID, "", "alice-tok", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("second DELETE lesson session = %d %s, want 404", rec.Code, rec.Body.String())
	}

	// Create second lesson session (auto-batch on k2) and abandon it -> 200 abandoned.
	c2Rec := doJSONReq(t, srv, http.MethodPost, "/api/v1/srs/lessons/sessions",
		`{"collectionId":"col_httpsrsb002"}`, "alice-tok", "")
	if c2Rec.Code != http.StatusCreated {
		t.Fatalf("POST session 2 = %d %s", c2Rec.Code, c2Rec.Body.String())
	}
	var sess2 SRSLessonSessionDetailDTO
	if err := json.Unmarshal(c2Rec.Body.Bytes(), &sess2); err != nil {
		t.Fatalf("unmarshal session 2: %v", err)
	}
	abRec := doJSONReq(t, srv, http.MethodPost, "/api/v1/srs/lessons/sessions/"+sess2.ID+"/abandon", "", "alice-tok", "")
	if abRec.Code != http.StatusOK {
		t.Fatalf("abandon session 2 = %d %s", abRec.Code, abRec.Body.String())
	}
	if !strings.Contains(abRec.Body.String(), `"status":"abandoned"`) {
		t.Fatalf("expected abandoned status, got %s", abRec.Body.String())
	}

	// 6. Triage: includeGraduated defaults to false so graduated entry is skipped; unlearned k2 is suspended.
	triageGradRec := doJSONReq(t, srv, http.MethodPost, "/api/v1/srs/lessons/triage",
		`{"collectionId":"col_httpsrsa001","items":[{"entryId":"rad_http0000001"}],"action":"mark_known"}`, "alice-tok", "")
	if triageGradRec.Code != http.StatusOK {
		t.Fatalf("POST triage graduated = %d %s", triageGradRec.Code, triageGradRec.Body.String())
	}
	var triageGrad SRSTriageResultDTO
	if err := json.Unmarshal(triageGradRec.Body.Bytes(), &triageGrad); err != nil {
		t.Fatalf("unmarshal triage graduated: %v", err)
	}
	if triageGrad.UpdatedCount != 0 || triageGrad.SkippedGraduatedCount != 1 {
		t.Fatalf("expected triage default includeGraduated=false to skip graduated card, got %+v", triageGrad)
	}

	triageNewRec := doJSONReq(t, srv, http.MethodPost, "/api/v1/srs/lessons/triage",
		`{"collectionId":"col_httpsrsa001","items":[{"entryId":"kan_http0000002","facetKeys":["meaning"]}],"action":"suspend"}`, "alice-tok", "")
	if triageNewRec.Code != http.StatusOK {
		t.Fatalf("POST triage new = %d %s", triageNewRec.Code, triageNewRec.Body.String())
	}
	var triageNew SRSTriageResultDTO
	if err := json.Unmarshal(triageNewRec.Body.Bytes(), &triageNew); err != nil || triageNew.UpdatedCount != 1 {
		t.Fatalf("unexpected triage new result: err=%v res=%+v", err, triageNew)
	}

	// 7. Advance clock past learningStepMinutes (10m) so graduated cards are due for review.
	clock.Advance(15 * time.Minute)
	queueRec := doJSONReq(t, srv, http.MethodGet, "/api/v1/srs/reviews/queue?limit=20", "", "alice-tok", "")
	if queueRec.Code != http.StatusOK {
		t.Fatalf("GET review queue = %d %s", queueRec.Code, queueRec.Body.String())
	}
	var queue SRSReviewQueueResponseDTO
	if err := json.Unmarshal(queueRec.Body.Bytes(), &queue); err != nil {
		t.Fatalf("unmarshal review queue: %v", err)
	}
	if queue.Total == 0 || len(queue.Items) == 0 || queue.AsOf.IsZero() {
		t.Fatalf("expected due review cards in queue, got %+v", queue)
	}
	firstCard := queue.Items[0]
	previews := firstCard.IntervalPreviews()
	if previews.Again.Rating != "again" || previews.Hard.Rating != "hard" ||
		previews.Good.Rating != "good" || previews.Easy.Rating != "easy" {
		t.Fatalf("expected 4-rating intervalPreviews, got %+v", previews)
	}

	// Grade review card (replayed: false), then replay attemptKey (replayed: true).
	gradeBody := fmt.Sprintf(`{"rating":"good","modality":"typed","durationMs":1200,"attemptKey":"g-1","expectedVersion":%d}`, firstCard.Version())
	gradeRec := doJSONReq(t, srv, http.MethodPost, "/api/v1/srs/reviews/"+firstCard.CardID()+"/grade", gradeBody, "alice-tok", "")
	if gradeRec.Code != http.StatusOK {
		t.Fatalf("POST grade = %d %s", gradeRec.Code, gradeRec.Body.String())
	}
	var graded GradeSRSReviewResponseDTO
	if err := json.Unmarshal(gradeRec.Body.Bytes(), &graded); err != nil {
		t.Fatalf("unmarshal grade: %v", err)
	}
	if graded.Replayed || graded.Version != firstCard.Version()+1 || graded.ReviewLogID == "" {
		t.Fatalf("unexpected grade response: %+v", graded)
	}

	replayGradeRec := doJSONReq(t, srv, http.MethodPost, "/api/v1/srs/reviews/"+firstCard.CardID()+"/grade", gradeBody, "alice-tok", "")
	if replayGradeRec.Code != http.StatusOK {
		t.Fatalf("POST grade replay = %d %s", replayGradeRec.Code, replayGradeRec.Body.String())
	}
	var replayedGrade GradeSRSReviewResponseDTO
	if err := json.Unmarshal(replayGradeRec.Body.Bytes(), &replayedGrade); err != nil {
		t.Fatalf("unmarshal grade replay: %v", err)
	}
	if !replayedGrade.Replayed || replayedGrade.ReviewLogID != graded.ReviewLogID || replayedGrade.Version != graded.Version {
		t.Fatalf("unexpected grade replay response: got %+v want %+v", replayedGrade, graded)
	}

	// Stale expectedVersion -> 409 srs.card_stale.
	staleRec := doJSONReq(t, srv, http.MethodPost, "/api/v1/srs/reviews/"+firstCard.CardID()+"/grade",
		fmt.Sprintf(`{"rating":"good","modality":"typed","expectedVersion":%d}`, firstCard.Version()), "alice-tok", "")
	assertErrCode(t, staleRec, http.StatusConflict, "srs.card_stale")

	// 8. List cards with keyset cursor pagination (limit=1).
	page1Rec := doJSONReq(t, srv, http.MethodGet, "/api/v1/srs/cards?limit=1", "", "alice-tok", "")
	if page1Rec.Code != http.StatusOK {
		t.Fatalf("GET cards page 1 = %d %s", page1Rec.Code, page1Rec.Body.String())
	}
	var page1 ListSRSCardsResponseDTO
	if err := json.Unmarshal(page1Rec.Body.Bytes(), &page1); err != nil {
		t.Fatalf("unmarshal cards page 1: %v", err)
	}
	if len(page1.Items) != 1 || page1.NextCursor == "" || page1.Total < 2 {
		t.Fatalf("unexpected cards page 1: %+v", page1)
	}
	page2Rec := doJSONReq(t, srv, http.MethodGet, "/api/v1/srs/cards?limit=1&cursor="+page1.NextCursor, "", "alice-tok", "")
	if page2Rec.Code != http.StatusOK {
		t.Fatalf("GET cards page 2 = %d %s", page2Rec.Code, page2Rec.Body.String())
	}
	var page2 ListSRSCardsResponseDTO
	if err := json.Unmarshal(page2Rec.Body.Bytes(), &page2); err != nil {
		t.Fatalf("unmarshal cards page 2: %v", err)
	}
	if len(page2.Items) != 1 || page2.Items[0].CardID == page1.Items[0].CardID {
		t.Fatalf("cursor pagination duplicated or missed card: p1=%s p2=%+v", page1.Items[0].CardID, page2.Items)
	}

	// 9. PATCH /api/v1/srs/cards/{cardId}: suspend -> 409 not reviewable -> unsuspend -> mark_known -> 409 not reviewable -> reset.
	targetCardID := firstCard.CardID()
	for _, tc := range []struct {
		action    string
		wantStat  string
		wantGrad  bool
		wantGenGe int
	}{
		{"suspend", "suspended", true, 1},
		{"unsuspend", "active", true, 1},
		{"mark_known", "known", true, 1},
		{"reset", "active", false, 2},
	} {
		rec := doJSONReq(t, srv, http.MethodPatch, "/api/v1/srs/cards/"+targetCardID,
			fmt.Sprintf(`{"action":"%s"}`, tc.action), "alice-tok", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("PATCH card %s = %d %s", tc.action, rec.Code, rec.Body.String())
		}
		var updated SRSCardSummaryDTO
		if err := json.Unmarshal(rec.Body.Bytes(), &updated); err != nil {
			t.Fatalf("unmarshal PATCH card %s: %v", tc.action, err)
		}
		if updated.Status != tc.wantStat || updated.Graduated != tc.wantGrad || updated.CardGeneration < tc.wantGenGe {
			t.Fatalf("PATCH card %s unexpected result: %+v", tc.action, updated)
		}
		if tc.action == "suspend" || tc.action == "mark_known" {
			nrRec := doJSONReq(t, srv, http.MethodPost, "/api/v1/srs/reviews/"+targetCardID+"/grade",
				`{"rating":"good","modality":"typed"}`, "alice-tok", "")
			assertErrCode(t, nrRec, http.StatusConflict, "srs.card_not_reviewable")
		}
	}

	// Seed a graduated card on shared k2 (present in colA and colB) before un-enrolling colA.
	f.seedGraduatedCard(t, f.alice, k2ID, studycard.CardKanjiReading, "reading:on", "review", clock.Now().Add(-time.Hour), clock.Now().Add(-24*time.Hour), nil, &colA)

	deckSumBeforeDel := doJSONReq(t, srv, http.MethodGet, "/api/v1/srs/decks/col_httpsrsa001/summary", "", "alice-tok", "")
	if deckSumBeforeDel.Code != http.StatusOK {
		t.Fatalf("GET deck summary before delete = %d %s", deckSumBeforeDel.Code, deckSumBeforeDel.Body.String())
	}
	var sumBefore SRSDeckCoverageSummaryDTO
	if err := json.Unmarshal(deckSumBeforeDel.Body.Bytes(), &sumBefore); err != nil {
		t.Fatalf("unmarshal deck summary before delete: %v", err)
	}
	if sumBefore.UniqueActiveCardCount == 0 {
		t.Fatalf("expected non-zero uniqueActiveCardCount for colA before delete, got %+v", sumBefore)
	}

	// 10. DELETE /api/v1/srs/enrollments/{collectionId}?suspendUnique=true -> 204.
	delEnrRec := doJSONReq(t, srv, http.MethodDelete, "/api/v1/srs/enrollments/col_httpsrsa001?suspendUnique=true", "", "alice-tok", "")
	if delEnrRec.Code != http.StatusNoContent {
		t.Fatalf("DELETE enrollment = %d %s, want 204", delEnrRec.Code, delEnrRec.Body.String())
	}

	// Shared k2 reading:on card must still be active; unique radical card must be suspended.
	k2Card, err := f.database.ReadQueries().GetOwnSRSCardByEntryFacet(t.Context(), sqlcgen.GetOwnSRSCardByEntryFacetParams{
		UserID:   f.alice.UserID.Int64(),
		EntryID:  k2ID,
		FacetKey: "reading:on",
	})
	if err != nil {
		t.Fatalf("query shared k2 card: %v", err)
	}
	radCard, err := f.database.ReadQueries().GetOwnSRSCardByEntryFacet(t.Context(), sqlcgen.GetOwnSRSCardByEntryFacetParams{
		UserID:   f.alice.UserID.Int64(),
		EntryID:  radID,
		FacetKey: "name",
	})
	if err != nil {
		t.Fatalf("query unique rad card: %v", err)
	}
	if k2Card.Status != string(CardActive) {
		t.Fatalf("shared card status = %q, want active", k2Card.Status)
	}
	if radCard.Status != string(CardSuspended) {
		t.Fatalf("unique card status = %q, want suspended", radCard.Status)
	}

	// Verify structured logs carry request_id, opaque user_id (PublicID, never numeric PK), and leak zero PII/answers.
	logs := logBuf.String()
	if !strings.Contains(logs, `"request_id"`) {
		t.Fatalf("expected request_id in structured logs:\n%s", logs)
	}
	wantUserAttr := fmt.Sprintf(`"user_id":%q`, f.alice.PublicID)
	if !strings.Contains(logs, wantUserAttr) {
		t.Fatalf("expected opaque %s in structured logs:\n%s", wantUserAttr, logs)
	}
	numericUserAttr := fmt.Sprintf(`"user_id":%d`, f.alice.UserID.Int64())
	if strings.Contains(logs, numericUserAttr) {
		t.Fatalf("structured logs leaked numeric DB PK %s:\n%s", numericUserAttr, logs)
	}
	for _, forbidden := range []string{`"alice"`, `"mountain"`, `"やま"`, `"attemptKey"`, `"l-miss-1"`, `"g-1"`} {
		if strings.Contains(logs, forbidden) {
			t.Fatalf("structured logs leaked forbidden value %s:\n%s", forbidden, logs)
		}
	}
}

func TestHandlerSRSSecurityAndErrorMatrix(t *testing.T) {
	t.Parallel()
	f := newSRSFixture(t)
	clock := newTestClock(time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC))
	srv := newHTTPTestServer(t, f, stubRateLimiter{}, clock, nil)

	radID := f.seedRadical(t, "rad_sec00000001", "line", "丨", "Line", "")
	k1ID := f.seedKanji(t, seedKanjiSpec{pub: "kan_sec00000001", char: "木", meaningEn: "tree", on: "モク"})
	col := f.seedRootCollection(t, f.alice, "col_secpriv0001", "Alice Private", "private", "en", []string{"en"})
	f.addItem(t, col, radID, 0, f.alice)
	f.addItem(t, col, k1ID, 1, f.alice)
	f.seedGraduatedCard(t, f.alice, k1ID, studycard.CardKanjiMeaning, "meaning", "review", clock.Now().Add(-time.Hour), clock.Now().Add(-24*time.Hour), nil, &col)

	aliceCard, err := f.database.ReadQueries().GetOwnSRSCardByEntryFacet(t.Context(), sqlcgen.GetOwnSRSCardByEntryFacetParams{
		UserID:   f.alice.UserID.Int64(),
		EntryID:  k1ID,
		FacetKey: "meaning",
	})
	if err != nil {
		t.Fatalf("get alice card: %v", err)
	}

	// Alice enrolls col and creates a session so Bob can attempt cross-user reads/writes.
	if rec := doJSONReq(t, srv, http.MethodPut, "/api/v1/srs/enrollments/col_secpriv0001", `{"status":"active"}`, "alice-tok", ""); rec.Code != http.StatusOK {
		t.Fatalf("alice enroll = %d %s", rec.Code, rec.Body.String())
	}
	sessRec := doJSONReq(t, srv, http.MethodPost, "/api/v1/srs/lessons/sessions", `{"collectionId":"col_secpriv0001"}`, "alice-tok", "")
	if sessRec.Code != http.StatusCreated {
		t.Fatalf("alice create lesson session = %d %s", sessRec.Code, sessRec.Body.String())
	}
	var aliceSess SRSLessonSessionDetailDTO
	if err := json.Unmarshal(sessRec.Body.Bytes(), &aliceSess); err != nil {
		t.Fatalf("unmarshal alice session: %v", err)
	}

	// Non-null empty arrays on fresh user Bob.
	for _, tc := range []struct {
		path   string
		fields []string
	}{
		{"/api/v1/srs/enrollments", []string{"items"}},
		{"/api/v1/srs/summary", []string{"enrolledDecks"}},
		{"/api/v1/srs/lessons/candidates?includeLocked=true", []string{"recommendedBatch", "lockedEntries"}},
		{"/api/v1/srs/lessons/sessions", []string{"items"}},
		{"/api/v1/srs/reviews/queue", []string{"items"}},
		{"/api/v1/srs/cards", []string{"items"}},
	} {
		rec := doJSONReq(t, srv, http.MethodGet, tc.path, "", "bob-tok", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("bob GET %s = %d %s", tc.path, rec.Code, rec.Body.String())
		}
		var obj map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &obj); err != nil {
			t.Fatalf("unmarshal bob GET %s: %v", tc.path, err)
		}
		for _, field := range tc.fields {
			assertJSONArrayField(t, obj, field, "bob GET "+tc.path)
		}
	}

	// 401 unauthenticated on protected routes.
	for _, tc := range []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodGet, "/api/v1/me/settings/srs", ""},
		{http.MethodPatch, "/api/v1/me/settings/srs", `{}`},
		{http.MethodGet, "/api/v1/srs/summary", ""},
		{http.MethodGet, "/api/v1/srs/enrollments", ""},
		{http.MethodGet, "/api/v1/srs/reviews/queue", ""},
		{http.MethodGet, "/api/v1/srs/cards", ""},
	} {
		rec := doJSONReq(t, srv, tc.method, tc.path, tc.body, "", "")
		assertErrCode(t, rec, http.StatusUnauthorized, "auth.unauthorized")
	}

	// 403 mustChangePassword.
	rotRec := doJSONReq(t, srv, http.MethodPatch, "/api/v1/me/settings/srs", `{"desiredRetention":0.9}`, "rot-tok", "")
	if rotRec.Code != http.StatusForbidden {
		t.Fatalf("mustChangePassword PATCH = %d %s, want 403", rotRec.Code, rotRec.Body.String())
	}

	// 403 CSRF cross-origin request via Sec-Fetch-Site: cross-site.
	csrfReq := httptest.NewRequest(http.MethodPatch, "/api/v1/me/settings/srs", strings.NewReader(`{}`))
	csrfReq.Host = "momiji.local"
	csrfReq.Header.Set("Sec-Fetch-Site", "cross-site")
	csrfReq.Header.Set("Content-Type", "application/json")
	csrfRec := httptest.NewRecorder()
	srv.ServeHTTP(csrfRec, csrfReq)
	if csrfRec.Code != http.StatusForbidden {
		t.Fatalf("CSRF Sec-Fetch-Site PATCH = %d %s, want 403", csrfRec.Code, csrfRec.Body.String())
	}

	// 404 private-deck & cross-user concealment.
	for _, tc := range []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodGet, "/api/v1/srs/decks/col_secpriv0001/summary", ""},
		{http.MethodPut, "/api/v1/srs/enrollments/col_secpriv0001", `{"status":"active"}`},
		{http.MethodPatch, "/api/v1/srs/enrollments/col_secpriv0001", `{"status":"paused"}`},
		{http.MethodDelete, "/api/v1/srs/enrollments/col_secpriv0001", ""},
		{http.MethodGet, "/api/v1/srs/lessons/sessions?collectionId=col_secpriv0001", ""},
		{http.MethodGet, "/api/v1/srs/lessons/sessions/" + aliceSess.ID, ""},
		{http.MethodPost, "/api/v1/srs/reviews/" + aliceCard.PublicID + "/grade", `{"rating":"good","modality":"typed"}`},
		{http.MethodPatch, "/api/v1/srs/cards/" + aliceCard.PublicID, `{"action":"suspend"}`},
	} {
		rec := doJSONReq(t, srv, tc.method, tc.path, tc.body, "bob-tok", "")
		if rec.Code != http.StatusNotFound {
			t.Fatalf("bob %s %s = %d %s, want 404", tc.method, tc.path, rec.Code, rec.Body.String())
		}
	}

	// 403 DELETE /enrollments/<revoked>?suspendUnique=true (never probes revoked deck membership).
	sharedRevCol := f.seedRootCollection(t, f.alice, "col_secrev00001", "Alice Shared Then Revoked", "private", "en", []string{"en"})
	f.addItem(t, sharedRevCol, k1ID, 0, f.alice)
	f.addMember(t, sharedRevCol, f.bob, "viewer")
	if rec := doJSONReq(t, srv, http.MethodPut, "/api/v1/srs/enrollments/col_secrev00001", `{"status":"active"}`, "bob-tok", ""); rec.Code != http.StatusOK {
		t.Fatalf("bob enroll shared deck = %d %s, want 200", rec.Code, rec.Body.String())
	}
	f.removeMember(t, sharedRevCol, f.bob)
	if rec := doJSONReq(t, srv, http.MethodDelete, "/api/v1/srs/enrollments/col_secrev00001?suspendUnique=true", "", "bob-tok", ""); rec.Code != http.StatusForbidden {
		t.Fatalf("bob DELETE revoked?suspendUnique=true = %d %s, want 403", rec.Code, rec.Body.String())
	}

	// 415 unsupported media type.
	if rec := doJSONReq(t, srv, http.MethodPatch, "/api/v1/me/settings/srs", `{}`, "alice-tok", "text/plain"); rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("non-JSON PATCH = %d %s, want 415", rec.Code, rec.Body.String())
	}

	// 413 payload too large.
	bigBody := `{"timezone":"` + strings.Repeat("a", 2<<20) + `"}`
	if rec := doJSONReq(t, srv, http.MethodPatch, "/api/v1/me/settings/srs", bigBody, "alice-tok", ""); rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized PATCH = %d, want 413", rec.Code)
	}

	// 422 validation errors with issues[].
	for _, tc := range []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{"desiredRetention explicit null", http.MethodPatch, "/api/v1/me/settings/srs", `{"desiredRetention":null}`},
		{"empty enabledCardTypes", http.MethodPatch, "/api/v1/me/settings/srs", `{"enabledCardTypes":[]}`},
		{"fsrsWeights wrong length", http.MethodPatch, "/api/v1/me/settings/srs", `{"fsrsWeights":[0.1,0.2]}`},
		{"fsrsWeights out of bounds", http.MethodPatch, "/api/v1/me/settings/srs", `{"fsrsWeights":[-1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1]}`},
		{"timezone Local rejected", http.MethodPatch, "/api/v1/me/settings/srs", `{"timezone":"Local"}`},
		{"overrideCardTypes true with null enabledCardTypes", http.MethodPatch, "/api/v1/srs/enrollments/col_secpriv0001", `{"overrideCardTypes":true,"enabledCardTypes":null}`},
		{"overrideCardTypes false with enabledCardTypes", http.MethodPut, "/api/v1/srs/enrollments/col_secpriv0001", `{"overrideCardTypes":false,"enabledCardTypes":["kanji_meaning"]}`},
		{"enrollment priority above cap", http.MethodPut, "/api/v1/srs/enrollments/col_secpriv0001", `{"priority":1000001}`},
		{"mutually exclusive facetBudget and entryIds", http.MethodPost, "/api/v1/srs/lessons/sessions", `{"facetBudget":10,"entryIds":["rad_sec00000001"]}`},
		{"bad cursor", http.MethodGet, "/api/v1/srs/cards?cursor=not-a-valid-cursor!", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := doJSONReq(t, srv, tc.method, tc.path, tc.body, "alice-tok", "")
			if rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("%s %s %s = %d %s, want 422", tc.method, tc.path, tc.body, rec.Code, rec.Body.String())
			}
			var e apierr.APIError
			if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil {
				t.Fatalf("unmarshal 422: %v body=%s", err, rec.Body.String())
			}
			if len(e.Issues) == 0 {
				t.Fatalf("expected non-empty issues[] on 422, got %s", rec.Body.String())
			}
		})
	}

	// JSON cannot encode bare NaN; verify malformed JSON NaN weight returns 4xx cleanly.
	nanRec := doJSONReq(t, srv, http.MethodPatch, "/api/v1/me/settings/srs", `{"fsrsWeights":[NaN]}`, "alice-tok", "")
	if nanRec.Code != http.StatusBadRequest && nanRec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("bare NaN JSON = %d %s, want 400 or 422", nanRec.Code, nanRec.Body.String())
	}

	// 429 on CheckUserWrite (must NOT block CheckUserSRSGrade).
	writeRL := newHTTPTestServer(t, f, stubRateLimiter{denyWrite: true}, clock, nil)
	rlWriteRec := doJSONReq(t, writeRL, http.MethodPatch, "/api/v1/me/settings/srs", `{"desiredRetention":0.9}`, "alice-tok", "")
	assertErrCode(t, rlWriteRec, http.StatusTooManyRequests, "rate_limited")
	if rlWriteRec.Header().Get("Retry-After") != "7" {
		t.Fatalf("write Retry-After = %q, want 7", rlWriteRec.Header().Get("Retry-After"))
	}
	if rec := doJSONReq(t, writeRL, http.MethodPost, "/api/v1/srs/reviews/"+aliceCard.PublicID+"/grade",
		`{"rating":"good","modality":"typed"}`, "alice-tok", ""); rec.Code != http.StatusOK {
		t.Fatalf("grade under CheckUserWrite deny = %d %s, want 200", rec.Code, rec.Body.String())
	}

	// 429 on CheckUserSRSGrade for BOTH review grade and lesson card result (must NOT block CheckUserWrite).
	gradeRL := newHTTPTestServer(t, f, stubRateLimiter{denyGrade: true}, clock, nil)
	rlReviewRec := doJSONReq(t, gradeRL, http.MethodPost, "/api/v1/srs/reviews/"+aliceCard.PublicID+"/grade",
		`{"rating":"good","modality":"typed"}`, "alice-tok", "")
	assertErrCode(t, rlReviewRec, http.StatusTooManyRequests, "rate_limited")
	if rlReviewRec.Header().Get("Retry-After") != "15" {
		t.Fatalf("review grade Retry-After = %q, want 15", rlReviewRec.Header().Get("Retry-After"))
	}
	rlLessonRec := doJSONReq(t, gradeRL, http.MethodPost,
		fmt.Sprintf("/api/v1/srs/lessons/sessions/%s/cards/%s/result", aliceSess.ID, aliceSess.CurrentCard.Card.ID()),
		`{"outcome":"correct"}`, "alice-tok", "")
	assertErrCode(t, rlLessonRec, http.StatusTooManyRequests, "rate_limited")
	if rlLessonRec.Header().Get("Retry-After") != "15" {
		t.Fatalf("lesson result Retry-After = %q, want 15", rlLessonRec.Header().Get("Retry-After"))
	}
	if rec := doJSONReq(t, gradeRL, http.MethodPatch, "/api/v1/me/settings/srs", `{"desiredRetention":0.91}`, "alice-tok", ""); rec.Code != http.StatusOK {
		t.Fatalf("settings PATCH under CheckUserSRSGrade deny = %d %s, want 200", rec.Code, rec.Body.String())
	}
}

func TestSRSOpenAPIDiscriminatorRefsResolve(t *testing.T) {
	t.Parallel()
	mux := http.NewServeMux()
	api := server.NewAPI(mux, server.APIOptions{})
	NewHandler(nil, nil, nil).Register(api)

	spec := api.OpenAPI()
	schemas := spec.Components.Schemas.Map()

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
				if _, exists := schemas[name]; !exists {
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

	// Verify the 4 named SRS discriminated unions explicitly.
	for _, union := range []struct {
		name      string
		prop      string
		wantCount int
		schema    *huma.Schema
	}{
		{"SRSIntroPayloadDTO", "entryKind", 3, (SRSIntroPayloadDTO{}).Schema(spec.Components.Schemas)},
		{"SRSLessonCardDTO", "cardType", 6, (SRSLessonCardDTO{}).Schema(spec.Components.Schemas)},
		{"NullableSRSLessonCardDTO", "cardType", 6, (NullableSRSLessonCardDTO{}).Schema(spec.Components.Schemas)},
		{"SRSReviewCardDTO", "cardType", 6, (SRSReviewCardDTO{}).Schema(spec.Components.Schemas)},
	} {
		if union.schema == nil || union.schema.Discriminator == nil {
			t.Fatalf("union %s missing discriminator", union.name)
		}
		if union.schema.Discriminator.PropertyName != union.prop {
			t.Fatalf("union %s discriminator property = %q, want %q", union.name, union.schema.Discriminator.PropertyName, union.prop)
		}
		if len(union.schema.Discriminator.Mapping) != union.wantCount {
			t.Fatalf("union %s mapping count = %d, want %d", union.name, len(union.schema.Discriminator.Mapping), union.wantCount)
		}
		checkSchema(union.schema)
	}

	for _, s := range schemas {
		checkSchema(s)
	}

	var routeCount int
	for path, pathItem := range spec.Paths {
		for method, op := range map[string]*huma.Operation{
			http.MethodGet:    pathItem.Get,
			http.MethodPost:   pathItem.Post,
			http.MethodPut:    pathItem.Put,
			http.MethodPatch:  pathItem.Patch,
			http.MethodDelete: pathItem.Delete,
		} {
			if op == nil {
				continue
			}
			routeCount++
			if op.RequestBody != nil {
				for _, mt := range op.RequestBody.Content {
					checkSchema(mt.Schema)
				}
				if _, ok := op.RequestBody.Content["application/json"]; ok {
					if _, has413 := op.Responses["413"]; !has413 {
						t.Errorf("%s %s accepts JSON body but missing 413 response", method, path)
					}
					if _, has415 := op.Responses["415"]; !has415 {
						t.Errorf("%s %s accepts JSON body but missing 415 response", method, path)
					}
				}
			}
			for _, resp := range op.Responses {
				for _, mt := range resp.Content {
					checkSchema(mt.Schema)
				}
			}
		}
	}

	if routeCount != 22 {
		t.Fatalf("registered SRS route count = %d, want 22", routeCount)
	}
	if checked < 21 {
		t.Fatalf("expected >= 21 verified discriminator mapping refs across SRS API, got %d", checked)
	}
}
