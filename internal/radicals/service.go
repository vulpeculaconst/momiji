package radicals

import (
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"maps"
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
	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

const (
	lexiconKindRadical  = "radical"
	lexiconKindKanji    = "kanji"
	cursorVersionV3     = "v3"
	maxRadicalMatchTier = 3
	maxPublicIDRetries  = 3
)

// Service encapsulates radical domain validation, locale resolution, cursor
// pagination, and atomic SQLite persistence.
type Service struct {
	db                *db.DB
	publicLexiconRead bool
}

// NewService constructs a radicals Service backed by database.
func NewService(database *db.DB, publicLexiconRead bool) *Service {
	return &Service{
		db:                database,
		publicLexiconRead: publicLexiconRead,
	}
}

type radicalRow struct {
	ID                       int64
	PublicID                 string
	CreatedAt                int64
	UpdatedAt                int64
	Slug                     string
	Character                sql.NullString
	KangxiNumber             sql.NullInt64
	CanonicalRadicalID       sql.NullInt64
	CanonicalRadicalPublicID sql.NullString
	StrokeCount              int64
	JapaneseName             string
	MatchTier                sql.NullInt64
}

// List returns a cursor-paginated list of radicals matching filter, batch-loading
// positions, translations, and tags without N+1 queries.
func (s *Service) List(ctx context.Context, actor authz.Principal, filter ListFilter) (ListResult, error) {
	if err := authz.CanReadCanonicalLexicon(actor, s.publicLexiconRead); err != nil {
		return ListResult{}, err
	}
	locale, limit, err := validateListFilter(filter)
	if err != nil {
		return ListResult{}, err
	}

	var compiled search.CompiledRadicalQuery
	if trimmedQ := normalizeNFC(filter.Q); trimmedQ != "" {
		compiled = search.CompileRadicalQuery(trimmedQ)
	}
	resolvedSort := resolveRadicalSort(filter.Sort, compiled.FTSQuery != "")
	resolvedOrder := resolveRadicalOrder(resolvedSort, filter.Order)

	var sortDirParam sql.NullString
	if resolvedOrder != "" {
		sortDirParam = sql.NullString{String: string(resolvedOrder), Valid: true}
	}

	var (
		cursorPublicID sql.NullString
		cursorTier     sql.NullInt64
		cursorInt1     sql.NullInt64
		cursorInt2     sql.NullInt64
	)
	if trimmedCursor := strings.TrimSpace(filter.Cursor); trimmedCursor != "" {
		pubID, tier, int1, int2, cursorErr := decodeCursor(trimmedCursor, resolvedSort, resolvedOrder)
		if cursorErr != nil {
			return ListResult{}, cursorErr
		}
		cursorPublicID = sql.NullString{String: pubID, Valid: true}
		cursorTier = tier
		cursorInt1 = int1
		cursorInt2 = int2
	}

	if compiled.Impossible {
		return ListResult{Items: []RadicalSummary{}, Total: 0}, nil
	}

	kangxiNumParam, kangxiOK := intersectIntFilter(filter.KangxiNumber, compiled.KangxiNumber)
	if !kangxiOK {
		return ListResult{Items: []RadicalSummary{}, Total: 0}, nil
	}
	strokesParam, strokesOK := intersectIntFilter(filter.Strokes, compiled.StrokeCount)
	if !strokesOK {
		return ListResult{Items: []RadicalSummary{}, Total: 0}, nil
	}
	posParam, posOK := intersectPositionFilter(filter.Position, compiled.Position)
	if !posOK {
		return ListResult{Items: []RadicalSummary{}, Total: 0}, nil
	}

	q := s.db.ReadQueries()

	var canonicalID sql.NullInt64
	if filter.CanonicalRadicalID != nil && strings.TrimSpace(*filter.CanonicalRadicalID) != "" {
		canonRow, lookupErr := q.GetRadicalByPublicID(ctx, strings.TrimSpace(*filter.CanonicalRadicalID))
		if lookupErr != nil {
			if errors.Is(lookupErr, sql.ErrNoRows) {
				return ListResult{Items: []RadicalSummary{}, Total: 0}, nil
			}
			return ListResult{}, fmt.Errorf("lookup canonical radical filter: %w", lookupErr)
		}
		canonicalID = sql.NullInt64{Int64: canonRow.ID, Valid: true}
	}

	var kangxiOnlyParam sql.NullInt64
	if filter.KangxiOnly {
		kangxiOnlyParam = sql.NullInt64{Int64: 1, Valid: true}
	}
	var tagKeyParam sql.NullString
	if filter.TagKey != nil {
		if trimmed := normalizeNFC(*filter.TagKey); trimmed != "" {
			tagKeyParam = sql.NullString{String: trimmed, Valid: true}
		}
	}
	var tagValueParam sql.NullString
	if filter.TagValue != nil {
		tagValueParam = sql.NullString{String: normalizeNFC(*filter.TagValue), Valid: true}
	}

	var (
		total int64
		rows  []radicalRow
	)
	if compiled.FTSQuery != "" {
		total, err = q.CountSearchRadicals(ctx, sqlcgen.CountSearchRadicalsParams{
			FtsQuery:           compiled.FTSQuery,
			KangxiNumber:       kangxiNumParam,
			KangxiOnly:         kangxiOnlyParam,
			StrokeCount:        strokesParam,
			Position:           posParam,
			CanonicalRadicalID: canonicalID,
			TagKey:             tagKeyParam,
			TagValue:           tagValueParam,
		})
		if err != nil {
			return ListResult{}, fmt.Errorf("count search radicals: %w", err)
		}
		if total == 0 {
			return ListResult{Items: []RadicalSummary{}, Total: 0}, nil
		}

		searchRows, searchErr := q.SearchRadicals(ctx, sqlcgen.SearchRadicalsParams{
			CursorPublicID:     cursorPublicID,
			CursorTier:         cursorTier,
			CursorInt:          cursorInt1,
			CursorInt2:         cursorInt2,
			Limit:              int64(limit + 1),
			SortBy:             string(resolvedSort),
			SortDir:            sortDirParam,
			ExactText:          compiled.ExactText,
			ExactLower:         compiled.ExactLower,
			ExactKunKana:       compiled.ExactKunKana,
			PrefixLower:        compiled.PrefixLower,
			PrefixKunKana:      compiled.PrefixKunKana,
			FtsQuery:           compiled.FTSQuery,
			KangxiNumber:       kangxiNumParam,
			KangxiOnly:         kangxiOnlyParam,
			StrokeCount:        strokesParam,
			Position:           posParam,
			CanonicalRadicalID: canonicalID,
			TagKey:             tagKeyParam,
			TagValue:           tagValueParam,
		})
		if searchErr != nil {
			return ListResult{}, fmt.Errorf("search radicals: %w", searchErr)
		}
		rows = radicalRowsFromSearch(searchRows)
	} else {
		total, err = q.CountRadicals(ctx, sqlcgen.CountRadicalsParams{
			KangxiNumber:       kangxiNumParam,
			KangxiOnly:         kangxiOnlyParam,
			StrokeCount:        strokesParam,
			Position:           posParam,
			CanonicalRadicalID: canonicalID,
			TagKey:             tagKeyParam,
			TagValue:           tagValueParam,
		})
		if err != nil {
			return ListResult{}, fmt.Errorf("count radicals: %w", err)
		}
		if total == 0 {
			return ListResult{Items: []RadicalSummary{}, Total: 0}, nil
		}

		sortedRows, listErr := q.ListRadicalsSorted(ctx, sqlcgen.ListRadicalsSortedParams{
			KangxiNumber:       kangxiNumParam,
			KangxiOnly:         kangxiOnlyParam,
			StrokeCount:        strokesParam,
			Position:           posParam,
			CanonicalRadicalID: canonicalID,
			TagKey:             tagKeyParam,
			TagValue:           tagValueParam,
			CursorPublicID:     cursorPublicID,
			CursorInt:          cursorInt1,
			CursorInt2:         cursorInt2,
			Limit:              int64(limit + 1),
			SortBy:             string(resolvedSort),
			SortDir:            sortDirParam,
		})
		if listErr != nil {
			return ListResult{}, fmt.Errorf("list radicals: %w", listErr)
		}
		rows = radicalRowsFromSorted(sortedRows)
	}

	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}

	if len(rows) == 0 {
		return ListResult{
			Items: []RadicalSummary{},
			Total: int(total),
		}, nil
	}

	ids := make([]int64, len(rows))
	for i, r := range rows {
		ids[i] = r.ID
	}

	posRows, err := q.ListRadicalPositionsByIDs(ctx, ids)
	if err != nil {
		return ListResult{}, fmt.Errorf("batch load radical positions: %w", err)
	}
	positionsByID := make(map[int64][]Position, len(rows))
	for _, p := range posRows {
		positionsByID[p.RadicalID] = append(positionsByID[p.RadicalID], Position(p.Position))
	}

	trRows, err := q.ListRadicalTranslationsByIDs(ctx, ids)
	if err != nil {
		return ListResult{}, fmt.Errorf("batch load radical translations: %w", err)
	}
	translationsByID := make(map[int64]map[string]Translation, len(rows))
	for _, tr := range trRows {
		mnemonic, parseErr := richtext.ParseStored(tr.Mnemonic)
		if parseErr != nil {
			return ListResult{}, fmt.Errorf("radicals: parse stored mnemonic (%s): %w", tr.Locale, parseErr)
		}
		m, ok := translationsByID[tr.RadicalID]
		if !ok {
			m = make(map[string]Translation, 2)
			translationsByID[tr.RadicalID] = m
		}
		m[tr.Locale] = Translation{
			Locale:   tr.Locale,
			Name:     tr.Name,
			Mnemonic: mnemonic,
		}
	}

	tagRows, err := q.ListEntryTagsByEntryIDs(ctx, ids)
	if err != nil {
		return ListResult{}, fmt.Errorf("batch load radical tags: %w", err)
	}
	tagsByID := make(map[int64][]Tag, len(rows))
	for _, t := range tagRows {
		tagsByID[t.EntryID] = append(tagsByID[t.EntryID], Tag{
			Key:   t.Key,
			Value: t.Value,
		})
	}

	items := make([]RadicalSummary, 0, len(rows))
	for _, r := range rows {
		resolvedLoc, name, mnemonic := resolveTranslation(translationsByID[r.ID], locale)
		positions := positionsByID[r.ID]
		if positions == nil {
			positions = []Position{}
		}
		tags := tagsByID[r.ID]
		if tags == nil {
			tags = []Tag{}
		}
		items = append(items, RadicalSummary{
			ID:                 r.PublicID,
			Slug:               r.Slug,
			Character:          nullStringToPtr(r.Character),
			KangxiNumber:       nullInt64ToPtr(r.KangxiNumber),
			CanonicalRadicalID: nullStringToPtr(r.CanonicalRadicalPublicID),
			StrokeCount:        int(r.StrokeCount),
			JapaneseName:       r.JapaneseName,
			Positions:          positions,
			ResolvedLocale:     resolvedLoc,
			Name:               name,
			Mnemonic:           mnemonic,
			Tags:               tags,
			CreatedAt:          time.Unix(r.CreatedAt, 0).UTC(),
			UpdatedAt:          time.Unix(r.UpdatedAt, 0).UTC(),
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

// Get returns the full detail view for a single radical identified by publicID.
func (s *Service) Get(ctx context.Context, actor authz.Principal, publicID, locale string) (Radical, error) {
	if err := authz.CanReadCanonicalLexicon(actor, s.publicLexiconRead); err != nil {
		return Radical{}, err
	}
	if !publicid.IsValid(publicID) {
		return Radical{}, ErrInvalidID
	}
	normalizedLocale, issue := validateLocale(locale)
	if issue != nil {
		return Radical{}, &ValidationError{Issues: []ValidationIssue{*issue}}
	}

	q := s.db.ReadQueries()
	row, err := q.GetRadicalByPublicID(ctx, publicID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Radical{}, ErrNotFound
		}
		return Radical{}, fmt.Errorf("get radical by public id: %w", err)
	}

	return hydrateRadical(ctx, q, radicalRowFromPublicID(row), normalizedLocale)
}

// Create validates input and atomically inserts a radical with its positions,
// translations, tags, and optional origin kanji link.
func (s *Service) Create(ctx context.Context, actor authz.Principal, input CreateInput) (Radical, error) {
	if err := authz.CanWriteCanonicalLexicon(actor); err != nil {
		return Radical{}, err
	}
	norm, err := validateCreateInput(input)
	if err != nil {
		return Radical{}, err
	}

	var created Radical
	txErr := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		var canonicalID sql.NullInt64
		if norm.canonicalRadicalID != "" {
			canon, lookupErr := q.GetRadicalByPublicID(ctx, norm.canonicalRadicalID)
			if lookupErr != nil {
				if errors.Is(lookupErr, sql.ErrNoRows) {
					return ErrCanonicalRadicalNotFound
				}
				return fmt.Errorf("lookup canonical radical: %w", lookupErr)
			}
			canonicalID = sql.NullInt64{Int64: canon.ID, Valid: true}
		}

		var originKanjiID sql.NullInt64
		if norm.originKanjiID != "" {
			entry, lookupErr := q.GetLexiconEntryByPublicID(ctx, norm.originKanjiID)
			if lookupErr != nil {
				if errors.Is(lookupErr, sql.ErrNoRows) {
					return ErrOriginKanjiNotFound
				}
				return fmt.Errorf("lookup origin kanji: %w", lookupErr)
			}
			if entry.Kind != lexiconKindKanji {
				return ErrOriginKanjiNotFound
			}
			originKanjiID = sql.NullInt64{Int64: entry.ID, Valid: true}
		}

		entry, createEntryErr := createRadicalLexiconEntry(ctx, q)
		if createEntryErr != nil {
			return createEntryErr
		}

		if _, createErr := q.CreateRadical(ctx, sqlcgen.CreateRadicalParams{
			ID:                 entry.ID,
			Slug:               norm.slug,
			Character:          norm.character,
			KangxiNumber:       norm.kangxiNumber,
			CanonicalRadicalID: canonicalID,
			StrokeCount:        int64(norm.strokeCount),
			JapaneseName:       norm.japaneseName,
		}); createErr != nil {
			if db.IsUniqueViolation(createErr) {
				return classifyUniqueConflict(createErr)
			}
			return fmt.Errorf("insert radical: %w", createErr)
		}

		for _, pos := range norm.positions {
			if posErr := q.InsertRadicalPosition(ctx, sqlcgen.InsertRadicalPositionParams{
				RadicalID: entry.ID,
				Position:  string(pos),
			}); posErr != nil {
				return fmt.Errorf("insert radical position: %w", posErr)
			}
		}

		for _, tr := range norm.translations {
			if _, trErr := q.UpsertRadicalTranslation(ctx, sqlcgen.UpsertRadicalTranslationParams{
				RadicalID: entry.ID,
				Locale:    tr.Locale,
				Name:      tr.Name,
				Mnemonic:  tr.Mnemonic.MarshalCanonical(),
			}); trErr != nil {
				return fmt.Errorf("insert radical translation: %w", trErr)
			}
		}

		for _, tag := range norm.tags {
			if tagErr := q.InsertEntryTag(ctx, sqlcgen.InsertEntryTagParams{
				EntryID: entry.ID,
				Key:     tag.Key,
				Value:   tag.Value,
			}); tagErr != nil {
				return fmt.Errorf("insert radical tag: %w", tagErr)
			}
		}

		if originKanjiID.Valid {
			if _, originErr := q.UpsertRadicalOriginKanji(ctx, sqlcgen.UpsertRadicalOriginKanjiParams{
				RadicalID: entry.ID,
				KanjiID:   originKanjiID.Int64,
			}); originErr != nil {
				return fmt.Errorf("insert radical origin kanji: %w", originErr)
			}
		}

		if ftsErr := search.SyncRadicalFTS(ctx, q, entry.ID); ftsErr != nil {
			return fmt.Errorf("sync radical fts: %w", ftsErr)
		}

		row, getErr := q.GetRadicalByID(ctx, entry.ID)
		if getErr != nil {
			return fmt.Errorf("reload created radical: %w", getErr)
		}
		hydrated, hydrateErr := hydrateRadical(ctx, q, radicalRowFromID(row), DefaultLocale)
		if hydrateErr != nil {
			return hydrateErr
		}
		created = hydrated
		return nil
	})
	if txErr != nil {
		return Radical{}, txErr
	}

	return created, nil
}

// Patch validates provided fields/sections and atomically updates the radical.
// Omitted sections remain untouched; explicit nulls clear nullable scalar fields.
func (s *Service) Patch(ctx context.Context, actor authz.Principal, publicID string, input PatchInput) (Radical, error) {
	if err := authz.CanWriteCanonicalLexicon(actor); err != nil {
		return Radical{}, err
	}
	if !publicid.IsValid(publicID) {
		return Radical{}, ErrInvalidID
	}

	norm, err := validatePatchInput(input)
	if err != nil {
		return Radical{}, err
	}

	var updated Radical
	txErr := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		existing, getErr := q.GetRadicalByPublicID(ctx, publicID)
		if getErr != nil {
			if errors.Is(getErr, sql.ErrNoRows) {
				return ErrNotFound
			}
			return fmt.Errorf("load radical for patch: %w", getErr)
		}

		slug := existing.Slug
		if norm.slugSet {
			slug = norm.slug
		}

		character := existing.Character
		if norm.characterSet {
			character = norm.character
		}

		kangxiNumber := existing.KangxiNumber
		if norm.kangxiNumberSet {
			kangxiNumber = norm.kangxiNumber
		}

		strokeCount := existing.StrokeCount
		if norm.strokeCountSet {
			strokeCount = int64(norm.strokeCount)
		}

		japaneseName := existing.JapaneseName
		if norm.japaneseNameSet {
			japaneseName = norm.japaneseName
		}

		canonicalID := existing.CanonicalRadicalID
		if norm.canonicalSet {
			if norm.canonicalNull {
				canonicalID = sql.NullInt64{}
			} else {
				resolvedCanonID, cycleErr := resolveAndCheckCanonical(ctx, q, existing.ID, norm.canonicalPublicID)
				if cycleErr != nil {
					return cycleErr
				}
				canonicalID = sql.NullInt64{Int64: resolvedCanonID, Valid: true}
			}
		}

		var originKanjiInternalID int64
		if norm.originKanjiSet && !norm.originKanjiNull {
			entry, lookupErr := q.GetLexiconEntryByPublicID(ctx, norm.originKanjiPublicID)
			if lookupErr != nil {
				if errors.Is(lookupErr, sql.ErrNoRows) {
					return ErrOriginKanjiNotFound
				}
				return fmt.Errorf("lookup origin kanji: %w", lookupErr)
			}
			if entry.Kind != lexiconKindKanji {
				return ErrOriginKanjiNotFound
			}
			originKanjiInternalID = entry.ID
		}

		if _, updErr := q.UpdateRadical(ctx, sqlcgen.UpdateRadicalParams{
			Slug:               slug,
			Character:          character,
			KangxiNumber:       kangxiNumber,
			CanonicalRadicalID: canonicalID,
			StrokeCount:        strokeCount,
			JapaneseName:       japaneseName,
			ID:                 existing.ID,
		}); updErr != nil {
			if db.IsUniqueViolation(updErr) {
				return classifyUniqueConflict(updErr)
			}
			return fmt.Errorf("update radical: %w", updErr)
		}

		if norm.positionsSet {
			if _, delErr := q.DeleteRadicalPositions(ctx, existing.ID); delErr != nil {
				return fmt.Errorf("delete radical positions: %w", delErr)
			}
			for _, pos := range norm.positions {
				if insErr := q.InsertRadicalPosition(ctx, sqlcgen.InsertRadicalPositionParams{
					RadicalID: existing.ID,
					Position:  string(pos),
				}); insErr != nil {
					return fmt.Errorf("insert radical position: %w", insErr)
				}
			}
		}

		if norm.translationsSet {
			if _, delErr := q.DeleteRadicalTranslations(ctx, existing.ID); delErr != nil {
				return fmt.Errorf("delete radical translations: %w", delErr)
			}
			for _, tr := range norm.translations {
				if _, insErr := q.UpsertRadicalTranslation(ctx, sqlcgen.UpsertRadicalTranslationParams{
					RadicalID: existing.ID,
					Locale:    tr.Locale,
					Name:      tr.Name,
					Mnemonic:  tr.Mnemonic.MarshalCanonical(),
				}); insErr != nil {
					return fmt.Errorf("insert radical translation: %w", insErr)
				}
			}
		}

		if norm.tagsSet {
			if _, delErr := q.DeleteEntryTags(ctx, existing.ID); delErr != nil {
				return fmt.Errorf("delete radical tags: %w", delErr)
			}
			for _, tag := range norm.tags {
				if insErr := q.InsertEntryTag(ctx, sqlcgen.InsertEntryTagParams{
					EntryID: existing.ID,
					Key:     tag.Key,
					Value:   tag.Value,
				}); insErr != nil {
					return fmt.Errorf("insert radical tag: %w", insErr)
				}
			}
		}

		if norm.originKanjiSet {
			if norm.originKanjiNull {
				if _, delErr := q.DeleteRadicalOriginKanji(ctx, existing.ID); delErr != nil {
					return fmt.Errorf("delete radical origin kanji: %w", delErr)
				}
			} else {
				if _, upsErr := q.UpsertRadicalOriginKanji(ctx, sqlcgen.UpsertRadicalOriginKanjiParams{
					RadicalID: existing.ID,
					KanjiID:   originKanjiInternalID,
				}); upsErr != nil {
					return fmt.Errorf("upsert radical origin kanji: %w", upsErr)
				}
			}
		}

		if _, touchErr := q.TouchLexiconEntry(ctx, existing.ID); touchErr != nil {
			return fmt.Errorf("touch radical updated_at: %w", touchErr)
		}

		if ftsErr := search.SyncRadicalFTS(ctx, q, existing.ID); ftsErr != nil {
			return fmt.Errorf("sync radical fts: %w", ftsErr)
		}

		reloaded, reloadErr := q.GetRadicalByID(ctx, existing.ID)
		if reloadErr != nil {
			return fmt.Errorf("reload patched radical: %w", reloadErr)
		}
		hydrated, hydrateErr := hydrateRadical(ctx, q, radicalRowFromID(reloaded), DefaultLocale)
		if hydrateErr != nil {
			return hydrateErr
		}
		updated = hydrated
		return nil
	})
	if txErr != nil {
		return Radical{}, txErr
	}

	return updated, nil
}

