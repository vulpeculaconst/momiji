# Design Mocks

This directory is the **temporary exploration workspace** for active [Design Loops](../../../.agents/skills/design-loop/SKILL.md) (Steps 2–4) **before** writing Go API handlers or React components.

Once an exploration direction is locked in and promoted into the canonical design system—[`../DESIGN.md`](../DESIGN.md), [`web/src/styles/`](../../../web/src/styles/), [`web/src/icons/`](../../../web/src/icons/), and [`../guide/index.html`](../guide/index.html)—superseded exploration rounds in this directory are pruned.

## Directory Convention

Group active explorations by sequential topic folder:

```text
docs/design/mocks/
  01-study-shell/
    variant-a.html
    variant-b.html
    variant-c.html
  02-kanji-review-card/
    variant-a.html
    variant-b.html
```

## Authoring Rules

1. **Standalone & Zero-Build**: Each `variant-*.html` file should open directly in a browser (via local static file server or `file://`) using self-contained CSS and local assets (never external CDNs) so variants can be compared side-by-side rapidly.
2. **Realistic Domain Content**: Always use authentic Japanese university Kanji, radicals, kun/on readings with `<ruby>` furigana, and FSRS intervals (e.g., `響`, `紅葉`, `鬱`, radical `言` / `音`, phonetic `郷`), never Lorem Ipsum.
3. **Both Modes & Viewports**: Test every variant in Warm Washi light and Charcoal Dark `color-scheme` and across desktop (`>= 1280px`) and mobile (`390px`) widths.
4. **Promote, Then Prune**: After the user locks in a direction, extract the winning tokens, layout rules, and standalone `.svg` assets into `web/src/styles/`, `web/src/ui/`, `web/src/icons/`, `docs/design/DESIGN.md`, and `docs/design/guide/`—then delete superseded exploration drafts.
