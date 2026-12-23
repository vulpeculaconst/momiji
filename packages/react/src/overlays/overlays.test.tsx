import { createApiClient, type OverlayDTO } from "@momiji/core/api";
import { overlayKeys, toApiRichDoc } from "@momiji/core/overlays";
import { plainTextToRichDoc } from "@momiji/core/richtext";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, cleanup, renderHook, waitFor } from "@testing-library/react";
import type { ReactNode } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ApiClientProvider } from "../api/ApiClientProvider.js";
import {
  overlayBadgesQueryOptions,
  overlayDetailQueryOptions,
  overlayListInfiniteOptions,
  overlayTagsQueryOptions,
  useEntryOverlay,
  useOverlayBadgesLookup,
  useOverlayListQuery,
  useOverlayTags,
  usePatchOverlayMutation,
  useToggleBookmarkMutation,
} from "./index.js";

function rt(text: string) {
  return toApiRichDoc(plainTextToRichDoc(text));
}

function jsonResponse(payload: unknown, status = 200): Response {
  return new Response(JSON.stringify(payload), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

function makeOverlay(overrides: Partial<OverlayDTO> = {}): OverlayDTO {
  return {
    exists: true,
    entryId: "k_sakura",
    entryKind: "kanji",
    bookmarked: false,
    meaningMnemonic: null,
    readingMnemonic: null,
    note: null,
    synonyms: [],
    tags: [],
    readingSelectionMode: "all_except_hidden",
    readingRules: [],
    customReadings: [],
    meaningSelectionMode: "all_except_hidden",
    meaningRules: [],
    createdAt: "2026-12-13T00:00:00Z",
    updatedAt: "2026-12-13T00:00:00Z",
    ...overrides,
  };
}

describe("@momiji/react/overlays", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("builds overlay queryOptions and executes detail, tags, badges batching, and paginated list hooks", async () => {
    const requestedUrls: string[] = [];
    const lookupBatches: string[][] = [];

    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
      const method = init?.method ?? (input instanceof Request ? input.method : "GET");
      requestedUrls.push(url);

      if (url.endsWith("/api/v1/me/overlays/k_sakura") && method === "GET") {
        return jsonResponse(makeOverlay({ bookmarked: true, note: rt("Spring kanji") }));
      }
      if (url.endsWith("/api/v1/me/overlay-tags")) {
        return jsonResponse({ items: [{ tag: "n2", count: 3 }] });
      }
      if (url.endsWith("/api/v1/me/overlays/lookup") && method === "POST") {
        const rawBody =
          input instanceof Request ? await input.clone().text() : String(init?.body ?? "{}");
        const body = JSON.parse(rawBody) as { entryIds: string[] };
        lookupBatches.push(body.entryIds);
        return jsonResponse({
          items: body.entryIds.map((entryId) => ({
            entryId,
            bookmarked: entryId === "k_105",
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
      if (url.includes("/api/v1/me/overlays?")) {
        if (url.includes("cursor=c2")) {
          return jsonResponse({
            total: 2,
            items: [
              {
                entry: {
                  entryId: "rad_ki",
                  kind: "radical",
                  character: "木",
                  slug: "tree",
                  displayName: "Tree",
                  strokeCount: 4,
                  jlptLevel: null,
                },
                bookmarked: true,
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
                createdAt: "2026-12-13T00:00:00Z",
                updatedAt: "2026-12-13T00:00:00Z",
              },
            ],
          });
        }
        return jsonResponse({
          total: 2,
          nextCursor: "c2",
          items: [
            {
              entry: {
                entryId: "k_sakura",
                kind: "kanji",
                character: "桜",
                slug: "",
                displayName: "cherry blossom",
                strokeCount: 10,
                jlptLevel: 2,
              },
              bookmarked: true,
              meaningMnemonic: "Tree",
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
            },
          ],
        });
      }
      return jsonResponse({ code: "not_found", message: "Not found" }, 404);
    });

    const client = createApiClient({ baseUrl: "https://example.test", fetch: fetchMock });
    const qc = new QueryClient({
      defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
    });

    expect(overlayDetailQueryOptions(client, "k_sakura").queryKey).toEqual(
      overlayKeys.detail("k_sakura"),
    );
    expect(overlayTagsQueryOptions(client).queryKey).toEqual(overlayKeys.tags());
    expect(overlayBadgesQueryOptions(client, ["k_2", "k_1", "k_2"]).queryKey).toEqual(
      overlayKeys.badgeBatch(["k_1", "k_2"]),
    );
    expect(overlayListInfiniteOptions(client, { bookmarked: true }, "en", 24).queryKey).toEqual(
      overlayKeys.list({ locale: "en", bookmarked: true, limit: 24 }),
    );

    const wrapper = ({ children }: { children: ReactNode }) => (
      <QueryClientProvider client={qc}>
        <ApiClientProvider client={client}>{children}</ApiClientProvider>
      </QueryClientProvider>
    );

    const disabledOverlayHook = renderHook(() => useEntryOverlay("k_sakura", false), { wrapper });
    expect(disabledOverlayHook.result.current.fetchStatus).toBe("idle");

    const entryHook = renderHook(() => useEntryOverlay("k_sakura", true), { wrapper });
    const tagsHook = renderHook(() => useOverlayTags(true), { wrapper });
    const manyIds = Array.from({ length: 110 }, (_, i) => `k_${String(i).padStart(3, "0")}`);
    const badgesHook = renderHook(() => useOverlayBadgesLookup(manyIds, true), { wrapper });
    const listHook = renderHook(() => useOverlayListQuery({ bookmarked: true }, "en"), { wrapper });

    await waitFor(() => {
      expect(entryHook.result.current.data?.note).toEqual(rt("Spring kanji"));
      expect(tagsHook.result.current.data?.items).toEqual([{ tag: "n2", count: 3 }]);
      expect(badgesHook.result.current.badgeMap.size).toBe(110);
      expect(listHook.result.current.data?.pages).toHaveLength(1);
    });

    expect(lookupBatches).toHaveLength(2);
    expect(lookupBatches[0]).toHaveLength(100);
    expect(lookupBatches[1]).toHaveLength(10);
    expect(badgesHook.result.current.badgeMap.get("k_105")?.bookmarked).toBe(true);
    expect(badgesHook.result.current.badgeMap.get("k_000")?.bookmarked).toBe(false);

    expect(listHook.result.current.hasNextPage).toBe(true);
    await listHook.result.current.fetchNextPage();
    await waitFor(() => {
      expect(listHook.result.current.data?.pages).toHaveLength(2);
    });
    expect(requestedUrls.some((u) => u.includes("cursor=c2"))).toBe(true);
  });

  it("handles optimistic rollback on patch error and invokes callbacks on patch and bookmark mutations", async () => {
    let shouldFailPatch = true;
    const onPatchSuccess = vi.fn();
    const onPatchError = vi.fn();
    const onBookmarkSuccess = vi.fn();

    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
      const method = init?.method ?? (input instanceof Request ? input.method : "GET");
      if (url.endsWith("/api/v1/me/overlays/k_sakura") && method === "PATCH") {
        if (shouldFailPatch) {
          return jsonResponse({ code: "rate_limited", message: "Slow down" }, 429);
        }
        const rawBody =
          input instanceof Request ? await input.clone().text() : String(init?.body ?? "{}");
        const body = JSON.parse(rawBody) as Partial<OverlayDTO>;
        return jsonResponse(makeOverlay(body));
      }
      return jsonResponse({ code: "not_found", message: "Not found" }, 404);
    });

    const client = createApiClient({ baseUrl: "https://example.test", fetch: fetchMock });
    const qc = new QueryClient({
      defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
    });
    const initialOverlay = makeOverlay({ bookmarked: false, note: rt("Initial") });
    qc.setQueryData(overlayKeys.detail("k_sakura"), initialOverlay);
    const invalidateSpy = vi.spyOn(qc, "invalidateQueries");

    const wrapper = ({ children }: { children: ReactNode }) => (
      <QueryClientProvider client={qc}>
        <ApiClientProvider client={client}>{children}</ApiClientProvider>
      </QueryClientProvider>
    );

    const patchHook = renderHook(
      () =>
        usePatchOverlayMutation("k_sakura", {
          onSuccess: onPatchSuccess,
          onError: onPatchError,
        }),
      { wrapper },
    );
    const bookmarkHook = renderHook(
      () => useToggleBookmarkMutation({ onSuccess: onBookmarkSuccess }),
      { wrapper },
    );

    // Failed patch rolls back optimistic readingSelectionMode update and fires onError
    await act(async () => {
      await patchHook.result.current
        .mutateAsync({
          readingSelectionMode: "selected_only",
          readingRules: [{ readingType: "on", reading: "オウ", okurigana: "" }],
        })
        .catch(() => undefined);
    });
    expect(qc.getQueryData<OverlayDTO>(overlayKeys.detail("k_sakura"))).toEqual(initialOverlay);
    expect(onPatchError).toHaveBeenCalledTimes(1);

    // Successful patch updates detail cache, invalidates dependent queries, and fires onSuccess
    shouldFailPatch = false;
    await act(async () => {
      await patchHook.result.current.mutateAsync({ note: rt("Updated") });
    });
    expect(qc.getQueryData<OverlayDTO>(overlayKeys.detail("k_sakura"))?.note).toEqual(
      rt("Updated"),
    );
    expect(onPatchSuccess).toHaveBeenCalledTimes(1);
    expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: overlayKeys.lists() });
    expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: overlayKeys.tags() });
    expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: overlayKeys.badges() });

    // Bookmark toggle updates detail cache and fires injected onSuccess callback
    await act(async () => {
      await bookmarkHook.result.current.mutateAsync({
        entryId: "k_sakura",
        nextBookmarked: true,
      });
    });
    expect(qc.getQueryData<OverlayDTO>(overlayKeys.detail("k_sakura"))?.bookmarked).toBe(true);
    expect(onBookmarkSuccess).toHaveBeenCalledWith(expect.objectContaining({ bookmarked: true }), {
      entryId: "k_sakura",
      nextBookmarked: true,
    });
  });
});
