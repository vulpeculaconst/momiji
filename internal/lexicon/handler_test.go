package lexicon_test

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/lexicon"
	"github.com/vulpeculaconst/momiji/internal/search"
	"github.com/vulpeculaconst/momiji/internal/server"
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

type testAuthenticator struct{}

func (testAuthenticator) Authenticate(_ context.Context, creds server.AuthCredentials) (authz.Principal, error) {
	uid, _ := db.NewUserID(1)
	switch creds.Token {
	case "user-token":
		return authz.Authenticated(uid, "usrLexUser000001", 1, "ses001", "bearer", authz.RoleUser, false)
	case "pw-change-token":
		return authz.Authenticated(uid, "usrLexPwd0000001", 2, "ses002", "bearer", authz.RoleUser, true)
	default:
		return authz.Anonymous(), nil
	}
}

func newTestServer(t *testing.T, publicRead bool) (http.Handler, *db.DB) {
	t.Helper()
	ctx := t.Context()

	dbPath := filepath.Join(t.TempDir(), "lexicon_test.db")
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
	h := lexicon.NewHandler(lexicon.NewService(database, publicRead), logger)
	srv, err := server.NewServer(server.Options{
		Health:        database,
		Logger:        logger,
		Authenticator: testAuthenticator{},
		RegisterAPI:   h.Register,
	})
	if err != nil {
		t.Fatalf("server.NewServer: %v", err)
	}
	return srv, database
}

