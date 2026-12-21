import "@testing-library/jest-dom/vitest";
import type { LexiconEntryList, LexiconEntryListItem } from "@momiji/core/api";
import { createI18nInstance } from "@momiji/core/i18n";
import { ApiClientProvider } from "@momiji/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { useState } from "react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter, Route, Routes, useLocation } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { setupMswServer } from "../../__tests__/mswServer";
import { apiClient } from "../../lib/api";
import { ShortcutProvider } from "../../lib/shortcuts";
import { SpotlightDialog } from "./SpotlightDialog";

const server = setupMswServer();

const XSS_IMG_PAYLOAD = "<img src=x onerror=alert(1)>";
const XSS_SCRIPT_PAYLOAD = '"><script>alert("xss")</script>';
const XSS_STYLE_PAYLOAD = '<b style="color:red" onclick="alert(1)">bold</b>';

function expectNoInjectedMarkup(root: ParentNode = document.body): void {
  expect(root.querySelectorAll("img, script, iframe, b")).toHaveLength(0);
  expect(root.querySelectorAll("[style]")).toHaveLength(0);
  expect(root.querySelectorAll("[onerror], [onclick], [onload]")).toHaveLength(0);
}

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
        <ApiClientProvider client={apiClient}>
          <ShortcutProvider>
            <MemoryRouter initialEntries={["/"]}>
              <SpotlightHarness initialOpen={initialOpen} />
            </MemoryRouter>
          </ShortcutProvider>
        </ApiClientProvider>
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
  vocabTotal = 0,
): LexiconEntryList {
  return {
    items,
    total: kanjiTotal + radicalTotal + vocabTotal,
    kanjiTotal,
    radicalTotal,
    vocabTotal,
    nextCursor,
  };
}

