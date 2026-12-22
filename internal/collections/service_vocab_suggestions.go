package collections

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"golang.org/x/text/unicode/norm"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/internal/furigana"
	"github.com/vulpeculaconst/momiji/internal/search"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
)

type suggestionCandidateRow struct {
	id               int64
	isCommon         int64
	frequencySortKey int64
	usuallyKana      int64
}

type readingFacetCount struct {
	readingNorm string
	okurigana   string
	isIrregular bool
	count       int
}

type parsedReadingFilter struct {
	cursorKey     string
	irregularOnly bool
	readingNorm   string
	okurigana     sql.NullString
}

func parseSuggestionReadingFilter(raw string) parsedReadingFilter {
	trimmed := strings.TrimSpace(norm.NFC.String(raw))
	if trimmed == "" || strings.EqualFold(trimmed, "all") {
		return parsedReadingFilter{cursorKey: ""}
	}
	if strings.EqualFold(trimmed, "irregular") {
		return parsedReadingFilter{cursorKey: "irregular", irregularOnly: true}
	}
	stem, okuri, hasDot := strings.Cut(trimmed, ".")
	stemNorm := furigana.NormalizeReadingKana(stem)
	if stemNorm == "" {
		return parsedReadingFilter{cursorKey: ""}
	}
	if hasDot {
		return parsedReadingFilter{
			cursorKey:   stemNorm + "." + okuri,
			readingNorm: stemNorm,
			okurigana:   sql.NullString{String: okuri, Valid: true},
		}
	}
	return parsedReadingFilter{
		cursorKey:   stemNorm,
		readingNorm: stemNorm,
	}
}

