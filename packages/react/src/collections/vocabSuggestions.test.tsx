import { createApiClient } from "@momiji/core/api";
import { collectionKeys, VOCAB_PICKER_PAGE_SIZE } from "@momiji/core/collections";
import {
  QueryClient,
  QueryClientProvider,
  useInfiniteQuery,
  useQuery,
} from "@tanstack/react-query";
import { act, cleanup, renderHook, waitFor } from "@testing-library/react";
import type { ReactNode } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ApiClientProvider } from "../api/ApiClientProvider.js";
import {
  externalKanjiQueryOptions,
  useCollectionItemCompositionMutations,
  useSmartVocabPickerState,
  vocabSuggestionsInfiniteOptions,
} from "./index.js";

function jsonResponse(payload: unknown, status = 200): Response {
  return new Response(JSON.stringify(payload), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

function setup(fetchMock: typeof fetch) {
  const client = createApiClient({ baseUrl: "https://example.test", fetch: fetchMock });
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  const wrapper = ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={queryClient}>
      <ApiClientProvider client={client}>{children}</ApiClientProvider>
    </QueryClientProvider>
  );
  return { client, queryClient, wrapper };
}

describe("@momiji/react/collections composition & smart vocab picker", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("builds vocabSuggestionsInfiniteOptions and externalKanjiQueryOptions with pagination", async () => {
    const requestedUrls: string[] = [];
    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      const url = typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
      requestedUrls.push(url);
      if (url.includes("/vocab-suggestions")) {
        return url.includes("cursor=c2")
          ? jsonResponse({
              items: [{ entryId: "v_2" }],
              readingFacets: [],
              scopeMeta: {
                requestedScope: "deck",
                effectiveScope: "deck",
                deckKanjiCount: 2,
                earlierCollectionCount: 0,
                externalLearnedKanjiCount: 0,
                learnedScopeAvailable: false,
              },
              total: 2,
            })
          : jsonResponse({
              items: [{ entryId: "v_1" }],
              nextCursor: "c2",
              readingFacets: [],
              scopeMeta: {
                requestedScope: "deck",
                effectiveScope: "deck",
                deckKanjiCount: 2,
                earlierCollectionCount: 0,
                externalLearnedKanjiCount: 0,
                learnedScopeAvailable: false,
              },
              total: 2,
            });
      }
      if (url.includes("/external-kanji")) {
        return jsonResponse({ affectedVocabCount: 1, externalKanjiCount: 1, items: [] });
      }
      return jsonResponse({ code: "not_found", message: "Not found" }, 404);
    });
    const { client, wrapper } = setup(fetchMock);

    const suggOpts = vocabSuggestionsInfiniteOptions(client, "col_1", "k_sei", {
      scope: "deck",
      reading: "all",
    });
    expect(suggOpts.queryKey).toEqual(
      collectionKeys.vocabSuggestions("col_1", "k_sei", {
        limit: VOCAB_PICKER_PAGE_SIZE,
        scope: "deck",
        reading: "all",
      }),
    );
    expect(suggOpts.enabled).toBe(true);
    expect(vocabSuggestionsInfiniteOptions(client, "col_1", undefined).enabled).toBe(false);

    const extOpts = externalKanjiQueryOptions(client, "col_1", { locale: "en" });
    expect(extOpts.queryKey).toEqual(collectionKeys.externalKanji("col_1", { locale: "en" }));
    expect(externalKanjiQueryOptions(client, undefined).enabled).toBe(false);

    const { result } = renderHook(() => useInfiniteQuery(suggOpts), { wrapper });
    await waitFor(() => expect(result.current.data?.pages).toHaveLength(1));
    await act(async () => {
      await result.current.fetchNextPage();
    });
    await waitFor(() => expect(result.current.data?.pages).toHaveLength(2));
    expect(requestedUrls[1]).toContain("cursor=c2");

    const ext = renderHook(() => useQuery(extOpts), { wrapper });
    await waitFor(() => expect(ext.result.current.data?.affectedVocabCount).toBe(1));
  });

  it("manages smart vocab picker state and resets filters when switching kanji", () => {
    vi.useFakeTimers();
    try {
      const { result } = renderHook(() => useSmartVocabPickerState({ debounceMs: 100 }));

      expect(result.current.isOpen).toBe(false);
      expect(result.current.scope).toBe("deck");

      act(() => {
        result.current.openPicker("k_sei");
      });
      expect(result.current.isOpen).toBe(true);
      expect(result.current.activeKanjiId).toBe("k_sei");

      act(() => {
        result.current.setReading("セイ");
        result.current.setScope("learned");
        result.current.setIncludeUsuallyKana(true);
        result.current.setWarningVocabId("v_seikatsu");
        result.current.handleSearchChange("生");
      });
      act(() => {
        vi.advanceTimersByTime(100);
      });

      expect(result.current.reading).toBe("セイ");
      expect(result.current.scope).toBe("learned");
      expect(result.current.includeUsuallyKana).toBe(true);
      // Committing a new search clears any stale inline missing-kanji warning.
      expect(result.current.warningVocabId).toBeNull();
      expect(result.current.query).toBe("生");

      act(() => {
        result.current.setWarningVocabId("v_seikatsu");
      });
      expect(result.current.warningVocabId).toBe("v_seikatsu");

      // Re-opening same kanji preserves active filters (e.g. across resize).
      act(() => {
        result.current.openPicker("k_sei");
      });
      expect(result.current.reading).toBe("セイ");
      expect(result.current.scope).toBe("learned");
      expect(result.current.warningVocabId).toBe("v_seikatsu");

      // Switching kanji resets all filters cleanly.
      act(() => {
        result.current.openPicker("k_kou");
      });
      expect(result.current.activeKanjiId).toBe("k_kou");
      expect(result.current.reading).toBe("all");
      expect(result.current.scope).toBe("deck");
      expect(result.current.includeUsuallyKana).toBe(false);
      expect(result.current.warningVocabId).toBeNull();
      expect(result.current.query).toBeUndefined();
      expect(result.current.inputValue).toBe("");

      act(() => {
        result.current.widenScopeToAll();
      });
      expect(result.current.scope).toBe("all");

      act(() => {
        result.current.closePicker();
      });
      expect(result.current.isOpen).toBe(false);
    } finally {
      vi.useRealTimers();
    }
  });

  it("serializes rapid patchKanjiReadings calls and invalidates deck composition caches", async () => {
    const events: string[] = [];
    let releaseFirst: (() => void) | undefined;

    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
      const method = init?.method ?? (input instanceof Request ? input.method : "GET");
      const rawBody =
        typeof init?.body === "string"
          ? init.body
          : input instanceof Request
            ? await input.clone().text()
            : "";

      if (method === "PATCH" && url.includes("/items/k_sei/overlay")) {
        const parsed = JSON.parse(rawBody) as { readingRules: unknown[] };
        events.push(`start:${parsed.readingRules.length}`);
        if (parsed.readingRules.length === 1) {
          await new Promise<void>((resolve) => {
            releaseFirst = resolve;
          });
        }
        events.push(`end:${parsed.readingRules.length}`);
        return jsonResponse({
          readingSelectionMode: "selected_only",
          readingRules: parsed.readingRules,
          customReadings: [],
          note: null,
          translations: {},
          updatedAt: "2026-12-21T00:00:00Z",
        });
      }

      if (method === "PATCH" && url.includes("/items/v_gakkou")) {
        return jsonResponse({ entry: { id: "v_gakkou" }, parentEntryId: "k_kou" });
      }

      if (method === "POST" && url.includes("/items")) {
        const parsed = JSON.parse(rawBody) as { entries: unknown[] };
        events.push(`add:${parsed.entries.length}`);
        return jsonResponse({
          added: [],
          skippedAlreadyPresent: [],
          skippedCoveredByEarlierItems: [],
          totalItems: 3,
        });
      }

      return jsonResponse({ code: "not_found", message: "Not found" }, 404);
    });

    const { queryClient, wrapper } = setup(fetchMock);
    const invalidateSpy = vi.spyOn(queryClient, "invalidateQueries");

    const { result } = renderHook(() => useCollectionItemCompositionMutations("col_1", "en"), {
      wrapper,
    });

    let p1: Promise<unknown> | undefined;
    let p2: Promise<unknown> | undefined;
    act(() => {
      p1 = result.current.patchKanjiReadings.mutateAsync({
        entryId: "k_sei",
        patch: {
          readingSelectionMode: "selected_only",
          readingRules: [{ readingType: "on", reading: "セイ", okurigana: "" }],
        },
      });
      p2 = result.current.patchKanjiReadings.mutateAsync({
        entryId: "k_sei",
        patch: {
          readingSelectionMode: "selected_only",
          readingRules: [
            { readingType: "on", reading: "セイ", okurigana: "" },
            { readingType: "on", reading: "ショウ", okurigana: "" },
          ],
        },
      });
    });

    await waitFor(() => expect(events).toEqual(["start:1"]));
    // Second request must wait for the first to finish.
    releaseFirst?.();
    await act(async () => {
      await Promise.all([p1, p2]);
    });
    expect(events).toEqual(["start:1", "end:1", "start:2", "end:2"]);

    await act(async () => {
      await result.current.addVocabToKanji.mutateAsync({
        vocabEntryId: "v_seikatsu",
        parentKanjiId: "k_sei",
        missingKanjiIds: ["k_katsu"],
      });
    });
    expect(events).toContain("add:2");

    await act(async () => {
      await result.current.attachItem.mutateAsync({ entryId: "v_gakkou", parentEntryId: "k_kou" });
      await result.current.detachItem.mutateAsync("v_gakkou");
    });

    const invalidatedKeys = invalidateSpy.mock.calls.map((call) => call[0]?.queryKey);
    expect(invalidatedKeys).toContainEqual(collectionKeys.vocabSuggestionsPrefix("col_1"));
    expect(invalidatedKeys).toContainEqual(collectionKeys.externalKanjiPrefix("col_1"));
    expect(invalidatedKeys).toContainEqual(collectionKeys.items("col_1"));
    expect(invalidatedKeys).toContainEqual(collectionKeys.detail("col_1"));
    expect(invalidatedKeys).toContainEqual(collectionKeys.effectiveItems("col_1"));
    expect(invalidatedKeys).toContainEqual(collectionKeys.presencePrefix("col_1"));
  });
});
