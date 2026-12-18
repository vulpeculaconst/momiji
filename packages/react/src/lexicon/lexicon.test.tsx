import { ApiError, createApiClient } from "@momiji/core/api";
import { createI18nInstance } from "@momiji/core/i18n";
import { LEXICON_VIEW_MODE_STORAGE_KEY, lexiconKeys } from "@momiji/core/lexicon";
import type { KeyValueStorage } from "@momiji/core/storage";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, cleanup, renderHook, waitFor } from "@testing-library/react";
import type { ReactNode } from "react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ApiClientProvider } from "../api/ApiClientProvider.js";
import {
  attributionsQueryOptions,
  homeLedgerQueryOptions,
  kanjiDetailQueryOptions,
  radicalDetailQueryOptions,
  spotlightEntriesInfiniteOptions,
  useAttributionsQuery,
  useHomeLedgerQuery,
  useKanjiDetailQuery,
  useKanjiListQuery,
  useKanjiUsedInPreviewQuery,
  useLexiconEntriesQuery,
  useLexiconErrorMessage,
  useLexiconViewMode,
  usePositionLabel,
  useRadicalCanonicalQuery,
  useRadicalDetailQuery,
  useRadicalListQuery,
  useRadicalUsedInQuery,
  useResolvedCrossFilterLabel,
  useSpotlightEntriesQuery,
} from "./index.js";

