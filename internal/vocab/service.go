package vocab

import (
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/furigana"
	"github.com/vulpeculaconst/momiji/internal/search"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

const (
	vocabKind       = "vocab"
	maxFreqSortKey  = int64(2147483647)
	sqlBatchSize    = 400
	cursorVersion   = "v1"
	maxPrimaryGloss = 6
	maxSummaryPOS   = 6
)

// Service implements domain logic for canonical vocabulary entries.
type Service struct {
	db                *db.DB
	publicLexiconRead bool
}

// NewService constructs a vocab Service backed by database.
func NewService(database *db.DB, publicLexiconRead bool) *Service {
	return &Service{
		db:                database,
		publicLexiconRead: publicLexiconRead,
	}
}

func (s *Service) List(ctx context.Context, actor authz.Principal, filter ListFilter) (ListResult, error) {
	if err := authz.CanReadCanonicalLexicon(actor, s.publicLexiconRead); err != nil {
		return ListResult{}, err
	}

	if len(strings.TrimSpace(filter.Cursor)) > MaxCursorLength {
		return ListResult{}, ErrInvalidCursor
	}

	normFilter, issues := validateListFilter(filter)
	if len(issues) > 0 {
		return ListResult{}, &ValidationError{Issues: issues}
	}

	resolvedSort := normFilter.sort
	if resolvedSort == "" {
		if normFilter.query != "" {
			resolvedSort = SortByRelevance
		} else {
			resolvedSort = SortByFrequency
		}
	}
	resolvedOrder := normFilter.order
	if resolvedSort == SortByRelevance {
		resolvedOrder = ""
	} else if resolvedOrder == "" {
		resolvedOrder = resolvedSort.DefaultOrder()
	}

	cursorPubID := ""
	if normFilter.cursor != "" {
		var err error
		cursorPubID, err = decodeCursor(normFilter.cursor, resolvedSort, resolvedOrder)
		if err != nil {
			return ListResult{}, err
		}
	}

	compiled := search.CompileVocabQuery(normFilter.query)
	useFTS := compiled.FTSQuery != ""

	var result ListResult
	err := s.db.ReadTx(ctx, func(rq *sqlcgen.Queries) error {
		var kanjiInternalID sql.NullInt64
		if normFilter.kanjiID != "" {
			entry, err := rq.GetLexiconEntryByPublicID(ctx, normFilter.kanjiID)
			if err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					result = ListResult{Items: []ListItem{}}
					return nil
				}
				return fmt.Errorf("resolve kanji filter id: %w", err)
			}
			if entry.Kind != "kanji" {
				result = ListResult{Items: []ListItem{}}
				return nil
			}
			kanjiInternalID = sql.NullInt64{Int64: entry.ID, Valid: true}
		}

		var cursorID sql.NullInt64
		var cursorIsCommon sql.NullInt64
		var cursorFreqKey sql.NullInt64
		var cursorHasFreq sql.NullInt64
		var cursorHasJLPT sql.NullInt64
		var cursorJLPT sql.NullInt64
		var cursorTier sql.NullInt64
		var cursorPublicID sql.NullString

		if cursorPubID != "" {
			if resolvedSort == SortByID {
				cursorPublicID = sql.NullString{String: cursorPubID, Valid: true}
			} else {
				cRow, err := rq.GetVocabByPublicID(ctx, cursorPubID)
				if err != nil {
					if errors.Is(err, sql.ErrNoRows) {
						return ErrInvalidCursor
					}
					return fmt.Errorf("resolve cursor vocab: %w", err)
				}
				cursorID = sql.NullInt64{Int64: cRow.ID, Valid: true}
				cursorIsCommon = sql.NullInt64{Int64: cRow.IsCommon, Valid: true}
				cursorFreqKey = sql.NullInt64{Int64: cRow.FrequencySortKey, Valid: true}
				if cRow.FrequencyRank.Valid {
					cursorHasFreq = sql.NullInt64{Int64: 1, Valid: true}
					if resolvedSort == SortByFrequency && resolvedOrder == SortOrderDesc {
						cursorFreqKey = sql.NullInt64{Int64: cRow.FrequencyRank.Int64, Valid: true}
					}
				} else {
					cursorHasFreq = sql.NullInt64{Int64: 0, Valid: true}
				}
				if cRow.JlptLevel.Valid {
					cursorHasJLPT = sql.NullInt64{Int64: 1, Valid: true}
					cursorJLPT = sql.NullInt64{Int64: cRow.JlptLevel.Int64, Valid: true}
				} else {
					cursorHasJLPT = sql.NullInt64{Int64: 0, Valid: true}
					if resolvedOrder == SortOrderAsc {
						cursorJLPT = sql.NullInt64{Int64: 99, Valid: true}
					} else {
						cursorJLPT = sql.NullInt64{Int64: 0, Valid: true}
					}
				}
				if resolvedSort == SortByRelevance {
					cursorTier = sql.NullInt64{Int64: computeVocabMatchTier(cRow.DisplayForm, cRow.PrimaryReading, compiled), Valid: true}
				}
			}
		}

		var total int64
		var err error
		if useFTS {
			total, err = rq.CountSearchVocab(ctx, sqlcgen.CountSearchVocabParams{
				FtsQuery:   compiled.FTSQuery,
				CommonOnly: normFilter.commonOnly,
				PosMask:    normFilter.posMask,
				JlptMask:   normFilter.jlptMask,
				KanjiID:    kanjiInternalID,
				TagKey:     normFilter.tagKey,
				TagValue:   normFilter.tagValue,
			})
		} else {
			total, err = rq.CountVocab(ctx, sqlcgen.CountVocabParams{
				CommonOnly: normFilter.commonOnly,
				PosMask:    normFilter.posMask,
				JlptMask:   normFilter.jlptMask,
				KanjiID:    kanjiInternalID,
				TagKey:     normFilter.tagKey,
				TagValue:   normFilter.tagValue,
			})
		}
		if err != nil {
			return fmt.Errorf("count vocab: %w", err)
		}
		if total == 0 {
			result = ListResult{Items: []ListItem{}}
			return nil
		}

		fetchLimit := int64(normFilter.limit + 1)
		var orderedIDs []int64

		if useFTS {
			switch {
			case resolvedSort == SortByRelevance:
				rows, err := rq.SearchVocabRelevance(ctx, sqlcgen.SearchVocabRelevanceParams{
					FtsQuery:       compiled.FTSQuery,
					ExactText:      compiled.ExactText,
					ExactKana:      compiled.ExactKana,
					CommonOnly:     normFilter.commonOnly,
					PosMask:        normFilter.posMask,
					JlptMask:       normFilter.jlptMask,
					KanjiID:        kanjiInternalID,
					TagKey:         normFilter.tagKey,
					TagValue:       normFilter.tagValue,
					CursorID:       cursorID,
					CursorTier:     cursorTier,
					CursorIsCommon: cursorIsCommon,
					CursorFreqKey:  cursorFreqKey,
					Limit:          fetchLimit,
				})
				if err != nil {
					return fmt.Errorf("search vocab relevance: %w", err)
				}
				for _, r := range rows {
					orderedIDs = append(orderedIDs, r.ID)
				}
			case resolvedSort == SortByFrequency && resolvedOrder == SortOrderDesc:
				rows, err := rq.SearchVocabByFrequencyDesc(ctx, sqlcgen.SearchVocabByFrequencyDescParams{
					FtsQuery:       compiled.FTSQuery,
					CommonOnly:     normFilter.commonOnly,
					PosMask:        normFilter.posMask,
					JlptMask:       normFilter.jlptMask,
					KanjiID:        kanjiInternalID,
					TagKey:         normFilter.tagKey,
					TagValue:       normFilter.tagValue,
					CursorID:       cursorID,
					CursorIsCommon: cursorIsCommon,
					CursorHasFreq:  cursorHasFreq,
					CursorFreqKey:  cursorFreqKey,
					Limit:          fetchLimit,
				})
				if err != nil {
					return fmt.Errorf("search vocab frequency desc: %w", err)
				}
				for _, r := range rows {
					orderedIDs = append(orderedIDs, r.ID)
				}
			case resolvedSort == SortByJLPT && resolvedOrder == SortOrderAsc:
				rows, err := rq.SearchVocabByJLPTAsc(ctx, sqlcgen.SearchVocabByJLPTAscParams{
					FtsQuery:       compiled.FTSQuery,
					CommonOnly:     normFilter.commonOnly,
					PosMask:        normFilter.posMask,
					JlptMask:       normFilter.jlptMask,
					KanjiID:        kanjiInternalID,
					TagKey:         normFilter.tagKey,
					TagValue:       normFilter.tagValue,
					CursorID:       cursorID,
					CursorHasJlpt:  cursorHasJLPT,
					CursorJlpt:     cursorJLPT,
					CursorIsCommon: cursorIsCommon,
					CursorFreqKey:  cursorFreqKey,
					Limit:          fetchLimit,
				})
				if err != nil {
					return fmt.Errorf("search vocab jlpt asc: %w", err)
				}
				for _, r := range rows {
					orderedIDs = append(orderedIDs, r.ID)
				}
			case resolvedSort == SortByJLPT && resolvedOrder == SortOrderDesc:
				rows, err := rq.SearchVocabByJLPTDesc(ctx, sqlcgen.SearchVocabByJLPTDescParams{
					FtsQuery:       compiled.FTSQuery,
					CommonOnly:     normFilter.commonOnly,
					PosMask:        normFilter.posMask,
					JlptMask:       normFilter.jlptMask,
					KanjiID:        kanjiInternalID,
					TagKey:         normFilter.tagKey,
					TagValue:       normFilter.tagValue,
					CursorID:       cursorID,
					CursorHasJlpt:  cursorHasJLPT,
					CursorJlpt:     cursorJLPT,
					CursorIsCommon: cursorIsCommon,
					CursorFreqKey:  cursorFreqKey,
					Limit:          fetchLimit,
				})
				if err != nil {
					return fmt.Errorf("search vocab jlpt desc: %w", err)
				}
				for _, r := range rows {
					orderedIDs = append(orderedIDs, r.ID)
				}
			case resolvedSort == SortByID && resolvedOrder == SortOrderAsc:
				rows, err := rq.SearchVocabByIDAsc(ctx, sqlcgen.SearchVocabByIDAscParams{
					FtsQuery:       compiled.FTSQuery,
					CommonOnly:     normFilter.commonOnly,
					PosMask:        normFilter.posMask,
					JlptMask:       normFilter.jlptMask,
					KanjiID:        kanjiInternalID,
					TagKey:         normFilter.tagKey,
					TagValue:       normFilter.tagValue,
					CursorPublicID: cursorPublicID,
					Limit:          fetchLimit,
				})
				if err != nil {
					return fmt.Errorf("search vocab id asc: %w", err)
				}
				for _, r := range rows {
					orderedIDs = append(orderedIDs, r.ID)
				}
			case resolvedSort == SortByID && resolvedOrder == SortOrderDesc:
				rows, err := rq.SearchVocabByIDDesc(ctx, sqlcgen.SearchVocabByIDDescParams{
					FtsQuery:       compiled.FTSQuery,
					CommonOnly:     normFilter.commonOnly,
					PosMask:        normFilter.posMask,
					JlptMask:       normFilter.jlptMask,
					KanjiID:        kanjiInternalID,
					TagKey:         normFilter.tagKey,
					TagValue:       normFilter.tagValue,
					CursorPublicID: cursorPublicID,
					Limit:          fetchLimit,
				})
				if err != nil {
					return fmt.Errorf("search vocab id desc: %w", err)
				}
				for _, r := range rows {
					orderedIDs = append(orderedIDs, r.ID)
				}
			default:
				rows, err := rq.SearchVocabByFrequencyAsc(ctx, sqlcgen.SearchVocabByFrequencyAscParams{
					FtsQuery:       compiled.FTSQuery,
					CommonOnly:     normFilter.commonOnly,
					PosMask:        normFilter.posMask,
					JlptMask:       normFilter.jlptMask,
					KanjiID:        kanjiInternalID,
					TagKey:         normFilter.tagKey,
					TagValue:       normFilter.tagValue,
					CursorID:       cursorID,
					CursorIsCommon: cursorIsCommon,
					CursorFreqKey:  cursorFreqKey,
					Limit:          fetchLimit,
				})
				if err != nil {
					return fmt.Errorf("search vocab frequency: %w", err)
				}
				for _, r := range rows {
					orderedIDs = append(orderedIDs, r.ID)
				}
			}
		} else {
			switch {
			case resolvedSort == SortByFrequency && resolvedOrder == SortOrderDesc:
				rows, err := rq.ListVocabByFrequencyDesc(ctx, sqlcgen.ListVocabByFrequencyDescParams{
					CommonOnly:     normFilter.commonOnly,
					PosMask:        normFilter.posMask,
					JlptMask:       normFilter.jlptMask,
					KanjiID:        kanjiInternalID,
					TagKey:         normFilter.tagKey,
					TagValue:       normFilter.tagValue,
					CursorID:       cursorID,
					CursorIsCommon: cursorIsCommon,
					CursorHasFreq:  cursorHasFreq,
					CursorFreqKey:  cursorFreqKey,
					Limit:          fetchLimit,
				})
				if err != nil {
					return fmt.Errorf("list vocab frequency desc: %w", err)
				}
				for _, r := range rows {
					orderedIDs = append(orderedIDs, r.ID)
				}
			case resolvedSort == SortByJLPT && resolvedOrder == SortOrderAsc:
				rows, err := rq.ListVocabByJLPTAsc(ctx, sqlcgen.ListVocabByJLPTAscParams{
					CommonOnly:     normFilter.commonOnly,
					PosMask:        normFilter.posMask,
					JlptMask:       normFilter.jlptMask,
					KanjiID:        kanjiInternalID,
					TagKey:         normFilter.tagKey,
					TagValue:       normFilter.tagValue,
					CursorID:       cursorID,
					CursorHasJlpt:  cursorHasJLPT,
					CursorJlpt:     cursorJLPT,
					CursorIsCommon: cursorIsCommon,
					CursorFreqKey:  cursorFreqKey,
					Limit:          fetchLimit,
				})
				if err != nil {
					return fmt.Errorf("list vocab jlpt asc: %w", err)
				}
				for _, r := range rows {
					orderedIDs = append(orderedIDs, r.ID)
				}
			case resolvedSort == SortByJLPT && resolvedOrder == SortOrderDesc:
				rows, err := rq.ListVocabByJLPTDesc(ctx, sqlcgen.ListVocabByJLPTDescParams{
					CommonOnly:     normFilter.commonOnly,
					PosMask:        normFilter.posMask,
					JlptMask:       normFilter.jlptMask,
					KanjiID:        kanjiInternalID,
					TagKey:         normFilter.tagKey,
					TagValue:       normFilter.tagValue,
					CursorID:       cursorID,
					CursorHasJlpt:  cursorHasJLPT,
					CursorJlpt:     cursorJLPT,
					CursorIsCommon: cursorIsCommon,
					CursorFreqKey:  cursorFreqKey,
					Limit:          fetchLimit,
				})
				if err != nil {
					return fmt.Errorf("list vocab jlpt desc: %w", err)
				}
				for _, r := range rows {
					orderedIDs = append(orderedIDs, r.ID)
				}
			case resolvedSort == SortByID && resolvedOrder == SortOrderAsc:
				rows, err := rq.ListVocabByIDAsc(ctx, sqlcgen.ListVocabByIDAscParams{
					CommonOnly:     normFilter.commonOnly,
					PosMask:        normFilter.posMask,
					JlptMask:       normFilter.jlptMask,
					KanjiID:        kanjiInternalID,
					TagKey:         normFilter.tagKey,
					TagValue:       normFilter.tagValue,
					CursorPublicID: cursorPublicID,
					Limit:          fetchLimit,
				})
				if err != nil {
					return fmt.Errorf("list vocab id asc: %w", err)
				}
				for _, r := range rows {
					orderedIDs = append(orderedIDs, r.ID)
				}
			case resolvedSort == SortByID && resolvedOrder == SortOrderDesc:
				rows, err := rq.ListVocabByIDDesc(ctx, sqlcgen.ListVocabByIDDescParams{
					CommonOnly:     normFilter.commonOnly,
					PosMask:        normFilter.posMask,
					JlptMask:       normFilter.jlptMask,
					KanjiID:        kanjiInternalID,
					TagKey:         normFilter.tagKey,
					TagValue:       normFilter.tagValue,
					CursorPublicID: cursorPublicID,
					Limit:          fetchLimit,
				})
				if err != nil {
					return fmt.Errorf("list vocab id desc: %w", err)
				}
				for _, r := range rows {
					orderedIDs = append(orderedIDs, r.ID)
				}
			default:
				rows, err := rq.ListVocabByFrequencyAsc(ctx, sqlcgen.ListVocabByFrequencyAscParams{
					CommonOnly:     normFilter.commonOnly,
					PosMask:        normFilter.posMask,
					JlptMask:       normFilter.jlptMask,
					KanjiID:        kanjiInternalID,
					TagKey:         normFilter.tagKey,
					TagValue:       normFilter.tagValue,
					CursorID:       cursorID,
					CursorIsCommon: cursorIsCommon,
					CursorFreqKey:  cursorFreqKey,
					Limit:          fetchLimit,
				})
				if err != nil {
					return fmt.Errorf("list vocab frequency asc: %w", err)
				}
				for _, r := range rows {
					orderedIDs = append(orderedIDs, r.ID)
				}
			}
		}

		hasNext := len(orderedIDs) > normFilter.limit
		if hasNext {
			orderedIDs = orderedIDs[:normFilter.limit]
		}

		items, err := hydrateListItems(ctx, rq, orderedIDs, normFilter.locale)
		if err != nil {
			return err
		}

		nextCursor := ""
		if hasNext && len(items) > 0 {
			nextCursor = encodeCursor(items[len(items)-1].ID, resolvedSort, resolvedOrder)
		}
		result = ListResult{
			Items:      items,
			Total:      int(total),
			NextCursor: nextCursor,
		}
		return nil
	})
	if err != nil {
		return ListResult{}, err
	}
	return result, nil
}

