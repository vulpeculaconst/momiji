import type { AdminInviteListParams, MomijiApiClient } from "@momiji/core/api";
import { type AdminUserListFilters, adminKeys, authKeys } from "@momiji/core/auth";
import {
  infiniteQueryOptions,
  queryOptions,
  useInfiniteQuery,
  useQuery,
} from "@tanstack/react-query";
import { useApiClient } from "../api/ApiClientProvider.js";

export const ADMIN_CONFIG_QUERY_KEY = adminKeys.config;
export const ADMIN_USERS_QUERY_KEY = adminKeys.users;
export const ADMIN_INVITES_QUERY_KEY = adminKeys.invites;
export const ME_SESSIONS_QUERY_KEY = authKeys.sessions;

export function adminConfigQueryOptions(client: MomijiApiClient) {
  return queryOptions({
    queryKey: adminKeys.config,
    queryFn: ({ signal }) => client.admin.getConfig({ signal }),
    staleTime: Number.POSITIVE_INFINITY,
  });
}

export function useAdminConfigQuery() {
  const apiClient = useApiClient();
  return useQuery(adminConfigQueryOptions(apiClient));
}

export function adminUsersInfiniteOptions(
  client: MomijiApiClient,
  filters: AdminUserListFilters = {},
  limit = 20,
) {
  return infiniteQueryOptions({
    queryKey: adminKeys.userList(filters),
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam, signal }) =>
      client.admin.listUsers(
        {
          ...(filters.q ? { q: filters.q } : {}),
          ...(filters.role ? { role: filters.role } : {}),
          ...(filters.status ? { status: filters.status } : {}),
          ...(pageParam ? { cursor: pageParam } : {}),
          limit,
        },
        { signal },
      ),
    getNextPageParam: (lastPage) => lastPage.nextCursor || undefined,
  });
}

export function useAdminUsersQuery(filters: AdminUserListFilters = {}, limit = 20) {
  const apiClient = useApiClient();
  return useInfiniteQuery(adminUsersInfiniteOptions(apiClient, filters, limit));
}

export function adminInvitesQueryOptions(
  client: MomijiApiClient,
  params: AdminInviteListParams = { limit: 50 },
) {
  return queryOptions({
    queryKey: adminKeys.inviteList(params),
    queryFn: ({ signal }) => client.admin.listInvites(params, { signal }),
  });
}

export function useAdminInvitesQuery(params: AdminInviteListParams = { limit: 50 }) {
  const apiClient = useApiClient();
  return useQuery(adminInvitesQueryOptions(apiClient, params));
}

export function meSessionsQueryOptions(client: MomijiApiClient) {
  return queryOptions({
    queryKey: authKeys.sessions,
    queryFn: ({ signal }) => client.me.listSessions({ signal }),
  });
}

export function useMeSessionsQuery() {
  const apiClient = useApiClient();
  return useQuery(meSessionsQueryOptions(apiClient));
}
