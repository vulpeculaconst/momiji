package srs

import (
	"errors"
	"fmt"
	"strings"

	"github.com/vulpeculaconst/momiji/internal/studycard"
)

var (
	ErrEnrollmentNotFound        = errors.New("srs enrollment not found")
	ErrDeckNotFound              = errors.New("srs deck not found")
	ErrDeckNotRoot               = errors.New("srs deck must be a root collection")
	ErrCardNotFound              = errors.New("srs card not found")
	ErrCardStale                 = errors.New("srs card version is stale")
	ErrCardNotReviewable         = errors.New("srs card is not reviewable")
	ErrLessonSessionNotFound     = errors.New("srs lesson session not found")
	ErrLessonSessionNotActive    = errors.New("srs lesson session is not active")
	ErrLessonCardNotFound        = errors.New("srs lesson card not found")
	ErrLessonCardNotCurrent      = errors.New("srs lesson card is not the current card")
	ErrLessonCardAlreadyResolved = errors.New("srs lesson card is already resolved")
	ErrLessonQuizNotStarted      = errors.New("srs lesson quiz has not started")
	ErrLessonEmpty               = errors.New("srs lesson has no eligible cards")
	ErrIncompatiblePayload       = studycard.ErrIncompatibleCardPayload
)

type ValidationIssue struct {
	Field  string
	Code   string
	Params map[string]any
}

type ValidationError struct {
	Issues []ValidationIssue
}

func (e *ValidationError) Error() string {
	if e == nil || len(e.Issues) == 0 {
		return "srs validation failed"
	}
	parts := make([]string, 0, len(e.Issues))
	for _, issue := range e.Issues {
		if issue.Field != "" {
			parts = append(parts, fmt.Sprintf("%s: %s", issue.Field, issue.Code))
		} else {
			parts = append(parts, issue.Code)
		}
	}
	return "srs validation failed: " + strings.Join(parts, ", ")
}

func newValidationError(issues ...ValidationIssue) *ValidationError {
	return &ValidationError{Issues: issues}
}
