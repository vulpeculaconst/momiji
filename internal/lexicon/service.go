package lexicon

import (
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/search"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
)

const (
	cursorVersion       = "v3"
	maxLexiconMatchTier = 5
)

type entryRow struct {
	ID          int64
	PublicID    string
	Kind        EntryKind
	StrokeCount int64
	SortRank    sql.NullInt64
	MatchTier   sql.NullInt64
	IsCommon    int64
}

// Service encapsulates unified lexicon querying, search compilation, cursor pagination,
// locale fallback resolution, and batched SQLite hydration.
type Service struct {
	db                *db.DB
	publicLexiconRead bool
}

// NewService constructs a lexicon Service backed by database.
func NewService(database *db.DB, publicLexiconRead bool) *Service {
	return &Service{
		db:                database,
		publicLexiconRead: publicLexiconRead,
	}
}

// List returns a filtered, sorted, cursor-paginated unified list of kanji, radicals,
// and vocabulary using the read pool and batched child loaders (zero N+1 queries).
func (s *Service) List(ctx context.Context, actor authz.Principal, filter ListFilter) (ListResult, error) {
	if err := authz.CanReadCanonicalLexicon(actor, s.publicLexiconRead); err != nil {
		return ListResult{}, err
	}
	normFilter, issues := validateListFilter(filter)
	if len(issues) > 0 {
		return ListResult{}, &ValidationError{Issues: issues}
	}

	var (
		kCompiled       search.CompiledKanjiQuery
		rCompiled       search.CompiledRadicalQuery
		vCompiled       search.CompiledVocabQuery
		includeKanji    = normFilter.kind == "" || normFilter.kind == EntryKindKanji
		includeRadicals = normFilter.kind == "" || normFilter.kind == EntryKindRadical
		includeVocab    = (normFilter.kind == "" || normFilter.kind == EntryKindVocab) && !normFilter.minStrokes.Valid && !normFilter.maxStrokes.Valid
	)
	if normFilter.query.Valid {
		if includeKanji {
			kCompiled = search.CompileKanjiQuery(normFilter.query.String)
			includeKanji = !kCompiled.Impossible
		}
		if includeRadicals {
			rCompiled = search.CompileRadicalQuery(normFilter.query.String)
			includeRadicals = !rCompiled.Impossible
		}
		if includeVocab {
			if hasNonVocabQualifier(normFilter.query.String) {
				includeVocab = false
			} else {
				vCompiled = search.CompileVocabQuery(normFilter.query.String)
				includeVocab = vCompiled.FTSQuery != ""
			}
		}
	}

	kParams, kanjiOK := resolveKanjiFilterParams(normFilter, kCompiled, includeKanji)
	rParams, radicalOK := resolveRadicalFilterParams(normFilter, rCompiled, includeRadicals)
	includeKanji = kanjiOK
	includeRadicals = radicalOK

	useKanjiFTS := includeKanji && kCompiled.FTSQuery != ""
	useRadicalFTS := includeRadicals && rCompiled.FTSQuery != ""
	useVocabFTS := includeVocab && vCompiled.FTSQuery != ""
	hasFTS := useKanjiFTS || useRadicalFTS || useVocabFTS

	resolvedSort := resolveLexiconSort(normFilter.sort, hasFTS)
	resolvedOrder := resolveLexiconOrder(resolvedSort, normFilter.order)

	var sortDirParam sql.NullString
	if resolvedOrder != "" {
		sortDirParam = sql.NullString{String: string(resolvedOrder), Valid: true}
	}

	var (
		cursorPublicID sql.NullString
		cursorTier     sql.NullInt64
		cursorStrokes  sql.NullInt64
		cursorRank     sql.NullInt64
		cursorRow      *entryRow
	)
	if normFilter.cursor != "" {
		decodedRow, err := decodeCursor(normFilter.cursor, resolvedSort, resolvedOrder, includeVocab)
		if err != nil {
			return ListResult{}, err
		}
		cursorRow = &decodedRow
		if decodedRow.Kind != EntryKindVocab || resolvedSort == SortByID {
			cursorPublicID = sql.NullString{String: decodedRow.PublicID, Valid: true}
			if decodedRow.MatchTier.Valid && resolvedSort == SortByRelevance && includeVocab && decodedRow.Kind != EntryKindVocab {
				cursorTier = sql.NullInt64{Int64: unmapKRMatchTier(decodedRow.MatchTier.Int64), Valid: true}
			} else {
				cursorTier = decodedRow.MatchTier
			}
			cursorStrokes = sql.NullInt64{Int64: decodedRow.StrokeCount, Valid: decodedRow.StrokeCount > 0 && decodedRow.Kind != EntryKindVocab}
			cursorRank = decodedRow.SortRank
		}
	}

	if !includeKanji && !includeRadicals && !includeVocab {
		return emptyListResult(), nil
	}

	var result ListResult
	err := s.db.ReadTx(ctx, func(rq *sqlcgen.Queries) error {
		skipKR := false
		krCursorPubID := cursorPublicID
		if cursorRow != nil && cursorRow.Kind == EntryKindVocab {
			vRow, vErr := rq.GetVocabByPublicID(ctx, cursorRow.PublicID)
			if vErr != nil {
				if errors.Is(vErr, sql.ErrNoRows) {
					return ErrInvalidCursor
				}
				return fmt.Errorf("resolve unified lexicon vocab cursor: %w", vErr)
			}
			cursorRow.ID = vRow.ID
			cursorRow.IsCommon = vRow.IsCommon
			cursorRow.SortRank = sql.NullInt64{Int64: vRow.FrequencySortKey, Valid: true}
			switch resolvedSort {
			case SortByID:
				krCursorPubID = sql.NullString{String: cursorRow.PublicID, Valid: true}
			case SortByStrokes:
				skipKR = true
			case SortByRelevance:
				unifiedTier := computeUnifiedVocabMatchTier(vRow.DisplayForm, vRow.PrimaryReading, vCompiled)
				cursorRow.MatchTier = sql.NullInt64{Int64: unifiedTier, Valid: true}
				switch unifiedTier {
				case 1:
					krCursorPubID = sql.NullString{String: "0", Valid: true}
					cursorTier = sql.NullInt64{Int64: 0, Valid: true}
					cursorStrokes = sql.NullInt64{Int64: vocabStrokeSentinel, Valid: true}
					cursorRank = sql.NullInt64{}
				case 4:
					krCursorPubID = sql.NullString{String: "0", Valid: true}
					cursorTier = sql.NullInt64{Int64: 3, Valid: true}
					cursorStrokes = sql.NullInt64{Int64: vocabStrokeSentinel, Valid: true}
					cursorRank = sql.NullInt64{}
				default:
					skipKR = true
				}
			}
		}

		var kanjiTotal int64
		if includeKanji {
			var err error
			if useKanjiFTS {
				kanjiTotal, err = rq.CountSearchKanji(ctx, sqlcgen.CountSearchKanjiParams{
					FtsQuery:        kCompiled.FTSQuery,
					JlptMask:        kParams.jlptMask,
					JoyoGrade:       kParams.joyoGrade,
					MinStrokes:      kParams.minStrokes,
					MaxStrokes:      kParams.maxStrokes,
					CompositionType: kParams.compositionType,
				})
			} else {
				kanjiTotal, err = rq.CountKanji(ctx, sqlcgen.CountKanjiParams{
					JlptMask:        kParams.jlptMask,
					JoyoGrade:       kParams.joyoGrade,
					MinStrokes:      kParams.minStrokes,
					MaxStrokes:      kParams.maxStrokes,
					CompositionType: kParams.compositionType,
				})
			}
			if err != nil {
				return fmt.Errorf("count unified lexicon kanji: %w", err)
			}
		}

		var radicalTotal int64
		if includeRadicals {
			var err error
			if useRadicalFTS {
				radicalTotal, err = rq.CountSearchLexiconRadicals(ctx, sqlcgen.CountSearchLexiconRadicalsParams{
					FtsQuery:     rCompiled.FTSQuery,
					KangxiNumber: rParams.kangxiNumber,
					MinStrokes:   rParams.minStrokes,
					MaxStrokes:   rParams.maxStrokes,
					Position:     rParams.position,
				})
			} else {
				radicalTotal, err = rq.CountLexiconRadicals(ctx, sqlcgen.CountLexiconRadicalsParams{
					KangxiNumber: rParams.kangxiNumber,
					MinStrokes:   rParams.minStrokes,
					MaxStrokes:   rParams.maxStrokes,
					Position:     rParams.position,
				})
			}
			if err != nil {
				return fmt.Errorf("count unified lexicon radicals: %w", err)
			}
		}

		queryLimit := int64(normFilter.limit + 1)

		var vocabTotal int64
		var vocabRows []entryRow
		if includeVocab {
			var vErr error
			vocabTotal, vocabRows, vErr = fetchVocabCountAndRows(ctx, rq, vCompiled, useVocabFTS, resolvedSort, resolvedOrder, queryLimit, cursorRow)
			if vErr != nil {
				return vErr
			}
		}

		total := kanjiTotal + radicalTotal + vocabTotal
		if total == 0 {
			result = emptyListResult()
			return nil
		}

		var (
			krRows []entryRow
			err    error
		)

		switch {
		case skipKR || (!includeKanji && !includeRadicals):
			krRows = nil
		case useKanjiFTS && useRadicalFTS:
			searchRows, searchErr := rq.SearchLexiconEntries(ctx, sqlcgen.SearchLexiconEntriesParams{
				CursorPublicID:       krCursorPubID,
				CursorTier:           cursorTier,
				CursorRank:           cursorRank,
				CursorStrokes:        cursorStrokes,
				Limit:                queryLimit,
				SortBy:               string(resolvedSort),
				SortDir:              sortDirParam,
				KanjiExactText:       kCompiled.ExactText,
				KanjiExactLower:      kCompiled.ExactLower,
				KanjiExactOnKana:     kCompiled.ExactOnKana,
				KanjiExactKunKana:    kCompiled.ExactKunKana,
				KanjiPrefixLower:     kCompiled.PrefixLower,
				KanjiPrefixOnKana:    kCompiled.PrefixOnKana,
				KanjiPrefixKunKana:   kCompiled.PrefixKunKana,
				KanjiFtsQuery:        kCompiled.FTSQuery,
				JlptMask:             kParams.jlptMask,
				JoyoGrade:            kParams.joyoGrade,
				KanjiMinStrokes:      kParams.minStrokes,
				KanjiMaxStrokes:      kParams.maxStrokes,
				CompositionType:      kParams.compositionType,
				RadicalExactText:     rCompiled.ExactText,
				RadicalExactLower:    rCompiled.ExactLower,
				RadicalExactKunKana:  rCompiled.ExactKunKana,
				RadicalPrefixLower:   rCompiled.PrefixLower,
				RadicalPrefixKunKana: rCompiled.PrefixKunKana,
				RadicalFtsQuery:      rCompiled.FTSQuery,
				KangxiNumber:         rParams.kangxiNumber,
				RadicalMinStrokes:    rParams.minStrokes,
				RadicalMaxStrokes:    rParams.maxStrokes,
				Position:             rParams.position,
			})
			err = searchErr
			krRows = entryRowsFromSearch(searchRows)
		case useKanjiFTS && !includeRadicals:
			searchRows, searchErr := rq.SearchLexiconEntriesKanjiOnly(ctx, sqlcgen.SearchLexiconEntriesKanjiOnlyParams{
				CursorPublicID:     krCursorPubID,
				CursorTier:         cursorTier,
				CursorRank:         cursorRank,
				CursorStrokes:      cursorStrokes,
				Limit:              queryLimit,
				SortBy:             string(resolvedSort),
				SortDir:            sortDirParam,
				KanjiExactText:     kCompiled.ExactText,
				KanjiExactLower:    kCompiled.ExactLower,
				KanjiExactOnKana:   kCompiled.ExactOnKana,
				KanjiExactKunKana:  kCompiled.ExactKunKana,
				KanjiPrefixLower:   kCompiled.PrefixLower,
				KanjiPrefixOnKana:  kCompiled.PrefixOnKana,
				KanjiPrefixKunKana: kCompiled.PrefixKunKana,
				KanjiFtsQuery:      kCompiled.FTSQuery,
				JlptMask:           kParams.jlptMask,
				JoyoGrade:          kParams.joyoGrade,
				KanjiMinStrokes:    kParams.minStrokes,
				KanjiMaxStrokes:    kParams.maxStrokes,
				CompositionType:    kParams.compositionType,
			})
			err = searchErr
			krRows = entryRowsFromKanjiSearch(searchRows)
		case useRadicalFTS && !includeKanji:
			searchRows, searchErr := rq.SearchLexiconEntriesRadicalOnly(ctx, sqlcgen.SearchLexiconEntriesRadicalOnlyParams{
				CursorPublicID:       krCursorPubID,
				CursorTier:           cursorTier,
				CursorRank:           cursorRank,
				CursorStrokes:        cursorStrokes,
				Limit:                queryLimit,
				SortBy:               string(resolvedSort),
				SortDir:              sortDirParam,
				RadicalExactText:     rCompiled.ExactText,
				RadicalExactLower:    rCompiled.ExactLower,
				RadicalExactKunKana:  rCompiled.ExactKunKana,
				RadicalPrefixLower:   rCompiled.PrefixLower,
				RadicalPrefixKunKana: rCompiled.PrefixKunKana,
				RadicalFtsQuery:      rCompiled.FTSQuery,
				KangxiNumber:         rParams.kangxiNumber,
				RadicalMinStrokes:    rParams.minStrokes,
				RadicalMaxStrokes:    rParams.maxStrokes,
				Position:             rParams.position,
			})
			err = searchErr
			krRows = entryRowsFromRadicalSearch(searchRows)
		case !useKanjiFTS && !useRadicalFTS:
			listRows, listErr := rq.ListLexiconEntries(ctx, sqlcgen.ListLexiconEntriesParams{
				CursorPublicID:    krCursorPubID,
				CursorStrokes:     cursorStrokes,
				CursorRank:        cursorRank,
				Limit:             queryLimit,
				SortBy:            string(resolvedSort),
				SortDir:           sortDirParam,
				IncludeKanji:      boolToInt64(includeKanji),
				JlptMask:          kParams.jlptMask,
				JoyoGrade:         kParams.joyoGrade,
				KanjiMinStrokes:   kParams.minStrokes,
				KanjiMaxStrokes:   kParams.maxStrokes,
				CompositionType:   kParams.compositionType,
				IncludeRadicals:   boolToInt64(includeRadicals),
				KangxiNumber:      rParams.kangxiNumber,
				RadicalMinStrokes: rParams.minStrokes,
				RadicalMaxStrokes: rParams.maxStrokes,
				Position:          rParams.position,
			})
			err = listErr
			krRows = entryRowsFromList(listRows)
		default:
			return fmt.Errorf(
				"asymmetric lexicon FTS dispatch: includeKanji=%t useKanjiFTS=%t includeRadicals=%t useRadicalFTS=%t",
				includeKanji,
				useKanjiFTS,
				includeRadicals,
				useRadicalFTS,
			)
		}
		if err != nil {
			return fmt.Errorf("query unified lexicon entries: %w", err)
		}

		// Remap kanji/radical tiers when vocab is included and k-way merge streams.
		var rows []entryRow
		if includeVocab {
			for i := range krRows {
				remapKRMatchTier(&krRows[i])
			}
			merged := make([]entryRow, 0, len(krRows)+len(vocabRows))
			merged = append(merged, krRows...)
			merged = append(merged, vocabRows...)
			if len(vocabRows) > 0 {
				slices.SortFunc(merged, func(a, b entryRow) int {
					return compareEntryRows(a, b, resolvedSort, resolvedOrder)
				})
			}
			if cursorRow != nil {
				filtered := merged[:0]
				for _, r := range merged {
					if compareEntryRows(r, *cursorRow, resolvedSort, resolvedOrder) > 0 {
						filtered = append(filtered, r)
					}
				}
				merged = filtered
			}
			rows = merged
		} else {
			rows = krRows
		}

		hasMore := len(rows) > normFilter.limit
		if hasMore {
			rows = rows[:normFilter.limit]
		}

		if len(rows) == 0 {
			result = ListResult{
				Items:        make([]EntryListItem, 0),
				Total:        int(total),
				KanjiTotal:   int(kanjiTotal),
				RadicalTotal: int(radicalTotal),
				VocabTotal:   int(vocabTotal),
			}
			return nil
		}

		items, err := hydrateEntries(ctx, rq, rows, normFilter.locale)
		if err != nil {
			return err
		}

		var nextCursor string
		if hasMore {
			nextCursor = encodeCursor(resolvedSort, resolvedOrder, includeVocab, rows[len(rows)-1])
		}

		result = ListResult{
			Items:        items,
			Total:        int(total),
			KanjiTotal:   int(kanjiTotal),
			RadicalTotal: int(radicalTotal),
			VocabTotal:   int(vocabTotal),
			NextCursor:   nextCursor,
		}
		return nil
	})
	if err != nil {
		return ListResult{}, err
	}
	return result, nil
}

