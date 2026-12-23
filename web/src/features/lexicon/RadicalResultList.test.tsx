import "@testing-library/jest-dom/vitest";
import type { OverlayBadgeDTO, RadicalListItem } from "@momiji/core/api";
import { createI18nInstance } from "@momiji/core/i18n";
import { cleanup, render, screen } from "@testing-library/react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter } from "react-router";
import { afterEach, describe, expect, it } from "vitest";
import { axe } from "vitest-axe";
import { RadicalResultList, type RadicalResultListProps } from "./RadicalResultList";

const SAMPLE_RADICALS: readonly RadicalListItem[] = [
  {
    id: "rad_sanzui",
    slug: "three-drop-water",
    character: "氵",
    japaneseName: "さんずい",
    kangxiNumber: 85,
    strokeCount: 3,
    canonicalRadicalId: "rad_mizu",
    positions: ["hen"],
    resolvedLocale: "en",
    name: "Three-drop Water",
    mnemonic: null,
    tags: [],
    createdAt: "2026-12-13T00:00:00Z",
    updatedAt: "2026-12-13T00:00:00Z",
  },
  {
    id: "rad_shita_mizu",
    slug: "bottom-water",
    character: null,
    japaneseName: "",
    kangxiNumber: null,
    strokeCount: 5,
    canonicalRadicalId: "rad_mizu",
    positions: [],
    resolvedLocale: "en",
    name: "Bottom Water",
    mnemonic: null,
    tags: [],
    createdAt: "2026-12-13T00:00:00Z",
    updatedAt: "2026-12-13T00:00:00Z",
  },
];

async function renderRadicalList(props: RadicalResultListProps) {
  const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
  return render(
    <I18nextProvider i18n={i18n}>
      <MemoryRouter>
        <RadicalResultList {...props} />
      </MemoryRouter>
    </I18nextProvider>,
  );
}

describe("RadicalResultList", () => {
  afterEach(() => {
    cleanup();
  });

  it("renders row mode with glyph/slug emblems, position icons, kangxi number, bookmark, and locale fallback", async () => {
    const badgeMap = new Map<string, OverlayBadgeDTO>([
      [
        "rad_sanzui",
        {
          entryId: "rad_sanzui",
          bookmarked: true,
          hasMnemonic: false,
          hasNote: false,
          readingSelectionMode: "all_except_hidden",
          readingRuleCount: 0,
          customReadingCount: 0,
          meaningSelectionMode: "all_except_hidden",
          meaningRuleCount: 0,
          synonymCount: 0,
          tags: [],
        },
      ],
    ]);

    const { container } = await renderRadicalList({
      items: SAMPLE_RADICALS,
      viewMode: "rows",
      locale: "de",
      badgeMap,
      formatPosition: (pos) => (pos === "hen" ? "Left" : pos),
    });

    expect(screen.getByRole("list")).toHaveClass("index-row-list");

    const links = screen.getAllByRole("link");
    expect(links).toHaveLength(2);
    const [sanzuiLink, shitaMizuLink] = links;
    expect(sanzuiLink).toHaveClass("entry-row");
    expect(sanzuiLink).toHaveAttribute("href", "/lexicon/radicals/rad_sanzui");
    expect(sanzuiLink).toHaveAttribute("data-entity", "radical");
    expect(shitaMizuLink).toHaveAttribute("href", "/lexicon/radicals/rad_shita_mizu");
    expect(shitaMizuLink).toHaveAttribute("data-entity", "radical");
    expect(screen.queryByRole("img", { name: "Radical" })).not.toBeInTheDocument();

    expect(screen.getByText("氵").closest(".entity-specimen")).toHaveAttribute(
      "data-entity",
      "radical",
    );
    const slugEl = screen.getByText("bottom-water");
    expect(slugEl).toHaveClass("lexicon-radical-slug");
    expect(slugEl.closest(".entry-row-summary")).not.toBeNull();
    expect(
      shitaMizuLink?.querySelector('.entity-specimen[data-entity="radical"] .entity-specimen-mark'),
    ).toBeInTheDocument();
    expect(screen.getByText("さんずい")).toHaveAttribute("lang", "ja");

    const posItem = screen.getByText("Left").closest(".radical-row-position-item");
    expect(posItem).not.toBeNull();
    expect(posItem?.querySelector("svg.icon")).toBeInTheDocument();

    expect(screen.getByText("Kangxi #85")).toBeInTheDocument();
    expect(screen.getByText("3 strokes")).toBeInTheDocument();
    expect(screen.getAllByText("de→en")).toHaveLength(2);
    expect(screen.getByRole("img", { name: "Bookmarked" })).toBeInTheDocument();
    expect(container.querySelectorAll("[style]")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();
  });

  it("renders grid tile mode with elevated EntitySpecimen, slug summary, no empty footer, and compact Kangxi and stroke badges", async () => {
    const { container } = await renderRadicalList({
      items: SAMPLE_RADICALS,
      viewMode: "grid",
      locale: "en",
      badgeMap: new Map(),
      formatPosition: (pos) => pos,
    });

    expect(screen.getByRole("list")).toHaveClass("scholar-tile-grid");
    const links = screen.getAllByRole("link");
    expect(links[0]).toHaveClass("scholar-tile-link");
    expect(links[0]).toHaveAttribute("data-entity", "radical");
    expect(screen.getByText("氵").closest(".entity-specimen")).toHaveAttribute(
      "data-surface",
      "elevated",
    );
    expect(screen.getByText("bottom-water")).toHaveClass("lexicon-radical-slug");
    expect(container.querySelector(".lexicon-tile-foot")).toBeNull();
    expect(screen.queryByRole("img", { name: "Radical" })).not.toBeInTheDocument();
    expect(screen.getByText("#85")).toBeInTheDocument();
    expect(screen.getByText("3")).toBeInTheDocument();
    expect(screen.getByText("Three-drop Water")).toBeInTheDocument();
    expect(container.querySelectorAll("[style]")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();
  });
});
