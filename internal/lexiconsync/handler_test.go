package lexiconsync

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/server"
	pkgjobs "github.com/vulpeculaconst/momiji/pkg/jobs"
)

type blockingSourceLoader struct {
	t       *testing.T
	started chan struct{}
	release chan struct{}
}

func (b *blockingSourceLoader) Load(ctx context.Context, _ SourceConfig, _ map[string]CachedSource, _ bool) (map[string]FetchedSource, error) {
	select {
	case b.started <- struct{}{}:
	default:
	}

	select {
	case <-b.release:
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	kd := []byte(syncSampleKANJIDIC2XML)
	kr := encodeEUCJP(b.t, syncSampleKRADFILE)
	return map[string]FetchedSource{
		SourceKeyKanjidic2: {Key: SourceKeyKanjidic2, URL: "https://example.test/kanjidic2.xml.gz", SHA256: sha256Hex(kd), Data: kd},
		SourceKeyKradfile:  {Key: SourceKeyKradfile, URL: "https://example.test/kradfile.gz", SHA256: sha256Hex(kr), Data: kr},
	}, nil
}

type syncTestAuthenticator struct{}

func (syncTestAuthenticator) Authenticate(_ context.Context, creds server.AuthCredentials) (authz.Principal, error) {
	uid, _ := db.NewUserID(1)
	switch creds.Token {
	case "curator-token":
		return authz.Authenticated(uid, "usrSyncCur000001", 1, "ses001", "bearer", authz.RoleCurator, false)
	case "admin-token":
		return authz.Authenticated(uid, "usrSyncAdm000001", 2, "ses002", "bearer", authz.RoleAdmin, false)
	default:
		return authz.Anonymous(), nil
	}
}

func newLexiconSyncTestServer(t *testing.T, svc *Service, enableJobsAPI bool) http.Handler {
	t.Helper()
	logger := slog.New(slog.DiscardHandler)
	h := NewHandler(svc, logger, enableJobsAPI)
	srv, err := server.NewServer(server.Options{
		Logger:        logger,
		Authenticator: syncTestAuthenticator{},
		RegisterAPI:   h.Register,
	})
	if err != nil {
		t.Fatalf("server.NewServer: %v", err)
	}
	return srv
}

func TestHandler_StartSyncAuthzAndDisabledReturns403(t *testing.T) {
	t.Parallel()
	database := newTestDB(t)
	runner := newTestRunner(t, database)
	svc := NewService(database, runner, SourceConfig{SourceDir: "/unused"}, staticLoader{}, nil)
	httpHandler := newLexiconSyncTestServer(t, svc, false)

	// Unauthenticated -> 401 even when jobs API is disabled (do not leak server flag).
	anonReq := httptest.NewRequest(http.MethodPost, "/api/v1/lexicon/sync", strings.NewReader(`{}`))
	anonReq.Header.Set("Content-Type", "application/json")
	anonReq.Header.Set("Sec-Fetch-Site", "same-origin")
	anonRec := httptest.NewRecorder()
	httpHandler.ServeHTTP(anonRec, anonReq)
	if anonRec.Code != http.StatusUnauthorized {
		t.Fatalf("anon POST /lexicon/sync = %d, want 401", anonRec.Code)
	}

	// Curator (non-admin) -> 403 auth.forbidden even when jobs API is disabled.
	curReq := httptest.NewRequest(http.MethodPost, "/api/v1/lexicon/sync", strings.NewReader(`{}`))
	curReq.Header.Set("Content-Type", "application/json")
	curReq.Header.Set("Sec-Fetch-Site", "same-origin")
	curReq.Header.Set("Authorization", "Bearer curator-token")
	curRec := httptest.NewRecorder()
	httpHandler.ServeHTTP(curRec, curReq)
	if curRec.Code != http.StatusForbidden || !strings.Contains(curRec.Body.String(), `"auth.forbidden"`) {
		t.Fatalf("curator POST /lexicon/sync = %d %s, want 403 auth.forbidden", curRec.Code, curRec.Body.String())
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/lexicon/sync", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("Authorization", "Bearer admin-token")
	rec := httptest.NewRecorder()
	httpHandler.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("POST /api/v1/lexicon/sync when disabled = %d, want 403; body=%s", rec.Code, rec.Body.String())
	}
	var errResp struct {
		Code      string `json:"code"`
		RequestID string `json:"requestId"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &errResp); err != nil {
		t.Fatalf("unmarshal 403: %v", err)
	}
	if errResp.Code != "jobs.api_disabled" || len(errResp.RequestID) != 32 {
		t.Fatalf("unexpected 403 payload: %+v", errResp)
	}
}

func TestHandler_StartSyncValidationAndRejectsURLOverrides(t *testing.T) {
	t.Parallel()
	database := newTestDB(t)
	runner := newTestRunner(t, database)
	svc := NewService(database, runner, SourceConfig{SourceDir: "/unused"}, staticLoader{}, nil)
	httpHandler := newLexiconSyncTestServer(t, svc, true)

	cases := []struct {
		name string
		body string
	}{
		{name: "invalid scope", body: `{"scope":"invalid"}`},
		{name: "invalid mode", body: `{"mode":"replace"}`},
		{name: "unknown kanjidicUrl field", body: `{"kanjidicUrl":"https://evil.example/k.xml"}`},
		{name: "unknown kradfileUrl field", body: `{"kradfileUrl":"https://evil.example/r.gz"}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/lexicon/sync", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Sec-Fetch-Site", "same-origin")
			req.Header.Set("Authorization", "Bearer admin-token")
			rec := httptest.NewRecorder()
			httpHandler.ServeHTTP(rec, req)

			if rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("%s status = %d, want 422; body=%s", tc.name, rec.Code, rec.Body.String())
			}
		})
	}

	// Malformed JSON -> 400.
	badJSONReq := httptest.NewRequest(http.MethodPost, "/api/v1/lexicon/sync", strings.NewReader(`{"scope":`))
	badJSONReq.Header.Set("Content-Type", "application/json")
	badJSONReq.Header.Set("Sec-Fetch-Site", "same-origin")
	badJSONReq.Header.Set("Authorization", "Bearer admin-token")
	badJSONRec := httptest.NewRecorder()
	httpHandler.ServeHTTP(badJSONRec, badJSONReq)
	if badJSONRec.Code != http.StatusBadRequest {
		t.Fatalf("malformed JSON status = %d, want 400; body=%s", badJSONRec.Code, badJSONRec.Body.String())
	}

	// Non-JSON Content-Type -> 415.
	ctReq := httptest.NewRequest(http.MethodPost, "/api/v1/lexicon/sync", strings.NewReader(`scope=joyo`))
	ctReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	ctReq.Header.Set("Sec-Fetch-Site", "same-origin")
	ctReq.Header.Set("Authorization", "Bearer admin-token")
	ctRec := httptest.NewRecorder()
	httpHandler.ServeHTTP(ctRec, ctReq)
	if ctRec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("non-JSON Content-Type status = %d, want 415; body=%s", ctRec.Code, ctRec.Body.String())
	}
}