// Delete removes a radical by publicID. Returns ErrNotFound if no matching radical
// exists, or ErrInUse if other radicals or kanji still reference it.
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
			return fmt.Errorf("lookup radical for delete: %w", lookupErr)
		}
		if entry.Kind != lexiconKindRadical {
			return ErrNotFound
		}

		rows, err := q.DeleteLexiconEntryByPublicID(ctx, sqlcgen.DeleteLexiconEntryByPublicIDParams{
			PublicID: publicID,
			Kind:     lexiconKindRadical,
		})
		if err != nil {
			if db.IsForeignKeyViolation(err) {
				return ErrInUse
			}
			return fmt.Errorf("delete radical: %w", err)
		}
		if rows == 0 {
			return ErrNotFound
		}
		if ftsErr := search.DeleteRadicalFTS(ctx, q, entry.ID); ftsErr != nil {
			return fmt.Errorf("delete radical fts: %w", ftsErr)
		}
		return nil
	})
}

func resolveAndCheckCanonical(ctx context.Context, q *sqlcgen.Queries, selfID int64, targetPublicID string) (int64, error) {
	target, err := q.GetRadicalByPublicID(ctx, targetPublicID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrCanonicalRadicalNotFound
		}
		return 0, fmt.Errorf("lookup canonical radical: %w", err)
	}
	if target.ID == selfID {
		return 0, ErrCanonicalCycle
	}

	visited := map[int64]struct{}{
		selfID:    {},
		target.ID: {},
	}
	curr := target.CanonicalRadicalID
	for curr.Valid {
		if curr.Int64 == selfID {
			return 0, ErrCanonicalCycle
		}
		if _, seen := visited[curr.Int64]; seen {
			return 0, ErrCanonicalCycle
		}
		visited[curr.Int64] = struct{}{}

		ancestor, ancErr := q.GetRadicalByID(ctx, curr.Int64)
		if ancErr != nil {
			if errors.Is(ancErr, sql.ErrNoRows) {
				break
			}
			return 0, fmt.Errorf("walk canonical radical ancestors: %w", ancErr)
		}
		curr = ancestor.CanonicalRadicalID
	}
	return target.ID, nil
}

