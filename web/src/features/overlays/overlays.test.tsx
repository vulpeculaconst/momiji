import "@testing-library/jest-dom/vitest";
import type { KanjiDetail, KanjiList, OverlayDTO, RadicalDetail } from "@momiji/core/api";
import { createI18nInstance } from "@momiji/core/i18n";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter, Route, Routes } from "react-router";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ToastProvider } from "../../ui";
import { AuthProvider, LexiconAccessGate, RequireAuth } from "../auth";
import {
  KanjiDetailPage,
  LexiconLayout,
  LexiconListRedirect,
  LexiconPage,
  RadicalDetailPage,
} from "../lexicon";
import { BookmarksPage } from "./index";

function jsonResponse(payload: unknown, status = 200): Response {
  return new Response(JSON.stringify(payload), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

function createMemoryStorage(): Storage {
  const store = new Map<string, string>();
  return {
    get length() {
      return store.size;
    },
    clear() {
      store.clear();
    },
    getItem(key: string) {
      return store.get(key) ?? null;
    },
    key(index: number) {
      return [...store.keys()][index] ?? null;
    },
    removeItem(key: string) {
      store.delete(key);
    },
    setItem(key: string, value: string) {
      store.set(key, String(value));
    },
  };
}

const SAMPLE_KANJI_SAKURA: KanjiDetail = {
  id: "k_sakura",
  character: "桜",
  codepoint: "U+685C",
  strokeCount: 10,
  jlptLevel: 2,
  joyoGrade: 5,
  frequencyRank: 900,
  compositionType: "phono_semantic",
  resolvedLocale: "en",
  meaningMnemonic: "Canonical meaning mnemonic.",
  readingMnemonic: "Canonical reading mnemonic.",
  etymologyNote: "",
  usedInKanjiCount: 0,
  createdAt: "2026-12-13T00:00:00Z",
  updatedAt: "2026-12-13T00:00:00Z",
  meanings: [{ text: "cherry blossom", isPrimary: true, sortOrder: 0 }],
  readings: [
    { type: "on", reading: "オウ", okurigana: "", isPrimary: true, isJoyo: true, sortOrder: 0 },
    { type: "kun", reading: "さくら", okurigana: "", isPrimary: true, isJoyo: true, sortOrder: 0 },
    { type: "nanori", reading: "さ", okurigana: "", isPrimary: false, isJoyo: false, sortOrder: 0 },
  ],
  components: [],
  derivedRadicals: [],
  tags: [],
  strokePaths: [],
  translations: {},
};

const SAMPLE_RADICAL_KI: RadicalDetail = {
  id: "rad_ki",
  slug: "tree",
  character: "木",
  japaneseName: "き",
  kangxiNumber: 75,
  strokeCount: 4,
  canonicalRadicalId: null,
  positions: ["hen"],
  resolvedLocale: "en",
  name: "Tree",
  mnemonic: "Four branches of a tree.",
  tags: [],
  variants: [],
  usedInKanjiCount: 0,
  translations: {},
  createdAt: "2026-12-13T00:00:00Z",
  updatedAt: "2026-12-13T00:00:00Z",
};

const SAMPLE_KANJI_LIST: KanjiList = {
  total: 2,
  items: [
    {
      id: "k_sakura",
      character: "桜",
      codepoint: "U+685C",
      strokeCount: 10,
      jlptLevel: 2,
      joyoGrade: 5,
      frequencyRank: 900,
      compositionType: "phono_semantic",
      kangxiRadicalId: "rad_ki",
      resolvedLocale: "en",
      createdAt: "2026-12-13T00:00:00Z",
      updatedAt: "2026-12-13T00:00:00Z",
      meanings: [{ text: "cherry blossom", isPrimary: true, sortOrder: 0 }],
      readings: [
        { type: "on", reading: "オウ", okurigana: "", isPrimary: true, isJoyo: true, sortOrder: 0 },
      ],
      tags: [],
    },
    {
      id: "k_mizu",
      character: "水",
      codepoint: "U+6C34",
      strokeCount: 4,
      jlptLevel: 5,
      joyoGrade: 1,
      frequencyRank: 120,
      compositionType: "pictograph",
      kangxiRadicalId: "rad_mizu",
      resolvedLocale: "en",
      createdAt: "2026-12-13T00:00:00Z",
      updatedAt: "2026-12-13T00:00:00Z",
      meanings: [{ text: "water", isPrimary: true, sortOrder: 0 }],
      readings: [
        { type: "on", reading: "スイ", okurigana: "", isPrimary: true, isJoyo: true, sortOrder: 0 },
      ],
      tags: [],
    },
  ],
};

async function renderWithAuth(initialEntry: string) {
  const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
  const qc = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });

  return render(
    <I18nextProvider i18n={i18n}>
      <QueryClientProvider client={qc}>
        <MemoryRouter initialEntries={[initialEntry]}>
          <ToastProvider>
            <AuthProvider>
              <Routes>
                <Route element={<LexiconAccessGate />}>
                  <Route path="/lexicon" element={<LexiconLayout />}>
                    <Route index element={<LexiconPage />} />
                    <Route path="kanji" element={<LexiconListRedirect scope="kanji" />} />
                    <Route path="kanji/:kanjiId" element={<KanjiDetailPage />} />
                    <Route path="radicals" element={<LexiconListRedirect scope="radicals" />} />
                    <Route path="radicals/:radicalId" element={<RadicalDetailPage />} />
                  </Route>
                </Route>
                <Route element={<RequireAuth />}>
                  <Route path="/bookmarks" element={<BookmarksPage />} />
                </Route>
              </Routes>
            </AuthProvider>
          </ToastProvider>
        </MemoryRouter>
      </QueryClientProvider>
    </I18nextProvider>,
  );
}

