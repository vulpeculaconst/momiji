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
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/internal/overlays"
	"github.com/vulpeculaconst/momiji/internal/server"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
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

	overlaySvc := overlays.NewService(database, logger)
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
		Health:            database,
		Logger:            logger,
		Authenticator:     authMap,
		RouteMaxBodyBytes: collections.ImportRouteMaxBodyBytes(),
		RegisterAPI:       h.Register,
	})
	if err != nil {
		t.Fatalf("server.NewServer: %v", err)
	}

	return srv, &testFixture{
		database:   database,
		overlaySvc: overlaySvc,
		svc:        svc,
		owner:      owner,
		editor:     editor,
		viewer:     viewer,
		stranger:   stranger,
		curator:    curator,
		admin:      admin,
		disabled:   disabled,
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
		"/api/v1/collections/{collectionId}/children:",
		"/api/v1/collections/{collectionId}/children/attach:",
		"/api/v1/collections/{collectionId}/children/order:",
		"/api/v1/collections/{collectionId}/items:",
		"/api/v1/collections/{collectionId}/items/presence:",
		"/api/v1/collections/{collectionId}/items/preview-components:",
		"/api/v1/collections/{collectionId}/items/{entryId}:",
		"/api/v1/collections/{collectionId}/items/{entryId}/move:",
		"/api/v1/collections/{collectionId}/items/{entryId}/overlay:",
		"/api/v1/collections/{collectionId}/items/{entryId}/effective:",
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
	srv, fx := newHTTPTestEnvWithLimiter(t, &logBuf, false)

	_, radPub := seedRadical(t, fx.database, "tree", "木", "tree")
	radRow, _ := fx.database.ReadQueries().GetLexiconEntryByPublicID(t.Context(), radPub)
	kanjiID, kanjiPub := seedKanji(t, fx.database, "林", "woods", &radRow.ID)
	seedKanjiReading(t, fx.database, kanjiID, "on", "リン", "", true, true, 0)

	// 1. Unauthenticated -> 401; MustChangePassword -> 403 auth.password_change_required.
	if rec := doHTTP(t, srv, http.MethodGet, "/api/v1/collections", "", "", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated GET /collections = %d, want 401", rec.Code)
	}
	if rec := doHTTP(t, srv, http.MethodGet, "/api/v1/collections", "", "rotate-tok", ""); rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "auth.password_change_required") {
		t.Fatalf("mustChangePassword GET /collections = %d %s", rec.Code, rec.Body.String())
	}

	// 2. Create root deck with settings (201 + Location) & child deck (201 + Location).
	createRootRec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections", `{
		"title":"Sensitive Secret Deck Title",
		"description":"Private Secret Description",
		"settings":{
			"defaultIncludeComponents":"direct",
			"defaultSkipEarlierItems":true,
			"enabledLocales":["en","de"],
			"primaryLocale":"en"
		}
	}`, "owner-tok", "")
	if createRootRec.Code != http.StatusCreated {
		t.Fatalf("POST /collections = %d %s", createRootRec.Code, createRootRec.Body.String())
	}
	var rootDTO collections.CollectionDetailDTO
	if err := json.Unmarshal(createRootRec.Body.Bytes(), &rootDTO); err != nil {
		t.Fatalf("unmarshal root: %v", err)
	}
	if gotLoc := createRootRec.Header().Get("Location"); gotLoc != "/api/v1/collections/"+rootDTO.ID {
		t.Fatalf("Location = %q, want /api/v1/collections/%s", gotLoc, rootDTO.ID)
	}
	if rootDTO.EffectiveSettings.DefaultIncludeComponents != "direct" || !rootDTO.EffectiveSettings.DefaultSkipEarlierItems || rootDTO.EffectiveSettings.PrimaryLocale != "en" || len(rootDTO.EffectiveSettings.EnabledLocales) != 2 {
		t.Fatalf("unexpected effectiveSettings on root: %+v", rootDTO.EffectiveSettings)
	}

	createChildRec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+rootDTO.ID+"/children", `{
		"title":"Child 01 Secret"
	}`, "owner-tok", "")
	if createChildRec.Code != http.StatusCreated {
		t.Fatalf("POST /children = %d %s", createChildRec.Code, createChildRec.Body.String())
	}
	var childDTO collections.CollectionDetailDTO
	_ = json.Unmarshal(createChildRec.Body.Bytes(), &childDTO)
	if childDTO.ParentID == nil || *childDTO.ParentID != rootDTO.ID || childDTO.Depth != 1 || len(childDTO.Ancestors) != 1 {
		t.Fatalf("unexpected child tree metadata: %+v", childDTO)
	}
	if childDTO.Settings.DefaultIncludeComponents != nil || childDTO.EffectiveSettings.DefaultIncludeComponents != "direct" || childDTO.EffectiveSettings.PrimaryLocale != "en" || len(childDTO.EffectiveSettings.EnabledLocales) != 2 {
		t.Fatalf("expected child to inherit effectiveSettings with nil overrides: %+v / %+v", childDTO.Settings, childDTO.EffectiveSettings)
	}

	// 3. Patch visibility on child -> 422 collection.root_only_operation; position on root -> 422 collection.position.child_only.
	if rec := doHTTP(t, srv, http.MethodPatch, "/api/v1/collections/"+childDTO.ID, `{"visibility":"private"}`, "owner-tok", ""); rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "collection.root_only_operation") {
		t.Fatalf("PATCH child visibility = %d %s", rec.Code, rec.Body.String())
	}
	if rec := doHTTP(t, srv, http.MethodPatch, "/api/v1/collections/"+rootDTO.ID, `{"position":0}`, "owner-tok", ""); rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "collection.position.child_only") {
		t.Fatalf("PATCH root position = %d %s", rec.Code, rec.Body.String())
	}
	if rec := doHTTP(t, srv, http.MethodPatch, "/api/v1/collections/"+rootDTO.ID, `{"settings":{"defaultIncludeComponents":null}}`, "owner-tok", ""); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("PATCH root setting null = %d %s, want 422", rec.Code, rec.Body.String())
	}

	// Stranger gets 404 concealment on private root & child.
	if rec := doHTTP(t, srv, http.MethodPatch, "/api/v1/collections/"+childDTO.ID, `{"visibility":"private"}`, "stranger-tok", ""); rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "collection.not_found") {
		t.Fatalf("stranger PATCH private child = %d %s", rec.Code, rec.Body.String())
	}

	// 4. Add items with includeComponents=recursive.
	addItemsRec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+childDTO.ID+"/items", fmt.Sprintf(`{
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

	// 5. Presence check on child deck.
	presRec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+childDTO.ID+"/items/presence", fmt.Sprintf(`{"entryIds":[%q,%q]}`, radPub, kanjiPub), "owner-tok", "")
	if presRec.Code != http.StatusOK {
		t.Fatalf("POST /items/presence = %d %s", presRec.Code, presRec.Body.String())
	}
	var presOut collections.CollectionItemPresenceDTO
	_ = json.Unmarshal(presRec.Body.Bytes(), &presOut)
	if len(presOut.PresentIDs) != 2 {
		t.Fatalf("expected 2 presentIds, got %+v", presOut)
	}

	// 6. Overlay CRUD + Effective view (strictly Base -> Deck).
	putOverlayRec := doHTTP(t, srv, http.MethodPut, "/api/v1/collections/"+childDTO.ID+"/items/"+kanjiPub+"/overlay", `{
		"readingSelectionMode":"all_except_hidden",
		"customReadings":[{"readingType":"kun","reading":"はやし","okurigana":"","isPrimary":true,"sortOrder":0}],
		"note":"Deck Sensitive Overlay Note",
		"translations":{
			"en":{
				"synonyms":["forest"],
				"meaningMnemonic":"Deck Sensitive Mnemonic"
			}
		}
	}`, "owner-tok", "")
	if putOverlayRec.Code != http.StatusOK {
		t.Fatalf("PUT /items/{entryId}/overlay = %d %s", putOverlayRec.Code, putOverlayRec.Body.String())
	}
	if _, err := fx.overlaySvc.Put(t.Context(), fx.owner.principal, kanjiPub, overlays.PutInput{
		Content: entryoverlay.ContentOverlay{
			MeaningMnemonic: testDoc(t, "Personal Secret Mnemonic"),
			Note:            testDoc(t, "Personal Secret Note"),
		},
	}); err != nil {
		t.Fatalf("seed personal overlay: %v", err)
	}
	effRec := doHTTP(t, srv, http.MethodGet, "/api/v1/collections/"+childDTO.ID+"/items/"+kanjiPub+"/effective?locale=en", "", "owner-tok", "")
	if effRec.Code != http.StatusOK {
		t.Fatalf("GET /effective = %d %s", effRec.Code, effRec.Body.String())
	}
	var effOut collections.EffectiveCollectionItemDTO
	_ = json.Unmarshal(effRec.Body.Bytes(), &effOut)
	if docText(effOut.MeaningMnemonic.ToDocument()) != "Deck Sensitive Mnemonic" || effOut.MeaningMnemonicSource != "collection" || effOut.MeaningMnemonicLocale != "en" || effOut.ActiveLocale != "en" {
		t.Fatalf("unexpected effective view: %+v", effOut)
	}

	// 7. Item move + 409 duplicate + 404 concealment for uneditable/unviewable target.
	destRec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections", `{"title":"Destination Deck"}`, "owner-tok", "")
	if destRec.Code != http.StatusCreated {
		t.Fatalf("create dest deck = %d", destRec.Code)
	}
	var destDTO collections.CollectionDetailDTO
	_ = json.Unmarshal(destRec.Body.Bytes(), &destDTO)

	strangerRec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections", `{"title":"Stranger Private Deck"}`, "stranger-tok", "")
	var strangerDTO collections.CollectionDetailDTO
	_ = json.Unmarshal(strangerRec.Body.Bytes(), &strangerDTO)

	if rec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+childDTO.ID+"/items/"+radPub+"/move", fmt.Sprintf(`{"targetCollectionId":%q}`, strangerDTO.ID), "owner-tok", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("move to unviewable target = %d %s, want 404", rec.Code, rec.Body.String())
	}
	moveRec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+childDTO.ID+"/items/"+radPub+"/move", fmt.Sprintf(`{"targetCollectionId":%q}`, destDTO.ID), "owner-tok", "")
	if moveRec.Code != http.StatusOK {
		t.Fatalf("POST /items/{entryId}/move = %d %s", moveRec.Code, moveRec.Body.String())
	}
	if rec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+childDTO.ID+"/items/"+kanjiPub+"/move", fmt.Sprintf(`{"targetCollectionId":%q}`, childDTO.ID), "owner-tok", ""); rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "collection.item.already_present") {
		t.Fatalf("move onto self = %d %s, want 409", rec.Code, rec.Body.String())
	}

	// 8. List collections with containsEntryId & excludeSubtreeOf.
	listRec := doHTTP(t, srv, http.MethodGet, "/api/v1/collections?scope=mine&containsEntryId="+radPub+"&excludeSubtreeOf="+rootDTO.ID, "", "owner-tok", "")
	if listRec.Code != http.StatusOK {
		t.Fatalf("GET /collections = %d %s", listRec.Code, listRec.Body.String())
	}
	var listOut collections.CollectionListDTO
	_ = json.Unmarshal(listRec.Body.Bytes(), &listOut)
	if listOut.Total != 1 || listOut.Items[0].ID != destDTO.ID || listOut.Items[0].ContainsEntry == nil || !*listOut.Items[0].ContainsEntry {
		t.Fatalf("unexpected filtered list output: %+v", listOut)
	}

	// 9. Attach destDTO under rootDTO (move mode).
	attachRec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+rootDTO.ID+"/children/attach", fmt.Sprintf(`{"sourceCollectionId":%q,"mode":"move"}`, destDTO.ID), "owner-tok", "")
	if attachRec.Code != http.StatusOK {
		t.Fatalf("POST /children/attach = %d %s", attachRec.Code, attachRec.Body.String())
	}

	// 10. Add member by username (201), verify logs contain ZERO PII (no username, title, description, note, or mnemonic).
	addMemRec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+rootDTO.ID+"/members", `{"username":"kenji","role":"editor"}`, "owner-tok", "198.51.100.5:1234")
	if addMemRec.Code != http.StatusCreated {
		t.Fatalf("POST /members = %d %s", addMemRec.Code, addMemRec.Body.String())
	}

	logs := logBuf.String()
	for _, forbidden := range []string{
		"Sensitive Secret Deck Title",
		"Private Secret Description",
		"Child 01 Secret",
		"Sensitive Item Note",
		"Deck Sensitive Mnemonic",
		"Deck Sensitive Overlay Note",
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
	cRec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections", `{"title":"RL Deck"}`, "owner-tok", "198.51.100.10:1111")
	if cRec.Code != http.StatusCreated {
		t.Fatalf("create deck = %d", cRec.Code)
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
	kanjiID, kanjiPub := seedKanji(t, fx.database, "泉", "spring", nil)
	seedKanjiReading(t, fx.database, kanjiID, "on", "セン", "", true, true, 0)
	seedKanjiReading(t, fx.database, kanjiID, "kun", "いずみ", "", true, true, 1)
	seedKanjiReading(t, fx.database, kanjiID, "nanori", "いず", "", false, false, 2)

	// Create root deck & 2 children via HTTP.
	cRec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections", `{"title":"E2E Deck","visibility":"private"}`, "owner-tok", "")
	if cRec.Code != http.StatusCreated {
		t.Fatalf("create deck = %d %s", cRec.Code, cRec.Body.String())
	}
	var cDTO collections.CollectionDetailDTO
	_ = json.Unmarshal(cRec.Body.Bytes(), &cDTO)

	u1Rec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+cDTO.ID+"/children", `{"title":"Child 1"}`, "owner-tok", "")
	u2Rec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+cDTO.ID+"/children", `{"title":"Child 2"}`, "owner-tok", "")
	var u1DTO, u2DTO collections.CollectionDetailDTO
	_ = json.Unmarshal(u1Rec.Body.Bytes(), &u1DTO)
	_ = json.Unmarshal(u2Rec.Body.Bytes(), &u2DTO)

	// Reorder children via PUT .../children/order.
	reordC := doHTTP(t, srv, http.MethodPut, "/api/v1/collections/"+cDTO.ID+"/children/order", fmt.Sprintf(`{"childIds":[%q,%q]}`, u2DTO.ID, u1DTO.ID), "owner-tok", "")
	if reordC.Code != http.StatusOK {
		t.Fatalf("PUT /children/order = %d %s", reordC.Code, reordC.Body.String())
	}

	// Add 2 items to u2, patch item, list items (checking enrichment), reorder items, remove item.
	addRec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+u2DTO.ID+"/items", fmt.Sprintf(`{"entries":[{"entryId":%q},{"entryId":%q}]}`, radPub, kanjiPub), "owner-tok", "")
	if addRec.Code != http.StatusOK {
		t.Fatalf("POST /items = %d %s", addRec.Code, addRec.Body.String())
	}
	patchItem := doHTTP(t, srv, http.MethodPatch, "/api/v1/collections/"+u2DTO.ID+"/items/"+kanjiPub, `{"note":"updated note","position":0}`, "owner-tok", "")
	if patchItem.Code != http.StatusOK {
		t.Fatalf("PATCH /items/{entryId} = %d %s", patchItem.Code, patchItem.Body.String())
	}
	listItems := doHTTP(t, srv, http.MethodGet, "/api/v1/collections/"+u2DTO.ID+"/items?locale=en", "", "owner-tok", "")
	if listItems.Code != http.StatusOK {
		t.Fatalf("GET /items = %d %s", listItems.Code, listItems.Body.String())
	}
	var itemsOut collections.CollectionItemListDTO
	_ = json.Unmarshal(listItems.Body.Bytes(), &itemsOut)
	if len(itemsOut.Items) != 2 ||
		!itemsOut.Items[0].OverlaySummary.HasNote ||
		itemsOut.Items[0].OverlaySummary.ReadingSelectionMode != "selected_only" ||
		itemsOut.Items[0].OverlaySummary.ActiveReadingCount != 1 ||
		itemsOut.Items[0].OverlaySummary.TotalReadingCount != 2 ||
		len(itemsOut.Items[0].OverlaySummary.ActiveReadings) != 1 ||
		itemsOut.Items[0].OverlaySummary.ActiveReadings[0].Reading != "セン" ||
		itemsOut.Items[1].Entry.JapaneseName == nil ||
		itemsOut.Items[1].OverlaySummary.ActiveReadings == nil ||
		len(itemsOut.Items[1].OverlaySummary.ActiveReadings) != 0 {
		t.Fatalf("unexpected enriched items list: %+v", itemsOut)
	}
	if !strings.Contains(listItems.Body.String(), `"activeReadings":[]`) {
		t.Fatalf("expected non-null empty activeReadings JSON array for radical, got %s", listItems.Body.String())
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
	cloneRec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+cDTO.ID+"/clone", `{"title":"Cloned Deck"}`, "editor-tok", "")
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
	delDeck := doHTTP(t, srv, http.MethodDelete, "/api/v1/collections/"+cDTO.ID, "", "owner-tok", "")
	if delDeck.Code != http.StatusNoContent {
		t.Fatalf("DELETE /collections/{id} = %d %s", delDeck.Code, delDeck.Body.String())
	}
}

