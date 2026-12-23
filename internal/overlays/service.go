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
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/internal/server"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

const cursorVersion = "v1"

// Service encapsulates private per-user overlay domain validation, canonical
// entry/reading/meaning verification, empty-row pruning, and SQLite persistence.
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

// GetUserContentOverlay implements cross-slice personal overlay reads for
// authenticated collection effective-overlay resolution. Returns (nil, nil)
// when no persisted overlay exists for entryPublicID.
func (s *Service) GetUserContentOverlay(ctx context.Context, actor authz.Principal, entryPublicID string) (*entryoverlay.ContentOverlay, error) {
	ov, err := s.Get(ctx, actor, entryPublicID)
	if err != nil {
		return nil, err
	}
	if !ov.Exists {
		return nil, nil
	}
	content := ov.Content
	return &content, nil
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
			return emptyOverlay(entry.PublicID, entryoverlay.EntryKind(entry.Kind)), nil
		}
		return Overlay{}, fmt.Errorf("overlays: get own overlay: %w", err)
	}

	return loadOverlayChildren(ctx, rq, userID, entry, row)
}

func loadOverlayChildren(
	ctx context.Context,
	q *sqlcgen.Queries,
	userID int64,
	entry sqlcgen.LexiconEntry,
	row sqlcgen.UserOverlay,
) (Overlay, error) {
	synRows, err := q.ListOwnOverlaySynonyms(ctx, sqlcgen.ListOwnOverlaySynonymsParams{
		UserID:  userID,
		EntryID: entry.ID,
	})
	if err != nil {
		return Overlay{}, fmt.Errorf("overlays: list synonyms: %w", err)
	}
	tagRows, err := q.ListOwnOverlayTags(ctx, sqlcgen.ListOwnOverlayTagsParams{
		UserID:  userID,
		EntryID: entry.ID,
	})
	if err != nil {
		return Overlay{}, fmt.Errorf("overlays: list tags: %w", err)
	}
	readingRuleRows, err := q.ListOwnOverlayReadingRules(ctx, sqlcgen.ListOwnOverlayReadingRulesParams{
		UserID:  userID,
		EntryID: entry.ID,
	})
	if err != nil {
		return Overlay{}, fmt.Errorf("overlays: list reading rules: %w", err)
	}
	customReadingRows, err := q.ListOwnOverlayCustomReadings(ctx, sqlcgen.ListOwnOverlayCustomReadingsParams{
		UserID:  userID,
		EntryID: entry.ID,
	})
	if err != nil {
		return Overlay{}, fmt.Errorf("overlays: list custom readings: %w", err)
	}
	meaningRuleRows, err := q.ListOwnOverlayMeaningRules(ctx, sqlcgen.ListOwnOverlayMeaningRulesParams{
		UserID:  userID,
		EntryID: entry.ID,
	})
	if err != nil {
		return Overlay{}, fmt.Errorf("overlays: list meaning rules: %w", err)
	}

	return overlayFromRows(entry, row, synRows, tagRows, readingRuleRows, customReadingRows, meaningRuleRows)
}

// Put performs an idempotent full replacement of the caller's overlay for entryPublicID.
// If all resulting fields are empty and bookmarked is false, any existing row is pruned.
func (s *Service) Put(ctx context.Context, actor authz.Principal, entryPublicID string, input PutInput) (Overlay, error) {
	return s.Patch(ctx, actor, entryPublicID, PatchInput{
		HasReadingSelectionMode: true,
		ReadingSelectionMode:    input.Content.ReadingSelectionMode,
		HasReadingRules:         true,
		ReadingRules:            input.Content.ReadingRules,
		HasCustomReadings:       true,
		CustomReadings:          input.Content.CustomReadings,
		HasMeaningSelectionMode: true,
		MeaningSelectionMode:    input.Content.MeaningSelectionMode,
		HasMeaningRules:         true,
		MeaningRules:            input.Content.MeaningRules,
		HasSynonyms:             true,
		Synonyms:                input.Content.Synonyms,
		HasMeaningMnemonic:      true,
		MeaningMnemonic:         input.Content.MeaningMnemonic,
		HasReadingMnemonic:      true,
		ReadingMnemonic:         input.Content.ReadingMnemonic,
		HasNote:                 true,
		Note:                    input.Content.Note,
		HasBookmarked:           true,
		Bookmarked:              input.Bookmarked,
		HasTags:                 true,
		Tags:                    input.Tags,
	})
}

