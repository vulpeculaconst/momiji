import {
  ApiError,
  type GradeSRSReviewResponseDTO,
  type MomijiApiClient,
  type SRSReviewQueueResponseDTO,
} from "@momiji/core/api";
import { srsKeys } from "@momiji/core/srs";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, renderHook } from "@testing-library/react";
import type { ReactNode } from "react";
import { describe, expect, it, vi } from "vitest";
import { ApiClientProvider } from "../api/ApiClientProvider.js";
import {
  isSRSConflictError,
  useGradeSRSReviewCardMutation,
  useRecordSRSLessonCardResultMutation,
} from "./useSRS.js";

function makeWrapper(queryClient: QueryClient, apiClient: MomijiApiClient) {
  return ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={queryClient}>
      <ApiClientProvider client={apiClient}>{children}</ApiClientProvider>
    </QueryClientProvider>
  );
}

describe("isSRSConflictError", () => {
  it("recognizes recoverable 409 SRS conflict codes", () => {
    for (const code of [
      "srs.card_stale",
      "srs.card_not_reviewable",
      "srs.lesson_session_not_active",
      "srs.lesson_card_not_current",
      "srs.lesson_card_already_resolved",
      "srs.lesson_quiz_not_started",
      "srs.session_incompatible",
    ]) {
      expect(isSRSConflictError(new ApiError({ status: 409, code, message: "conflict" }))).toBe(
        true,
      );
    }
  });

  it("ignores non-409 statuses and unrelated error codes", () => {
    expect(
      isSRSConflictError(
        new ApiError({ status: 422, code: "srs.card_stale", message: "validation" }),
      ),
    ).toBe(false);
    expect(
      isSRSConflictError(
        new ApiError({ status: 409, code: "study.card_not_current", message: "study" }),
      ),
    ).toBe(false);
    expect(isSRSConflictError(new Error("network"))).toBe(false);
  });
});

describe("SRS mutation cache coherence & 409 recovery", () => {
  it("immediately prunes the graded card from cached reviewQueues on success", async () => {
    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
    });
    const queueKey = srsKeys.reviewQueue({ limit: 50 });
    queryClient.setQueryData<SRSReviewQueueResponseDTO>(queueKey, {
      items: [
        {
          cardId: "card_1",
          entryId: "kan_1",
          entryKind: "kanji",
          facetKey: "meaning",
          fsrsState: "review",
          stability: 4,
          difficulty: 5,
          reps: 1,
          lapses: 0,
          step: 0,
          dueAt: "2026-12-29T12:00:00Z",
          lastReviewAt: null,
          buriedUntil: null,
          version: 1,
          originLocale: "en",
          intervalPreviews: {
            again: {
              rating: "again",
              nextState: "relearning",
              dueAt: "2026-12-29T12:10:00Z",
              intervalSeconds: 600,
            },
            hard: {
              rating: "hard",
              nextState: "review",
              dueAt: "2026-12-30T12:00:00Z",
              intervalSeconds: 86_400,
            },
            good: {
              rating: "good",
              nextState: "review",
              dueAt: "2027-01-02T12:00:00Z",
              intervalSeconds: 345_600,
            },
            easy: {
              rating: "easy",
              nextState: "review",
              dueAt: "2027-01-05T12:00:00Z",
              intervalSeconds: 604_800,
            },
          },
          cardType: "kanji_meaning",
          payload: {
            character: "火",
            strokeCount: 4,
            components: [],
            activeLocale: "en",
            resolvedMeaningLocale: "en",
            meanings: [{ text: "Fire", isPrimary: true, source: "base" }],
            userSynonyms: [],
            meaningMnemonic: null,
            meaningMnemonicLocale: "en",
            meaningMnemonicSource: "base",
            userMeaningMnemonic: null,
            deckNote: null,
          },
        },
      ],
      total: 1,
      buriedCount: 0,
      nextDueAt: null,
      asOf: "2026-12-29T12:00:00Z",
    });

    const receipt: GradeSRSReviewResponseDTO = {
      cardId: "card_1",
      reviewLogId: "log_1",
      fsrsState: "review",
      stability: 5,
      difficulty: 5,
      elapsedDays: 1,
      scheduledDays: 4,
      reps: 2,
      lapses: 0,
      step: 0,
      dueAt: "2027-01-02T12:00:00Z",
      lastReviewAt: "2026-12-29T12:00:00Z",
      version: 2,
      buriedSiblingCount: 0,
      nextDueAt: null,
      replayed: false,
    };

    const apiClient = {
      srs: { gradeReviewCard: vi.fn().mockResolvedValue(receipt) },
    } as unknown as MomijiApiClient;

    const { result } = renderHook(() => useGradeSRSReviewCardMutation(), {
      wrapper: makeWrapper(queryClient, apiClient),
    });

    await act(async () => {
      await result.current.mutateAsync({
        cardId: "card_1",
        body: { rating: "good", modality: "typed" },
      });
    });

    const cached = queryClient.getQueryData<SRSReviewQueueResponseDTO>(queueKey);
    expect(cached?.items).toHaveLength(0);
    expect(cached?.total).toBe(0);
  });

  it("refetches reviewQueues on 409 srs.card_stale and lesson detail on 409 srs.lesson_card_not_current", async () => {
    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
    });
    const refetchSpy = vi.spyOn(queryClient, "refetchQueries").mockResolvedValue();

    const apiClient = {
      srs: {
        gradeReviewCard: vi
          .fn()
          .mockRejectedValue(
            new ApiError({ status: 409, code: "srs.card_stale", message: "stale" }),
          ),
        recordLessonCardResult: vi
          .fn()
          .mockRejectedValue(
            new ApiError({ status: 409, code: "srs.lesson_card_not_current", message: "stale" }),
          ),
      },
    } as unknown as MomijiApiClient;

    const reviewHook = renderHook(() => useGradeSRSReviewCardMutation(), {
      wrapper: makeWrapper(queryClient, apiClient),
    });

    await act(async () => {
      await reviewHook.result.current
        .mutateAsync({ cardId: "card_1", body: { rating: "good", modality: "typed" } })
        .catch(() => {});
    });
    expect(refetchSpy).toHaveBeenCalledWith({ queryKey: srsKeys.reviewQueues() });

    const lessonHook = renderHook(() => useRecordSRSLessonCardResultMutation("lsess_1"), {
      wrapper: makeWrapper(queryClient, apiClient),
    });

    await act(async () => {
      await lessonHook.result.current
        .mutateAsync({ cardId: "lcard_1", body: { outcome: "correct" } })
        .catch(() => {});
    });
    expect(refetchSpy).toHaveBeenCalledWith({
      queryKey: srsKeys.lessonSessionDetail("lsess_1"),
      exact: true,
    });
  });
});