func TestHTTPThreeLayerOverlayResolutionAndNormalization(t *testing.T) {
	srv, fx := newHTTPTestEnvWithLimiter(t, nil, false)
	ctx := t.Context()

	kanjiID, kanjiPub := seedKanji(t, fx.database, "食", "Eat", nil)
	if _, err := fx.database.WriteQueries().InsertKanjiMeaning(ctx, sqlcgen.InsertKanjiMeaningParams{
		KanjiID: kanjiID, Locale: "en", Meaning: "Food", IsPrimary: 0, SortOrder: 1,
	}); err != nil {
		t.Fatalf("InsertKanjiMeaning(Food): %v", err)
	}
	seedKanjiReading(t, fx.database, kanjiID, "on", "ショク", "", true, true, 0)
	seedKanjiReading(t, fx.database, kanjiID, "on", "ジキ", "", false, true, 1)
	seedKanjiReading(t, fx.database, kanjiID, "kun", "た", "べる", true, true, 2)

	// Create root with NFD title ("Cafe\u0301") -> NFC ("Café"), plus child deck.
	rootRec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections", `{"title":"Cafe\u0301 Root"}`, "owner-tok", "")
	if rootRec.Code != http.StatusCreated {
		t.Fatalf("POST /collections = %d %s", rootRec.Code, rootRec.Body.String())
	}
	var rootDTO collections.CollectionDetailDTO
	_ = json.Unmarshal(rootRec.Body.Bytes(), &rootDTO)
	if rootDTO.Title != "Café Root" {
		t.Fatalf("expected NFC normalized title 'Café Root', got %q", rootDTO.Title)
	}

	childRec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+rootDTO.ID+"/children", `{"title":"Unit 1"}`, "owner-tok", "")
	if childRec.Code != http.StatusCreated {
		t.Fatalf("POST /children = %d %s", childRec.Code, childRec.Body.String())
	}
	var childDTO collections.CollectionDetailDTO
	_ = json.Unmarshal(childRec.Body.Bytes(), &childDTO)

	if rec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+childDTO.ID+"/items", fmt.Sprintf(`{"entries":[{"entryId":%q}]}`, kanjiPub), "owner-tok", ""); rec.Code != http.StatusOK {
		t.Fatalf("POST /items = %d %s", rec.Code, rec.Body.String())
	}

	// Put deck overlay with selected_only readings + NFD custom reading ("た\u3099" + "へ\u3099ます") + NFD synonym ("Cafe\u0301").
	putDeckOv := doHTTP(t, srv, http.MethodPut, "/api/v1/collections/"+childDTO.ID+"/items/"+kanjiPub+"/overlay", `{
		"readingSelectionMode":"selected_only",
		"readingRules":[
			{"readingType":"on","reading":"ショク","okurigana":""},
			{"readingType":"kun","reading":"た","okurigana":"べる"}
		],
		"customReadings":[
			{"readingType":"kun","reading":"た\u3099","okurigana":"へ\u3099ます","isPrimary":false,"sortOrder":0}
		],
		"note":"Deck Note",
		"translations":{
			"en":{
				"meaningSelectionMode":"all_except_hidden",
				"meaningRules":["food"],
				"synonyms":["Cafe\u0301"],
				"meaningMnemonic":"Deck MM",
				"readingMnemonic":"Deck RM"
			}
		}
	}`, "owner-tok", "")
	if putDeckOv.Code != http.StatusOK {
		t.Fatalf("PUT /overlay = %d %s", putDeckOv.Code, putDeckOv.Body.String())
	}
	var deckOvDTO collections.CollectionContentOverlayDTO
	_ = json.Unmarshal(putDeckOv.Body.Bytes(), &deckOvDTO)
	if len(deckOvDTO.CustomReadings) != 1 || deckOvDTO.CustomReadings[0].Reading != "だ" || deckOvDTO.CustomReadings[0].Okurigana != "べます" {
		t.Fatalf("expected NFC normalized custom reading (だ.べます), got %+v", deckOvDTO.CustomReadings)
	}
	if len(deckOvDTO.Translations["en"].Synonyms) != 1 || deckOvDTO.Translations["en"].Synonyms[0] != "Café" {
		t.Fatalf("expected NFC normalized synonym 'Café', got %v", deckOvDTO.Translations["en"].Synonyms)
	}

	// Seed user overlay; verify it NEVER bleeds into deck GET /effective.
	if _, err := fx.overlaySvc.Put(ctx, fx.owner.principal, kanjiPub, overlays.PutInput{
		Content: entryoverlay.ContentOverlay{
			ReadingSelectionMode: entryoverlay.SelectionSelectedOnly,
			ReadingRules: []entryoverlay.ReadingKey{
				{ReadingType: entryoverlay.ReadingTypeKun, Reading: "た", Okurigana: "べる"},
			},
			CustomReadings: []entryoverlay.CustomReading{
				{ReadingType: entryoverlay.ReadingTypeKun, Reading: "め", Okurigana: "しあがる", SortOrder: 0},
			},
			Synonyms:        []string{"Dine"},
			MeaningMnemonic: testDoc(t, "User MM"),
			ReadingMnemonic: testDoc(t, "User RM"),
			Note:            testDoc(t, "User Note"),
		},
	}); err != nil {
		t.Fatalf("seed user overlay: %v", err)
	}

	getEffective := func(loc string) collections.EffectiveCollectionItemDTO {
		t.Helper()
		rec := doHTTP(t, srv, http.MethodGet, "/api/v1/collections/"+childDTO.ID+"/items/"+kanjiPub+"/effective?locale="+loc, "", "owner-tok", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /effective = %d %s", rec.Code, rec.Body.String())
		}
		var dto collections.EffectiveCollectionItemDTO
		if err := json.Unmarshal(rec.Body.Bytes(), &dto); err != nil {
			t.Fatalf("unmarshal effective: %v", err)
		}
		return dto
	}

	// 1. Strictly Base -> Deck: deck readings, deck synonym "Café", deck mnemonics; zero user overlay bleed.
	eff1 := getEffective("en")
	if docText(eff1.MeaningMnemonic.ToDocument()) != "Deck MM" || eff1.MeaningMnemonicSource != "collection" || eff1.MeaningMnemonicLocale != "en" || docText(eff1.ReadingMnemonic.ToDocument()) != "Deck RM" {
		t.Fatalf("eff1 unexpected deck mnemonics: %+v", eff1)
	}
	if len(eff1.Readings) != 3 {
		t.Fatalf("eff1 readings = %+v, want [ショク (base), た.べる (base), だ.べます (collection)]", eff1.Readings)
	}
	for _, r := range eff1.Readings {
		if r.Reading == "ジキ" || r.Reading == "め" {
			t.Fatalf("unexpected reading in deck effective view: %+v", eff1.Readings)
		}
	}
	for _, m := range eff1.Meanings {
		if m.Meaning == "Dine" {
			t.Fatalf("personal synonym 'Dine' must not appear in deck effective view: %+v", eff1.Meanings)
		}
	}

	// 2. Child collection rejects setting enabledLocales with 422.
	if rec := doHTTP(t, srv, http.MethodPatch, "/api/v1/collections/"+childDTO.ID, `{"settings":{"enabledLocales":["de"]}}`, "owner-tok", ""); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("PATCH child enabledLocales = %d %s, want 422", rec.Code, rec.Body.String())
	}

	// 3. Enable "de" on root -> GET /effective?locale=de falls back Deck[de] -> Deck[en] for mnemonic.
	if rec := doHTTP(t, srv, http.MethodPatch, "/api/v1/collections/"+rootDTO.ID, `{"settings":{"enabledLocales":["en","de"],"primaryLocale":"en"}}`, "owner-tok", ""); rec.Code != http.StatusOK {
		t.Fatalf("PATCH root enabledLocales = %d %s", rec.Code, rec.Body.String())
	}
	effDe := getEffective("de")
	if effDe.ActiveLocale != "de" || docText(effDe.MeaningMnemonic.ToDocument()) != "Deck MM" || effDe.MeaningMnemonicLocale != "en" || effDe.MeaningMnemonicSource != "collection" {
		t.Fatalf("expected DE deck view to fall back to EN deck mnemonic, got %+v", effDe)
	}
}