// ListVocabSuggestions returns ranked, cursor-paginated vocabulary suggestions for a target kanji
// inside a collection, along with pre-reading-filter reading facets and scope metadata.
func (s *Service) ListVocabSuggestions(
	ctx context.Context,
	actor authz.Principal,
	collectionID string,
	kanjiID string,
	filter VocabSuggestionsFilter,
) (VocabSuggestionsResult, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return VocabSuggestionsResult{}, err
	}
	if !publicid.IsValid(collectionID) || !publicid.IsValid(kanjiID) {
		return VocabSuggestionsResult{}, ErrInvalidID
	}

	normFilter, issues := validateVocabSuggestionsFilter(filter)
	if len(issues) > 0 {
		return VocabSuggestionsResult{}, &ValidationError{Issues: issues}
	}

	rFilter := parseSuggestionReadingFilter(normFilter.readingRaw)
	var cursor *vocabSuggestionCursor
	if normFilter.cursor != "" {
		c, err := decodeVocabSuggestionsCursor(
			normFilter.cursor,
			normFilter.scope,
			rFilter.cursorKey,
			normFilter.includeUsuallyKana,
			normFilter.query,
		)
		if err != nil {
			return VocabSuggestionsResult{}, err
		}
		cursor = &c
	}

	learnedAvailable := s.learnedProvider.Available()
	var learnedIDs []int64
	if learnedAvailable {
		var err error
		learnedIDs, err = s.learnedProvider.ListLearnedKanjiIDs(ctx, actor.UserID)
		if err != nil {
			return VocabSuggestionsResult{}, fmt.Errorf("collections: load learned kanji set: %w", err)
		}
	}

	var result VocabSuggestionsResult
	err := s.db.ReadTx(ctx, func(rq *sqlcgen.Queries) error {
		res, err := resolveCollectionAccess(ctx, rq, actor, collectionID)
		if err != nil {
			return err
		}
		if err := authz.CanViewCollection(actor, res.access); err != nil {
			return err
		}

		kanjiEntry, err := rq.GetLexiconEntryByPublicID(ctx, kanjiID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrKanjiNotFound
			}
			return fmt.Errorf("collections: lookup suggestion kanji: %w", err)
		}
		if EntryKind(kanjiEntry.Kind) != EntryKindKanji {
			return ErrKanjiNotFound
		}

		effectiveLocale := entryoverlay.ResolveActiveDeckLocale(
			normFilter.locale,
			res.effective.EnabledLocales,
			res.effective.PrimaryLocale,
		)

		deckKanjiIDs, err := rq.ListDeckTreeScopeKanjiIDs(ctx, res.target.ID)
		if err != nil {
			return fmt.Errorf("collections: list deck scope kanji: %w", err)
		}
		deckKanjiSet := make(map[int64]bool, len(deckKanjiIDs))
		for _, id := range deckKanjiIDs {
			deckKanjiSet[id] = true
		}

		earlierCols, err := rq.ListEarlierTreeCollections(ctx, res.target.ID)
		if err != nil {
			return fmt.Errorf("collections: list earlier tree collections: %w", err)
		}

		learnedSet := make(map[int64]bool, len(learnedIDs))
		extLearnedCount := 0
		for _, id := range learnedIDs {
			if !learnedSet[id] {
				learnedSet[id] = true
				if !deckKanjiSet[id] {
					extLearnedCount++
				}
			}
		}

		effectiveScope := normFilter.scope
		if effectiveScope == VocabScopeLearned && !learnedAvailable {
			effectiveScope = VocabScopeDeck
		}

		scopeMeta := VocabSuggestionScopeMeta{
			RequestedScope:            normFilter.scope,
			EffectiveScope:            effectiveScope,
			DeckKanjiCount:            len(deckKanjiSet),
			EarlierCollectionCount:    len(earlierCols),
			ExternalLearnedKanjiCount: extLearnedCount,
			LearnedScopeAvailable:     learnedAvailable,
		}

		var ftsQuery string
		if normFilter.query != "" {
			compiled := search.CompileVocabQuery(normFilter.query)
			if compiled.FTSQuery == "" {
				facets, fErr := s.buildSuggestionReadingFacets(ctx, rq, res.target.ID, kanjiEntry.ID, effectiveScope, normFilter.includeUsuallyKana, deckKanjiSet, learnedSet)
				if fErr != nil {
					return fErr
				}
				result = VocabSuggestionsResult{
					Items:         make([]VocabSuggestion, 0),
					Total:         0,
					ReadingFacets: facets,
					ScopeMeta:     scopeMeta,
				}
				return nil
			}
			ftsQuery = compiled.FTSQuery
		}

		var (
			total        int
			pageRows     []suggestionCandidateRow
			facetCounts  []readingFacetCount
			cursorID     sql.NullInt64
			cursorCommon sql.NullInt64
			cursorFreq   sql.NullInt64
		)
		if cursor != nil {
			cursorID = sql.NullInt64{Int64: cursor.vocabID, Valid: true}
			cursorCommon = sql.NullInt64{Int64: cursor.isCommon, Valid: true}
			cursorFreq = sql.NullInt64{Int64: cursor.freqSortKey, Valid: true}
		}
		incKana := sql.NullInt64{Int64: boolToInt64(normFilter.includeUsuallyKana), Valid: true}
		irregOnly := sql.NullInt64{Int64: boolToInt64(rFilter.irregularOnly), Valid: true}
		readNormNull := sql.NullString{String: rFilter.readingNorm, Valid: rFilter.readingNorm != ""}

		switch effectiveScope {
		case VocabScopeDeck:
			rcRows, err := rq.ListDeckKanjiVocabReadingCounts(ctx, sqlcgen.ListDeckKanjiVocabReadingCountsParams{
				KanjiID:            kanjiEntry.ID,
				IncludeUsuallyKana: incKana,
				CollectionID:       res.target.ID,
			})
			if err != nil {
				return fmt.Errorf("collections: list deck reading counts: %w", err)
			}
			for _, rc := range rcRows {
				facetCounts = append(facetCounts, readingFacetCount{
					readingNorm: rc.ReadingNorm,
					okurigana:   rc.Okurigana,
					isIrregular: rc.IsIrregular != 0,
					count:       int(rc.VocabCount),
				})
			}

			if ftsQuery != "" {
				cnt, err := rq.CountSearchDeckKanjiVocabSuggestions(ctx, sqlcgen.CountSearchDeckKanjiVocabSuggestionsParams{
					FtsQuery:           ftsQuery,
					KanjiID:            kanjiEntry.ID,
					IncludeUsuallyKana: incKana,
					IrregularOnly:      irregOnly,
					ReadingNorm:        readNormNull,
					Okurigana:          rFilter.okurigana,
					CollectionID:       res.target.ID,
				})
				if err != nil {
					return fmt.Errorf("collections: count search deck vocab suggestions: %w", err)
				}
				total = int(cnt)
				if total > 0 {
					rows, err := rq.SearchDeckKanjiVocabSuggestions(ctx, sqlcgen.SearchDeckKanjiVocabSuggestionsParams{
						FtsQuery:           ftsQuery,
						KanjiID:            kanjiEntry.ID,
						IncludeUsuallyKana: incKana,
						IrregularOnly:      irregOnly,
						ReadingNorm:        readNormNull,
						Okurigana:          rFilter.okurigana,
						CursorID:           cursorID,
						CursorIsCommon:     cursorCommon,
						CursorFreqKey:      cursorFreq,
						Limit:              int64(normFilter.limit + 1),
						CollectionID:       res.target.ID,
					})
					if err != nil {
						return fmt.Errorf("collections: search deck vocab suggestions: %w", err)
					}
					for _, r := range rows {
						pageRows = append(pageRows, suggestionCandidateRow{
							id:               r.ID,
							isCommon:         r.IsCommon,
							frequencySortKey: r.FrequencySortKey,
							usuallyKana:      r.UsuallyKana,
						})
					}
				}
			} else {
				cnt, err := rq.CountDeckKanjiVocabSuggestions(ctx, sqlcgen.CountDeckKanjiVocabSuggestionsParams{
					KanjiID:            kanjiEntry.ID,
					IncludeUsuallyKana: incKana,
					IrregularOnly:      irregOnly,
					ReadingNorm:        readNormNull,
					Okurigana:          rFilter.okurigana,
					CollectionID:       res.target.ID,
				})
				if err != nil {
					return fmt.Errorf("collections: count deck vocab suggestions: %w", err)
				}
				total = int(cnt)
				if total > 0 {
					rows, err := rq.ListDeckKanjiVocabSuggestions(ctx, sqlcgen.ListDeckKanjiVocabSuggestionsParams{
						KanjiID:            kanjiEntry.ID,
						IncludeUsuallyKana: incKana,
						IrregularOnly:      irregOnly,
						ReadingNorm:        readNormNull,
						Okurigana:          rFilter.okurigana,
						CursorID:           cursorID,
						CursorIsCommon:     cursorCommon,
						CursorFreqKey:      cursorFreq,
						Limit:              int64(normFilter.limit + 1),
						CollectionID:       res.target.ID,
					})
					if err != nil {
						return fmt.Errorf("collections: list deck vocab suggestions: %w", err)
					}
					for _, r := range rows {
						pageRows = append(pageRows, suggestionCandidateRow{
							id:               r.ID,
							isCommon:         r.IsCommon,
							frequencySortKey: r.FrequencySortKey,
							usuallyKana:      r.UsuallyKana,
						})
					}
				}
			}

		case VocabScopeAll:
			rcRows, err := rq.ListKanjiVocabReadingCounts(ctx, sqlcgen.ListKanjiVocabReadingCountsParams{
				KanjiID:            kanjiEntry.ID,
				IncludeUsuallyKana: incKana,
			})
			if err != nil {
				return fmt.Errorf("collections: list kanji reading counts: %w", err)
			}
			for _, rc := range rcRows {
				facetCounts = append(facetCounts, readingFacetCount{
					readingNorm: rc.ReadingNorm,
					okurigana:   rc.Okurigana,
					isIrregular: rc.IsIrregular != 0,
					count:       int(rc.VocabCount),
				})
			}

			if ftsQuery != "" {
				cnt, err := rq.CountSearchKanjiVocabSuggestions(ctx, sqlcgen.CountSearchKanjiVocabSuggestionsParams{
					FtsQuery:           ftsQuery,
					KanjiID:            kanjiEntry.ID,
					IncludeUsuallyKana: incKana,
					IrregularOnly:      irregOnly,
					ReadingNorm:        readNormNull,
					Okurigana:          rFilter.okurigana,
				})
				if err != nil {
					return fmt.Errorf("collections: count search all vocab suggestions: %w", err)
				}
				total = int(cnt)
				if total > 0 {
					rows, err := rq.SearchKanjiVocabSuggestions(ctx, sqlcgen.SearchKanjiVocabSuggestionsParams{
						FtsQuery:           ftsQuery,
						KanjiID:            kanjiEntry.ID,
						IncludeUsuallyKana: incKana,
						IrregularOnly:      irregOnly,
						ReadingNorm:        readNormNull,
						Okurigana:          rFilter.okurigana,
						CursorID:           cursorID,
						CursorIsCommon:     cursorCommon,
						CursorFreqKey:      cursorFreq,
						Limit:              int64(normFilter.limit + 1),
					})
					if err != nil {
						return fmt.Errorf("collections: search all vocab suggestions: %w", err)
					}
					for _, r := range rows {
						pageRows = append(pageRows, suggestionCandidateRow{
							id:               r.ID,
							isCommon:         r.IsCommon,
							frequencySortKey: r.FrequencySortKey,
							usuallyKana:      r.UsuallyKana,
						})
					}
				}
			} else {
				cnt, err := rq.CountKanjiVocabSuggestions(ctx, sqlcgen.CountKanjiVocabSuggestionsParams{
					KanjiID:            kanjiEntry.ID,
					IncludeUsuallyKana: incKana,
					IrregularOnly:      irregOnly,
					ReadingNorm:        readNormNull,
					Okurigana:          rFilter.okurigana,
				})
				if err != nil {
					return fmt.Errorf("collections: count all vocab suggestions: %w", err)
				}
				total = int(cnt)
				if total > 0 {
					rows, err := rq.ListKanjiVocabSuggestions(ctx, sqlcgen.ListKanjiVocabSuggestionsParams{
						KanjiID:            kanjiEntry.ID,
						IncludeUsuallyKana: incKana,
						IrregularOnly:      irregOnly,
						ReadingNorm:        readNormNull,
						Okurigana:          rFilter.okurigana,
						CursorID:           cursorID,
						CursorIsCommon:     cursorCommon,
						CursorFreqKey:      cursorFreq,
						Limit:              int64(normFilter.limit + 1),
					})
					if err != nil {
						return fmt.Errorf("collections: list all vocab suggestions: %w", err)
					}
					for _, r := range rows {
						pageRows = append(pageRows, suggestionCandidateRow{
							id:               r.ID,
							isCommon:         r.IsCommon,
							frequencySortKey: r.FrequencySortKey,
							usuallyKana:      r.UsuallyKana,
						})
					}
				}
			}

		case VocabScopeLearned:
			allowedKanji := make(map[int64]bool, len(deckKanjiSet)+len(learnedSet)+1)
			allowedKanji[kanjiEntry.ID] = true
			for id := range deckKanjiSet {
				allowedKanji[id] = true
			}
			for id := range learnedSet {
				allowedKanji[id] = true
			}
			var err error
			total, pageRows, facetCounts, err = loadLearnedScopeSuggestions(
				ctx,
				rq,
				kanjiEntry.ID,
				normFilter.includeUsuallyKana,
				rFilter,
				ftsQuery,
				allowedKanji,
				cursor,
				normFilter.limit,
			)
			if err != nil {
				return err
			}
		}

		hasMore := len(pageRows) > normFilter.limit
		if hasMore {
			pageRows = pageRows[:normFilter.limit]
		}

		readingFacets, err := buildReadingFacetList(ctx, rq, res.target.ID, kanjiEntry.ID, facetCounts)
		if err != nil {
			return err
		}

		items, err := hydrateVocabSuggestions(
			ctx,
			rq,
			res.target.ID,
			kanjiEntry.ID,
			pageRows,
			effectiveLocale,
			deckKanjiSet,
			learnedSet,
			len(earlierCols) > 0,
		)
		if err != nil {
			return err
		}

		var nextCursor string
		if hasMore && len(pageRows) > 0 {
			last := pageRows[len(pageRows)-1]
			nextCursor = encodeVocabSuggestionsCursor(
				normFilter.scope,
				rFilter.cursorKey,
				normFilter.includeUsuallyKana,
				normFilter.query,
				last.isCommon,
				last.frequencySortKey,
				last.id,
			)
		}

		result = VocabSuggestionsResult{
			Items:         items,
			Total:         total,
			NextCursor:    nextCursor,
			ReadingFacets: readingFacets,
			ScopeMeta:     scopeMeta,
		}
		return nil
	})
	if err != nil {
		return VocabSuggestionsResult{}, err
	}
	return result, nil
}

