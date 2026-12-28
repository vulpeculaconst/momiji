package study

import (
	"errors"
	"fmt"
	"strings"

	"github.com/vulpeculaconst/momiji/internal/studycard"
)

var (
	ErrSessionNotFound         = errors.New("study session not found")
	ErrSessionNotActive        = errors.New("study session is not active")
	ErrCardNotFound            = errors.New("study card not found")
	ErrCardNotCurrent          = errors.New("study card is not the current card")
	ErrCardAlreadyResolved     = errors.New("study card is already resolved")
	ErrIncompatibleCardPayload = studycard.ErrIncompatibleCardPayload
	ErrUnsupportedSource       = errors.New("unsupported study source")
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
		return "study validation failed"
	}
	parts := make([]string, 0, len(e.Issues))
	for _, issue := range e.Issues {
		if issue.Field != "" {
			parts = append(parts, fmt.Sprintf("%s: %s", issue.Field, issue.Code))
		} else {
			parts = append(parts, issue.Code)
		}
	}
	return "study validation failed: " + strings.Join(parts, ", ")
}

func newValidationError(issues ...ValidationIssue) *ValidationError {
	return &ValidationError{Issues: issues}
}
