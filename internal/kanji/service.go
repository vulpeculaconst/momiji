package kanji

import (
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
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
	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

const (
	cursorVersion     = "v3"
	maxKanjiMatchTier = 4
)

type kanjiRow struct {
	ID                    int64
	PublicID              string
	CreatedAt             int64
	UpdatedAt             int64
	Character             string
	StrokeCount           int64
	KangxiRadicalPublicID sql.NullString
	JlptLevel             sql.NullInt64
	JoyoGrade             sql.NullInt64
	FrequencyRank         sql.NullInt64
	CompositionType       sql.NullString
	MatchTier             sql.NullInt64
}

// Service encapsulates kanji domain validation, DAG cycle checks, locale fallback,
// and SQLite persistence without leaking persistence rows or HTTP transport concerns.
type Service struct {
	db                *db.DB
	publicLexiconRead bool
}

// NewService constructs a kanji Service backed by database.
func NewService(database *db.DB, publicLexiconRead bool) *Service {
	return &Service{
		db:                database,
		publicLexiconRead: publicLexiconRead,
	}
}

// List returns a filtered, sorted, cursor-paginated list of kanji using the read pool
// and batched child loaders (zero N+1 queries).
func (s *Service) List(ctx context.Context, actor authz.Principal, filter ListFilter) (ListResult, error) {
	if err := authz.CanReadCanonicalLexicon(actor, s.publicLexiconRead); err != nil {
		return ListResult{}, err
	}
	norm, issues := validateListFilter(filter)
	if len(issues) > 0 {
		return ListResult{}, &ValidationError{Issues: issues}
	}

	var compiled search.CompiledKanjiQuery
	if norm.query.Valid {
		compiled = search.CompileKanjiQuery(norm.query.String)
	}
	resolvedSort := resolveKanjiSort(norm.sort, compiled.FTSQuery != "")
	resolvedOrder := resolveKanjiOrder(resolvedSort, norm.order)

	var sortDirParam sql.NullString
	if resolvedOrder != "" {
		sortDirParam = sql.NullString{String: string(resolvedOrder), Valid: true}
	}

	var cursorPublicID sql.NullString
	var cursorTier sql.NullInt64
	var cursorInt sql.NullInt64
	if norm.cursor != "" {
		pubID, tierVal, intVal, err := decodeCursor(norm.cursor, resolvedSort, resolvedOrder)
		if err != nil {
			return ListResult{}, err
		}
		cursorPublicID = sql.NullString{String: pubID, Valid: true}
		cursorTier = tierVal
		cursorInt = intVal
	}

	if compiled.Impossible {
		return emptyListResult(), nil
	}
	if !intersectKanjiFilters(&norm, compiled) {
		return emptyListResult(), nil
	}

	rq := s.db.ReadQueries()

	var radicalInternalID sql.NullInt64
	if norm.radicalID != "" {
		entry, err := rq.GetLexiconEntryByPublicID(ctx, norm.radicalID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return emptyListResult(), nil
			}
			return ListResult{}, fmt.Errorf("resolve radical filter %q: %w", norm.radicalID, err)
		}
		if entry.Kind != string(EntryKindRadical) {
			return emptyListResult(), nil
		}
		radicalInternalID = sql.NullInt64{Int64: entry.ID, Valid: true}
	}

	var componentInternalID sql.NullInt64
	if norm.componentID != "" {
		entry, err := rq.GetLexiconEntryByPublicID(ctx, norm.componentID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return emptyListResult(), nil
			}
			return ListResult{}, fmt.Errorf("resolve component filter %q: %w", norm.componentID, err)
		}
		componentInternalID = sql.NullInt64{Int64: entry.ID, Valid: true}
	}

	var phoneticInternalID sql.NullInt64
	if norm.phoneticID != "" {
		entry, err := rq.GetLexiconEntryByPublicID(ctx, norm.phoneticID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return emptyListResult(), nil
			}
			return ListResult{}, fmt.Errorf("resolve phonetic filter %q: %w", norm.phoneticID, err)
		}
		phoneticInternalID = sql.NullInt64{Int64: entry.ID, Valid: true}
	}

	var (
		total int64
		rows  []kanjiRow
	)
	if compiled.FTSQuery != "" {
		var err error
		total, err = rq.CountSearchKanji(ctx, sqlcgen.CountSearchKanjiParams{
			FtsQuery:        compiled.FTSQuery,
			Character:       norm.character,
			RadicalID:       radicalInternalID,
			ComponentID:     componentInternalID,
			PhoneticID:      phoneticInternalID,
			JlptMask:        norm.jlptMask,
			JoyoGrade:       norm.joyoGrade,
			MinStrokes:      norm.minStrokes,
			MaxStrokes:      norm.maxStrokes,
			CompositionType: norm.compositionType,
			TagKey:          norm.tagKey,
			TagValue:        norm.tagValue,
		})
		if err != nil {
			return ListResult{}, fmt.Errorf("count search kanji: %w", err)
		}
		if total == 0 {
			return emptyListResult(), nil
		}

		searchRows, err := rq.SearchKanji(ctx, sqlcgen.SearchKanjiParams{
			CursorPublicID:  cursorPublicID,
			CursorTier:      cursorTier,
			CursorInt:       cursorInt,
			Limit:           int64(norm.limit + 1),
			SortBy:          string(resolvedSort),
			SortDir:         sortDirParam,
			ExactText:       compiled.ExactText,
			ExactLower:      compiled.ExactLower,
			ExactOnKana:     compiled.ExactOnKana,
			ExactKunKana:    compiled.ExactKunKana,
			PrefixLower:     compiled.PrefixLower,
			PrefixOnKana:    compiled.PrefixOnKana,
			PrefixKunKana:   compiled.PrefixKunKana,
			FtsQuery:        compiled.FTSQuery,
			Character:       norm.character,
			RadicalID:       radicalInternalID,
			ComponentID:     componentInternalID,
			PhoneticID:      phoneticInternalID,
			JlptMask:        norm.jlptMask,
			JoyoGrade:       norm.joyoGrade,
			MinStrokes:      norm.minStrokes,
			MaxStrokes:      norm.maxStrokes,
			CompositionType: norm.compositionType,
			TagKey:          norm.tagKey,
			TagValue:        norm.tagValue,
		})
		if err != nil {
			return ListResult{}, fmt.Errorf("search kanji: %w", err)
		}
		rows = kanjiRowsFromSearch(searchRows)
	} else {
		var err error
		total, err = rq.CountKanji(ctx, sqlcgen.CountKanjiParams{
			Character:       norm.character,
			RadicalID:       radicalInternalID,
			ComponentID:     componentInternalID,
			PhoneticID:      phoneticInternalID,
			JlptMask:        norm.jlptMask,
			JoyoGrade:       norm.joyoGrade,
			MinStrokes:      norm.minStrokes,
			MaxStrokes:      norm.maxStrokes,
			CompositionType: norm.compositionType,
			TagKey:          norm.tagKey,
			TagValue:        norm.tagValue,
		})
		if err != nil {
			return ListResult{}, fmt.Errorf("count kanji: %w", err)
		}
		if total == 0 {
			return emptyListResult(), nil
		}

		listRows, err := rq.ListKanji(ctx, sqlcgen.ListKanjiParams{
			Character:       norm.character,
			RadicalID:       radicalInternalID,
			ComponentID:     componentInternalID,
			PhoneticID:      phoneticInternalID,
			JlptMask:        norm.jlptMask,
			JoyoGrade:       norm.joyoGrade,
			MinStrokes:      norm.minStrokes,
			MaxStrokes:      norm.maxStrokes,
			CompositionType: norm.compositionType,
			TagKey:          norm.tagKey,
			TagValue:        norm.tagValue,
			CursorPublicID:  cursorPublicID,
			CursorInt:       cursorInt,
			Limit:           int64(norm.limit + 1),
			SortBy:          string(resolvedSort),
			SortDir:         sortDirParam,
		})
		if err != nil {
			return ListResult{}, fmt.Errorf("list kanji: %w", err)
		}
		rows = kanjiRowsFromList(listRows)
	}

	hasMore := len(rows) > norm.limit
	if hasMore {
		rows = rows[:norm.limit]
	}

	if len(rows) == 0 {
		return ListResult{
			Items: make([]KanjiListItem, 0),
			Total: int(total),
		}, nil
	}

	ids := make([]int64, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}

	readingRows, err := rq.ListKanjiReadingsByKanjiIDs(ctx, ids)
	if err != nil {
		return ListResult{}, fmt.Errorf("batch list kanji readings: %w", err)
	}
	meaningRows, err := rq.ListKanjiMeaningsByKanjiIDs(ctx, ids)
	if err != nil {
		return ListResult{}, fmt.Errorf("batch list kanji meanings: %w", err)
	}
	tagRows, err := rq.ListEntryTagsByEntryIDs(ctx, ids)
	if err != nil {
		return ListResult{}, fmt.Errorf("batch list kanji tags: %w", err)
	}

	readingsByID := make(map[int64][]Reading, len(rows))
	for _, r := range readingRows {
		readingsByID[r.KanjiID] = append(readingsByID[r.KanjiID], readingFromRow(r))
	}

	meaningsByIDLocale := make(map[int64]map[string][]Meaning, len(rows))
	for _, m := range meaningRows {
		byLoc := meaningsByIDLocale[m.KanjiID]
		if byLoc == nil {
			byLoc = make(map[string][]Meaning, 2)
			meaningsByIDLocale[m.KanjiID] = byLoc
		}
		byLoc[m.Locale] = append(byLoc[m.Locale], meaningFromRow(m))
	}

	tagsByID := make(map[int64][]Tag, len(rows))
	for _, t := range tagRows {
		tagsByID[t.EntryID] = append(tagsByID[t.EntryID], Tag{Key: t.Key, Value: t.Value})
	}

	chain := localeFallbackChain(norm.locale)
	items := make([]KanjiListItem, 0, len(rows))
	for _, row := range rows {
		resolvedLocale, meanings := resolveListMeanings(meaningsByIDLocale[row.ID], chain)

		readings := readingsByID[row.ID]
		if readings == nil {
			readings = make([]Reading, 0)
		}
		tags := tagsByID[row.ID]
		if tags == nil {
			tags = make([]Tag, 0)
		}

		items = append(items, KanjiListItem{
			ID:              row.PublicID,
			Character:       row.Character,
			Codepoint:       formatCodepoint(row.Character),
			StrokeCount:     int(row.StrokeCount),
			KangxiRadicalID: nullStringPtr(row.KangxiRadicalPublicID),
			JLPTLevel:       nullIntPtr(row.JlptLevel),
			JoyoGrade:       nullIntPtr(row.JoyoGrade),
			FrequencyRank:   nullIntPtr(row.FrequencyRank),
			CompositionType: nullCompositionTypePtr(row.CompositionType),
			ResolvedLocale:  resolvedLocale,
			Meanings:        meanings,
			Readings:        readings,
			Tags:            tags,
			CreatedAt:       time.Unix(row.CreatedAt, 0).UTC(),
			UpdatedAt:       time.Unix(row.UpdatedAt, 0).UTC(),
		})
	}

	var nextCursor string
	if hasMore {
		nextCursor = encodeCursor(resolvedSort, resolvedOrder, rows[len(rows)-1])
	}

	return ListResult{
		Items:      items,
		Total:      int(total),
		NextCursor: nextCursor,
	}, nil
}