func (s *Service) buildSuggestionReadingFacets(
	ctx context.Context,
	rq *sqlcgen.Queries,
	collectionID int64,
	kanjiID int64,
	scope VocabSuggestionScope,
	includeUsuallyKana bool,
	deckKanjiSet map[int64]bool,
	learnedSet map[int64]bool,
) ([]VocabSuggestionReadingFacet, error) {
	incKana := sql.NullInt64{Int64: boolToInt64(includeUsuallyKana), Valid: true}
	var facetCounts []readingFacetCount
	switch scope {
	case VocabScopeDeck:
		rcRows, err := rq.ListDeckKanjiVocabReadingCounts(ctx, sqlcgen.ListDeckKanjiVocabReadingCountsParams{
			KanjiID:            kanjiID,
			IncludeUsuallyKana: incKana,
			CollectionID:       collectionID,
		})
		if err != nil {
			return nil, fmt.Errorf("collections: list deck reading counts: %w", err)
		}
		for _, rc := range rcRows {
			facetCounts = append(facetCounts, readingFacetCount{
				readingNorm: rc.ReadingNorm,
				okurigana:   rc.Okurigana,
				isIrregular: rc.IsIrregular != 0,
				count:       int(rc.VocabCount),
			})
		}
	case VocabScopeAll:
		rcRows, err := rq.ListKanjiVocabReadingCounts(ctx, sqlcgen.ListKanjiVocabReadingCountsParams{
			KanjiID:            kanjiID,
			IncludeUsuallyKana: incKana,
		})
		if err != nil {
			return nil, fmt.Errorf("collections: list kanji reading counts: %w", err)
		}
		for _, rc := range rcRows {
			facetCounts = append(facetCounts, readingFacetCount{
				readingNorm: rc.ReadingNorm,
				okurigana:   rc.Okurigana,
				isIrregular: rc.IsIrregular != 0,
				count:       int(rc.VocabCount),
			})
		}
	case VocabScopeLearned:
		allowedKanji := make(map[int64]bool, len(deckKanjiSet)+len(learnedSet)+1)
		allowedKanji[kanjiID] = true
		for id := range deckKanjiSet {
			allowedKanji[id] = true
		}
		for id := range learnedSet {
			allowedKanji[id] = true
		}
		var err error
		_, _, facetCounts, err = loadLearnedScopeSuggestions(ctx, rq, kanjiID, includeUsuallyKana, parsedReadingFilter{}, "", allowedKanji, nil, 0)
		if err != nil {
			return nil, err
		}
	}
	return buildReadingFacetList(ctx, rq, collectionID, kanjiID, facetCounts)
}

