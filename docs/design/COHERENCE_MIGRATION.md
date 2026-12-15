# Momiji UI Coherence Migration Guide

**Scope**: Slice-by-slice engineering migration of all 8 `web/src/features/*` domains onto the locked Tatsutagawa Folio surface, divider, control-physics, and shared-primitive system established in `docs/design/DESIGN.md`, `web/src/styles/`, and `web/src/ui/`.

Every slice below is **ordered** (to eliminate implicit cross-feature CSS coupling safely) and **independently shippable** (each slice compiles, passes Biome + Vitest + `make check`, and leaves the app visually coherent in Light, Dark, and `forced-colors` modes).

---

## 1. Overview & Locked System Rules

Before editing any feature slice, verify these locked foundation contracts:

### 1.1 Three-Tier Surface Grammar

| Tier | Token / Primitive | Visual Recipe | Intended Use |
| --- | --- | --- | --- |
| **Tier 1 — Unboxed Folio Canvas** | `--color-bg` (`#FAF7F0` Light / `#141413` Dark) | Matte reading ground, zero outer card cage | Page backgrounds (`Home`, `Lexicon`, `KanjiDetail`, `RadicalDetail`, `Settings`, `Collections`, `Bookmarks`, `Attributions`) |
| **Tier 2 — Borderless Tonal Paper Well** | `<Surface variant="well">` (`tone="default"` uses `--color-surface`; `tone="recessed"` uses `--color-surface-recessed`) | Zero border (`border: none`), `box-shadow: none`, `--radius-squircle` / `--radius-squircle-sm`; `@media (forced-colors: active) { border: 1px solid CanvasText; }` | Quiet callouts, mnemonic peeks, notice banners, read-only reference blocks, filter disclosure panels, composer wells, `CopyField` |
| **Tier 3 — Carved Woodblock Card / Interactive Tile** | `<Surface variant="carved">` (static focal) or `<Surface variant="interactive">` (pressable tile/link) | `--color-surface-elevated`, `border-style: solid; border-color: var(--color-border-strong); border-width: var(--border-carved)` (`1.2px 2.2px 2.2px 1.2px`); `interactive` adds `box-shadow: 0 2px 0 var(--detent-neutral)` and `:active` settle (`scale(0.98) translateY(1px)`) | `carved`: `AuthFolioCard`, `.monograph-kanji-halo`; `interactive`: `.scholar-tile-link`, `.monograph-kanji-card`, `.home-jump-link`, `.radical-variant-link`, `.kanji-phonetic-filter-link` |

- **No box-in-box nesting**: Never nest a `1px solid` bordered box inside `ModalDialog` or `.monograph-shell`. On `--color-bg` pages, wells use `tone="default"` (`--color-surface`). Inside elevated overlays/modals (`--color-surface-elevated`), nested wells MUST use `tone="recessed"` (`--color-surface-recessed`: `#F1ECE1` Light / `#141413` Dark) so they never vanish in Dark mode.
- **No River Indigo misuse**: Per `DESIGN.md:52`, Indigo (`--color-indigo*`) is strictly reserved for `2.5px` keyboard `:focus-visible` outlines and **Phonetic** (`phono_semantic`) metadata chips/links. Never use `--color-indigo-soft` or `--color-indigo-border` for info alerts or secret/copy boxes.

### 1.2 Option B2: Flat-Carved Form Fields vs. Detented Buttons & Tiles

- **Flat-carved form fields (`box-shadow: none`)**: `FormField.Input`, `FormField.Textarea`, `TokenChipInput`, and `ThemedSelect` trigger all sit on `--color-surface-elevated` with `border-width: var(--border-carved)` and **zero bottom detent** (`box-shadow: none`), keeping every form control on the same visual baseline.
- **Detented pressable controls (`0 2px 0 var(--detent-*)`)**: Reserved strictly for `<Button>`, `<ButtonLink>`, `<IconButton>`, `.btn-strip` / `SegmentedControl`, `.fsrs-btn`, and `<Surface variant="interactive">` tiles.
- **Disabled floor (`DESIGN.md:60`)**: `:disabled` controls keep `opacity: 1`, `--color-surface` fill, `--color-text-muted` ink, `var(--border-disabled)` (`1.5px`) dashed `--color-border-strong` rim, `box-shadow: none`, and `cursor: not-allowed`. Never use dashed borders on static callouts or non-additive badges.

### 1.3 Tapered Sumi Ink `<Divider>` & Separator Grammar

- **Whitespace & tonal bands first**: Separate sections with vertical rhythm (`--space-6` / `--space-8`) or `<Divider>` rather than mechanical `1px` cages.
- **Tapered Sumi Ink `<Divider>`**: Renders `<hr className="momiji-divider" data-variant={...} data-spacing={...} />` (`block-size: 1.5px; border: 0; border-radius: var(--radius-full); background: var(--divider-fade);` where `--divider-fade` tapers `transparent -> var(--color-border) 12%..88% -> transparent`, mapped to `CanvasText` in `forced-colors`).
  - `variant="section"`: full-width folio band separator.
  - `variant="inset"`: `margin-inline: var(--space-3)` for dividers inside squircle containers (e.g., `AuthFolioCard` footer, `ModalDialog` heads).
  - `variant="subtle"`: softer secondary divider inside dense sections.
- **Hard prohibitions**:
  - **Zero** straight edge-to-edge `1px` lines inside squircle containers (`ModalDialog`, `Popover`, `AuthFolioCard`, tiles).
  - **Zero** stacked horizontal double rules (e.g., `PageHeader` bottom border stacked onto `<Tabs bordered>` or filter bar bottom border).
  - **Zero** vertical `1px` column T-junctions (e.g., Settings desktop sidebar).
  - **Zero** trailing list rules colliding with `.site-footer` or `ModalDialog.Footer`.
  - **Interactive lists**: Separate `EntryRow` / navigation rows with `gap: var(--space-1)` and `--radius-squircle-sm` hover wash (`--color-wash-hover`) — never combine `border-radius` and `border-block-end` on the same `<li>` element.

### 1.4 Unified Carved Overlays

- `ModalDialog`, `Popover`, `ThemedSelect` listbox, and `Toast` share `--radius-squircle`, `border-width: var(--border-carved)`, `box-shadow: var(--shadow-md)` (no stacked detent on `Toast`), `overflow: hidden` on dialogs so footer bands clip cleanly to squircle corners, and `@media (forced-colors: active) { border: 2px solid CanvasText; }`.
- Separate modal/popover headers and footers via tonal `--color-surface` bands and inset `--divider-fade` / `Popover.Divider`, never straight `1px` rules.

### 1.5 Shared `web/src/ui/` Primitives, Utilities & `useDocumentTitle`

| Symbol | Location | Replaces / Standardizes |
| --- | --- | --- |
| `Button`, `ButtonLink`, `IconButton` | `web/src/ui/Button/` | Hand-rolled `<button className="btn ...">`, `<Link className="btn ...">`, and custom square icon buttons (enforces `>= 44×44px`, `type="button"` default, `.btn-icon`, `forced-colors`) |
| `Surface` | `web/src/ui/Surface/` | Ad-hoc bordered panels, static notices, carved auth cards, interactive jump/variant/filter pills (`variant="well" \| "carved" \| "interactive"`, `tone="default" \| "recessed"`) |
| `Divider` | `web/src/ui/Divider/` | Straight `1px` and `2px` CSS borders and `<span className="settings-group-divider">` (`variant="section" \| "inset" \| "subtle"`) |
| `AlertBanner` + `extractFieldError` | `web/src/ui/AlertBanner/` | `FormErrorBanner` (`auth/FormFeedback.tsx`), `OverlayErrorBanner` (`overlays/OverlayErrorBanner.tsx`), `.auth-alert-info`, `.attributions-error`, and ad-hoc `<section role="alert">` error blocks |
| `EmptyState` | `web/src/ui/EmptyState/` | `.status-card-body` abuse, `.lexicon-empty-state`, `.bookmarks-empty`, `.collections-empty`, `.spotlight-empty-state`, and duplicated 404/error blocks |
| `PageHeader` | `web/src/ui/PageHeader/` | `.attributions-header`, `.settings-head`, `.collections-head`, `.bookmarks-head`, and ad-hoc back-links (`divider` defaults `false` so `<Tabs bordered>` never double-lines) |
| `ListPagination` | `web/src/ui/ListPagination/` | `LexiconPagination`, `.bookmarks-pagination`, and bare `AdminUsersPage` load-more footer |
| `CopyField` | `web/src/ui/CopyField/` | `CopyOnceLinkBox` in `SettingsShared.tsx` (uses `<Surface variant="well" tone="recessed">` with zero Indigo misuse) |
| `UserIdentity` | `web/src/ui/UserIdentity/` | Repeated `<UserAvatar>` + display name + `@username` monospace block across Settings and Collections |
| `FormField.Group` | `web/src/ui/FormField/` | Raw `<div className="momiji-field">` / `<div className="field-stack">` wrapping `SegmentedControl` or button-list pickers |
| `Popover.MenuItem`, `Popover.Divider` | `web/src/ui/Popover/` | Custom overflow menu items/dividers and popover option lists |
| `FormattedTime` / `useLocaleDateFormatter` | `web/src/ui/FormattedTime/` | Local date formatters such as `formatSyncedTimestamp` in `AttributionsPage.tsx` |
| `useDocumentTitle` | `web/src/lib/useDocumentTitle.ts` | Duplicated copies in `lexicon/shared.ts:61-67`, `collections/shared.ts:24-30`, and 9 raw `useEffect(() => { document.title = ... })` calls |
| `.badge-muted`, `.badge-danger`, `.badge-success`, `.field-kicker` | `web/src/styles/components/primitives.css` | Feature-scoped badge tones (`settings.css`, `AttributionsPage.css`, `collections.css`) and 9 duplicate uppercase micro-label CSS rules |

