import {
  ApiError,
  type CollectionContentOverlayDTO,
  type CreateStudySessionInput,
  type RecordCardResultInput,
  type StudySessionDetailDTO,
  type UpdateStudySessionInput,
} from "@momiji/core/api";
import { collectionKeys } from "@momiji/core/collections";
import type { LocaleCode } from "@momiji/core/i18n";
import { buildDeckOverlayWithAddedSynonym, studyKeys } from "@momiji/core/study";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useApiClient } from "../api/ApiClientProvider.js";
import {
  activeDeckStudySessionsQueryOptions,
  studySessionDetailQueryOptions,
} from "./studyQueries.js";

const STUDY_CONFLICT_CODES = new Set(["study.card_not_current", "study.card_already_resolved"]);

/** Returns true for stale-card 409 conflicts recoverable by refetching the session detail. */
export function isStudyConflictError(error: unknown): boolean {
  return error instanceof ApiError && error.status === 409 && STUDY_CONFLICT_CODES.has(error.code);
}

export interface RecordCardResultVariables {
  cardId: string;
  input: RecordCardResultInput;
}

export interface AddDeckStudySynonymVariables {
  collectionId: string;
  entryId: string;
  locale: LocaleCode;
  synonym: string;
}

/** Fetches a single ad-hoc study session by ID. */
export function useStudySessionQuery(sessionId: string | undefined, enabled = true) {
  const apiClient = useApiClient();
  return useQuery(studySessionDetailQueryOptions(apiClient, sessionId, enabled));
}

/** Fetches active study sessions, optionally scoped to a single source collection. */
export function useActiveStudySessionsQuery(sourceCollectionId?: string, enabled = true) {
  const apiClient = useApiClient();
  return useQuery(activeDeckStudySessionsQueryOptions(apiClient, sourceCollectionId, enabled));
}

/** Creates an ad-hoc study session, seeds its detail cache, and invalidates session lists. */
export function useCreateStudySessionMutation() {
  const apiClient = useApiClient();
  const queryClient = useQueryClient();

  return useMutation<StudySessionDetailDTO, Error, CreateStudySessionInput>({
    mutationFn: (body) => apiClient.study.create(body),
    onSuccess: (created) => {
      queryClient.setQueryData(studyKeys.detail(created.id), created);
      void queryClient.invalidateQueries({ queryKey: studyKeys.lists() });
    },
  });
}

/** Updates mutable study session settings and refreshes the detail cache from the response. */
export function useUpdateStudySettingsMutation(sessionId: string) {
  const apiClient = useApiClient();
  const queryClient = useQueryClient();

  return useMutation<StudySessionDetailDTO, Error, UpdateStudySessionInput>({
    mutationFn: (body) => apiClient.study.updateSettings(sessionId, body),
    onSuccess: (updated) => {
      queryClient.setQueryData(studyKeys.detail(sessionId), updated);
    },
  });
}

/**
 * Records a settled card result, updates the session detail cache, invalidates session lists
 * on status transitions or completion, and refetches session detail on 409 stale-card conflicts.
 */
export function useRecordCardResultMutation(sessionId: string) {
  const apiClient = useApiClient();
  const queryClient = useQueryClient();

  return useMutation<StudySessionDetailDTO, Error, RecordCardResultVariables>({
    mutationFn: ({ cardId, input }) => apiClient.study.recordResult(sessionId, cardId, input),
    onSuccess: (updated) => {
      const previous = queryClient.getQueryData<StudySessionDetailDTO>(studyKeys.detail(sessionId));
      queryClient.setQueryData(studyKeys.detail(sessionId), updated);
      if (
        updated.status !== "active" ||
        (previous !== undefined && previous.status !== updated.status)
      ) {
        void queryClient.invalidateQueries({ queryKey: studyKeys.lists() });
      } else {
        void queryClient.invalidateQueries({ queryKey: studyKeys.lists(), refetchType: "none" });
      }
    },
    onError: async (error) => {
      const isSessionNotActive =
        error instanceof ApiError &&
        error.status === 409 &&
        error.code === "study.session_not_active";
      if (isStudyConflictError(error) || isSessionNotActive) {
        await queryClient.refetchQueries({
          queryKey: studyKeys.detail(sessionId),
          exact: true,
        });
      }
    },
  });
}

/** Abandons an active study session, updates its detail cache, and invalidates session lists. */
export function useAbandonStudySessionMutation() {
  const apiClient = useApiClient();
  const queryClient = useQueryClient();

  return useMutation<StudySessionDetailDTO, Error, string>({
    mutationFn: (sessionId) => apiClient.study.abandon(sessionId),
    onSuccess: (updated) => {
      queryClient.setQueryData(studyKeys.detail(updated.id), updated);
      void queryClient.invalidateQueries({ queryKey: studyKeys.lists() });
    },
  });
}

/** Deletes a study session, removes its detail cache entry, and invalidates session lists. */
export function useDeleteStudySessionMutation() {
  const apiClient = useApiClient();
  const queryClient = useQueryClient();

  return useMutation<void, Error, string>({
    mutationFn: (sessionId) => apiClient.study.delete(sessionId),
    onSuccess: (_data, sessionId) => {
      queryClient.removeQueries({ queryKey: studyKeys.detail(sessionId), exact: true });
      void queryClient.invalidateQueries({ queryKey: studyKeys.lists() });
    },
  });
}

/**
 * Adds a synonym to a deck item's content overlay by fetching the effective item, merging via
 * {@link buildDeckOverlayWithAddedSynonym}, writing the full overlay back, and invalidating
 * collection effective-item, item-list, and detail caches.
 */
export function useAddDeckStudySynonymMutation() {
  const apiClient = useApiClient();
  const queryClient = useQueryClient();

  return useMutation<CollectionContentOverlayDTO, Error, AddDeckStudySynonymVariables>({
    mutationFn: async ({ collectionId, entryId, locale, synonym }) => {
      const effective = await apiClient.collections.getEffectiveItem(collectionId, entryId, {
        locale,
      });
      const payload = buildDeckOverlayWithAddedSynonym(effective, effective.activeLocale, synonym);
      return apiClient.collections.updateItemOverlay(collectionId, entryId, payload);
    },
    onSuccess: async (_data, { collectionId, entryId }) => {
      await Promise.all([
        queryClient.invalidateQueries({
          queryKey: collectionKeys.effectiveItem(collectionId, entryId),
        }),
        queryClient.invalidateQueries({
          queryKey: collectionKeys.items(collectionId),
        }),
        queryClient.invalidateQueries({
          queryKey: collectionKeys.detail(collectionId),
        }),
      ]);
    },
  });
}
