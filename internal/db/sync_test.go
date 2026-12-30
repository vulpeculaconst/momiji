package db

import (
	"database/sql"
	"errors"
	"io/fs"
	"path/filepath"
	"testing"

	"github.com/pressly/goose/v3"

	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
)

func TestJobsAndSyncMigrationUpDownWithPopulatedData(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	database, _ := openTestDB(t)
	wq := database.WriteQueries()

	if _, err := wq.CreateJobRun(ctx, sqlcgen.CreateJobRunParams{
		PublicID:      "job_mig_01",
		JobType:       "lexicon.sync",
		Trigger:       "cli",
		Status:        "running",
		ProgressStage: "init",
		ParamsJson:    "{}",
	}); err != nil {
		t.Fatalf("CreateJobRun: %v", err)
	}
	if err := wq.UpsertSyncSource(ctx, sqlcgen.UpsertSyncSourceParams{
		SourceKey:     "kanjidic2",
		SourceUrl:     "https://example.test/kanjidic2.xml.gz",
		Etag:          `"v1"`,
		ContentSha256: "abc123",
	}); err != nil {
		t.Fatalf("UpsertSyncSource: %v", err)
	}
	if err := wq.UpsertSyncSource(ctx, sqlcgen.UpsertSyncSourceParams{
		SourceKey:     "jmdict",
		SourceUrl:     "https://example.test/JMdict.gz",
		ContentSha256: "jm123",
	}); err != nil {
		t.Fatalf("UpsertSyncSource(jmdict): %v", err)
	}

	subFS, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		t.Fatalf("fs.Sub: %v", err)
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, database.writer, subFS)
	if err != nil {
		t.Fatalf("goose.NewProvider: %v", err)
	}

	// Roll back 00008 first and verify kanjidic2 survives while jmdict is filtered out.
	if _, err := provider.DownTo(ctx, 7); err != nil {
		t.Fatalf("provider.DownTo(7): %v", err)
	}
	var sourceCount int
	if err := database.writer.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM lexicon_sync_sources",
	).Scan(&sourceCount); err != nil {
		t.Fatalf("count lexicon_sync_sources after DownTo(7): %v", err)
	}
	if sourceCount != 1 {
		t.Fatalf("lexicon_sync_sources count after DownTo(7) = %d, want 1", sourceCount)
	}

	// Roll back 00004 (lexicon_sync_sources) first, verifying 00003 (job_runs) remains intact.
	if _, err := provider.DownTo(ctx, 3); err != nil {
		t.Fatalf("provider.DownTo(3): %v", err)
	}

	var count int
	if err := database.writer.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'lexicon_sync_sources'",
	).Scan(&count); err != nil {
		t.Fatalf("check dropped table lexicon_sync_sources: %v", err)
	}
	if count != 0 {
		t.Fatalf("table lexicon_sync_sources still exists after DownTo(3)")
	}
	if err := database.writer.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'job_runs'",
	).Scan(&count); err != nil {
		t.Fatalf("check table job_runs after DownTo(3): %v", err)
	}
	if count != 1 {
		t.Fatalf("table job_runs count = %d after DownTo(3), want 1", count)
	}

	// Roll back 00003 (job_runs), verifying 00002 (lexicon_entries) remains intact.
	if _, err := provider.DownTo(ctx, 2); err != nil {
		t.Fatalf("provider.DownTo(2): %v", err)
	}

	if err := database.writer.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'job_runs'",
	).Scan(&count); err != nil {
		t.Fatalf("check dropped table job_runs: %v", err)
	}
	if count != 0 {
		t.Fatalf("table job_runs still exists after DownTo(2)")
	}

	var lexiconCount int
	if err := database.writer.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'lexicon_entries'",
	).Scan(&lexiconCount); err != nil {
		t.Fatalf("check lexicon_entries: %v", err)
	}
	if lexiconCount != 1 {
		t.Fatalf("lexicon_entries count = %d, want 1", lexiconCount)
	}

	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("provider.Up() after DownTo(2): %v", err)
	}
}

