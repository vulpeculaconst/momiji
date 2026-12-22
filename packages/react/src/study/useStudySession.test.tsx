import {
  ApiError,
  type CollectionContentOverlayDTO,
  createApiClient,
  type EffectiveCollectionItemDTO,
  type StudySessionDetailDTO,
} from "@momiji/core/api";
import { collectionKeys } from "@momiji/core/collections";
import { DeckSynonymError, studyKeys } from "@momiji/core/study";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, cleanup, renderHook, waitFor } from "@testing-library/react";
import type { ReactNode } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ApiClientProvider } from "../api/ApiClientProvider.js";
import {
  activeDeckStudySessionsQueryOptions,
  isStudyConflictError,
  studySessionDetailQueryOptions,
  studySessionListQueryOptions,
  useAbandonStudySessionMutation,
  useActiveStudySessionsQuery,
  useAddDeckStudySynonymMutation,
  useCreateStudySessionMutation,
  useDeleteStudySessionMutation,
  useRecordCardResultMutation,
  useStudySessionQuery,
  useUpdateStudySettingsMutation,
} from "./index.js";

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

function makeSession(overrides: Partial<StudySessionDetailDTO> = {}): StudySessionDetailDTO {
  return {
    id: "sess_1",
    kind: "adhoc",
    status: "active",
    order: "deck_interleaved",
    retryMissed: true,
    cardTypes: ["kanji_meaning", "kanji_reading"],
    settings: {
      modality: "typed",
      meaningStrictness: "any_one",
      readingStrictness: "count_shown",
      okuriganaMode: "guided",
    },
    source: {
      kind: "collection",
      collectionId: "col_1",
      collectionTitle: "Genki 1",
      activeLocale: "en",
      includeSubcollections: false,
    },
    progress: {
      totalCards: 2,
      clearedCards: 0,
      failedCards: 0,
      remainingCards: 2,
      firstTryCorrectCards: 0,
      totalAttempts: 0,
      accuracy: null,
    },
    currentCard: null,
    upcomingCards: [],
    createdAt: "2026-12-01T10:00:00Z",
    updatedAt: "2026-12-01T10:00:00Z",
    lastActivityAt: "2026-12-01T10:00:00Z",
    expiresAt: "2026-12-08T10:00:00Z",
    completedAt: null,
    ...overrides,
  };
}