func doGet(t *testing.T, handler http.Handler, target, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, target, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func mustRichDoc(t *testing.T, plain string) string {
	t.Helper()
	doc, err := richtext.FromPlainText(plain, richtext.LimitsMnemonic)
	if err != nil {
		t.Fatalf("richtext.FromPlainText(%q): %v", plain, err)
	}
	return doc.MarshalCanonical()
}

func seedLexiconFixtures(t *testing.T, database *db.DB) {
	t.Helper()
	ctx := t.Context()

	err := database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		// 1. Radical: 1 stroke, Kangxi #1, 一
		eR1, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: "rad00001", Kind: "radical"})
		if err != nil {
			return err
		}
		if _, err := q.CreateRadical(ctx, sqlcgen.CreateRadicalParams{
			ID: eR1.ID, Slug: "one", Character: sql.NullString{String: "一", Valid: true},
			KangxiNumber: sql.NullInt64{Int64: 1, Valid: true}, StrokeCount: 1, JapaneseName: "いち",
		}); err != nil {
			return err
		}
		if _, err := q.UpsertRadicalTranslation(ctx, sqlcgen.UpsertRadicalTranslationParams{
			RadicalID: eR1.ID, Locale: "en", Name: "One", Mnemonic: mustRichDoc(t, "Single horizontal line"),
		}); err != nil {
			return err
		}
		if err := q.InsertRadicalPosition(ctx, sqlcgen.InsertRadicalPositionParams{RadicalID: eR1.ID, Position: "standalone"}); err != nil {
			return err
		}
		if err := search.SyncRadicalFTS(ctx, q, eR1.ID); err != nil {
			return err
		}

		// 2. Radical: 3 strokes, Kangxi #85, 氵 (three-drop-water)
		eR2, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: "rad00002", Kind: "radical"})
		if err != nil {
			return err
		}
		if _, err := q.CreateRadical(ctx, sqlcgen.CreateRadicalParams{
			ID: eR2.ID, Slug: "three-drop-water", Character: sql.NullString{String: "氵", Valid: true},
			KangxiNumber: sql.NullInt64{Int64: 85, Valid: true}, StrokeCount: 3, JapaneseName: "さんずい",
		}); err != nil {
			return err
		}
		if _, err := q.UpsertRadicalTranslation(ctx, sqlcgen.UpsertRadicalTranslationParams{
			RadicalID: eR2.ID, Locale: "en", Name: "Waterfall", Mnemonic: mustRichDoc(t, "Three droplets of water"),
		}); err != nil {
			return err
		}
		if _, err := q.UpsertRadicalTranslation(ctx, sqlcgen.UpsertRadicalTranslationParams{
			RadicalID: eR2.ID, Locale: "de", Name: "Wasserfall", Mnemonic: mustRichDoc(t, "Drei Wassertropfen"),
		}); err != nil {
			return err
		}
		if err := q.InsertRadicalPosition(ctx, sqlcgen.InsertRadicalPositionParams{RadicalID: eR2.ID, Position: "hen"}); err != nil {
			return err
		}
		if err := q.InsertEntryTag(ctx, sqlcgen.InsertEntryTagParams{EntryID: eR2.ID, Key: "element", Value: "water"}); err != nil {
			return err
		}
		if err := search.SyncRadicalFTS(ctx, q, eR2.ID); err != nil {
			return err
		}

		// 3. Radical: 4 strokes, Kangxi #85, 水
		eR3, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: "rad00003", Kind: "radical"})
		if err != nil {
			return err
		}
		if _, err := q.CreateRadical(ctx, sqlcgen.CreateRadicalParams{
			ID: eR3.ID, Slug: "water", Character: sql.NullString{String: "水", Valid: true},
			KangxiNumber: sql.NullInt64{Int64: 85, Valid: true}, StrokeCount: 4, JapaneseName: "みず",
		}); err != nil {
			return err
		}
		if _, err := q.UpsertRadicalTranslation(ctx, sqlcgen.UpsertRadicalTranslationParams{
			RadicalID: eR3.ID, Locale: "en", Name: "Water", Mnemonic: mustRichDoc(t, "Flowing river stream"),
		}); err != nil {
			return err
		}
		if err := q.InsertRadicalPosition(ctx, sqlcgen.InsertRadicalPositionParams{RadicalID: eR3.ID, Position: "ashi"}); err != nil {
			return err
		}
		if err := search.SyncRadicalFTS(ctx, q, eR3.ID); err != nil {
			return err
		}

		// 4. Radical: 4 strokes, no character, no Kangxi number (variant)
		eR4, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: "rad00004", Kind: "radical"})
		if err != nil {
			return err
		}
		if _, err := q.CreateRadical(ctx, sqlcgen.CreateRadicalParams{
			ID: eR4.ID, Slug: "water-stream", CanonicalRadicalID: sql.NullInt64{Int64: eR3.ID, Valid: true},
			StrokeCount: 4, JapaneseName: "したみず",
		}); err != nil {
			return err
		}
		if _, err := q.UpsertRadicalTranslation(ctx, sqlcgen.UpsertRadicalTranslationParams{
			RadicalID: eR4.ID, Locale: "en", Name: "Water Stream", Mnemonic: mustRichDoc(t, "Stream beneath"),
		}); err != nil {
			return err
		}
		if err := search.SyncRadicalFTS(ctx, q, eR4.ID); err != nil {
			return err
		}

		// 5. Kanji: 1 stroke, freq 2, JLPT N5, 一
		eK1, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: "kan00001", Kind: "kanji"})
		if err != nil {
			return err
		}
		if _, err := q.CreateKanji(ctx, sqlcgen.CreateKanjiParams{
			ID: eK1.ID, Character: "一", StrokeCount: 1, KangxiRadicalID: sql.NullInt64{Int64: eR1.ID, Valid: true},
			JlptLevel: sql.NullInt64{Int64: 5, Valid: true}, JoyoGrade: sql.NullInt64{Int64: 1, Valid: true},
			FrequencyRank: sql.NullInt64{Int64: 2, Valid: true}, CompositionType: sql.NullString{String: "ideograph", Valid: true},
		}); err != nil {
			return err
		}
		if _, err := q.InsertKanjiMeaning(ctx, sqlcgen.InsertKanjiMeaningParams{KanjiID: eK1.ID, Locale: "en", Meaning: "one", IsPrimary: 1, SortOrder: 0}); err != nil {
			return err
		}
		if _, err := q.InsertKanjiReading(ctx, sqlcgen.InsertKanjiReadingParams{KanjiID: eK1.ID, ReadingType: "on", Reading: "イチ", IsPrimary: 1, IsJoyo: 1, SortOrder: 0}); err != nil {
			return err
		}
		if err := search.SyncKanjiFTS(ctx, q, eK1.ID); err != nil {
			return err
		}

		// 6. Kanji: 4 strokes, freq 10, JLPT N5, 水
		eK2, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: "kan00002", Kind: "kanji"})
		if err != nil {
			return err
		}
		if _, err := q.CreateKanji(ctx, sqlcgen.CreateKanjiParams{
			ID: eK2.ID, Character: "水", StrokeCount: 4, KangxiRadicalID: sql.NullInt64{Int64: eR3.ID, Valid: true},
			JlptLevel: sql.NullInt64{Int64: 5, Valid: true}, JoyoGrade: sql.NullInt64{Int64: 1, Valid: true},
			FrequencyRank: sql.NullInt64{Int64: 10, Valid: true}, CompositionType: sql.NullString{String: "pictograph", Valid: true},
		}); err != nil {
			return err
		}
		if _, err := q.InsertKanjiMeaning(ctx, sqlcgen.InsertKanjiMeaningParams{KanjiID: eK2.ID, Locale: "en", Meaning: "water", IsPrimary: 1, SortOrder: 0}); err != nil {
			return err
		}
		if _, err := q.InsertKanjiMeaning(ctx, sqlcgen.InsertKanjiMeaningParams{KanjiID: eK2.ID, Locale: "de", Meaning: "Wasser", IsPrimary: 1, SortOrder: 0}); err != nil {
			return err
		}
		if _, err := q.InsertKanjiReading(ctx, sqlcgen.InsertKanjiReadingParams{KanjiID: eK2.ID, ReadingType: "on", Reading: "スイ", IsPrimary: 1, IsJoyo: 1, SortOrder: 0}); err != nil {
			return err
		}
		if _, err := q.InsertKanjiReading(ctx, sqlcgen.InsertKanjiReadingParams{KanjiID: eK2.ID, ReadingType: "kun", Reading: "みず", IsPrimary: 1, IsJoyo: 1, SortOrder: 0}); err != nil {
			return err
		}
		if err := q.InsertEntryTag(ctx, sqlcgen.InsertEntryTagParams{EntryID: eK2.ID, Key: "element", Value: "water"}); err != nil {
			return err
		}
		if err := search.SyncKanjiFTS(ctx, q, eK2.ID); err != nil {
			return err
		}

		// 7. Kanji: 4 strokes, freq 50, JLPT N4, 火 (mnemonic mentions stream to test tier 4)
		eK3, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: "kan00003", Kind: "kanji"})
		if err != nil {
			return err
		}
		if _, err := q.CreateKanji(ctx, sqlcgen.CreateKanjiParams{
			ID: eK3.ID, Character: "火", StrokeCount: 4,
			JlptLevel: sql.NullInt64{Int64: 4, Valid: true}, JoyoGrade: sql.NullInt64{Int64: 1, Valid: true},
			FrequencyRank: sql.NullInt64{Int64: 50, Valid: true}, CompositionType: sql.NullString{String: "pictograph", Valid: true},
		}); err != nil {
			return err
		}
		if _, err := q.InsertKanjiMeaning(ctx, sqlcgen.InsertKanjiMeaningParams{KanjiID: eK3.ID, Locale: "en", Meaning: "fire", IsPrimary: 1, SortOrder: 0}); err != nil {
			return err
		}
		if _, err := q.InsertKanjiReading(ctx, sqlcgen.InsertKanjiReadingParams{KanjiID: eK3.ID, ReadingType: "on", Reading: "カ", IsPrimary: 1, IsJoyo: 1, SortOrder: 0}); err != nil {
			return err
		}
		if _, err := q.UpsertKanjiTranslation(ctx, sqlcgen.UpsertKanjiTranslationParams{
			KanjiID: eK3.ID, Locale: "en", MeaningMnemonic: mustRichDoc(t, "Opposite of a cold water stream"),
		}); err != nil {
			return err
		}
		if err := search.SyncKanjiFTS(ctx, q, eK3.ID); err != nil {
			return err
		}

		// 8. Kanji: 35 strokes (exceeds radical max of 32), no freq rank
		eK4, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: "kan00004", Kind: "kanji"})
		if err != nil {
			return err
		}
		if _, err := q.CreateKanji(ctx, sqlcgen.CreateKanjiParams{
			ID: eK4.ID, Character: "鬱", StrokeCount: 35,
			JlptLevel: sql.NullInt64{Int64: 1, Valid: true},
		}); err != nil {
			return err
		}
		if _, err := q.InsertKanjiMeaning(ctx, sqlcgen.InsertKanjiMeaningParams{KanjiID: eK4.ID, Locale: "en", Meaning: "gloom", IsPrimary: 1, SortOrder: 0}); err != nil {
			return err
		}
		return search.SyncKanjiFTS(ctx, q, eK4.ID)
	})
	if err != nil {
		t.Fatalf("seedLexiconFixtures: %v", err)
	}
}

func TestListLexiconEntriesAuthGating(t *testing.T) {
	srvPrivate, dbPrivate := newTestServer(t, false)
	seedLexiconFixtures(t, dbPrivate)

	rec := doGet(t, srvPrivate, "/api/v1/lexicon/entries", "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous private read = %d, want 401: %s", rec.Code, rec.Body.String())
	}

	rec = doGet(t, srvPrivate, "/api/v1/lexicon/entries", "pw-change-token")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("pw-change private read = %d, want 403: %s", rec.Code, rec.Body.String())
	}

	rec = doGet(t, srvPrivate, "/api/v1/lexicon/entries", "user-token")
	if rec.Code != http.StatusOK {
		t.Fatalf("authenticated read = %d, want 200: %s", rec.Code, rec.Body.String())
	}

	srvPublic, dbPublic := newTestServer(t, true)
	seedLexiconFixtures(t, dbPublic)
	rec = doGet(t, srvPublic, "/api/v1/lexicon/entries", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("anonymous public read = %d, want 200: %s", rec.Code, rec.Body.String())
	}
}