func hydrateEntries(
	ctx context.Context,
	rq *sqlcgen.Queries,
	rows []entryRow,
	locale string,
) ([]EntryListItem, error) {
	allIDs := make([]int64, 0, len(rows))
	kanjiIDs := make([]int64, 0, len(rows))
	radicalIDs := make([]int64, 0, len(rows))
	vocabIDs := make([]int64, 0, len(rows))

	for _, row := range rows {
		allIDs = append(allIDs, row.ID)
		switch row.Kind {
		case EntryKindKanji:
			kanjiIDs = append(kanjiIDs, row.ID)
		case EntryKindRadical:
			radicalIDs = append(radicalIDs, row.ID)
		case EntryKindVocab:
			vocabIDs = append(vocabIDs, row.ID)
		}
	}

	tagRows, err := rq.ListEntryTagsByEntryIDs(ctx, allIDs)
	if err != nil {
		return nil, fmt.Errorf("batch list lexicon entry tags: %w", err)
	}
	tagsByID := make(map[int64][]Tag, len(rows))
	for _, t := range tagRows {
		tagsByID[t.EntryID] = append(tagsByID[t.EntryID], Tag{
			Key:   t.Key,
			Value: t.Value,
		})
	}

	kanjiByID := make(map[int64]sqlcgen.ListKanjiByIDsRow, len(kanjiIDs))
	readingsByID := make(map[int64][]KanjiReading, len(kanjiIDs))
	meaningsByIDLocale := make(map[int64]map[string][]KanjiMeaning, len(kanjiIDs))

	if len(kanjiIDs) > 0 {
		kRows, err := rq.ListKanjiByIDs(ctx, kanjiIDs)
		if err != nil {
			return nil, fmt.Errorf("batch list kanji rows: %w", err)
		}
		for _, kr := range kRows {
			kanjiByID[kr.ID] = kr
		}

		readingRows, err := rq.ListKanjiReadingsByKanjiIDs(ctx, kanjiIDs)
		if err != nil {
			return nil, fmt.Errorf("batch list kanji readings: %w", err)
		}
		for _, rr := range readingRows {
			readingsByID[rr.KanjiID] = append(readingsByID[rr.KanjiID], KanjiReading{
				Type:      rr.ReadingType,
				Reading:   rr.Reading,
				Okurigana: rr.Okurigana,
				IsPrimary: rr.IsPrimary != 0,
				IsJoyo:    rr.IsJoyo != 0,
				SortOrder: int(rr.SortOrder),
			})
		}

		meaningRows, err := rq.ListKanjiMeaningsByKanjiIDs(ctx, kanjiIDs)
		if err != nil {
			return nil, fmt.Errorf("batch list kanji meanings: %w", err)
		}
		for _, mr := range meaningRows {
			byLoc := meaningsByIDLocale[mr.KanjiID]
			if byLoc == nil {
				byLoc = make(map[string][]KanjiMeaning, 2)
				meaningsByIDLocale[mr.KanjiID] = byLoc
			}
			byLoc[mr.Locale] = append(byLoc[mr.Locale], KanjiMeaning{
				Text:      mr.Meaning,
				IsPrimary: mr.IsPrimary != 0,
				SortOrder: int(mr.SortOrder),
			})
		}
	}

	radicalsByID := make(map[int64]sqlcgen.ListRadicalsByIDsRow, len(radicalIDs))
	positionsByID := make(map[int64][]string, len(radicalIDs))
	radTranslationsByID := make(map[int64]map[string]radicalTranslation, len(radicalIDs))

	if len(radicalIDs) > 0 {
		rRows, err := rq.ListRadicalsByIDs(ctx, radicalIDs)
		if err != nil {
			return nil, fmt.Errorf("batch list radical rows: %w", err)
		}
		for _, rr := range rRows {
			radicalsByID[rr.ID] = rr
		}

		posRows, err := rq.ListRadicalPositionsByIDs(ctx, radicalIDs)
		if err != nil {
			return nil, fmt.Errorf("batch list radical positions: %w", err)
		}
		for _, pr := range posRows {
			positionsByID[pr.RadicalID] = append(positionsByID[pr.RadicalID], pr.Position)
		}

		trRows, err := rq.ListRadicalTranslationsByIDs(ctx, radicalIDs)
		if err != nil {
			return nil, fmt.Errorf("batch list radical translations: %w", err)
		}
		for _, tr := range trRows {
			byLoc := radTranslationsByID[tr.RadicalID]
			if byLoc == nil {
				byLoc = make(map[string]radicalTranslation, 2)
				radTranslationsByID[tr.RadicalID] = byLoc
			}
			byLoc[tr.Locale] = radicalTranslation{
				locale:   tr.Locale,
				name:     tr.Name,
				mnemonic: tr.Mnemonic,
			}
		}
	}

	vocabRowsByID, vocabEntriesByID, vocabLocByID, err := hydrateVocabMap(ctx, rq, vocabIDs, locale)
	if err != nil {
		return nil, err
	}

	chain := localeFallbackChain(locale)
	items := make([]EntryListItem, 0, len(rows))
	for _, row := range rows {
		tags := tagsByID[row.ID]
		if tags == nil {
			tags = make([]Tag, 0)
		}

		if row.Kind == EntryKindVocab {
			vr, ok := vocabRowsByID[row.ID]
			if !ok {
				return nil, fmt.Errorf("missing vocab hydration row for entry %d", row.ID)
			}
			items = append(items, makeVocabEntryListItem(vr, vocabEntriesByID[row.ID], vocabLocByID[row.ID], tags))
			continue
		}

		if row.Kind == EntryKindKanji {
			kr, ok := kanjiByID[row.ID]
			if !ok {
				return nil, fmt.Errorf("missing kanji hydration row for entry %d", row.ID)
			}
			resolvedLoc, meanings := resolveListMeanings(meaningsByIDLocale[row.ID], chain)
			readings := readingsByID[row.ID]
			if readings == nil {
				readings = make([]KanjiReading, 0)
			}
			char := kr.Character
			items = append(items, EntryListItem{
				ID:             kr.PublicID,
				Kind:           EntryKindKanji,
				Character:      &char,
				StrokeCount:    int(kr.StrokeCount),
				ResolvedLocale: resolvedLoc,
				Tags:           tags,
				Kanji: &KanjiEntry{
					Codepoint:       formatCodepoint(kr.Character),
					KangxiRadicalID: nullStringPtr(kr.KangxiRadicalPublicID),
					JLPTLevel:       nullIntPtr(kr.JlptLevel),
					JoyoGrade:       nullIntPtr(kr.JoyoGrade),
					FrequencyRank:   nullIntPtr(kr.FrequencyRank),
					CompositionType: nullStringPtr(kr.CompositionType),
					Meanings:        meanings,
					Readings:        readings,
				},
				CreatedAt: time.Unix(kr.CreatedAt, 0).UTC(),
				UpdatedAt: time.Unix(kr.UpdatedAt, 0).UTC(),
			})
			continue
		}

		rr, ok := radicalsByID[row.ID]
		if !ok {
			return nil, fmt.Errorf("missing radical hydration row for entry %d", row.ID)
		}
		resolvedLoc, name, mnemonic := resolveRadicalTranslation(radTranslationsByID[row.ID], locale)
		positions := positionsByID[row.ID]
		if positions == nil {
			positions = make([]string, 0)
		}
		items = append(items, EntryListItem{
			ID:             rr.PublicID,
			Kind:           EntryKindRadical,
			Character:      nullStringPtr(rr.Character),
			StrokeCount:    int(rr.StrokeCount),
			ResolvedLocale: resolvedLoc,
			Tags:           tags,
			Radical: &RadicalEntry{
				Slug:               rr.Slug,
				KangxiNumber:       nullIntPtr(rr.KangxiNumber),
				CanonicalRadicalID: nullStringPtr(rr.CanonicalRadicalPublicID),
				JapaneseName:       rr.JapaneseName,
				Positions:          positions,
				Name:               name,
				Mnemonic:           mnemonic,
			},
			CreatedAt: time.Unix(rr.CreatedAt, 0).UTC(),
			UpdatedAt: time.Unix(rr.UpdatedAt, 0).UTC(),
		})
	}

	return items, nil
}

