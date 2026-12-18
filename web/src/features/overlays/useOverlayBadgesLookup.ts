import type { OverlayBadgeDTO } from "@momiji/core/api";
import { OVERLAY_LIMITS, overlayKeys } from "@momiji/core/overlays";
import { useQueries } from "@tanstack/react-query";
import { useMemo } from "react";
import { apiClient } from "../../lib/api";

export function useOverlayBadgesLookup(entryIds: readonly string[], enabled: boolean) {
  const chunks = useMemo(() => {
    const unique = Array.from(new Set(entryIds.filter(Boolean)));
    unique.sort();
    const batches: string[][] = [];
    for (let i = 0; i < unique.length; i += OVERLAY_LIMITS.maxLookupEntryIds) {
      batches.push(unique.slice(i, i + OVERLAY_LIMITS.maxLookupEntryIds));
    }
    return batches;
  }, [entryIds]);

  return useQueries({
    queries: chunks.map((chunk) => ({
      queryKey: overlayKeys.badgeBatch(chunk),
      enabled: Boolean(enabled && chunk.length > 0),
      queryFn: ({ signal }: { signal: AbortSignal }) =>
        apiClient.overlays.lookup({ entryIds: chunk }, { signal }),
    })),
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
