# Concurrency & Lifecycle
> Graceful shutdown, bounded Argon2id concurrency, bounded maps, and timer hygiene for Momiji's Go server.

**Read when:** Spawning goroutines, writing shutdown logic, adding rate limiters or caches, guarding CPU-heavy work (Argon2id), or calling SQL/HTTP I/O.

## Rules

- **Propagate cancellation to I/O:** pass request `ctx` into `QueryContext`/`ExecContext` and `http.NewRequestWithContext`; never swap it for `context.Background()` in request paths.
- **Shutdown order (`cmd/momiji`):** run HTTP and background maintenance loops (session cleanup, rate-limiter eviction) inside one `errgroup.WithContext`, call `stop()` right after `<-gctx.Done()` so a second `SIGINT` force-exits, drain with `context.WithoutCancel`, then call `store.Close() error` (closes readers before the serialized writer and returns `errors.Join(readersErr, writerErr)`—never `_ = db.Close()`).
- **Background jobs & maintenance:** supervise TTL pruning for transient tables (e.g., expired sessions/handshakes; see `internal/sqlite/migrations/`) and background workers (see `cmd/momiji`) inside `cmd/momiji`'s `errgroup`, driven by `gctx` so shutdown cancels them cleanly before `store.Close()`.
- **Bounded concurrency (Argon2id):** gate expensive work behind a stdlib buffered-channel semaphore (`sem chan struct{}`) with a `ctx.Err()` fast-path, `time.NewTimer`, `defer release()`, and `ErrOverloaded` (mapped to `503` + `Retry-After` in `httpapi`) rather than external semaphore deps or unbounded queueing.
- **Bounded maps:** cap in-memory caches and rate-limiter buckets via `maxEntries`, evicting expired/LRU entries on write or via an owned ticker goroutine (`time.NewTicker` + `defer ticker.Stop()`).
- **Timer hygiene:** never call `time.After(...)` inside loops or selects (leaks timers until they fire); reuse `time.NewTimer` with `timer.Reset` and `defer timer.Stop()`.

### Graceful Shutdown (`cmd/momiji`)

```go
ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
defer stop()

g, gctx := errgroup.WithContext(ctx)
g.Go(func() error {
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
})
g.Go(func() error {
	<-gctx.Done()
	stop() // restore default signal handling so a second SIGINT force-exits immediately
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(gctx), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
})

return errors.Join(g.Wait(), store.Close())
```

### Bounded Semaphore (Argon2id Guard)

```go
// WithSlot waits briefly for a hashing slot and always releases it before returning.
func (h *Hasher) WithSlot(ctx context.Context, fn func() error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	timer := time.NewTimer(h.acquireTimeout)
	defer timer.Stop()

	select {
	case h.sem <- struct{}{}:
		defer func() { <-h.sem }()
		return fn()
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return ErrOverloaded
	}
}
```

**See also:** [http-transport.md](./http-transport.md) · [sqlite-storage.md](./sqlite-storage.md) · [security-hardening.md](./security-hardening.md)
