package lexiconsync

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/furigana"
	pkgjobs "github.com/vulpeculaconst/momiji/pkg/jobs"
)

const (
	stageFurigana           = "furigana"
	furiganaSourceHeuristic = "heuristic"
	furiganaPageSize        = 400
)

func (s *Service) syncFurigana(
	ctx context.Context,
	fetched map[string]FetchedSource,
	progress pkgjobs.ProgressFunc,
	stats *SyncResult,
) error {
	if err := reportProgress(ctx, progress, stageFurigana, 0, 0); err != nil {
		return err
	}

	rq := s.db.ReadQueries()

	var jmdictFurigana map[FuriganaPairKey][]furigana.Segment
	if furiganaSrc, ok := fetched[SourceKeyJMdictFurigana]; ok {
		neededPairs, err := collectNeededFuriganaPairs(ctx, rq)
		if err != nil {
			return err
		}
		if len(neededPairs) > 0 {
			jmdictFurigana, err = ParseJMdictFurigana(furiganaSrc.Data, neededPairs)
			if err != nil {
				return fmt.Errorf("parse jmdict_furigana: %w", err)
			}
		}
		// Release archive buffer immediately after parsing.
		furiganaSrc.Data = nil
		fetched[SourceKeyJMdictFurigana] = furiganaSrc
	} else {
		s.logger.InfoContext(ctx, "jmdict_furigana source absent; using heuristic alignment")
	}

	kanjiIDByChar, kanjiReadings, err := loadKanjiAlignmentContext(ctx, rq)
	if err != nil {
		return err
	}

	var (
		afterID   int64
		processed int
	)
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		ids, err := rq.ListVocabIDsWithKanjiPage(ctx, sqlcgen.ListVocabIDsWithKanjiPageParams{
			AfterVocabID: afterID,
			Limit:        vocabSyncBatchSize,
		})
		if err != nil {
			return fmt.Errorf("list vocab ids for furigana alignment: %w", err)
		}
		if len(ids) == 0 {
			break
		}
		afterID = ids[len(ids)-1]

		pairs, err := rq.ListVocabAlignmentPairsByVocabIDs(ctx, ids)
		if err != nil {
			return fmt.Errorf("list vocab alignment pairs: %w", err)
		}
		pairsByVocab := make(map[int64][]sqlcgen.ListVocabAlignmentPairsByVocabIDsRow, len(ids))
		for _, p := range pairs {
			pairsByVocab[p.VocabID] = append(pairsByVocab[p.VocabID], p)
		}

		var batchAligned, batchHeuristic int
		err = s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
			batchAligned = 0
			batchHeuristic = 0
			for _, vocabID := range ids {
				if _, delErr := q.DeleteVocabFuriganaByVocabID(ctx, vocabID); delErr != nil {
					return fmt.Errorf("delete vocab furigana (vocab_id=%d): %w", vocabID, delErr)
				}
				for _, pair := range pairsByVocab[vocabID] {
					key := makeFuriganaPairKey(pair.Form, pair.Reading)
					var (
						segs    []furigana.Segment
						aligned []furigana.AlignedKanjiReading
						source  string
						isIrreg bool
					)
					if matched, ok := jmdictFurigana[key]; ok {
						source = SourceKeyJMdictFurigana
						segs = matched
						aligned, isIrreg = furigana.ExtractKanjiReadings(segs, kanjiIDByChar, kanjiReadings)
						batchAligned++
					} else {
						source = furiganaSourceHeuristic
						var heurIrreg, extIrreg bool
						segs, heurIrreg = furigana.AlignHeuristic(pair.Form, pair.Reading, kanjiReadings)
						aligned, extIrreg = furigana.ExtractKanjiReadings(segs, kanjiIDByChar, kanjiReadings)
						isIrreg = heurIrreg || extIrreg
						batchHeuristic++
					}

					segsJSON, mErr := marshalFuriganaSegmentsJSON(segs)
					if mErr != nil {
						return mErr
					}
					if err := q.UpsertVocabFurigana(ctx, sqlcgen.UpsertVocabFuriganaParams{
						VocabID:      vocabID,
						FormID:       pair.FormID,
						ReadingID:    pair.ReadingID,
						SegmentsJson: segsJSON,
						Source:       source,
						IsIrregular:  boolToInt64(isIrreg),
					}); err != nil {
						return fmt.Errorf("upsert vocab furigana (vocab_id=%d, form_id=%d, reading_id=%d): %w", vocabID, pair.FormID, pair.ReadingID, err)
					}
					for _, ar := range aligned {
						if err := q.InsertVocabKanjiReading(ctx, sqlcgen.InsertVocabKanjiReadingParams{
							VocabID:       vocabID,
							FormID:        pair.FormID,
							ReadingID:     pair.ReadingID,
							KanjiID:       ar.KanjiID,
							CharIndex:     int64(ar.CharIndex),
							ReadingKana:   ar.ReadingKana,
							ReadingNorm:   ar.ReadingNorm,
							Okurigana:     ar.Okurigana,
							ReadingType:   sql.NullString{String: ar.ReadingType, Valid: ar.ReadingType != ""},
							IsIrregular:   boolToInt64(ar.IsIrregular),
							InPrimaryPair: pair.InPrimaryPair,
							Source:        source,
						}); err != nil {
							return fmt.Errorf("insert vocab kanji reading (vocab_id=%d, kanji_id=%d, idx=%d): %w", vocabID, ar.KanjiID, ar.CharIndex, err)
						}
					}
				}
			}
			return nil
		})
		if err != nil {
			return fmt.Errorf("write vocab furigana batch (after_id=%d): %w", afterID, err)
		}

		stats.VocabFuriganaAligned += batchAligned
		stats.VocabFuriganaHeuristic += batchHeuristic
		processed += len(ids)
		if err := reportProgress(ctx, progress, stageFurigana, processed, 0); err != nil {
			return err
		}
	}

	return nil
}

