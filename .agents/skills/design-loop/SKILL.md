---
name: design-loop
description: Persisted 5-step visual design workflow for creating static HTML/CSS mocks, inspecting light/dark screenshots, locking in visual direction, and promoting tokens and SVGs into Momiji. Use before designing new UI screens, components, or changing visual tokens.
---

# Momiji Design Loop

Execute this 5-step loop whenever designing a new screen, redesigning an existing UI/dialog, or updating visual tokens so Momiji stays cohesive and free of generic AI-slop aesthetics. Prefer showing concrete interactive mocks over asking abstract multiple-choice layout questions.

## Step 1: Load Context & Web Guidance

1. Read [`docs/design/DESIGN.md`](../../docs/design/DESIGN.md) (domain constraints and anti-slop guardrails).
2. Read `web/src/styles/tokens.css` (current `--color-bg`, `--color-surface`, `--color-text`, `--color-text-muted`, `--color-border`, `--color-accent`, `--font-sans`, `--font-ja`).
3. Invoke the global `modern-web-guidance` skill before authoring mock HTML/CSS (`Baseline 2024 / Newly available` with `@supports` / `popover` fallbacks).

## Step 2: Create 2–3 Distinct Static Mock Variants

Create a sequential topic directory `docs/design/mocks/<nn-topic>/` (e.g., `01-study-shell/` or `02-kanji-card/`) with 2–3 standalone HTML/CSS files (`variant-a.html`, `variant-b.html`, `variant-c.html`).

Requirements for every variant:
- Explore genuinely different **interaction models and information architectures** (e.g., toggle-pill board vs. structured checklist ledger vs. direct-manipulation workbench)—not the same primary control with one sub-section moved between a tab, disclosure, or sidebar.
- Use realistic university Kanji & Radical SRS data (e.g., `桜`, `紅葉`, `鬱`, `森`, radical breakdowns like `木 + 炎`, kun/on readings with `<ruby>` furigana, and SRS interval labels)—never Lorem Ipsum.
- Support both light ("washi paper") and dark ("sumi ink") `color-scheme` via `light-dark()` tokens.

## Step 3: Visual Inspection & Anti-Slop Critique

Preview the mock variants in a real browser via the `browser` subagent (serving `docs/design/mocks/` locally or opening the files):
- Capture and inspect screenshots in **both light and dark mode**.
- Capture and inspect **both desktop (~1280px+) and mobile (~390px) viewports**.
- Critique each variant explicitly against `docs/design/DESIGN.md`:
  - Are dense Kanji strokes and `<ruby>` furigana crisp without clipping or collision?
  - Are surfaces calm for 30–60 minute study sessions?
  - Zero purple/blue SaaS gradients, glassmorphism, neon glow, emoji icons, or fake stats cards?
- **Mandatory SVG & Icon Verification** (never promote blind one-shot SVGs):
  - Inspect every new or modified SVG rendered in real Chromium (`browser` subagent) at **actual UI sizes (`16px`, `18px`)** and **magnified (`48px`)** in both Light and Dark mode before promoting.
  - For carved/stamped marks (e.g., hanko seals), render binary `100%` ink vs `0%` paper void using compound `fill-rule="evenodd"` cutouts (never darker secondary vein fills), keeping non-cutout stems in a separate `<path>` if boundaries sit near each other.
  - Follow [`docs/design/SVG_WORKFLOW_EVAL.md`](../../docs/design/SVG_WORKFLOW_EVAL.md) to pick the right pipeline per graphic type (`lucide-react` behind `Icon.tsx` for standard single-tone UI glyphs, parametric Node.js script + render loop for geometric diagram families, alpha-matted rasters for painterly vignettes).
- **Pair `impeccable` Reference Checks**: Run `.agents/skills/impeccable/scripts/impeccable detect --json web/src/features web/src/ui web/src/styles` and critique against `.agents/skills/impeccable/reference/{craft-floor,critique,audit}.md` before locking UI specs or signing off visual polish.

## Step 4: Iterate & Lock In with the User

Present the variants, trade-offs, and screenshots to the user. Iterate on the preferred direction until the user explicitly approves and locks in the design.

## Step 5: Promote & Verify

1. Promote locked tokens and rules into `web/src/styles/` (`tokens.css`, `app.css`, `base.css`, `fonts.css`, `layout.css`, `components/*.css`, `utilities.css`) and colocated `web/src/ui/*/*.css` / `web/src/features/*/*.css`.
2. Register standard single-tone UI glyphs (`lucide-react`, `strokeWidth={1.75}`) or standalone custom/duotone `.svg` files (`packages/icons/src/*.svg`) in [`packages/icons/src/index.ts`](../../../packages/icons/src/index.ts) and [`web/src/ui/Icon/Icon.tsx`](../../web/src/ui/Icon/Icon.tsx) (preserving `viewBox`, `var(--icon-accent)` / `currentColor`, semantic `<g id="...">` groups where multi-part, and `fill-rule="evenodd"`).
3. Wire React components and feature views under `web/src/` (preferring native HTML first, selective `react-aria-components` where warranted, and `<Trans>` components for inline styled copy).
4. Update [`docs/design/DESIGN.md`](../../docs/design/DESIGN.md) and [`docs/design/guide/index.html`](../../docs/design/guide/index.html) for any newly locked surface patterns, and prune temporary `docs/design/mocks/` folders once promoted.
5. Run verification:

```bash
make generate
make build
make check
```
6. Verify live built assets under strict CSP (`style-src 'self'; worker-src 'self'`) in headless Chromium: confirm zero console errors, zero CSP violations, unclipped Top-Layer `popover="auto"` menus inside `<dialog>`, `0px` vertical input reflow, and `prefers-reduced-motion` safety on animations.
