import {
  ApiError,
  type CreateSRSLessonSessionInput,
  type DeleteSRSEnrollmentParams,
  type GetSRSReviewQueueParams,
  type GradeSRSReviewInput,
  type GradeSRSReviewResponseDTO,
  type ListSRSCardsParams,
  type ListSRSLessonCandidatesParams,
  type OverlayDTO,
  type PatchOverlayInput,
  type PatchSRSEnrollmentInput,
  type RecordSRSLessonCardResultInput,
  type SRSCardSummaryDTO,
  type SRSEnrollmentDTO,
  type SRSLessonSessionDetailDTO,
  type SRSReviewQueueResponseDTO,
  type SRSSettingsDTO,
  type SRSTriageResultDTO,
  type TriageSRSLessonsInput,
  type UpdateSRSCardInput,
  type UpdateSRSLessonSessionInput,
  type UpdateSRSSettingsInput,
  type UpsertSRSEnrollmentInput,
} from "@momiji/core/api";
import { overlayKeys } from "@momiji/core/overlays";
import {
  applyUserOverlayToSRSLessonSession,
  applyUserOverlayToSRSReviewQueue,
  srsKeys,
} from "@momiji/core/srs";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useApiClient } from "../api/ApiClientProvider.js";
import {
  activeSRSLessonSessionsQueryOptions,
  srsCardsQueryOptions,
  srsDeckSummaryQueryOptions,
  srsEnrollmentsQueryOptions,
  srsLessonCandidatesQueryOptions,
  srsLessonSessionDetailQueryOptions,
  srsReviewQueueQueryOptions,
  srsSettingsQueryOptions,
  srsSummaryQueryOptions,
} from "./srsQueries.js";

const SRS_CONFLICT_CODES = new Set([
  "srs.card_stale",
  "srs.card_not_reviewable",
  "srs.lesson_session_not_active",
  "srs.lesson_card_not_current",
  "srs.lesson_card_already_resolved",
  "srs.lesson_quiz_not_started",
  "srs.session_incompatible",
]);

/** Returns true for recoverable 409 SRS concurrency or session-state conflicts. */
export function isSRSConflictError(error: unknown): boolean {
  return error instanceof ApiError && error.status === 409 && SRS_CONFLICT_CODES.has(error.code);
}

export interface UpsertSRSEnrollmentVariables {
  collectionId: string;
  body: UpsertSRSEnrollmentInput;
}

export interface UpdateSRSEnrollmentVariables {
  collectionId: string;
  body: PatchSRSEnrollmentInput;
}

export interface DeleteSRSEnrollmentVariables {
  collectionId: string;
  params?: DeleteSRSEnrollmentParams;
}

export interface RecordSRSLessonCardResultVariables {
  cardId: string;
  body: RecordSRSLessonCardResultInput;
}

export interface GradeSRSReviewCardVariables {
  cardId: string;
  body: GradeSRSReviewInput;
}

export interface UpdateSRSCardVariables {
  cardId: string;
  body: UpdateSRSCardInput;
}

export interface PatchSRSUserOverlayVariables {
  entryId: string;
  patch: Pick<PatchOverlayInput, "synonyms" | "meaningMnemonic" | "readingMnemonic">;
}

// =============================================================================
// Queries
// =============================================================================

export function useSRSSettingsQuery(enabled = true) {
  const apiClient = useApiClient();
  return useQuery(srsSettingsQueryOptions(apiClient, enabled));
}

export function useSRSSummaryQuery(enabled = true) {
  const apiClient = useApiClient();
  return useQuery(srsSummaryQueryOptions(apiClient, enabled));
}

export function useSRSDeckSummaryQuery(collectionId: string | undefined, enabled = true) {
  const apiClient = useApiClient();
  return useQuery(srsDeckSummaryQueryOptions(apiClient, collectionId, enabled));
}

export function useSRSEnrollmentsQuery(enabled = true) {
  const apiClient = useApiClient();
  return useQuery(srsEnrollmentsQueryOptions(apiClient, enabled));
}