func TestJobRunsSingleFlightProgressCompletionAndStaleRecovery(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	database, _ := openTestDB(t)
	wq := database.WriteQueries()
	rq := database.ReadQueries()

	// Start first running job for lexicon.sync.
	job1, err := wq.CreateJobRun(ctx, sqlcgen.CreateJobRunParams{
		PublicID:        "job_sync_01",
		JobType:         "lexicon.sync",
		Trigger:         "api",
		Status:          "running",
		ProgressStage:   "fetching",
		ProgressCurrent: 0,
		ProgressTotal:   3,
		ParamsJson:      `{"scope":"joyo"}`,
	})
	if err != nil {
		t.Fatalf("CreateJobRun(job1): %v", err)
	}
	if job1.StartedAt <= 0 || job1.FinishedAt.Valid {
		t.Fatalf("unexpected initial timestamps on job1: %+v", job1)
	}

	// Second running job with the same job_type must fail with IsUniqueViolation.
	if _, err := wq.CreateJobRun(ctx, sqlcgen.CreateJobRunParams{
		PublicID:   "job_sync_dup",
		JobType:    "lexicon.sync",
		Trigger:    "cli",
		Status:     "running",
		ParamsJson: "{}",
	}); !IsUniqueViolation(err) {
		t.Fatalf("duplicate running job_type err = %v, want IsUniqueViolation", err)
	}

	// Running job with a different job_type succeeds concurrently.
	jobOther, err := wq.CreateJobRun(ctx, sqlcgen.CreateJobRunParams{
		PublicID:   "job_other_01",
		JobType:    "srs.cleanup",
		Trigger:    "schedule",
		Status:     "running",
		ParamsJson: "{}",
	})
	if err != nil {
		t.Fatalf("CreateJobRun(jobOther): %v", err)
	}

	// Progress update on running job1 succeeds (1 row).
	rows, err := wq.UpdateJobProgress(ctx, sqlcgen.UpdateJobProgressParams{
		ProgressStage:   "parsing",
		ProgressCurrent: 2,
		ProgressTotal:   3,
		ID:              job1.ID,
	})
	if err != nil || rows != 1 {
		t.Fatalf("UpdateJobProgress = (%d, %v), want (1, nil)", rows, err)
	}

	got1, err := rq.GetJobRunByPublicID(ctx, job1.PublicID)
	if err != nil {
		t.Fatalf("GetJobRunByPublicID: %v", err)
	}
	if got1.ProgressStage != "parsing" || got1.ProgressCurrent != 2 || got1.ProgressTotal != 3 {
		t.Fatalf("unexpected progress after update: %+v", got1)
	}

	// Complete job1 as succeeded.
	rows, err = wq.CompleteJobRun(ctx, sqlcgen.CompleteJobRunParams{
		Status:          "succeeded",
		ResultJson:      `{"kanjiCreated":10}`,
		ErrorMessage:    "",
		ProgressStage:   "done",
		ProgressCurrent: 3,
		ProgressTotal:   3,
		ID:              job1.ID,
	})
	if err != nil || rows != 1 {
		t.Fatalf("CompleteJobRun = (%d, %v), want (1, nil)", rows, err)
	}

	// Updating progress or re-completing a finished job returns 0 rows.
	rows, err = wq.UpdateJobProgress(ctx, sqlcgen.UpdateJobProgressParams{
		ProgressStage:   "late",
		ProgressCurrent: 1,
		ProgressTotal:   3,
		ID:              job1.ID,
	})
	if err != nil || rows != 0 {
		t.Fatalf("UpdateJobProgress on finished job = (%d, %v), want (0, nil)", rows, err)
	}
	rows, err = wq.CompleteJobRun(ctx, sqlcgen.CompleteJobRunParams{
		Status:     "failed",
		ResultJson: "{}",
		ID:         job1.ID,
	})
	if err != nil || rows != 0 {
		t.Fatalf("CompleteJobRun on finished job = (%d, %v), want (0, nil)", rows, err)
	}

	got1Done, err := rq.GetJobRunByPublicID(ctx, job1.PublicID)
	if err != nil {
		t.Fatalf("GetJobRunByPublicID(done): %v", err)
	}
	if got1Done.Status != "succeeded" || !got1Done.FinishedAt.Valid || got1Done.FinishedAt.Int64 <= 0 {
		t.Fatalf("unexpected completed job1: %+v", got1Done)
	}

	// Now that job1 is finished, a new running lexicon.sync job is allowed.
	job2, err := wq.CreateJobRun(ctx, sqlcgen.CreateJobRunParams{
		PublicID:   "job_sync_02",
		JobType:    "lexicon.sync",
		Trigger:    "startup",
		Status:     "running",
		ParamsJson: "{}",
	})
	if err != nil {
		t.Fatalf("CreateJobRun(job2 after completion): %v", err)
	}

	// UpdateJobProgressByPublicID and CompleteJobRunByPublicID work cleanly for pkg/jobs.
	job3, err := wq.CreateJobRun(ctx, sqlcgen.CreateJobRunParams{
		PublicID:   "job_pub_03",
		JobType:    "lexicon.export",
		Trigger:    "cli",
		Status:     "running",
		ParamsJson: "{}",
	})
	if err != nil {
		t.Fatalf("CreateJobRun(job3): %v", err)
	}
	rows, err = wq.UpdateJobProgressByPublicID(ctx, sqlcgen.UpdateJobProgressByPublicIDParams{
		ProgressStage:   "writing",
		ProgressCurrent: 5,
		ProgressTotal:   10,
		PublicID:        job3.PublicID,
	})
	if err != nil || rows != 1 {
		t.Fatalf("UpdateJobProgressByPublicID = (%d, %v), want (1, nil)", rows, err)
	}
	rows, err = wq.CompleteJobRunByPublicID(ctx, sqlcgen.CompleteJobRunByPublicIDParams{
		Status:          "canceled",
		ResultJson:      "{}",
		ErrorMessage:    "canceled by user",
		ProgressStage:   "writing",
		ProgressCurrent: 5,
		ProgressTotal:   10,
		PublicID:        job3.PublicID,
	})
	if err != nil || rows != 1 {
		t.Fatalf("CompleteJobRunByPublicID = (%d, %v), want (1, nil)", rows, err)
	}
	got3, err := rq.GetJobRunByPublicID(ctx, job3.PublicID)
	if err != nil || got3.Status != "canceled" || !got3.FinishedAt.Valid {
		t.Fatalf("GetJobRunByPublicID(job3) = (%+v, %v), want canceled with finished_at", got3, err)
	}

	// ListAllJobRuns and CountAllJobRuns filtering with nullable parameters.
	totalAll, err := rq.CountAllJobRuns(ctx, sqlcgen.CountAllJobRunsParams{})
	if err != nil || totalAll != 4 {
		t.Fatalf("CountAllJobRuns(all) = (%d, %v), want 4", totalAll, err)
	}
	totalSyncRunning, err := rq.CountAllJobRuns(ctx, sqlcgen.CountAllJobRunsParams{
		JobType: sql.NullString{String: "lexicon.sync", Valid: true},
		Status:  sql.NullString{String: "running", Valid: true},
	})
	if err != nil || totalSyncRunning != 1 {
		t.Fatalf("CountAllJobRuns(sync, running) = (%d, %v), want 1", totalSyncRunning, err)
	}
	listedSync, err := rq.ListAllJobRuns(ctx, sqlcgen.ListAllJobRunsParams{
		JobType: sql.NullString{String: "lexicon.sync", Valid: true},
		Limit:   10,
	})
	if err != nil || len(listedSync) != 2 || listedSync[0].PublicID != "job_sync_02" || listedSync[1].PublicID != "job_sync_01" {
		t.Fatalf("ListAllJobRuns(lexicon.sync) = (%+v, %v), want [job_sync_02, job_sync_01]", listedSync, err)
	}

	// Stale recovery fails both running jobs (jobOther and job2) and leaves job1 untouched.
	recovered, err := wq.FailStaleRunningJobRuns(ctx, "server restarted while job was running")
	if err != nil || recovered != 2 {
		t.Fatalf("FailStaleRunningJobRuns = (%d, %v), want (2, nil)", recovered, err)
	}
	for _, id := range []string{jobOther.PublicID, job2.PublicID} {
		got, err := rq.GetJobRunByPublicID(ctx, id)
		if err != nil {
			t.Fatalf("GetJobRunByPublicID(%s): %v", id, err)
		}
		if got.Status != "failed" || got.ErrorMessage != "server restarted while job was running" || !got.FinishedAt.Valid {
			t.Fatalf("stale job %s = %+v, want failed with finished_at", id, got)
		}
	}
	got1AfterRecovery, err := rq.GetJobRunByPublicID(ctx, job1.PublicID)
	if err != nil || got1AfterRecovery.Status != "succeeded" {
		t.Fatalf("job1 after stale recovery = (%+v, %v), want succeeded", got1AfterRecovery, err)
	}

	// CHECK & STRICT constraints on job_runs.
	if _, err := wq.CreateJobRun(ctx, sqlcgen.CreateJobRunParams{
		PublicID:   "job_bad_trigger",
		JobType:    "lexicon.sync",
		Trigger:    "manual",
		Status:     "running",
		ParamsJson: "{}",
	}); !IsCheckViolation(err) {
		t.Fatalf("invalid trigger err = %v, want IsCheckViolation", err)
	}
	if _, err := wq.CreateJobRun(ctx, sqlcgen.CreateJobRunParams{
		PublicID:        "job_neg_progress",
		JobType:         "lexicon.sync",
		Trigger:         "cli",
		Status:          "running",
		ProgressCurrent: -1,
		ParamsJson:      "{}",
	}); !IsCheckViolation(err) {
		t.Fatalf("negative progress_current err = %v, want IsCheckViolation", err)
	}
}

