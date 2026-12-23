package search

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"golang.org/x/text/unicode/norm"

	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
	pkgsearch "github.com/vulpeculaconst/momiji/pkg/search"
	"github.com/vulpeculaconst/momiji/pkg/search/fts5"
)

const maxVocabFTSTokens = 12

var (
	vocabFormsCol          = fts5.Cols("forms")
	vocabFormsCharsCol     = fts5.Cols("forms_chars")
	vocabSearchFormsCol    = fts5.Cols("search_forms")
	vocabReadingsKanaCol   = fts5.Cols("readings_kana")
	vocabReadingsRomajiCol = fts5.Cols("readings_romaji")
	vocabTagsCol           = fts5.Cols("tags")
	vocabTextCols          = fts5.Cols("glosses_primary", "glosses_secondary", "mnemonics", "usage_notes", "tags")
	vocabTagField          = pkgsearch.Text("tag")
	vocabJLPTField         = pkgsearch.Int("jlpt", pkgsearch.WithParserFunc(parseJLPT), pkgsearch.Bounds(1, 5))

	vocabQualifierSchema = pkgsearch.MustNewSchema(
		vocabTagField,
		vocabJLPTField,
		pkgsearch.Foreign(
			"on", "kun", "nanori", "grade", "strokes", "kangxi",
			"comp", "type", "composition", "radical", "name", "slug",
			"ja", "pos", "position", "etymology", "ety",
		),
	)
)

// HasNonVocabQualifier reports whether raw contains any kanji-only or radical-only
// search qualifier that excludes vocabulary entries in unified lexicon search.
func HasNonVocabQualifier(raw string) bool {
	q := vocabQualifierSchema.Parse(raw)
	if q.HasForeign() || q.HasErrors() {
		return true
	}
	// jlpt: is not yet pushed into unified vocab queries; exclude vocab cleanly.
	return len(vocabJLPTField.All(q)) > 0
}

// CompiledVocabQuery holds the FTS5 MATCH expression and exact-match ranking hints
// compiled from a raw vocabulary search query.
type CompiledVocabQuery struct {
	FTSQuery  string
	ExactText string
	ExactKana string
}

// CompileVocabQuery turns a user query into a safe FTS5 MATCH expression tailored for
// vocabulary entries (including mixed kanji+kana words and CJK substring phrase matching
// via the space-segmented forms_chars column).
func CompileVocabQuery(raw string) CompiledVocabQuery {
	cleaned := strings.TrimSpace(norm.NFC.String(strings.ToValidUTF8(raw, "")))
	if cleaned == "" {
		return CompiledVocabQuery{}
	}

	parsed := vocabQualifierSchema.Parse(cleaned)
	tags := vocabTagField.All(parsed)
	if len(tags) > 0 {
		var andExprs []fts5.Expr
		freeTerms := parsed.FreeTerms()
		freeParts := make([]string, 0, len(freeTerms))
		for _, ft := range freeTerms {
			freeParts = append(freeParts, ft.Value)
		}
		free := strings.TrimSpace(strings.Join(freeParts, " "))
		var exactText, exactKana string
		if free != "" {
			sub := compileFreeVocabQuery(free)
			if sub.expr != nil {
				andExprs = append(andExprs, sub.expr)
			}
			exactText = sub.exactText
			exactKana = sub.exactKana
		}
		tagTokens := 0
		for _, tag := range tags {
			for _, tok := range tokenizeCleanTerms(strings.ToLower(tag.Value), maxVocabFTSTokens-tagTokens) {
				andExprs = append(andExprs, vocabTagsCol.Prefix(tok))
				tagTokens++
				if tagTokens >= maxVocabFTSTokens {
					break
				}
			}
			if tagTokens >= maxVocabFTSTokens {
				break
			}
		}
		return CompiledVocabQuery{
			FTSQuery:  fts5.Build(fts5.And(andExprs...)),
			ExactText: exactText,
			ExactKana: exactKana,
		}
	}

	sub := compileFreeVocabQuery(cleaned)
	return CompiledVocabQuery{
		FTSQuery:  fts5.Build(sub.expr),
		ExactText: sub.exactText,
		ExactKana: sub.exactKana,
	}
}

type compiledVocabExpr struct {
	expr      fts5.Expr
	exactText string
	exactKana string
}

