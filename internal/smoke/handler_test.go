package smoke_test

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/server"
	"github.com/vulpeculaconst/momiji/internal/smoke"
)

func newSmokeTestServer(t *testing.T) (http.Handler, *db.DB) {
	t.Helper()
	ctx := t.Context()

	dbPath := filepath.Join(t.TempDir(), "smoke_test.db")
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

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	h := smoke.NewHandler(smoke.NewService(database), logger)
	srv, err := server.NewServer(server.Options{
		Health:      database,
		Logger:      logger,
		RegisterAPI: h.Register,
	})
	if err != nil {
		t.Fatalf("server.NewServer: %v", err)
	}
	return srv, database
}

func TestSmokeNotesJSONLifecycleAndValidation(t *testing.T) {
	handler, database := newSmokeTestServer(t)

	// 1. Initial GET /api/v1/smoke/notes returns empty items array (never null) and total 0.
	listRec := httptest.NewRecorder()
	handler.ServeHTTP(listRec, httptest.NewRequest(http.MethodGet, "/api/v1/smoke/notes", nil))
	if listRec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/smoke/notes status = %d, want 200; body=%s", listRec.Code, listRec.Body.String())
	}
	if cc := listRec.Header().Get("Cache-Control"); cc != "private, no-store" {
		t.Errorf("Cache-Control = %q, want private, no-store", cc)
	}
	if !strings.Contains(listRec.Body.String(), `"items":[]`) {
		t.Fatalf("expected non-null empty items array, got %s", listRec.Body.String())
	}

	// 2. POST empty body -> 422 with structured validation issue.
	emptyReq := httptest.NewRequest(http.MethodPost, "/api/v1/smoke/notes", strings.NewReader(`{"body":"   "}`))
	emptyReq.Header.Set("Content-Type", "application/json")
	emptyReq.Header.Set("Sec-Fetch-Site", "same-origin")
	emptyRec := httptest.NewRecorder()
	handler.ServeHTTP(emptyRec, emptyReq)

	if emptyRec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("empty POST status = %d, want 422; body=%s", emptyRec.Code, emptyRec.Body.String())
	}
	var emptyErr struct {
		Code      string `json:"code"`
		RequestID string `json:"requestId"`
		Issues    []struct {
			Field  string         `json:"field"`
			Code   string         `json:"code"`
			Params map[string]any `json:"params"`
		} `json:"issues"`
	}
	if err := json.Unmarshal(emptyRec.Body.Bytes(), &emptyErr); err != nil {
		t.Fatalf("unmarshal 422: %v", err)
	}
	if emptyErr.Code != "validation.failed" || len(emptyErr.RequestID) != 32 {
		t.Fatalf("unexpected 422 envelope: %+v", emptyErr)
	}
	if len(emptyErr.Issues) != 1 || emptyErr.Issues[0].Field != "body" || emptyErr.Issues[0].Code != "smoke.note.empty" {
		t.Fatalf("unexpected 422 issues: %+v", emptyErr.Issues)
	}

	// 3. POST >200 runes -> 422 with smoke.note.too_long and params.max == 200.
	tooLong := strings.Repeat("あ", 201)
	longBody, _ := json.Marshal(map[string]string{"body": tooLong})
	longReq := httptest.NewRequest(http.MethodPost, "/api/v1/smoke/notes", strings.NewReader(string(longBody)))
	longReq.Header.Set("Content-Type", "application/json")
	longReq.Header.Set("Sec-Fetch-Site", "same-origin")
	longRec := httptest.NewRecorder()
	handler.ServeHTTP(longRec, longReq)

	if longRec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("too long POST status = %d, want 422; body=%s", longRec.Code, longRec.Body.String())
	}
	var longErr struct {
		Issues []struct {
			Field  string         `json:"field"`
			Code   string         `json:"code"`
			Params map[string]any `json:"params"`
		} `json:"issues"`
	}
	if err := json.Unmarshal(longRec.Body.Bytes(), &longErr); err != nil {
		t.Fatalf("unmarshal too-long 422: %v", err)
	}
	if len(longErr.Issues) != 1 || longErr.Issues[0].Code != "smoke.note.too_long" {
		t.Fatalf("unexpected too-long issue: %+v", longErr.Issues)
	}
	if maxVal, ok := longErr.Issues[0].Params["max"].(float64); !ok || maxVal != 200 {
		t.Fatalf("expected params.max == 200, got %+v", longErr.Issues[0].Params)
	}

	// 4. POST {} (missing required body) -> 422 with field: "body" and code: "validation.required".
	missingFieldReq := httptest.NewRequest(http.MethodPost, "/api/v1/smoke/notes", strings.NewReader(`{}`))
	missingFieldReq.Header.Set("Content-Type", "application/json")
	missingFieldReq.Header.Set("Sec-Fetch-Site", "same-origin")
	missingFieldRec := httptest.NewRecorder()
	handler.ServeHTTP(missingFieldRec, missingFieldReq)
	if missingFieldRec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("missing required field status = %d, want 422; body=%s", missingFieldRec.Code, missingFieldRec.Body.String())
	}
	var missingErr struct {
		Issues []struct {
			Field string `json:"field"`
			Code  string `json:"code"`
		} `json:"issues"`
	}
	if err := json.Unmarshal(missingFieldRec.Body.Bytes(), &missingErr); err != nil {
		t.Fatalf("unmarshal missing field 422: %v", err)
	}
	if len(missingErr.Issues) != 1 || missingErr.Issues[0].Field != "body" || missingErr.Issues[0].Code != "validation.required" {
		t.Fatalf("expected body/validation.required issue, got %+v", missingErr.Issues)
	}

	// 4b. POST with unknown property -> 422 validation.unknown_field.
	extraReq := httptest.NewRequest(http.MethodPost, "/api/v1/smoke/notes", strings.NewReader(`{"body":"ok","extra":1}`))
	extraReq.Header.Set("Content-Type", "application/json")
	extraReq.Header.Set("Sec-Fetch-Site", "same-origin")
	extraRec := httptest.NewRecorder()
	handler.ServeHTTP(extraRec, extraReq)
	if extraRec.Code != http.StatusUnprocessableEntity || !strings.Contains(extraRec.Body.String(), `"validation.unknown_field"`) {
		t.Fatalf("unknown property = (%d, %s), want 422 validation.unknown_field", extraRec.Code, extraRec.Body.String())
	}

	// 5. Non-JSON Content-Type -> 415 with normalized message and requestId.
	ctReq := httptest.NewRequest(http.MethodPost, "/api/v1/smoke/notes", strings.NewReader("body=hello"))
	ctReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	ctReq.Header.Set("Sec-Fetch-Site", "same-origin")
	ctRec := httptest.NewRecorder()
	handler.ServeHTTP(ctRec, ctReq)
	if ctRec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("non-JSON Content-Type status = %d, want 415", ctRec.Code)
	}
	var ctErr struct {
		Code      string `json:"code"`
		Message   string `json:"message"`
		RequestID string `json:"requestId"`
	}
	if err := json.Unmarshal(ctRec.Body.Bytes(), &ctErr); err != nil {
		t.Fatalf("unmarshal 415: %v", err)
	}
	if ctErr.Code != "request.unsupported_media_type" || ctErr.Message == "validation failed" || len(ctErr.RequestID) != 32 {
		t.Fatalf("unexpected 415 payload: %+v", ctErr)
	}

	// 6. Malformed JSON -> 400 with normalized message and requestId.
	badJSONReq := httptest.NewRequest(http.MethodPost, "/api/v1/smoke/notes", strings.NewReader(`{"body":`))
	badJSONReq.Header.Set("Content-Type", "application/json")
	badJSONReq.Header.Set("Sec-Fetch-Site", "same-origin")
	badJSONRec := httptest.NewRecorder()
	handler.ServeHTTP(badJSONRec, badJSONReq)
	if badJSONRec.Code != http.StatusBadRequest {
		t.Fatalf("malformed JSON status = %d, want 400", badJSONRec.Code)
	}
	var badErr struct {
		Code      string `json:"code"`
		Message   string `json:"message"`
		RequestID string `json:"requestId"`
	}
	if err := json.Unmarshal(badJSONRec.Body.Bytes(), &badErr); err != nil {
		t.Fatalf("unmarshal 400: %v", err)
	}
	if badErr.Code != "request.invalid" || badErr.Message == "validation failed" || len(badErr.RequestID) != 32 {
		t.Fatalf("unexpected 400 payload: %+v", badErr)
	}

	// 6. Oversized body (> 1 MiB) -> 413.
	oversized := `{"body":"` + strings.Repeat("a", (1<<20)+128) + `"}`
	bigReq := httptest.NewRequest(http.MethodPost, "/api/v1/smoke/notes", strings.NewReader(oversized))
	bigReq.Header.Set("Content-Type", "application/json")
	bigReq.Header.Set("Sec-Fetch-Site", "same-origin")
	bigRec := httptest.NewRecorder()
	handler.ServeHTTP(bigRec, bigReq)
	if bigRec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized body status = %d, want 413; body=%s", bigRec.Code, bigRec.Body.String())
	}

	// 7. Valid POST -> 201 Created + Location + ISO-8601 createdAt.
	noteText := "紅葉テスト " + strings.Repeat("漢", 190)
	if got := utf8.RuneCountInString(noteText); got != 196 {
		t.Fatalf("fixture rune count = %d", got)
	}
	validBody, _ := json.Marshal(map[string]string{"body": "  " + noteText + "  "})
	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/smoke/notes", strings.NewReader(string(validBody)))
	createReq.Header.Set("Content-Type", "application/json")
	createReq.Header.Set("Sec-Fetch-Site", "same-origin")
	createRec := httptest.NewRecorder()
	handler.ServeHTTP(createRec, createReq)

	if createRec.Code != http.StatusCreated {
		t.Fatalf("valid POST status = %d, want 201; body=%s", createRec.Code, createRec.Body.String())
	}
	var created struct {
		ID        int64     `json:"id"`
		Body      string    `json:"body"`
		CreatedAt time.Time `json:"createdAt"`
	}
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("unmarshal 201: %v", err)
	}
	wantLoc := fmt.Sprintf("/api/v1/smoke/notes/%d", created.ID)
	if loc := createRec.Header().Get("Location"); loc != wantLoc {
		t.Errorf("Location = %q, want %q", loc, wantLoc)
	}
	if created.ID <= 0 || created.Body != noteText || created.CreatedAt.IsZero() {
		t.Fatalf("unexpected created note DTO: %+v", created)
	}

	// Verify persisted in SQLite.
	dbNotes, err := database.ReadQueries().ListSmokeNotes(t.Context())
	if err != nil || len(dbNotes) != 1 || dbNotes[0].Body != noteText {
		t.Fatalf("unexpected SQLite notes: %+v (err=%v)", dbNotes, err)
	}

	// 8. DELETE -> 204 No Content, second DELETE -> 404, invalid ID -> 400.
	delReq := httptest.NewRequest(http.MethodDelete, wantLoc, nil)
	delReq.Header.Set("Sec-Fetch-Site", "same-origin")
	delRec := httptest.NewRecorder()
	handler.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusNoContent || delRec.Body.Len() != 0 {
		t.Fatalf("DELETE status=%d body=%q, want (204, empty)", delRec.Code, delRec.Body.String())
	}

	delAgainReq := httptest.NewRequest(http.MethodDelete, wantLoc, nil)
	delAgainReq.Header.Set("Sec-Fetch-Site", "same-origin")
	delAgainRec := httptest.NewRecorder()
	handler.ServeHTTP(delAgainRec, delAgainReq)
	if delAgainRec.Code != http.StatusNotFound {
		t.Fatalf("second DELETE status = %d, want 404", delAgainRec.Code)
	}
	var notFoundErr struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(delAgainRec.Body.Bytes(), &notFoundErr); err != nil || notFoundErr.Code != "smoke.note.not_found" {
		t.Fatalf("unexpected 404 payload: %s", delAgainRec.Body.String())
	}

	for _, badID := range []string{"0", "abc"} {
		badIDReq := httptest.NewRequest(http.MethodDelete, "/api/v1/smoke/notes/"+badID, nil)
		badIDReq.Header.Set("Sec-Fetch-Site", "same-origin")
		badIDRec := httptest.NewRecorder()
		handler.ServeHTTP(badIDRec, badIDReq)
		if badIDRec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("DELETE id=%s status = %d, want 422; body=%s", badID, badIDRec.Code, badIDRec.Body.String())
		}
		if !strings.Contains(badIDRec.Body.String(), `"field":"noteId"`) {
			t.Fatalf("DELETE id=%s expected noteId field issue, got %s", badID, badIDRec.Body.String())
		}
	}
}