---

## 2. Global Deprecations to Retire During Migration

Track these removals across slices so zero dead CSS, banned tokens, or implicit chunk-order dependencies survive Slice 8:

| Deprecated Symbol / Coupling | Current Location | Consumers to Migrate | Retirement Gate |
| --- | --- | --- | --- |
| `--radius-sm` (`0.375rem` / `6px`) | `web/src/styles/tokens.css:104` | `SearchSyntaxHelp.css:247` (`.search-help-inline-code`) | **Delete in Slice 7** after switching `.search-help-inline-code` to `var(--radius-code)` (matching `base.css` `code`) |
| `.status-card-body` (and `.status-card` if still present) | `web/src/styles/components/primitives.css:27-55` | `AttributionsPage.tsx:89` (Slice 2), `HomePage.tsx:167,192,196,200` (Slice 3), `AccountSettingsPage.tsx:364` / `AdminInvitesPage.tsx:200` / `AdminUsersPage.tsx:462,985` (Slice 6) | **Delete in Slice 8** (verify `rg "status-card" web/src/` returns 0 hits) |
| Implicit `auth/auth.css` dependency | `web/src/features/auth/auth.css:34-85` | `RouteGuards.tsx:22,176` & `FormFeedback.tsx` (Slice 1); `AccountSettingsPage.tsx`, `AdminInvitesPage.tsx`, `AdminUsersPage.tsx` using `.field-stack` without importing `auth.css` (Slice 6) | **Resolved by Slice 6** once `auth/` & `settings/` use `<FormField>` and `<AlertBanner>` and `auth.css` drops `.field-stack`, `.field-label`, `.field-hint`, `.auth-alert*` |
| Implicit `overlays/BookmarksPage.css` pagination coupling | `web/src/features/overlays/BookmarksPage.css:261-267` | `BookmarksPage.tsx:399` (Slice 5); `CollectionsHubPage.tsx:432` & `CollectionViewPage.tsx:545` borrowing `.bookmarks-pagination` without importing it (Slice 8) | **Resolved by Slice 8** once `.bookmarks-pagination` is deleted in Slice 5/8 and replaced by `<ListPagination>` |
| Implicit `overlays/EntryOverlayControls.css` alert coupling | `web/src/features/overlays/EntryOverlayControls.css:8-30` | `OverlayErrorBanner.tsx:40` (never imports its CSS); imported by `EntryOverlayControls.tsx`, `KanjiDetailPage.tsx:601` (Slice 7), and 7 files in `collections/` (Slice 8) | **Resolved by Slice 8** once `OverlayErrorBanner.tsx` is deleted after Slices 5, 7, 8 migrate to `<AlertBanner>` |
| Implicit `lexicon/KanjiDetailPage.css` notes coupling | `web/src/features/lexicon/KanjiDetailPage.css:246-268` | `.kanji-notes-list` & `.kanji-note-entry` used by `RadicalDetailPage.tsx:355,366`, `DeckStudyContext.tsx:154`, and `overlays/EntryOverlayControls.tsx:630-666` | **Resolved in Slice 7** (move shared notes definition list styles into `web/src/features/lexicon/monograph.css` or a shared UI module imported directly by `EntryOverlayControls.tsx` / `RadicalDetailPage.tsx` / `DeckStudyContext.tsx`) |

---

## 3. Ordered Feature Slices (1 → 8)

Each slice follows the same execution contract:
1. Update TSX + feature CSS (keeping `web/src/ui/**` free of `features/` imports).
2. Migrate buttons/links/icon buttons to `<Button>`, `<ButtonLink>`, and `<IconButton>`.
3. Update feature unit tests where DOM selectors changed (never relaxing behavioral assertions).
4. Run `make check` (`go vet`, `golangci-lint`, `go test -race`, Biome `lint-web`, `typecheck`, Vitest) and manually inspect Light, Dark, and `forced-colors` states.

---

### Slice 1 — `auth/` (Standalone Carved Card & FormField Foundation)

**Why first**: `auth/` is small, self-contained, and owns `auth.css` + `FormFeedback.tsx` which currently leak implicit styling to `settings/`. Migrating `auth/` establishes the canonical `<FormField>` + `<AlertBanner>` + `AuthFolioCard` pattern before touching larger slices.

**Files touched**:
- `web/src/features/auth/AuthFolioCard.tsx` *(new feature-local shell)*
- `web/src/features/auth/useFragmentToken.ts` *(new feature-local hook)*
- `web/src/features/auth/LoginPage.tsx`, `RegisterPage.tsx`, `SetupPage.tsx`, `ResetPasswordPage.tsx`, `PasswordRequiredPage.tsx`, `RouteGuards.tsx`, `FormFeedback.tsx`, `auth.css`, `auth.test.tsx`

#### Before → After Mapping

| Current (`file:line`) | Issue | Target Replacement |
| --- | --- | --- |
| `.auth-card` (`auth.css:14-22`) + repeated `.auth-folio > .auth-card > .auth-card-head` across `LoginPage.tsx:63-64`, `RegisterPage.tsx:83-84,108-109`, `SetupPage.tsx:62-63`, `ResetPasswordPage.tsx:79-80`, `PasswordRequiredPage.tsx:62-63`, `RouteGuards.tsx:22-23,176` | Flat uniform `1px solid --color-border` on `--color-surface`; `RouteGuards.tsx` renders it without importing `auth.css` | Extract `AuthFolioCard` wrapping `<Surface variant="carved" padding="lg" radius="squircle" className="auth-card">` (with `auth.css` imported inside `AuthFolioCard.tsx`); keeps `.auth-folio` centered layout |
| `.auth-footer-links` (`auth.css:93-100`) | Straight `1px` `border-block-start` inside squircle `.auth-card` | Remove `border-block-start` from `.auth-footer-links`; render `<Divider variant="inset" spacing="sm" />` above footer links |
| 19 `.field-stack` blocks (`LoginPage.tsx:76,96,116`, `RegisterPage.tsx:136,163,188,211,230`, `SetupPage.tsx:75,95,120,139,158`, `ResetPasswordPage.tsx:99,119,139`, `PasswordRequiredPage.tsx:76,102,126`) + `.field-stack`/`.field-label`/`.field-hint` (`auth.css:34-49`) | Hand-rolled `useId()`, manual `aria-invalid`/`aria-describedby`, duplicates `FormField.css` | Migrate all 19 fields to `<FormField>` (`FormField.Label`, `FormField.Input`, `FormField.Hint`, `FormField.Error` fed by `extractFieldError(error, field)`). Delete `.field-stack`, `.field-label`, `.field-hint` from `auth.css` **only after checking whether Slice 6 still needs `.field-stack` temporarily** *(recommended: keep a temporary `/* TODO(slice-6): remove after settings migrates */` note on `.field-stack` in `auth.css` until Slice 6 lands, or delete `.field-stack` in Slice 6 so intermediate builds never break `settings/`)* |
| `FormErrorBanner` (`FormFeedback.tsx:6-76`) + `.auth-alert*` (`auth.css:51-84`) | Parallel error banner; `FormFeedback.tsx` never imports `auth.css` | Replace `<FormErrorBanner>` usage in `auth/` with `<AlertBanner tone="error">`; replace `.auth-alert-info` (`RegisterPage.tsx:120`, `ResetPasswordPage.tsx:87`) with `<AlertBanner tone="info">` (eliminates Indigo misuse per `DESIGN.md:52`). Keep `FormErrorBanner` temporarily exported for Slice 6 (`settings/`) until Slice 6 removes it |
| `parseFragmentToken` + `history.replaceState` (`RegisterPage.tsx:28-55`, `ResetPasswordPage.tsx:25-51`) | Identical fragment scrubbing effect duplicated | Extract `useFragmentToken()` in `web/src/features/auth/useFragmentToken.ts` |
| Raw `useEffect(() => { document.title = ... })` (`LoginPage.tsx:28`, `RegisterPage.tsx:38`, `SetupPage.tsx:34`, `ResetPasswordPage.tsx:34`, `PasswordRequiredPage.tsx:30`) | Boilerplate `document.title` effect | Replace with `useDocumentTitle(...)` from `../../lib/useDocumentTitle` |

