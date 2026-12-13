package overlays

import (
	"errors"
	"fmt"
	"strings"
)

var (
	// ErrEntryNotFound indicates the target canonical lexicon entry does not exist.
	ErrEntryNotFound = errors.New("overlays: lexicon entry not found")
	// ErrInvalidEntryID indicates a provided lexicon entry public ID is syntactically invalid.
	ErrInvalidEntryID = errors.New("overlays: invalid entry public id")
	// ErrInvalidCursor indicates a pagination cursor is malformed or mismatched with the sort order.
	ErrInvalidCursor = errors.New("overlays: invalid pagination cursor")
)

// ValidationIssue describes a single domain validation failure.
type ValidationIssue struct {
	Field  string
	Code   string
	Params map[string]any
}

// ValidationError carries one or more domain validation issues.
type ValidationError struct {
	Issues []ValidationIssue
}

func (e *ValidationError) Error() string {
	if e == nil || len(e.Issues) == 0 {
		return "overlays: validation failed"
	}
	parts := make([]string, 0, len(e.Issues))
	for _, iss := range e.Issues {
		if iss.Field != "" {
			parts = append(parts, fmt.Sprintf("%s: %s", iss.Field, iss.Code))
		} else {
			parts = append(parts, iss.Code)
		}
	}
	return "overlays: validation failed: " + strings.Join(parts, "; ")
}
