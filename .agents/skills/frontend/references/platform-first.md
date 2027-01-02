# Platform First
> Prefer native HTML, CSS, and Baseline browser APIs so Momiji ships minimal client JavaScript.

**Read when:** Building dialogs, popovers, forms, disclosures, layouts, tooltips, ruby readings, timestamps, or choosing between custom React code and a UI dependency.

## Rules

**JS budget:** (1) HTML/CSS → (2) native browser API → (3) React state or a headless library — check native platform features before reaching for JavaScript state, listeners, or packages.

| UI Need | Reach for | Not this |
|---|---|---|
| Modals & transient overlays | Native `<dialog>` for modals and `popover="auto"` / `popover="manual"` for transient overlays and menus. | Re-implementing modals, drawers, disclosures, or tooltips out of `<div>` elements with portal/focus hacks. |
| Disclosures, readings & dates | `<details>` / `<summary>` for disclosures, `<ruby>` / `<rt>` for kanji readings, and `<time datetime>` for dates. | Building custom accordion toggles, positioned furigana spans, or JS-formatted date wrappers without semantic tags. |
| Forms & validation | `<form>` with native constraint validation (`required`, `pattern`, `type`, `min`/`max`); React 19 `action`/`useActionState` for async mutations and uncontrolled inputs + `FormData` for simple reads. | Mirroring every input in `useState` or running custom validation effects when native submit handling suffices. |
| Visual state & layout | CSS: `:has()`, container queries (`@container`), `:user-invalid`, `[aria-expanded]`, and `:popover-open`. | Toggling extra JS classes or computing layout breakpoints with `ResizeObserver` / `matchMedia` for CSS-solvable UI. |
| Browser feature support | Baseline Widely/Newly available features with graceful `@supports` or progressive fallbacks (check `modern-web-guidance` for details). | Shipping heavy polyfills unconditionally or assuming cutting-edge APIs work without fallback. |
| Widgets beyond native HTML | `react-aria-components` only where native HTML falls short (searchable combobox, roving-focus filter strip, IME-safe listbox). | Adopting opinionated styled UI kits (MUI, Tailwind component suites) that fight Momiji's design tokens and CSP. |

```css
@supports not (selector(:popover-open)) {
  [popover][data-open='true'] { display: block; }
}
```

**See also:** [component-design.md](./component-design.md) · [accessibility-i18n.md](./accessibility-i18n.md) · [FRONTEND.md](../../../../docs/architecture/FRONTEND.md)