type radicalTranslation struct {
	locale   string
	name     string
	mnemonic string
}

type normalizedListFilter struct {
	locale     string
	kind       EntryKind
	query      sql.NullString
	minStrokes sql.NullInt64
	maxStrokes sql.NullInt64
	sort       SortBy
	order      SortOrder
	limit      int
	cursor     string
}

func validateListFilter(f ListFilter) (normalizedListFilter, []ValidationIssue) {
	var out normalizedListFilter
	var issues []ValidationIssue

	loc := strings.TrimSpace(f.Locale)
	if loc == "" {
		loc = DefaultLocale
	}
	if !isSupportedLocale(loc) {
		issues = append(issues, ValidationIssue{
			Field: "locale",
			Code:  "lexicon.locale.invalid",
		})
	}
	out.locale = loc

	kind := EntryKind(strings.TrimSpace(string(f.Kind)))
	if kind != "" && !kind.IsValid() {
		issues = append(issues, ValidationIssue{
			Field: "kind",
			Code:  "lexicon.kind.invalid",
		})
	}
	out.kind = kind

	if f.Query != "" {
		if !utf8.ValidString(f.Query) {
			issues = append(issues, ValidationIssue{
				Field: "q",
				Code:  "lexicon.query.invalid_utf8",
			})
		} else if q := norm.NFC.String(strings.TrimSpace(f.Query)); q != "" {
			if utf8.RuneCountInString(q) > MaxQueryRunes {
				issues = append(issues, ValidationIssue{
					Field:  "q",
					Code:   "lexicon.query.too_long",
					Params: map[string]any{"max": MaxQueryRunes},
				})
			} else {
				out.query = sql.NullString{String: q, Valid: true}
			}
		}
	}

	if f.MinStrokes != nil {
		if *f.MinStrokes < MinStrokeCount || *f.MinStrokes > MaxStrokeCount {
			issues = append(issues, ValidationIssue{
				Field:  "minStrokes",
				Code:   "lexicon.stroke_count.out_of_range",
				Params: map[string]any{"min": MinStrokeCount, "max": MaxStrokeCount},
			})
		} else {
			out.minStrokes = sql.NullInt64{Int64: int64(*f.MinStrokes), Valid: true}
		}
	}

	if f.MaxStrokes != nil {
		if *f.MaxStrokes < MinStrokeCount || *f.MaxStrokes > MaxStrokeCount {
			issues = append(issues, ValidationIssue{
				Field:  "maxStrokes",
				Code:   "lexicon.stroke_count.out_of_range",
				Params: map[string]any{"min": MinStrokeCount, "max": MaxStrokeCount},
			})
		} else {
			out.maxStrokes = sql.NullInt64{Int64: int64(*f.MaxStrokes), Valid: true}
		}
	}

	if out.minStrokes.Valid && out.maxStrokes.Valid && out.minStrokes.Int64 > out.maxStrokes.Int64 {
		issues = append(issues, ValidationIssue{
			Field: "minStrokes",
			Code:  "lexicon.stroke_range.invalid",
		})
	}

	if f.Sort != "" && !f.Sort.IsValid() {
		issues = append(issues, ValidationIssue{
			Field: "sort",
			Code:  "lexicon.sort.invalid",
		})
	}
	out.sort = f.Sort

	if f.Order != "" && !f.Order.IsValid() {
		issues = append(issues, ValidationIssue{
			Field: "order",
			Code:  "lexicon.order.invalid",
		})
	}
	out.order = f.Order

	limit := f.Limit
	if limit == 0 {
		limit = DefaultLimit
	}
	if limit < MinLimit || limit > MaxLimit {
		issues = append(issues, ValidationIssue{
			Field:  "limit",
			Code:   "pagination.limit.out_of_range",
			Params: map[string]any{"min": MinLimit, "max": MaxLimit},
		})
	}
	out.limit = limit
	out.cursor = strings.TrimSpace(f.Cursor)

	return out, issues
}