func itemID(it lexicon.LexiconEntryListItemDTO) string {
	switch {
	case it.Kanji != nil:
		return it.Kanji.ID
	case it.Radical != nil:
		return it.Radical.ID
	case it.Vocab != nil:
		return it.Vocab.ID
	default:
		return ""
	}
}

func itemStrokeCount(it lexicon.LexiconEntryListItemDTO) int {
	switch {
	case it.Kanji != nil:
		return it.Kanji.StrokeCount
	case it.Radical != nil:
		return it.Radical.StrokeCount
	default:
		return 0
	}
}

func itemResolvedLocale(it lexicon.LexiconEntryListItemDTO) string {
	switch {
	case it.Kanji != nil:
		return it.Kanji.ResolvedLocale
	case it.Radical != nil:
		return it.Radical.ResolvedLocale
	case it.Vocab != nil:
		return it.Vocab.ResolvedLocale
	default:
		return ""
	}
}

func TestListLexiconEntriesPaginationAndSorting(t *testing.T) {
	srv, database := newTestServer(t, true)
	seedLexiconFixtures(t, database)

	collectAllPages := func(query string) (ids []string, kinds []string, total, kanjiTotal, radicalTotal int) {
		t.Helper()
		var cursor string
		for pageNum := 0; ; pageNum++ {
			target := "/api/v1/lexicon/entries?limit=3"
			if query != "" {
				target += "&" + query
			}
			if cursor != "" {
				target += "&cursor=" + url.QueryEscape(cursor)
			}
			rec := doGet(t, srv, target, "")
			if rec.Code != http.StatusOK {
				t.Fatalf("GET %s = %d: %s", target, rec.Code, rec.Body.String())
			}
			var dto lexicon.LexiconEntryListDTO
			if err := json.Unmarshal(rec.Body.Bytes(), &dto); err != nil {
				t.Fatalf("unmarshal dto: %v", err)
			}
			if pageNum == 0 {
				total = dto.Total
				kanjiTotal = dto.KanjiTotal
				radicalTotal = dto.RadicalTotal
			}
			for _, item := range dto.Items {
				id := itemID(item)
				if slices.Contains(ids, id) {
					t.Fatalf("duplicate ID %s across pages for %q", id, query)
				}
				ids = append(ids, id)
				kinds = append(kinds, item.Kind)
			}
			if dto.NextCursor == "" {
				break
			}
			cursor = dto.NextCursor
			if pageNum > 10 {
				t.Fatalf("pagination exceeded expected bounds for %q", query)
			}
		}
		return ids, kinds, total, kanjiTotal, radicalTotal
	}

	// Default browse: sort=strokes asc (rad00001(1,1), kan00001(1,2), rad00002(3,85), kan00002(4,10), kan00003(4,50), rad00003(4,85), rad00004(4,nil), kan00004(35,nil))
	idsAsc, _, total, kTotal, rTotal := collectAllPages("")
	if total != 8 || kTotal != 4 || rTotal != 4 {
		t.Fatalf("totals = (%d, %d, %d), want (8, 4, 4)", total, kTotal, rTotal)
	}
	wantAsc := []string{"rad00001", "kan00001", "rad00002", "kan00002", "kan00003", "rad00003", "rad00004", "kan00004"}
	if !slices.Equal(idsAsc, wantAsc) {
		t.Fatalf("default strokes asc IDs = %v, want %v", idsAsc, wantAsc)
	}

	// Strokes desc (35 first, then 4s ordered by rank asc NULLS LAST, 3, 1s)
	idsDesc, _, _, _, _ := collectAllPages("sort=strokes&order=desc")
	wantDesc := []string{"kan00004", "kan00002", "kan00003", "rad00003", "rad00004", "rad00002", "rad00001", "kan00001"}
	if !slices.Equal(idsDesc, wantDesc) {
		t.Fatalf("strokes desc IDs = %v, want %v", idsDesc, wantDesc)
	}

	// ID asc and desc
	idsByIDAsc, _, _, _, _ := collectAllPages("sort=id&order=asc")
	wantIDAsc := []string{"kan00001", "kan00002", "kan00003", "kan00004", "rad00001", "rad00002", "rad00003", "rad00004"}
	if !slices.Equal(idsByIDAsc, wantIDAsc) {
		t.Fatalf("id asc IDs = %v, want %v", idsByIDAsc, wantIDAsc)
	}

	idsByIDDesc, _, _, _, _ := collectAllPages("sort=id&order=desc")
	wantIDDesc := []string{"rad00004", "rad00003", "rad00002", "rad00001", "kan00004", "kan00003", "kan00002", "kan00001"}
	if !slices.Equal(idsByIDDesc, wantIDDesc) {
		t.Fatalf("id desc IDs = %v, want %v", idsByIDDesc, wantIDDesc)
	}

	// Search relevance with pagination across both kinds: q=water
	// Tier 1 exact: kan00002 (rank 10), rad00003 (rank 85)
	// Tier 3 prefix: rad00002 ("Waterfall", rank 85), rad00004 ("Water Stream", nil rank)
	// Tier 4 FTS body: kan00003 (mnemonic "water stream", rank 50)
	idsRel, _, relTotal, relK, relR := collectAllPages("q=water")
	if relTotal != 5 || relK != 2 || relR != 3 {
		t.Fatalf("q=water totals = (%d, %d, %d), want (5, 2, 3)", relTotal, relK, relR)
	}
	wantRel := []string{"kan00002", "rad00003", "rad00002", "rad00004", "kan00003"}
	if !slices.Equal(idsRel, wantRel) {
		t.Fatalf("q=water relevance IDs = %v, want %v", idsRel, wantRel)
	}
}

