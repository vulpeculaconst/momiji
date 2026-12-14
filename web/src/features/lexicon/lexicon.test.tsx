import "@testing-library/jest-dom/vitest";
import type {
  KanjiDetail,
  KanjiList,
  LexiconEntryList,
  RadicalDetail,
  RadicalList,
} from "@momiji/core/api";
import { createI18nInstance } from "@momiji/core/i18n";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter, Route, Routes, useLocation } from "react-router";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ToastProvider } from "../../ui";
import { AuthProvider } from "../auth";
import {
  KanjiDetailPage,
  LexiconLayout,
  LexiconListRedirect,
  LexiconPage,
  RadicalDetailPage,
} from "./index";

function LocationDisplay() {
  const location = useLocation();
  return <div data-testid="lexicon-location">{`${location.pathname}${location.search}`}</div>;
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

function jsonResponse(payload: unknown, status = 200): Response {
  return new Response(JSON.stringify(payload), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

async function renderLexicon(initialEntry: string, locale: "en" | "de" = "en") {
  const i18n = await createI18nInstance({
    lng: locale,
    plugins: [initReactI18next],
  });
  const qc = new QueryClient({
    defaultOptions: {
      queries: { retry: false },
      mutations: { retry: false },
    },
  });

  return {
    i18n,
    ...render(
      <I18nextProvider i18n={i18n}>
        <QueryClientProvider client={qc}>
          <MemoryRouter initialEntries={[initialEntry]}>
            <Routes>
              <Route path="/lexicon" element={<LexiconLayout />}>
                <Route index element={<LexiconPage />} />
                <Route path="kanji" element={<LexiconListRedirect scope="kanji" />} />
                <Route path="kanji/:kanjiId" element={<KanjiDetailPage />} />
                <Route path="radicals" element={<LexiconListRedirect scope="radicals" />} />
                <Route path="radicals/:radicalId" element={<RadicalDetailPage />} />
              </Route>
            </Routes>
            <LocationDisplay />
          </MemoryRouter>
        </QueryClientProvider>
      </I18nextProvider>,
    ),
  };
}

const SAMPLE_KANJI_HIBIKI: KanjiDetail = {
  id: "k_hibiki",
  character: "響",
  codepoint: "U+97FF",
  strokeCount: 20,
  jlptLevel: 1,
  joyoGrade: 8,
  frequencyRank: 1120,
  compositionType: "phono_semantic",
  resolvedLocale: "en",
  meaningMnemonic: "Sound returning from the hometown valley.",
  readingMnemonic: "Resounds across KYO.",
  etymologyNote: "Phono-semantic compound of 郷 (phonetic) and 音 (semantic).",
  usedInKanjiCount: 2,
  createdAt: "2026-12-13T00:00:00Z",
  updatedAt: "2026-12-13T00:00:00Z",
  meanings: [
    { text: "echo", isPrimary: true, sortOrder: 0 },
    { text: "resound", isPrimary: true, sortOrder: 1 },
    { text: "reverberate", isPrimary: false, sortOrder: 2 },
  ],
  readings: [
    { type: "on", reading: "キョウ", okurigana: "", isPrimary: true, isJoyo: true, sortOrder: 0 },
    { type: "kun", reading: "ひび", okurigana: "く", isPrimary: true, isJoyo: true, sortOrder: 0 },
    {
      type: "nanori",
      reading: "おと",
      okurigana: "",
      isPrimary: false,
      isJoyo: false,
      sortOrder: 0,
    },
  ],
  kangxiRadical: {
    id: "rad_oto",
    character: "音",
    slug: "sound",
    name: "Sound",
    kangxiNumber: 180,
  },
  components: [
    {
      componentId: "k_kyo",
      kind: "kanji",
      character: "郷",
      slug: null,
      displayName: "Hometown",
      role: "phonetic",
      position: "kanmuri",
      sortOrder: 0,
    },
    {
      componentId: "rad_oto",
      kind: "radical",
      character: "音",
      slug: "sound",
      displayName: "Sound",
      role: "semantic",
      position: "ashi",
      sortOrder: 1,
    },
  ],
  derivedRadicals: [],
  tags: [{ key: "style", value: "literary" }],
  strokePaths: [],
  translations: {},
};

const SAMPLE_KANJI_FALLBACK: KanjiDetail = {
  ...SAMPLE_KANJI_HIBIKI,
  id: "k_kurenai",
  character: "紅",
  codepoint: "U+7D05",
  strokeCount: 9,
  jlptLevel: 2,
  joyoGrade: 6,
  frequencyRank: 1450,
  resolvedLocale: "en",
  meaningMnemonic: "",
  readingMnemonic: "",
  etymologyNote: "",
  usedInKanjiCount: 0,
  meanings: [{ text: "crimson", isPrimary: true, sortOrder: 0 }],
  readings: [
    { type: "on", reading: "コウ", okurigana: "", isPrimary: true, isJoyo: true, sortOrder: 0 },
  ],
  components: [],
  derivedRadicals: [],
  tags: [],
};

const SAMPLE_RADICAL_SANZUI: RadicalDetail = {
  id: "rad_sanzui",
  slug: "three-drop-water",
  character: "氵",
  japaneseName: "さんずい",
  kangxiNumber: 85,
  strokeCount: 3,
  canonicalRadicalId: "rad_mizu",
  positions: ["hen"],
  resolvedLocale: "en",
  name: "Water",
  mnemonic: "Three droplets splashing beside a river bank.",
  usedInKanjiCount: 2,
  createdAt: "2026-12-13T00:00:00Z",
  updatedAt: "2026-12-13T00:00:00Z",
  originKanji: {
    id: "k_mizu",
    character: "水",
    strokeCount: 4,
  },
  variants: [],
  tags: [{ key: "element", value: "water" }],
  translations: {},
};

const SAMPLE_RADICAL_CANONICAL: RadicalDetail = {
  id: "rad_mizu",
  slug: "water",
  character: "水",
  japaneseName: "みず",
  kangxiNumber: 85,
  strokeCount: 4,
  canonicalRadicalId: null,
  positions: ["standalone", "ashi"],
  resolvedLocale: "en",
  name: "Water",
  mnemonic: "Flowing river stream.",
  usedInKanjiCount: 1,
  createdAt: "2026-12-13T00:00:00Z",
  updatedAt: "2026-12-13T00:00:00Z",
  variants: [
    {
      id: "rad_sanzui",
      slug: "three-drop-water",
      character: "氵",
      strokeCount: 3,
      japaneseName: "さんずい",
      resolvedLocale: "en",
      name: "Three-drop Water",
      positions: ["hen"],
    },
    {
      id: "rad_shita_mizu",
      slug: "bottom-water",
      character: null,
      strokeCount: 4,
      japaneseName: "したみず",
      resolvedLocale: "en",
      name: "Bottom Water",
      positions: ["ashi"],
    },
  ],
  tags: [],
  translations: {},
};

describe("Lexicon Browser", () => {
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
        matches: query.includes("min-width: 56rem"),
        media: query,
        addEventListener: vi.fn(),
        removeEventListener: vi.fn(),
      })),
    });
  });

  afterEach(() => {
    cleanup();
    vi.useRealTimers();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
    for (const canvas of document.querySelectorAll(".momiji-confetti-canvas")) {
      canvas.remove();
    }
  });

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

  it("renders KanjiDetailPage with unboxed readings, visible Readings heading, bottom Unicode colophon, phonetic link, and used-in preview", async () => {
    const kanjiWithMixedReadings: KanjiDetail = {
      ...SAMPLE_KANJI_HIBIKI,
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
          type: "on",
          reading: "ケイ",
          okurigana: "",
          isPrimary: false,
          isJoyo: false,
          sortOrder: 1,
        },
        {
          type: "kun",
          reading: "ひび",
          okurigana: "く",
          isPrimary: true,
          isJoyo: true,
          sortOrder: 0,
        },
        {
          type: "nanori",
          reading: "おと",
          okurigana: "",
          isPrimary: false,
          isJoyo: false,
          sortOrder: 0,
        },
      ],
    };

    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        if (url.includes("/api/v1/kanji/k_hibiki")) {
          return jsonResponse(kanjiWithMixedReadings);
        }
        if (url.includes("/api/v1/kanji?") && url.includes("componentId=k_hibiki")) {
          return jsonResponse({
            items: [
              {
                id: "k_kyou",
                character: "饗",
                codepoint: "U+9957",
                strokeCount: 22,
                jlptLevel: null,
                joyoGrade: null,
                frequencyRank: null,
                compositionType: null,
                kangxiRadicalId: null,
                resolvedLocale: "en",
                createdAt: "2026-12-13T00:00:00Z",
                updatedAt: "2026-12-13T00:00:00Z",
                meanings: [{ text: "banquet", isPrimary: true, sortOrder: 0 }],
                readings: [],
                tags: [],
              },
            ],
            total: 1,
          });
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    const { container } = await renderLexicon("/lexicon/kanji/k_hibiki");

    expect(await screen.findByRole("heading", { name: "echo, resound" })).toBeInTheDocument();
    expect(screen.getByText("reverberate")).toBeInTheDocument();

    // Codepoint moved out of hero chips into quiet bottom colophon.
    expect(container.querySelector(".monograph-chips-row")).not.toHaveTextContent("U+97FF");
    expect(container.querySelector(".monograph-colophon")).toHaveTextContent("Unicode U+97FF");

    // Readings heading is visible and unboxed readings drop repeating Joyo badge.
    const readingsHeading = screen.getByRole("heading", { name: "Readings" });
    expect(readingsHeading).not.toHaveClass("visually-hidden");
    expect(screen.queryByText("Joyo")).not.toBeInTheDocument();
    expect(screen.getByText("Non-Jōyō")).toHaveClass("reading-non-joyo-tag");

    // Primary indicator dot appears only for >1 reading group, never on single-reading group.
    const kyouKana = screen.getByText("キョウ");
    const keiKana = screen.getByText("ケイ");
    const hibikuKana = screen.getByText("ひび.く");
    expect(kyouKana).toHaveAttribute("data-primary", "true");
    expect(keiKana).not.toHaveAttribute("data-primary");
    expect(kyouKana.closest("li")?.querySelector(".reading-primary-dot")).toBeInTheDocument();
    expect(hibikuKana.closest("li")?.querySelector(".reading-primary-dot")).not.toBeInTheDocument();
    expect(container.querySelector(".kanji-reading-pill-managing")).toBeNull();
    expect(screen.getByText("おと")).toBeInTheDocument();

    // Rikusho composition metadata chip renders matching Rikusho icon.
    const compositionChip = screen.getByText("Phono-Semantic").closest(".chip");
    expect(compositionChip).not.toBeNull();
    expect(compositionChip?.querySelector("svg.icon")).toBeInTheDocument();

    // Phonetic chip & quick filter link.
    expect(screen.getByText("Phonetic")).toBeInTheDocument();
    const phoneticFilterLink = screen.getByRole("link", { name: "Kanji with this phonetic" });
    expect(phoneticFilterLink).toHaveAttribute("href", "/lexicon?kind=kanji&phoneticId=k_kyo");

    // Component position badges include position diagram SVGs.
    const kanmuriBadge = screen.getByText("Top").closest(".badge");
    expect(kanmuriBadge?.querySelector("svg.icon")).toBeInTheDocument();
    const ashiBadge = screen.getByText("Bottom").closest(".badge");
    expect(ashiBadge?.querySelector("svg.icon")).toBeInTheDocument();

    // Used-in preview.
    expect(await screen.findByText("banquet")).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Browse all kanji containing 響" })).toHaveAttribute(
      "href",
      "/lexicon?kind=kanji&componentId=k_hibiki",
    );

    // NO Klee One font toggle.
    expect(screen.queryByText(/Klee One/i)).not.toBeInTheDocument();
    expect(screen.queryByText(/Zen Old Mincho/i)).not.toBeInTheDocument();

    // Stroke Order section stays omitted when strokePaths is empty.
    expect(screen.queryByRole("heading", { name: "Stroke Order" })).not.toBeInTheDocument();
  });

  it("renders StrokeOrderDiagram above Structure & Decomposition when strokePaths are present", async () => {
    const kanjiWithStrokes: KanjiDetail = {
      ...SAMPLE_KANJI_FALLBACK,
      id: "k_ki",
      character: "木",
      codepoint: "U+6728",
      strokeCount: 4,
      strokePaths: [
        "M19.75,38.11L86.5,34.76",
        "M52.5,11.5V89.5",
        "M51.75,38.25L16,77",
        "M55.25,38.25L94.75,74.75",
      ],
    };
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => jsonResponse(kanjiWithStrokes)),
    );

    await renderLexicon("/lexicon/kanji/k_ki");

    const strokeHeading = await screen.findByRole("heading", { name: "Stroke Order" });
    const structureHeading = screen.getByRole("heading", { name: "Structure & Decomposition" });
    expect(
      Boolean(
        strokeHeading.compareDocumentPosition(structureHeading) & Node.DOCUMENT_POSITION_FOLLOWING,
      ),
    ).toBe(true);

    const stepList = screen.getByRole("list", { name: "Step-by-step stroke order for 木" });
    expect(within(stepList).getAllByRole("listitem")).toHaveLength(4);
    expect(
      screen.getByRole("link", { name: "KanjiVG stroke order attribution (CC BY-SA 3.0)" }),
    ).toHaveAttribute("href", "/attributions");
  });

  it("shows localized de->en fallback notice on KanjiDetailPage when German entry is missing", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => jsonResponse(SAMPLE_KANJI_FALLBACK)),
    );

    await renderLexicon("/lexicon/kanji/k_kurenai", "de");

    expect(await screen.findByRole("heading", { name: "crimson" })).toBeInTheDocument();
    expect(
      screen.getByText(
        "Für diesen Eintrag liegt noch keine deutsche Übersetzung vor. Es wird Englisch angezeigt.",
      ),
    ).toBeInTheDocument();
  });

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
          mnemonic: "",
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
          mnemonic: "",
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
    expect(screen.getByText("bottom-water")).toHaveClass("radical-slug-emblem");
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

  it("renders RadicalDetailPage with variants, origin kanji, and related kanji grid", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        if (url.includes("/api/v1/radicals/rad_mizu")) {
          return jsonResponse(SAMPLE_RADICAL_CANONICAL);
        }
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
        if (url.includes("/api/v1/kanji?") && url.includes("radicalId=rad_sanzui")) {
          return jsonResponse({
            items: [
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
                readings: [],
                tags: [],
              },
            ],
            total: 1,
          });
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    // Variant radical with origin kanji + canonical link + related kanji grid + slug colophon.
    const sanzuiRender = await renderLexicon("/lexicon/radicals/rad_sanzui");

    expect(await screen.findByRole("heading", { name: "Water" })).toBeInTheDocument();
    expect(screen.getByText("Kangxi #85")).toBeInTheDocument();
    expect(sanzuiRender.container.querySelector(".monograph-chips-row")).not.toHaveTextContent(
      "three-drop-water",
    );
    expect(sanzuiRender.container.querySelector(".monograph-colophon")).toHaveTextContent(
      "Slug three-drop-water",
    );
    const detailPosBadge = screen.getByText("Left").closest(".badge");
    expect(detailPosBadge?.querySelector("svg.icon")).toBeInTheDocument();
    expect(screen.getByRole("link", { name: /水.*Water/ })).toHaveAttribute(
      "href",
      "/lexicon/radicals/rad_mizu",
    );
    expect(screen.getByRole("link", { name: /水.*4 strokes/ })).toHaveAttribute(
      "href",
      "/lexicon/kanji/k_mizu",
    );
    expect(await screen.findByText("sea")).toBeInTheDocument();
    expect(
      screen.getByRole("link", { name: "Browse all kanji with this radical" }),
    ).toHaveAttribute("href", "/lexicon?kind=kanji&radicalId=rad_sanzui");

    cleanup();

    // Canonical radical showing variants including character === null slug emblem.
    await renderLexicon("/lexicon/radicals/rad_mizu");
    expect(await screen.findByRole("heading", { name: "Variant Forms" })).toBeInTheDocument();
    expect(screen.getByText("Three-drop Water")).toBeInTheDocument();
    expect(screen.getByText("bottom-water")).toHaveClass("radical-slug-emblem");
    expect(screen.getByRole("link", { name: "Back to Radicals" })).toHaveAttribute(
      "href",
      "/lexicon?kind=radical",
    );

    cleanup();

    // Radical without character glyph omits bottom Slug colophon (slug is already hero emblem).
    const noCharRender = await renderLexicon("/lexicon/radicals/rad_shita_mizu");
    expect(await screen.findByRole("heading", { name: "Bottom Water" })).toBeInTheDocument();
    expect(noCharRender.container.querySelector(".monograph-colophon")).toBeNull();
  });

  it("flips ThemedSelect listbox upward when near the viewport bottom", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => jsonResponse({ items: [], total: 0 })),
    );

    await renderLexicon("/lexicon?kind=kanji");
    await screen.findByText("Lexicon not synced yet");

    fireEvent.click(screen.getByText("More filters"));
    const combobox = screen.getByRole("combobox", { name: "Composition" });
    vi.spyOn(combobox, "getBoundingClientRect").mockReturnValue({
      top: 600,
      bottom: 644,
      left: 0,
      right: 200,
      width: 200,
      height: 44,
      x: 0,
      y: 600,
      toJSON: () => ({}),
    });

    fireEvent.click(combobox);
    expect(screen.getByRole("listbox", { name: "Composition" })).toHaveAttribute(
      "data-placement",
      "top",
    );
  });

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
    };
    const singularResponse: LexiconEntryList = {
      items: page1Response.items,
      total: 2,
      kanjiTotal: 1,
      radicalTotal: 1,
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
    expect(within(resultList).getByText("Kanji")).toBeInTheDocument();
    expect(within(resultList).getByText("Radical")).toBeInTheDocument();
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

  it("redirects legacy /lexicon/kanji and /lexicon/radicals URLs while preserving all query params", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => jsonResponse({ items: [], total: 0 })),
    );

    await renderLexicon("/lexicon/kanji?jlpt=N5&q=water");
    await screen.findByRole("heading", { name: "No matching kanji" });
    expect(screen.getByTestId("lexicon-location")).toHaveTextContent(
      "/lexicon?kind=kanji&jlpt=N5&q=water",
    );
    expect(
      within(screen.getByRole("radiogroup", { name: "Scope" })).getByRole("radio", {
        name: "Kanji",
      }),
    ).toBeChecked();

    cleanup();

    await renderLexicon("/lexicon/radicals?minStrokes=3");
    await screen.findByText("Lexicon not synced yet");
    expect(screen.getByTestId("lexicon-location")).toHaveTextContent(
      "/lexicon?kind=radical&minStrokes=3",
    );
    expect(
      within(screen.getByRole("radiogroup", { name: "Scope" })).getByRole("radio", {
        name: "Radicals",
      }),
    ).toBeChecked();
  });

  it("scopes SearchSyntaxHelp filter reference accurately per route (omits meaning: on radicals and includes ja:)", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => jsonResponse({ items: [], total: 0 })),
    );

    // Radicals route: shows ja:, omits meaning:.
    await renderLexicon("/lexicon?kind=radical");
    await screen.findByText("Lexicon not synced yet");
    fireEvent.click(screen.getByRole("button", { name: "Search syntax and romaji help" }));
    expect(screen.getByRole("button", { name: "Insert ja: filter" })).toBeInTheDocument();
    expect(
      screen.queryByRole("button", { name: "Insert meaning: filter" }),
    ).not.toBeInTheDocument();

    cleanup();

    // Kanji route: shows meaning:, omits ja:.
    await renderLexicon("/lexicon?kind=kanji");
    await screen.findByText("Lexicon not synced yet");
    fireEvent.click(screen.getByRole("button", { name: "Search syntax and romaji help" }));
    expect(screen.getByRole("button", { name: "Insert meaning: filter" })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Insert ja: filter" })).not.toBeInTheDocument();

    cleanup();

    // All route: shows both meaning: and ja:.
    await renderLexicon("/lexicon");
    await screen.findByText("Lexicon not synced yet");
    fireEvent.click(screen.getByRole("button", { name: "Search syntax and romaji help" }));
    expect(screen.getByRole("button", { name: "Insert meaning: filter" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Insert ja: filter" })).toBeInTheDocument();
  });

  it("renders horizontal LexiconNoMatchesEmpty and triggers center-origin Momiji burst on decorative fallen-leaves click", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => jsonResponse({ items: [], total: 0 })),
    );

    const { container } = await renderLexicon("/lexicon?kind=kanji&q=zzzzzz");

    expect(await screen.findByRole("heading", { name: "No matching kanji" })).toBeInTheDocument();
    const emptySection = container.querySelector(".lexicon-empty-state--horizontal");
    expect(emptySection).toBeInTheDocument();
    expect(
      emptySection?.querySelector(".lexicon-empty-top .lexicon-empty-copy"),
    ).toBeInTheDocument();
    expect(
      emptySection?.querySelector(".lexicon-empty-actions button.btn-secondary"),
    ).toHaveTextContent("Clear all filters");

    const leaves = container.querySelector(".momiji-fallen-leaves") as HTMLElement | null;
    expect(leaves).not.toBeNull();
    expect(leaves).toHaveAttribute("aria-hidden", "true");
    expect(leaves).not.toHaveAttribute("role");
    expect(leaves).not.toHaveAttribute("tabindex");
    expect(leaves).not.toHaveAttribute("style");
    expect(getComputedStyle(leaves as HTMLElement).cursor).not.toBe("pointer");

    // Clicking when Path2D is absent no-ops safely without throwing or mounting a canvas.
    fireEvent.click(leaves as HTMLElement);
    expect(document.querySelector(".momiji-confetti-canvas")).toBeNull();

    let rafCallback: FrameRequestCallback | null = null;
    let nowMs = 1000;
    vi.spyOn(performance, "now").mockImplementation(() => nowMs);
    vi.stubGlobal(
      "requestAnimationFrame",
      vi.fn((cb: FrameRequestCallback) => {
        rafCallback = cb;
        return 1;
      }),
    );
    vi.stubGlobal("cancelAnimationFrame", vi.fn());
    vi.stubGlobal(
      "Path2D",
      class MockPath2D {
        d: string;
        constructor(d = "") {
          this.d = d;
        }
      },
    );

    const translateCalls: Array<[number, number]> = [];
    const fillSpy = vi.fn();
    vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockImplementation(
      () =>
        ({
          setTransform: vi.fn(),
          clearRect: vi.fn(),
          save: vi.fn(),
          restore: vi.fn(),
          translate: (x: number, y: number) => {
            translateCalls.push([x, y]);
          },
          rotate: vi.fn(),
          scale: vi.fn(),
          fill: fillSpy,
          fillStyle: "",
          globalAlpha: 1,
        }) as unknown as CanvasRenderingContext2D,
    );

    vi.spyOn(leaves as HTMLElement, "getBoundingClientRect").mockReturnValue({
      left: 100,
      top: 200,
      right: 176,
      bottom: 276,
      width: 76,
      height: 76,
      x: 100,
      y: 200,
      toJSON: () => ({}),
    });

    fireEvent.click(leaves as HTMLElement);

    const canvas = document.querySelector(".momiji-confetti-canvas");
    expect(canvas).not.toBeNull();
    expect(canvas).toHaveAttribute("aria-hidden", "true");
    expect(canvas).not.toHaveAttribute("style");
    expect(rafCallback).not.toBeNull();

    // Advance one short frame so particles remain close to the center origin (138, 238).
    nowMs = 1065;
    act(() => {
      rafCallback?.(nowMs);
    });
    expect(fillSpy.mock.calls.length).toBeGreaterThanOrEqual(14);
    expect(fillSpy.mock.calls.length).toBeLessThanOrEqual(18);
    const particleOrigins = translateCalls.filter(([x, y]) => x !== -16 || y !== -16);
    expect(particleOrigins.length).toBe(fillSpy.mock.calls.length);
    for (const [px] of particleOrigins) {
      expect(px).toBeGreaterThan(110);
      expect(px).toBeLessThan(166);
    }

    nowMs = 2400;
    act(() => {
      rafCallback?.(nowMs);
    });
    expect(document.querySelector(".momiji-confetti-canvas")).toBeNull();
  });

  it("keeps the shared LexiconSearchHeader input mounted and preserves typed query when switching All -> Kanji -> Radicals", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => jsonResponse({ items: [], total: 0 })),
    );

    const { container } = await renderLexicon("/lexicon");
    await screen.findByText("Lexicon not synced yet");

    const initialInput = screen.getByLabelText("Search lexicon");
    fireEvent.change(initialInput, { target: { value: "water" } });
    expect(initialInput).toHaveValue("water");

    const scopeGroup = screen.getByRole("radiogroup", { name: "Scope" });

    // Switch All -> Kanji: same input DOM element stays mounted with typed value, unified top bar stays single-column.
    fireEvent.click(within(scopeGroup).getByRole("radio", { name: "Kanji" }));
    const kanjiInput = screen.getByLabelText("Search kanji");
    expect(kanjiInput).toBe(initialInput);
    expect(kanjiInput).toHaveValue("water");
    expect(screen.getByTestId("lexicon-location")).toHaveTextContent("/lexicon?kind=kanji&q=water");
    expect(container.querySelector("aside")).toBeNull();
    expect(container.querySelector(".lexicon-filter-bar")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "JLPT N1" })).toBeInTheDocument();

    // Switch Kanji -> Radicals: same input DOM element stays mounted with typed value, unified top bar stays single-column.
    fireEvent.click(within(scopeGroup).getByRole("radio", { name: "Radicals" }));
    const radicalsInput = screen.getByLabelText("Search radicals");
    expect(radicalsInput).toBe(initialInput);
    expect(radicalsInput).toHaveValue("water");
    expect(screen.getByTestId("lexicon-location")).toHaveTextContent(
      "/lexicon?kind=radical&q=water",
    );
    expect(container.querySelector("aside")).toBeNull();
    expect(container.querySelector(".lexicon-filter-bar")).toBeInTheDocument();
    expect(screen.getByRole("checkbox", { name: "Kangxi 214 only" })).toBeInTheDocument();

    // Clearing all filters inside Radicals resets search input while preserving kind=radical.
    expect(
      await screen.findByRole("heading", { name: "No matching radicals" }),
    ).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Clear all filters" }));
    expect(screen.getByTestId("lexicon-location")).toHaveTextContent("/lexicon?kind=radical");
    expect(radicalsInput).toBe(initialInput);
    expect(radicalsInput).toHaveValue("");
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

  it("renders ?deck= study context on KanjiDetailPage with effective layers, mnemonic peek, and locked readings", async () => {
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

    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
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
        if (url.includes("/api/v1/kanji/k_hibiki")) {
          return jsonResponse(SAMPLE_KANJI_HIBIKI);
        }
        if (url.endsWith("/api/v1/me/overlays/k_hibiki")) {
          return jsonResponse({
            exists: true,
            entryId: "k_hibiki",
            entryKind: "kanji",
            bookmarked: false,
            meaningMnemonic: "My personal echo note",
            readingMnemonic: "",
            note: "",
            synonyms: [],
            tags: [],
            readingSelectionMode: "all_except_hidden",
            readingRules: [],
            customReadings: [],
            meaningSelectionMode: "all_except_hidden",
            meaningRules: [],
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          });
        }
        if (url.endsWith("/api/v1/me/overlay-tags")) {
          return jsonResponse({ items: [] });
        }
        if (url.includes("/api/v1/collections/col_genki/items/k_hibiki/effective")) {
          return jsonResponse({
            applyPersonalOverlays: true,
            courseMeaningMnemonic: "Deck echo mnemonic",
            courseReadingMnemonic: "",
            deckNote: "Introduced in Lesson 4",
            deckOverlay: {
              meaningMnemonic: "Deck echo mnemonic",
              readingMnemonic: "",
              note: "Introduced in Lesson 4",
              synonyms: [],
              readingSelectionMode: "all_except_hidden",
              readingRules: [],
              customReadings: [],
              meaningSelectionMode: "all_except_hidden",
              meaningRules: [],
            },
            effectivePolicy: {
              allowOverlays: true,
              allowReadings: false,
              allowMeanings: true,
              allowMnemonics: true,
            },
            entry: {
              entryId: "k_hibiki",
              kind: "kanji",
              character: "響",
              slug: "",
              displayName: "echo",
              strokeCount: 20,
              jlptLevel: 1,
            },
            hiddenCanonicalMeanings: [],
            hiddenCanonicalReadings: [{ readingType: "kun", reading: "ひび", okurigana: "く" }],
            lockedByDeckTitle: "Genki I",
            lockedCategories: ["readings"],
            meaningMnemonic: "My personal echo note",
            meaningMnemonicSource: "user",
            meanings: [
              { isPrimary: true, locale: "en", meaning: "echo", sortOrder: 0, source: "base" },
            ],
            personalNote: "",
            readingMnemonic: "",
            readingMnemonicSource: "base",
            readings: [
              {
                isJoyo: true,
                isPrimary: true,
                okurigana: "",
                reading: "キョウ",
                readingType: "on",
                sortOrder: 0,
                source: "base",
              },
            ],
          });
        }
        if (url.includes("/api/v1/collections/col_genki")) {
          return jsonResponse({
            id: "col_genki",
            title: "Genki I",
            description: "",
            visibility: "private",
            ownerUserId: "usr_1",
            ownerUsername: "hana",
            ownerDisplayName: "Hana",
            callerRole: "owner",
            isSubscribed: false,
            subscribedCount: 0,
            itemCount: 1,
            childCount: 0,
            parentCollectionId: null,
            position: 0,
            depth: 0,
            rootCollectionId: "col_genki",
            ancestors: [],
            children: [],
            settings: {
              defaultIncludeComponents: "none",
              defaultSkipEarlierItems: true,
              learnerOverlayPolicy: {
                allowOverlays: true,
                allowReadings: false,
                allowMeanings: true,
                allowMnemonics: true,
              },
            },
            effectiveSettings: {
              defaultIncludeComponents: "none",
              defaultSkipEarlierItems: true,
              learnerOverlayPolicy: {
                allowOverlays: true,
                allowReadings: false,
                allowMeanings: true,
                allowMnemonics: true,
              },
            },
            applyPersonalOverlays: true,
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          });
        }
        return jsonResponse({ items: [], total: 0 });
      }),
    );

    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
    const qc = new QueryClient({
      defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
    });

    render(
      <I18nextProvider i18n={i18n}>
        <QueryClientProvider client={qc}>
          <MemoryRouter initialEntries={["/lexicon/kanji/k_hibiki?deck=col_genki"]}>
            <ToastProvider>
              <AuthProvider>
                <Routes>
                  <Route path="/lexicon/kanji/:kanjiId" element={<KanjiDetailPage />} />
                </Routes>
              </AuthProvider>
            </ToastProvider>
          </MemoryRouter>
        </QueryClientProvider>
      </I18nextProvider>,
    );

    expect(
      await screen.findByRole("complementary", { name: 'Studying in "Genki I"' }),
    ).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Back to Genki I" })).toHaveAttribute(
      "href",
      "/decks/col_genki",
    );
    expect(await screen.findAllByText("My personal echo note")).toHaveLength(2);
    expect(screen.getByText("Introduced in Lesson 4")).toBeInTheDocument();

    // Readings are locked by deck policy, so Manage readings button is omitted.
    expect(screen.queryByRole("button", { name: "Manage readings" })).not.toBeInTheDocument();

    // Peek at Deck and Base mnemonics works.
    fireEvent.click(screen.getByRole("button", { name: "Show deck mnemonic" }));
    expect(screen.getByText("Deck echo mnemonic")).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Show base mnemonic" }));
    expect(screen.getByText("Sound returning from the hometown valley.")).toBeInTheDocument();
  });

  it("handles ?deck= allowOverlays=false, allowMnemonics=false, split deckTitle vs lockedByDeckTitle in Customize modal, and RadicalDetailPage ?deck=", async () => {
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

    let effectiveMode: "all_locked" | "mnemonics_locked" | "split_child" = "all_locked";

    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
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
        if (url.includes("/api/v1/kanji/k_hibiki")) {
          return jsonResponse(SAMPLE_KANJI_HIBIKI);
        }
        if (url.includes("/api/v1/radicals/rad_sanzui")) {
          return jsonResponse(SAMPLE_RADICAL_SANZUI);
        }
        if (url.includes("/api/v1/radicals/rad_mizu")) {
          return jsonResponse(SAMPLE_RADICAL_CANONICAL);
        }
        if (url.endsWith("/api/v1/me/overlays/k_hibiki")) {
          return jsonResponse({
            exists: true,
            entryId: "k_hibiki",
            entryKind: "kanji",
            bookmarked: false,
            meaningMnemonic: "My personal echo note",
            readingMnemonic: "",
            note: "",
            synonyms: ["Personal syn"],
            tags: [],
            readingSelectionMode: "all_except_hidden",
            readingRules: [],
            customReadings: [],
            meaningSelectionMode: "all_except_hidden",
            meaningRules: [],
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          });
        }
        if (url.endsWith("/api/v1/me/overlays/rad_sanzui")) {
          return jsonResponse({
            exists: true,
            entryId: "rad_sanzui",
            entryKind: "radical",
            bookmarked: false,
            meaningMnemonic: "Personal droplet note",
            readingMnemonic: "",
            note: "",
            synonyms: [],
            tags: [],
            readingSelectionMode: "all_except_hidden",
            readingRules: [],
            customReadings: [],
            meaningSelectionMode: "all_except_hidden",
            meaningRules: [],
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          });
        }
        if (url.endsWith("/api/v1/me/overlay-tags")) {
          return jsonResponse({ items: [] });
        }
        if (url.includes("/api/v1/collections/col_lesson4/items/k_hibiki/effective")) {
          if (effectiveMode === "all_locked") {
            return jsonResponse({
              applyPersonalOverlays: false,
              courseMeaningMnemonic: "Deck echo mnemonic",
              courseReadingMnemonic: "",
              deckNote: "",
              deckOverlay: null,
              effectivePolicy: {
                allowOverlays: false,
                allowReadings: false,
                allowMeanings: false,
                allowMnemonics: false,
              },
              entry: {
                entryId: "k_hibiki",
                kind: "kanji",
                character: "響",
                slug: "",
                displayName: "echo",
                strokeCount: 20,
                jlptLevel: 1,
              },
              hiddenCanonicalMeanings: [],
              hiddenCanonicalReadings: [],
              lockedByDeckTitle: "Genki I",
              lockedCategories: ["readings", "meanings", "mnemonics"],
              meaningMnemonic: "Deck echo mnemonic",
              meaningMnemonicSource: "collection",
              meanings: [
                { isPrimary: true, locale: "en", meaning: "echo", sortOrder: 0, source: "base" },
              ],
              personalNote: "",
              readingMnemonic: "",
              readingMnemonicSource: "base",
              readings: [
                {
                  isJoyo: true,
                  isPrimary: true,
                  okurigana: "",
                  reading: "キョウ",
                  readingType: "on",
                  sortOrder: 0,
                  source: "base",
                },
              ],
            });
          }
          if (effectiveMode === "mnemonics_locked") {
            return jsonResponse({
              applyPersonalOverlays: true,
              courseMeaningMnemonic: "Deck echo mnemonic",
              courseReadingMnemonic: "",
              deckNote: "",
              deckOverlay: null,
              effectivePolicy: {
                allowOverlays: true,
                allowReadings: true,
                allowMeanings: true,
                allowMnemonics: false,
              },
              entry: {
                entryId: "k_hibiki",
                kind: "kanji",
                character: "響",
                slug: "",
                displayName: "echo",
                strokeCount: 20,
                jlptLevel: 1,
              },
              hiddenCanonicalMeanings: [],
              hiddenCanonicalReadings: [],
              lockedByDeckTitle: "Genki I",
              lockedCategories: ["mnemonics"],
              meaningMnemonic: "Deck echo mnemonic",
              meaningMnemonicSource: "collection",
              meanings: [
                { isPrimary: true, locale: "en", meaning: "echo", sortOrder: 0, source: "base" },
              ],
              personalNote: "",
              readingMnemonic: "",
              readingMnemonicSource: "base",
              readings: [],
            });
          }
          return jsonResponse({
            applyPersonalOverlays: true,
            courseMeaningMnemonic: "Lesson 4 echo cue",
            courseReadingMnemonic: "",
            deckNote: "Lesson 4 note",
            deckOverlay: null,
            effectivePolicy: {
              allowOverlays: true,
              allowReadings: false,
              allowMeanings: true,
              allowMnemonics: true,
            },
            entry: {
              entryId: "k_hibiki",
              kind: "kanji",
              character: "響",
              slug: "",
              displayName: "echo",
              strokeCount: 20,
              jlptLevel: 1,
            },
            hiddenCanonicalMeanings: [],
            hiddenCanonicalReadings: [],
            lockedByDeckTitle: "Genki I",
            lockedCategories: ["readings"],
            meaningMnemonic: "My personal echo note",
            meaningMnemonicSource: "user",
            meanings: [
              { isPrimary: true, locale: "en", meaning: "echo", sortOrder: 0, source: "base" },
            ],
            personalNote: "",
            readingMnemonic: "",
            readingMnemonicSource: "base",
            readings: [
              {
                isJoyo: true,
                isPrimary: true,
                okurigana: "",
                reading: "キョウ",
                readingType: "on",
                sortOrder: 0,
                source: "base",
              },
            ],
          });
        }
        if (url.includes("/api/v1/collections/col_lesson4/items/rad_sanzui/effective")) {
          return jsonResponse({
            applyPersonalOverlays: true,
            courseMeaningMnemonic: "Deck water mnemonic",
            courseReadingMnemonic: "",
            deckNote: "Radical deck note",
            deckOverlay: null,
            effectivePolicy: {
              allowOverlays: true,
              allowReadings: true,
              allowMeanings: false,
              allowMnemonics: true,
            },
            entry: {
              entryId: "rad_sanzui",
              kind: "radical",
              character: "氵",
              slug: "three-drop-water",
              displayName: "Water",
              strokeCount: 3,
              jlptLevel: null,
            },
            hiddenCanonicalMeanings: [],
            hiddenCanonicalReadings: [],
            lockedByDeckTitle: "Genki I",
            lockedCategories: ["meanings"],
            meaningMnemonic: "Personal droplet note",
            meaningMnemonicSource: "user",
            meanings: [
              { isPrimary: true, locale: "en", meaning: "Water", sortOrder: 0, source: "base" },
            ],
            personalNote: "",
            readingMnemonic: "",
            readingMnemonicSource: "base",
            readings: [],
          });
        }
        if (url.includes("/api/v1/collections/col_lesson4")) {
          return jsonResponse({
            id: "col_lesson4",
            title: "Lesson 4",
            description: "",
            visibility: "private",
            owner: { id: "usr_1", username: "hana", displayName: "Hana" },
            myRole: "",
            isSubscribed: false,
            applyPersonalOverlays: true,
            parentId: "col_genki",
            depth: 1,
            position: 0,
            ancestors: [{ id: "col_genki", title: "Genki I", depth: 0 }],
            itemCount: 1,
            totalItemCount: 1,
            childCount: 0,
            totalChildCount: 0,
            earlierCollectionCount: 0,
            subscriberCount: 0,
            children: [],
            settings: {
              defaultIncludeComponents: null,
              defaultSkipEarlierItems: null,
              learnerOverlayPolicy: {
                allowOverlays: null,
                allowReadings: null,
                allowMeanings: null,
                allowMnemonics: null,
              },
            },
            effectiveSettings: {
              defaultIncludeComponents: "none",
              defaultSkipEarlierItems: true,
              learnerOverlayPolicy: {
                allowOverlays: effectiveMode !== "all_locked",
                allowReadings: effectiveMode === "mnemonics_locked",
                allowMeanings: effectiveMode !== "all_locked",
                allowMnemonics: effectiveMode === "split_child",
              },
            },
            permissions: {
              canEdit: true,
              canDelete: true,
              canManageMembers: false,
              canChangeVisibility: false,
              canSubscribe: false,
              canClone: true,
            },
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          });
        }
        return jsonResponse({ items: [], total: 0 });
      }),
    );

    const renderPage = async (path: string) => {
      const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
      const qc = new QueryClient({
        defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
      });
      return render(
        <I18nextProvider i18n={i18n}>
          <QueryClientProvider client={qc}>
            <MemoryRouter initialEntries={[path]}>
              <ToastProvider>
                <AuthProvider>
                  <Routes>
                    <Route path="/lexicon/kanji/:kanjiId" element={<KanjiDetailPage />} />
                    <Route path="/lexicon/radicals/:radicalId" element={<RadicalDetailPage />} />
                  </Routes>
                </AuthProvider>
              </ToastProvider>
            </MemoryRouter>
          </QueryClientProvider>
        </I18nextProvider>,
      );
    };

    // 1. allowOverlays === false hides Customize, Edit, Manage readings, Add synonym and shows locked notices.
    await renderPage("/lexicon/kanji/k_hibiki?deck=col_lesson4");
    expect(
      await screen.findByText('Personal customizations are disabled by "Lesson 4".'),
    ).toBeInTheDocument();
    expect(await screen.findByText("Locked by Genki I")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Customize" })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Edit" })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Manage readings" })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Add synonym" })).not.toBeInTheDocument();

    cleanup();

    // 2. allowMnemonics === false hides inline Edit while keeping Customize modal with locked Mnemonics section.
    effectiveMode = "mnemonics_locked";
    await renderPage("/lexicon/kanji/k_hibiki?deck=col_lesson4");
    await screen.findByRole("complementary", { name: 'Studying in "Lesson 4"' });
    await waitFor(() => {
      expect(screen.queryByRole("button", { name: "Edit" })).not.toBeInTheDocument();
    });
    const customizeBtn = await screen.findByRole("button", { name: "Customize" });
    fireEvent.click(customizeBtn);
    const mnemonicsModal = await screen.findByRole("dialog", {
      name: "Customize echo",
    });
    const mnemonicsSection = within(mnemonicsModal).getByRole("region", {
      name: "Mnemonics & Study Note",
    });
    expect(within(mnemonicsSection).getByText("Locked by Genki I")).toBeInTheDocument();
    expect(within(mnemonicsSection).queryByLabelText("Meaning mnemonic")).not.toBeInTheDocument();

    cleanup();

    // 3. Split deckTitle ("Lesson 4") vs lockedByDeckTitle ("Genki I") in Customize modal + sticky footer.
    effectiveMode = "split_child";
    await renderPage("/lexicon/kanji/k_hibiki?deck=col_lesson4");
    fireEvent.click(await screen.findByRole("button", { name: "Customize" }));
    const splitModal = await screen.findByRole("dialog", { name: "Customize echo" });
    expect(
      within(within(splitModal).getByRole("region", { name: "Readings" })).getByText(
        "Locked by Genki I",
      ),
    ).toBeInTheDocument();
    expect(within(splitModal).getByText("From Lesson 4")).toBeInTheDocument();
    expect(within(splitModal).getByText("Lesson 4 echo cue")).toBeInTheDocument();

    const modalFooter = splitModal.querySelector(".modal-dialog-footer") as HTMLElement;
    expect(modalFooter).toBeInTheDocument();
    expect(modalFooter.closest("form")).toBeInTheDocument();
    expect(within(modalFooter).getByRole("button", { name: "Save" })).toBeInTheDocument();
    expect(within(modalFooter).getByRole("button", { name: "Cancel" })).toBeInTheDocument();

    cleanup();

    // 4. RadicalDetailPage ?deck= renders banner, mnemonic peek, deck note, and locked meanings notice.
    await renderPage("/lexicon/radicals/rad_sanzui?deck=col_lesson4");
    expect(
      await screen.findByRole("complementary", { name: 'Studying in "Lesson 4"' }),
    ).toBeInTheDocument();
    expect(await screen.findByText("Radical deck note")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Add synonym" })).not.toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: "Show deck mnemonic" }));
    expect(screen.getByText("Deck water mnemonic")).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Show base mnemonic" }));
    expect(screen.getByText("Three droplets splashing beside a river bank.")).toBeInTheDocument();
  });
});
