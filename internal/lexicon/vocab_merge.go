package lexicon

import (
	"cmp"
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/search"
)

const (
	vocabStrokeSentinel = int64(9999)
	maxVocabGlosses     = 4
	maxVocabPOS         = 4
)

func fetchVocabCountAndRows(
	ctx context.Context,
	rq *sqlcgen.Queries,
	compiled search.CompiledVocabQuery,
	useVocabFTS bool,
	resolvedSort SortBy,
	resolvedOrder SortOrder,
	limit int64,
	cursor *entryRow,
) (int64, []entryRow, error) {
	var total int64
	var err error
	if useVocabFTS {
		total, err = rq.CountSearchVocab(ctx, sqlcgen.CountSearchVocabParams{
			FtsQuery: compiled.FTSQuery,
		})
	} else {
		total, err = rq.CountVocab(ctx, sqlcgen.CountVocabParams{})
	}
	if err != nil {
		return 0, nil, fmt.Errorf("count unified lexicon vocab: %w", err)
	}
	if total == 0 {
		return 0, nil, nil
	}

	var rows []entryRow
	if useVocabFTS {
		var rawIDs []int64
		isCommonByID := make(map[int64]int64)
		freqByID := make(map[int64]int64)
		tierByID := make(map[int64]int64)

		switch {
		case resolvedSort == SortByRelevance:
			var (
				cID       sql.NullInt64
				cTier     sql.NullInt64
				cIsCommon sql.NullInt64
				cFreqKey  sql.NullInt64
			)
			if cursor != nil {
				switch {
				case cursor.Kind == EntryKindVocab:
					cID = sql.NullInt64{Int64: cursor.ID, Valid: true}
					cTier = sql.NullInt64{Int64: unmapVocabMatchTier(cursor.MatchTier.Int64), Valid: true}
					cIsCommon = sql.NullInt64{Int64: cursor.IsCommon, Valid: true}
					cFreqKey = cursor.SortRank
				case cursor.MatchTier.Int64 == 0:
					// Leave cursor params NULL so all vocab tiers are considered.
				case cursor.MatchTier.Int64 >= 2 && cursor.MatchTier.Int64 <= 4:
					cID = sql.NullInt64{Int64: 0, Valid: true}
					cTier = sql.NullInt64{Int64: 0, Valid: true}
					cIsCommon = sql.NullInt64{Int64: -1, Valid: true}
					cFreqKey = sql.NullInt64{Int64: 0, Valid: true}
				case cursor.MatchTier.Int64 >= 5:
					cID = sql.NullInt64{Int64: 0, Valid: true}
					cTier = sql.NullInt64{Int64: 1, Valid: true}
					cIsCommon = sql.NullInt64{Int64: -1, Valid: true}
					cFreqKey = sql.NullInt64{Int64: 0, Valid: true}
				}
			}
			sRows, err := rq.SearchVocabRelevance(ctx, sqlcgen.SearchVocabRelevanceParams{
				FtsQuery:       compiled.FTSQuery,
				ExactText:      compiled.ExactText,
				ExactKana:      compiled.ExactKana,
				CursorID:       cID,
				CursorTier:     cTier,
				CursorIsCommon: cIsCommon,
				CursorFreqKey:  cFreqKey,
				Limit:          limit,
			})
			if err != nil {
				return 0, nil, fmt.Errorf("search unified lexicon vocab: %w", err)
			}
			for _, r := range sRows {
				rawIDs = append(rawIDs, r.ID)
				isCommonByID[r.ID] = r.IsCommon
				freqByID[r.ID] = r.FrequencySortKey
				// Map vocab tiers onto unified tier ladder:
				// 0 -> 1 (exact vocab after exact 1-char kanji/radical 0)
				// 1 -> 4 (prefix vocab alongside kanji/radical prefix 4)
				// 2 -> 5 (secondary vocab FTS alongside kanji/radical body 5)
				switch r.MatchTier {
				case 0:
					tierByID[r.ID] = 1
				case 1:
					tierByID[r.ID] = 4
				default:
					tierByID[r.ID] = 5
				}
			}
		case resolvedSort == SortByID && resolvedOrder == SortOrderDesc:
			var cursorPubID sql.NullString
			if cursor != nil {
				cursorPubID = sql.NullString{String: cursor.PublicID, Valid: true}
			}
			vRows, err := rq.SearchVocabByIDDesc(ctx, sqlcgen.SearchVocabByIDDescParams{
				FtsQuery:       compiled.FTSQuery,
				CursorPublicID: cursorPubID,
				Limit:          limit,
			})
			if err != nil {
				return 0, nil, fmt.Errorf("search unified lexicon vocab id desc: %w", err)
			}
			for _, r := range vRows {
				rows = append(rows, entryRow{
					ID:          r.ID,
					PublicID:    r.PublicID,
					Kind:        EntryKindVocab,
					StrokeCount: vocabStrokeSentinel,
					SortRank:    sql.NullInt64{Int64: r.FrequencySortKey, Valid: true},
					IsCommon:    r.IsCommon,
				})
			}
		case resolvedSort == SortByID:
			var cursorPubID sql.NullString
			if cursor != nil {
				cursorPubID = sql.NullString{String: cursor.PublicID, Valid: true}
			}
			vRows, err := rq.SearchVocabByIDAsc(ctx, sqlcgen.SearchVocabByIDAscParams{
				FtsQuery:       compiled.FTSQuery,
				CursorPublicID: cursorPubID,
				Limit:          limit,
			})
			if err != nil {
				return 0, nil, fmt.Errorf("search unified lexicon vocab id asc: %w", err)
			}
			for _, r := range vRows {
				rows = append(rows, entryRow{
					ID:          r.ID,
					PublicID:    r.PublicID,
					Kind:        EntryKindVocab,
					StrokeCount: vocabStrokeSentinel,
					SortRank:    sql.NullInt64{Int64: r.FrequencySortKey, Valid: true},
					IsCommon:    r.IsCommon,
				})
			}
		default:
			var (
				cID       sql.NullInt64
				cIsCommon sql.NullInt64
				cFreqKey  sql.NullInt64
			)
			if cursor != nil && cursor.Kind == EntryKindVocab {
				cID = sql.NullInt64{Int64: cursor.ID, Valid: true}
				cIsCommon = sql.NullInt64{Int64: cursor.IsCommon, Valid: true}
				cFreqKey = cursor.SortRank
			}
			sRows, err := rq.SearchVocabByFrequencyAsc(ctx, sqlcgen.SearchVocabByFrequencyAscParams{
				FtsQuery:       compiled.FTSQuery,
				CursorID:       cID,
				CursorIsCommon: cIsCommon,
				CursorFreqKey:  cFreqKey,
				Limit:          limit,
			})
			if err != nil {
				return 0, nil, fmt.Errorf("search unified lexicon vocab freq: %w", err)
			}
			for _, r := range sRows {
				rawIDs = append(rawIDs, r.ID)
				isCommonByID[r.ID] = r.IsCommon
				freqByID[r.ID] = r.FrequencySortKey
			}
		}

		if len(rawIDs) > 0 {
			metaByID := make(map[int64]sqlcgen.ListVocabByIDsRow, len(rawIDs))
			for chunk := range slices.Chunk(rawIDs, 400) {
				vRows, err := rq.ListVocabByIDs(ctx, chunk)
				if err != nil {
					return 0, nil, fmt.Errorf("list unified lexicon vocab metadata: %w", err)
				}
				for _, vr := range vRows {
					metaByID[vr.ID] = vr
				}
			}
			for _, id := range rawIDs {
				vr, ok := metaByID[id]
				if !ok {
					continue
				}
				row := entryRow{
					ID:          vr.ID,
					PublicID:    vr.PublicID,
					Kind:        EntryKindVocab,
					StrokeCount: vocabStrokeSentinel,
					SortRank:    sql.NullInt64{Int64: freqByID[id], Valid: true},
					IsCommon:    isCommonByID[id],
				}
				if resolvedSort == SortByRelevance {
					row.MatchTier = sql.NullInt64{Int64: tierByID[id], Valid: true}
				}
				rows = append(rows, row)
			}
		}
	} else {
		var cursorPubID sql.NullString
		var cursorID sql.NullInt64
		var cursorIsCommon sql.NullInt64
		var cursorFreqKey sql.NullInt64
		if cursor != nil && cursor.Kind == EntryKindVocab {
			if resolvedSort == SortByID {
				cursorPubID = sql.NullString{String: cursor.PublicID, Valid: true}
			} else {
				cursorID = sql.NullInt64{Int64: cursor.ID, Valid: true}
				cursorIsCommon = sql.NullInt64{Int64: cursor.IsCommon, Valid: true}
				cursorFreqKey = cursor.SortRank
			}
		} else if cursor != nil && resolvedSort == SortByID {
			cursorPubID = sql.NullString{String: cursor.PublicID, Valid: true}
		}

		switch {
		case resolvedSort == SortByID && resolvedOrder == SortOrderDesc:
			vRows, err := rq.ListVocabByIDDesc(ctx, sqlcgen.ListVocabByIDDescParams{
				CursorPublicID: cursorPubID,
				Limit:          limit,
			})
			if err != nil {
				return 0, nil, fmt.Errorf("list unified lexicon vocab id desc: %w", err)
			}
			for _, r := range vRows {
				rows = append(rows, entryRow{
					ID:          r.ID,
					PublicID:    r.PublicID,
					Kind:        EntryKindVocab,
					StrokeCount: vocabStrokeSentinel,
					SortRank:    sql.NullInt64{Int64: r.FrequencySortKey, Valid: true},
					IsCommon:    r.IsCommon,
				})
			}
		case resolvedSort == SortByID:
			vRows, err := rq.ListVocabByIDAsc(ctx, sqlcgen.ListVocabByIDAscParams{
				CursorPublicID: cursorPubID,
				Limit:          limit,
			})
			if err != nil {
				return 0, nil, fmt.Errorf("list unified lexicon vocab id asc: %w", err)
			}
			for _, r := range vRows {
				rows = append(rows, entryRow{
					ID:          r.ID,
					PublicID:    r.PublicID,
					Kind:        EntryKindVocab,
					StrokeCount: vocabStrokeSentinel,
					SortRank:    sql.NullInt64{Int64: r.FrequencySortKey, Valid: true},
					IsCommon:    r.IsCommon,
				})
			}
		default:
			vRows, err := rq.ListVocabByFrequencyAsc(ctx, sqlcgen.ListVocabByFrequencyAscParams{
				CursorID:       cursorID,
				CursorIsCommon: cursorIsCommon,
				CursorFreqKey:  cursorFreqKey,
				Limit:          limit,
			})
			if err != nil {
				return 0, nil, fmt.Errorf("list unified lexicon vocab freq: %w", err)
			}
			rawIDs := make([]int64, 0, len(vRows))
			for _, r := range vRows {
				rawIDs = append(rawIDs, r.ID)
			}
			metaByID := make(map[int64]sqlcgen.ListVocabByIDsRow, len(rawIDs))
			for chunk := range slices.Chunk(rawIDs, 400) {
				fullRows, err := rq.ListVocabByIDs(ctx, chunk)
				if err != nil {
					return 0, nil, fmt.Errorf("list unified lexicon vocab meta: %w", err)
				}
				for _, vr := range fullRows {
					metaByID[vr.ID] = vr
				}
			}
			for _, r := range vRows {
				vr, ok := metaByID[r.ID]
				if !ok {
					continue
				}
				rows = append(rows, entryRow{
					ID:          vr.ID,
					PublicID:    vr.PublicID,
					Kind:        EntryKindVocab,
					StrokeCount: vocabStrokeSentinel,
					SortRank:    sql.NullInt64{Int64: r.FrequencySortKey, Valid: true},
					IsCommon:    r.IsCommon,
				})
			}
		}
	}

	return total, rows, nil
}