func (s *Service) Get(ctx context.Context, actor authz.Principal, publicID, locale string) (Vocab, error) {
	if err := authz.CanReadCanonicalLexicon(actor, s.publicLexiconRead); err != nil {
		return Vocab{}, err
	}
	if !publicid.IsValid(publicID) {
		return Vocab{}, ErrInvalidID
	}
	normLocale, err := normalizeLocale(locale)
	if err != nil {
		return Vocab{}, err
	}

	var out Vocab
	err = s.db.ReadTx(ctx, func(rq *sqlcgen.Queries) error {
		row, err := rq.GetVocabByPublicID(ctx, publicID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrNotFound
			}
			return fmt.Errorf("get vocab by public id: %w", err)
		}
		out, err = hydrateVocabDetail(ctx, rq, row, normLocale)
		return err
	})
	if err != nil {
		return Vocab{}, err
	}
	return out, nil
}

func (s *Service) Create(ctx context.Context, actor authz.Principal, input CreateInput) (Vocab, error) {
	if err := authz.CanWriteCanonicalLexicon(actor); err != nil {
		return Vocab{}, err
	}
	normData, issues := normalizeAndValidateWrite(input)
	if len(issues) > 0 {
		return Vocab{}, &ValidationError{Issues: issues}
	}

	pubID, err := publicid.New()
	if err != nil {
		return Vocab{}, fmt.Errorf("generate vocab public id: %w", err)
	}

	var out Vocab
	err = s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		entry, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{
			PublicID: pubID,
			Kind:     vocabKind,
		})
		if err != nil {
			return fmt.Errorf("create lexicon entry: %w", err)
		}

		freqSortKey := maxFreqSortKey
		if normData.freqRank != nil {
			freqSortKey = int64(*normData.freqRank)
		}
		if _, err := q.CreateVocab(ctx, sqlcgen.CreateVocabParams{
			ID:               entry.ID,
			DisplayForm:      normData.displayForm,
			PrimaryReading:   normData.primaryReading,
			IsCommon:         boolToInt64(normData.isCommon),
			UsuallyKana:      boolToInt64(normData.usuallyKana),
			FrequencyRank:    nullIntPtr64(normData.freqRank),
			FrequencySortKey: freqSortKey,
			JlptLevel:        nullIntPtr64(normData.jlptLevel),
			PosMask:          normData.posMask,
		}); err != nil {
			return fmt.Errorf("create vocab: %w", err)
		}

		if err := replaceVocabChildren(ctx, q, entry.ID, normData); err != nil {
			return err
		}
		if err := alignVocabFurigana(ctx, q, entry.ID); err != nil {
			return err
		}
		if err := search.SyncVocabFTS(ctx, q, entry.ID); err != nil {
			return fmt.Errorf("sync vocab fts: %w", err)
		}
		row, err := q.GetVocabByPublicID(ctx, pubID)
		if err != nil {
			return fmt.Errorf("reload created vocab: %w", err)
		}
		out, err = hydrateVocabDetail(ctx, q, row, DefaultLocale)
		return err
	})
	if err != nil {
		return Vocab{}, err
	}
	return out, nil
}