// Get returns full kanji detail for publicID with locale-resolved fields and full translations map.
func (s *Service) Get(ctx context.Context, actor authz.Principal, publicID, locale string) (Kanji, error) {
	if err := authz.CanReadCanonicalLexicon(actor, s.publicLexiconRead); err != nil {
		return Kanji{}, err
	}
	if !publicid.IsValid(publicID) {
		return Kanji{}, ErrInvalidID
	}
	normLocale, err := normalizeLocale(locale)
	if err != nil {
		return Kanji{}, err
	}
	return s.getWithQueries(ctx, s.db.ReadQueries(), publicID, normLocale)
}

// Create validates and inserts a kanji and all child records atomically in a write transaction.
func (s *Service) Create(ctx context.Context, actor authz.Principal, input CreateInput) (Kanji, error) {
	if err := authz.CanWriteCanonicalLexicon(actor); err != nil {
		return Kanji{}, err
	}
	norm, issues := validateCreateInput(input)
	if len(issues) > 0 {
		return Kanji{}, &ValidationError{Issues: issues}
	}

	pubID, err := publicid.New()
	if err != nil {
		return Kanji{}, fmt.Errorf("generate kanji public id: %w", err)
	}

	var created Kanji
	err = s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		var kangxiInternalID sql.NullInt64
		if norm.kangxiRadicalID != nil {
			radEntry, lookupErr := q.GetLexiconEntryByPublicID(ctx, *norm.kangxiRadicalID)
			if lookupErr != nil {
				if errors.Is(lookupErr, sql.ErrNoRows) {
					return ErrKangxiRadicalNotFound
				}
				return fmt.Errorf("resolve kangxi radical %q: %w", *norm.kangxiRadicalID, lookupErr)
			}
			if radEntry.Kind != string(EntryKindRadical) {
				return ErrKangxiRadicalNotFound
			}
			kangxiInternalID = sql.NullInt64{Int64: radEntry.ID, Valid: true}
		}

		resolvedComps, compErr := resolveComponents(ctx, q, 0, norm.components)
		if compErr != nil {
			return compErr
		}

		entry, entryErr := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{
			PublicID: pubID,
			Kind:     string(EntryKindKanji),
		})
		if entryErr != nil {
			return fmt.Errorf("create kanji lexicon entry: %w", entryErr)
		}

		if _, kanjiErr := q.CreateKanji(ctx, sqlcgen.CreateKanjiParams{
			ID:              entry.ID,
			Character:       norm.character,
			StrokeCount:     int64(norm.strokeCount),
			KangxiRadicalID: kangxiInternalID,
			JlptLevel:       intPtrToNullInt64(norm.jlptLevel),
			JoyoGrade:       intPtrToNullInt64(norm.joyoGrade),
			FrequencyRank:   intPtrToNullInt64(norm.frequencyRank),
			CompositionType: compositionTypePtrToNullString(norm.compositionType),
		}); kanjiErr != nil {
			if db.IsUniqueViolation(kanjiErr) {
				return ErrCharacterConflict
			}
			return fmt.Errorf("create kanji row: %w", kanjiErr)
		}

		if insErr := insertReadings(ctx, q, entry.ID, norm.readings); insErr != nil {
			return insErr
		}
		if insErr := insertComponents(ctx, q, entry.ID, resolvedComps); insErr != nil {
			return insErr
		}
		if insErr := insertTranslationsAndMeanings(ctx, q, entry.ID, norm.translations); insErr != nil {
			return insErr
		}
		if insErr := insertTags(ctx, q, entry.ID, norm.tags); insErr != nil {
			return insErr
		}
		if ftsErr := search.SyncKanjiFTS(ctx, q, entry.ID); ftsErr != nil {
			return fmt.Errorf("sync kanji fts: %w", ftsErr)
		}

		preferredLocale := preferredLocaleFromMap(norm.translations)
		result, getErr := s.getWithQueries(ctx, q, pubID, preferredLocale)
		if getErr != nil {
			return getErr
		}
		created = result
		return nil
	})
	if err != nil {
		return Kanji{}, err
	}

	return created, nil
}

