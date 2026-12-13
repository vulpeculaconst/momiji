// Package smoke implements the disposable vertical-slice smoke-test notes feature.
package smoke

import (
	"errors"
	"fmt"
	"time"
)

// MaxNoteRunes is the maximum allowed rune length for a smoke note body.
const MaxNoteRunes = 200

var (
	// ErrEmptyBody indicates a note body was empty or whitespace-only.
	ErrEmptyBody = errors.New("smoke: note body must not be empty")
	// ErrInvalidUTF8 indicates a note body contained invalid UTF-8 sequences.
	ErrInvalidUTF8 = errors.New("smoke: note body must be valid UTF-8")
	// ErrInvalidNoteID indicates a note ID was not a positive integer.
	ErrInvalidNoteID = errors.New("smoke: note id must be positive")
	// ErrNoteNotFound indicates the target smoke note does not exist.
	ErrNoteNotFound = errors.New("smoke: note not found")
)

// BodyTooLongError indicates the note body exceeded Max runes.
type BodyTooLongError struct {
	Max int
}

func (e BodyTooLongError) Error() string {
	return fmt.Sprintf("smoke: note body exceeds %d characters", e.Max)
}

// Note is the pure domain representation of a smoke note.
type Note struct {
	ID        int64
	Body      string
	CreatedAt time.Time
}