type kanjiFilterParams struct {
	jlptMask        sql.NullInt64
	joyoGrade       sql.NullInt64
	minStrokes      sql.NullInt64
	maxStrokes      sql.NullInt64
	compositionType sql.NullString
}

type radicalFilterParams struct {
	kangxiNumber sql.NullInt64
	minStrokes   sql.NullInt64
	maxStrokes   sql.NullInt64
	position     sql.NullString
}

func resolveKanjiFilterParams(
	normFilter normalizedListFilter,
	compiled search.CompiledKanjiQuery,
	enabled bool,
) (kanjiFilterParams, bool) {
	if !enabled {
		return kanjiFilterParams{}, false
	}

	out := kanjiFilterParams{
		minStrokes: normFilter.minStrokes,
		maxStrokes: normFilter.maxStrokes,
	}

	if len(compiled.JLPTLevels) > 0 {
		var mask int64
		for _, lvl := range compiled.JLPTLevels {
			mask |= int64(1) << (lvl - 1)
		}
		out.jlptMask = sql.NullInt64{Int64: mask, Valid: true}
	}
	if compiled.JoyoGrade != nil {
		out.joyoGrade = sql.NullInt64{Int64: int64(*compiled.JoyoGrade), Valid: true}
	}
	if compiled.CompositionType != nil {
		out.compositionType = sql.NullString{String: *compiled.CompositionType, Valid: true}
	}
	if compiled.MinStrokes != nil {
		v := int64(*compiled.MinStrokes)
		if !out.minStrokes.Valid || v > out.minStrokes.Int64 {
			out.minStrokes = sql.NullInt64{Int64: v, Valid: true}
		}
	}
	if compiled.MaxStrokes != nil {
		v := int64(*compiled.MaxStrokes)
		if !out.maxStrokes.Valid || v < out.maxStrokes.Int64 {
			out.maxStrokes = sql.NullInt64{Int64: v, Valid: true}
		}
	}
	if out.minStrokes.Valid && out.maxStrokes.Valid && out.minStrokes.Int64 > out.maxStrokes.Int64 {
		return kanjiFilterParams{}, false
	}
	return out, true
}