describe("Overlays & Bookmarks UI", () => {
  beforeEach(() => {
    const storage = createMemoryStorage();
    Object.defineProperty(globalThis, "localStorage", {
      configurable: true,
      writable: true,
      value: storage,
    });
    Object.defineProperty(window, "localStorage", {
      configurable: true,
      writable: true,
      value: storage,
    });
    Object.defineProperty(window, "matchMedia", {
      writable: true,
      value: vi.fn().mockImplementation((query: string) => ({
        matches: false,
        media: query,
        addEventListener: vi.fn(),
        removeEventListener: vi.fn(),
      })),
    });
  });

  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("renders BookmarksPage with Bookmarks default tab, removes unbookmarked entries with notes, preserves view=all across filters/clear, and shows empty hanko state", async () => {
    const requestedUrls: string[] = [];
    let emptyMode = false;
    const entries = [
      {
        entry: {
          entryId: "k_sakura",
          kind: "kanji" as const,
          character: "桜",
          slug: "",
          displayName: "cherry blossom",
          strokeCount: 10,
          jlptLevel: 2,
        },
        bookmarked: true,
        meaningMnemonic: "Tree with blossoms",
        readingMnemonic: "",
        note: "",
        synonyms: ["sakura"],
        tags: ["seminar-week-4", "spring-vocab"],
        readingSelectionMode: "all_except_hidden" as const,
        readingRules: [],
        customReadings: [],
        meaningSelectionMode: "all_except_hidden" as const,
        meaningRules: [],
        createdAt: "2026-12-13T08:00:00Z",
        updatedAt: "2026-12-13T09:00:00Z",
      },
      {
        entry: {
          entryId: "rad_ki",
          kind: "radical" as const,
          character: "木",
          slug: "tree",
          displayName: "Tree",
          strokeCount: 4,
          jlptLevel: null,
        },
        bookmarked: true,
        meaningMnemonic: "Four branches of a tree.",
        readingMnemonic: "",
        note: "Keep in study archive",
        synonyms: [] as string[],
        tags: [] as string[],
        readingSelectionMode: "all_except_hidden" as const,
        readingRules: [],
        customReadings: [],
        meaningSelectionMode: "all_except_hidden" as const,
        meaningRules: [],
        createdAt: "2026-12-13T08:00:00Z",
        updatedAt: "2026-12-13T09:30:00Z",
      },
    ];

    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        const method = init?.method ?? (input instanceof Request ? input.method : "GET");
        requestedUrls.push(url);
        if (url.endsWith("/api/v1/auth/status")) {
          return jsonResponse({
            setupRequired: false,
            registrationMode: "invite",
            publicLexiconRead: false,
          });
        }
        if (url.endsWith("/api/v1/me")) {
          return jsonResponse({
            id: "usr_1",
            username: "hana",
            displayName: "Hana",
            globalRole: "user",
            mustChangePassword: false,
            capabilities: ["lexicon.read"],
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          });
        }
        if (url.endsWith("/api/v1/me/overlay-tags")) {
          return jsonResponse({
            items: [{ tag: "spring-vocab", count: 1 }],
          });
        }
        if (url.endsWith("/api/v1/me/overlays/rad_ki") && method === "PATCH") {
          const rawBody =
            input instanceof Request ? await input.clone().text() : String(init?.body ?? "{}");
          const body = JSON.parse(rawBody) as { bookmarked?: boolean };
          const radEntry = entries[1];
          if (radEntry && typeof body.bookmarked === "boolean") {
            radEntry.bookmarked = body.bookmarked;
          }
          return jsonResponse({
            exists: true,
            entryId: "rad_ki",
            entryKind: "radical",
            bookmarked: radEntry?.bookmarked ?? false,
            meaningMnemonic: radEntry?.meaningMnemonic ?? "",
            readingMnemonic: "",
            note: radEntry?.note ?? "",
            synonyms: [],
            tags: [],
            readingSelectionMode: "all_except_hidden",
            readingRules: [],
            customReadings: [],
            meaningSelectionMode: "all_except_hidden",
            meaningRules: [],
            createdAt: radEntry?.createdAt ?? null,
            updatedAt: radEntry?.updatedAt ?? null,
          });
        }
        if (url.includes("/api/v1/me/overlays?")) {
          if (emptyMode) {
            return jsonResponse({ total: 0, items: [] });
          }
          const parsedUrl = new URL(url, "http://localhost");
          const bookmarkedParam = parsedUrl.searchParams.get("bookmarked");
          const tagParam = parsedUrl.searchParams.get("tag");
          const kindParam = parsedUrl.searchParams.get("kind");
          const filtered = entries.filter((item) => {
            if (bookmarkedParam === "true" && !item.bookmarked) {
              return false;
            }
            if (bookmarkedParam === "false" && item.bookmarked) {
              return false;
            }
            if (tagParam && !item.tags.includes(tagParam)) {
              return false;
            }
            if (kindParam && item.entry.kind !== kindParam) {
              return false;
            }
            return true;
          });
          return jsonResponse({ total: filtered.length, items: filtered });
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    const { container } = await renderWithAuth("/bookmarks");

    expect(await screen.findByRole("heading", { name: "Bookmarks" })).toBeInTheDocument();
    expect(await screen.findByText("cherry blossom")).toBeInTheDocument();
    expect(screen.getByText("Tree")).toBeInTheDocument();

    // Default /bookmarks renders <Tabs> with "Bookmarks" selected and requests bookmarked=true
    const tablist = screen.getByRole("tablist", { name: "Archive view" });
    const bookmarksTab = within(tablist).getByRole("tab", { name: "Bookmarks" });
    const allTab = within(tablist).getByRole("tab", { name: "Bookmarks & notes" });
    const tabpanel = screen.getByRole("tabpanel");
    expect(bookmarksTab).toHaveAttribute("aria-selected", "true");
    expect(allTab).toHaveAttribute("aria-selected", "false");
    expect(bookmarksTab).toHaveAttribute("aria-controls", tabpanel.id);
    expect(tabpanel).toHaveAttribute("aria-labelledby", bookmarksTab.id);

    const listRequests = () => requestedUrls.filter((u) => u.includes("/api/v1/me/overlays?"));
    expect(listRequests().some((u) => u.includes("bookmarked=true"))).toBe(true);

    // Non-nested Link + BookmarkButton siblings inside li.bookmark-row
    const row = container.querySelector("li.bookmark-row") as HTMLElement;
    expect(row).toBeInTheDocument();
    const rowLink = row.querySelector(":scope > a.bookmark-row-link") as HTMLAnchorElement;
    const rowBtn = row.querySelector(":scope > button.bookmark-button") as HTMLButtonElement;
    expect(rowLink).toBeInTheDocument();
    expect(rowBtn).toBeInTheDocument();
    expect(rowLink.contains(rowBtn)).toBe(false);
    expect(rowBtn).toHaveAttribute("aria-pressed", "true");

    // Separate .quiet-tag items
    const quietTags = row.querySelectorAll(".quiet-tag");
    expect(quietTags).toHaveLength(2);
    expect(quietTags[0]).toHaveTextContent("#seminar-week-4");
    expect(quietTags[1]).toHaveTextContent("#spring-vocab");

    // Unbookmarking an entry with notes immediately removes it from the default "Bookmarks" tab
    fireEvent.click(screen.getByRole("button", { name: "Remove bookmark for Tree" }));
    await waitFor(() => {
      expect(screen.queryByText("Tree")).not.toBeInTheDocument();
    });
    expect(screen.getByText("cherry blossom")).toBeInTheDocument();

    // Switching to "Bookmarks & notes" (view=all) omits bookmarked=true and shows unbookmarked noted entry
    const beforeAllCount = listRequests().length;
    fireEvent.click(allTab);
    await waitFor(() => {
      expect(allTab).toHaveAttribute("aria-selected", "true");
      expect(listRequests().length).toBeGreaterThan(beforeAllCount);
    });
    expect(listRequests().at(-1)).not.toContain("bookmarked=");
    expect(await screen.findByText("Tree")).toBeInTheDocument();
    const treeBookmarkBtn = screen.getByRole("button", { name: "Bookmark Tree" });
    expect(treeBookmarkBtn).toHaveAttribute("aria-pressed", "false");

    // Filtering and clicking Clear preserves the "Bookmarks & notes" tab
    fireEvent.click(screen.getByRole("combobox", { name: "Tag" }));
    fireEvent.click(screen.getByRole("option", { name: "spring-vocab (1)" }));
    await waitFor(() => {
      const latest = listRequests().at(-1) ?? "";
      expect(latest).toContain("tag=spring-vocab");
      expect(latest).not.toContain("bookmarked=");
    });
    expect(allTab).toHaveAttribute("aria-selected", "true");
    await waitFor(() => {
      expect(screen.queryByText("Tree")).not.toBeInTheDocument();
    });

    // Search-clear button uses distinct "Clear search" accessible name alongside "Clear filters"
    const searchInput = screen.getByRole("searchbox", { name: "Search bookmarks and notes" });
    expect(searchInput.closest("search.momiji-field.bookmarks-search-field")).toBeInTheDocument();
    fireEvent.change(searchInput, { target: { value: "sakura" } });
    const clearSearchBtn = screen.getByRole("button", { name: "Clear search" });
    expect(clearSearchBtn).toHaveClass("field-clear-btn");
    fireEvent.click(clearSearchBtn);
    expect(searchInput).toHaveValue("");
    expect(searchInput).toHaveFocus();

    // Concise "Clear" filter reset button preserves "Clear filters" aria-label and active view=all tab
    const clearFilterBtn = screen.getByRole("button", { name: "Clear filters" });
    expect(clearFilterBtn).toHaveTextContent("Clear");
    fireEvent.click(clearFilterBtn);
    await waitFor(() => {
      const latest = listRequests().at(-1) ?? "";
      expect(latest).not.toContain("tag=");
      expect(latest).not.toContain("bookmarked=");
    });
    expect(allTab).toHaveAttribute("aria-selected", "true");
    expect(await screen.findByText("Tree")).toBeInTheDocument();

    // Empty state on default "Bookmarks" shows "No bookmarks yet" with 76px bookmark-hanko-empty left of copy and Browse lexicon CTA underneath
    cleanup();
    emptyMode = true;
    const emptyRender = await renderWithAuth("/bookmarks");
    expect(await screen.findByRole("heading", { name: "No bookmarks yet" })).toBeInTheDocument();
    expect(
      screen.getByText(
        "Bookmark a kanji or radical while browsing the lexicon to collect it here.",
      ),
    ).toBeInTheDocument();
    const emptySection = emptyRender.container.querySelector("section.momiji-empty-state");
    const emptyTop = emptySection?.querySelector(".momiji-empty-top");
    const emptyIcon = emptyTop?.querySelector("svg.bookmarks-empty-hanko");
    const emptyCopy = emptyTop?.querySelector(".momiji-empty-copy");
    const emptyActions = emptySection?.querySelector(".momiji-empty-actions");
    expect(emptySection).toBeInTheDocument();
    expect(emptyTop).toBeInTheDocument();
    expect(emptyIcon).toBeInTheDocument();
    expect(emptyIcon).toHaveAttribute("viewBox", "0 0 80 80");
    expect(emptyCopy).toBeInTheDocument();
    expect(emptyActions).toBeInTheDocument();
    expect(
      Boolean(
        emptyIcon &&
          emptyCopy &&
          emptyIcon.compareDocumentPosition(emptyCopy) & Node.DOCUMENT_POSITION_FOLLOWING,
      ),
    ).toBe(true);
    expect(
      Boolean(
        emptyTop &&
          emptyActions &&
          emptyTop.compareDocumentPosition(emptyActions) & Node.DOCUMENT_POSITION_FOLLOWING,
      ),
    ).toBe(true);
    const browseLink = screen.getByRole("link", { name: "Browse lexicon" });
    expect(browseLink).toHaveAttribute("href", "/lexicon");
    expect(emptyActions?.contains(browseLink)).toBe(true);

    // Empty state on "Bookmarks & notes" (?view=all) uses empty_title
    cleanup();
    await renderWithAuth("/bookmarks?view=all");
    expect(
      await screen.findByRole("heading", { name: "No bookmarks or notes yet" }),
    ).toBeInTheDocument();
    expect(screen.getByRole("tab", { name: "Bookmarks & notes" })).toHaveAttribute(
      "aria-selected",
      "true",
    );
  });

  it("supports local per-section editing on KanjiDetailPage (synonyms under h1, decoupled Manage readings, scoped Clear notes)", async () => {
    let overlayState: OverlayDTO = {
      exists: true,
      entryId: "k_sakura",
      entryKind: "kanji",
      bookmarked: true,
      meaningMnemonic: "My tree memory",
      readingMnemonic: "Oh sakura",
      note: "Spring study",
      synonyms: ["sakura"],
      tags: ["spring"],
      readingSelectionMode: "all_except_hidden",
      readingRules: [{ readingType: "nanori", reading: "さ", okurigana: "" }],
      customReadings: [],
      meaningSelectionMode: "all_except_hidden",
      meaningRules: [],
      createdAt: "2026-12-13T08:00:00Z",
      updatedAt: "2026-12-13T09:00:00Z",
    };
    const patchCalls: Array<Record<string, unknown>> = [];

    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        const method = init?.method ?? (input instanceof Request ? input.method : "GET");
        if (url.endsWith("/api/v1/auth/status")) {
          return jsonResponse({
            setupRequired: false,
            registrationMode: "invite",
            publicLexiconRead: false,
          });
        }
        if (url.endsWith("/api/v1/me")) {
          return jsonResponse({
            id: "usr_1",
            username: "hana",
            displayName: "Hana",
            globalRole: "user",
            mustChangePassword: false,
            capabilities: ["lexicon.read"],
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          });
        }
        if (url.includes("/api/v1/kanji/k_sakura")) {
          return jsonResponse(SAMPLE_KANJI_SAKURA);
        }
        if (url.endsWith("/api/v1/me/overlay-tags")) {
          return jsonResponse({ items: [{ tag: "spring", count: 1 }] });
        }
        if (url.endsWith("/api/v1/me/overlays/k_sakura") && method === "GET") {
          return jsonResponse(overlayState);
        }
        if (url.endsWith("/api/v1/me/overlays/k_sakura") && method === "PATCH") {
          const rawBody =
            input instanceof Request ? await input.clone().text() : String(init?.body ?? "{}");
          const body = JSON.parse(rawBody) as Record<string, unknown>;
          patchCalls.push(body);
          overlayState = {
            ...overlayState,
            ...(body as Partial<OverlayDTO>),
          };
          return jsonResponse(overlayState);
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    const consoleErrorSpy = vi.spyOn(console, "error");
    const { container } = await renderWithAuth("/lexicon/kanji/k_sakura");

    expect(await screen.findByRole("heading", { name: "cherry blossom" })).toBeInTheDocument();
    expect(
      consoleErrorSpy.mock.calls.filter((call) =>
        call.some((arg) => String(arg).includes("Maximum update depth")),
      ),
    ).toHaveLength(0);
    // Async overlay hydration of bookmarked: true must not trigger stamp animation or confetti canvas.
    expect(container.querySelector(".hanko-stamped-anim")).toBeNull();
    expect(document.querySelector(".momiji-confetti-canvas")).toBeNull();

    // compositionType sits with canonical chips, NOT inside .hidden-readings-bar
    await waitFor(() => {
      expect(container.querySelector(".hidden-readings-bar")).toBeInTheDocument();
    });
    const hiddenBar = container.querySelector(".hidden-readings-bar") as HTMLElement;
    expect(within(hiddenBar).queryByText("Phono-Semantic")).not.toBeInTheDocument();
    expect(container.querySelector(".monograph-chips-row")).toHaveTextContent("Phono-Semantic");

    // Primary indicator includes visually-hidden (primary) label
    expect(screen.getAllByText("(primary)")[0]).toHaveClass("visually-hidden");

    // 1. WaniKani-style inline Custom Synonyms under h1 (direct add/remove, IME-safe, Escape/error, no Backspace delete)
    const synonymsRegion = container.querySelector(".overlay-synonyms-region") as HTMLElement;
    expect(within(synonymsRegion).getByText("sakura")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Edit custom synonyms" })).not.toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: "Add synonym" }));
    const synInput = screen.getByRole("textbox", { name: "Add custom synonym" });
    expect(synInput).toHaveFocus();
    expect(synInput).toHaveAttribute("placeholder", "New synonym…");

    // Empty Backspace does NOT delete existing synonym pills.
    fireEvent.keyDown(synInput, { key: "Backspace" });
    expect(within(synonymsRegion).getByText("sakura")).toBeInTheDocument();
    expect(patchCalls).toHaveLength(0);

    // Duplicate validation shows compact inline alert without PATCHing.
    fireEvent.change(synInput, { target: { value: "sakura" } });
    fireEvent.keyDown(synInput, { key: "Enter" });
    expect(within(synonymsRegion).getByRole("alert")).toHaveTextContent("Already added.");
    expect(patchCalls).toHaveLength(0);

    // IME composition guards Enter.
    fireEvent.change(synInput, { target: { value: "はなみ" } });
    fireEvent.keyDown(synInput, { key: "Enter", keyCode: 229 });
    expect(patchCalls).toHaveLength(0);

    // Escape cancels cleanly and restores focus to Add synonym trigger.
    fireEvent.keyDown(synInput, { key: "Escape" });
    expect(screen.queryByRole("textbox", { name: "Add custom synonym" })).not.toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Add synonym" })).toHaveFocus();

    // Explicit Cancel button closes non-empty draft without PATCHing and restores focus to Add synonym.
    fireEvent.click(screen.getByRole("button", { name: "Add synonym" }));
    const cancelDraftInput = screen.getByRole("textbox", { name: "Add custom synonym" });
    fireEvent.change(cancelDraftInput, { target: { value: "blossom" } });
    const cancelSynBtn = within(synonymsRegion).getByRole("button", { name: "Cancel" });
    expect(cancelSynBtn).toHaveClass("btn-icon", "btn-ghost");
    fireEvent.click(cancelSynBtn);
    expect(screen.queryByRole("textbox", { name: "Add custom synonym" })).not.toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Add synonym" })).toHaveFocus();
    expect(patchCalls).toHaveLength(0);

    // Empty blur reverts cleanly without PATCHing; re-opening allows Enter commit.
    fireEvent.click(screen.getByRole("button", { name: "Add synonym" }));
    fireEvent.blur(screen.getByRole("textbox", { name: "Add custom synonym" }));
    expect(screen.queryByRole("textbox", { name: "Add custom synonym" })).not.toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: "Add synonym" }));
    const reopenedSynInput = screen.getByRole("textbox", { name: "Add custom synonym" });
    fireEvent.change(reopenedSynInput, { target: { value: "hanami" } });
    fireEvent.keyDown(reopenedSynInput, { key: "Enter" });

    await waitFor(() => {
      expect(patchCalls[0]).toEqual({ synonyms: ["sakura", "hanami"] });
    });
    expect(await screen.findByText("hanami")).toBeInTheDocument();

    // Direct × removal PATCHes immediately.
    fireEvent.click(screen.getByRole("button", { name: "Remove synonym sakura" }));
    await waitFor(() => {
      expect(patchCalls[1]).toEqual({ synonyms: ["hanami"] });
    });

    // 2. Readings header + Manage readings toggling hiddenReadings without opening Personal study notes
    const readingsHeading = screen.getByRole("heading", { name: "Readings" });
    expect(readingsHeading).not.toHaveClass("visually-hidden");
    expect(screen.queryByText("さ")).not.toBeInTheDocument();
    expect(container.querySelector(".kanji-reading-pill-managing")).toBeNull();
    expect(screen.getByRole("button", { name: "Show 1 hidden" })).toBeInTheDocument();

    // Reveal hidden reading shows dashed muted pill.
    fireEvent.click(screen.getByRole("button", { name: "Show 1 hidden" }));
    expect(screen.getByText("さ").closest("li")).toHaveClass("kanji-reading-pill-hidden");

    const readingsHeader = readingsHeading.closest(".kanji-readings-header") as HTMLElement;
    const manageBtn = within(readingsHeader).getByRole("button", { name: "Manage readings" });
    expect(manageBtn.querySelector("svg.icon")).toBeInTheDocument();
    fireEvent.click(manageBtn);
    const doneManagingBtn = within(readingsHeader).getByRole("button", { name: "Done" });
    expect(doneManagingBtn).toHaveFocus();
    expect(screen.queryByLabelText("Meaning mnemonic")).not.toBeInTheDocument();
    expect(container.querySelector(".kanji-reading-pill-managing")).toBeInTheDocument();
    expect(container.querySelector(".hidden-readings-bar")).toBeNull();

    const unhideBtn = screen.getByRole("button", { name: "Show reading さ" });
    fireEvent.click(unhideBtn);
    await waitFor(() => {
      expect(patchCalls[2]).toEqual({
        readingSelectionMode: "all_except_hidden",
        readingRules: [],
      });
    });
    fireEvent.click(doneManagingBtn);
    expect(within(readingsHeader).getByRole("button", { name: "Manage readings" })).toHaveFocus();

    // 3. Per-field Clear (restoring focus) + mode-toggle focus handoff (Edit -> Meaning -> Cancel/Save/Clear -> Edit)
    const notesHeading = screen.getByRole("heading", { name: "Personal study notes" });
    const notesSection = notesHeading.closest("section") as HTMLElement;
    fireEvent.click(within(notesSection).getByRole("button", { name: "Edit" }));
    const meaningTextarea = screen.getByLabelText("Meaning mnemonic");
    expect(meaningTextarea).toHaveFocus();
    const readingTextarea = screen.getByLabelText("Reading mnemonic");
    expect(meaningTextarea).toBeInTheDocument();
    expect(readingTextarea).toBeInTheDocument();
    expect(screen.getByLabelText("Tags")).toBeInTheDocument();

    // Cancel exits edit mode and restores focus to Edit trigger.
    fireEvent.click(within(notesSection).getByRole("button", { name: "Cancel" }));
    expect(within(notesSection).getByRole("button", { name: "Edit" })).toHaveFocus();

    // Save exits edit mode and restores focus to Edit trigger.
    fireEvent.click(within(notesSection).getByRole("button", { name: "Edit" }));
    expect(screen.getByLabelText("Meaning mnemonic")).toHaveFocus();
    fireEvent.change(screen.getByLabelText("Meaning mnemonic"), {
      target: { value: "Updated tree memory" },
    });
    fireEvent.click(within(notesSection).getByRole("button", { name: "Save" }));
    await waitFor(() => {
      expect(patchCalls[3]).toEqual({
        meaningMnemonic: "Updated tree memory",
        note: "Spring study",
        tags: ["spring"],
        readingMnemonic: "Oh sakura",
      });
    });
    expect(within(notesSection).getByRole("button", { name: "Edit" })).toHaveFocus();

    // Re-enter edit mode to test inset FormField.Textarea Clear, TokenChipInput trailing Clear, and Clear all notes focus restoration.
    fireEvent.click(within(notesSection).getByRole("button", { name: "Edit" }));
    const reopenedMeaning = screen.getByLabelText("Meaning mnemonic");
    expect(reopenedMeaning).toHaveFocus();
    const clearMeaningBtn = within(notesSection).getByRole("button", {
      name: "Clear meaning mnemonic",
    });
    expect(clearMeaningBtn).toHaveClass("field-clear-btn");
    expect(clearMeaningBtn.closest(".field-clear-wrap--multiline")).toBeInTheDocument();
    fireEvent.click(clearMeaningBtn);
    expect(reopenedMeaning).toHaveValue("");
    expect(reopenedMeaning).toHaveFocus();
    expect(
      within(notesSection).queryByRole("button", { name: "Clear meaning mnemonic" }),
    ).not.toBeInTheDocument();

    const clearTagsBtn = within(notesSection).getByRole("button", { name: "Clear tags" });
    expect(clearTagsBtn).toHaveClass("token-chip-clear-btn");
    expect(clearTagsBtn.closest(".token-chip-box")).toBeInTheDocument();
    fireEvent.click(clearTagsBtn);
    expect(screen.getByLabelText("Tags")).toHaveFocus();
    expect(
      within(notesSection).queryByRole("button", { name: "Clear tags" }),
    ).not.toBeInTheDocument();

    fireEvent.click(within(notesSection).getByRole("button", { name: "Clear all notes" }));
    const confirmDialog = await screen.findByRole("dialog", { name: "Clear personal notes?" });
    fireEvent.click(within(confirmDialog).getByRole("button", { name: "Clear all notes" }));

    await waitFor(() => {
      expect(patchCalls[4]).toEqual({
        meaningMnemonic: "",
        note: "",
        tags: [],
        readingMnemonic: "",
      });
    });
    expect(within(notesSection).getByRole("button", { name: "Edit" })).toHaveFocus();
    expect(overlayState.bookmarked).toBe(true);
    expect(overlayState.synonyms).toEqual(["hanami"]);
  });

  it("omits Reading mnemonic and Hidden readings on RadicalDetailPage", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        if (url.endsWith("/api/v1/auth/status")) {
          return jsonResponse({
            setupRequired: false,
            registrationMode: "invite",
            publicLexiconRead: false,
          });
        }
        if (url.endsWith("/api/v1/me")) {
          return jsonResponse({
            id: "usr_1",
            username: "hana",
            displayName: "Hana",
            globalRole: "user",
            mustChangePassword: false,
            capabilities: ["lexicon.read"],
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          });
        }
        if (url.includes("/api/v1/radicals/rad_ki")) {
          return jsonResponse(SAMPLE_RADICAL_KI);
        }
        if (url.endsWith("/api/v1/me/overlays/rad_ki")) {
          return jsonResponse({
            exists: false,
            entryId: "rad_ki",
            entryKind: "radical",
            bookmarked: false,
            meaningMnemonic: "",
            readingMnemonic: "",
            note: "",
            synonyms: [],
            tags: [],
            readingSelectionMode: "all_except_hidden",
            readingRules: [],
            customReadings: [],
            meaningSelectionMode: "all_except_hidden",
            meaningRules: [],
            createdAt: null,
            updatedAt: null,
          });
        }
        if (url.endsWith("/api/v1/me/overlay-tags")) {
          return jsonResponse({ items: [] });
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    await renderWithAuth("/lexicon/radicals/rad_ki");
    expect(await screen.findByRole("heading", { name: "Tree" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Bookmark Tree" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Add to deck" })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Manage readings" })).not.toBeInTheDocument();

    const notesSection = screen
      .getByRole("heading", { name: "Personal study notes" })
      .closest("section") as HTMLElement;
    fireEvent.click(within(notesSection).getByRole("button", { name: "Edit" }));
    expect(screen.getByLabelText("Meaning mnemonic")).toBeInTheDocument();
    expect(screen.queryByLabelText("Reading mnemonic")).not.toBeInTheDocument();
  });

  it("fires zero overlay requests when anonymous and renders BookmarkShubunBadge only on bookmarked Kanji grid tiles when authenticated", async () => {
    const requestedUrls: string[] = [];

    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        requestedUrls.push(url);
        if (url.endsWith("/api/v1/auth/status")) {
          return jsonResponse({
            setupRequired: false,
            registrationMode: "invite",
            publicLexiconRead: true,
          });
        }
        if (url.endsWith("/api/v1/me")) {
          return jsonResponse({ code: "auth.unauthorized", message: "Unauthorized" }, 401);
        }
        if (url.includes("/api/v1/kanji/k_sakura")) {
          return jsonResponse(SAMPLE_KANJI_SAKURA);
        }
        if (url.includes("/api/v1/kanji")) {
          return jsonResponse(SAMPLE_KANJI_LIST);
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    await renderWithAuth("/lexicon/kanji/k_sakura");
    expect(await screen.findByRole("heading", { name: "cherry blossom" })).toBeInTheDocument();
    expect(requestedUrls.some((u) => u.includes("/api/v1/me/overlays"))).toBe(false);
    expect(screen.queryByRole("button", { name: "Add to deck" })).not.toBeInTheDocument();

    cleanup();
    requestedUrls.length = 0;
    localStorage.setItem("momiji_lexicon_view_mode", "grid");

    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        requestedUrls.push(url);
        if (url.endsWith("/api/v1/auth/status")) {
          return jsonResponse({
            setupRequired: false,
            registrationMode: "invite",
            publicLexiconRead: true,
          });
        }
        if (url.endsWith("/api/v1/me")) {
          return jsonResponse({
            id: "usr_1",
            username: "hana",
            displayName: "Hana",
            globalRole: "user",
            mustChangePassword: false,
            capabilities: ["lexicon.read"],
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          });
        }
        if (url.includes("/api/v1/kanji")) {
          return jsonResponse(SAMPLE_KANJI_LIST);
        }
        if (url.endsWith("/api/v1/me/overlays/lookup")) {
          return jsonResponse({
            items: [
              {
                entryId: "k_sakura",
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
              {
                entryId: "k_mizu",
                bookmarked: false,
                hasMnemonic: false,
                hasNote: true,
                readingSelectionMode: "all_except_hidden",
                readingRuleCount: 0,
                customReadingCount: 0,
                meaningSelectionMode: "all_except_hidden",
                meaningRuleCount: 0,
                synonymCount: 0,
                tags: [],
              },
            ],
          });
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    await renderWithAuth("/lexicon?kind=kanji");
    expect(await screen.findByText("cherry blossom")).toBeInTheDocument();
    await waitFor(() => {
      expect(screen.getAllByRole("img", { name: "Bookmarked" })).toHaveLength(1);
    });
    const sakuraLink = screen.getByRole("link", { name: /桜.*cherry blossom/ });
    const mizuLink = screen.getByRole("link", { name: /水.*water/ });
    expect(within(sakuraLink).getByRole("img", { name: "Bookmarked" })).toBeInTheDocument();
    expect(within(mizuLink).queryByRole("img", { name: "Bookmarked" })).not.toBeInTheDocument();
  });

  it("chunks >100 entry IDs in useOverlayBadgesLookup and renders Clear notes error inside ConfirmDialog", async () => {
    const lookupBatches: string[][] = [];
    const manyItems = Array.from({ length: 125 }, (_, i) => ({
      ...SAMPLE_KANJI_LIST.items[0],
      id: `k_${String(i).padStart(3, "0")}`,
      character: "日",
      meanings: [{ text: `meaning ${i}`, isPrimary: true, sortOrder: 0 }],
    }));

    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        const method = init?.method ?? (input instanceof Request ? input.method : "GET");
        if (url.endsWith("/api/v1/auth/status")) {
          return jsonResponse({
            setupRequired: false,
            registrationMode: "invite",
            publicLexiconRead: true,
          });
        }
        if (url.endsWith("/api/v1/me")) {
          return jsonResponse({
            id: "usr_1",
            username: "hana",
            displayName: "Hana",
            globalRole: "user",
            mustChangePassword: false,
            capabilities: ["lexicon.read"],
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          });
        }
        if (url.includes("/api/v1/kanji/k_sakura")) {
          return jsonResponse(SAMPLE_KANJI_SAKURA);
        }
        if (url.includes("/api/v1/kanji")) {
          return jsonResponse({ total: manyItems.length, items: manyItems });
        }
        if (url.endsWith("/api/v1/me/overlays/lookup") && method === "POST") {
          const rawBody =
            input instanceof Request ? await input.clone().text() : String(init?.body ?? "{}");
          const body = JSON.parse(rawBody) as { entryIds: string[] };
          lookupBatches.push(body.entryIds);
          return jsonResponse({
            items: body.entryIds.map((entryId) => ({
              entryId,
              bookmarked: entryId === "k_120",
              hasMnemonic: false,
              hasNote: false,
              readingSelectionMode: "all_except_hidden",
              readingRuleCount: 0,
              customReadingCount: 0,
              meaningSelectionMode: "all_except_hidden",
              meaningRuleCount: 0,
              synonymCount: 0,
              tags: [],
            })),
          });
        }
        if (url.endsWith("/api/v1/me/overlay-tags")) {
          return jsonResponse({ items: [] });
        }
        if (url.endsWith("/api/v1/me/overlays/k_sakura") && method === "GET") {
          return jsonResponse({
            exists: true,
            entryId: "k_sakura",
            entryKind: "kanji",
            bookmarked: false,
            meaningMnemonic: "Saved mnemonic",
            readingMnemonic: "",
            note: "",
            synonyms: [],
            tags: [],
            readingSelectionMode: "all_except_hidden",
            readingRules: [],
            customReadings: [],
            meaningSelectionMode: "all_except_hidden",
            meaningRules: [],
            createdAt: "2026-12-13T08:00:00Z",
            updatedAt: "2026-12-13T09:00:00Z",
          });
        }
        if (url.endsWith("/api/v1/me/overlays/k_sakura") && method === "PATCH") {
          return jsonResponse({ code: "rate_limited", message: "Too many requests" }, 429);
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    localStorage.setItem("momiji_lexicon_view_mode", "grid");
    await renderWithAuth("/lexicon?kind=kanji");
    expect(await screen.findByText("meaning 120")).toBeInTheDocument();

    await waitFor(() => {
      expect(lookupBatches).toHaveLength(2);
    });
    expect(lookupBatches[0]).toHaveLength(100);
    expect(lookupBatches[1]).toHaveLength(25);
    const item120Link = screen.getByRole("link", { name: /meaning 120/ });
    expect(await within(item120Link).findByRole("img", { name: "Bookmarked" })).toBeInTheDocument();

    // Failing Clear all notes renders error inside open ConfirmDialog
    cleanup();
    await renderWithAuth("/lexicon/kanji/k_sakura");
    const notesHeading = await screen.findByRole("heading", { name: "Personal study notes" });
    const notesSection = notesHeading.closest("section") as HTMLElement;
    fireEvent.click(within(notesSection).getByRole("button", { name: "Edit" }));
    fireEvent.click(await within(notesSection).findByRole("button", { name: "Clear all notes" }));
    const confirmDialog = await screen.findByRole("dialog", { name: "Clear personal notes?" });
    fireEvent.click(within(confirmDialog).getByRole("button", { name: "Clear all notes" }));
    expect(await within(confirmDialog).findByRole("alert")).toBeInTheDocument();
  });

  it("opens the Customize modal with EntryOverlayEditor mode='personal' and saves reading/meaning rules + custom reading + note", async () => {
    let overlayState: OverlayDTO = {
      exists: false,
      entryId: "k_sakura",
      entryKind: "kanji",
      bookmarked: false,
      meaningMnemonic: "",
      readingMnemonic: "",
      note: "",
      synonyms: [],
      tags: [],
      readingSelectionMode: "all_except_hidden",
      readingRules: [],
      customReadings: [],
      meaningSelectionMode: "all_except_hidden",
      meaningRules: [],
      createdAt: null,
      updatedAt: null,
    };
    const patchCalls: Array<Record<string, unknown>> = [];

    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        const method = init?.method ?? (input instanceof Request ? input.method : "GET");
        if (url.endsWith("/api/v1/auth/status")) {
          return jsonResponse({
            setupRequired: false,
            registrationMode: "invite",
            publicLexiconRead: false,
          });
        }
        if (url.endsWith("/api/v1/me")) {
          return jsonResponse({
            id: "usr_1",
            username: "hana",
            displayName: "Hana",
            globalRole: "user",
            mustChangePassword: false,
            capabilities: ["lexicon.read"],
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          });
        }
        if (url.includes("/api/v1/kanji/k_sakura")) {
          return jsonResponse(SAMPLE_KANJI_SAKURA);
        }
        if (url.endsWith("/api/v1/me/overlay-tags")) {
          return jsonResponse({ items: [] });
        }
        if (url.endsWith("/api/v1/me/overlays/k_sakura") && method === "GET") {
          return jsonResponse(overlayState);
        }
        if (url.endsWith("/api/v1/me/overlays/k_sakura") && method === "PATCH") {
          const rawBody =
            input instanceof Request ? await input.clone().text() : String(init?.body ?? "{}");
          const body = JSON.parse(rawBody) as Record<string, unknown>;
          patchCalls.push(body);
          overlayState = {
            ...overlayState,
            ...(body as Partial<OverlayDTO>),
            exists: true,
          };
          return jsonResponse(overlayState);
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    await renderWithAuth("/lexicon/kanji/k_sakura");
    const notesHeading = await screen.findByRole("heading", { name: "Personal study notes" });
    const notesSection = notesHeading.closest("section") as HTMLElement;

    fireEvent.click(within(notesSection).getByRole("button", { name: "Customize" }));
    const modal = await screen.findByRole("dialog", { name: "Customize cherry blossom" });

    fireEvent.click(within(modal).getByRole("button", { name: "Add custom reading" }));
    fireEvent.change(within(modal).getByLabelText("Dot-notation reading"), {
      target: { value: "はな.びら" },
    });
    fireEvent.click(within(modal).getByRole("button", { name: "Add reading" }));

    fireEvent.change(within(modal).getByLabelText("Study note"), {
      target: { value: "Focus on sakura compound" },
    });
    fireEvent.click(within(modal).getByRole("button", { name: "Save" }));

    await waitFor(() => {
      expect(patchCalls).toHaveLength(1);
    });
    expect(patchCalls[0]).toMatchObject({
      note: "Focus on sakura compound",
      customReadings: [
        expect.objectContaining({
          readingType: "kun",
          reading: "はな",
          okurigana: "びら",
        }),
      ],
    });
  });
});