func (s *Service) Patch(ctx context.Context, actor authz.Principal, publicID string, patch PatchInput) (Vocab, error) {
	if err := authz.CanWriteCanonicalLexicon(actor); err != nil {
		return Vocab{}, err
	}
	if !publicid.IsValid(publicID) {
		return Vocab{}, ErrInvalidID
	}

	var out Vocab
	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		row, err := q.GetVocabByPublicID(ctx, publicID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrNotFound
			}
			return fmt.Errorf("get vocab for patch: %w", err)
		}
		existing, err := hydrateVocabDetail(ctx, q, row, DefaultLocale)
		if err != nil {
			return err
		}

		merged := mergePatchIntoCreateInput(existing, patch)
		normData, issues := normalizeAndValidateWrite(merged)
		if len(issues) > 0 {
			return &ValidationError{Issues: issues}
		}

		freqSortKey := maxFreqSortKey
		if normData.freqRank != nil {
			freqSortKey = int64(*normData.freqRank)
		}
		affected, err := q.UpdateVocab(ctx, sqlcgen.UpdateVocabParams{
			ID:               row.ID,
			DisplayForm:      normData.displayForm,
			PrimaryReading:   normData.primaryReading,
			IsCommon:         boolToInt64(normData.isCommon),
			UsuallyKana:      boolToInt64(normData.usuallyKana),
			FrequencyRank:    nullIntPtr64(normData.freqRank),
			FrequencySortKey: freqSortKey,
			JlptLevel:        nullIntPtr64(normData.jlptLevel),
			PosMask:          normData.posMask,
		})
		if err != nil {
			return fmt.Errorf("update vocab: %w", err)
		}
		if affected == 0 {
			return ErrNotFound
		}
		if _, err := q.TouchLexiconEntry(ctx, row.ID); err != nil {
			return fmt.Errorf("touch vocab entry: %w", err)
		}

		if err := replaceVocabChildren(ctx, q, row.ID, normData); err != nil {
			return err
		}
		if err := alignVocabFurigana(ctx, q, row.ID); err != nil {
			return err
		}
		if err := search.SyncVocabFTS(ctx, q, row.ID); err != nil {
			return fmt.Errorf("sync vocab fts: %w", err)
		}
		updatedRow, err := q.GetVocabByPublicID(ctx, publicID)
		if err != nil {
			return fmt.Errorf("reload patched vocab: %w", err)
		}
		out, err = hydrateVocabDetail(ctx, q, updatedRow, DefaultLocale)
		return err
	})
	if err != nil {
		return Vocab{}, err
	}
	return out, nil
}

const furiganaSourceHeuristic = "heuristic"

func alignVocabFurigana(ctx context.Context, q *sqlcgen.Queries, vocabID int64) error {
	if _, err := q.DeleteVocabFuriganaByVocabID(ctx, vocabID); err != nil {
		return fmt.Errorf("delete vocab furigana: %w", err)
	}
	pairs, err := q.ListVocabAlignmentPairsByVocabIDs(ctx, []int64{vocabID})
	if err != nil {
		return fmt.Errorf("list vocab alignment pairs: %w", err)
	}
	if len(pairs) == 0 {
		return nil
	}

	var chars []string
	seenChar := make(map[string]struct{})
	for _, p := range pairs {
		for _, r := range p.Form {
			if !furigana.IsKanjiRune(r) {
				continue
			}
			ch := string(r)
			if _, exists := seenChar[ch]; !exists {
				seenChar[ch] = struct{}{}
				chars = append(chars, ch)
			}
		}
	}

	kanjiIDByChar := make(map[string]int64, len(chars))
	var kanjiIDs []int64
	for chunk := range slices.Chunk(chars, sqlBatchSize) {
		kRows, err := q.ListKanjiByCharacters(ctx, chunk)
		if err != nil {
			return fmt.Errorf("list kanji for furigana alignment: %w", err)
		}
		for _, kr := range kRows {
			kanjiIDByChar[kr.Character] = kr.ID
			kanjiIDs = append(kanjiIDs, kr.ID)
		}
	}

	charByKanjiID := make(map[int64]string, len(kanjiIDByChar))
	for ch, id := range kanjiIDByChar {
		charByKanjiID[id] = ch
	}
	kanjiReadings := make(map[string][]furigana.KanjiReadingSpec, len(kanjiIDByChar))
	for chunk := range slices.Chunk(kanjiIDs, sqlBatchSize) {
		rRows, err := q.ListKanjiReadingsByKanjiIDs(ctx, chunk)
		if err != nil {
			return fmt.Errorf("list kanji readings for furigana alignment: %w", err)
		}
		for _, rr := range rRows {
			if ch, ok := charByKanjiID[rr.KanjiID]; ok {
				kanjiReadings[ch] = append(kanjiReadings[ch], furigana.KanjiReadingSpec{
					Type:      rr.ReadingType,
					Reading:   rr.Reading,
					Okurigana: rr.Okurigana,
				})
			}
		}
	}

	for _, pair := range pairs {
		segs, heurIrreg := furigana.AlignHeuristic(pair.Form, pair.Reading, kanjiReadings)
		aligned, extIrreg := furigana.ExtractKanjiReadings(segs, kanjiIDByChar, kanjiReadings)
		segsJSON, err := marshalFuriganaSegmentsJSON(segs)
		if err != nil {
			return err
		}
		if err := q.UpsertVocabFurigana(ctx, sqlcgen.UpsertVocabFuriganaParams{
			VocabID:      vocabID,
			FormID:       pair.FormID,
			ReadingID:    pair.ReadingID,
			SegmentsJson: segsJSON,
			Source:       furiganaSourceHeuristic,
			IsIrregular:  boolToInt64(heurIrreg || extIrreg),
		}); err != nil {
			return fmt.Errorf("upsert vocab furigana: %w", err)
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
				Source:        furiganaSourceHeuristic,
			}); err != nil {
				return fmt.Errorf("insert vocab kanji reading: %w", err)
			}
		}
	}
	return nil
}

func (s *Service) Delete(ctx context.Context, actor authz.Principal, publicID string) error {
	if err := authz.CanWriteCanonicalLexicon(actor); err != nil {
		return err
	}
	if !publicid.IsValid(publicID) {
		return ErrInvalidID
	}

	return s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		row, err := q.GetVocabByPublicID(ctx, publicID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrNotFound
			}
			return fmt.Errorf("get vocab for delete: %w", err)
		}
		affected, err := q.DeleteLexiconEntryByPublicID(ctx, sqlcgen.DeleteLexiconEntryByPublicIDParams{
			PublicID: publicID,
			Kind:     vocabKind,
		})
		if err != nil {
			return fmt.Errorf("delete vocab entry: %w", err)
		}
		if affected == 0 {
			return ErrNotFound
		}
		if err := search.DeleteVocabFTS(ctx, q, row.ID); err != nil {
			return fmt.Errorf("delete vocab fts: %w", err)
		}
		return nil
	})
}

func mergePatchIntoCreateInput(existing Vocab, patch PatchInput) CreateInput {
	forms := make([]FormInput, 0, len(existing.Forms))
	for _, f := range existing.Forms {
		forms = append(forms, FormInput{
			Text: f.Text, IsPrimary: f.IsPrimary, IsCommon: f.IsCommon,
			IsSearchOnly: f.IsSearchOnly, InfoTags: f.InfoTags, PriorityTags: f.PriorityTags,
		})
	}
	readings := make([]ReadingInput, 0, len(existing.Readings))
	for _, r := range existing.Readings {
		readings = append(readings, ReadingInput{
			Text: r.Text, IsPrimary: r.IsPrimary, IsCommon: r.IsCommon,
			IsSearchOnly: r.IsSearchOnly, NoKanji: r.NoKanji,
			InfoTags: r.InfoTags, PriorityTags: r.PriorityTags, AppliesToForms: r.AppliesToForms,
		})
	}
	senses := make([]SenseInput, 0, len(existing.Senses))
	for _, s := range existing.Senses {
		gMap := make(map[string][]GlossInput, len(s.GlossesByLocale))
		for loc, list := range s.GlossesByLocale {
			gList := make([]GlossInput, 0, len(list))
			for _, g := range list {
				gList = append(gList, GlossInput{Text: g.Text, IsExpl: g.IsExpl})
			}
			gMap[loc] = gList
		}
		senses = append(senses, SenseInput{
			POS: s.POS, Misc: s.Misc, Field: s.Field, Dialect: s.Dialect,
			AppliesToForms: s.AppliesToForms, AppliesToReadings: s.AppliesToReadings, Glosses: gMap,
		})
	}
	translations := make(map[string]TranslationInput, len(existing.Translations))
	for loc, tr := range existing.Translations {
		translations[loc] = TranslationInput{
			MeaningMnemonic: tr.MeaningMnemonic,
			ReadingMnemonic: tr.ReadingMnemonic,
			UsageNote:       tr.UsageNote,
		}
	}
	tags := slices.Clone(existing.Tags)
	isCommon := existing.IsCommon
	usuallyKana := existing.UsuallyKana
	freqRank := existing.FrequencyRank
	jlptLevel := existing.JLPTLevel

	if patch.Forms != nil {
		forms = *patch.Forms
	}
	if patch.Readings != nil {
		readings = *patch.Readings
	}
	if patch.Senses != nil {
		senses = *patch.Senses
	}
	if patch.Translations != nil {
		translations = *patch.Translations
	}
	if patch.Tags != nil {
		tags = *patch.Tags
	}
	if patch.IsCommon != nil {
		isCommon = *patch.IsCommon
	}
	if patch.UsuallyKana != nil {
		usuallyKana = *patch.UsuallyKana
	}
	if patch.FrequencyRank.Set {
		if patch.FrequencyRank.Null {
			freqRank = nil
		} else {
			v := patch.FrequencyRank.Value
			freqRank = &v
		}
	}
	if patch.JLPTLevel.Set {
		if patch.JLPTLevel.Null {
			jlptLevel = nil
		} else {
			v := patch.JLPTLevel.Value
			jlptLevel = &v
		}
	}

	return CreateInput{
		Forms:         forms,
		Readings:      readings,
		Senses:        senses,
		Translations:  translations,
		Tags:          tags,
		IsCommon:      isCommon,
		UsuallyKana:   &usuallyKana,
		FrequencyRank: freqRank,
		JLPTLevel:     jlptLevel,
	}
}