func resolveRadicalFilterParams(
	normFilter normalizedListFilter,
	compiled search.CompiledRadicalQuery,
	enabled bool,
) (radicalFilterParams, bool) {
	if !enabled {
		return radicalFilterParams{}, false
	}

	out := radicalFilterParams{
		minStrokes: normFilter.minStrokes,
		maxStrokes: normFilter.maxStrokes,
	}
	if out.minStrokes.Valid && out.minStrokes.Int64 > MaxRadicalStrokeCount {
		return radicalFilterParams{}, false
	}

	if compiled.KangxiNumber != nil {
		out.kangxiNumber = sql.NullInt64{Int64: int64(*compiled.KangxiNumber), Valid: true}
	}
	if compiled.Position != nil {
		out.position = sql.NullString{String: *compiled.Position, Valid: true}
	}
	if compiled.StrokeCount != nil {
		s := int64(*compiled.StrokeCount)
		if (out.minStrokes.Valid && s < out.minStrokes.Int64) ||
			(out.maxStrokes.Valid && s > out.maxStrokes.Int64) {
			return radicalFilterParams{}, false
		}
		out.minStrokes = sql.NullInt64{Int64: s, Valid: true}
		out.maxStrokes = sql.NullInt64{Int64: s, Valid: true}
	}
	if out.minStrokes.Valid && out.maxStrokes.Valid && out.minStrokes.Int64 > out.maxStrokes.Int64 {
		return radicalFilterParams{}, false
	}
	return out, true
}

