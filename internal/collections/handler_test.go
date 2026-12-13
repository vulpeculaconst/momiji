package collections_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vulpeculaconst/momiji/internal/auth"
	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/collections"
	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/server"
)

type tokenAuth map[string]authz.Principal

func (m tokenAuth) Authenticate(_ context.Context, creds server.AuthCredentials) (authz.Principal, error) {
	if p, ok := m[creds.Token]; ok {
		return p, nil
	}
	return authz.Anonymous(), nil
}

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

func newHTTPTestEnv(t *testing.T, logBuf *bytes.Buffer) (http.Handler, *testFixture) {
	return newHTTPTestEnvWithLimiter(t, logBuf, true)
}

func newHTTPTestEnvWithLimiter(t *testing.T, logBuf *bytes.Buffer, withLimiter bool) (http.Handler, *testFixture) {
	t.Helper()
	ctx := t.Context()

	database, err := db.Open(ctx, filepath.Join(t.TempDir(), "collections_http_test.db"))
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := database.Migrate(ctx); err != nil {
		t.Fatalf("db.Migrate: %v", err)
	}

	wq := database.WriteQueries()
	owner := createUser(t, wq, "usrOwner00000001", "hana", authz.RoleUser, false)
	editor := createUser(t, wq, "usrEditor0000001", "kenji", authz.RoleUser, false)
	viewer := createUser(t, wq, "usrViewer0000001", "mika", authz.RoleUser, false)
	stranger := createUser(t, wq, "usrStranger00001", "taro", authz.RoleUser, false)
	curator := createUser(t, wq, "usrCurator000001", "yumi", authz.RoleCurator, false)
	admin := createUser(t, wq, "usrAdmin00000001", "akira", authz.RoleAdmin, false)
	disabled := createUser(t, wq, "usrDisabled00001", "ghost", authz.RoleUser, true)

	rotUser := createUser(t, wq, "usrRotate0000001", "rotator", authz.RoleUser, false)
	rotPrincipal, _ := authz.Authenticated(rotUser.principal.UserID, rotUser.row.PublicID, rotUser.row.ID, "sesRot", "bearer", authz.RoleUser, true)

	logger := slog.New(slog.DiscardHandler)
	if logBuf != nil {
		logger = slog.New(slog.NewJSONHandler(logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	}

	var limiter collections.RateLimiter
	if withLimiter {
		rl, err := auth.NewRateLimiter(nil)
		if err != nil {
			t.Fatalf("auth.NewRateLimiter: %v", err)
		}
		limiter = rl
	}

	svc := collections.NewService(database, logger)
	h := collections.NewHandler(svc, limiter, logger)

	authMap := tokenAuth{
		"owner-tok":    owner.principal,
		"editor-tok":   editor.principal,
		"viewer-tok":   viewer.principal,
		"stranger-tok": stranger.principal,
		"curator-tok":  curator.principal,
		"admin-tok":    admin.principal,
		"rotate-tok":   rotPrincipal,
	}

	srv, err := server.NewServer(server.Options{
		Health:        database,
		Logger:        logger,
		Authenticator: authMap,
		RegisterAPI:   h.Register,
	})
	if err != nil {
		t.Fatalf("server.NewServer: %v", err)
	}

	return srv, &testFixture{
		database: database,
		svc:      svc,
		owner:    owner,
		editor:   editor,
		viewer:   viewer,
		stranger: stranger,
		curator:  curator,
		admin:    admin,
		disabled: disabled,
	}
}

func doHTTP(t *testing.T, h http.Handler, method, path, rawBody, token, remoteAddr string) *httptest.ResponseRecorder {
	t.Helper()
	var bodyReader *bytes.Reader
	if rawBody != "" {
		bodyReader = bytes.NewReader([]byte(rawBody))
	} else {
		bodyReader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, bodyReader)
	if rawBody != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if method != http.MethodGet && method != http.MethodHead {
		req.Header.Set("Sec-Fetch-Site", "same-origin")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if remoteAddr != "" {
		req.RemoteAddr = remoteAddr
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestOpenAPIExportNilSafe(t *testing.T) {
	mux := http.NewServeMux()
	api := server.NewAPI(mux, server.APIOptions{})
	collections.NewHandler(nil, nil, nil).Register(api)

	raw, err := api.OpenAPI().YAML()
	if err != nil {
		t.Fatalf("OpenAPI YAML export failed: %v", err)
	}
	yamlStr := string(raw)
	for _, path := range []string{
		"/api/v1/collections:",
		"/api/v1/collections/{collectionId}:",
		"/api/v1/collections/{courseId}/units:",
		"/api/v1/collections/{courseId}/units/order:",
		"/api/v1/collections/{collectionId}/items:",
		"/api/v1/collections/{collectionId}/items/{entryId}:",
		"/api/v1/collections/{collectionId}/items/order:",
		"/api/v1/collections/{collectionId}/clone:",
		"/api/v1/collections/{collectionId}/subscription:",
		"/api/v1/collections/{collectionId}/members:",
		"/api/v1/collections/{collectionId}/members/{userId}:",
	} {
		if !strings.Contains(yamlStr, path) {
			t.Errorf("expected OpenAPI YAML to contain path %s", path)
		}
	}
}

func TestHTTPCollectionsLifecycleValidationAndPrivacyLogs(t *testing.T) {
	var logBuf bytes.Buffer
	srv, fx := newHTTPTestEnv(t, &logBuf)

	_, radPub := seedRadical(t, fx.database, "tree", "木", "tree")
	radRow, _ := fx.database.ReadQueries().GetLexiconEntryByPublicID(t.Context(), radPub)
	_, kanjiPub := seedKanji(t, fx.database, "林", "woods", &radRow.ID)

	// 1. Unauthenticated -> 401; MustChangePassword -> 403 auth.password_change_required.
	if rec := doHTTP(t, srv, http.MethodGet, "/api/v1/collections", "", "", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated GET /collections = %d, want 401", rec.Code)
	}
	if rec := doHTTP(t, srv, http.MethodGet, "/api/v1/collections", "", "rotate-tok", ""); rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "auth.password_change_required") {
		t.Fatalf("mustChangePassword GET /collections = %d %s", rec.Code, rec.Body.String())
	}

	// 2. Create course (201 + Location) & unit (201 + Location).
	createCourseRec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections", `{
		"kind":"course",
		"title":"Sensitive Secret Course Title",
		"description":"Private Secret Description"
	}`, "owner-tok", "")
	if createCourseRec.Code != http.StatusCreated {
		t.Fatalf("POST /collections = %d %s", createCourseRec.Code, createCourseRec.Body.String())
	}
	var courseDTO collections.CollectionDetailDTO
	if err := json.Unmarshal(createCourseRec.Body.Bytes(), &courseDTO); err != nil {
		t.Fatalf("unmarshal course: %v", err)
	}
	if gotLoc := createCourseRec.Header().Get("Location"); gotLoc != "/api/v1/collections/"+courseDTO.ID {
		t.Fatalf("Location = %q, want /api/v1/collections/%s", gotLoc, courseDTO.ID)
	}

	createUnitRec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+courseDTO.ID+"/units", `{
		"title":"Unit 01 Secret"
	}`, "owner-tok", "")
	if createUnitRec.Code != http.StatusCreated {
		t.Fatalf("POST /units = %d %s", createUnitRec.Code, createUnitRec.Body.String())
	}
	var unitDTO collections.CollectionDetailDTO
	_ = json.Unmarshal(createUnitRec.Body.Bytes(), &unitDTO)

	// 3. Patch visibility on child unit -> 422 collection.root_only_operation; position on root -> 422 collection.position.unit_only.
	if rec := doHTTP(t, srv, http.MethodPatch, "/api/v1/collections/"+unitDTO.ID, `{"visibility":"private"}`, "owner-tok", ""); rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "collection.root_only_operation") {
		t.Fatalf("PATCH unit visibility = %d %s", rec.Code, rec.Body.String())
	}
	if rec := doHTTP(t, srv, http.MethodPatch, "/api/v1/collections/"+courseDTO.ID, `{"position":0}`, "owner-tok", ""); rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "collection.position.unit_only") {
		t.Fatalf("PATCH root position = %d %s", rec.Code, rec.Body.String())
	}

	// Stranger gets 404 concealment on private course & unit.
	if rec := doHTTP(t, srv, http.MethodPatch, "/api/v1/collections/"+unitDTO.ID, `{"visibility":"private"}`, "stranger-tok", ""); rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "collection.not_found") {
		t.Fatalf("stranger PATCH private unit = %d %s", rec.Code, rec.Body.String())
	}

	// 4. Add items with includeComponents=recursive.
	addItemsRec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+unitDTO.ID+"/items", fmt.Sprintf(`{
		"entries":[{"entryId":%q,"note":"Sensitive Item Note"}],
		"includeComponents":"recursive"
	}`, kanjiPub), "owner-tok", "")
	if addItemsRec.Code != http.StatusOK {
		t.Fatalf("POST /items = %d %s", addItemsRec.Code, addItemsRec.Body.String())
	}
	var addOut collections.AddCollectionItemsResultDTO
	_ = json.Unmarshal(addItemsRec.Body.Bytes(), &addOut)
	if len(addOut.Added) != 2 || addOut.Added[0].EntryID != radPub || !addOut.Added[0].AddedAsComponent || addOut.Added[1].EntryID != kanjiPub {
		t.Fatalf("unexpected recursive add result: %+v", addOut)
	}

	// 5. List collections with includeUnits=true & containsEntryId.
	listRec := doHTTP(t, srv, http.MethodGet, "/api/v1/collections?scope=mine&includeUnits=true&containsEntryId="+radPub, "", "owner-tok", "")
	if listRec.Code != http.StatusOK {
		t.Fatalf("GET /collections = %d %s", listRec.Code, listRec.Body.String())
	}
	var listOut collections.CollectionListDTO
	_ = json.Unmarshal(listRec.Body.Bytes(), &listOut)
	if listOut.Total != 1 || len(listOut.Items[0].Units) != 1 || listOut.Items[0].Units[0].ContainsEntry == nil || !*listOut.Items[0].Units[0].ContainsEntry {
		t.Fatalf("unexpected list output: %+v", listOut)
	}

	// 6. Add member by username (201), verify logs contain ZERO PII (no username, title, description, or note).
	addMemRec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+courseDTO.ID+"/members", `{"username":"kenji","role":"editor"}`, "owner-tok", "198.51.100.5:1234")
	if addMemRec.Code != http.StatusCreated {
		t.Fatalf("POST /members = %d %s", addMemRec.Code, addMemRec.Body.String())
	}

	logs := logBuf.String()
	for _, forbidden := range []string{
		"Sensitive Secret Course Title",
		"Private Secret Description",
		"Unit 01 Secret",
		"Sensitive Item Note",
		"kenji",
		"hana",
	} {
		if strings.Contains(logs, forbidden) {
			t.Fatalf("structured logs leaked sensitive string %q:\n%s", forbidden, logs)
		}
	}
}

func TestHTTPWriteAndShareRateLimiting(t *testing.T) {
	var logBuf bytes.Buffer
	srv, fx := newHTTPTestEnv(t, &logBuf)

	// 1. Create a deck as owner, share with viewer so we can test unauthorized viewer on POST /members.
	cRec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections", `{"title":"RL Course"}`, "owner-tok", "198.51.100.10:1111")
	if cRec.Code != http.StatusCreated {
		t.Fatalf("create course = %d", cRec.Code)
	}
	var cDTO collections.CollectionDetailDTO
	_ = json.Unmarshal(cRec.Body.Bytes(), &cDTO)

	// Viewer cannot manage members (403 even across >10 attempts — authz runs BEFORE share rate limit).
	if rec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+cDTO.ID+"/members", `{"username":"mika","role":"viewer"}`, "owner-tok", "198.51.100.20:1111"); rec.Code != http.StatusCreated {
		t.Fatalf("add viewer = %d %s", rec.Code, rec.Body.String())
	}
	for i := range 12 {
		rec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+cDTO.ID+"/members", `{"username":"unknown","role":"viewer"}`, "viewer-tok", "198.51.100.21:1111")
		if rec.Code != http.StatusForbidden {
			t.Fatalf("viewer attempt %d = %d, want 403", i+1, rec.Code)
		}
	}

	// 2. AllowUserWrite burst 10 on curator -> 11th write returns 429 + Retry-After.
	for i := range 10 {
		rec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections", fmt.Sprintf(`{"title":"D%d"}`, i), "curator-tok", "198.51.100.30:2222")
		if rec.Code != http.StatusCreated {
			t.Fatalf("curator write %d = %d %s", i+1, rec.Code, rec.Body.String())
		}
	}
	rlWrite := doHTTP(t, srv, http.MethodPost, "/api/v1/collections", `{"title":"D11"}`, "curator-tok", "198.51.100.30:2222")
	if rlWrite.Code != http.StatusTooManyRequests || rlWrite.Header().Get("Retry-After") == "" {
		t.Fatalf("11th write = (%d, Retry-After=%q), want 429 + Retry-After", rlWrite.Code, rlWrite.Header().Get("Retry-After"))
	}
	var errEnv apiErrorResp
	_ = json.Unmarshal(rlWrite.Body.Bytes(), &errEnv)
	if errEnv.Code != "rate_limited" {
		t.Fatalf("429 code = %q, want rate_limited", errEnv.Code)
	}

	// 3. AllowCollectionShare dual per-IP + per-user: admin sends 10 member lookups from IP 198.51.100.40,
	// then editor (a DIFFERENT user with full AllowUserWrite burst!) shares from the SAME IP -> 429!
	admDTO, err := fx.svc.Create(t.Context(), fx.admin.principal, collections.CreateInput{Title: "Adm Deck"})
	if err != nil {
		t.Fatalf("create Adm Deck: %v", err)
	}
	edDTO, err := fx.svc.Create(t.Context(), fx.editor.principal, collections.CreateInput{Title: "Ed Deck"})
	if err != nil {
		t.Fatalf("create Ed Deck: %v", err)
	}

	for i := range 10 {
		rec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+admDTO.ID+"/members", fmt.Sprintf(`{"username":"nobody%d","role":"viewer"}`, i), "admin-tok", "198.51.100.40:4444")
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("admin share probe %d = %d %s, want 422", i+1, rec.Code, rec.Body.String())
		}
	}
	ipLimited := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+edDTO.ID+"/members", `{"username":"nobody_x","role":"viewer"}`, "editor-tok", "198.51.100.40:5555")
	if ipLimited.Code != http.StatusTooManyRequests || ipLimited.Header().Get("Retry-After") == "" {
		t.Fatalf("cross-user same-IP share = (%d, Retry-After=%q), want 429 + Retry-After", ipLimited.Code, ipLimited.Header().Get("Retry-After"))
	}
	logs := logBuf.String()
	if !strings.Contains(logs, `"level":"WARN"`) || !strings.Contains(logs, "collections request rate limited") {
		t.Fatalf("expected WarnContext rate limit log, got:\n%s", logs)
	}
}

func TestHTTPRoutesEndToEnd(t *testing.T) {
	srv, fx := newHTTPTestEnvWithLimiter(t, nil, false)

	_, radPub := seedRadical(t, fx.database, "water", "水", "water")
	_, kanjiPub := seedKanji(t, fx.database, "泉", "spring", nil)

	// Create course & 2 units via HTTP.
	cRec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections", `{"kind":"course","title":"E2E Course","visibility":"private"}`, "owner-tok", "")
	if cRec.Code != http.StatusCreated {
		t.Fatalf("create course = %d %s", cRec.Code, cRec.Body.String())
	}
	var cDTO collections.CollectionDetailDTO
	_ = json.Unmarshal(cRec.Body.Bytes(), &cDTO)

	u1Rec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+cDTO.ID+"/units", `{"title":"Unit 1"}`, "owner-tok", "")
	u2Rec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+cDTO.ID+"/units", `{"title":"Unit 2"}`, "owner-tok", "")
	var u1DTO, u2DTO collections.CollectionDetailDTO
	_ = json.Unmarshal(u1Rec.Body.Bytes(), &u1DTO)
	_ = json.Unmarshal(u2Rec.Body.Bytes(), &u2DTO)

	// Reorder units via PUT .../units/order.
	reordU := doHTTP(t, srv, http.MethodPut, "/api/v1/collections/"+cDTO.ID+"/units/order", fmt.Sprintf(`{"unitIds":[%q,%q]}`, u2DTO.ID, u1DTO.ID), "owner-tok", "")
	if reordU.Code != http.StatusOK {
		t.Fatalf("PUT /units/order = %d %s", reordU.Code, reordU.Body.String())
	}

	// Add 2 items to u2, patch item, reorder items, remove item.
	addRec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+u2DTO.ID+"/items", fmt.Sprintf(`{"entries":[{"entryId":%q},{"entryId":%q}]}`, radPub, kanjiPub), "owner-tok", "")
	if addRec.Code != http.StatusOK {
		t.Fatalf("POST /items = %d %s", addRec.Code, addRec.Body.String())
	}
	patchItem := doHTTP(t, srv, http.MethodPatch, "/api/v1/collections/"+u2DTO.ID+"/items/"+kanjiPub, `{"note":"updated note","position":0}`, "owner-tok", "")
	if patchItem.Code != http.StatusOK {
		t.Fatalf("PATCH /items/{entryId} = %d %s", patchItem.Code, patchItem.Body.String())
	}
	reordItems := doHTTP(t, srv, http.MethodPut, "/api/v1/collections/"+u2DTO.ID+"/items/order", fmt.Sprintf(`{"entryIds":[%q,%q]}`, radPub, kanjiPub), "owner-tok", "")
	if reordItems.Code != http.StatusOK {
		t.Fatalf("PUT /items/order = %d %s", reordItems.Code, reordItems.Body.String())
	}
	delItem := doHTTP(t, srv, http.MethodDelete, "/api/v1/collections/"+u2DTO.ID+"/items/"+radPub, "", "owner-tok", "")
	if delItem.Code != http.StatusNoContent {
		t.Fatalf("DELETE /items/{entryId} = %d %s", delItem.Code, delItem.Body.String())
	}

	// Members: add editor, list, patch to viewer, subscribe, unsubscribe, self-leave.
	addMem := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+cDTO.ID+"/members", `{"username":"kenji","role":"editor"}`, "owner-tok", "")
	if addMem.Code != http.StatusCreated {
		t.Fatalf("POST /members = %d %s", addMem.Code, addMem.Body.String())
	}
	listMem := doHTTP(t, srv, http.MethodGet, "/api/v1/collections/"+cDTO.ID+"/members", "", "owner-tok", "")
	if listMem.Code != http.StatusOK {
		t.Fatalf("GET /members = %d %s", listMem.Code, listMem.Body.String())
	}
	patchMem := doHTTP(t, srv, http.MethodPatch, "/api/v1/collections/"+cDTO.ID+"/members/"+fx.editor.row.PublicID, `{"role":"viewer"}`, "owner-tok", "")
	if patchMem.Code != http.StatusOK {
		t.Fatalf("PATCH /members/{userId} = %d %s", patchMem.Code, patchMem.Body.String())
	}
	subRec := doHTTP(t, srv, http.MethodPut, "/api/v1/collections/"+cDTO.ID+"/subscription", "", "editor-tok", "")
	if subRec.Code != http.StatusOK {
		t.Fatalf("PUT /subscription = %d %s", subRec.Code, subRec.Body.String())
	}
	cloneRec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+cDTO.ID+"/clone", `{"title":"Cloned Course"}`, "editor-tok", "")
	if cloneRec.Code != http.StatusCreated {
		t.Fatalf("POST /clone = %d %s", cloneRec.Code, cloneRec.Body.String())
	}
	unsubRec := doHTTP(t, srv, http.MethodDelete, "/api/v1/collections/"+cDTO.ID+"/subscription", "", "editor-tok", "")
	if unsubRec.Code != http.StatusNoContent {
		t.Fatalf("DELETE /subscription = %d %s", unsubRec.Code, unsubRec.Body.String())
	}
	leaveRec := doHTTP(t, srv, http.MethodDelete, "/api/v1/collections/"+cDTO.ID+"/members/"+fx.editor.row.PublicID, "", "editor-tok", "")
	if leaveRec.Code != http.StatusNoContent {
		t.Fatalf("DELETE /members/{userId} self-leave = %d %s", leaveRec.Code, leaveRec.Body.String())
	}
	delCourse := doHTTP(t, srv, http.MethodDelete, "/api/v1/collections/"+cDTO.ID, "", "owner-tok", "")
	if delCourse.Code != http.StatusNoContent {
		t.Fatalf("DELETE /collections/{id} = %d %s", delCourse.Code, delCourse.Body.String())
	}
}