func createRadicalLexiconEntry(ctx context.Context, q *sqlcgen.Queries) (sqlcgen.LexiconEntry, error) {
	for range maxPublicIDRetries {
		pubID, err := publicid.New()
		if err != nil {
			return sqlcgen.LexiconEntry{}, fmt.Errorf("generate public id: %w", err)
		}
		entry, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{
			PublicID: pubID,
			Kind:     lexiconKindRadical,
		})
		if err != nil {
			if db.IsUniqueViolation(err) {
				continue
			}
			return sqlcgen.LexiconEntry{}, fmt.Errorf("insert lexicon entry: %w", err)
		}
		return entry, nil
	}
	return sqlcgen.LexiconEntry{}, errors.New("radicals: exhausted public id generation retries")
}

func hydrateRadical(ctx context.Context, q *sqlcgen.Queries, row radicalRow, locale string) (Radical, error) {
	posRows, err := q.ListRadicalPositions(ctx, row.ID)
	if err != nil {
		return Radical{}, fmt.Errorf("list radical positions: %w", err)
	}
	positions := make([]Position, 0, len(posRows))
	for _, p := range posRows {
		positions = append(positions, Position(p.Position))
	}

	trRows, err := q.ListRadicalTranslations(ctx, row.ID)
	if err != nil {
		return Radical{}, fmt.Errorf("list radical translations: %w", err)
	}
	translations := make(map[string]Translation, len(trRows))
	for _, tr := range trRows {
		mnemonic, parseErr := richtext.ParseStored(tr.Mnemonic)
		if parseErr != nil {
			return Radical{}, fmt.Errorf("radicals: parse stored mnemonic (%s): %w", tr.Locale, parseErr)
		}
		translations[tr.Locale] = Translation{
			Locale:   tr.Locale,
			Name:     tr.Name,
			Mnemonic: mnemonic,
		}
	}
	resolvedLoc, name, mnemonic := resolveTranslation(translations, locale)

	tagRows, err := q.ListEntryTags(ctx, row.ID)
	if err != nil {
		return Radical{}, fmt.Errorf("list radical tags: %w", err)
	}
	tags := make([]Tag, 0, len(tagRows))
	for _, t := range tagRows {
		tags = append(tags, Tag{
			Key:   t.Key,
			Value: t.Value,
		})
	}

	var originKanji *OriginKanjiRef
	originRow, originErr := q.GetRadicalOriginKanji(ctx, row.ID)
	if originErr == nil {
		originKanji = &OriginKanjiRef{
			ID:          originRow.PublicID,
			Character:   originRow.Character,
			StrokeCount: int(originRow.StrokeCount),
		}
	} else if !errors.Is(originErr, sql.ErrNoRows) {
		return Radical{}, fmt.Errorf("get radical origin kanji: %w", originErr)
	}

	variantRows, err := q.ListRadicalVariants(ctx, row.ID)
	if err != nil {
		return Radical{}, fmt.Errorf("list radical variants: %w", err)
	}
	variants := make([]RadicalVariant, 0, len(variantRows))
	if len(variantRows) > 0 {
		variantIDs := make([]int64, len(variantRows))
		for i, v := range variantRows {
			variantIDs[i] = v.ID
		}

		varTrRows, varTrErr := q.ListRadicalTranslationsByIDs(ctx, variantIDs)
		if varTrErr != nil {
			return Radical{}, fmt.Errorf("batch load variant translations: %w", varTrErr)
		}
		varTrByID := make(map[int64]map[string]Translation, len(variantRows))
		for _, tr := range varTrRows {
			m, ok := varTrByID[tr.RadicalID]
			if !ok {
				m = make(map[string]Translation, 2)
				varTrByID[tr.RadicalID] = m
			}
			m[tr.Locale] = Translation{
				Locale: tr.Locale,
				Name:   tr.Name,
			}
		}

		varPosRows, varPosErr := q.ListRadicalPositionsByIDs(ctx, variantIDs)
		if varPosErr != nil {
			return Radical{}, fmt.Errorf("batch load variant positions: %w", varPosErr)
		}
		varPosByID := make(map[int64][]Position, len(variantRows))
		for _, p := range varPosRows {
			varPosByID[p.RadicalID] = append(varPosByID[p.RadicalID], Position(p.Position))
		}

		for _, v := range variantRows {
			vLoc, vName, _ := resolveTranslation(varTrByID[v.ID], locale)
			vPos := varPosByID[v.ID]
			if vPos == nil {
				vPos = []Position{}
			}
			variants = append(variants, RadicalVariant{
				ID:             v.PublicID,
				Slug:           v.Slug,
				Character:      nullStringToPtr(v.Character),
				StrokeCount:    int(v.StrokeCount),
				JapaneseName:   v.JapaneseName,
				ResolvedLocale: vLoc,
				Name:           vName,
				Positions:      vPos,
			})
		}
	}

	usedCount, err := q.CountRadicalUsedInKanji(ctx, row.ID)
	if err != nil {
		return Radical{}, fmt.Errorf("count radical used in kanji: %w", err)
	}

	return Radical{
		ID:                 row.PublicID,
		Slug:               row.Slug,
		Character:          nullStringToPtr(row.Character),
		KangxiNumber:       nullInt64ToPtr(row.KangxiNumber),
		CanonicalRadicalID: nullStringToPtr(row.CanonicalRadicalPublicID),
		StrokeCount:        int(row.StrokeCount),
		JapaneseName:       row.JapaneseName,
		Positions:          positions,
		ResolvedLocale:     resolvedLoc,
		Name:               name,
		Mnemonic:           mnemonic,
		Translations:       translations,
		OriginKanji:        originKanji,
		Variants:           variants,
		Tags:               tags,
		UsedInKanjiCount:   int(usedCount),
		CreatedAt:          time.Unix(row.CreatedAt, 0).UTC(),
		UpdatedAt:          time.Unix(row.UpdatedAt, 0).UTC(),
	}, nil
}