func resolveLexiconSort(requested SortBy, hasFTS bool) SortBy {
	if requested == "" {
		if hasFTS {
			return SortByRelevance
		}
		return SortByStrokes
	}
	if requested == SortByRelevance && !hasFTS {
		return SortByStrokes
	}
	return requested
}

func resolveLexiconOrder(sortBy SortBy, requested SortOrder) SortOrder {
	if sortBy == SortByRelevance {
		return ""
	}
	if requested != "" {
		return requested
	}
	return sortBy.DefaultOrder()
}

func cursorMode(includeVocab bool) string {
	if includeVocab {
		return "u"
	}
	return "k"
}

func encodeCursor(sortBy SortBy, order SortOrder, includeVocab bool, row entryRow) string {
	var tierPart, strokesPart, rankPart string
	if sortBy == SortByRelevance && row.MatchTier.Valid {
		tierPart = strconv.FormatInt(row.MatchTier.Int64, 10)
	}
	if sortBy == SortByStrokes || sortBy == SortByRelevance {
		strokesPart = strconv.FormatInt(row.StrokeCount, 10)
		if row.SortRank.Valid {
			rankPart = strconv.FormatInt(row.SortRank.Int64, 10)
		}
	}
	payload := fmt.Sprintf("%s|%s|%s|%s|%s|%s|%s|%s|%s",
		cursorVersion,
		cursorMode(includeVocab),
		sortBy,
		order,
		row.Kind,
		tierPart,
		strokesPart,
		rankPart,
		row.PublicID,
	)
	return base64.RawURLEncoding.EncodeToString([]byte(payload))
}

