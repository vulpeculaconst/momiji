# Frontend Gotchas
> Hard-won React 19, TanStack Query v5, dialog/IME, CSP, and Workbox edge cases in Momiji.

**Read when:** Editing forms, modals, popovers, query/mutation hooks, keyboard shortcuts, drag-and-drop lists, or Vite/Workbox PWA config in `web/`.

## Rules
| Do | Don't |
|---|---|
| Define module-level `EMPTY_*` constants (e.g. `const EMPTY_ITEMS: Item[] = []`) as fallbacks for query data passed into `useEffect` hooks that call `mutation.reset()`. | Pass inline `query.data?.items ?? []` into a `useEffect` calling `mutation.reset()`—TanStack Query v5 notifies observers on new refs, causing `Maximum update depth exceeded` and test hangs. |
| Gate dialog resets on an `open: true -> false` transition ref (`wasOpenRef`), guard draft `useEffect` syncs against dirty state or pending reorder/write mutations (`isPending`), and clear local optimistic overrides on mutation `onError`/`onSettled` (not only on close). | Reset drafts unconditionally on query refetches (clobbers unsaved edits or in-flight reorders), or leave failed optimistic overrides visible until a popover/dialog closes. |
| Wrap `<ModalDialog.Body>` and `<ModalDialog.Footer>` inside the `<form>`, placing `Save`/`Cancel` in `<ModalDialog.Footer>` so actions stay sticky. | Put `Save`/`Cancel` at the bottom of scrollable modal body content where they fall below the fold. |
| Wire field errors with `role="alert"` (`FormField.Error`, `FieldErrorText`, `CollectionFieldError`); omit or return `null` from top-level `"Please check the highlighted fields."` banners when every `422 validation.failed` issue is already highlighted inline. | Show a redundant top-level summary banner alongside inline field errors that already cover every `422 validation.failed` issue. |
| Pin clear controls inside fields with zero layout shift (`FormField.Input`/`Textarea` inset `×`; trailing `Clear` text inside `TokenChipInput` to avoid duplicate-`×` ambiguity). | Shift field geometry when a clear control mounts/unmounts, or put an `×` clear icon inside chip inputs that already render `×` per chip. |
| Restore focus explicitly via a user-triggered ref guard when a mode toggle unmounts its trigger (`Edit` ↔ `Save`/`Cancel`, `Manage readings` ↔ `Done`). | Drop focus to `document.body` after toggling a control that unmounts itself. |
| Guard global study keyboard shortcuts against `event.isComposing \|\| event.keyCode === 229 \|\| event.defaultPrevented`; inside a `<form>`, call `event.preventDefault()` alongside `isImeComposingEvent`. | Handle `Enter` or study hotkeys without IME guards—WebKit `keyCode === 229` can fire an implicit form submit mid-composition. |
| Build `@dnd-kit` `<SortableList>` motion with `useLayoutEffect` CSSOM `--dnd-transform`/`--dnd-transition`, localized `announcements`, `aria-live` step feedback, and narrow-container two-band wrapping so `375px` mobile rows stay readable. | Pass `@dnd-kit` transforms via inline `style={...}`, skip screen-reader announcements, or force single-row layouts that overflow or crush text at `375px`. |
| Render popovers in the Top Layer (`popover="manual"`) so ancestor `overflow` cannot clip them, and guard `<dialog>` backdrop clicks when a descendant `[popover]:popover-open` is active. | Nest overflow-clipped popovers inside `<dialog>` or let a click that dismisses an open popover bubble into closing the parent `<dialog>`. |
| Keep `.woff`/`.woff2` out of Workbox `globPatterns` (rely on `vite.config.ts` `CacheFirst` `runtimeCaching`) and keep `navigateFallbackDenylist` excluding `/^\/api(?:\/|$)/` and `/^\/healthz$/`. | Precache `.woff`/`.woff2` in `globPatterns` (200+ CJK subsets installed up front) or let SPA fallback capture `/api` or `/healthz`. |
| Format both canonical and custom readings with `formatReadingDisplay` dot notation (`た.べます`), omit redundant `Kun`/`On` tags on chips where hiragana vs. katakana is already clear, and avoid repeating a kanji glyph in a heading beside an emblem that already displays it. | Mix okurigana formats (`た.べる` vs. `た（べます）`), stamp redundant `Kun`/`On` labels onto kana chips, or duplicate the kanji character in both an emblem and the adjacent title. |
| Scope `display: grid`/`flex` on `<Popover.Content className="...">` to `&:where(:popover-open, .\:popover-open, [data-open="true"])` (it shares the element with `.momiji-popover-panel { display: none }`), and clamp `position-area` popovers with `max-block-size: calc(100% - var(--space-2))` | Put unconditional `display: grid`/`flex` on a custom popover panel class, or use `100dvb` inside `position-area` (can clip below the anchor on short viewports) |
| Reuse `.check-row` (`web/src/styles/components/primitives.css`) for checkboxes to preserve carved squircles, `44×44px` hitboxes, dashed `:disabled`, and `forced-colors` `Highlight` | Create custom `<input type="checkbox">` wrapper classes with raw browser checkboxes |

