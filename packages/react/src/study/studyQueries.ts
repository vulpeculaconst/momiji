import type { ListStudySessionsParams, MomijiApiClient } from "@momiji/core/api";
import { studyKeys } from "@momiji/core/study";
import { queryOptions } from "@tanstack/react-query";

/** Query options for fetching a single ad-hoc study session detail payload. */
export function studySessionDetailQueryOptions(
  client: MomijiApiClient,
  sessionId: string | undefined,
  enabled = true,
) {
  return queryOptions({
    queryKey: studyKeys.detail(sessionId ?? ""),
    enabled: Boolean(enabled && sessionId),
    queryFn: ({ signal }) => client.study.get(sessionId ?? "", { signal }),
  });
}

/** Query options for listing study sessions with optional status/source/limit filters. */
export function studySessionListQueryOptions(
  client: MomijiApiClient,
  params: ListStudySessionsParams = {},
  enabled = true,
) {
  return queryOptions({
    queryKey: studyKeys.list(params),
    enabled: Boolean(enabled),
    queryFn: ({ signal }) => client.study.list(params, { signal }),
  });
}

/** Query options for listing active study sessions, optionally scoped to a source deck. */
export function activeDeckStudySessionsQueryOptions(
  client: MomijiApiClient,
  sourceCollectionId?: string,
  enabled = true,
) {
  const params: ListStudySessionsParams =
    sourceCollectionId !== undefined && sourceCollectionId !== ""
      ? { status: "active", sourceCollectionId }
      : { status: "active" };

  return queryOptions({
    queryKey: studyKeys.active(sourceCollectionId),
    enabled: Boolean(enabled),
    queryFn: ({ signal }) => client.study.list(params, { signal }),
  });
}
