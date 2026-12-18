import type { MomijiApiClient, OverlayBadgeDTO } from "@momiji/core/api";
import type { LocaleCode } from "@momiji/core/i18n";
import {
  chunkOverlayEntryIds,
  OVERLAY_LIST_PAGE_SIZE,
  type OverlayFilterState,
  overlayKeys,
  toOverlayListParams,
} from "@momiji/core/overlays";
import {
  infiniteQueryOptions,
  queryOptions,
  useInfiniteQuery,
  useQueries,
  useQuery,
} from "@tanstack/react-query";
import { useMemo } from "react";
import { useApiClient } from "../api/ApiClientProvider.js";

export function overlayDetailQueryOptions(
  client: MomijiApiClient,
  entryId: string | undefined,
  enabled = true,
) {
  return queryOptions({
    queryKey: overlayKeys.detail(entryId ?? ""),
    enabled: Boolean(enabled && entryId),
    queryFn: ({ signal }) => client.overlays.get(entryId ?? "", { signal }),
  });
}

export function useEntryOverlay(entryId: string | undefined, enabled = true) {
  const apiClient = useApiClient();
  return useQuery(overlayDetailQueryOptions(apiClient, entryId, enabled));
}

export function overlayTagsQueryOptions(client: MomijiApiClient, enabled = true) {
  return queryOptions({
    queryKey: overlayKeys.tags(),
    enabled,
    queryFn: ({ signal }) => client.overlays.listTags({ signal }),
  });
}

export function useOverlayTags(enabled = true) {
  const apiClient = useApiClient();
  return useQuery(overlayTagsQueryOptions(apiClient, enabled));
}

export function overlayBadgesQueryOptions(
  client: MomijiApiClient,
  entryIds: readonly string[],
  enabled = true,
) {
  const normalized = Array.from(new Set(entryIds.filter(Boolean))).sort();
  return queryOptions({
    queryKey: overlayKeys.badgeBatch(normalized),
    enabled: Boolean(enabled && normalized.length > 0),
    queryFn: ({ signal }) => client.overlays.lookup({ entryIds: normalized }, { signal }),
  });
}

export function useOverlayBadgesLookup(entryIds: readonly string[], enabled = true) {
  const apiClient = useApiClient();
  const chunks = useMemo(() => chunkOverlayEntryIds(entryIds), [entryIds]);

  return useQueries({
    queries: chunks.map((chunk) => overlayBadgesQueryOptions(apiClient, chunk, enabled)),
    combine: (results) => {
      const badgeMap = new Map<string, OverlayBadgeDTO>();
      for (const result of results) {
        for (const item of result.data?.items ?? []) {
          badgeMap.set(item.entryId, item);
        }
      }
      return {
        badgeMap,
        isPending: results.some((r) => r.isPending),
        isFetching: results.some((r) => r.isFetching),
        isError: results.some((r) => r.isError),
        error: results.find((r) => r.error)?.error ?? null,
      };
    },
  });
}

export function overlayListInfiniteOptions(
  client: MomijiApiClient,
  filters: OverlayFilterState,
  locale: LocaleCode,
  limit: number = OVERLAY_LIST_PAGE_SIZE,
) {
  const listParams = toOverlayListParams(filters, locale, undefined, limit);
  return infiniteQueryOptions({
    queryKey: overlayKeys.list(listParams),
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam, signal }) =>
      client.overlays.list(toOverlayListParams(filters, locale, pageParam, limit), { signal }),
    getNextPageParam: (lastPage) => lastPage.nextCursor || undefined,
  });
}

export function useOverlayListQuery(
  filters: OverlayFilterState,
  locale: LocaleCode,
  limit: number = OVERLAY_LIST_PAGE_SIZE,
) {
  const apiClient = useApiClient();
  return useInfiniteQuery(overlayListInfiniteOptions(apiClient, filters, locale, limit));
}
