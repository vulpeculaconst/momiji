package overlays

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/server"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
)

const cursorVersion = "v1"

// Service encapsulates private per-user overlay domain validation, canonical
// entry/reading verification, empty-row pruning, and SQLite persistence.
type Service struct {
	db     *db.DB
	logger *slog.Logger
	nowFn  func() time.Time
}

// NewService constructs an overlays Service backed by database.
func NewService(database *db.DB, logger *slog.Logger) *Service {
	return &Service{
		db:     database,
		logger: server.EnsureContextLogger(logger),
		nowFn:  time.Now,
	}
}

// Get returns the authenticated caller's private overlay for entryPublicID, or a
// canonical zero-state overlay (Exists == false) if none has been saved yet.
func (s *Service) Get(ctx context.Context, actor authz.Principal, entryPublicID string) (Overlay, error) {
	if err := authz.CanAccessOwnOverlays(actor); err != nil {
		return Overlay{}, err
	}
	if !publicid.IsValid(entryPublicID) {
		return Overlay{}, ErrInvalidEntryID
	}

	rq := s.db.ReadQueries()
	entry, err := rq.GetLexiconEntryByPublicID(ctx, entryPublicID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Overlay{}, ErrEntryNotFound
		}
		return Overlay{}, fmt.Errorf("overlays: lookup entry %q: %w", entryPublicID, err)
	}

	userID := actor.UserID.Int64()
	row, err := rq.GetOwnOverlayByEntryID(ctx, sqlcgen.GetOwnOverlayByEntryIDParams{
		UserID:  userID,
		EntryID: entry.ID,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return emptyOverlay(entry.PublicID, EntryKind(entry.Kind)), nil
		}
		return Overlay{}, fmt.Errorf("overlays: get own overlay: %w", err)
	}

	synRows, err := rq.ListOwnOverlaySynonyms(ctx, sqlcgen.ListOwnOverlaySynonymsParams{
		UserID:  userID,
		EntryID: entry.ID,
	})
	if err != nil {
		return Overlay{}, fmt.Errorf("overlays: list synonyms: %w", err)
	}
	tagRows, err := rq.ListOwnOverlayTags(ctx, sqlcgen.ListOwnOverlayTagsParams{
		UserID:  userID,
		EntryID: entry.ID,
	})
	if err != nil {
		return Overlay{}, fmt.Errorf("overlays: list tags: %w", err)
	}
	hiddenRows, err := rq.ListOwnOverlayHiddenReadings(ctx, sqlcgen.ListOwnOverlayHiddenReadingsParams{
		UserID:  userID,
		EntryID: entry.ID,
	})
	if err != nil {
		return Overlay{}, fmt.Errorf("overlays: list hidden readings: %w", err)
	}

	return overlayFromRows(entry, row, synRows, tagRows, hiddenRows), nil
}

// Put performs an idempotent full replacement of the caller's overlay for entryPublicID.
// If all resulting fields are empty and bookmarked is false, any existing row is pruned.
func (s *Service) Put(ctx context.Context, actor authz.Principal, entryPublicID string, input PutInput) (Overlay, error) {
	return s.Patch(ctx, actor, entryPublicID, PatchInput{
		HasMeaningMnemonic: true,
		MeaningMnemonic:    input.MeaningMnemonic,
		HasReadingMnemonic: true,
		ReadingMnemonic:    input.ReadingMnemonic,
		HasPersonalNote:    true,
		PersonalNote:       input.PersonalNote,
		HasBookmarked:      true,
		Bookmarked:         input.Bookmarked,
		HasCustomSynonyms:  true,
		CustomSynonyms:     input.Synonyms,
		HasTags:            true,
		Tags:               input.Tags,
		HasHiddenReadings:  true,
		HiddenReadings:     input.HiddenReadings,
	})
}