func TestHTTPAttachChildStatusLocationAndSecurity(t *testing.T) {
	srv, fx := newHTTPTestEnvWithLimiter(t, nil, false)
	_, radPub := seedRadical(t, fx.database, "mountain", "山", "mountain")

	// Regular owner PATCH visibility=published -> 403 auth.forbidden.
	ownerRootRec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections", `{"title":"Owner Root"}`, "owner-tok", "")
	var ownerRoot collections.CollectionDetailDTO
	_ = json.Unmarshal(ownerRootRec.Body.Bytes(), &ownerRoot)

	if rec := doHTTP(t, srv, http.MethodPatch, "/api/v1/collections/"+ownerRoot.ID, `{"visibility":"published"}`, "owner-tok", ""); rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "auth.forbidden") {
		t.Fatalf("regular owner publish = %d %s, want 403 auth.forbidden", rec.Code, rec.Body.String())
	}

	// Curator creates published deck + shares with owner as viewer; owner gets 404 on MoveItem target.
	curRec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections", `{"title":"Curator Published","visibility":"published"}`, "curator-tok", "")
	if curRec.Code != http.StatusCreated {
		t.Fatalf("curator create = %d %s", curRec.Code, curRec.Body.String())
	}
	var curDTO collections.CollectionDetailDTO
	_ = json.Unmarshal(curRec.Body.Bytes(), &curDTO)

	if rec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+ownerRoot.ID+"/items", fmt.Sprintf(`{"entries":[{"entryId":%q}]}`, radPub), "owner-tok", ""); rec.Code != http.StatusOK {
		t.Fatalf("add rad = %d %s", rec.Code, rec.Body.String())
	}
	if rec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+ownerRoot.ID+"/items/"+radPub+"/move", fmt.Sprintf(`{"targetCollectionId":%q}`, curDTO.ID), "owner-tok", ""); rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "collection.not_found") {
		t.Fatalf("MoveItem to other user's published deck = %d %s, want 404 collection.not_found", rec.Code, rec.Body.String())
	}
	if rec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+curDTO.ID+"/members", `{"username":"hana","role":"viewer"}`, "curator-tok", ""); rec.Code != http.StatusCreated {
		t.Fatalf("share viewer = %d %s", rec.Code, rec.Body.String())
	}
	if rec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+ownerRoot.ID+"/items/"+radPub+"/move", fmt.Sprintf(`{"targetCollectionId":%q}`, curDTO.ID), "owner-tok", ""); rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "collection.not_found") {
		t.Fatalf("MoveItem to shared-as-viewer deck = %d %s, want 404 collection.not_found", rec.Code, rec.Body.String())
	}

	// AttachChild mode=clone -> 201 Created + Location header; mode=move -> 200 OK without Location + cleans members/subscriptions.
	cloneAttachRec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+ownerRoot.ID+"/children/attach", fmt.Sprintf(`{"sourceCollectionId":%q,"mode":"clone"}`, curDTO.ID), "owner-tok", "")
	if cloneAttachRec.Code != http.StatusCreated {
		t.Fatalf("AttachChild(clone) = %d %s, want 201", cloneAttachRec.Code, cloneAttachRec.Body.String())
	}
	var clonedChild collections.CollectionDetailDTO
	_ = json.Unmarshal(cloneAttachRec.Body.Bytes(), &clonedChild)
	if gotLoc := cloneAttachRec.Header().Get("Location"); gotLoc != "/api/v1/collections/"+clonedChild.ID {
		t.Fatalf("AttachChild(clone) Location = %q, want /api/v1/collections/%s", gotLoc, clonedChild.ID)
	}

	demoteRec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections", `{"title":"To Demote"}`, "owner-tok", "")
	var demoteDTO collections.CollectionDetailDTO
	_ = json.Unmarshal(demoteRec.Body.Bytes(), &demoteDTO)
	if rec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+demoteDTO.ID+"/members", `{"username":"mika","role":"viewer"}`, "owner-tok", ""); rec.Code != http.StatusCreated {
		t.Fatalf("add member on demoteDTO = %d %s", rec.Code, rec.Body.String())
	}
	if rec := doHTTP(t, srv, http.MethodPut, "/api/v1/collections/"+demoteDTO.ID+"/subscription", "", "viewer-tok", ""); rec.Code != http.StatusOK {
		t.Fatalf("subscribe viewer to demoteDTO = %d %s", rec.Code, rec.Body.String())
	}
	moveAttachRec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+ownerRoot.ID+"/children/attach", fmt.Sprintf(`{"sourceCollectionId":%q,"mode":"move"}`, demoteDTO.ID), "owner-tok", "")
	if moveAttachRec.Code != http.StatusOK {
		t.Fatalf("AttachChild(move) = %d %s, want 200", moveAttachRec.Code, moveAttachRec.Body.String())
	}
	if gotLoc := moveAttachRec.Header().Get("Location"); gotLoc != "" {
		t.Fatalf("AttachChild(move) Location = %q, want empty", gotLoc)
	}
	demoteRow, _ := fx.database.ReadQueries().GetCollectionByPublicID(t.Context(), demoteDTO.ID)
	if cnt, _ := fx.database.ReadQueries().CountCollectionMembers(t.Context(), demoteRow.ID); cnt != 0 {
		t.Fatalf("expected 0 members after root demotion, got %d", cnt)
	}
	if cnt, _ := fx.database.ReadQueries().CountCollectionSubscribers(t.Context(), demoteRow.ID); cnt != 0 {
		t.Fatalf("expected 0 subscribers after root demotion, got %d", cnt)
	}

	// POST /items/presence rejects non-JSON Content-Type with 415 Unsupported Media Type.
	req415 := httptest.NewRequest(http.MethodPost, "/api/v1/collections/"+ownerRoot.ID+"/items/presence", strings.NewReader(`{"entryIds":[]}`))
	req415.Header.Set("Content-Type", "text/plain")
	req415.Header.Set("Sec-Fetch-Site", "same-origin")
	req415.Header.Set("Authorization", "Bearer owner-tok")
	rec415 := httptest.NewRecorder()
	srv.ServeHTTP(rec415, req415)
	if rec415.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("POST /items/presence text/plain = %d, want 415", rec415.Code)
	}

	// ListCollections(excludeSubtreeOf) against stranger's private collection matches nonexistent ID identically.
	strangerRec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections", `{"title":"Stranger Private"}`, "stranger-tok", "")
	var strangerDTO collections.CollectionDetailDTO
	_ = json.Unmarshal(strangerRec.Body.Bytes(), &strangerDTO)
	missingPub, _ := publicid.New()
	listPriv := doHTTP(t, srv, http.MethodGet, "/api/v1/collections?scope=mine&excludeSubtreeOf="+strangerDTO.ID, "", "owner-tok", "")
	listMiss := doHTTP(t, srv, http.MethodGet, "/api/v1/collections?scope=mine&excludeSubtreeOf="+missingPub, "", "owner-tok", "")
	if listPriv.Code != http.StatusOK || listMiss.Code != http.StatusOK || listPriv.Body.String() != listMiss.Body.String() {
		t.Fatalf("excludeSubtreeOf unviewable leaked difference:\npriv=%d %s\nmiss=%d %s",
			listPriv.Code, listPriv.Body.String(), listMiss.Code, listMiss.Body.String())
	}
}

