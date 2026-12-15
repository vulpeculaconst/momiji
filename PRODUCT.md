# Product

<!-- impeccable:product-schema 1 -->

## Platform

web (PWA with offline-capable SRS review queue, plus shared TypeScript core ready for future mobile clients)

## Users

- **Primary**: University Japanese students (beginners through advanced) learning Kanji, radicals, readings, and written form across coursework.
- **Secondary**: Instructors and self-directed learners curating course-aligned collections, custom meanings, readings, phonetic notes, and mnemonics.

## Product Purpose

Momiji is a multi-user Kanji & Radical Spaced Repetition System (SRS) built for university Japanese coursework and multi-source self-study. It combines dependency-ordered character understanding, stroke-order writing practice, personal mnemonics, and calm active recall in one study workspace—tracking canonical learner knowledge across university classes, external courses, and book-mining decks so already-learned kanji, meanings, and readings are not re-taught from scratch.

## Positioning

Momiji bridges dependency-ordered radical → kanji → compound progression and mnemonic support with university course flexibility and stroke-order practice—without rigid curriculum lock-in or cluttered power-user setup. Default collections introduce radicals first and unlock Kanji using only learned components, while learners and instructors can author custom course collections and book-mining decks with custom meanings, readings, radicals, phonetic components (形声), and character origins/etymology, plus fast radical lookup.

## Operating Context

Three first-class study scenes:

1. **Desktop**: Keyboard/typing recall, authoring course entries, exploring radical/phonetic/etymology links, and writing mnemonics.
2. **Mobile (on-the-go)**: Quick review sessions between lectures and commutes, including offline-capable PWA review queues synced when back online.
3. **Tablet (stylus/touch)**: Practicing Kanji writing following proper stroke order.

## Capabilities and Constraints

- Go stdlib (`net/http`), hardened split SQLite WAL pools (`modernc.org/sqlite`, `sqlc`, `goose`), Huma v2 OpenAPI 3.1 JSON API (`api/openapi.yaml`), DOM-free `@momiji/core`, and React 19 + Vite PWA embedded into a single static Go binary.
- Zero external CDNs; strict static CSP (`script-src 'self'`, `style-src 'self'`, `font-src 'self'`, `worker-src 'self'`, `manifest-src 'self'`, `form-action 'self'`, `base-uri 'none'`).
- Bilingual `en` / `de` client UI catalogs (`@momiji/core` via `i18next` with parity tests) alongside SQLite-backed `lang="ja"` Kanji, radical, and `<ruby>` furigana study content.
- Configurable SRS recall starting with flip & 4-grade FSRS self-review (Again / Hard / Good / Easy), extensible for offline review syncing, typed recall, and stroke-order drawing.
- Progressive, accessible web standards (native HTML first, selective headless `react-aria-components` where warranted) with zero dependency on inline scripts or unsafe script evaluation.

## Brand Commitments

- Name: **Momiji (紅葉)**.
- Existing mark: standalone maple-leaf emblem at `web/src/icons/momiji-mark.svg`.
- Brand color thread: autumn maple red (`紅葉`).
- Tone: calm academic trustworthiness—no emojis used as UI icons, and no fake gamified stats or decorative sparklines.

## Evidence on Hand

- Architecture, configuration, and baseline setup exist in `README.md`, `AGENTS.md`, `docs/architecture/BACKEND.md`, `docs/architecture/FRONTEND.md`, `docs/design/DESIGN.md`, `web/src/icons/*.svg`, and `packages/core/src/i18n/locales/{en,de}/`.
- No live course database, student usage metrics, or user testimonials exist yet; demonstration Kanji and radical entries in design explorations are synthetic.

## Product Principles

1. **Legibility under stroke density comes first**: High-stroke Kanji and `<ruby>` furigana remain crisp and unobstructed across viewports.
2. **Structure illuminates without locking out**: Dependency order guides learning while preserving instructor and student flexibility for university courses.
3. **First-class across keyboard, thumb, and stylus**: Desktop authoring/typing, one-handed mobile review, and tablet stroke-order practice share one coherent product.
4. **Calm active recall over gamified noise**: Keep study sessions focused and trustworthy without decorative clutter.
5. **Offline-ready resilience & strict security**: Embedded single-binary PWA, OpenAPI-typed JSON contracts, strict static CSP, and self-hosted assets with zero external CDNs.

## Accessibility & Inclusion

- WCAG 2.1 AA minimum (`>= 4.5:1` body text, `>= 3:1` large text, UI controls, and focus indicators).
- Full keyboard navigation with Japanese IME-safe shortcuts (`isComposing` / `keyCode === 229` guards).
- `>= 44×44px` interactive touch targets for mobile and stylus operation.
- Explicit support for `forced-colors: active` and `prefers-reduced-motion`.
- Bilingual `en`/`de` interface with properly tagged `lang="ja"` `<ruby>` furigana markup.