describe("SpotlightDialog", () => {
  afterEach(() => {
    cleanup();
    vi.useRealTimers();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });

  it("queries /api/v1/lexicon/entries with strokes default, relevance search, EntryRow rendering, and Load more", async () => {
    const requestedUrls: string[] = [];
    let resolveCursor: () => void = () => {};
    const cursorGate = new Promise<void>((resolve) => {
      resolveCursor = resolve;
    });

    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        requestedUrls.push(url);

        if (url.includes("/api/v1/lexicon/entries")) {
          if (url.includes("cursor=cur2")) {
            await cursorGate;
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
    const combobox = within(dialog).getByRole("combobox", {
      name: "Search kanji, radicals, and vocabulary",
    });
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

    // Compact EntryRow items render in server relevance order with EntitySpecimen/EntityStamp and slug in summary instead of "部".
    const entryOptions = within(dialog)
      .getAllByRole("option")
      .filter(
        (el) => el.id.startsWith("spotlight-kanji-") || el.id.startsWith("spotlight-radical-"),
      );
    expect(entryOptions).toHaveLength(4);
    expect(entryOptions[0]).toHaveClass("option");
    expect(entryOptions[0]).not.toHaveClass("entry-row");
    expect(entryOptions[0]).toHaveAttribute("id", "spotlight-kanji-k_1");
    const firstEntryRow = entryOptions[0]?.querySelector(".entry-row");
    expect(firstEntryRow).not.toBeNull();
    if (firstEntryRow) {
      expect(firstEntryRow).toHaveClass("entry-row");
      expect(firstEntryRow).toHaveAttribute("data-density", "compact");
      expect(firstEntryRow).toHaveAttribute("data-entity", "kanji");
      expect(firstEntryRow).not.toHaveAttribute("role");
      expect(firstEntryRow.querySelector(".entity-specimen")).toHaveAttribute(
        "data-entity",
        "kanji",
      );
      expect(
        within(firstEntryRow as HTMLElement).getByRole("img", { name: "Kanji" }),
      ).toBeInTheDocument();
      expect(firstEntryRow.querySelector(".lexicon-kind-tag")).toBeNull();
    }
    expect(entryOptions[1]).toHaveAttribute("id", "spotlight-radical-r_1");
    const secondEntryRow = entryOptions[1]?.querySelector(".entry-row");
    expect(secondEntryRow).toHaveAttribute("data-entity", "radical");
    expect(
      within(secondEntryRow as HTMLElement).getByRole("img", { name: "Radical" }),
    ).toBeInTheDocument();
    expect(entryOptions[3]).toHaveAttribute("id", "spotlight-radical-r_2");
    const fourthEntry = entryOptions[3];
    expect(fourthEntry).toBeDefined();
    if (fourthEntry) {
      const fourthSpecimen = fourthEntry.querySelector(".entity-specimen");
      expect(fourthSpecimen).toHaveAttribute("data-entity", "radical");
      expect(fourthSpecimen?.querySelector(".entity-specimen-mark")).not.toBeNull();
      const summaryEl = fourthEntry.querySelector(".entry-row-summary");
      expect(summaryEl).not.toBeNull();
      expect(within(summaryEl as HTMLElement).getByText("slug-r_2")).toHaveClass(
        "spotlight-radical-slug",
      );
      expect(fourthEntry.querySelector(".radical-slug-emblem")).toBeNull();
      expect(fourthEntry.querySelector(".lexicon-kind-tag")).toBeNull();
    }
    expect(within(dialog).queryByText("部")).not.toBeInTheDocument();
    expect(dialog.querySelectorAll("[style]")).toHaveLength(0);

    // Open-all navigation options appear when total > shown plus Open all in Lexicon.
    expect(within(dialog).getByRole("option", { name: "Open all 8 in Kanji" })).toBeInTheDocument();
    expect(
      within(dialog).getByRole("option", { name: "Open all 7 in Radicals" }),
    ).toBeInTheDocument();
    expect(within(dialog).getByRole("option", { name: "Open all in Lexicon" })).toBeInTheDocument();

    // The listbox owns only option/group content; "Load more" is an external control.
    const listbox = within(dialog).getByRole("listbox");
    expect(within(listbox).queryAllByRole("button")).toHaveLength(0);
    const loadMoreBtn = within(dialog).getByRole("button", { name: "Load more" });
    expect(listbox.contains(loadMoreBtn)).toBe(false);

    // Clicking "Load more" fetches cursor page with limit=10 and keeps Spotlight open.
    fireEvent.click(loadMoreBtn);
    const loadingMoreBtn = await within(dialog).findByRole("button", {
      name: "Loading more…",
    });
    expect(loadingMoreBtn).toBeDisabled();
    expect(loadingMoreBtn.closest('[role="listbox"]')).toBeNull();
    expect(within(dialog).getByText("meaning-k_1")).toBeInTheDocument();
    await act(async () => {
      resolveCursor();
    });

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
    const combobox = within(dialog).getByRole("combobox", {
      name: "Search kanji, radicals, and vocabulary",
    });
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
      await within(dialog).findByText('No kanji, radicals, or vocabulary matched "zzzzzz".'),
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
      name: "Search kanji, radicals, and vocabulary",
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
      name: "Search kanji, radicals, and vocabulary",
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

  it("shares active styling hooks across keyboard and mouse hover for entries and actions", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        if (url.includes("/api/v1/lexicon/entries")) {
          if (url.includes("q=water")) {
            return jsonResponse(
              makeEntriesPage([makeKanjiEntry("k_1", 0), makeRadicalEntry("r_1", 0)], 8, 7),
            );
          }
          return jsonResponse(makeEntriesPage([], 0, 0));
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    await renderSpotlight();
    const dialog = await screen.findByRole("dialog");
    const combobox = within(dialog).getByRole("combobox", {
      name: "Search kanji, radicals, and vocabulary",
    });
    vi.useFakeTimers();
    fireEvent.change(combobox, { target: { value: "water" } });
    act(() => {
      vi.advanceTimersByTime(180);
    });
    vi.useRealTimers();

    await within(dialog).findByText("meaning-k_1");
    const entryOptions = within(dialog)
      .getAllByRole("option")
      .filter(
        (el) => el.id.startsWith("spotlight-kanji-") || el.id.startsWith("spotlight-radical-"),
      );
    expect(entryOptions).toHaveLength(2);
    const firstEntry = entryOptions[0];
    const secondEntry = entryOptions[1];
    expect(firstEntry).toBeDefined();
    expect(secondEntry).toBeDefined();
    if (!firstEntry || !secondEntry) {
      return;
    }

    // Initial active entry uses the shared active hooks and Spotlight listbox semantics.
    expect(firstEntry).toHaveAttribute("data-active", "true");
    expect(firstEntry).toHaveAttribute("aria-selected", "true");
    expect(secondEntry).toHaveAttribute("aria-selected", "false");
    expect(secondEntry).not.toHaveAttribute("data-active");
    expect(combobox).toHaveAttribute("aria-activedescendant", firstEntry.id);

    // Pointer hover moves the active option and keeps aria-selected in sync.
    fireEvent.mouseEnter(secondEntry);
    expect(secondEntry).toHaveAttribute("data-active", "true");
    expect(secondEntry).toHaveAttribute("aria-selected", "true");
    expect(firstEntry).not.toHaveAttribute("data-active");
    expect(firstEntry).toHaveAttribute("aria-selected", "false");
    expect(combobox).toHaveAttribute("aria-activedescendant", secondEntry.id);

    // Action rows share the option skin and active hooks without changing listbox semantics.
    const openKanji = within(dialog).getByRole("option", { name: "Open all 8 in Kanji" });
    expect(openKanji).toHaveClass("option", "spotlight-action-btn");
    expect(openKanji).not.toHaveClass("momiji-combobox-option");
    fireEvent.mouseEnter(openKanji);
    expect(openKanji).toHaveAttribute("data-active", "true");
    expect(openKanji).toHaveAttribute("aria-selected", "true");
    expect(secondEntry).toHaveAttribute("aria-selected", "false");
    expect(secondEntry).not.toHaveAttribute("data-active");
    expect(combobox).toHaveAttribute("aria-activedescendant", openKanji.id);

    // Keyboard navigation continues from the pointer-hovered action.
    fireEvent.keyDown(combobox, { key: "ArrowDown" });
    const openRadicals = within(dialog).getByRole("option", { name: "Open all 7 in Radicals" });
    expect(openRadicals).toHaveAttribute("data-active", "true");
    expect(openRadicals).toHaveAttribute("aria-selected", "true");
    expect(openKanji).toHaveAttribute("aria-selected", "false");
    expect(openKanji).not.toHaveAttribute("data-active");
    expect(combobox).toHaveAttribute("aria-activedescendant", openRadicals.id);
  });

  it("debounces search at 180ms, ignores mid-composition input, and commits composition end", async () => {
    const requestedUrls: string[] = [];
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        requestedUrls.push(url);
        if (url.includes("/api/v1/lexicon/entries")) {
          if (url.includes("q=%E9%9F%BF") || url.includes("q=響")) {
            return jsonResponse(makeEntriesPage([makeKanjiEntry("k_hibiki", 0)], 1, 0));
          }
          return jsonResponse(makeEntriesPage([], 0, 0));
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    await renderSpotlight();
    const dialog = await screen.findByRole("dialog");
    await within(dialog).findByText(/Type a kanji/);
    const combobox = within(dialog).getByRole("combobox", {
      name: "Search kanji, radicals, and vocabulary",
    });

    vi.useFakeTimers();
    fireEvent.compositionStart(combobox);
    fireEvent.change(combobox, { target: { value: "ひび" } });
    expect(combobox).toHaveValue("ひび");
    act(() => {
      vi.advanceTimersByTime(300);
    });
    expect(combobox).toHaveValue("ひび");
    expect(requestedUrls.some((u) => u.includes("q="))).toBe(false);

    fireEvent.compositionEnd(combobox, { target: { value: "響" } });
    expect(combobox).toHaveValue("響");
    act(() => {
      vi.advanceTimersByTime(179);
    });
    expect(requestedUrls.some((u) => u.includes("q=%E9%9F%BF"))).toBe(false);
    act(() => {
      vi.advanceTimersByTime(1);
    });
    vi.useRealTimers();

    await waitFor(() => {
      expect(requestedUrls.some((u) => u.includes("q=%E9%9F%BF"))).toBe(true);
    });
    expect(await within(dialog).findByText("meaning-k_hibiki")).toBeInTheDocument();
  });

  it("resets the debounced query immediately for empty or whitespace input", async () => {
    const requestedUrls: string[] = [];
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        requestedUrls.push(url);
        if (url.includes("/api/v1/lexicon/entries")) {
          if (url.includes("q=water")) {
            return jsonResponse(makeEntriesPage([makeKanjiEntry("k_1", 0)], 1, 0));
          }
          return jsonResponse(makeEntriesPage([], 0, 0));
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    await renderSpotlight();
    const dialog = await screen.findByRole("dialog");
    await within(dialog).findByText(/Type a kanji/);
    const combobox = within(dialog).getByRole("combobox", {
      name: "Search kanji, radicals, and vocabulary",
    });

    vi.useFakeTimers();
    fireEvent.change(combobox, { target: { value: "water" } });
    act(() => {
      vi.advanceTimersByTime(180);
    });
    vi.useRealTimers();
    await within(dialog).findByText("meaning-k_1");

    const emptyRequestsBefore = requestedUrls.filter(
      (u) => u.includes("/api/v1/lexicon/entries") && !u.includes("q="),
    ).length;
    vi.useFakeTimers();
    fireEvent.change(combobox, { target: { value: "   " } });
    await act(async () => {
      await Promise.resolve();
    });
    vi.useRealTimers();

    expect(combobox).toHaveValue("   ");
    await waitFor(() => {
      expect(
        requestedUrls.filter((u) => u.includes("/api/v1/lexicon/entries") && !u.includes("q="))
          .length,
      ).toBeGreaterThan(emptyRequestsBefore);
    });
  });

  it("hides stale query results during debounce/fetch transitions and blocks Enter from activating stale entries or actions", async () => {
    let resolveWater: () => void = () => {};
    const waterGate = new Promise<void>((resolve) => {
      resolveWater = resolve;
    });
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        if (url.includes("/api/v1/lexicon/entries")) {
          if (url.includes("q=water")) {
            await waterGate;
            return jsonResponse(makeEntriesPage([makeKanjiEntry("k_water", 0)], 1, 0));
          }
          return jsonResponse(
            makeEntriesPage([makeKanjiEntry("k_old", 0), makeRadicalEntry("r_old", 0)], 8, 7),
          );
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    await renderSpotlight();
    const dialog = await screen.findByRole("dialog");
    await within(dialog).findByText("meaning-k_old");
    const combobox = within(dialog).getByRole("combobox", {
      name: "Search kanji, radicals, and vocabulary",
    });
    expect(within(dialog).getByRole("option", { name: "Open all 8 in Kanji" })).toBeInTheDocument();

    vi.useFakeTimers();
    fireEvent.change(combobox, { target: { value: "water" } });

    // During debounce the old entry/action options disappear and Enter is inert.
    expect(within(dialog).queryByText("meaning-k_old")).not.toBeInTheDocument();
    expect(within(dialog).queryByRole("option")).not.toBeInTheDocument();
    expect(combobox).not.toHaveAttribute("aria-activedescendant");
    expect(within(dialog).getByText("Searching lexicon…")).toBeInTheDocument();
    fireEvent.keyDown(combobox, { key: "Enter" });
    expect(dialog).toHaveAttribute("open");
    expect(screen.getByTestId("location-echo")).toHaveTextContent("/");

    // After debounce while the new query is still fetching, stale options stay hidden.
    act(() => {
      vi.advanceTimersByTime(180);
    });
    expect(within(dialog).queryByText("meaning-k_old")).not.toBeInTheDocument();
    expect(within(dialog).queryByRole("option")).not.toBeInTheDocument();
    expect(combobox).not.toHaveAttribute("aria-activedescendant");
    fireEvent.keyDown(combobox, { key: "Enter" });
    expect(dialog).toHaveAttribute("open");
    expect(screen.getByTestId("location-echo")).toHaveTextContent("/");
    vi.useRealTimers();

    await act(async () => {
      resolveWater();
    });
    expect(await within(dialog).findByText("meaning-k_water")).toBeInTheDocument();
    expect(within(dialog).queryByText("meaning-k_old")).not.toBeInTheDocument();
  });

  it("cancels a pending debounced search and resets query state when closing", async () => {
    const requestedUrls: string[] = [];
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        requestedUrls.push(url);
        if (url.includes("/api/v1/lexicon/entries")) {
          return jsonResponse(makeEntriesPage([], 0, 0));
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    await renderSpotlight();
    const dialog = await screen.findByRole("dialog");
    await within(dialog).findByText(/Type a kanji/);
    const combobox = within(dialog).getByRole("combobox", {
      name: "Search kanji, radicals, and vocabulary",
    });

    vi.useFakeTimers();
    fireEvent.change(combobox, { target: { value: "water" } });
    act(() => {
      vi.advanceTimersByTime(100);
    });
    fireEvent.keyDown(combobox, { key: "Escape" });
    act(() => {
      vi.advanceTimersByTime(500);
    });
    vi.useRealTimers();

    expect(dialog).not.toHaveAttribute("open");
    expect(combobox).toHaveValue("");
    expect(requestedUrls.some((u) => u.includes("q=water"))).toBe(false);

    requestedUrls.length = 0;
    fireEvent.click(screen.getByRole("button", { name: "Open Spotlight" }));
    const reopenedDialog = await screen.findByRole("dialog");
    const reopenedCombobox = within(reopenedDialog).getByRole("combobox", {
      name: "Search kanji, radicals, and vocabulary",
    });
    expect(reopenedCombobox).toHaveValue("");
    await waitFor(() => {
      expect(
        requestedUrls.some(
          (u) =>
            u.includes("/api/v1/lexicon/entries") &&
            u.includes("limit=6") &&
            u.includes("sort=strokes"),
        ),
      ).toBe(true);
    });
    expect(requestedUrls.some((u) => u.includes("q=water"))).toBe(false);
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

  describe("accessibility (vitest-axe)", () => {
    it("open SpotlightDialog with results has no axe violations", async () => {
      server.use(
        http.get("*/api/v1/lexicon/entries", () =>
          HttpResponse.json(
            makeEntriesPage([makeKanjiEntry("k_1", 0), makeRadicalEntry("r_1", 0)], 1, 1),
          ),
        ),
      );

      const { container } = await renderSpotlight({ initialOpen: true });
      const dialog = await screen.findByRole("dialog");
      expect(await within(dialog).findByText("meaning-k_1")).toBeInTheDocument();
      expect(within(dialog).getByText("radical-r_1")).toBeInTheDocument();
      expect(await axe(container)).toHaveNoViolations();
    });

    it("SpotlightDialog empty results state has no axe violations", async () => {
      const user = userEvent.setup();
      server.use(
        http.get("*/api/v1/lexicon/entries", () => HttpResponse.json(makeEntriesPage([], 0, 0))),
      );

      const { container } = await renderSpotlight({ initialOpen: true });
      const dialog = await screen.findByRole("dialog");
      const combobox = within(dialog).getByRole("combobox", {
        name: "Search kanji, radicals, and vocabulary",
      });
      await user.type(combobox, "zzzz");
      expect(
        await within(dialog).findByText('No kanji, radicals, or vocabulary matched "zzzz".'),
      ).toBeInTheDocument();
      expect(await axe(container)).toHaveNoViolations();
    });

    it("SpotlightDialog with open SearchSyntaxHelp popover has no axe violations", async () => {
      const user = userEvent.setup();
      server.use(
        http.get("*/api/v1/lexicon/entries", () =>
          HttpResponse.json(makeEntriesPage([makeKanjiEntry("k_1", 0)], 1, 0)),
        ),
      );

      const { container } = await renderSpotlight({ initialOpen: true });
      const dialog = await screen.findByRole("dialog");
      await within(dialog).findByText("meaning-k_1");

      await user.click(
        within(dialog).getByRole("button", { name: "Search syntax and romaji help" }),
      );
      expect(within(dialog).getByRole("heading", { name: "Search Syntax & Romaji" })).toBeVisible();
      expect(await axe(container)).toHaveNoViolations();
    });
  });

  describe("security", () => {
    it("renders XSS search queries and result payloads strictly as text", async () => {
      const user = userEvent.setup();
      const requestedQueries: string[] = [];
      server.use(
        http.get("*/api/v1/lexicon/entries", ({ request }) => {
          const q = new URL(request.url).searchParams.get("q");
          if (q !== null) {
            requestedQueries.push(q);
          }
          const kanji = makeKanjiEntry("k_xss", 0);
          const radical = makeRadicalEntry("r_xss", 0);
          if (kanji.kind !== "kanji" || radical.kind !== "radical") {
            throw new Error("Expected kanji and radical payloads");
          }
          return HttpResponse.json(
            makeEntriesPage(
              [
                {
                  ...kanji,
                  kanji: {
                    ...kanji.kanji,
                    meanings: [{ text: XSS_IMG_PAYLOAD, isPrimary: true, sortOrder: 0 }],
                  },
                },
                {
                  ...radical,
                  radical: {
                    ...radical.radical,
                    name: XSS_STYLE_PAYLOAD,
                  },
                },
              ],
              1,
              1,
            ),
          );
        }),
      );

      const { container } = await renderSpotlight({ initialOpen: true });
      const dialog = await screen.findByRole("dialog");
      expect(await within(dialog).findByText(XSS_IMG_PAYLOAD)).toBeInTheDocument();
      expect(within(dialog).getByText(XSS_STYLE_PAYLOAD)).toBeInTheDocument();
      expectNoInjectedMarkup(container);

      const combobox = within(dialog).getByRole("combobox", {
        name: "Search kanji, radicals, and vocabulary",
      });
      await user.type(combobox, XSS_SCRIPT_PAYLOAD);
      await waitFor(() => {
        expect(requestedQueries).toContain(XSS_SCRIPT_PAYLOAD);
      });
      expect(combobox).toHaveValue(XSS_SCRIPT_PAYLOAD);
      expectNoInjectedMarkup(container);
    });

    it.each([
      [401, { code: "auth.unauthorized", message: "Authentication required" }],
      [403, { code: "auth.forbidden", message: "Forbidden" }],
    ])(
      "fails closed and withholds entries when lexicon entries returns %i",
      async (status, body) => {
        server.use(http.get("*/api/v1/lexicon/entries", () => HttpResponse.json(body, { status })));

        const { container } = await renderSpotlight({ initialOpen: true });
        const dialog = await screen.findByRole("dialog");

        await waitFor(() => {
          expect(within(dialog).queryByText("meaning-k_1")).not.toBeInTheDocument();
        });
        expect(within(dialog).queryByText(body.message)).not.toBeInTheDocument();
        expect(
          within(dialog).queryByRole("group", { name: "Kanji & Radicals" }),
        ).not.toBeInTheDocument();
        expectNoInjectedMarkup(container);
      },
    );
  });
});
