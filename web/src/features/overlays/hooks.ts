import {
  ApiError,
  type OverlayBadgeDTO,
  type OverlayDTO,
  type PatchOverlayInput,
} from "@momiji/core/api";
import { collectionKeys } from "@momiji/core/collections";
import { OVERLAY_LIMITS, overlayKeys } from "@momiji/core/overlays";
import { useMutation, useQueries, useQuery, useQueryClient } from "@tanstack/react-query";
import { useMemo } from "react";
import { useTranslation } from "react-i18next";
import { apiClient } from "../../lib/api";
import { useToast } from "../../ui";

export function useEntryOverlay(entryId: string | undefined, enabled: boolean) {
  return useQuery({
    queryKey: overlayKeys.detail(entryId ?? ""),
    enabled: Boolean(enabled && entryId),
    queryFn: ({ signal }) => apiClient.overlays.get(entryId ?? "", { signal }),
  });
}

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

export function useOverlayTags(enabled: boolean) {
  return useQuery({
    queryKey: overlayKeys.tags(),
    enabled,
    queryFn: ({ signal }) => apiClient.overlays.listTags({ signal }),
  });
}

export function usePatchOverlayMutation(entryId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (body: PatchOverlayInput) => apiClient.overlays.patch(entryId, body),
    onMutate: async (body) => {
      if (
        body.readingSelectionMode === undefined &&
        body.readingRules === undefined &&
        body.bookmarked === undefined
      ) {
        return undefined;
      }
      const key = overlayKeys.detail(entryId);
      await queryClient.cancelQueries({ queryKey: key });
      const previous = queryClient.getQueryData<OverlayDTO>(key);
      if (previous) {
        queryClient.setQueryData<OverlayDTO>(key, {
          ...previous,
          ...(body.readingSelectionMode !== undefined
            ? { readingSelectionMode: body.readingSelectionMode }
            : {}),
          ...(body.readingRules !== undefined ? { readingRules: body.readingRules } : {}),
          ...(body.bookmarked !== undefined ? { bookmarked: body.bookmarked } : {}),
        });
      }
      return { previous };
    },
    onError: (_err, _vars, context) => {
      if (context?.previous) {
        queryClient.setQueryData(overlayKeys.detail(entryId), context.previous);
      }
    },
    onSuccess: (updated) => {
      queryClient.setQueryData(overlayKeys.detail(entryId), updated);
      void queryClient.invalidateQueries({ queryKey: overlayKeys.lists() });
      void queryClient.invalidateQueries({ queryKey: overlayKeys.tags() });
      void queryClient.invalidateQueries({ queryKey: overlayKeys.badges() });
      void queryClient.invalidateQueries({ queryKey: [...collectionKeys.all, "effectiveItem"] });
    },
  });
}

export function useToggleBookmarkMutation() {
  const queryClient = useQueryClient();
  const toast = useToast();
  const { t } = useTranslation("overlays");

  return useMutation({
    mutationFn: ({ entryId, nextBookmarked }: { entryId: string; nextBookmarked: boolean }) =>
      apiClient.overlays.patch(entryId, { bookmarked: nextBookmarked }),
    onSuccess: (updated, vars) => {
      queryClient.setQueryData(overlayKeys.detail(vars.entryId), updated);
      void queryClient.invalidateQueries({ queryKey: overlayKeys.lists() });
      void queryClient.invalidateQueries({ queryKey: overlayKeys.badges() });
      toast.show(
        vars.nextBookmarked ? t("bookmark.saved_toast") : t("bookmark.removed_toast"),
        "success",
      );
    },
  });
}

export function isNotFoundError(err: unknown): boolean {
  return err instanceof ApiError && err.status === 404;
}
