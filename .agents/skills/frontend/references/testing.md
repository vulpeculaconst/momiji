# Frontend Testing
> Standards for writing focused, high-signal tests across `packages/core`, `packages/react`, and `web`.

**Read when:** adding or modifying tests, fixing a frontend bug, implementing a new component/hook/view, or reviewing PR test coverage.

## Rules

| Do | Don't |
|---|---|
| Write edge cases & failure paths first, then regressions, then a lean happy path | Write bloated happy-path tests that re-assert framework or static markup behavior |
| Add a regression test for every fixed bug proving the old failure cannot return | Ship a bug fix without a failing-then-passing reproduction test |
| Colocate `<Unit>.test.{ts,tsx}` directly beside its source unit | Create feature-wide mega test files or drop feature tests in `web/src/__tests__/` |
| Keep `web/src/__tests__/` strictly for Vitest setup and stubs (`setup.ts`, `pwa-register-stub.ts`) | Mix setup helpers, fixtures, or mocks with unrelated test suites |
| Query DOM elements by accessible role, label, or visible text (`getByRole`, `getByLabelText`) | Query by CSS class, DOM structure, or internal implementation state/hooks |
| Use `@testing-library/user-event` for real user flows (typing, focus, keyboard, clicks) | Use `fireEvent` for real interactions (reserve only for low-level events like IME `compositionStart`/`compositionEnd`) |
| Mock HTTP at the `fetch` boundary with MSW for feature view integration tests | Module-mock our own internal modules (`vi.mock('./api')`) when MSW can intercept the request |
| Await async UI changes with `findBy*` or `waitFor` | Use arbitrary sleeps or `setTimeout` delays to wait for state updates |
| Assert observable behavior and contracts | Rely on snapshot tests as the primary assertion |

### Test Priority Order

1. **Edge cases & failure paths first:** empty states, max lengths/limits, invalid input, offline state, `401`/`403`/`422`/`5xx` API errors, request races/stale responses, Japanese IME composition, long German strings, and `375px` narrow layout concerns.
2. **Regression tests:** every fixed bug gets a targeted test reproducing and locking out the original failure.
3. **Lean happy path:** verify the core contract concisely without redundant assertions.

### Testing Layers

| Layer | Scope | Tooling | Focus |
|---|---|---|---|
| **Unit** | `packages/core` / pure logic | Vitest | Pure functions, reducers, parsers, formatters |
| **Component** | `web/src/ui/`, small feature pieces | Testing Library + `@testing-library/user-event` | Accessible behavior; query by role, label, or text only |
| **Integration** | Feature views | Testing Library + MSW (`fetch` boundary) | Full user flows with realistic HTTP responses; never module-mock our own modules |
| **Accessibility** | Primitives & each view's main states | `vitest-axe` (axe-core) | Zero violations across default, error, empty, and modal states |
| **E2E** | Full app | Playwright | Future / out of scope for now |

### Performance & Environment Hygiene

- **Leaf UI imports in tests**: Import primitives from leaf paths (e.g., `../../ui/Toast/ToastProvider`, `../../ui/RichTextEditor`) instead of the `../../ui` barrel so isolated workers don't evaluate all 36 primitives.
- **Node environment for pure tests**: Add `// @vitest-environment node` on line 1 of DOM-free tests under `web/`.
- **Root-cwd portability**: Tests run both from repo root (`npm run test`) and from `web/`; never assume `process.cwd()` equals `web/`.
- **Centralized jsdom/`vmThreads` shims**: Keep shared ProseMirror DOM polyfills, `.ProseMirror { white-space: pre-wrap }`, `HTMLCanvasElement.getContext`, `axe-core` rule config, and `node:stream/web` shims in `web/src/__tests__/setup.ts` (never duplicate them in test files). When a library disables runtime style injection for strict CSP (e.g., TipTap `injectCSS: false`), ensure required rules live in static component CSS *and* minimally in `setup.ts` while keeping Vitest `css: false`.
- **Await post-MSW state transitions**: Wrap assertions on post-response callbacks/navigation (`onClose`, router location) in `waitFor` rather than asserting synchronously right after an MSW request-capture check.
- **Zero stderr warnings/callouts**: Treat jsdom `Not implemented`, ProseMirror CSS warnings, and Vitest environment callouts as defects to fix cleanly.

### Security Tests

Cover these whenever a unit handles user data, URLs, auth, or dynamic rendering:

- **XSS / text-only rendering:** user-provided strings (e.g., `<img src=x onerror=...>`) render strictly as text — no `dangerouslySetInnerHTML`, no raw HTML injection.
- **URL sanitization:** unsafe schemes (`javascript:`, `data:`) are rejected or stripped before rendering `href`/`src`.
- **Strict CSP:** no inline `style=` attributes emitted anywhere in rendered DOM.
- **Auth fail-closed:** `401`/`403` and expired-session responses clear or withhold protected UI without leaking stale data.
- **No leaked PII:** no emails, tokens, or user secrets persisted to unexpected `localStorage`, `sessionStorage`, or logs.

```ts
// Fail-closed 401 check via MSW at the fetch boundary
server.use(
  http.get('/api/v1/decks', () => new HttpResponse(null, { status: 401 })),
);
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

```tsx
// user-event interaction + accessibility check
const user = userEvent.setup();
const { container } = render(<RenameDialog open onSubmit={onSubmit} />);
await user.type(screen.getByLabelText(/deck name/i), '漢字');
await user.click(screen.getByRole('button', { name: /save/i }));
expect(await axe(container)).toHaveNoViolations();
```

## Checklist

- [ ] Edge cases & failure paths covered before happy path (empty, limits, invalid, offline, `401`/`403`/`422`/`5xx`, races, IME, long DE strings, `375px`).
- [ ] Bug fixes include a regression test proving the old failure cannot return.
- [ ] Test file is colocated as `<Unit>.test.{ts,tsx}`; `web/src/__tests__/` holds only setup/stubs.
- [ ] Queries use role/label/text; real user flows use `user-event`; async uses `findBy*`/`waitFor`.
- [ ] HTTP is mocked via MSW at the `fetch` boundary — no mocking of internal app modules.
- [ ] Security checks included where handling user data, URLs, auth, or rendering (text-only, URL schemes, no inline `style=`, fail-closed auth, no PII storage/logs).
- [ ] `vitest-axe` runs on UI primitives and each view's main states.
- [ ] No primary-assertion snapshots, no `setTimeout` sleeps, no implementation-detail assertions.

**See also:** [file-structure.md](./file-structure.md), [accessibility-i18n.md](./accessibility-i18n.md), [gotchas.md](./gotchas.md)
