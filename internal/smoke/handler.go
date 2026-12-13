package smoke

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/vulpeculaconst/momiji/internal/server"
	"github.com/vulpeculaconst/momiji/pkg/apierr"
)

// Handler exposes HTTP JSON endpoints for the smoke-notes vertical slice.
type Handler struct {
	service *Service
	logger  *slog.Logger
}

// NewHandler constructs a smoke Handler with the given domain service and logger.
func NewHandler(service *Service, logger *slog.Logger) *Handler {
	return &Handler{
		service: service,
		logger:  server.EnsureContextLogger(logger),
	}
}

// Register mounts the /api/v1/smoke operations onto api.
func (h *Handler) Register(api huma.API) {
	grp := huma.NewGroup(api, "/api/v1/smoke")

	huma.Register(grp, huma.Operation{
		OperationID:   "listSmokeNotes",
		Method:        http.MethodGet,
		Path:          "/notes",
		Summary:       "List smoke notes",
		Description:   "Returns up to 50 smoke notes ordered newest-first.",
		Tags:          []string{"smoke"},
		DefaultStatus: http.StatusOK,
		Errors:        []int{http.StatusInternalServerError},
	}, h.listNotes)

	huma.Register(grp, huma.Operation{
		OperationID:   "createSmokeNote",
		Method:        http.MethodPost,
		Path:          "/notes",
		Summary:       "Create smoke note",
		Description:   "Validates and stores a new smoke note in SQLite.",
		Tags:          []string{"smoke"},
		DefaultStatus: http.StatusCreated,
		Errors: []int{
			http.StatusBadRequest,
			http.StatusRequestEntityTooLarge,
			http.StatusUnsupportedMediaType,
			http.StatusUnprocessableEntity,
			http.StatusInternalServerError,
		},
	}, h.createNote)

	huma.Register(grp, huma.Operation{
		OperationID:   "deleteSmokeNote",
		Method:        http.MethodDelete,
		Path:          "/notes/{noteId}",
		Summary:       "Delete smoke note",
		Description:   "Deletes a smoke note by its identifier.",
		Tags:          []string{"smoke"},
		DefaultStatus: http.StatusNoContent,
		Errors: []int{
			http.StatusBadRequest,
			http.StatusNotFound,
			http.StatusUnprocessableEntity,
			http.StatusInternalServerError,
		},
	}, h.deleteNote)
}

func (h *Handler) listNotes(ctx context.Context, _ *struct{}) (*ListNotesOutput, error) {
	notes, err := h.service.List(ctx)
	if err != nil {
		return nil, h.internalError(ctx, "list smoke notes", err)
	}
	return &ListNotesOutput{
		Body: toNoteListDTO(notes),
	}, nil
}

func (h *Handler) createNote(ctx context.Context, input *CreateNoteInput) (*CreateNoteOutput, error) {
	note, err := h.service.Create(ctx, input.Body.Body)
	if err != nil {
		return nil, h.mapCreateError(ctx, err)
	}
	return &CreateNoteOutput{
		Location: fmt.Sprintf("/api/v1/smoke/notes/%d", note.ID),
		Body:     toNoteDTO(note),
	}, nil
}

func (h *Handler) deleteNote(ctx context.Context, input *DeleteNoteInput) (*DeleteNoteOutput, error) {
	if err := h.service.Delete(ctx, input.NoteID); err != nil {
		return nil, h.mapDeleteError(ctx, err)
	}
	return &DeleteNoteOutput{}, nil
}

func (h *Handler) mapCreateError(ctx context.Context, err error) error {
	reqID := server.RequestIDFromContext(ctx)
	switch {
	case errors.Is(err, ErrEmptyBody):
		return apierr.Validation(apierr.ValidationIssue{
			Field: "body",
			Code:  "smoke.note.empty",
		}).WithRequestID(reqID)
	case errors.Is(err, ErrInvalidUTF8):
		return apierr.Validation(apierr.ValidationIssue{
			Field: "body",
			Code:  "smoke.note.invalid_utf8",
		}).WithRequestID(reqID)
	default:
		if tooLong, ok := errors.AsType[BodyTooLongError](err); ok {
			return apierr.Validation(apierr.ValidationIssue{
				Field:  "body",
				Code:   "smoke.note.too_long",
				Params: map[string]any{"max": tooLong.Max},
			}).WithRequestID(reqID)
		}
		return h.internalError(ctx, "create smoke note", err)
	}
}

func (h *Handler) mapDeleteError(ctx context.Context, err error) error {
	reqID := server.RequestIDFromContext(ctx)
	switch {
	case errors.Is(err, ErrInvalidNoteID):
		return apierr.New(
			http.StatusBadRequest,
			"smoke.note.invalid_id",
			"Invalid note ID.",
		).WithRequestID(reqID)
	case errors.Is(err, ErrNoteNotFound):
		return apierr.New(
			http.StatusNotFound,
			"smoke.note.not_found",
			"Note not found.",
		).WithRequestID(reqID)
	default:
		return h.internalError(ctx, "delete smoke note", err)
	}
}

func (h *Handler) internalError(ctx context.Context, msg string, err error) error {
	reqID := server.RequestIDFromContext(ctx)
	if errors.Is(err, context.Canceled) {
		h.logger.DebugContext(ctx, "request canceled",
			slog.String("operation", msg),
		)
	} else {
		h.logger.ErrorContext(ctx, msg,
			slog.Any("error", err),
		)
	}
	return apierr.New(
		http.StatusInternalServerError,
		"internal_error",
		http.StatusText(http.StatusInternalServerError),
	).WithRequestID(reqID)
}