function jsonResponse(payload: unknown, status = 200): Response {
  return new Response(JSON.stringify(payload), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

function createMemoryStorage(initial: Record<string, string> = {}): KeyValueStorage {
  const store = new Map<string, string>(Object.entries(initial));
  return {
    getItem: async (key) => store.get(key) ?? null,
    setItem: async (key, value) => {
      store.set(key, value);
    },
    removeItem: async (key) => {
      store.delete(key);
    },
    clear: async () => {
      store.clear();
    },
  };
}

describe("@momiji/react/lexicon", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("reads and persists lexicon view mode through injected KeyValueStorage", async () => {
    const storage = createMemoryStorage({
      [LEXICON_VIEW_MODE_STORAGE_KEY]: "grid",
    });

    const { result } = renderHook(() => useLexiconViewMode(storage), {
      wrapper: ({ children }: { children: ReactNode }) => <>{children}</>,
    });

    await waitFor(() => {
      expect(result.current[0]).toBe("grid");
    });

    act(() => {
      result.current[1]("rows");
    });
    expect(result.current[0]).toBe("rows");
    expect(await storage.getItem(LEXICON_VIEW_MODE_STORAGE_KEY)).toBe("rows");

    // Invalid stored values fall back cleanly to rows.
    const invalidStorage = createMemoryStorage({
      [LEXICON_VIEW_MODE_STORAGE_KEY]: "bogus",
    });
    const invalidHook = renderHook(() => useLexiconViewMode(invalidStorage));
    await waitFor(async () => {
      expect(await invalidStorage.getItem(LEXICON_VIEW_MODE_STORAGE_KEY)).toBe("bogus");
    });
    expect(invalidHook.result.current[0]).toBe("rows");
  });

  it("translates lexicon errors and position labels via i18next", async () => {
    const i18n = await createI18nInstance({
      lng: "en",
      plugins: [initReactI18next],
    });
    const wrapper = ({ children }: { children: ReactNode }) => (
      <I18nextProvider i18n={i18n}>{children}</I18nextProvider>
    );

    const validationErr = new ApiError({
      status: 422,
      code: "validation.failed",
      message: "Validation failed",
      issues: [{ field: "minStrokes", code: "lexicon.stroke_range.invalid" }],
    });

    const errHook = renderHook(() => useLexiconErrorMessage(validationErr), { wrapper });
    expect(errHook.result.current).toBe("Minimum strokes cannot exceed maximum strokes.");

    const serverErrHook = renderHook(
      () =>
        useLexiconErrorMessage(
          new ApiError({ status: 500, code: "internal_error", message: "Oops" }),
        ),
      { wrapper },
    );
    expect(serverErrHook.result.current).toBe("Server error. Please try again.");

    const posHook = renderHook(() => usePositionLabel(), { wrapper });
    expect(posHook.result.current("hen")).toBe("Left");
    expect(posHook.result.current("custom_pos")).toBe("custom_pos");
  });

  it("builds lexicon, attributions, home ledger, and spotlight queryOptions and hooks", async () => {
    const requestedUrls: string[] = [];
    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      const url = typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
      requestedUrls.push(url);

      if (url.endsWith("/api/v1/lexicon/attributions")) {
        return jsonResponse({
          total: 1,
          items: [{ key: "kanjidic2", name: "KANJIDIC2", active: true }],
        });
      }
      if (url.includes("/api/v1/lexicon/entries")) {
        return jsonResponse({ items: [], total: 0, kanjiTotal: 0, radicalTotal: 0 });
      }
      if (url.includes("/api/v1/kanji/k_hibiki")) {
        return jsonResponse({ id: "k_hibiki", character: "響" });
      }
      if (url.includes("/api/v1/kanji/rad_sanzui")) {
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }
      if (url.includes("/api/v1/kanji")) {
        return jsonResponse({ items: [], total: 2136 });
      }
      if (url.includes("/api/v1/radicals/rad_sanzui")) {
        return jsonResponse({ id: "rad_sanzui", character: "氵", name: "Water" });
      }
      if (url.includes("/api/v1/radicals/rad_mizu")) {
        return jsonResponse({ id: "rad_mizu", character: "水", name: "Water" });
      }
      if (url.includes("/api/v1/radicals")) {
        return jsonResponse({ items: [], total: 214 });
      }
      return jsonResponse({ code: "not_found", message: "Not found" }, 404);
    });

    const client = createApiClient({ baseUrl: "https://example.test", fetch: fetchMock });
    const qc = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    });

    expect(kanjiDetailQueryOptions(client, "k_hibiki", "en").queryKey).toEqual(
      lexiconKeys.kanjiDetail("k_hibiki", "en"),
    );
    expect(radicalDetailQueryOptions(client, "rad_sanzui", "en").queryKey).toEqual(
      lexiconKeys.radicalDetail("rad_sanzui", "en"),
    );
    expect(attributionsQueryOptions(client).queryKey).toEqual(lexiconKeys.attributions());
    expect(homeLedgerQueryOptions(client, "kanji").queryKey).toEqual(
      lexiconKeys.homeLedger("kanji"),
    );
    expect(spotlightEntriesInfiniteOptions(client, "en", "water", true).queryKey).toEqual(
      lexiconKeys.spotlightEntries("en", "water", 8),
    );
    expect(spotlightEntriesInfiniteOptions(client, "en", "", true).queryKey).toEqual(
      lexiconKeys.spotlightEntries("en", "", 6),
    );

    const wrapper = ({ children }: { children: ReactNode }) => (
      <QueryClientProvider client={qc}>
        <ApiClientProvider client={client}>{children}</ApiClientProvider>
      </QueryClientProvider>
    );

    const kanjiDetail = renderHook(() => useKanjiDetailQuery("k_hibiki", "en"), { wrapper });
    const kanjiUsedIn = renderHook(() => useKanjiUsedInPreviewQuery("k_hibiki", "en", true), {
      wrapper,
    });
    const kanjiList = renderHook(() => useKanjiListQuery({ jlpt: [5] }, "en"), { wrapper });
    const radicalDetail = renderHook(() => useRadicalDetailQuery("rad_sanzui", "en"), { wrapper });
    const radicalCanonical = renderHook(() => useRadicalCanonicalQuery("rad_mizu", "en"), {
      wrapper,
    });
    const radicalUsedIn = renderHook(() => useRadicalUsedInQuery("rad_sanzui", "en", true), {
      wrapper,
    });
    const radicalList = renderHook(() => useRadicalListQuery({ kangxiOnly: true }, "en"), {
      wrapper,
    });
    const entriesList = renderHook(() => useLexiconEntriesQuery({ q: "water" }, "en"), { wrapper });
    const spotlightList = renderHook(() => useSpotlightEntriesQuery("en", "water", true), {
      wrapper,
    });
    const attributions = renderHook(() => useAttributionsQuery(), { wrapper });
    const homeKanji = renderHook(() => useHomeLedgerQuery("kanji"), { wrapper });
    const homeRadicals = renderHook(() => useHomeLedgerQuery("radicals"), { wrapper });
    const crossRadical = renderHook(
      () => useResolvedCrossFilterLabel("radical", "rad_sanzui", "en"),
      { wrapper },
    );
    const crossComponentFallback = renderHook(
      () => useResolvedCrossFilterLabel("component", "rad_sanzui", "en"),
      { wrapper },
    );
    const crossEmpty = renderHook(() => useResolvedCrossFilterLabel("radical", undefined, "en"), {
      wrapper,
    });

    await waitFor(() => {
      expect(kanjiDetail.result.current.data?.character).toBe("響");
      expect(kanjiUsedIn.result.current.isSuccess).toBe(true);
      expect(kanjiList.result.current.isSuccess).toBe(true);
      expect(radicalDetail.result.current.data?.name).toBe("Water");
      expect(radicalCanonical.result.current.data?.character).toBe("水");
      expect(radicalUsedIn.result.current.isSuccess).toBe(true);
      expect(radicalList.result.current.isSuccess).toBe(true);
      expect(entriesList.result.current.isSuccess).toBe(true);
      expect(spotlightList.result.current.isSuccess).toBe(true);
      expect(attributions.result.current.data?.total).toBe(1);
      expect(homeKanji.result.current.data?.total).toBe(2136);
      expect(homeRadicals.result.current.data?.total).toBe(214);
      expect(crossRadical.result.current).toBe("氵 (Water)");
      expect(crossComponentFallback.result.current).toBe("氵 (Water)");
    });
    expect(crossEmpty.result.current).toBeUndefined();
    expect(
      requestedUrls.some((u) => u.includes("/api/v1/lexicon/entries") && u.includes("limit=8")),
    ).toBe(true);
  });
});