func compileFreeVocabQuery(cleaned string) compiledVocabExpr {
	script := ClassifyScript(cleaned)
	var (
		exactText string
		exactKana string
		orExprs   []fts5.Expr
	)

	switch script {
	case ScriptKanji, ScriptJapaneseMixed:
		exactText = cleaned
		seg := SegmentCharsForFTS(cleaned)
		if seg != "" {
			orExprs = append(orExprs, vocabFormsCharsCol.Phrase(seg))
		}
		orExprs = append(orExprs,
			vocabFormsCol.Prefix(cleaned),
			vocabSearchFormsCol.Prefix(cleaned),
		)
	case ScriptHiragana, ScriptKatakana, ScriptKanaMixed:
		exactText = cleaned
		exactKana = KatakanaToHiragana(cleaned)
		orExprs = append(orExprs, vocabReadingsKanaCol.Prefix(exactKana))
		if exactKana != cleaned {
			orExprs = append(orExprs, vocabReadingsKanaCol.Prefix(cleaned))
		}
		orExprs = append(orExprs,
			vocabFormsCol.Prefix(cleaned),
			vocabSearchFormsCol.Prefix(exactKana),
		)
		for _, rom := range KanaToRomaji(cleaned) {
			if rom != "" {
				orExprs = append(orExprs, vocabReadingsRomajiCol.Prefix(rom))
			}
		}
	case ScriptLatin:
		lower := strings.ToLower(cleaned)
		tokens := tokenizeCleanTerms(lower, maxVocabFTSTokens)
		if len(tokens) == 0 {
			return compiledVocabExpr{}
		}
		textAnd := make([]fts5.Expr, 0, len(tokens))
		for _, tok := range tokens {
			// Skip prefix wildcards on 1-char ASCII tokens to prevent FTS5 fan-out.
			if len(tok) == 1 && tok[0] < 128 {
				textAnd = append(textAnd, fts5.Exact(tok))
			} else {
				textAnd = append(textAnd, fts5.Prefix(tok))
			}
		}
		orExprs = append(orExprs, vocabTextCols.Match(fts5.And(textAnd...)))
		if len(tokens) == 1 {
			orExprs = append(orExprs, vocabReadingsRomajiCol.Prefix(tokens[0]))
			if kana, ok := RomajiToHiragana(tokens[0]); ok && kana != "" {
				exactKana = kana
				orExprs = append(orExprs, vocabReadingsKanaCol.Prefix(kana))
			}
		}
	default:
		tokens := tokenizeCleanTerms(cleaned, maxVocabFTSTokens)
		if len(tokens) == 0 {
			return compiledVocabExpr{}
		}
		andExprs := make([]fts5.Expr, 0, len(tokens))
		for _, tok := range tokens {
			andExprs = append(andExprs, fts5.Prefix(tok))
		}
		return compiledVocabExpr{
			expr:      fts5.And(andExprs...),
			exactText: cleaned,
		}
	}

	return compiledVocabExpr{
		expr:      fts5.Or(orExprs...),
		exactText: exactText,
		exactKana: exactKana,
	}
}

func tokenizeCleanTerms(s string, maxTokens int) []string {
	if maxTokens <= 0 || s == "" {
		return nil
	}
	var out []string
	var cur strings.Builder
	flush := func() {
		if cur.Len() > 0 && len(out) < maxTokens {
			out = append(out, cur.String())
		}
		cur.Reset()
	}
	for _, r := range s {
		if r == 0 || r == '\ufffd' || r < 0x20 || r == 0x7f ||
			r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '　' ||
			r == '"' || r == '\'' || r == '(' || r == ')' || r == ':' || r == '*' ||
			r == ',' || r == ';' || r == '.' || r == '!' || r == '?' ||
			r == '-' || r == '+' || r == '^' || r == '{' || r == '}' ||
			r == '「' || r == '」' || r == '『' || r == '』' {
			flush()
			if len(out) >= maxTokens {
				break
			}
			continue
		}
		cur.WriteRune(r)
	}
	flush()
	return out
}

// SyncVocabFTS reindexes a single vocab entry in vocab_fts.
func SyncVocabFTS(ctx context.Context, q *sqlcgen.Queries, vocabID int64) error {
	return SyncVocabFTSBatch(ctx, q, []int64{vocabID})
}

// DeleteVocabFTS removes a vocab entry from vocab_fts.
func DeleteVocabFTS(ctx context.Context, q *sqlcgen.Queries, vocabID int64) error {
	if q == nil {
		return errors.New("search: nil queries")
	}
	if _, err := q.DeleteVocabFTS(ctx, vocabID); err != nil {
		return fmt.Errorf("delete vocab fts %d: %w", vocabID, err)
	}
	return nil
}