```tsx
const EMPTY_ITEMS: Item[] = [];
const wasOpenRef = useRef(open);

useEffect(() => {
  if (wasOpenRef.current && !open) {
    mutation.reset();
    resetDraft();
  }
  wasOpenRef.current = open;
}, [open, mutation, resetDraft]);
```

```tsx
if (event.isComposing || event.keyCode === 229 || event.defaultPrevented) {
  return;
}
// Inside a <form> onKeyDown handler for Enter:
if (event.key === "Enter" && isImeComposingEvent(event)) {
  event.preventDefault();
}
```

## Checklist
- [ ] No inline `?? []` fallback feeds a `useEffect` that calls `mutation.reset()`; `EMPTY_*` constants are module-level.
- [ ] Dialog/editor draft resets are gated on `wasOpenRef` (`true -> false`), dirty state, pending mutations (`isPending`), or an explicit `resetKey`; local optimistic overrides clear on `onError`/`onSettled`.
- [ ] Modal `<form>` wraps both `<ModalDialog.Body>` and `<ModalDialog.Footer>`.
- [ ] Inline `422 validation.failed` errors use `role="alert"` and suppress duplicate top-level banners.
- [ ] Clear controls cause zero reflow (`Clear` text inside `TokenChipInput`), and unmounting mode toggles restore focus via a ref guard.
- [ ] Study shortcuts and `<form>` `Enter` handlers guard against IME composition (`isComposing`, `keyCode === 229`, `defaultPrevented`).
- [ ] `<SortableList>` uses CSSOM `--dnd-transform`/`--dnd-transition`, localized `announcements`, `aria-live`, and `375px` two-band wrapping.
- [ ] Popovers inside `<dialog>` use Top Layer and guard backdrop clicks against descendant `[popover]:popover-open`.
- [ ] Workbox excludes `.woff`/`.woff2` from `globPatterns` and excludes `/^\/api(?:\/|$)/` and `/^\/healthz$/` in `navigateFallbackDenylist`.
- [ ] Custom `<Popover.Content>` classes scope `display: grid`/`flex` to open states only and clamp `position-area` height against `100%`; checkboxes reuse `.check-row`.
- [ ] If unconstrained Vitest hits 5s JSDOM timeouts under heavy parallel CPU load, re-run with `npm --workspace @momiji/web run test -- --maxWorkers=2` (see `../SKILL.md`).

**See also:** [styling-csp.md](./styling-csp.md) · [accessibility-i18n.md](./accessibility-i18n.md) · [shared-logic.md](./shared-logic.md) · [testing.md](./testing.md) · [../SKILL.md](../SKILL.md)
