package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
)

func TestRunSyncSubcommand(t *testing.T) {
	ctx := t.Context()
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "momiji.db")
	srcDir := filepath.Join(tmpDir, "sources")
	if err := os.MkdirAll(srcDir, 0o750); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}

	const kanjidicXML = `<?xml version="1.0" encoding="UTF-8"?>
<kanjidic2>
  <character>
    <literal>休</literal>
    <radical><rad_value rad_type="classical">9</rad_value></radical>
    <misc>
      <grade>1</grade>
      <stroke_count>6</stroke_count>
      <freq>180</freq>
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
</kanjidic2>`
	const kradfileData = "# synthetic kradfile\n休 : 化 木\n"

	if err := os.WriteFile(filepath.Join(srcDir, "kanjidic2.xml"), []byte(kanjidicXML), 0o600); err != nil {
		t.Fatalf("WriteFile(kanjidic2.xml): %v", err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "kradfile"), []byte(kradfileData), 0o600); err != nil {
		t.Fatalf("WriteFile(kradfile): %v", err)
	}

	if err := run(ctx, []string{
		"sync",
		"-db", dbPath,
		"-source-dir", srcDir,
		"-scope", "joyo",
		"-mode", "merge",
	}); err != nil {
		t.Fatalf("run(sync): %v", err)
	}

	database, err := db.Open(ctx, dbPath)
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	defer database.Close()

	rq := database.ReadQueries()
	kanjiTotal, err := rq.CountKanjiTotal(ctx)
	if err != nil || kanjiTotal != 1 {
		t.Fatalf("CountKanjiTotal = (%d, %v), want 1", kanjiTotal, err)
	}
	radTotal, err := rq.CountRadicalsTotal(ctx)
	if err != nil || radTotal < 214 {
		t.Fatalf("CountRadicalsTotal = (%d, %v), want >= 214", radTotal, err)
	}
	runs, err := rq.ListJobRuns(ctx, sqlcgen.ListJobRunsParams{Limit: 10})
	if err != nil || len(runs) != 1 || runs[0].Status != "succeeded" || runs[0].Trigger != "cli" {
		t.Fatalf("ListJobRuns = (%+v, %v), want 1 succeeded cli run", runs, err)
	}
}