// Patch applies a partial update to an existing kanji atomically inside a write transaction,
// guarding against self-references and multi-hop component DAG cycles.
func (s *Service) Patch(ctx context.Context, actor authz.Principal, publicID string, input PatchInput) (Kanji, error) {
	if err := authz.CanWriteCanonicalLexicon(actor); err != nil {
		return Kanji{}, err
	}
	if !publicid.IsValid(publicID) {
		return Kanji{}, ErrInvalidID
	}

	norm, issues := validatePatchInput(input)
	if len(issues) > 0 {
		return Kanji{}, &ValidationError{Issues: issues}
	}

	var updated Kanji
	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		existing, getErr := q.GetKanjiByPublicID(ctx, publicID)
		if getErr != nil {
			if errors.Is(getErr, sql.ErrNoRows) {
				return ErrNotFound
			}
			return fmt.Errorf("load kanji for patch: %w", getErr)
		}

		updateParams := sqlcgen.UpdateKanjiParams{
			Character:       existing.Character,
			StrokeCount:     existing.StrokeCount,
			KangxiRadicalID: existing.KangxiRadicalID,
			JlptLevel:       existing.JlptLevel,
			JoyoGrade:       existing.JoyoGrade,
			FrequencyRank:   existing.FrequencyRank,
			CompositionType: existing.CompositionType,
			ID:              existing.ID,
		}

		if norm.character != nil {
			updateParams.Character = *norm.character
		}
		if norm.strokeCount != nil {
			updateParams.StrokeCount = int64(*norm.strokeCount)
		}
		if norm.kangxiRadicalID.Set {
			if norm.kangxiRadicalID.Null {
				updateParams.KangxiRadicalID = sql.NullInt64{}
			} else {
				radEntry, lookupErr := q.GetLexiconEntryByPublicID(ctx, norm.kangxiRadicalID.Value)
				if lookupErr != nil {
					if errors.Is(lookupErr, sql.ErrNoRows) {
						return ErrKangxiRadicalNotFound
					}
					return fmt.Errorf("resolve kangxi radical %q: %w", norm.kangxiRadicalID.Value, lookupErr)
				}
				if radEntry.Kind != string(EntryKindRadical) {
					return ErrKangxiRadicalNotFound
				}
				updateParams.KangxiRadicalID = sql.NullInt64{Int64: radEntry.ID, Valid: true}
			}
		}
		if norm.jlptLevel.Set {
			if norm.jlptLevel.Null {
				updateParams.JlptLevel = sql.NullInt64{}
			} else {
				updateParams.JlptLevel = sql.NullInt64{Int64: int64(norm.jlptLevel.Value), Valid: true}
			}
		}
		if norm.joyoGrade.Set {
			if norm.joyoGrade.Null {
				updateParams.JoyoGrade = sql.NullInt64{}
			} else {
				updateParams.JoyoGrade = sql.NullInt64{Int64: int64(norm.joyoGrade.Value), Valid: true}
			}
		}
		if norm.frequencyRank.Set {
			if norm.frequencyRank.Null {
				updateParams.FrequencyRank = sql.NullInt64{}
			} else {
				updateParams.FrequencyRank = sql.NullInt64{Int64: int64(norm.frequencyRank.Value), Valid: true}
			}
		}
		if norm.compositionType.Set {
			if norm.compositionType.Null {
				updateParams.CompositionType = sql.NullString{}
			} else {
				updateParams.CompositionType = sql.NullString{String: string(norm.compositionType.Value), Valid: true}
			}
		}

		var resolvedComps []resolvedComponent
		if norm.components != nil {
			var compErr error
			resolvedComps, compErr = resolveComponents(ctx, q, existing.ID, *norm.components)
			if compErr != nil {
				return compErr
			}
			if cycleErr := checkComponentCycle(ctx, q, existing.ID, resolvedComps); cycleErr != nil {
				return cycleErr
			}
		}

		if _, updErr := q.UpdateKanji(ctx, updateParams); updErr != nil {
			if db.IsUniqueViolation(updErr) {
				return ErrCharacterConflict
			}
			return fmt.Errorf("update kanji row: %w", updErr)
		}

		if _, touchErr := q.TouchLexiconEntry(ctx, existing.ID); touchErr != nil {
			return fmt.Errorf("touch kanji lexicon entry: %w", touchErr)
		}

		if norm.readings != nil {
			if _, delErr := q.DeleteKanjiReadings(ctx, existing.ID); delErr != nil {
				return fmt.Errorf("delete kanji readings: %w", delErr)
			}
			if insErr := insertReadings(ctx, q, existing.ID, *norm.readings); insErr != nil {
				return insErr
			}
		}

		if norm.components != nil {
			if _, delErr := q.DeleteKanjiComponents(ctx, existing.ID); delErr != nil {
				return fmt.Errorf("delete kanji components: %w", delErr)
			}
			if insErr := insertComponents(ctx, q, existing.ID, resolvedComps); insErr != nil {
				return insErr
			}
		}

		if norm.translations != nil {
			if _, delErr := q.DeleteKanjiTranslations(ctx, existing.ID); delErr != nil {
				return fmt.Errorf("delete kanji translations: %w", delErr)
			}
			if _, delErr := q.DeleteKanjiMeanings(ctx, existing.ID); delErr != nil {
				return fmt.Errorf("delete kanji meanings: %w", delErr)
			}
			if insErr := insertTranslationsAndMeanings(ctx, q, existing.ID, *norm.translations); insErr != nil {
				return insErr
			}
		}

		if norm.tags != nil {
			if _, delErr := q.DeleteEntryTags(ctx, existing.ID); delErr != nil {
				return fmt.Errorf("delete kanji tags: %w", delErr)
			}
			if insErr := insertTags(ctx, q, existing.ID, *norm.tags); insErr != nil {
				return insErr
			}
		}

		if ftsErr := search.SyncKanjiFTS(ctx, q, existing.ID); ftsErr != nil {
			return fmt.Errorf("sync kanji fts: %w", ftsErr)
		}

		preferredLocale := DefaultLocale
		if norm.translations != nil {
			preferredLocale = preferredLocaleFromMap(*norm.translations)
		}
		result, reloadErr := s.getWithQueries(ctx, q, publicID, preferredLocale)
		if reloadErr != nil {
			return reloadErr
		}
		if result.ResolvedLocale == "" {
			if _, hasDe := result.Translations["de"]; hasDe {
				result, reloadErr = s.getWithQueries(ctx, q, publicID, "de")
				if reloadErr != nil {
					return reloadErr
				}
			}
		}
		updated = result
		return nil
	})
	if err != nil {
		return Kanji{}, err
	}

	return updated, nil
}

// Delete removes a kanji by publicID inside a write transaction.
// Returns ErrNotFound if no kanji matches or ErrInUse if referenced by another lexicon entry.
func (s *Service) Delete(ctx context.Context, actor authz.Principal, publicID string) error {
	if err := authz.CanWriteCanonicalLexicon(actor); err != nil {
		return err
	}
	if !publicid.IsValid(publicID) {
		return ErrInvalidID
	}

	return s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		entry, lookupErr := q.GetLexiconEntryByPublicID(ctx, publicID)
		if lookupErr != nil {
			if errors.Is(lookupErr, sql.ErrNoRows) {
				return ErrNotFound
			}
			return fmt.Errorf("lookup kanji for delete: %w", lookupErr)
		}
		if entry.Kind != string(EntryKindKanji) {
			return ErrNotFound
		}

		rows, err := q.DeleteLexiconEntryByPublicID(ctx, sqlcgen.DeleteLexiconEntryByPublicIDParams{
			PublicID: publicID,
			Kind:     string(EntryKindKanji),
		})
		if err != nil {
			if db.IsForeignKeyViolation(err) {
				return ErrInUse
			}
			return fmt.Errorf("delete kanji: %w", err)
		}
		if rows == 0 {
			return ErrNotFound
		}
		if ftsErr := search.DeleteKanjiFTS(ctx, q, entry.ID); ftsErr != nil {
			return fmt.Errorf("delete kanji fts: %w", ftsErr)
		}
		return nil
	})
}

func (s *Service) getWithQueries(ctx context.Context, q *sqlcgen.Queries, publicID, locale string) (Kanji, error) {
	row, err := q.GetKanjiByPublicID(ctx, publicID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Kanji{}, ErrNotFound
		}
		return Kanji{}, fmt.Errorf("get kanji by public id: %w", err)
	}

	var kangxiRadical *KangxiRadicalRef
	if row.KangxiRadicalID.Valid {
		kr, krErr := q.GetKanjiKangxiRadicalResolved(ctx, row.ID)
		if krErr != nil && !errors.Is(krErr, sql.ErrNoRows) {
			return Kanji{}, fmt.Errorf("get kanji kangxi radical: %w", krErr)
		}
		if krErr == nil {
			kangxiRadical = &KangxiRadicalRef{
				ID:           kr.PublicID,
				Slug:         kr.Slug,
				Character:    nullStringPtr(kr.Character),
				KangxiNumber: nullIntPtr(kr.KangxiNumber),
				Name:         resolvePairName(locale, kr.NameDe, kr.NameEn, kr.Slug),
			}
		}
	}

	derivedRows, err := q.ListKanjiDerivedRadicals(ctx, row.ID)
	if err != nil {
		return Kanji{}, fmt.Errorf("list kanji derived radicals: %w", err)
	}
	derivedRadicals := make([]DerivedRadicalRef, 0, len(derivedRows))
	for _, dr := range derivedRows {
		derivedRadicals = append(derivedRadicals, DerivedRadicalRef{
			ID:        dr.PublicID,
			Slug:      dr.Slug,
			Character: nullStringPtr(dr.Character),
			Name:      resolvePairName(locale, dr.NameDe, dr.NameEn, dr.Slug),
		})
	}

	readingRows, err := q.ListKanjiReadings(ctx, row.ID)
	if err != nil {
		return Kanji{}, fmt.Errorf("list kanji readings: %w", err)
	}
	readings := make([]Reading, 0, len(readingRows))
	for _, rr := range readingRows {
		readings = append(readings, readingFromRow(rr))
	}

	compRows, err := q.ListKanjiComponentsResolved(ctx, row.ID)
	if err != nil {
		return Kanji{}, fmt.Errorf("list kanji components: %w", err)
	}
	components := make([]ComponentRef, 0, len(compRows))
	for _, cr := range compRows {
		components = append(components, componentFromRow(cr, locale))
	}

	transRows, err := q.ListKanjiTranslations(ctx, row.ID)
	if err != nil {
		return Kanji{}, fmt.Errorf("list kanji translations: %w", err)
	}
	meaningRows, err := q.ListKanjiMeanings(ctx, row.ID)
	if err != nil {
		return Kanji{}, fmt.Errorf("list kanji meanings: %w", err)
	}

	translations, err := mergeTranslations(transRows, meaningRows)
	if err != nil {
		return Kanji{}, err
	}
	chain := localeFallbackChain(locale)
	resolvedLocale, resolvedMeanings, meaningMnemonic, readingMnemonic, etymologyNote := resolveDetailTranslation(translations, chain)

	tagRows, err := q.ListEntryTags(ctx, row.ID)
	if err != nil {
		return Kanji{}, fmt.Errorf("list kanji tags: %w", err)
	}
	tags := make([]Tag, 0, len(tagRows))
	for _, tr := range tagRows {
		tags = append(tags, Tag{Key: tr.Key, Value: tr.Value})
	}

	strokeRows, err := q.ListKanjiStrokes(ctx, row.ID)
	if err != nil {
		return Kanji{}, fmt.Errorf("list kanji strokes: %w", err)
	}
	strokePaths := make([]string, 0, len(strokeRows))
	for _, sr := range strokeRows {
		strokePaths = append(strokePaths, sr.SvgPath)
	}

	usedCount, err := q.CountKanjiUsedAsComponent(ctx, row.ID)
	if err != nil {
		return Kanji{}, fmt.Errorf("count kanji used as component: %w", err)
	}
	usedVocabCount, err := q.CountVocabByKanjiID(ctx, row.ID)
	if err != nil {
		return Kanji{}, fmt.Errorf("count vocab by kanji id: %w", err)
	}

	return Kanji{
		ID:               row.PublicID,
		Character:        row.Character,
		Codepoint:        formatCodepoint(row.Character),
		StrokeCount:      int(row.StrokeCount),
		KangxiRadical:    kangxiRadical,
		DerivedRadicals:  derivedRadicals,
		JLPTLevel:        nullIntPtr(row.JlptLevel),
		JoyoGrade:        nullIntPtr(row.JoyoGrade),
		FrequencyRank:    nullIntPtr(row.FrequencyRank),
		CompositionType:  nullCompositionTypePtr(row.CompositionType),
		Readings:         readings,
		Components:       components,
		ResolvedLocale:   resolvedLocale,
		Meanings:         resolvedMeanings,
		MeaningMnemonic:  meaningMnemonic,
		ReadingMnemonic:  readingMnemonic,
		EtymologyNote:    etymologyNote,
		Translations:     translations,
		Tags:             tags,
		StrokePaths:      strokePaths,
		UsedInKanjiCount: int(usedCount),
		UsedInVocabCount: int(usedVocabCount),
		CreatedAt:        time.Unix(row.CreatedAt, 0).UTC(),
		UpdatedAt:        time.Unix(row.UpdatedAt, 0).UTC(),
	}, nil
}