func TestHTTPPreviewComponentsExcludeAndParentRole(t *testing.T) {
	srv, fx := newHTTPTestEnvWithLimiter(t, nil, false)

	radWaterID, radWaterPub := seedRadical(t, fx.database, "water-http", "氵", "Water")
	radMotherID, radMotherPub := seedRadical(t, fx.database, "mother-http", "母", "Mother")
	radUnrelID, radUnrelPub := seedRadical(t, fx.database, "tree-http", "木", "Tree")
	_ = radUnrelID
	kSeaID, kSeaPub := seedKanji(t, fx.database, "海", "sea", nil)
	linkKanjiComponent(t, fx.database, kSeaID, radWaterID, 0)
	linkKanjiComponent(t, fx.database, kSeaID, radMotherID, 1)

	createRec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections", `{"title":"HTTP Preview Deck","settings":{"defaultIncludeComponents":"direct"}}`, "owner-tok", "")
	if createRec.Code != http.StatusCreated {
		t.Fatalf("create deck = %d %s", createRec.Code, createRec.Body.String())
	}
	var deck collections.CollectionDetailDTO
	_ = json.Unmarshal(createRec.Body.Bytes(), &deck)

	// Share with viewer so we can verify CanEditCollection enforcement on preview-components.
	if rec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+deck.ID+"/members", `{"username":"mika","role":"viewer"}`, "owner-tok", ""); rec.Code != http.StatusCreated {
		t.Fatalf("add viewer = %d %s", rec.Code, rec.Body.String())
	}

	previewPath := "/api/v1/collections/" + deck.ID + "/items/preview-components?locale=en"
	previewBody := fmt.Sprintf(`{"entries":[{"entryId":%q}]}`, kSeaPub)

	// 401 unauthenticated.
	if rec := doHTTP(t, srv, http.MethodPost, previewPath, previewBody, "", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauth preview = %d, want 401", rec.Code)
	}
	// 403 viewer (requires CanEditCollection).
	if rec := doHTTP(t, srv, http.MethodPost, previewPath, previewBody, "viewer-tok", ""); rec.Code != http.StatusForbidden {
		t.Fatalf("viewer preview = %d %s, want 403", rec.Code, rec.Body.String())
	}
	// 404 stranger.
	if rec := doHTTP(t, srv, http.MethodPost, previewPath, previewBody, "stranger-tok", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("stranger preview = %d %s, want 404", rec.Code, rec.Body.String())
	}
	// 415 non-JSON.
	req415 := httptest.NewRequest(http.MethodPost, previewPath, strings.NewReader(previewBody))
	req415.Header.Set("Content-Type", "text/plain")
	req415.Header.Set("Sec-Fetch-Site", "same-origin")
	req415.Header.Set("Authorization", "Bearer owner-tok")
	rec415 := httptest.NewRecorder()
	srv.ServeHTTP(rec415, req415)
	if rec415.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("preview text/plain = %d, want 415", rec415.Code)
	}

	// 200 OK owner dry-run preview.
	prevRec := doHTTP(t, srv, http.MethodPost, previewPath, previewBody, "owner-tok", "")
	if prevRec.Code != http.StatusOK {
		t.Fatalf("owner preview = %d %s, want 200", prevRec.Code, prevRec.Body.String())
	}
	var prevDTO collections.PreviewCollectionComponentsResultDTO
	if err := json.Unmarshal(prevRec.Body.Bytes(), &prevDTO); err != nil {
		t.Fatalf("unmarshal preview: %v", err)
	}
	if len(prevDTO.Components) != 2 || prevDTO.Components[0].EntryID != radWaterPub || prevDTO.Components[1].EntryID != radMotherPub {
		t.Fatalf("preview components = %+v, want [氵, 母]", prevDTO.Components)
	}
	if prevDTO.Components[0].ParentEntryID == nil || *prevDTO.Components[0].ParentEntryID != kSeaPub {
		t.Fatalf("preview parentEntryId = %v, want %s", prevDTO.Components[0].ParentEntryID, kSeaPub)
	}

	// Confirm zero DB mutation after preview.
	list0Rec := doHTTP(t, srv, http.MethodGet, "/api/v1/collections/"+deck.ID+"/items", "", "owner-tok", "")
	var list0 collections.CollectionItemListDTO
	_ = json.Unmarshal(list0Rec.Body.Bytes(), &list0)
	if list0.Total != 0 {
		t.Fatalf("expected 0 items after preview, got %d", list0.Total)
	}

	// 422 on invalid excludeComponentIds entry ID.
	if rec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+deck.ID+"/items",
		fmt.Sprintf(`{"entries":[{"entryId":%q}],"excludeComponentIds":["bad!"]}`, kSeaPub),
		"owner-tok", ""); rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "collection.item.invalid_entry_id") {
		t.Fatalf("add with invalid excludeComponentIds = %d %s, want 422 collection.item.invalid_entry_id", rec.Code, rec.Body.String())
	}

	// 422 on >100 excludeComponentIds.
	tooManyEx := make([]string, collections.MaxExcludeComponentIDs+1)
	for i := range tooManyEx {
		id, err := publicid.New()
		if err != nil {
			t.Fatalf("publicid.New: %v", err)
		}
		tooManyEx[i] = fmt.Sprintf("%q", id)
	}
	if rec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+deck.ID+"/items",
		fmt.Sprintf(`{"entries":[{"entryId":%q}],"excludeComponentIds":[%s]}`, kSeaPub, strings.Join(tooManyEx, ",")),
		"owner-tok", ""); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("add with >100 excludeComponentIds = %d %s, want 422", rec.Code, rec.Body.String())
	}

	// Add 海 excluding 母 -> inserts 氵 (nested component) + 海 (top-level).
	addRec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+deck.ID+"/items",
		fmt.Sprintf(`{"entries":[{"entryId":%q}],"excludeComponentIds":[%q]}`, kSeaPub, radMotherPub),
		"owner-tok", "")
	if addRec.Code != http.StatusOK {
		t.Fatalf("add with excludeComponentIds = %d %s", addRec.Code, addRec.Body.String())
	}
	var addDTO collections.AddCollectionItemsResultDTO
	_ = json.Unmarshal(addRec.Body.Bytes(), &addDTO)
	if len(addDTO.Added) != 2 || addDTO.Added[0].EntryID != radWaterPub || addDTO.Added[1].EntryID != kSeaPub {
		t.Fatalf("addDTO.Added = %+v, want [氵, 海]", addDTO.Added)
	}
	if addDTO.Added[0].ParentRole == nil || *addDTO.Added[0].ParentRole != "component" {
		t.Fatalf("added component parentRole = %v, want component", addDTO.Added[0].ParentRole)
	}
	if addDTO.Added[1].ParentRole != nil {
		t.Fatalf("added top-level kanji parentRole = %v, want nil", addDTO.Added[1].ParentRole)
	}

	// Add 木 standalone, then PATCH to attach under 海 -> 422 collection.item.parent_component_mismatch.
	if rec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+deck.ID+"/items",
		fmt.Sprintf(`{"entries":[{"entryId":%q}],"includeComponents":"none"}`, radUnrelPub),
		"owner-tok", ""); rec.Code != http.StatusOK {
		t.Fatalf("add 木 = %d %s", rec.Code, rec.Body.String())
	}
	mismatchRec := doHTTP(t, srv, http.MethodPatch, "/api/v1/collections/"+deck.ID+"/items/"+radUnrelPub,
		fmt.Sprintf(`{"parentEntryId":%q}`, kSeaPub), "owner-tok", "")
	if mismatchRec.Code != http.StatusUnprocessableEntity || !strings.Contains(mismatchRec.Body.String(), "collection.item.parent_component_mismatch") {
		t.Fatalf("PATCH unrelated component = %d %s, want 422 parent_component_mismatch", mismatchRec.Code, mismatchRec.Body.String())
	}

	// PATCH 氵 to detach -> parentEntryId=null, parentRole=null.
	detachRec := doHTTP(t, srv, http.MethodPatch, "/api/v1/collections/"+deck.ID+"/items/"+radWaterPub,
		`{"parentEntryId":null}`, "owner-tok", "")
	if detachRec.Code != http.StatusOK {
		t.Fatalf("PATCH detach 氵 = %d %s", detachRec.Code, detachRec.Body.String())
	}
	var detachedDTO collections.CollectionItemDTO
	_ = json.Unmarshal(detachRec.Body.Bytes(), &detachedDTO)
	if detachedDTO.ParentEntryID != nil || detachedDTO.ParentRole != nil {
		t.Fatalf("detachedDTO expected nil parent & role, got %+v", detachedDTO)
	}

	// Re-attach 氵 under 海 as component, then PATCH with explicit {"parentEntryId":null,"parentRole":null}.
	reattachRec := doHTTP(t, srv, http.MethodPatch, "/api/v1/collections/"+deck.ID+"/items/"+radWaterPub,
		fmt.Sprintf(`{"parentEntryId":%q,"parentRole":"component"}`, kSeaPub), "owner-tok", "")
	if reattachRec.Code != http.StatusOK {
		t.Fatalf("PATCH reattach 氵 = %d %s", reattachRec.Code, reattachRec.Body.String())
	}
	var reattachedDTO collections.CollectionItemDTO
	_ = json.Unmarshal(reattachRec.Body.Bytes(), &reattachedDTO)
	if reattachedDTO.ParentEntryID == nil || *reattachedDTO.ParentEntryID != kSeaPub || reattachedDTO.ParentRole == nil || *reattachedDTO.ParentRole != "component" {
		t.Fatalf("reattachedDTO expected (%s, component), got %+v", kSeaPub, reattachedDTO)
	}
	explicitDetachRec := doHTTP(t, srv, http.MethodPatch, "/api/v1/collections/"+deck.ID+"/items/"+radWaterPub,
		`{"parentEntryId":null,"parentRole":null}`, "owner-tok", "")
	if explicitDetachRec.Code != http.StatusOK {
		t.Fatalf("PATCH explicit null detach 氵 = %d %s", explicitDetachRec.Code, explicitDetachRec.Body.String())
	}
	var explicitDetachedDTO collections.CollectionItemDTO
	_ = json.Unmarshal(explicitDetachRec.Body.Bytes(), &explicitDetachedDTO)
	if explicitDetachedDTO.ParentEntryID != nil || explicitDetachedDTO.ParentRole != nil {
		t.Fatalf("explicitDetachedDTO expected nil parent & role, got %+v", explicitDetachedDTO)
	}
}

