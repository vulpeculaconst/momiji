# Accessibility & Internationalization
> Keep Momiji keyboard-navigable, screen-reader-clear, responsive, and fully localized across `en` and `de`.

**Read when:** Adding or editing UI components, forms, focus/keyboard handling, animations, responsive styles, error messages, or copy under `web/src/` or `packages/core/src/i18n/`.

## Accessibility, Focus & IME

- **Semantic HTML first:** Use native elements (`<button>`, `<dialog>`, `<details>`, `<ruby>`, `<time>`, landmarks) over clickable `<div>`/`<span>` controls; add ARIA only when native semantics fall short (without duplicating native roles or states).
- **Keyboard & focus visibility:** Preserve visible high-contrast `:focus-visible` outlines and complete `Tab`/`Shift+Tab`/`Escape`/arrow navigation paths without keyboard traps.
- **Focus restoration:** Manage focus explicitly on mount/unmount; restore focus via a ref guard when closing a view, canceling a mode, or unmounting a trigger (never drop focus to `<body>`).
- **Live announcements:** Announce async status via `aria-live` (`document.ariaNotify` plus polite/assertive live regions for `ToastProvider.tsx` toasts) and mark inline field errors with `role="alert"` (`FormField.Error`, etc.); reserve assertive regions for urgent failures, not routine info.
- **Touch targets & contrast:** Keep interactive targets at least `44×44px`, avoid color-only state cues, and follow the `forced-colors` and `prefers-reduced-motion` rules in [styling-csp.md](./styling-csp.md).
- **Narrow-viewport reflow:** Verify reflow at `375px` mobile width with zero horizontal overflow or truncated essential labels; use logical CSS properties and wrapping instead of fixed pixel widths.
- **Japanese IME guard:** Guard global shortcuts and `Enter` submits during IME composition so kana/kanji input never fires review shortcuts or premature submits (details in [gotchas.md](./gotchas.md)).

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

## i18n Plumbing & Formatting

- **Localized copy catalog:** Store all static UI copy—including `aria-label`s, titles, and error copy—in `packages/core/src/i18n/locales/{en,de}/*.json` and render via `react-i18next`.
- **Locale parity:** Keep `en` and `de` catalogs in 100% key, `{{placeholder}}`, rich-tag, and `_one`/`_other` plural parity (enforced by `packages/core/src/i18n/locales.test.ts`).
- **Inline markup:** Render inline styled terms, links, or `<code>` tags via `<Trans>` in TSX—never raw HTML (`<strong>`, `<br>`, `<a href>`, etc.) inside translation JSON.
- **API error mapping:** Resolve backend `APIError` codes and `422` field issues through `packages/core/src/i18n/errors.ts` (`resolveApiErrorTranslation` → `"common:err.generic"`; `resolveValidationIssueTranslation` → `"common:err.validation.invalid"`)—never display raw backend codes/messages or ad-hoc view error maps.
- **Locale-aware numbers:** Format visible decimals, timers, and compact intervals via `Intl.NumberFormat(locale)`—never raw `.toFixed()` or hardcoded `.` separators. For user-facing decimal inputs, use integer percentages (`70–97%`) or `type="text" inputMode="decimal"` formatted with `Intl.NumberFormat` accepting both `.` and `,` (not `<input type="number">`, which Chromium formats using the OS locale and ignores `<html lang>`).

Inline markup via `<Trans>` instead of raw HTML in locale JSON:

```tsx
// JSON: { "hint": "Review <kanji>{{glyph}}</kanji> with <openapi/>." }
<Trans
  i18nKey="study:hint"
  values={{ glyph }}
  components={{ kanji: <span lang="ja" />, openapi: <code /> }}
/>
```

## Copy & Localization Craft

- **German text expansion:** Allow horizontal room and wrapping in tight controls, buttons, tabs, and badges rather than sizing strictly to English single-line copy.
- **Concise verb labels:** Keep button labels to 1–2 word verbs (`Save` / `Speichern`, `Review`, `Learn`, `Guide`, `Add synonym`) when surrounding context is clear, rather than repeating section or page titles (`Save SRS settings`, `Review this deck`, `Add to selection (bypass lock)`).
- **Plain language & idiomatic German:** Write UI labels, hints, and MDX guides for everyday learners (demote internal terms like `FSRS-6`, `facet`, `IANA`, `rollover`, `jitter`). Use idiomatic German instead of literal EN→DE calques (`hinzufügen` / `Lernbereich` / `Aufdeckkarten`, not `einschreiben` / `Lernregal` / `Flip-Modus`).

**See also:** [`./gotchas.md`](./gotchas.md) · [`./testing.md`](./testing.md) · [`FRONTEND.md`](../../../../docs/architecture/FRONTEND.md)