func TestListLexiconEntriesQualifiersFiltersAndLocale(t *testing.T) {
	srv, database := newTestServer(t, true)
	seedLexiconFixtures(t, database)

	// Exact character match ranks both kanji and radical at tier 0.
	rec := doGet(t, srv, "/api/v1/lexicon/entries?q="+url.QueryEscape("水"), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("q=水 status = %d: %s", rec.Code, rec.Body.String())
	}
	var charDTO lexicon.LexiconEntryListDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &charDTO); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if charDTO.Total != 2 || charDTO.KanjiTotal != 1 || charDTO.RadicalTotal != 1 {
		t.Fatalf("q=水 counts = %+v", charDTO)
	}
	if charDTO.Items[0].Kanji == nil || itemID(charDTO.Items[0]) != "kan00002" || itemID(charDTO.Items[1]) != "rad00003" {
		t.Fatalf("q=水 items = [%s, %s], want [kan00002, rad00003]", itemID(charDTO.Items[0]), itemID(charDTO.Items[1]))
	}
	if charDTO.Items[0].Kanji == nil || charDTO.Items[0].Radical != nil {
		t.Fatalf("expected kanji payload on kan00002")
	}
	if charDTO.Items[1].Radical == nil || charDTO.Items[1].Kanji != nil {
		t.Fatalf("expected radical payload on rad00003")
	}

	// Kanji-only qualifier (on:ka) excludes radicals cleanly.
	rec = doGet(t, srv, "/api/v1/lexicon/entries?q="+url.QueryEscape("on:ka"), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("q=on:ka status = %d: %s", rec.Code, rec.Body.String())
	}
	var onDTO lexicon.LexiconEntryListDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &onDTO)
	if onDTO.Total != 1 || onDTO.KanjiTotal != 1 || onDTO.RadicalTotal != 0 || itemID(onDTO.Items[0]) != "kan00003" {
		t.Fatalf("q=on:ka = %+v", onDTO)
	}

	// Kanji-only structured qualifier without FTS (jlpt:5) uses strokes sort and excludes radicals.
	rec = doGet(t, srv, "/api/v1/lexicon/entries?q="+url.QueryEscape("jlpt:5"), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("q=jlpt:5 status = %d: %s", rec.Code, rec.Body.String())
	}
	var jlptDTO lexicon.LexiconEntryListDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &jlptDTO)
	if jlptDTO.Total != 2 || jlptDTO.KanjiTotal != 2 || jlptDTO.RadicalTotal != 0 {
		t.Fatalf("q=jlpt:5 = %+v", jlptDTO)
	}

	// Radical-only structured qualifier (pos:hen) excludes kanji cleanly.
	rec = doGet(t, srv, "/api/v1/lexicon/entries?q="+url.QueryEscape("pos:hen"), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("q=pos:hen status = %d: %s", rec.Code, rec.Body.String())
	}
	var posDTO lexicon.LexiconEntryListDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &posDTO)
	if posDTO.Total != 1 || posDTO.KanjiTotal != 0 || posDTO.RadicalTotal != 1 || itemID(posDTO.Items[0]) != "rad00002" {
		t.Fatalf("q=pos:hen = %+v", posDTO)
	}

	// Radical-only FTS + structured qualifier (slug:three pos:hen)
	rec = doGet(t, srv, "/api/v1/lexicon/entries?q="+url.QueryEscape("slug:three pos:hen"), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("q=slug:three pos:hen status = %d: %s", rec.Code, rec.Body.String())
	}
	var slugDTO lexicon.LexiconEntryListDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &slugDTO)
	if slugDTO.Total != 1 || itemID(slugDTO.Items[0]) != "rad00002" {
		t.Fatalf("q=slug:three pos:hen = %+v", slugDTO)
	}

	// Shared tag qualifier (tag:water) matches both kan00002 and rad00002.
	rec = doGet(t, srv, "/api/v1/lexicon/entries?q="+url.QueryEscape("tag:water"), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("q=tag:water status = %d: %s", rec.Code, rec.Body.String())
	}
	var tagDTO lexicon.LexiconEntryListDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &tagDTO)
	if tagDTO.Total != 2 || tagDTO.KanjiTotal != 1 || tagDTO.RadicalTotal != 1 {
		t.Fatalf("q=tag:water = %+v", tagDTO)
	}

	// Shared stroke range filter minStrokes=4&maxStrokes=4
	rec = doGet(t, srv, "/api/v1/lexicon/entries?minStrokes=4&maxStrokes=4", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("strokes=4..4 status = %d: %s", rec.Code, rec.Body.String())
	}
	var s4DTO lexicon.LexiconEntryListDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &s4DTO)
	if s4DTO.Total != 4 || s4DTO.KanjiTotal != 2 || s4DTO.RadicalTotal != 2 {
		t.Fatalf("strokes=4..4 = %+v", s4DTO)
	}

	// minStrokes > 32 disables radicals cleanly and keeps 35-stroke kanji.
	rec = doGet(t, srv, "/api/v1/lexicon/entries?minStrokes=33", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("minStrokes=33 status = %d: %s", rec.Code, rec.Body.String())
	}
	var s33DTO lexicon.LexiconEntryListDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &s33DTO)
	if s33DTO.Total != 1 || s33DTO.KanjiTotal != 1 || s33DTO.RadicalTotal != 0 || itemID(s33DTO.Items[0]) != "kan00004" {
		t.Fatalf("minStrokes=33 = %+v", s33DTO)
	}

	// Locale de with fallback to en
	rec = doGet(t, srv, "/api/v1/lexicon/entries?locale=de&minStrokes=3&maxStrokes=4", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("locale=de status = %d: %s", rec.Code, rec.Body.String())
	}
	var deDTO lexicon.LexiconEntryListDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &deDTO)
	byID := make(map[string]lexicon.LexiconEntryListItemDTO, len(deDTO.Items))
	for _, it := range deDTO.Items {
		byID[itemID(it)] = it
	}
	if itemResolvedLocale(byID["rad00002"]) != "de" || byID["rad00002"].Radical.Radical.Name != "Wasserfall" {
		t.Fatalf("rad00002 de translation = %+v", byID["rad00002"])
	}
	if itemResolvedLocale(byID["kan00002"]) != "de" || byID["kan00002"].Kanji.Kanji.Meanings[0].Text != "Wasser" {
		t.Fatalf("kan00002 de translation = %+v", byID["kan00002"])
	}
	if itemResolvedLocale(byID["kan00003"]) != "en" {
		t.Fatalf("kan00003 fallback locale = %q, want en", itemResolvedLocale(byID["kan00003"]))
	}
	if itemResolvedLocale(byID["rad00003"]) != "en" {
		t.Fatalf("rad00003 fallback locale = %q, want en", itemResolvedLocale(byID["rad00003"]))
	}
}