func TestHTTPRadicalCanonicalMeaningsAndSelectedOnlyOverlay(t *testing.T) {
	srv, fx := newHTTPTestEnvWithLimiter(t, nil, false)
	ctx := t.Context()

	radHandID, radHandPub := seedRadical(t, fx.database, "hand-again", "又", "crouch")
	if _, err := fx.database.WriteQueries().UpsertRadicalTranslation(ctx, sqlcgen.UpsertRadicalTranslationParams{
		RadicalID: radHandID,
		Locale:    "de",
		Name:      "Hand",
		Mnemonic:  "",
	}); err != nil {
		t.Fatalf("UpsertRadicalTranslation(de): %v", err)
	}
	_, radSunPub := seedRadical(t, fx.database, "sun-rad", "日", "sun")

	deckRec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections",
		`{"title":"Bilingual Radicals","settings":{"enabledLocales":["en","de"]}}`, "owner-tok", "")
	if deckRec.Code != http.StatusCreated {
		t.Fatalf("POST /collections = %d %s", deckRec.Code, deckRec.Body.String())
	}
	var deck collections.CollectionDetailDTO
	_ = json.Unmarshal(deckRec.Body.Bytes(), &deck)

	if rec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+deck.ID+"/items",
		fmt.Sprintf(`{"entries":[{"entryId":%q},{"entryId":%q}],"includeComponents":"none"}`, radHandPub, radSunPub),
		"owner-tok", ""); rec.Code != http.StatusOK {
		t.Fatalf("POST /items = %d %s", rec.Code, rec.Body.String())
	}

	assertSingleMeaning := func(label string, got []collections.CollectionKanjiMeaningDTO, wantText string) {
		t.Helper()
		if len(got) != 1 || got[0].Text != wantText || !got[0].IsPrimary || got[0].SortOrder != 0 {
			t.Fatalf("%s: entry.meanings = %+v, want [{Text:%q IsPrimary:true SortOrder:0}]", label, got, wantText)
		}
	}

	// GET /items?locale=en and ?locale=de (including de -> en fallback).
	listEnRec := doHTTP(t, srv, http.MethodGet, "/api/v1/collections/"+deck.ID+"/items?locale=en", "", "owner-tok", "")
	if listEnRec.Code != http.StatusOK {
		t.Fatalf("GET /items?locale=en = %d %s", listEnRec.Code, listEnRec.Body.String())
	}
	var listEn collections.CollectionItemListDTO
	_ = json.Unmarshal(listEnRec.Body.Bytes(), &listEn)
	if len(listEn.Items) != 2 {
		t.Fatalf("GET /items?locale=en len = %d, want 2", len(listEn.Items))
	}
	assertSingleMeaning("GET /items?locale=en hand", listEn.Items[0].Entry.Meanings, "crouch")
	assertSingleMeaning("GET /items?locale=en sun", listEn.Items[1].Entry.Meanings, "sun")

	listDeRec := doHTTP(t, srv, http.MethodGet, "/api/v1/collections/"+deck.ID+"/items?locale=de", "", "owner-tok", "")
	if listDeRec.Code != http.StatusOK {
		t.Fatalf("GET /items?locale=de = %d %s", listDeRec.Code, listDeRec.Body.String())
	}
	var listDe collections.CollectionItemListDTO
	_ = json.Unmarshal(listDeRec.Body.Bytes(), &listDe)
	if len(listDe.Items) != 2 {
		t.Fatalf("GET /items?locale=de len = %d, want 2", len(listDe.Items))
	}
	assertSingleMeaning("GET /items?locale=de hand", listDe.Items[0].Entry.Meanings, "Hand")
	assertSingleMeaning("GET /items?locale=de sun fallback", listDe.Items[1].Entry.Meanings, "sun")

	// PUT overlay on hand with selected_only, empty meaningRules, and synonym "rechte Hand".
	putRec := doHTTP(t, srv, http.MethodPut, "/api/v1/collections/"+deck.ID+"/items/"+radHandPub+"/overlay", `{
		"translations": {
			"de": {
				"meaningSelectionMode": "selected_only",
				"meaningRules": [],
				"synonyms": ["rechte Hand"]
			}
		}
	}`, "owner-tok", "")
	if putRec.Code != http.StatusOK {
		t.Fatalf("PUT /overlay = %d %s", putRec.Code, putRec.Body.String())
	}

	effHandRec := doHTTP(t, srv, http.MethodGet, "/api/v1/collections/"+deck.ID+"/items/"+radHandPub+"/effective?locale=de", "", "owner-tok", "")
	if effHandRec.Code != http.StatusOK {
		t.Fatalf("GET /effective?locale=de hand = %d %s", effHandRec.Code, effHandRec.Body.String())
	}
	var effHand collections.EffectiveCollectionItemDTO
	_ = json.Unmarshal(effHandRec.Body.Bytes(), &effHand)
	assertSingleMeaning("GET /effective?locale=de hand", effHand.Entry.Meanings, "Hand")
	if len(effHand.Meanings) != 1 || effHand.Meanings[0].Meaning != "rechte Hand" || effHand.Meanings[0].Source != "collection" {
		t.Fatalf("effective meanings = %+v, want only collection synonym 'rechte Hand'", effHand.Meanings)
	}

	effSunRec := doHTTP(t, srv, http.MethodGet, "/api/v1/collections/"+deck.ID+"/items/"+radSunPub+"/effective?locale=de", "", "owner-tok", "")
	if effSunRec.Code != http.StatusOK {
		t.Fatalf("GET /effective?locale=de sun = %d %s", effSunRec.Code, effSunRec.Body.String())
	}
	var effSun collections.EffectiveCollectionItemDTO
	_ = json.Unmarshal(effSunRec.Body.Bytes(), &effSun)
	assertSingleMeaning("GET /effective?locale=de sun fallback", effSun.Entry.Meanings, "sun")
}

