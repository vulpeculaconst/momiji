import { createApiClient } from "@momiji/core/api";
import { collectionKeys } from "@momiji/core/collections";
import { srsKeys } from "@momiji/core/srs";
import { studyKeys } from "@momiji/core/study";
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
  collectionDetailQueryOptions,
  collectionEffectiveItemQueryOptions,
  collectionItemsInfiniteOptions,
  collectionListInfiniteOptions,
  editableDeckTreeQueryOptions,
  quickAddDecksQueryOptions,
  quickAddEntriesQueryOptions,
  useDeckStudyContext,
  useDeleteCollection,
  useEditableDeckTree,
  useToggleCollectionSubscription,
} from "./index.js";

function jsonResponse(payload: unknown, status = 200): Response {
  return new Response(JSON.stringify(payload), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

const SETTINGS = {
  defaultIncludeComponents: "none",
  defaultSkipEarlierItems: false,
  learnerOverlayPolicy: {
    allowOverlays: true,
    allowReadings: true,
    allowMeanings: true,
    allowMnemonics: true,
  },
};

function requestInfo(input: RequestInfo | URL, init?: RequestInit) {
  const url = typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
  const method = init?.method ?? (input instanceof Request ? input.method : "GET");
  return { url, method };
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

describe("@momiji/react/collections", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("builds collection queryOptions keyed by the core collectionKeys factory", () => {
    const client = createApiClient({ baseUrl: "https://example.test", fetch: vi.fn() });

    const detail = collectionDetailQueryOptions(client, "col_1", "de");
    expect(detail.queryKey).toEqual(collectionKeys.detail("col_1", "de"));
    expect(detail.enabled).toBe(true);
    expect(collectionDetailQueryOptions(client, undefined, "en").enabled).toBe(false);
    expect(collectionDetailQueryOptions(client, "col_1", "en", false).enabled).toBe(false);

    const items = collectionItemsInfiniteOptions(client, "col_1", { locale: "en", limit: 50 });
    expect(items.queryKey).toEqual(collectionKeys.itemList("col_1", { locale: "en", limit: 50 }));
    expect(items.enabled).toBe(true);
    expect(collectionItemsInfiniteOptions(client, undefined, {}).enabled).toBe(false);

    const effective = collectionEffectiveItemQueryOptions(client, "col_1", "k_1", "en");
    expect(effective.queryKey).toEqual(collectionKeys.effectiveItem("col_1", "k_1", "en"));
    expect(effective.enabled).toBe(true);
    expect(collectionEffectiveItemQueryOptions(client, "col_1", undefined, "en").enabled).toBe(
      false,
    );

    expect(editableDeckTreeQueryOptions(client, true, "k_1").queryKey).toEqual(
      collectionKeys.editableTree("k_1"),
    );
    expect(editableDeckTreeQueryOptions(client, true).queryKey).toEqual(
      collectionKeys.editableTree(),
    );
  });

  it("keys the hub listing by normalized list params and forwards the cursor", async () => {
    const requestedUrls: string[] = [];
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const { url } = requestInfo(input, init);
      requestedUrls.push(url);
      return url.includes("cursor=n2")
        ? jsonResponse({ total: 2, items: [{ id: "b" }] })
        : jsonResponse({ total: 2, nextCursor: "n2", items: [{ id: "a" }] });
    });
    const { client, wrapper } = setup(fetchMock);

    expect(collectionListInfiniteOptions(client, { scope: "mine", q: " kanji " }).queryKey).toEqual(
      collectionKeys.list({ scope: "mine", q: "kanji", limit: 24 }),
    );

    const { result } = renderHook(
      () => useInfiniteQuery(collectionListInfiniteOptions(client, { scope: "shared" }, 10)),
      { wrapper },
    );
    await waitFor(() => expect(result.current.data?.pages).toHaveLength(1));
    await act(async () => {
      await result.current.fetchNextPage();
    });
    await waitFor(() => expect(result.current.data?.pages).toHaveLength(2));
    expect(requestedUrls[0]).toContain("scope=shared");
    expect(requestedUrls[0]).toContain("limit=10");
    expect(requestedUrls[1]).toContain("cursor=n2");
  });

  it("runs QuickAdd entry searches: multi-kanji paste fan-out, single-char ranking, scoped kinds", async () => {
    const requestedUrls: string[] = [];
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const { url } = requestInfo(input, init);
      requestedUrls.push(url);
      const q = new URL(url).searchParams.get("q");
      if (url.includes("/api/v1/lexicon/entries")) {
        if (q === "水") {
          return jsonResponse({
            total: 3,
            items: [
              { id: "k_other", kind: "kanji", character: "氷" },
              { id: "rad_water", kind: "radical", character: "水" },
              { id: "k_water", kind: "kanji", character: "水" },
            ],
          });
        }
        if (q === "海" || q === "山") {
          return jsonResponse({ total: 1, items: [{ id: `k_${q}`, kind: "kanji", character: q }] });
        }
        return jsonResponse({ total: 1, items: [{ id: "k_dup", kind: "kanji", character: q }] });
      }
      if (url.includes("/api/v1/collections?")) {
        return jsonResponse({ items: [{ id: "deck_x", title: "Deck X" }] });
      }
      return jsonResponse({ code: "not_found", message: "Not found" }, 404);
    });
    const { client, wrapper } = setup(fetchMock);

    expect(quickAddEntriesQueryOptions(client, "en", "all", "水").queryKey).toEqual(
      collectionKeys.quickAddEntries("en", "all", "水"),
    );
    expect(quickAddDecksQueryOptions(client, "col_1", "N5").queryKey).toEqual(
      collectionKeys.quickAddDecks("col_1", "N5"),
    );

    const single = renderHook(
      () => useQuery(quickAddEntriesQueryOptions(client, "en", "all", "水")),
      { wrapper },
    );
    await waitFor(() => expect(single.result.current.isSuccess).toBe(true));
    expect(single.result.current.data?.map((e) => e.id)).toEqual([
      "k_water",
      "rad_water",
      "k_other",
    ]);

    const multi = renderHook(
      () => useQuery(quickAddEntriesQueryOptions(client, "en", "kanji", "海山海")),
      { wrapper },
    );
    await waitFor(() => expect(multi.result.current.isSuccess).toBe(true));
    expect(multi.result.current.data?.map((e) => e.id)).toEqual(["k_海", "k_山"]);
    const multiUrls = requestedUrls.filter((u) => u.includes("limit=1"));
    expect(multiUrls).toHaveLength(2);
    expect(multiUrls.every((u) => u.includes("kind=kanji"))).toBe(true);

    const radicalScoped = renderHook(
      () => useQuery(quickAddEntriesQueryOptions(client, "en", "radical", "海山")),
      { wrapper },
    );
    await waitFor(() => expect(radicalScoped.result.current.isSuccess).toBe(true));
    const radicalUrl = requestedUrls.at(-1) ?? "";
    expect(radicalUrl).toContain("kind=radical");
    expect(radicalUrl).toContain("limit=8");

    const disabled = renderHook(
      () => useQuery(quickAddEntriesQueryOptions(client, "en", "all", "x", false)),
      { wrapper },
    );
    expect(disabled.result.current.fetchStatus).toBe("idle");

    const decks = renderHook(() => useQuery(quickAddDecksQueryOptions(client, "col_1", "N5")), {
      wrapper,
    });
    await waitFor(() => expect(decks.result.current.data?.[0]?.id).toBe("deck_x"));
    const deckUrl = requestedUrls.find((u) => u.includes("/api/v1/collections?")) ?? "";
    expect(deckUrl).toContain("excludeSubtreeOf=col_1");
    expect(deckUrl).toContain("limit=6");
  });

  it("paginates collection items by forwarding the next cursor", async () => {
    const requestedUrls: string[] = [];
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const { url } = requestInfo(input, init);
      requestedUrls.push(url);
      if (url.includes("/api/v1/collections/col_1/items")) {
        return url.includes("cursor=c2")
          ? jsonResponse({ total: 2, items: [{ position: 1 }] })
          : jsonResponse({ total: 2, nextCursor: "c2", items: [{ position: 0 }] });
      }
      return jsonResponse({ code: "not_found", message: "Not found" }, 404);
    });
    const { client, wrapper } = setup(fetchMock);

    const { result } = renderHook(
      () => useInfiniteQuery(collectionItemsInfiniteOptions(client, "col_1", { locale: "en" })),
      { wrapper },
    );
    await waitFor(() => expect(result.current.data?.pages).toHaveLength(1));
    expect(result.current.hasNextPage).toBe(true);

    await act(async () => {
      await result.current.fetchNextPage();
    });
    await waitFor(() => expect(result.current.data?.pages).toHaveLength(2));
    expect(result.current.hasNextPage).toBe(false);
    expect(requestedUrls.some((u) => u.includes("cursor=c2"))).toBe(true);
  });

  it("flattens the editable deck tree depth-first and keeps a stable empty fallback", async () => {
    const requestedUrls: string[] = [];
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const { url } = requestInfo(input, init);
      requestedUrls.push(url);
      if (url.includes("/api/v1/collections?")) {
        return jsonResponse({
          items: [
            {
              id: "root_a",
              title: "Root A",
              itemCount: 3,
              childCount: 1,
              containsEntry: true,
              effectiveSettings: SETTINGS,
            },
            {
              id: "root_b",
              title: "Root B",
              itemCount: 0,
              childCount: 0,
              effectiveSettings: SETTINGS,
            },
          ],
        });
      }
      if (url.endsWith("/api/v1/collections/root_a")) {
        return jsonResponse({
          id: "root_a",
          depth: 0,
          children: [
            {
              id: "child_a1",
              title: "Child A1",
              itemCount: 1,
              totalItemCount: 2,
              childCount: 1,
              effectiveSettings: SETTINGS,
            },
          ],
        });
      }
      if (url.endsWith("/api/v1/collections/child_a1")) {
        return jsonResponse({
          id: "child_a1",
          depth: 1,
          children: [
            {
              id: "grand_a1",
              title: "Grand A1",
              itemCount: 1,
              totalItemCount: 1,
              childCount: 0,
              effectiveSettings: SETTINGS,
            },
          ],
        });
      }
      return jsonResponse({ code: "not_found", message: "Not found" }, 404);
    });
    const { wrapper } = setup(fetchMock);

    const disabled = renderHook(() => useEditableDeckTree(false), { wrapper });
    const firstNodes = disabled.result.current.nodes;
    disabled.rerender();
    expect(disabled.result.current.nodes).toEqual([]);
    expect(disabled.result.current.nodes).toBe(firstNodes);
    expect(disabled.result.current.fetchStatus).toBe("idle");

    const { result } = renderHook(() => useEditableDeckTree(true, "k_umi"), { wrapper });
    await waitFor(() => expect(result.current.isSuccess).toBe(true));

    const listUrl = requestedUrls.find((u) => u.includes("/api/v1/collections?"));
    expect(listUrl).toContain("editableOnly=true");
    expect(listUrl).toContain("containsEntryId=k_umi");
    expect(listUrl).toContain("limit=50");
    expect(requestedUrls.some((u) => u.endsWith("/api/v1/collections/root_b"))).toBe(false);

    expect(
      result.current.nodes.map(({ id, depth, parentId, containsEntry, totalItemCount }) => ({
        id,
        depth,
        parentId,
        containsEntry,
        totalItemCount,
      })),
    ).toEqual([
      { id: "root_a", depth: 0, parentId: null, containsEntry: true, totalItemCount: 3 },
      { id: "child_a1", depth: 1, parentId: "root_a", containsEntry: false, totalItemCount: 2 },
      { id: "grand_a1", depth: 2, parentId: "child_a1", containsEntry: false, totalItemCount: 1 },
      { id: "root_b", depth: 0, parentId: null, containsEntry: false, totalItemCount: 0 },
    ]);
  });

  it("loads deck study context only when enabled and both ids are present", async () => {
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const { url } = requestInfo(input, init);
      if (url.includes("/api/v1/collections/deck_1/items/k_1/effective")) {
        return jsonResponse({ lockedCategories: ["readings"], deckNote: "Deck note" });
      }
      if (url.includes("/api/v1/collections/deck_1")) {
        return jsonResponse({ id: "deck_1", title: "Deck One" });
      }
      return jsonResponse({ code: "not_found", message: "Not found" }, 404);
    });
    const { wrapper } = setup(fetchMock);

    const disabled = renderHook(() => useDeckStudyContext("deck_1", "k_1", false, "en"), {
      wrapper,
    });
    expect(disabled.result.current.deckQuery.fetchStatus).toBe("idle");
    expect(disabled.result.current.effectiveQuery.fetchStatus).toBe("idle");

    const noEntry = renderHook(() => useDeckStudyContext("deck_1", undefined, true, "en"), {
      wrapper,
    });
    expect(noEntry.result.current.effectiveQuery.fetchStatus).toBe("idle");

    const { result } = renderHook(() => useDeckStudyContext("deck_1", "k_1", true, "en"), {
      wrapper,
    });
    await waitFor(() => {
      expect(result.current.deckQuery.data?.title).toBe("Deck One");
      expect(result.current.effectiveQuery.data?.deckNote).toBe("Deck note");
    });
    expect(fetchMock.mock.calls.every(([input]) => !String(input).includes("/undefined"))).toBe(
      true,
    );
  });

  it("deletes a nested collection, invalidates list + parent caches, and notifies the shell", async () => {
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const { url, method } = requestInfo(input, init);
      if (url.endsWith("/api/v1/collections/child_1") && method === "DELETE") {
        return new Response(null, { status: 204 });
      }
      return jsonResponse({ code: "not_found", message: "Not found" }, 404);
    });
    const { queryClient, wrapper } = setup(fetchMock);
    const invalidateSpy = vi.spyOn(queryClient, "invalidateQueries");
    const removeSpy = vi.spyOn(queryClient, "removeQueries");
    const onDeleted = vi.fn();
    const collection = { id: "child_1", title: "Child", parentId: "parent_1" };

    const { result } = renderHook(() => useDeleteCollection(collection, { onDeleted }), {
      wrapper,
    });
    expect(result.current.open).toBe(false);

    act(() => result.current.openConfirm());
    expect(result.current.open).toBe(true);
    act(() => result.current.closeConfirm());
    expect(result.current.open).toBe(false);

    act(() => result.current.openConfirm());
    act(() => result.current.confirmDelete());

    await waitFor(() => expect(onDeleted).toHaveBeenCalledWith(collection));
    expect(result.current.open).toBe(false);
    expect(removeSpy).toHaveBeenCalledWith({
      queryKey: collectionKeys.detail("child_1"),
      exact: true,
    });
    expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: collectionKeys.lists() });
    expect(invalidateSpy).toHaveBeenCalledWith({
      queryKey: collectionKeys.detail("parent_1"),
    });
    expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: srsKeys.enrollments() });
    expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: srsKeys.cardsRoot() });
    expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: srsKeys.summary() });
    expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: srsKeys.deckSummaries() });
    expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: srsKeys.lessonCandidatesRoot() });
    expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: srsKeys.lessonSessionLists() });
    expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: srsKeys.reviewQueues() });
    expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: studyKeys.lists() });
  });

  it("supports dynamic targets in useDeleteCollection via openConfirmFor(target)", async () => {
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const { url, method } = requestInfo(input, init);
      if (url.endsWith("/api/v1/collections/root_b") && method === "DELETE") {
        return new Response(null, { status: 204 });
      }
      return jsonResponse({ code: "not_found", message: "Not found" }, 404);
    });
    const { queryClient, wrapper } = setup(fetchMock);
    const invalidateSpy = vi.spyOn(queryClient, "invalidateQueries");
    const onDeleted = vi.fn();
    const targetB = { id: "root_b", title: "Deck B", parentId: null };

    const { result } = renderHook(() => useDeleteCollection(undefined, { onDeleted }), {
      wrapper,
    });
    expect(result.current.open).toBe(false);
    expect(result.current.target).toBeUndefined();

    act(() => result.current.openConfirmFor(targetB));
    expect(result.current.open).toBe(true);
    expect(result.current.target).toEqual(targetB);

    act(() => result.current.confirmDelete());
    await waitFor(() => expect(onDeleted).toHaveBeenCalledWith(targetB));
    expect(result.current.open).toBe(false);
    // Retains target after closing so ModalDialog can remain mounted for focus restoration.
    expect(result.current.target).toEqual(targetB);
    expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: collectionKeys.lists() });
    expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: srsKeys.enrollments() });
  });

  it("subscribes and unsubscribes via useToggleCollectionSubscription and invalidates detail + list caches", async () => {
    const calls: string[] = [];
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const { url, method } = requestInfo(input, init);
      calls.push(`${method} ${url}`);
      if (url.endsWith("/api/v1/collections/col_sub/subscription") && method === "PUT") {
        return jsonResponse({ collectionId: "col_sub", subscribedAt: "2027-01-01T00:00:00Z" });
      }
      if (url.endsWith("/api/v1/collections/col_sub/subscription") && method === "DELETE") {
        return new Response(null, { status: 204 });
      }
      return jsonResponse({ code: "not_found", message: "Not found" }, 404);
    });
    const { queryClient, wrapper } = setup(fetchMock);
    const invalidateSpy = vi.spyOn(queryClient, "invalidateQueries");

    const { result } = renderHook(() => useToggleCollectionSubscription(), { wrapper });

    await act(async () => {
      await result.current.mutateAsync({ collectionId: "col_sub", subscribe: true });
    });
    expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: collectionKeys.detail("col_sub") });
    expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: collectionKeys.lists() });

    invalidateSpy.mockClear();
    await act(async () => {
      await result.current.mutateAsync({ collectionId: "col_sub", subscribe: false });
    });
    expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: collectionKeys.detail("col_sub") });
    expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: collectionKeys.lists() });
    expect(calls).toHaveLength(2);
    expect(calls[0]).toMatch(/^PUT /);
    expect(calls[1]).toMatch(/^DELETE /);
  });

  it("keeps the confirm dialog open and surfaces the error when delete fails", async () => {
    const fetchMock = vi.fn(async () =>
      jsonResponse({ code: "forbidden", message: "Forbidden" }, 403),
    );
    const { wrapper } = setup(fetchMock);
    const onDeleted = vi.fn();

    const { result } = renderHook(
      () => useDeleteCollection({ id: "root_1", title: "Root", parentId: null }, { onDeleted }),
      { wrapper },
    );

    act(() => result.current.openConfirm());
    act(() => result.current.confirmDelete());

    await waitFor(() => expect(result.current.error).not.toBeNull());
    expect(result.current.open).toBe(true);
    expect(onDeleted).not.toHaveBeenCalled();

    act(() => result.current.openConfirm());
    await waitFor(() => expect(result.current.error).toBeNull());
  });

  it("fans out multi-kanji pastes in order with bounded concurrency (<=8), caps at 100, and stops scheduling on abort or worker rejection", async () => {
    const makeKanjiString = (count: number) =>
      Array.from({ length: count }, (_, idx) => String.fromCodePoint(0x4e00 + idx)).join("");

    // 1. 25-kanji paste returns all 25 entries in original input order with real concurrency in [2, 8].
    let inFlight = 0;
    let peakInFlight = 0;
    const requested25: string[] = [];
    const fetch25 = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const signal = init?.signal ?? (input instanceof Request ? input.signal : undefined);
      expect(signal).toBeInstanceOf(AbortSignal);
      const { url } = requestInfo(input, init);
      const q = new URL(url).searchParams.get("q") ?? "";
      requested25.push(q);
      inFlight += 1;
      peakInFlight = Math.max(peakInFlight, inFlight);
      // Reverse delay so earlier chars resolve slower than later chars to verify order preservation.
      const idx = (q.codePointAt(0) ?? 0x4e00) - 0x4e00;
      const delayMs = idx < 5 ? 15 : 1;
      await new Promise((resolve) => setTimeout(resolve, delayMs));
      inFlight -= 1;
      return jsonResponse({ total: 1, items: [{ id: `k_${idx}`, kind: "kanji", character: q }] });
    });
    const { client: client25, wrapper: wrapper25 } = setup(fetch25);
    const query25 = makeKanjiString(25);
    const hook25 = renderHook(
      () => useQuery(quickAddEntriesQueryOptions(client25, "en", "kanji", query25)),
      { wrapper: wrapper25 },
    );
    await waitFor(() => expect(hook25.result.current.isSuccess).toBe(true));
    expect(requested25).toHaveLength(25);
    expect(peakInFlight).toBeGreaterThanOrEqual(2);
    expect(peakInFlight).toBeLessThanOrEqual(8);
    expect(hook25.result.current.data?.map((e) => e.id)).toEqual(
      Array.from({ length: 25 }, (_, i) => `k_${i}`),
    );

    // 2. 105 unique kanji caps requests at 100.
    const requested105: string[] = [];
    const fetch105 = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const { url } = requestInfo(input, init);
      const q = new URL(url).searchParams.get("q") ?? "";
      requested105.push(q);
      return jsonResponse({ total: 1, items: [{ id: `k_${q}`, kind: "kanji", character: q }] });
    });
    const { client: client105 } = setup(fetch105);
    const opts105 = quickAddEntriesQueryOptions(client105, "en", "kanji", makeKanjiString(105));
    const res105 = await opts105.queryFn?.({
      client: new QueryClient(),
      queryKey: opts105.queryKey,
      signal: new AbortController().signal,
      meta: undefined,
    });
    expect(requested105).toHaveLength(100);
    expect(res105).toHaveLength(100);

    // 3. Aborting via AbortSignal stops scheduling remaining lookups.
    const abortController = new AbortController();
    let abortCalls = 0;
    const fetchAbort = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const signal = init?.signal ?? (input instanceof Request ? input.signal : undefined);
      expect(signal).toBeInstanceOf(AbortSignal);
      const { url } = requestInfo(input, init);
      const q = new URL(url).searchParams.get("q") ?? "";
      abortCalls += 1;
      if (abortCalls === 4) {
        abortController.abort();
      }
      await new Promise((resolve) => setTimeout(resolve, 5));
      return jsonResponse({ total: 1, items: [{ id: `k_${q}`, kind: "kanji", character: q }] });
    });
    const { client: clientAbort } = setup(fetchAbort);
    const optsAbort = quickAddEntriesQueryOptions(clientAbort, "en", "kanji", makeKanjiString(30));
    await optsAbort.queryFn?.({
      client: new QueryClient(),
      queryKey: optsAbort.queryKey,
      signal: abortController.signal,
      meta: undefined,
    });
    expect(abortCalls).toBeLessThanOrEqual(8);

    // 4. Worker rejection stops scheduling remaining queued lookups.
    let failCalls = 0;
    const fetchFail = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const { url } = requestInfo(input, init);
      const q = new URL(url).searchParams.get("q") ?? "";
      failCalls += 1;
      if (failCalls === 2) {
        return jsonResponse({ code: "rate_limited", message: "too many" }, 429);
      }
      await new Promise((resolve) => setTimeout(resolve, 10));
      return jsonResponse({ total: 1, items: [{ id: `k_${q}`, kind: "kanji", character: q }] });
    });
    const { client: clientFail } = setup(fetchFail);
    const optsFail = quickAddEntriesQueryOptions(clientFail, "en", "kanji", makeKanjiString(30));
    await expect(
      optsFail.queryFn?.({
        client: new QueryClient(),
        queryKey: optsFail.queryKey,
        signal: new AbortController().signal,
        meta: undefined,
      }),
    ).rejects.toThrow();
    await new Promise((resolve) => setTimeout(resolve, 25));
    expect(failCalls).toBeLessThanOrEqual(8);
  });
});
