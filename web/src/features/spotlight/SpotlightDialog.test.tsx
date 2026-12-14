import "@testing-library/jest-dom/vitest";
import type { KanjiList, RadicalList } from "@momiji/core/api";
import { createI18nInstance } from "@momiji/core/i18n";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { useState } from "react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter, Route, Routes, useLocation } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ShortcutProvider } from "../../lib/shortcuts";
import { SpotlightDialog } from "./SpotlightDialog";

function jsonResponse(payload: unknown, status = 200): Response {
  return new Response(JSON.stringify(payload), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

function LocationEcho() {
  const location = useLocation();
  return <div data-testid="location-echo">{`${location.pathname}${location.search}`}</div>;
}

function SpotlightHarness({ initialOpen }: { initialOpen: boolean }) {
  const [open, setOpen] = useState(initialOpen);
  return (
    <>
      <button type="button" onClick={() => setOpen(true)}>
        Open Spotlight
      </button>
      <SpotlightDialog open={open} onOpenChange={setOpen} />
      <Routes>
        <Route path="*" element={<LocationEcho />} />
      </Routes>
    </>
  );
}

async function renderSpotlight({ initialOpen = true }: { initialOpen?: boolean } = {}) {
  const i18n = await createI18nInstance({
    lng: "en",
    plugins: [initReactI18next],
  });
  const qc = new QueryClient({
    defaultOptions: {
      queries: { retry: false },
      mutations: { retry: false },
    },
  });

  return render(
    <I18nextProvider i18n={i18n}>
      <QueryClientProvider client={qc}>
        <ShortcutProvider>
          <MemoryRouter initialEntries={["/"]}>
            <SpotlightHarness initialOpen={initialOpen} />
          </MemoryRouter>
        </ShortcutProvider>
      </QueryClientProvider>
    </I18nextProvider>,
  );
}

function makeKanjiPage(ids: string[], total: number, nextCursor?: string): KanjiList {
  return {
    items: ids.map((id, idx) => ({
      id,
      character: idx === 0 ? "水" : "海",
      codepoint: `U+6C3${idx}`,
      strokeCount: 4 + idx,
      jlptLevel: 5,
      joyoGrade: 1,
      frequencyRank: 100 + idx,
      compositionType: "pictograph",
      kangxiRadicalId: null,
      resolvedLocale: "en",
      createdAt: "2026-12-13T00:00:00Z",
      updatedAt: "2026-12-13T00:00:00Z",
      meanings: [{ text: `meaning-${id}`, isPrimary: true, sortOrder: 0 }],
      readings: [
        {
          type: "on",
          reading: "スイ",
          okurigana: "",
          isPrimary: true,
          isJoyo: true,
          sortOrder: 0,
        },
      ],
      tags: [],
    })),
    total,
    nextCursor,
  };
}

function makeRadicalsPage(ids: string[], total: number, nextCursor?: string): RadicalList {
  return {
    items: ids.map((id, idx) => ({
      id,
      slug: `slug-${id}`,
      character: idx === 0 ? "氵" : "水",
      japaneseName: "さんずい",
      kangxiNumber: 85 + idx,
      strokeCount: 3 + idx,
      canonicalRadicalId: null,
      positions: ["hen"],
      resolvedLocale: "en",
      name: `radical-${id}`,
      mnemonic: "",
      tags: [],
      createdAt: "2026-12-13T00:00:00Z",
      updatedAt: "2026-12-13T00:00:00Z",
    })),
    total,
    nextCursor,
  };
}

describe("SpotlightDialog", () => {
  afterEach(() => {
    cleanup();
    vi.useRealTimers();
    vi.restoreAllMocks();
  });

  it("uses frequency/kangxi defaults when empty and relevance sort when searching with Show more pagination", async () => {
    const requestedUrls: string[] = [];

    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        requestedUrls.push(url);

        if (url.includes("/api/v1/kanji")) {
          if (url.includes("cursor=k_cur2")) {
            return jsonResponse(makeKanjiPage(["k_7", "k_8"], 8));
          }
          if (url.includes("q=water")) {
            return jsonResponse(
              makeKanjiPage(["k_1", "k_2", "k_3", "k_4", "k_5", "k_6"], 8, "k_cur2"),
            );
          }
          return jsonResponse(makeKanjiPage(["k_init_1", "k_init_2"], 2));
        }

        if (url.includes("/api/v1/radicals")) {
          if (url.includes("cursor=r_cur2")) {
            return jsonResponse(makeRadicalsPage(["r_7"], 7));
          }
          if (url.includes("q=water")) {
            return jsonResponse(
              makeRadicalsPage(["r_1", "r_2", "r_3", "r_4", "r_5", "r_6"], 7, "r_cur2"),
            );
          }
          return jsonResponse(makeRadicalsPage(["r_init_1"], 1));
        }

        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    await renderSpotlight();
    const dialog = await screen.findByRole("dialog");

    // Empty search uses limit=4 and frequency (kanji) / kangxi (radicals).
    expect(await within(dialog).findByText("Kanji · 2")).toBeInTheDocument();
    expect(within(dialog).getByText("Radicals · 1")).toBeInTheDocument();
    expect(
      requestedUrls.some(
        (u) => u.includes("/api/v1/kanji") && u.includes("limit=4") && u.includes("sort=frequency"),
      ),
    ).toBe(true);
    expect(
      requestedUrls.some(
        (u) => u.includes("/api/v1/radicals") && u.includes("limit=4") && u.includes("sort=kangxi"),
      ),
    ).toBe(true);

    // Search switches to limit=6 and relevance sort.
    const combobox = within(dialog).getByRole("combobox", { name: "Search kanji and radicals" });
    vi.useFakeTimers();
    fireEvent.change(combobox, { target: { value: "water" } });
    act(() => {
      vi.advanceTimersByTime(200);
    });
    vi.useRealTimers();

    expect(await within(dialog).findByText("Kanji · 8")).toBeInTheDocument();
    expect(within(dialog).getByText("Radicals · 7")).toBeInTheDocument();
    expect(
      requestedUrls.some(
        (u) =>
          u.includes("/api/v1/kanji") &&
          u.includes("q=water") &&
          u.includes("limit=6") &&
          u.includes("sort=relevance"),
      ),
    ).toBe(true);
    expect(
      requestedUrls.some(
        (u) =>
          u.includes("/api/v1/radicals") &&
          u.includes("q=water") &&
          u.includes("limit=6") &&
          u.includes("sort=relevance"),
      ),
    ).toBe(true);

    // Open-all navigation options appear when total > shown plus Open all in Lexicon.
    const openKanjiOption = within(dialog).getByRole("option", { name: "Open all 8 in Kanji" });
    const openRadicalsOption = within(dialog).getByRole("option", {
      name: "Open all 7 in Radicals",
    });
    expect(openKanjiOption).toBeInTheDocument();
    expect(openRadicalsOption).toBeInTheDocument();
    expect(within(dialog).getByRole("option", { name: "Open all in Lexicon" })).toBeInTheDocument();

    // Clicking "Show more kanji" fetches cursor page with limit=10 and keeps Spotlight open.
    const showMoreKanjiBtn = within(dialog).getByRole("button", { name: "Show more kanji" });
    fireEvent.click(showMoreKanjiBtn);

    expect(await within(dialog).findByText("meaning-k_8")).toBeInTheDocument();
    expect(dialog).toHaveAttribute("open");
    expect(
      requestedUrls.some(
        (u) => u.includes("/api/v1/kanji") && u.includes("cursor=k_cur2") && u.includes("limit=10"),
      ),
    ).toBe(true);
    expect(
      within(dialog).queryByRole("button", { name: "Show more kanji" }),
    ).not.toBeInTheDocument();

    // Clicking "Show more radicals" fetches cursor page with limit=10.
    fireEvent.click(within(dialog).getByRole("button", { name: "Show more radicals" }));
    expect(await within(dialog).findByText("radical-r_7")).toBeInTheDocument();
    expect(
      requestedUrls.some(
        (u) =>
          u.includes("/api/v1/radicals") && u.includes("cursor=r_cur2") && u.includes("limit=10"),
      ),
    ).toBe(true);
  });

  it("renders fallen leaves illustration on empty search match and inserts SearchSyntaxHelp examples", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        if (
          url.includes("/api/v1/kanji") &&
          (url.includes("on%3Aichi") || url.includes("on:ichi"))
        ) {
          return jsonResponse(makeKanjiPage(["k_ichi"], 1));
        }
        return jsonResponse({ items: [], total: 0 });
      }),
    );

    await renderSpotlight();
    const dialog = await screen.findByRole("dialog");
    const combobox = within(dialog).getByRole("combobox", { name: "Search kanji and radicals" });
    expect(combobox).toHaveClass("field-control", "field-has-start-icon");
    expect(
      combobox.closest(".field-clear-wrap")?.querySelector("svg.field-affix-icon--start"),
    ).toBeInTheDocument();

    vi.useFakeTimers();
    fireEvent.change(combobox, { target: { value: "zzzzzz" } });
    act(() => {
      vi.advanceTimersByTime(200);
    });
    vi.useRealTimers();

    expect(
      await within(dialog).findByText('No kanji or radicals matched "zzzzzz".'),
    ).toBeInTheDocument();
    expect(dialog.querySelector(".momiji-fallen-leaves")).toBeInTheDocument();

    // Clear query, open SearchSyntaxHelp, press Escape to close only help popover (not Spotlight).
    fireEvent.click(within(dialog).getByRole("button", { name: "Clear search" }));
    expect(document.activeElement).toBe(combobox);
    const helpBtn = within(dialog).getByRole("button", { name: "Search syntax and romaji help" });
    fireEvent.click(helpBtn);
    expect(within(dialog).getByRole("heading", { name: "Search Syntax & Romaji" })).toBeVisible();

    fireEvent.keyDown(window, { key: "Escape" });
    await waitFor(() => {
      expect(dialog).toHaveAttribute("open");
      expect(
        within(dialog).queryByRole("heading", { name: "Search Syntax & Romaji" }),
      ).not.toBeInTheDocument();
    });

    // Re-open SearchSyntaxHelp and click a filter key to insert its prefix & focus input.
    fireEvent.click(helpBtn);
    const filterKey = within(dialog).getByRole("button", { name: "Insert on: filter" });
    fireEvent.click(filterKey);

    expect(combobox).toHaveValue("on:");
    expect(document.activeElement).toBe(combobox);

    // Complete the inserted filter value and verify results & navigation.
    vi.useFakeTimers();
    fireEvent.change(combobox, { target: { value: "on:ichi" } });
    act(() => {
      vi.advanceTimersByTime(200);
    });
    vi.useRealTimers();

    expect(await within(dialog).findByText("meaning-k_ichi")).toBeInTheDocument();

    // Keyboard navigation to "Open all in Lexicon" navigates cleanly to /lexicon?q=...
    fireEvent.keyDown(combobox, { key: "ArrowDown" });
    fireEvent.keyDown(combobox, { key: "Enter" });

    await waitFor(() => {
      expect(screen.getByTestId("location-echo")).toHaveTextContent("/lexicon?q=on%3Aichi");
    });
  });

  it("navigates to ?kind=kanji&q=..., ?kind=radical&q=..., and browse links with ?kind= query params", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        if (url.includes("/api/v1/kanji") && url.includes("q=water")) {
          return jsonResponse(
            makeKanjiPage(["k_1", "k_2", "k_3", "k_4", "k_5", "k_6"], 8, "k_cur2"),
          );
        }
        if (url.includes("/api/v1/radicals") && url.includes("q=water")) {
          return jsonResponse(
            makeRadicalsPage(["r_1", "r_2", "r_3", "r_4", "r_5", "r_6"], 7, "r_cur2"),
          );
        }
        return jsonResponse({ items: [], total: 0 });
      }),
    );

    await renderSpotlight();
    const dialog = await screen.findByRole("dialog");

    // Empty lexicon offers Browse all kanji (/lexicon?kind=kanji) and Browse all radicals (/lexicon?kind=radical).
    const browseRadicals = await within(dialog).findByRole("option", {
      name: "Browse all radicals",
    });
    expect(within(dialog).getByRole("option", { name: "Browse all kanji" })).toBeInTheDocument();
    fireEvent.click(browseRadicals);
    await waitFor(() => {
      expect(screen.getByTestId("location-echo")).toHaveTextContent("/lexicon?kind=radical");
    });

    // Re-open Spotlight, search, and select Open all 8 in Kanji.
    fireEvent.click(screen.getByRole("button", { name: "Open Spotlight" }));
    const kanjiDialog = await screen.findByRole("dialog");
    const kanjiCombobox = within(kanjiDialog).getByRole("combobox", {
      name: "Search kanji and radicals",
    });
    vi.useFakeTimers();
    fireEvent.change(kanjiCombobox, { target: { value: "water" } });
    act(() => {
      vi.advanceTimersByTime(200);
    });
    vi.useRealTimers();

    const openKanji = await within(kanjiDialog).findByRole("option", {
      name: "Open all 8 in Kanji",
    });
    fireEvent.click(openKanji);
    await waitFor(() => {
      expect(screen.getByTestId("location-echo")).toHaveTextContent("/lexicon?kind=kanji&q=water");
    });

    // Re-open Spotlight, search, and select Open all 7 in Radicals.
    fireEvent.click(screen.getByRole("button", { name: "Open Spotlight" }));
    const radicalsDialog = await screen.findByRole("dialog");
    const radicalsCombobox = within(radicalsDialog).getByRole("combobox", {
      name: "Search kanji and radicals",
    });
    vi.useFakeTimers();
    fireEvent.change(radicalsCombobox, { target: { value: "water" } });
    act(() => {
      vi.advanceTimersByTime(200);
    });
    vi.useRealTimers();

    const openRadicals = await within(radicalsDialog).findByRole("option", {
      name: "Open all 7 in Radicals",
    });
    fireEvent.click(openRadicals);
    await waitFor(() => {
      expect(screen.getByTestId("location-echo")).toHaveTextContent(
        "/lexicon?kind=radical&q=water",
      );
    });
  });
});