func hasNonVocabQualifier(raw string) bool {
	return search.HasNonVocabQualifier(raw)
}

func remapKRMatchTier(r *entryRow) {
	if !r.MatchTier.Valid {
		return
	}
	// Map existing kanji/radical match tiers onto the unified ladder:
	// 0 (exact char) -> 0
	// 1 (exact meaning/reading) -> 2 (after exact vocab 1)
	// 2 (exact reading) -> 3
	// 3 (prefix) -> 4
	// >=4 (secondary/body FTS) -> 5
	switch r.MatchTier.Int64 {
	case 0:
		r.MatchTier.Int64 = 0
	case 1:
		r.MatchTier.Int64 = 2
	case 2:
		r.MatchTier.Int64 = 3
	case 3:
		r.MatchTier.Int64 = 4
	default:
		r.MatchTier.Int64 = 5
	}
}

func unmapKRMatchTier(unified int64) int64 {
	switch unified {
	case 0:
		return 0
	case 2:
		return 1
	case 3:
		return 2
	case 4:
		return 3
	case 5:
		return 4
	default:
		return unified
	}
}

func unmapVocabMatchTier(unified int64) int64 {
	switch unified {
	case 1:
		return 0
	case 4:
		return 1
	default:
		return 2
	}
}

func computeUnifiedVocabMatchTier(displayForm, primaryReading string, compiled search.CompiledVocabQuery) int64 {
	if compiled.ExactText != "" && (displayForm == compiled.ExactText || primaryReading == compiled.ExactText) {
		return 1
	}
	if compiled.ExactKana != "" && primaryReading == compiled.ExactKana {
		return 1
	}
	if compiled.ExactText != "" && (strings.HasPrefix(displayForm, compiled.ExactText) || strings.HasPrefix(primaryReading, compiled.ExactText)) {
		return 4
	}
	if compiled.ExactKana != "" && strings.HasPrefix(primaryReading, compiled.ExactKana) {
		return 4
	}
	return 5
}

