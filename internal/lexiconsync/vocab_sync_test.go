package lexiconsync

import (
	"context"
	"database/sql"
	"maps"
	"path/filepath"
	"testing"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/jobs"
	pkgjobs "github.com/vulpeculaconst/momiji/pkg/jobs"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
)

type vocabMapLoader struct {
	sources map[string]FetchedSource
}

func (l *vocabMapLoader) Load(_ context.Context, _ SourceConfig, _ map[string]CachedSource, _ bool) (map[string]FetchedSource, error) {
	return maps.Clone(l.sources), nil
}

func TestVocabSyncIntegrationScopeAndMergePreservation(t *testing.T) {
	ctx := t.Context()
	database, err := db.Open(ctx, filepath.Join(t.TempDir(), "vocab_sync.db"))
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := database.Migrate(ctx); err != nil {
		t.Fatalf("db.Migrate: %v", err)
	}

	runner := pkgjobs.NewRunner(jobs.NewSQLiteStore(database), publicid.New, nil)
	t.Cleanup(func() { _ = runner.Shutdown(ctx) })

	jmdictPayload := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE JMdict [
<!ENTITY n "noun">
<!ENTITY v1 "Ichidan verb">
]>
<JMdict>
<entry>
  <ent_seq>1358280</ent_seq>
  <k_ele><keb>食べる</keb><ke_pri>ichi1</ke_pri></k_ele>
  <r_ele><reb>たべる</reb><re_pri>ichi1</re_pri></r_ele>
  <sense><pos>&v1;</pos><gloss>to eat</gloss><gloss xml:lang="ger">essen</gloss></sense>
</entry>
<entry>
  <ent_seq>9990001</ent_seq>
  <k_ele><keb>稀語</keb></k_ele>
  <r_ele><reb>まれご</reb></r_ele>
  <sense><pos>&n;</pos><gloss>rare word</gloss></sense>
</entry>
</JMdict>`)

	kanjiPayload := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<kanjidic2>
  <character>
    <literal>食</literal>
    <misc><grade>2</grade><stroke_count>9</stroke_count></misc>
    <reading_meaning>
      <rmgroup>
        <reading r_type="ja_on">ショク</reading>
        <reading r_type="ja_kun">た.べる</reading>
        <meaning>eat</meaning>
      </rmgroup>
    </reading_meaning>
  </character>
</kanjidic2>`)

	loader := &vocabMapLoader{
		sources: map[string]FetchedSource{
			SourceKeyKanjidic2: {Key: SourceKeyKanjidic2, URL: "https://example/k.gz", SHA256: "k1", Data: kanjiPayload},
			SourceKeyKradfile:  {Key: SourceKeyKradfile, URL: "https://example/kr.gz", SHA256: "kr1", Data: []byte("食 : 食\n")},
			SourceKeyJMdict:    {Key: SourceKeyJMdict, URL: "https://example/jm.gz", SHA256: "jm1", Data: jmdictPayload},
		},
	}

	svc := NewService(database, runner, SourceConfig{SourceDir: ""}, loader, nil)

	// 1. Common scope imports 1 vocab (食べる) and links 食 via vocab_kanji.
	if _, err := svc.RunSync(ctx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{
		Scope:      ScopeJoyo,
		VocabScope: VocabScopeCommon,
		MergeMode:  MergeModeMerge,
	}); err != nil {
		t.Fatalf("RunSync(common): %v", err)
	}
	rq := database.ReadQueries()
	count, err := rq.CountVocabTotal(ctx)
	if err != nil || count != 1 {
		t.Fatalf("vocab count after common = (%d, %v), want 1", count, err)
	}

	// Verify curator vocab_translations + jlpt_level survive re-sync in merge mode.
	srcs, err := rq.ListEntrySourcesByExternalIDs(ctx, sqlcgen.ListEntrySourcesByExternalIDsParams{
		SourceKey:   "jmdict",
		ExternalIds: []string{"1358280"},
	})
	if err != nil || len(srcs) != 1 {
		t.Fatalf("ListEntrySourcesByExternalIDs = (%+v, %v)", srcs, err)
	}
	vocabID := srcs[0].EntryID
	if err := database.WriteQueries().UpsertVocabTranslation(ctx, sqlcgen.UpsertVocabTranslationParams{
		VocabID: vocabID, Locale: "en", MeaningMnemonic: "custom mnemonic",
	}); err != nil {
		t.Fatalf("UpsertVocabTranslation: %v", err)
	}
	if _, err := database.WriteQueries().UpdateVocab(ctx, sqlcgen.UpdateVocabParams{
		ID: vocabID, DisplayForm: "食べる", PrimaryReading: "たべる", IsCommon: 1, FrequencySortKey: 25000,
		JlptLevel: sql.NullInt64{Int64: 5, Valid: true},
	}); err != nil {
		t.Fatalf("UpdateVocab(jlpt): %v", err)
	}

	// 2. Repeat common sync skips unchanged.
	run2, err := svc.RunSync(ctx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{
		Scope:      ScopeJoyo,
		VocabScope: VocabScopeCommon,
		MergeMode:  MergeModeMerge,
	})
	if err != nil {
		t.Fatalf("RunSync(common repeat): %v", err)
	}
	if run2.ResultJSON != `{"radicalsCreated":0,"radicalsUpdated":0,"kanjiCreated":0,"kanjiUpdated":0,"componentsLinked":0,"germanMeaningsLinked":0,"kanjiStrokesLinked":0,"vocabCreated":0,"vocabUpdated":0,"vocabKanjiLinked":0,"vocabFuriganaAligned":0,"vocabFuriganaHeuristic":0,"skippedUnchanged":true}` {
		t.Fatalf("expected skippedUnchanged, got %s", run2.ResultJSON)
	}

	// 3. Upgrade common -> all invalidates skip check even with identical SHA256.
	if _, err := svc.RunSync(ctx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{
		Scope:      ScopeJoyo,
		VocabScope: VocabScopeAll,
		MergeMode:  MergeModeMerge,
	}); err != nil {
		t.Fatalf("RunSync(all): %v", err)
	}
	count, err = rq.CountVocabTotal(ctx)
	if err != nil || count != 2 {
		t.Fatalf("vocab count after all = (%d, %v), want 2", count, err)
	}

	// Verify curator mnemonic & JLPT survived merge re-sync.
	trRows, err := rq.ListVocabTranslationsByVocabIDs(ctx, []int64{vocabID})
	if err != nil || len(trRows) != 1 || trRows[0].MeaningMnemonic != "custom mnemonic" {
		t.Fatalf("expected curator mnemonic preserved, got %+v (err=%v)", trRows, err)
	}
	vRow, err := rq.GetVocabByPublicID(ctx, srcs[0].PublicID)
	if err != nil || !vRow.JlptLevel.Valid || vRow.JlptLevel.Int64 != 5 {
		t.Fatalf("expected jlpt_level=5 preserved, got %+v (err=%v)", vRow, err)
	}

	// Verify vocab_kanji linked 食.
	kLinks, err := rq.ListVocabKanjiResolvedByVocabIDs(ctx, sqlcgen.ListVocabKanjiResolvedByVocabIDsParams{
		Locale:   "en",
		VocabIds: []int64{vocabID},
	})
	if err != nil || len(kLinks) != 1 || kLinks[0].Character != "食" || kLinks[0].InPrimaryForm != 1 {
		t.Fatalf("expected 食 linked in primary form, got %+v (err=%v)", kLinks, err)
	}

	// 4. Verify downgrade all -> common does NOT delete out-of-scope vocab.
	if _, err := svc.RunSync(ctx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{
		Scope:      ScopeJoyo,
		VocabScope: VocabScopeCommon,
		MergeMode:  MergeModeOverwrite,
		Force:      true,
	}); err != nil {
		t.Fatalf("RunSync(downgrade overwrite): %v", err)
	}
	count, err = rq.CountVocabTotal(ctx)
	if err != nil || count != 2 {
		t.Fatalf("vocab count after downgrade overwrite = (%d, %v), want 2 (no deletion)", count, err)
	}
}
