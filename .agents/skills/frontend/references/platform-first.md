# Platform First
> Prefer native HTML, CSS, and Baseline browser APIs so Momiji ships minimal client JavaScript.

**Read when:** Building dialogs, popovers, forms, disclosures, layouts, tooltips, ruby readings, timestamps, or choosing between custom React code and a UI dependency.

## Rules
| Do | Don't |
|---|---|
| Follow the **JS budget** ladder: (1) HTML/CSS → (2) native browser API → (3) React state or a headless library. | Reach for JavaScript state, listeners, or packages before checking native platform features. |
| Use native `<dialog>` for modals and `popover="auto"` / `popover="manual"` for transient overlays and menus. | Re-implement modals, drawers, disclosures, or tooltips out of `<div>` elements with portal/focus hacks. |
| Use `<details>` / `<summary>` for disclosures, `<ruby>` / `<rt>` for kanji readings, and `<time datetime>` for dates. | Build custom accordion toggles, positioned furigana spans, or JS-formatted date wrappers without semantic tags. |
| Use `<form>` with native constraint validation (`required`, `pattern`, `type`, `min`/`max`) and uncontrolled inputs + `FormData`. | Mirror every input in `useState` or run custom validation effects when native submit handling suffices. |
| Drive visual state with CSS: `:has()`, container queries (`@container`), `:user-invalid`, `[aria-expanded]`, and `:popover-open`. | Toggle extra JS classes or compute layout breakpoints with `ResizeObserver` / `matchMedia` for CSS-solvable UI. |
| Compute derived values directly during render (or memoize only when measurably expensive). | Use `useEffect` to synchronize or derive state from props and other state. |
| Target Baseline 2024 / Newly available features with graceful `@supports` or progressive fallbacks (e.g., `popover` feature checks). | Ship heavy polyfills unconditionally or assume cutting-edge APIs work without fallback. |
| Use `react-aria-components` only where native HTML falls short (searchable combobox, roving-focus filter strip, IME-safe listbox). | Adopt opinionated styled UI kits (MUI, Tailwind component suites) that fight Momiji's design tokens and CSP. |

```text
JS budget ladder
1. HTML / CSS           -> semantic element, layout, :has(), @container, :user-invalid
2. Native browser API   -> <dialog>, popover, FormData, constraint validation, Intl
3. React / headless lib -> minimal state or react-aria-components for complex widgets
```

```tsx
function LoginForm({ onSubmit }: { onSubmit: (email: string) => void }) {
  function handleSubmit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const data = new FormData(e.currentTarget);
    onSubmit(String(data.get('email') ?? ''));
  }
  return (
    <form onSubmit={handleSubmit}>
      <input name="email" type="email" required autoComplete="email" />
      <button type="submit">Continue</button>
    </form>
  );
}
```

```css
.field:has(:user-invalid) .error {
  display: block;
}

@supports not (selector(:popover-open)) {
  [popover][data-open='true'] { display: block; }
}
```

## Checklist
- [ ] Every custom widget or JS effect passes the 3-step JS budget ladder (no native HTML/CSS equivalent).
- [ ] Modals, overlays, disclosures, readings, and timestamps use `<dialog>`, `popover`, `<details>`, `<ruby>`, and `<time>`.
- [ ] Forms rely on `<form>`, constraint validation, and `FormData` unless live controlled behavior is required.
- [ ] State-dependent styling uses CSS selectors (`:has()`, `:user-invalid`, `[aria-expanded]`, `:popover-open`, `@container`), with no `useEffect` derived state.
- [ ] Newer Baseline features are guarded with `@supports` or lightweight feature checks, and no styled UI kits were added.
- [ ] `react-aria-components` is reserved strictly for widgets native HTML cannot express cleanly (e.g., combobox, roving-focus strip, IME-safe listbox).

**See also:** [modern-web-guidance](../../modern-web-guidance/SKILL.md) · [component-design.md](./component-design.md) · [accessibility-i18n.md](./accessibility-i18n.md) · [FRONTEND.md](../../../../docs/architecture/FRONTEND.md)
