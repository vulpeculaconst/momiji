package db

import (
	"strings"
	"testing"

	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

func TestRichTextV1SchemaConstraints(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	database := openTemplateDB(t)

	execMust := func(query string, args ...any) {
		t.Helper()
		if _, err := database.writer.ExecContext(ctx, query, args...); err != nil {
			t.Fatalf("exec %q: %v", query, err)
		}
	}

	execMust(`INSERT INTO users (id, public_id, username, username_norm, email, email_norm, display_name, global_role, password_hash) VALUES (1, 'usr_rt_1', 'rt_user', 'rt_user', 'rt@example.invalid', 'rt@example.invalid', 'RT User', 'admin', 'hash')`)
	execMust(`INSERT INTO lexicon_entries (id, public_id, kind) VALUES (1, 'rad_rt_1', 'radical'), (2, 'kan_rt_1', 'kanji'), (3, 'voc_rt_1', 'vocab')`)
	execMust(`INSERT INTO radicals (id, slug, character, stroke_count, japanese_name) VALUES (1, 'rt-water', '氵', 3, 'さんずい')`)
	execMust(`INSERT INTO kanji (id, character, stroke_count) VALUES (2, '水', 4)`)
	execMust(`INSERT INTO vocab (id, display_form, primary_reading) VALUES (3, '水曜日', 'すいようび')`)

	execMust(`INSERT INTO collections (id, public_id, owner_user_id, title, description, visibility, default_include_components, default_skip_earlier_items, primary_locale) VALUES (1, 'col_rt_1', 1, 'RT Deck', '', 'private', 'none', 1, 'en')`)
	execMust(`INSERT INTO collection_items (collection_id, entry_id, sort_order, note) VALUES (1, 2, 0, '')`)
	execMust(`INSERT INTO collection_item_overlay_translations (collection_id, entry_id, locale, meaning_mnemonic, reading_mnemonic) VALUES (1, 2, 'en', '', '')`)
	execMust(`INSERT INTO user_overlays (user_id, entry_id, meaning_mnemonic, reading_mnemonic, personal_note) VALUES (1, 2, '', '', '')`)
	execMust(`INSERT INTO vocab_translations (vocab_id, locale, meaning_mnemonic, reading_mnemonic, usage_note) VALUES (3, 'en', '', '', '')`)
	execMust(`INSERT INTO kanji_translations (kanji_id, locale, meaning_mnemonic, reading_mnemonic, etymology_note) VALUES (2, 'en', '', '', '')`)
	execMust(`INSERT INTO radical_translations (radical_id, locale, name, mnemonic) VALUES (1, 'en', 'Water', '')`)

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

	// Valid rich v1 documents are accepted across all 7 prose-bearing tables.
	richDoc := `{"version":1,"type":"doc","content":[` +
		`{"type":"heading","attrs":{"level":2},"content":[{"type":"text","text":"Overview"}]},` +
		`{"type":"paragraph","content":[{"type":"text","text":"Read "},{"type":"text","text":"水","marks":[{"type":"bold"}]},{"type":"text","text":" and "},{"type":"text","text":"みず","marks":[{"type":"italic"},{"type":"link","attrs":{"href":"https://example.invalid/water"}}]},{"type":"hardBreak"},{"type":"text","text":"Line two."}]},` +
		`{"type":"horizontalRule"},` +
		`{"type":"table","content":[` +
		`{"type":"tableRow","content":[{"type":"tableHeader","content":[{"type":"paragraph","content":[{"type":"text","text":"Kanji"}]}]},{"type":"tableHeader","content":[{"type":"paragraph","content":[{"type":"text","text":"Meaning"}]}]}]},` +
		`{"type":"tableRow","content":[{"type":"tableCell","content":[{"type":"paragraph","content":[{"type":"text","text":"水"}]}]},{"type":"tableCell","content":[{"type":"paragraph","content":[{"type":"text","text":"Water"}]}]}]}]}` +
		`]}`
	_ = mustParseStored(t, richDoc)

	execMust(`UPDATE collections SET description = ? WHERE id = 1`, richDoc)
	execMust(`UPDATE collection_items SET note = ? WHERE collection_id = 1 AND entry_id = 2`, richDoc)
	execMust(`UPDATE collection_item_overlay_translations SET meaning_mnemonic = ? WHERE collection_id = 1 AND entry_id = 2 AND locale = 'en'`, richDoc)
	execMust(`UPDATE user_overlays SET personal_note = ? WHERE user_id = 1 AND entry_id = 2`, richDoc)
	execMust(`UPDATE vocab_translations SET usage_note = ? WHERE vocab_id = 3 AND locale = 'en'`, richDoc)
	execMust(`UPDATE kanji_translations SET etymology_note = ? WHERE kanji_id = 2 AND locale = 'en'`, richDoc)
	execMust(`UPDATE radical_translations SET mnemonic = ? WHERE radical_id = 1 AND locale = 'en'`, richDoc)
	assertNoForeignKeyViolations(ctx, t, database.writer, "after RichDoc v1 writes")
}

func mustParseStored(t *testing.T, raw string) *richtext.Document {
	t.Helper()
	doc, err := richtext.ParseStored(raw)
	if err != nil {
		t.Fatalf("ParseStored(%q): %v", raw, err)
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