// SyncVocabFTSBatch reindexes the given vocab IDs in vocab_fts in bounded batches.
func SyncVocabFTSBatch(ctx context.Context, q *sqlcgen.Queries, vocabIDs []int64) error {
	if q == nil {
		return errors.New("search: nil queries")
	}
	uniqueIDs := dedupeInt64(vocabIDs)
	if len(uniqueIDs) == 0 {
		return nil
	}

	for start := 0; start < len(uniqueIDs); start += ftsBatchSize {
		end := min(start+ftsBatchSize, len(uniqueIDs))
		if err := syncVocabFTSChunk(ctx, q, uniqueIDs[start:end]); err != nil {
			return err
		}
	}
	return nil
}

func syncVocabFTSChunk(ctx context.Context, q *sqlcgen.Queries, ids []int64) error {
	cores, err := q.ListVocabByIDs(ctx, ids)
	if err != nil {
		return fmt.Errorf("list vocab core: %w", err)
	}
	forms, err := q.ListVocabFormsByVocabIDs(ctx, ids)
	if err != nil {
		return fmt.Errorf("list vocab forms: %w", err)
	}
	readings, err := q.ListVocabReadingsByVocabIDs(ctx, ids)
	if err != nil {
		return fmt.Errorf("list vocab readings: %w", err)
	}
	glosses, err := q.ListVocabSenseGlossesByVocabIDs(ctx, ids)
	if err != nil {
		return fmt.Errorf("list vocab glosses: %w", err)
	}
	translations, err := q.ListVocabTranslationsByVocabIDs(ctx, ids)
	if err != nil {
		return fmt.Errorf("list vocab translations: %w", err)
	}
	tags, err := q.ListEntryTagsByEntryIDs(ctx, ids)
	if err != nil {
		return fmt.Errorf("list vocab tags: %w", err)
	}

	formsByID := groupBy(forms, func(f sqlcgen.VocabForm) int64 { return f.VocabID })
	readingsByID := groupBy(readings, func(r sqlcgen.VocabReading) int64 { return r.VocabID })
	glossesByID := groupBy(glosses, func(g sqlcgen.ListVocabSenseGlossesByVocabIDsRow) int64 { return g.VocabID })
	transByID := groupBy(translations, func(t sqlcgen.VocabTranslation) int64 { return t.VocabID })
	tagsByID := groupBy(tags, func(t sqlcgen.LexiconEntryTag) int64 { return t.EntryID })

	for _, id := range ids {
		if _, err := q.DeleteVocabFTS(ctx, id); err != nil {
			return fmt.Errorf("delete vocab fts %d: %w", id, err)
		}
	}
	for _, core := range cores {
		params := buildVocabFTSParams(
			core,
			formsByID[core.ID],
			readingsByID[core.ID],
			glossesByID[core.ID],
			transByID[core.ID],
			tagsByID[core.ID],
		)
		if err := q.InsertVocabFTS(ctx, params); err != nil {
			return fmt.Errorf("insert vocab fts %d: %w", core.ID, err)
		}
	}
	return nil
}

