package db

import (
	"database/sql"
	"io/fs"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/pressly/goose/v3"

	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

func TestRichTextV1MigrationRoundTrip(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	database, err := Open(ctx, filepath.Join(t.TempDir(), "richtext_mig.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })

	subFS, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		t.Fatalf("fs.Sub: %v", err)
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, database.writer, subFS)
	if err != nil {
		t.Fatalf("goose.NewProvider: %v", err)
	}

	if _, err := provider.UpTo(ctx, 18); err != nil {
		t.Fatalf("provider.UpTo(18): %v", err)
	}

	execMust := func(query string, args ...any) {
		t.Helper()
		if _, err := database.writer.ExecContext(ctx, query, args...); err != nil {
			t.Fatalf("exec %q: %v", query, err)
		}
	}

	// Capture v00018 sqlite_master schema for comparison after DownTo(18) (triggers/indexes).
	captureSchema := func(label string) []string {
		t.Helper()
		rows, err := database.writer.QueryContext(ctx, `
			SELECT type, name, tbl_name, COALESCE(sql, '')
			FROM sqlite_master
			WHERE name NOT LIKE 'sqlite_%'
			  AND name != 'goose_db_version'
			ORDER BY type, name, tbl_name
		`)
		if err != nil {
			t.Fatalf("%s query sqlite_master: %v", label, err)
		}
		defer func() { _ = rows.Close() }()
		var out []string
		for rows.Next() {
			var typ, name, tbl, sqlText string
			if err := rows.Scan(&typ, &name, &tbl, &sqlText); err != nil {
				t.Fatalf("%s scan sqlite_master: %v", label, err)
			}
			// SQLite quotes table names in sqlite_master after ALTER TABLE ... RENAME TO.
			sqlText = strings.Replace(sqlText, `CREATE TABLE "`+name+`"`, `CREATE TABLE `+name, 1)
			sqlText = strings.Join(strings.Fields(sqlText), " ")
			out = append(out, typ+"|"+name+"|"+tbl+"|"+sqlText)
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("%s rows.Err: %v", label, err)
		}
		return out
	}
	schemaV18 := captureSchema("v18")

	execMust(`INSERT INTO users (id, public_id, username, username_norm, email, email_norm, display_name, global_role, password_hash) VALUES (1, 'usr_rt_1', 'rt_user', 'rt_user', 'rt@example.invalid', 'rt@example.invalid', 'RT User', 'admin', 'hash')`)
	execMust(`INSERT INTO lexicon_entries (id, public_id, kind) VALUES (1, 'rad_rt_1', 'radical'), (2, 'kan_rt_1', 'kanji'), (3, 'voc_rt_1', 'vocab'), (4, 'kan_rt_empty', 'kanji')`)
	execMust(`INSERT INTO radicals (id, slug, character, stroke_count, japanese_name) VALUES (1, 'rt-water', '氵', 3, 'さんずい')`)
	execMust(`INSERT INTO kanji (id, character, stroke_count) VALUES (2, '水', 4), (4, '一', 1)`)
	execMust(`INSERT INTO vocab (id, display_form, primary_reading) VALUES (3, '水曜日', 'すいようび')`)

	// Diverse v00018 plain-text fixtures across ALL 7 prose-bearing tables.
	colDesc := "Deck with \"quotes\" and \\backslash\\.\nSecond line.\n\nParagraph 2: 日本語 & Größe\ttabbed"
	colDescWant := "Deck with \"quotes\" and \\backslash\\.\nSecond line.\n\nParagraph 2: 日本語 & Größe tabbed"

	itemNote := "Line A\r\nLine B\r\n   \r\nLine C\rLine D"
	itemNoteWant := "Line A\nLine B\n\nLine C\nLine D"

	overlayMM := "  \t\r\n  "
	overlayRM := "{\"not\":\"richtext\"}"
	overlayRMWant := "{\"not\":\"richtext\"}"

	userMM := "漢字の記憶術：\n「水」は川の流れ。\n\nSee also: \"river\""
	userMMWant := "漢字の記憶術：\n「水」は川の流れ。\n\nSee also: \"river\""
	userRM := "Read as すい (sui)."
	userPN := ""

	vocabMM := "Wednesday = 水 (water) + 曜日 (day)."
	vocabRM := "すいようび\nStress stays even."
	vocabUN := "Commonly abbreviated as 水\n\nExample: 水曜日に会いましょう。"

	kanjiMM := "Three drops \"splashing\" \\ left."
	kanjiRM := "みず / スイ"
	kanjiEN := "Oracle bone pictograph of flowing water.\n\nCompare with 川 (river)."

	radMN := "Drops of water on the left side.\nAlways three strokes."

	execMust(`INSERT INTO collections (id, public_id, owner_user_id, title, description, visibility, default_include_components, default_skip_earlier_items, primary_locale) VALUES (1, 'col_rt_1', 1, 'RT Deck', ?, 'private', 'none', 1, 'en')`, colDesc)
	execMust(`INSERT INTO collection_items (collection_id, entry_id, sort_order, note) VALUES (1, 2, 0, ?)`, itemNote)
	execMust(`INSERT INTO collection_items (collection_id, entry_id, parent_entry_id, parent_role, sort_order, note) VALUES (1, 3, 2, 'vocab', 1, '')`)
	execMust(`INSERT INTO collection_item_overlay_translations (collection_id, entry_id, locale, meaning_mnemonic, reading_mnemonic) VALUES (1, 2, 'en', ?, ?)`, overlayMM, overlayRM)
	execMust(`INSERT INTO user_overlays (user_id, entry_id, meaning_mnemonic, reading_mnemonic, personal_note) VALUES (1, 2, ?, ?, ?)`, userMM, userRM, userPN)
	execMust(`INSERT INTO vocab_translations (vocab_id, locale, meaning_mnemonic, reading_mnemonic, usage_note) VALUES (3, 'en', ?, ?, ?)`, vocabMM, vocabRM, vocabUN)
	execMust(`INSERT INTO kanji_translations (kanji_id, locale, meaning_mnemonic, reading_mnemonic, etymology_note) VALUES (2, 'en', ?, ?, ?)`, kanjiMM, kanjiRM, kanjiEN)
	execMust(`INSERT INTO kanji_translations (kanji_id, locale, meaning_mnemonic, reading_mnemonic, etymology_note) VALUES (4, 'en', '', '', '')`)
	execMust(`INSERT INTO radical_translations (radical_id, locale, name, mnemonic) VALUES (1, 'en', 'Water', ?)`, radMN)

	// Seed FTS rows: entries with prose MUST be invalidated on Up(19); prose-empty kanji (id=4) MUST stay.
	execMust(`INSERT INTO kanji_fts (rowid, character, mnemonics) VALUES (2, '水', 'old'), (4, '一', '')`)
	execMust(`INSERT INTO radicals_fts (rowid, character, slug, names, mnemonics) VALUES (1, '氵', 'rt-water', 'Water', 'old')`)
	execMust(`INSERT INTO vocab_fts (rowid, forms, mnemonics) VALUES (3, '水曜日', 'old')`)

	// Upgrade to 19.
	if _, err := provider.UpTo(ctx, 19); err != nil {
		t.Fatalf("provider.UpTo(19): %v", err)
	}
	assertNoForeignKeyViolations(ctx, t, database.writer, "after UpTo(19)")

	assertMigrated := func(label, query, wantPlain string) {
		t.Helper()
		var stored string
		if err := database.writer.QueryRowContext(ctx, query).Scan(&stored); err != nil {
			t.Fatalf("%s scan: %v", label, err)
		}
		if wantPlain == "" {
			if stored != "" {
				t.Fatalf("%s = %q, want empty string", label, stored)
			}
			return
		}
		doc, err := richtext.ParseStored(stored)
		if err != nil {
			t.Fatalf("%s ParseStored(%q) failed: %v", label, stored, err)
		}
		if got := richtext.PlainText(doc); got != wantPlain {
			t.Fatalf("%s PlainText = %q, want %q (stored=%q)", label, got, wantPlain, stored)
		}
	}

	assertMigrated("collections.description", `SELECT description FROM collections WHERE id = 1`, colDescWant)
	assertMigrated("collection_items.note", `SELECT note FROM collection_items WHERE collection_id = 1 AND entry_id = 2`, itemNoteWant)
	assertMigrated("collection_items.note(empty)", `SELECT note FROM collection_items WHERE collection_id = 1 AND entry_id = 3`, "")
	assertMigrated("overlay_tr.meaning_mnemonic(whitespace)", `SELECT meaning_mnemonic FROM collection_item_overlay_translations WHERE collection_id = 1 AND entry_id = 2 AND locale = 'en'`, "")
	assertMigrated("overlay_tr.reading_mnemonic(json-like text)", `SELECT reading_mnemonic FROM collection_item_overlay_translations WHERE collection_id = 1 AND entry_id = 2 AND locale = 'en'`, overlayRMWant)
	assertMigrated("user_overlays.meaning_mnemonic", `SELECT meaning_mnemonic FROM user_overlays WHERE user_id = 1 AND entry_id = 2`, userMMWant)
	assertMigrated("user_overlays.reading_mnemonic", `SELECT reading_mnemonic FROM user_overlays WHERE user_id = 1 AND entry_id = 2`, userRM)
	assertMigrated("user_overlays.personal_note(empty)", `SELECT personal_note FROM user_overlays WHERE user_id = 1 AND entry_id = 2`, "")
	assertMigrated("vocab_translations.meaning_mnemonic", `SELECT meaning_mnemonic FROM vocab_translations WHERE vocab_id = 3 AND locale = 'en'`, vocabMM)
	assertMigrated("vocab_translations.reading_mnemonic", `SELECT reading_mnemonic FROM vocab_translations WHERE vocab_id = 3 AND locale = 'en'`, vocabRM)
	assertMigrated("vocab_translations.usage_note", `SELECT usage_note FROM vocab_translations WHERE vocab_id = 3 AND locale = 'en'`, vocabUN)
	assertMigrated("kanji_translations.meaning_mnemonic", `SELECT meaning_mnemonic FROM kanji_translations WHERE kanji_id = 2 AND locale = 'en'`, kanjiMM)
	assertMigrated("kanji_translations.reading_mnemonic", `SELECT reading_mnemonic FROM kanji_translations WHERE kanji_id = 2 AND locale = 'en'`, kanjiRM)
	assertMigrated("kanji_translations.etymology_note", `SELECT etymology_note FROM kanji_translations WHERE kanji_id = 2 AND locale = 'en'`, kanjiEN)
	assertMigrated("radical_translations.mnemonic", `SELECT mnemonic FROM radical_translations WHERE radical_id = 1 AND locale = 'en'`, radMN)

	// Verify FTS invalidation: prose-bearing rows deleted, empty-prose kanji row kept.
	var k2FTS, k4FTS, r1FTS, v3FTS int
	if err := database.writer.QueryRowContext(ctx, `SELECT COUNT(*) FROM kanji_fts WHERE rowid = 2`).Scan(&k2FTS); err != nil || k2FTS != 0 {
		t.Fatalf("kanji_fts rowid=2 after UpTo(19) = (%d, %v), want 0", k2FTS, err)
	}
	if err := database.writer.QueryRowContext(ctx, `SELECT COUNT(*) FROM kanji_fts WHERE rowid = 4`).Scan(&k4FTS); err != nil || k4FTS != 1 {
		t.Fatalf("kanji_fts rowid=4 after UpTo(19) = (%d, %v), want 1", k4FTS, err)
	}
	if err := database.writer.QueryRowContext(ctx, `SELECT COUNT(*) FROM radicals_fts WHERE rowid = 1`).Scan(&r1FTS); err != nil || r1FTS != 0 {
		t.Fatalf("radicals_fts rowid=1 after UpTo(19) = (%d, %v), want 0", r1FTS, err)
	}
	if err := database.writer.QueryRowContext(ctx, `SELECT COUNT(*) FROM vocab_fts WHERE rowid = 3`).Scan(&v3FTS); err != nil || v3FTS != 0 {
		t.Fatalf("vocab_fts rowid=3 after UpTo(19) = (%d, %v), want 0", v3FTS, err)
	}

	// Verify CHECK constraints reject invalid JSON and oversized byte payloads across all tiers.
	expectCheckFail := func(label, query string, args ...any) {
		t.Helper()
		if _, err := database.writer.ExecContext(ctx, query, args...); err == nil {
			t.Fatalf("expected CHECK failure for %s", label)
		}
	}
	oversized := func(limit int) string {
		return `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"` + strings.Repeat("a", limit) + `"}]}]}`
	}
	expectCheckFail("collections.description invalid json", `UPDATE collections SET description = 'not-json' WHERE id = 1`)
	expectCheckFail("collections.description >32768 bytes", `UPDATE collections SET description = ? WHERE id = 1`, oversized(32768))
	expectCheckFail("collection_items.note invalid json", `UPDATE collection_items SET note = 'not-json' WHERE collection_id = 1 AND entry_id = 2`)
	expectCheckFail("collection_items.note >131072 bytes", `UPDATE collection_items SET note = ? WHERE collection_id = 1 AND entry_id = 2`, oversized(131072))
	expectCheckFail("overlay_tr.meaning_mnemonic invalid json", `UPDATE collection_item_overlay_translations SET meaning_mnemonic = 'not-json' WHERE collection_id = 1 AND entry_id = 2 AND locale = 'en'`)
	expectCheckFail("overlay_tr.meaning_mnemonic >65536 bytes", `UPDATE collection_item_overlay_translations SET meaning_mnemonic = ? WHERE collection_id = 1 AND entry_id = 2 AND locale = 'en'`, oversized(65536))
	expectCheckFail("overlay_tr.reading_mnemonic >65536 bytes", `UPDATE collection_item_overlay_translations SET reading_mnemonic = ? WHERE collection_id = 1 AND entry_id = 2 AND locale = 'en'`, oversized(65536))
	expectCheckFail("user_overlays.meaning_mnemonic invalid json", `UPDATE user_overlays SET meaning_mnemonic = 'not-json' WHERE user_id = 1 AND entry_id = 2`)
	expectCheckFail("user_overlays.meaning_mnemonic >65536 bytes", `UPDATE user_overlays SET meaning_mnemonic = ? WHERE user_id = 1 AND entry_id = 2`, oversized(65536))
	expectCheckFail("user_overlays.reading_mnemonic invalid json", `UPDATE user_overlays SET reading_mnemonic = 'not-json' WHERE user_id = 1 AND entry_id = 2`)
	expectCheckFail("user_overlays.reading_mnemonic >65536 bytes", `UPDATE user_overlays SET reading_mnemonic = ? WHERE user_id = 1 AND entry_id = 2`, oversized(65536))
	expectCheckFail("user_overlays.personal_note >131072 bytes", `UPDATE user_overlays SET personal_note = ? WHERE user_id = 1 AND entry_id = 2`, oversized(131072))
	expectCheckFail("vocab_translations.meaning_mnemonic invalid json", `UPDATE vocab_translations SET meaning_mnemonic = 'not-json' WHERE vocab_id = 3 AND locale = 'en'`)
	expectCheckFail("vocab_translations.meaning_mnemonic >65536 bytes", `UPDATE vocab_translations SET meaning_mnemonic = ? WHERE vocab_id = 3 AND locale = 'en'`, oversized(65536))
	expectCheckFail("vocab_translations.reading_mnemonic invalid json", `UPDATE vocab_translations SET reading_mnemonic = 'not-json' WHERE vocab_id = 3 AND locale = 'en'`)
	expectCheckFail("vocab_translations.reading_mnemonic >65536 bytes", `UPDATE vocab_translations SET reading_mnemonic = ? WHERE vocab_id = 3 AND locale = 'en'`, oversized(65536))
	expectCheckFail("vocab_translations.usage_note >131072 bytes", `UPDATE vocab_translations SET usage_note = ? WHERE vocab_id = 3 AND locale = 'en'`, oversized(131072))
	expectCheckFail("kanji_translations.meaning_mnemonic invalid json", `UPDATE kanji_translations SET meaning_mnemonic = 'not-json' WHERE kanji_id = 2 AND locale = 'en'`)
	expectCheckFail("kanji_translations.meaning_mnemonic >65536 bytes", `UPDATE kanji_translations SET meaning_mnemonic = ? WHERE kanji_id = 2 AND locale = 'en'`, oversized(65536))
	expectCheckFail("kanji_translations.reading_mnemonic >65536 bytes", `UPDATE kanji_translations SET reading_mnemonic = ? WHERE kanji_id = 2 AND locale = 'en'`, oversized(65536))
	expectCheckFail("kanji_translations.etymology_note >131072 bytes", `UPDATE kanji_translations SET etymology_note = ? WHERE kanji_id = 2 AND locale = 'en'`, oversized(131072))
	expectCheckFail("radical_translations.mnemonic invalid json", `UPDATE radical_translations SET mnemonic = 'not-json' WHERE radical_id = 1 AND locale = 'en'`)
	expectCheckFail("radical_translations.mnemonic >65536 bytes", `UPDATE radical_translations SET mnemonic = ? WHERE radical_id = 1 AND locale = 'en'`, oversized(65536))

	// Insert rich v00019 documents (headings, bold, italic, links, tables, hardBreak, HR).
	richDoc := `{"version":1,"type":"doc","content":[` +
		`{"type":"heading","attrs":{"level":2},"content":[{"type":"text","text":"Overview"}]},` +
		`{"type":"paragraph","content":[{"type":"text","text":"Read "},{"type":"text","text":"水","marks":[{"type":"bold"}]},{"type":"text","text":" and "},{"type":"text","text":"みず","marks":[{"type":"italic"},{"type":"link","attrs":{"href":"https://example.invalid/water"}}]},{"type":"hardBreak"},{"type":"text","text":"Line two."}]},` +
		`{"type":"horizontalRule"},` +
		`{"type":"table","content":[` +
		`{"type":"tableRow","content":[{"type":"tableHeader","content":[{"type":"paragraph","content":[{"type":"text","text":"Kanji"}]}]},{"type":"tableHeader","content":[{"type":"paragraph","content":[{"type":"text","text":"Meaning"}]}]}]},` +
		`{"type":"tableRow","content":[{"type":"tableCell","content":[{"type":"paragraph","content":[{"type":"text","text":"水"}]}]},{"type":"tableCell","content":[{"type":"paragraph","content":[{"type":"text","text":"Water"}]}]}]}]}` +
		`]}`
	wantRichPlain := richtext.PlainText(mustParseStored(t, richDoc))

	execMust(`UPDATE collections SET description = ? WHERE id = 1`, richDoc)
	execMust(`UPDATE collection_items SET note = ? WHERE collection_id = 1 AND entry_id = 2`, richDoc)
	execMust(`UPDATE collection_item_overlay_translations SET meaning_mnemonic = ? WHERE collection_id = 1 AND entry_id = 2 AND locale = 'en'`, richDoc)
	execMust(`UPDATE user_overlays SET personal_note = ? WHERE user_id = 1 AND entry_id = 2`, richDoc)
	execMust(`UPDATE vocab_translations SET usage_note = ? WHERE vocab_id = 3 AND locale = 'en'`, richDoc)
	execMust(`UPDATE kanji_translations SET etymology_note = ? WHERE kanji_id = 2 AND locale = 'en'`, richDoc)
	execMust(`UPDATE radical_translations SET mnemonic = ? WHERE radical_id = 1 AND locale = 'en'`, richDoc)

	// Re-seed invalidated FTS rows before DownTo(18) so we verify DownTo(18) invalidation too (rowid=4 was kept).
	execMust(`INSERT INTO kanji_fts (rowid, character, mnemonics) VALUES (2, '水', 'rich')`)
	execMust(`INSERT INTO radicals_fts (rowid, character, slug, names, mnemonics) VALUES (1, '氵', 'rt-water', 'Water', 'rich')`)
	execMust(`INSERT INTO vocab_fts (rowid, forms, mnemonics) VALUES (3, '水曜日', 'rich')`)

	// DownTo(18): rich JSON becomes plain text with zero JSON syntax/URLs, 0 FK violations, exact schema restored.
	if _, err := provider.DownTo(ctx, 18); err != nil {
		t.Fatalf("provider.DownTo(18): %v", err)
	}
	assertNoForeignKeyViolations(ctx, t, database.writer, "after DownTo(18)")
	schemaAfterDown := captureSchema("after DownTo(18)")
	if !reflect.DeepEqual(schemaV18, schemaAfterDown) {
		for i := range max(len(schemaV18), len(schemaAfterDown)) {
			var a, b string
			if i < len(schemaV18) {
				a = schemaV18[i]
			}
			if i < len(schemaAfterDown) {
				b = schemaAfterDown[i]
			}
			if a != b {
				t.Fatalf("sqlite_master mismatch at %d after DownTo(18):\nv18:  %s\ndown: %s", i, a, b)
			}
		}
	}
	if err := database.writer.QueryRowContext(ctx, `SELECT COUNT(*) FROM kanji_fts WHERE rowid = 2`).Scan(&k2FTS); err != nil || k2FTS != 0 {
		t.Fatalf("kanji_fts rowid=2 after DownTo(18) = (%d, %v), want 0", k2FTS, err)
	}
	if err := database.writer.QueryRowContext(ctx, `SELECT COUNT(*) FROM kanji_fts WHERE rowid = 4`).Scan(&k4FTS); err != nil || k4FTS != 1 {
		t.Fatalf("kanji_fts rowid=4 after DownTo(18) = (%d, %v), want 1", k4FTS, err)
	}
	if err := database.writer.QueryRowContext(ctx, `SELECT COUNT(*) FROM radicals_fts WHERE rowid = 1`).Scan(&r1FTS); err != nil || r1FTS != 0 {
		t.Fatalf("radicals_fts rowid=1 after DownTo(18) = (%d, %v), want 0", r1FTS, err)
	}
	if err := database.writer.QueryRowContext(ctx, `SELECT COUNT(*) FROM vocab_fts WHERE rowid = 3`).Scan(&v3FTS); err != nil || v3FTS != 0 {
		t.Fatalf("vocab_fts rowid=3 after DownTo(18) = (%d, %v), want 0", v3FTS, err)
	}

	for _, tc := range []struct {
		label string
		query string
	}{
		{"collections.description", `SELECT description FROM collections WHERE id = 1`},
		{"collection_items.note", `SELECT note FROM collection_items WHERE collection_id = 1 AND entry_id = 2`},
		{"overlay_tr.meaning_mnemonic", `SELECT meaning_mnemonic FROM collection_item_overlay_translations WHERE collection_id = 1 AND entry_id = 2 AND locale = 'en'`},
		{"user_overlays.personal_note", `SELECT personal_note FROM user_overlays WHERE user_id = 1 AND entry_id = 2`},
		{"vocab_translations.usage_note", `SELECT usage_note FROM vocab_translations WHERE vocab_id = 3 AND locale = 'en'`},
		{"kanji_translations.etymology_note", `SELECT etymology_note FROM kanji_translations WHERE kanji_id = 2 AND locale = 'en'`},
		{"radical_translations.mnemonic", `SELECT mnemonic FROM radical_translations WHERE radical_id = 1 AND locale = 'en'`},
	} {
		var got string
		if err := database.writer.QueryRowContext(ctx, tc.query).Scan(&got); err != nil {
			t.Fatalf("DownTo(18) %s scan: %v", tc.label, err)
		}
		if got != wantRichPlain {
			t.Fatalf("DownTo(18) %s = %q, want %q", tc.label, got, wantRichPlain)
		}
		for _, forbidden := range []string{`"type"`, `"marks"`, `"href"`, "https://example.invalid"} {
			if strings.Contains(got, forbidden) {
				t.Fatalf("DownTo(18) %s leaked %q in %q", tc.label, forbidden, got)
			}
		}
	}

	// Re-verify old v00018 plain-text inserts succeed after DownTo(18), and seed an
	// already-RichDoc row to prove UpTo(19) is idempotent and preserves rich marks verbatim.
	execMust(`UPDATE collections SET description = 'plain text again' WHERE id = 1`)
	execMust(`UPDATE user_overlays SET meaning_mnemonic = ? WHERE user_id = 1 AND entry_id = 2`, richDoc)

	// Re-Up(19): all rows convert cleanly back to RichDoc v1 JSON with 0 FK violations.
	if _, err := provider.UpTo(ctx, 19); err != nil {
		t.Fatalf("re-UpTo(19): %v", err)
	}
	assertNoForeignKeyViolations(ctx, t, database.writer, "after re-UpTo(19)")

	assertMigrated("collections.description after re-Up", `SELECT description FROM collections WHERE id = 1`, "plain text again")
	assertMigrated("kanji_translations.etymology_note after re-Up", `SELECT etymology_note FROM kanji_translations WHERE kanji_id = 2 AND locale = 'en'`, wantRichPlain)
	assertMigrated("radical_translations.mnemonic after re-Up", `SELECT mnemonic FROM radical_translations WHERE radical_id = 1 AND locale = 'en'`, wantRichPlain)
	var idempotentOverlay sql.NullString
	if err := database.writer.QueryRowContext(ctx, `SELECT meaning_mnemonic FROM user_overlays WHERE user_id = 1 AND entry_id = 2`).Scan(&idempotentOverlay); err != nil {
		t.Fatalf("scan idempotent user_overlays.meaning_mnemonic: %v", err)
	}
	if !idempotentOverlay.Valid || idempotentOverlay.String != richDoc {
		t.Fatalf("UpTo(19) did not preserve already-RichDoc row verbatim:\ngot:  %q\nwant: %q", idempotentOverlay.String, richDoc)
	}
}

func mustParseStored(t *testing.T, raw string) *richtext.Document {
	t.Helper()
	doc, err := richtext.ParseStored(raw)
	if err != nil {
		t.Fatalf("ParseStored: %v", err)
	}
	return doc
}

func mustRichDoc(t *testing.T, plain string) string {
	t.Helper()
	doc, err := richtext.FromPlainText(plain, richtext.LimitsNote)
	if err != nil {
		t.Fatalf("FromPlainText(%q): %v", plain, err)
	}
	return doc.MarshalCanonical()
}