// Patch partially updates the caller's private overlay for entryPublicID inside WriteTx.
// Canonical kanji_readings existence is checked ONLY when HasHiddenReadings is true.
// If the resulting overlay is completely empty, the overlay row is auto-pruned.
func (s *Service) Patch(ctx context.Context, actor authz.Principal, entryPublicID string, input PatchInput) (Overlay, error) {
	if err := authz.CanAccessOwnOverlays(actor); err != nil {
		return Overlay{}, err
	}
	if !publicid.IsValid(entryPublicID) {
		return Overlay{}, ErrInvalidEntryID
	}

	normIn, issues := validatePatchInput(input)
	if len(issues) > 0 {
		return Overlay{}, &ValidationError{Issues: issues}
	}

	var result Overlay
	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		entry, err := q.GetLexiconEntryByPublicID(ctx, entryPublicID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrEntryNotFound
			}
			return fmt.Errorf("overlays: lookup entry %q: %w", entryPublicID, err)
		}

		txIssues := make([]ValidationIssue, 0)
		if entry.Kind == string(EntryKindRadical) {
			if normIn.hasReadingMnemonic && normIn.readingMnemonic != "" {
				txIssues = append(txIssues, ValidationIssue{
					Field: "readingMnemonic",
					Code:  "overlay.reading_mnemonic.kanji_only",
				})
			}
			if normIn.hasHiddenReadings && len(normIn.hiddenReadings) > 0 {
				txIssues = append(txIssues, ValidationIssue{
					Field: "hiddenReadings",
					Code:  "overlay.hidden_readings.kanji_only",
				})
			}
		} else if normIn.hasHiddenReadings && len(normIn.hiddenReadings) > 0 {
			// Guardrail (#46): check canonical kanji_readings ONLY when HasHiddenReadings is true
			// so note/bookmark/mnemonic patches succeed even if a replace sync removed a reading.
			readingIssues, checkErr := validateHiddenReadingsExist(ctx, q, entry.ID, normIn.hiddenReadings)
			if checkErr != nil {
				return checkErr
			}
			txIssues = append(txIssues, readingIssues...)
		}
		if len(txIssues) > 0 {
			return &ValidationError{Issues: txIssues}
		}

		userID := actor.UserID.Int64()
		existing, err := q.GetOwnOverlayByEntryID(ctx, sqlcgen.GetOwnOverlayByEntryIDParams{
			UserID:  userID,
			EntryID: entry.ID,
		})
		existed := true
		if err != nil {
			if !errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("overlays: load existing overlay: %w", err)
			}
			existed = false
		}

		meaningMnemonic := existing.MeaningMnemonic
		if normIn.hasMeaningMnemonic {
			meaningMnemonic = normIn.meaningMnemonic
		}
		readingMnemonic := existing.ReadingMnemonic
		if normIn.hasReadingMnemonic {
			readingMnemonic = normIn.readingMnemonic
		}
		personalNote := existing.PersonalNote
		if normIn.hasPersonalNote {
			personalNote = normIn.personalNote
		}
		bookmarked := existing.Bookmarked != 0
		if normIn.hasBookmarked {
			bookmarked = normIn.bookmarked
		}

		synonyms, err := resolvePatchedSynonyms(ctx, q, userID, entry.ID, existed, normIn)
		if err != nil {
			return err
		}
		tags, err := resolvePatchedTags(ctx, q, userID, entry.ID, existed, normIn)
		if err != nil {
			return err
		}
		hiddenReadings, err := resolvePatchedHiddenReadings(ctx, q, userID, entry.ID, existed, normIn)
		if err != nil {
			return err
		}

		isEmpty := meaningMnemonic == "" &&
			readingMnemonic == "" &&
			personalNote == "" &&
			!bookmarked &&
			len(synonyms) == 0 &&
			len(tags) == 0 &&
			len(hiddenReadings) == 0

		if isEmpty {
			if existed {
				if _, delErr := q.DeleteOwnOverlay(ctx, sqlcgen.DeleteOwnOverlayParams{
					UserID:  userID,
					EntryID: entry.ID,
				}); delErr != nil {
					return fmt.Errorf("overlays: prune empty overlay: %w", delErr)
				}
			}
			result = emptyOverlay(entry.PublicID, EntryKind(entry.Kind))
			return nil
		}

		nowUnix := s.nowFn().Unix()
		upserted, err := q.UpsertOwnOverlay(ctx, sqlcgen.UpsertOwnOverlayParams{
			UserID:          userID,
			EntryID:         entry.ID,
			MeaningMnemonic: meaningMnemonic,
			ReadingMnemonic: readingMnemonic,
			PersonalNote:    personalNote,
			Bookmarked:      boolToInt64(bookmarked),
			CreatedAt:       nowUnix,
			UpdatedAt:       nowUnix,
		})
		if err != nil {
			return fmt.Errorf("overlays: upsert overlay: %w", err)
		}

		if normIn.hasCustomSynonyms {
			if _, delErr := q.DeleteOwnOverlaySynonyms(ctx, sqlcgen.DeleteOwnOverlaySynonymsParams{
				UserID:  userID,
				EntryID: entry.ID,
			}); delErr != nil {
				return fmt.Errorf("overlays: delete synonyms: %w", delErr)
			}
			for i, syn := range synonyms {
				if insErr := q.InsertOwnOverlaySynonym(ctx, sqlcgen.InsertOwnOverlaySynonymParams{
					UserID:      userID,
					EntryID:     entry.ID,
					Synonym:     syn.display,
					SynonymNorm: syn.norm,
					SortOrder:   int64(i),
					CreatedAt:   nowUnix,
				}); insErr != nil {
					return fmt.Errorf("overlays: insert synonym: %w", insErr)
				}
			}
		}

		if normIn.hasTags {
			if _, delErr := q.DeleteOwnOverlayTags(ctx, sqlcgen.DeleteOwnOverlayTagsParams{
				UserID:  userID,
				EntryID: entry.ID,
			}); delErr != nil {
				return fmt.Errorf("overlays: delete tags: %w", delErr)
			}
			for _, tag := range tags {
				if insErr := q.InsertOwnOverlayTag(ctx, sqlcgen.InsertOwnOverlayTagParams{
					UserID:    userID,
					EntryID:   entry.ID,
					Tag:       tag.display,
					TagNorm:   tag.norm,
					CreatedAt: nowUnix,
				}); insErr != nil {
					return fmt.Errorf("overlays: insert tag: %w", insErr)
				}
			}
		}

		if normIn.hasHiddenReadings {
			if _, delErr := q.DeleteOwnOverlayHiddenReadings(ctx, sqlcgen.DeleteOwnOverlayHiddenReadingsParams{
				UserID:  userID,
				EntryID: entry.ID,
			}); delErr != nil {
				return fmt.Errorf("overlays: delete hidden readings: %w", delErr)
			}
			for _, hr := range hiddenReadings {
				if insErr := q.InsertOwnOverlayHiddenReading(ctx, sqlcgen.InsertOwnOverlayHiddenReadingParams{
					UserID:      userID,
					EntryID:     entry.ID,
					ReadingType: string(hr.Type),
					Reading:     hr.Reading,
					Okurigana:   hr.Okurigana,
					CreatedAt:   nowUnix,
				}); insErr != nil {
					return fmt.Errorf("overlays: insert hidden reading: %w", insErr)
				}
			}
		}

		synDisplays := make([]string, 0, len(synonyms))
		for _, syn := range synonyms {
			synDisplays = append(synDisplays, syn.display)
		}
		tagDisplays := make([]string, 0, len(tags))
		for _, tag := range tags {
			tagDisplays = append(tagDisplays, tag.display)
		}
		createdAt := time.Unix(upserted.CreatedAt, 0).UTC()
		updatedAt := time.Unix(upserted.UpdatedAt, 0).UTC()

		result = Overlay{
			EntryID:         entry.PublicID,
			EntryKind:       EntryKind(entry.Kind),
			Exists:          true,
			MeaningMnemonic: upserted.MeaningMnemonic,
			ReadingMnemonic: upserted.ReadingMnemonic,
			PersonalNote:    upserted.PersonalNote,
			Bookmarked:      upserted.Bookmarked != 0,
			Synonyms:        synDisplays,
			Tags:            tagDisplays,
			HiddenReadings:  hiddenReadings,
			CreatedAt:       &createdAt,
			UpdatedAt:       &updatedAt,
		}
		return nil
	})
	if err != nil {
		return Overlay{}, err
	}

	s.logger.DebugContext(ctx, "overlay persisted",
		slog.String("entry_id", result.EntryID),
		slog.String("entry_kind", string(result.EntryKind)),
		slog.Bool("exists", result.Exists),
		slog.Bool("bookmarked", result.Bookmarked),
		slog.Int("synonym_count", len(result.Synonyms)),
		slog.Int("tag_count", len(result.Tags)),
		slog.Int("hidden_reading_count", len(result.HiddenReadings)),
	)
	return result, nil
}

