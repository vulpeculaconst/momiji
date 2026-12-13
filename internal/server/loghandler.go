package server

import (
	"context"
	"log/slog"
)

const requestIDAttrKey = "request_id"

type contextLogHandler struct {
	next     slog.Handler
	hasReqID bool
}

// NewContextLogHandler wraps next so every *Context log record emitted while a
// request ID is present in ctx automatically carries a "request_id" attribute
// without duplicating one when already set.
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
// from context.Context. If logger is nil, slog.Default() is wrapped.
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
	if !h.hasReqID {
		if reqID := RequestIDFromContext(ctx); reqID != "" && !recordHasAttr(r, requestIDAttrKey) {
			r = r.Clone()
			r.AddAttrs(slog.String(requestIDAttrKey, reqID))
		}
	}
	return h.next.Handle(ctx, r)
}

func (h *contextLogHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	hasReqID := h.hasReqID || attrsHaveKey(attrs, requestIDAttrKey)
	return &contextLogHandler{
		next:     h.next.WithAttrs(attrs),
		hasReqID: hasReqID,
	}
}

func (h *contextLogHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	return &contextLogHandler{
		next:     h.next.WithGroup(name),
		hasReqID: h.hasReqID,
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