type resolvedComponent struct {
	componentID int64
	kind        EntryKind
	role        ComponentRole
	position    *ComponentPosition
	sortOrder   int
}

func resolveComponents(ctx context.Context, q *sqlcgen.Queries, selfID int64, inputs []ComponentInput) ([]resolvedComponent, error) {
	resolved := make([]resolvedComponent, 0, len(inputs))
	for _, c := range inputs {
		entry, err := q.GetLexiconEntryByPublicID(ctx, c.ComponentID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, ErrComponentNotFound
			}
			return nil, fmt.Errorf("resolve component %q: %w", c.ComponentID, err)
		}
		if entry.Kind != string(EntryKindRadical) && entry.Kind != string(EntryKindKanji) {
			return nil, ErrComponentNotFound
		}
		if selfID != 0 && entry.ID == selfID {
			return nil, ErrSelfComponent
		}
		resolved = append(resolved, resolvedComponent{
			componentID: entry.ID,
			kind:        EntryKind(entry.Kind),
			role:        c.Role,
			position:    c.Position,
			sortOrder:   c.SortOrder,
		})
	}
	return resolved, nil
}

func checkComponentCycle(ctx context.Context, q *sqlcgen.Queries, targetKanjiID int64, direct []resolvedComponent) error {
	queue := make([]int64, 0, len(direct))
	visited := make(map[int64]bool, len(direct))

	for _, c := range direct {
		if c.componentID == targetKanjiID {
			return ErrSelfComponent
		}
		if c.kind == EntryKindKanji && !visited[c.componentID] {
			visited[c.componentID] = true
			queue = append(queue, c.componentID)
		}
	}

	for len(queue) > 0 {
		currID := queue[0]
		queue = queue[1:]

		children, err := q.ListKanjiComponentsResolved(ctx, currID)
		if err != nil {
			return fmt.Errorf("check component cycle for kanji %d: %w", currID, err)
		}
		for _, ch := range children {
			if ch.ComponentID == targetKanjiID {
				return ErrComponentCycle
			}
			if ch.ComponentKind == string(EntryKindKanji) && !visited[ch.ComponentID] {
				visited[ch.ComponentID] = true
				queue = append(queue, ch.ComponentID)
			}
		}
	}
	return nil
}

func insertReadings(ctx context.Context, q *sqlcgen.Queries, kanjiID int64, readings []Reading) error {
	for _, r := range readings {
		if _, err := q.InsertKanjiReading(ctx, sqlcgen.InsertKanjiReadingParams{
			KanjiID:     kanjiID,
			ReadingType: string(r.Type),
			Reading:     r.Reading,
			Okurigana:   r.Okurigana,
			IsPrimary:   boolToInt64(r.IsPrimary),
			IsJoyo:      boolToInt64(r.IsJoyo),
			SortOrder:   int64(r.SortOrder),
		}); err != nil {
			return fmt.Errorf("insert kanji reading: %w", err)
		}
	}
	return nil
}

func insertComponents(ctx context.Context, q *sqlcgen.Queries, kanjiID int64, components []resolvedComponent) error {
	for _, c := range components {
		var pos sql.NullString
		if c.position != nil {
			pos = sql.NullString{String: string(*c.position), Valid: true}
		}
		if err := q.InsertKanjiComponent(ctx, sqlcgen.InsertKanjiComponentParams{
			KanjiID:     kanjiID,
			ComponentID: c.componentID,
			Role:        string(c.role),
			Position:    pos,
			SortOrder:   int64(c.sortOrder),
		}); err != nil {
			return fmt.Errorf("insert kanji component: %w", err)
		}
	}
	return nil
}

func insertTranslationsAndMeanings(ctx context.Context, q *sqlcgen.Queries, kanjiID int64, translations map[string]TranslationInput) error {
	for _, loc := range []string{"de", "en"} {
		tr, ok := translations[loc]
		if !ok {
			continue
		}
		if tr.MeaningMnemonic != nil || tr.ReadingMnemonic != nil || tr.EtymologyNote != nil {
			if _, err := q.UpsertKanjiTranslation(ctx, sqlcgen.UpsertKanjiTranslationParams{
				KanjiID:         kanjiID,
				Locale:          loc,
				MeaningMnemonic: tr.MeaningMnemonic.MarshalCanonical(),
				ReadingMnemonic: tr.ReadingMnemonic.MarshalCanonical(),
				EtymologyNote:   tr.EtymologyNote.MarshalCanonical(),
			}); err != nil {
				return fmt.Errorf("upsert kanji translation (%s): %w", loc, err)
			}
		}
		for _, m := range tr.Meanings {
			if _, err := q.InsertKanjiMeaning(ctx, sqlcgen.InsertKanjiMeaningParams{
				KanjiID:   kanjiID,
				Locale:    loc,
				Meaning:   m.Text,
				IsPrimary: boolToInt64(m.IsPrimary),
				SortOrder: int64(m.SortOrder),
			}); err != nil {
				return fmt.Errorf("insert kanji meaning (%s): %w", loc, err)
			}
		}
	}
	return nil
}

func insertTags(ctx context.Context, q *sqlcgen.Queries, entryID int64, tags []Tag) error {
	for _, t := range tags {
		if err := q.InsertEntryTag(ctx, sqlcgen.InsertEntryTagParams{
			EntryID: entryID,
			Key:     t.Key,
			Value:   t.Value,
		}); err != nil {
			return fmt.Errorf("insert kanji tag: %w", err)
		}
	}
	return nil
}

// --- Validation & Normalization ---