func TestSyncSourcesUpsertAndList(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	database, _ := openTestDB(t)
	wq := database.WriteQueries()
	rq := database.ReadQueries()

	if err := wq.UpsertSyncSource(ctx, sqlcgen.UpsertSyncSourceParams{
		SourceKey:     "kradfile",
		SourceUrl:     "https://example.test/kradfile.gz",
		Etag:          `"etag-1"`,
		LastModified:  "Mon, 01 Jan 2024 00:00:00 GMT",
		ContentSha256: "sha-1",
	}); err != nil {
		t.Fatalf("UpsertSyncSource(kradfile insert): %v", err)
	}

	if err := wq.UpsertSyncSource(ctx, sqlcgen.UpsertSyncSourceParams{
		SourceKey:     "kanjidic2",
		SourceUrl:     "https://example.test/kanjidic2.xml.gz",
		Etag:          `"kd-1"`,
		LastModified:  "Tue, 02 Jan 2024 00:00:00 GMT",
		ContentSha256: "kd-sha-1",
	}); err != nil {
		t.Fatalf("UpsertSyncSource(kanjidic2): %v", err)
	}

	// Update existing kradfile row via ON CONFLICT.
	if err := wq.UpsertSyncSource(ctx, sqlcgen.UpsertSyncSourceParams{
		SourceKey:     "kradfile",
		SourceUrl:     "https://example.test/kradfile-v2.gz",
		Etag:          `"etag-2"`,
		LastModified:  "Wed, 03 Jan 2024 00:00:00 GMT",
		ContentSha256: "sha-2",
	}); err != nil {
		t.Fatalf("UpsertSyncSource(kradfile update): %v", err)
	}

	got, err := rq.GetSyncSource(ctx, "kradfile")
	if err != nil {
		t.Fatalf("GetSyncSource(kradfile): %v", err)
	}
	if got.SourceUrl != "https://example.test/kradfile-v2.gz" ||
		got.Etag != `"etag-2"` ||
		got.ContentSha256 != "sha-2" ||
		got.SyncedAt <= 0 {
		t.Fatalf("unexpected updated sync source: %+v", got)
	}

	if err := wq.UpsertSyncSource(ctx, sqlcgen.UpsertSyncSourceParams{
		SourceKey:     "jmdict",
		SourceUrl:     "https://example.test/JMdict.gz",
		ContentSha256: "jm-sha",
	}); err != nil {
		t.Fatalf("UpsertSyncSource(jmdict): %v", err)
	}

	overlayMeta := `{"name":"Course DE","holder":"Uni","license":"CC BY-SA 4.0","notice":"Attr"}`
	if err := wq.UpsertSyncSource(ctx, sqlcgen.UpsertSyncSourceParams{
		SourceKey:     "kanji_de_overlay",
		SourceUrl:     "kanji_glosses_de.json",
		ContentSha256: "ov-sha",
		MetadataJson:  overlayMeta,
	}); err != nil {
		t.Fatalf("UpsertSyncSource(kanji_de_overlay): %v", err)
	}

	gotOverlay, err := rq.GetSyncSource(ctx, "kanji_de_overlay")
	if err != nil {
		t.Fatalf("GetSyncSource(kanji_de_overlay): %v", err)
	}
	if gotOverlay.MetadataJson != overlayMeta {
		t.Fatalf("MetadataJson = %q, want %q", gotOverlay.MetadataJson, overlayMeta)
	}

	sources, err := rq.ListSyncSources(ctx)
	if err != nil {
		t.Fatalf("ListSyncSources: %v", err)
	}
	if len(sources) != 4 ||
		sources[0].SourceKey != "jmdict" ||
		sources[1].SourceKey != "kanji_de_overlay" ||
		sources[2].SourceKey != "kanjidic2" ||
		sources[3].SourceKey != "kradfile" {
		t.Fatalf("ListSyncSources = %+v, want [jmdict, kanji_de_overlay, kanjidic2, kradfile]", sources)
	}

	deletedRows, err := wq.DeleteSyncSource(ctx, "jmdict")
	if err != nil {
		t.Fatalf("DeleteSyncSource(jmdict): %v", err)
	}
	if deletedRows != 1 {
		t.Fatalf("DeleteSyncSource(jmdict) rows = %d, want 1", deletedRows)
	}
	if _, err := rq.GetSyncSource(ctx, "jmdict"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("GetSyncSource(jmdict) after delete err = %v, want sql.ErrNoRows", err)
	}

	if err := wq.UpsertSyncSource(ctx, sqlcgen.UpsertSyncSourceParams{
		SourceKey: "unknown_source",
	}); !IsCheckViolation(err) {
		t.Fatalf("invalid source_key err = %v, want IsCheckViolation", err)
	}
}