func loadLearnedScopeSuggestions(
	ctx context.Context,
	rq *sqlcgen.Queries,
	kanjiID int64,
	includeUsuallyKana bool,
	rFilter parsedReadingFilter,
	ftsQuery string,
	allowedKanji map[int64]bool,
	cursor *vocabSuggestionCursor,
	limit int,
) (int, []suggestionCandidateRow, []readingFacetCount, error) {
	incKana := sql.NullInt64{Int64: boolToInt64(includeUsuallyKana), Valid: true}

	// Stream all candidate vocab for this kanji (without reading filter) so facet counts and
	// pagination reflect the exact allowedKanji set.
	const batchSize = 500
	var allCandidates []suggestionCandidateRow
	var cID, cCommon, cFreq sql.NullInt64
	for {
		batch, err := rq.ListKanjiVocabSuggestions(ctx, sqlcgen.ListKanjiVocabSuggestionsParams{
			KanjiID:            kanjiID,
			IncludeUsuallyKana: incKana,
			CursorID:           cID,
			CursorIsCommon:     cCommon,
			CursorFreqKey:      cFreq,
			Limit:              batchSize,
		})
		if err != nil {
			return 0, nil, nil, fmt.Errorf("collections: stream learned scope candidates: %w", err)
		}
		if len(batch) == 0 {
			break
		}
		for _, r := range batch {
			allCandidates = append(allCandidates, suggestionCandidateRow{
				id:               r.ID,
				isCommon:         r.IsCommon,
				frequencySortKey: r.FrequencySortKey,
				usuallyKana:      r.UsuallyKana,
			})
		}
		if len(batch) < batchSize {
			break
		}
		last := batch[len(batch)-1]
		cID = sql.NullInt64{Int64: last.ID, Valid: true}
		cCommon = sql.NullInt64{Int64: last.IsCommon, Valid: true}
		cFreq = sql.NullInt64{Int64: last.FrequencySortKey, Valid: true}
	}

	if len(allCandidates) == 0 {
		return 0, nil, nil, nil
	}

	allIDs := make([]int64, 0, len(allCandidates))
	for _, c := range allCandidates {
		allIDs = append(allIDs, c.id)
	}

	disallowed := make(map[int64]bool)
	for chunk := range slices.Chunk(allIDs, sqlChunkSize) {
		vkRows, err := rq.ListVocabKanjiResolvedByVocabIDs(ctx, sqlcgen.ListVocabKanjiResolvedByVocabIDsParams{
			Locale:   DefaultLocale,
			VocabIds: chunk,
		})
		if err != nil {
			return 0, nil, nil, fmt.Errorf("collections: list vocab kanji for learned scope: %w", err)
		}
		for _, vk := range vkRows {
			if vk.InPrimaryForm == 1 && !allowedKanji[vk.KanjiID] {
				disallowed[vk.VocabID] = true
			}
		}
	}

	allowed := make([]suggestionCandidateRow, 0, len(allCandidates))
	allowedIDs := make([]int64, 0, len(allCandidates))
	for _, c := range allCandidates {
		if disallowed[c.id] {
			continue
		}
		allowed = append(allowed, c)
		allowedIDs = append(allowedIDs, c.id)
	}
	if len(allowed) == 0 {
		return 0, nil, nil, nil
	}

	type facetKey struct {
		readingNorm string
		okurigana   string
		isIrregular bool
	}
	facetSeenByVocab := make(map[facetKey]map[int64]struct{})
	matchedReading := make(map[int64]bool, len(allowed))
	for chunk := range slices.Chunk(allowedIDs, sqlChunkSize) {
		vkrRows, err := rq.ListVocabKanjiReadingsByVocabIDs(ctx, chunk)
		if err != nil {
			return 0, nil, nil, fmt.Errorf("collections: list vocab kanji readings for learned scope: %w", err)
		}
		for _, vkr := range vkrRows {
			if vkr.InPrimaryPair != 1 || vkr.KanjiID != kanjiID {
				continue
			}
			fk := facetKey{
				readingNorm: vkr.ReadingNorm,
				okurigana:   vkr.Okurigana,
				isIrregular: vkr.IsIrregular != 0,
			}
			set := facetSeenByVocab[fk]
			if set == nil {
				set = make(map[int64]struct{})
				facetSeenByVocab[fk] = set
			}
			set[vkr.VocabID] = struct{}{}

			if rFilter.irregularOnly && vkr.IsIrregular != 0 {
				matchedReading[vkr.VocabID] = true
			} else if !rFilter.irregularOnly && rFilter.readingNorm != "" &&
				vkr.ReadingNorm == rFilter.readingNorm &&
				(!rFilter.okurigana.Valid || vkr.Okurigana == rFilter.okurigana.String) {
				matchedReading[vkr.VocabID] = true
			}
		}
	}

	facetCounts := make([]readingFacetCount, 0, len(facetSeenByVocab))
	for fk, set := range facetSeenByVocab {
		facetCounts = append(facetCounts, readingFacetCount{
			readingNorm: fk.readingNorm,
			okurigana:   fk.okurigana,
			isIrregular: fk.isIrregular,
			count:       len(set),
		})
	}
	slices.SortFunc(facetCounts, func(a, b readingFacetCount) int {
		if a.isIrregular != b.isIrregular {
			if !a.isIrregular {
				return -1
			}
			return 1
		}
		if c := cmp.Compare(b.count, a.count); c != 0 {
			return c
		}
		if c := cmp.Compare(a.readingNorm, b.readingNorm); c != 0 {
			return c
		}
		return cmp.Compare(a.okurigana, b.okurigana)
	})

	if limit <= 0 {
		return len(allowed), nil, facetCounts, nil
	}

	var ftsMatched map[int64]bool
	if ftsQuery != "" {
		ftsMatched = make(map[int64]bool)
		var fID, fCommon, fFreq sql.NullInt64
		for {
			sBatch, err := rq.SearchKanjiVocabSuggestions(ctx, sqlcgen.SearchKanjiVocabSuggestionsParams{
				FtsQuery:           ftsQuery,
				KanjiID:            kanjiID,
				IncludeUsuallyKana: incKana,
				CursorID:           fID,
				CursorIsCommon:     fCommon,
				CursorFreqKey:      fFreq,
				Limit:              batchSize,
			})
			if err != nil {
				return 0, nil, nil, fmt.Errorf("collections: search learned scope candidates: %w", err)
			}
			if len(sBatch) == 0 {
				break
			}
			for _, r := range sBatch {
				ftsMatched[r.ID] = true
			}
			if len(sBatch) < batchSize {
				break
			}
			last := sBatch[len(sBatch)-1]
			fID = sql.NullInt64{Int64: last.ID, Valid: true}
			fCommon = sql.NullInt64{Int64: last.IsCommon, Valid: true}
			fFreq = sql.NullInt64{Int64: last.FrequencySortKey, Valid: true}
		}
	}

	filterReading := rFilter.irregularOnly || rFilter.readingNorm != ""
	var filtered []suggestionCandidateRow
	for _, c := range allowed {
		if filterReading && !matchedReading[c.id] {
			continue
		}
		if ftsMatched != nil && !ftsMatched[c.id] {
			continue
		}
		filtered = append(filtered, c)
	}
	total := len(filtered)

	var page []suggestionCandidateRow
	for _, c := range filtered {
		if cursor != nil && !afterSuggestionCursor(c, *cursor) {
			continue
		}
		page = append(page, c)
		if len(page) >= limit+1 {
			break
		}
	}
	return total, page, facetCounts, nil
}