// Delete idempotently deletes the caller's private overlay for entryPublicID.
// Returns ErrEntryNotFound if entryPublicID does not exist in lexicon_entries.
func (s *Service) Delete(ctx context.Context, actor authz.Principal, entryPublicID string) error {
	if err := authz.CanAccessOwnOverlays(actor); err != nil {
		return err
	}
	if !publicid.IsValid(entryPublicID) {
		return ErrInvalidEntryID
	}

	return s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		entry, err := q.GetLexiconEntryByPublicID(ctx, entryPublicID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrEntryNotFound
			}
			return fmt.Errorf("overlays: lookup entry %q: %w", entryPublicID, err)
		}
		if _, err := q.DeleteOwnOverlay(ctx, sqlcgen.DeleteOwnOverlayParams{
			UserID:  actor.UserID.Int64(),
			EntryID: entry.ID,
		}); err != nil {
			return fmt.Errorf("overlays: delete own overlay: %w", err)
		}
		return nil
	})
}

// List returns a filtered, sorted, cursor-paginated list of the caller's private overlays
// paired with concise canonical lexicon entry previews.
func (s *Service) List(ctx context.Context, actor authz.Principal, filter ListFilter) (ListResult, error) {
	if err := authz.CanAccessOwnOverlays(actor); err != nil {
		return ListResult{}, err
	}

	normFilter, issues := validateListFilter(filter)
	if len(issues) > 0 {
		return ListResult{}, &ValidationError{Issues: issues}
	}

	var cursorPublicID sql.NullString
	var cursorUpdatedAt sql.NullInt64
	if normFilter.cursor != "" {
		pubID, updatedAt, err := decodeCursor(normFilter.cursor, normFilter.sort)
		if err != nil {
			return ListResult{}, err
		}
		cursorPublicID = sql.NullString{String: pubID, Valid: true}
		cursorUpdatedAt = sql.NullInt64{Int64: updatedAt, Valid: true}
	}

	userID := actor.UserID.Int64()
	rq := s.db.ReadQueries()

	total, err := rq.CountOwnOverlays(ctx, sqlcgen.CountOwnOverlaysParams{
		UserID:     userID,
		Kind:       normFilter.kind,
		Bookmarked: normFilter.bookmarked,
		TagNorm:    normFilter.tagNorm,
		Q:          normFilter.query,
	})
	if err != nil {
		return ListResult{}, fmt.Errorf("overlays: count own overlays: %w", err)
	}
	if total == 0 {
		return ListResult{
			Items: make([]OverlayListItem, 0),
			Total: 0,
		}, nil
	}

	rows, err := rq.ListOwnOverlays(ctx, sqlcgen.ListOwnOverlaysParams{
		UserID:          userID,
		Kind:            normFilter.kind,
		Bookmarked:      normFilter.bookmarked,
		TagNorm:         normFilter.tagNorm,
		Q:               normFilter.query,
		CursorPublicID:  cursorPublicID,
		CursorUpdatedAt: cursorUpdatedAt,
		Limit:           int64(normFilter.limit + 1),
		SortBy:          string(normFilter.sort),
	})
	if err != nil {
		return ListResult{}, fmt.Errorf("overlays: list own overlays: %w", err)
	}

	hasMore := len(rows) > normFilter.limit
	if hasMore {
		rows = rows[:normFilter.limit]
	}
	if len(rows) == 0 {
		return ListResult{
			Items: make([]OverlayListItem, 0),
			Total: int(total),
		}, nil
	}

	entryIDs := make([]int64, len(rows))
	for i, row := range rows {
		entryIDs[i] = row.EntryID
	}

	summaryRows, err := rq.ListLexiconEntrySummariesByIDs(ctx, entryIDs)
	if err != nil {
		return ListResult{}, fmt.Errorf("overlays: batch list entry summaries: %w", err)
	}
	synRows, err := rq.ListOwnOverlaySynonymsByEntryIDs(ctx, sqlcgen.ListOwnOverlaySynonymsByEntryIDsParams{
		UserID:   userID,
		EntryIds: entryIDs,
	})
	if err != nil {
		return ListResult{}, fmt.Errorf("overlays: batch list synonyms: %w", err)
	}
	tagRows, err := rq.ListOwnOverlayTagsByEntryIDs(ctx, sqlcgen.ListOwnOverlayTagsByEntryIDsParams{
		UserID:   userID,
		EntryIds: entryIDs,
	})
	if err != nil {
		return ListResult{}, fmt.Errorf("overlays: batch list tags: %w", err)
	}
	hiddenRows, err := rq.ListOwnOverlayHiddenReadingsByEntryIDs(ctx, sqlcgen.ListOwnOverlayHiddenReadingsByEntryIDsParams{
		UserID:   userID,
		EntryIds: entryIDs,
	})
	if err != nil {
		return ListResult{}, fmt.Errorf("overlays: batch list hidden readings: %w", err)
	}

	summariesByID := make(map[int64]EntrySummary, len(summaryRows))
	for _, sr := range summaryRows {
		summariesByID[sr.ID] = entrySummaryFromRow(sr, normFilter.locale)
	}
	synsByID := make(map[int64][]string, len(rows))
	for _, sr := range synRows {
		synsByID[sr.EntryID] = append(synsByID[sr.EntryID], sr.Synonym)
	}
	tagsByID := make(map[int64][]string, len(rows))
	for _, tr := range tagRows {
		tagsByID[tr.EntryID] = append(tagsByID[tr.EntryID], tr.Tag)
	}
	hiddenByID := make(map[int64][]HiddenReading, len(rows))
	for _, hr := range hiddenRows {
		hiddenByID[hr.EntryID] = append(hiddenByID[hr.EntryID], HiddenReading{
			Type:      ReadingType(hr.ReadingType),
			Reading:   hr.Reading,
			Okurigana: hr.Okurigana,
		})
	}

	items := make([]OverlayListItem, 0, len(rows))
	for _, row := range rows {
		summary, ok := summariesByID[row.EntryID]
		if !ok {
			summary = EntrySummary{
				EntryID: row.EntryPublicID,
				Kind:    EntryKind(row.EntryKind),
			}
		}
		syns := synsByID[row.EntryID]
		if syns == nil {
			syns = make([]string, 0)
		}
		tags := tagsByID[row.EntryID]
		if tags == nil {
			tags = make([]string, 0)
		}
		hidden := hiddenByID[row.EntryID]
		if hidden == nil {
			hidden = make([]HiddenReading, 0)
		}

		items = append(items, OverlayListItem{
			Entry:           summary,
			MeaningMnemonic: row.MeaningMnemonic,
			ReadingMnemonic: row.ReadingMnemonic,
			PersonalNote:    row.PersonalNote,
			Bookmarked:      row.Bookmarked != 0,
			Synonyms:        syns,
			Tags:            tags,
			HiddenReadings:  hidden,
			CreatedAt:       time.Unix(row.CreatedAt, 0).UTC(),
			UpdatedAt:       time.Unix(row.UpdatedAt, 0).UTC(),
		})
	}

	var nextCursor string
	if hasMore {
		nextCursor = encodeCursor(normFilter.sort, rows[len(rows)-1])
	}

	return ListResult{
		Items:      items,
		Total:      int(total),
		NextCursor: nextCursor,
	}, nil
}

