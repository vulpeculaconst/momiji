import "@testing-library/jest-dom/vitest";
import type { KanjiList } from "@momiji/core/api";
import { act, cleanup, fireEvent, screen, waitFor, within } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import {
  jsonResponse,
  registerLexiconTestLifecycle,
  renderLexicon,
  SAMPLE_KANJI_HIBIKI,
  SAMPLE_RADICAL_SANZUI,
} from "./lexiconTestHarness";

registerLexiconTestLifecycle();

describe("KanjiLexiconView", () => {
  it("renders KanjiLexiconView rows/grid toggle, URL filters, secondary details, cross-filters, and Load more", async () => {
    const page1: KanjiList = {
      items: [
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
          meanings: [{ text: "echo", isPrimary: true, sortOrder: 0 }],
          readings: [
            {
              type: "on",
              reading: "キョウ",
              okurigana: "",
              isPrimary: true,
              isJoyo: true,
              sortOrder: 0,
            },
          ],
          tags: [],
        },
        {
          id: "k_umi",
          character: "海",
          codepoint: "U+6D77",
          strokeCount: 9,
          jlptLevel: 4,
          joyoGrade: 2,
          frequencyRank: 200,
          compositionType: "phono_semantic",
          kangxiRadicalId: "rad_sanzui",
          resolvedLocale: "en",
          createdAt: "2026-12-13T00:00:00Z",
          updatedAt: "2026-12-13T00:00:00Z",
          meanings: [{ text: "sea", isPrimary: true, sortOrder: 0 }],
          readings: [
            {
              type: "kun",
              reading: "うみ",
              okurigana: "",
              isPrimary: true,
              isJoyo: true,
              sortOrder: 0,
            },
          ],
          tags: [],
        },
      ],
      total: 3,
      nextCursor: "cur_2",
    };
    const page2: KanjiList = {
      items: [
        {
          id: "k_kurenai",
          character: "紅",
          codepoint: "U+7D05",
          strokeCount: 9,
          jlptLevel: 2,
          joyoGrade: 6,
          frequencyRank: 1450,
          compositionType: "phono_semantic",
          kangxiRadicalId: null,
          resolvedLocale: "en",
          createdAt: "2026-12-13T00:00:00Z",
          updatedAt: "2026-12-13T00:00:00Z",
          meanings: [{ text: "crimson", isPrimary: true, sortOrder: 0 }],
          readings: [
            {
              type: "on",
              reading: "コウ",
              okurigana: "",
              isPrimary: true,
              isJoyo: true,
              sortOrder: 0,
            },
          ],
          tags: [],
        },
      ],
      total: 3,
    };

    const requestedUrls: string[] = [];
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        requestedUrls.push(url);

        if (url.includes("/api/v1/radicals/rad_sanzui")) {
          return jsonResponse(SAMPLE_RADICAL_SANZUI);
        }
        if (url.includes("/api/v1/radicals/rad_shita_mizu")) {
          return jsonResponse({
            ...SAMPLE_RADICAL_SANZUI,
            id: "rad_shita_mizu",
            slug: "bottom-water",
            character: null,
            canonicalRadicalId: null,
            originKanji: undefined,
            usedInKanjiCount: 0,
            name: "Bottom Water",
          });
        }
        if (url.includes("/api/v1/kanji/k_kyo")) {
          return jsonResponse({ ...SAMPLE_KANJI_HIBIKI, id: "k_kyo", character: "郷" });
        }
        if (url.includes("/api/v1/kanji?")) {
          if (url.includes("cursor=cur_2")) {
            return jsonResponse(page2);
          }
          return jsonResponse(page1);
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    await renderLexicon("/lexicon?kind=kanji&radicalId=rad_sanzui&phoneticId=k_kyo");

    // Cross-filter chips resolve human-readable labels instead of raw IDs.
    const radicalPill = await screen.findByRole("button", {
      name: /Remove filter: Radical: 氵 \(Water\)/,
    });
    expect(radicalPill).toHaveTextContent("Radical: 氵 (Water)");
    const phoneticPill = await screen.findByRole("button", {
      name: /Remove filter: Phonetic: 郷/,
    });
    expect(phoneticPill).toHaveTextContent("Phonetic: 郷");

    // Initial rows view & pagination summary.
    expect(await screen.findByText("Showing 2 of 3")).toBeInTheDocument();
    expect(screen.getByText("echo")).toBeInTheDocument();

    // Switch to Grid Tiles and verify localStorage persistence.
    const gridBtn = screen.getByRole("button", { name: "Grid Tiles" });
    fireEvent.click(gridBtn);
    expect(gridBtn).toHaveAttribute("aria-pressed", "true");
    expect(localStorage.getItem("momiji_lexicon_view_mode")).toBe("grid");
    expect(screen.getByRole("list")).toHaveClass("scholar-tile-grid");

    // Cursor Load more fetches next page.
    fireEvent.click(screen.getByRole("button", { name: "Load more" }));
    expect(await screen.findByText("Showing 3 of 3")).toBeInTheDocument();
    expect(screen.getByText("crimson")).toBeInTheDocument();

    // Remove radical cross-filter pill.
    fireEvent.click(radicalPill);
    await waitFor(() => {
      expect(
        screen.queryByRole("button", { name: /Remove filter: Radical: 氵 \(Water\)/ }),
      ).not.toBeInTheDocument();
    });

    // JLPT N1 filter & Sort ThemedSelect.
    fireEvent.click(screen.getByRole("button", { name: "JLPT N1" }));
    fireEvent.click(screen.getByRole("combobox", { name: "Sort by" }));
    fireEvent.click(screen.getByRole("option", { name: "Frequency" }));

    // Open secondary top-bar filter panel and pick Joyo Grade & Rikusho with icons.
    const moreBtn = screen.getByRole("button", { name: /More filters/ });
    expect(moreBtn).toHaveAttribute("aria-expanded", "false");
    fireEvent.click(moreBtn);
    expect(moreBtn).toHaveAttribute("aria-expanded", "true");
    fireEvent.click(screen.getByRole("combobox", { name: "Joyo Grade" }));
    fireEvent.click(screen.getByRole("option", { name: "Secondary (Joyo)" }));

    fireEvent.click(screen.getByRole("combobox", { name: "Composition" }));
    const compListbox = screen.getByRole("listbox", { name: "Composition" });
    expect(compListbox).toHaveAttribute("data-placement", "bottom");
    for (const label of [
      "Pictograph",
      "Simple Ideograph",
      "Compound Ideograph",
      "Phono-Semantic",
      "Derivative",
      "Phonetic Loan",
    ]) {
      const opt = within(compListbox).getByRole("option", { name: label });
      expect(opt.querySelector("svg.themed-select-option-icon")).toBeInTheDocument();
    }
    expect(
      within(compListbox)
        .getByRole("option", { name: "Any" })
        .querySelector("svg.themed-select-option-icon"),
    ).toBeNull();
    fireEvent.click(within(compListbox).getByRole("option", { name: "Phono-Semantic" }));
    expect(
      screen
        .getByRole("combobox", { name: "Composition" })
        .querySelector("svg.themed-select-leading-icon"),
    ).toBeInTheDocument();

    // Adjust Stroke Count dual-thumb sliders.
    const strokeGroup = screen.getByRole("group", { name: "Stroke Count" });
    const minSlider = within(strokeGroup).getByRole("slider", { name: "Min strokes" });
    const maxSlider = within(strokeGroup).getByRole("slider", { name: "Max strokes" });
    expect(within(strokeGroup).getByText("Any")).toBeInTheDocument();
    fireEvent.change(minSlider, { target: { value: "4" } });
    fireEvent.change(maxSlider, { target: { value: "12" } });
    expect(within(strokeGroup).getByText("4 – 12 strokes")).toBeInTheDocument();

    await waitFor(() => {
      expect(
        requestedUrls.some(
          (u) =>
            u.includes("jlpt=1") &&
            u.includes("sort=frequency") &&
            u.includes("grade=8") &&
            u.includes("minStrokes=4") &&
            u.includes("maxStrokes=12") &&
            u.includes("compositionType=phono_semantic"),
        ),
      ).toBe(true);
    });
  });

  it("debounces Kanji search safely with IME composition and clear button", async () => {
    const requestedUrls: string[] = [];
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        requestedUrls.push(url);
        return jsonResponse({ items: [], total: 0 });
      }),
    );

    await renderLexicon("/lexicon?kind=kanji");
    await screen.findByText("Lexicon not synced yet");

    vi.useFakeTimers();
    const input = screen.getByLabelText("Search kanji");

    // Mid-IME composition should not trigger query updates.
    fireEvent.compositionStart(input);
    fireEvent.change(input, { target: { value: "ひび" } });
    act(() => {
      vi.advanceTimersByTime(300);
    });
    expect(requestedUrls.some((u) => u.includes("q="))).toBe(false);

    // Composition end commits after debounce.
    fireEvent.compositionEnd(input, { target: { value: "響" } });
    act(() => {
      vi.advanceTimersByTime(220);
    });
    vi.useRealTimers();

    await waitFor(() => {
      expect(requestedUrls.some((u) => u.includes("q=%E9%9F%BF"))).toBe(true);
    });

    // Clear button resets query immediately.
    fireEvent.click(screen.getByRole("button", { name: "Remove filter: Search kanji" }));
    await waitFor(() => {
      expect(input).toHaveValue("");
    });
  });

  it("supports multi-select JLPT toggling, URL sync, API array params, and Clear reset", async () => {
    const requestedUrls: string[] = [];
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        requestedUrls.push(url);
        return jsonResponse({ items: [], total: 0 });
      }),
    );

    const { container } = await renderLexicon("/lexicon?kind=kanji");
    await screen.findByText("Lexicon not synced yet");

    // No side rail and no "All JLPT" button (empty selection = all).
    expect(container.querySelector("aside")).toBeNull();
    expect(screen.queryByRole("button", { name: "All JLPT" })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Clear filters" })).not.toBeInTheDocument();

    const jlptGroup = screen.getByRole("group", { name: "JLPT Level" });
    const n5Btn = within(jlptGroup).getByRole("button", { name: "JLPT N5" });
    const n4Btn = within(jlptGroup).getByRole("button", { name: "JLPT N4" });
    expect(n5Btn).toHaveAttribute("aria-pressed", "false");
    expect(n4Btn).toHaveAttribute("aria-pressed", "false");

    // Select N5 then N4 -> both stay highlighted, URL and API send repeated jlpt=5&jlpt=4.
    fireEvent.click(n5Btn);
    expect(n5Btn).toHaveAttribute("aria-pressed", "true");
    expect(screen.getByTestId("lexicon-location")).toHaveTextContent("/lexicon?kind=kanji&jlpt=5");

    fireEvent.click(n4Btn);
    expect(n5Btn).toHaveAttribute("aria-pressed", "true");
    expect(n4Btn).toHaveAttribute("aria-pressed", "true");
    expect(screen.getByTestId("lexicon-location")).toHaveTextContent(
      "/lexicon?kind=kanji&jlpt=5&jlpt=4",
    );
    await waitFor(() => {
      expect(requestedUrls.some((u) => u.includes("jlpt=5&jlpt=4"))).toBe(true);
    });

    // Clicking N5 again deselects it while keeping N4 active.
    fireEvent.click(n5Btn);
    expect(n5Btn).toHaveAttribute("aria-pressed", "false");
    expect(n4Btn).toHaveAttribute("aria-pressed", "true");
    expect(screen.getByTestId("lexicon-location")).toHaveTextContent("/lexicon?kind=kanji&jlpt=4");
    await waitFor(() => {
      expect(requestedUrls.some((u) => u.includes("jlpt=4") && !u.includes("jlpt=5"))).toBe(true);
    });

    // Clicking top-bar Clear resets JLPT selection and hides Clear.
    fireEvent.click(screen.getByRole("button", { name: "Clear filters" }));
    expect(n5Btn).toHaveAttribute("aria-pressed", "false");
    expect(n4Btn).toHaveAttribute("aria-pressed", "false");
    expect(screen.getByTestId("lexicon-location")).toHaveTextContent("/lexicon?kind=kanji");
    expect(screen.queryByRole("button", { name: "Clear filters" })).not.toBeInTheDocument();
  });

  it("distinguishes unsynced vs zero-match Kanji empty states using the unified top filter bar", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => jsonResponse({ items: [], total: 0 })),
    );

    const { container } = await renderLexicon("/lexicon?kind=kanji&q=water&jlpt=5");

    // No side rail <aside>; search header and scope control remain above the top filter bar.
    expect(container.querySelector("aside")).toBeNull();
    const filterBar = screen.getByRole("region", { name: "Filters" });
    const searchInput = screen.getByLabelText("Search kanji");
    const scopeGroup = screen.getByRole("radiogroup", { name: "Scope" });
    expect(filterBar.contains(searchInput)).toBe(false);
    expect(filterBar.contains(scopeGroup)).toBe(false);
    expect(searchInput).toHaveClass("field-has-start-icon");
    expect(screen.getByRole("button", { name: "JLPT N5" })).toHaveAttribute("aria-pressed", "true");

    // Zero-match empty state with active filter.
    expect(await screen.findByRole("heading", { name: "No matching kanji" })).toBeInTheDocument();

    // Clearing filters clears both top-bar filters and search query while preserving kind=kanji.
    const barClearBtn = screen.getByRole("button", { name: "Clear filters" });
    expect(barClearBtn).toHaveTextContent("Clear");
    const emptyClearBtn = screen.getByRole("button", { name: "Clear all filters" });
    fireEvent.click(emptyClearBtn);
    expect(
      await screen.findByRole("heading", { name: "Lexicon not synced yet" }),
    ).toBeInTheDocument();
    expect(screen.getByText("momiji sync").tagName).toBe("CODE");
    expect(screen.getByLabelText("Search kanji")).toHaveValue("");
    expect(screen.getByTestId("lexicon-location")).toHaveTextContent("/lexicon?kind=kanji");
    expect(screen.queryByRole("button", { name: "Clear filters" })).not.toBeInTheDocument();
  });

  it("toggles Kanji sort direction, resets order on sort change, and disables toggle on relevance search", async () => {
    const requestedUrls: string[] = [];
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        requestedUrls.push(url);
        return jsonResponse({ items: [], total: 0 });
      }),
    );

    await renderLexicon("/lexicon?kind=kanji");
    await screen.findByText("Lexicon not synced yet");

    // Default frequency sort starts ascending; clicking flips to order=desc.
    const ascBtn = screen.getByRole("button", { name: "Ascending — click to sort descending" });
    expect(ascBtn).toBeEnabled();
    fireEvent.click(ascBtn);

    expect(screen.getByTestId("lexicon-location")).toHaveTextContent(
      "/lexicon?kind=kanji&order=desc",
    );
    await waitFor(() => {
      expect(
        requestedUrls.some((u) => u.includes("/api/v1/kanji") && u.includes("order=desc")),
      ).toBe(true);
    });

    // Clicking again restores natural ascending default and omits order from URL.
    const descBtn = screen.getByRole("button", { name: "Descending — click to sort ascending" });
    fireEvent.click(descBtn);
    expect(screen.getByTestId("lexicon-location")).toHaveTextContent("/lexicon?kind=kanji");

    // Switching to JLPT starts in natural descending direction without order param.
    fireEvent.click(screen.getByRole("combobox", { name: "Sort by" }));
    fireEvent.click(screen.getByRole("option", { name: "JLPT level" }));
    expect(screen.getByTestId("lexicon-location")).toHaveTextContent(
      "/lexicon?kind=kanji&sort=jlpt",
    );
    const jlptDescBtn = screen.getByRole("button", {
      name: "Descending — click to sort ascending",
    });
    expect(jlptDescBtn).toBeEnabled();

    // Flipping JLPT direction sets order=asc in URL and API request.
    fireEvent.click(jlptDescBtn);
    expect(screen.getByTestId("lexicon-location")).toHaveTextContent(
      "/lexicon?kind=kanji&sort=jlpt&order=asc",
    );
    await waitFor(() => {
      expect(
        requestedUrls.some(
          (u) => u.includes("/api/v1/kanji") && u.includes("sort=jlpt") && u.includes("order=asc"),
        ),
      ).toBe(true);
    });

    // Changing sort to Stroke count resets order to natural asc (no order param in URL).
    fireEvent.click(screen.getByRole("combobox", { name: "Sort by" }));
    fireEvent.click(screen.getByRole("option", { name: "Stroke count" }));
    expect(screen.getByTestId("lexicon-location")).toHaveTextContent(
      "/lexicon?kind=kanji&sort=strokes",
    );
    expect(
      screen.getByRole("button", { name: "Ascending — click to sort descending" }),
    ).toBeEnabled();

    cleanup();

    // Active search defaults to relevance where direction toggle is disabled.
    requestedUrls.length = 0;
    await renderLexicon("/lexicon?kind=kanji&q=water");
    await screen.findByRole("heading", { name: "No matching kanji" });
    const relevanceDirBtn = screen.getByRole("button", {
      name: "Relevance is always sorted best-first",
    });
    expect(relevanceDirBtn).toBeDisabled();
    fireEvent.click(relevanceDirBtn);
    expect(screen.getByTestId("lexicon-location")).toHaveTextContent("/lexicon?kind=kanji&q=water");

    // Switching away from relevance during search re-enables direction toggle.
    fireEvent.click(screen.getByRole("combobox", { name: "Sort by" }));
    fireEvent.click(screen.getByRole("option", { name: "Stroke count" }));
    const searchStrokesDirBtn = screen.getByRole("button", {
      name: "Ascending — click to sort descending",
    });
    expect(searchStrokesDirBtn).toBeEnabled();
    fireEvent.click(searchStrokesDirBtn);
    expect(screen.getByTestId("lexicon-location")).toHaveTextContent(
      "/lexicon?kind=kanji&q=water&sort=strokes&order=desc",
    );
    await waitFor(() => {
      expect(
        requestedUrls.some(
          (u) =>
            u.includes("/api/v1/kanji") &&
            u.includes("q=water") &&
            u.includes("sort=strokes") &&
            u.includes("order=desc"),
        ),
      ).toBe(true);
    });
  });
});