func TestHTTPVocabCanonicalMeaningsAndSelectedOnlyOverlay(t *testing.T) {
	srv, fx := newHTTPTestEnvWithLimiter(t, nil, false)
	ctx := t.Context()

	seedTestVocab := func(displayForm, reading string, withGerman bool) string {
		t.Helper()
		vPub, err := publicid.New()
		if err != nil {
			t.Fatalf("publicid.New: %v", err)
		}
		if err := fx.database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
			le, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: vPub, Kind: "vocab"})
			if err != nil {
				return err
			}
			if _, err := q.CreateVocab(ctx, sqlcgen.CreateVocabParams{
				ID: le.ID, DisplayForm: displayForm, PrimaryReading: reading, IsCommon: 1, UsuallyKana: 0, FrequencySortKey: 10,
			}); err != nil {
				return err
			}
			if _, err := q.InsertVocabReading(ctx, sqlcgen.InsertVocabReadingParams{
				VocabID: le.ID, Reading: reading, IsPrimary: 1, IsCommon: 1, IsSearchOnly: 0, NoKanji: 0, PriorityTags: "[]", InfoTags: "[]", SortOrder: 0,
			}); err != nil {
				return err
			}
			s0, err := q.InsertVocabSense(ctx, sqlcgen.InsertVocabSenseParams{VocabID: le.ID, SortOrder: 0})
			if err != nil {
				return err
			}
			s1, err := q.InsertVocabSense(ctx, sqlcgen.InsertVocabSenseParams{VocabID: le.ID, SortOrder: 1})
			if err != nil {
				return err
			}

			if withGerman {
				for _, g := range []sqlcgen.InsertVocabSenseGlossParams{
					{SenseID: s0.ID, Locale: "en", Gloss: "to eat", GlossNorm: "to eat", IsExpl: 0, SortOrder: 0},
					{SenseID: s0.ID, Locale: "en", Gloss: "explanatory note", GlossNorm: "explanatory note", IsExpl: 1, SortOrder: 1},
					{SenseID: s0.ID, Locale: "en", Gloss: "café", GlossNorm: "café", IsExpl: 0, SortOrder: 2},
					{SenseID: s0.ID, Locale: "en", Gloss: "Cafe\u0301", GlossNorm: "cafe\u0301", IsExpl: 0, SortOrder: 3},
					{SenseID: s1.ID, Locale: "en", Gloss: "To Eat", GlossNorm: "to eat", IsExpl: 0, SortOrder: 0},
					{SenseID: s1.ID, Locale: "en", Gloss: "to live on", GlossNorm: "to live on", IsExpl: 0, SortOrder: 1},
					{SenseID: s0.ID, Locale: "de", Gloss: "essen", GlossNorm: "essen", IsExpl: 0, SortOrder: 0},
					{SenseID: s1.ID, Locale: "de", Gloss: "verzehren", GlossNorm: "verzehren", IsExpl: 0, SortOrder: 0},
				} {
					if err := q.InsertVocabSenseGloss(ctx, g); err != nil {
						return err
					}
				}
				return nil
			}

			for _, g := range []sqlcgen.InsertVocabSenseGlossParams{
				{SenseID: s0.ID, Locale: "en", Gloss: "to drink", GlossNorm: "to drink", IsExpl: 0, SortOrder: 0},
				{SenseID: s1.ID, Locale: "en", Gloss: "to swallow", GlossNorm: "to swallow", IsExpl: 0, SortOrder: 0},
			} {
				if err := q.InsertVocabSenseGloss(ctx, g); err != nil {
					return err
				}
			}
			return nil
		}); err != nil {
			t.Fatalf("seedTestVocab(%s): %v", displayForm, err)
		}
		return vPub
	}

	vBilingualPub := seedTestVocab("食べる", "たべる", true)
	vEnOnlyPub := seedTestVocab("飲む", "のむ", false)

	deckRec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections",
		`{"title":"Bilingual Vocab","settings":{"enabledLocales":["en","de"]}}`, "owner-tok", "")
	if deckRec.Code != http.StatusCreated {
		t.Fatalf("POST /collections = %d %s", deckRec.Code, deckRec.Body.String())
	}
	var deck collections.CollectionDetailDTO
	_ = json.Unmarshal(deckRec.Body.Bytes(), &deck)

	if rec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+deck.ID+"/items",
		fmt.Sprintf(`{"entries":[{"entryId":%q},{"entryId":%q}],"includeComponents":"none"}`, vBilingualPub, vEnOnlyPub),
		"owner-tok", ""); rec.Code != http.StatusOK {
		t.Fatalf("POST /items = %d %s", rec.Code, rec.Body.String())
	}

	assertMeanings := func(label string, got, want []collections.CollectionKanjiMeaningDTO) {
		t.Helper()
		if len(got) != len(want) {
			t.Fatalf("%s: entry.meanings = %+v, want %+v", label, got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("%s: entry.meanings[%d] = %+v, want %+v", label, i, got[i], want[i])
			}
		}
	}
	assertStrings := func(label string, got, want []string) {
		t.Helper()
		if len(got) != len(want) {
			t.Fatalf("%s = %v, want %v", label, got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("%s = %v, want %v", label, got, want)
			}
		}
	}

	wantBilingualEn := []collections.CollectionKanjiMeaningDTO{
		{Text: "to eat", IsPrimary: true, SortOrder: 0},
		{Text: "explanatory note", IsPrimary: false, SortOrder: 1},
		{Text: "café", IsPrimary: true, SortOrder: 2},
		{Text: "to live on", IsPrimary: false, SortOrder: 3},
	}
	wantBilingualDe := []collections.CollectionKanjiMeaningDTO{
		{Text: "essen", IsPrimary: true, SortOrder: 0},
		{Text: "verzehren", IsPrimary: false, SortOrder: 1},
	}
	wantEnOnly := []collections.CollectionKanjiMeaningDTO{
		{Text: "to drink", IsPrimary: true, SortOrder: 0},
		{Text: "to swallow", IsPrimary: false, SortOrder: 1},
	}

	// GET /items?locale=en and ?locale=de (including de -> en fallback).
	listEnRec := doHTTP(t, srv, http.MethodGet, "/api/v1/collections/"+deck.ID+"/items?locale=en", "", "owner-tok", "")
	if listEnRec.Code != http.StatusOK {
		t.Fatalf("GET /items?locale=en = %d %s", listEnRec.Code, listEnRec.Body.String())
	}
	var listEn collections.CollectionItemListDTO
	_ = json.Unmarshal(listEnRec.Body.Bytes(), &listEn)
	if len(listEn.Items) != 2 {
		t.Fatalf("GET /items?locale=en len = %d, want 2", len(listEn.Items))
	}
	assertMeanings("GET /items?locale=en bilingual", listEn.Items[0].Entry.Meanings, wantBilingualEn)
	assertMeanings("GET /items?locale=en en-only", listEn.Items[1].Entry.Meanings, wantEnOnly)

	listDeRec := doHTTP(t, srv, http.MethodGet, "/api/v1/collections/"+deck.ID+"/items?locale=de", "", "owner-tok", "")
	if listDeRec.Code != http.StatusOK {
		t.Fatalf("GET /items?locale=de = %d %s", listDeRec.Code, listDeRec.Body.String())
	}
	var listDe collections.CollectionItemListDTO
	_ = json.Unmarshal(listDeRec.Body.Bytes(), &listDe)
	if len(listDe.Items) != 2 {
		t.Fatalf("GET /items?locale=de len = %d, want 2", len(listDe.Items))
	}
	assertMeanings("GET /items?locale=de bilingual", listDe.Items[0].Entry.Meanings, wantBilingualDe)
	assertMeanings("GET /items?locale=de en-only fallback", listDe.Items[1].Entry.Meanings, wantEnOnly)

	// PUT overlay on bilingual vocab:
	// - en: selected_only keeping secondary gloss "to live on"
	// - de: selected_only replacing canonical glosses with synonym "speisen"
	putRec := doHTTP(t, srv, http.MethodPut, "/api/v1/collections/"+deck.ID+"/items/"+vBilingualPub+"/overlay", `{
		"translations": {
			"en": {
				"meaningSelectionMode": "selected_only",
				"meaningRules": ["to live on"],
				"synonyms": []
			},
			"de": {
				"meaningSelectionMode": "selected_only",
				"meaningRules": [],
				"synonyms": ["speisen"]
			}
		}
	}`, "owner-tok", "")
	if putRec.Code != http.StatusOK {
		t.Fatalf("PUT /overlay = %d %s", putRec.Code, putRec.Body.String())
	}

	effEnRec := doHTTP(t, srv, http.MethodGet, "/api/v1/collections/"+deck.ID+"/items/"+vBilingualPub+"/effective?locale=en", "", "owner-tok", "")
	if effEnRec.Code != http.StatusOK {
		t.Fatalf("GET /effective?locale=en bilingual = %d %s", effEnRec.Code, effEnRec.Body.String())
	}
	var effEn collections.EffectiveCollectionItemDTO
	_ = json.Unmarshal(effEnRec.Body.Bytes(), &effEn)
	assertMeanings("GET /effective?locale=en bilingual", effEn.Entry.Meanings, wantBilingualEn)
	if len(effEn.Meanings) != 1 || effEn.Meanings[0].Meaning != "to live on" || effEn.Meanings[0].Source != "base" {
		t.Fatalf("effective meanings(en) = %+v, want only base 'to live on'", effEn.Meanings)
	}

	effDeRec := doHTTP(t, srv, http.MethodGet, "/api/v1/collections/"+deck.ID+"/items/"+vBilingualPub+"/effective?locale=de", "", "owner-tok", "")
	if effDeRec.Code != http.StatusOK {
		t.Fatalf("GET /effective?locale=de bilingual = %d %s", effDeRec.Code, effDeRec.Body.String())
	}
	var effDe collections.EffectiveCollectionItemDTO
	_ = json.Unmarshal(effDeRec.Body.Bytes(), &effDe)
	assertMeanings("GET /effective?locale=de bilingual", effDe.Entry.Meanings, wantBilingualDe)
	if len(effDe.Meanings) != 1 || effDe.Meanings[0].Meaning != "speisen" || effDe.Meanings[0].Source != "collection" {
		t.Fatalf("effective meanings(de) = %+v, want only collection synonym 'speisen'", effDe.Meanings)
	}

	effFallbackRec := doHTTP(t, srv, http.MethodGet, "/api/v1/collections/"+deck.ID+"/items/"+vEnOnlyPub+"/effective?locale=de", "", "owner-tok", "")
	if effFallbackRec.Code != http.StatusOK {
		t.Fatalf("GET /effective?locale=de en-only = %d %s", effFallbackRec.Code, effFallbackRec.Body.String())
	}
	var effFallback collections.EffectiveCollectionItemDTO
	_ = json.Unmarshal(effFallbackRec.Body.Bytes(), &effFallback)
	assertMeanings("GET /effective?locale=de en-only fallback", effFallback.Entry.Meanings, wantEnOnly)

	listEnAfterRec := doHTTP(t, srv, http.MethodGet, "/api/v1/collections/"+deck.ID+"/items?locale=en", "", "owner-tok", "")
	if listEnAfterRec.Code != http.StatusOK {
		t.Fatalf("GET /items?locale=en after overlay = %d %s", listEnAfterRec.Code, listEnAfterRec.Body.String())
	}
	var listEnAfter collections.CollectionItemListDTO
	_ = json.Unmarshal(listEnAfterRec.Body.Bytes(), &listEnAfter)
	assertMeanings("GET /items?locale=en after overlay entry.meanings", listEnAfter.Items[0].Entry.Meanings, wantBilingualEn)
	assertStrings("GET /items?locale=en after overlay effectiveMeanings", listEnAfter.Items[0].OverlaySummary.EffectiveMeanings, []string{"to live on"})

	listDeAfterRec := doHTTP(t, srv, http.MethodGet, "/api/v1/collections/"+deck.ID+"/items?locale=de", "", "owner-tok", "")
	if listDeAfterRec.Code != http.StatusOK {
		t.Fatalf("GET /items?locale=de after overlay = %d %s", listDeAfterRec.Code, listDeAfterRec.Body.String())
	}
	var listDeAfter collections.CollectionItemListDTO
	_ = json.Unmarshal(listDeAfterRec.Body.Bytes(), &listDeAfter)
	assertMeanings("GET /items?locale=de after overlay entry.meanings", listDeAfter.Items[0].Entry.Meanings, wantBilingualDe)
	assertStrings("GET /items?locale=de after overlay effectiveMeanings", listDeAfter.Items[0].OverlaySummary.EffectiveMeanings, []string{"speisen"})
}