// Patch partially updates the caller's private overlay for entryPublicID inside WriteTx.
// Canonical kanji_readings / meanings existence is checked ONLY when readingRules /
// meaningRules are explicitly provided so unrelated patches survive replace syncs.
// If the resulting overlay is completely empty, the overlay row is auto-pruned.
func (s *Service) Patch(ctx context.Context, actor authz.Principal, entryPublicID string, input PatchInput) (Overlay, error) {
	if err := authz.CanAccessOwnOverlays(actor); err != nil {
		return Overlay{}, err
	}
	if !publicid.IsValid(entryPublicID) {
		return Overlay{}, ErrInvalidEntryID
	}

	var preIssues []ValidationIssue
	var normTags []normalizedToken
	if input.HasTags {
		tags, tagIssues := validateTokenList(input.Tags, tokenListSpec{
			listField:   "tags",
			maxItems:    MaxTags,
			maxRunes:    MaxTagRunes,
			tooManyCode: "overlay.tags.too_many",
			emptyCode:   "overlay.tag.empty",
			tooLongCode: "overlay.tag.too_long",
		})
		preIssues = append(preIssues, tagIssues...)
		slices.SortFunc(tags, func(a, b normalizedToken) int {
			return cmp.Compare(a.norm, b.norm)
		})
		normTags = tags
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

		canonical, err := loadCanonicalEntry(ctx, q, entry)
		if err != nil {
			return err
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

		merged, existingTags, preservedReadingRules, preservedMeaningRules, err := buildMergedOverlay(
			ctx, q, userID, entry.ID, existed, existing, input,
		)
		if err != nil {
			return err
		}

		// Guardrail (#46): skip canonical existence validation for untouched rule sets
		// so note/bookmark/mnemonic patches succeed even if a replace sync removed rules.
		toValidate := merged
		if !input.HasReadingRules {
			toValidate.ReadingRules = nil
		}
		if !input.HasMeaningRules {
			toValidate.MeaningRules = nil
		}

		validated, valErr := entryoverlay.NormalizeAndValidate(toValidate, canonical)
		var issues []ValidationIssue
		if valErr != nil {
			if ve, ok := errors.AsType[*entryoverlay.ValidationError](valErr); ok {
				for _, iss := range ve.Issues {
					issues = append(issues, ValidationIssue(iss))
				}
			} else {
				return valErr
			}
		}
		issues = append(issues, preIssues...)
		if len(issues) > 0 {
			return &ValidationError{Issues: issues}
		}

		if !input.HasReadingRules {
			validated.ReadingRules = preservedReadingRules
		}
		if !input.HasMeaningRules {
			validated.MeaningRules = preservedMeaningRules
		}

		bookmarked := existing.Bookmarked != 0
		if input.HasBookmarked {
			bookmarked = input.Bookmarked
		}
		tags := existingTags
		if input.HasTags {
			tags = normTags
		}

		if validated.IsEmpty() && !bookmarked && len(tags) == 0 {
			if existed {
				if _, delErr := q.DeleteOwnOverlay(ctx, sqlcgen.DeleteOwnOverlayParams{
					UserID:  userID,
					EntryID: entry.ID,
				}); delErr != nil {
					return fmt.Errorf("overlays: prune empty overlay: %w", delErr)
				}
			}
			result = emptyOverlay(entry.PublicID, entryoverlay.EntryKind(entry.Kind))
			return nil
		}

		nowUnix := s.nowFn().Unix()
		upserted, err := q.UpsertOwnOverlay(ctx, sqlcgen.UpsertOwnOverlayParams{
			UserID:               userID,
			EntryID:              entry.ID,
			MeaningMnemonic:      validated.MeaningMnemonic.MarshalCanonical(),
			ReadingMnemonic:      validated.ReadingMnemonic.MarshalCanonical(),
			PersonalNote:         validated.Note.MarshalCanonical(),
			Bookmarked:           boolToInt64(bookmarked),
			ReadingSelectionMode: string(validated.ReadingSelectionMode),
			MeaningSelectionMode: string(validated.MeaningSelectionMode),
			CreatedAt:            nowUnix,
			UpdatedAt:            nowUnix,
		})
		if err != nil {
			return fmt.Errorf("overlays: upsert overlay: %w", err)
		}

		if input.HasSynonyms {
			if _, delErr := q.DeleteOwnOverlaySynonyms(ctx, sqlcgen.DeleteOwnOverlaySynonymsParams{
				UserID:  userID,
				EntryID: entry.ID,
			}); delErr != nil {
				return fmt.Errorf("overlays: delete synonyms: %w", delErr)
			}
			for i, syn := range validated.Synonyms {
				if insErr := q.InsertOwnOverlaySynonym(ctx, sqlcgen.InsertOwnOverlaySynonymParams{
					UserID:      userID,
					EntryID:     entry.ID,
					Synonym:     syn,
					SynonymNorm: entryoverlay.NormalizeKey(syn),
					SortOrder:   int64(i),
					CreatedAt:   nowUnix,
				}); insErr != nil {
					return fmt.Errorf("overlays: insert synonym: %w", insErr)
				}
			}
		}

		if input.HasTags {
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

		if input.HasReadingRules {
			if _, delErr := q.DeleteOwnOverlayReadingRules(ctx, sqlcgen.DeleteOwnOverlayReadingRulesParams{
				UserID:  userID,
				EntryID: entry.ID,
			}); delErr != nil {
				return fmt.Errorf("overlays: delete reading rules: %w", delErr)
			}
			for _, rr := range validated.ReadingRules {
				if insErr := q.InsertOwnOverlayReadingRule(ctx, sqlcgen.InsertOwnOverlayReadingRuleParams{
					UserID:      userID,
					EntryID:     entry.ID,
					ReadingType: string(rr.ReadingType),
					Reading:     rr.Reading,
					Okurigana:   rr.Okurigana,
					CreatedAt:   nowUnix,
				}); insErr != nil {
					return fmt.Errorf("overlays: insert reading rule: %w", insErr)
				}
			}
		}

		if input.HasCustomReadings {
			if _, delErr := q.DeleteOwnOverlayCustomReadings(ctx, sqlcgen.DeleteOwnOverlayCustomReadingsParams{
				UserID:  userID,
				EntryID: entry.ID,
			}); delErr != nil {
				return fmt.Errorf("overlays: delete custom readings: %w", delErr)
			}
			for _, cr := range validated.CustomReadings {
				if insErr := q.InsertOwnOverlayCustomReading(ctx, sqlcgen.InsertOwnOverlayCustomReadingParams{
					UserID:      userID,
					EntryID:     entry.ID,
					ReadingType: string(cr.ReadingType),
					Reading:     cr.Reading,
					Okurigana:   cr.Okurigana,
					IsPrimary:   boolToInt64(cr.IsPrimary),
					SortOrder:   int64(cr.SortOrder),
					CreatedAt:   nowUnix,
				}); insErr != nil {
					return fmt.Errorf("overlays: insert custom reading: %w", insErr)
				}
			}
		}

		if input.HasMeaningRules {
			if _, delErr := q.DeleteOwnOverlayMeaningRules(ctx, sqlcgen.DeleteOwnOverlayMeaningRulesParams{
				UserID:  userID,
				EntryID: entry.ID,
			}); delErr != nil {
				return fmt.Errorf("overlays: delete meaning rules: %w", delErr)
			}
			for _, mr := range validated.MeaningRules {
				if insErr := q.InsertOwnOverlayMeaningRule(ctx, sqlcgen.InsertOwnOverlayMeaningRuleParams{
					UserID:      userID,
					EntryID:     entry.ID,
					Locale:      mr.Locale,
					MeaningNorm: mr.MeaningNorm,
					CreatedAt:   nowUnix,
				}); insErr != nil {
					return fmt.Errorf("overlays: insert meaning rule: %w", insErr)
				}
			}
		}

		tagDisplays := make([]string, 0, len(tags))
		for _, tag := range tags {
			tagDisplays = append(tagDisplays, tag.display)
		}
		createdAt := time.Unix(upserted.CreatedAt, 0).UTC()
		updatedAt := time.Unix(upserted.UpdatedAt, 0).UTC()

		result = Overlay{
			EntryID:    entry.PublicID,
			EntryKind:  entryoverlay.EntryKind(entry.Kind),
			Exists:     true,
			Content:    validated,
			Bookmarked: upserted.Bookmarked != 0,
			Tags:       tagDisplays,
			CreatedAt:  &createdAt,
			UpdatedAt:  &updatedAt,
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
		slog.Int("synonym_count", len(result.Content.Synonyms)),
		slog.Int("tag_count", len(result.Tags)),
		slog.Int("reading_rule_count", len(result.Content.ReadingRules)),
		slog.Int("custom_reading_count", len(result.Content.CustomReadings)),
		slog.Int("meaning_rule_count", len(result.Content.MeaningRules)),
	)
	return result, nil
}

func loadCanonicalEntry(ctx context.Context, q *sqlcgen.Queries, entry sqlcgen.LexiconEntry) (entryoverlay.CanonicalEntry, error) {
	kind := entryoverlay.EntryKind(entry.Kind)
	switch kind {
	case entryoverlay.EntryKindRadical:
		trRows, err := q.ListRadicalTranslations(ctx, entry.ID)
		if err != nil {
			return entryoverlay.CanonicalEntry{}, fmt.Errorf("overlays: list radical translations: %w", err)
		}
		meanings := make([]entryoverlay.CanonicalMeaning, 0, len(trRows))
		for i, tr := range trRows {
			if tr.Name == "" {
				continue
			}
			meanings = append(meanings, entryoverlay.CanonicalMeaning{
				Locale:    tr.Locale,
				Meaning:   tr.Name,
				IsPrimary: true,
				SortOrder: i,
			})
		}
		return entryoverlay.CanonicalEntry{
			Kind:     kind,
			Meanings: meanings,
		}, nil

	case entryoverlay.EntryKindVocab:
		vRows, err := q.ListVocabByIDs(ctx, []int64{entry.ID})
		if err != nil {
			return entryoverlay.CanonicalEntry{}, fmt.Errorf("overlays: get vocab: %w", err)
		}
		if len(vRows) == 0 {
			return entryoverlay.CanonicalEntry{}, fmt.Errorf("overlays: vocab %d not found", entry.ID)
		}
		vRow := vRows[0]
		rRows, err := q.ListVocabReadingsByVocabIDs(ctx, []int64{entry.ID})
		if err != nil {
			return entryoverlay.CanonicalEntry{}, fmt.Errorf("overlays: list vocab readings: %w", err)
		}
		readings := make([]entryoverlay.CanonicalReading, 0, len(rRows))
		for _, r := range rRows {
			if r.IsSearchOnly != 0 {
				continue
			}
			if vRow.UsuallyKana == 0 && r.NoKanji != 0 {
				continue
			}
			readings = append(readings, entryoverlay.CanonicalReading{
				ReadingType: entryoverlay.ReadingTypeVocab,
				Reading:     r.Reading,
				Okurigana:   "",
				IsPrimary:   r.IsPrimary != 0,
				SortOrder:   int(r.SortOrder),
			})
		}
		gRows, err := q.ListVocabSenseGlossesByVocabIDs(ctx, []int64{entry.ID})
		if err != nil {
			return entryoverlay.CanonicalEntry{}, fmt.Errorf("overlays: list vocab glosses: %w", err)
		}
		minSenseByLoc := make(map[string]int64, 4)
		for _, g := range gRows {
			if cur, ok := minSenseByLoc[g.Locale]; !ok || g.SenseSortOrder < cur {
				minSenseByLoc[g.Locale] = g.SenseSortOrder
			}
		}
		meanings := make([]entryoverlay.CanonicalMeaning, 0, len(gRows))
		seenGloss := make(map[entryoverlay.MeaningRule]struct{}, len(gRows))
		for _, g := range gRows {
			key := entryoverlay.MeaningRule{Locale: g.Locale, MeaningNorm: entryoverlay.NormalizeKey(g.Gloss)}
			if key.MeaningNorm == "" {
				continue
			}
			if _, dup := seenGloss[key]; dup {
				continue
			}
			seenGloss[key] = struct{}{}
			meanings = append(meanings, entryoverlay.CanonicalMeaning{
				Locale:    g.Locale,
				Meaning:   g.Gloss,
				IsPrimary: g.SenseSortOrder == minSenseByLoc[g.Locale] && g.IsExpl == 0,
				SortOrder: len(meanings),
			})
		}
		return entryoverlay.CanonicalEntry{
			Kind:     kind,
			Readings: readings,
			Meanings: meanings,
		}, nil

	default:
		rRows, err := q.ListKanjiReadings(ctx, entry.ID)
		if err != nil {
			return entryoverlay.CanonicalEntry{}, fmt.Errorf("overlays: list kanji readings: %w", err)
		}
		readings := make([]entryoverlay.CanonicalReading, 0, len(rRows))
		for _, r := range rRows {
			readings = append(readings, entryoverlay.CanonicalReading{
				ReadingType: entryoverlay.ReadingType(r.ReadingType),
				Reading:     r.Reading,
				Okurigana:   r.Okurigana,
				IsPrimary:   r.IsPrimary != 0,
				IsJoyo:      r.IsJoyo != 0,
				SortOrder:   int(r.SortOrder),
			})
		}

		mRows, err := q.ListKanjiMeanings(ctx, entry.ID)
		if err != nil {
			return entryoverlay.CanonicalEntry{}, fmt.Errorf("overlays: list kanji meanings: %w", err)
		}
		meanings := make([]entryoverlay.CanonicalMeaning, 0, len(mRows))
		for _, m := range mRows {
			meanings = append(meanings, entryoverlay.CanonicalMeaning{
				Locale:    m.Locale,
				Meaning:   m.Meaning,
				IsPrimary: m.IsPrimary != 0,
				SortOrder: int(m.SortOrder),
			})
		}

		return entryoverlay.CanonicalEntry{
			Kind:     kind,
			Readings: readings,
			Meanings: meanings,
		}, nil
	}
}

func buildMergedOverlay(
	ctx context.Context,
	q *sqlcgen.Queries,
	userID int64,
	entryID int64,
	existed bool,
	existing sqlcgen.UserOverlay,
	input PatchInput,
) (
	merged entryoverlay.ContentOverlay,
	existingTags []normalizedToken,
	preservedReadingRules []entryoverlay.ReadingKey,
	preservedMeaningRules []entryoverlay.MeaningRule,
	err error,
) {
	merged = entryoverlay.ContentOverlay{
		ReadingSelectionMode: entryoverlay.SelectionAllExceptHidden,
		MeaningSelectionMode: entryoverlay.SelectionAllExceptHidden,
		ReadingRules:         make([]entryoverlay.ReadingKey, 0),
		CustomReadings:       make([]entryoverlay.CustomReading, 0),
		MeaningRules:         make([]entryoverlay.MeaningRule, 0),
		Synonyms:             make([]string, 0),
	}
	if existed {
		merged.ReadingSelectionMode = entryoverlay.SelectionMode(existing.ReadingSelectionMode)
		merged.MeaningSelectionMode = entryoverlay.SelectionMode(existing.MeaningSelectionMode)
		mm, parseErr := richtext.ParseStored(existing.MeaningMnemonic)
		if parseErr != nil {
			return entryoverlay.ContentOverlay{}, nil, nil, nil, fmt.Errorf("overlays: parse stored meaning_mnemonic: %w", parseErr)
		}
		rm, parseErr := richtext.ParseStored(existing.ReadingMnemonic)
		if parseErr != nil {
			return entryoverlay.ContentOverlay{}, nil, nil, nil, fmt.Errorf("overlays: parse stored reading_mnemonic: %w", parseErr)
		}
		note, parseErr := richtext.ParseStored(existing.PersonalNote)
		if parseErr != nil {
			return entryoverlay.ContentOverlay{}, nil, nil, nil, fmt.Errorf("overlays: parse stored personal_note: %w", parseErr)
		}
		merged.MeaningMnemonic = mm
		merged.ReadingMnemonic = rm
		merged.Note = note
	}

	if input.HasReadingSelectionMode {
		merged.ReadingSelectionMode = input.ReadingSelectionMode
	}
	if input.HasMeaningSelectionMode {
		merged.MeaningSelectionMode = input.MeaningSelectionMode
	}
	if input.HasMeaningMnemonic {
		merged.MeaningMnemonic = input.MeaningMnemonic
	}
	if input.HasReadingMnemonic {
		merged.ReadingMnemonic = input.ReadingMnemonic
	}
	if input.HasNote {
		merged.Note = input.Note
	}

	if input.HasSynonyms {
		merged.Synonyms = input.Synonyms
	} else if existed {
		synRows, sErr := q.ListOwnOverlaySynonyms(ctx, sqlcgen.ListOwnOverlaySynonymsParams{UserID: userID, EntryID: entryID})
		if sErr != nil {
			return entryoverlay.ContentOverlay{}, nil, nil, nil, fmt.Errorf("overlays: load existing synonyms: %w", sErr)
		}
		syns := make([]string, 0, len(synRows))
		for _, sr := range synRows {
			syns = append(syns, sr.Synonym)
		}
		merged.Synonyms = syns
	}

	if !input.HasTags && existed {
		tagRows, tErr := q.ListOwnOverlayTags(ctx, sqlcgen.ListOwnOverlayTagsParams{UserID: userID, EntryID: entryID})
		if tErr != nil {
			return entryoverlay.ContentOverlay{}, nil, nil, nil, fmt.Errorf("overlays: load existing tags: %w", tErr)
		}
		existingTags = make([]normalizedToken, 0, len(tagRows))
		for _, tr := range tagRows {
			existingTags = append(existingTags, normalizedToken{display: tr.Tag, norm: tr.TagNorm})
		}
	}

	switch {
	case input.HasReadingRules:
		merged.ReadingRules = input.ReadingRules
	case existed:
		rrRows, rrErr := q.ListOwnOverlayReadingRules(ctx, sqlcgen.ListOwnOverlayReadingRulesParams{UserID: userID, EntryID: entryID})
		if rrErr != nil {
			return entryoverlay.ContentOverlay{}, nil, nil, nil, fmt.Errorf("overlays: load existing reading rules: %w", rrErr)
		}
		preservedReadingRules = make([]entryoverlay.ReadingKey, 0, len(rrRows))
		for _, rr := range rrRows {
			preservedReadingRules = append(preservedReadingRules, entryoverlay.ReadingKey{
				ReadingType: entryoverlay.ReadingType(rr.ReadingType),
				Reading:     rr.Reading,
				Okurigana:   rr.Okurigana,
			})
		}
		merged.ReadingRules = preservedReadingRules
	default:
		preservedReadingRules = make([]entryoverlay.ReadingKey, 0)
	}

	if input.HasCustomReadings {
		merged.CustomReadings = input.CustomReadings
	} else if existed {
		crRows, crErr := q.ListOwnOverlayCustomReadings(ctx, sqlcgen.ListOwnOverlayCustomReadingsParams{UserID: userID, EntryID: entryID})
		if crErr != nil {
			return entryoverlay.ContentOverlay{}, nil, nil, nil, fmt.Errorf("overlays: load existing custom readings: %w", crErr)
		}
		crs := make([]entryoverlay.CustomReading, 0, len(crRows))
		for _, cr := range crRows {
			crs = append(crs, entryoverlay.CustomReading{
				ReadingType: entryoverlay.ReadingType(cr.ReadingType),
				Reading:     cr.Reading,
				Okurigana:   cr.Okurigana,
				IsPrimary:   cr.IsPrimary != 0,
				SortOrder:   int(cr.SortOrder),
			})
		}
		merged.CustomReadings = crs
	}

	switch {
	case input.HasMeaningRules:
		merged.MeaningRules = input.MeaningRules
	case existed:
		mrRows, mrErr := q.ListOwnOverlayMeaningRules(ctx, sqlcgen.ListOwnOverlayMeaningRulesParams{UserID: userID, EntryID: entryID})
		if mrErr != nil {
			return entryoverlay.ContentOverlay{}, nil, nil, nil, fmt.Errorf("overlays: load existing meaning rules: %w", mrErr)
		}
		preservedMeaningRules = make([]entryoverlay.MeaningRule, 0, len(mrRows))
		for _, mr := range mrRows {
			preservedMeaningRules = append(preservedMeaningRules, entryoverlay.MeaningRule{
				Locale:      mr.Locale,
				MeaningNorm: mr.MeaningNorm,
			})
		}
		merged.MeaningRules = preservedMeaningRules
	default:
		preservedMeaningRules = make([]entryoverlay.MeaningRule, 0)
	}

	return merged, existingTags, preservedReadingRules, preservedMeaningRules, nil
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
	readingRuleRows, err := rq.ListOwnOverlayReadingRulesByEntryIDs(ctx, sqlcgen.ListOwnOverlayReadingRulesByEntryIDsParams{
		UserID:   userID,
		EntryIds: entryIDs,
	})
	if err != nil {
		return ListResult{}, fmt.Errorf("overlays: batch list reading rules: %w", err)
	}
	customReadingRows, err := rq.ListOwnOverlayCustomReadingsByEntryIDs(ctx, sqlcgen.ListOwnOverlayCustomReadingsByEntryIDsParams{
		UserID:   userID,
		EntryIds: entryIDs,
	})
	if err != nil {
		return ListResult{}, fmt.Errorf("overlays: batch list custom readings: %w", err)
	}
	meaningRuleRows, err := rq.ListOwnOverlayMeaningRulesByEntryIDs(ctx, sqlcgen.ListOwnOverlayMeaningRulesByEntryIDsParams{
		UserID:   userID,
		EntryIds: entryIDs,
	})
	if err != nil {
		return ListResult{}, fmt.Errorf("overlays: batch list meaning rules: %w", err)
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
	rrByID := make(map[int64][]entryoverlay.ReadingKey, len(rows))
	for _, rr := range readingRuleRows {
		rrByID[rr.EntryID] = append(rrByID[rr.EntryID], entryoverlay.ReadingKey{
			ReadingType: entryoverlay.ReadingType(rr.ReadingType),
			Reading:     rr.Reading,
			Okurigana:   rr.Okurigana,
		})
	}
	crByID := make(map[int64][]entryoverlay.CustomReading, len(rows))
	for _, cr := range customReadingRows {
		crByID[cr.EntryID] = append(crByID[cr.EntryID], entryoverlay.CustomReading{
			ReadingType: entryoverlay.ReadingType(cr.ReadingType),
			Reading:     cr.Reading,
			Okurigana:   cr.Okurigana,
			IsPrimary:   cr.IsPrimary != 0,
			SortOrder:   int(cr.SortOrder),
		})
	}
	mrByID := make(map[int64][]entryoverlay.MeaningRule, len(rows))
	for _, mr := range meaningRuleRows {
		mrByID[mr.EntryID] = append(mrByID[mr.EntryID], entryoverlay.MeaningRule{
			Locale:      mr.Locale,
			MeaningNorm: mr.MeaningNorm,
		})
	}

	items := make([]OverlayListItem, 0, len(rows))
	for _, row := range rows {
		summary, ok := summariesByID[row.EntryID]
		if !ok {
			summary = EntrySummary{
				EntryID: row.EntryPublicID,
				Kind:    entryoverlay.EntryKind(row.EntryKind),
			}
		}
		syns := nonNilSlice(synsByID[row.EntryID])
		tags := nonNilSlice(tagsByID[row.EntryID])
		rrs := nonNilSlice(rrByID[row.EntryID])
		crs := nonNilSlice(crByID[row.EntryID])
		mrs := nonNilSlice(mrByID[row.EntryID])

		mm, parseErr := richtext.ParseStored(row.MeaningMnemonic)
		if parseErr != nil {
			return ListResult{}, fmt.Errorf("overlays: parse stored meaning_mnemonic: %w", parseErr)
		}
		rm, parseErr := richtext.ParseStored(row.ReadingMnemonic)
		if parseErr != nil {
			return ListResult{}, fmt.Errorf("overlays: parse stored reading_mnemonic: %w", parseErr)
		}
		note, parseErr := richtext.ParseStored(row.PersonalNote)
		if parseErr != nil {
			return ListResult{}, fmt.Errorf("overlays: parse stored personal_note: %w", parseErr)
		}

		items = append(items, OverlayListItem{
			Entry: summary,
			Content: entryoverlay.ContentOverlay{
				ReadingSelectionMode: entryoverlay.SelectionMode(row.ReadingSelectionMode),
				ReadingRules:         rrs,
				CustomReadings:       crs,
				MeaningSelectionMode: entryoverlay.SelectionMode(row.MeaningSelectionMode),
				MeaningRules:         mrs,
				Synonyms:             syns,
				MeaningMnemonic:      mm,
				ReadingMnemonic:      rm,
				Note:                 note,
			},
			Bookmarked: row.Bookmarked != 0,
			Tags:       tags,
			CreatedAt:  time.Unix(row.CreatedAt, 0).UTC(),
			UpdatedAt:  time.Unix(row.UpdatedAt, 0).UTC(),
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
		tags := nonNilSlice(tagsByID[br.EntryID])
		out = append(out, OverlayBadge{
			EntryID:              br.EntryPublicID,
			Bookmarked:           br.Bookmarked != 0,
			HasNote:              br.HasNote != 0,
			HasMnemonic:          br.HasMnemonic != 0,
			ReadingSelectionMode: entryoverlay.SelectionMode(br.ReadingSelectionMode),
			MeaningSelectionMode: entryoverlay.SelectionMode(br.MeaningSelectionMode),
			SynonymCount:         int(br.SynonymCount),
			ReadingRuleCount:     int(br.ReadingRuleCount),
			CustomReadingCount:   int(br.CustomReadingCount),
			MeaningRuleCount:     int(br.MeaningRuleCount),
			Tags:                 tags,
		})
	}
	return out, nil
}

// --- Validation & Normalization Helpers ---

type normalizedToken struct {
	display string
	norm    string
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
	normVal := entryoverlay.NormalizeKey(display)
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
		if !filter.EntryKind.Valid() {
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

func emptyOverlay(entryPublicID string, kind entryoverlay.EntryKind) Overlay {
	return Overlay{
		EntryID:   entryPublicID,
		EntryKind: kind,
		Exists:    false,
		Content: entryoverlay.ContentOverlay{
			ReadingSelectionMode: entryoverlay.SelectionAllExceptHidden,
			ReadingRules:         make([]entryoverlay.ReadingKey, 0),
			CustomReadings:       make([]entryoverlay.CustomReading, 0),
			MeaningSelectionMode: entryoverlay.SelectionAllExceptHidden,
			MeaningRules:         make([]entryoverlay.MeaningRule, 0),
			Synonyms:             make([]string, 0),
		},
		Tags: make([]string, 0),
	}
}

func overlayFromRows(
	entry sqlcgen.LexiconEntry,
	row sqlcgen.UserOverlay,
	synRows []sqlcgen.UserOverlaySynonym,
	tagRows []sqlcgen.UserOverlayTag,
	readingRuleRows []sqlcgen.UserOverlayReadingRule,
	customReadingRows []sqlcgen.UserOverlayCustomReading,
	meaningRuleRows []sqlcgen.UserOverlayMeaningRule,
) (Overlay, error) {
	mm, err := richtext.ParseStored(row.MeaningMnemonic)
	if err != nil {
		return Overlay{}, fmt.Errorf("overlays: parse stored meaning_mnemonic: %w", err)
	}
	rm, err := richtext.ParseStored(row.ReadingMnemonic)
	if err != nil {
		return Overlay{}, fmt.Errorf("overlays: parse stored reading_mnemonic: %w", err)
	}
	note, err := richtext.ParseStored(row.PersonalNote)
	if err != nil {
		return Overlay{}, fmt.Errorf("overlays: parse stored personal_note: %w", err)
	}

	syns := make([]string, 0, len(synRows))
	for _, sr := range synRows {
		syns = append(syns, sr.Synonym)
	}
	tags := make([]string, 0, len(tagRows))
	for _, tr := range tagRows {
		tags = append(tags, tr.Tag)
	}
	readingRules := make([]entryoverlay.ReadingKey, 0, len(readingRuleRows))
	for _, rr := range readingRuleRows {
		readingRules = append(readingRules, entryoverlay.ReadingKey{
			ReadingType: entryoverlay.ReadingType(rr.ReadingType),
			Reading:     rr.Reading,
			Okurigana:   rr.Okurigana,
		})
	}
	customReadings := make([]entryoverlay.CustomReading, 0, len(customReadingRows))
	for _, cr := range customReadingRows {
		customReadings = append(customReadings, entryoverlay.CustomReading{
			ReadingType: entryoverlay.ReadingType(cr.ReadingType),
			Reading:     cr.Reading,
			Okurigana:   cr.Okurigana,
			IsPrimary:   cr.IsPrimary != 0,
			SortOrder:   int(cr.SortOrder),
		})
	}
	meaningRules := make([]entryoverlay.MeaningRule, 0, len(meaningRuleRows))
	for _, mr := range meaningRuleRows {
		meaningRules = append(meaningRules, entryoverlay.MeaningRule{
			Locale:      mr.Locale,
			MeaningNorm: mr.MeaningNorm,
		})
	}

	createdAt := time.Unix(row.CreatedAt, 0).UTC()
	updatedAt := time.Unix(row.UpdatedAt, 0).UTC()

	return Overlay{
		EntryID:   entry.PublicID,
		EntryKind: entryoverlay.EntryKind(entry.Kind),
		Exists:    true,
		Content: entryoverlay.ContentOverlay{
			ReadingSelectionMode: entryoverlay.SelectionMode(row.ReadingSelectionMode),
			ReadingRules:         readingRules,
			CustomReadings:       customReadings,
			MeaningSelectionMode: entryoverlay.SelectionMode(row.MeaningSelectionMode),
			MeaningRules:         meaningRules,
			Synonyms:             syns,
			MeaningMnemonic:      mm,
			ReadingMnemonic:      rm,
			Note:                 note,
		},
		Bookmarked: row.Bookmarked != 0,
		Tags:       tags,
		CreatedAt:  &createdAt,
		UpdatedAt:  &updatedAt,
	}, nil
}

func entrySummaryFromRow(row sqlcgen.ListLexiconEntrySummariesByIDsRow, locale string) EntrySummary {
	kind := entryoverlay.EntryKind(row.Kind)
	switch kind {
	case entryoverlay.EntryKindRadical:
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

	case entryoverlay.EntryKindVocab:
		deGloss := sql.NullString{String: row.VocabPrimaryGlossDe, Valid: row.VocabPrimaryGlossDe != ""}
		enGloss := sql.NullString{String: row.VocabPrimaryGlossEn, Valid: row.VocabPrimaryGlossEn != ""}
		primary := resolvePairName(locale, deGloss, enGloss, "")
		displayForm := row.VocabDisplayForm.String
		return EntrySummary{
			EntryID:        row.PublicID,
			Kind:           kind,
			DisplayName:    displayForm,
			PrimaryMeaning: primary,
			JLPTLevel:      nullIntPtr(row.VocabJlptLevel),
			Vocab: &VocabSummary{
				DisplayForm:    displayForm,
				PrimaryReading: row.VocabPrimaryReading.String,
				IsCommon:       row.VocabIsCommon.Int64 != 0,
				UsuallyKana:    row.VocabUsuallyKana.Int64 != 0,
				FrequencyRank:  nullIntPtr(row.VocabFrequencyRank),
				JLPTLevel:      nullIntPtr(row.VocabJlptLevel),
			},
		}

	default:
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

func nonNilSlice[T any](s []T) []T {
	if s == nil {
		return make([]T, 0)
	}
	return s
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
