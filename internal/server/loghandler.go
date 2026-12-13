package server

import (
	"context"
	"log/slog"
	"sync"

	"github.com/vulpeculaconst/momiji/internal/authz"
	pkgjobs "github.com/vulpeculaconst/momiji/pkg/jobs"
)

const (
	requestIDAttrKey = "request_id"
	jobIDAttrKey     = "job_id"
	userIDAttrKey    = "user_id"
)

type userIDSlotKey struct{}

type userIDSlot struct {
	mu     sync.RWMutex
	userID string
}

func (s *userIDSlot) set(id string) {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.userID = id
	s.mu.Unlock()
}

func (s *userIDSlot) get() string {
	if s == nil {
		return ""
	}
	s.mu.RLock()
	id := s.userID
	s.mu.RUnlock()
	return id
}

func withUserIDSlot(ctx context.Context, slot *userIDSlot) context.Context {
	return context.WithValue(ctx, userIDSlotKey{}, slot)
}

func userIDSlotFromContext(ctx context.Context) *userIDSlot {
	if ctx == nil {
		return nil
	}
	slot, _ := ctx.Value(userIDSlotKey{}).(*userIDSlot)
	return slot
}

func userIDFromContext(ctx context.Context) string {
	if p := authz.PrincipalFromContext(ctx); p.IsAuthenticated && p.PublicID != "" {
		return p.PublicID
	}
	return userIDSlotFromContext(ctx).get()
}

type contextLogHandler struct {
	next      slog.Handler
	hasReqID  bool
	hasJobID  bool
	hasUserID bool
}

// NewContextLogHandler wraps next so every *Context log record emitted while a
// request ID, job ID, or authenticated user ID is present in ctx automatically
// carries "request_id", "job_id", and/or "user_id" attributes without duplicating keys.
func NewContextLogHandler(next slog.Handler) slog.Handler {
	if next == nil {
		next = slog.Default().Handler()
	}
	if _, ok := next.(*contextLogHandler); ok {
		return next
	}
	return &contextLogHandler{next: next}
}

// EnsureContextLogger guarantees logger automatically propagates request_id,
// job_id, and user_id from context.Context. If logger is nil, slog.Default() is wrapped.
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
	var extra [3]slog.Attr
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
	if !h.hasUserID {
		if userID := userIDFromContext(ctx); userID != "" && !recordHasAttr(r, userIDAttrKey) {
			extra[n] = slog.String(userIDAttrKey, userID)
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
		next:      h.next.WithAttrs(attrs),
		hasReqID:  h.hasReqID || attrsHaveKey(attrs, requestIDAttrKey),
		hasJobID:  h.hasJobID || attrsHaveKey(attrs, jobIDAttrKey),
		hasUserID: h.hasUserID || attrsHaveKey(attrs, userIDAttrKey),
	}
}

func (h *contextLogHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	return &contextLogHandler{
		next:      h.next.WithGroup(name),
		hasReqID:  h.hasReqID,
		hasJobID:  h.hasJobID,
		hasUserID: h.hasUserID,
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
