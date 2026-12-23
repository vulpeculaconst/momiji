package search

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

const ftsBatchSize = 250

// SyncKanjiFTS reindexes a single kanji entry in kanji_fts.
func SyncKanjiFTS(ctx context.Context, q *sqlcgen.Queries, kanjiID int64) error {
	return SyncKanjiFTSBatch(ctx, q, []int64{kanjiID})
}

// SyncKanjiFTSBatch reindexes the given kanji IDs in kanji_fts in bounded batches.
// Missing kanji IDs have any stale FTS rows removed.
func SyncKanjiFTSBatch(ctx context.Context, q *sqlcgen.Queries, kanjiIDs []int64) error {
	if q == nil {
		return errors.New("search: nil queries")
	}
	uniqueIDs := dedupeInt64(kanjiIDs)
	if len(uniqueIDs) == 0 {
		return nil
	}

	for start := 0; start < len(uniqueIDs); start += ftsBatchSize {
		end := min(start+ftsBatchSize, len(uniqueIDs))
		if err := syncKanjiFTSChunk(ctx, q, uniqueIDs[start:end]); err != nil {
			return err
		}
	}
	return nil
}

func syncKanjiFTSChunk(ctx context.Context, q *sqlcgen.Queries, ids []int64) error {
	cores, err := q.ListKanjiCoreByIDs(ctx, ids)
	if err != nil {
		return fmt.Errorf("list kanji core: %w", err)
	}
	meanings, err := q.ListKanjiMeaningsByKanjiIDs(ctx, ids)
	if err != nil {
		return fmt.Errorf("list kanji meanings: %w", err)
	}
	readings, err := q.ListKanjiReadingsByKanjiIDs(ctx, ids)
	if err != nil {
		return fmt.Errorf("list kanji readings: %w", err)
	}
	translations, err := q.ListKanjiTranslationsByKanjiIDs(ctx, ids)
	if err != nil {
		return fmt.Errorf("list kanji translations: %w", err)
	}
	tags, err := q.ListEntryTagsByEntryIDs(ctx, ids)
	if err != nil {
		return fmt.Errorf("list kanji tags: %w", err)
	}

	meaningsByID := groupBy(meanings, func(m sqlcgen.KanjiMeaning) int64 { return m.KanjiID })
	readingsByID := groupBy(readings, func(r sqlcgen.KanjiReading) int64 { return r.KanjiID })
	transByID := groupBy(translations, func(t sqlcgen.KanjiTranslation) int64 { return t.KanjiID })
	tagsByID := groupBy(tags, func(t sqlcgen.LexiconEntryTag) int64 { return t.EntryID })

	for _, id := range ids {
		if _, err := q.DeleteKanjiFTS(ctx, id); err != nil {
			return fmt.Errorf("delete kanji fts %d: %w", id, err)
		}
	}
	for _, core := range cores {
		params := buildKanjiFTSParams(
			core,
			meaningsByID[core.ID],
			readingsByID[core.ID],
			transByID[core.ID],
			tagsByID[core.ID],
		)
		if err := q.InsertKanjiFTS(ctx, params); err != nil {
			return fmt.Errorf("insert kanji fts %d: %w", core.ID, err)
		}
	}
	return nil
}

// DeleteKanjiFTS removes a kanji entry from kanji_fts.
func DeleteKanjiFTS(ctx context.Context, q *sqlcgen.Queries, kanjiID int64) error {
	if q == nil {
		return errors.New("search: nil queries")
	}
	if _, err := q.DeleteKanjiFTS(ctx, kanjiID); err != nil {
		return fmt.Errorf("delete kanji fts %d: %w", kanjiID, err)
	}
	return nil
}

// SyncRadicalFTS reindexes a single radical entry in radicals_fts.
func SyncRadicalFTS(ctx context.Context, q *sqlcgen.Queries, radicalID int64) error {
	return SyncRadicalFTSBatch(ctx, q, []int64{radicalID})
}

// SyncRadicalFTSBatch reindexes the given radical IDs in radicals_fts in bounded batches.
// Missing radical IDs have any stale FTS rows removed.
func SyncRadicalFTSBatch(ctx context.Context, q *sqlcgen.Queries, radicalIDs []int64) error {
	if q == nil {
		return errors.New("search: nil queries")
	}
	uniqueIDs := dedupeInt64(radicalIDs)
	if len(uniqueIDs) == 0 {
		return nil
	}

	for start := 0; start < len(uniqueIDs); start += ftsBatchSize {
		end := min(start+ftsBatchSize, len(uniqueIDs))
		if err := syncRadicalFTSChunk(ctx, q, uniqueIDs[start:end]); err != nil {
			return err
		}
	}
	return nil
}