export function useSRSLessonCandidatesQuery(
  params: ListSRSLessonCandidatesParams = {},
  enabled = true,
) {
  const apiClient = useApiClient();
  return useQuery(srsLessonCandidatesQueryOptions(apiClient, params, enabled));
}

export function useActiveSRSLessonSessionsQuery(collectionId?: string, enabled = true) {
  const apiClient = useApiClient();
  return useQuery(activeSRSLessonSessionsQueryOptions(apiClient, collectionId, enabled));
}

export function useSRSLessonSessionQuery(sessionId: string | undefined, enabled = true) {
  const apiClient = useApiClient();
  return useQuery(srsLessonSessionDetailQueryOptions(apiClient, sessionId, enabled));
}

export function useSRSReviewQueueQuery(params: GetSRSReviewQueueParams = {}, enabled = true) {
  const apiClient = useApiClient();
  return useQuery(srsReviewQueueQueryOptions(apiClient, params, enabled));
}

export function useSRSCardsQuery(params: ListSRSCardsParams = {}, enabled = true) {
  const apiClient = useApiClient();
  return useQuery(srsCardsQueryOptions(apiClient, params, enabled));
}

// =============================================================================
// Mutations
// =============================================================================

function invalidateCoverageAndQueues(queryClient: ReturnType<typeof useQueryClient>) {
  void queryClient.invalidateQueries({ queryKey: srsKeys.summary() });
  void queryClient.invalidateQueries({ queryKey: srsKeys.deckSummaries() });
  void queryClient.invalidateQueries({ queryKey: srsKeys.lessonCandidatesRoot() });
  void queryClient.invalidateQueries({ queryKey: srsKeys.reviewQueues() });
}

export function useUpdateSRSSettingsMutation() {
  const apiClient = useApiClient();
  const queryClient = useQueryClient();

  return useMutation<SRSSettingsDTO, Error, UpdateSRSSettingsInput>({
    mutationFn: (body) => apiClient.srs.updateSettings(body),
    onSuccess: (updated) => {
      queryClient.setQueryData(srsKeys.settings(), updated);
      invalidateCoverageAndQueues(queryClient);
    },
  });
}

export function useUpsertSRSEnrollmentMutation() {
  const apiClient = useApiClient();
  const queryClient = useQueryClient();

  return useMutation<SRSEnrollmentDTO, Error, UpsertSRSEnrollmentVariables>({
    mutationFn: ({ collectionId, body }) => apiClient.srs.upsertEnrollment(collectionId, body),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: srsKeys.enrollments() });
      invalidateCoverageAndQueues(queryClient);
    },
  });
}

export function useUpdateSRSEnrollmentMutation() {
  const apiClient = useApiClient();
  const queryClient = useQueryClient();

  return useMutation<SRSEnrollmentDTO, Error, UpdateSRSEnrollmentVariables>({
    mutationFn: ({ collectionId, body }) => apiClient.srs.updateEnrollment(collectionId, body),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: srsKeys.enrollments() });
      invalidateCoverageAndQueues(queryClient);
    },
  });
}

export function useDeleteSRSEnrollmentMutation() {
  const apiClient = useApiClient();
  const queryClient = useQueryClient();

  return useMutation<void, Error, DeleteSRSEnrollmentVariables>({
    mutationFn: ({ collectionId, params }) => apiClient.srs.deleteEnrollment(collectionId, params),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: srsKeys.enrollments() });
      void queryClient.invalidateQueries({ queryKey: srsKeys.cardsRoot() });
      invalidateCoverageAndQueues(queryClient);
    },
  });
}

export function useTriageSRSLessonsMutation() {
  const apiClient = useApiClient();
  const queryClient = useQueryClient();

  return useMutation<SRSTriageResultDTO, Error, TriageSRSLessonsInput>({
    mutationFn: (body) => apiClient.srs.triageLessons(body),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: srsKeys.cardsRoot() });
      invalidateCoverageAndQueues(queryClient);
    },
  });
}