type normalizedVocabWrite struct {
	displayForm    string
	primaryReading string
	isCommon       bool
	usuallyKana    bool
	freqRank       *int
	jlptLevel      *int
	posMask        int64
	forms          []Form
	readings       []Reading
	senses         []normSense
	translations   map[string]Translation
	tags           []Tag
}

type normGloss struct {
	locale    string
	text      string
	glossNorm string
	isExpl    bool
	sortOrder int
}

type normSense struct {
	sortOrder         int
	pos               []string
	misc              []string
	field             []string
	dialect           []string
	appliesToForms    []string
	appliesToReadings []string
	glosses           []normGloss
}

func normalizeAndValidateWrite(input CreateInput) (normalizedVocabWrite, []ValidationIssue) {
	var issues []ValidationIssue

	if input.FrequencyRank != nil && *input.FrequencyRank < 1 {
		issues = append(issues, ValidationIssue{Field: "frequencyRank", Code: "vocab.frequency_rank.out_of_range"})
	}
	if input.JLPTLevel != nil && (*input.JLPTLevel < MinJLPTLevel || *input.JLPTLevel > MaxJLPTLevel) {
		issues = append(issues, ValidationIssue{Field: "jlptLevel", Code: "vocab.jlpt_level.out_of_range"})
	}
	if len(input.Forms) > MaxForms {
		issues = append(issues, ValidationIssue{Field: "forms", Code: "vocab.forms.too_many", Params: map[string]any{"max": MaxForms}})
	}
	if len(input.Readings) == 0 {
		issues = append(issues, ValidationIssue{Field: "readings", Code: "vocab.readings.required"})
	} else if len(input.Readings) > MaxReadings {
		issues = append(issues, ValidationIssue{Field: "readings", Code: "vocab.readings.too_many", Params: map[string]any{"max": MaxReadings}})
	}
	if len(input.Senses) == 0 {
		issues = append(issues, ValidationIssue{Field: "senses", Code: "vocab.senses.required"})
	} else if len(input.Senses) > MaxSenses {
		issues = append(issues, ValidationIssue{Field: "senses", Code: "vocab.senses.too_many", Params: map[string]any{"max": MaxSenses}})
	}
	if len(input.Tags) > MaxTags {
		issues = append(issues, ValidationIssue{Field: "tags", Code: "vocab.tags.too_many", Params: map[string]any{"max": MaxTags}})
	}
	if len(input.Translations) > MaxLocales {
		issues = append(issues, ValidationIssue{Field: "translations", Code: "vocab.translations.too_many", Params: map[string]any{"max": MaxLocales}})
	}

	forms := make([]Form, 0, len(input.Forms))
	formSet := make(map[string]struct{}, len(input.Forms))
	primaryFormIdx := -1
	for i, f := range input.Forms {
		text := norm.NFC.String(strings.TrimSpace(f.Text))
		field := fmt.Sprintf("forms[%d].text", i)
		if !utf8.ValidString(f.Text) || text == "" {
			issues = append(issues, ValidationIssue{Field: field, Code: "vocab.form.text_required"})
			continue
		}
		if utf8.RuneCountInString(text) > MaxFormRunes {
			issues = append(issues, ValidationIssue{Field: field, Code: "vocab.form.text_too_long", Params: map[string]any{"max": MaxFormRunes}})
			continue
		}
		if _, dup := formSet[text]; dup {
			issues = append(issues, ValidationIssue{Field: field, Code: "vocab.form.duplicate"})
			continue
		}
		infoTags, tagIssues := validateTagCodeSlice(f.InfoTags, fmt.Sprintf("forms[%d].infoTags", i))
		issues = append(issues, tagIssues...)
		priorityTags, priIssues := validateTagCodeSlice(f.PriorityTags, fmt.Sprintf("forms[%d].priorityTags", i))
		issues = append(issues, priIssues...)
		formSet[text] = struct{}{}
		if f.IsPrimary && primaryFormIdx < 0 {
			primaryFormIdx = len(forms)
		}
		forms = append(forms, Form{
			Text: text, IsCommon: f.IsCommon, IsSearchOnly: f.IsSearchOnly,
			InfoTags: infoTags, PriorityTags: priorityTags, SortOrder: len(forms),
		})
	}
	if primaryFormIdx < 0 && len(forms) > 0 {
		for i := range forms {
			if !forms[i].IsSearchOnly {
				primaryFormIdx = i
				break
			}
		}
		if primaryFormIdx < 0 {
			primaryFormIdx = 0
		}
	}
	if primaryFormIdx >= 0 {
		forms[primaryFormIdx].IsPrimary = true
	}

	readings := make([]Reading, 0, len(input.Readings))
	readingSet := make(map[string]struct{}, len(input.Readings))
	primaryReadingIdx := -1
	for i, r := range input.Readings {
		text := norm.NFC.String(strings.TrimSpace(r.Text))
		field := fmt.Sprintf("readings[%d].text", i)
		if !utf8.ValidString(r.Text) || text == "" {
			issues = append(issues, ValidationIssue{Field: field, Code: "vocab.reading.text_required"})
			continue
		}
		if utf8.RuneCountInString(text) > MaxReadingRunes {
			issues = append(issues, ValidationIssue{Field: field, Code: "vocab.reading.text_too_long", Params: map[string]any{"max": MaxReadingRunes}})
			continue
		}
		if _, dup := readingSet[text]; dup {
			issues = append(issues, ValidationIssue{Field: field, Code: "vocab.reading.duplicate"})
			continue
		}
		if r.NoKanji && len(r.AppliesToForms) > 0 {
			issues = append(issues, ValidationIssue{Field: fmt.Sprintf("readings[%d].appliesToForms", i), Code: "vocab.reading.no_kanji_with_forms"})
		}
		var applies []string
		for j, af := range r.AppliesToForms {
			normAF := norm.NFC.String(strings.TrimSpace(af))
			if _, ok := formSet[normAF]; !ok {
				issues = append(issues, ValidationIssue{Field: fmt.Sprintf("readings[%d].appliesToForms[%d]", i, j), Code: "vocab.reading.form_not_found"})
				continue
			}
			applies = append(applies, normAF)
		}
		infoTags, tagIssues := validateTagCodeSlice(r.InfoTags, fmt.Sprintf("readings[%d].infoTags", i))
		issues = append(issues, tagIssues...)
		priorityTags, priIssues := validateTagCodeSlice(r.PriorityTags, fmt.Sprintf("readings[%d].priorityTags", i))
		issues = append(issues, priIssues...)
		readingSet[text] = struct{}{}
		if r.IsPrimary && primaryReadingIdx < 0 {
			primaryReadingIdx = len(readings)
		}
		readings = append(readings, Reading{
			Text: text, IsCommon: r.IsCommon, IsSearchOnly: r.IsSearchOnly, NoKanji: r.NoKanji,
			InfoTags: infoTags, PriorityTags: priorityTags,
			AppliesToForms: search.DedupeStrings(applies), SortOrder: len(readings),
		})
	}
	if primaryReadingIdx < 0 && len(readings) > 0 {
		for i := range readings {
			if !readings[i].IsSearchOnly {
				primaryReadingIdx = i
				break
			}
		}
		if primaryReadingIdx < 0 {
			primaryReadingIdx = 0
		}
	}
	if primaryReadingIdx >= 0 {
		readings[primaryReadingIdx].IsPrimary = true
	}

	var allPOSCodes []string
	senses := make([]normSense, 0, len(input.Senses))
	for i, s := range input.Senses {
		pos, posIssues := validateTagCodeSlice(s.POS, fmt.Sprintf("senses[%d].pos", i))
		issues = append(issues, posIssues...)
		misc, miscIssues := validateTagCodeSlice(s.Misc, fmt.Sprintf("senses[%d].misc", i))
		issues = append(issues, miscIssues...)
		field, fieldIssues := validateTagCodeSlice(s.Field, fmt.Sprintf("senses[%d].field", i))
		issues = append(issues, fieldIssues...)
		dialect, dialIssues := validateTagCodeSlice(s.Dialect, fmt.Sprintf("senses[%d].dialect", i))
		issues = append(issues, dialIssues...)
		allPOSCodes = append(allPOSCodes, pos...)

		var af []string
		for j, formText := range s.AppliesToForms {
			normF := norm.NFC.String(strings.TrimSpace(formText))
			if _, ok := formSet[normF]; !ok {
				issues = append(issues, ValidationIssue{Field: fmt.Sprintf("senses[%d].appliesToForms[%d]", i, j), Code: "vocab.sense.form_not_found"})
				continue
			}
			af = append(af, normF)
		}
		var ar []string
		for j, rText := range s.AppliesToReadings {
			normR := norm.NFC.String(strings.TrimSpace(rText))
			if _, ok := readingSet[normR]; !ok {
				issues = append(issues, ValidationIssue{Field: fmt.Sprintf("senses[%d].appliesToReadings[%d]", i, j), Code: "vocab.sense.reading_not_found"})
				continue
			}
			ar = append(ar, normR)
		}

		if len(s.Glosses) > MaxLocales {
			issues = append(issues, ValidationIssue{Field: fmt.Sprintf("senses[%d].glosses", i), Code: "vocab.sense.too_many_locales", Params: map[string]any{"max": MaxLocales}})
		}
		glossLocales := make([]string, 0, len(s.Glosses))
		for rawLoc := range s.Glosses {
			glossLocales = append(glossLocales, rawLoc)
		}
		slices.Sort(glossLocales)

		var glosses []normGloss
		hasEN := false
		seenGloss := make(map[string]struct{})
		for _, rawLoc := range glossLocales {
			list := s.Glosses[rawLoc]
			loc := strings.ToLower(strings.TrimSpace(rawLoc))
			if len(loc) < 2 || len(loc) > 16 {
				issues = append(issues, ValidationIssue{Field: fmt.Sprintf("senses[%d].glosses.%s", i, rawLoc), Code: "vocab.locale.invalid"})
				continue
			}
			if len(list) > MaxGlosses {
				issues = append(issues, ValidationIssue{Field: fmt.Sprintf("senses[%d].glosses.%s", i, loc), Code: "vocab.sense.too_many_glosses", Params: map[string]any{"max": MaxGlosses}})
				continue
			}
			locSortOrder := 0
			for j, g := range list {
				gText := norm.NFC.String(strings.TrimSpace(g.Text))
				gField := fmt.Sprintf("senses[%d].glosses.%s[%d].text", i, loc, j)
				if !utf8.ValidString(g.Text) || gText == "" {
					issues = append(issues, ValidationIssue{Field: gField, Code: "vocab.sense.gloss_empty"})
					continue
				}
				if utf8.RuneCountInString(gText) > MaxGlossRunes {
					issues = append(issues, ValidationIssue{Field: gField, Code: "vocab.sense.gloss_too_long", Params: map[string]any{"max": MaxGlossRunes}})
					continue
				}
				gNorm := strings.ToLower(gText)
				key := loc + "\x00" + gNorm
				if _, dup := seenGloss[key]; dup {
					continue
				}
				seenGloss[key] = struct{}{}
				if loc == "en" {
					hasEN = true
				}
				glosses = append(glosses, normGloss{
					locale: loc, text: gText, glossNorm: gNorm, isExpl: g.IsExpl, sortOrder: locSortOrder,
				})
				locSortOrder++
			}
		}
		if len(glosses) == 0 {
			issues = append(issues, ValidationIssue{Field: fmt.Sprintf("senses[%d].glosses", i), Code: "vocab.sense.glosses_required"})
		} else if !hasEN {
			issues = append(issues, ValidationIssue{Field: fmt.Sprintf("senses[%d].glosses.en", i), Code: "vocab.sense.en_gloss_required"})
		}
		senses = append(senses, normSense{
			sortOrder: len(senses), pos: pos, misc: misc, field: field, dialect: dialect,
			appliesToForms: search.DedupeStrings(af), appliesToReadings: search.DedupeStrings(ar), glosses: glosses,
		})
	}

	translations := make(map[string]Translation, len(input.Translations))
	translationLocales := make([]string, 0, len(input.Translations))
	for rawLoc := range input.Translations {
		translationLocales = append(translationLocales, rawLoc)
	}
	slices.Sort(translationLocales)
	for _, rawLoc := range translationLocales {
		tr := input.Translations[rawLoc]
		loc := strings.ToLower(strings.TrimSpace(rawLoc))
		if len(loc) < 2 || len(loc) > 16 {
			issues = append(issues, ValidationIssue{Field: fmt.Sprintf("translations.%s", rawLoc), Code: "vocab.translation.invalid_locale"})
			continue
		}
		mm, mmIssues := validateRichDoc(tr.MeaningMnemonic, fmt.Sprintf("translations.%s.meaningMnemonic", loc), richtext.LimitsMnemonic)
		issues = append(issues, mmIssues...)
		rm, rmIssues := validateRichDoc(tr.ReadingMnemonic, fmt.Sprintf("translations.%s.readingMnemonic", loc), richtext.LimitsMnemonic)
		issues = append(issues, rmIssues...)
		un, unIssues := validateRichDoc(tr.UsageNote, fmt.Sprintf("translations.%s.usageNote", loc), richtext.LimitsNote)
		issues = append(issues, unIssues...)
		translations[loc] = Translation{Locale: loc, MeaningMnemonic: mm, ReadingMnemonic: rm, UsageNote: un}
	}

	tags := make([]Tag, 0, len(input.Tags))
	seenTags := make(map[string]struct{}, len(input.Tags))
	for i, tg := range input.Tags {
		if !utf8.ValidString(tg.Key) || !utf8.ValidString(tg.Value) {
			issues = append(issues, ValidationIssue{Field: fmt.Sprintf("tags[%d]", i), Code: "vocab.tag.invalid_utf8"})
			continue
		}
		k := norm.NFC.String(strings.TrimSpace(tg.Key))
		v := norm.NFC.String(strings.TrimSpace(tg.Value))
		if k == "" {
			issues = append(issues, ValidationIssue{Field: fmt.Sprintf("tags[%d].key", i), Code: "vocab.tag.key_required"})
			continue
		}
		if utf8.RuneCountInString(k) > MaxTagKeyRunes {
			issues = append(issues, ValidationIssue{Field: fmt.Sprintf("tags[%d].key", i), Code: "vocab.tag.key_too_long", Params: map[string]any{"max": MaxTagKeyRunes}})
			continue
		}
		if utf8.RuneCountInString(v) > MaxTagValueRunes {
			issues = append(issues, ValidationIssue{Field: fmt.Sprintf("tags[%d].value", i), Code: "vocab.tag.value_too_long", Params: map[string]any{"max": MaxTagValueRunes}})
			continue
		}
		tk := k + "\x00" + v
		if _, dup := seenTags[tk]; dup {
			continue
		}
		seenTags[tk] = struct{}{}
		tags = append(tags, Tag{Key: k, Value: v})
	}

	usuallyKana := len(forms) == 0
	if input.UsuallyKana != nil && len(forms) > 0 {
		usuallyKana = *input.UsuallyKana
	}
	primaryReading := ""
	if primaryReadingIdx >= 0 {
		primaryReading = readings[primaryReadingIdx].Text
	}
	displayForm := primaryReading
	if !usuallyKana && primaryFormIdx >= 0 {
		displayForm = forms[primaryFormIdx].Text
	}

	return normalizedVocabWrite{
		displayForm:    displayForm,
		primaryReading: primaryReading,
		isCommon:       input.IsCommon,
		usuallyKana:    usuallyKana,
		freqRank:       input.FrequencyRank,
		jlptLevel:      input.JLPTLevel,
		posMask:        search.VocabPOSMaskFromCodes(allPOSCodes),
		forms:          forms,
		readings:       readings,
		senses:         senses,
		translations:   translations,
		tags:           tags,
	}, issues
}

