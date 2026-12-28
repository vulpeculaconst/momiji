package srs

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/internal/fsrs"
	"github.com/vulpeculaconst/momiji/internal/studycard"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
)

type cardListCursor struct {
	UpdatedAt int64  `json:"u"`
	PublicID  string `json:"p"`
}

func encodeCardCursor(updatedAt int64, publicID string) string {
	raw, err := json.Marshal(cardListCursor{
		UpdatedAt: updatedAt,
		PublicID:  publicID,
	})
	if err != nil {
		return ""
	}
	return base64.RawURLEncoding.EncodeToString(raw)
}

func decodeCardCursor(raw string) (cardListCursor, *ValidationIssue) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || len(trimmed) > MaxCardCursorLength {
		return cardListCursor{}, &ValidationIssue{
			Field: "cursor",
			Code:  "pagination.invalid_cursor",
		}
	}
	decoded, err := base64.RawURLEncoding.DecodeString(trimmed)
	if err != nil {
		return cardListCursor{}, &ValidationIssue{
			Field: "cursor",
			Code:  "pagination.invalid_cursor",
		}
	}
	var cur cardListCursor
	if err := decodeStrictJSON(decoded, &cur); err != nil {
		return cardListCursor{}, &ValidationIssue{
			Field: "cursor",
			Code:  "pagination.invalid_cursor",
		}
	}
	if cur.UpdatedAt < 0 || !publicid.IsValid(cur.PublicID) {
		return cardListCursor{}, &ValidationIssue{
			Field: "cursor",
			Code:  "pagination.invalid_cursor",
		}
	}
	return cur, nil
}