// ListTags returns the caller's distinct personal tags and entry counts,
// ordered by count descending then normalized tag ascending.
func (s *Service) ListTags(ctx context.Context, actor authz.Principal) ([]TagCount, error) {
	if err := authz.CanAccessOwnOverlays(actor); err != nil {
		return nil, err
	}
	rows, err := s.db.ReadQueries().ListOwnOverlayTagCounts(ctx, actor.UserID.Int64())
	if err != nil {
		return nil, fmt.Errorf("overlays: list own tag counts: %w", err)
	}
	out := make([]TagCount, 0, len(rows))
	for _, row := range rows {
		out = append(out, TagCount{
			Tag:   row.Tag,
			Count: int(row.EntryCount),
		})
	}
	return out, nil
}

// LookupBadges returns lightweight overlay badge summaries for the requested
// canonical entry public IDs that currently have an overlay for the caller.
func (s *Service) LookupBadges(ctx context.Context, actor authz.Principal, entryPublicIDs []string) ([]OverlayBadge, error) {
	if err := authz.CanAccessOwnOverlays(actor); err != nil {
		return nil, err
	}
	if len(entryPublicIDs) == 0 {
		return nil, &ValidationError{
			Issues: []ValidationIssue{{
				Field: "entryIds",
				Code:  "overlay.lookup.empty",
			}},
		}
	}

	issues := make([]ValidationIssue, 0)
	seen := make(map[string]struct{}, len(entryPublicIDs))
	deduped := make([]string, 0, len(entryPublicIDs))
	for i, rawID := range entryPublicIDs {
		id := strings.TrimSpace(rawID)
		if !publicid.IsValid(id) {
			issues = append(issues, ValidationIssue{
				Field: fmt.Sprintf("entryIds[%d]", i),
				Code:  "overlay.invalid_entry_id",
			})
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		deduped = append(deduped, id)
	}
	if len(deduped) > MaxLookupEntryIDs {
		issues = append(issues, ValidationIssue{
			Field:  "entryIds",
			Code:   "overlay.lookup.too_many",
			Params: map[string]any{"max": MaxLookupEntryIDs},
		})
	}
	if len(issues) > 0 {
		return nil, &ValidationError{Issues: issues}
	}

	rq := s.db.ReadQueries()
	entries, err := rq.ListLexiconEntriesByPublicIDs(ctx, deduped)
	if err != nil {
		return nil, fmt.Errorf("overlays: lookup entries by public ids: %w", err)
	}
	if len(entries) == 0 {
		return make([]OverlayBadge, 0), nil
	}

	internalIDs := make([]int64, len(entries))
	for i, e := range entries {
		internalIDs[i] = e.ID
	}

	userID := actor.UserID.Int64()
	badgeRows, err := rq.LookupOwnOverlayBadgesByEntryIDs(ctx, sqlcgen.LookupOwnOverlayBadgesByEntryIDsParams{
		UserID:   userID,
		EntryIds: internalIDs,
	})
	if err != nil {
		return nil, fmt.Errorf("overlays: lookup own overlay badges: %w", err)
	}
	if len(badgeRows) == 0 {
		return make([]OverlayBadge, 0), nil
	}

	badgeEntryIDs := make([]int64, len(badgeRows))
	for i, br := range badgeRows {
		badgeEntryIDs[i] = br.EntryID
	}
	tagRows, err := rq.ListOwnOverlayTagsByEntryIDs(ctx, sqlcgen.ListOwnOverlayTagsByEntryIDsParams{
		UserID:   userID,
		EntryIds: badgeEntryIDs,
	})
	if err != nil {
		return nil, fmt.Errorf("overlays: batch list badge tags: %w", err)
	}
	tagsByID := make(map[int64][]string, len(badgeRows))
	for _, tr := range tagRows {
		tagsByID[tr.EntryID] = append(tagsByID[tr.EntryID], tr.Tag)
	}

	out := make([]OverlayBadge, 0, len(badgeRows))
	for _, br := range badgeRows {
		tags := tagsByID[br.EntryID]
		if tags == nil {
			tags = make([]string, 0)
		}
		out = append(out, OverlayBadge{
			EntryID:            br.EntryPublicID,
			Bookmarked:         br.Bookmarked != 0,
			HasNote:            br.HasNote != 0,
			HasMnemonic:        br.HasMnemonic != 0,
			SynonymCount:       int(br.SynonymCount),
			HiddenReadingCount: int(br.HiddenReadingCount),
			Tags:               tags,
		})
	}
	return out, nil
}

// --- Validation & Normalization Helpers ---

type normalizedToken struct {
	display string
	norm    string
}

type normalizedHiddenReading struct {
	value      HiddenReading
	firstIndex int
}

type normalizedPatchInput struct {
	hasMeaningMnemonic bool
	meaningMnemonic    string
	hasReadingMnemonic bool
	readingMnemonic    string
	hasPersonalNote    bool
	personalNote       string
	hasBookmarked      bool
	bookmarked         bool
	hasCustomSynonyms  bool
	synonyms           []normalizedToken
	hasTags            bool
	tags               []normalizedToken
	hasHiddenReadings  bool
	hiddenReadings     []normalizedHiddenReading
}

func validatePatchInput(in PatchInput) (normalizedPatchInput, []ValidationIssue) {
	out := normalizedPatchInput{
		hasMeaningMnemonic: in.HasMeaningMnemonic,
		hasReadingMnemonic: in.HasReadingMnemonic,
		hasPersonalNote:    in.HasPersonalNote,
		hasBookmarked:      in.HasBookmarked,
		bookmarked:         in.Bookmarked,
		hasCustomSynonyms:  in.HasCustomSynonyms,
		hasTags:            in.HasTags,
		hasHiddenReadings:  in.HasHiddenReadings,
	}
	var issues []ValidationIssue

	if in.HasMeaningMnemonic {
		clean, iss := validateMultilineText(in.MeaningMnemonic, "meaningMnemonic", "overlay.meaning_mnemonic.too_long", MaxMeaningMnemonicRunes)
		if iss != nil {
			issues = append(issues, *iss)
		} else {
			out.meaningMnemonic = clean
		}
	}
	if in.HasReadingMnemonic {
		clean, iss := validateMultilineText(in.ReadingMnemonic, "readingMnemonic", "overlay.reading_mnemonic.too_long", MaxReadingMnemonicRunes)
		if iss != nil {
			issues = append(issues, *iss)
		} else {
			out.readingMnemonic = clean
		}
	}
	if in.HasPersonalNote {
		clean, iss := validateMultilineText(in.PersonalNote, "personalNote", "overlay.personal_note.too_long", MaxPersonalNoteRunes)
		if iss != nil {
			issues = append(issues, *iss)
		} else {
			out.personalNote = clean
		}
	}
	if in.HasCustomSynonyms {
		syns, synIssues := validateTokenList(in.CustomSynonyms, tokenListSpec{
			listField:   "synonyms",
			maxItems:    MaxSynonyms,
			maxRunes:    MaxSynonymRunes,
			tooManyCode: "overlay.synonyms.too_many",
			emptyCode:   "overlay.synonym.empty",
			tooLongCode: "overlay.synonym.too_long",
		})
		issues = append(issues, synIssues...)
		out.synonyms = syns
	}
	if in.HasTags {
		tags, tagIssues := validateTokenList(in.Tags, tokenListSpec{
			listField:   "tags",
			maxItems:    MaxTags,
			maxRunes:    MaxTagRunes,
			tooManyCode: "overlay.tags.too_many",
			emptyCode:   "overlay.tag.empty",
			tooLongCode: "overlay.tag.too_long",
		})
		issues = append(issues, tagIssues...)
		slices.SortFunc(tags, func(a, b normalizedToken) int {
			return cmp.Compare(a.norm, b.norm)
		})
		out.tags = tags
	}
	if in.HasHiddenReadings {
		hidden, hrIssues := validateHiddenReadings(in.HiddenReadings)
		issues = append(issues, hrIssues...)
		slices.SortFunc(hidden, func(a, b normalizedHiddenReading) int {
			if c := cmp.Compare(a.value.Type, b.value.Type); c != 0 {
				return c
			}
			if c := cmp.Compare(a.value.Reading, b.value.Reading); c != 0 {
				return c
			}
			return cmp.Compare(a.value.Okurigana, b.value.Okurigana)
		})
		out.hiddenReadings = hidden
	}

	return out, issues
}

type tokenListSpec struct {
	listField   string
	maxItems    int
	maxRunes    int
	tooManyCode string
	emptyCode   string
	tooLongCode string
}

func validateTokenList(raw []string, spec tokenListSpec) ([]normalizedToken, []ValidationIssue) {
	seen := make(map[string]struct{}, len(raw))
	out := make([]normalizedToken, 0, min(len(raw), spec.maxItems))
	var issues []ValidationIssue

	for i, item := range raw {
		field := fmt.Sprintf("%s[%d]", spec.listField, i)
		display, normVal, iss := validateNormalizedToken(item, field, spec.maxRunes, spec.emptyCode, spec.tooLongCode)
		if iss != nil {
			issues = append(issues, *iss)
			continue
		}
		if _, dup := seen[normVal]; dup {
			continue
		}
		seen[normVal] = struct{}{}
		out = append(out, normalizedToken{display: display, norm: normVal})
	}
	if len(out) > spec.maxItems {
		issues = append(issues, ValidationIssue{
			Field:  spec.listField,
			Code:   spec.tooManyCode,
			Params: map[string]any{"max": spec.maxItems},
		})
	}
	return out, issues
}

func validateNormalizedToken(raw, field string, maxRunes int, emptyCode, tooLongCode string) (string, string, *ValidationIssue) {
	display, iss := validateSingleLineText(raw, field)
	if iss != nil {
		return "", "", iss
	}
	if display == "" {
		return "", "", &ValidationIssue{
			Field: field,
			Code:  emptyCode,
		}
	}
	if utf8.RuneCountInString(display) > maxRunes {
		return "", "", &ValidationIssue{
			Field:  field,
			Code:   tooLongCode,
			Params: map[string]any{"max": maxRunes},
		}
	}
	// Re-apply NFC and re-check rune length after ToLower so Unicode case-expansion
	// returns a clean 422 rather than violating SQLite's CHECK constraint.
	normVal := norm.NFC.String(strings.ToLower(display))
	if normVal == "" {
		return "", "", &ValidationIssue{
			Field: field,
			Code:  emptyCode,
		}
	}
	if utf8.RuneCountInString(normVal) > maxRunes {
		return "", "", &ValidationIssue{
			Field:  field,
			Code:   tooLongCode,
			Params: map[string]any{"max": maxRunes},
		}
	}
	return display, normVal, nil
}

func validateHiddenReadings(raw []HiddenReading) ([]normalizedHiddenReading, []ValidationIssue) {
	type key struct {
		readingType ReadingType
		reading     string
		okurigana   string
	}

	seen := make(map[key]struct{}, len(raw))
	out := make([]normalizedHiddenReading, 0, min(len(raw), MaxHiddenReadings))
	var issues []ValidationIssue

	for i, item := range raw {
		validRow := true
		if !item.Type.IsValid() {
			issues = append(issues, ValidationIssue{
				Field: fmt.Sprintf("hiddenReadings[%d].type", i),
				Code:  "overlay.hidden_reading.invalid_type",
			})
			validRow = false
		}

		reading, rIss := validateSingleLineText(item.Reading, fmt.Sprintf("hiddenReadings[%d].reading", i))
		switch {
		case rIss != nil:
			issues = append(issues, *rIss)
			validRow = false
		case reading == "":
			issues = append(issues, ValidationIssue{
				Field: fmt.Sprintf("hiddenReadings[%d].reading", i),
				Code:  "overlay.hidden_reading.reading_required",
			})
			validRow = false
		case utf8.RuneCountInString(reading) > MaxReadingRunes:
			issues = append(issues, ValidationIssue{
				Field:  fmt.Sprintf("hiddenReadings[%d].reading", i),
				Code:   "overlay.hidden_reading.reading_too_long",
				Params: map[string]any{"max": MaxReadingRunes},
			})
			validRow = false
		}

		okurigana, oIss := validateSingleLineText(item.Okurigana, fmt.Sprintf("hiddenReadings[%d].okurigana", i))
		if oIss != nil {
			issues = append(issues, *oIss)
			validRow = false
		} else if utf8.RuneCountInString(okurigana) > MaxOkuriganaRunes {
			issues = append(issues, ValidationIssue{
				Field:  fmt.Sprintf("hiddenReadings[%d].okurigana", i),
				Code:   "overlay.hidden_reading.okurigana_too_long",
				Params: map[string]any{"max": MaxOkuriganaRunes},
			})
			validRow = false
		}

		if !validRow {
			continue
		}

		k := key{readingType: item.Type, reading: reading, okurigana: okurigana}
		if _, dup := seen[k]; dup {
			continue
		}
		seen[k] = struct{}{}
		out = append(out, normalizedHiddenReading{
			value: HiddenReading{
				Type:      item.Type,
				Reading:   reading,
				Okurigana: okurigana,
			},
			firstIndex: i,
		})
	}

	if len(out) > MaxHiddenReadings {
		issues = append(issues, ValidationIssue{
			Field:  "hiddenReadings",
			Code:   "overlay.hidden_readings.too_many",
			Params: map[string]any{"max": MaxHiddenReadings},
		})
	}

	return out, issues
}

func validateHiddenReadingsExist(
	ctx context.Context,
	q *sqlcgen.Queries,
	kanjiID int64,
	hidden []normalizedHiddenReading,
) ([]ValidationIssue, error) {
	canonical, err := q.ListKanjiReadings(ctx, kanjiID)
	if err != nil {
		return nil, fmt.Errorf("overlays: list canonical kanji readings: %w", err)
	}

	type readingKey struct {
		readingType string
		reading     string
		okurigana   string
	}
	known := make(map[readingKey]struct{}, len(canonical))
	for _, r := range canonical {
		known[readingKey{
			readingType: r.ReadingType,
			reading:     r.Reading,
			okurigana:   r.Okurigana,
		}] = struct{}{}
	}

	var issues []ValidationIssue
	for _, hr := range hidden {
		k := readingKey{
			readingType: string(hr.value.Type),
			reading:     hr.value.Reading,
			okurigana:   hr.value.Okurigana,
		}
		if _, ok := known[k]; !ok {
			issues = append(issues, ValidationIssue{
				Field: fmt.Sprintf("hiddenReadings[%d]", hr.firstIndex),
				Code:  "overlay.hidden_reading.not_found",
			})
		}
	}
	return issues, nil
}

func resolvePatchedSynonyms(
	ctx context.Context,
	q *sqlcgen.Queries,
	userID int64,
	entryID int64,
	existed bool,
	normIn normalizedPatchInput,
) ([]normalizedToken, error) {
	if normIn.hasCustomSynonyms {
		return normIn.synonyms, nil
	}
	if !existed {
		return nil, nil
	}
	rows, err := q.ListOwnOverlaySynonyms(ctx, sqlcgen.ListOwnOverlaySynonymsParams{
		UserID:  userID,
		EntryID: entryID,
	})
	if err != nil {
		return nil, fmt.Errorf("overlays: load existing synonyms: %w", err)
	}
	out := make([]normalizedToken, 0, len(rows))
	for _, r := range rows {
		out = append(out, normalizedToken{display: r.Synonym, norm: r.SynonymNorm})
	}
	return out, nil
}

func resolvePatchedTags(
	ctx context.Context,
	q *sqlcgen.Queries,
	userID int64,
	entryID int64,
	existed bool,
	normIn normalizedPatchInput,
) ([]normalizedToken, error) {
	if normIn.hasTags {
		return normIn.tags, nil
	}
	if !existed {
		return nil, nil
	}
	rows, err := q.ListOwnOverlayTags(ctx, sqlcgen.ListOwnOverlayTagsParams{
		UserID:  userID,
		EntryID: entryID,
	})
	if err != nil {
		return nil, fmt.Errorf("overlays: load existing tags: %w", err)
	}
	out := make([]normalizedToken, 0, len(rows))
	for _, r := range rows {
		out = append(out, normalizedToken{display: r.Tag, norm: r.TagNorm})
	}
	return out, nil
}

func resolvePatchedHiddenReadings(
	ctx context.Context,
	q *sqlcgen.Queries,
	userID int64,
	entryID int64,
	existed bool,
	normIn normalizedPatchInput,
) ([]HiddenReading, error) {
	if normIn.hasHiddenReadings {
		out := make([]HiddenReading, 0, len(normIn.hiddenReadings))
		for _, hr := range normIn.hiddenReadings {
			out = append(out, hr.value)
		}
		return out, nil
	}
	if !existed {
		return nil, nil
	}
	rows, err := q.ListOwnOverlayHiddenReadings(ctx, sqlcgen.ListOwnOverlayHiddenReadingsParams{
		UserID:  userID,
		EntryID: entryID,
	})
	if err != nil {
		return nil, fmt.Errorf("overlays: load existing hidden readings: %w", err)
	}
	out := make([]HiddenReading, 0, len(rows))
	for _, r := range rows {
		out = append(out, HiddenReading{
			Type:      ReadingType(r.ReadingType),
			Reading:   r.Reading,
			Okurigana: r.Okurigana,
		})
	}
	return out, nil
}

type normalizedListFilter struct {
	locale     string
	kind       sql.NullString
	bookmarked sql.NullInt64
	tagNorm    sql.NullString
	query      sql.NullString
	sort       SortBy
	limit      int
	cursor     string
}

func validateListFilter(filter ListFilter) (normalizedListFilter, []ValidationIssue) {
	var issues []ValidationIssue

	locale := strings.TrimSpace(filter.Locale)
	if locale == "" {
		locale = DefaultLocale
	} else if !isSupportedLocale(locale) {
		issues = append(issues, ValidationIssue{
			Field: "locale",
			Code:  "overlay.locale.invalid",
		})
	}

	sort := filter.Sort
	if sort == "" {
		sort = SortByUpdatedDesc
	} else if !sort.IsValid() {
		issues = append(issues, ValidationIssue{
			Field: "sort",
			Code:  "overlay.sort.invalid",
		})
	}

	limit := filter.Limit
	if limit == 0 {
		limit = DefaultLimit
	} else if limit < MinLimit || limit > MaxLimit {
		issues = append(issues, ValidationIssue{
			Field:  "limit",
			Code:   "overlay.limit.out_of_range",
			Params: map[string]any{"min": MinLimit, "max": MaxLimit},
		})
	}

	var kind sql.NullString
	if filter.EntryKind != nil && *filter.EntryKind != "" {
		if !filter.EntryKind.IsValid() {
			issues = append(issues, ValidationIssue{
				Field: "kind",
				Code:  "overlay.kind.invalid",
			})
		} else {
			kind = sql.NullString{String: string(*filter.EntryKind), Valid: true}
		}
	}

	var bookmarked sql.NullInt64
	if filter.Bookmarked != nil {
		bookmarked = sql.NullInt64{Int64: boolToInt64(*filter.Bookmarked), Valid: true}
	}

	var tagNorm sql.NullString
	if strings.TrimSpace(filter.Tag) != "" {
		_, normTag, iss := validateNormalizedToken(filter.Tag, "tag", MaxTagRunes, "overlay.tag.empty", "overlay.tag.too_long")
		if iss != nil {
			issues = append(issues, *iss)
		} else {
			tagNorm = sql.NullString{String: normTag, Valid: true}
		}
	}

	var query sql.NullString
	if filter.Query != "" {
		cleanQ, iss := validateSingleLineText(filter.Query, "q")
		switch {
		case iss != nil:
			issues = append(issues, *iss)
		case utf8.RuneCountInString(cleanQ) > MaxQueryRunes:
			issues = append(issues, ValidationIssue{
				Field:  "q",
				Code:   "overlay.query.too_long",
				Params: map[string]any{"max": MaxQueryRunes},
			})
		case cleanQ != "":
			query = sql.NullString{String: cleanQ, Valid: true}
		}
	}

	return normalizedListFilter{
		locale:     locale,
		kind:       kind,
		bookmarked: bookmarked,
		tagNorm:    tagNorm,
		query:      query,
		sort:       sort,
		limit:      limit,
		cursor:     strings.TrimSpace(filter.Cursor),
	}, issues
}

func validateMultilineText(raw, field, tooLongCode string, maxRunes int) (string, *ValidationIssue) {
	if !utf8.ValidString(raw) {
		return "", &ValidationIssue{Field: field, Code: "overlay.text.invalid"}
	}
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	if hasUnsafeTextRunes(normalized, true) {
		return "", &ValidationIssue{Field: field, Code: "overlay.text.invalid"}
	}
	clean := norm.NFC.String(strings.TrimSpace(normalized))
	if utf8.RuneCountInString(clean) > maxRunes {
		return "", &ValidationIssue{
			Field:  field,
			Code:   tooLongCode,
			Params: map[string]any{"max": maxRunes},
		}
	}
	return clean, nil
}

func validateSingleLineText(raw, field string) (string, *ValidationIssue) {
	if !utf8.ValidString(raw) {
		return "", &ValidationIssue{Field: field, Code: "overlay.text.invalid"}
	}
	if hasUnsafeTextRunes(raw, false) {
		return "", &ValidationIssue{Field: field, Code: "overlay.text.invalid"}
	}
	clean := norm.NFC.String(strings.TrimSpace(raw))
	return clean, nil
}

func hasUnsafeTextRunes(s string, allowNewlineTab bool) bool {
	for _, r := range s {
		if isBidiFormatRune(r) {
			return true
		}
		if unicode.IsControl(r) {
			if allowNewlineTab && (r == '\n' || r == '\t') {
				continue
			}
			return true
		}
	}
	return false
}

func isBidiFormatRune(r rune) bool {
	return (r >= 0x202A && r <= 0x202E) ||
		(r >= 0x2066 && r <= 0x2069) ||
		r == 0x200E || r == 0x200F || r == 0x061C
}

func isSupportedLocale(locale string) bool {
	return locale == "en" || locale == "de"
}

// --- Cursor Encoding & Decoding ---

func encodeCursor(sortBy SortBy, row sqlcgen.ListOwnOverlaysRow) string {
	payload := fmt.Sprintf("%s|%s|%d|%s", cursorVersion, sortBy, row.UpdatedAt, row.EntryPublicID)
	return base64.RawURLEncoding.EncodeToString([]byte(payload))
}

func decodeCursor(raw string, expectedSort SortBy) (string, int64, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return "", 0, ErrInvalidCursor
	}
	parts := strings.Split(string(decoded), "|")
	if len(parts) != 4 || parts[0] != cursorVersion || parts[1] != string(expectedSort) {
		return "", 0, ErrInvalidCursor
	}
	updatedAt, parseErr := strconv.ParseInt(parts[2], 10, 64)
	if parseErr != nil || updatedAt < 0 {
		return "", 0, ErrInvalidCursor
	}
	pubID := parts[3]
	if !publicid.IsValid(pubID) {
		return "", 0, ErrInvalidCursor
	}
	return pubID, updatedAt, nil
}

