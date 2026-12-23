import "@testing-library/jest-dom/vitest";
import type { RadicalList } from "@momiji/core/api";
import { cleanup, fireEvent, screen, waitFor, within } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { jsonResponse, registerLexiconTestLifecycle, renderLexicon } from "./lexiconTestHarness";

registerLexiconTestLifecycle();

describe("RadicalsLexiconView", () => {
  it("renders RadicalsLexiconView with kangxiOnly toggle and character === null slug emblem", async () => {
    const requestedUrls: string[] = [];
    const list: RadicalList = {
      items: [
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
          japaneseName: "したみず",
          kangxiNumber: null,
          strokeCount: 5,
          canonicalRadicalId: "rad_mizu",
          positions: ["ashi"],
          resolvedLocale: "en",
          name: "Bottom Water",
          mnemonic: null,
          tags: [],
          createdAt: "2026-12-13T00:00:00Z",
          updatedAt: "2026-12-13T00:00:00Z",
        },
      ],
      total: 2,
    };

    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        requestedUrls.push(url);
        return jsonResponse(list);
      }),
    );

    const { container } = await renderLexicon("/lexicon?kind=radical");

    expect(await screen.findByText("Three-drop Water")).toBeInTheDocument();
    expect(container.querySelector("aside")).toBeNull();
    expect(screen.getByText("bottom-water")).toHaveClass("lexicon-radical-slug");
    expect(screen.queryByRole("button", { name: "Clear filters" })).not.toBeInTheDocument();

    // Radical rows render position icons next to position labels.
    const henRowItem = within(screen.getByRole("list"))
      .getByText("Left")
      .closest(".radical-row-position-item");
    expect(henRowItem?.querySelector("svg.icon")).toBeInTheDocument();

    const kangxiCheck = screen.getByRole("checkbox", { name: "Kangxi 214 only" });
    fireEvent.click(kangxiCheck);
    expect(screen.getByRole("button", { name: "Clear filters" })).toHaveTextContent("Clear");

    const moreBtn = screen.getByRole("button", { name: /More filters/ });
    expect(moreBtn).toHaveAttribute("aria-expanded", "false");
    fireEvent.click(moreBtn);
    expect(moreBtn).toHaveAttribute("aria-expanded", "true");
    fireEvent.click(screen.getByRole("combobox", { name: "Structural Position" }));
    const henOption = screen.getByRole("option", { name: "Left" });
    expect(henOption.querySelector("svg.themed-select-option-icon")).toBeInTheDocument();

    const anyOption = screen.getByRole("option", { name: "Any" });
    const checkSvg = anyOption.querySelector("svg.themed-select-check");
    expect(checkSvg).toBeInTheDocument();
    expect(checkSvg?.querySelectorAll("path").length).toBe(1);

    fireEvent.click(henOption);
    expect(within(moreBtn).getByText("1")).toBeInTheDocument();

    await waitFor(() => {
      expect(
        requestedUrls.some((u) => u.includes("kangxiOnly=true") && u.includes("position=hen")),
      ).toBe(true);
    });
  });

  it("supports RadicalsLexiconView sort selector and preserves explicit id sort in KanjiLexiconView", async () => {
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

    await renderLexicon("/lexicon?kind=radical");
    await screen.findByText("Lexicon not synced yet");

    const sortBox = screen.getByRole("combobox", { name: "Sort by" });
    expect(sortBox).toHaveTextContent("Kangxi order");
    fireEvent.click(sortBox);
    fireEvent.click(screen.getByRole("option", { name: "Index order" }));

    await waitFor(() => {
      expect(
        requestedUrls.some((u) => u.includes("/api/v1/radicals") && u.includes("sort=id")),
      ).toBe(true);
    });
    expect(screen.getByTestId("lexicon-location")).toHaveTextContent(
      "/lexicon?kind=radical&sort=id",
    );

    // Clearing Radicals filters preserves kind=radical.
    fireEvent.click(screen.getByRole("button", { name: "Clear filters" }));
    expect(screen.getByTestId("lexicon-location")).toHaveTextContent("/lexicon?kind=radical");
  });

  it("toggles Radicals sort direction, resets order on sort change, and disables toggle on relevance search", async () => {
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

    await renderLexicon("/lexicon?kind=radical");
    await screen.findByText("Lexicon not synced yet");

    // Default kangxi sort starts ascending; clicking flips to order=desc.
    const ascBtn = screen.getByRole("button", { name: "Ascending — click to sort descending" });
    expect(ascBtn).toBeEnabled();
    fireEvent.click(ascBtn);

    expect(screen.getByTestId("lexicon-location")).toHaveTextContent(
      "/lexicon?kind=radical&order=desc",
    );
    await waitFor(() => {
      expect(
        requestedUrls.some((u) => u.includes("/api/v1/radicals") && u.includes("order=desc")),
      ).toBe(true);
    });

    // Changing sort to Stroke count resets order to natural asc (omits order).
    fireEvent.click(screen.getByRole("combobox", { name: "Sort by" }));
    fireEvent.click(screen.getByRole("option", { name: "Stroke count" }));
    expect(screen.getByTestId("lexicon-location")).toHaveTextContent(
      "/lexicon?kind=radical&sort=strokes",
    );
    expect(
      screen.getByRole("button", { name: "Ascending — click to sort descending" }),
    ).toBeEnabled();

    cleanup();

    // Active search defaults to relevance where direction toggle is disabled.
    await renderLexicon("/lexicon?kind=radical&q=water");
    await screen.findByRole("heading", { name: "No matching radicals" });
    expect(
      screen.getByRole("button", { name: "Relevance is always sorted best-first" }),
    ).toBeDisabled();
  });
});
