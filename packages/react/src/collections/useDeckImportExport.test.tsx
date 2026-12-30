import {
  createApiClient,
  type DeckExportDTO,
  type DeckImportResultDTO,
  type ImportCollectionInput,
} from "@momiji/core/api";
import { collectionKeys, DECK_EXPORT_FORMAT_V1 } from "@momiji/core/collections";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, cleanup, renderHook, waitFor } from "@testing-library/react";
import type { ReactNode } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ApiClientProvider } from "../api/ApiClientProvider.js";
import { useExportCollection, useImportCollection } from "./index.js";

function jsonResponse(payload: unknown, status = 200): Response {
  return new Response(JSON.stringify(payload), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

function requestInfo(input: RequestInfo | URL, init?: RequestInit) {
  const url = typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
  const method = init?.method ?? (input instanceof Request ? input.method : "GET");
  return { url, method };
}

const SAMPLE_EXPORT: DeckExportDTO = {
  format: DECK_EXPORT_FORMAT_V1,
  exportedAt: "2026-12-30T00:00:00Z",
  deck: {
    title: "JLPT N5",
    items: [{ entry: { kind: "kanji", character: "海" } }],
    children: [],
  },
};

const SAMPLE_IMPORT_RESULT: DeckImportResultDTO = {
  collection: {
    id: "col_imported",
    parentId: null,
    depth: 0,
    ancestors: [],
    title: "JLPT N5",
    description: null,
    visibility: "private",
    myRole: "",
    isSubscribed: false,
    subscriberCount: 0,
    itemCount: 1,
    totalItemCount: 1,
    childCount: 0,
    totalChildCount: 0,
    earlierCollectionCount: 0,
    children: [],
    settings: {
      defaultIncludeComponents: "none",
      defaultSkipEarlierItems: true,
      enabledLocales: ["en"],
      primaryLocale: "en",
    },
    effectiveSettings: {
      defaultIncludeComponents: "none",
      defaultSkipEarlierItems: true,
      enabledLocales: ["en"],
      primaryLocale: "en",
    },
    owner: { id: "usr_1", username: "akari", displayName: "Akari" },
    permissions: {
      canEdit: true,
      canDelete: true,
      canManageMembers: true,
      canChangeVisibility: false,
      canSubscribe: false,
      canClone: true,
    },
    createdAt: "2026-12-30T00:00:00Z",
    updatedAt: "2026-12-30T00:00:00Z",
  },
  deckCount: 1,
  importedItemCount: 1,
  skippedDuplicateCount: 0,
  unresolvedItems: [],
  warnings: [],
};

function setup(fetchMock: typeof fetch, withProvider = true) {
  const client = createApiClient({ baseUrl: "https://example.test", fetch: fetchMock });
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  const wrapper = ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={queryClient}>
      {withProvider ? <ApiClientProvider client={client}>{children}</ApiClientProvider> : children}
    </QueryClientProvider>
  );
  return { client, queryClient, wrapper };
}

describe("@momiji/react/collections useDeckImportExport", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("exports a collection with and without includeNotes using an explicit apiClient", async () => {
    const requestedUrls: string[] = [];
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const { url, method } = requestInfo(input, init);
      expect(method).toBe("GET");
      requestedUrls.push(url);
      return jsonResponse(SAMPLE_EXPORT, 200);
    });

    // Mount without ApiClientProvider to verify explicit apiClient works standalone.
    const { client, wrapper } = setup(fetchMock, false);
    const { result } = renderHook(() => useExportCollection(client), { wrapper });

    let exported: DeckExportDTO | undefined;
    await act(async () => {
      exported = await result.current.mutateAsync({ collectionId: "col_1" });
    });
    expect(exported?.deck.title).toBe("JLPT N5");

    await act(async () => {
      await result.current.mutateAsync({ collectionId: "col_1", includeNotes: false });
    });

    expect(requestedUrls).toEqual([
      "https://example.test/api/v1/collections/col_1/export",
      "https://example.test/api/v1/collections/col_1/export?includeNotes=false",
    ]);
  });

  it("imports a root deck and invalidates collection lists without invalidating a parent detail", async () => {
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const { url, method } = requestInfo(input, init);
      expect(method).toBe("POST");
      expect(url).toBe("https://example.test/api/v1/collections/import");
      return jsonResponse(SAMPLE_IMPORT_RESULT, 201);
    });

    const { client, queryClient, wrapper } = setup(fetchMock);
    const invalidateSpy = vi.spyOn(queryClient, "invalidateQueries");
    const { result } = renderHook(() => useImportCollection(client), { wrapper });

    const body: ImportCollectionInput = {
      payload: SAMPLE_EXPORT,
      unresolvedEntryPolicy: "skip",
    };

    await act(async () => {
      await result.current.mutateAsync(body);
    });

    await waitFor(() => expect(result.current.isSuccess).toBe(true));
    expect(invalidateSpy).toHaveBeenCalledTimes(1);
    expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: collectionKeys.lists() });
  });

  it("imports a nested sub-deck and invalidates lists, parent detail, and deduplicated ancestor details", async () => {
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const { url, method } = requestInfo(input, init);
      expect(method).toBe("POST");
      expect(url).toBe("https://example.test/api/v1/collections/import");
      return jsonResponse(
        {
          ...SAMPLE_IMPORT_RESULT,
          collection: {
            ...SAMPLE_IMPORT_RESULT.collection,
            parentId: "col_parent",
            depth: 2,
            ancestors: [
              { id: "col_root", title: "Root Deck", depth: 0 },
              { id: "col_parent", title: "Parent Deck", depth: 1 },
            ],
          },
        },
        201,
      );
    });

    const { client, queryClient, wrapper } = setup(fetchMock);
    const invalidateSpy = vi.spyOn(queryClient, "invalidateQueries");
    const { result } = renderHook(() => useImportCollection(client), { wrapper });

    await act(async () => {
      await result.current.mutateAsync({
        parentId: "col_parent",
        payload: SAMPLE_EXPORT,
        unresolvedEntryPolicy: "fail",
      });
    });

    await waitFor(() => expect(result.current.isSuccess).toBe(true));
    expect(invalidateSpy).toHaveBeenCalledTimes(3);
    expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: collectionKeys.lists() });
    expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: collectionKeys.detail("col_parent") });
    expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: collectionKeys.detail("col_root") });
  });

  it("does not invalidate any caches when import fails", async () => {
    const fetchMock = vi.fn(async () =>
      jsonResponse({ code: "collection.import.limit_exceeded", message: "Too large" }, 422),
    );
    const { client, queryClient, wrapper } = setup(fetchMock);
    const invalidateSpy = vi.spyOn(queryClient, "invalidateQueries");
    const { result } = renderHook(() => useImportCollection(client), { wrapper });

    await act(async () => {
      await expect(
        result.current.mutateAsync({
          parentId: "col_parent",
          payload: SAMPLE_EXPORT,
          unresolvedEntryPolicy: "skip",
        }),
      ).rejects.toThrow();
    });

    expect(invalidateSpy).not.toHaveBeenCalled();
  });

  it("falls back to ApiClientProvider when apiClient is omitted and throws without a provider", async () => {
    const fetchMock = vi.fn(async () => jsonResponse(SAMPLE_EXPORT, 200));
    const { wrapper } = setup(fetchMock, true);
    const { result } = renderHook(() => useExportCollection(), { wrapper });

    await act(async () => {
      const data = await result.current.mutateAsync({
        collectionId: "col_ctx",
        includeNotes: true,
      });
      expect(data.format).toBe(DECK_EXPORT_FORMAT_V1);
    });
    expect(fetchMock).toHaveBeenCalledTimes(1);

    const { wrapper: noProviderWrapper } = setup(fetchMock, false);
    const consoleErrorSpy = vi.spyOn(console, "error").mockImplementation(() => {});
    expect(() => renderHook(() => useImportCollection(), { wrapper: noProviderWrapper })).toThrow(
      "useApiClient must be used inside ApiClientProvider",
    );
    consoleErrorSpy.mockRestore();
  });
});