type normalizedListFilter struct {
	locale          string
	query           sql.NullString
	character       sql.NullString
	radicalID       string
	componentID     string
	phoneticID      string
	jlptMask        sql.NullInt64
	joyoGrade       sql.NullInt64
	minStrokes      sql.NullInt64
	maxStrokes      sql.NullInt64
	compositionType sql.NullString
	tagKey          sql.NullString
	tagValue        sql.NullString
	sort            SortBy
	order           SortOrder
	limit           int
	cursor          string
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
			Code:  "kanji.locale.invalid",
		})
	}
	out.locale = loc

	if f.Query != "" {
		if !utf8.ValidString(f.Query) {
			issues = append(issues, ValidationIssue{Field: "q", Code: "kanji.query.invalid_utf8"})
		} else if q := norm.NFC.String(strings.TrimSpace(f.Query)); q != "" {
			out.query = sql.NullString{String: q, Valid: true}
		}
	}

	if f.Character != "" {
		if !utf8.ValidString(f.Character) {
			issues = append(issues, ValidationIssue{Field: "character", Code: "kanji.character.invalid_utf8"})
		} else if ch := norm.NFC.String(strings.TrimSpace(f.Character)); ch != "" {
			if utf8.RuneCountInString(ch) != 1 {
				issues = append(issues, ValidationIssue{Field: "character", Code: "kanji.character.single_rune"})
			} else {
				out.character = sql.NullString{String: ch, Valid: true}
			}
		}
	}

	if radID := strings.TrimSpace(f.RadicalID); radID != "" {
		if !publicid.IsValid(radID) {
			issues = append(issues, ValidationIssue{Field: "radicalId", Code: "kanji.public_id.invalid"})
		} else {
			out.radicalID = radID
		}
	}
	if compID := strings.TrimSpace(f.ComponentID); compID != "" {
		if !publicid.IsValid(compID) {
			issues = append(issues, ValidationIssue{Field: "componentId", Code: "kanji.public_id.invalid"})
		} else {
			out.componentID = compID
		}
	}
	if phonID := strings.TrimSpace(f.PhoneticID); phonID != "" {
		if !publicid.IsValid(phonID) {
			issues = append(issues, ValidationIssue{Field: "phoneticId", Code: "kanji.public_id.invalid"})
		} else {
			out.phoneticID = phonID
		}
	}

	if len(f.JLPTLevels) > 0 {
		var mask int64
		valid := true
		for _, lvl := range f.JLPTLevels {
			if lvl < MinJLPTLevel || lvl > MaxJLPTLevel {
				issues = append(issues, ValidationIssue{
					Field:  "jlpt",
					Code:   "kanji.jlpt_level.out_of_range",
					Params: map[string]any{"min": MinJLPTLevel, "max": MaxJLPTLevel},
				})
				valid = false
				break
			}
			mask |= int64(1) << (lvl - 1)
		}
		if valid && mask != 0 {
			out.jlptMask = sql.NullInt64{Int64: mask, Valid: true}
		}
	}

	if f.JoyoGrade != nil {
		if *f.JoyoGrade < MinJoyoGrade || *f.JoyoGrade > MaxJoyoGrade {
			issues = append(issues, ValidationIssue{
				Field:  "grade",
				Code:   "kanji.joyo_grade.out_of_range",
				Params: map[string]any{"min": MinJoyoGrade, "max": MaxJoyoGrade},
			})
		} else {
			out.joyoGrade = sql.NullInt64{Int64: int64(*f.JoyoGrade), Valid: true}
		}
	}

	if f.MinStrokes != nil {
		if *f.MinStrokes < MinStrokeCount || *f.MinStrokes > MaxStrokeCount {
			issues = append(issues, ValidationIssue{
				Field:  "minStrokes",
				Code:   "kanji.stroke_count.out_of_range",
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
				Code:   "kanji.stroke_count.out_of_range",
				Params: map[string]any{"min": MinStrokeCount, "max": MaxStrokeCount},
			})
		} else {
			out.maxStrokes = sql.NullInt64{Int64: int64(*f.MaxStrokes), Valid: true}
		}
	}

	if out.minStrokes.Valid && out.maxStrokes.Valid && out.minStrokes.Int64 > out.maxStrokes.Int64 {
		issues = append(issues, ValidationIssue{
			Field: "minStrokes",
			Code:  "kanji.stroke_range.invalid",
		})
	}

	if f.CompositionType != nil {
		ct := CompositionType(strings.TrimSpace(string(*f.CompositionType)))
		if !ct.IsValid() {
			issues = append(issues, ValidationIssue{
				Field: "compositionType",
				Code:  "kanji.composition_type.invalid",
			})
		} else {
			out.compositionType = sql.NullString{String: string(ct), Valid: true}
		}
	}

	if f.TagKey != nil {
		if !utf8.ValidString(*f.TagKey) {
			issues = append(issues, ValidationIssue{Field: "tagKey", Code: "kanji.tag.invalid_utf8"})
		} else {
			k := norm.NFC.String(strings.TrimSpace(*f.TagKey))
			switch {
			case k == "":
				issues = append(issues, ValidationIssue{Field: "tagKey", Code: "kanji.tag.key_required"})
			case utf8.RuneCountInString(k) > MaxTagKeyRunes:
				issues = append(issues, ValidationIssue{
					Field:  "tagKey",
					Code:   "kanji.tag.key_too_long",
					Params: map[string]any{"max": MaxTagKeyRunes},
				})
			default:
				out.tagKey = sql.NullString{String: k, Valid: true}
			}
		}
	}

	if f.TagValue != nil {
		if !utf8.ValidString(*f.TagValue) {
			issues = append(issues, ValidationIssue{Field: "tagValue", Code: "kanji.tag.invalid_utf8"})
		} else {
			v := norm.NFC.String(strings.TrimSpace(*f.TagValue))
			if utf8.RuneCountInString(v) > MaxTagValueRunes {
				issues = append(issues, ValidationIssue{
					Field:  "tagValue",
					Code:   "kanji.tag.value_too_long",
					Params: map[string]any{"max": MaxTagValueRunes},
				})
			} else {
				out.tagValue = sql.NullString{String: v, Valid: true}
			}
		}
	}

	sortBy := f.Sort
	if sortBy != "" && !sortBy.IsValid() {
		issues = append(issues, ValidationIssue{Field: "sort", Code: "kanji.sort.invalid"})
	}
	out.sort = sortBy

	order := f.Order
	if order != "" && !order.IsValid() {
		issues = append(issues, ValidationIssue{Field: "order", Code: "kanji.order.invalid"})
	}
	out.order = order

	limit := f.Limit
	if limit == 0 {
		limit = DefaultLimit
	}
	if limit < MinLimit || limit > MaxLimit {
		issues = append(issues, ValidationIssue{
			Field:  "limit",
			Code:   "kanji.limit.out_of_range",
			Params: map[string]any{"min": MinLimit, "max": MaxLimit},
		})
	}
	out.limit = limit
	out.cursor = strings.TrimSpace(f.Cursor)

	return out, issues
}

type normalizedCreate struct {
	character       string
	strokeCount     int
	kangxiRadicalID *string
	jlptLevel       *int
	joyoGrade       *int
	frequencyRank   *int
	compositionType *CompositionType
	readings        []Reading
	components      []ComponentInput
	translations    map[string]TranslationInput
	tags            []Tag
}

func validateCreateInput(in CreateInput) (normalizedCreate, []ValidationIssue) {
	var out normalizedCreate
	var issues []ValidationIssue

	ch, chIssues := validateCharacter(in.Character)
	issues = append(issues, chIssues...)
	out.character = ch

	if in.StrokeCount < MinStrokeCount || in.StrokeCount > MaxStrokeCount {
		issues = append(issues, ValidationIssue{
			Field:  "strokeCount",
			Code:   "kanji.stroke_count.out_of_range",
			Params: map[string]any{"min": MinStrokeCount, "max": MaxStrokeCount},
		})
	} else {
		out.strokeCount = in.StrokeCount
	}

	if in.KangxiRadicalID != nil {
		id := strings.TrimSpace(*in.KangxiRadicalID)
		if !publicid.IsValid(id) {
			issues = append(issues, ValidationIssue{
				Field: "kangxiRadicalId",
				Code:  "kanji.kangxi_radical_id.invalid",
			})
		} else {
			out.kangxiRadicalID = &id
		}
	}

	if in.JLPTLevel != nil {
		v := *in.JLPTLevel
		if v < MinJLPTLevel || v > MaxJLPTLevel {
			issues = append(issues, ValidationIssue{
				Field:  "jlptLevel",
				Code:   "kanji.jlpt_level.out_of_range",
				Params: map[string]any{"min": MinJLPTLevel, "max": MaxJLPTLevel},
			})
		} else {
			out.jlptLevel = &v
		}
	}

	if in.JoyoGrade != nil {
		v := *in.JoyoGrade
		if v < MinJoyoGrade || v > MaxJoyoGrade {
			issues = append(issues, ValidationIssue{
				Field:  "joyoGrade",
				Code:   "kanji.joyo_grade.out_of_range",
				Params: map[string]any{"min": MinJoyoGrade, "max": MaxJoyoGrade},
			})
		} else {
			out.joyoGrade = &v
		}
	}

	if in.FrequencyRank != nil {
		v := *in.FrequencyRank
		if v < MinFrequencyRank {
			issues = append(issues, ValidationIssue{
				Field:  "frequencyRank",
				Code:   "kanji.frequency_rank.out_of_range",
				Params: map[string]any{"min": MinFrequencyRank},
			})
		} else {
			out.frequencyRank = &v
		}
	}

	if in.CompositionType != nil {
		ct := CompositionType(strings.TrimSpace(string(*in.CompositionType)))
		if !ct.IsValid() {
			issues = append(issues, ValidationIssue{
				Field: "compositionType",
				Code:  "kanji.composition_type.invalid",
			})
		} else {
			out.compositionType = &ct
		}
	}

	readings, rIssues := validateReadings(in.Readings)
	issues = append(issues, rIssues...)
	out.readings = readings

	comps, cIssues := validateComponents(in.Components)
	issues = append(issues, cIssues...)
	out.components = comps

	trans, tIssues := validateTranslations(in.Translations)
	issues = append(issues, tIssues...)
	out.translations = trans

	tags, tagIssues := validateTags(in.Tags)
	issues = append(issues, tagIssues...)
	out.tags = tags

	return out, issues
}

type normalizedPatch struct {
	character       *string
	strokeCount     *int
	kangxiRadicalID PatchField[string]
	jlptLevel       PatchField[int]
	joyoGrade       PatchField[int]
	frequencyRank   PatchField[int]
	compositionType PatchField[CompositionType]
	readings        *[]Reading
	components      *[]ComponentInput
	translations    *map[string]TranslationInput
	tags            *[]Tag
}

