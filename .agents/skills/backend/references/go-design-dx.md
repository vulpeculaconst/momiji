# Go Design & Internal API DX
> Momiji's Go internal package API conventions: narrow consumer ports, explicit wiring, value safety, and naming.

**Read when:** Designing Go interfaces, constructors, method signatures, value types, package names, or deciding when to split a large file.

## Rules

- **Narrow consumer ports:** accept 1–3 method consumer-defined interfaces named by capability (`Store`, `Hasher`; `-er` for single-method interfaces); return concrete structs (`NewService(...) *Service`). Never define generic `Repository[T]`, god-interfaces, or `I`-prefixed names (`IDeckStore`).
- **Explicit wiring & `nil`-dep panics:** inject required dependencies explicitly in constructors—no package globals, no `init()` side effects, and no functional options hiding required deps. Panic fast on `nil` required deps (e.g., `if store == nil { panic("deck: nil store") }`, same for `clock`).
- **Request/result structs:** use cohesive `(ctx context.Context, req XRequest) (XResult, error)` signatures for operations with 2+ inputs instead of stacked positional primitives; reserve functional options (`Option`) for genuinely optional config.
- **Invariant & boundary safety:** protect invariant-bearing value types with unexported fields and validating constructors (`NewTitle(raw string) (Title, error)`); clone slices/maps (`slices.Clone`, `maps.Clone`) when ownership crosses boundaries.
- **Naming:** avoid package stutter (`deck.Service`, `srs.Scheduler`) and use short, consistent 1–2 letter receivers (`s`, `d`), never `this`/`self`.
- **File layout & size:** name files after their concept (`deck.go`, `enrollment.go`, `errors.go`); never create `utils.go`, `helpers.go`, `common.go`, `models.go`, or `types.go`. Split files around `~200–300` lines or when a file holds `>3` distinct concerns (do not pre-split tiny helpers).
- **Doc comments:** start every exported symbol's doc comment with its exact name (`// Service manages ...`), documenting contract, invariants, and ownership rather than restating the signature.

```go
// Store persists decks for Service.
type Store interface {
	GetByID(ctx context.Context, id string) (Deck, error)
	Save(ctx context.Context, d Deck) error
}

// NewService constructs a Service with required dependencies.
func NewService(store Store) *Service {
	if store == nil {
		panic("deck: nil store")
	}
	return &Service{store: store}
}

// Rename updates a deck's title after validating ownership and invariants.
func (s *Service) Rename(ctx context.Context, req RenameRequest) (RenameResult, error) { /* ... */ }
```

**See also:** [architecture-boundaries.md](./architecture-boundaries.md) · [domain-service.md](./domain-service.md) · [errors.md](./errors.md)