function makeEffectiveItem(
  overrides: Partial<EffectiveCollectionItemDTO> = {},
): EffectiveCollectionItemDTO {
  return {
    activeLocale: "en",
    primaryLocale: "en",
    enabledLocales: ["en", "de"],
    resolvedMeaningLocale: "en",
    parentEntryId: null,
    entry: {
      id: "entry_1",
      kind: "kanji",
      character: "生",
      displayName: "life",
      meanings: [{ text: "life", isPrimary: true, sortOrder: 0 }],
      positions: [],
      readings: [],
    },
    deckNote: "Existing note",
    canonicalMeaningMnemonic: "Canonical mnemonic",
    canonicalReadingMnemonic: "",
    meaningMnemonic: "Mnemonic",
    meaningMnemonicLocale: "en",
    meaningMnemonicSource: "base",
    readingMnemonic: "",
    readingMnemonicLocale: "en",
    readingMnemonicSource: "base",
    meanings: [],
    readings: [],
    hiddenCanonicalMeanings: [],
    hiddenCanonicalReadings: [],
    deckOverlay: {
      note: "Keep this deck note",
      readingSelectionMode: "selected_only",
      readingRules: [{ readingType: "on", reading: "セイ", okurigana: "" }],
      customReadings: [
        { readingType: "kun", reading: "う", okurigana: "まれる", isPrimary: false, sortOrder: 0 },
      ],
      translations: {
        en: {
          meaningSelectionMode: "all_except_hidden",
          meaningRules: ["life"],
          synonyms: ["birth"],
          meaningMnemonic: "EN mnemonic",
          readingMnemonic: "",
        },
        de: {
          meaningSelectionMode: "all_except_hidden",
          meaningRules: [],
          synonyms: ["Leben"],
          meaningMnemonic: "DE Eselsbrücke",
          readingMnemonic: "",
        },
      },
    },
    ...overrides,
  };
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

describe("@momiji/react/study session queries & mutations", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("builds study queryOptions keyed by studyKeys with proper enabled gating", () => {
    const client = createApiClient({ baseUrl: "https://example.test", fetch: vi.fn() });

    const detail = studySessionDetailQueryOptions(client, "sess_1");
    expect(detail.queryKey).toEqual(studyKeys.detail("sess_1"));
    expect(detail.enabled).toBe(true);
    expect(studySessionDetailQueryOptions(client, undefined).enabled).toBe(false);
    expect(studySessionDetailQueryOptions(client, "sess_1", false).enabled).toBe(false);

    const list = studySessionListQueryOptions(client, { status: "completed", limit: 5 });
    expect(list.queryKey).toEqual(studyKeys.list({ status: "completed", limit: 5 }));
    expect(list.enabled).toBe(true);
    expect(studySessionListQueryOptions(client, {}, false).enabled).toBe(false);

    const activeAll = activeDeckStudySessionsQueryOptions(client);
    expect(activeAll.queryKey).toEqual(studyKeys.active());
    expect(activeAll.enabled).toBe(true);

    const activeDeck = activeDeckStudySessionsQueryOptions(client, "col_1");
    expect(activeDeck.queryKey).toEqual(studyKeys.active("col_1"));
    expect(activeDeck.enabled).toBe(true);
    expect(activeDeckStudySessionsQueryOptions(client, "col_1", false).enabled).toBe(false);
  });

  it("loads session detail and active deck sessions via hooks", async () => {
    const requestedUrls: string[] = [];
    const session = makeSession({ id: "sess_9" });
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const { url } = requestInfo(input, init);
      requestedUrls.push(url);
      if (url.endsWith("/api/v1/study/sessions/sess_9")) {
        return jsonResponse(session);
      }
      if (url.includes("/api/v1/study/sessions?")) {
        return jsonResponse({ items: [session] });
      }
      return jsonResponse({ code: "not_found", message: "Not found" }, 404);
    });
    const { wrapper } = setup(fetchMock);

    const detailHook = renderHook(() => useStudySessionQuery("sess_9"), { wrapper });
    await waitFor(() => expect(detailHook.result.current.data?.id).toBe("sess_9"));

    const activeHook = renderHook(() => useActiveStudySessionsQuery("col_1"), { wrapper });
    await waitFor(() => expect(activeHook.result.current.data?.items).toHaveLength(1));
    expect(requestedUrls.some((u) => u.includes("status=active"))).toBe(true);
    expect(requestedUrls.some((u) => u.includes("sourceCollectionId=col_1"))).toBe(true);

    const allActiveHook = renderHook(() => useActiveStudySessionsQuery(""), { wrapper });
    await waitFor(() => expect(allActiveHook.result.current.data?.items).toHaveLength(1));
    const allActiveUrl = requestedUrls.at(-1) ?? "";
    expect(allActiveUrl).toContain("status=active");
    expect(allActiveUrl).not.toContain("sourceCollectionId=");
  });

  it("creates a session, seeds detail cache, and invalidates lists", async () => {
    const created = makeSession({ id: "sess_new" });
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const { url, method } = requestInfo(input, init);
      if (url.endsWith("/api/v1/study/sessions") && method === "POST") {
        return jsonResponse(created, 201);
      }
      return jsonResponse({ code: "not_found", message: "Not found" }, 404);
    });
    const { queryClient, wrapper } = setup(fetchMock);
    const invalidateSpy = vi.spyOn(queryClient, "invalidateQueries");

    const { result } = renderHook(() => useCreateStudySessionMutation(), { wrapper });
    await act(async () => {
      const res = await result.current.mutateAsync({
        source: { kind: "collection", collectionId: "col_1", includeSubcollections: false },
        options: {
          cardTypes: ["kanji_meaning"],
          order: "deck_interleaved",
          retryMissed: true,
        },
      });
      expect(res.id).toBe("sess_new");
    });

    expect(queryClient.getQueryData(studyKeys.detail("sess_new"))).toEqual(created);
    expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: studyKeys.lists() });
  });

  it("updates study settings and refreshes detail cache", async () => {
    const updated = makeSession({
      id: "sess_1",
      settings: {
        modality: "flip",
        meaningStrictness: "all_hidden",
        readingStrictness: "count_hidden",
        okuriganaMode: "strict",
      },
    });
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const { url, method } = requestInfo(input, init);
      if (url.endsWith("/api/v1/study/sessions/sess_1") && method === "PATCH") {
        return jsonResponse(updated);
      }
      return jsonResponse({ code: "not_found", message: "Not found" }, 404);
    });
    const { queryClient, wrapper } = setup(fetchMock);

    const { result } = renderHook(() => useUpdateStudySettingsMutation("sess_1"), { wrapper });
    await act(async () => {
      await result.current.mutateAsync({ settings: { modality: "flip" } });
    });

    expect(queryClient.getQueryData(studyKeys.detail("sess_1"))).toEqual(updated);
  });

  it("seeds detail cache on card result and invalidates lists only on status transition/completion", async () => {
    const initial = makeSession({ id: "sess_1", status: "active" });
    const midSession = makeSession({
      id: "sess_1",
      status: "active",
      progress: { ...initial.progress, clearedCards: 1, remainingCards: 1, totalAttempts: 1 },
    });
    const completed = makeSession({
      id: "sess_1",
      status: "completed",
      completedAt: "2026-12-01T10:05:00Z",
      progress: {
        ...initial.progress,
        clearedCards: 2,
        remainingCards: 0,
        totalAttempts: 2,
        firstTryCorrectCards: 2,
        accuracy: 1,
      },
    });

    let step = 0;
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const { url, method } = requestInfo(input, init);
      if (url.includes("/cards/") && method === "POST") {
        step += 1;
        return jsonResponse(step === 1 ? midSession : completed);
      }
      return jsonResponse({ code: "not_found", message: "Not found" }, 404);
    });
    const { queryClient, wrapper } = setup(fetchMock);
    queryClient.setQueryData(studyKeys.detail("sess_1"), initial);
    const invalidateSpy = vi.spyOn(queryClient, "invalidateQueries");

    const { result } = renderHook(() => useRecordCardResultMutation("sess_1"), { wrapper });
    await act(async () => {
      await result.current.mutateAsync({
        cardId: "card_1",
        input: { outcome: "correct", overridden: false, durationMs: 1200, attemptKey: "k1" },
      });
    });
    expect(queryClient.getQueryData(studyKeys.detail("sess_1"))).toEqual(midSession);
    expect(invalidateSpy).toHaveBeenCalledWith({
      queryKey: studyKeys.lists(),
      refetchType: "none",
    });

    await act(async () => {
      await result.current.mutateAsync({
        cardId: "card_2",
        input: { outcome: "correct", overridden: false, durationMs: 900, attemptKey: "k2" },
      });
    });
    expect(queryClient.getQueryData(studyKeys.detail("sess_1"))).toEqual(completed);
    expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: studyKeys.lists() });
  });

  it.each(["study.card_not_current", "study.card_already_resolved"])(
    "refetches session detail on 409 %s conflict",
    async (conflictCode) => {
      const freshSession = makeSession({ id: "sess_409", updatedAt: "2026-12-01T11:00:00Z" });
      let detailFetchCount = 0;
      const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const { url, method } = requestInfo(input, init);
        if (url.endsWith("/api/v1/study/sessions/sess_409") && method === "GET") {
          detailFetchCount += 1;
          return jsonResponse(freshSession);
        }
        if (url.includes("/cards/card_stale/result") && method === "POST") {
          return jsonResponse({ code: conflictCode, message: "Stale card" }, 409);
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      });
      const { queryClient, wrapper } = setup(fetchMock);
      const refetchSpy = vi.spyOn(queryClient, "refetchQueries");

      // Mount an active detail observer so refetchQueries executes a GET.
      const detailHook = renderHook(() => useStudySessionQuery("sess_409"), { wrapper });
      await waitFor(() => expect(detailHook.result.current.isSuccess).toBe(true));
      const initialFetches = detailFetchCount;

      const mutationHook = renderHook(() => useRecordCardResultMutation("sess_409"), { wrapper });
      await act(async () => {
        await expect(
          mutationHook.result.current.mutateAsync({
            cardId: "card_stale",
            input: { outcome: "correct", overridden: false, attemptKey: "k-stale" },
          }),
        ).rejects.toThrow("Stale card");
      });

      expect(refetchSpy).toHaveBeenCalledWith({
        queryKey: studyKeys.detail("sess_409"),
        exact: true,
      });
      expect(detailFetchCount).toBe(initialFetches + 1);
    },
  );

  it("identifies recoverable study conflict errors precisely", () => {
    expect(
      isStudyConflictError(
        new ApiError({ status: 409, code: "study.card_not_current", message: "not current" }),
      ),
    ).toBe(true);
    expect(
      isStudyConflictError(
        new ApiError({ status: 409, code: "study.card_already_resolved", message: "resolved" }),
      ),
    ).toBe(true);
    expect(
      isStudyConflictError(
        new ApiError({ status: 409, code: "study.session_not_active", message: "inactive" }),
      ),
    ).toBe(false);
    expect(
      isStudyConflictError(
        new ApiError({ status: 404, code: "study.card_not_current", message: "wrong status" }),
      ),
    ).toBe(false);
    expect(isStudyConflictError(new Error("boom"))).toBe(false);
  });

  it("does not trigger conflict refetch on non-recoverable errors", async () => {
    const fetchMock = vi.fn(async () =>
      jsonResponse({ code: "internal_error", message: "Server boom" }, 500),
    );
    const { queryClient, wrapper } = setup(fetchMock);
    const refetchSpy = vi.spyOn(queryClient, "refetchQueries");

    const { result } = renderHook(() => useRecordCardResultMutation("sess_1"), { wrapper });
    await act(async () => {
      await expect(
        result.current.mutateAsync({
          cardId: "card_1",
          input: { outcome: "incorrect" },
        }),
      ).rejects.toThrow("Server boom");
    });

    expect(refetchSpy).not.toHaveBeenCalled();
  });

  it("abandons and deletes sessions while keeping caches consistent", async () => {
    const abandoned = makeSession({
      id: "sess_1",
      status: "abandoned",
      completedAt: "2026-12-01T10:10:00Z",
    });
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const { url, method } = requestInfo(input, init);
      if (url.endsWith("/api/v1/study/sessions/sess_1/abandon") && method === "POST") {
        return jsonResponse(abandoned);
      }
      if (url.endsWith("/api/v1/study/sessions/sess_1") && method === "DELETE") {
        return new Response(null, { status: 204 });
      }
      return jsonResponse({ code: "not_found", message: "Not found" }, 404);
    });
    const { queryClient, wrapper } = setup(fetchMock);
    const invalidateSpy = vi.spyOn(queryClient, "invalidateQueries");
    const removeSpy = vi.spyOn(queryClient, "removeQueries");

    const abandonHook = renderHook(() => useAbandonStudySessionMutation(), { wrapper });
    await act(async () => {
      await abandonHook.result.current.mutateAsync("sess_1");
    });
    expect(queryClient.getQueryData(studyKeys.detail("sess_1"))).toEqual(abandoned);
    expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: studyKeys.lists() });

    const deleteHook = renderHook(() => useDeleteStudySessionMutation(), { wrapper });
    await act(async () => {
      await deleteHook.result.current.mutateAsync("sess_1");
    });
    expect(removeSpy).toHaveBeenCalledWith({
      queryKey: studyKeys.detail("sess_1"),
      exact: true,
    });
    expect(queryClient.getQueryData(studyKeys.detail("sess_1"))).toBeUndefined();
  });

  it("fetches effective item, merges synonym preserving overlay fields, updates overlay, and invalidates collection caches", async () => {
    const effective = makeEffectiveItem();
    let capturedPutBody: unknown = null;
    const updatedOverlay: CollectionContentOverlayDTO = {
      ...effective.deckOverlay,
      translations: {
        ...effective.deckOverlay.translations,
        en: {
          meaningSelectionMode: "all_except_hidden",
          meaningRules: ["life"],
          synonyms: ["birth", "origin"],
          meaningMnemonic: "EN mnemonic",
          readingMnemonic: "",
        },
      },
    };
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const { url, method } = requestInfo(input, init);
      if (url.includes("/api/v1/collections/col_1/items/entry_1/effective") && method === "GET") {
        return jsonResponse(effective);
      }
      if (url.endsWith("/api/v1/collections/col_1/items/entry_1/overlay") && method === "PUT") {
        const bodyText =
          init?.body !== undefined
            ? String(init.body)
            : input instanceof Request
              ? await input.clone().text()
              : "";
        capturedPutBody = JSON.parse(bodyText);
        return jsonResponse(updatedOverlay);
      }
      return jsonResponse({ code: "not_found", message: "Not found" }, 404);
    });
    const { queryClient, wrapper } = setup(fetchMock);
    const invalidateSpy = vi.spyOn(queryClient, "invalidateQueries");

    const { result } = renderHook(() => useAddDeckStudySynonymMutation(), { wrapper });
    await act(async () => {
      const overlay = await result.current.mutateAsync({
        collectionId: "col_1",
        entryId: "entry_1",
        locale: "en",
        synonym: "  origin  ",
      });
      expect(overlay.translations.en?.synonyms).toEqual(["birth", "origin"]);
    });

    expect(capturedPutBody).toEqual({
      note: "Keep this deck note",
      readingSelectionMode: "selected_only",
      readingRules: [{ readingType: "on", reading: "セイ", okurigana: "" }],
      customReadings: [
        { readingType: "kun", reading: "う", okurigana: "まれる", isPrimary: false, sortOrder: 0 },
      ],
      translations: {
        en: {
          meaningSelectionMode: "all_except_hidden",
          meaningRules: ["life"],
          synonyms: ["birth", "origin"],
          meaningMnemonic: "EN mnemonic",
          readingMnemonic: "",
        },
        de: {
          meaningSelectionMode: "all_except_hidden",
          meaningRules: [],
          synonyms: ["Leben"],
          meaningMnemonic: "DE Eselsbrücke",
          readingMnemonic: "",
        },
      },
    });
    expect(invalidateSpy).toHaveBeenCalledWith({
      queryKey: collectionKeys.effectiveItem("col_1", "entry_1"),
    });
    expect(invalidateSpy).toHaveBeenCalledWith({
      queryKey: collectionKeys.items("col_1"),
    });
    expect(invalidateSpy).toHaveBeenCalledWith({
      queryKey: collectionKeys.detail("col_1"),
    });
  });

  it("throws DeckSynonymError without issuing PUT when synonym is invalid", async () => {
    let putCalled = false;
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const { url, method } = requestInfo(input, init);
      if (url.includes("/effective") && method === "GET") {
        return jsonResponse(makeEffectiveItem());
      }
      if (url.endsWith("/overlay") && method === "PUT") {
        putCalled = true;
        return jsonResponse({});
      }
      return jsonResponse({ code: "not_found", message: "Not found" }, 404);
    });
    const { wrapper } = setup(fetchMock);

    const { result } = renderHook(() => useAddDeckStudySynonymMutation(), { wrapper });
    await act(async () => {
      await expect(
        result.current.mutateAsync({
          collectionId: "col_1",
          entryId: "entry_1",
          locale: "en",
          synonym: "   ",
        }),
      ).rejects.toBeInstanceOf(DeckSynonymError);
    });

    expect(putCalled).toBe(false);
  });

  it("uses effective.activeLocale when caller locale falls back on a subdeck", async () => {
    let capturedPutBody: { translations?: Record<string, { synonyms?: string[] }> } | undefined;
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const { url, method } = requestInfo(input, init);
      if (url.includes("/effective") && method === "GET") {
        return jsonResponse(
          makeEffectiveItem({
            activeLocale: "en",
            enabledLocales: ["en"],
          }),
        );
      }
      if (url.endsWith("/overlay") && method === "PUT") {
        const bodyText =
          init?.body !== undefined
            ? String(init.body)
            : input instanceof Request
              ? await input.clone().text()
              : "";
        capturedPutBody = JSON.parse(bodyText) as {
          translations?: Record<string, { synonyms?: string[] }>;
        };
        return jsonResponse({
          collectionId: "col_1",
          entryId: "entry_1",
          entryKind: "kanji",
          note: "",
          readingSelectionMode: "all_except_hidden",
          readingRules: [],
          customReadings: [],
          translations: {},
          updatedAt: "2026-12-01T10:00:00Z",
        });
      }
      return jsonResponse({ code: "not_found", message: "Not found" }, 404);
    });
    const { wrapper } = setup(fetchMock);
    const { result } = renderHook(() => useAddDeckStudySynonymMutation(), { wrapper });
    await act(async () => {
      await result.current.mutateAsync({
        collectionId: "col_1",
        entryId: "entry_1",
        locale: "de",
        synonym: "origin",
      });
    });

    expect(capturedPutBody?.translations?.en?.synonyms).toContain("origin");
  });

  it("marks study lists stale without refetching mid-session and refetches detail on 409 session_not_active", async () => {
    let phase: "ok" | "not_active" = "ok";
    const activeSession = makeSession({
      progress: {
        totalCards: 2,
        clearedCards: 1,
        failedCards: 0,
        remainingCards: 1,
        firstTryCorrectCards: 1,
        totalAttempts: 1,
        accuracy: 1,
      },
    });
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const { url, method } = requestInfo(input, init);
      if (url.includes("/cards/c1/result") && method === "POST") {
        if (phase === "ok") {
          return jsonResponse(activeSession);
        }
        return jsonResponse({ code: "study.session_not_active", message: "Not active" }, 409);
      }
      if (url.endsWith("/api/v1/study/sessions/sess_1") && method === "GET") {
        return jsonResponse(makeSession({ status: "abandoned" }));
      }
      return jsonResponse({ code: "not_found", message: "Not found" }, 404);
    });
    const { queryClient, wrapper } = setup(fetchMock);
    const invalidateSpy = vi.spyOn(queryClient, "invalidateQueries");
    const refetchSpy = vi.spyOn(queryClient, "refetchQueries");

    const { result } = renderHook(() => useRecordCardResultMutation("sess_1"), { wrapper });
    await act(async () => {
      await result.current.mutateAsync({
        cardId: "c1",
        input: { outcome: "correct", overridden: false, durationMs: 1200, attemptKey: "k1" },
      });
    });
    expect(invalidateSpy).toHaveBeenCalledWith({
      queryKey: studyKeys.lists(),
      refetchType: "none",
    });

    phase = "not_active";
    await act(async () => {
      await expect(
        result.current.mutateAsync({
          cardId: "c1",
          input: { outcome: "correct", overridden: false, durationMs: 1200, attemptKey: "k2" },
        }),
      ).rejects.toBeInstanceOf(ApiError);
    });
    await waitFor(() => {
      expect(refetchSpy).toHaveBeenCalledWith({
        queryKey: studyKeys.detail("sess_1"),
        exact: true,
      });
    });
  });
});