func validatePatchInput(in PatchInput) (normalizedPatch, []ValidationIssue) {
	var out normalizedPatch
	var issues []ValidationIssue

	if in.Character != nil {
		ch, chIssues := validateCharacter(*in.Character)
		issues = append(issues, chIssues...)
		out.character = &ch
	}

	if in.StrokeCount != nil {
		v := *in.StrokeCount
		if v < MinStrokeCount || v > MaxStrokeCount {
			issues = append(issues, ValidationIssue{
				Field:  "strokeCount",
				Code:   "kanji.stroke_count.out_of_range",
				Params: map[string]any{"min": MinStrokeCount, "max": MaxStrokeCount},
			})
		} else {
			out.strokeCount = &v
		}
	}

	if in.KangxiRadicalID.Set {
		out.kangxiRadicalID.Set = true
		if in.KangxiRadicalID.Null {
			out.kangxiRadicalID.Null = true
		} else {
			id := strings.TrimSpace(in.KangxiRadicalID.Value)
			if !publicid.IsValid(id) {
				issues = append(issues, ValidationIssue{
					Field: "kangxiRadicalId",
					Code:  "kanji.kangxi_radical_id.invalid",
				})
			} else {
				out.kangxiRadicalID.Value = id
			}
		}
	}

	if in.JLPTLevel.Set {
		out.jlptLevel.Set = true
		if in.JLPTLevel.Null {
			out.jlptLevel.Null = true
		} else {
			v := in.JLPTLevel.Value
			if v < MinJLPTLevel || v > MaxJLPTLevel {
				issues = append(issues, ValidationIssue{
					Field:  "jlptLevel",
					Code:   "kanji.jlpt_level.out_of_range",
					Params: map[string]any{"min": MinJLPTLevel, "max": MaxJLPTLevel},
				})
			} else {
				out.jlptLevel.Value = v
			}
		}
	}

	if in.JoyoGrade.Set {
		out.joyoGrade.Set = true
		if in.JoyoGrade.Null {
			out.joyoGrade.Null = true
		} else {
			v := in.JoyoGrade.Value
			if v < MinJoyoGrade || v > MaxJoyoGrade {
				issues = append(issues, ValidationIssue{
					Field:  "joyoGrade",
					Code:   "kanji.joyo_grade.out_of_range",
					Params: map[string]any{"min": MinJoyoGrade, "max": MaxJoyoGrade},
				})
			} else {
				out.joyoGrade.Value = v
			}
		}
	}

	if in.FrequencyRank.Set {
		out.frequencyRank.Set = true
		if in.FrequencyRank.Null {
			out.frequencyRank.Null = true
		} else {
			v := in.FrequencyRank.Value
			if v < MinFrequencyRank {
				issues = append(issues, ValidationIssue{
					Field:  "frequencyRank",
					Code:   "kanji.frequency_rank.out_of_range",
					Params: map[string]any{"min": MinFrequencyRank},
				})
			} else {
				out.frequencyRank.Value = v
			}
		}
	}

	if in.CompositionType.Set {
		out.compositionType.Set = true
		if in.CompositionType.Null {
			out.compositionType.Null = true
		} else {
			ct := CompositionType(strings.TrimSpace(string(in.CompositionType.Value)))
			if !ct.IsValid() {
				issues = append(issues, ValidationIssue{
					Field: "compositionType",
					Code:  "kanji.composition_type.invalid",
				})
			} else {
				out.compositionType.Value = ct
			}
		}
	}

	if in.Readings != nil {
		readings, rIssues := validateReadings(*in.Readings)
		issues = append(issues, rIssues...)
		out.readings = &readings
	}

	if in.Components != nil {
		comps, cIssues := validateComponents(*in.Components)
		issues = append(issues, cIssues...)
		out.components = &comps
	}

	if in.Translations != nil {
		trans, tIssues := validateTranslations(*in.Translations)
		issues = append(issues, tIssues...)
		out.translations = &trans
	}

	if in.Tags != nil {
		tags, tagIssues := validateTags(*in.Tags)
		issues = append(issues, tagIssues...)
		out.tags = &tags
	}

	return out, issues
}

func validateCharacter(raw string) (string, []ValidationIssue) {
	if !utf8.ValidString(raw) {
		return "", []ValidationIssue{{Field: "character", Code: "kanji.character.invalid_utf8"}}
	}
	trimmed := norm.NFC.String(strings.TrimSpace(raw))
	if trimmed == "" {
		return "", []ValidationIssue{{Field: "character", Code: "kanji.character.required"}}
	}
	if utf8.RuneCountInString(trimmed) != 1 {
		return "", []ValidationIssue{{Field: "character", Code: "kanji.character.single_rune"}}
	}
	return trimmed, nil
}

func validateReadings(raw []Reading) ([]Reading, []ValidationIssue) {
	if len(raw) == 0 {
		return nil, []ValidationIssue{{Field: "readings", Code: "kanji.readings.required"}}
	}

	type dedupeKey struct {
		typ       ReadingType
		reading   string
		okurigana string
	}
	seen := make(map[dedupeKey]struct{}, len(raw))
	out := make([]Reading, 0, len(raw))
	var issues []ValidationIssue

	for i, r := range raw {
		validRow := true
		if !r.Type.IsValid() {
			issues = append(issues, ValidationIssue{
				Field: fmt.Sprintf("readings[%d].type", i),
				Code:  "kanji.reading.type_invalid",
			})
			validRow = false
		}
		if !utf8.ValidString(r.Reading) {
			issues = append(issues, ValidationIssue{
				Field: fmt.Sprintf("readings[%d].reading", i),
				Code:  "kanji.reading.invalid_utf8",
			})
			validRow = false
		}
		readingText := norm.NFC.String(strings.TrimSpace(r.Reading))
		if readingText == "" && utf8.ValidString(r.Reading) {
			issues = append(issues, ValidationIssue{
				Field: fmt.Sprintf("readings[%d].reading", i),
				Code:  "kanji.reading.required",
			})
			validRow = false
		}
		if !utf8.ValidString(r.Okurigana) {
			issues = append(issues, ValidationIssue{
				Field: fmt.Sprintf("readings[%d].okurigana", i),
				Code:  "kanji.reading.okurigana_invalid_utf8",
			})
			validRow = false
		}
		okurigana := norm.NFC.String(strings.TrimSpace(r.Okurigana))
		if r.SortOrder < 0 {
			issues = append(issues, ValidationIssue{
				Field:  fmt.Sprintf("readings[%d].sortOrder", i),
				Code:   "kanji.reading.sort_order_invalid",
				Params: map[string]any{"min": 0},
			})
			validRow = false
		}
		if !validRow {
			continue
		}

		key := dedupeKey{typ: r.Type, reading: readingText, okurigana: okurigana}
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, Reading{
			Type:      r.Type,
			Reading:   readingText,
			Okurigana: okurigana,
			IsPrimary: r.IsPrimary,
			IsJoyo:    r.IsJoyo,
			SortOrder: r.SortOrder,
		})
	}

	return out, issues
}

func validateComponents(raw []ComponentInput) ([]ComponentInput, []ValidationIssue) {
	out := make([]ComponentInput, 0, len(raw))
	seen := make(map[string]struct{}, len(raw))
	var issues []ValidationIssue

	for i, c := range raw {
		validRow := true
		compID := strings.TrimSpace(c.ComponentID)
		if !publicid.IsValid(compID) {
			issues = append(issues, ValidationIssue{
				Field: fmt.Sprintf("components[%d].componentId", i),
				Code:  "kanji.component.invalid_id",
			})
			validRow = false
		} else if _, dup := seen[compID]; dup {
			issues = append(issues, ValidationIssue{
				Field: fmt.Sprintf("components[%d].componentId", i),
				Code:  "kanji.component.duplicate",
			})
			validRow = false
		} else {
			seen[compID] = struct{}{}
		}

		if !c.Role.IsValid() {
			issues = append(issues, ValidationIssue{
				Field: fmt.Sprintf("components[%d].role", i),
				Code:  "kanji.component.role_invalid",
			})
			validRow = false
		}

		var posPtr *ComponentPosition
		if c.Position != nil {
			pos := ComponentPosition(strings.TrimSpace(string(*c.Position)))
			if !pos.IsValid() {
				issues = append(issues, ValidationIssue{
					Field: fmt.Sprintf("components[%d].position", i),
					Code:  "kanji.component.position_invalid",
				})
				validRow = false
			} else {
				posPtr = &pos
			}
		}

		if c.SortOrder < 0 {
			issues = append(issues, ValidationIssue{
				Field:  fmt.Sprintf("components[%d].sortOrder", i),
				Code:   "kanji.component.sort_order_invalid",
				Params: map[string]any{"min": 0},
			})
			validRow = false
		}

		if !validRow {
			continue
		}
		out = append(out, ComponentInput{
			ComponentID: compID,
			Role:        c.Role,
			Position:    posPtr,
			SortOrder:   c.SortOrder,
		})
	}

	return out, issues
}