func TestCollectionItemOverlaySummaryEffectiveMeaningsHTTP(t *testing.T) {
	srv, fx := newHTTPTestEnv(t, nil)
	ctx := t.Context()

	kID, kPub := seedKanji(t, fx.database, "刀", "sword", nil)
	if _, err := fx.database.WriteQueries().InsertKanjiMeaning(ctx, sqlcgen.InsertKanjiMeaningParams{
		KanjiID: kID, Locale: "de", Meaning: "Messer", IsPrimary: 1, SortOrder: 0,
	}); err != nil {
		t.Fatalf("InsertKanjiMeaning(de Messer): %v", err)
	}
	_, kHiddenPub := seedKanji(t, fx.database, "無", "nothing", nil)

	deckRec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections",
		`{"title":"Effective Summary HTTP","settings":{"enabledLocales":["en","de"],"primaryLocale":"en"}}`, "owner-tok", "")
	if deckRec.Code != http.StatusCreated {
		t.Fatalf("POST /collections = %d %s", deckRec.Code, deckRec.Body.String())
	}
	var deck collections.CollectionDetailDTO
	_ = json.Unmarshal(deckRec.Body.Bytes(), &deck)

	if rec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+deck.ID+"/items",
		fmt.Sprintf(`{"entries":[{"entryId":%q},{"entryId":%q}],"includeComponents":"none"}`, kPub, kHiddenPub),
		"owner-tok", ""); rec.Code != http.StatusOK {
		t.Fatalf("POST /items = %d %s", rec.Code, rec.Body.String())
	}

	// Hide canonical DE meaning "Messer" and add synonym "Schwert".
	if rec := doHTTP(t, srv, http.MethodPut, "/api/v1/collections/"+deck.ID+"/items/"+kPub+"/overlay", `{
		"translations": {
			"de": {
				"meaningSelectionMode": "selected_only",
				"meaningRules": [],
				"synonyms": ["Schwert"]
			}
		}
	}`, "owner-tok", ""); rec.Code != http.StatusOK {
		t.Fatalf("PUT /overlay kPub = %d %s", rec.Code, rec.Body.String())
	}

	// Hide all EN meanings with no synonym to assert effectiveMeanings is [] (not null).
	if rec := doHTTP(t, srv, http.MethodPut, "/api/v1/collections/"+deck.ID+"/items/"+kHiddenPub+"/overlay", `{
		"translations": {
			"en": {
				"meaningSelectionMode": "selected_only",
				"meaningRules": [],
				"synonyms": []
			}
		}
	}`, "owner-tok", ""); rec.Code != http.StatusOK {
		t.Fatalf("PUT /overlay kHiddenPub = %d %s", rec.Code, rec.Body.String())
	}

	listDeRec := doHTTP(t, srv, http.MethodGet, "/api/v1/collections/"+deck.ID+"/items?locale=de", "", "owner-tok", "")
	if listDeRec.Code != http.StatusOK {
		t.Fatalf("GET /items?locale=de = %d %s", listDeRec.Code, listDeRec.Body.String())
	}

	var rawList struct {
		Items []struct {
			Entry struct {
				ID          string `json:"id"`
				DisplayName string `json:"displayName"`
			} `json:"entry"`
			OverlaySummary map[string]any `json:"overlaySummary"`
		} `json:"items"`
	}
	if err := json.Unmarshal(listDeRec.Body.Bytes(), &rawList); err != nil {
		t.Fatalf("unmarshal raw list: %v", err)
	}
	if len(rawList.Items) != 2 {
		t.Fatalf("items len = %d, want 2", len(rawList.Items))
	}

	// First item (刀): canonical entry.displayName is "Messer", overlaySummary has Schwert.
	kItem := rawList.Items[0]
	if kItem.Entry.DisplayName != "Messer" {
		t.Fatalf("entry.displayName = %q, want Messer", kItem.Entry.DisplayName)
	}
	if got, _ := kItem.OverlaySummary["effectiveDisplayName"].(string); got != "Schwert" {
		t.Fatalf("effectiveDisplayName = %v, want Schwert", kItem.OverlaySummary["effectiveDisplayName"])
	}
	emRaw, ok := kItem.OverlaySummary["effectiveMeanings"].([]any)
	if !ok || len(emRaw) != 1 || emRaw[0] != "Schwert" {
		t.Fatalf("effectiveMeanings = %#v, want [\"Schwert\"]", kItem.OverlaySummary["effectiveMeanings"])
	}

	// Second item (無): effectiveMeanings must be non-null empty array [] in JSON.
	listEnRec := doHTTP(t, srv, http.MethodGet, "/api/v1/collections/"+deck.ID+"/items?locale=en", "", "owner-tok", "")
	if listEnRec.Code != http.StatusOK {
		t.Fatalf("GET /items?locale=en = %d %s", listEnRec.Code, listEnRec.Body.String())
	}
	var rawListEn struct {
		Items []struct {
			OverlaySummary map[string]any `json:"overlaySummary"`
		} `json:"items"`
	}
	if err := json.Unmarshal(listEnRec.Body.Bytes(), &rawListEn); err != nil {
		t.Fatalf("unmarshal raw list en: %v", err)
	}
	hiddenSum := rawListEn.Items[1].OverlaySummary
	hiddenRaw, ok := hiddenSum["effectiveMeanings"]
	if !ok {
		t.Fatalf("effectiveMeanings key missing from JSON: %#v", hiddenSum)
	}
	hiddenArr, ok := hiddenRaw.([]any)
	if !ok || len(hiddenArr) != 0 {
		t.Fatalf("effectiveMeanings = %#v, want non-null empty array []", hiddenRaw)
	}
}