#### Button & Link Checklist
- Submit buttons in `LoginPage`, `RegisterPage`, `SetupPage`, `ResetPasswordPage`, `PasswordRequiredPage`, and retry button in `RouteGuards.tsx:29`: convert `<button className="btn btn-primary">` → `<Button variant="primary" type="submit">` (text-only per `DESIGN.md:115`).
- `RouteGuards.tsx:179`: convert `<Link className="btn btn-secondary" to="/">` → `<ButtonLink variant="secondary" to="/">`.

#### A11y, `forced-colors` & Test Gate
- Verify `<FormField.Error>` preserves `role="alert"` and `aria-describedby` wiring on 422 validation errors in `auth.test.tsx`.
- Update `auth.test.tsx:719,795,801,803` assertions if querying `.auth-alert-error` directly (query by `role="alert"` or `.momiji-alert[data-tone="error"]`).
- Verify `AuthFolioCard` in Dark + `forced-colors` (`2px solid CanvasText` on carved surface).
- Run `make check`.

---

### Slice 2 — `attributions/` (PageHeader, EmptyState, AlertBanner & FormattedTime)

**Why second**: Single-page read-only slice that retires the first `.status-card-body` consumer, replaces a drifting `1.5px` error box, and replaces hand-rolled date formatting.

**Files touched**:
- `web/src/features/attributions/AttributionsPage.tsx`, `AttributionsPage.css`

#### Before → After Mapping

| Current (`file:line`) | Issue | Target Replacement |
| --- | --- | --- |
| `.attributions-header` (`AttributionsPage.tsx:54-68`, `AttributionsPage.css:7-20`) | Custom page header + `.btn-ghost` back link | Replace with `<PageHeader title={...} lead={...} backLink={{ to: "/lexicon", label: t("attributions.back_lexicon") }} divider />` (or `actions` slot; check if `count` sits in `lead` or below) |
| `.attributions-error` (`AttributionsPage.tsx:74-86`, `AttributionsPage.css:30-41`) | Custom `1.5px solid --color-danger` banner missing `forced-colors` | Replace with `<AlertBanner tone="error" action={<Button variant="secondary" onClick={...}>...</Button>}>` |
| `<p className="status-card-body">` (`AttributionsPage.tsx:89`) | Hijacks deprecated `.status-card-body` for empty state | Replace with `<EmptyState title={...} description={t("attributions.empty")} density="compact" />` |
| `.attribution-status-active` (`AttributionsPage.tsx:98`, `AttributionsPage.css:73-77`) | Local green badge duplicating `.badge-success` | Use `<span className="badge badge-success">` from `primitives.css` and delete `.attribution-status-active` |
| `.attribution-meta` (`AttributionsPage.tsx:103-158`, `AttributionsPage.css:79-88`) | Flat `1px solid` ad-hoc `<dl>` box inside unboxed list | Wrap `<dl>` in `<Surface as="div" variant="well" padding="md" radius="squircle-sm">` (borderless `--color-surface` well with `forced-colors` 1px border) |
| `formatSyncedTimestamp` (`AttributionsPage.tsx:10-19,151`) | Bypasses existing `FormattedTime` primitive | Delete `formatSyncedTimestamp`; render `<FormattedTime value={item.syncedAt} mode="absolute" />` |
| `.attribution-item` (`AttributionsPage.css:51`) | `border-block-end: 1px solid var(--color-border)` without `:last-child` suppression leaves a trailing hairline directly above `.site-footer` | Suppress `:last-child` border (`&:last-child { border-block-end: none; padding-block-end: 0; }`) or separate items with `<Divider variant="section" />` between items |
| Raw `document.title` (`AttributionsPage.tsx:37-39`) | Boilerplate effect | Replace with `useDocumentTitle(t("attributions.meta.title"))` |

#### Button & Link Checklist
- `AttributionsPage.tsx:64`: back link handled by `<PageHeader backLink={...}>` (or `<ButtonLink variant="ghost" leadingIcon="arrow-left" to="/lexicon">`).
- `AttributionsPage.tsx:80`: `<Button variant="secondary" onClick={() => void attributionsQuery.refetch()}>`.

#### A11y, `forced-colors` & Test Gate
- Confirm external links (`attribution-ext-link`) retain `rel="noopener noreferrer"` and `>= 44×44px` hitbox or inline link clarity.
- Confirm `<Surface variant="well">` shows `1px solid CanvasText` in `forced-colors`.
- Run `make check`.

---

### Slice 3 — `home/` (Interactive Jump Tiles, Tonal Wells & Divider Rhythm)

**Why third**: Cleans up the landing canvas (`HomePage`)—replacing a dashed-border clash, a `2px` divider outlier, flat interactive jump links, and `.status-card-body` usage—before tackling overlay/lexicon slices.

**Files touched**:
- `web/src/features/home/HomePage.tsx`, `HomePage.css`

#### Before → After Mapping

| Current (`file:line`) | Issue | Target Replacement |
| --- | --- | --- |
| `.home-jump-link` / `.home-jump-link-wide` (`HomePage.tsx:109-133`, `HomePage.css:73-109`) | Interactive `<Link>` styled as flat `1px` static box (missing `--border-carved`, `0 2px 0 var(--detent-neutral)`, `:active`, `reduced-motion`, `forced-colors`) | Render `<Surface as="div" ...>` or apply `<Link className="momiji-surface home-jump-link" data-variant="interactive" data-radius="squircle-sm">` (or wrap `<Link>` with `Surface` interactive pattern / `<ButtonLink variant="secondary" className="home-jump-link">` so it inherits `--border-carved` + `0 2px 0 var(--detent-neutral)` + `:active` settle + `forced-colors` automatically) |
| `.home-ledger` (`HomePage.tsx:141`, `HomePage.css:111-116`) | Uses unique `border-block-start: 2px solid var(--color-border-strong)` outlier | Remove `border-block-start` from `.home-ledger`; place `<Divider variant="section" spacing="md" />` above `.home-ledger` (or align with `.home-jump-section` via `<Divider variant="section" />`) |
| `.home-ledger-row` (`HomePage.tsx:148-157`, `HomePage.css:124-135`) | `border-block-end: 1px` leaves trailing hairline on last row | Add `&:last-child { border-block-end: none; }` (or use `border-block-start` on `:not(:first-child)`) |
| `.home-unsynced-notice` (`HomePage.tsx:162-174`, `HomePage.css:152-159`) | Static `role="status"` callout uses `--color-border-strong` (`DESIGN.md:35` reserves strong edge for interactive/disabled) | Replace container with `<Surface variant="well" padding="md" radius="squircle-sm" role="status">` (borderless `--color-surface` well) |
| `.home-upcoming-band` + `.home-upcoming-list` (`HomePage.tsx:187-203`, `HomePage.css:171-202`) | `1px dashed --color-border-strong` collides with `:disabled` (`1.5px dashed`) and nests a straight `1px` hairline inside the box | Replace `<section className="home-upcoming-band">` with `<Surface as="section" variant="well" padding="md" radius="squircle" className="home-upcoming-band">` and replace `.home-upcoming-list` straight `border-block-start` with `<Divider variant="inset" spacing="sm" />` (or spacing + `gap: var(--space-3)`) |
| `.status-card-body` (`HomePage.tsx:167,192,196,200`) | Reuses deprecated `.status-card-body` | Replace with feature-scoped `.home-muted-copy` (`font-size: var(--text-sm); color: var(--color-text-secondary);`) |
| Raw `document.title` (`HomePage.tsx:30-32`) | Boilerplate effect | Replace with `useDocumentTitle(t("home.meta.title"))` |

#### Button & Link Checklist
- `HomePage.tsx:95`: `<Button type="submit" variant="primary">{t("home.search.submit")}</Button>`.
- `HomePage.tsx:178,181`: `<ButtonLink variant="secondary" to={...}>` (consider `trailingIcon="arrow-right"` or keep clean peer action styling per `DESIGN.md:116`).

#### A11y, `forced-colors` & Test Gate
- Confirm `.home-jump-link` retains `>= 44×44px` hitbox, `:focus-visible` Indigo ring, and `Highlight` / `ButtonText` forced-colors contrast.
- Confirm `.home-upcoming-band` and `.home-unsynced-notice` render `1px solid CanvasText` in `forced-colors`.
- Run `make check`.

---

### Slice 4 — `spotlight/` (Consolidate onto `ModalDialog`)

**Why fourth**: `SpotlightDialog` currently duplicates `ModalDialog` badly (missing `overflow: hidden` corner clipping, drifting backdrop rgba, uncarved `.spotlight-close-btn`). Putting it on `ModalDialog` before `overlays/` guarantees all global overlays share one geometry.

