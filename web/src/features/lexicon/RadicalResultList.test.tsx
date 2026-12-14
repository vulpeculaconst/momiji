import "@testing-library/jest-dom/vitest";
import type { OverlayBadgeDTO, RadicalListItem } from "@momiji/core/api";
import { createI18nInstance } from "@momiji/core/i18n";
import { cleanup, render, screen } from "@testing-library/react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter } from "react-router";
import { afterEach, describe, expect, it } from "vitest";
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
    mnemonic: "",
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
    mnemonic: "",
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

    await renderRadicalList({
      items: SAMPLE_RADICALS,
      viewMode: "rows",
      locale: "de",
      badgeMap,
      formatPosition: (pos) => (pos === "hen" ? "Left" : pos),
    });

    expect(screen.getByRole("list")).toHaveClass("index-row-list");

    const links = screen.getAllByRole("link");
    expect(links).toHaveLength(2);
    expect(links[0]).toHaveClass("entry-row");
    expect(links[0]).toHaveAttribute("href", "/lexicon/radicals/rad_sanzui");
    expect(links[1]).toHaveAttribute("href", "/lexicon/radicals/rad_shita_mizu");

    expect(screen.getByText("氵")).toHaveClass("index-row-char");
    expect(screen.getByText("bottom-water")).toHaveClass("radical-slug-emblem");
    expect(screen.getByText("さんずい")).toHaveAttribute("lang", "ja");

    const posItem = screen.getByText("Left").closest(".radical-row-position-item");
    expect(posItem).not.toBeNull();
    expect(posItem?.querySelector("svg.icon")).toBeInTheDocument();

    expect(screen.getByText("Kangxi #85")).toBeInTheDocument();
    expect(screen.getByText("3 strokes")).toBeInTheDocument();
    expect(screen.getAllByText("de→en")).toHaveLength(2);
    expect(screen.getByRole("img", { name: "Bookmarked" })).toBeInTheDocument();
  });

  it("renders grid tile mode with compact Kangxi and stroke badges", async () => {
    await renderRadicalList({
      items: SAMPLE_RADICALS.slice(0, 1),
      viewMode: "grid",
      locale: "en",
      badgeMap: new Map(),
      formatPosition: (pos) => pos,
    });

    expect(screen.getByRole("list")).toHaveClass("scholar-tile-grid");
    expect(screen.getByRole("link")).toHaveClass("scholar-tile-link");
    expect(screen.getByText("#85")).toBeInTheDocument();
    expect(screen.getByText("3")).toBeInTheDocument();
    expect(screen.getByText("Three-drop Water")).toBeInTheDocument();
  });
});