func buildVocabFTSParams(
	core sqlcgen.ListVocabByIDsRow,
	forms []sqlcgen.VocabForm,
	readings []sqlcgen.VocabReading,
	glosses []sqlcgen.ListVocabSenseGlossesByVocabIDsRow,
	translations []sqlcgen.VocabTranslation,
	tags []sqlcgen.LexiconEntryTag,
) sqlcgen.InsertVocabFTSParams {
	var (
		formTokens       []string
		formChars        []string
		searchForms      []string
		readingsKana     []string
		readingsRomaji   []string
		glossesPrimary   []string
		glossesSecondary []string
		mnemonics        []string
		usageNotes       []string
		tagTokens        []string
	)
	for _, f := range forms {
		if f.IsSearchOnly == 1 {
			searchForms = append(searchForms, f.Form)
		} else {
			formTokens = append(formTokens, f.Form)
		}
		formChars = append(formChars, SegmentCharsForFTS(f.Form))
	}
	if len(formTokens) == 0 && core.DisplayForm != "" {
		formTokens = append(formTokens, core.DisplayForm)
		formChars = append(formChars, SegmentCharsForFTS(core.DisplayForm))
	}
	for _, r := range readings {
		if r.IsSearchOnly == 1 {
			searchForms = append(searchForms, r.Reading)
			continue
		}
		readingsKana = append(readingsKana, r.Reading)
		hira := KatakanaToHiragana(r.Reading)
		if hira != r.Reading {
			readingsKana = append(readingsKana, hira)
		}
		readingsRomaji = append(readingsRomaji, KanaToRomaji(r.Reading)...)
	}
	minSenseByLoc := make(map[string]int64, 4)
	for _, g := range glosses {
		if cur, ok := minSenseByLoc[g.Locale]; !ok || g.SenseSortOrder < cur {
			minSenseByLoc[g.Locale] = g.SenseSortOrder
		}
	}
	for _, g := range glosses {
		if g.SenseSortOrder == minSenseByLoc[g.Locale] {
			glossesPrimary = append(glossesPrimary, g.Gloss)
		} else {
			glossesSecondary = append(glossesSecondary, g.Gloss)
		}
	}
	for _, tr := range translations {
		if plain := richtext.PlainTextFromStored(tr.MeaningMnemonic); plain != "" {
			mnemonics = append(mnemonics, plain)
		}
		if plain := richtext.PlainTextFromStored(tr.ReadingMnemonic); plain != "" {
			mnemonics = append(mnemonics, plain)
		}
		if plain := richtext.PlainTextFromStored(tr.UsageNote); plain != "" {
			usageNotes = append(usageNotes, plain)
		}
	}
	for _, tg := range tags {
		tagTokens = append(tagTokens, tg.Key)
		if tg.Value != "" {
			tagTokens = append(tagTokens, tg.Value, tg.Key+":"+tg.Value)
		}
	}
	return sqlcgen.InsertVocabFTSParams{
		Rowid:            core.ID,
		Forms:            strings.Join(DedupeStrings(formTokens), " "),
		FormsChars:       strings.Join(DedupeStrings(formChars), " "),
		SearchForms:      strings.Join(DedupeStrings(searchForms), " "),
		ReadingsKana:     strings.Join(DedupeStrings(readingsKana), " "),
		ReadingsRomaji:   strings.Join(DedupeStrings(readingsRomaji), " "),
		GlossesPrimary:   strings.Join(DedupeStrings(glossesPrimary), " "),
		GlossesSecondary: strings.Join(DedupeStrings(glossesSecondary), " "),
		Mnemonics:        strings.Join(DedupeStrings(mnemonics), " "),
		UsageNotes:       strings.Join(DedupeStrings(usageNotes), " "),
		Tags:             strings.Join(DedupeStrings(tagTokens), " "),
	}
}

// EnsureVocabFTSPopulated compares vocab table count against vocab_fts count and
// backfills in per-batch WriteTx calls (250 rows each) so large dictionaries never
// hold a long writer lock.
func EnsureVocabFTSPopulated(ctx context.Context, database *db.DB) (int, error) {
	if database == nil {
		return 0, errors.New("search: nil database")
	}
	rq := database.ReadQueries()
	vCount, err := rq.CountVocabTotal(ctx)
	if err != nil {
		return 0, fmt.Errorf("count vocab: %w", err)
	}
	ftsCount, err := rq.CountVocabFTS(ctx)
	if err != nil {
		return 0, fmt.Errorf("count vocab fts: %w", err)
	}
	if vCount == ftsCount {
		return 0, nil
	}

	ids, err := rq.ListAllVocabIDs(ctx)
	if err != nil {
		return 0, fmt.Errorf("list all vocab ids: %w", err)
	}

	synced := 0
	for start := 0; start < len(ids); start += ftsBatchSize {
		if err := ctx.Err(); err != nil {
			return synced, err
		}
		end := min(start+ftsBatchSize, len(ids))
		batch := ids[start:end]
		if err := database.WriteTx(ctx, func(txQ *sqlcgen.Queries) error {
			return syncVocabFTSChunk(ctx, txQ, batch)
		}); err != nil {
			return synced, err
		}
		synced += len(batch)
	}
	if synced > 0 {
		slog.InfoContext(ctx, "backfilled vocab FTS index", slog.Int("vocab_synced", synced))
	}
	return synced, nil
}

// DecodeJSONStringArray decodes a SQLite JSON array string column safely.
func DecodeJSONStringArray(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return []string{}
	}
	var out []string
	if err := json.Unmarshal([]byte(raw), &out); err != nil || out == nil {
		return []string{}
	}
	return out
}

// EncodeJSONStringArray encodes a slice of strings as a non-null JSON array string.
func EncodeJSONStringArray(items []string) (string, error) {
	if len(items) == 0 {
		return "[]", nil
	}
	raw, err := json.Marshal(items)
	if err != nil {
		return "", fmt.Errorf("encode json string array: %w", err)
	}
	return string(raw), nil
}
