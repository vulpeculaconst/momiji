package smoke

import "time"

// NoteDTO is the public HTTP JSON representation of a smoke note.
type NoteDTO struct {
	ID        int64     `json:"id" doc:"Unique note identifier"`
	Body      string    `json:"body" doc:"Note text content"`
	CreatedAt time.Time `json:"createdAt" doc:"Creation timestamp in UTC ISO-8601 format"`
}

// NoteListDTO wraps a collection of smoke notes in a stable envelope.
type NoteListDTO struct {
	Items []NoteDTO `json:"items" nullable:"false" doc:"Notes ordered newest-first"`
	Total int       `json:"total" doc:"Total number of items returned"`
}

// ListNotesOutput is the Huma response for GET /api/v1/smoke/notes.
type ListNotesOutput struct {
	Body NoteListDTO
}

// CreateNoteBody is the JSON request payload for POST /api/v1/smoke/notes.
type CreateNoteBody struct {
	Body string `json:"body" doc:"Smoke note body (1-200 characters after trimming)"`
}

// CreateNoteInput is the Huma request wrapper for POST /api/v1/smoke/notes.
type CreateNoteInput struct {
	Body CreateNoteBody
}

// CreateNoteOutput is the Huma 201 Created response for POST /api/v1/smoke/notes.
type CreateNoteOutput struct {
	Location string `header:"Location" doc:"Canonical URI of the created note"`
	Body     NoteDTO
}

// DeleteNoteInput is the Huma request wrapper for DELETE /api/v1/smoke/notes/{noteId}.
type DeleteNoteInput struct {
	NoteID int64 `path:"noteId" minimum:"1" doc:"Smoke note identifier"`
}

// DeleteNoteOutput is the Huma 204 No Content response for DELETE /api/v1/smoke/notes/{noteId}.
type DeleteNoteOutput struct{}

func toNoteDTO(n Note) NoteDTO {
	return NoteDTO{
		ID:        n.ID,
		Body:      n.Body,
		CreatedAt: n.CreatedAt.UTC(),
	}
}

func toNoteListDTO(notes []Note) NoteListDTO {
	items := make([]NoteDTO, 0, len(notes))
	for _, n := range notes {
		items = append(items, toNoteDTO(n))
	}
	return NoteListDTO{
		Items: items,
		Total: len(items),
	}
}