type normalizedCreate struct {
	slug               string
	character          sql.NullString
	kangxiNumber       sql.NullInt64
	canonicalRadicalID string
	originKanjiID      string
	strokeCount        int
	japaneseName       string
	positions          []Position
	translations       []Translation
	tags               []Tag
}

func validateCreateInput(input CreateInput) (normalizedCreate, error) {
	var out normalizedCreate
	var issues []ValidationIssue

	if slug, issue := validateSlug(input.Slug); issue != nil {
		issues = append(issues, *issue)
	} else {
		out.slug = slug
	}

	if input.Character != nil {
		if ch, issue := validateCharacter(*input.Character); issue != nil {
			issues = append(issues, *issue)
		} else {
			out.character = sql.NullString{String: ch, Valid: true}
		}
	}

	if input.KangxiNumber != nil {
		if *input.KangxiNumber < MinKangxiNumber || *input.KangxiNumber > MaxKangxiNumber {
			issues = append(issues, ValidationIssue{
				Field:  "kangxiNumber",
				Code:   "radical.kangxi_number.out_of_range",
				Params: map[string]any{"min": MinKangxiNumber, "max": MaxKangxiNumber},
			})
		} else {
			out.kangxiNumber = sql.NullInt64{Int64: int64(*input.KangxiNumber), Valid: true}
		}
	}

	if input.CanonicalRadicalID != nil {
		cid := strings.TrimSpace(*input.CanonicalRadicalID)
		if !publicid.IsValid(cid) {
			issues = append(issues, ValidationIssue{
				Field: "canonicalRadicalId",
				Code:  "radical.canonical_id.invalid",
			})
		} else {
			out.canonicalRadicalID = cid
		}
	}

	if input.OriginKanjiID != nil {
		oid := strings.TrimSpace(*input.OriginKanjiID)
		if !publicid.IsValid(oid) {
			issues = append(issues, ValidationIssue{
				Field: "originKanjiId",
				Code:  "radical.origin_kanji_id.invalid",
			})
		} else {
			out.originKanjiID = oid
		}
	}

	if input.StrokeCount < MinStrokeCount || input.StrokeCount > MaxStrokeCount {
		issues = append(issues, ValidationIssue{
			Field:  "strokeCount",
			Code:   "radical.stroke_count.out_of_range",
			Params: map[string]any{"min": MinStrokeCount, "max": MaxStrokeCount},
		})
	} else {
		out.strokeCount = input.StrokeCount
	}

	if jp, issue := validateJapaneseName(input.JapaneseName); issue != nil {
		issues = append(issues, *issue)
	} else {
		out.japaneseName = jp
	}

	pos, posIssues := validatePositions(input.Positions)
	issues = append(issues, posIssues...)
	out.positions = pos

	trs, trIssues := validateTranslations(input.Translations)
	issues = append(issues, trIssues...)
	out.translations = trs

	tags, tagIssues := validateTags(input.Tags)
	issues = append(issues, tagIssues...)
	out.tags = tags

	if len(issues) > 0 {
		return normalizedCreate{}, &ValidationError{Issues: issues}
	}
	return out, nil
}

