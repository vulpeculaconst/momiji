import "@testing-library/jest-dom/vitest";
import type { LexiconEntryList, LexiconEntryListItem } from "@momiji/core/api";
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

function makeKanjiEntry(id: string, idx: number): LexiconEntryListItem {
  return {
    id,
    kind: "kanji",
    character: idx === 0 ? "水" : "海",
    strokeCount: 4 + idx,
    resolvedLocale: "en",
    tags: [],
    createdAt: "2026-12-13T00:00:00Z",
    updatedAt: "2026-12-13T00:00:00Z",
    kanji: {
      codepoint: `U+6C3${idx}`,
      jlptLevel: 5,
      joyoGrade: 1,
      frequencyRank: 100 + idx,
      compositionType: "pictograph",
      kangxiRadicalId: null,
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
    },
  };
}

function makeRadicalEntry(
  id: string,
  idx: number,
  character: string | null = idx === 0 ? "氵" : "水",
): LexiconEntryListItem {
  return {
    id,
    kind: "radical",
    character,
    strokeCount: 3 + idx,
    resolvedLocale: "en",
    tags: [],
    createdAt: "2026-12-13T00:00:00Z",
    updatedAt: "2026-12-13T00:00:00Z",
    radical: {
      slug: `slug-${id}`,
      japaneseName: "さんずい",
      kangxiNumber: 85 + idx,
      canonicalRadicalId: null,
      positions: ["hen"],
      name: `radical-${id}`,
      mnemonic: "",
    },
  };
}

function makeEntriesPage(
  items: LexiconEntryListItem[],
  kanjiTotal: number,
  radicalTotal: number,
  nextCursor?: string,
): LexiconEntryList {
  return {
    items,
    total: kanjiTotal + radicalTotal,
    kanjiTotal,
    radicalTotal,
    nextCursor,
  };
}