export function useCreateSRSLessonSessionMutation() {
  const apiClient = useApiClient();
  const queryClient = useQueryClient();

  return useMutation<SRSLessonSessionDetailDTO, Error, CreateSRSLessonSessionInput>({
    mutationFn: (body) => apiClient.srs.createLessonSession(body),
    onSuccess: (created) => {
      queryClient.setQueryData(srsKeys.lessonSessionDetail(created.id), created);
      void queryClient.invalidateQueries({ queryKey: srsKeys.lessonSessionLists() });
      void queryClient.invalidateQueries({ queryKey: srsKeys.summary() });
    },
  });
}

export function useUpdateSRSLessonSessionMutation(sessionId: string) {
  const apiClient = useApiClient();
  const queryClient = useQueryClient();

  return useMutation<SRSLessonSessionDetailDTO, Error, UpdateSRSLessonSessionInput>({
    mutationFn: (body) => apiClient.srs.updateLessonSession(sessionId, body),
    onSuccess: (updated) => {
      queryClient.setQueryData(srsKeys.lessonSessionDetail(sessionId), updated);
    },
  });
}

export function useStartSRSLessonQuizMutation(sessionId: string) {
  const apiClient = useApiClient();
  const queryClient = useQueryClient();

  return useMutation<SRSLessonSessionDetailDTO, Error, void>({
    mutationFn: () => apiClient.srs.startLessonQuiz(sessionId),
    onSuccess: (updated) => {
      queryClient.setQueryData(srsKeys.lessonSessionDetail(sessionId), updated);
    },
    onError: async (error) => {
      if (isSRSConflictError(error)) {
        await queryClient.refetchQueries({
          queryKey: srsKeys.lessonSessionDetail(sessionId),
          exact: true,
        });
      }
    },
  });
}

export function useRecordSRSLessonCardResultMutation(sessionId: string) {
  const apiClient = useApiClient();
  const queryClient = useQueryClient();

  return useMutation<SRSLessonSessionDetailDTO, Error, RecordSRSLessonCardResultVariables>({
    mutationFn: ({ cardId, body }) => apiClient.srs.recordLessonCardResult(sessionId, cardId, body),
    onSuccess: (updated) => {
      queryClient.setQueryData(srsKeys.lessonSessionDetail(sessionId), updated);
      if (updated.status !== "active") {
        void queryClient.invalidateQueries({ queryKey: srsKeys.lessonSessionLists() });
        void queryClient.invalidateQueries({ queryKey: srsKeys.cardsRoot() });
        invalidateCoverageAndQueues(queryClient);
      } else {
        void queryClient.invalidateQueries({
          queryKey: srsKeys.lessonSessionLists(),
          refetchType: "none",
        });
      }
    },
    onError: async (error) => {
      if (isSRSConflictError(error)) {
        await queryClient.refetchQueries({
          queryKey: srsKeys.lessonSessionDetail(sessionId),
          exact: true,
        });
      }
    },
  });
}

export function useAbandonSRSLessonSessionMutation() {
  const apiClient = useApiClient();
  const queryClient = useQueryClient();

  return useMutation<SRSLessonSessionDetailDTO, Error, string>({
    mutationFn: (sessionId) => apiClient.srs.abandonLessonSession(sessionId),
    onSuccess: (updated) => {
      queryClient.setQueryData(srsKeys.lessonSessionDetail(updated.id), updated);
      void queryClient.invalidateQueries({ queryKey: srsKeys.lessonSessionLists() });
      void queryClient.invalidateQueries({ queryKey: srsKeys.summary() });
    },
  });
}

export function useDeleteSRSLessonSessionMutation() {
  const apiClient = useApiClient();
  const queryClient = useQueryClient();

  return useMutation<void, Error, string>({
    mutationFn: (sessionId) => apiClient.srs.deleteLessonSession(sessionId),
    onSuccess: (_data, sessionId) => {
      queryClient.removeQueries({
        queryKey: srsKeys.lessonSessionDetail(sessionId),
        exact: true,
      });
      void queryClient.invalidateQueries({ queryKey: srsKeys.lessonSessionLists() });
      void queryClient.invalidateQueries({ queryKey: srsKeys.summary() });
    },
  });
}