type normalizedPatch struct {
	slugSet             bool
	slug                string
	characterSet        bool
	character           sql.NullString
	kangxiNumberSet     bool
	kangxiNumber        sql.NullInt64
	canonicalSet        bool
	canonicalNull       bool
	canonicalPublicID   string
	originKanjiSet      bool
	originKanjiNull     bool
	originKanjiPublicID string
	strokeCountSet      bool
	strokeCount         int
	japaneseNameSet     bool
	japaneseName        string
	positionsSet        bool
	positions           []Position
	translationsSet     bool
	translations        []Translation
	tagsSet             bool
	tags                []Tag
}

func validatePatchInput(input PatchInput) (normalizedPatch, error) {
	var out normalizedPatch
	var issues []ValidationIssue

	if input.Slug.Set {
		out.slugSet = true
		if input.Slug.Null {
			issues = append(issues, ValidationIssue{Field: "slug", Code: "radical.slug.required"})
		} else if slug, issue := validateSlug(input.Slug.Value); issue != nil {
			issues = append(issues, *issue)
		} else {
			out.slug = slug
		}
	}

	if input.Character.Set {
		out.characterSet = true
		if input.Character.Null {
			out.character = sql.NullString{}
		} else if ch, issue := validateCharacter(input.Character.Value); issue != nil {
			issues = append(issues, *issue)
		} else {
			out.character = sql.NullString{String: ch, Valid: true}
		}
	}

	if input.KangxiNumber.Set {
		out.kangxiNumberSet = true
		switch {
		case input.KangxiNumber.Null:
			out.kangxiNumber = sql.NullInt64{}
		case input.KangxiNumber.Value < MinKangxiNumber || input.KangxiNumber.Value > MaxKangxiNumber:
			issues = append(issues, ValidationIssue{
				Field:  "kangxiNumber",
				Code:   "radical.kangxi_number.out_of_range",
				Params: map[string]any{"min": MinKangxiNumber, "max": MaxKangxiNumber},
			})
		default:
			out.kangxiNumber = sql.NullInt64{Int64: int64(input.KangxiNumber.Value), Valid: true}
		}
	}

	if input.CanonicalRadicalID.Set {
		out.canonicalSet = true
		if input.CanonicalRadicalID.Null {
			out.canonicalNull = true
		} else {
			cid := strings.TrimSpace(input.CanonicalRadicalID.Value)
			if !publicid.IsValid(cid) {
				issues = append(issues, ValidationIssue{
					Field: "canonicalRadicalId",
					Code:  "radical.canonical_id.invalid",
				})
			} else {
				out.canonicalPublicID = cid
			}
		}
	}

	if input.OriginKanjiID.Set {
		out.originKanjiSet = true
		if input.OriginKanjiID.Null {
			out.originKanjiNull = true
		} else {
			oid := strings.TrimSpace(input.OriginKanjiID.Value)
			if !publicid.IsValid(oid) {
				issues = append(issues, ValidationIssue{
					Field: "originKanjiId",
					Code:  "radical.origin_kanji_id.invalid",
				})
			} else {
				out.originKanjiPublicID = oid
			}
		}
	}

	if input.StrokeCount.Set {
		out.strokeCountSet = true
		switch {
		case input.StrokeCount.Null:
			issues = append(issues, ValidationIssue{Field: "strokeCount", Code: "radical.stroke_count.required"})
		case input.StrokeCount.Value < MinStrokeCount || input.StrokeCount.Value > MaxStrokeCount:
			issues = append(issues, ValidationIssue{
				Field:  "strokeCount",
				Code:   "radical.stroke_count.out_of_range",
				Params: map[string]any{"min": MinStrokeCount, "max": MaxStrokeCount},
			})
		default:
			out.strokeCount = input.StrokeCount.Value
		}
	}

	if input.JapaneseName.Set {
		out.japaneseNameSet = true
		if input.JapaneseName.Null {
			issues = append(issues, ValidationIssue{Field: "japaneseName", Code: "radical.japanese_name.invalid"})
		} else if jp, issue := validateJapaneseName(input.JapaneseName.Value); issue != nil {
			issues = append(issues, *issue)
		} else {
			out.japaneseName = jp
		}
	}

	if input.Positions.Set {
		out.positionsSet = true
		if input.Positions.Null {
			issues = append(issues, ValidationIssue{Field: "positions", Code: "radical.positions.invalid"})
		} else {
			pos, posIssues := validatePositions(input.Positions.Value)
			issues = append(issues, posIssues...)
			out.positions = pos
		}
	}

	if input.Translations.Set {
		out.translationsSet = true
		if input.Translations.Null {
			issues = append(issues, ValidationIssue{Field: "translations", Code: "radical.translations.required"})
		} else {
			trs, trIssues := validateTranslations(input.Translations.Value)
			issues = append(issues, trIssues...)
			out.translations = trs
		}
	}

	if input.Tags.Set {
		out.tagsSet = true
		if input.Tags.Null {
			issues = append(issues, ValidationIssue{Field: "tags", Code: "radical.tags.invalid"})
		} else {
			tags, tagIssues := validateTags(input.Tags.Value)
			issues = append(issues, tagIssues...)
			out.tags = tags
		}
	}

	if len(issues) > 0 {
		return normalizedPatch{}, &ValidationError{Issues: issues}
	}
	return out, nil
}

