# Frontend Testing
> Standards for writing focused, high-signal tests across `packages/core`, `packages/react`, and `web`.

**Read when:** adding or modifying tests, fixing a frontend bug, implementing a new component/hook/view, or reviewing PR test coverage.

## Testing Layers

| Layer | Scope | Tooling | Focus |
|---|---|---|---|
| **Unit** | `packages/core` / pure logic | Vitest | Pure functions, reducers, parsers, formatters |
| **Component** | `web/src/ui/`, small feature pieces | Testing Library + `@testing-library/user-event` | Accessible behavior; query by role, label, or text only |
| **Integration** | Feature views | Testing Library + MSW (`fetch` boundary) | Full user flows with realistic HTTP responses |
| **Accessibility** | Primitives & each view's main states | `vitest-axe` (axe-core) | Zero violations across default, error, empty, and modal states |

## Rules

- **Risk-first coverage:** Follow the edge/failure/adversarial priority in [ENGINEERING.md](../../../../docs/architecture/ENGINEERING.md) before a lean happy path—cover Japanese IME composition, long German strings, `375px` narrow layout, `401`/`403`/`422`/`5xx`, offline states, and request races/stale responses instead of bloated tests that re-assert framework or static markup behavior.
- **Bug regression tests:** Add a failing-then-passing regression test for every bug fix proving the old failure cannot return.
- **Test colocation:** Place `<Unit>.test.{ts,tsx}` directly beside its source unit instead of feature-wide mega files; keep `web/src/__tests__/` strictly for shared Vitest setup and stubs.
- **Accessible queries:** Query by role, label, or visible text (`getByRole`, `getByLabelText`) — not `getByTestId`, CSS classes, DOM structure, or internal state/hooks.
- **Realistic interactions:** Use `@testing-library/user-event` for typing, focus, keyboard, and clicks; reserve `fireEvent` solely for low-level events such as IME `compositionStart`/`compositionEnd`.
- **MSW at the `fetch` boundary:** Intercept HTTP requests with MSW in feature view integration tests (not `vi.mock('./api')` or mocking internal modules).
- **Async assertions:** Await UI updates and post-MSW callbacks/navigation (`onClose`, router location) with `findBy*` or `waitFor` — never arbitrary sleeps/`setTimeout` or synchronous assertions immediately after an MSW request-capture check.
- **Accessibility & behavior assertions:** Run `vitest-axe` across default, error, empty, and modal states on primitives and views; assert observable behavior and contracts (not brittle snapshots).

### Performance & Environment Hygiene

- **Leaf UI imports in tests**: Import primitives from leaf directories under `web/src/ui/` instead of the `web/src/ui` barrel so isolated workers avoid evaluating unrelated primitives.
- **Node environment for pure tests**: Add `// @vitest-environment node` on line 1 of DOM-free tests under `web/`.
- **Root-cwd portability**: Tests run both from repo root (`npm run test`) and from `web/`; never assume `process.cwd()` equals `web/`.
- **Centralized test shims**: Keep shared jsdom polyfills and `axe-core` config in `web/src/__tests__/setup.ts` (never duplicate them in test files). When a library disables runtime style injection for strict CSP (e.g., TipTap `injectCSS: false`), ensure required rules live in static component CSS *and* minimally in `setup.ts` while keeping Vitest `css: false`.
- **Zero stderr warnings/callouts**: Treat jsdom `Not implemented`, third-party CSS warnings, and Vitest environment callouts as defects to fix cleanly.
- **Parallel CPU contention**: If unconstrained Vitest hits 5s jsdom timeouts under heavy parallel CPU load, re-run with `npm --workspace @momiji/web run test -- --maxWorkers=2`.

### Security Tests

Cover these whenever a unit handles user data, URLs, auth, or dynamic rendering:

- **XSS / text-only rendering:** user-provided strings (e.g., `<img src=x onerror=...>`) render strictly as text — no `dangerouslySetInnerHTML`, no raw HTML injection.
- **URL sanitization:** unsafe schemes (`javascript:`, `data:`) are rejected or stripped before rendering `href`/`src`.
- **Strict CSP:** no inline `style=` attributes emitted anywhere in rendered DOM.
- **Auth fail-closed:** `401`/`403` and expired-session responses clear or withhold protected UI without leaking stale data.
- **No leaked PII:** no emails, tokens, or user secrets persisted to unexpected `localStorage`, `sessionStorage`, or logs.

```ts
// Fail-closed 401 check via MSW at the fetch boundary
server.use(http.get('/api/v1/decks', () => new HttpResponse(null, { status: 401 })));
render(<DecksView />);
expect(await screen.findByRole('alert')).toHaveTextContent(/sign in/i);
expect(screen.queryByText('Stale Deck')).not.toBeInTheDocument();
```

```tsx
// XSS text-only rendering + strict CSP check
const payload = '<img src=x onerror=alert(1)>';
const { container } = render(<NotePreview text={payload} />);
expect(screen.getByText(payload)).toBeInTheDocument();
expect(container.querySelector('img')).toBeNull();
expect(container.querySelector('[style]')).toBeNull();
```

**See also:** [file-structure.md](./file-structure.md) · [accessibility-i18n.md](./accessibility-i18n.md) · [gotchas.md](./gotchas.md)