// ListCards returns a keyset-paginated slice of the caller's SRS cards ordered by
// (updated_at DESC, public_id ASC). Status filters match srs_cards.status
// (active | suspended | known | all); unlearned is rejected because the SQL query
// filters strictly on sc.status. Unauthorized private CollectionID filters return
// authz.ErrNotFound, and OriginCollectionTitle is redacted to nil when access to
// a card's origin deck has been revoked.
func (s *Service) ListCards(
	ctx context.Context,
	actor authz.Principal,
	input ListCardsInput,
) (ListCardsResult, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return ListCardsResult{}, err
	}

	var issues []ValidationIssue

	statusFilter := strings.TrimSpace(input.Status)
	switch statusFilter {
	case "", "all":
		statusFilter = ""
	case string(CardActive), string(CardSuspended), string(CardKnown):
	default:
		issues = append(issues, ValidationIssue{
			Field:  "status",
			Code:   "srs.card.invalid_status",
			Params: map[string]any{"value": input.Status},
		})
	}

	cardTypeFilter := strings.TrimSpace(input.CardType)
	if cardTypeFilter != "" && !studycard.CardType(cardTypeFilter).Valid() {
		issues = append(issues, ValidationIssue{
			Field:  "cardType",
			Code:   "srs.card.invalid_card_type",
			Params: map[string]any{"value": input.CardType},
		})
	}

	limit := input.Limit
	if limit == 0 {
		limit = DefaultCardListLimit
	} else if limit < 0 || limit > MaxCardListLimit {
		issues = append(issues, ValidationIssue{
			Field:  "limit",
			Code:   "srs.card.out_of_range",
			Params: map[string]any{"min": 1, "max": MaxCardListLimit},
		})
	}

	var (
		cursorUpdatedAt sql.NullInt64
		cursorPublicID  string
	)
	if input.Cursor != "" {
		cur, curIssue := decodeCardCursor(input.Cursor)
		if curIssue != nil {
			issues = append(issues, *curIssue)
		} else {
			cursorUpdatedAt = sql.NullInt64{Int64: cur.UpdatedAt, Valid: true}
			cursorPublicID = cur.PublicID
		}
	}

	entryPub := strings.TrimSpace(input.EntryID)
	if entryPub != "" && !publicid.IsValid(entryPub) {
		issues = append(issues, ValidationIssue{
			Field:  "entryId",
			Code:   "srs.card.invalid_entry_id",
			Params: map[string]any{"value": input.EntryID},
		})
	}

	if len(issues) > 0 {
		return ListCardsResult{}, newValidationError(issues...)
	}

	colPub := strings.TrimSpace(input.CollectionID)
	userID := actor.UserID.Int64()
	result := ListCardsResult{
		Items: make([]SRSCardSummary, 0),
	}

	err := s.db.ReadTx(ctx, func(q *sqlcgen.Queries) error {
		var entryIDFilter sql.NullInt64
		if entryPub != "" {
			lex, err := q.GetLexiconEntryByPublicID(ctx, entryPub)
			if err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					return nil
				}
				return fmt.Errorf("srs: get lexicon entry filter: %w", err)
			}
			entryIDFilter = sql.NullInt64{Int64: lex.ID, Valid: true}
		}

		var originColFilter sql.NullInt64
		if colPub != "" {
			if !publicid.IsValid(colPub) {
				return authz.ErrNotFound
			}
			colCtx, err := studycard.ResolveAccessibleCollection(ctx, q, actor, colPub)
			if err != nil {
				return err
			}
			originColFilter = sql.NullInt64{Int64: colCtx.TargetID, Valid: true}
		}

		total, err := q.CountOwnSRSCards(ctx, sqlcgen.CountOwnSRSCardsParams{
			UserID:             userID,
			Status:             statusFilter,
			EntryID:            entryIDFilter,
			CardType:           cardTypeFilter,
			OriginCollectionID: originColFilter,
		})
		if err != nil {
			return fmt.Errorf("srs: count srs cards: %w", err)
		}
		result.Total = int(total)
		if total == 0 {
			return nil
		}

		rows, err := q.ListOwnSRSCardsPage(ctx, sqlcgen.ListOwnSRSCardsPageParams{
			UserID:             userID,
			Status:             statusFilter,
			EntryID:            entryIDFilter,
			CardType:           cardTypeFilter,
			OriginCollectionID: originColFilter,
			CursorUpdatedAt:    cursorUpdatedAt,
			CursorPublicID:     cursorPublicID,
			Limit:              int64(limit + 1),
		})
		if err != nil {
			return fmt.Errorf("srs: list srs cards page: %w", err)
		}
		if len(rows) > limit {
			rows = rows[:limit]
			last := rows[limit-1]
			result.NextCursor = encodeCardCursor(last.UpdatedAt, last.PublicID)
		}
		if len(rows) == 0 {
			return nil
		}

		entryIDs := make([]int64, 0, len(rows))
		seenEntries := make(map[int64]struct{}, len(rows))
		for _, r := range rows {
			if _, dup := seenEntries[r.EntryID]; dup {
				continue
			}
			seenEntries[r.EntryID] = struct{}{}
			entryIDs = append(entryIDs, r.EntryID)
		}

		summaries := make(map[int64]sqlcgen.ListLexiconEntrySummariesByIDsRow, len(entryIDs))
		for chunk := range slices.Chunk(entryIDs, sqlBatchChunkSize) {
			part, err := q.ListLexiconEntrySummariesByIDs(ctx, chunk)
			if err != nil {
				return fmt.Errorf("srs: list entry summaries for card list: %w", err)
			}
			for _, sRow := range part {
				summaries[sRow.ID] = sRow
			}
		}

		colAccessCache := make(map[int64]bool)
		checkOriginVisible := func(colID int64) (bool, error) {
			if visible, cached := colAccessCache[colID]; cached {
				return visible, nil
			}
			visible, err := canViewCollectionByID(ctx, q, actor, colID)
			if err != nil {
				return false, err
			}
			colAccessCache[colID] = visible
			return visible, nil
		}

		items := make([]SRSCardSummary, 0, len(rows))
		for _, r := range rows {
			display := r.DisplayGlyph
			if display == "" && r.RadicalSlug != "" {
				display = r.RadicalSlug
			}
			var primaryMeaning string
			if sRow, ok := summaries[r.EntryID]; ok {
				if display == "" {
					display = summaryDisplayForm(sRow)
				}
				primaryMeaning = summaryPrimaryMeaning(sRow, r.OriginLocale)
			}

			var originTitle *string
			if r.OriginCollectionID.Valid && r.OriginCollectionTitle.Valid {
				visible, err := checkOriginVisible(r.OriginCollectionID.Int64)
				if err != nil {
					return err
				}
				if visible {
					t := r.OriginCollectionTitle.String
					originTitle = &t
				}
			}

			items = append(items, SRSCardSummary{
				CardID:                r.PublicID,
				EntryID:               r.EntryPublicID,
				EntryKind:             entryoverlay.EntryKind(r.EntryKind),
				Display:               display,
				PrimaryMeaning:        primaryMeaning,
				CardType:              studycard.CardType(r.CardType),
				FacetKey:              r.FacetKey,
				Status:                CardStatus(r.Status),
				Graduated:             r.GraduatedAt.Valid,
				FSRSState:             fsrs.State(r.FsrsState),
				Stability:             r.Stability,
				Difficulty:            r.Difficulty,
				Reps:                  int(r.Reps),
				Lapses:                int(r.Lapses),
				Step:                  int(r.Step),
				DueAt:                 nullUnixToTimePtr(r.DueAt),
				LastReviewAt:          nullUnixToTimePtr(r.LastReviewAt),
				BuriedUntil:           nullUnixToTimePtr(r.BuriedUntil),
				CardGeneration:        int(r.CardGeneration),
				Version:               int(r.Version),
				OriginCollectionID:    studycard.NullStringToPtr(r.OriginCollectionPublicID),
				OriginCollectionTitle: originTitle,
				OriginLocale:          r.OriginLocale,
				CreatedAt:             time.Unix(r.CreatedAt, 0).UTC(),
				UpdatedAt:             time.Unix(r.UpdatedAt, 0).UTC(),
			})
		}
		result.Items = items
		return nil
	})
	if err != nil {
		return ListCardsResult{}, err
	}
	return result, nil
}

