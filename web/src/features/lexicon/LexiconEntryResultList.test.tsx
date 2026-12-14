import "@testing-library/jest-dom/vitest";
import type { LexiconEntryListItem, OverlayBadgeDTO } from "@momiji/core/api";
import { createI18nInstance } from "@momiji/core/i18n";
import { cleanup, render, screen } from "@testing-library/react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter } from "react-router";
import { afterEach, describe, expect, it } from "vitest";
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

  it("renders mixed kanji and radical rows with distinct glyph framing, kind tags, metadata, bookmarks, and fallback", async () => {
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

    await renderEntryList({
      items: SAMPLE_ENTRIES,
      viewMode: "rows",
      locale: "de",
      badgeMap,
      formatPosition: (pos) => (pos === "hen" ? "Left" : pos),
    });

    expect(screen.getByRole("list")).toHaveClass("index-row-list");

    const links = screen.getAllByRole("link");
    expect(links).toHaveLength(3);
    expect(links[0]).toHaveClass("entry-row");
    expect(links[0]).toHaveAttribute("href", "/lexicon/kanji/k_hibiki");
    expect(links[1]).toHaveAttribute("href", "/lexicon/radicals/rad_sanzui");
    expect(links[2]).toHaveAttribute("href", "/lexicon/radicals/rad_shita_mizu");

    // Kanji uses open glyph; radical uses framed seal glyph or slug emblem.
    expect(screen.getByText("響")).toHaveClass("index-row-char");
    expect(screen.getByText("氵")).toHaveClass("lexicon-radical-glyph-frame");
    expect(screen.getByText("bottom-water")).toHaveClass("radical-slug-emblem");

    expect(screen.getByText("echo, resound")).toBeInTheDocument();
    expect(screen.queryByText("reverberate")).not.toBeInTheDocument();
    expect(screen.getByText("キョウ / ひび.く")).toBeInTheDocument();
    expect(screen.getByText("Three-drop Water")).toBeInTheDocument();
    expect(screen.getByText("さんずい")).toHaveAttribute("lang", "ja");

    const posItem = screen.getByText("Left").closest(".radical-row-position-item");
    expect(posItem).not.toBeNull();
    expect(posItem?.querySelector("svg.icon")).toBeInTheDocument();

    expect(screen.getByText("Kanji")).toHaveClass("lexicon-kind-tag--kanji");
    expect(screen.getAllByText("Radical")).toHaveLength(2);
    expect(screen.getByText("N1")).toBeInTheDocument();
    expect(screen.getByText("20 strokes")).toBeInTheDocument();
    expect(screen.getByText("Phono-Semantic")).toBeInTheDocument();
    expect(screen.getByText("Kangxi #85")).toBeInTheDocument();
    expect(screen.getByText("3 strokes")).toBeInTheDocument();
    expect(screen.getAllByText("de→en")).toHaveLength(3);
    expect(screen.getByRole("img", { name: "Bookmarked" })).toBeInTheDocument();
  });

  it("renders mixed kanji and radical grid tiles with footers, compact counts, and position icons", async () => {
    await renderEntryList({
      items: SAMPLE_ENTRIES.slice(0, 2),
      viewMode: "grid",
      locale: "en",
      badgeMap: new Map(),
      formatPosition: (pos) => (pos === "hen" ? "Left" : pos),
    });

    expect(screen.getByRole("list")).toHaveClass("scholar-tile-grid");
    const links = screen.getAllByRole("link");
    expect(links[0]).toHaveClass("scholar-tile-link", "lexicon-entry-tile-link");
    expect(links[1]).toHaveClass("scholar-tile-link", "lexicon-entry-tile-link");

    expect(screen.getByText("響")).toHaveClass("index-row-char");
    expect(screen.getByText("氵")).toHaveClass(
      "lexicon-radical-glyph-frame",
      "lexicon-radical-glyph-frame--tile",
    );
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
  });

  it("keeps incomplete kanji entries in the kanji branch instead of falling through to radicals", async () => {
    const partialKanji: LexiconEntryListItem = {
      id: "k_partial",
      kind: "kanji",
      character: "龍",
      strokeCount: 16,
      resolvedLocale: "en",
      tags: [],
      createdAt: "2026-12-13T00:00:00Z",
      updatedAt: "2026-12-13T00:00:00Z",
    };

    await renderEntryList({
      items: [partialKanji],
      viewMode: "rows",
      locale: "en",
      badgeMap: new Map(),
      formatPosition: (pos) => pos,
    });

    const link = screen.getByRole("link");
    expect(link).toHaveAttribute("href", "/lexicon/kanji/k_partial");
    expect(screen.getByText("Kanji")).toBeInTheDocument();
    expect(screen.queryByText("Radical")).not.toBeInTheDocument();
  });
});