func replaceVocabChildren(ctx context.Context, q *sqlcgen.Queries, vocabID int64, data normalizedVocabWrite) error {
	if _, err := q.DeleteVocabSenses(ctx, vocabID); err != nil {
		return fmt.Errorf("delete vocab senses: %w", err)
	}
	if _, err := q.DeleteVocabReadings(ctx, vocabID); err != nil {
		return fmt.Errorf("delete vocab readings: %w", err)
	}
	if _, err := q.DeleteVocabForms(ctx, vocabID); err != nil {
		return fmt.Errorf("delete vocab forms: %w", err)
	}
	if _, err := q.DeleteVocabTranslations(ctx, vocabID); err != nil {
		return fmt.Errorf("delete vocab translations: %w", err)
	}
	if _, err := q.DeleteVocabKanji(ctx, vocabID); err != nil {
		return fmt.Errorf("delete vocab kanji: %w", err)
	}
	if _, err := q.DeleteEntryTags(ctx, vocabID); err != nil {
		return fmt.Errorf("delete vocab tags: %w", err)
	}

	formIDByText := make(map[string]int64, len(data.forms))
	for _, f := range data.forms {
		infoJSON, err := search.EncodeJSONStringArray(f.InfoTags)
		if err != nil {
			return fmt.Errorf("encode vocab form info tags: %w", err)
		}
		priJSON, err := search.EncodeJSONStringArray(f.PriorityTags)
		if err != nil {
			return fmt.Errorf("encode vocab form priority tags: %w", err)
		}
		row, err := q.InsertVocabForm(ctx, sqlcgen.InsertVocabFormParams{
			VocabID:      vocabID,
			Form:         f.Text,
			IsPrimary:    boolToInt64(f.IsPrimary),
			IsCommon:     boolToInt64(f.IsCommon),
			IsSearchOnly: boolToInt64(f.IsSearchOnly),
			InfoTags:     infoJSON,
			PriorityTags: priJSON,
			SortOrder:    int64(f.SortOrder),
		})
		if err != nil {
			return fmt.Errorf("insert vocab form: %w", err)
		}
		formIDByText[f.Text] = row.ID
	}

	readingIDByText := make(map[string]int64, len(data.readings))
	for _, r := range data.readings {
		infoJSON, err := search.EncodeJSONStringArray(r.InfoTags)
		if err != nil {
			return fmt.Errorf("encode vocab reading info tags: %w", err)
		}
		priJSON, err := search.EncodeJSONStringArray(r.PriorityTags)
		if err != nil {
			return fmt.Errorf("encode vocab reading priority tags: %w", err)
		}
		row, err := q.InsertVocabReading(ctx, sqlcgen.InsertVocabReadingParams{
			VocabID:      vocabID,
			Reading:      r.Text,
			IsPrimary:    boolToInt64(r.IsPrimary),
			IsCommon:     boolToInt64(r.IsCommon),
			IsSearchOnly: boolToInt64(r.IsSearchOnly),
			NoKanji:      boolToInt64(r.NoKanji),
			InfoTags:     infoJSON,
			PriorityTags: priJSON,
			SortOrder:    int64(r.SortOrder),
		})
		if err != nil {
			return fmt.Errorf("insert vocab reading: %w", err)
		}
		readingIDByText[r.Text] = row.ID
		for _, af := range r.AppliesToForms {
			if fid, ok := formIDByText[af]; ok {
				if err := q.InsertVocabReadingRestriction(ctx, sqlcgen.InsertVocabReadingRestrictionParams{
					VocabID: vocabID, ReadingID: row.ID, FormID: fid,
				}); err != nil {
					return fmt.Errorf("insert vocab reading restriction: %w", err)
				}
			}
		}
	}

	for _, s := range data.senses {
		sRow, err := q.InsertVocabSense(ctx, sqlcgen.InsertVocabSenseParams{
			VocabID: vocabID, SortOrder: int64(s.sortOrder),
		})
		if err != nil {
			return fmt.Errorf("insert vocab sense: %w", err)
		}
		for _, g := range s.glosses {
			if err := q.InsertVocabSenseGloss(ctx, sqlcgen.InsertVocabSenseGlossParams{
				SenseID: sRow.ID, Locale: g.locale, Gloss: g.text, GlossNorm: g.glossNorm,
				IsExpl: boolToInt64(g.isExpl), SortOrder: int64(g.sortOrder),
			}); err != nil {
				return fmt.Errorf("insert vocab sense gloss: %w", err)
			}
		}
		for i, code := range s.pos {
			if err := q.InsertVocabSenseTag(ctx, sqlcgen.InsertVocabSenseTagParams{SenseID: sRow.ID, TagKind: "pos", Code: code, SortOrder: int64(i)}); err != nil {
				return err
			}
		}
		for i, code := range s.misc {
			if err := q.InsertVocabSenseTag(ctx, sqlcgen.InsertVocabSenseTagParams{SenseID: sRow.ID, TagKind: "misc", Code: code, SortOrder: int64(i)}); err != nil {
				return err
			}
		}
		for i, code := range s.field {
			if err := q.InsertVocabSenseTag(ctx, sqlcgen.InsertVocabSenseTagParams{SenseID: sRow.ID, TagKind: "field", Code: code, SortOrder: int64(i)}); err != nil {
				return err
			}
		}
		for i, code := range s.dialect {
			if err := q.InsertVocabSenseTag(ctx, sqlcgen.InsertVocabSenseTagParams{SenseID: sRow.ID, TagKind: "dialect", Code: code, SortOrder: int64(i)}); err != nil {
				return err
			}
		}
		for _, af := range s.appliesToForms {
			if fid, ok := formIDByText[af]; ok {
				if err := q.InsertVocabSenseFormRestriction(ctx, sqlcgen.InsertVocabSenseFormRestrictionParams{VocabID: vocabID, SenseID: sRow.ID, FormID: fid}); err != nil {
					return err
				}
			}
		}
		for _, ar := range s.appliesToReadings {
			if rid, ok := readingIDByText[ar]; ok {
				if err := q.InsertVocabSenseReadingRestriction(ctx, sqlcgen.InsertVocabSenseReadingRestrictionParams{VocabID: vocabID, SenseID: sRow.ID, ReadingID: rid}); err != nil {
					return err
				}
			}
		}
	}

	for _, tr := range data.translations {
		if err := q.UpsertVocabTranslation(ctx, sqlcgen.UpsertVocabTranslationParams{
			VocabID: vocabID, Locale: tr.Locale, MeaningMnemonic: tr.MeaningMnemonic.MarshalCanonical(),
			ReadingMnemonic: tr.ReadingMnemonic.MarshalCanonical(), UsageNote: tr.UsageNote.MarshalCanonical(),
		}); err != nil {
			return fmt.Errorf("upsert vocab translation: %w", err)
		}
	}
	for _, tg := range data.tags {
		if err := q.InsertEntryTag(ctx, sqlcgen.InsertEntryTagParams{
			EntryID: vocabID, Key: tg.Key, Value: tg.Value,
		}); err != nil {
			return fmt.Errorf("insert vocab tag: %w", err)
		}
	}

	// Auto-link constituent canonical kanji from non-search-only forms.
	var chars []string
	seenChar := make(map[string]struct{})
	for _, f := range data.forms {
		if f.IsSearchOnly {
			continue
		}
		for _, r := range f.Text {
			if !unicode.Is(unicode.Han, r) || r == '々' {
				continue
			}
			ch := string(r)
			if _, dup := seenChar[ch]; !dup {
				seenChar[ch] = struct{}{}
				chars = append(chars, ch)
			}
		}
	}
	if len(chars) > 0 {
		kanjiIDByChar := make(map[string]int64, len(chars))
		for chunk := range slices.Chunk(chars, sqlBatchSize) {
			kRows, err := q.ListKanjiByCharacters(ctx, chunk)
			if err != nil {
				return fmt.Errorf("lookup constituent kanji: %w", err)
			}
			for _, kr := range kRows {
				kanjiIDByChar[kr.Character] = kr.ID
			}
		}
		seenKanji := make(map[int64]int)
		type link struct {
			id        int64
			inPrimary bool
			sortOrder int
		}
		var links []link
		for _, f := range data.forms {
			if f.IsSearchOnly {
				continue
			}
			for _, r := range f.Text {
				kID, ok := kanjiIDByChar[string(r)]
				if !ok {
					continue
				}
				if idx, dup := seenKanji[kID]; dup {
					if f.IsPrimary {
						links[idx].inPrimary = true
					}
					continue
				}
				seenKanji[kID] = len(links)
				links = append(links, link{id: kID, inPrimary: f.IsPrimary, sortOrder: len(links)})
			}
		}
		for _, lnk := range links {
			if err := q.InsertVocabKanji(ctx, sqlcgen.InsertVocabKanjiParams{
				VocabID: vocabID, KanjiID: lnk.id, InPrimaryForm: boolToInt64(lnk.inPrimary), SortOrder: int64(lnk.sortOrder),
			}); err != nil {
				return fmt.Errorf("insert vocab kanji: %w", err)
			}
		}
	}
	return nil
}

