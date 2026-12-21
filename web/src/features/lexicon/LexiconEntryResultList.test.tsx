import "@testing-library/jest-dom/vitest";
import type { LexiconEntryListItem, OverlayBadgeDTO } from "@momiji/core/api";
import { createI18nInstance } from "@momiji/core/i18n";
import { cleanup, render, screen, within } from "@testing-library/react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter } from "react-router";
import { afterEach, describe, expect, it } from "vitest";
import { axe } from "vitest-axe";
import { LexiconEntryResultList, type LexiconEntryResultListProps } from "./LexiconEntryResultList";

const SAMPLE_ENTRIES: readonly LexiconEntryListItem[] = [
  {
    id: "k_hibiki",
    kind: "kanji",
    character: "響",
    strokeCount: 20,
    resolvedLocale: "en",
    tags: [],
    createdAt: "2026-12-13T00:00:00Z",
    updatedAt: "2026-12-13T00:00:00Z",
    kanji: {
      codepoint: "U+97FF",
      jlptLevel: 1,
      joyoGrade: 8,
      frequencyRank: 1120,
      compositionType: "phono_semantic",
      kangxiRadicalId: "rad_oto",
      meanings: [
        { text: "echo", isPrimary: true, sortOrder: 0 },
        { text: "resound", isPrimary: true, sortOrder: 1 },
        { text: "reverberate", isPrimary: false, sortOrder: 2 },
      ],
      readings: [
        {
          type: "on",
          reading: "キョウ",
          okurigana: "",
          isPrimary: true,
          isJoyo: true,
          sortOrder: 0,
        },
        {
          type: "kun",
          reading: "ひび",
          okurigana: "く",
          isPrimary: true,
          isJoyo: true,
          sortOrder: 0,
        },
      ],
    },
  },
  {
    id: "rad_sanzui",
    kind: "radical",
    character: "氵",
    strokeCount: 3,
    resolvedLocale: "en",
    tags: [],
    createdAt: "2026-12-13T00:00:00Z",
    updatedAt: "2026-12-13T00:00:00Z",
    radical: {
      slug: "three-drop-water",
      japaneseName: "さんずい",
      kangxiNumber: 85,
      canonicalRadicalId: "rad_mizu",
      positions: ["hen"],
      name: "Three-drop Water",
      mnemonic: "",
    },
  },
  {
    id: "rad_shita_mizu",
    kind: "radical",
    character: null,
    strokeCount: 5,
    resolvedLocale: "en",
    tags: [],
    createdAt: "2026-12-13T00:00:00Z",
    updatedAt: "2026-12-13T00:00:00Z",
    radical: {
      slug: "bottom-water",
      japaneseName: "",
      kangxiNumber: null,
      canonicalRadicalId: "rad_mizu",
      positions: [],
      name: "Bottom Water",
      mnemonic: "",
    },
  },
];

async function renderEntryList(props: LexiconEntryResultListProps) {
  const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
  return render(
    <I18nextProvider i18n={i18n}>
      <MemoryRouter>
        <LexiconEntryResultList {...props} />
      </MemoryRouter>
    </I18nextProvider>,
  );
}