export function useGradeSRSReviewCardMutation() {
  const apiClient = useApiClient();
  const queryClient = useQueryClient();

  return useMutation<GradeSRSReviewResponseDTO, Error, GradeSRSReviewCardVariables>({
    mutationFn: ({ cardId, body }) => apiClient.srs.gradeReviewCard(cardId, body),
    onSuccess: (_data, { cardId }) => {
      queryClient.setQueriesData<SRSReviewQueueResponseDTO>(
        { queryKey: srsKeys.reviewQueues() },
        (prev) =>
          prev
            ? {
                ...prev,
                items: prev.items.filter((item) => item.cardId !== cardId),
                total: Math.max(0, prev.total - 1),
              }
            : prev,
      );
      void queryClient.invalidateQueries({ queryKey: srsKeys.summary() });
      void queryClient.invalidateQueries({ queryKey: srsKeys.deckSummaries() });
      void queryClient.invalidateQueries({ queryKey: srsKeys.cardsRoot() });
      void queryClient.invalidateQueries({ queryKey: srsKeys.reviewQueues() });
    },
    onError: async (error) => {
      if (isSRSConflictError(error)) {
        await queryClient.refetchQueries({ queryKey: srsKeys.reviewQueues() });
      }
    },
  });
}

export function useUpdateSRSCardMutation() {
  const apiClient = useApiClient();
  const queryClient = useQueryClient();

  return useMutation<SRSCardSummaryDTO, Error, UpdateSRSCardVariables>({
    mutationFn: ({ cardId, body }) => apiClient.srs.updateCard(cardId, body),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: srsKeys.cardsRoot() });
      invalidateCoverageAndQueues(queryClient);
    },
  });
}

/** Patches personal synonyms or mnemonics inside a cached SRS lesson session without resetting UI state. */
export function usePatchSRSLessonUserOverlayMutation(sessionId: string) {
  const apiClient = useApiClient();
  const queryClient = useQueryClient();

  return useMutation<OverlayDTO, Error, PatchSRSUserOverlayVariables>({
    mutationFn: ({ entryId, patch }) => apiClient.overlays.patch(entryId, patch),
    onSuccess: (updated, { entryId }) => {
      if (sessionId) {
        queryClient.setQueryData<SRSLessonSessionDetailDTO>(
          srsKeys.lessonSessionDetail(sessionId),
          (prev) => (prev ? applyUserOverlayToSRSLessonSession(prev, entryId, updated) : prev),
        );
      }
      queryClient.setQueryData(overlayKeys.detail(entryId), updated);
      void queryClient.invalidateQueries({ queryKey: overlayKeys.lists() });
      void queryClient.invalidateQueries({ queryKey: overlayKeys.badges() });
    },
  });
}

/** Patches personal synonyms or mnemonics inside a cached SRS review queue without resetting UI state. */
export function usePatchSRSReviewUserOverlayMutation(params: GetSRSReviewQueueParams = {}) {
  const apiClient = useApiClient();
  const queryClient = useQueryClient();

  return useMutation<OverlayDTO, Error, PatchSRSUserOverlayVariables>({
    mutationFn: ({ entryId, patch }) => apiClient.overlays.patch(entryId, patch),
    onSuccess: (updated, { entryId }) => {
      queryClient.setQueryData<SRSReviewQueueResponseDTO>(srsKeys.reviewQueue(params), (prev) =>
        prev ? applyUserOverlayToSRSReviewQueue(prev, entryId, updated) : prev,
      );
      queryClient.setQueryData(overlayKeys.detail(entryId), updated);
      void queryClient.invalidateQueries({ queryKey: overlayKeys.lists() });
      void queryClient.invalidateQueries({ queryKey: overlayKeys.badges() });
    },
  });
}