func TestListLexiconEntriesErrorsAndInvalidCursors(t *testing.T) {
	srv, database := newTestServer(t, true)
	seedLexiconFixtures(t, database)

	// 422 when minStrokes > maxStrokes
	rec := doGet(t, srv, "/api/v1/lexicon/entries?minStrokes=10&maxStrokes=5", "")
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid stroke range status = %d, want 422: %s", rec.Code, rec.Body.String())
	}
	var valErr apiErrorResp
	_ = json.Unmarshal(rec.Body.Bytes(), &valErr)
	if len(valErr.Issues) == 0 || valErr.Issues[0].Code != "lexicon.stroke_range.invalid" {
		t.Fatalf("unexpected validation error: %+v", valErr)
	}

	// 400 on malformed cursor
	rec = doGet(t, srv, "/api/v1/lexicon/entries?cursor=not-valid-base64!", "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("malformed cursor status = %d, want 400: %s", rec.Code, rec.Body.String())
	}
	var curErr apiErrorResp
	_ = json.Unmarshal(rec.Body.Bytes(), &curErr)
	if curErr.Code != "pagination.invalid_cursor" {
		t.Fatalf("unexpected cursor error: %+v", curErr)
	}

	// 400 on cursor mismatched with sort/order (even if query yields 0 results)
	rec = doGet(t, srv, "/api/v1/lexicon/entries?limit=1&sort=strokes", "")
	var page1 lexicon.LexiconEntryListDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &page1)
	if page1.NextCursor == "" {
		t.Fatal("expected nextCursor on limit=1")
	}
	rec = doGet(t, srv, fmt.Sprintf("/api/v1/lexicon/entries?sort=id&cursor=%s", url.QueryEscape(page1.NextCursor)), "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("mismatched sort cursor status = %d, want 400: %s", rec.Code, rec.Body.String())
	}

	// 400 on forged cursor with impossible query
	badPayload := base64.RawURLEncoding.EncodeToString([]byte("v3|k|id|asc|radical||||rad00001"))
	rec = doGet(t, srv, "/api/v1/lexicon/entries?q="+url.QueryEscape("jlpt:5 pos:hen")+"&sort=strokes&cursor="+url.QueryEscape(badPayload), "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("mismatched cursor on impossible query status = %d, want 400: %s", rec.Code, rec.Body.String())
	}

	// Empty DB returns empty slice + zero counts and no cursor.
	emptySrv, _ := newTestServer(t, true)
	rec = doGet(t, emptySrv, "/api/v1/lexicon/entries", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("empty db status = %d, want 200", rec.Code)
	}
	var emptyDTO lexicon.LexiconEntryListDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &emptyDTO)
	if emptyDTO.Total != 0 || emptyDTO.Items == nil || len(emptyDTO.Items) != 0 || emptyDTO.NextCursor != "" {
		t.Fatalf("unexpected empty db payload: %+v", emptyDTO)
	}

	// Validation errors for locale, sort, order, limit, invalid UTF-8 q, and >128 rune q.
	validationURLs := []string{
		"/api/v1/lexicon/entries?locale=fr",
		"/api/v1/lexicon/entries?sort=bogus",
		"/api/v1/lexicon/entries?order=sideways",
		"/api/v1/lexicon/entries?limit=101",
		"/api/v1/lexicon/entries?q=" + strings.Repeat("a", lexicon.MaxQueryRunes+1),
	}
	for _, u := range validationURLs {
		rec = doGet(t, srv, u, "")
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("GET %s status = %d, want 422: %s", u, rec.Code, rec.Body.String())
		}
	}

	// Service-layer >128 rune and invalid UTF-8 validation issue codes.
	svc := lexicon.NewService(database, true)
	actor := authz.Anonymous()
	_, err := svc.List(t.Context(), actor, lexicon.ListFilter{Query: strings.Repeat("水", lexicon.MaxQueryRunes+1)})
	var valDomainErr *lexicon.ValidationError
	if !errors.As(err, &valDomainErr) || len(valDomainErr.Issues) == 0 || valDomainErr.Issues[0].Code != "lexicon.query.too_long" {
		t.Fatalf("too-long service error = %v, want lexicon.query.too_long", err)
	}
	_, err = svc.List(t.Context(), actor, lexicon.ListFilter{Query: "\xff"})
	valDomainErr = nil
	if !errors.As(err, &valDomainErr) || len(valDomainErr.Issues) == 0 || valDomainErr.Issues[0].Code != "lexicon.query.invalid_utf8" {
		t.Fatalf("invalid-utf8 service error = %v, want lexicon.query.invalid_utf8", err)
	}

	// Long LIKE underscores within 128-rune limit must succeed without SQLITE_MAX_LIKE_PATTERN_LENGTH 500.
	rec = doGet(t, srv, "/api/v1/lexicon/entries?q="+url.QueryEscape("water"+strings.Repeat("_", 100)), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("105-rune underscore query status = %d, want 200: %s", rec.Code, rec.Body.String())
	}

	// Overlong cursor is rejected cleanly with 400/422 before DB lookup.
	rec = doGet(t, srv, "/api/v1/lexicon/entries?cursor="+strings.Repeat("A", lexicon.MaxCursorLength+1), "")
	if rec.Code != http.StatusBadRequest && rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("overlong cursor status = %d, want 400 or 422: %s", rec.Code, rec.Body.String())
	}
	_, err = svc.List(t.Context(), actor, lexicon.ListFilter{Cursor: strings.Repeat("A", lexicon.MaxCursorLength+1)})
	if !errors.Is(err, lexicon.ErrInvalidCursor) {
		t.Fatalf("overlong service cursor err = %v, want ErrInvalidCursor", err)
	}
}

