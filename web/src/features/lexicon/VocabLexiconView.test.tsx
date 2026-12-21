import "@testing-library/jest-dom/vitest";
import type { VocabList } from "@momiji/core/api";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { describe, expect, it } from "vitest";
import { axe } from "vitest-axe";
import { setupMswServer } from "../../__tests__/mswServer";
import { registerLexiconTestLifecycle, renderLexicon } from "./lexiconTestHarness";

registerLexiconTestLifecycle();

const server = setupMswServer();

const SAMPLE_VOCAB_LIST: VocabList = {
  items: [
    {
      id: "voc_taberu",
      displayForm: "食べる",
      primaryReading: "たべる",
      isCommon: true,
      usuallyKana: false,
      kanjiForms: ["食べる"],
      pos: ["v1", "vt"],
      primaryGlosses: ["to eat"],
      jlptLevel: 5,
      frequencyRank: 120,
      resolvedLocale: "en",
      tags: [],
      createdAt: "2026-12-21T00:00:00Z",
      updatedAt: "2026-12-21T00:00:00Z",
    },
    {
      id: "voc_oishii",
      displayForm: "おいしい",
      primaryReading: "おいしい",
      isCommon: true,
      usuallyKana: true,
      kanjiForms: ["美味しい"],
      pos: ["adj-i"],
      primaryGlosses: ["delicious", "tasty"],
      jlptLevel: 5,
      frequencyRank: 450,
      resolvedLocale: "en",
      tags: [],
      createdAt: "2026-12-21T00:00:00Z",
      updatedAt: "2026-12-21T00:00:00Z",
    },
    {
      id: "voc_rare_sample",
      displayForm: "饗応",
      primaryReading: "きょうおう",
      isCommon: false,
      usuallyKana: false,
      kanjiForms: ["饗応"],
      pos: ["n"],
      primaryGlosses: ["hospitality", "feast"],
      jlptLevel: null,
      frequencyRank: null,
      resolvedLocale: "en",
      tags: [],
      createdAt: "2026-12-21T00:00:00Z",
      updatedAt: "2026-12-21T00:00:00Z",
    },
  ] as VocabList["items"],
  total: 3,
};

describe("VocabLexiconView", () => {
  it("renders Variant A2 rows with Common only ON by default, omitting duplicate reading on kana-first words, and reveals Common badge only on common entries when toggled OFF", async () => {
    const user = userEvent.setup();
    const requestedUrls: string[] = [];

    server.use(
      http.get("*/api/v1/vocab", ({ request }) => {
        requestedUrls.push(request.url);
        return HttpResponse.json(SAMPLE_VOCAB_LIST);
      }),
    );

    const { container } = await renderLexicon("/lexicon?kind=vocab");

    const list = within(await screen.findByRole("list"));
    expect(list.getByText("to eat")).toBeInTheDocument();
    expect(list.getByText("たべる")).toBeInTheDocument();
    expect(list.getByText("Verb")).toBeInTheDocument();
    expect(list.queryByText("vt")).not.toBeInTheDocument();

    // Kana-first unified entry omits duplicate reading and surfaces alternate kanji inline
    // with lang="ja" strictly on the Japanese form.
    expect(list.getByText("delicious; tasty")).toBeInTheDocument();
    const altKanjiNote = list.getByText((_, el) =>
      Boolean(
        el?.classList.contains("vocab-row-alt-kanji") && el.textContent === "Kanji form: 美味しい",
      ),
    );
    expect(altKanjiNote).not.toHaveAttribute("lang");
    expect(within(altKanjiNote).getByText("美味しい")).toHaveAttribute("lang", "ja");
    expect(list.getByText("i-adjective")).toBeInTheDocument();

    // Quiet metadata: no "Common" badge on rows when Common only is ON (default).
    expect(list.queryByText("Common")).not.toBeInTheDocument();
    expect(requestedUrls[0]).toContain("commonOnly=true");

    // Zero inline style attributes under strict CSP.
    expect(container.querySelectorAll("[style]")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();

    // Toggle Common only OFF -> reveals quiet neutral Common badge ONLY on isCommon: true items.
    const commonBtn = screen.getByRole("button", { name: "Common only" });
    expect(commonBtn).toHaveAttribute("aria-pressed", "true");
    await user.click(commonBtn);

    await waitFor(() => {
      expect(commonBtn).toHaveAttribute("aria-pressed", "false");
    });
    expect(await screen.findAllByText("Common")).toHaveLength(2);
    const rareRow = screen.getByRole("link", { name: /hospitality; feast/ });
    expect(within(rareRow).queryByText("Common")).not.toBeInTheDocument();
    expect(requestedUrls[requestedUrls.length - 1]).not.toContain("commonOnly=true");
  });

  it("shows POS and JLPT filter requests accurately", async () => {
    const user = userEvent.setup();
    const requestedUrls: string[] = [];

    server.use(
      http.get("*/api/v1/vocab", ({ request }) => {
        requestedUrls.push(request.url);
        return HttpResponse.json(SAMPLE_VOCAB_LIST);
      }),
    );

    await renderLexicon("/lexicon?kind=vocab");
    await screen.findByText("to eat");

    await user.click(screen.getByRole("combobox", { name: "Part of speech" }));
    await user.click(await screen.findByRole("option", { name: "Verb" }));
    await waitFor(() => {
      expect(requestedUrls.some((url) => url.includes("pos=verb"))).toBe(true);
    });

    await user.click(screen.getByRole("button", { name: "JLPT N5" }));
    await waitFor(() => {
      expect(requestedUrls.some((url) => url.includes("jlpt=5"))).toBe(true);
    });
  });

  it("switches to Grid Tiles (ScholarTile) view with lang=ja hygiene and zero axe violations", async () => {
    const user = userEvent.setup();

    server.use(http.get("*/api/v1/vocab", () => HttpResponse.json(SAMPLE_VOCAB_LIST)));

    const { container } = await renderLexicon("/lexicon?kind=vocab");
    await screen.findByText("to eat");

    await user.click(screen.getByRole("button", { name: "Grid Tiles" }));
    const gridList = await screen.findByRole("list");
    expect(gridList).toHaveClass("scholar-tile-grid");

    const altKanjiSub = within(gridList).getByText((_, el) =>
      Boolean(
        el?.classList.contains("vocab-row-alt-kanji") && el.textContent === "Kanji form: 美味しい",
      ),
    );
    expect(altKanjiSub).not.toHaveAttribute("lang");
    expect(within(altKanjiSub).getByText("美味しい")).toHaveAttribute("lang", "ja");

    expect(container.querySelectorAll("[style]")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();
  });
});