func decodeCursor(
	raw string,
	expectedSort SortBy,
	expectedOrder SortOrder,
	expectedIncludeVocab bool,
) (entryRow, error) {
	if len(raw) > MaxCursorLength {
		return entryRow{}, ErrInvalidCursor
	}
	decoded, err := base64.RawURLEncoding.Strict().DecodeString(raw)
	if err != nil {
		return entryRow{}, ErrInvalidCursor
	}

	parts := strings.Split(string(decoded), "|")
	if len(parts) != 9 || parts[0] != cursorVersion || parts[1] != cursorMode(expectedIncludeVocab) || parts[2] != string(expectedSort) || parts[3] != string(expectedOrder) {
		return entryRow{}, ErrInvalidCursor
	}

	kind := EntryKind(parts[4])
	if !kind.IsValid() {
		return entryRow{}, ErrInvalidCursor
	}
	tierStr := parts[5]
	strokesStr := parts[6]
	rankStr := parts[7]
	pubID := parts[8]

	if !publicid.IsValid(pubID) {
		return entryRow{}, ErrInvalidCursor
	}

	row := entryRow{PublicID: pubID, Kind: kind}
	if expectedSort == SortByRelevance {
		tier, parseErr := strconv.ParseInt(tierStr, 10, 64)
		if parseErr != nil || tier < 0 || tier > maxLexiconMatchTier {
			return entryRow{}, ErrInvalidCursor
		}
		row.MatchTier = sql.NullInt64{Int64: tier, Valid: true}
	} else if tierStr != "" {
		return entryRow{}, ErrInvalidCursor
	}

	if expectedSort == SortByID {
		if strokesStr != "" || rankStr != "" {
			return entryRow{}, ErrInvalidCursor
		}
		return row, nil
	}

	strokes, parseErr := strconv.ParseInt(strokesStr, 10, 64)
	if parseErr != nil ||
		(kind == EntryKindVocab && strokes != vocabStrokeSentinel) ||
		(kind != EntryKindVocab && (strokes < MinStrokeCount || strokes > MaxStrokeCount)) {
		return entryRow{}, ErrInvalidCursor
	}
	row.StrokeCount = strokes

	if rankStr != "" {
		rank, rankErr := strconv.ParseInt(rankStr, 10, 64)
		if rankErr != nil || rank < 1 {
			return entryRow{}, ErrInvalidCursor
		}
		row.SortRank = sql.NullInt64{Int64: rank, Valid: true}
	}

	return row, nil
}

