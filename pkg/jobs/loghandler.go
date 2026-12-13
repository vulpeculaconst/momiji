package jobs

import (
	"context"
	"log/slog"
)

const jobIDAttrKey = "job_id"

type jobIDKey struct{}

// WithJobID returns a child context carrying id as the active job run identifier.
func WithJobID(ctx context.Context, id string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, jobIDKey{}, id)
}

// JobIDFromContext returns the job run identifier stored by WithJobID, or "".
func JobIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	id, _ := ctx.Value(jobIDKey{}).(string)
	return id
}

type contextLogHandler struct {
	next     slog.Handler
	hasJobID bool
}

// NewContextLogHandler wraps next so every *Context log record emitted while a
// job ID is present in ctx automatically carries a "job_id" attribute without
// duplicating one when already set.
func NewContextLogHandler(next slog.Handler) slog.Handler {
	if next == nil {
		next = slog.Default().Handler()
	}
	if _, ok := next.(*contextLogHandler); ok {
		return next
	}
	return &contextLogHandler{next: next}
}

// EnsureContextLogger guarantees logger automatically propagates job_id from
// context.Context. If logger is nil, slog.Default() is wrapped.
func EnsureContextLogger(logger *slog.Logger) *slog.Logger {
	if logger == nil {
		logger = slog.Default()
	}
	if _, ok := logger.Handler().(*contextLogHandler); ok {
		return logger
	}
	return slog.New(NewContextLogHandler(logger.Handler()))
}

func (h *contextLogHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.next.Enabled(ctx, level)
}

func (h *contextLogHandler) Handle(ctx context.Context, r slog.Record) error {
	if !h.hasJobID {
		if jobID := JobIDFromContext(ctx); jobID != "" && !recordHasAttr(r, jobIDAttrKey) {
			r = r.Clone()
			r.AddAttrs(slog.String(jobIDAttrKey, jobID))
		}
	}
	return h.next.Handle(ctx, r)
}

func (h *contextLogHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &contextLogHandler{
		next:     h.next.WithAttrs(attrs),
		hasJobID: h.hasJobID || attrsHaveKey(attrs, jobIDAttrKey),
	}
}

func (h *contextLogHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	return &contextLogHandler{
		next:     h.next.WithGroup(name),
		hasJobID: h.hasJobID,
	}
}

func recordHasAttr(r slog.Record, key string) bool {
	found := false
	r.Attrs(func(a slog.Attr) bool {
		if a.Key == key {
			found = true
			return false
		}
		return true
	})
	return found
}

func attrsHaveKey(attrs []slog.Attr, key string) bool {
	for _, a := range attrs {
		if a.Key == key {
			return true
		}
	}
	return false
}