func hydrateListItems(ctx context.Context, rq *sqlcgen.Queries, orderedIDs []int64, locale string) ([]ListItem, error) {
	if len(orderedIDs) == 0 {
		return []ListItem{}, nil
	}
	rowByID := make(map[int64]sqlcgen.ListVocabByIDsRow, len(orderedIDs))
	formsByID := make(map[int64][]sqlcgen.VocabForm, len(orderedIDs))
	glossesByID := make(map[int64][]sqlcgen.ListVocabSenseGlossesByVocabIDsRow, len(orderedIDs))
	tagsBySense := make(map[int64][]sqlcgen.ListVocabSenseTagsByVocabIDsRow, len(orderedIDs))
	entryTagsByID := make(map[int64][]sqlcgen.LexiconEntryTag, len(orderedIDs))

	for chunk := range slices.Chunk(orderedIDs, sqlBatchSize) {
		rows, err := rq.ListVocabByIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("list vocab by ids: %w", err)
		}
		for _, r := range rows {
			rowByID[r.ID] = r
		}
		fRows, err := rq.ListVocabFormsByVocabIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("list vocab forms: %w", err)
		}
		for _, f := range fRows {
			formsByID[f.VocabID] = append(formsByID[f.VocabID], f)
		}
		gRows, err := rq.ListVocabSenseGlossesByVocabIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("list vocab glosses: %w", err)
		}
		for _, g := range gRows {
			glossesByID[g.VocabID] = append(glossesByID[g.VocabID], g)
		}
		stRows, err := rq.ListVocabSenseTagsByVocabIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("list vocab sense tags: %w", err)
		}
		for _, st := range stRows {
			tagsBySense[st.VocabID] = append(tagsBySense[st.VocabID], st)
		}
		etRows, err := rq.ListEntryTagsByEntryIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("list vocab entry tags: %w", err)
		}
		for _, et := range etRows {
			entryTagsByID[et.EntryID] = append(entryTagsByID[et.EntryID], et)
		}
	}

	out := make([]ListItem, 0, len(orderedIDs))
	for _, id := range orderedIDs {
		r, ok := rowByID[id]
		if !ok {
			continue
		}
		primaryGlosses, resolvedLoc := resolveFirstSenseGlosses(glossesByID[id], locale)
		var pos []string
		for _, st := range tagsBySense[id] {
			if st.TagKind == "pos" && !slices.Contains(pos, st.Code) {
				pos = append(pos, st.Code)
				if len(pos) >= maxSummaryPOS {
					break
				}
			}
		}
		var kanjiForms []string
		for _, f := range formsByID[id] {
			if f.IsSearchOnly == 0 {
				kanjiForms = append(kanjiForms, f.Form)
			}
		}
		tags := make([]Tag, 0, len(entryTagsByID[id]))
		for _, tg := range entryTagsByID[id] {
			tags = append(tags, Tag{Key: tg.Key, Value: tg.Value})
		}
		out = append(out, ListItem{
			ID:             r.PublicID,
			DisplayForm:    r.DisplayForm,
			PrimaryReading: r.PrimaryReading,
			IsCommon:       r.IsCommon == 1,
			UsuallyKana:    r.UsuallyKana == 1,
			FrequencyRank:  nullIntPtr(r.FrequencyRank),
			JLPTLevel:      nullIntPtr(r.JlptLevel),
			ResolvedLocale: resolvedLoc,
			PrimaryGlosses: nonNilStrings(primaryGlosses),
			POS:            nonNilStrings(pos),
			KanjiForms:     nonNilStrings(kanjiForms),
			Tags:           tags,
			CreatedAt:      time.Unix(r.CreatedAt, 0).UTC(),
			UpdatedAt:      time.Unix(r.UpdatedAt, 0).UTC(),
		})
	}
	return out, nil
}