func validateTranslations(raw map[string]TranslationInput) (map[string]TranslationInput, []ValidationIssue) {
	if len(raw) == 0 {
		return nil, []ValidationIssue{{Field: "translations", Code: "kanji.translations.required"}}
	}

	out := make(map[string]TranslationInput, len(raw))
	var issues []ValidationIssue
	totalMeanings := 0

	for loc, tr := range raw {
		if !isSupportedLocale(loc) {
			issues = append(issues, ValidationIssue{
				Field: "translations." + loc,
				Code:  "kanji.locale.invalid",
			})
			continue
		}

		meaningMnemonic, mmIssues := validateRichDoc(tr.MeaningMnemonic, fmt.Sprintf("translations.%s.meaningMnemonic", loc), richtext.LimitsMnemonic)
		issues = append(issues, mmIssues...)
		readingMnemonic, rmIssues := validateRichDoc(tr.ReadingMnemonic, fmt.Sprintf("translations.%s.readingMnemonic", loc), richtext.LimitsMnemonic)
		issues = append(issues, rmIssues...)
		etymologyNote, enIssues := validateRichDoc(tr.EtymologyNote, fmt.Sprintf("translations.%s.etymologyNote", loc), richtext.LimitsNote)
		issues = append(issues, enIssues...)

		seenMeanings := make(map[string]struct{}, len(tr.Meanings))
		normMeanings := make([]Meaning, 0, len(tr.Meanings))
		for j, m := range tr.Meanings {
			if !utf8.ValidString(m.Text) {
				issues = append(issues, ValidationIssue{
					Field: fmt.Sprintf("translations.%s.meanings[%d].text", loc, j),
					Code:  "kanji.meaning.invalid_utf8",
				})
				continue
			}
			text := norm.NFC.String(strings.TrimSpace(m.Text))
			if text == "" {
				issues = append(issues, ValidationIssue{
					Field: fmt.Sprintf("translations.%s.meanings[%d].text", loc, j),
					Code:  "kanji.meaning.required",
				})
				continue
			}
			if m.SortOrder < 0 {
				issues = append(issues, ValidationIssue{
					Field:  fmt.Sprintf("translations.%s.meanings[%d].sortOrder", loc, j),
					Code:   "kanji.meaning.sort_order_invalid",
					Params: map[string]any{"min": 0},
				})
				continue
			}
			if _, dup := seenMeanings[text]; dup {
				continue
			}
			seenMeanings[text] = struct{}{}
			normMeanings = append(normMeanings, Meaning{
				Text:      text,
				IsPrimary: m.IsPrimary,
				SortOrder: m.SortOrder,
			})
		}

		if len(normMeanings) == 0 && meaningMnemonic == nil && readingMnemonic == nil && etymologyNote == nil &&
			len(mmIssues) == 0 && len(rmIssues) == 0 && len(enIssues) == 0 {
			issues = append(issues, ValidationIssue{
				Field: fmt.Sprintf("translations.%s.meanings", loc),
				Code:  "kanji.meanings.required",
			})
			continue
		}

		totalMeanings += len(normMeanings)
		out[loc] = TranslationInput{
			Meanings:        normMeanings,
			MeaningMnemonic: meaningMnemonic,
			ReadingMnemonic: readingMnemonic,
			EtymologyNote:   etymologyNote,
		}
	}

	if totalMeanings == 0 && len(issues) == 0 {
		issues = append(issues, ValidationIssue{
			Field: "translations",
			Code:  "kanji.meanings.required",
		})
	}

	return out, issues
}

func validateTags(raw []Tag) ([]Tag, []ValidationIssue) {
	type tagKey struct {
		key   string
		value string
	}
	seen := make(map[tagKey]struct{}, len(raw))
	out := make([]Tag, 0, len(raw))
	var issues []ValidationIssue

	for i, t := range raw {
		validRow := true
		if !utf8.ValidString(t.Key) {
			issues = append(issues, ValidationIssue{
				Field: fmt.Sprintf("tags[%d].key", i),
				Code:  "kanji.tag.invalid_utf8",
			})
			validRow = false
		}
		key := norm.NFC.String(strings.TrimSpace(t.Key))
		if validRow && key == "" {
			issues = append(issues, ValidationIssue{
				Field: fmt.Sprintf("tags[%d].key", i),
				Code:  "kanji.tag.key_required",
			})
			validRow = false
		} else if validRow && utf8.RuneCountInString(key) > MaxTagKeyRunes {
			issues = append(issues, ValidationIssue{
				Field:  fmt.Sprintf("tags[%d].key", i),
				Code:   "kanji.tag.key_too_long",
				Params: map[string]any{"max": MaxTagKeyRunes},
			})
			validRow = false
		}

		if !utf8.ValidString(t.Value) {
			issues = append(issues, ValidationIssue{
				Field: fmt.Sprintf("tags[%d].value", i),
				Code:  "kanji.tag.invalid_utf8",
			})
			validRow = false
		}
		val := norm.NFC.String(strings.TrimSpace(t.Value))
		if validRow && utf8.RuneCountInString(val) > MaxTagValueRunes {
			issues = append(issues, ValidationIssue{
				Field:  fmt.Sprintf("tags[%d].value", i),
				Code:   "kanji.tag.value_too_long",
				Params: map[string]any{"max": MaxTagValueRunes},
			})
			validRow = false
		}

		if !validRow {
			continue
		}

		dk := tagKey{key: key, value: val}
		if _, dup := seen[dk]; dup {
			continue
		}
		seen[dk] = struct{}{}
		out = append(out, Tag{Key: key, Value: val})
	}

	return out, issues
}

// --- Search Sort & Filter Intersection ---

func resolveKanjiSort(requested SortBy, hasFTS bool) SortBy {
	if requested == "" {
		if hasFTS {
			return SortByRelevance
		}
		return SortByFrequency
	}
	if requested == SortByRelevance && !hasFTS {
		return SortByFrequency
	}
	return requested
}

func resolveKanjiOrder(sortBy SortBy, requested SortOrder) SortOrder {
	if sortBy == SortByRelevance {
		return ""
	}
	if requested != "" {
		return requested
	}
	return sortBy.DefaultOrder()
}

func intersectKanjiFilters(norm *normalizedListFilter, compiled search.CompiledKanjiQuery) bool {
	if len(compiled.JLPTLevels) > 0 {
		var mask int64
		for _, lvl := range compiled.JLPTLevels {
			mask |= int64(1) << (lvl - 1)
		}
		if norm.jlptMask.Valid {
			mask &= norm.jlptMask.Int64
			if mask == 0 {
				return false
			}
		}
		norm.jlptMask = sql.NullInt64{Int64: mask, Valid: true}
	}
	if compiled.JoyoGrade != nil {
		v := int64(*compiled.JoyoGrade)
		if norm.joyoGrade.Valid && norm.joyoGrade.Int64 != v {
			return false
		}
		norm.joyoGrade = sql.NullInt64{Int64: v, Valid: true}
	}
	if compiled.CompositionType != nil {
		if norm.compositionType.Valid && norm.compositionType.String != *compiled.CompositionType {
			return false
		}
		norm.compositionType = sql.NullString{String: *compiled.CompositionType, Valid: true}
	}
	if compiled.MinStrokes != nil {
		v := int64(*compiled.MinStrokes)
		if !norm.minStrokes.Valid || v > norm.minStrokes.Int64 {
			norm.minStrokes = sql.NullInt64{Int64: v, Valid: true}
		}
	}
	if compiled.MaxStrokes != nil {
		v := int64(*compiled.MaxStrokes)
		if !norm.maxStrokes.Valid || v < norm.maxStrokes.Int64 {
			norm.maxStrokes = sql.NullInt64{Int64: v, Valid: true}
		}
	}
	if norm.minStrokes.Valid && norm.maxStrokes.Valid && norm.minStrokes.Int64 > norm.maxStrokes.Int64 {
		return false
	}
	return true
}

func kanjiRowsFromList(in []sqlcgen.ListKanjiRow) []kanjiRow {
	out := make([]kanjiRow, len(in))
	for i, r := range in {
		out[i] = kanjiRow{
			ID:                    r.ID,
			PublicID:              r.PublicID,
			CreatedAt:             r.CreatedAt,
			UpdatedAt:             r.UpdatedAt,
			Character:             r.Character,
			StrokeCount:           r.StrokeCount,
			KangxiRadicalPublicID: r.KangxiRadicalPublicID,
			JlptLevel:             r.JlptLevel,
			JoyoGrade:             r.JoyoGrade,
			FrequencyRank:         r.FrequencyRank,
			CompositionType:       r.CompositionType,
		}
	}
	return out
}

func kanjiRowsFromSearch(in []sqlcgen.SearchKanjiRow) []kanjiRow {
	out := make([]kanjiRow, len(in))
	for i, r := range in {
		out[i] = kanjiRow{
			ID:                    r.ID,
			PublicID:              r.PublicID,
			CreatedAt:             r.CreatedAt,
			UpdatedAt:             r.UpdatedAt,
			Character:             r.Character,
			StrokeCount:           r.StrokeCount,
			KangxiRadicalPublicID: r.KangxiRadicalPublicID,
			JlptLevel:             r.JlptLevel,
			JoyoGrade:             r.JoyoGrade,
			FrequencyRank:         r.FrequencyRank,
			CompositionType:       r.CompositionType,
			MatchTier:             sql.NullInt64{Int64: r.MatchTier, Valid: true},
		}
	}
	return out
}

// --- Cursor Encoding & Decoding ---

func encodeCursor(sortBy SortBy, order SortOrder, row kanjiRow) string {
	var tierPart string
	if sortBy == SortByRelevance && row.MatchTier.Valid {
		tierPart = strconv.FormatInt(row.MatchTier.Int64, 10)
	}

	var intPart string
	switch sortBy {
	case SortByStrokes:
		intPart = strconv.FormatInt(row.StrokeCount, 10)
	case SortByJLPT:
		if row.JlptLevel.Valid {
			intPart = strconv.FormatInt(row.JlptLevel.Int64, 10)
		}
	case SortByFrequency, SortByRelevance:
		if row.FrequencyRank.Valid {
			intPart = strconv.FormatInt(row.FrequencyRank.Int64, 10)
		}
	case SortByID:
		intPart = ""
	}
	payload := fmt.Sprintf("%s|%s|%s|%s|%s|%s", cursorVersion, sortBy, order, tierPart, intPart, row.PublicID)
	return base64.RawURLEncoding.EncodeToString([]byte(payload))
}