func TestHandler_StartSyncAcceptedConcurrent409AndAttributions(t *testing.T) {
	ctx := t.Context()
	database := newTestDB(t)
	runner := newTestRunner(t, database)

	blocker := &blockingSourceLoader{
		t:       t,
		started: make(chan struct{}, 1),
		release: make(chan struct{}),
	}
	svc := NewService(database, runner, SourceConfig{
		KanjidicURL: "https://example.test/kanjidic2.xml.gz",
		KradfileURL: "https://example.test/kradfile.gz",
	}, blocker, nil)
	httpHandler := newLexiconSyncTestServer(t, svc, true)

	// 1. GET /api/v1/lexicon/attributions before sync: builtin active=true, EDRDG active=false.
	attrReq := httptest.NewRequest(http.MethodGet, "/api/v1/lexicon/attributions", nil)
	attrRec := httptest.NewRecorder()
	httpHandler.ServeHTTP(attrRec, attrReq)
	if attrRec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/lexicon/attributions = %d, want 200; body=%s", attrRec.Code, attrRec.Body.String())
	}
	var beforeAttr AttributionListDTO
	if err := json.Unmarshal(attrRec.Body.Bytes(), &beforeAttr); err != nil {
		t.Fatalf("unmarshal attributions before sync: %v", err)
	}
	if beforeAttr.Total != 7 || len(beforeAttr.Items) != 7 {
		t.Fatalf("expected 7 attributions, got %+v", beforeAttr)
	}
	byKey := make(map[string]AttributionDTO, 7)
	for _, item := range beforeAttr.Items {
		byKey[item.Key] = item
	}
	if !byKey[SourceKeyRadicalsBuiltin].Active || byKey[SourceKeyRadicalsBuiltin].SyncedAt != nil {
		t.Fatalf("unexpected builtin attribution before sync: %+v", byKey[SourceKeyRadicalsBuiltin])
	}
	if byKey[SourceKeyKanjidic2].Active || byKey[SourceKeyKanjidic2].SyncedAt != nil || byKey[SourceKeyKanjidic2].License != "CC BY-SA 4.0" {
		t.Fatalf("unexpected kanjidic2 attribution before sync: %+v", byKey[SourceKeyKanjidic2])
	}
	if byKey[SourceKeyKradfile].Active || byKey[SourceKeyKradfile].SyncedAt != nil {
		t.Fatalf("unexpected kradfile attribution before sync: %+v", byKey[SourceKeyKradfile])
	}
	if byKey[SourceKeyJMdict].Active || byKey[SourceKeyJMdict].SyncedAt != nil || byKey[SourceKeyJMdict].License != "CC BY-SA 4.0" {
		t.Fatalf("unexpected jmdict attribution before sync: %+v", byKey[SourceKeyJMdict])
	}
	if byKey[SourceKeyWaDoku].Active || byKey[SourceKeyWaDoku].SyncedAt != nil || byKey[SourceKeyWaDoku].License != wadokuLicenseName || byKey[SourceKeyWaDoku].LicenseURL != wadokuLicenseURL {
		t.Fatalf("unexpected wadoku attribution before sync: %+v", byKey[SourceKeyWaDoku])
	}
	if byKey[SourceKeyJMdictFurigana].Active || byKey[SourceKeyJMdictFurigana].SyncedAt != nil || byKey[SourceKeyJMdictFurigana].License != "CC BY-SA 4.0" {
		t.Fatalf("unexpected jmdict_furigana attribution before sync: %+v", byKey[SourceKeyJMdictFurigana])
	}
	if byKey[SourceKeyKanjiVG].Active || byKey[SourceKeyKanjiVG].SyncedAt != nil || byKey[SourceKeyKanjiVG].License != "CC BY-SA 3.0" || byKey[SourceKeyKanjiVG].Holder != "Ulrich Apel" {
		t.Fatalf("unexpected kanjivg attribution before sync: %+v", byKey[SourceKeyKanjiVG])
	}

	// 2. POST /api/v1/lexicon/sync -> 202 Accepted + Location: /api/v1/jobs/{jobId}.
	startReq := httptest.NewRequest(http.MethodPost, "/api/v1/lexicon/sync", strings.NewReader(`{"scope":"joyo","mode":"overwrite","force":true}`))
	startReq.Header.Set("Content-Type", "application/json")
	startReq.Header.Set("Sec-Fetch-Site", "same-origin")
	startReq.Header.Set("Authorization", "Bearer admin-token")
	startRec := httptest.NewRecorder()
	httpHandler.ServeHTTP(startRec, startReq)
	if startRec.Code != http.StatusAccepted {
		t.Fatalf("POST /api/v1/lexicon/sync = %d, want 202; body=%s", startRec.Code, startRec.Body.String())
	}

	var startedDTO SyncJobDTO
	if err := json.Unmarshal(startRec.Body.Bytes(), &startedDTO); err != nil {
		t.Fatalf("unmarshal 202 body: %v", err)
	}
	wantLoc := "/api/v1/jobs/" + startedDTO.ID
	if loc := startRec.Header().Get("Location"); loc != wantLoc {
		t.Fatalf("Location = %q, want %q", loc, wantLoc)
	}
	if startedDTO.ID == "" ||
		startedDTO.Type != JobTypeLexiconSync ||
		startedDTO.Trigger != string(pkgjobs.TriggerAPI) ||
		startedDTO.Status != string(pkgjobs.StatusRunning) ||
		startedDTO.Params.Scope != "joyo" ||
		startedDTO.Params.MergeMode != "overwrite" ||
		!startedDTO.Params.Force ||
		startedDTO.Params.SourceMode != "remote" ||
		startedDTO.StartedAt.IsZero() {
		t.Fatalf("unexpected started job DTO: %+v", startedDTO)
	}

	// Wait until background worker enters Load so we deterministically exercise concurrent conflict.
	select {
	case <-blocker.started:
	case <-time.After(3 * time.Second):
		t.Fatalf("timed out waiting for async sync worker to start")
	}

	// 3. Concurrent POST /api/v1/lexicon/sync -> 409 jobs.already_running.
	dupReq := httptest.NewRequest(http.MethodPost, "/api/v1/lexicon/sync", strings.NewReader(`{}`))
	dupReq.Header.Set("Content-Type", "application/json")
	dupReq.Header.Set("Sec-Fetch-Site", "same-origin")
	dupReq.Header.Set("Authorization", "Bearer admin-token")
	dupRec := httptest.NewRecorder()
	httpHandler.ServeHTTP(dupRec, dupReq)
	if dupRec.Code != http.StatusConflict {
		t.Fatalf("concurrent POST /api/v1/lexicon/sync = %d, want 409; body=%s", dupRec.Code, dupRec.Body.String())
	}
	var conflictErr struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(dupRec.Body.Bytes(), &conflictErr); err != nil || conflictErr.Code != "jobs.already_running" {
		t.Fatalf("unexpected 409 payload: %s", dupRec.Body.String())
	}

	// Release worker and wait for job completion.
	close(blocker.release)
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		run, getErr := runner.Get(ctx, startedDTO.ID)
		if getErr == nil && run.Status == pkgjobs.StatusSucceeded {
			break
		}
		if getErr == nil && run.Status == pkgjobs.StatusFailed {
			t.Fatalf("sync job failed: %s", run.ErrorMessage)
		}
		time.Sleep(15 * time.Millisecond)
	}
	finalRun, err := runner.Get(ctx, startedDTO.ID)
	if err != nil || finalRun.Status != pkgjobs.StatusSucceeded {
		t.Fatalf("final job state = (%+v, %v), want succeeded", finalRun, err)
	}

	// 4. GET /api/v1/lexicon/attributions after sync: builtin/kanjidic2/kradfile Active=true; opt-in jmdict stays Active=false.
	afterReq := httptest.NewRequest(http.MethodGet, "/api/v1/lexicon/attributions", nil)
	afterRec := httptest.NewRecorder()
	httpHandler.ServeHTTP(afterRec, afterReq)
	if afterRec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/lexicon/attributions after sync = %d, want 200", afterRec.Code)
	}
	var afterAttr AttributionListDTO
	if err := json.Unmarshal(afterRec.Body.Bytes(), &afterAttr); err != nil {
		t.Fatalf("unmarshal attributions after sync: %v", err)
	}
	for _, item := range afterAttr.Items {
		if item.Key == SourceKeyJMdict || item.Key == SourceKeyWaDoku || item.Key == SourceKeyJMdictFurigana || item.Key == SourceKeyKanjiVG {
			if item.Active || item.SyncedAt != nil {
				t.Fatalf("expected unsynced %s to stay inactive when not synced: %+v", item.Key, item)
			}
			continue
		}
		if !item.Active || item.SyncedAt == nil || item.SyncedAt.IsZero() {
			t.Fatalf("expected active attribution with SyncedAt after sync: %+v", item)
		}
	}

	// 5. Sync with KanjiVG present activates kanjivg attribution with full CC BY-SA 3.0 metadata over HTTP.
	kvgLoader := staticLoader{
		kanjidic: []byte(syncSampleKANJIDIC2XML),
		kradfile: encodeEUCJP(t, syncSampleKRADFILE),
		kanjivg:  []byte(`<kanjivg><kanji id="kvg:kanji_06c34"><g id="kvg:StrokePaths_06c34"><path d="M52,15L52,88"/></g></kanji></kanjivg>`),
	}
	kvgSvc := NewService(database, runner, SourceConfig{
		KanjidicURL: "https://example.test/kanjidic2.xml.gz",
		KradfileURL: "https://example.test/kradfile.gz",
		KanjiVGURL:  "https://example.test/kanjivg-main.zip",
	}, kvgLoader, nil)
	if _, err := kvgSvc.RunSync(ctx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{Scope: ScopeStandard, MergeMode: MergeModeMerge}); err != nil {
		t.Fatalf("sync with kanjivg: %v", err)
	}
	kvgHandler := newLexiconSyncTestServer(t, kvgSvc, true)
	kvgReq := httptest.NewRequest(http.MethodGet, "/api/v1/lexicon/attributions", nil)
	kvgRec := httptest.NewRecorder()
	kvgHandler.ServeHTTP(kvgRec, kvgReq)
	if kvgRec.Code != http.StatusOK {
		t.Fatalf("GET attributions with kanjivg = %d", kvgRec.Code)
	}
	var kvgAttrs AttributionListDTO
	if err := json.Unmarshal(kvgRec.Body.Bytes(), &kvgAttrs); err != nil {
		t.Fatalf("unmarshal kvgAttrs: %v", err)
	}
	var activeKVG *AttributionDTO
	for i := range kvgAttrs.Items {
		if kvgAttrs.Items[i].Key == SourceKeyKanjiVG {
			activeKVG = &kvgAttrs.Items[i]
			break
		}
	}
	if activeKVG == nil || !activeKVG.Active || activeKVG.SyncedAt == nil ||
		activeKVG.License != "CC BY-SA 3.0" ||
		activeKVG.LicenseURL != "https://creativecommons.org/licenses/by-sa/3.0/" ||
		activeKVG.SourceURL != "https://kanjivg.tagaini.net/" ||
		!strings.Contains(activeKVG.Notice, "Ulrich Apel") ||
		len(activeKVG.Adaptations) < 3 {
		t.Fatalf("unexpected active HTTP kanjivg attribution: %+v", activeKVG)
	}
}