func compareEntryRows(a, b entryRow, sortBy SortBy, order SortOrder) int {
	switch sortBy {
	case SortByRelevance:
		if c := cmp.Compare(a.MatchTier.Int64, b.MatchTier.Int64); c != 0 {
			return c
		}
		if a.Kind == EntryKindVocab && b.Kind == EntryKindVocab {
			if c := cmp.Compare(b.IsCommon, a.IsCommon); c != 0 {
				return c
			}
			if c := cmp.Compare(a.SortRank.Int64, b.SortRank.Int64); c != 0 {
				return c
			}
			return cmp.Compare(a.ID, b.ID)
		}
		if a.Kind == EntryKindVocab != (b.Kind == EntryKindVocab) {
			if a.Kind == EntryKindVocab {
				return 1
			}
			return -1
		}
		if a.SortRank.Valid != b.SortRank.Valid {
			if a.SortRank.Valid {
				return -1
			}
			return 1
		}
		if a.SortRank.Valid {
			if c := cmp.Compare(a.SortRank.Int64, b.SortRank.Int64); c != 0 {
				return c
			}
		}
		if c := cmp.Compare(a.StrokeCount, b.StrokeCount); c != 0 {
			return c
		}
		return cmp.Compare(a.PublicID, b.PublicID)
	case SortByID:
		if order == SortOrderDesc {
			return cmp.Compare(b.PublicID, a.PublicID)
		}
		return cmp.Compare(a.PublicID, b.PublicID)
	default:
		// SortByStrokes: vocab always sorts last (NULLS LAST).
		if (a.Kind == EntryKindVocab) != (b.Kind == EntryKindVocab) {
			if a.Kind == EntryKindVocab {
				return 1
			}
			return -1
		}
		if a.Kind == EntryKindVocab && b.Kind == EntryKindVocab {
			if c := cmp.Compare(b.IsCommon, a.IsCommon); c != 0 {
				return c
			}
			if c := cmp.Compare(a.SortRank.Int64, b.SortRank.Int64); c != 0 {
				return c
			}
			return cmp.Compare(a.ID, b.ID)
		}
		if order == SortOrderDesc {
			if c := cmp.Compare(b.StrokeCount, a.StrokeCount); c != 0 {
				return c
			}
		} else {
			if c := cmp.Compare(a.StrokeCount, b.StrokeCount); c != 0 {
				return c
			}
		}
		if a.SortRank.Valid != b.SortRank.Valid {
			if a.SortRank.Valid {
				return -1
			}
			return 1
		}
		if a.SortRank.Valid {
			if c := cmp.Compare(a.SortRank.Int64, b.SortRank.Int64); c != 0 {
				return c
			}
		}
		return cmp.Compare(a.PublicID, b.PublicID)
	}
}

