import type { ListStudySessionsParams } from "../api/client.js";

/** TanStack Query key factory for ad-hoc study sessions. */
export const studyKeys = {
  all: ["study"] as const,
  lists: () => [...studyKeys.all, "list"] as const,
  list: (params: ListStudySessionsParams = {}) => [...studyKeys.lists(), params] as const,
  active: (sourceCollectionId?: string) =>
    sourceCollectionId !== undefined && sourceCollectionId !== ""
      ? ([...studyKeys.lists(), { status: "active", sourceCollectionId }] as const)
      : ([...studyKeys.lists(), { status: "active" }] as const),
  details: () => [...studyKeys.all, "detail"] as const,
  detail: (sessionId: string) => [...studyKeys.details(), sessionId] as const,
} as const;
