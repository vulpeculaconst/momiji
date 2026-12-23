package lexiconsync

import (
	"bytes"
	"compress/gzip"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/text/encoding/japanese"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/search"
	pkgjobs "github.com/vulpeculaconst/momiji/pkg/jobs"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
)

// sqliteTestJobStore implements pkgjobs.Store directly via internal/db without importing internal/jobs.
type sqliteTestJobStore struct {
	db *db.DB
}

func newSQLiteTestJobStore(database *db.DB) *sqliteTestJobStore {
	return &sqliteTestJobStore{db: database}
}

func (s *sqliteTestJobStore) CreateRun(ctx context.Context, params pkgjobs.CreateRunParams) (pkgjobs.Run, error) {
	row, err := s.db.WriteQueries().CreateJobRun(ctx, sqlcgen.CreateJobRunParams{
		PublicID:   params.PublicID,
		JobType:    params.Type,
		Trigger:    string(params.Trigger),
		Status:     string(pkgjobs.StatusRunning),
		ParamsJson: params.ParamsJSON,
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return pkgjobs.Run{}, pkgjobs.ErrAlreadyRunning
		}
		return pkgjobs.Run{}, err
	}
	return jobRowToModel(row), nil
}

func (s *sqliteTestJobStore) UpdateProgress(ctx context.Context, publicID string, progress pkgjobs.Progress) error {
	rows, err := s.db.WriteQueries().UpdateJobProgressByPublicID(ctx, sqlcgen.UpdateJobProgressByPublicIDParams{
		ProgressStage:   progress.Stage,
		ProgressCurrent: int64(progress.Current),
		ProgressTotal:   int64(progress.Total),
		PublicID:        publicID,
	})
	if err != nil {
		return err
	}
	if rows == 0 {
		return pkgjobs.ErrNotRunning
	}
	return nil
}

func (s *sqliteTestJobStore) CompleteRun(ctx context.Context, params pkgjobs.CompleteRunParams) (pkgjobs.Run, error) {
	var completed sqlcgen.JobRun
	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		rows, err := q.CompleteJobRunByPublicID(ctx, sqlcgen.CompleteJobRunByPublicIDParams{
			Status:          string(params.Status),
			ResultJson:      params.ResultJSON,
			ErrorMessage:    params.ErrorMessage,
			ProgressStage:   params.Progress.Stage,
			ProgressCurrent: int64(params.Progress.Current),
			ProgressTotal:   int64(params.Progress.Total),
			PublicID:        params.PublicID,
		})
		if err != nil {
			return err
		}
		if rows == 0 {
			return pkgjobs.ErrNotRunning
		}
		completed, err = q.GetJobRunByPublicID(ctx, params.PublicID)
		return err
	})
	if err != nil {
		return pkgjobs.Run{}, err
	}
	return jobRowToModel(completed), nil
}

func (s *sqliteTestJobStore) FailStaleRunning(ctx context.Context, reason string) (int64, error) {
	return s.db.WriteQueries().FailStaleRunningJobRuns(ctx, reason)
}

func (s *sqliteTestJobStore) GetRun(ctx context.Context, publicID string) (pkgjobs.Run, error) {
	row, err := s.db.ReadQueries().GetJobRunByPublicID(ctx, publicID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return pkgjobs.Run{}, pkgjobs.ErrNotFound
		}
		return pkgjobs.Run{}, err
	}
	return jobRowToModel(row), nil
}

func (s *sqliteTestJobStore) ListRuns(ctx context.Context, filter pkgjobs.ListFilter) ([]pkgjobs.Run, int, error) {
	rq := s.db.ReadQueries()
	var jobType, status sql.NullString
	if filter.Type != "" {
		jobType = sql.NullString{String: filter.Type, Valid: true}
	}
	if filter.Status != "" {
		status = sql.NullString{String: string(filter.Status), Valid: true}
	}
	total, err := rq.CountAllJobRuns(ctx, sqlcgen.CountAllJobRunsParams{
		JobType: jobType,
		Status:  status,
	})
	if err != nil {
		return nil, 0, err
	}
	rows, err := rq.ListAllJobRuns(ctx, sqlcgen.ListAllJobRunsParams{
		JobType: jobType,
		Status:  status,
		Limit:   int64(filter.Limit),
	})
	if err != nil {
		return nil, 0, err
	}
	out := make([]pkgjobs.Run, 0, len(rows))
	for _, r := range rows {
		out = append(out, jobRowToModel(r))
	}
	return out, int(total), nil
}

func jobRowToModel(row sqlcgen.JobRun) pkgjobs.Run {
	var finishedAt *time.Time
	if row.FinishedAt.Valid {
		t := time.Unix(row.FinishedAt.Int64, 0).UTC()
		finishedAt = &t
	}
	return pkgjobs.Run{
		ID:      row.PublicID,
		Type:    row.JobType,
		Trigger: pkgjobs.Trigger(row.Trigger),
		Status:  pkgjobs.Status(row.Status),
		Progress: pkgjobs.Progress{
			Stage:   row.ProgressStage,
			Current: int(row.ProgressCurrent),
			Total:   int(row.ProgressTotal),
		},
		ParamsJSON:   row.ParamsJson,
		ResultJSON:   row.ResultJson,
		ErrorMessage: row.ErrorMessage,
		StartedAt:    time.Unix(row.StartedAt, 0).UTC(),
		FinishedAt:   finishedAt,
	}
}

func newTestDB(t *testing.T) *db.DB {
	t.Helper()
	ctx := t.Context()
	database, err := db.Open(ctx, filepath.Join(t.TempDir(), "lexiconsync_test.db"))
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() {
		_ = database.Close()
	})
	if err := database.Migrate(ctx); err != nil {
		t.Fatalf("db.Migrate: %v", err)
	}
	return database
}

func newTestRunner(t *testing.T, database *db.DB) *pkgjobs.Runner {
	t.Helper()
	runner := pkgjobs.NewRunner(newSQLiteTestJobStore(database), publicid.New, slog.New(slog.DiscardHandler))
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = runner.Shutdown(ctx)
	})
	return runner
}