func decodeCursor(raw string, expectedSort SortBy, expectedOrder SortOrder) (pubID string, cursorTier sql.NullInt64, cursorInt sql.NullInt64, err error) {
	decoded, err := base64.RawURLEncoding.Strict().DecodeString(raw)
	if err != nil {
		return "", sql.NullInt64{}, sql.NullInt64{}, ErrInvalidCursor
	}

	parts := strings.Split(string(decoded), "|")
	if len(parts) != 6 || parts[0] != cursorVersion || parts[1] != string(expectedSort) || parts[2] != string(expectedOrder) {
		return "", sql.NullInt64{}, sql.NullInt64{}, ErrInvalidCursor
	}

	pubID = parts[5]
	if !publicid.IsValid(pubID) {
		return "", sql.NullInt64{}, sql.NullInt64{}, ErrInvalidCursor
	}

	tierStr := parts[3]
	if expectedSort == SortByRelevance {
		tier, parseErr := strconv.ParseInt(tierStr, 10, 64)
		if parseErr != nil || tier < 0 || tier > maxKanjiMatchTier {
			return "", sql.NullInt64{}, sql.NullInt64{}, ErrInvalidCursor
		}
		cursorTier = sql.NullInt64{Int64: tier, Valid: true}
	} else if tierStr != "" {
		return "", sql.NullInt64{}, sql.NullInt64{}, ErrInvalidCursor
	}

	intStr := parts[4]
	switch expectedSort {
	case SortByID:
		if intStr != "" {
			return "", sql.NullInt64{}, sql.NullInt64{}, ErrInvalidCursor
		}
		return pubID, cursorTier, sql.NullInt64{}, nil
	case SortByStrokes:
		v, parseErr := strconv.ParseInt(intStr, 10, 64)
		if parseErr != nil || v < MinStrokeCount || v > MaxStrokeCount {
			return "", sql.NullInt64{}, sql.NullInt64{}, ErrInvalidCursor
		}
		return pubID, cursorTier, sql.NullInt64{Int64: v, Valid: true}, nil
	case SortByJLPT:
		if intStr == "" {
			return pubID, cursorTier, sql.NullInt64{}, nil
		}
		v, parseErr := strconv.ParseInt(intStr, 10, 64)
		if parseErr != nil || v < MinJLPTLevel || v > MaxJLPTLevel {
			return "", sql.NullInt64{}, sql.NullInt64{}, ErrInvalidCursor
		}
		return pubID, cursorTier, sql.NullInt64{Int64: v, Valid: true}, nil
	case SortByFrequency, SortByRelevance:
		if intStr == "" {
			return pubID, cursorTier, sql.NullInt64{}, nil
		}
		v, parseErr := strconv.ParseInt(intStr, 10, 64)
		if parseErr != nil || v < MinFrequencyRank {
			return "", sql.NullInt64{}, sql.NullInt64{}, ErrInvalidCursor
		}
		return pubID, cursorTier, sql.NullInt64{Int64: v, Valid: true}, nil
	default:
		return "", sql.NullInt64{}, sql.NullInt64{}, ErrInvalidCursor
	}
}

// --- Locale & Mapping Helpers ---

func normalizeLocale(locale string) (string, error) {
	loc := strings.TrimSpace(locale)
	if loc == "" {
		return DefaultLocale, nil
	}
	if !isSupportedLocale(loc) {
		return "", &ValidationError{
			Issues: []ValidationIssue{{Field: "locale", Code: "kanji.locale.invalid"}},
		}
	}
	return loc, nil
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

func preferredLocaleFromMap(translations map[string]TranslationInput) string {
	if _, ok := translations[DefaultLocale]; ok {
		return DefaultLocale
	}
	if _, ok := translations["de"]; ok {
		return "de"
	}
	return DefaultLocale
}

func resolveListMeanings(byLocale map[string][]Meaning, chain []string) (string, []Meaning) {
	for _, loc := range chain {
		if ms := byLocale[loc]; len(ms) > 0 {
			return loc, ms
		}
	}
	return "", make([]Meaning, 0)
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

func mergeTranslations(transRows []sqlcgen.KanjiTranslation, meaningRows []sqlcgen.KanjiMeaning) (map[string]Translation, error) {
	out := make(map[string]Translation, 2)
	for _, tr := range transRows {
		mm, err := richtext.ParseStored(tr.MeaningMnemonic)
		if err != nil {
			return nil, fmt.Errorf("kanji: parse stored meaning_mnemonic (%s): %w", tr.Locale, err)
		}
		rm, err := richtext.ParseStored(tr.ReadingMnemonic)
		if err != nil {
			return nil, fmt.Errorf("kanji: parse stored reading_mnemonic (%s): %w", tr.Locale, err)
		}
		en, err := richtext.ParseStored(tr.EtymologyNote)
		if err != nil {
			return nil, fmt.Errorf("kanji: parse stored etymology_note (%s): %w", tr.Locale, err)
		}
		out[tr.Locale] = Translation{
			Locale:          tr.Locale,
			Meanings:        make([]Meaning, 0),
			MeaningMnemonic: mm,
			ReadingMnemonic: rm,
			EtymologyNote:   en,
		}
	}
	for _, mr := range meaningRows {
		t, exists := out[mr.Locale]
		if !exists {
			t = Translation{
				Locale:   mr.Locale,
				Meanings: make([]Meaning, 0),
			}
		}
		t.Meanings = append(t.Meanings, meaningFromRow(mr))
		out[mr.Locale] = t
	}
	return out, nil
}

func resolveDetailTranslation(translations map[string]Translation, chain []string) (string, []Meaning, *richtext.Document, *richtext.Document, *richtext.Document) {
	for _, loc := range chain {
		if tr, ok := translations[loc]; ok {
			meanings := tr.Meanings
			if meanings == nil {
				meanings = make([]Meaning, 0)
			}
			return loc, meanings, tr.MeaningMnemonic, tr.ReadingMnemonic, tr.EtymologyNote
		}
	}
	return "", make([]Meaning, 0), nil, nil, nil
}

func resolvePairName(locale string, de, en sql.NullString, fallback string) string {
	if locale == "de" {
		if de.Valid && de.String != "" {
			return de.String
		}
		if en.Valid && en.String != "" {
			return en.String
		}
		return fallback
	}
	if en.Valid && en.String != "" {
		return en.String
	}
	if de.Valid && de.String != "" {
		return de.String
	}
	return fallback
}

func componentFromRow(row sqlcgen.ListKanjiComponentsResolvedRow, locale string) ComponentRef {
	kind := EntryKind(row.ComponentKind)
	var character *string
	var slug *string
	var displayName string

	if kind == EntryKindRadical {
		character = nullStringPtr(row.RadicalCharacter)
		slug = nullStringPtr(row.RadicalSlug)
		fallback := row.RadicalSlug.String
		if fallback == "" {
			fallback = row.RadicalCharacter.String
		}
		displayName = resolvePairName(locale, row.RadicalNameDe, row.RadicalNameEn, fallback)
	} else {
		character = nullStringPtr(row.KanjiCharacter)
		deMeaning := sql.NullString{String: row.KanjiPrimaryMeaningDe, Valid: row.KanjiPrimaryMeaningDe != ""}
		enMeaning := sql.NullString{String: row.KanjiPrimaryMeaningEn, Valid: row.KanjiPrimaryMeaningEn != ""}
		displayName = resolvePairName(locale, deMeaning, enMeaning, row.KanjiCharacter.String)
	}

	return ComponentRef{
		ComponentID: row.ComponentPublicID,
		Kind:        kind,
		Character:   character,
		Slug:        slug,
		DisplayName: displayName,
		Role:        ComponentRole(row.Role),
		Position:    nullComponentPositionPtr(row.Position),
		SortOrder:   int(row.SortOrder),
	}
}

func readingFromRow(row sqlcgen.KanjiReading) Reading {
	return Reading{
		Type:      ReadingType(row.ReadingType),
		Reading:   row.Reading,
		Okurigana: row.Okurigana,
		IsPrimary: row.IsPrimary != 0,
		IsJoyo:    row.IsJoyo != 0,
		SortOrder: int(row.SortOrder),
	}
}

func meaningFromRow(row sqlcgen.KanjiMeaning) Meaning {
	return Meaning{
		Text:      row.Meaning,
		IsPrimary: row.IsPrimary != 0,
		SortOrder: int(row.SortOrder),
	}
}

func formatCodepoint(ch string) string {
	r, _ := utf8.DecodeRuneInString(ch)
	if r == utf8.RuneError {
		return ""
	}
	return fmt.Sprintf("U+%04X", r)
}

func emptyListResult() ListResult {
	return ListResult{
		Items: make([]KanjiListItem, 0),
		Total: 0,
	}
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

func nullCompositionTypePtr(ns sql.NullString) *CompositionType {
	if !ns.Valid {
		return nil
	}
	v := CompositionType(ns.String)
	return &v
}

func nullComponentPositionPtr(ns sql.NullString) *ComponentPosition {
	if !ns.Valid {
		return nil
	}
	v := ComponentPosition(ns.String)
	return &v
}

func intPtrToNullInt64(p *int) sql.NullInt64 {
	if p == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: int64(*p), Valid: true}
}

func compositionTypePtrToNullString(p *CompositionType) sql.NullString {
	if p == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: string(*p), Valid: true}
}