func afterSuggestionCursor(row suggestionCandidateRow, cur vocabSuggestionCursor) bool {
	if row.isCommon < cur.isCommon {
		return true
	}
	if row.isCommon > cur.isCommon {
		return false
	}
	if row.frequencySortKey > cur.freqSortKey {
		return true
	}
	if row.frequencySortKey < cur.freqSortKey {
		return false
	}
	return row.id > cur.vocabID
}

func buildReadingFacetList(
	ctx context.Context,
	rq *sqlcgen.Queries,
	collectionID int64,
	kanjiID int64,
	counts []readingFacetCount,
) ([]VocabSuggestionReadingFacet, error) {
	rRows, err := rq.ListKanjiReadings(ctx, kanjiID)
	if err != nil {
		return nil, fmt.Errorf("collections: list kanji readings for facets: %w", err)
	}
	canonicalReadings := make([]entryoverlay.CanonicalReading, 0, len(rRows))
	for _, rr := range rRows {
		canonicalReadings = append(canonicalReadings, entryoverlay.CanonicalReading{
			ReadingType: entryoverlay.ReadingType(rr.ReadingType),
			Reading:     rr.Reading,
			Okurigana:   rr.Okurigana,
			IsPrimary:   rr.IsPrimary != 0,
			IsJoyo:      rr.IsJoyo != 0,
			SortOrder:   int(rr.SortOrder),
		})
	}

	activeKeys := make(map[string]bool)
	if itemRow, err := rq.GetCollectionItem(ctx, sqlcgen.GetCollectionItemParams{
		CollectionID: collectionID, EntryID: kanjiID,
	}); err == nil {
		rrRows, err := rq.ListCollectionItemOverlayReadingRules(ctx, sqlcgen.ListCollectionItemOverlayReadingRulesParams{
			CollectionID: collectionID, EntryID: kanjiID,
		})
		if err != nil {
			return nil, fmt.Errorf("collections: list kanji overlay reading rules for facets: %w", err)
		}
		rules := make([]entryoverlay.ReadingKey, 0, len(rrRows))
		for _, rr := range rrRows {
			rules = append(rules, entryoverlay.ReadingKey{
				ReadingType: entryoverlay.ReadingType(rr.ReadingType),
				Reading:     rr.Reading,
				Okurigana:   rr.Okurigana,
			})
		}
		deckOv := entryoverlay.DeckOverlay{
			ReadingSelectionMode: entryoverlay.SelectionMode(itemRow.ReadingSelectionMode),
			ReadingRules:         rules,
		}
		resolved := entryoverlay.ResolveDeck(
			entryoverlay.CanonicalEntry{Kind: entryoverlay.EntryKindKanji, Readings: canonicalReadings},
			&deckOv,
			DefaultLocale,
			DefaultLocale,
			nil,
		)
		for _, ar := range resolved.Readings {
			key := furigana.NormalizeReadingKana(ar.Reading) + "." + ar.Okurigana
			activeKeys[key] = true
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("collections: get kanji item for facet active flags: %w", err)
	}

	type countKey struct {
		readingNorm string
		okurigana   string
	}
	countMap := make(map[countKey]int, len(counts))
	irregularCount := 0
	for _, c := range counts {
		if c.isIrregular {
			irregularCount += c.count
			continue
		}
		countMap[countKey{readingNorm: c.readingNorm, okurigana: c.okurigana}] += c.count
	}

	facets := make([]VocabSuggestionReadingFacet, 0, len(canonicalReadings)+1)
	matchedCountKeys := make(map[countKey]bool, len(canonicalReadings))
	for _, cr := range canonicalReadings {
		if cr.ReadingType != entryoverlay.ReadingTypeOn && cr.ReadingType != entryoverlay.ReadingTypeKun {
			continue
		}
		rn := furigana.NormalizeReadingKana(cr.Reading)
		ck := countKey{readingNorm: rn, okurigana: cr.Okurigana}
		matchedCountKeys[ck] = true
		filterValue := rn
		label := cr.Reading
		if cr.Okurigana != "" {
			filterValue = rn + "." + cr.Okurigana
			label = cr.Reading + "." + cr.Okurigana
		}
		facets = append(facets, VocabSuggestionReadingFacet{
			FilterValue:    filterValue,
			Label:          label,
			ReadingType:    string(cr.ReadingType),
			Reading:        cr.Reading,
			Okurigana:      cr.Okurigana,
			IsActiveInDeck: activeKeys[rn+"."+cr.Okurigana],
			MatchCount:     countMap[ck],
		})
	}

	// Include any non-irregular aligned reading not represented by an on/kun canonical entry.
	for _, c := range counts {
		if c.isIrregular {
			continue
		}
		ck := countKey{readingNorm: c.readingNorm, okurigana: c.okurigana}
		if matchedCountKeys[ck] {
			continue
		}
		matchedCountKeys[ck] = true
		fv := c.readingNorm
		if c.okurigana != "" {
			fv = c.readingNorm + "." + c.okurigana
		}
		facets = append(facets, VocabSuggestionReadingFacet{
			FilterValue:    fv,
			Label:          fv,
			ReadingType:    "other",
			Reading:        c.readingNorm,
			Okurigana:      c.okurigana,
			IsActiveInDeck: false,
			MatchCount:     c.count,
		})
	}

	if irregularCount > 0 {
		facets = append(facets, VocabSuggestionReadingFacet{
			FilterValue:    "irregular",
			Label:          "irregular",
			ReadingType:    "irregular",
			Reading:        "",
			Okurigana:      "",
			IsActiveInDeck: false,
			MatchCount:     irregularCount,
		})
	}
	return facets, nil
}

func hydrateVocabSuggestions(
	ctx context.Context,
	rq *sqlcgen.Queries,
	collectionID int64,
	targetKanjiID int64,
	pageRows []suggestionCandidateRow,
	locale string,
	deckKanjiSet map[int64]bool,
	learnedSet map[int64]bool,
	hasEarlierCols bool,
) ([]VocabSuggestion, error) {
	if len(pageRows) == 0 {
		return make([]VocabSuggestion, 0), nil
	}

	vocabIDs := make([]int64, 0, len(pageRows))
	for _, r := range pageRows {
		vocabIDs = append(vocabIDs, r.id)
	}

	vByID := make(map[int64]sqlcgen.ListVocabByIDsRow, len(vocabIDs))
	furiganaByID := make(map[int64]sqlcgen.VocabFurigana, len(vocabIDs))
	matchedByID := make(map[int64][]VocabSuggestionMatchedReading, len(vocabIDs))
	matchedSeen := make(map[int64]map[string]bool, len(vocabIDs))
	glossByID := make(map[int64][]sqlcgen.ListVocabSenseGlossesByVocabIDsRow, len(vocabIDs))
	posByID := make(map[int64][]string, len(vocabIDs))
	missingByID := make(map[int64][]VocabSuggestionMissingKanji, len(vocabIDs))
	deckItemByID := make(map[int64]sqlcgen.CollectionItem, len(vocabIDs))
	var parentInternalIDs []int64

	for chunk := range slices.Chunk(vocabIDs, sqlChunkSize) {
		vRows, err := rq.ListVocabByIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("collections: hydrate suggestion vocab rows: %w", err)
		}
		for _, vr := range vRows {
			vByID[vr.ID] = vr
		}

		fRows, err := rq.ListVocabFuriganaByVocabIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("collections: hydrate suggestion furigana: %w", err)
		}
		for _, fr := range fRows {
			if _, exists := furiganaByID[fr.VocabID]; !exists {
				furiganaByID[fr.VocabID] = fr
			}
		}

		vkrRows, err := rq.ListVocabKanjiReadingsByVocabIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("collections: hydrate suggestion matched readings: %w", err)
		}
		for _, vkr := range vkrRows {
			if vkr.InPrimaryPair != 1 || vkr.KanjiID != targetKanjiID {
				continue
			}
			key := fmt.Sprintf("%s|%d", vkr.ReadingKana, vkr.IsIrregular)
			seen := matchedSeen[vkr.VocabID]
			if seen == nil {
				seen = make(map[string]bool, 2)
				matchedSeen[vkr.VocabID] = seen
			}
			if seen[key] {
				continue
			}
			seen[key] = true
			matchedByID[vkr.VocabID] = append(matchedByID[vkr.VocabID], VocabSuggestionMatchedReading{
				Reading:     vkr.ReadingKana,
				IsIrregular: vkr.IsIrregular != 0,
			})
		}

		gRows, err := rq.ListVocabSenseGlossesByVocabIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("collections: hydrate suggestion glosses: %w", err)
		}
		for _, gr := range gRows {
			glossByID[gr.VocabID] = append(glossByID[gr.VocabID], gr)
		}

		tRows, err := rq.ListVocabSenseTagsByVocabIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("collections: hydrate suggestion pos tags: %w", err)
		}
		for _, tr := range tRows {
			if tr.TagKind == "pos" && len(posByID[tr.VocabID]) < 4 && !slices.Contains(posByID[tr.VocabID], tr.Code) {
				posByID[tr.VocabID] = append(posByID[tr.VocabID], tr.Code)
			}
		}

		vkRows, err := rq.ListVocabKanjiResolvedByVocabIDs(ctx, sqlcgen.ListVocabKanjiResolvedByVocabIDsParams{
			Locale:   locale,
			VocabIds: chunk,
		})
		if err != nil {
			return nil, fmt.Errorf("collections: hydrate suggestion missing kanji: %w", err)
		}
		for _, vk := range vkRows {
			if vk.InPrimaryForm != 1 || vk.KanjiID == targetKanjiID || deckKanjiSet[vk.KanjiID] {
				continue
			}
			missingByID[vk.VocabID] = append(missingByID[vk.VocabID], VocabSuggestionMissingKanji{
				EntryID:        vk.KanjiPublicID,
				Literal:        vk.Character,
				PrimaryMeaning: vk.PrimaryMeaning,
				InLearnedSet:   learnedSet[vk.KanjiID],
			})
		}

		ciRows, err := rq.ListCollectionItemsByEntryIDs(ctx, sqlcgen.ListCollectionItemsByEntryIDsParams{
			CollectionID: collectionID,
			EntryIds:     chunk,
		})
		if err != nil {
			return nil, fmt.Errorf("collections: hydrate suggestion deck presence: %w", err)
		}
		for _, ci := range ciRows {
			deckItemByID[ci.EntryID] = ci
			if ci.ParentEntryID.Valid {
				parentInternalIDs = append(parentInternalIDs, ci.ParentEntryID.Int64)
			}
		}
	}

	parentPubByID := make(map[int64]string, len(parentInternalIDs))
	if len(parentInternalIDs) > 0 {
		for chunk := range slices.Chunk(parentInternalIDs, sqlChunkSize) {
			pRows, err := rq.ListLexiconEntrySummariesByIDs(ctx, chunk)
			if err != nil {
				return nil, fmt.Errorf("collections: hydrate suggestion parent ids: %w", err)
			}
			for _, pr := range pRows {
				parentPubByID[pr.ID] = pr.PublicID
			}
		}
	}

	var coveredBy map[int64]CollectionNavRef
	if hasEarlierCols {
		presentSet := make(map[int64]bool, len(deckItemByID))
		for id := range deckItemByID {
			presentSet[id] = true
		}
		cands := make([]expandedCandidate, 0, len(vocabIDs))
		for _, id := range vocabIDs {
			cands = append(cands, expandedCandidate{EntryID: id})
		}
		var err error
		coveredBy, err = loadEarlierTreeCoverage(ctx, rq, collectionID, cands, presentSet, true)
		if err != nil {
			return nil, err
		}
	}

	chain := localeFallbackChain(locale)
	out := make([]VocabSuggestion, 0, len(pageRows))
	for _, r := range pageRows {
		vr := vByID[r.id]
		var segs []FuriganaSegment
		if fr, ok := furiganaByID[r.id]; ok {
			segs = decodeFuriganaSegments(fr.SegmentsJson, vr.DisplayForm)
		} else {
			segs = decodeFuriganaSegments("", vr.DisplayForm)
		}
		matched := matchedByID[r.id]
		if matched == nil {
			matched = make([]VocabSuggestionMatchedReading, 0)
		}
		pos := posByID[r.id]
		if pos == nil {
			pos = make([]string, 0)
		}
		missing := missingByID[r.id]
		if missing == nil {
			missing = make([]VocabSuggestionMissingKanji, 0)
		}
		glosses := selectPrimaryGlosses(glossByID[r.id], chain, 4)

		ci, inDeck := deckItemByID[r.id]
		var attachedUnder *string
		if inDeck && ci.ParentEntryID.Valid {
			if pub, ok := parentPubByID[ci.ParentEntryID.Int64]; ok {
				p := pub
				attachedUnder = &p
			}
		}
		var covPtr *CollectionNavRef
		if !inDeck && coveredBy != nil {
			if ref, ok := coveredBy[r.id]; ok {
				c := ref
				covPtr = &c
			}
		}

		out = append(out, VocabSuggestion{
			EntryID:              vr.PublicID,
			DisplayForm:          vr.DisplayForm,
			PrimaryReading:       vr.PrimaryReading,
			FuriganaSegments:     segs,
			MatchedKanjiReadings: matched,
			Glosses:              glosses,
			POS:                  pos,
			IsCommon:             vr.IsCommon != 0,
			UsuallyKana:          vr.UsuallyKana != 0,
			FrequencyRank:        nullIntPtr(vr.FrequencyRank),
			FrequencySortKey:     int(vr.FrequencySortKey),
			AlreadyInDeck:        inDeck,
			AttachedUnderKanjiID: attachedUnder,
			CoveredByEarlier:     covPtr,
			MissingKanji:         missing,
		})
	}
	return out, nil
}