func hydrateVocabDetail(ctx context.Context, rq *sqlcgen.Queries, row sqlcgen.GetVocabByPublicIDRow, locale string) (Vocab, error) {
	ids := []int64{row.ID}
	fRows, err := rq.ListVocabFormsByVocabIDs(ctx, ids)
	if err != nil {
		return Vocab{}, err
	}
	rRows, err := rq.ListVocabReadingsByVocabIDs(ctx, ids)
	if err != nil {
		return Vocab{}, err
	}
	rrRows, err := rq.ListVocabReadingRestrictionsByVocabIDs(ctx, ids)
	if err != nil {
		return Vocab{}, err
	}
	sRows, err := rq.ListVocabSensesByVocabIDs(ctx, ids)
	if err != nil {
		return Vocab{}, err
	}
	gRows, err := rq.ListVocabSenseGlossesByVocabIDs(ctx, ids)
	if err != nil {
		return Vocab{}, err
	}
	stRows, err := rq.ListVocabSenseTagsByVocabIDs(ctx, ids)
	if err != nil {
		return Vocab{}, err
	}
	sfrRows, err := rq.ListVocabSenseFormRestrictionsByVocabIDs(ctx, ids)
	if err != nil {
		return Vocab{}, err
	}
	srrRows, err := rq.ListVocabSenseReadingRestrictionsByVocabIDs(ctx, ids)
	if err != nil {
		return Vocab{}, err
	}
	trRows, err := rq.ListVocabTranslationsByVocabIDs(ctx, ids)
	if err != nil {
		return Vocab{}, err
	}
	kRows, err := rq.ListVocabKanjiResolvedByVocabIDs(ctx, sqlcgen.ListVocabKanjiResolvedByVocabIDsParams{
		Locale: locale, VocabIds: ids,
	})
	if err != nil {
		return Vocab{}, err
	}
	etRows, err := rq.ListEntryTagsByEntryIDs(ctx, ids)
	if err != nil {
		return Vocab{}, err
	}

	rrByReading := make(map[int64][]string)
	for _, rr := range rrRows {
		rrByReading[rr.ReadingID] = append(rrByReading[rr.ReadingID], rr.Form)
	}
	forms := make([]Form, 0, len(fRows))
	for _, f := range fRows {
		forms = append(forms, Form{
			Text: f.Form, IsPrimary: f.IsPrimary == 1, IsCommon: f.IsCommon == 1,
			IsSearchOnly: f.IsSearchOnly == 1,
			InfoTags:     search.DecodeJSONStringArray(f.InfoTags),
			PriorityTags: search.DecodeJSONStringArray(f.PriorityTags),
			SortOrder:    int(f.SortOrder),
		})
	}
	readings := make([]Reading, 0, len(rRows))
	for _, r := range rRows {
		readings = append(readings, Reading{
			Text: r.Reading, IsPrimary: r.IsPrimary == 1, IsCommon: r.IsCommon == 1,
			IsSearchOnly: r.IsSearchOnly == 1, NoKanji: r.NoKanji == 1,
			InfoTags:       search.DecodeJSONStringArray(r.InfoTags),
			PriorityTags:   search.DecodeJSONStringArray(r.PriorityTags),
			AppliesToForms: nonNilStrings(rrByReading[r.ID]),
			SortOrder:      int(r.SortOrder),
		})
	}

	glossBySenseLoc := make(map[int64]map[string][]Gloss)
	for _, g := range gRows {
		byLoc, ok := glossBySenseLoc[g.SenseID]
		if !ok {
			byLoc = make(map[string][]Gloss)
			glossBySenseLoc[g.SenseID] = byLoc
		}
		byLoc[g.Locale] = append(byLoc[g.Locale], Gloss{
			Text: g.Gloss, IsExpl: g.IsExpl == 1, SortOrder: int(g.SortOrder),
		})
	}
	tagsBySense := make(map[int64][]sqlcgen.ListVocabSenseTagsByVocabIDsRow)
	for _, st := range stRows {
		tagsBySense[st.SenseID] = append(tagsBySense[st.SenseID], st)
	}
	sfrBySense := make(map[int64][]string)
	for _, sfr := range sfrRows {
		sfrBySense[sfr.SenseID] = append(sfrBySense[sfr.SenseID], sfr.Form)
	}
	srrBySense := make(map[int64][]string)
	for _, srr := range srrRows {
		srrBySense[srr.SenseID] = append(srrBySense[srr.SenseID], srr.Reading)
	}

	hasRequestedLocale := false
	hasMixedLocaleSense := false
	for _, sr := range sRows {
		byLoc := glossBySenseLoc[sr.ID]
		hasReq := len(byLoc[locale]) > 0
		hasDef := len(byLoc[DefaultLocale]) > 0
		if hasReq {
			hasRequestedLocale = true
		}
		if locale != DefaultLocale && hasReq && hasDef {
			hasMixedLocaleSense = true
		}
	}

	senses := make([]Sense, 0, len(sRows))
	for _, sr := range sRows {
		byLoc := glossBySenseLoc[sr.ID]
		if byLoc == nil {
			byLoc = map[string][]Gloss{}
		}
		hasReq := len(byLoc[locale]) > 0
		hasDef := len(byLoc[DefaultLocale]) > 0

		var resolvedLoc string
		var resolvedGlosses []Gloss
		switch {
		case locale == DefaultLocale || !hasRequestedLocale:
			if !hasDef {
				continue
			}
			resolvedLoc = DefaultLocale
			resolvedGlosses = byLoc[DefaultLocale]
		case !hasMixedLocaleSense:
			// Separate per-locale senses (e.g. multilingual JMdict): keep only requested locale senses.
			if !hasReq {
				continue
			}
			resolvedLoc = locale
			resolvedGlosses = byLoc[locale]
		default:
			// Mixed bilingual senses: keep senses in either locale, falling back to DefaultLocale per sense.
			if !hasReq && !hasDef {
				continue
			}
			if hasReq {
				resolvedLoc = locale
				resolvedGlosses = byLoc[locale]
			} else {
				resolvedLoc = DefaultLocale
				resolvedGlosses = byLoc[DefaultLocale]
			}
		}

		var pos, misc, field, dialect []string
		for _, st := range tagsBySense[sr.ID] {
			switch st.TagKind {
			case "pos":
				pos = append(pos, st.Code)
			case "misc":
				misc = append(misc, st.Code)
			case "field":
				field = append(field, st.Code)
			case "dialect":
				dialect = append(dialect, st.Code)
			}
		}
		senses = append(senses, Sense{
			SortOrder:         int(sr.SortOrder),
			POS:               nonNilStrings(pos),
			Misc:              nonNilStrings(misc),
			Field:             nonNilStrings(field),
			Dialect:           nonNilStrings(dialect),
			AppliesToForms:    nonNilStrings(sfrBySense[sr.ID]),
			AppliesToReadings: nonNilStrings(srrBySense[sr.ID]),
			ResolvedLocale:    resolvedLoc,
			Glosses:           resolvedGlosses,
			GlossesByLocale:   byLoc,
		})
	}

	kanjiRefs := make([]KanjiRef, 0, len(kRows))
	for _, k := range kRows {
		kanjiRefs = append(kanjiRefs, KanjiRef{
			ID: k.KanjiPublicID, Character: k.Character, StrokeCount: int(k.StrokeCount),
			JLPTLevel: nullIntPtr(k.JlptLevel), JoyoGrade: nullIntPtr(k.JoyoGrade),
			PrimaryMeaning: k.PrimaryMeaning, InPrimaryForm: k.InPrimaryForm == 1, SortOrder: int(k.SortOrder),
		})
	}

	translations := make(map[string]Translation, len(trRows))
	for _, tr := range trRows {
		mm, parseErr := richtext.ParseStored(tr.MeaningMnemonic)
		if parseErr != nil {
			return Vocab{}, fmt.Errorf("vocab: parse stored meaning_mnemonic (%s): %w", tr.Locale, parseErr)
		}
		rm, parseErr := richtext.ParseStored(tr.ReadingMnemonic)
		if parseErr != nil {
			return Vocab{}, fmt.Errorf("vocab: parse stored reading_mnemonic (%s): %w", tr.Locale, parseErr)
		}
		un, parseErr := richtext.ParseStored(tr.UsageNote)
		if parseErr != nil {
			return Vocab{}, fmt.Errorf("vocab: parse stored usage_note (%s): %w", tr.Locale, parseErr)
		}
		translations[tr.Locale] = Translation{
			Locale: tr.Locale, MeaningMnemonic: mm,
			ReadingMnemonic: rm, UsageNote: un,
		}
	}
	resolvedLoc := locale
	activeTr, ok := translations[locale]
	if !ok && locale != DefaultLocale {
		activeTr = translations[DefaultLocale]
	}
	if locale != DefaultLocale && !hasRequestedLocale {
		resolvedLoc = DefaultLocale
	}

	tags := make([]Tag, 0, len(etRows))
	for _, et := range etRows {
		tags = append(tags, Tag{Key: et.Key, Value: et.Value})
	}

	return Vocab{
		ID:              row.PublicID,
		DisplayForm:     row.DisplayForm,
		PrimaryReading:  row.PrimaryReading,
		IsCommon:        row.IsCommon == 1,
		UsuallyKana:     row.UsuallyKana == 1,
		FrequencyRank:   nullIntPtr(row.FrequencyRank),
		JLPTLevel:       nullIntPtr(row.JlptLevel),
		Forms:           forms,
		Readings:        readings,
		Senses:          senses,
		Kanji:           kanjiRefs,
		ResolvedLocale:  resolvedLoc,
		MeaningMnemonic: activeTr.MeaningMnemonic,
		ReadingMnemonic: activeTr.ReadingMnemonic,
		UsageNote:       activeTr.UsageNote,
		Translations:    translations,
		Tags:            tags,
		CreatedAt:       time.Unix(row.CreatedAt, 0).UTC(),
		UpdatedAt:       time.Unix(row.UpdatedAt, 0).UTC(),
	}, nil
}

