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
	pkgsearch "github.com/vulpeculaconst/momiji/pkg/search"
)

var (
	vocabTagField  = pkgsearch.Text("tag")
	vocabJLPTField = pkgsearch.Int("jlpt", pkgsearch.WithParserFunc(parseJLPT), pkgsearch.Bounds(1, 5))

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
	cleaned := strings.TrimSpace(norm.NFC.String(raw))
	if cleaned == "" {
		return CompiledVocabQuery{}
	}

	parsed := vocabQualifierSchema.Parse(cleaned)
	tags := vocabTagField.All(parsed)
	if len(tags) > 0 {
		var andParts []string
		freeTerms := parsed.FreeTerms()
		freeParts := make([]string, 0, len(freeTerms))
		for _, ft := range freeTerms {
			freeParts = append(freeParts, ft.Value)
		}
		free := strings.TrimSpace(strings.Join(freeParts, " "))
		var exactText, exactKana string
		if free != "" {
			sub := CompileVocabQuery(free)
			if sub.FTSQuery != "" {
				andParts = append(andParts, "("+sub.FTSQuery+")")
			}
			exactText = sub.ExactText
			exactKana = sub.ExactKana
		}
		for _, tag := range tags {
			toks := tokenizeFTSTerms(strings.ToLower(tag.Value))
			for _, tok := range toks {
				andParts = append(andParts, fmt.Sprintf(`tags:"%s"*`, escapeFTSPhrase(tok)))
			}
		}
		return CompiledVocabQuery{
			FTSQuery:  strings.Join(DedupeStrings(andParts), " AND "),
			ExactText: exactText,
			ExactKana: exactKana,
		}
	}

	script := ClassifyScript(cleaned)
	var (
		exactText string
		exactKana string
		clauses   []string
	)

	switch script {
	case ScriptKanji, ScriptJapaneseMixed:
		exactText = cleaned
		seg := SegmentCharsForFTS(cleaned)
		if seg != "" {
			clauses = append(clauses, fmt.Sprintf(`forms_chars:"%s"`, escapeFTSPhrase(seg)))
		}
		clauses = append(clauses, fmt.Sprintf(`forms:"%s"*`, escapeFTSPhrase(cleaned)))
		clauses = append(clauses, fmt.Sprintf(`search_forms:"%s"*`, escapeFTSPhrase(cleaned)))
	case ScriptHiragana, ScriptKatakana, ScriptKanaMixed:
		exactText = cleaned
		exactKana = KatakanaToHiragana(cleaned)
		clauses = append(clauses, fmt.Sprintf(`readings_kana:"%s"*`, escapeFTSPhrase(exactKana)))
		if exactKana != cleaned {
			clauses = append(clauses, fmt.Sprintf(`readings_kana:"%s"*`, escapeFTSPhrase(cleaned)))
		}
		clauses = append(clauses, fmt.Sprintf(`forms:"%s"*`, escapeFTSPhrase(cleaned)))
		clauses = append(clauses, fmt.Sprintf(`search_forms:"%s"*`, escapeFTSPhrase(exactKana)))
		for _, rom := range KanaToRomaji(cleaned) {
			if rom != "" {
				clauses = append(clauses, fmt.Sprintf(`readings_romaji:"%s"*`, escapeFTSPhrase(rom)))
			}
		}
	case ScriptLatin:
		lower := strings.ToLower(cleaned)
		tokens := tokenizeFTSTerms(lower)
		if len(tokens) == 0 {
			return CompiledVocabQuery{}
		}
		var glossParts []string
		for _, tok := range tokens {
			glossParts = append(glossParts, fmt.Sprintf(`"%s"*`, escapeFTSPhrase(tok)))
		}
		clauses = append(clauses, fmt.Sprintf(`(glosses_primary:(%s) OR glosses_secondary:(%s) OR mnemonics:(%s) OR usage_notes:(%s) OR tags:(%s))`,
			strings.Join(glossParts, " "),
			strings.Join(glossParts, " "),
			strings.Join(glossParts, " "),
			strings.Join(glossParts, " "),
			strings.Join(glossParts, " "),
		))
		if len(tokens) == 1 {
			clauses = append(clauses, fmt.Sprintf(`readings_romaji:"%s"*`, escapeFTSPhrase(tokens[0])))
			if kana, ok := RomajiToHiragana(tokens[0]); ok && kana != "" {
				exactKana = kana
				clauses = append(clauses, fmt.Sprintf(`readings_kana:"%s"*`, escapeFTSPhrase(kana)))
			}
		}
	default:
		tokens := tokenizeFTSTerms(cleaned)
		if len(tokens) == 0 {
			return CompiledVocabQuery{}
		}
		for _, tok := range tokens {
			clauses = append(clauses, fmt.Sprintf(`"%s"*`, escapeFTSPhrase(tok)))
		}
		return CompiledVocabQuery{
			FTSQuery:  strings.Join(clauses, " "),
			ExactText: cleaned,
		}
	}

	return CompiledVocabQuery{
		FTSQuery:  strings.Join(DedupeStrings(clauses), " OR "),
		ExactText: exactText,
		ExactKana: exactKana,
	}
}

func escapeFTSPhrase(s string) string {
	return strings.ReplaceAll(s, `"`, `""`)
}

func tokenizeFTSTerms(s string) []string {
	var out []string
	var cur strings.Builder
	flush := func() {
		if cur.Len() > 0 {
			out = append(out, cur.String())
			cur.Reset()
		}
	}
	for _, r := range s {
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '　' ||
			r == '"' || r == '\'' || r == '(' || r == ')' || r == ':' || r == '*' ||
			r == ',' || r == ';' || r == '.' || r == '!' || r == '?' {
			flush()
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
	for _, g := range glosses {
		if g.SenseSortOrder == 0 {
			glossesPrimary = append(glossesPrimary, g.Gloss)
		} else {
			glossesSecondary = append(glossesSecondary, g.Gloss)
		}
	}
	for _, tr := range translations {
		if tr.MeaningMnemonic != "" {
			mnemonics = append(mnemonics, tr.MeaningMnemonic)
		}
		if tr.ReadingMnemonic != "" {
			mnemonics = append(mnemonics, tr.ReadingMnemonic)
		}
		if tr.UsageNote != "" {
			usageNotes = append(usageNotes, tr.UsageNote)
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