func selectPrimaryGlosses(rows []sqlcgen.ListVocabSenseGlossesByVocabIDsRow, chain []string, maxCount int) []string {
	for _, loc := range chain {
		minNonExpl := -1
		minAny := -1
		for _, g := range rows {
			if g.Locale != loc {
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
			continue
		}
		targetSense := minAny
		if minNonExpl >= 0 {
			targetSense = minNonExpl
		}
		glosses := make([]string, 0, maxCount)
		for _, g := range rows {
			if int(g.SenseSortOrder) != targetSense || g.Locale != loc {
				continue
			}
			if minNonExpl >= 0 && g.IsExpl == 1 {
				continue
			}
			glosses = append(glosses, g.Gloss)
			if len(glosses) >= maxCount {
				break
			}
		}
		if len(glosses) > 0 {
			return glosses
		}
	}
	return make([]string, 0)
}

// GetExternalKanji reports primary-form kanji used by non-usually_kana vocab items inside a
// collection (or its subtree) that are absent from the collection tree and all earlier tree nodes.
func (s *Service) GetExternalKanji(
	ctx context.Context,
	actor authz.Principal,
	collectionID string,
	locale string,
	includeSubcollections bool,
) (ExternalKanjiReport, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return ExternalKanjiReport{}, err
	}
	if !publicid.IsValid(collectionID) {
		return ExternalKanjiReport{}, ErrInvalidID
	}
	loc, err := normalizeLocale(locale)
	if err != nil {
		return ExternalKanjiReport{}, err
	}

	var (
		report        ExternalKanjiReport
		affectedCount int
	)
	err = s.db.ReadTx(ctx, func(rq *sqlcgen.Queries) error {
		res, err := resolveCollectionAccess(ctx, rq, actor, collectionID)
		if err != nil {
			return err
		}
		if err := authz.CanViewCollection(actor, res.access); err != nil {
			return err
		}

		effectiveLocale := entryoverlay.ResolveActiveDeckLocale(loc, res.effective.EnabledLocales, res.effective.PrimaryLocale)

		type colRef struct {
			id    int64
			pubID string
			title string
		}
		targetCols := []colRef{{id: res.target.ID, pubID: res.target.PublicID, title: res.target.Title}}
		if includeSubcollections {
			queue := []int64{res.target.ID}
			for depth := 0; len(queue) > 0 && depth < MaxCollectionDepth+1; depth++ {
				var next []int64
				for _, pid := range queue {
					children, err := rq.ListChildCollections(ctx, pid)
					if err != nil {
						return fmt.Errorf("collections: list child collections for external kanji: %w", err)
					}
					for _, ch := range children {
						targetCols = append(targetCols, colRef{id: ch.ID, pubID: ch.PublicID, title: ch.Title})
						next = append(next, ch.ID)
					}
				}
				queue = next
			}
		}

		deckKanjiIDs, err := rq.ListDeckTreeScopeKanjiIDs(ctx, res.target.ID)
		if err != nil {
			return fmt.Errorf("collections: list deck scope kanji for external report: %w", err)
		}
		coveredKanji := make(map[int64]bool, len(deckKanjiIDs))
		for _, id := range deckKanjiIDs {
			coveredKanji[id] = true
		}

		type vocabLoc struct {
			vocabID int64
			col     colRef
		}
		var allVocabIDs []int64
		vocabIDSeen := make(map[int64]bool)
		var vocabLocations []vocabLoc
		for _, col := range targetCols {
			itemRows, err := rq.ListCollectionItemEntryIDs(ctx, col.id)
			if err != nil {
				return fmt.Errorf("collections: list items for external kanji: %w", err)
			}
			ids := make([]int64, 0, len(itemRows))
			for _, ir := range itemRows {
				ids = append(ids, ir.EntryID)
			}
			for chunk := range slices.Chunk(ids, sqlChunkSize) {
				eRows, err := rq.ListLexiconEntrySummariesByIDs(ctx, chunk)
				if err != nil {
					return fmt.Errorf("collections: list entry kinds for external kanji: %w", err)
				}
				for _, er := range eRows {
					switch EntryKind(er.Kind) {
					case EntryKindKanji:
						coveredKanji[er.ID] = true
					case EntryKindVocab:
						vocabLocations = append(vocabLocations, vocabLoc{vocabID: er.ID, col: col})
						if !vocabIDSeen[er.ID] {
							vocabIDSeen[er.ID] = true
							allVocabIDs = append(allVocabIDs, er.ID)
						}
					}
				}
			}
		}

		if len(allVocabIDs) == 0 {
			report = ExternalKanjiReport{Items: make([]ExternalKanjiItem, 0)}
			return nil
		}

		extKanjiVocabSet := make(map[int64]map[int64]bool)
		affectedVocab := make(map[int64]bool)
		var extKanjiIDs []int64
		for chunk := range slices.Chunk(allVocabIDs, sqlChunkSize) {
			pkRows, err := rq.ListVocabPrimaryKanjiByVocabIDs(ctx, chunk)
			if err != nil {
				return fmt.Errorf("collections: list primary kanji for external report: %w", err)
			}
			for _, pk := range pkRows {
				if coveredKanji[pk.KanjiID] {
					continue
				}
				vs := extKanjiVocabSet[pk.KanjiID]
				if vs == nil {
					vs = make(map[int64]bool)
					extKanjiVocabSet[pk.KanjiID] = vs
					extKanjiIDs = append(extKanjiIDs, pk.KanjiID)
				}
				vs[pk.VocabID] = true
				affectedVocab[pk.VocabID] = true
			}
		}

		if len(extKanjiIDs) == 0 {
			report = ExternalKanjiReport{Items: make([]ExternalKanjiItem, 0)}
			return nil
		}

		kanjiMetaByID := make(map[int64]sqlcgen.ListKanjiByIDsRow, len(extKanjiIDs))
		kanjiMeaningsByID := make(map[int64]string, len(extKanjiIDs))
		chain := localeFallbackChain(effectiveLocale)
		for chunk := range slices.Chunk(extKanjiIDs, sqlChunkSize) {
			kRows, err := rq.ListKanjiByIDs(ctx, chunk)
			if err != nil {
				return fmt.Errorf("collections: list external kanji metadata: %w", err)
			}
			for _, kr := range kRows {
				kanjiMetaByID[kr.ID] = kr
			}
			mRows, err := rq.ListKanjiMeaningsByKanjiIDs(ctx, chunk)
			if err != nil {
				return fmt.Errorf("collections: list external kanji meanings: %w", err)
			}
			byLoc := make(map[int64]map[string]string)
			for _, mr := range mRows {
				m := byLoc[mr.KanjiID]
				if m == nil {
					m = make(map[string]string)
					byLoc[mr.KanjiID] = m
				}
				if _, exists := m[mr.Locale]; !exists || mr.IsPrimary != 0 {
					m[mr.Locale] = mr.Meaning
				}
			}
			for kid, m := range byLoc {
				for _, l := range chain {
					if val := m[l]; val != "" {
						kanjiMeaningsByID[kid] = val
						break
					}
				}
			}
		}

		vocabByID := make(map[int64]sqlcgen.ListVocabByIDsRow, len(affectedVocab))
		affectedIDs := make([]int64, 0, len(affectedVocab))
		for vid := range affectedVocab {
			affectedIDs = append(affectedIDs, vid)
		}
		for chunk := range slices.Chunk(affectedIDs, sqlChunkSize) {
			vRows, err := rq.ListVocabByIDs(ctx, chunk)
			if err != nil {
				return fmt.Errorf("collections: list vocab for external kanji report: %w", err)
			}
			for _, vr := range vRows {
				vocabByID[vr.ID] = vr
			}
		}

		items := make([]ExternalKanjiItem, 0, len(extKanjiIDs))
		for _, kid := range extKanjiIDs {
			km := kanjiMetaByID[kid]
			vs := extKanjiVocabSet[kid]
			refs := make([]ExternalKanjiVocabRef, 0, len(vs))
			for _, vl := range vocabLocations {
				if !vs[vl.vocabID] {
					continue
				}
				vr := vocabByID[vl.vocabID]
				refs = append(refs, ExternalKanjiVocabRef{
					EntryID:         vr.PublicID,
					DisplayForm:     vr.DisplayForm,
					CollectionID:    vl.col.pubID,
					CollectionTitle: vl.col.title,
				})
			}
			items = append(items, ExternalKanjiItem{
				EntryID:           km.PublicID,
				Character:         km.Character,
				PrimaryMeaning:    kanjiMeaningsByID[kid],
				ReferencedByVocab: refs,
			})
		}
		slices.SortFunc(items, func(a, b ExternalKanjiItem) int {
			if c := cmp.Compare(a.Character, b.Character); c != 0 {
				return c
			}
			return cmp.Compare(a.EntryID, b.EntryID)
		})

		affectedCount = len(affectedVocab)
		report = ExternalKanjiReport{
			ExternalKanjiCount: len(items),
			AffectedVocabCount: affectedCount,
			Items:              items,
		}
		return nil
	})
	if err != nil {
		return ExternalKanjiReport{}, err
	}

	if report.ExternalKanjiCount > 0 {
		s.logger.DebugContext(ctx, "external kanji report computed",
			slog.String("collection_id", collectionID),
			slog.Int("external_kanji_count", report.ExternalKanjiCount),
			slog.Int("affected_vocab_count", affectedCount),
			slog.Bool("include_subcollections", includeSubcollections),
		)
	}

	return report, nil
}