func entryRowsFromList(in []sqlcgen.ListLexiconEntriesRow) []entryRow {
	out := make([]entryRow, len(in))
	for i, r := range in {
		out[i] = entryRow{
			ID:          r.ID,
			PublicID:    r.PublicID,
			Kind:        EntryKind(r.Kind),
			StrokeCount: r.StrokeCount,
			SortRank:    r.SortRank,
		}
	}
	return out
}

func entryRowsFromSearch(in []sqlcgen.SearchLexiconEntriesRow) []entryRow {
	out := make([]entryRow, len(in))
	for i, r := range in {
		out[i] = entryRow{
			ID:          r.ID,
			PublicID:    r.PublicID,
			Kind:        EntryKind(r.Kind),
			StrokeCount: r.StrokeCount,
			SortRank:    r.SortRank,
			MatchTier:   sql.NullInt64{Int64: r.MatchTier, Valid: true},
		}
	}
	return out
}

func entryRowsFromKanjiSearch(in []sqlcgen.SearchLexiconEntriesKanjiOnlyRow) []entryRow {
	out := make([]entryRow, len(in))
	for i, r := range in {
		out[i] = entryRow{
			ID:          r.ID,
			PublicID:    r.PublicID,
			Kind:        EntryKind(r.Kind),
			StrokeCount: r.StrokeCount,
			SortRank:    r.SortRank,
			MatchTier:   sql.NullInt64{Int64: r.MatchTier, Valid: true},
		}
	}
	return out
}

func entryRowsFromRadicalSearch(in []sqlcgen.SearchLexiconEntriesRadicalOnlyRow) []entryRow {
	out := make([]entryRow, len(in))
	for i, r := range in {
		out[i] = entryRow{
			ID:          r.ID,
			PublicID:    r.PublicID,
			Kind:        EntryKind(r.Kind),
			StrokeCount: r.StrokeCount,
			SortRank:    r.SortRank,
			MatchTier:   sql.NullInt64{Int64: r.MatchTier, Valid: true},
		}
	}
	return out
}

func emptyListResult() ListResult {
	return ListResult{
		Items: make([]EntryListItem, 0),
	}
}

func isSupportedLocale(locale string) bool {
	return locale == "en" || locale == "de"
}

func localeFallbackChain(locale string) []string {
	if locale == "de" {
		return []string{"de", "en"}
	}
	return []string{"en"}
}

func resolveListMeanings(byLocale map[string][]KanjiMeaning, chain []string) (string, []KanjiMeaning) {
	for _, loc := range chain {
		if ms := byLocale[loc]; len(ms) > 0 {
			return loc, ms
		}
	}
	return "", make([]KanjiMeaning, 0)
}

func resolveRadicalTranslation(byLocale map[string]radicalTranslation, requested string) (resolvedLocale, name, mnemonic string) {
	for _, loc := range localeFallbackChain(requested) {
		if tr, ok := byLocale[loc]; ok {
			return tr.locale, tr.name, tr.mnemonic
		}
	}
	for _, loc := range []string{"en", "de"} {
		if tr, ok := byLocale[loc]; ok {
			return tr.locale, tr.name, tr.mnemonic
		}
	}
	return requested, "", ""
}

func formatCodepoint(ch string) string {
	r, _ := utf8.DecodeRuneInString(ch)
	if r == utf8.RuneError {
		return ""
	}
	return fmt.Sprintf("U+%04X", r)
}

func boolToInt64(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

func nullStringPtr(ns sql.NullString) *string {
	if !ns.Valid {
		return nil
	}
	v := ns.String
	return &v
}

func nullIntPtr(ni sql.NullInt64) *int {
	if !ni.Valid {
		return nil
	}
	v := int(ni.Int64)
	return &v
}
