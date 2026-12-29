import type {
  GetSRSReviewQueueParams,
  ListSRSCardsParams,
  ListSRSLessonCandidatesParams,
  ListSRSLessonSessionsParams,
  MomijiApiClient,
} from "@momiji/core/api";
import { srsKeys } from "@momiji/core/srs";
import { queryOptions } from "@tanstack/react-query";

/** Query options for reading the learner's persisted or default SRS settings. */
export function srsSettingsQueryOptions(client: MomijiApiClient, enabled = true) {
  return queryOptions({
    queryKey: srsKeys.settings(),
    enabled: Boolean(enabled),
    queryFn: ({ signal }) => client.srs.getSettings({ signal }),
  });
}

/** Query options for the global Home SRS summary and enrolled deck coverages. */
export function srsSummaryQueryOptions(client: MomijiApiClient, enabled = true) {
  return queryOptions({
    queryKey: srsKeys.summary(),
    enabled: Boolean(enabled),
    queryFn: ({ signal }) => client.srs.getSummary({ signal }),
  });
}

/** Query options for a single accessible deck tree's SRS coverage summary. */
export function srsDeckSummaryQueryOptions(
  client: MomijiApiClient,
  collectionId: string | undefined,
  enabled = true,
) {
  return queryOptions({
    queryKey: srsKeys.deckSummary(collectionId ?? ""),
    enabled: Boolean(enabled && collectionId),
    queryFn: ({ signal }) => client.srs.getDeckSummary(collectionId ?? "", { signal }),
  });
}

/** Query options for listing the learner's enrolled root decks in priority order. */
export function srsEnrollmentsQueryOptions(client: MomijiApiClient, enabled = true) {
  return queryOptions({
    queryKey: srsKeys.enrollments(),
    enabled: Boolean(enabled),
    queryFn: ({ signal }) => client.srs.listEnrollments({ signal }),
  });
}

/** Query options for prerequisite-filtered lesson candidates and optional locked entries. */
export function srsLessonCandidatesQueryOptions(
  client: MomijiApiClient,
  params: ListSRSLessonCandidatesParams = {},
  enabled = true,
) {
  return queryOptions({
    queryKey: srsKeys.lessonCandidates(params),
    enabled: Boolean(enabled),
    queryFn: ({ signal }) => client.srs.listLessonCandidates(params, { signal }),
  });
}

/** Query options for listing non-expired SRS lesson sessions. */
export function srsLessonSessionListQueryOptions(
  client: MomijiApiClient,
  params: ListSRSLessonSessionsParams = {},
  enabled = true,
) {
  return queryOptions({
    queryKey: srsKeys.lessonSessionList(params),
    enabled: Boolean(enabled),
    queryFn: ({ signal }) => client.srs.listLessonSessions(params, { signal }),
  });
}

/** Query options for listing active SRS lesson sessions, optionally scoped to a deck. */
export function activeSRSLessonSessionsQueryOptions(
  client: MomijiApiClient,
  collectionId?: string,
  enabled = true,
) {
  const params: ListSRSLessonSessionsParams =
    collectionId !== undefined && collectionId !== ""
      ? { status: "active", collectionId }
      : { status: "active" };
  return queryOptions({
    queryKey: srsKeys.activeLessonSessions(collectionId),
    enabled: Boolean(enabled),
    queryFn: ({ signal }) => client.srs.listLessonSessions(params, { signal }),
  });
}

/** Query options for fetching a single SRS lesson session detail payload. */
export function srsLessonSessionDetailQueryOptions(
  client: MomijiApiClient,
  sessionId: string | undefined,
  enabled = true,
) {
  return queryOptions({
    queryKey: srsKeys.lessonSessionDetail(sessionId ?? ""),
    enabled: Boolean(enabled && sessionId),
    queryFn: ({ signal }) => client.srs.getLessonSession(sessionId ?? "", { signal }),
  });
}

/** Query options for fetching the due SRS review queue. */
export function srsReviewQueueQueryOptions(
  client: MomijiApiClient,
  params: GetSRSReviewQueueParams = {},
  enabled = true,
) {
  return queryOptions({
    queryKey: srsKeys.reviewQueue(params),
    enabled: Boolean(enabled),
    queryFn: ({ signal }) => client.srs.getReviewQueue(params, { signal }),
  });
}

/** Query options for listing the learner's canonical SRS cards. */
export function srsCardsQueryOptions(
  client: MomijiApiClient,
  params: ListSRSCardsParams = {},
  enabled = true,
) {
  return queryOptions({
    queryKey: srsKeys.cards(params),
    enabled: Boolean(enabled),
    queryFn: ({ signal }) => client.srs.listCards(params, { signal }),
  });
}