func syncRadicalFTSChunk(ctx context.Context, q *sqlcgen.Queries, ids []int64) error {
	cores, err := q.ListRadicalsCoreByIDs(ctx, ids)
	if err != nil {
		return fmt.Errorf("list radicals core: %w", err)
	}
	translations, err := q.ListRadicalTranslationsByIDs(ctx, ids)
	if err != nil {
		return fmt.Errorf("list radical translations: %w", err)
	}
	tags, err := q.ListEntryTagsByEntryIDs(ctx, ids)
	if err != nil {
		return fmt.Errorf("list radical tags: %w", err)
	}

	transByID := groupBy(translations, func(t sqlcgen.RadicalTranslation) int64 { return t.RadicalID })
	tagsByID := groupBy(tags, func(t sqlcgen.LexiconEntryTag) int64 { return t.EntryID })

	for _, id := range ids {
		if _, err := q.DeleteRadicalFTS(ctx, id); err != nil {
			return fmt.Errorf("delete radical fts %d: %w", id, err)
		}
	}
	for _, core := range cores {
		params := buildRadicalFTSParams(core, transByID[core.ID], tagsByID[core.ID])
		if err := q.InsertRadicalFTS(ctx, params); err != nil {
			return fmt.Errorf("insert radical fts %d: %w", core.ID, err)
		}
	}
	return nil
}

// DeleteRadicalFTS removes a radical entry from radicals_fts.
func DeleteRadicalFTS(ctx context.Context, q *sqlcgen.Queries, radicalID int64) error {
	if q == nil {
		return errors.New("search: nil queries")
	}
	if _, err := q.DeleteRadicalFTS(ctx, radicalID); err != nil {
		return fmt.Errorf("delete radical fts %d: %w", radicalID, err)
	}
	return nil
}

// EnsureLexiconFTSPopulated compares lexicon table counts against FTS5 index counts
// and backfills kanji_fts and radicals_fts in batches of 250 inside WriteTx when needed.
func EnsureLexiconFTSPopulated(ctx context.Context, database *db.DB) (kanjiSynced int, radicalsSynced int, err error) {
	if database == nil {
		return 0, 0, errors.New("search: nil database")
	}

	rq := database.ReadQueries()
	needKanji, needRadicals, err := checkLexiconFTSSyncNeeded(ctx, rq)
	if err != nil {
		return 0, 0, err
	}
	if !needKanji && !needRadicals {
		return 0, 0, nil
	}

	if err := database.WriteTx(ctx, func(txQ *sqlcgen.Queries) error {
		needK, needR, err := checkLexiconFTSSyncNeeded(ctx, txQ)
		if err != nil {
			return err
		}
		if needK {
			ids, err := txQ.ListAllKanjiIDs(ctx)
			if err != nil {
				return fmt.Errorf("list all kanji ids: %w", err)
			}
			for start := 0; start < len(ids); start += ftsBatchSize {
				end := min(start+ftsBatchSize, len(ids))
				batch := ids[start:end]
				if err := SyncKanjiFTSBatch(ctx, txQ, batch); err != nil {
					return err
				}
				kanjiSynced += len(batch)
			}
		}
		if needR {
			ids, err := txQ.ListAllRadicalIDs(ctx)
			if err != nil {
				return fmt.Errorf("list all radical ids: %w", err)
			}
			for start := 0; start < len(ids); start += ftsBatchSize {
				end := min(start+ftsBatchSize, len(ids))
				batch := ids[start:end]
				if err := SyncRadicalFTSBatch(ctx, txQ, batch); err != nil {
					return err
				}
				radicalsSynced += len(batch)
			}
		}
		return nil
	}); err != nil {
		return 0, 0, err
	}

	if kanjiSynced > 0 || radicalsSynced > 0 {
		slog.InfoContext(ctx, "backfilled lexicon FTS index",
			slog.Int("kanji_synced", kanjiSynced),
			slog.Int("radicals_synced", radicalsSynced),
		)
	}
	return kanjiSynced, radicalsSynced, nil
}

func checkLexiconFTSSyncNeeded(ctx context.Context, q *sqlcgen.Queries) (needKanji bool, needRadicals bool, err error) {
	kanjiCount, err := q.CountKanji(ctx, sqlcgen.CountKanjiParams{})
	if err != nil {
		return false, false, fmt.Errorf("count kanji: %w", err)
	}
	kanjiFTSCount, err := q.CountKanjiFTS(ctx)
	if err != nil {
		return false, false, fmt.Errorf("count kanji fts: %w", err)
	}
	radicalCount, err := q.CountRadicals(ctx, sqlcgen.CountRadicalsParams{})
	if err != nil {
		return false, false, fmt.Errorf("count radicals: %w", err)
	}
	radicalFTSCount, err := q.CountRadicalsFTS(ctx)
	if err != nil {
		return false, false, fmt.Errorf("count radicals fts: %w", err)
	}
	return kanjiCount != kanjiFTSCount, radicalCount != radicalFTSCount, nil
}