func TestLexiconSyncQueriesPreserveCuratedData(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	database, _ := openTestDB(t)
	wq := database.WriteQueries()
	rq := database.ReadQueries()

	// Seed a radical with curated mnemonic, and a kanji with curated composition_type,
	// phonetic component, and custom tag.
	rad := createRadicalFixture(t, wq, "rad_sync_01", "person",
		sql.NullString{String: "人", Valid: true},
		sql.NullInt64{Int64: 9, Valid: true},
		sql.NullInt64{}, 2, "ひと")
	if _, err := wq.UpsertRadicalTranslation(ctx, sqlcgen.UpsertRadicalTranslationParams{
		RadicalID: rad.ID,
		Locale:    "en",
		Name:      "Old Name",
		Mnemonic:  mustRichDoc(t, "Curated person mnemonic"),
	}); err != nil {
		t.Fatalf("UpsertRadicalTranslation: %v", err)
	}

	// UpsertRadicalTranslationName must update name while preserving existing mnemonic.
	if err := wq.UpsertRadicalTranslationName(ctx, sqlcgen.UpsertRadicalTranslationNameParams{
		RadicalID: rad.ID,
		Locale:    "en",
		Name:      "Person",
	}); err != nil {
		t.Fatalf("UpsertRadicalTranslationName(existing): %v", err)
	}
	// UpsertRadicalTranslationName for a new locale inserts with empty mnemonic.
	if err := wq.UpsertRadicalTranslationName(ctx, sqlcgen.UpsertRadicalTranslationNameParams{
		RadicalID: rad.ID,
		Locale:    "de",
		Name:      "Mensch",
	}); err != nil {
		t.Fatalf("UpsertRadicalTranslationName(new): %v", err)
	}
	// InsertRadicalTranslationIgnore must not overwrite existing translation.
	if err := wq.InsertRadicalTranslationIgnore(ctx, sqlcgen.InsertRadicalTranslationIgnoreParams{
		RadicalID: rad.ID,
		Locale:    "en",
		Name:      "Should Be Ignored",
	}); err != nil {
		t.Fatalf("InsertRadicalTranslationIgnore: %v", err)
	}

	translations, err := rq.ListRadicalTranslations(ctx, rad.ID)
	if err != nil || len(translations) != 2 {
		t.Fatalf("ListRadicalTranslations = (%+v, %v), want 2", translations, err)
	}
	if translations[0].Locale != "de" || translations[0].Name != "Mensch" || translations[0].Mnemonic != "" {
		t.Fatalf("unexpected de translation: %+v", translations[0])
	}
	if translations[1].Locale != "en" || translations[1].Name != "Person" || translations[1].Mnemonic != mustRichDoc(t, "Curated person mnemonic") {
		t.Fatalf("unexpected en translation (mnemonic lost?): %+v", translations[1])
	}

	// UpdateSyncedRadical updates metadata without touching slug or public_id.
	rows, err := wq.UpdateSyncedRadical(ctx, sqlcgen.UpdateSyncedRadicalParams{
		Character:    sql.NullString{String: "人", Valid: true},
		KangxiNumber: sql.NullInt64{Int64: 9, Valid: true},
		StrokeCount:  2,
		JapaneseName: "にんべん",
		ID:           rad.ID,
	})
	if err != nil || rows != 1 {
		t.Fatalf("UpdateSyncedRadical = (%d, %v), want (1, nil)", rows, err)
	}

	// InsertRadicalPositionIgnore + DeleteRadicalPositionsForSync.
	if err := wq.InsertRadicalPositionIgnore(ctx, sqlcgen.InsertRadicalPositionIgnoreParams{RadicalID: rad.ID, Position: "standalone"}); err != nil {
		t.Fatalf("InsertRadicalPositionIgnore(1): %v", err)
	}
	if err := wq.InsertRadicalPositionIgnore(ctx, sqlcgen.InsertRadicalPositionIgnoreParams{RadicalID: rad.ID, Position: "standalone"}); err != nil {
		t.Fatalf("InsertRadicalPositionIgnore(dup): %v", err)
	}
	delPos, err := wq.DeleteRadicalPositionsForSync(ctx, rad.ID)
	if err != nil || delPos != 1 {
		t.Fatalf("DeleteRadicalPositionsForSync = (%d, %v), want (1, nil)", delPos, err)
	}

	kPhonetic := createKanjiFixture(t, wq, "kan_sync_01", "木", 4, sql.NullInt64{}, sql.NullInt64{Int64: 5, Valid: true}, sql.NullInt64{Int64: 1, Valid: true}, sql.NullInt64{}, sql.NullString{String: "pictograph", Valid: true})
	kTarget := createKanjiFixture(t, wq, "kan_sync_02", "休", 6, sql.NullInt64{Int64: rad.ID, Valid: true}, sql.NullInt64{}, sql.NullInt64{}, sql.NullInt64{}, sql.NullString{String: "compound_ideograph", Valid: true})

	if err := wq.InsertRadicalOriginKanjiIgnore(ctx, sqlcgen.InsertRadicalOriginKanjiIgnoreParams{RadicalID: rad.ID, KanjiID: kTarget.ID}); err != nil {
		t.Fatalf("InsertRadicalOriginKanjiIgnore(1): %v", err)
	}
	if err := wq.InsertRadicalOriginKanjiIgnore(ctx, sqlcgen.InsertRadicalOriginKanjiIgnoreParams{RadicalID: rad.ID, KanjiID: kPhonetic.ID}); err != nil {
		t.Fatalf("InsertRadicalOriginKanjiIgnore(dup): %v", err)
	}

	// UpdateSyncedKanji preserves composition_type and public_id.
	rows, err = wq.UpdateSyncedKanji(ctx, sqlcgen.UpdateSyncedKanjiParams{
		StrokeCount:     6,
		KangxiRadicalID: sql.NullInt64{Int64: rad.ID, Valid: true},
		JlptLevel:       sql.NullInt64{Int64: 4, Valid: true},
		JoyoGrade:       sql.NullInt64{Int64: 1, Valid: true},
		FrequencyRank:   sql.NullInt64{Int64: 180, Valid: true},
		ID:              kTarget.ID,
	})
	if err != nil || rows != 1 {
		t.Fatalf("UpdateSyncedKanji = (%d, %v), want (1, nil)", rows, err)
	}
	updatedK, err := rq.GetKanjiByID(ctx, kTarget.ID)
	if err != nil {
		t.Fatalf("GetKanjiByID: %v", err)
	}
	if updatedK.CompositionType.String != "compound_ideograph" || updatedK.JlptLevel.Int64 != 4 || updatedK.PublicID != "kan_sync_02" {
		t.Fatalf("unexpected kanji after UpdateSyncedKanji: %+v", updatedK)
	}

	// InsertKanjiComponentIgnore + DeleteKanjiComponentsByRole('component') preserves phonetic/semantic components.
	if err := wq.InsertKanjiComponentIgnore(ctx, sqlcgen.InsertKanjiComponentIgnoreParams{KanjiID: kTarget.ID, ComponentID: kPhonetic.ID, Role: "phonetic", SortOrder: 0}); err != nil {
		t.Fatalf("InsertKanjiComponentIgnore(phonetic): %v", err)
	}
	if err := wq.InsertKanjiComponentIgnore(ctx, sqlcgen.InsertKanjiComponentIgnoreParams{KanjiID: kTarget.ID, ComponentID: rad.ID, Role: "component", SortOrder: 1}); err != nil {
		t.Fatalf("InsertKanjiComponentIgnore(component): %v", err)
	}
	if err := wq.InsertKanjiComponentIgnore(ctx, sqlcgen.InsertKanjiComponentIgnoreParams{KanjiID: kTarget.ID, ComponentID: rad.ID, Role: "component", SortOrder: 1}); err != nil {
		t.Fatalf("InsertKanjiComponentIgnore(dup): %v", err)
	}
	delComp, err := wq.DeleteKanjiComponentsByRole(ctx, sqlcgen.DeleteKanjiComponentsByRoleParams{KanjiID: kTarget.ID, Role: "component"})
	if err != nil || delComp != 1 {
		t.Fatalf("DeleteKanjiComponentsByRole = (%d, %v), want (1, nil)", delComp, err)
	}
	remainingComps, err := rq.ListKanjiComponentsResolved(ctx, kTarget.ID)
	if err != nil || len(remainingComps) != 1 || remainingComps[0].Role != "phonetic" {
		t.Fatalf("remaining components = (%+v, %v), want [phonetic]", remainingComps, err)
	}

	// Lookup & count helpers + entry tag ignore.
	if err := wq.InsertEntryTagIgnore(ctx, sqlcgen.InsertEntryTagIgnoreParams{EntryID: kTarget.ID, Key: "jinmeiyo", Value: ""}); err != nil {
		t.Fatalf("InsertEntryTagIgnore(1): %v", err)
	}
	if err := wq.InsertEntryTagIgnore(ctx, sqlcgen.InsertEntryTagIgnoreParams{EntryID: kTarget.ID, Key: "jinmeiyo", Value: ""}); err != nil {
		t.Fatalf("InsertEntryTagIgnore(dup): %v", err)
	}

	radSlugs, err := rq.ListAllRadicalSlugIDs(ctx)
	if err != nil || len(radSlugs) != 1 || radSlugs[0].Slug != "person" || radSlugs[0].PublicID != "rad_sync_01" {
		t.Fatalf("ListAllRadicalSlugIDs = (%+v, %v)", radSlugs, err)
	}
	kanjiChars, err := rq.ListAllKanjiCharIDs(ctx)
	if err != nil || len(kanjiChars) != 2 || kanjiChars[0].Character != "木" || kanjiChars[1].Character != "休" {
		t.Fatalf("ListAllKanjiCharIDs = (%+v, %v)", kanjiChars, err)
	}
	radTotal, err := rq.CountRadicalsTotal(ctx)
	if err != nil || radTotal != 1 {
		t.Fatalf("CountRadicalsTotal = (%d, %v), want 1", radTotal, err)
	}
	kanjiTotal, err := rq.CountKanjiTotal(ctx)
	if err != nil || kanjiTotal != 2 {
		t.Fatalf("CountKanjiTotal = (%d, %v), want 2", kanjiTotal, err)
	}

	// Kanji readings & meanings ignore/delete helpers.
	if err := wq.InsertKanjiReadingIgnore(ctx, sqlcgen.InsertKanjiReadingIgnoreParams{KanjiID: kTarget.ID, ReadingType: "on", Reading: "キュウ", IsPrimary: 1, IsJoyo: 1, SortOrder: 0}); err != nil {
		t.Fatalf("InsertKanjiReadingIgnore(1): %v", err)
	}
	if err := wq.InsertKanjiReadingIgnore(ctx, sqlcgen.InsertKanjiReadingIgnoreParams{KanjiID: kTarget.ID, ReadingType: "on", Reading: "キュウ", IsPrimary: 1, IsJoyo: 1, SortOrder: 0}); err != nil {
		t.Fatalf("InsertKanjiReadingIgnore(dup): %v", err)
	}
	if delR, err := wq.DeleteKanjiReadingsForSync(ctx, kTarget.ID); err != nil || delR != 1 {
		t.Fatalf("DeleteKanjiReadingsForSync = (%d, %v), want (1, nil)", delR, err)
	}

	if err := wq.InsertKanjiMeaningIgnore(ctx, sqlcgen.InsertKanjiMeaningIgnoreParams{KanjiID: kTarget.ID, Locale: "en", Meaning: "rest", IsPrimary: 1, SortOrder: 0}); err != nil {
		t.Fatalf("InsertKanjiMeaningIgnore(en): %v", err)
	}
	if err := wq.InsertKanjiMeaningIgnore(ctx, sqlcgen.InsertKanjiMeaningIgnoreParams{KanjiID: kTarget.ID, Locale: "de", Meaning: "Ruhe", IsPrimary: 1, SortOrder: 0}); err != nil {
		t.Fatalf("InsertKanjiMeaningIgnore(de): %v", err)
	}
	if err := wq.InsertKanjiMeaningIgnore(ctx, sqlcgen.InsertKanjiMeaningIgnoreParams{KanjiID: kTarget.ID, Locale: "en", Meaning: "rest", IsPrimary: 1, SortOrder: 0}); err != nil {
		t.Fatalf("InsertKanjiMeaningIgnore(dup): %v", err)
	}
	if delM, err := wq.DeleteKanjiMeaningsByLocaleForSync(ctx, sqlcgen.DeleteKanjiMeaningsByLocaleForSyncParams{KanjiID: kTarget.ID, Locale: "en"}); err != nil || delM != 1 {
		t.Fatalf("DeleteKanjiMeaningsByLocaleForSync(en) = (%d, %v), want (1, nil)", delM, err)
	}
	meaningsLeft, err := rq.ListKanjiMeanings(ctx, kTarget.ID)
	if err != nil || len(meaningsLeft) != 1 || meaningsLeft[0].Locale != "de" {
		t.Fatalf("ListKanjiMeanings = (%+v, %v), want only [de]", meaningsLeft, err)
	}
}