func TestCollectionsRichTextSecurityAndAutoWrap(t *testing.T) {
	srv, fx := newHTTPTestEnvWithLimiter(t, nil, false)
	_, kanjiPub := seedKanji(t, fx.database, "火", "fire", nil)

	// 1. Plain-string auto-wrap on POST /collections description.
	createRec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections",
		`{"title":"Fire Deck","description":"Plain deck description"}`, "owner-tok", "")
	if createRec.Code != http.StatusCreated {
		t.Fatalf("POST /collections = %d %s", createRec.Code, createRec.Body.String())
	}
	var deck collections.CollectionDetailDTO
	if err := json.Unmarshal(createRec.Body.Bytes(), &deck); err != nil {
		t.Fatalf("unmarshal deck: %v", err)
	}
	if docText(deck.Description.ToDocument()) != "Plain deck description" {
		t.Fatalf("expected auto-wrapped description, got %+v", deck.Description)
	}

	// 2. PATCH description: null clears to nil.
	clearDescRec := doHTTP(t, srv, http.MethodPatch, "/api/v1/collections/"+deck.ID,
		`{"description":null}`, "owner-tok", "")
	if clearDescRec.Code != http.StatusOK {
		t.Fatalf("PATCH description=null = %d %s", clearDescRec.Code, clearDescRec.Body.String())
	}
	var clearedDeck collections.CollectionDetailDTO
	_ = json.Unmarshal(clearDescRec.Body.Bytes(), &clearedDeck)
	if clearedDeck.Description.ToDocument() != nil {
		t.Fatalf("expected cleared description nil, got %+v", clearedDeck.Description)
	}

	// 3. Plain-string auto-wrap on POST /items note and PATCH note: null.
	addRec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+deck.ID+"/items",
		fmt.Sprintf(`{"entries":[{"entryId":%q,"note":"Auto note"}]}`, kanjiPub), "owner-tok", "")
	if addRec.Code != http.StatusOK {
		t.Fatalf("POST /items = %d %s", addRec.Code, addRec.Body.String())
	}
	clearNoteRec := doHTTP(t, srv, http.MethodPatch, "/api/v1/collections/"+deck.ID+"/items/"+kanjiPub,
		`{"note":null}`, "owner-tok", "")
	if clearNoteRec.Code != http.StatusOK {
		t.Fatalf("PATCH item note=null = %d %s", clearNoteRec.Code, clearNoteRec.Body.String())
	}
	var clearedItem collections.CollectionItemDTO
	_ = json.Unmarshal(clearNoteRec.Body.Bytes(), &clearedItem)
	if clearedItem.Note.ToDocument() != nil {
		t.Fatalf("expected cleared item note nil, got %+v", clearedItem.Note)
	}

	// 4. Plain-string auto-wrap on PUT /items/{entryId}/overlay and PATCH note: null.
	ovRec := doHTTP(t, srv, http.MethodPut, "/api/v1/collections/"+deck.ID+"/items/"+kanjiPub+"/overlay",
		`{"note":"Overlay note","translations":{"en":{"meaningMnemonic":"Flame","readingMnemonic":"Ka"}}}`, "owner-tok", "")
	if ovRec.Code != http.StatusOK {
		t.Fatalf("PUT /overlay = %d %s", ovRec.Code, ovRec.Body.String())
	}
	clearOvNote := doHTTP(t, srv, http.MethodPatch, "/api/v1/collections/"+deck.ID+"/items/"+kanjiPub+"/overlay",
		`{"note":null}`, "owner-tok", "")
	if clearOvNote.Code != http.StatusOK {
		t.Fatalf("PATCH overlay note=null = %d %s", clearOvNote.Code, clearOvNote.Body.String())
	}

	// 5. Negative security and limit checks return 422 with exact richtext.* codes.
	deep := `{"type":"paragraph","content":[{"type":"text","text":"x"}]}`
	for range 16 {
		deep = `{"type":"blockquote","content":[` + deep + `]}`
	}
	tooMany := make([]string, 2001)
	for i := range tooMany {
		tooMany[i] = `{"type":"horizontalRule"}`
	}

	cases := []struct {
		name      string
		path      string
		body      string
		wantField string
		wantCode  string
	}{
		{"javascript_url", "/api/v1/collections/" + deck.ID, `{"description":{"type":"doc","version":1,"content":[{"type":"paragraph","content":[{"type":"text","text":"bad","marks":[{"type":"link","attrs":{"href":"javascript:alert(1)"}}]}]}]}}`, "description", richtext.CodeInvalidURL},
		{"protocol_relative_url", "/api/v1/collections/" + deck.ID, `{"description":{"type":"doc","version":1,"content":[{"type":"paragraph","content":[{"type":"text","text":"bad","marks":[{"type":"link","attrs":{"href":"//evil.com"}}]}]}]}}`, "description", richtext.CodeInvalidURL},
		{"bidi_override", "/api/v1/collections/" + deck.ID, `{"description":"hello \u202e world"}`, "description", richtext.CodeControlCharDisallowed},
		{"unknown_node", "/api/v1/collections/" + deck.ID, `{"description":{"type":"doc","version":1,"content":[{"type":"script","content":[]}]}}`, "description", richtext.CodeUnsupportedNode},
		{"unknown_mark", "/api/v1/collections/" + deck.ID, `{"description":{"type":"doc","version":1,"content":[{"type":"paragraph","content":[{"type":"text","text":"x","marks":[{"type":"blink"}]}]}]}}`, "description", richtext.CodeUnsupportedMark},
		{"unknown_attr", "/api/v1/collections/" + deck.ID, `{"description":{"type":"doc","version":1,"content":[{"type":"paragraph","attrs":{"style":"color:red"},"content":[{"type":"text","text":"x"}]}]}}`, "description", richtext.CodeInvalidAttrs},
		{"excessive_depth", "/api/v1/collections/" + deck.ID, `{"description":{"type":"doc","version":1,"content":[` + deep + `]}}`, "description", richtext.CodeNestingTooDeep},
		{"excessive_nodes", "/api/v1/collections/" + deck.ID + "/items/" + kanjiPub, `{"note":{"type":"doc","version":1,"content":[` + strings.Join(tooMany, ",") + `]}}`, "note", richtext.CodeTooManyNodes},
		{"raw_byte_ceiling", "/api/v1/collections/" + deck.ID, `{"description":"` + strings.Repeat("a", 33*1024) + `"}`, "description", richtext.CodePayloadTooLarge},
		{"visible_rune_cap", "/api/v1/collections/" + deck.ID, `{"description":"` + strings.Repeat("a", 2001) + `"}`, "description", richtext.CodeTooLong},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := doHTTP(t, srv, http.MethodPatch, tc.path, tc.body, "owner-tok", "")
			if rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("status = %d body = %s, want 422", rec.Code, rec.Body.String())
			}
			var errResp struct {
				Issues []struct {
					Field string `json:"field"`
					Code  string `json:"code"`
				} `json:"issues"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &errResp); err != nil {
				t.Fatalf("unmarshal error body: %v (body=%s)", err, rec.Body.String())
			}
			found := false
			for _, iss := range errResp.Issues {
				if iss.Field == tc.wantField && iss.Code == tc.wantCode {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("issues = %+v, want field=%q code=%q", errResp.Issues, tc.wantField, tc.wantCode)
			}
		})
	}
}

func TestCollectionsSearchMatchesPlainTextOnly(t *testing.T) {
	srv, fx := newHTTPTestEnvWithLimiter(t, nil, false)
	_, kanjiPub := seedKanji(t, fx.database, "河", "stream", nil)

	createRec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections", `{
		"title": "River Deck",
		"description": {"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Study "},{"type":"text","text":"flowing","marks":[{"type":"bold"},{"type":"link","attrs":{"href":"https://example.invalid/deck-secret"}}]},{"type":"text","text":" kanji"}]}]}
	}`, "owner-tok", "")
	if createRec.Code != http.StatusCreated {
		t.Fatalf("POST /collections = %d %s", createRec.Code, createRec.Body.String())
	}
	var deck collections.CollectionDetailDTO
	if err := json.Unmarshal(createRec.Body.Bytes(), &deck); err != nil {
		t.Fatalf("unmarshal deck: %v", err)
	}

	// Second deck so excludeSubtreeOf returns a clean total delta.
	otherRec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections", `{
		"title": "Other Deck",
		"description": {"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Study flowing words"}]}]}
	}`, "owner-tok", "")
	if otherRec.Code != http.StatusCreated {
		t.Fatalf("POST other /collections = %d %s", otherRec.Code, otherRec.Body.String())
	}

	addRec := doHTTP(t, srv, http.MethodPost, "/api/v1/collections/"+deck.ID+"/items",
		fmt.Sprintf(`{"entries":[{"entryId":%q,"note":{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Recall "},{"type":"text","text":"calm","marks":[{"type":"bold"},{"type":"link","attrs":{"href":"https://example.invalid/note-secret"}}]},{"type":"text","text":" water"}]}]}}]}`, kanjiPub),
		"owner-tok", "")
	if addRec.Code != http.StatusOK {
		t.Fatalf("POST /items = %d %s", addRec.Code, addRec.Body.String())
	}
	ovRec := doHTTP(t, srv, http.MethodPut, "/api/v1/collections/"+deck.ID+"/items/"+kanjiPub+"/overlay",
		`{"note":{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Recall "},{"type":"text","text":"calm","marks":[{"type":"bold"},{"type":"link","attrs":{"href":"https://example.invalid/note-secret"}}]},{"type":"text","text":" water"}]}]},"translations":{"en":{"meaningMnemonic":{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Cur"},{"type":"text","text":"rent","marks":[{"type":"bold"}]}]}]},"readingMnemonic":{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"ka"},{"type":"text","text":"wa","marks":[{"type":"bold"}]}]}]}}}}`,
		"owner-tok", "")
	if ovRec.Code != http.StatusOK {
		t.Fatalf("PUT /overlay = %d %s", ovRec.Code, ovRec.Body.String())
	}

	listColsTotal := func(qs string) int {
		t.Helper()
		rec := doHTTP(t, srv, http.MethodGet, "/api/v1/collections?"+qs, "", "owner-tok", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /collections?%s = %d %s", qs, rec.Code, rec.Body.String())
		}
		var out collections.CollectionListDTO
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("unmarshal collection list: %v", err)
		}
		if out.Total != len(out.Items) {
			t.Fatalf("GET /collections?%s total=%d != len(items)=%d", qs, out.Total, len(out.Items))
		}
		return out.Total
	}

	listItemsTotal := func(q string) int {
		t.Helper()
		rec := doHTTP(t, srv, http.MethodGet, "/api/v1/collections/"+deck.ID+"/items?q="+q, "", "owner-tok", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /items?q=%s = %d %s", q, rec.Code, rec.Body.String())
		}
		var out collections.CollectionItemListDTO
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("unmarshal item list: %v", err)
		}
		if out.Total != len(out.Items) {
			t.Fatalf("GET /items?q=%s total=%d != len(items)=%d", q, out.Total, len(out.Items))
		}
		return out.Total
	}

	for _, meta := range []string{"paragraph", "marks", "href", "https", "secret", "bold"} {
		if got := listColsTotal("scope=mine&q=" + meta); got != 0 {
			t.Fatalf("GET /collections?q=%s = %d, want 0", meta, got)
		}
		if got := listColsTotal("scope=mine&q=" + meta + "&excludeSubtreeOf=" + deck.ID); got != 0 {
			t.Fatalf("GET /collections?q=%s&excludeSubtreeOf = %d, want 0", meta, got)
		}
		if got := listItemsTotal(meta); got != 0 {
			t.Fatalf("GET /items?q=%s = %d, want 0", meta, got)
		}
	}

	if got := listColsTotal("scope=mine&q=Study%20flowing%20kanji"); got != 1 {
		t.Fatalf("GET /collections?q=Study flowing kanji = %d, want 1", got)
	}
	if got := listColsTotal("scope=mine&q=Study%20flowing"); got != 2 {
		t.Fatalf("GET /collections?q=Study flowing = %d, want 2", got)
	}
	if got := listColsTotal("scope=mine&q=Study%20flowing&excludeSubtreeOf=" + deck.ID); got != 1 {
		t.Fatalf("GET /collections?q=Study flowing&excludeSubtreeOf = %d, want 1", got)
	}
	for _, prose := range []string{"Recall%20calm%20water", "Current", "kawa"} {
		if got := listItemsTotal(prose); got != 1 {
			t.Fatalf("GET /items?q=%s = %d, want 1", prose, got)
		}
	}
}
