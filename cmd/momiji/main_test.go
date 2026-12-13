package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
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
	runs, err := rq.ListAllJobRuns(ctx, sqlcgen.ListAllJobRunsParams{Limit: 10})
	if err != nil || len(runs) != 1 || runs[0].Status != "succeeded" || runs[0].Trigger != "cli" {
		t.Fatalf("ListAllJobRuns = (%+v, %v), want 1 succeeded cli run", runs, err)
	}
}

func TestRunUserCLISubcommands(t *testing.T) {
	ctx := t.Context()
	dbPath := filepath.Join(t.TempDir(), "cli_users.db")

	var out, errBuf bytes.Buffer
	// Create admin via --password-stdin (preserves space, trims single trailing newline).
	err := runUserCLIWithIO(ctx, []string{
		"create",
		"--db", dbPath,
		"--username", "cliadmin",
		"--email", "cliadmin@example.org",
		"--role", "admin",
		"--password-stdin",
	}, strings.NewReader("very-strong-cli-password\n"), &out, &errBuf)
	if err != nil {
		t.Fatalf("user create: %v (stderr=%s)", err, errBuf.String())
	}
	if !strings.Contains(out.String(), "Created user cliadmin") {
		t.Fatalf("unexpected create output: %s", out.String())
	}

	// Create user with generated reset link + custom TTL.
	out.Reset()
	err = runUserCLIWithIO(ctx, []string{
		"create",
		"--db", dbPath,
		"--username", "clilearner",
		"--role", "user",
		"--generate-reset-link",
		"--ttl", "15m",
		"--public-base-url", "https://momiji.example.org",
	}, strings.NewReader(""), &out, &errBuf)
	if err != nil {
		t.Fatalf("user create reset-link: %v", err)
	}
	if !strings.Contains(out.String(), "https://momiji.example.org/reset-password#") {
		t.Fatalf("expected formatted reset URL, got: %s", out.String())
	}

	// List JSON format uses camelCase {items, total}.
	out.Reset()
	if err := runUserCLIWithIO(ctx, []string{"list", "--db", dbPath, "--format", "json"}, strings.NewReader(""), &out, &errBuf); err != nil {
		t.Fatalf("user list: %v", err)
	}
	if !strings.Contains(out.String(), `"cliadmin"`) || !strings.Contains(out.String(), `"clilearner"`) ||
		!strings.Contains(out.String(), `"items"`) || !strings.Contains(out.String(), `"total"`) {
		t.Fatalf("user list json missing expected fields/users: %s", out.String())
	}

	// set-role, disable, enable, force-password-change, revoke-sessions, reset-link, invite create.
	for _, args := range [][]string{
		{"set-role", "clilearner", "--db", dbPath, "--role", "curator"},
		{"disable", "clilearner", "--db", dbPath},
		{"enable", "clilearner", "--db", dbPath},
		{"force-password-change", "clilearner", "--db", dbPath},
		{"revoke-sessions", "clilearner", "--db", dbPath},
		{"reset-link", "clilearner", "--db", dbPath, "--ttl", "1d"},
		{"invite", "create", "--db", dbPath, "--role", "curator", "--max-uses", "2", "--ttl", "2w", "--note", "cli invite"},
	} {
		out.Reset()
		if err := runUserCLIWithIO(ctx, args, strings.NewReader(""), &out, &errBuf); err != nil {
			t.Fatalf("user %v failed: %v (stderr=%s)", args, err, errBuf.String())
		}
	}

	// set-password with --password-stdin updates password and revokes active sessions.
	out.Reset()
	if err := runUserCLIWithIO(ctx, []string{
		"set-password", "clilearner", "--db", dbPath, "--password-stdin", "--must-change-password",
	}, strings.NewReader("new-cli-strong-password-789\n"), &out, &errBuf); err != nil {
		t.Fatalf("user set-password: %v (stderr=%s)", err, errBuf.String())
	}
	if !strings.Contains(out.String(), "Updated password for clilearner") {
		t.Fatalf("unexpected set-password output: %s", out.String())
	}

	// invite create --help formats default TTL cleanly as 7d instead of 168h0m0s.
	out.Reset()
	errBuf.Reset()
	if err := runUserCLIWithIO(ctx, []string{"invite", "create", "--help"}, strings.NewReader(""), &out, &errBuf); err != nil {
		t.Fatalf("invite create --help: %v", err)
	}
	if !strings.Contains(errBuf.String(), "(default 7d)") {
		t.Fatalf("invite create --help stderr = %q, want (default 7d)", errBuf.String())
	}
}