describe("LexiconEntryResultList", () => {
  afterEach(() => {
    cleanup();
  });

  it("renders mixed kanji and radical rows with EntitySpecimen, EntityStamp seals, slug summary, metadata, bookmarks, and fallback", async () => {
    const badgeMap = new Map<string, OverlayBadgeDTO>([
      [
        "k_hibiki",
        {
          entryId: "k_hibiki",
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

    const { container } = await renderEntryList({
      items: SAMPLE_ENTRIES,
      viewMode: "rows",
      locale: "de",
      badgeMap,
      formatPosition: (pos) => (pos === "hen" ? "Left" : pos),
    });

    expect(screen.getByRole("list")).toHaveClass("index-row-list");

    const links = screen.getAllByRole("link");
    expect(links).toHaveLength(3);
    const [kanjiLink, sanzuiLink, shitaMizuLink] = links;
    if (!kanjiLink || !sanzuiLink || !shitaMizuLink) {
      throw new Error("Expected 3 lexicon entry links");
    }
    expect(kanjiLink).toHaveClass("entry-row");
    expect(kanjiLink).toHaveAttribute("href", "/lexicon/kanji/k_hibiki");
    expect(kanjiLink).toHaveAttribute("data-entity", "kanji");
    expect(sanzuiLink).toHaveAttribute("href", "/lexicon/radicals/rad_sanzui");
    expect(sanzuiLink).toHaveAttribute("data-entity", "radical");
    expect(shitaMizuLink).toHaveAttribute("href", "/lexicon/radicals/rad_shita_mizu");
    expect(shitaMizuLink).toHaveAttribute("data-entity", "radical");

    // Kanji and radical rows render EntitySpecimen wells; characterless radical surfaces slug in summary.
    expect(screen.getByText("響").closest(".entity-specimen")).toHaveAttribute(
      "data-entity",
      "kanji",
    );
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

    expect(screen.getByText("echo, resound")).toBeInTheDocument();
    expect(screen.queryByText("reverberate")).not.toBeInTheDocument();
    expect(screen.getByText("キョウ / ひび.く")).toBeInTheDocument();
    expect(screen.getByText("Three-drop Water")).toBeInTheDocument();
    expect(screen.getByText("さんずい")).toHaveAttribute("lang", "ja");

    const posItem = screen.getByText("Left").closest(".radical-row-position-item");
    expect(posItem).not.toBeNull();
    expect(posItem?.querySelector("svg.icon")).toBeInTheDocument();

    // Mixed rows dual-code with EntityStamp seals instead of legacy kind tags.
    expect(container.querySelector(".lexicon-kind-tag")).toBeNull();
    expect(within(kanjiLink).getByRole("img", { name: "Kanji" })).toBeInTheDocument();
    expect(within(sanzuiLink).getByRole("img", { name: "Radical" })).toBeInTheDocument();
    expect(within(shitaMizuLink).getByRole("img", { name: "Radical" })).toBeInTheDocument();
    expect(screen.getByText("N1")).toBeInTheDocument();
    expect(screen.getByText("20 strokes")).toBeInTheDocument();
    expect(screen.getByText("Phono-Semantic")).toBeInTheDocument();
    expect(screen.getByText("Kangxi #85")).toBeInTheDocument();
    expect(screen.getByText("3 strokes")).toBeInTheDocument();
    expect(screen.getAllByText("de→en")).toHaveLength(3);
    expect(screen.getByRole("img", { name: "Bookmarked" })).toBeInTheDocument();
    expect(container.querySelectorAll("[style]")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();
  });

  it("renders mixed kanji and radical grid tiles with elevated EntitySpecimen, EntityStamp seals, slug summary, compact counts, and position icons", async () => {
    const { container } = await renderEntryList({
      items: SAMPLE_ENTRIES,
      viewMode: "grid",
      locale: "en",
      badgeMap: new Map(),
      formatPosition: (pos) => (pos === "hen" ? "Left" : pos),
    });

    expect(screen.getByRole("list")).toHaveClass("scholar-tile-grid");
    const links = screen.getAllByRole("link");
    expect(links).toHaveLength(3);
    const [kanjiLink, sanzuiLink, shitaMizuLink] = links;
    if (!kanjiLink || !sanzuiLink || !shitaMizuLink) {
      throw new Error("Expected 3 lexicon entry tiles");
    }
    expect(kanjiLink).toHaveClass("scholar-tile-link", "lexicon-entry-tile-link");
    expect(kanjiLink).toHaveAttribute("data-entity", "kanji");
    expect(sanzuiLink).toHaveClass("scholar-tile-link", "lexicon-entry-tile-link");
    expect(sanzuiLink).toHaveAttribute("data-entity", "radical");
    expect(shitaMizuLink).toHaveAttribute("data-entity", "radical");

    expect(screen.getByText("響").closest(".entity-specimen")).toHaveAttribute(
      "data-surface",
      "elevated",
    );
    expect(screen.getByText("氵").closest(".entity-specimen")).toHaveAttribute(
      "data-surface",
      "elevated",
    );
    expect(screen.getByText("bottom-water")).toHaveClass("lexicon-radical-slug");
    expect(container.querySelector(".lexicon-kind-tag")).toBeNull();
    expect(within(kanjiLink).getByRole("img", { name: "Kanji" })).toBeInTheDocument();
    expect(within(sanzuiLink).getByRole("img", { name: "Radical" })).toBeInTheDocument();
    expect(within(shitaMizuLink).getByRole("img", { name: "Radical" })).toBeInTheDocument();
    expect(screen.getByText("N1")).toBeInTheDocument();
    expect(screen.getByText("20")).toHaveAttribute("aria-hidden", "true");
    expect(screen.getByText("20 strokes")).toHaveClass("visually-hidden");
    expect(screen.getByText("#85")).toHaveAttribute("aria-hidden", "true");
    expect(screen.getByText("Kangxi #85")).toHaveClass("visually-hidden");
    expect(screen.getByText("3")).toHaveAttribute("aria-hidden", "true");
    expect(screen.getByText("3 strokes")).toHaveClass("visually-hidden");
    expect(screen.getByText("Phono-Semantic")).toBeInTheDocument();
    const tilePos = screen.getByTitle("Left");
    expect(tilePos.querySelector("svg.icon")).toBeInTheDocument();
    expect(tilePos).toHaveTextContent("Left");
    expect(container.querySelectorAll("[style]")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();
  });

  it("keeps incomplete kanji entries in the kanji branch instead of falling through to radicals", async () => {
    const partialKanji = {
      id: "k_partial",
      kind: "kanji",
      character: "龍",
      strokeCount: 16,
      resolvedLocale: "en",
      tags: [],
      createdAt: "2026-12-13T00:00:00Z",
      updatedAt: "2026-12-13T00:00:00Z",
    } as unknown as LexiconEntryListItem;

    await renderEntryList({
      items: [partialKanji],
      viewMode: "rows",
      locale: "en",
      badgeMap: new Map(),
      formatPosition: (pos) => pos,
    });

    const link = screen.getByRole("link");
    expect(link).toHaveAttribute("href", "/lexicon/kanji/k_partial");
    expect(link).toHaveAttribute("data-entity", "kanji");
    expect(screen.getByRole("img", { name: "Kanji" })).toBeInTheDocument();
    expect(screen.queryByRole("img", { name: "Radical" })).not.toBeInTheDocument();
  });
});