**Files touched**:
- `web/src/features/spotlight/SpotlightDialog.tsx`, `SpotlightDialog.css`, `SpotlightDialog.test.tsx`

#### Before → After Mapping

| Current (`file:line`) | Issue | Target Replacement |
| --- | --- | --- |
| Custom `<dialog className="momiji-dialog">` + focus/backdrop boilerplate (`SpotlightDialog.tsx:49-66,143-172,397-430`, `SpotlightDialog.css:2-40`) | Reimplements `ModalDialog`, omits `overflow: hidden` (footer `--color-surface` bleeds across bottom squircle corners), drifts backdrop (`rgb(26 25 24 / 0.44)` vs `ModalDialog`'s `rgb(20 20 19 / 0.42)`), straight `1px` header/footer lines | Compose `<ModalDialog open={open} onClose={onClose} size="lg" ariaLabelledBy={titleId} className="spotlight-dialog">`, `<ModalDialog.Body className="spotlight-dialog-body">`, `<ModalDialog.Footer className="spotlight-dialog-footer">` (note: check `SpotlightDialog` header search-bar layout—either pass header/search inside `ModalDialog` title/header slot or keep `SpotlightDialog` search bar inside `ModalDialog.Body` top sticky block with `ModalDialog` handling close button + dialog frame) |
| `.spotlight-close-btn` (`SpotlightDialog.tsx:423`, `SpotlightDialog.css:46-65`) | Hand-rolled flat `1px` `--color-surface` close button without detent or `ModalDialog` consistency | Use `ModalDialog`'s built-in close button (`.btn.btn-ghost.modal-dialog-close`) or `<IconButton variant="ghost" icon="x" aria-label={...} />` |
| `.spotlight-empty-state` (`SpotlightDialog.tsx:483-488`, `SpotlightDialog.css:96-107`) | Custom empty state styling | Replace with `<EmptyState illustration="fallen-leaves" density="compact" title={...} description={...} />` |
| Error state (`SpotlightDialog.tsx:474`) | Ad-hoc alert container | Replace with `<AlertBanner tone="error">` |
| `.spotlight-group-label` (`SpotlightDialog.tsx:512`, `SpotlightDialog.css:125-133`) | Duplicate uppercase micro-label CSS | Apply `.field-kicker` utility from `primitives.css` |
| `.spotlight-listbox > .spotlight-result-list:not(:first-child)` (`SpotlightDialog.css:141`) | Straight `1px` group divider inside squircle modal body | Replace `border-block-start` with `<Divider variant="inset" spacing="xs" />` or spacing (`margin-block-start: var(--space-3)`) |

#### Button & Link Checklist
- `SpotlightDialog.tsx:648`: `<Button variant="secondary" className="spotlight-show-more-btn" onClick={...}>`.
- Search clear button (if present) / close button: use `<IconButton>` or `FormField.Input`'s built-in `onClear` (if appropriate for Spotlight's combobox `input` ref/ARIA wiring).

#### A11y, `forced-colors` & Test Gate
- Preserve `role="combobox"`, `aria-activedescendant`, `aria-controls`, `role="listbox"`, `role="option"`, and `Mod+K` focus restoration in `SpotlightDialog.test.tsx`.
- Update any `.spotlight-close-btn` or `.spotlight-dialog-inner` selectors in `SpotlightDialog.test.tsx` to match `ModalDialog`'s DOM.
- Verify no corner bleed on `.spotlight-dialog-footer` in Light & Dark modes.
- Run `make check`.

---

### Slice 5 — `overlays/` (Bookmarks `EntryRow`, Toggle Physics & Unified Chips/Alerts)

**Why fifth**: `overlays/` owns `OverlayErrorBanner.tsx` (used by `lexicon/` and `collections/`) and `BookmarksPage.css` (whose `.bookmarks-pagination` is silently imported by `collections/`). Preparing `AlertBanner`, `ListPagination`, `EntryRow`, and `TokenChipInput` alignment here sets up clean retirements in Slices 7 and 8.

**Files touched**:
- `web/src/features/overlays/BookmarksPage.tsx`, `BookmarksPage.css`
- `web/src/features/overlays/EntryOverlayControls.tsx`, `EntryOverlayControls.css`
- `web/src/features/overlays/EntryOverlayEditor.tsx`, `EntryOverlayEditor.css`, `EntryOverlayEditor.test.tsx`
- `web/src/features/overlays/OverlayErrorBanner.tsx` *(keep thin compatibility wrapper or migrate callers in Slices 7 & 8 before deleting)*
- `web/src/features/overlays/overlays.test.tsx`

#### Before → After Mapping

| Current (`file:line`) | Issue | Target Replacement |
| --- | --- | --- |
| `.bookmarks-head` (`BookmarksPage.tsx:190`, `BookmarksPage.css:14-23`) + `<Tabs bordered>` (`:207`) + `.bookmarks-controls` (`:219`, `.css:40`) + `.bookmarks-list` (`:327`, `.css:75`) | **4-way stacked horizontal `1px` hairlines** above the first bookmark row | Use `<PageHeader divider={false} ...>` + `<Tabs bordered ...>` + unbordered `.bookmarks-controls` (spacing only) + unbordered `<ul className="bookmarks-list">` (no `border-block-start` on list) |
| `.bookmark-row` + custom row markup (`BookmarksPage.tsx:344-385`, `BookmarksPage.css:78-187`) | Duplicates `EntryRow`; puts `border-radius: var(--radius-squircle-sm)` and `border-block-end: 1px` on the same `<li>`, causing curved corner-tip hooks on dividers; `.bookmark-row-slug` duplicates `.radical-slug-emblem` | Migrate to `<EntryRow>` (`to`, `emblem`, `title`, `titleBadges`, `subtitle`, `meta`, `trailingSlot`) with `gap: var(--space-1)` on `.bookmarks-list` (zero per-row straight `1px` rules). Delete `.bookmark-row-*` CSS |
| Raw `<label>` (`BookmarksPage.tsx:240,255,268`) + `.bookmarks-page .field-label` (`BookmarksPage.css:8-12`) | Duplicates `FormField.css` | Wrap controls in `<FormField>` (with `FormField.Input` / `FormField.Group` for `ThemedSelect` / `SegmentedControl`) |
| `.bookmarks-empty` (`BookmarksPage.tsx:303-324`, `BookmarksPage.css:189-259`) | Duplicates `EmptyState` layout | Replace with `<EmptyState illustration="fallen-leaves" ... />` |
| `.bookmarks-pagination` (`BookmarksPage.tsx:399-413`, `BookmarksPage.css:261-267`) | Hand-rolled pagination; **caution**: `collections/` still borrows `.bookmarks-pagination` until Slice 8! | Use `<ListPagination>` in `BookmarksPage.tsx`. Keep `.bookmarks-pagination` in `BookmarksPage.css` with a `/* TODO(slice-8): delete after collections migrates */` comment until Slice 8 removes it |
| `OverlayErrorBanner.tsx:8-70` + `EntryOverlayControls.css:8-30` + `EntryOverlayEditor.tsx:1170` | Parallel error banner whose CSS isn't even imported by `OverlayErrorBanner.tsx`; `1px` border lacks `forced-colors` | Migrate `EntryOverlayControls.tsx`, `EntryOverlayEditor.tsx:1170`, and `BookmarksPage.tsx` directly to `<AlertBanner tone="error">`. Internally refactor `OverlayErrorBanner.tsx` to render `<AlertBanner tone="error">` (removing its dependency on `EntryOverlayControls.css:8-30`) so Slice 7 & 8 callers stay styled until retired in Slice 8 |
| `.overlay-add-synonym-btn` (`EntryOverlayControls.tsx:305`, `EntryOverlayControls.css:148-179`) | Duplicates `.token-suggest-btn` (`DESIGN.md:119`) and lacks `forced-colors` | Replace with `<Button className="token-suggest-btn" leadingIcon="plus">` (or `.token-suggest-btn`) and delete `.overlay-add-synonym-btn` CSS |
| `.overlay-synonym-confirm-btn`, `.overlay-synonym-cancel-btn` (`EntryOverlayControls.tsx:282,292`, `EntryOverlayControls.css:196-244`) | Hand-rolled square icon buttons missing `:active` settle, `reduced-motion`, `forced-colors` | Replace with `<IconButton variant="secondary" icon="check" ... />` and `<IconButton variant="ghost" icon="x" ... />` |
| `.overlay-synonym-pill` (`EntryOverlayControls.tsx:239`, `.css:83-146`) & `.entry-overlay-custom-pill` (`EntryOverlayEditor.tsx:839`, `.css:135-196`) | Drift in border/bg/height (`2rem` vs `2.25rem` vs `2.75rem`) and duplicate `::after` 44px hitbox CSS | Align onto shared `.token-chip` / `.token-chip-remove` geometry from `TokenChipInput.css` (or `TokenChipInput` itself) with `>= 44×44px` hit area |
| `.entry-overlay-toggle-pill` (`EntryOverlayEditor.tsx:808,1041`, `EntryOverlayEditor.css:82-133`) | Unpressed state looks identical to static flat `.chip` (`1px solid --color-border`, `box-shadow: none`) and shifts border thickness on toggle | Give `.entry-overlay-toggle-pill` carved `--border-carved` + `0 2px 0 var(--detent-neutral)` + `--color-surface-elevated` in BOTH unpressed and pressed states (matching `.btn-secondary[aria-pressed="true"]`), or use `<Button variant="secondary" aria-pressed={...}>` |
| `.entry-overlay-composer`, `.entry-overlay-readonly-block`, `.entry-overlay-reference-block` (`EntryOverlayEditor.tsx:724,863,961,1085`, `EntryOverlayEditor.css:198-205,253-269`) | Three identical flat `1px` `--color-surface` boxes | Replace with `<Surface variant="well" padding="sm" radius="squircle-sm">` (use `tone="recessed"` when rendered inside `ModalDialog`) |
| `.entry-overlay-lock-badge` (`EntryOverlayEditor.tsx:332`, `EntryOverlayEditor.css:238-251`) | Duplicates `.badge` (`primitives.css:58-75`) | Replace with `<span className="badge">` and delete `.entry-overlay-lock-badge` |
| Uppercase labels (`.overlay-synonyms-label`, `.entry-overlay-group-label`, `.entry-overlay-reference-header`) | Duplicate micro-label CSS | Apply `.field-kicker` utility |
| `.entry-overlay-editor-footer` (`EntryOverlayEditor.css:330`) | Straight `1px` border inside modal/sheet | If inside `ModalDialog`, compose `<ModalDialog.Footer>` tonal band; otherwise use `<Divider variant="inset" />` |
| Raw `document.title` (`BookmarksPage.tsx:66`) | Boilerplate effect | Replace with `useDocumentTitle(t("meta.bookmarks_title"))` |

