package smoke

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
)

// Service encapsulates smoke-note domain validation and persistence without
// leaking SQLite row types or HTTP transport concerns.
type Service struct {
	db *db.DB
}

// NewService constructs a smoke Service backed by database.
func NewService(database *db.DB) *Service {
	return &Service{db: database}
}

// List returns the latest smoke notes ordered newest-first.
func (s *Service) List(ctx context.Context) ([]Note, error) {
	rows, err := s.db.ReadQueries().ListSmokeNotes(ctx)
	if err != nil {
		return nil, fmt.Errorf("list smoke notes: %w", err)
	}
	notes := make([]Note, 0, len(rows))
	for _, row := range rows {
		notes = append(notes, noteFromRow(row))
	}
	return notes, nil
}

// Create validates and persists a new smoke note.
func (s *Service) Create(ctx context.Context, rawBody string) (Note, error) {
	trimmed := strings.TrimSpace(rawBody)
	switch {
	case trimmed == "":
		return Note{}, ErrEmptyBody
	case !utf8.ValidString(trimmed):
		return Note{}, ErrInvalidUTF8
	case utf8.RuneCountInString(trimmed) > MaxNoteRunes:
		return Note{}, BodyTooLongError{Max: MaxNoteRunes}
	}

	row, err := s.db.WriteQueries().CreateSmokeNote(ctx, trimmed)
	if err != nil {
		return Note{}, fmt.Errorf("create smoke note: %w", err)
	}
	return noteFromRow(row), nil
}

// Delete removes a smoke note by ID, returning ErrInvalidNoteID or ErrNoteNotFound
// when the ID is non-positive or no matching row exists.
func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrInvalidNoteID
	}

	rows, err := s.db.WriteQueries().DeleteSmokeNote(ctx, id)
	if err != nil {
		return fmt.Errorf("delete smoke note: %w", err)
	}
	if rows == 0 {
		return ErrNoteNotFound
	}
	return nil
}

func noteFromRow(row sqlcgen.SmokeNote) Note {
	return Note{
		ID:        row.ID,
		Body:      row.Body,
		CreatedAt: time.Unix(row.CreatedAt, 0).UTC(),
	}
}