func TestListLexiconEntriesQualifierSymmetryAndSortFallbacks(t *testing.T) {
	srv, database := newTestServer(t, true)
	seedLexiconFixtures(t, database)

	// name: is a radical-only field and must exclude kanji (including kanjiCount == 0).
	rec := doGet(t, srv, "/api/v1/lexicon/entries?q="+url.QueryEscape("name:water"), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("q=name:water status = %d: %s", rec.Code, rec.Body.String())
	}
	var dto lexicon.LexiconEntryListDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &dto)
	if dto.KanjiTotal != 0 || dto.RadicalTotal != 3 || len(dto.Items) != 3 {
		t.Fatalf("q=name:water = (kanji=%d radical=%d items=%d), want (0, 3, 3)", dto.KanjiTotal, dto.RadicalTotal, len(dto.Items))
	}
	for _, it := range dto.Items {
		if it.Kind != string(lexicon.EntryKindRadical) {
			t.Fatalf("expected only radicals for q=name:water, got %+v", it)
		}
	}

	// q=name:--- (punctuation-only radical query) must exclude kanji and return all radicals (no count/row mismatch).
	rec = doGet(t, srv, "/api/v1/lexicon/entries?q="+url.QueryEscape("name:---"), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("q=name:--- status = %d: %s", rec.Code, rec.Body.String())
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &dto)
	if dto.KanjiTotal != 0 || dto.RadicalTotal != 4 || len(dto.Items) != 4 {
		t.Fatalf("q=name:--- = (kanji=%d radical=%d items=%d), want (0, 4, 4)", dto.KanjiTotal, dto.RadicalTotal, len(dto.Items))
	}

	// sort=relevance without FTS (q="" or structured-only q="jlpt:5") falls back to strokes ascending.
	rec = doGet(t, srv, "/api/v1/lexicon/entries?sort=relevance", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("browse relevance fallback status = %d", rec.Code)
	}
	var browseDTO lexicon.LexiconEntryListDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &browseDTO)
	for i := 1; i < len(browseDTO.Items); i++ {
		if itemStrokeCount(browseDTO.Items[i]) < itemStrokeCount(browseDTO.Items[i-1]) {
			t.Fatalf("browse relevance fallback not sorted by strokes asc: %+v", browseDTO.Items)
		}
	}

	rec = doGet(t, srv, "/api/v1/lexicon/entries?sort=relevance&q="+url.QueryEscape("jlpt:5"), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("structured-only relevance status = %d", rec.Code)
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &dto)
	if dto.KanjiTotal != 2 || dto.RadicalTotal != 0 || len(dto.Items) != 2 {
		t.Fatalf("jlpt:5 = (kanji=%d radical=%d items=%d), want (2, 0, 2)", dto.KanjiTotal, dto.RadicalTotal, len(dto.Items))
	}

	// sort=relevance&order=desc must still respect relevance ordering (order ignored for relevance).
	rec = doGet(t, srv, "/api/v1/lexicon/entries?q=water&sort=relevance&order=desc", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("relevance+desc status = %d", rec.Code)
	}
	var relDesc lexicon.LexiconEntryListDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &relDesc)
	if len(relDesc.Items) == 0 || itemID(relDesc.Items[0]) != "kan00002" {
		t.Fatalf("relevance+order=desc first item = %+v, want kan00002 exact first", relDesc.Items)
	}

	// Multi-page strokes desc + id desc HTTP pagination and cursor past end.
	var strokeDescIDs []string
	cursor := ""
	for range 10 {
		u := "/api/v1/lexicon/entries?limit=2&sort=strokes&order=desc"
		if cursor != "" {
			u += "&cursor=" + url.QueryEscape(cursor)
		}
		pageRec := doGet(t, srv, u, "")
		if pageRec.Code != http.StatusOK {
			t.Fatalf("strokes desc page status = %d", pageRec.Code)
		}
		var page lexicon.LexiconEntryListDTO
		_ = json.Unmarshal(pageRec.Body.Bytes(), &page)
		for _, it := range page.Items {
			strokeDescIDs = append(strokeDescIDs, itemID(it))
		}
		if page.NextCursor == "" {
			break
		}
		cursor = page.NextCursor
	}
	if len(strokeDescIDs) != 8 {
		t.Fatalf("strokes desc paginated len = %d, want 8: %v", len(strokeDescIDs), strokeDescIDs)
	}

	// Cursor past last item returns empty items with preserved totals and no nextCursor.
	rec = doGet(t, srv, "/api/v1/lexicon/entries?sort=id&order=desc&limit=10", "")
	var idDesc lexicon.LexiconEntryListDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &idDesc)
	lastItem := idDesc.Items[len(idDesc.Items)-1]
	endCursor := base64.RawURLEncoding.EncodeToString([]byte("v3|u|id|desc|" + lastItem.Kind + "||||" + itemID(lastItem)))
	rec = doGet(t, srv, "/api/v1/lexicon/entries?sort=id&order=desc&cursor="+url.QueryEscape(endCursor), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("cursor past end status = %d: %s", rec.Code, rec.Body.String())
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &dto)
	if len(dto.Items) != 0 || dto.Total != 8 || dto.NextCursor != "" {
		t.Fatalf("cursor past end = %+v, want 0 items & total 8", dto)
	}
}

func TestListLexiconEntriesKindFilter(t *testing.T) {
	srv, database := newTestServer(t, true)
	seedLexiconFixtures(t, database)

	// kind=kanji returns only kanji entries both for browse and search.
	rec := doGet(t, srv, "/api/v1/lexicon/entries?kind=kanji", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("kind=kanji browse status = %d: %s", rec.Code, rec.Body.String())
	}
	var dto lexicon.LexiconEntryListDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &dto)
	if dto.KanjiTotal != 4 || dto.RadicalTotal != 0 || dto.Total != 4 || len(dto.Items) != 4 {
		t.Fatalf("kind=kanji browse = (kanji=%d radical=%d total=%d items=%d), want (4, 0, 4, 4)",
			dto.KanjiTotal, dto.RadicalTotal, dto.Total, len(dto.Items))
	}
	for _, it := range dto.Items {
		if it.Kind != string(lexicon.EntryKindKanji) {
			t.Fatalf("kind=kanji returned non-kanji item: %+v", it)
		}
	}

	// kind=radical returns only radical entries both for browse and FTS search.
	rec = doGet(t, srv, "/api/v1/lexicon/entries?kind=radical&q=water", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("kind=radical search status = %d: %s", rec.Code, rec.Body.String())
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &dto)
	if dto.KanjiTotal != 0 || dto.RadicalTotal != 3 || dto.Total != 3 || len(dto.Items) != 3 {
		t.Fatalf("kind=radical search = (kanji=%d radical=%d total=%d items=%d), want (0, 3, 3, 3)",
			dto.KanjiTotal, dto.RadicalTotal, dto.Total, len(dto.Items))
	}
	for _, it := range dto.Items {
		if it.Kind != string(lexicon.EntryKindRadical) {
			t.Fatalf("kind=radical returned non-radical item: %+v", it)
		}
	}

	// kind=kanji with FTS search excludes matching radicals.
	rec = doGet(t, srv, "/api/v1/lexicon/entries?kind=kanji&q=water", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("kind=kanji search status = %d: %s", rec.Code, rec.Body.String())
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &dto)
	if dto.KanjiTotal != 2 || dto.RadicalTotal != 0 || dto.Total != 2 || len(dto.Items) != 2 || itemID(dto.Items[0]) != "kan00002" {
		t.Fatalf("kind=kanji search = %+v, want 2 kanji starting with kan00002", dto)
	}
	for _, it := range dto.Items {
		if it.Kind != string(lexicon.EntryKindKanji) {
			t.Fatalf("kind=kanji search returned non-kanji item: %+v", it)
		}
	}

	// Invalid kind returns 422 both via HTTP and directly on service.
	rec = doGet(t, srv, "/api/v1/lexicon/entries?kind=grammar", "")
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid kind status = %d, want 422: %s", rec.Code, rec.Body.String())
	}

	svc := lexicon.NewService(database, true)
	_, err := svc.List(t.Context(), authz.Anonymous(), lexicon.ListFilter{Kind: "grammar"})
	var valErr *lexicon.ValidationError
	if !errors.As(err, &valErr) || len(valErr.Issues) == 0 || valErr.Issues[0].Code != "lexicon.kind.invalid" {
		t.Fatalf("invalid kind service error = %v, want lexicon.kind.invalid", err)
	}
}