#### Button & Link Checklist
- `BookmarksPage.tsx:284` (`Clear`): `<Button variant="ghost">`.
- `BookmarksPage.tsx:314,318` (empty CTA): `<Button variant="secondary">` + `<ButtonLink variant="primary" leadingIcon="plus" or text-only per UX>` (`to="/lexicon"`).
- `EntryOverlayControls.tsx:70,490,503,589,606,618,718,729,737` and `EntryOverlayEditor.tsx:774,782,904,912,1006,1014,1195,1209,1215`: migrate to `<Button variant="...">` (ensuring only ONE `variant="primary"` per modal/form footer, text-only on submits).

#### A11y, `forced-colors` & Test Gate
- **Test impact**: `overlays.test.tsx:367-370` queries `li.bookmark-row` and `:scope > a.bookmark-row-link`, and `overlays.test.tsx:616` checks `.overlay-synonym-cancel-btn`. Update these selectors to query `EntryRow` (`a.entry-row` / `li > .entry-row`) and accessible button roles (`getByRole("button", { name: ... })`). Keep `EntryOverlayEditor.test.tsx:90` (`document.querySelectorAll(".btn-primary")` length 1) passing.
- Verify `44×44px` hitboxes on chip remove buttons and `<IconButton>`.
- Run `make check`.

---

### Slice 6 — `settings/` (PageHeader, FormField, CopyField, UserIdentity & Layout T-Junction Fix)

**Why sixth**: `settings/` had the highest cross-feature bug concentration: 20 `.field-stack` fields relying on `auth.css` without importing it, a desktop `1px` vertical T-junction, a mobile double-rule header, and `.copy-once-box` vanishing in Dark-mode `ModalDialog`.

**Files touched**:
- `web/src/features/settings/SettingsShared.tsx`, `AccountSettingsPage.tsx`, `AdminInvitesPage.tsx`, `AdminUsersPage.tsx`, `settings.css`, `settings.test.tsx`
- *(Cleanup in `web/src/features/auth/`)*: remove temporary `.field-stack` / `.auth-alert*` / `FormFeedback.tsx` exports once `settings/` no longer imports them!

#### Before → After Mapping

| Current (`file:line`) | Issue | Target Replacement |
| --- | --- | --- |
| `.settings-head` (`SettingsShared.tsx:86-95`, `settings.css:7-12,134-145`) + mobile `.settings-sidebar` (`settings.css:37`) + desktop `.settings-sidebar` (`settings.css:62`) | Mobile (`< 52rem`) produces stacked double `1px` hairlines; desktop (`>= 52rem`) creates a hard 90° vertical `1px` T-junction against `.settings-head` | Use `<PageHeader eyebrow={eyebrow} title={title} lead={lead} actions={actions} divider />` (or `divider={false}` when solo/sidebar handles separation); replace `.settings-sidebar` `border-inline-end` / `border-block-end` with tonal nav rail (`<Surface as="nav" variant="well" padding="sm" radius="squircle">` or borderless spacing + generous `gap: var(--space-6)`) so zero T-junctions or mobile double-lines occur |
| `.settings-group-divider` (`SettingsShared.tsx:43`, `settings.css:48,81-85`) | Custom `1px` `<span aria-hidden="true">` | Replace with `<Divider variant="inset" spacing="sm" />` |
| `.settings-section` (`AccountSettingsPage.tsx:133,229,336`, `settings.css:122-132`) | Straight `border-block-end: 1px` | Use `<Divider variant="section" spacing="lg" />` between sections (none after final section) |
| `.settings-nav-link` (`SettingsShared.tsx:38,47,53`, `settings.css:88-114`) | Missing `forced-colors` active rule | Add `@media (forced-colors: active)` `[aria-current="page"]` rule (`forced-color-adjust: none; background-color: Highlight; color: HighlightText;`) |
| 20 `.field-stack` fields (`AccountSettingsPage.tsx:168,195,241,269,296`, `AdminInvitesPage.tsx:318,337,370,396`, `AdminUsersPage.tsx:402,424,437,615,640,664,686,711,727,762,835,859,877,989`) + `AdminUsersPage.tsx:402-422` search | Implicitly depends on `auth.css` (never imported in `settings/`)! Search lacks `startIcon="search"` + `onClear` | Migrate all 20 fields to `<FormField>` (`FormField.Input`, `FormField.Hint`, `FormField.Error`, and `<FormField.Group>` around `SegmentedControl` / `ThemedSelect`). Add `startIcon="search"` + `onClear` to `AdminUsersPage.tsx` search field |
| `CopyOnceLinkBox` (`SettingsShared.tsx:105-173`, `settings.css:287-294`, `AdminInvitesPage.tsx:282`, `AdminUsersPage.tsx:569,952`) | Misuses Indigo (`DESIGN.md:52`), flat `1px` box nested inside `ModalDialog`, and `--color-indigo-soft` (`#252422`) vanishes against Dark modal `--color-surface-elevated` (`#252422`) | Delete `CopyOnceLinkBox` & `.copy-once-box` CSS; replace with `<CopyField>` (built on `<Surface variant="well" tone="recessed">`) |
| `FormErrorBanner` / `FieldErrorText` (`auth/FormFeedback.tsx`) & inline `<p className="field-error">` (`AccountSettingsPage.tsx:314-319`) | Cross-feature import of `auth/FormFeedback` (missing `auth.css` import) | Replace with `<AlertBanner tone="error">` + `extractFieldError` + `<FormField.Error>` |
| `.status-card-body` empty states (`AccountSettingsPage.tsx:364`, `AdminInvitesPage.tsx:200`, `AdminUsersPage.tsx:462,985`) | Hijacks deprecated `.status-card-body` | Replace empty lists with `<EmptyState density="compact" ... />`; replace `AdminUsersPage.tsx:985` modal prose with normal `<p className="field-hint">` or modal body text |
| Avatar + DisplayName + `@username` (`AccountSettingsPage.tsx:147-159`, `AdminUsersPage.tsx:467-478`) | Duplicated identity layout | Replace with `<UserIdentity displayName={...} username={...} avatarUrl={...} size="..." trailingBadge={...} />` |
| `AdminUsersPage.tsx:542-553` + `:451-453` load-more | Bare `<div>` + detached top `.field-hint` count | Replace with `<ListPagination summary={...} hasMore={...} isLoading={...} onLoadMore={...} ... />` |
| `.badge-muted`, `.badge-danger`, `.badge-success` (`settings.css:246-262`) | Local duplicates of promoted `primitives.css` classes | Delete from `settings.css` and rely directly on `primitives.css` `.badge .badge-*` |
| `.settings-row` (`settings.css:203-216`) | Top+bottom `1px` enclosure | Either suppress outer borders cleanly or separate rows via `gap: var(--space-1)` / subtle `<Divider variant="subtle" />` between rows |
| Raw `document.title` (`AccountSettingsPage.tsx:45`, `AdminInvitesPage.tsx:84`, `AdminUsersPage.tsx:177`) | Boilerplate effects | Replace with `useDocumentTitle(...)` |

