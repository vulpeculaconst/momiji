import type { MomijiApiClient } from "@momiji/core/api";
import {
  authKeys,
  isClearableUserQuery,
  isUnauthorizedError,
  type MeProfile,
} from "@momiji/core/auth";
import { type QueryClient, queryOptions } from "@tanstack/react-query";

export const AUTH_STATUS_QUERY_KEY = authKeys.status;
export const ME_QUERY_KEY = authKeys.me;

/** Cancels and removes cached user/session/admin queries while preserving `AUTH_STATUS_QUERY_KEY` and `ME_QUERY_KEY` observers. */
export function clearUserQueries(queryClient: QueryClient): void {
  void queryClient.cancelQueries({ predicate: isClearableUserQuery });
  queryClient.removeQueries({ predicate: isClearableUserQuery });
}

export function authStatusQueryOptions(client: MomijiApiClient) {
  return queryOptions({
    queryKey: authKeys.status,
    queryFn: ({ signal }) => client.auth.status({ signal }),
    staleTime: 30_000,
    retry: false,
  });
}

export function meQueryOptions(client: MomijiApiClient, options?: { enabled?: boolean }) {
  return queryOptions<MeProfile | null>({
    queryKey: authKeys.me,
    ...(options?.enabled !== undefined ? { enabled: options.enabled } : {}),
    retry: false,
    queryFn: async ({ signal }) => {
      try {
        return await client.me.get({ signal });
      } catch (err) {
        if (isUnauthorizedError(err)) {
          return null;
        }
        throw err;
      }
    },
  });
}