func validateListFilter(filter ListFilter) (locale string, limit int, err error) {
	var issues []ValidationIssue

	loc, locIssue := validateLocale(filter.Locale)
	if locIssue != nil {
		issues = append(issues, *locIssue)
	}
	locale = loc

	limit = filter.Limit
	if limit == 0 {
		limit = DefaultListLimit
	} else if limit < MinListLimit || limit > MaxListLimit {
		issues = append(issues, ValidationIssue{
			Field:  "limit",
			Code:   "pagination.limit.out_of_range",
			Params: map[string]any{"min": MinListLimit, "max": MaxListLimit},
		})
	}

	if !utf8.ValidString(filter.Q) {
		issues = append(issues, ValidationIssue{Field: "q", Code: "radical.query.invalid_utf8"})
	}

	if filter.Sort != "" && !filter.Sort.IsValid() {
		issues = append(issues, ValidationIssue{Field: "sort", Code: "radical.sort.invalid"})
	}

	if filter.Order != "" && !filter.Order.IsValid() {
		issues = append(issues, ValidationIssue{Field: "order", Code: "radical.order.invalid"})
	}

	if filter.KangxiNumber != nil && (*filter.KangxiNumber < MinKangxiNumber || *filter.KangxiNumber > MaxKangxiNumber) {
		issues = append(issues, ValidationIssue{
			Field:  "kangxiNumber",
			Code:   "radical.kangxi_number.out_of_range",
			Params: map[string]any{"min": MinKangxiNumber, "max": MaxKangxiNumber},
		})
	}

	if filter.Strokes != nil && (*filter.Strokes < MinStrokeCount || *filter.Strokes > MaxStrokeCount) {
		issues = append(issues, ValidationIssue{
			Field:  "strokes",
			Code:   "radical.stroke_count.out_of_range",
			Params: map[string]any{"min": MinStrokeCount, "max": MaxStrokeCount},
		})
	}

	if filter.Position != nil && *filter.Position != "" && !filter.Position.IsValid() {
		issues = append(issues, ValidationIssue{Field: "position", Code: "radical.position.invalid"})
	}

	if filter.CanonicalRadicalID != nil {
		cid := strings.TrimSpace(*filter.CanonicalRadicalID)
		if cid != "" && !publicid.IsValid(cid) {
			issues = append(issues, ValidationIssue{
				Field: "canonicalRadicalId",
				Code:  "radical.canonical_id.invalid",
			})
		}
	}

	if filter.TagKey != nil {
		if !utf8.ValidString(*filter.TagKey) {
			issues = append(issues, ValidationIssue{Field: "tagKey", Code: "radical.tag.invalid_utf8"})
		} else if utf8.RuneCountInString(normalizeNFC(*filter.TagKey)) > MaxTagKeyRunes {
			issues = append(issues, ValidationIssue{
				Field:  "tagKey",
				Code:   "radical.tag.key_too_long",
				Params: map[string]any{"max": MaxTagKeyRunes},
			})
		}
	}

	if filter.TagValue != nil {
		if !utf8.ValidString(*filter.TagValue) {
			issues = append(issues, ValidationIssue{Field: "tagValue", Code: "radical.tag.invalid_utf8"})
		} else if utf8.RuneCountInString(normalizeNFC(*filter.TagValue)) > MaxTagValueRunes {
			issues = append(issues, ValidationIssue{
				Field:  "tagValue",
				Code:   "radical.tag.value_too_long",
				Params: map[string]any{"max": MaxTagValueRunes},
			})
		}
	}

	if len(issues) > 0 {
		return "", 0, &ValidationError{Issues: issues}
	}
	return locale, limit, nil
}

func validateLocale(raw string) (string, *ValidationIssue) {
	loc := strings.ToLower(strings.TrimSpace(raw))
	if loc == "" {
		return DefaultLocale, nil
	}
	if !isSupportedLocale(loc) {
		return "", &ValidationIssue{Field: "locale", Code: "radical.locale.invalid"}
	}
	return loc, nil
}

func isSupportedLocale(loc string) bool {
	return loc == "en" || loc == "de"
}

func validateSlug(raw string) (string, *ValidationIssue) {
	if !utf8.ValidString(raw) {
		return "", &ValidationIssue{Field: "slug", Code: "radical.slug.invalid_utf8"}
	}
	if raw == "" {
		return "", &ValidationIssue{Field: "slug", Code: "radical.slug.required"}
	}
	if len(raw) > MaxSlugLength {
		return "", &ValidationIssue{
			Field:  "slug",
			Code:   "radical.slug.too_long",
			Params: map[string]any{"max": MaxSlugLength},
		}
	}
	if !isASCIIKebabCase(raw) {
		return "", &ValidationIssue{Field: "slug", Code: "radical.slug.invalid_format"}
	}
	return raw, nil
}

