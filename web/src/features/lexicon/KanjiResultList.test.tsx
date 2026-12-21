import "@testing-library/jest-dom/vitest";
import type { KanjiListItem, OverlayBadgeDTO } from "@momiji/core/api";
import { createI18nInstance } from "@momiji/core/i18n";
import { cleanup, render, screen } from "@testing-library/react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter } from "react-router";
import { afterEach, describe, expect, it } from "vitest";
import { axe } from "vitest-axe";
import { KanjiResultList, type KanjiResultListProps } from "./KanjiResultList";

const SAMPLE_ITEMS: readonly KanjiListItem[] = [
  {
    id: "k_hibiki",
    character: "響",
    codepoint: "U+97FF",
    strokeCount: 20,
    jlptLevel: 1,
    joyoGrade: 8,
    frequencyRank: 1120,
    compositionType: "phono_semantic",
    kangxiRadicalId: "rad_oto",
    resolvedLocale: "en",
    createdAt: "2026-12-13T00:00:00Z",
    updatedAt: "2026-12-13T00:00:00Z",
    meanings: [
      { text: "echo", isPrimary: true, sortOrder: 0 },
      { text: "resound", isPrimary: true, sortOrder: 1 },
      { text: "reverberate", isPrimary: false, sortOrder: 2 },
    ],
    readings: [
      { type: "on", reading: "キョウ", okurigana: "", isPrimary: true, isJoyo: true, sortOrder: 0 },
      {
        type: "kun",
        reading: "ひび",
        okurigana: "く",
        isPrimary: true,
        isJoyo: true,
        sortOrder: 0,
      },
    ],
    tags: [],
  },
  {
    id: "k_secondary_only",
    character: "紅",
    codepoint: "U+7D05",
    strokeCount: 9,
    jlptLevel: null,
    joyoGrade: 6,
    frequencyRank: 1450,
    compositionType: "ideograph",
    kangxiRadicalId: null,
    resolvedLocale: "en",
    createdAt: "2026-12-13T00:00:00Z",
    updatedAt: "2026-12-13T00:00:00Z",
    meanings: [{ text: "crimson", isPrimary: false, sortOrder: 0 }],
    readings: [],
    tags: [],
  },
];

async function renderKanjiList(props: KanjiResultListProps) {
  const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
  return render(
    <I18nextProvider i18n={i18n}>
      <MemoryRouter>
        <KanjiResultList {...props} />
      </MemoryRouter>
    </I18nextProvider>,
  );
}

describe("KanjiResultList", () => {
  afterEach(() => {
    cleanup();
  });

  it("renders row mode with primary meanings, readings preview, badges, bookmark, and locale fallback", async () => {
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

    const { container } = await renderKanjiList({
      items: SAMPLE_ITEMS,
      viewMode: "rows",
      locale: "de",
      badgeMap,
    });

    const list = screen.getByRole("list");
    expect(list).toHaveClass("index-row-list");

    const links = screen.getAllByRole("link");
    expect(links).toHaveLength(2);
    expect(links[0]).toHaveClass("entry-row");
    expect(links[0]).toHaveAttribute("href", "/lexicon/kanji/k_hibiki");
    expect(links[0]).toHaveAttribute("data-entity", "kanji");
    expect(links[1]).toHaveAttribute("href", "/lexicon/kanji/k_secondary_only");
    expect(links[1]).toHaveAttribute("data-entity", "kanji");
    expect(screen.queryByRole("img", { name: "Kanji" })).not.toBeInTheDocument();

    expect(screen.getByText("echo, resound")).toBeInTheDocument();
    expect(screen.queryByText("reverberate")).not.toBeInTheDocument();
    expect(screen.getByText("キョウ / ひび.く")).toBeInTheDocument();
    expect(screen.getByText("crimson")).toBeInTheDocument();

    expect(screen.getByText("N1")).toBeInTheDocument();
    expect(screen.getByText("20 strokes")).toBeInTheDocument();
    expect(screen.getByText("Phono-Semantic")).toBeInTheDocument();
    expect(screen.getAllByText("de→en")).toHaveLength(2);
    expect(screen.getByRole("img", { name: "Bookmarked" })).toBeInTheDocument();
    expect(container.querySelectorAll("[style]")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();
  });

  it("renders grid tile mode with elevated EntitySpecimen, no empty footer, and compact stroke count badges", async () => {
    const { container } = await renderKanjiList({
      items: SAMPLE_ITEMS.slice(0, 1),
      viewMode: "grid",
      locale: "en",
      badgeMap: new Map(),
    });

    expect(screen.getByRole("list")).toHaveClass("scholar-tile-grid");
    const link = screen.getByRole("link");
    expect(link).toHaveClass("scholar-tile-link");
    expect(link).toHaveAttribute("data-entity", "kanji");
    expect(screen.getByText("響")).toHaveAttribute("lang", "ja");
    expect(screen.getByText("響").closest(".entity-specimen")).toHaveAttribute(
      "data-surface",
      "elevated",
    );
    expect(container.querySelector(".lexicon-tile-foot")).toBeNull();
    expect(screen.queryByRole("img", { name: "Kanji" })).not.toBeInTheDocument();
    expect(screen.getByText("20")).toBeInTheDocument();
    expect(screen.queryByText("Phono-Semantic")).not.toBeInTheDocument();
    expect(container.querySelectorAll("[style]")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();
  });
});
