package srs

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"math"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/fsrs"
	"github.com/vulpeculaconst/momiji/internal/studycard"
)

// GetSettings returns the authenticated user's SRS settings, or defaults with
// IsDefault=true if no row exists yet. Strictly read-only (never writes).
func (s *Service) GetSettings(ctx context.Context, actor authz.Principal) (UserSettings, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return UserSettings{}, err
	}
	userID := actor.UserID.Int64()
	var out UserSettings
	err := s.db.ReadTx(ctx, func(q *sqlcgen.Queries) error {
		settings, err := s.loadUserSettings(ctx, q, userID)
		if err != nil {
			return err
		}
		out = settings
		return nil
	})
	if err != nil {
		return UserSettings{}, err
	}
	return out, nil
}

// UpdateSettings validates and applies a partial update to the authenticated
// user's SRS settings, persisting defaults for unspecified fields on first write.
func (s *Service) UpdateSettings(ctx context.Context, actor authz.Principal, input UpdateSettingsInput) (UserSettings, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return UserSettings{}, err
	}

	var issues []ValidationIssue
	var normalizedCardTypes []studycard.CardType

	if input.FSRSWeights != nil {
		if err := fsrs.ValidateWeights(*input.FSRSWeights); err != nil {
			issues = append(issues, ValidationIssue{
				Field:  "fsrsWeights",
				Code:   "srs.settings.invalid_weights",
				Params: map[string]any{"expectedLength": fsrs.WeightsLen},
			})
		}
	}
	if input.DesiredRetention != nil {
		v := *input.DesiredRetention
		if math.IsNaN(v) || math.IsInf(v, 0) || v < MinDesiredRetention || v > MaxDesiredRetention {
			issues = append(issues, ValidationIssue{
				Field:  "desiredRetention",
				Code:   "srs.settings.out_of_range",
				Params: map[string]any{"min": MinDesiredRetention, "max": MaxDesiredRetention},
			})
		}
	}
	if input.MaxIntervalDays != nil {
		v := *input.MaxIntervalDays
		if v < MinMaxIntervalDays || v > MaxMaxIntervalDays {
			issues = append(issues, ValidationIssue{
				Field:  "maxIntervalDays",
				Code:   "srs.settings.out_of_range",
				Params: map[string]any{"min": MinMaxIntervalDays, "max": MaxMaxIntervalDays},
			})
		}
	}
	if input.LearningStepMinutes != nil {
		v := *input.LearningStepMinutes
		if v < MinLearningStepMinutes || v > MaxLearningStepMinutes {
			issues = append(issues, ValidationIssue{
				Field:  "learningStepMinutes",
				Code:   "srs.settings.out_of_range",
				Params: map[string]any{"min": MinLearningStepMinutes, "max": MaxLearningStepMinutes},
			})
		}
	}
	if input.DefaultLessonFacetBudget != nil {
		v := *input.DefaultLessonFacetBudget
		if v < MinLessonFacetBudget || v > MaxLessonFacetBudget {
			issues = append(issues, ValidationIssue{
				Field:  "defaultLessonFacetBudget",
				Code:   "srs.settings.out_of_range",
				Params: map[string]any{"min": MinLessonFacetBudget, "max": MaxLessonFacetBudget},
			})
		}
	}
	if input.PrereqThresholdDays != nil {
		v := *input.PrereqThresholdDays
		if math.IsNaN(v) || math.IsInf(v, 0) || v < MinPrereqThresholdDays || v > MaxPrereqThresholdDays {
			issues = append(issues, ValidationIssue{
				Field:  "prereqThresholdDays",
				Code:   "srs.settings.out_of_range",
				Params: map[string]any{"min": MinPrereqThresholdDays, "max": MaxPrereqThresholdDays},
			})
		}
	}
	if input.HasEnabledCardTypes {
		ct, ctIssues := normalizeAndValidateCardTypes(input.EnabledCardTypes, "enabledCardTypes")
		issues = append(issues, ctIssues...)
		normalizedCardTypes = ct
	}
	if input.RolloverHour != nil {
		v := *input.RolloverHour
		if v < 0 || v > 23 {
			issues = append(issues, ValidationIssue{
				Field:  "rolloverHour",
				Code:   "srs.settings.out_of_range",
				Params: map[string]any{"min": 0, "max": 23},
			})
		}
	}
	if input.Timezone != nil {
		if _, err := ValidateTimezone(*input.Timezone); err != nil {
			issues = append(issues, ValidationIssue{
				Field:  "timezone",
				Code:   "srs.settings.invalid_timezone",
				Params: map[string]any{"max": MaxTimezoneLength},
			})
		}
	}
	if len(issues) > 0 {
		return UserSettings{}, newValidationError(issues...)
	}

	userID := actor.UserID.Int64()
	nowUnix := s.now().Unix()
	var result UserSettings

	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		current, err := s.loadUserSettings(ctx, q, userID)
		if err != nil {
			return err
		}
		merged := cloneUserSettings(current)
		if input.FSRSWeights != nil {
			merged.FSRSWeights = *input.FSRSWeights
		}
		if input.DesiredRetention != nil {
			merged.DesiredRetention = *input.DesiredRetention
		}
		if input.MaxIntervalDays != nil {
			merged.MaxIntervalDays = *input.MaxIntervalDays
		}
		if input.EnableFuzz != nil {
			merged.EnableFuzz = *input.EnableFuzz
		}
		if input.LearningStepMinutes != nil {
			merged.LearningStepMinutes = *input.LearningStepMinutes
		}
		if input.DefaultLessonFacetBudget != nil {
			merged.DefaultLessonFacetBudget = *input.DefaultLessonFacetBudget
		}
		if input.PrereqThresholdDays != nil {
			merged.PrereqThresholdDays = *input.PrereqThresholdDays
		}
		if input.HasEnabledCardTypes {
			merged.EnabledCardTypes = normalizedCardTypes
		}
		if input.BurySiblings != nil {
			merged.BurySiblings = *input.BurySiblings
		}
		if input.ShowGradeTuning != nil {
			merged.ShowGradeTuning = *input.ShowGradeTuning
		}
		if input.FlipFourButtons != nil {
			merged.FlipFourButtons = *input.FlipFourButtons
		}
		if input.RolloverHour != nil {
			merged.RolloverHour = *input.RolloverHour
		}
		if input.Timezone != nil {
			merged.Timezone = *input.Timezone
		}

		weightsJSON, err := encodeFSRSWeights(merged.FSRSWeights)
		if err != nil {
			return err
		}

		var optAt sql.NullInt64
		if merged.WeightsOptimizedAt != nil {
			optAt = sql.NullInt64{Int64: merged.WeightsOptimizedAt.Unix(), Valid: true}
		}

		createdAt := nowUnix
		if merged.CreatedAt != nil {
			createdAt = merged.CreatedAt.Unix()
		}

		savedRow, err := q.UpsertOwnSRSSettings(ctx, sqlcgen.UpsertOwnSRSSettingsParams{
			UserID:                   userID,
			FsrsVersion:              int64(merged.FSRSVersion),
			FsrsWeightsJson:          weightsJSON,
			WeightsOptimizedAt:       optAt,
			DesiredRetention:         merged.DesiredRetention,
			MaxIntervalDays:          int64(merged.MaxIntervalDays),
			EnableFuzz:               boolToInt64(merged.EnableFuzz),
			LearningStepMinutes:      int64(merged.LearningStepMinutes),
			DefaultLessonFacetBudget: int64(merged.DefaultLessonFacetBudget),
			PrereqThresholdDays:      merged.PrereqThresholdDays,
			BurySiblings:             boolToInt64(merged.BurySiblings),
			ShowGradeTuning:          boolToInt64(merged.ShowGradeTuning),
			FlipFourButtons:          boolToInt64(merged.FlipFourButtons),
			RolloverHour:             int64(merged.RolloverHour),
			Timezone:                 merged.Timezone,
			CreatedAt:                createdAt,
			UpdatedAt:                nowUnix,
		})
		if err != nil {
			return fmt.Errorf("srs: upsert user settings: %w", err)
		}

		if current.IsDefault || input.HasEnabledCardTypes {
			if _, err := q.DeleteOwnSRSUserCardTypes(ctx, userID); err != nil {
				return fmt.Errorf("srs: delete user card types: %w", err)
			}
			for _, ct := range merged.EnabledCardTypes {
				if err := q.InsertOwnSRSUserCardType(ctx, sqlcgen.InsertOwnSRSUserCardTypeParams{
					UserID:   userID,
					CardType: string(ct),
				}); err != nil {
					return fmt.Errorf("srs: insert user card type: %w", err)
				}
			}
		}

		result, err = mapUserSettingsRow(ctx, q, savedRow)
		return err
	})
	if err != nil {
		return UserSettings{}, err
	}

	s.log(ctx, slog.LevelInfo, "updated srs user settings")
	return result, nil
}