// --- Domain Mapping Helpers ---

func emptyOverlay(entryPublicID string, kind EntryKind) Overlay {
	return Overlay{
		EntryID:        entryPublicID,
		EntryKind:      kind,
		Exists:         false,
		Synonyms:       make([]string, 0),
		Tags:           make([]string, 0),
		HiddenReadings: make([]HiddenReading, 0),
	}
}

func overlayFromRows(
	entry sqlcgen.LexiconEntry,
	row sqlcgen.UserOverlay,
	synRows []sqlcgen.UserOverlaySynonym,
	tagRows []sqlcgen.UserOverlayTag,
	hiddenRows []sqlcgen.UserOverlayHiddenReading,
) Overlay {
	syns := make([]string, 0, len(synRows))
	for _, sr := range synRows {
		syns = append(syns, sr.Synonym)
	}
	tags := make([]string, 0, len(tagRows))
	for _, tr := range tagRows {
		tags = append(tags, tr.Tag)
	}
	hidden := make([]HiddenReading, 0, len(hiddenRows))
	for _, hr := range hiddenRows {
		hidden = append(hidden, HiddenReading{
			Type:      ReadingType(hr.ReadingType),
			Reading:   hr.Reading,
			Okurigana: hr.Okurigana,
		})
	}
	createdAt := time.Unix(row.CreatedAt, 0).UTC()
	updatedAt := time.Unix(row.UpdatedAt, 0).UTC()

	return Overlay{
		EntryID:         entry.PublicID,
		EntryKind:       EntryKind(entry.Kind),
		Exists:          true,
		MeaningMnemonic: row.MeaningMnemonic,
		ReadingMnemonic: row.ReadingMnemonic,
		PersonalNote:    row.PersonalNote,
		Bookmarked:      row.Bookmarked != 0,
		Synonyms:        syns,
		Tags:            tags,
		HiddenReadings:  hidden,
		CreatedAt:       &createdAt,
		UpdatedAt:       &updatedAt,
	}
}