func TestListLexiconEntriesVocabMergeAndTiering(t *testing.T) {
	srv, database := newTestServer(t, true)
	seedLexiconFixtures(t, database)

	ctx := t.Context()
	if err := database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		eV, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: "voc00001", Kind: "vocab"})
		if err != nil {
			return err
		}
		if _, err := q.CreateVocab(ctx, sqlcgen.CreateVocabParams{
			ID:               eV.ID,
			DisplayForm:      "水",
			PrimaryReading:   "みず",
			IsCommon:         1,
			UsuallyKana:      0,
			FrequencySortKey: 12,
			FrequencyRank:    sql.NullInt64{Int64: 12, Valid: true},
			JlptLevel:        sql.NullInt64{Int64: 5, Valid: true},
			PosMask:          search.VocabPOSMaskFromCodes([]string{"n"}),
		}); err != nil {
			return err
		}
		if _, err := q.InsertVocabForm(ctx, sqlcgen.InsertVocabFormParams{
			VocabID: eV.ID, Form: "水", IsPrimary: 1, IsCommon: 1, IsSearchOnly: 0, PriorityTags: "[]", InfoTags: "[]", SortOrder: 0,
		}); err != nil {
			return err
		}
		if _, err := q.InsertVocabReading(ctx, sqlcgen.InsertVocabReadingParams{
			VocabID: eV.ID, Reading: "みず", IsPrimary: 1, IsCommon: 1, IsSearchOnly: 0, NoKanji: 0, PriorityTags: "[]", InfoTags: "[]", SortOrder: 0,
		}); err != nil {
			return err
		}
		s, err := q.InsertVocabSense(ctx, sqlcgen.InsertVocabSenseParams{
			VocabID: eV.ID, SortOrder: 0,
		})
		if err != nil {
			return err
		}
		if err := q.InsertVocabSenseTag(ctx, sqlcgen.InsertVocabSenseTagParams{
			SenseID: s.ID, TagKind: "pos", Code: "n",
		}); err != nil {
			return err
		}
		if err := q.InsertVocabSenseGloss(ctx, sqlcgen.InsertVocabSenseGlossParams{
			SenseID: s.ID, Locale: "en", Gloss: "water", GlossNorm: "water", IsExpl: 0, SortOrder: 0,
		}); err != nil {
			return err
		}
		return search.SyncVocabFTS(ctx, q, eV.ID)
	}); err != nil {
		t.Fatalf("seed vocab fixture: %v", err)
	}

	// Exact 1-char query: Kanji & Radical (tier 0) rank ahead of Vocab (tier 1).
	rec := doGet(t, srv, "/api/v1/lexicon/entries?q="+url.QueryEscape("水"), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("q=水 status = %d: %s", rec.Code, rec.Body.String())
	}
	var dto lexicon.LexiconEntryListDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &dto); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if dto.Total != 3 || dto.KanjiTotal != 1 || dto.RadicalTotal != 1 || dto.VocabTotal != 1 {
		t.Fatalf("q=水 totals = %+v, want (3, 1, 1, 1)", dto)
	}
	gotIDs := []string{itemID(dto.Items[0]), itemID(dto.Items[1]), itemID(dto.Items[2])}
	wantIDs := []string{"kan00002", "rad00003", "voc00001"}
	if !slices.Equal(gotIDs, wantIDs) {
		t.Fatalf("q=水 order = %v, want %v", gotIDs, wantIDs)
	}
	if dto.Items[2].Vocab == nil || dto.Items[2].Vocab.Vocab.DisplayForm != "水" {
		t.Fatalf("expected vocab variant on voc00001: %+v", dto.Items[2])
	}

	// minStrokes excludes vocab cleanly.
	rec = doGet(t, srv, "/api/v1/lexicon/entries?minStrokes=1", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("minStrokes=1 status = %d: %s", rec.Code, rec.Body.String())
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &dto)
	if dto.VocabTotal != 0 || dto.Total != 8 {
		t.Fatalf("minStrokes=1 = (total=%d vocab=%d), want (8, 0)", dto.Total, dto.VocabTotal)
	}

	// kind=vocab returns only vocab.
	rec = doGet(t, srv, "/api/v1/lexicon/entries?kind=vocab", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("kind=vocab status = %d: %s", rec.Code, rec.Body.String())
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &dto)
	if dto.Total != 1 || dto.VocabTotal != 1 || dto.KanjiTotal != 0 || dto.RadicalTotal != 0 || itemID(dto.Items[0]) != "voc00001" {
		t.Fatalf("kind=vocab = %+v", dto)
	}
}