#### Button & Link Checklist
- **Critical bug fix (`AccountSettingsPage.tsx:325-330`)**: Remove `<Icon name="key" className="icon-sm" />` from `<Button type="submit" variant="primary">` (`Update password`). Per `DESIGN.md:115`, form-submit `.btn-primary` buttons MUST be **text-only**.
- Keep leading `plus` icon on page-header creation `.btn-primary` CTAs (`AdminInvitesPage.tsx:175`, `AdminUsersPage.tsx:389`), and keep text-only on modal form submits (`AdminInvitesPage.tsx:429`, `AdminUsersPage.tsx:578,808,928,961,1025`, `AccountSettingsPage.tsx:219`).
- Migrate all `.btn-secondary`, `.btn-ghost`, `.btn-danger` (`AccountSettingsPage.tsx:345`), and `.btn-danger-ghost` (`AccountSettingsPage.tsx:399,408`, `AdminInvitesPage.tsx:251`, `AdminUsersPage.tsx:527`) buttons to `<Button variant="...">` (ensuring `trash`/`log-out` icons on danger actions per `DESIGN.md:118`).

#### Cross-Feature Cleanup & Test Gate
- Once `settings/` compiles cleanly without `auth/FormFeedback.tsx` or `.field-stack` in `auth.css`, delete `FormFeedback.tsx` (and `.field-stack`, `.field-label`, `.field-hint`, `.auth-alert*` from `auth.css`) in this slice or immediately verify zero remaining consumers (`rg "FormFeedback|field-stack|auth-alert" web/src/`).
- Check `settings.test.tsx:271-274,329,374,428,470` (expects `.settings-head`, `.btn-danger`, `.btn-danger-ghost`).
- Verify Dark mode `CopyField` contrast inside `AdminInvitesPage` and `AdminUsersPage` modals (`--color-surface-recessed` `#141413` vs `--color-surface-elevated` `#252422`).
- Run `make check`.

---

### Slice 7 — `lexicon/` (Unbox `.monograph-shell`, Retire `--radius-sm`, Shared Monograph/Filter Primitives)

**Why seventh**: Largest domain slice. Unboxing `.monograph-shell` restores `--color-surface-elevated` to `.monograph-kanji-halo` (`DESIGN.md:33`), eliminates nested boxes-in-boxes on detail pages, collapses 3-way stacked filter hairlines, fixes a fine-pointer `28px` touch-target violation, and retires banned `--radius-sm` (`6px`).

**Files touched**:
- `web/src/features/lexicon/shared.css`, `shared.ts`, `LexiconPage.tsx`, `LexiconSearchHeader.tsx`, `LexiconSearchHeader.css`, `LexiconAllView.tsx`, `LexiconAllView.css`, `KanjiLexiconView.tsx`, `RadicalsLexiconView.tsx`, `LexiconEntryResultList.tsx`, `LexiconEntryResultList.css`, `KanjiResultList.tsx`, `RadicalResultList.tsx`, `LexiconNoMatchesEmpty.tsx`, `LexiconUnsyncedEmpty.tsx`, `LexiconPagination.tsx`, `SearchSyntaxHelp.tsx`, `SearchSyntaxHelp.css`, `KanjiDetailPage.tsx`, `KanjiDetailPage.css`, `RadicalDetailPage.tsx`, `RadicalDetailPage.css`, `DeckStudyContext.tsx`, `DeckStudyContext.css`, `lexicon.test.tsx` (+ component unit tests)
- `web/src/styles/tokens.css` (delete `--radius-sm`)
- `web/src/features/overlays/EntryOverlayControls.tsx` (update import if `.kanji-notes-list` moves)

#### Before → After Mapping

