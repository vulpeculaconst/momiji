import type {
  GetSRSReviewQueueParams,
  ListSRSCardsParams,
  ListSRSLessonCandidatesParams,
  ListSRSLessonSessionsParams,
} from "../api/client.js";

/** TanStack Query key factory for FSRS-6 settings, enrollments, summaries, lessons, reviews, and cards. */
export const srsKeys = {
  all: ["srs"] as const,
  settings: () => [...srsKeys.all, "settings"] as const,
  summary: () => [...srsKeys.all, "summary"] as const,
  deckSummaries: () => [...srsKeys.all, "deckSummary"] as const,
  deckSummary: (collectionId: string) => [...srsKeys.deckSummaries(), collectionId] as const,
  enrollments: () => [...srsKeys.all, "enrollments"] as const,
  lessonCandidatesRoot: () => [...srsKeys.all, "lessonCandidates"] as const,
  lessonCandidates: (params: ListSRSLessonCandidatesParams = {}) =>
    [...srsKeys.lessonCandidatesRoot(), params] as const,
  lessonSessions: () => [...srsKeys.all, "lessonSessions"] as const,
  lessonSessionLists: () => [...srsKeys.lessonSessions(), "list"] as const,
  lessonSessionList: (params: ListSRSLessonSessionsParams = {}) =>
    [...srsKeys.lessonSessionLists(), params] as const,
  activeLessonSessions: (collectionId?: string) =>
    collectionId !== undefined && collectionId !== ""
      ? ([...srsKeys.lessonSessionLists(), { status: "active", collectionId }] as const)
      : ([...srsKeys.lessonSessionLists(), { status: "active" }] as const),
  lessonSessionDetails: () => [...srsKeys.lessonSessions(), "detail"] as const,
  lessonSessionDetail: (sessionId: string) =>
    [...srsKeys.lessonSessionDetails(), sessionId] as const,
  reviewQueues: () => [...srsKeys.all, "reviewQueue"] as const,
  reviewQueue: (params: GetSRSReviewQueueParams = {}) =>
    [...srsKeys.reviewQueues(), params] as const,
  cardsRoot: () => [...srsKeys.all, "cards"] as const,
  cards: (params: ListSRSCardsParams = {}) => [...srsKeys.cardsRoot(), params] as const,
} as const;
