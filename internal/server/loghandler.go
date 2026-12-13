package server

import (
	"context"
	"log/slog"

	pkgjobs "github.com/vulpeculaconst/momiji/pkg/jobs"
)

const (
	requestIDAttrKey = "request_id"
	jobIDAttrKey     = "job_id"
)

type contextLogHandler struct {
	next     slog.Handler
	hasReqID bool
	hasJobID bool
}

// NewContextLogHandler wraps next so every *Context log record emitted while a
// request ID or job ID is present in ctx automatically carries "request_id"
// and/or "job_id" attributes without duplicating keys when already set.
func NewContextLogHandler(next slog.Handler) slog.Handler {
	if next == nil {
		next = slog.Default().Handler()
	}
	if _, ok := next.(*contextLogHandler); ok {
		return next
	}
	return &contextLogHandler{next: next}
}

// EnsureContextLogger guarantees logger automatically propagates request_id
// and job_id from context.Context. If logger is nil, slog.Default() is wrapped.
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
	var extra [2]slog.Attr
	n := 0

	if !h.hasReqID {
		if reqID := RequestIDFromContext(ctx); reqID != "" && !recordHasAttr(r, requestIDAttrKey) {
			extra[n] = slog.String(requestIDAttrKey, reqID)
			n++
		}
	}
	if !h.hasJobID {
		if jobID := pkgjobs.JobIDFromContext(ctx); jobID != "" && !recordHasAttr(r, jobIDAttrKey) {
			extra[n] = slog.String(jobIDAttrKey, jobID)
			n++
		}
	}

	if n > 0 {
		r = r.Clone()
		r.AddAttrs(extra[:n]...)
	}
	return h.next.Handle(ctx, r)
}

func (h *contextLogHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &contextLogHandler{
		next:     h.next.WithAttrs(attrs),
		hasReqID: h.hasReqID || attrsHaveKey(attrs, requestIDAttrKey),
		hasJobID: h.hasJobID || attrsHaveKey(attrs, jobIDAttrKey),
	}
}

func (h *contextLogHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	return &contextLogHandler{
		next:     h.next.WithGroup(name),
		hasReqID: h.hasReqID,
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
