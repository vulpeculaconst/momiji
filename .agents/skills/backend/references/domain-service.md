# Domain & Service Authoring
> Pure `internal/<feature>/` modeling with explicit `authz.Actor`, deterministic clocks, and optimistic compute-before-write orchestration.

**Read when:** Implementing entities, value objects, domain state transitions, or service methods under `internal/<feature>/`.

## Rules

- **Invariants at boundaries:** enforce rules in constructors and transition methods (`NewCard`, `ApplyReview`), not scattered across handlers, services, and SQL mappers.
- **Explicit actor & scope check:** pass `actor authz.Actor` explicitly to every authenticated service method and check scopes with `authz.RequireScope` (preserves `ErrInsufficientScope` and `MissingScopeError`; never pull actors from `context.Context` or collapse missing scopes to `ErrForbidden`).
- **Split optional auth:** use separate public vs authenticated methods (`ListPublic` vs `ListForActor`) instead of branching on a zero/nullable `Actor`.
- **Compute before write:** run business logic and external computation (e.g., FSRS-6 scheduling in `internal/fsrs`) purely in memory, then call one atomic `store.<Write>(ctx, outcome)` guarded by `expected_version` CAS. Never interleave CPU-heavy work, policy checks, or external calls inside a DB transaction.
- **Deterministic injections:** inject `Clock func() time.Time` (always normalized to `.UTC()`) and `IDGen func() string` instead of calling `time.Now()` or `rand`/`uuid` directly.
- **Pure domain structs:** zero `json`, `db`, `doc`, or validation framework tags in `internal/<feature>/`. Return domain sentinel or typed errors for rule violations, conflicts, and cross-tenant misses.

### Compute-Before-Write Flow (`SubmitReview`)

```go
// SubmitReview grades a card and persists the updated state and review log atomically.
func (s *Service) SubmitReview(
	ctx context.Context,
	actor authz.Actor,
	req SubmitReviewRequest,
) (ReviewOutcome, error) {
	if err := authz.RequireScope(actor, authz.ScopeReviewsWrite); err != nil {
		return ReviewOutcome{}, err
	}
	card, err := s.store.GetCardForUser(ctx, actor.UserID(), req.CardID)
	if err != nil {
		return ReviewOutcome{}, err
	}
	now := s.clock().UTC()
	next, err := s.scheduler.Schedule(card.State, req.Rating, now)
	if err != nil {
		return ReviewOutcome{}, err
	}
	outcome := ReviewOutcome{
		CardID:          card.ID,
		UserID:          actor.UserID(),
		ExpectedVersion: card.Version,
		Rating:          req.Rating,
		NextDue:         next.Due,
		State:           next,
		LoggedAt:        now,
	}
	if err := s.store.RecordReview(ctx, outcome); err != nil {
		return ReviewOutcome{}, err
	}
	return outcome, nil
}
```

`s.store.RecordReview` owns one atomic SQLite transaction: update the card row with `WHERE id = ? AND user_id = ? AND version = :expected_version` (incrementing `version`), insert the review log only if the update succeeds, and return `ErrConflict` (`409` in `httpapi`) when `RowsAffected() == 0` to prevent lost-update races on FSRS state.

**See also:** [auth-authz.md](./auth-authz.md) · [sqlite-storage.md](./sqlite-storage.md) · [errors.md](./errors.md)