describe("SpotlightDialog", () => {
  afterEach(() => {
    cleanup();
    vi.useRealTimers();
    vi.restoreAllMocks();
  });

  it("queries /api/v1/lexicon/entries with strokes default, relevance search, EntryRow rendering, and Load more", async () => {
    const requestedUrls: string[] = [];

    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        requestedUrls.push(url);

        if (url.includes("/api/v1/lexicon/entries")) {
          if (url.includes("cursor=cur2")) {
            return jsonResponse(
              makeEntriesPage([makeKanjiEntry("k_7", 6), makeRadicalEntry("r_7", 6)], 8, 7),
            );
          }
          if (url.includes("q=water")) {
            return jsonResponse(
              makeEntriesPage(
                [
                  makeKanjiEntry("k_1", 0),
                  makeRadicalEntry("r_1", 0),
                  makeKanjiEntry("k_2", 1),
                  makeRadicalEntry("r_2", 1, null),
                ],
                8,
                7,
                "cur2",
              ),
            );
          }
          return jsonResponse(
            makeEntriesPage([makeKanjiEntry("k_init_1", 0), makeRadicalEntry("r_init_1", 0)], 2, 1),
          );
        }

        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    await renderSpotlight();
    const dialog = await screen.findByRole("dialog");

    // Empty search uses limit=6 and strokes sort.
    expect(await within(dialog).findByText("2 kanji · 1 radical")).toBeInTheDocument();
    expect(
      requestedUrls.some(
        (u) =>
          u.includes("/api/v1/lexicon/entries") &&
          u.includes("limit=6") &&
          u.includes("sort=strokes"),
      ),
    ).toBe(true);

    // Search switches to limit=8 and relevance sort, preserving mixed kanji+radical order.
    const combobox = within(dialog).getByRole("combobox", { name: "Search kanji and radicals" });
    vi.useFakeTimers();
    fireEvent.change(combobox, { target: { value: "water" } });
    act(() => {
      vi.advanceTimersByTime(200);
    });
    vi.useRealTimers();

    expect(await within(dialog).findByText("8 kanji · 7 radicals")).toBeInTheDocument();
    expect(
      requestedUrls.some(
        (u) =>
          u.includes("/api/v1/lexicon/entries") &&
          u.includes("q=water") &&
          u.includes("limit=8") &&
          u.includes("sort=relevance"),
      ),
    ).toBe(true);

    // Compact EntryRow items render in server relevance order and use RadicalEmblem slug instead of "部".
    const entryOptions = within(dialog)
      .getAllByRole("option")
      .filter(
        (el) => el.id.startsWith("spotlight-kanji-") || el.id.startsWith("spotlight-radical-"),
      );
    expect(entryOptions).toHaveLength(4);
    expect(entryOptions[0]).toHaveClass("entry-row");
    expect(entryOptions[0]).toHaveAttribute("data-density", "compact");
    expect(entryOptions[0]).toHaveAttribute("id", "spotlight-kanji-k_1");
    expect(entryOptions[1]).toHaveAttribute("id", "spotlight-radical-r_1");
    expect(entryOptions[3]).toHaveAttribute("id", "spotlight-radical-r_2");
    const fourthEntry = entryOptions[3];
    expect(fourthEntry).toBeDefined();
    if (fourthEntry) {
      expect(within(fourthEntry).getByText("slug-r_2")).toHaveClass("radical-slug-emblem");
    }
    expect(within(dialog).queryByText("部")).not.toBeInTheDocument();

    // Open-all navigation options appear when total > shown plus Open all in Lexicon.
    expect(within(dialog).getByRole("option", { name: "Open all 8 in Kanji" })).toBeInTheDocument();
    expect(
      within(dialog).getByRole("option", { name: "Open all 7 in Radicals" }),
    ).toBeInTheDocument();
    expect(within(dialog).getByRole("option", { name: "Open all in Lexicon" })).toBeInTheDocument();

    // Clicking "Load more" fetches cursor page with limit=10 and keeps Spotlight open.
    const loadMoreBtn = within(dialog).getByRole("button", { name: "Load more" });
    fireEvent.click(loadMoreBtn);

    expect(await within(dialog).findByText("meaning-k_7")).toBeInTheDocument();
    expect(within(dialog).getByText("radical-r_7")).toBeInTheDocument();
    expect(dialog).toHaveAttribute("open");
    expect(
      requestedUrls.some(
        (u) =>
          u.includes("/api/v1/lexicon/entries") &&
          u.includes("cursor=cur2") &&
          u.includes("limit=10"),
      ),
    ).toBe(true);
    expect(within(dialog).queryByRole("button", { name: "Load more" })).not.toBeInTheDocument();
  });

  it("renders fallen leaves illustration on empty search match and inserts SearchSyntaxHelp examples", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        if (
          url.includes("/api/v1/lexicon/entries") &&
          (url.includes("on%3Aichi") || url.includes("on:ichi"))
        ) {
          return jsonResponse(makeEntriesPage([makeKanjiEntry("k_ichi", 0)], 1, 0));
        }
        return jsonResponse(makeEntriesPage([], 0, 0));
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
        if (url.includes("/api/v1/lexicon/entries") && url.includes("q=water")) {
          return jsonResponse(
            makeEntriesPage([makeKanjiEntry("k_1", 0), makeRadicalEntry("r_1", 0)], 8, 7, "cur2"),
          );
        }
        return jsonResponse(makeEntriesPage([], 0, 0));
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

  it("focuses the search input on open, does not autofocus while closed, exposes search input hints, and restores focus on close", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () =>
        jsonResponse(makeEntriesPage([makeKanjiEntry("k_1", 0), makeRadicalEntry("r_1", 0)], 2, 1)),
      ),
    );

    const { container } = await renderSpotlight({ initialOpen: false });
    const input = container.querySelector<HTMLInputElement>('input[type="search"]');
    expect(input).not.toBeNull();
    if (!input) {
      return;
    }
    expect(input).toHaveAttribute("role", "combobox");
    expect(input).toHaveAttribute("inputmode", "search");
    expect(input).toHaveAttribute("enterkeyhint", "search");
    expect(input).toHaveAttribute("autocorrect", "off");
    expect(input).toHaveAttribute("autocapitalize", "none");
    expect(input).toHaveAttribute("spellcheck", "false");
    expect(document.activeElement).not.toBe(input);

    const openButton = screen.getByRole("button", { name: "Open Spotlight" });
    openButton.focus();
    fireEvent.click(openButton);

    const dialog = await screen.findByRole("dialog");
    expect(dialog).toHaveAttribute("open");
    expect(document.activeElement).toBe(input);

    // Escape dispatched on the focused combobox bubbles through the dialog's key handler.
    fireEvent.keyDown(input, { key: "Escape" });
    await waitFor(() => {
      expect(dialog).not.toHaveAttribute("open");
      expect(document.activeElement).toBe(openButton);
    });
  });
});