| Current (`file:line`) | Issue | Target Replacement |
| --- | --- | --- |
| `.monograph-shell` (`shared.css:598-606`, `KanjiDetailPage.tsx`, `RadicalDetailPage.tsx:183`) | Outer SaaS card cage on `--color-surface-elevated` steals elevated ground from `.monograph-kanji-halo` and forces nested boxes-in-boxes (`DESIGN.md:137`) | **Unbox**: remove `border`, `border-radius`, `background-color`, and outer `padding` from `.monograph-shell` so detail pages sit directly on `--color-bg` (keep layout spacing/max-width rhythm) |
| `.monograph-kanji-halo` (`shared.css:627-636`, `KanjiDetailPage.tsx`, `RadicalDetailPage.tsx:186`) | Sits on `--color-surface` with uniform `1.2px` border | Wrap or style with `<Surface variant="carved">` (`--color-surface-elevated` + `var(--border-carved)` on `--color-border-strong`), restoring `DESIGN.md:33` |
| `.monograph-kanji-card` (`shared.css:723-760`) | Forced onto `--color-surface` inside `.monograph-shell` | Restore `--color-surface-elevated` via `<Surface variant="interactive">` (matching `.scholar-tile-link`) |
| `.lexicon-tile-foot` (`LexiconEntryResultList.css:82`, `LexiconEntryResultList.tsx:191,322`) | Straight horizontal `1px` rule inside squircle tile (absent in `Kanji`/`Radicals` tiles) | Remove `border-block-start: 1px solid var(--color-border)` from `.lexicon-tile-foot`; use `margin-block-start: auto; padding-block-start: var(--space-2);` |
| `.lexicon-search-header` (`LexiconSearchHeader.css:9`) + `.lexicon-filter-bar` (`shared.css:42`) + `.index-row-list` (`shared.css:282`) / `.lexicon-empty-state` (`shared.css:470`) | **3-way stacked horizontal `1px` hairlines** above the first result / empty state | Remove `border-block-end` from `.lexicon-search-header` (or use `<PageHeader divider={false}>` semantics), keep at most one `<Divider variant="section" />` below `.lexicon-filter-bar`, and remove `border-block-start` from `.index-row-list` and `.lexicon-empty-state` |
| `.monograph-readings-dl` (`shared.css:679`) + `.monograph-section` (`shared.css:656`) + `.monograph-colophon` (`shared.css:558`) | `.monograph-readings-dl` bottom `1px` rule stacks directly on `.monograph-section` top rule | Use top-only `border-block-start` (matching `.radical-meta-dl` in `RadicalDetailPage.css:23`) or `<Divider variant="section" />` between `.monograph-section` bands |
| `.kanji-phonetic-filter-link` (`KanjiDetailPage.tsx:684`, `KanjiDetailPage.css:220-237`) | Interactive `<Link>` styled identically to flat `0px` `.chip-phonetic` (`KanjiDetailPage.tsx:669` sits right beside it!), violating `DESIGN.md:102` | Upgrade to carved interactive control: `border-width: var(--border-carved); box-shadow: 0 2px 0 var(--detent-neutral);` + `:active` settle + `forced-colors` (`Highlight`/`ButtonText`), keeping River Indigo `--color-indigo-*` tokens (`DESIGN.md:52` explicitly permits Indigo for Phonetic cross-filter links) |
| `.radical-variant-link` (`RadicalDetailPage.tsx:272,298,336`, `RadicalDetailPage.css:33-52`) | Interactive `<Link>` styled as flat `1px` `--color-surface` chip | Upgrade to `<Surface variant="interactive">` / `<ButtonLink variant="secondary" className="radical-variant-link">` (`--color-surface-elevated`, `var(--border-carved)`, `0 2px 0 var(--detent-neutral)`, `forced-colors`) |
| `.search-help-key` (`SearchSyntaxHelp.tsx:324`, `SearchSyntaxHelp.css:171-208`) | Flat `1px` interactive `<button>` AND `min-block-size: 1.75rem` (`28px`) desktop touch-target violation (`DESIGN.md:104`) | Raise `min-block-size` to `2.75rem` (`44px`) on ALL pointers and apply `--border-carved` + `--color-surface-elevated` + `0 2px 0 var(--detent-neutral)` + `:active` settle |
| `.search-help-inline-code` (`SearchSyntaxHelp.css:247`) & `--radius-sm` (`tokens.css:104`) | Uses banned `6px` `--radius-sm` (`DESIGN.md:138`) | Switch `SearchSyntaxHelp.css:247` to `var(--radius-code)` (`7px 6px 8px 6px` matching `base.css` `code`) and **delete `--radius-sm` from `web/src/styles/tokens.css`** |
| `.search-help-head` (`SearchSyntaxHelp.css:65`), `.search-help-rules` (`:107`), `.lexicon-stroke-popover-actions` (`LexiconAllView.css:16`) | Straight `1px` rules inside squircle `Popover` | Replace with `<Divider variant="inset" spacing="sm" />` (or tonal footer padding) |
| `.lexicon-filter-more-panel` (`shared.css:174-183`), `.locale-fallback-notice` (`shared.css:566-577`), `.deck-context-banner` (`DeckStudyContext.css:2-12`), `.deck-mnemonic-peek-box` (`DeckStudyContext.css:50-60`), `.kanji-component-row` (`KanjiDetailPage.css:178-188`) | Ad-hoc flat `1px` boxes; `.kanji-component-row` nests boxes inside `.monograph-shell` | Convert `.lexicon-filter-more-panel`, `.locale-fallback-notice`, `.deck-context-banner`, and `.deck-mnemonic-peek-box` to `<Surface variant="well">` (borderless `--color-surface` + `forced-colors: 1px solid CanvasText`). Unbox `.kanji-component-row` or convert to calm `<Surface variant="well" radius="squircle-sm">` matching sibling component lists |
| `.lexicon-kind-tag--radical` (`LexiconEntryResultList.css:28-53`) & `.radical-slug-emblem` (`shared.css:452-467`) | Dashed border on static badge/emblem visually clashes with `:disabled` (`1.5px dashed`) | Style `--radical` with solid `1px solid var(--color-border)` `.badge` (keeping `--kanji` vs `--radical` distinct via subtle text/icon or `.badge-muted`), and ensure `.radical-slug-emblem` uses solid `1px solid var(--color-border)` + `forced-colors` instead of dashed border |
| `.lexicon-sort-dir-btn` (`shared.css:90-136`) & `.search-help-trigger` (`SearchSyntaxHelp.css:2-41`) | Hand-rolled square icon buttons | Replace with `<IconButton variant="secondary" ... />` and delete duplicate CSS |
| Empty & error states (`LexiconNoMatchesEmpty.tsx`, `LexiconUnsyncedEmpty.tsx`, `LexiconAllView.tsx:297`, `KanjiLexiconView.tsx:404`, `RadicalsLexiconView.tsx:382`, `KanjiDetailPage.tsx:273`, `RadicalDetailPage.tsx:137`) | Duplicated `.lexicon-empty-state` and 3× repeated error `<section role="alert">` | Migrate empty states to `<EmptyState>` and query error blocks to `<AlertBanner tone="error" action={<Button variant="secondary" ...>Retry</Button>}>` (and migrate `KanjiDetailPage.tsx:601` `OverlayErrorBanner` to `<AlertBanner tone="error">`) |
| `LexiconPagination.tsx` (`shared.css:544-555`) | Feature-local pagination | Replace with `<ListPagination>` |
| Duplicated `SortControl` (`LexiconAllView.tsx:164-199`, `KanjiLexiconView.tsx:238-283`, `RadicalsLexiconView.tsx:235-280`), `MoreFiltersDisclosure` (`KanjiLexiconView.tsx:285-314`, `RadicalsLexiconView.tsx:282-311`), `MonographKanjiPreviewGrid` (`KanjiDetailPage.tsx:830-862`, `RadicalDetailPage.tsx:427-459`), tile renderers (`LexiconEntryResultList.tsx`, `KanjiResultList.tsx:80-105`, `RadicalResultList.tsx:90-118`) | Verbatim duplicated JSX & tile drift (missing `.lexicon-tabular-badge`, `.visually-hidden` stroke labels, radical frame on `RadicalResultList` tiles) | Extract feature-local `SortControl`, `MoreFiltersDisclosure`, `MonographKanjiPreviewGrid`, and `ScholarTile` (plus shared `.monograph-section-head` / `.monograph-view-all-link` unifying `KanjiDetailPage.css:270-293` & `RadicalDetailPage.css:60-83`) |
| `.kanji-notes-list` / `.kanji-note-entry` (`KanjiDetailPage.css:246-268`) | Cross-feature CSS coupling (`RadicalDetailPage`, `DeckStudyContext`, `EntryOverlayControls` depend on `KanjiDetailPage.css`) | Move `.kanji-notes-list` / `.kanji-note-entry` into `web/src/features/lexicon/shared.css` (or a dedicated `MonographNotes.css` imported directly by `RadicalDetailPage.tsx`, `DeckStudyContext.tsx`, and `EntryOverlayControls.tsx`) |
| Dead `.index-row-link`, `.index-row-body`, `.index-row-top`, `.index-row-meta` (`shared.css:289-377`) & duplicate `.lexicon-radical-glyph-frame` (`LexiconEntryResultList.css:2-21`) | Dead CSS left over from `EntryRow` migration; duplicate of `.entry-row-radical-frame` (`EntryRow.css:88-105`) | Delete dead `.index-row-*` CSS from `shared.css` and reuse `.entry-row-radical-frame` |
| Uppercase micro-labels (`.lexicon-field-label`, `.lexicon-filter-inline-label`, `.reading-group-row dt`, `.kanji-note-entry dt`, `.deck-mnemonic-peek-label`) | Duplicate micro-label CSS | Apply `.field-kicker` utility |
| `useDocumentTitle` (`lexicon/shared.ts:61-67`) | Duplicate hook | Re-export or import directly from `../../lib/useDocumentTitle` |

#### Button & Link Checklist
- Migrate `<button className="btn ...">` and `<Link className="btn ...">` across `LexiconAllView`, `KanjiLexiconView`, `RadicalsLexiconView`, `LexiconNoMatchesEmpty`, `KanjiDetailPage`, `RadicalDetailPage`, `DeckStudyContext`, `SearchSyntaxHelp`, and `ViewModeToggle` to `<Button>`, `<ButtonLink>`, and `<IconButton>`.

#### A11y, `forced-colors` & Test Gate
- **Test impact**: `LexiconNoMatchesEmpty.test.tsx:27`, `LexiconUnsyncedEmpty.test.tsx:21`, and `lexicon.test.tsx:1501` assert `section.lexicon-empty-state` / `.lexicon-empty-state--horizontal` — update to `<EmptyState>`'s semantic container / `role="status"` / heading queries while keeping `lexicon.test.tsx:1178,1626,1638` (`.lexicon-filter-bar`) intact. Verify `KanjiResultList.test.tsx`, `RadicalResultList.test.tsx`, `LexiconEntryResultList.test.tsx`, `SearchSyntaxHelp.test.tsx`, `StrokeOrderDiagram.test.tsx` pass.
- Verify `rg "radius-sm" web/src/` returns 0 hits after deleting `--radius-sm` from `tokens.css`.
- Verify `.search-help-key` measures `>= 44px` height on desktop (`pointer: fine`) and `.monograph-kanji-halo` uses `--color-surface-elevated` in Light & Dark.
- Run `make check`.

---

### Slice 8 — `collections/` (Final Polish, Cross-Feature Decoupling & `.status-card-body` Retirement)

**Why last**: `collections/` consumes shared patterns from every prior slice (`PageHeader`, `Tabs`, `EmptyState`, `ListPagination`, `AlertBanner`, `Popover.MenuItem`, `FormField.Group`, `UserIdentity`, `Surface`). Landing it last lets us delete the final cross-feature CSS couplings (`.bookmarks-pagination`, `OverlayErrorBanner.tsx` + `EntryOverlayControls.css:8-30`) and retire `.status-card-body` from `primitives.css`.

**Files touched**:
- `web/src/features/collections/CollectionsHubPage.tsx`, `CollectionViewPage.tsx`, `CollectionEditPage.tsx`, `CollectionSettingsTab.tsx`, `CollectionEditModals.tsx`, `AddToCollectionDialog.tsx`, `CloneCollectionDialog.tsx`, `ShareCollectionDialog.tsx`, `QuickAddBar.tsx`, `CollectionFieldError.tsx`, `shared.ts`, `collections.css`, `collections.test.tsx`
- *(Global retirements)*: delete `.status-card-body` (and `.status-card`) from `web/src/styles/components/primitives.css`; delete `.bookmarks-pagination` from `web/src/features/overlays/BookmarksPage.css`; delete `web/src/features/overlays/OverlayErrorBanner.tsx` and `.overlay-alert-*` from `web/src/features/overlays/EntryOverlayControls.css` (and remove `collections/CollectionFieldError.tsx` once replaced by `extractFieldError` + `<FormField.Error>`).

#### Before → After Mapping