func gzipBytes(t *testing.T, raw []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write(raw); err != nil {
		t.Fatalf("gzip write: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("gzip close: %v", err)
	}
	return buf.Bytes()
}

func encodeEUCJP(t *testing.T, utf8Text string) []byte {
	t.Helper()
	b, err := japanese.EUCJP.NewEncoder().Bytes([]byte(utf8Text))
	if err != nil {
		t.Fatalf("encode EUC-JP: %v", err)
	}
	return b
}

const syncSampleKANJIDIC2XML = `<?xml version="1.0" encoding="UTF-8"?>
<kanjidic2>
  <header><file_version>4</file_version></header>
  <character>
    <literal>水</literal>
    <radical><rad_value rad_type="classical">85</rad_value></radical>
    <misc>
      <grade>1</grade>
      <stroke_count>4</stroke_count>
      <freq>220</freq>
      <jlpt>4</jlpt>
    </misc>
    <reading_meaning>
      <rmgroup>
        <reading r_type="ja_on">スイ</reading>
        <reading r_type="ja_kun">みず</reading>
        <meaning>water</meaning>
        <meaning m_lang="de">Wasser</meaning>
      </rmgroup>
    </reading_meaning>
  </character>
  <character>
    <literal>海</literal>
    <radical><rad_value rad_type="classical">85</rad_value></radical>
    <misc>
      <grade>2</grade>
      <stroke_count>9</stroke_count>
      <freq>200</freq>
      <jlpt>4</jlpt>
    </misc>
    <reading_meaning>
      <rmgroup>
        <reading r_type="ja_on">カイ</reading>
        <reading r_type="ja_kun">うみ</reading>
        <meaning>sea</meaning>
        <meaning>ocean</meaning>
        <meaning m_lang="de">Meer</meaning>
        <meaning m_lang="de">Ozean</meaning>
      </rmgroup>
    </reading_meaning>
  </character>
  <character>
    <literal>休</literal>
    <radical><rad_value rad_type="classical">9</rad_value></radical>
    <misc>
      <grade>1</grade>
      <stroke_count>6</stroke_count>
      <freq>510</freq>
      <jlpt>4</jlpt>
    </misc>
    <reading_meaning>
      <rmgroup>
        <reading r_type="ja_on">キュウ</reading>
        <reading r_type="ja_kun">やす.む</reading>
        <meaning>rest</meaning>
        <meaning m_lang="de">Ruhe</meaning>
      </rmgroup>
    </reading_meaning>
  </character>
  <character>
    <literal>伊</literal>
    <radical><rad_value rad_type="classical">9</rad_value></radical>
    <misc>
      <grade>9</grade>
      <stroke_count>6</stroke_count>
      <freq>1320</freq>
      <jlpt>2</jlpt>
    </misc>
    <reading_meaning>
      <rmgroup>
        <reading r_type="ja_on">イ</reading>
        <meaning>Italy</meaning>
      </rmgroup>
    </reading_meaning>
  </character>
  <character>
    <literal>曖</literal>
    <radical><rad_value rad_type="classical">72</rad_value></radical>
    <misc>
      <stroke_count>17</stroke_count>
    </misc>
    <reading_meaning>
      <rmgroup>
        <reading r_type="ja_on">アイ</reading>
        <meaning>dark</meaning>
      </rmgroup>
    </reading_meaning>
  </character>
</kanjidic2>`

const syncSampleKRADFILE = `# Synthetic KRADFILE
水 : 水
海 : 汁 毋 母
休 : 化 木
伊 : 化 尹
`

func TestService_InitialSyncAndCatalogLinks(t *testing.T) {
	ctx := t.Context()
	database := newTestDB(t)
	runner := newTestRunner(t, database)

	kanjiGz := gzipBytes(t, []byte(syncSampleKANJIDIC2XML))
	kradGz := gzipBytes(t, encodeEUCJP(t, syncSampleKRADFILE))

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/kanjidic2.xml.gz":
			w.Header().Set("ETag", `"kd-v1"`)
			w.Header().Set("Last-Modified", "Mon, 01 Jan 2024 00:00:00 GMT")
			_, _ = w.Write(kanjiGz)
		case "/kradfile.gz":
			w.Header().Set("ETag", `"kr-v1"`)
			w.Header().Set("Last-Modified", "Mon, 01 Jan 2024 00:00:00 GMT")
			_, _ = w.Write(kradGz)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	loader := &HTTPSourceLoader{
		HTTPClient:        srv.Client(),
		allowInsecureHTTP: true,
	}
	cfg := SourceConfig{
		KanjidicURL: srv.URL + "/kanjidic2.xml.gz",
		KradfileURL: srv.URL + "/kradfile.gz",
	}
	svc := NewService(database, runner, cfg, loader, nil)

	run, err := svc.RunSync(ctx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{
		Scope:     ScopeStandard,
		MergeMode: MergeModeMerge,
	})
	if err != nil {
		t.Fatalf("RunSync: %v", err)
	}
	if run.Status != pkgjobs.StatusSucceeded || run.Type != JobTypeLexiconSync || run.Trigger != pkgjobs.TriggerCLI {
		t.Fatalf("unexpected run metadata: %+v", run)
	}

	var res syncResultWire
	if err := json.Unmarshal([]byte(run.ResultJSON), &res); err != nil {
		t.Fatalf("unmarshal ResultJSON: %v", err)
	}
	if res.RadicalsCreated < 240 || res.RadicalsUpdated != 0 || res.KanjiCreated != 4 || res.KanjiUpdated != 0 || res.ComponentsLinked == 0 || res.SkippedUnchanged {
		t.Fatalf("unexpected sync result: %+v", res)
	}

	rq := database.ReadQueries()

	// Verify canonical radical + variant + origin kanji link.
	radSlugs, err := rq.ListAllRadicalSlugIDs(ctx)
	if err != nil {
		t.Fatalf("ListAllRadicalSlugIDs: %v", err)
	}
	slugToID := make(map[string]int64, len(radSlugs))
	for _, r := range radSlugs {
		slugToID[r.Slug] = r.ID
	}

	waterID := slugToID["water"]
	waterLeftID := slugToID["water-left"]
	waterLeftRow, err := rq.GetRadicalByID(ctx, waterLeftID)
	if err != nil {
		t.Fatalf("GetRadicalByID(water-left): %v", err)
	}
	if !waterLeftRow.CanonicalRadicalID.Valid || waterLeftRow.CanonicalRadicalID.Int64 != waterID {
		t.Fatalf("water-left canonical_radical_id = %+v, want %d", waterLeftRow.CanonicalRadicalID, waterID)
	}

	originWater, err := rq.GetRadicalOriginKanji(ctx, waterID)
	if err != nil || originWater.Character != "水" {
		t.Fatalf("GetRadicalOriginKanji(water) = (%+v, %v), want 水", originWater, err)
	}
	originWaterLeft, err := rq.GetRadicalOriginKanji(ctx, waterLeftID)
	if err != nil || originWaterLeft.Character != "水" {
		t.Fatalf("GetRadicalOriginKanji(water-left) = (%+v, %v), want 水", originWaterLeft, err)
	}

	// Verify kanji characters and scope filtering (曖 excluded under standard).
	kanjiChars, err := rq.ListAllKanjiCharIDs(ctx)
	if err != nil {
		t.Fatalf("ListAllKanjiCharIDs: %v", err)
	}
	charToID := make(map[string]int64, len(kanjiChars))
	for _, k := range kanjiChars {
		charToID[k.Character] = k.ID
	}
	if _, ok := charToID["曖"]; ok {
		t.Fatalf("曖 should not be synced under ScopeStandard")
	}

	// Verify 海 components (汁 -> water-left) and EN/DE meanings.
	seaID := charToID["海"]
	seaComps, err := rq.ListKanjiComponentsResolved(ctx, seaID)
	if err != nil {
		t.Fatalf("ListKanjiComponentsResolved(海): %v", err)
	}
	var gotSlugs []string
	for _, c := range seaComps {
		if c.RadicalSlug.Valid {
			gotSlugs = append(gotSlugs, c.RadicalSlug.String)
		}
	}
	if want := []string{"water-left", "do-not", "mother-variant"}; !slices.Equal(gotSlugs, want) {
		t.Fatalf("海 component slugs = %v, want %v", gotSlugs, want)
	}
	seaMeanings, err := rq.ListKanjiMeanings(ctx, seaID)
	if err != nil || len(seaMeanings) != 4 {
		t.Fatalf("ListKanjiMeanings(海) = (%+v, %v), want 4 (2 de + 2 en)", seaMeanings, err)
	}

	// Verify 休 okurigana dot split (やす / む).
	restReadings, err := rq.ListKanjiReadings(ctx, charToID["休"])
	if err != nil {
		t.Fatalf("ListKanjiReadings(休): %v", err)
	}
	foundKun := false
	for _, rd := range restReadings {
		if rd.ReadingType == "kun" && rd.Reading == "やす" && rd.Okurigana == "む" {
			foundKun = true
		}
	}
	if !foundKun {
		t.Fatalf("expected kun reading やす + okurigana む on 休, got %+v", restReadings)
	}

	// Verify 伊 has Jinmeiyo category tag.
	jinTags, err := rq.ListEntryTags(ctx, charToID["伊"])
	if err != nil || len(jinTags) != 1 || jinTags[0].Key != "category" || jinTags[0].Value != "jinmeiyo" {
		t.Fatalf("ListEntryTags(伊) = (%+v, %v), want [category=jinmeiyo]", jinTags, err)
	}

	// Verify lexicon_sync_sources metadata.
	sources, err := rq.ListSyncSources(ctx)
	if err != nil || len(sources) != 3 {
		t.Fatalf("ListSyncSources = (%+v, %v), want 3 rows", sources, err)
	}
}

func TestService_PreservesCuratedDataAcrossMergeAndOverwrite(t *testing.T) {
	ctx := t.Context()
	database := newTestDB(t)
	runner := newTestRunner(t, database)

	var currentXML atomic.Value
	currentXML.Store(syncSampleKANJIDIC2XML)
	var currentKRAD atomic.Value
	currentKRAD.Store(syncSampleKRADFILE)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/kanjidic2.xml.gz":
			_, _ = w.Write(gzipBytes(t, []byte(currentXML.Load().(string))))
		case "/kradfile.gz":
			_, _ = w.Write(gzipBytes(t, encodeEUCJP(t, currentKRAD.Load().(string))))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	svc := NewService(
		database,
		runner,
		SourceConfig{
			KanjidicURL: srv.URL + "/kanjidic2.xml.gz",
			KradfileURL: srv.URL + "/kradfile.gz",
		},
		&HTTPSourceLoader{HTTPClient: srv.Client(), allowInsecureHTTP: true},
		nil,
	)

	if _, err := svc.RunSync(ctx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{Scope: ScopeStandard, MergeMode: MergeModeMerge}); err != nil {
		t.Fatalf("initial RunSync: %v", err)
	}

	rq := database.ReadQueries()
	wq := database.WriteQueries()

	// Locate water-left radical and 休 + 木/日 kanji/radical to inject curated state.
	radRows, err := rq.ListAllRadicalSlugIDs(ctx)
	if err != nil {
		t.Fatalf("ListAllRadicalSlugIDs: %v", err)
	}
	radBySlug := make(map[string]sqlcgen.ListAllRadicalSlugIDsRow, len(radRows))
	for _, r := range radRows {
		radBySlug[r.Slug] = r
	}
	waterLeft := radBySlug["water-left"]
	sunRad := radBySlug["sun"]

	wantRadMnemonic := mustRichDoc(t, "Three drops along the side.")
	if _, err := wq.UpsertRadicalTranslation(ctx, sqlcgen.UpsertRadicalTranslationParams{
		RadicalID: waterLeft.ID,
		Locale:    "en",
		Name:      "Custom Water Name",
		Mnemonic:  wantRadMnemonic,
	}); err != nil {
		t.Fatalf("UpsertRadicalTranslation: %v", err)
	}
	if err := wq.InsertEntryTag(ctx, sqlcgen.InsertEntryTagParams{
		EntryID: waterLeft.ID,
		Key:     "deck",
		Value:   "starter",
	}); err != nil {
		t.Fatalf("InsertEntryTag(radical): %v", err)
	}

	kanjiRows, err := rq.ListAllKanjiCharIDs(ctx)
	if err != nil {
		t.Fatalf("ListAllKanjiCharIDs: %v", err)
	}
	kanjiByChar := make(map[string]sqlcgen.ListAllKanjiCharIDsRow, len(kanjiRows))
	for _, k := range kanjiRows {
		kanjiByChar[k.Character] = k
	}
	restKanji := kanjiByChar["休"]

	if _, err := wq.UpdateKanji(ctx, sqlcgen.UpdateKanjiParams{
		Character:       "休",
		StrokeCount:     6,
		KangxiRadicalID: sql.NullInt64{Int64: radBySlug["person"].ID, Valid: true},
		JlptLevel:       sql.NullInt64{Int64: 5, Valid: true},
		JoyoGrade:       sql.NullInt64{Int64: 1, Valid: true},
		FrequencyRank:   sql.NullInt64{Int64: 510, Valid: true},
		CompositionType: sql.NullString{String: "compound_ideograph", Valid: true},
		ID:              restKanji.ID,
	}); err != nil {
		t.Fatalf("UpdateKanji(composition_type): %v", err)
	}
	wantKanjiMeaningMnemonic := mustRichDoc(t, "Person resting beside a tree.")
	wantKanjiReadingMnemonic := mustRichDoc(t, "Q-休!")
	wantKanjiEtymologyNote := mustRichDoc(t, "Ancient compound ideograph of person and tree.")
	if _, err := wq.UpsertKanjiTranslation(ctx, sqlcgen.UpsertKanjiTranslationParams{
		KanjiID:         restKanji.ID,
		Locale:          "en",
		MeaningMnemonic: wantKanjiMeaningMnemonic,
		ReadingMnemonic: wantKanjiReadingMnemonic,
		EtymologyNote:   wantKanjiEtymologyNote,
	}); err != nil {
		t.Fatalf("UpsertKanjiTranslation: %v", err)
	}
	if err := wq.InsertKanjiComponent(ctx, sqlcgen.InsertKanjiComponentParams{
		KanjiID:     restKanji.ID,
		ComponentID: sunRad.ID,
		Role:        "phonetic",
		SortOrder:   9,
	}); err != nil {
		t.Fatalf("InsertKanjiComponent(phonetic): %v", err)
	}
	if err := wq.InsertEntryTag(ctx, sqlcgen.InsertEntryTagParams{
		EntryID: restKanji.ID,
		Key:     "user_tag",
		Value:   "favorite",
	}); err != nil {
		t.Fatalf("InsertEntryTag(kanji): %v", err)
	}

	// Update KANJIDIC2 to replace 休's English meaning ("rest" -> "repose") and drop German meaning from XML
	// so we also verify overwrite mode purges stale DE rows even when the updated sync set has 0 DE meanings.
	updatedXML := strings.ReplaceAll(syncSampleKANJIDIC2XML, "<meaning>rest</meaning>\n        <meaning m_lang=\"de\">Ruhe</meaning>", "<meaning>repose</meaning>")
	currentXML.Store(updatedXML)

	// 1) Re-sync in MERGE mode: preserves custom radical name, old meaning "rest", plus all curated fields.
	if _, err := svc.RunSync(ctx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{
		Scope:     ScopeStandard,
		MergeMode: MergeModeMerge,
		Force:     true,
	}); err != nil {
		t.Fatalf("merge re-sync: %v", err)
	}

	gotRad, _ := rq.GetRadicalByID(ctx, waterLeft.ID)
	if gotRad.PublicID != waterLeft.PublicID {
		t.Fatalf("radical public_id changed in merge mode: %q != %q", gotRad.PublicID, waterLeft.PublicID)
	}
	radTrans, _ := rq.ListRadicalTranslations(ctx, waterLeft.ID)
	for _, tr := range radTrans {
		if tr.Locale == "en" && (tr.Name != "Custom Water Name" || tr.Mnemonic != wantRadMnemonic) {
			t.Fatalf("merge mode altered radical translation: %+v", tr)
		}
	}
	meaningsAfterMerge, _ := rq.ListKanjiMeanings(ctx, restKanji.ID)
	if len(meaningsAfterMerge) != 3 {
		t.Fatalf("expected 3 meanings after merge (de Ruhe + en rest + en repose), got %+v", meaningsAfterMerge)
	}

	// 2) Re-sync in OVERWRITE mode: updates EN kanji meaning to [repose], purges stale DE meaning,
	// preserves public_id, composition_type, mnemonics, etymology_note, phonetic component, and custom tags.
	if _, err := svc.RunSync(ctx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{
		Scope:     ScopeStandard,
		MergeMode: MergeModeOverwrite,
		Force:     true,
	}); err != nil {
		t.Fatalf("overwrite re-sync: %v", err)
	}

	gotRad, _ = rq.GetRadicalByID(ctx, waterLeft.ID)
	if gotRad.PublicID != waterLeft.PublicID {
		t.Fatalf("radical public_id changed in overwrite mode: %q != %q", gotRad.PublicID, waterLeft.PublicID)
	}
	radTrans, _ = rq.ListRadicalTranslations(ctx, waterLeft.ID)
	for _, tr := range radTrans {
		if tr.Locale == "en" && tr.Mnemonic != wantRadMnemonic {
			t.Fatalf("overwrite mode clobbered radical mnemonic: %+v", tr)
		}
	}
	radTags, _ := rq.ListEntryTags(ctx, waterLeft.ID)
	if len(radTags) != 1 || radTags[0].Key != "deck" || radTags[0].Value != "starter" {
		t.Fatalf("overwrite mode lost radical tag: %+v", radTags)
	}

	gotKanji, _ := rq.GetKanjiByID(ctx, restKanji.ID)
	if gotKanji.PublicID != restKanji.PublicID || !gotKanji.CompositionType.Valid || gotKanji.CompositionType.String != "compound_ideograph" {
		t.Fatalf("overwrite mode broke kanji public_id or composition_type: %+v", gotKanji)
	}
	kTrans, _ := rq.ListKanjiTranslations(ctx, restKanji.ID)
	if len(kTrans) != 1 || kTrans[0].MeaningMnemonic != wantKanjiMeaningMnemonic || kTrans[0].EtymologyNote != wantKanjiEtymologyNote {
		t.Fatalf("overwrite mode clobbered kanji_translations: %+v", kTrans)
	}
	compsAfterOverwrite, _ := rq.ListKanjiComponentsResolved(ctx, restKanji.ID)
	hasPhonetic := false
	for _, c := range compsAfterOverwrite {
		if c.ComponentID == sunRad.ID && c.Role == "phonetic" {
			hasPhonetic = true
		}
	}
	if !hasPhonetic {
		t.Fatalf("overwrite mode deleted phonetic component: %+v", compsAfterOverwrite)
	}
	kTags, _ := rq.ListEntryTags(ctx, restKanji.ID)
	if len(kTags) != 1 || kTags[0].Key != "user_tag" || kTags[0].Value != "favorite" {
		t.Fatalf("overwrite mode deleted custom kanji tag: %+v", kTags)
	}
	meaningsAfterOverwrite, _ := rq.ListKanjiMeanings(ctx, restKanji.ID)
	var enTexts, deTexts []string
	for _, m := range meaningsAfterOverwrite {
		if m.Locale == "en" {
			enTexts = append(enTexts, m.Meaning)
		}
		if m.Locale == "de" {
			deTexts = append(deTexts, m.Meaning)
		}
	}
	if !slices.Equal(enTexts, []string{"repose"}) || len(deTexts) != 0 {
		t.Fatalf("unexpected meanings after overwrite: en=%v de=%v (want en=[repose] de=[])", enTexts, deTexts)
	}
}

func TestService_Conditional304Partial304ForceAndScopeWidening(t *testing.T) {
	ctx := t.Context()
	database := newTestDB(t)
	runner := newTestRunner(t, database)

	var (
		mu     sync.Mutex
		kdETag = `"kd-1"`
		krETag = `"kr-1"`
		kdBody = gzipBytes(t, []byte(syncSampleKANJIDIC2XML))
		krBody = gzipBytes(t, encodeEUCJP(t, syncSampleKRADFILE))
		kdReqs int
		krReqs int
		kd304s int
		kr304s int
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch r.URL.Path {
		case "/kanjidic2.xml.gz":
			kdReqs++
			if r.Header.Get("If-None-Match") == kdETag {
				kd304s++
				w.WriteHeader(http.StatusNotModified)
				return
			}
			w.Header().Set("ETag", kdETag)
			_, _ = w.Write(kdBody)
		case "/kradfile.gz":
			krReqs++
			if r.Header.Get("If-None-Match") == krETag {
				kr304s++
				w.WriteHeader(http.StatusNotModified)
				return
			}
			w.Header().Set("ETag", krETag)
			_, _ = w.Write(krBody)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	svc := NewService(
		database,
		runner,
		SourceConfig{
			KanjidicURL: srv.URL + "/kanjidic2.xml.gz",
			KradfileURL: srv.URL + "/kradfile.gz",
		},
		&HTTPSourceLoader{HTTPClient: srv.Client(), allowInsecureHTTP: true},
		nil,
	)

	// 1. Initial joyo sync.
	if _, err := svc.RunSync(ctx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{Scope: ScopeJoyo, MergeMode: MergeModeMerge}); err != nil {
		t.Fatalf("initial joyo sync: %v", err)
	}

	// 2. Repeat joyo sync -> both 304 -> SkippedUnchanged == true.
	runSkip, err := svc.RunSync(ctx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{Scope: ScopeJoyo, MergeMode: MergeModeMerge})
	if err != nil {
		t.Fatalf("second joyo sync: %v", err)
	}
	var skipRes syncResultWire
	if err := json.Unmarshal([]byte(runSkip.ResultJSON), &skipRes); err != nil {
		t.Fatalf("unmarshal skip result: %v", err)
	}
	if !skipRes.SkippedUnchanged {
		t.Fatalf("expected SkippedUnchanged=true on 304, got %+v", skipRes)
	}

	// 3. Partial 304: kradfile changes (adds 日 to 休), kanjidic2 stays at kd-1 (returns 304 on conditional).
	mu.Lock()
	krETag = `"kr-2"`
	krBody = gzipBytes(t, encodeEUCJP(t, syncSampleKRADFILE+"\n休 : 化 木 日\n"))
	mu.Unlock()

	runPartial, err := svc.RunSync(ctx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{Scope: ScopeJoyo, MergeMode: MergeModeMerge})
	if err != nil {
		t.Fatalf("partial 304 sync: %v", err)
	}
	var partialRes syncResultWire
	if err := json.Unmarshal([]byte(runPartial.ResultJSON), &partialRes); err != nil {
		t.Fatalf("unmarshal partial result: %v", err)
	}
	if partialRes.SkippedUnchanged || partialRes.KanjiUpdated == 0 {
		t.Fatalf("expected partial 304 to perform full upsert, got %+v", partialRes)
	}

	// Verify 休 now includes sun component.
	rq := database.ReadQueries()
	kanjiRows, _ := rq.ListAllKanjiCharIDs(ctx)
	var restID int64
	for _, k := range kanjiRows {
		if k.Character == "休" {
			restID = k.ID
		}
	}
	restComps, _ := rq.ListKanjiComponentsResolved(ctx, restID)
	hasSun := false
	for _, c := range restComps {
		if c.RadicalSlug.Valid && c.RadicalSlug.String == "sun" {
			hasSun = true
		}
	}
	if !hasSun {
		t.Fatalf("expected 休 to gain sun component after partial 304 update, got %+v", restComps)
	}

	// 4. Scope widening (joyo -> all) without force must NOT skip even though both sources return 304.
	runWiden, err := svc.RunSync(ctx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{Scope: ScopeAll, MergeMode: MergeModeMerge})
	if err != nil {
		t.Fatalf("scope widening sync: %v", err)
	}
	var widenRes syncResultWire
	if err := json.Unmarshal([]byte(runWiden.ResultJSON), &widenRes); err != nil {
		t.Fatalf("unmarshal widen result: %v", err)
	}
	if widenRes.SkippedUnchanged || widenRes.KanjiCreated < 2 {
		t.Fatalf("expected scope widening to import 伊 and 曖, got %+v", widenRes)
	}

	// 5. Force=true bypasses 304 even when unchanged under ScopeAll.
	runForced, err := svc.RunSync(ctx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{Scope: ScopeAll, MergeMode: MergeModeMerge, Force: true})
	if err != nil {
		t.Fatalf("forced sync: %v", err)
	}
	var forcedRes syncResultWire
	if err := json.Unmarshal([]byte(runForced.ResultJSON), &forcedRes); err != nil {
		t.Fatalf("unmarshal forced result: %v", err)
	}
	if forcedRes.SkippedUnchanged || forcedRes.KanjiUpdated < 5 {
		t.Fatalf("expected forced sync to run full update, got %+v", forcedRes)
	}

	mu.Lock()
	if kdReqs == 0 || krReqs == 0 || kd304s == 0 || kr304s == 0 {
		t.Errorf("expected both 200 and 304 requests, got kdReqs=%d krReqs=%d kd304s=%d kr304s=%d", kdReqs, krReqs, kd304s, kr304s)
	}
	mu.Unlock()
}

type staticLoader struct {
	kanjidic []byte
	kradfile []byte
	kanjivg  []byte
}

func (l staticLoader) Load(_ context.Context, _ SourceConfig, _ map[string]CachedSource, _ bool) (map[string]FetchedSource, error) {
	out := map[string]FetchedSource{
		SourceKeyKanjidic2: {Key: SourceKeyKanjidic2, URL: "local://kanjidic2.xml", SHA256: sha256Hex(l.kanjidic), Data: l.kanjidic},
		SourceKeyKradfile:  {Key: SourceKeyKradfile, URL: "local://kradfile", SHA256: sha256Hex(l.kradfile), Data: l.kradfile},
	}
	if len(l.kanjivg) > 0 {
		out[SourceKeyKanjiVG] = FetchedSource{Key: SourceKeyKanjiVG, URL: "local://kanjivg.xml", SHA256: sha256Hex(l.kanjivg), Data: l.kanjivg}
	}
	return out, nil
}

func TestService_KanjiBatchingOver250AndValidation(t *testing.T) {
	ctx := t.Context()
	database := newTestDB(t)
	runner := newTestRunner(t, database)

	// Build 260 distinct CJK unified ideographs starting at U+4E00.
	var xmlBuf strings.Builder
	xmlBuf.WriteString(`<?xml version="1.0" encoding="UTF-8"?><kanjidic2>`)
	for i := range 260 {
		ch := string(rune(0x4E00 + i))
		fmt.Fprintf(&xmlBuf, `<character><literal>%s</literal><misc><grade>1</grade><stroke_count>3</stroke_count></misc><reading_meaning><rmgroup><reading r_type="ja_on">テスト</reading><meaning>test %d</meaning></rmgroup></reading_meaning></character>`, ch, i)
	}
	xmlBuf.WriteString(`</kanjidic2>`)

	svc := NewService(
		database,
		runner,
		SourceConfig{SourceDir: "/tmp/unused"},
		staticLoader{
			kanjidic: []byte(xmlBuf.String()),
			kradfile: []byte("一 : 一\n"),
		},
		nil,
	)

	// Invalid scope and mode produce ValidationError.
	_, err := svc.RunSync(ctx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{Scope: Scope("invalid"), MergeMode: MergeMode("bad")})
	valErr, ok := errors.AsType[*ValidationError](err)
	if !ok || len(valErr.Issues) != 2 {
		t.Fatalf("expected ValidationError with 2 issues, got (%T, %v)", err, err)
	}

	run, err := svc.RunSync(ctx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{})
	if err != nil {
		t.Fatalf("batch RunSync: %v", err)
	}
	if run.Progress.Stage != stageLinks || run.Status != pkgjobs.StatusSucceeded {
		t.Fatalf("unexpected final run progress/status: %+v", run)
	}
	var res syncResultWire
	if err := json.Unmarshal([]byte(run.ResultJSON), &res); err != nil {
		t.Fatalf("unmarshal ResultJSON: %v", err)
	}
	if res.KanjiCreated != 260 {
		t.Fatalf("KanjiCreated = %d, want 260", res.KanjiCreated)
	}
	totalKanji, err := database.ReadQueries().CountKanjiTotal(ctx)
	if err != nil || totalKanji != 260 {
		t.Fatalf("CountKanjiTotal = (%d, %v), want 260", totalKanji, err)
	}
}

type cancelingLoader struct {
	cancel context.CancelFunc
}

func (l cancelingLoader) Load(_ context.Context, _ SourceConfig, _ map[string]CachedSource, _ bool) (map[string]FetchedSource, error) {
	l.cancel()
	kd := []byte(syncSampleKANJIDIC2XML)
	kr := []byte(syncSampleKRADFILE)
	return map[string]FetchedSource{
		SourceKeyKanjidic2: {Key: SourceKeyKanjidic2, URL: "local://kanjidic2.xml", SHA256: sha256Hex(kd), Data: kd},
		SourceKeyKradfile:  {Key: SourceKeyKradfile, URL: "local://kradfile", SHA256: sha256Hex(kr), Data: kr},
	}, nil
}

func TestService_ContextCancellation(t *testing.T) {
	database := newTestDB(t)
	runner := newTestRunner(t, database)

	syncCtx, cancel := context.WithCancel(t.Context())
	svc := NewService(
		database,
		runner,
		SourceConfig{SourceDir: "/unused"},
		cancelingLoader{cancel: cancel},
		nil,
	)

	run, err := svc.RunSync(syncCtx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("RunSync canceled err = %v, want context.Canceled", err)
	}
	if run.Status != pkgjobs.StatusCanceled {
		t.Fatalf("run.Status = %q, want canceled", run.Status)
	}
}

func TestService_IndexesSyncedKanjiAndRadicalsInFTS(t *testing.T) {
	ctx := t.Context()
	database := newTestDB(t)
	runner := newTestRunner(t, database)

	svc := NewService(
		database,
		runner,
		SourceConfig{SourceDir: "/unused"},
		staticLoader{
			kanjidic: []byte(syncSampleKANJIDIC2XML),
			kradfile: []byte(syncSampleKRADFILE),
		},
		nil,
	)

	if _, err := svc.RunSync(ctx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{
		Scope:     ScopeStandard,
		MergeMode: MergeModeMerge,
	}); err != nil {
		t.Fatalf("RunSync: %v", err)
	}

	rq := database.ReadQueries()

	kanjiCount, err := rq.CountKanjiTotal(ctx)
	if err != nil {
		t.Fatalf("CountKanjiTotal: %v", err)
	}
	kanjiFTSCount, err := rq.CountKanjiFTS(ctx)
	if err != nil {
		t.Fatalf("CountKanjiFTS: %v", err)
	}
	if kanjiCount != kanjiFTSCount || kanjiFTSCount != 4 {
		t.Fatalf("kanji FTS count = %d, total = %d, want both 4", kanjiFTSCount, kanjiCount)
	}

	radCount, err := rq.CountRadicalsTotal(ctx)
	if err != nil {
		t.Fatalf("CountRadicalsTotal: %v", err)
	}
	radFTSCount, err := rq.CountRadicalsFTS(ctx)
	if err != nil {
		t.Fatalf("CountRadicalsFTS: %v", err)
	}
	if radCount != radFTSCount || radFTSCount < 240 {
		t.Fatalf("radicals FTS count = %d, total = %d, want match >= 240", radFTSCount, radCount)
	}

	// Verify synced kanji are immediately searchable via romaji (e.g., "yasumu" -> 休, "mizu" -> 水).
	for _, tc := range []struct {
		query    string
		wantChar string
	}{
		{"yasumu", "休"},
		{"mizu", "水"},
	} {
		compiled := search.CompileKanjiQuery(tc.query)
		if compiled.Impossible || compiled.FTSQuery == "" {
			t.Fatalf("CompileKanjiQuery(%q) invalid: %+v", tc.query, compiled)
		}
		rows, err := rq.SearchKanji(ctx, sqlcgen.SearchKanjiParams{
			Limit:         10,
			SortBy:        "relevance",
			ExactText:     compiled.ExactText,
			ExactLower:    compiled.ExactLower,
			ExactOnKana:   compiled.ExactOnKana,
			ExactKunKana:  compiled.ExactKunKana,
			PrefixLower:   compiled.PrefixLower,
			PrefixOnKana:  compiled.PrefixOnKana,
			PrefixKunKana: compiled.PrefixKunKana,
			FtsQuery:      compiled.FTSQuery,
		})
		if err != nil {
			t.Fatalf("SearchKanji(%q): %v", tc.query, err)
		}
		if len(rows) == 0 || rows[0].Character != tc.wantChar {
			t.Fatalf("SearchKanji(%q) = %+v, want top hit %q", tc.query, rows, tc.wantChar)
		}
	}

	// Verify synced radicals are immediately searchable via romaji ("sanzui" -> water-left / 氵).
	radCompiled := search.CompileRadicalQuery("sanzui")
	if radCompiled.Impossible || radCompiled.FTSQuery == "" {
		t.Fatalf("CompileRadicalQuery(sanzui) invalid: %+v", radCompiled)
	}
	radRows, err := rq.SearchRadicals(ctx, sqlcgen.SearchRadicalsParams{
		Limit:         10,
		SortBy:        "relevance",
		ExactText:     radCompiled.ExactText,
		ExactLower:    radCompiled.ExactLower,
		ExactKunKana:  radCompiled.ExactKunKana,
		PrefixLower:   radCompiled.PrefixLower,
		PrefixKunKana: radCompiled.PrefixKunKana,
		FtsQuery:      radCompiled.FTSQuery,
	})
	if err != nil {
		t.Fatalf("SearchRadicals(sanzui): %v", err)
	}
	if len(radRows) == 0 || radRows[0].Slug != "water-left" {
		t.Fatalf("SearchRadicals(sanzui) = %+v, want water-left", radRows)
	}
}

func TestService_GermanJMdictAndOverlaySyncAndAttributions(t *testing.T) {
	ctx := t.Context()
	database := newTestDB(t)
	runner := newTestRunner(t, database)

	kanjidicXML := `<?xml version="1.0" encoding="UTF-8"?>
<kanjidic2>
  <character>
    <literal>水</literal>
    <radical><rad_value rad_type="classical">85</rad_value></radical>
    <misc><grade>1</grade><stroke_count>4</stroke_count></misc>
    <reading_meaning>
      <rmgroup>
        <reading r_type="ja_on">スイ</reading>
        <reading r_type="ja_kun">みず</reading>
        <meaning>water</meaning>
      </rmgroup>
    </reading_meaning>
  </character>
  <character>
    <literal>学</literal>
    <radical><rad_value rad_type="classical">39</rad_value></radical>
    <misc><grade>1</grade><stroke_count>8</stroke_count></misc>
    <reading_meaning>
      <rmgroup>
        <reading r_type="ja_on">ガク</reading>
        <reading r_type="ja_kun">まな.ぶ</reading>
        <meaning>study</meaning>
        <meaning>learning</meaning>
      </rmgroup>
    </reading_meaning>
  </character>
  <character>
    <literal>曜</literal>
    <radical><rad_value rad_type="classical">72</rad_value></radical>
    <misc><grade>2</grade><stroke_count>18</stroke_count></misc>
    <reading_meaning>
      <rmgroup>
        <reading r_type="ja_on">ヨウ</reading>
        <meaning>weekday</meaning>
      </rmgroup>
    </reading_meaning>
  </character>
</kanjidic2>`

	jmdictXML := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE JMdict [
<!ENTITY n "noun (common) (futsuumeishi)">
]>
<JMdict>
<entry>
  <ent_seq>100</ent_seq>
  <k_ele><keb>水</keb><ke_pri>ichi1</ke_pri></k_ele>
  <r_ele><reb>みず</reb><re_pri>ichi1</re_pri></r_ele>
  <sense>
    <pos>&n;</pos>
    <gloss>water</gloss>
    <gloss xml:lang="ger">Wasser</gloss>
    <gloss xml:lang="ger">Trinkwasser</gloss>
  </sense>
</entry>
</JMdict>`

	overlayJSON := `{
  "schemaVersion": 1,
  "source": {
    "name": "Course German Kanji Glossary",
    "holder": "Example University",
    "license": "CC BY-SA 4.0",
    "licenseUrl": "https://creativecommons.org/licenses/by-sa/4.0/",
    "sourceUrl": "https://example.edu/kanji-de",
    "notice": "University curated German kanji glosses."
  },
  "entries": [
    {
      "character": "学",
      "meanings": ["lernen", "Wissenschaft"],
      "origin": "human",
      "verified": true
    },
    {
      "character": "曜",
      "meanings": ["Wochentag"],
      "origin": "ai_assisted",
      "verified": false
    }
  ]
}`

	srcDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(srcDir, "kanjidic2.xml.gz"), gzipBytes(t, []byte(kanjidicXML)), 0o600); err != nil {
		t.Fatalf("write kanjidic2: %v", err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "kradfile.gz"), gzipBytes(t, []byte("水 : 水\n学 : 子\n曜 : 日\n")), 0o600); err != nil {
		t.Fatalf("write kradfile: %v", err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "JMdict.gz"), gzipBytes(t, []byte(jmdictXML)), 0o600); err != nil {
		t.Fatalf("write JMdict.gz: %v", err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "kanji_glosses_de.json"), []byte(overlayJSON), 0o600); err != nil {
		t.Fatalf("write overlay: %v", err)
	}

	// 1. First sync with AllowUnverifiedGlosses=false: 水 gets JMdict German, 学 gets verified overlay, 曜 is skipped.
	svc := NewService(database, runner, SourceConfig{
		SourceDir:              srcDir,
		AllowUnverifiedGlosses: false,
	}, &HTTPSourceLoader{}, nil)

	run1, err := svc.RunSync(ctx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{Scope: ScopeStandard, MergeMode: MergeModeMerge})
	if err != nil {
		t.Fatalf("first German sync: %v", err)
	}
	var res1 syncResultWire
	if err := json.Unmarshal([]byte(run1.ResultJSON), &res1); err != nil {
		t.Fatalf("unmarshal res1: %v", err)
	}
	if res1.GermanMeaningsLinked != 2 {
		t.Fatalf("GermanMeaningsLinked = %d, want 2 (水 + 学)", res1.GermanMeaningsLinked)
	}

	rq := database.ReadQueries()
	kanjiRows, err := rq.ListAllKanjiCharIDs(ctx)
	if err != nil {
		t.Fatalf("ListAllKanjiCharIDs: %v", err)
	}
	idByChar := make(map[string]int64, len(kanjiRows))
	for _, k := range kanjiRows {
		idByChar[k.Character] = k.ID
	}

	assertDEMeanings := func(char string, want []string) {
		t.Helper()
		rows, err := rq.ListKanjiMeanings(ctx, idByChar[char])
		if err != nil {
			t.Fatalf("ListKanjiMeanings(%s): %v", char, err)
		}
		var got []string
		for _, r := range rows {
			if r.Locale == "de" {
				got = append(got, r.Meaning)
			}
		}
		if !slices.Equal(got, want) {
			t.Fatalf("%s de meanings = %v, want %v", char, got, want)
		}
	}

	assertDEMeanings("水", []string{"Wasser", "Trinkwasser"})
	assertDEMeanings("学", []string{"lernen", "Wissenschaft"})
	assertDEMeanings("曜", nil)

	// Verify German FTS search hits 水 ("Trinkwasser") and 学 ("Wissenschaft").
	for _, tc := range []struct {
		query    string
		wantChar string
	}{
		{"Trinkwasser", "水"},
		{"Wissenschaft", "学"},
	} {
		compiled := search.CompileKanjiQuery(tc.query)
		rows, err := rq.SearchKanji(ctx, sqlcgen.SearchKanjiParams{
			Limit:         10,
			SortBy:        "relevance",
			ExactText:     compiled.ExactText,
			ExactLower:    compiled.ExactLower,
			ExactOnKana:   compiled.ExactOnKana,
			ExactKunKana:  compiled.ExactKunKana,
			PrefixLower:   compiled.PrefixLower,
			PrefixOnKana:  compiled.PrefixOnKana,
			PrefixKunKana: compiled.PrefixKunKana,
			FtsQuery:      compiled.FTSQuery,
		})
		if err != nil || len(rows) == 0 || rows[0].Character != tc.wantChar {
			t.Fatalf("SearchKanji(%q) = (%+v, %v), want top hit %q", tc.query, rows, err, tc.wantChar)
		}
	}

	// Verify attributions include active JMdict and dynamic overlay attribution.
	attrs, err := svc.ListAttributions(ctx)
	if err != nil {
		t.Fatalf("ListAttributions: %v", err)
	}
	attrByKey := make(map[string]Attribution, len(attrs))
	for _, a := range attrs {
		attrByKey[a.Key] = a
	}
	if !attrByKey[SourceKeyJMdict].Active || attrByKey[SourceKeyJMdict].SyncedAt == nil {
		t.Fatalf("expected active jmdict attribution, got %+v", attrByKey[SourceKeyJMdict])
	}
	if !attrByKey[SourceKeyKanjiDEOverlay].Active || attrByKey[SourceKeyKanjiDEOverlay].Name != "Course German Kanji Glossary" || attrByKey[SourceKeyKanjiDEOverlay].Holder != "Example University" {
		t.Fatalf("unexpected overlay attribution: %+v", attrByKey[SourceKeyKanjiDEOverlay])
	}

	// 2. Repeating sync with identical config short-circuits cleanly.
	run2, err := svc.RunSync(ctx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{Scope: ScopeStandard, MergeMode: MergeModeMerge})
	if err != nil {
		t.Fatalf("second German sync: %v", err)
	}
	var res2 syncResultWire
	if err := json.Unmarshal([]byte(run2.ResultJSON), &res2); err != nil {
		t.Fatalf("unmarshal res2: %v", err)
	}
	if !res2.SkippedUnchanged {
		t.Fatalf("expected unchanged German sync to short-circuit, got %+v", res2)
	}

	// 3. Toggling AllowUnverifiedGlosses=true invalidates short-circuit and imports 曜.
	svcUnverified := NewService(database, runner, SourceConfig{
		SourceDir:              srcDir,
		AllowUnverifiedGlosses: true,
	}, &HTTPSourceLoader{}, nil)
	run3, err := svcUnverified.RunSync(ctx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{Scope: ScopeStandard, MergeMode: MergeModeMerge})
	if err != nil {
		t.Fatalf("allow-unverified sync: %v", err)
	}
	var res3 syncResultWire
	if err := json.Unmarshal([]byte(run3.ResultJSON), &res3); err != nil {
		t.Fatalf("unmarshal res3: %v", err)
	}
	if res3.SkippedUnchanged || res3.GermanMeaningsLinked != 3 {
		t.Fatalf("expected full sync with GermanMeaningsLinked=3, got %+v", res3)
	}
	assertDEMeanings("曜", []string{"Wochentag"})

	// 4. Removing optional files and running MergeModeOverwrite clears stale jmdict/overlay attribution rows.
	if err := os.Remove(filepath.Join(srcDir, "JMdict.gz")); err != nil {
		t.Fatalf("remove JMdict.gz: %v", err)
	}
	if err := os.Remove(filepath.Join(srcDir, "kanji_glosses_de.json")); err != nil {
		t.Fatalf("remove overlay: %v", err)
	}
	if _, err := svc.RunSync(ctx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{Scope: ScopeStandard, MergeMode: MergeModeOverwrite}); err != nil {
		t.Fatalf("overwrite sync after removing optional files: %v", err)
	}
	attrsAfter, err := svc.ListAttributions(ctx)
	if err != nil {
		t.Fatalf("ListAttributions after removal: %v", err)
	}
	for _, a := range attrsAfter {
		if a.Key == SourceKeyJMdict && a.Active {
			t.Fatalf("expected jmdict inactive after overwrite without JMdict.gz: %+v", a)
		}
		if a.Key == SourceKeyKanjiDEOverlay {
			t.Fatalf("expected kanji_de_overlay removed after overwrite without overlay file: %+v", a)
		}
	}
}

func TestService_SyncKanjiVGStrokesAndAttributions(t *testing.T) {
	ctx := t.Context()
	database := newTestDB(t)
	runner := newTestRunner(t, database)

	srcDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(srcDir, "kanjidic2.xml.gz"), gzipBytes(t, []byte(syncSampleKANJIDIC2XML)), 0o600); err != nil {
		t.Fatalf("write kanjidic2: %v", err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "kradfile.gz"), gzipBytes(t, encodeEUCJP(t, syncSampleKRADFILE)), 0o600); err != nil {
		t.Fatalf("write kradfile: %v", err)
	}
	waterSVG := `<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" width="109" height="109" viewBox="0 0 109 109">
<g id="kvg:StrokePaths_06c34">
	<path d="M52.77,15.08c1.08,1.08,1.67,2.49,1.76,5.52c0.4,14.55-0.26,62.16-0.26,67.12c0,9.78-7.52,0.03-9.02-1.22"/>
	<path d="M17.5,45.25c1.75,0.62,3.7,0.8,5.25,0.5c3.75-0.75,14.34-4.05,16.84-5.05s4.62,0.77,3.75,3c-4,10.25-15.84,27.3-27.84,35.55"/>
	<path d="M81.22,29c0.16,0.98-0.21,2.24-0.83,2.99c-5.64,6.76-12.77,13.64-24.14,19.26"/>
	<path d="M56.25,46.75c8.49,9.62,21.48,22.14,30.69,28.88c2.65,1.94,5.42,3.62,8.56,4.62"/>
</g>
</svg>`
	kanjivgZip := buildTestZip(t, map[string][]byte{
		"kanji/06c34.svg":        []byte(waterSVG),
		"kanji/06c34-Kaisho.svg": []byte(`<svg><g id="kvg:StrokePaths_06c34-Kaisho"><path d="M1,1L2,2"/></g></svg>`),
	})
	if err := os.WriteFile(filepath.Join(srcDir, "kanjivg-20220427-main.zip"), kanjivgZip, 0o600); err != nil {
		t.Fatalf("write kanjivg zip: %v", err)
	}

	svc := NewService(database, runner, SourceConfig{SourceDir: srcDir}, &HTTPSourceLoader{}, nil)
	run1, err := svc.RunSync(ctx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{Scope: ScopeStandard, MergeMode: MergeModeMerge})
	if err != nil {
		t.Fatalf("initial kanjivg sync: %v", err)
	}
	var res1 syncResultWire
	if err := json.Unmarshal([]byte(run1.ResultJSON), &res1); err != nil {
		t.Fatalf("unmarshal res1: %v", err)
	}
	if res1.KanjiStrokesLinked != 1 {
		t.Fatalf("KanjiStrokesLinked = %d, want 1", res1.KanjiStrokesLinked)
	}

	rq := database.ReadQueries()
	allKanji, err := rq.ListAllKanjiCharIDs(ctx)
	if err != nil {
		t.Fatalf("ListAllKanjiCharIDs: %v", err)
	}
	var waterID int64
	for _, k := range allKanji {
		if k.Character == "水" {
			waterID = k.ID
		}
	}
	strokes, err := rq.ListKanjiStrokes(ctx, waterID)
	if err != nil {
		t.Fatalf("ListKanjiStrokes: %v", err)
	}
	if len(strokes) != 4 || strokes[0].StrokeIndex != 1 || strokes[3].StrokeIndex != 4 {
		t.Fatalf("unexpected strokes for 水: %+v", strokes)
	}
	if strokes[0].SvgPath != "M52.77,15.08c1.08,1.08,1.67,2.49,1.76,5.52c0.4,14.55-0.26,62.16-0.26,67.12c0,9.78-7.52,0.03-9.02-1.22" {
		t.Fatalf("unexpected stroke 1 SvgPath: %q", strokes[0].SvgPath)
	}

	attrs, err := svc.ListAttributions(ctx)
	if err != nil {
		t.Fatalf("ListAttributions: %v", err)
	}
	var foundKVG bool
	for _, a := range attrs {
		if a.Key == SourceKeyKanjiVG {
			foundKVG = true
			if !a.Active || a.SyncedAt == nil || a.License != "CC BY-SA 3.0" || a.Holder != "Ulrich Apel" {
				t.Fatalf("unexpected kanjivg attribution: %+v", a)
			}
		}
	}
	if !foundKVG {
		t.Fatalf("kanjivg attribution missing from %+v", attrs)
	}

	// Repeat sync short-circuits when kanjivg archive is unchanged.
	run2, err := svc.RunSync(ctx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{Scope: ScopeStandard, MergeMode: MergeModeMerge})
	if err != nil {
		t.Fatalf("repeat kanjivg sync: %v", err)
	}
	var res2 syncResultWire
	if err := json.Unmarshal([]byte(run2.ResultJSON), &res2); err != nil {
		t.Fatalf("unmarshal res2: %v", err)
	}
	if !res2.SkippedUnchanged {
		t.Fatalf("expected unchanged kanjivg sync to short-circuit, got %+v", res2)
	}

	// Updating KanjiVG archive in MergeModeMerge invalidates short-circuit and replaces stale strokes (4 -> 2).
	updatedSVG := `<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg"><g id="kvg:StrokePaths_06c34">
	<path d="M50,15L50,90"/>
	<path d="M20,45L80,45"/>
</g></svg>`
	if err := os.WriteFile(filepath.Join(srcDir, "kanjivg-20220427-main.zip"), buildTestZip(t, map[string][]byte{"kanji/06c34.svg": []byte(updatedSVG)}), 0o600); err != nil {
		t.Fatalf("write updated kanjivg zip: %v", err)
	}
	runUpdated, err := svc.RunSync(ctx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{Scope: ScopeStandard, MergeMode: MergeModeMerge})
	if err != nil {
		t.Fatalf("updated kanjivg merge sync: %v", err)
	}
	var resUpdated syncResultWire
	if err := json.Unmarshal([]byte(runUpdated.ResultJSON), &resUpdated); err != nil {
		t.Fatalf("unmarshal resUpdated: %v", err)
	}
	if resUpdated.SkippedUnchanged || resUpdated.KanjiStrokesLinked != 1 {
		t.Fatalf("expected updated kanjivg re-sync, got %+v", resUpdated)
	}
	strokesUpdated, err := rq.ListKanjiStrokes(ctx, waterID)
	if err != nil || len(strokesUpdated) != 2 || strokesUpdated[0].SvgPath != "M50,15L50,90" {
		t.Fatalf("expected replaced 2 strokes for 水, got (%+v, %v)", strokesUpdated, err)
	}

	// Removing kanjivg and running MergeModeOverwrite marks kanjivg inactive AND clears kanji_strokes.
	if err := os.Remove(filepath.Join(srcDir, "kanjivg-20220427-main.zip")); err != nil {
		t.Fatalf("remove kanjivg zip: %v", err)
	}
	if _, err := svc.RunSync(ctx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{Scope: ScopeStandard, MergeMode: MergeModeOverwrite}); err != nil {
		t.Fatalf("overwrite sync without kanjivg: %v", err)
	}
	strokesCleared, err := rq.ListKanjiStrokes(ctx, waterID)
	if err != nil || len(strokesCleared) != 0 {
		t.Fatalf("expected kanji_strokes cleared on overwrite without kanjivg, got (%+v, %v)", strokesCleared, err)
	}
	attrsAfter, err := svc.ListAttributions(ctx)
	if err != nil {
		t.Fatalf("ListAttributions after removal: %v", err)
	}
	for _, a := range attrsAfter {
		if a.Key == SourceKeyKanjiVG && a.Active {
			t.Fatalf("expected kanjivg inactive after overwrite without archive: %+v", a)
		}
	}

	// Newly adding KanjiVG back to an already-synced DB invalidates short-circuit and re-populates strokes.
	if err := os.WriteFile(filepath.Join(srcDir, "kanjivg-20220427-main.zip"), kanjivgZip, 0o600); err != nil {
		t.Fatalf("restore kanjivg zip: %v", err)
	}
	runReadded, err := svc.RunSync(ctx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{Scope: ScopeStandard, MergeMode: MergeModeMerge})
	if err != nil {
		t.Fatalf("re-added kanjivg merge sync: %v", err)
	}
	var resReadded syncResultWire
	if err := json.Unmarshal([]byte(runReadded.ResultJSON), &resReadded); err != nil {
		t.Fatalf("unmarshal resReadded: %v", err)
	}
	if resReadded.SkippedUnchanged || resReadded.KanjiStrokesLinked != 1 {
		t.Fatalf("expected newly added kanjivg to invalidate short-circuit, got %+v", resReadded)
	}
}

func TestService_HybridKanjiVGComponentsWithFKOrderAndKRADFILEFallback(t *testing.T) {
	ctx := t.Context()
	database := newTestDB(t)
	runner := newTestRunner(t, database)

	// 海 deliberately appears BEFORE 毎 in KANJIDIC2 to verify the dedicated
	// post-upsert component pass links kanji->kanji FKs regardless of order.
	kanjidicXML := `<?xml version="1.0" encoding="UTF-8"?>
<kanjidic2>
  <character>
    <literal>海</literal>
    <radical><rad_value rad_type="classical">85</rad_value></radical>
    <misc><grade>2</grade><stroke_count>9</stroke_count></misc>
    <reading_meaning><rmgroup><reading r_type="ja_on">カイ</reading><meaning>sea</meaning></rmgroup></reading_meaning>
  </character>
  <character>
    <literal>中</literal>
    <radical><rad_value rad_type="classical">2</rad_value></radical>
    <misc><grade>1</grade><stroke_count>4</stroke_count></misc>
    <reading_meaning><rmgroup><reading r_type="ja_on">チュウ</reading><meaning>middle</meaning></rmgroup></reading_meaning>
  </character>
  <character>
    <literal>太</literal>
    <radical><rad_value rad_type="classical">37</rad_value></radical>
    <misc><grade>2</grade><stroke_count>4</stroke_count></misc>
    <reading_meaning><rmgroup><reading r_type="ja_on">タイ</reading><meaning>thick</meaning></rmgroup></reading_meaning>
  </character>
  <character>
    <literal>休</literal>
    <radical><rad_value rad_type="classical">9</rad_value></radical>
    <misc><grade>1</grade><stroke_count>6</stroke_count></misc>
    <reading_meaning><rmgroup><reading r_type="ja_on">キュウ</reading><meaning>rest</meaning></rmgroup></reading_meaning>
  </character>
  <character>
    <literal>伊</literal>
    <radical><rad_value rad_type="classical">9</rad_value></radical>
    <misc><grade>9</grade><stroke_count>6</stroke_count></misc>
    <reading_meaning><rmgroup><reading r_type="ja_on">イ</reading><meaning>Italy</meaning></rmgroup></reading_meaning>
  </character>
  <character>
    <literal>毎</literal>
    <radical><rad_value rad_type="classical">80</rad_value></radical>
    <misc><grade>2</grade><stroke_count>6</stroke_count></misc>
    <reading_meaning><rmgroup><reading r_type="ja_on">マイ</reading><meaning>every</meaning></rmgroup></reading_meaning>
  </character>
</kanjidic2>`

	// KRADFILE provides fallback for 伊 (absent from KanjiVG) and intentionally
	// contains legacy 汁/毋/母 for 海 so we verify KanjiVG takes precedence.
	kradfile := strings.Join([]string{
		"海 : 汁 毋 母",
		"中 : 口 ｜",
		"太 : 大 丶",
		"休 : 化 木",
		"伊 : 化 尹",
		"毎 : 毋 母",
	}, "\n") + "\n"

	// KanjiVG zip covers 海, 中, 太, 休, and omits 伊 so 伊 falls back to KRADFILE.
	kanjivgZip := buildTestZip(t, map[string][]byte{
		"kanji/06d77.svg": []byte(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE svg PUBLIC "-//W3C//DTD SVG 1.0//EN" "http://www.w3.org/TR/2001/REC-SVG-20010904/DTD/svg10.dtd" [
<!ATTLIST g xmlns:kvg CDATA #FIXED "http://kanjivg.tagaini.net" kvg:element CDATA #IMPLIED kvg:original CDATA #IMPLIED kvg:position CDATA #IMPLIED kvg:part CDATA #IMPLIED kvg:variant CDATA #IMPLIED>
]>
<svg xmlns="http://www.w3.org/2000/svg" width="109" height="109" viewBox="0 0 109 109">
<g id="kvg:StrokePaths_06d77">
  <g id="kvg:06d77" kvg:element="海">
    <g id="kvg:06d77-g1" kvg:element="氵" kvg:variant="true" kvg:original="水" kvg:position="left"><path d="M10,10L20,20"/></g>
    <g id="kvg:06d77-g2" kvg:element="毎" kvg:position="right">
      <g id="kvg:06d77-g3" kvg:position="top"><path d="M30,10L40,20"/></g>
      <g id="kvg:06d77-g4" kvg:element="毋" kvg:original="母" kvg:position="bottom">
        <g id="kvg:06d77-g5" kvg:element="乙"><path d="M50,10L60,20"/></g>
      </g>
    </g>
  </g>
</g>
</svg>`),
		"kanji/04e2d.svg": []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:kvg="http://kanjivg.tagaini.net"><g id="kvg:StrokePaths_04e2d"><g kvg:element="中"><g kvg:element="口"><path d="M10,10L20,20"/></g><g kvg:element="丨"><path d="M50,10L50,90"/></g></g></g></svg>`),
		"kanji/0592a.svg": []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:kvg="http://kanjivg.tagaini.net"><g id="kvg:StrokePaths_0592a"><g kvg:element="太"><g kvg:element="大"><path d="M10,40L90,40"/></g><g kvg:element="丶"><path d="M45,75L55,85"/></g></g></g></svg>`),
		"kanji/04f11.svg": []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:kvg="http://kanjivg.tagaini.net"><g id="kvg:StrokePaths_04f11"><g kvg:element="休"><g kvg:element="亻" kvg:variant="true" kvg:original="人" kvg:position="left"><path d="M20,10L10,50"/></g><g kvg:element="木" kvg:position="right"><path d="M40,40L90,40"/></g></g></g></svg>`),
	})

	svc := NewService(database, runner, SourceConfig{SourceDir: "/unused"}, staticLoader{
		kanjidic: []byte(kanjidicXML),
		kradfile: encodeEUCJP(t, kradfile),
		kanjivg:  kanjivgZip,
	}, nil)

	if _, err := svc.RunSync(ctx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{
		Scope:     ScopeStandard,
		MergeMode: MergeModeMerge,
	}); err != nil {
		t.Fatalf("RunSync hybrid: %v", err)
	}

	rq := database.ReadQueries()
	kanjiRows, err := rq.ListAllKanjiCharIDs(ctx)
	if err != nil {
		t.Fatalf("ListAllKanjiCharIDs: %v", err)
	}
	kanjiIDByChar := make(map[string]int64, len(kanjiRows))
	for _, k := range kanjiRows {
		kanjiIDByChar[k.Character] = k.ID
	}

	type compExpect struct {
		kind string
		key  string
		pos  sql.NullString
	}
	assertComponents := func(char string, want []compExpect) {
		t.Helper()
		rows, err := rq.ListKanjiComponentsResolved(ctx, kanjiIDByChar[char])
		if err != nil {
			t.Fatalf("ListKanjiComponentsResolved(%s): %v", char, err)
		}
		got := make([]compExpect, 0, len(rows))
		for _, r := range rows {
			switch {
			case r.RadicalSlug.Valid:
				got = append(got, compExpect{kind: "radical", key: r.RadicalSlug.String, pos: r.Position})
			case r.KanjiCharacter.Valid:
				got = append(got, compExpect{kind: "kanji", key: r.KanjiCharacter.String, pos: r.Position})
			default:
				got = append(got, compExpect{kind: "unknown", pos: r.Position})
			}
		}
		if !slices.Equal(got, want) {
			t.Fatalf("%s components = %+v, want %+v", char, got, want)
		}
	}

	assertComponents("海", []compExpect{
		{kind: "radical", key: "water-left", pos: sql.NullString{String: "hen", Valid: true}},
		{kind: "kanji", key: "毎", pos: sql.NullString{String: "tsukuri", Valid: true}},
	})
	assertComponents("中", []compExpect{
		{kind: "radical", key: "mouth"},
		{kind: "radical", key: "line"},
	})
	assertComponents("太", []compExpect{
		{kind: "radical", key: "big"},
		{kind: "radical", key: "dot"},
	})
	assertComponents("休", []compExpect{
		{kind: "radical", key: "person-left", pos: sql.NullString{String: "hen", Valid: true}},
		{kind: "radical", key: "tree", pos: sql.NullString{String: "tsukuri", Valid: true}},
	})
	// 伊 was absent from KanjiVG, so fell back to KRADFILE with NULL positions.
	assertComponents("伊", []compExpect{
		{kind: "radical", key: "person-left"},
	})
	// 毎 was absent from KanjiVG, so fell back to KRADFILE with NULL positions.
	assertComponents("毎", []compExpect{
		{kind: "radical", key: "do-not"},
		{kind: "radical", key: "mother-variant"},
	})

	attrs, err := svc.ListAttributions(ctx)
	if err != nil {
		t.Fatalf("ListAttributions: %v", err)
	}
	var foundAdapt bool
	for _, a := range attrs {
		if a.Key == SourceKeyKanjiVG {
			for _, adapt := range a.Adaptations {
				if strings.Contains(adapt, "structural component") && strings.Contains(adapt, "KRADFILE fallback") {
					foundAdapt = true
				}
			}
		}
	}
	if !foundAdapt {
		t.Fatalf("expected KanjiVG attribution to mention structural component extraction with KRADFILE fallback")
	}
}

func TestService_WaDokuPrecedenceFallbackOverwriteAndAttributions(t *testing.T) {
	ctx := t.Context()
	database := newTestDB(t)
	runner := newTestRunner(t, database)

	kanjidicXML := `<?xml version="1.0" encoding="UTF-8"?>
<kanjidic2>
  <character>
    <literal>木</literal>
    <radical><rad_value rad_type="classical">75</rad_value></radical>
    <misc><grade>1</grade><stroke_count>4</stroke_count></misc>
    <reading_meaning>
      <rmgroup>
        <reading r_type="ja_on">モク</reading>
        <reading r_type="ja_kun">き</reading>
        <meaning>tree</meaning>
      </rmgroup>
    </reading_meaning>
  </character>
  <character>
    <literal>学</literal>
    <radical><rad_value rad_type="classical">39</rad_value></radical>
    <misc><grade>1</grade><stroke_count>8</stroke_count></misc>
    <reading_meaning>
      <rmgroup>
        <reading r_type="ja_on">ガク</reading>
        <reading r_type="ja_kun">まな.ぶ</reading>
        <meaning>study</meaning>
      </rmgroup>
    </reading_meaning>
  </character>
  <character>
    <literal>林</literal>
    <radical><rad_value rad_type="classical">75</rad_value></radical>
    <misc><grade>1</grade><stroke_count>8</stroke_count></misc>
    <reading_meaning>
      <rmgroup>
        <reading r_type="ja_kun">はやし</reading>
        <meaning>grove</meaning>
      </rmgroup>
    </reading_meaning>
  </character>
</kanjidic2>`

	jmdictXML := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE JMdict [
<!ENTITY n "noun (common)">
]>
<JMdict>
<entry>
  <ent_seq>100</ent_seq>
  <k_ele><keb>木</keb><ke_pri>ichi1</ke_pri></k_ele>
  <r_ele><reb>き</reb><re_pri>ichi1</re_pri></r_ele>
  <sense><pos>&n;</pos><gloss>tree</gloss><gloss xml:lang="ger">JMdict-Baum</gloss></sense>
</entry>
<entry>
  <ent_seq>101</ent_seq>
  <k_ele><keb>林</keb><ke_pri>ichi1</ke_pri></k_ele>
  <r_ele><reb>はやし</reb><re_pri>ichi1</re_pri></r_ele>
  <sense><pos>&n;</pos><gloss>grove</gloss><gloss xml:lang="ger">JMdict-Wald</gloss></sense>
</entry>
</JMdict>`

	wadokuV1 := `<?xml version="1.0" encoding="UTF-8"?>
<entries date="2026-07-05T13:00:01+02:00">
  <entry id="1" version="1.6" HE="true" xmlns="http://www.wadoku.de/xml/entry">
    <form><orth midashigo="true">木</orth><reading><hira>き</hira></reading></form>
    <gramGrp><meishi/></gramGrp>
    <sense><trans><tr>Baum</tr></trans><trans><tr>Holz</tr></trans></sense>
  </entry>
</entries>`

	wadokuV2 := `<?xml version="1.0" encoding="UTF-8"?>
<entries date="2026-07-06T13:00:01+02:00">
  <entry id="1" version="1.6" HE="true" xmlns="http://www.wadoku.de/xml/entry">
    <form><orth midashigo="true">木</orth><reading><hira>き</hira></reading></form>
    <gramGrp><meishi/></gramGrp>
    <sense><trans><tr>Gehölz</tr></trans></sense>
  </entry>
</entries>`

	overlayJSON := `{
  "schemaVersion": 1,
  "source": {
    "name": "Curated DE",
    "holder": "Test",
    "license": "CC0 1.0",
    "notice": "Test overlay."
  },
  "entries": [
    {"character": "学", "meanings": ["Overlay-Lernen"], "origin": "human", "verified": true}
  ]
}`

	srcDir := t.TempDir()
	mustWrite := func(name string, content []byte) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(srcDir, name), content, 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	mustWrite("kanjidic2.xml.gz", gzipBytes(t, []byte(kanjidicXML)))
	mustWrite("kradfile.gz", gzipBytes(t, []byte("木 : 木\n学 : 子\n林 : 木\n")))
	mustWrite("JMdict.gz", gzipBytes(t, []byte(jmdictXML)))
	mustWrite("kanji_glosses_de.json", []byte(overlayJSON))
	mustWrite("wadoku-xml-20260705.tar.xz", buildTestTarXZ(t, map[string][]byte{
		"wadoku-xml-20260705/wadoku.xml": []byte(wadokuV1),
	}))

	svc := NewService(database, runner, SourceConfig{SourceDir: srcDir}, &HTTPSourceLoader{}, nil)
	if _, err := svc.RunSync(ctx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{
		Scope:      ScopeStandard,
		VocabScope: VocabScopeCommon,
		MergeMode:  MergeModeMerge,
	}); err != nil {
		t.Fatalf("initial wadoku sync: %v", err)
	}

	rq := database.ReadQueries()
	getDEMeanings := func(char string) []string {
		t.Helper()
		rows, err := rq.ListAllKanjiCharIDs(ctx)
		if err != nil {
			t.Fatalf("ListAllKanjiCharIDs: %v", err)
		}
		var id int64
		for _, r := range rows {
			if r.Character == char {
				id = r.ID
			}
		}
		ms, err := rq.ListKanjiMeanings(ctx, id)
		if err != nil {
			t.Fatalf("ListKanjiMeanings(%s): %v", char, err)
		}
		var out []string
		for _, m := range ms {
			if m.Locale == "de" {
				out = append(out, m.Meaning)
			}
		}
		return out
	}

	// Precedence: overlay > WaDoku > JMdict fallback.
	if got := getDEMeanings("学"); !slices.Equal(got, []string{"Overlay-Lernen"}) {
		t.Fatalf("学 de = %v, want [Overlay-Lernen]", got)
	}
	if got := getDEMeanings("木"); !slices.Equal(got, []string{"Baum", "Holz"}) {
		t.Fatalf("木 de = %v, want [Baum Holz]", got)
	}
	if got := getDEMeanings("林"); !slices.Equal(got, []string{"JMdict-Wald"}) {
		t.Fatalf("林 de = %v, want [JMdict-Wald] (JMdict fallback)", got)
	}

	// Active WaDoku attribution metadata.
	attrs, err := svc.ListAttributions(ctx)
	if err != nil {
		t.Fatalf("ListAttributions: %v", err)
	}
	var foundWD bool
	for _, a := range attrs {
		if a.Key == SourceKeyWaDoku {
			foundWD = true
			if !a.Active || a.SyncedAt == nil ||
				a.License != "Wadoku.de-Daten Lizenz 1.0" ||
				a.LicenseURL != "https://www.wadoku.de/wiki/display/WAD/Wadoku.de-Daten+Lizenz" ||
				a.Holder != "Ulrich Apel & WaDoku e.V. / WaDoku contributors" {
				t.Fatalf("unexpected wadoku attribution: %+v", a)
			}
		}
	}
	if !foundWD {
		t.Fatalf("missing wadoku attribution in %+v", attrs)
	}

	// Repeat sync short-circuits when WaDoku is unchanged.
	runSkip, err := svc.RunSync(ctx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{
		Scope:      ScopeStandard,
		VocabScope: VocabScopeCommon,
		MergeMode:  MergeModeMerge,
	})
	if err != nil {
		t.Fatalf("repeat sync: %v", err)
	}
	var skipRes syncResultWire
	if err := json.Unmarshal([]byte(runSkip.ResultJSON), &skipRes); err != nil {
		t.Fatalf("unmarshal skipRes: %v", err)
	}
	if !skipRes.SkippedUnchanged {
		t.Fatalf("expected skippedUnchanged=true, got %+v", skipRes)
	}

	// Changing WaDoku invalidates short-circuit and updates kanji meanings on overwrite.
	mustWrite("wadoku-xml-20260705.tar.xz", buildTestTarXZ(t, map[string][]byte{
		"wadoku-xml-20260705/wadoku.xml": []byte(wadokuV2),
	}))
	runChg, err := svc.RunSync(ctx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{
		Scope:      ScopeStandard,
		VocabScope: VocabScopeCommon,
		MergeMode:  MergeModeOverwrite,
	})
	if err != nil {
		t.Fatalf("changed wadoku sync: %v", err)
	}
	var chgRes syncResultWire
	if err := json.Unmarshal([]byte(runChg.ResultJSON), &chgRes); err != nil {
		t.Fatalf("unmarshal chgRes: %v", err)
	}
	if chgRes.SkippedUnchanged {
		t.Fatalf("expected WaDoku change to invalidate short-circuit")
	}
	if got := getDEMeanings("木"); !slices.Equal(got, []string{"Gehölz"}) {
		t.Fatalf("木 de after wadoku v2 overwrite = %v, want [Gehölz]", got)
	}

	// Removing WaDoku invalidates short-circuit and falls back to JMdict + clears active flag on overwrite.
	if err := os.Remove(filepath.Join(srcDir, "wadoku-xml-20260705.tar.xz")); err != nil {
		t.Fatalf("remove wadoku: %v", err)
	}
	runRemoved, err := svc.RunSync(ctx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{
		Scope:      ScopeStandard,
		VocabScope: VocabScopeCommon,
		MergeMode:  MergeModeMerge,
	})
	if err != nil {
		t.Fatalf("removed wadoku merge sync: %v", err)
	}
	var remRes syncResultWire
	if err := json.Unmarshal([]byte(runRemoved.ResultJSON), &remRes); err != nil {
		t.Fatalf("unmarshal remRes: %v", err)
	}
	if remRes.SkippedUnchanged {
		t.Fatalf("expected removing WaDoku to invalidate short-circuit")
	}

	if _, err := svc.RunSync(ctx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{
		Scope:      ScopeStandard,
		VocabScope: VocabScopeCommon,
		MergeMode:  MergeModeOverwrite,
	}); err != nil {
		t.Fatalf("removed wadoku overwrite sync: %v", err)
	}
	if got := getDEMeanings("木"); !slices.Equal(got, []string{"JMdict-Baum"}) {
		t.Fatalf("木 de after WaDoku removal overwrite = %v, want [JMdict-Baum]", got)
	}
	attrsAfter, err := svc.ListAttributions(ctx)
	if err != nil {
		t.Fatalf("ListAttributions after removal: %v", err)
	}
	for _, a := range attrsAfter {
		if a.Key == SourceKeyWaDoku && a.Active {
			t.Fatalf("expected wadoku inactive after overwrite without archive: %+v", a)
		}
	}
}