// UpdateCard applies suspend, unsuspend, mark_known, or reset to an owned SRS card.
// suspend, unsuspend, and mark_known are idempotent and preserve all FSRS scheduling
// state; reset returns the card to unlearned state, increments card_generation, and
// preserves 100% of historical srs_review_logs rows.
func (s *Service) UpdateCard(
	ctx context.Context,
	actor authz.Principal,
	cardPublicID string,
	input UpdateCardInput,
) (SRSCardSummary, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return SRSCardSummary{}, err
	}

	cardPub := strings.TrimSpace(cardPublicID)
	if !publicid.IsValid(cardPub) {
		return SRSCardSummary{}, ErrCardNotFound
	}
	if !input.Action.Valid() {
		return SRSCardSummary{}, newValidationError(ValidationIssue{
			Field:  "action",
			Code:   "srs.card.invalid_action",
			Params: map[string]any{"value": string(input.Action)},
		})
	}

	userID := actor.UserID.Int64()
	nowUnix := s.now().Unix()
	var (
		summary SRSCardSummary
		changed bool
	)

	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		card, err := q.GetOwnSRSCardByPublicID(ctx, sqlcgen.GetOwnSRSCardByPublicIDParams{
			UserID:   userID,
			PublicID: cardPub,
		})
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrCardNotFound
			}
			return fmt.Errorf("srs: get card for update: %w", err)
		}

		switch input.Action {
		case CardActionSuspend:
			if CardStatus(card.Status) != CardSuspended {
				if _, err := q.UpdateOwnSRSCardStatus(ctx, sqlcgen.UpdateOwnSRSCardStatusParams{
					Status:      string(CardSuspended),
					BuriedUntil: sql.NullInt64{},
					UpdatedAt:   nowUnix,
					ID:          card.ID,
					UserID:      userID,
				}); err != nil {
					return fmt.Errorf("srs: suspend card: %w", err)
				}
				changed = true
			}

		case CardActionUnsuspend:
			if CardStatus(card.Status) != CardActive {
				if _, err := q.UpdateOwnSRSCardStatus(ctx, sqlcgen.UpdateOwnSRSCardStatusParams{
					Status:      string(CardActive),
					BuriedUntil: sql.NullInt64{},
					UpdatedAt:   nowUnix,
					ID:          card.ID,
					UserID:      userID,
				}); err != nil {
					return fmt.Errorf("srs: unsuspend card: %w", err)
				}
				changed = true
			}

		case CardActionMarkKnown:
			if CardStatus(card.Status) != CardKnown {
				if _, err := q.UpdateOwnSRSCardStatus(ctx, sqlcgen.UpdateOwnSRSCardStatusParams{
					Status:      string(CardKnown),
					BuriedUntil: sql.NullInt64{},
					UpdatedAt:   nowUnix,
					ID:          card.ID,
					UserID:      userID,
				}); err != nil {
					return fmt.Errorf("srs: mark card known: %w", err)
				}
				changed = true
			}

		case CardActionReset:
			rows, err := q.ResetOwnSRSCard(ctx, sqlcgen.ResetOwnSRSCardParams{
				UpdatedAt: nowUnix,
				ID:        card.ID,
				UserID:    userID,
			})
			if err != nil {
				return fmt.Errorf("srs: reset card: %w", err)
			}
			if rows != 1 {
				return ErrCardNotFound
			}
			changed = true
		}

		updated := card
		if changed {
			updated, err = q.GetOwnSRSCardByPublicID(ctx, sqlcgen.GetOwnSRSCardByPublicIDParams{
				UserID:   userID,
				PublicID: cardPub,
			})
			if err != nil {
				return fmt.Errorf("srs: reload updated card: %w", err)
			}
		}

		summary, err = buildSRSCardSummaryFromRow(ctx, q, actor, updated)
		return err
	})
	if err != nil {
		return SRSCardSummary{}, err
	}

	s.log(ctx, slog.LevelInfo, "srs card updated",
		slog.Int64("user_id", userID),
		slog.String("card_id", cardPub),
		slog.String("action", string(input.Action)),
		slog.Int("card_generation", summary.CardGeneration),
		slog.Bool("changed", changed),
	)
	return summary, nil
}