func entrySummaryFromRow(row sqlcgen.ListLexiconEntrySummariesByIDsRow, locale string) EntrySummary {
	kind := EntryKind(row.Kind)
	if kind == EntryKindRadical {
		fallback := row.RadicalSlug.String
		if fallback == "" {
			fallback = row.RadicalCharacter.String
		}
		if fallback == "" {
			fallback = row.RadicalJapaneseName.String
		}
		primary := resolvePairName(locale, row.RadicalNameDe, row.RadicalNameEn, "")
		displayName := resolvePairName(locale, row.RadicalNameDe, row.RadicalNameEn, fallback)
		return EntrySummary{
			EntryID:        row.PublicID,
			Kind:           kind,
			Character:      nullStringPtr(row.RadicalCharacter),
			Slug:           nullStringPtr(row.RadicalSlug),
			DisplayName:    displayName,
			PrimaryMeaning: primary,
			StrokeCount:    nullIntPtr(row.RadicalStrokeCount),
			KangxiNumber:   nullIntPtr(row.RadicalKangxiNumber),
			JapaneseName:   nullStringPtr(row.RadicalJapaneseName),
		}
	}

	deMeaning := sql.NullString{String: row.KanjiPrimaryMeaningDe, Valid: row.KanjiPrimaryMeaningDe != ""}
	enMeaning := sql.NullString{String: row.KanjiPrimaryMeaningEn, Valid: row.KanjiPrimaryMeaningEn != ""}
	primary := resolvePairName(locale, deMeaning, enMeaning, "")
	displayName := resolvePairName(locale, deMeaning, enMeaning, row.KanjiCharacter.String)
	return EntrySummary{
		EntryID:        row.PublicID,
		Kind:           kind,
		Character:      nullStringPtr(row.KanjiCharacter),
		DisplayName:    displayName,
		PrimaryMeaning: primary,
		StrokeCount:    nullIntPtr(row.KanjiStrokeCount),
		JLPTLevel:      nullIntPtr(row.KanjiJlptLevel),
		JoyoGrade:      nullIntPtr(row.KanjiJoyoGrade),
	}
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