func buildKanjiFTSParams(
	core sqlcgen.ListKanjiCoreByIDsRow,
	meanings []sqlcgen.KanjiMeaning,
	readings []sqlcgen.KanjiReading,
	translations []sqlcgen.KanjiTranslation,
	tags []sqlcgen.LexiconEntryTag,
) sqlcgen.InsertKanjiFTSParams {
	var (
		primaryMeanings   tokenSet
		secondaryMeanings tokenSet
		onKana            tokenSet
		onRomaji          tokenSet
		kunKana           tokenSet
		kunRomaji         tokenSet
		nanoriKana        tokenSet
		nanoriRomaji      tokenSet
		mnemonics         tokenSet
		etymology         tokenSet
		tagTokens         tokenSet
	)

	for _, m := range meanings {
		if m.IsPrimary == 1 {
			primaryMeanings.add(m.Meaning)
		} else {
			secondaryMeanings.add(m.Meaning)
		}
	}

	for _, r := range readings {
		var kanaAcc, romajiAcc *tokenSet
		switch r.ReadingType {
		case "on":
			kanaAcc, romajiAcc = &onKana, &onRomaji
		case "kun":
			kanaAcc, romajiAcc = &kunKana, &kunRomaji
		case "nanori":
			kanaAcc, romajiAcc = &nanoriKana, &nanoriRomaji
		default:
			continue
		}

		addReadingForm(kanaAcc, romajiAcc, r.Reading)
		if r.Okurigana != "" {
			addReadingForm(kanaAcc, romajiAcc, r.Reading+r.Okurigana)
		}
	}

	for _, tr := range translations {
		mnemonics.add(richtext.PlainTextFromStored(tr.MeaningMnemonic))
		mnemonics.add(richtext.PlainTextFromStored(tr.ReadingMnemonic))
		etymology.add(richtext.PlainTextFromStored(tr.EtymologyNote))
	}

	for _, tag := range tags {
		tagTokens.add(tag.Key)
		tagTokens.add(tag.Value)
	}

	return sqlcgen.InsertKanjiFTSParams{
		Rowid:             core.ID,
		Character:         core.Character,
		MeaningsPrimary:   primaryMeanings.join(),
		MeaningsSecondary: secondaryMeanings.join(),
		OnKana:            onKana.join(),
		OnRomaji:          onRomaji.join(),
		KunKana:           kunKana.join(),
		KunRomaji:         kunRomaji.join(),
		NanoriKana:        nanoriKana.join(),
		NanoriRomaji:      nanoriRomaji.join(),
		Mnemonics:         mnemonics.join(),
		Etymology:         etymology.join(),
		Tags:              tagTokens.join(),
	}
}

func buildRadicalFTSParams(
	core sqlcgen.ListRadicalsCoreByIDsRow,
	translations []sqlcgen.RadicalTranslation,
	tags []sqlcgen.LexiconEntryTag,
) sqlcgen.InsertRadicalFTSParams {
	var (
		names     tokenSet
		jpRomaji  tokenSet
		mnemonics tokenSet
		tagTokens tokenSet
	)

	for _, tr := range translations {
		names.add(tr.Name)
		mnemonics.add(richtext.PlainTextFromStored(tr.Mnemonic))
	}

	for _, rom := range KanaToRomaji(core.JapaneseName) {
		jpRomaji.add(rom)
	}

	for _, tag := range tags {
		tagTokens.add(tag.Key)
		tagTokens.add(tag.Value)
	}

	var char string
	if core.Character.Valid {
		char = core.Character.String
	}

	return sqlcgen.InsertRadicalFTSParams{
		Rowid:              core.ID,
		Character:          char,
		Slug:               core.Slug,
		Names:              names.join(),
		JapaneseName:       core.JapaneseName,
		JapaneseNameRomaji: jpRomaji.join(),
		Mnemonics:          mnemonics.join(),
		Tags:               tagTokens.join(),
	}
}

func addReadingForm(kanaAcc, romajiAcc *tokenSet, form string) {
	kanaAcc.add(form)
	for _, rom := range KanaToRomaji(form) {
		romajiAcc.add(rom)
	}
}

type tokenSet struct {
	items []string
	seen  map[string]struct{}
}

func (s *tokenSet) add(raw string) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return
	}
	if s.seen == nil {
		s.seen = make(map[string]struct{})
	}
	if _, dup := s.seen[trimmed]; dup {
		return
	}
	s.seen[trimmed] = struct{}{}
	s.items = append(s.items, trimmed)
}

func (s *tokenSet) join() string {
	return strings.Join(s.items, " ")
}

func dedupeInt64(ids []int64) []int64 {
	if len(ids) == 0 {
		return nil
	}
	out := make([]int64, 0, len(ids))
	seen := make(map[int64]struct{}, len(ids))
	for _, id := range ids {
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

func groupBy[T any](items []T, keyFn func(T) int64) map[int64][]T {
	grouped := make(map[int64][]T, len(items))
	for _, item := range items {
		k := keyFn(item)
		grouped[k] = append(grouped[k], item)
	}
	return grouped
}