func hydrateVocabMap(
	ctx context.Context,
	rq *sqlcgen.Queries,
	vocabIDs []int64,
	locale string,
) (map[int64]sqlcgen.ListVocabByIDsRow, map[int64]VocabEntry, map[int64]string, error) {
	rowByID := make(map[int64]sqlcgen.ListVocabByIDsRow, len(vocabIDs))
	entryByID := make(map[int64]VocabEntry, len(vocabIDs))
	resolvedLocaleByID := make(map[int64]string, len(vocabIDs))
	if len(vocabIDs) == 0 {
		return rowByID, entryByID, resolvedLocaleByID, nil
	}

	formsByID := make(map[int64][]string, len(vocabIDs))
	glossByID := make(map[int64][]sqlcgen.ListVocabSenseGlossesByVocabIDsRow, len(vocabIDs))
	posByID := make(map[int64][]string, len(vocabIDs))

	for chunk := range slices.Chunk(vocabIDs, 400) {
		vRows, err := rq.ListVocabByIDs(ctx, chunk)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("batch list vocab rows: %w", err)
		}
		for _, vr := range vRows {
			rowByID[vr.ID] = vr
		}
		fRows, err := rq.ListVocabFormsByVocabIDs(ctx, chunk)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("batch list vocab forms: %w", err)
		}
		for _, fr := range fRows {
			if fr.IsSearchOnly == 0 {
				formsByID[fr.VocabID] = append(formsByID[fr.VocabID], fr.Form)
			}
		}
		gRows, err := rq.ListVocabSenseGlossesByVocabIDs(ctx, chunk)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("batch list vocab glosses: %w", err)
		}
		for _, gr := range gRows {
			glossByID[gr.VocabID] = append(glossByID[gr.VocabID], gr)
		}
		stRows, err := rq.ListVocabSenseTagsByVocabIDs(ctx, chunk)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("batch list vocab sense tags: %w", err)
		}
		for _, st := range stRows {
			if st.TagKind == "pos" && len(posByID[st.VocabID]) < maxVocabPOS && !slices.Contains(posByID[st.VocabID], st.Code) {
				posByID[st.VocabID] = append(posByID[st.VocabID], st.Code)
			}
		}
	}

	chain := localeFallbackChain(locale)
	for id, vr := range rowByID {
		var glosses []string
		resolvedLoc := locale
		for _, loc := range chain {
			minNonExpl := -1
			minAny := -1
			for _, g := range glossByID[id] {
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
			var list []string
			for _, g := range glossByID[id] {
				if int(g.SenseSortOrder) != targetSense || g.Locale != loc {
					continue
				}
				if minNonExpl >= 0 && g.IsExpl == 1 {
					continue
				}
				list = append(list, g.Gloss)
				if len(list) >= maxVocabGlosses {
					break
				}
			}
			if len(list) > 0 {
				glosses = list
				resolvedLoc = loc
				break
			}
		}
		if glosses == nil {
			glosses = []string{}
		}
		pos := posByID[id]
		if pos == nil {
			pos = []string{}
		}
		kf := formsByID[id]
		if kf == nil {
			kf = []string{}
		}
		resolvedLocaleByID[id] = resolvedLoc
		entryByID[id] = VocabEntry{
			DisplayForm:    vr.DisplayForm,
			PrimaryReading: vr.PrimaryReading,
			IsCommon:       vr.IsCommon == 1,
			UsuallyKana:    vr.UsuallyKana == 1,
			FrequencyRank:  nullIntPtr(vr.FrequencyRank),
			JLPTLevel:      nullIntPtr(vr.JlptLevel),
			PrimaryGlosses: glosses,
			POS:            pos,
			KanjiForms:     kf,
		}
	}

	return rowByID, entryByID, resolvedLocaleByID, nil
}

func makeVocabEntryListItem(vr sqlcgen.ListVocabByIDsRow, ve VocabEntry, resolvedLoc string, tags []Tag) EntryListItem {
	return EntryListItem{
		ID:             vr.PublicID,
		Kind:           EntryKindVocab,
		ResolvedLocale: resolvedLoc,
		Tags:           tags,
		Vocab:          &ve,
		CreatedAt:      time.Unix(vr.CreatedAt, 0).UTC(),
		UpdatedAt:      time.Unix(vr.UpdatedAt, 0).UTC(),
	}
}
