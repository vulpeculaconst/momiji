import "@testing-library/jest-dom/vitest";
import type { LexiconEntryList } from "@momiji/core/api";
import { act, fireEvent, screen, waitFor, within } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { jsonResponse, registerLexiconTestLifecycle, renderLexicon } from "./lexiconTestHarness";

registerLexiconTestLifecycle();

describe("LexiconAllView", () => {
  it("renders LexiconAllView at /lexicon with unified mixed entries, single pagination, sort/order, stroke popover, legacy ?strokes=1, and scope switching", async () => {
    const requestedUrls: string[] = [];
    const page1Response: LexiconEntryList = {
      items: [
        {
          id: "k_ichi",
          kind: "kanji",
          character: "一",
          strokeCount: 1,
          resolvedLocale: "en",
          tags: [],
          createdAt: "2026-12-13T00:00:00Z",
          updatedAt: "2026-12-13T00:00:00Z",
          kanji: {
            codepoint: "U+4E00",
            jlptLevel: 5,
            joyoGrade: 1,
            frequencyRank: 2,
            compositionType: "ideograph",
            kangxiRadicalId: "rad_ichi",
            meanings: [{ text: "one", isPrimary: true, sortOrder: 0 }],
            readings: [
              {
                type: "on",
                reading: "イチ",
                okurigana: "",
                isPrimary: true,
                isJoyo: true,
                sortOrder: 0,
              },
            ],
          },
        },
        {
          id: "rad_ichi",
          kind: "radical",
          character: "一",
          strokeCount: 1,
          resolvedLocale: "en",
          tags: [],
          createdAt: "2026-12-13T00:00:00Z",
          updatedAt: "2026-12-13T00:00:00Z",
          radical: {
            slug: "one",
            japaneseName: "いち",
            kangxiNumber: 1,
            canonicalRadicalId: null,
            positions: ["standalone"],
            name: "One",
            mnemonic: "",
          },
        },
      ],
      total: 3,
      kanjiTotal: 2,
      radicalTotal: 1,
      vocabTotal: 0,
      nextCursor: "cur_all_2",
    };
    const page2Response: LexiconEntryList = {
      items: [
        {
          id: "k_ni",
          kind: "kanji",
          character: "二",
          strokeCount: 2,
          resolvedLocale: "en",
          tags: [],
          createdAt: "2026-12-13T00:00:00Z",
          updatedAt: "2026-12-13T00:00:00Z",
          kanji: {
            codepoint: "U+4E8C",
            jlptLevel: 5,
            joyoGrade: 1,
            frequencyRank: 9,
            compositionType: "ideograph",
            kangxiRadicalId: "rad_ni",
            meanings: [{ text: "two", isPrimary: true, sortOrder: 0 }],
            readings: [],
          },
        },
      ],
      total: 3,
      kanjiTotal: 2,
      radicalTotal: 1,
      vocabTotal: 0,
    };
    const singularResponse: LexiconEntryList = {
      items: page1Response.items,
      total: 2,
      kanjiTotal: 1,
      radicalTotal: 1,
      vocabTotal: 0,
    };

    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        requestedUrls.push(url);

        if (url.includes("/api/v1/lexicon/entries")) {
          if (url.includes("cursor=cur_all_2")) {
            return jsonResponse(page2Response);
          }
          if (url.includes("q=on%3Aichi")) {
            return jsonResponse({
              items: [page1Response.items[0]],
              total: 1,
              kanjiTotal: 1,
              radicalTotal: 0,
              vocabTotal: 0,
            });
          }
          if (url.includes("minStrokes=4") || url.includes("order=desc")) {
            return jsonResponse(singularResponse);
          }
          return jsonResponse(page1Response);
        }
        if (url.includes("/api/v1/kanji") || url.includes("/api/v1/radicals")) {
          return jsonResponse({ items: [], total: 0 });
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    const { container } = await renderLexicon("/lexicon?strokes=1");

    // LexiconAllView uses the unified single-column layout + top filter bar with no <aside> rail.
    expect(container.querySelector(".lexicon-filter-bar")).toBeInTheDocument();
    expect(container.querySelector("aside")).toBeNull();
    expect(screen.getByRole("button", { name: /Stroke count.*1/i })).toHaveAttribute(
      "data-active",
      "true",
    );
    expect(screen.getByRole("button", { name: "Clear filters" })).toBeInTheDocument();

    expect(await screen.findByText("Showing 2 of 3")).toBeInTheDocument();
    expect(screen.getByText("2 kanji · 1 radical")).toBeInTheDocument();
    const resultList = screen.getByRole("list");
    expect(within(resultList).getByRole("img", { name: "Kanji" })).toBeInTheDocument();
    expect(within(resultList).getByRole("img", { name: "Radical" })).toBeInTheDocument();
    expect(
      requestedUrls.some(
        (u) =>
          u.includes("/api/v1/lexicon/entries") &&
          u.includes("minStrokes=1") &&
          u.includes("maxStrokes=1"),
      ),
    ).toBe(true);

    // Single Load more fetches next page of unified entries.
    fireEvent.click(screen.getByRole("button", { name: "Load more" }));
    expect(await screen.findByText("Showing 3 of 3")).toBeInTheDocument();
    expect(
      requestedUrls.some(
        (u) => u.includes("/api/v1/lexicon/entries") && u.includes("cursor=cur_all_2"),
      ),
    ).toBe(true);

    // Default browse sort is Stroke count ascending; flipping direction sets order=desc.
    const sortBox = screen.getByRole("combobox", { name: "Sort by" });
    expect(sortBox).toHaveTextContent("Stroke count");
    const ascDirBtn = screen.getByRole("button", {
      name: "Ascending — click to sort descending",
    });
    expect(ascDirBtn).toBeEnabled();
    fireEvent.click(ascDirBtn);
    await waitFor(() => {
      expect(
        requestedUrls.some(
          (u) => u.includes("/api/v1/lexicon/entries") && u.includes("order=desc"),
        ),
      ).toBe(true);
    });
    expect(await screen.findByText("1 kanji · 1 radical")).toBeInTheDocument();

    // Switching sort to Index order resets direction back to natural asc.
    fireEvent.click(sortBox);
    fireEvent.click(screen.getByRole("option", { name: "Index order" }));
    expect(screen.getByTestId("lexicon-location")).toHaveTextContent(
      "/lexicon?minStrokes=1&maxStrokes=1&sort=id",
    );

    // Stroke popover adjusts range and supports Reset strokes (raise max before min).
    fireEvent.click(screen.getByRole("button", { name: /Stroke count/i }));
    fireEvent.change(screen.getByLabelText("Max strokes"), { target: { value: "8" } });
    fireEvent.change(screen.getByLabelText("Min strokes"), { target: { value: "4" } });
    expect(screen.getByTestId("lexicon-location")).toHaveTextContent(
      "/lexicon?minStrokes=4&maxStrokes=8&sort=id",
    );

    // Switching All -> Kanji preserves full stroke range and q; All -> Radicals drops multi-stroke range.
    const scopeGroup = screen.getByRole("radiogroup", { name: "Scope" });
    fireEvent.click(within(scopeGroup).getByRole("radio", { name: "Kanji" }));
    expect(screen.getByTestId("lexicon-location")).toHaveTextContent(
      "/lexicon?kind=kanji&minStrokes=4&maxStrokes=8",
    );
    fireEvent.click(
      within(screen.getByRole("radiogroup", { name: "Scope" })).getByRole("radio", {
        name: "All",
      }),
    );
    expect(screen.getByTestId("lexicon-location")).toHaveTextContent(
      "/lexicon?minStrokes=4&maxStrokes=8",
    );

    // Reset strokes inside popover clears minStrokes/maxStrokes and restores focus to trigger.
    const strokeTrigger = screen.getByRole("button", { name: /Stroke count/i });
    fireEvent.click(strokeTrigger);
    const resetStrokesBtn = screen.getByRole("button", { name: "Reset strokes" });
    resetStrokesBtn.focus();
    fireEvent.click(resetStrokesBtn);
    expect(screen.getByTestId("lexicon-location")).toHaveTextContent("/lexicon");
    expect(document.activeElement).toBe(strokeTrigger);

    // Clicking SearchSyntaxHelp filter key inserts prefix, and completing query disables sort direction on relevance.
    fireEvent.click(screen.getByRole("button", { name: "Search syntax and romaji help" }));
    fireEvent.click(screen.getByRole("button", { name: "Insert on: filter" }));

    const searchInput = screen.getByLabelText("Search lexicon");
    expect(searchInput).toHaveValue("on:");
    expect(document.activeElement).toBe(searchInput);

    vi.useFakeTimers();
    fireEvent.change(searchInput, { target: { value: "on:ichi" } });
    act(() => {
      vi.advanceTimersByTime(220);
    });
    vi.useRealTimers();

    expect(searchInput).toHaveValue("on:ichi");
    await waitFor(() => {
      expect(
        requestedUrls.some((u) => u.includes("/api/v1/lexicon/entries") && u.includes("on%3Aichi")),
      ).toBe(true);
    });
    expect(screen.getByRole("combobox", { name: "Sort by" })).toHaveTextContent("Relevance");
    expect(
      screen.getByRole("button", { name: "Relevance is always sorted best-first" }),
    ).toBeDisabled();
  });

  it("renders 422 issue translations without 'Showing 0 of 0' and retries failed pagination pages", async () => {
    let failInitial = true;
    let failNextPage = true;
    const requestedUrls: string[] = [];

    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        requestedUrls.push(url);
        if (url.includes("/api/v1/lexicon/entries")) {
          if (failInitial) {
            return jsonResponse(
              {
                code: "validation.failed",
                message: "Validation failed",
                issues: [{ field: "minStrokes", code: "lexicon.stroke_range.invalid" }],
              },
              422,
            );
          }
          if (url.includes("cursor=cur_p2")) {
            if (failNextPage) {
              return jsonResponse({ code: "internal_error", message: "Oops" }, 500);
            }
            return jsonResponse({
              items: [
                {
                  id: "rad00001",
                  kind: "radical",
                  character: "一",
                  strokeCount: 1,
                  resolvedLocale: "en",
                  tags: [],
                  createdAt: "2026-12-13T00:00:00Z",
                  updatedAt: "2026-12-13T00:00:00Z",
                  radical: {
                    slug: "one",
                    japaneseName: "いち",
                    kangxiNumber: 1,
                    positions: [],
                    name: "One",
                    mnemonic: "",
                  },
                },
              ],
              total: 2,
              kanjiTotal: 1,
              radicalTotal: 1,
            });
          }
          return jsonResponse({
            items: [
              {
                id: "k_ichi",
                kind: "kanji",
                character: "一",
                strokeCount: 1,
                resolvedLocale: "en",
                tags: [],
                createdAt: "2026-12-13T00:00:00Z",
                updatedAt: "2026-12-13T00:00:00Z",
                kanji: {
                  codepoint: "U+4E00",
                  meanings: [{ text: "one", isPrimary: true, sortOrder: 0 }],
                  readings: [],
                },
              },
            ],
            total: 2,
            kanjiTotal: 1,
            radicalTotal: 1,
            nextCursor: "cur_p2",
          });
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    await renderLexicon("/lexicon");
    const alert = await screen.findByRole("alert");
    expect(alert).toHaveTextContent("Minimum strokes cannot exceed maximum strokes.");
    expect(screen.queryByText("Showing 0 of 0")).not.toBeInTheDocument();

    failInitial = false;
    fireEvent.click(within(alert).getByRole("button", { name: "Try again" }));
    expect(await screen.findByText("Showing 1 of 2")).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: "Load more" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("Server error. Please try again.");

    failNextPage = false;
    const nextCallsBefore = requestedUrls.filter((u) => u.includes("cursor=cur_p2")).length;
    fireEvent.click(screen.getByRole("button", { name: "Try again" }));
    expect(await screen.findByText("Showing 2 of 2")).toBeInTheDocument();
    expect(requestedUrls.filter((u) => u.includes("cursor=cur_p2")).length).toBe(
      nextCallsBefore + 1,
    );
  });
});
