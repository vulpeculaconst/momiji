# Frontend Gotchas
> Hard-won React 19, TanStack Query, dialog/IME, and CSP footguns in Momiji, plus easy-to-miss UI conventions.

**Read when:** Editing forms, modals, popovers, query/mutation hooks, keyboard shortcuts, or drag-and-drop lists in `web/`.

## Runtime, Browser & Library Footguns
| Symptom / Trigger | Cause | Fix |
|---|---|---|
| `Maximum update depth exceeded` or hang in `useEffect` calling `mutation.reset()` | Inline `query.data?.items ?? []` creates a new array reference on every render | Define module-level `EMPTY_*` constants (e.g. `const EMPTY_ITEMS: Item[] = []`) as fallbacks for query data |
| Dialog/editor draft resets on refetch, or failed optimistic overrides linger until close | Unconditional draft resets on query refetches, or missing error/settled cleanup | Gate resets on `open: true -> false` (`wasOpenRef`), dirty state, pending mutations (`isPending`), or an explicit `resetKey`; clear optimistic overrides on `onError`/`onSettled` |
| Implicit `<form>` submit or stray study hotkey fires mid-IME composition (WebKit `keyCode === 229`) | `Enter` or global shortcut handlers run without checking IME composition state | Guard global shortcuts against `event.isComposing \|\| event.keyCode === 229 \|\| event.defaultPrevented`; inside a `<form>`, call `event.preventDefault()` alongside `isImeComposingEvent` |
| `@dnd-kit` `<SortableList>` violates CSP, drops screen-reader feedback, or overflows at `375px` | Inline `style={...}` transforms, missing `announcements`, or forced single-row layouts at `375px` | Apply `--dnd-transform`/`--dnd-transition` via `useLayoutEffect` CSSOM, add localized `announcements` and `aria-live` step feedback, and use `375px` two-band wrapping |
| Popover clipped by ancestor `overflow`, or dismissing a popover closes the parent `<dialog>` | Overflow-clipped nesting inside `<dialog>`, or unguarded `<dialog>` backdrop clicks while a popover is open | Render popovers in the Top Layer (`popover="manual"`) and guard `<dialog>` backdrop clicks when a descendant `[popover]:popover-open` is active |
| Custom `<Popover.Content className="...">` stays visible when closed, or clips on short viewports | Unconditional `display: grid`/`flex` overrides `.momiji-popover-panel { display: none }`, or `100dvb` inside `position-area` exceeds available space | Scope `display: grid`/`flex` to `&:where(:popover-open, .\:popover-open, [data-open="true"])`, and clamp `position-area` with `max-block-size: calc(100% - var(--space-2))` |
| Focus drops to `document.body` after toggling a control | Mode toggle unmounted its trigger | Restore focus via a user-triggered ref guard ([accessibility-i18n.md](./accessibility-i18n.md)) |
| SW install caches 200+ CJK fonts or captures `/api`/`/healthz` | `.woff`/`.woff2` in Workbox `globPatterns` or missing `navigateFallbackDenylist` | Remove font globs from `globPatterns` and add `/api`/`/healthz` to `navigateFallbackDenylist` ([styling-csp.md](./styling-csp.md)) |

```tsx
const EMPTY_ITEMS: Item[] = [];
const wasOpenRef = useRef(open);
useEffect(() => {
  if (wasOpenRef.current && !open) { mutation.reset(); resetDraft(); }
  wasOpenRef.current = open;
}, [open, mutation, resetDraft]);
```

```tsx
if (event.isComposing || event.keyCode === 229 || event.defaultPrevented) return;
// Inside a <form> onKeyDown handler for Enter:
if (event.key === "Enter" && isImeComposingEvent(event)) event.preventDefault();
```

## Easy-to-Miss UI Conventions
- **Sticky modal footer:** Wrap both `<ModalDialog.Body>` and `<ModalDialog.Footer>` inside the `<form>`, placing `Save`/`Cancel` in `<ModalDialog.Footer>` (never at the bottom of scrollable body content below the fold).
- **Inline field errors:** Wire field errors with `role="alert"` (`FormField.Error`, `FieldErrorText`, `CollectionFieldError`); suppress redundant top-level `"Please check the highlighted fields."` banners when every `422 validation.failed` issue is shown inline.
- **Zero-shift clear controls:** Pin clear controls inside fields with zero layout shift—inset `×` in `FormField.Input`/`Textarea`, and trailing `Clear` text inside `TokenChipInput` (never an `×` clear icon alongside per-chip `×` buttons).
- **Readings & glyphs:** Format canonical and custom readings with `formatReadingDisplay` dot notation (`た.べます`, never mixed formats like `た.べる` vs. `た（べます）`), omit redundant `Kun`/`On` labels on kana chips, and avoid repeating a kanji glyph beside an emblem already showing it.
- **Checkboxes:** Reuse `.check-row` (`web/src/styles/components/primitives.css`) for carved squircles, `44×44px` hitboxes, dashed `:disabled`, and `forced-colors` `Highlight`—never custom `<input type="checkbox">` wrapper classes with raw browser checkboxes.

**See also:** [styling-csp.md](./styling-csp.md) · [accessibility-i18n.md](./accessibility-i18n.md) · [testing.md](./testing.md)