| Current (`file:line`) | Issue | Target Replacement |
| --- | --- | --- |
| `.collections-head` (`CollectionsHubPage.tsx:267`, `CollectionEditPage.tsx:394`, `CollectionViewPage.tsx:250`, `collections.css:8-17`) + `<Tabs bordered>` (`CollectionsHubPage.tsx:280`, `CollectionEditPage.tsx:405`) | **Stacked double `1px` horizontal rules** (`collections-head` bottom rule directly above `<Tabs bordered>`) | Migrate `CollectionsHubPage` & `CollectionEditPage` to `<PageHeader divider={false} ...>` before `<Tabs bordered>`; migrate `CollectionViewPage` to `<PageHeader divider ...>` (with breadcrumb/back-link slot) |
| `.collections-empty` & duplicated 404/error + back-link (`CollectionViewPage.tsx:180-202,488`, `CollectionEditPage.tsx:77-99,550`, `CollectionsHubPage.tsx:335-370`) | Custom empty states duplicating `BookmarksPage.css` + identical 404 blocks | Replace with `<EmptyState>` (with `illustration="fallen-leaves"` on hub) and extract a shared `CollectionNotFoundState` wrapping `<EmptyState>` + `<AlertBanner>` |
| `.bookmarks-pagination` (`CollectionsHubPage.tsx:432`, `CollectionViewPage.tsx:545`) | **Implicit CSS dependency** on `overlays/BookmarksPage.css:261` (not imported!) | Replace with `<ListPagination>` and delete `.bookmarks-pagination` from `BookmarksPage.css` |
| `OverlayErrorBanner` (`AddToCollectionDialog`, `CloneCollectionDialog`, `CollectionEditModals`, `CollectionSettingsTab`, `CollectionViewPage`, `CollectionsHubPage`, `QuickAddBar`, `ShareCollectionDialog`) + `CollectionFieldError.tsx` | **Implicit CSS dependency** on `EntryOverlayControls.css:8-30` + duplicate error-extraction helper | Migrate all callers to `<AlertBanner tone="error">` + `extractFieldError` + `<FormField.Error>`. Delete `OverlayErrorBanner.tsx`, `.overlay-alert-*` (`EntryOverlayControls.css:8-30`), and `CollectionFieldError.tsx` |
| `.collection-overflow-popover` / `.collection-overflow-item` / `.collection-overflow-danger` / `.collection-overflow-divider` (`CollectionViewPage.tsx:328-380`, `collections.css:308-358`) & `.collection-components-option` (`QuickAddBar.tsx:454-476`, `AddToCollectionDialog.tsx:304-328`, `collections.css:400-439`) | Reimplements `Popover` menu items & dividers; verbatim duplicated "Include components" picker | Replace menu items/dividers with `<Popover.MenuItem>` (`variant="danger"` on delete) and `<Popover.Divider>`. Extract shared `<IncludeComponentsPicker>` using `Popover.MenuItem` (or `ThemedSelect`) |
| 7 raw `<div className="momiji-field">` wrappers (`CollectionsHubPage.tsx:496,518`, `CollectionSettingsTab.tsx:240,275`, `ShareCollectionDialog.tsx:155`, `AddToCollectionDialog.tsx:261`, `CollectionEditModals.tsx:386`) | Manual `useId()` + `<span className="field-label">` wrapping `SegmentedControl` / target lists | Replace with `<FormField><FormField.Group>...</FormField.Group><FormField.Error /></FormField>` |
| `.collections-details` + `.collections-details-body` + `.collection-settings-group` (`CollectionsHubPage.tsx:489-586`, `collections.css:531-560,490`) | Flat `1px` box-in-box inside `ModalDialog`, stacking up to 4 straight `1px` lines inside one modal | Style `.collections-details` as `<Surface variant="well" tone="recessed" radius="squircle-sm">` with hover feedback on `<summary>`, and replace straight `1px` `.collections-details-body` / `.collection-settings-group` lines with `<Divider variant="inset" />` |
| `.collection-add-child-form` (`AddToCollectionDialog.tsx:207-247`, `collections.css:562-569`) | Box-in-box inside `ModalDialog` **AND renders a duplicate `.btn-primary`** (`:238`) alongside modal footer `.btn-primary` (`:372`, violating `DESIGN.md:115`) | Convert container to `<Surface variant="well" tone="recessed" padding="md" radius="squircle-sm">` and demote the inline sub-form submit (`:238`) to `<Button variant="secondary">` so the modal has strictly one `.btn-primary` |
| `.collection-quick-results` (`QuickAddBar.tsx:516`, `collections.css:441-448`) + `.collection-quick-batch-bar` (`:457`) + `.collection-in-deck-pill` (`QuickAddBar.tsx:597`, `collections.css:466-478`) | Flat `1px` box on `--color-surface` colliding with `--color-surface` children; straight internal batch-bar rule; `.collection-in-deck-pill` reimplements `.badge` | Wrap results in `<Surface variant="well" padding="sm" radius="squircle">`, replace `.collection-quick-batch-bar` border with `<Divider variant="inset" />`, and replace `.collection-in-deck-pill` with `<span className="badge badge-success">` (or `<span className="badge">` matching `--color-surface-elevated` / contrast against `--color-surface`) |
| `.collection-target-btn` (`AddToCollectionDialog.tsx:268`, `CollectionEditModals.tsx:394`, `collections.css:591-621`) | Half-carved (`1.2px 2px 2px 1.2px`, zero detent, zero `:active` settle, zero `:disabled` dashed rim) | Upgrade to `var(--border-carved)` + `box-shadow: 0 2px 0 var(--detent-neutral)` + `:active` settle + `:disabled` dashed floor (`DESIGN.md:60`) + `prefers-reduced-motion` |
| Inline Avatar + DisplayName + `@username` (`ShareCollectionDialog.tsx:202-212`, `CollectionsHubPage.tsx:403-410`, `CollectionViewPage.tsx:266-273`) | Duplicated identity pattern | Replace with `<UserIdentity>` |
| List rules (`.collections-list`/`.collection-card-row`, `.collection-entry-list`/`.collection-entry-list-item`, `.collection-sortable-row`, `.collection-member-row` in `collections.css:45-49,262-271,636`) | Asymmetric View vs. Edit ruling (`CollectionEditPage` lacks top rule); `.collection-member-row` last line touches `ModalDialog.Footer` | Normalize list spacing (`gap: var(--space-1)` on hoverable `EntryRow` / `.collection-card-link` lists without straight `1px` borders, or consistent `<Divider variant="subtle" />` between static rows with `:last-child` suppressed before `ModalDialog.Footer`) |
| Section dividers (`.collection-section + .collection-section`, `.collection-settings-group`, `.collection-danger-zone`, `.collection-unit-nav` in `collections.css:248,490,511,300`) | Straight `1px` borders | Replace with `<Divider variant="section" />` (and `<Divider variant="inset" />` inside modals/wells) |
| Duplicated feature forms/dialogs | Policy/defaults (`CollectionsHubPage.tsx:495-584` vs `CollectionSettingsTab.tsx:239-361`), Title+Description (`CollectionsHubPage.tsx:462-487` vs `CreateChildDeckDialog` vs `CloneCollectionDialog`), Target picker (`AddToCollectionDialog.tsx:263-289` vs `MoveItemDialog`), Delete mutation + `ConfirmDialog` (`CollectionViewPage.tsx:149-168,607-624` vs `CollectionSettingsTab.tsx:155-172,403-420`) | Extract feature-local `<CollectionPolicyFields>`, `<CollectionMetaFields>`, `<CollectionTargetList>`, and `useDeleteCollection` + `<DeleteCollectionConfirm>` |
| `useDocumentTitle` (`collections/shared.ts:24-30`) | Duplicate hook | Import from `../../lib/useDocumentTitle` and delete local copy |

#### Button & Link Checklist
- **Critical bug fixes**:
  - `ShareCollectionDialog.tsx:172-177`: remove `<Icon name="plus" className="icon-sm" />` from `<Button type="submit" variant="primary">` (`Invite`) — form submits MUST be text-only (`DESIGN.md:115`).
  - `CollectionViewPage.tsx:306-318`: add leading icon (`leadingIcon={collection.isSubscribed ? "check" : "plus"}`) to header `<Button variant="secondary">` (`Subscribe` / `Subscribed`, per `DESIGN.md:116`).
  - `AddToCollectionDialog.tsx:238`: demote inline create-subdeck submit from `.btn-primary` to `<Button variant="secondary" type="submit">` so the dialog keeps a single `.btn-primary`.
- Migrate all remaining `.btn-*` buttons and `<Link className="btn ...">` across `collections/` to `<Button>`, `<ButtonLink>`, and `<IconButton>` (e.g., `.collection-overflow-btn` at `CollectionViewPage.tsx:323` → `<IconButton variant="secondary" icon="more-horizontal" aria-label={...} />`).

#### Global Retirement & Final Verification Gate
- Delete `.status-card-body` (and `.status-card` if unused) from `web/src/styles/components/primitives.css`.
- Verify zero remaining deprecated references across the entire repo:
  - `rg "radius-sm|radius-md|status-card|field-stack|auth-alert|OverlayErrorBanner|overlay-alert|bookmarks-pagination|copy-once-box" web/src/` → **0 hits**.
- Update `collections.test.tsx` (note `:1283,1317` directly imports `OverlayErrorBanner` — migrate that test case to `<AlertBanner>` + `extractFieldError` or `AlertBanner.test.tsx`).
- Run `make check` and verify Light, Dark, and `forced-colors` modes across all 8 slices.