func collectNeededFuriganaPairs(ctx context.Context, rq *sqlcgen.Queries) (map[FuriganaPairKey]struct{}, error) {
	needed := make(map[FuriganaPairKey]struct{})
	var afterID int64
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		ids, err := rq.ListVocabIDsWithKanjiPage(ctx, sqlcgen.ListVocabIDsWithKanjiPageParams{
			AfterVocabID: afterID,
			Limit:        furiganaPageSize,
		})
		if err != nil {
			return nil, fmt.Errorf("list vocab ids for needed furigana pairs: %w", err)
		}
		if len(ids) == 0 {
			break
		}
		afterID = ids[len(ids)-1]

		pairs, err := rq.ListVocabAlignmentPairsByVocabIDs(ctx, ids)
		if err != nil {
			return nil, fmt.Errorf("list alignment pairs for filter: %w", err)
		}
		for _, p := range pairs {
			if !strings.ContainsFunc(p.Form, furigana.IsKanjiRune) {
				continue
			}
			key := makeFuriganaPairKey(p.Form, p.Reading)
			if key.Form != "" && key.Reading != "" {
				needed[key] = struct{}{}
			}
		}
	}
	return needed, nil
}

func loadKanjiAlignmentContext(
	ctx context.Context,
	rq *sqlcgen.Queries,
) (map[string]int64, map[string][]furigana.KanjiReadingSpec, error) {
	charRows, err := rq.ListAllKanjiCharIDs(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("list kanji char ids for alignment: %w", err)
	}
	kanjiIDByChar := make(map[string]int64, len(charRows))
	for _, r := range charRows {
		kanjiIDByChar[r.Character] = r.ID
	}

	readingRows, err := rq.ListAllKanjiReadingsForSync(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("list kanji readings for alignment: %w", err)
	}
	kanjiReadings := make(map[string][]furigana.KanjiReadingSpec, len(charRows))
	for _, r := range readingRows {
		kanjiReadings[r.Character] = append(kanjiReadings[r.Character], furigana.KanjiReadingSpec{
			Type:      r.ReadingType,
			Reading:   r.Reading,
			Okurigana: r.Okurigana,
		})
	}
	return kanjiIDByChar, kanjiReadings, nil
}