func buildSRSCardSummaryFromRow(
	ctx context.Context,
	q *sqlcgen.Queries,
	actor authz.Principal,
	row sqlcgen.GetOwnSRSCardByPublicIDRow,
) (SRSCardSummary, error) {
	var display, primaryMeaning string
	sRows, err := q.ListLexiconEntrySummariesByIDs(ctx, []int64{row.EntryID})
	if err != nil {
		return SRSCardSummary{}, fmt.Errorf("srs: load card entry summary: %w", err)
	}
	if len(sRows) > 0 {
		display = summaryDisplayForm(sRows[0])
		primaryMeaning = summaryPrimaryMeaning(sRows[0], row.OriginLocale)
	}

	var originTitle *string
	if row.OriginCollectionID.Valid {
		accessible, meta, err := checkRootCollectionAccess(ctx, q, actor, row.OriginCollectionID.Int64)
		if err != nil {
			return SRSCardSummary{}, err
		}
		if accessible {
			t := meta.Title
			originTitle = &t
		} else {
			colRow, err := q.GetCollectionByID(ctx, row.OriginCollectionID.Int64)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return SRSCardSummary{}, fmt.Errorf("srs: get origin collection for card summary: %w", err)
			}
			if err == nil && colRow.ParentCollectionID.Valid {
				if colCtx, err := studycard.ResolveAccessibleCollection(ctx, q, actor, colRow.PublicID); err == nil {
					t := colCtx.TargetTitle
					originTitle = &t
				} else if !errors.Is(err, authz.ErrNotFound) {
					return SRSCardSummary{}, err
				}
			}
		}
	}

	return SRSCardSummary{
		CardID:                row.PublicID,
		EntryID:               row.EntryPublicID,
		EntryKind:             entryoverlay.EntryKind(row.EntryKind),
		Display:               display,
		PrimaryMeaning:        primaryMeaning,
		CardType:              studycard.CardType(row.CardType),
		FacetKey:              row.FacetKey,
		Status:                CardStatus(row.Status),
		Graduated:             row.GraduatedAt.Valid,
		FSRSState:             fsrs.State(row.FsrsState),
		Stability:             row.Stability,
		Difficulty:            row.Difficulty,
		Reps:                  int(row.Reps),
		Lapses:                int(row.Lapses),
		Step:                  int(row.Step),
		DueAt:                 nullUnixToTimePtr(row.DueAt),
		LastReviewAt:          nullUnixToTimePtr(row.LastReviewAt),
		BuriedUntil:           nullUnixToTimePtr(row.BuriedUntil),
		CardGeneration:        int(row.CardGeneration),
		Version:               int(row.Version),
		OriginCollectionID:    studycard.NullStringToPtr(row.OriginCollectionPublicID),
		OriginCollectionTitle: originTitle,
		OriginLocale:          row.OriginLocale,
		CreatedAt:             time.Unix(row.CreatedAt, 0).UTC(),
		UpdatedAt:             time.Unix(row.UpdatedAt, 0).UTC(),
	}, nil
}

func canViewCollectionByID(
	ctx context.Context,
	q *sqlcgen.Queries,
	actor authz.Principal,
	colID int64,
) (bool, error) {
	accessible, _, err := checkRootCollectionAccess(ctx, q, actor, colID)
	if err != nil {
		return false, err
	}
	if accessible {
		return true, nil
	}
	colRow, err := q.GetCollectionByID(ctx, colID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("srs: get collection for access check: %w", err)
	}
	if !colRow.ParentCollectionID.Valid {
		return false, nil
	}
	_, err = studycard.ResolveAccessibleCollection(ctx, q, actor, colRow.PublicID)
	if err != nil {
		if errors.Is(err, authz.ErrNotFound) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}
