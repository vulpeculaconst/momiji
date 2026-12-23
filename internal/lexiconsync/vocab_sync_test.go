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
	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

func mustRichDoc(t *testing.T, plain string) string {
	t.Helper()
	doc, err := richtext.FromPlainText(plain, richtext.LimitsMnemonic)
	if err != nil {
		t.Fatalf("richtext.FromPlainText(%q): %v", plain, err)
	}
	return doc.MarshalCanonical()
}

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
	wantMnemonic := mustRichDoc(t, "custom mnemonic")
	if err := database.WriteQueries().UpsertVocabTranslation(ctx, sqlcgen.UpsertVocabTranslationParams{
		VocabID: vocabID, Locale: "en", MeaningMnemonic: wantMnemonic,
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
	if err != nil || len(trRows) != 1 || trRows[0].MeaningMnemonic != wantMnemonic {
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

func TestVocabSync_WaDokuPrecedenceAndJMdictFallback(t *testing.T) {
	ctx := t.Context()
	database, err := db.Open(ctx, filepath.Join(t.TempDir(), "vocab_wadoku.db"))
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := database.Migrate(ctx); err != nil {
		t.Fatalf("db.Migrate: %v", err)
	}

	runner := pkgjobs.NewRunner(jobs.NewSQLiteStore(database), publicid.New, nil)
	t.Cleanup(func() { _ = runner.Shutdown(ctx) })

	kanjiPayload := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<kanjidic2>
  <character>
    <literal>食</literal>
    <misc><grade>2</grade><stroke_count>9</stroke_count></misc>
    <reading_meaning><rmgroup><reading r_type="ja_kun">た.べる</reading><meaning>eat</meaning></rmgroup></reading_meaning>
  </character>
</kanjidic2>`)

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
  <sense><pos>&v1;</pos><gloss>to eat</gloss><gloss xml:lang="ger">JMdict-essen</gloss></sense>
</entry>
<entry>
  <ent_seq>2000001</ent_seq>
  <k_ele><keb>稀語</keb><ke_pri>ichi1</ke_pri></k_ele>
  <r_ele><reb>まれご</reb><re_pri>ichi1</re_pri></r_ele>
  <sense><pos>&n;</pos><gloss>rare word</gloss><gloss xml:lang="ger">seltenes Wort</gloss></sense>
</entry>
</JMdict>`)

	wadokuPayload := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<entries date="2026-07-05T13:00:01+02:00">
  <entry id="10" version="1.6" HE="true" xmlns="http://www.wadoku.de/xml/entry">
    <form><orth midashigo="true">食べる</orth><reading><hira>たべる</hira></reading></form>
    <gramGrp><doushi/></gramGrp>
    <sense><trans><tr>essen</tr></trans><trans><tr>speisen</tr></trans></sense>
    <sense><trans><tr>leben von</tr></trans></sense>
  </entry>
</entries>`)

	loader := &vocabMapLoader{
		sources: map[string]FetchedSource{
			SourceKeyKanjidic2: {Key: SourceKeyKanjidic2, URL: "https://example/k.gz", SHA256: "k1", Data: kanjiPayload},
			SourceKeyKradfile:  {Key: SourceKeyKradfile, URL: "https://example/kr.gz", SHA256: "kr1", Data: []byte("食 : 食\n")},
			SourceKeyJMdict:    {Key: SourceKeyJMdict, URL: "https://example/jm.gz", SHA256: "jm1", Data: jmdictPayload},
			SourceKeyWaDoku:    {Key: SourceKeyWaDoku, URL: "https://example/wd.xml", SHA256: "wd1", Data: wadokuPayload},
		},
	}

	svc := NewService(database, runner, SourceConfig{SourceDir: ""}, loader, nil)
	if _, err := svc.RunSync(ctx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{
		Scope:      ScopeJoyo,
		VocabScope: VocabScopeCommon,
		MergeMode:  MergeModeMerge,
	}); err != nil {
		t.Fatalf("RunSync with WaDoku: %v", err)
	}

	rq := database.ReadQueries()
	getDEGlosses := func(extID string) []string {
		t.Helper()
		srcs, err := rq.ListEntrySourcesByExternalIDs(ctx, sqlcgen.ListEntrySourcesByExternalIDsParams{
			SourceKey:   "jmdict",
			ExternalIds: []string{extID},
		})
		if err != nil || len(srcs) != 1 {
			t.Fatalf("ListEntrySourcesByExternalIDs(%s) = (%+v, %v)", extID, srcs, err)
		}
		glossRows, err := rq.ListVocabSenseGlossesByVocabIDs(ctx, []int64{srcs[0].EntryID})
		if err != nil {
			t.Fatalf("ListVocabSenseGlossesByVocabIDs(%s): %v", extID, err)
		}
		var out []string
		for _, g := range glossRows {
			if g.Locale == "de" {
				out = append(out, g.Gloss)
			}
		}
		return out
	}

	if got := getDEGlosses("1358280"); len(got) != 3 || got[0] != "essen" || got[1] != "speisen" || got[2] != "leben von" {
		t.Fatalf("食べる DE glosses with WaDoku = %v, want [essen speisen leben von]", got)
	}
	if got := getDEGlosses("2000001"); len(got) != 1 || got[0] != "seltenes Wort" {
		t.Fatalf("稀語 DE glosses (JMdict fallback) = %v, want [seltenes Wort]", got)
	}

	// Verify EN glosses were preserved alongside WaDoku DE senses.
	srcs, _ := rq.ListEntrySourcesByExternalIDs(ctx, sqlcgen.ListEntrySourcesByExternalIDsParams{
		SourceKey:   "jmdict",
		ExternalIds: []string{"1358280"},
	})
	glossRows, _ := rq.ListVocabSenseGlossesByVocabIDs(ctx, []int64{srcs[0].EntryID})
	var enGlosses []string
	for _, g := range glossRows {
		if g.Locale == "en" {
			enGlosses = append(enGlosses, g.Gloss)
		}
	}
	if len(enGlosses) != 1 || enGlosses[0] != "to eat" {
		t.Fatalf("食べる EN glosses = %v, want [to eat]", enGlosses)
	}

	// Disable WaDoku and re-sync -> falls back to JMdict DE gloss.
	delete(loader.sources, SourceKeyWaDoku)
	if _, err := svc.RunSync(ctx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{
		Scope:      ScopeJoyo,
		VocabScope: VocabScopeCommon,
		MergeMode:  MergeModeOverwrite,
	}); err != nil {
		t.Fatalf("RunSync without WaDoku: %v", err)
	}
	if got := getDEGlosses("1358280"); len(got) != 1 || got[0] != "JMdict-essen" {
		t.Fatalf("食べる DE glosses without WaDoku = %v, want [JMdict-essen]", got)
	}
}