func TestListLexiconEntriesUnifiedVocabPaginationAndModeCursor(t *testing.T) {
	srv, database := newTestServer(t, true)
	seedLexiconFixtures(t, database)

	ctx := t.Context()
	seedVocab := func(pubID, form, reading, gloss string, isCommon int64, freqKey int64) {
		t.Helper()
		if err := database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
			eV, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: pubID, Kind: "vocab"})
			if err != nil {
				return err
			}
			if _, err := q.CreateVocab(ctx, sqlcgen.CreateVocabParams{
				ID:               eV.ID,
				DisplayForm:      form,
				PrimaryReading:   reading,
				IsCommon:         isCommon,
				UsuallyKana:      0,
				FrequencySortKey: freqKey,
				FrequencyRank:    sql.NullInt64{Int64: freqKey, Valid: true},
				JlptLevel:        sql.NullInt64{Int64: 5, Valid: true},
				PosMask:          search.VocabPOSMaskFromCodes([]string{"n"}),
			}); err != nil {
				return err
			}
			if _, err := q.InsertVocabForm(ctx, sqlcgen.InsertVocabFormParams{
				VocabID: eV.ID, Form: form, IsPrimary: 1, IsCommon: isCommon, IsSearchOnly: 0, PriorityTags: "[]", InfoTags: "[]", SortOrder: 0,
			}); err != nil {
				return err
			}
			if _, err := q.InsertVocabReading(ctx, sqlcgen.InsertVocabReadingParams{
				VocabID: eV.ID, Reading: reading, IsPrimary: 1, IsCommon: isCommon, IsSearchOnly: 0, NoKanji: 0, PriorityTags: "[]", InfoTags: "[]", SortOrder: 0,
			}); err != nil {
				return err
			}
			s, err := q.InsertVocabSense(ctx, sqlcgen.InsertVocabSenseParams{VocabID: eV.ID, SortOrder: 0})
			if err != nil {
				return err
			}
			if err := q.InsertVocabSenseTag(ctx, sqlcgen.InsertVocabSenseTagParams{SenseID: s.ID, TagKind: "pos", Code: "n"}); err != nil {
				return err
			}
			if err := q.InsertVocabSenseGloss(ctx, sqlcgen.InsertVocabSenseGlossParams{
				SenseID: s.ID, Locale: "en", Gloss: gloss, GlossNorm: strings.ToLower(gloss), IsExpl: 0, SortOrder: 0,
			}); err != nil {
				return err
			}
			return search.SyncVocabFTS(ctx, q, eV.ID)
		}); err != nil {
			t.Fatalf("seed vocab %s: %v", pubID, err)
		}
	}

	// Multiple vocab entries sharing equal frequency_sort_key (100) and matching "water" at different tiers.
	seedVocab("voc00003", "水", "みず", "water", 1, 100)
	seedVocab("voc00001", "氷水", "こおりみず", "ice water", 1, 100)
	seedVocab("voc00002", "水色", "みずいろ", "light blue water color", 1, 100)
	seedVocab("voc00004", "水道", "すいどう", "water supply", 1, 100)
	seedVocab("voc00005", "ウォーター", "うぉーたー", "water drink", 0, 200)

	collectPages := func(query string, limit int) []string {
		t.Helper()
		var ids []string
		cursor := ""
		for pageNum := range 30 {
			target := fmt.Sprintf("/api/v1/lexicon/entries?limit=%d", limit)
			if query != "" {
				target += "&" + query
			}
			if cursor != "" {
				target += "&cursor=" + url.QueryEscape(cursor)
			}
			rec := doGet(t, srv, target, "")
			if rec.Code != http.StatusOK {
				t.Fatalf("GET %s (page %d) = %d: %s", target, pageNum, rec.Code, rec.Body.String())
			}
			var dto lexicon.LexiconEntryListDTO
			if err := json.Unmarshal(rec.Body.Bytes(), &dto); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			for _, it := range dto.Items {
				id := itemID(it)
				if slices.Contains(ids, id) {
					t.Fatalf("duplicate ID %s across pages for %q (got %v)", id, query, ids)
				}
				ids = append(ids, id)
			}
			if dto.NextCursor == "" {
				return ids
			}
			cursor = dto.NextCursor
		}
		t.Fatalf("pagination did not terminate for %q", query)
		return ids
	}

	// Compare page-by-page limit=2 against single-page limit=50 across relevance, strokes, id.
	for _, tc := range []struct {
		name  string
		query string
	}{
		{name: "relevance water", query: "q=water&sort=relevance"},
		{name: "relevance 水", query: "q=" + url.QueryEscape("水") + "&sort=relevance"},
		{name: "strokes asc", query: "sort=strokes&order=asc"},
		{name: "strokes desc", query: "sort=strokes&order=desc"},
		{name: "id asc", query: "sort=id&order=asc"},
		{name: "id desc", query: "sort=id&order=desc"},
		{name: "fts id asc", query: "q=water&sort=id&order=asc"},
		{name: "fts id desc", query: "q=water&sort=id&order=desc"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := collectPages(tc.query, 50)
			got := collectPages(tc.query, 2)
			if !slices.Equal(got, want) {
				t.Fatalf("%s paginated = %v, want %v", tc.name, got, want)
			}
			// Also verify limit=1 crosses every single KR/vocab boundary cleanly.
			gotOne := collectPages(tc.query, 1)
			if !slices.Equal(gotOne, want) {
				t.Fatalf("%s limit=1 paginated = %v, want %v", tc.name, gotOne, want)
			}
		})
	}

	// Mode-mismatched cursor rejection (400): cursor from unified mode (u) rejected on kind=kanji (k) and vice versa.
	rec := doGet(t, srv, "/api/v1/lexicon/entries?limit=2&sort=id&order=asc", "")
	var unifiedPage lexicon.LexiconEntryListDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &unifiedPage)
	if unifiedPage.NextCursor == "" {
		t.Fatal("expected nextCursor on unified page")
	}
	// minStrokes=1 disables vocab (mode=k), so unified cursor (mode=u) must fail with 400.
	rec = doGet(t, srv, "/api/v1/lexicon/entries?minStrokes=1&sort=id&order=asc&cursor="+url.QueryEscape(unifiedPage.NextCursor), "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("unified cursor on KR-only query status = %d, want 400: %s", rec.Code, rec.Body.String())
	}

	rec = doGet(t, srv, "/api/v1/lexicon/entries?kind=kanji&limit=1&sort=id&order=asc", "")
	var krPage lexicon.LexiconEntryListDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &krPage)
	if krPage.NextCursor == "" {
		t.Fatal("expected nextCursor on KR-only page")
	}
	rec = doGet(t, srv, "/api/v1/lexicon/entries?sort=id&order=asc&cursor="+url.QueryEscape(krPage.NextCursor), "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("KR-only cursor on unified query status = %d, want 400: %s", rec.Code, rec.Body.String())
	}

	// Vocab cursor with invalid non-sentinel stroke count must be rejected with 400.
	badVocabCursor := base64.RawURLEncoding.EncodeToString([]byte("v3|u|strokes|asc|vocab||4|100|voc00001"))
	rec = doGet(t, srv, "/api/v1/lexicon/entries?sort=strokes&order=asc&cursor="+url.QueryEscape(badVocabCursor), "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("vocab cursor with non-sentinel strokes status = %d, want 400: %s", rec.Code, rec.Body.String())
	}
}

func TestListLexiconEntriesVocabSeparateLocaleSenses(t *testing.T) {
	srv, database := newTestServer(t, true)
	ctx := t.Context()

	if err := database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		// JMdict-style entry: EN senses 0..2, DE senses 3..6.
		e1, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: "vocSepLex0000001", Kind: "vocab"})
		if err != nil {
			return err
		}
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
		for i, g := range []string{"security", "security treaty", "guarantee"} {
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
		for i, glosses := range [][]string{{"Sicherheit", "Schutz"}, {"Sicherheitsvertrag"}, {"Garantie"}, {"Bürgschaft"}} {
			s, err := q.InsertVocabSense(ctx, sqlcgen.InsertVocabSenseParams{VocabID: e1.ID, SortOrder: int64(3 + i)})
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

		// EN-only entry.
		e2, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: "vocEnLex00000002", Kind: "vocab"})
		if err != nil {
			return err
		}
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
		t.Fatalf("seed vocab separate locale: %v", err)
	}

	rec := doGet(t, srv, "/api/v1/lexicon/entries?kind=vocab&locale=de", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET lexicon entries locale=de = %d: %s", rec.Code, rec.Body.String())
	}
	var dto lexicon.LexiconEntryListDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &dto); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(dto.Items) != 2 {
		t.Fatalf("len(items) = %d, want 2", len(dto.Items))
	}
	if itemID(dto.Items[0]) != "vocSepLex0000001" || itemResolvedLocale(dto.Items[0]) != "de" ||
		!slices.Equal(dto.Items[0].Vocab.Vocab.PrimaryGlosses, []string{"Sicherheit", "Schutz"}) {
		t.Fatalf("item[0] = %+v, want DE [Sicherheit Schutz]", dto.Items[0].Vocab)
	}
	if itemID(dto.Items[1]) != "vocEnLex00000002" || itemResolvedLocale(dto.Items[1]) != "en" ||
		!slices.Equal(dto.Items[1].Vocab.Vocab.PrimaryGlosses, []string{"mountain"}) {
		t.Fatalf("item[1] = %+v, want EN fallback [mountain]", dto.Items[1].Vocab)
	}
}
