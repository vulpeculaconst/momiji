# Accessibility & Internationalization
> Keep Momiji keyboard-navigable, screen-reader-clear, responsive, and fully localized across `en` and `de`.

**Read when:** Adding or editing UI components, forms, focus/keyboard handling, animations, responsive styles, error messages, or copy under `web/src/` or `packages/core/src/i18n/`.

## Rules
| Do | Don't |
|---|---|
| Use semantic HTML (`<button>`, `<dialog>`, `<details>`, `<ruby>`, `<time>`, landmarks) first; add ARIA only when native semantics fall short | Build clickable `<div>`/`<span>` controls or duplicate native roles and states with redundant ARIA |
| Preserve visible `:focus-visible` outlines and complete `Tab`/`Shift+Tab`/`Escape`/arrow keyboard navigation paths | Remove focus outlines without an equivalent high-contrast `:focus-visible` indicator or introduce keyboard traps |
| Manage focus explicitly on mount/unmount; restore focus via a ref guard when a mode toggle unmounts its trigger | Drop focus to `<body>` after closing a view, canceling a mode, or unmounting the active control |
| Announce async status via `aria-live` (`document.ariaNotify` + polite/assertive live regions for `ToastProvider.tsx` toasts) and mark inline field errors with `role="alert"` (`FormField.Error`, etc.) | Leave toast updates or validation failures visual-only, or spam assertive regions for routine info |
| Provide adequate interactive target sizes; honor `@media (prefers-reduced-motion: reduce)` and `@media (forced-colors: active)` | Ship cramped hit areas, unguarded motion, or color-only state cues that fail in forced colors |
| Verify reflow at `375px` mobile width with zero horizontal overflow or crushed text (prefer logical CSS properties and wrapping) | Lock fixed pixel widths that overflow narrow viewports or truncate essential labels |
| Guard global shortcuts and `Enter` submits for Japanese IME composition (details in `./gotchas.md`) | Fire review shortcuts or submit forms while composing kana or kanji |
| Store all static UI copy in `packages/core/src/i18n/locales/{en,de}/*.json` and render via `react-i18next` | Hard-code user-facing strings, `aria-label`s, titles, or error copy in JSX/TS |
| Keep `en` and `de` catalogs in 100% key, `{{placeholder}}`, rich-tag, and `_one`/`_other` plural parity (`packages/core/src/i18n/locales.test.ts` enforces this) | Add a key, placeholder, tag, or plural form to one locale without updating the other |
| Use `<Trans>` components in React TSX for inline styled terms, links, or `<code>` tags | Put raw HTML (`<strong>`, `<br>`, `<a href>`, etc.) inside translation JSON |
| Resolve backend `APIError` codes and `422` field issues via `packages/core/src/i18n/errors.ts` (`resolveApiErrorTranslation` → `"common:err.generic"`; `resolveValidationIssueTranslation` → `"common:err.validation.invalid"`) | Display raw backend error codes/messages directly or create ad-hoc error maps in views |
| Allow horizontal room and wrapping for long German string expansion in tight controls, buttons, tabs, and badges | Size controls tightly to English copy length or assume single-line labels never expand |
| Keep button labels as short as needed—prefer 1–2 word verbs (`Save` / `Speichern`, `Review`, `Learn`, `Guide`, `Add synonym`) when surrounding context is clear | Repeat section or page titles inside buttons (`Save SRS settings`, `Review this deck`, `Add to selection (bypass lock)`) |
| Write UI labels, hints, and MDX guides in plain language for everyday learners (demote internal terms like `FSRS-6`, `facet`, `IANA`, `rollover`, `jitter`), and write idiomatic German rather than literal EN→DE calques (`hinzufügen` / `Lernbereich` / `Aufdeckkarten`, not `einschreiben` / `Lernregal` / `Flip-Modus`) | Leak algorithm/database jargon into primary copy or ship robotic word-for-word translations |
| Format visible decimals, timers, and compact intervals via `Intl.NumberFormat(locale)` (never raw `.toFixed()`). For decimal inputs, prefer integer percentages (`70–97%`) or `type="text" inputMode="decimal"` formatted with `Intl.NumberFormat` and accepting both `.` and `,` | Rely on `<input type="number">` for user-facing decimals (Chromium formats it using the OS locale, ignoring `<html lang>`) or hardcode `.` decimal separators |

Focus restoration when a mode toggle unmounts its trigger:

```tsx
const triggerRef = useRef<HTMLButtonElement>(null);
const shouldRestoreFocus = useRef(false);

const enterMode = () => {
  shouldRestoreFocus.current = true;
  setIsEditing(true);
};

useEffect(() => {
  if (!isEditing && shouldRestoreFocus.current) {
    shouldRestoreFocus.current = false;
    triggerRef.current?.focus();
  }
}, [isEditing]);
```

Inline markup via `<Trans>` instead of raw HTML in locale JSON:

```tsx
// JSON: { "hint": "Review <kanji>{{glyph}}</kanji> with <openapi/>." }
<Trans
  i18nKey="study:hint"
  values={{ glyph }}
  components={{ kanji: <span lang="ja" />, openapi: <code /> }}
/>
```

## Checklist
- [ ] Native semantic HTML is used first; ARIA is added only where native semantics fall short.
- [ ] Every interactive element is keyboard-reachable with a visible `:focus-visible` indicator and no traps.
- [ ] Focus moves intentionally on mount/open and restores to the trigger on unmount/close (ref guard when unmounted).
- [ ] Transient status updates use live regions / `document.ariaNotify`; inline field errors use `role="alert"` (e.g. `FormField.Error`).
- [ ] Interactive targets are adequately sized; styles honor `prefers-reduced-motion: reduce` and `forced-colors: active`.
- [ ] UI reflows cleanly at `375px` with zero horizontal overflow, crushed text, or clipped German copy.
- [ ] Global shortcuts and `Enter` submits guard Japanese IME composition (see `./gotchas.md`).
- [ ] Zero hard-coded user-facing strings; all static copy lives in `packages/core/src/i18n/locales/{en,de}/*.json` with `<Trans>` instead of raw HTML.
- [ ] `en`/`de` catalogs pass `packages/core/src/i18n/locales.test.ts` (key, `{{placeholder}}`, rich-tag, and `_one`/`_other` plural parity).
- [ ] Backend `APIError` codes and `422` field issues resolve through `resolveApiErrorTranslation` / `resolveValidationIssueTranslation` with safe fallbacks.
- [ ] `vitest-axe` automated accessibility pass runs cleanly on all new or changed UI.
- [ ] Button labels stay concise (1–2 words where context is clear); UI/guide copy avoids dev/algorithm jargon and literal EN→DE calques.
- [ ] Visible decimals/intervals use `Intl.NumberFormat(locale)`; decimal inputs avoid `<input type="number">` (use integer `%` or `inputMode="decimal"` accepting `.` and `,`).

**See also:** [`./gotchas.md`](./gotchas.md) · [`./testing.md`](./testing.md) · [`./platform-first.md`](./platform-first.md) · [`FRONTEND.md`](../../../../docs/architecture/FRONTEND.md)