func TestMigration00010KanjiStrokeOrderUpDownRoundTrip(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	dbPath := filepath.Join(t.TempDir(), "migrate00010.db")
	database, err := Open(ctx, dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() {
		_ = database.Close()
	})

	subFS, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		t.Fatalf("fs.Sub: %v", err)
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, database.writer, subFS)
	if err != nil {
		t.Fatalf("goose.NewProvider: %v", err)
	}

	// Migrate up to 00009 first and seed pre-00010 data.
	if _, err := provider.UpTo(ctx, 9); err != nil {
		t.Fatalf("provider.UpTo(9): %v", err)
	}

	wq := database.WriteQueries()
	rq := database.ReadQueries()

	if err := wq.UpsertSyncSource(ctx, sqlcgen.UpsertSyncSourceParams{
		SourceKey:     "kanjidic2",
		SourceUrl:     "https://example.test/kanjidic2.xml.gz",
		Etag:          `"kd1"`,
		ContentSha256: "kdsha",
	}); err != nil {
		t.Fatalf("UpsertSyncSource(kanjidic2): %v", err)
	}
	if err := wq.UpsertSyncSource(ctx, sqlcgen.UpsertSyncSourceParams{
		SourceKey:     "jmdict",
		SourceUrl:     "https://example.test/JMdict.gz",
		ContentSha256: "jmsha",
	}); err != nil {
		t.Fatalf("UpsertSyncSource(jmdict): %v", err)
	}

	kanjiA := createKanjiFixture(t, wq, "kan_mig10_01", "木", 4, sql.NullInt64{}, sql.NullInt64{Int64: 5, Valid: true}, sql.NullInt64{Int64: 1, Valid: true}, sql.NullInt64{}, sql.NullString{})
	kanjiB := createKanjiFixture(t, wq, "kan_mig10_02", "休", 6, sql.NullInt64{}, sql.NullInt64{Int64: 4, Valid: true}, sql.NullInt64{Int64: 1, Valid: true}, sql.NullInt64{}, sql.NullString{})

	// Migrate up to 00010.
	if _, err := provider.UpTo(ctx, 10); err != nil {
		t.Fatalf("provider.UpTo(10): %v", err)
	}
	assertZeroForeignKeyViolations(ctx, t, database.writer)

	// Verify existing sync sources and kanji survived intact.
	sources, err := rq.ListSyncSources(ctx)
	if err != nil || len(sources) != 2 {
		t.Fatalf("ListSyncSources after UpTo(10) = (%+v, %v), want 2", sources, err)
	}

	// Verify 'kanjivg' sync source is now accepted.
	if err := wq.UpsertSyncSource(ctx, sqlcgen.UpsertSyncSourceParams{
		SourceKey:     "kanjivg",
		SourceUrl:     "https://example.test/kanjivg-main.zip",
		Etag:          `"kvg1"`,
		ContentSha256: "kvgsha",
	}); err != nil {
		t.Fatalf("UpsertSyncSource(kanjivg): %v", err)
	}

	// Verify kanji_strokes insert, duplicate ignore, ordering, and CHECK constraints.
	if err := wq.InsertKanjiStrokeIgnore(ctx, sqlcgen.InsertKanjiStrokeIgnoreParams{
		KanjiID:     kanjiA.ID,
		StrokeIndex: 1,
		SvgPath:     "M19.75,38.11c2.5,0.64,5.38,0.55,8,0.29c13.38-1.28,34.75-3.4,50.88-4.16c2.65-0.13,5.25,0.01,7.87,0.52",
	}); err != nil {
		t.Fatalf("InsertKanjiStrokeIgnore(1): %v", err)
	}
	if err := wq.InsertKanjiStrokeIgnore(ctx, sqlcgen.InsertKanjiStrokeIgnoreParams{
		KanjiID:     kanjiA.ID,
		StrokeIndex: 1,
		SvgPath:     "M0,0",
	}); err != nil {
		t.Fatalf("InsertKanjiStrokeIgnore(dup): %v", err)
	}
	if err := wq.InsertKanjiStrokeIgnore(ctx, sqlcgen.InsertKanjiStrokeIgnoreParams{
		KanjiID:     kanjiA.ID,
		StrokeIndex: 2,
		SvgPath:     "M52.5,11.5c1.12,1.12,1.75,2.75,1.75,4.75c0,6.64,0,52.87,0,73.25",
	}); err != nil {
		t.Fatalf("InsertKanjiStrokeIgnore(2): %v", err)
	}
	if err := wq.InsertKanjiStrokeIgnore(ctx, sqlcgen.InsertKanjiStrokeIgnoreParams{
		KanjiID:     kanjiB.ID,
		StrokeIndex: 1,
		SvgPath:     "M32.5,16.5c0.24,2.1-0.07,4.85-0.83,6.65c-4.88,11.46-11.06,22.2-22.23,36.14",
	}); err != nil {
		t.Fatalf("InsertKanjiStrokeIgnore(kanjiB): %v", err)
	}

	strokesA, err := rq.ListKanjiStrokes(ctx, kanjiA.ID)
	if err != nil || len(strokesA) != 2 || strokesA[0].StrokeIndex != 1 || strokesA[1].StrokeIndex != 2 {
		t.Fatalf("ListKanjiStrokes(kanjiA) = (%+v, %v), want 2 ordered strokes", strokesA, err)
	}
	if strokesA[0].SvgPath == "M0,0" {
		t.Fatalf("InsertKanjiStrokeIgnore overwrote existing stroke 1")
	}

	// CHECK (stroke_index BETWEEN 1 AND 64) allows 64 and rejects 0 and 65.
	if err := wq.InsertKanjiStrokeIgnore(ctx, sqlcgen.InsertKanjiStrokeIgnoreParams{
		KanjiID:     kanjiA.ID,
		StrokeIndex: 64,
		SvgPath:     "M10,10L20,20",
	}); err != nil {
		t.Fatalf("InsertKanjiStrokeIgnore(64): %v", err)
	}
	for _, invalidIdx := range []int64{0, 65} {
		_, err := database.writer.ExecContext(ctx,
			"INSERT INTO kanji_strokes (kanji_id, stroke_index, svg_path) VALUES (?, ?, ?)",
			kanjiA.ID, invalidIdx, "M10,10L20,20",
		)
		if !IsCheckViolation(err) {
			t.Fatalf("stroke_index=%d err = %v, want IsCheckViolation", invalidIdx, err)
		}
	}

	// CHECK (length(trim(svg_path)) > 0 AND svg_path = trim(svg_path)) rejects blank/untrimmed svg_path.
	for _, badPath := range []string{"", "   ", " M10,10", "M10,10 "} {
		_, err := database.writer.ExecContext(ctx,
			"INSERT INTO kanji_strokes (kanji_id, stroke_index, svg_path) VALUES (?, ?, ?)",
			kanjiA.ID, 3, badPath,
		)
		if !IsCheckViolation(err) {
			t.Fatalf("svg_path=%q err = %v, want IsCheckViolation", badPath, err)
		}
	}

	// ON DELETE CASCADE removes kanji_strokes when parent kanji / lexicon_entry is deleted.
	if _, err := database.writer.ExecContext(ctx, "DELETE FROM lexicon_entries WHERE id = ?", kanjiB.ID); err != nil {
		t.Fatalf("delete kanjiB lexicon_entry: %v", err)
	}
	strokesB, err := rq.ListKanjiStrokes(ctx, kanjiB.ID)
	if err != nil || len(strokesB) != 0 {
		t.Fatalf("expected cascade delete of kanjiB strokes, got (%+v, %v)", strokesB, err)
	}
	assertZeroForeignKeyViolations(ctx, t, database.writer)

	// DeleteKanjiStrokesForSync removes strokes for a single kanji cleanly, then re-seed kanjiA
	// so DownTo(9) runs on a populated kanji_strokes table.
	delRows, err := wq.DeleteKanjiStrokesForSync(ctx, kanjiA.ID)
	if err != nil || delRows != 3 {
		t.Fatalf("DeleteKanjiStrokesForSync = (%d, %v), want (3, nil)", delRows, err)
	}
	if err := wq.InsertKanjiStrokeIgnore(ctx, sqlcgen.InsertKanjiStrokeIgnoreParams{
		KanjiID:     kanjiA.ID,
		StrokeIndex: 1,
		SvgPath:     "M19.75,38.11L86.5,34.76",
	}); err != nil {
		t.Fatalf("re-seed kanjiA stroke before DownTo(9): %v", err)
	}

	// DownTo(9) drops populated kanji_strokes and filters out 'kanjivg' while preserving prior sync sources and kanji.
	if _, err := provider.DownTo(ctx, 9); err != nil {
		t.Fatalf("provider.DownTo(9): %v", err)
	}
	assertZeroForeignKeyViolations(ctx, t, database.writer)

	var strokeTableCount int
	if err := database.writer.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'kanji_strokes'",
	).Scan(&strokeTableCount); err != nil {
		t.Fatalf("check kanji_strokes dropped: %v", err)
	}
	if strokeTableCount != 0 {
		t.Fatalf("kanji_strokes still exists after DownTo(9)")
	}

	sourcesDown, err := rq.ListSyncSources(ctx)
	if err != nil || len(sourcesDown) != 2 ||
		sourcesDown[0].SourceKey != "jmdict" || sourcesDown[0].ContentSha256 != "jmsha" ||
		sourcesDown[1].SourceKey != "kanjidic2" || sourcesDown[1].Etag != `"kd1"` || sourcesDown[1].ContentSha256 != "kdsha" {
		t.Fatalf("unexpected sync sources after DownTo(9): (%+v, %v)", sourcesDown, err)
	}
	kanjiADown, err := rq.GetKanjiByID(ctx, kanjiA.ID)
	if err != nil || kanjiADown.Character != "木" {
		t.Fatalf("kanjiA did not survive DownTo(9): (%+v, %v)", kanjiADown, err)
	}
	if err := wq.UpsertSyncSource(ctx, sqlcgen.UpsertSyncSourceParams{SourceKey: "kanjivg"}); !IsCheckViolation(err) {
		t.Fatalf("expected v9 CHECK violation for kanjivg, got %v", err)
	}

	// Re-apply Up() to 10 cleanly and verify pre-existing rows + new kanji_strokes/DeleteAllKanjiStrokesForSync.
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("provider.Up() after DownTo(9): %v", err)
	}
	assertZeroForeignKeyViolations(ctx, t, database.writer)

	sourcesUp, err := rq.ListSyncSources(ctx)
	if err != nil || len(sourcesUp) != 2 {
		t.Fatalf("expected 2 preserved sync sources after Up(), got (%+v, %v)", sourcesUp, err)
	}
	if err := wq.InsertKanjiStrokeIgnore(ctx, sqlcgen.InsertKanjiStrokeIgnoreParams{
		KanjiID:     kanjiA.ID,
		StrokeIndex: 1,
		SvgPath:     "M19.75,38.11L86.5,34.76",
	}); err != nil {
		t.Fatalf("insert kanji_strokes after Up(): %v", err)
	}
	if delAll, err := wq.DeleteAllKanjiStrokesForSync(ctx); err != nil || delAll != 1 {
		t.Fatalf("DeleteAllKanjiStrokesForSync = (%d, %v), want (1, nil)", delAll, err)
	}
}