func resolveFirstSenseGlosses(rows []sqlcgen.ListVocabSenseGlossesByVocabIDsRow, locale string) ([]string, string) {
	if len(rows) == 0 {
		return []string{}, locale
	}
	collect := func(targetLoc string) []string {
		minNonExpl := -1
		minAny := -1
		for _, g := range rows {
			if g.Locale != targetLoc {
				continue
			}
			so := int(g.SenseSortOrder)
			if minAny < 0 || so < minAny {
				minAny = so
			}
			if g.IsExpl == 0 && (minNonExpl < 0 || so < minNonExpl) {
				minNonExpl = so
			}
		}
		if minAny < 0 {
			return nil
		}
		targetSense := minAny
		if minNonExpl >= 0 {
			targetSense = minNonExpl
		}
		var out []string
		for _, g := range rows {
			if int(g.SenseSortOrder) != targetSense || g.Locale != targetLoc {
				continue
			}
			if minNonExpl >= 0 && g.IsExpl == 1 {
				continue
			}
			out = append(out, g.Gloss)
			if len(out) >= maxPrimaryGloss {
				return out
			}
		}
		return out
	}
	if out := collect(locale); len(out) > 0 {
		return out, locale
	}
	if locale != DefaultLocale {
		if out := collect(DefaultLocale); len(out) > 0 {
			return out, DefaultLocale
		}
	}
	return []string{}, locale
}

type normalizedListFilter struct {
	locale     string
	query      string
	commonOnly sql.NullInt64
	posMask    sql.NullInt64
	jlptMask   sql.NullInt64
	kanjiID    string
	tagKey     sql.NullString
	tagValue   sql.NullString
	sort       SortBy
	order      SortOrder
	limit      int
	cursor     string
}

func validateListFilter(filter ListFilter) (normalizedListFilter, []ValidationIssue) {
	var issues []ValidationIssue
	out := normalizedListFilter{limit: filter.Limit}

	loc, err := normalizeLocale(filter.Locale)
	if err != nil {
		issues = append(issues, ValidationIssue{Field: "locale", Code: "vocab.locale.invalid"})
	}
	out.locale = loc

	switch {
	case !utf8.ValidString(filter.Query):
		issues = append(issues, ValidationIssue{Field: "q", Code: "vocab.query.invalid_utf8"})
	case hasControlRunes(filter.Query):
		issues = append(issues, ValidationIssue{Field: "q", Code: "vocab.query.invalid_characters"})
	default:
		q := norm.NFC.String(strings.TrimSpace(filter.Query))
		if utf8.RuneCountInString(q) > MaxQueryRunes {
			issues = append(issues, ValidationIssue{Field: "q", Code: "vocab.query.too_long", Params: map[string]any{"max": MaxQueryRunes}})
		}
		out.query = q
	}

	if filter.CommonOnly {
		out.commonOnly = sql.NullInt64{Int64: 1, Valid: true}
	}

	if len(filter.POS) > 0 {
		mask, bad := search.VocabPOSMaskFromCategories(filter.POS)
		if bad != "" {
			issues = append(issues, ValidationIssue{Field: "pos", Code: "vocab.pos.invalid", Params: map[string]any{"value": bad}})
		} else if mask != 0 {
			out.posMask = sql.NullInt64{Int64: mask, Valid: true}
		}
	}

	if len(filter.JLPTLevels) > 0 {
		var mask int64
		for _, lvl := range filter.JLPTLevels {
			if lvl < MinJLPTLevel || lvl > MaxJLPTLevel {
				issues = append(issues, ValidationIssue{Field: "jlpt", Code: "vocab.jlpt_level.out_of_range"})
				continue
			}
			mask |= 1 << (lvl - 1)
		}
		if mask != 0 {
			out.jlptMask = sql.NullInt64{Int64: mask, Valid: true}
		}
	}

	if filter.KanjiID != "" {
		kID := strings.TrimSpace(filter.KanjiID)
		if !publicid.IsValid(kID) {
			issues = append(issues, ValidationIssue{Field: "kanjiId", Code: "vocab.public_id.invalid"})
		} else {
			out.kanjiID = kID
		}
	}

	if filter.TagKey != nil {
		if !utf8.ValidString(*filter.TagKey) {
			issues = append(issues, ValidationIssue{Field: "tagKey", Code: "vocab.tag.invalid_utf8"})
		} else {
			tk := norm.NFC.String(strings.TrimSpace(*filter.TagKey))
			switch {
			case tk == "":
				issues = append(issues, ValidationIssue{Field: "tagKey", Code: "vocab.tag.key_required"})
			case utf8.RuneCountInString(tk) > MaxTagKeyRunes:
				issues = append(issues, ValidationIssue{Field: "tagKey", Code: "vocab.tag.key_too_long", Params: map[string]any{"max": MaxTagKeyRunes}})
			default:
				out.tagKey = sql.NullString{String: tk, Valid: true}
			}
		}
	}
	if filter.TagValue != nil {
		switch {
		case !utf8.ValidString(*filter.TagValue):
			issues = append(issues, ValidationIssue{Field: "tagValue", Code: "vocab.tag.invalid_utf8"})
		case !out.tagKey.Valid:
			issues = append(issues, ValidationIssue{Field: "tagKey", Code: "vocab.tag.key_required"})
		default:
			tv := norm.NFC.String(strings.TrimSpace(*filter.TagValue))
			if utf8.RuneCountInString(tv) > MaxTagValueRunes {
				issues = append(issues, ValidationIssue{Field: "tagValue", Code: "vocab.tag.value_too_long", Params: map[string]any{"max": MaxTagValueRunes}})
			} else {
				out.tagValue = sql.NullString{String: tv, Valid: true}
			}
		}
	}

	if filter.Sort != "" && !filter.Sort.IsValid() {
		issues = append(issues, ValidationIssue{Field: "sort", Code: "vocab.sort.invalid"})
	}
	out.sort = filter.Sort
	if filter.Order != "" && !filter.Order.IsValid() {
		issues = append(issues, ValidationIssue{Field: "order", Code: "vocab.order.invalid"})
	}
	out.order = filter.Order

	if out.limit == 0 {
		out.limit = DefaultLimit
	} else if out.limit < MinLimit || out.limit > MaxLimit {
		issues = append(issues, ValidationIssue{Field: "limit", Code: "vocab.limit.out_of_range", Params: map[string]any{"min": MinLimit, "max": MaxLimit}})
	}
	out.cursor = strings.TrimSpace(filter.Cursor)

	return out, issues
}

func computeVocabMatchTier(displayForm, primaryReading string, compiled search.CompiledVocabQuery) int64 {
	if compiled.ExactText != "" && (displayForm == compiled.ExactText || primaryReading == compiled.ExactText) {
		return 0
	}
	if compiled.ExactKana != "" && primaryReading == compiled.ExactKana {
		return 0
	}
	if compiled.ExactText != "" && (strings.HasPrefix(displayForm, compiled.ExactText) || strings.HasPrefix(primaryReading, compiled.ExactText)) {
		return 1
	}
	if compiled.ExactKana != "" && strings.HasPrefix(primaryReading, compiled.ExactKana) {
		return 1
	}
	return 2
}

func encodeCursor(publicID string, sort SortBy, order SortOrder) string {
	raw := cursorVersion + "|" + string(sort) + "|" + string(order) + "|" + publicID
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

func decodeCursor(token string, sort SortBy, order SortOrder) (string, error) {
	decoded, err := base64.RawURLEncoding.Strict().DecodeString(token)
	if err != nil {
		return "", ErrInvalidCursor
	}
	parts := strings.Split(string(decoded), "|")
	if len(parts) != 4 || parts[0] != cursorVersion || parts[1] != string(sort) || parts[2] != string(order) || !publicid.IsValid(parts[3]) {
		return "", ErrInvalidCursor
	}
	return parts[3], nil
}

func normalizeLocale(locale string) (string, error) {
	loc := strings.ToLower(strings.TrimSpace(locale))
	if loc == "" {
		return DefaultLocale, nil
	}
	if loc != "en" && loc != "de" {
		return "", &ValidationError{Issues: []ValidationIssue{{Field: "locale", Code: "vocab.locale.invalid"}}}
	}
	return loc, nil
}

func hasControlRunes(s string) bool {
	for _, r := range s {
		if unicode.IsControl(r) {
			return true
		}
	}
	return false
}

func validateTagCodeSlice(raw []string, field string) ([]string, []ValidationIssue) {
	var issues []ValidationIssue
	if len(raw) > MaxTagCodes {
		issues = append(issues, ValidationIssue{Field: field, Code: "vocab.tag_codes.too_many", Params: map[string]any{"max": MaxTagCodes}})
		return nil, issues
	}
	trimmed := trimSlice(raw)
	deduped := search.DedupeStrings(trimmed)
	valid := make([]string, 0, len(deduped))
	for i, code := range deduped {
		if !utf8.ValidString(code) || utf8.RuneCountInString(code) > MaxTagCodeRunes {
			issues = append(issues, ValidationIssue{Field: fmt.Sprintf("%s[%d]", field, i), Code: "vocab.tag_code.too_long", Params: map[string]any{"max": MaxTagCodeRunes}})
			continue
		}
		valid = append(valid, code)
	}
	return valid, issues
}

func trimSlice(in []string) []string {
	out := make([]string, 0, len(in))
	for _, s := range in {
		out = append(out, norm.NFC.String(strings.TrimSpace(s)))
	}
	return out
}

func nonNilStrings(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}

func nullIntPtr(v sql.NullInt64) *int {
	if !v.Valid {
		return nil
	}
	n := int(v.Int64)
	return &n
}

func nullIntPtr64(v *int) sql.NullInt64 {
	if v == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: int64(*v), Valid: true}
}

func validateRichDoc(doc *richtext.Document, field string, limits richtext.Limits) (*richtext.Document, []ValidationIssue) {
	if doc == nil {
		return nil, nil
	}
	clean, err := richtext.ValidateDoc(doc, limits)
	if err == nil {
		return clean, nil
	}
	if ve, ok := errors.AsType[*richtext.ValidationError](err); ok {
		issues := make([]ValidationIssue, 0, len(ve.Issues))
		for _, iss := range ve.Issues {
			issues = append(issues, ValidationIssue{
				Field:  field,
				Code:   iss.Code,
				Params: iss.Params,
			})
		}
		return nil, issues
	}
	return nil, []ValidationIssue{{Field: field, Code: richtext.CodeInvalidStructure}}
}

func boolToInt64(v bool) int64 {
	if v {
		return 1
	}
	return 0
}