func isASCIIKebabCase(s string) bool {
	if len(s) < MinSlugLength || s[0] == '-' || s[len(s)-1] == '-' {
		return false
	}
	prevHyphen := false
	for i := range len(s) {
		c := s[i]
		switch {
		case (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9'):
			prevHyphen = false
		case c == '-':
			if prevHyphen {
				return false
			}
			prevHyphen = true
		default:
			return false
		}
	}
	return true
}

func validateCharacter(raw string) (string, *ValidationIssue) {
	if !utf8.ValidString(raw) {
		return "", &ValidationIssue{Field: "character", Code: "radical.character.invalid_utf8"}
	}
	trimmed := normalizeNFC(raw)
	if trimmed == "" {
		return "", &ValidationIssue{Field: "character", Code: "radical.character.empty"}
	}
	if utf8.RuneCountInString(trimmed) != 1 {
		return "", &ValidationIssue{Field: "character", Code: "radical.character.must_be_single_rune"}
	}
	return trimmed, nil
}

func validateJapaneseName(raw string) (string, *ValidationIssue) {
	if !utf8.ValidString(raw) {
		return "", &ValidationIssue{Field: "japaneseName", Code: "radical.japanese_name.invalid_utf8"}
	}
	trimmed := normalizeNFC(raw)
	if utf8.RuneCountInString(trimmed) > MaxJapaneseNameRunes {
		return "", &ValidationIssue{
			Field:  "japaneseName",
			Code:   "radical.japanese_name.too_long",
			Params: map[string]any{"max": MaxJapaneseNameRunes},
		}
	}
	return trimmed, nil
}

func validatePositions(raw []Position) ([]Position, []ValidationIssue) {
	var issues []ValidationIssue
	seen := make(map[Position]struct{}, len(raw))
	deduped := make([]Position, 0, len(raw))

	for i, p := range raw {
		s := string(p)
		if !utf8.ValidString(s) {
			issues = append(issues, ValidationIssue{
				Field: fmt.Sprintf("positions[%d]", i),
				Code:  "radical.position.invalid_utf8",
			})
			continue
		}
		trimmed := Position(strings.TrimSpace(s))
		if !trimmed.IsValid() {
			issues = append(issues, ValidationIssue{
				Field: fmt.Sprintf("positions[%d]", i),
				Code:  "radical.position.invalid",
			})
			continue
		}
		if _, ok := seen[trimmed]; ok {
			continue
		}
		seen[trimmed] = struct{}{}
		deduped = append(deduped, trimmed)
	}

	slices.Sort(deduped)
	return deduped, issues
}

func validateTranslations(raw map[string]Translation) ([]Translation, []ValidationIssue) {
	if len(raw) == 0 {
		return nil, []ValidationIssue{{
			Field: "translations",
			Code:  "radical.translations.required",
		}}
	}

	keys := slices.Sorted(maps.Keys(raw))
	var issues []ValidationIssue
	out := make([]Translation, 0, len(keys))

	for _, locKey := range keys {
		tr := raw[locKey]
		if !utf8.ValidString(locKey) || !isSupportedLocale(locKey) {
			issues = append(issues, ValidationIssue{
				Field: "translations." + locKey,
				Code:  "radical.translation.invalid_locale",
			})
			continue
		}
		if tr.Locale != "" && tr.Locale != locKey {
			issues = append(issues, ValidationIssue{
				Field: "translations." + locKey,
				Code:  "radical.translation.invalid_locale",
			})
			continue
		}

		if !utf8.ValidString(tr.Name) {
			issues = append(issues, ValidationIssue{
				Field: "translations." + locKey + ".name",
				Code:  "radical.translation.invalid_utf8",
			})
			continue
		}
		name := normalizeNFC(tr.Name)
		if name == "" {
			issues = append(issues, ValidationIssue{
				Field: "translations." + locKey + ".name",
				Code:  "radical.translation.name_required",
			})
		} else if utf8.RuneCountInString(name) > MaxTranslationNameRunes {
			issues = append(issues, ValidationIssue{
				Field:  "translations." + locKey + ".name",
				Code:   "radical.translation.name_too_long",
				Params: map[string]any{"max": MaxTranslationNameRunes},
			})
		}

		mnemonic, mIssues := validateRichDoc(tr.Mnemonic, "translations."+locKey+".mnemonic", richtext.LimitsMnemonic)
		issues = append(issues, mIssues...)

		out = append(out, Translation{
			Locale:   locKey,
			Name:     name,
			Mnemonic: mnemonic,
		})
	}

	return out, issues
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

func validateTags(raw []Tag) ([]Tag, []ValidationIssue) {
	var issues []ValidationIssue
	type tagPair struct {
		key   string
		value string
	}
	seen := make(map[tagPair]struct{}, len(raw))
	deduped := make([]Tag, 0, len(raw))

	for i, t := range raw {
		if !utf8.ValidString(t.Key) {
			issues = append(issues, ValidationIssue{
				Field: fmt.Sprintf("tags[%d].key", i),
				Code:  "radical.tag.invalid_utf8",
			})
			continue
		}
		if !utf8.ValidString(t.Value) {
			issues = append(issues, ValidationIssue{
				Field: fmt.Sprintf("tags[%d].value", i),
				Code:  "radical.tag.invalid_utf8",
			})
			continue
		}
		key := normalizeNFC(t.Key)
		val := normalizeNFC(t.Value)

		keyRunes := utf8.RuneCountInString(key)
		valRunes := utf8.RuneCountInString(val)
		valid := true
		if keyRunes < MinTagKeyRunes {
			issues = append(issues, ValidationIssue{
				Field: fmt.Sprintf("tags[%d].key", i),
				Code:  "radical.tag.key_required",
			})
			valid = false
		} else if keyRunes > MaxTagKeyRunes {
			issues = append(issues, ValidationIssue{
				Field:  fmt.Sprintf("tags[%d].key", i),
				Code:   "radical.tag.key_too_long",
				Params: map[string]any{"max": MaxTagKeyRunes},
			})
			valid = false
		}
		if valRunes > MaxTagValueRunes {
			issues = append(issues, ValidationIssue{
				Field:  fmt.Sprintf("tags[%d].value", i),
				Code:   "radical.tag.value_too_long",
				Params: map[string]any{"max": MaxTagValueRunes},
			})
			valid = false
		}
		if !valid {
			continue
		}

		pair := tagPair{key: key, value: val}
		if _, ok := seen[pair]; ok {
			continue
		}
		seen[pair] = struct{}{}
		deduped = append(deduped, Tag{Key: key, Value: val})
	}

	slices.SortFunc(deduped, func(a, b Tag) int {
		if a.Key != b.Key {
			return strings.Compare(a.Key, b.Key)
		}
		return strings.Compare(a.Value, b.Value)
	})
	return deduped, issues
}

func resolveTranslation(byLocale map[string]Translation, requested string) (resolvedLocale, name string, mnemonic *richtext.Document) {
	chain := []string{"en"}
	if requested == "de" {
		chain = []string{"de", "en"}
	}
	for _, loc := range chain {
		if tr, ok := byLocale[loc]; ok {
			return tr.Locale, tr.Name, tr.Mnemonic
		}
	}
	for _, loc := range []string{"en", "de"} {
		if tr, ok := byLocale[loc]; ok {
			return tr.Locale, tr.Name, tr.Mnemonic
		}
	}
	return requested, "", nil
}

func resolveRadicalSort(requested SortBy, hasFTS bool) SortBy {
	if requested == "" {
		if hasFTS {
			return SortByRelevance
		}
		return SortByKangxi
	}
	if requested == SortByRelevance && !hasFTS {
		return SortByKangxi
	}
	return requested
}

func resolveRadicalOrder(sortBy SortBy, requested SortOrder) SortOrder {
	if sortBy == SortByRelevance {
		return ""
	}
	if requested != "" {
		return requested
	}
	return sortBy.DefaultOrder()
}

func intersectIntFilter(explicit, compiled *int) (sql.NullInt64, bool) {
	if explicit != nil && compiled != nil && *explicit != *compiled {
		return sql.NullInt64{}, false
	}
	if explicit != nil {
		return sql.NullInt64{Int64: int64(*explicit), Valid: true}, true
	}
	if compiled != nil {
		return sql.NullInt64{Int64: int64(*compiled), Valid: true}, true
	}
	return sql.NullInt64{}, true
}

func intersectPositionFilter(explicit *Position, compiled *string) (sql.NullString, bool) {
	var exp string
	if explicit != nil && *explicit != "" {
		exp = string(*explicit)
	}
	if exp != "" && compiled != nil && exp != *compiled {
		return sql.NullString{}, false
	}
	if exp != "" {
		return sql.NullString{String: exp, Valid: true}, true
	}
	if compiled != nil {
		return sql.NullString{String: *compiled, Valid: true}, true
	}
	return sql.NullString{}, true
}

func radicalRowsFromSorted(in []sqlcgen.ListRadicalsSortedRow) []radicalRow {
	out := make([]radicalRow, len(in))
	for i, r := range in {
		out[i] = radicalRow{
			ID:                       r.ID,
			PublicID:                 r.PublicID,
			CreatedAt:                r.CreatedAt,
			UpdatedAt:                r.UpdatedAt,
			Slug:                     r.Slug,
			Character:                r.Character,
			KangxiNumber:             r.KangxiNumber,
			CanonicalRadicalID:       r.CanonicalRadicalID,
			CanonicalRadicalPublicID: r.CanonicalRadicalPublicID,
			StrokeCount:              r.StrokeCount,
			JapaneseName:             r.JapaneseName,
		}
	}
	return out
}

func radicalRowsFromSearch(in []sqlcgen.SearchRadicalsRow) []radicalRow {
	out := make([]radicalRow, len(in))
	for i, r := range in {
		out[i] = radicalRow{
			ID:                       r.ID,
			PublicID:                 r.PublicID,
			CreatedAt:                r.CreatedAt,
			UpdatedAt:                r.UpdatedAt,
			Slug:                     r.Slug,
			Character:                r.Character,
			KangxiNumber:             r.KangxiNumber,
			CanonicalRadicalID:       r.CanonicalRadicalID,
			CanonicalRadicalPublicID: r.CanonicalRadicalPublicID,
			StrokeCount:              r.StrokeCount,
			JapaneseName:             r.JapaneseName,
			MatchTier:                sql.NullInt64{Int64: r.MatchTier, Valid: true},
		}
	}
	return out
}

func encodeCursor(sortBy SortBy, order SortOrder, row radicalRow) string {
	var tierPart, int1Part, int2Part string
	if sortBy == SortByRelevance && row.MatchTier.Valid {
		tierPart = strconv.FormatInt(row.MatchTier.Int64, 10)
	}
	switch sortBy {
	case SortByRelevance, SortByKangxi:
		if row.KangxiNumber.Valid {
			int1Part = strconv.FormatInt(row.KangxiNumber.Int64, 10)
		}
		int2Part = strconv.FormatInt(row.StrokeCount, 10)
	case SortByStrokes:
		int1Part = strconv.FormatInt(row.StrokeCount, 10)
	case SortByID:
	}
	payload := fmt.Sprintf("%s|%s|%s|%s|%s|%s|%s", cursorVersionV3, sortBy, order, tierPart, int1Part, int2Part, row.PublicID)
	return base64.RawURLEncoding.EncodeToString([]byte(payload))
}

func decodeCursor(raw string, expectedSort SortBy, expectedOrder SortOrder) (pubID string, tier, int1, int2 sql.NullInt64, err error) {
	decoded, err := base64.RawURLEncoding.Strict().DecodeString(raw)
	if err != nil {
		return "", sql.NullInt64{}, sql.NullInt64{}, sql.NullInt64{}, ErrInvalidCursor
	}
	parts := strings.Split(string(decoded), "|")
	if len(parts) != 7 || parts[0] != cursorVersionV3 || parts[1] != string(expectedSort) || parts[2] != string(expectedOrder) {
		return "", sql.NullInt64{}, sql.NullInt64{}, sql.NullInt64{}, ErrInvalidCursor
	}
	pubID = parts[6]
	if !publicid.IsValid(pubID) {
		return "", sql.NullInt64{}, sql.NullInt64{}, sql.NullInt64{}, ErrInvalidCursor
	}

	tierStr, int1Str, int2Str := parts[3], parts[4], parts[5]
	if expectedSort == SortByRelevance {
		t, parseErr := strconv.ParseInt(tierStr, 10, 64)
		if parseErr != nil || t < 0 || t > maxRadicalMatchTier {
			return "", sql.NullInt64{}, sql.NullInt64{}, sql.NullInt64{}, ErrInvalidCursor
		}
		tier = sql.NullInt64{Int64: t, Valid: true}
	} else if tierStr != "" {
		return "", sql.NullInt64{}, sql.NullInt64{}, sql.NullInt64{}, ErrInvalidCursor
	}

	switch expectedSort {
	case SortByID:
		if int1Str != "" || int2Str != "" {
			return "", sql.NullInt64{}, sql.NullInt64{}, sql.NullInt64{}, ErrInvalidCursor
		}
		return pubID, tier, sql.NullInt64{}, sql.NullInt64{}, nil
	case SortByStrokes:
		if int2Str != "" {
			return "", sql.NullInt64{}, sql.NullInt64{}, sql.NullInt64{}, ErrInvalidCursor
		}
		strokes, parseErr := strconv.ParseInt(int1Str, 10, 64)
		if parseErr != nil || strokes < MinStrokeCount || strokes > MaxStrokeCount {
			return "", sql.NullInt64{}, sql.NullInt64{}, sql.NullInt64{}, ErrInvalidCursor
		}
		return pubID, tier, sql.NullInt64{Int64: strokes, Valid: true}, sql.NullInt64{}, nil
	case SortByKangxi, SortByRelevance:
		if int1Str != "" {
			kangxi, parseErr := strconv.ParseInt(int1Str, 10, 64)
			if parseErr != nil || kangxi < MinKangxiNumber || kangxi > MaxKangxiNumber {
				return "", sql.NullInt64{}, sql.NullInt64{}, sql.NullInt64{}, ErrInvalidCursor
			}
			int1 = sql.NullInt64{Int64: kangxi, Valid: true}
		}
		strokes, parseErr := strconv.ParseInt(int2Str, 10, 64)
		if parseErr != nil || strokes < MinStrokeCount || strokes > MaxStrokeCount {
			return "", sql.NullInt64{}, sql.NullInt64{}, sql.NullInt64{}, ErrInvalidCursor
		}
		return pubID, tier, int1, sql.NullInt64{Int64: strokes, Valid: true}, nil
	default:
		return "", sql.NullInt64{}, sql.NullInt64{}, sql.NullInt64{}, ErrInvalidCursor
	}
}

func classifyUniqueConflict(err error) error {
	msg := err.Error()
	if strings.Contains(msg, "radicals.character") {
		return ErrCharacterConflict
	}
	return ErrSlugConflict
}

func radicalRowFromPublicID(r sqlcgen.GetRadicalByPublicIDRow) radicalRow {
	return radicalRow{
		ID:                       r.ID,
		PublicID:                 r.PublicID,
		CreatedAt:                r.CreatedAt,
		UpdatedAt:                r.UpdatedAt,
		Slug:                     r.Slug,
		Character:                r.Character,
		KangxiNumber:             r.KangxiNumber,
		CanonicalRadicalID:       r.CanonicalRadicalID,
		CanonicalRadicalPublicID: r.CanonicalRadicalPublicID,
		StrokeCount:              r.StrokeCount,
		JapaneseName:             r.JapaneseName,
	}
}

func radicalRowFromID(r sqlcgen.GetRadicalByIDRow) radicalRow {
	return radicalRow{
		ID:                       r.ID,
		PublicID:                 r.PublicID,
		CreatedAt:                r.CreatedAt,
		UpdatedAt:                r.UpdatedAt,
		Slug:                     r.Slug,
		Character:                r.Character,
		KangxiNumber:             r.KangxiNumber,
		CanonicalRadicalID:       r.CanonicalRadicalID,
		CanonicalRadicalPublicID: r.CanonicalRadicalPublicID,
		StrokeCount:              r.StrokeCount,
		JapaneseName:             r.JapaneseName,
	}
}

func normalizeNFC(s string) string {
	return norm.NFC.String(strings.TrimSpace(s))
}

func nullStringToPtr(ns sql.NullString) *string {
	if !ns.Valid {
		return nil
	}
	s := ns.String
	return &s
}

func nullInt64ToPtr(ni sql.NullInt64) *int {
	if !ni.Valid {
		return nil
	}
	v := int(ni.Int64)
	return &v
}
