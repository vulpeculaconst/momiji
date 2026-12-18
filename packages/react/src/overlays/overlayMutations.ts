import type { OverlayDTO, PatchOverlayInput } from "@momiji/core/api";
import { collectionKeys } from "@momiji/core/collections";
import { overlayKeys } from "@momiji/core/overlays";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useApiClient } from "../api/ApiClientProvider.js";

export interface UsePatchOverlayMutationOptions {
  onSuccess?: (updated: OverlayDTO, variables: PatchOverlayInput) => void;
  onError?: (error: unknown, variables: PatchOverlayInput) => void;
}

export function usePatchOverlayMutation(entryId: string, options?: UsePatchOverlayMutationOptions) {
  const apiClient = useApiClient();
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
    onError: (err, vars, context) => {
      if (context?.previous) {
        queryClient.setQueryData(overlayKeys.detail(entryId), context.previous);
      }
      options?.onError?.(err, vars);
    },
    onSuccess: (updated, vars) => {
      queryClient.setQueryData(overlayKeys.detail(entryId), updated);
      void queryClient.invalidateQueries({ queryKey: overlayKeys.lists() });
      void queryClient.invalidateQueries({ queryKey: overlayKeys.tags() });
      void queryClient.invalidateQueries({ queryKey: overlayKeys.badges() });
      void queryClient.invalidateQueries({ queryKey: [...collectionKeys.all, "effectiveItem"] });
      options?.onSuccess?.(updated, vars);
    },
  });
}

export interface ToggleBookmarkVariables {
  entryId: string;
  nextBookmarked: boolean;
}

export interface UseToggleBookmarkMutationOptions {
  onSuccess?: (updated: OverlayDTO, variables: ToggleBookmarkVariables) => void;
  onError?: (error: unknown, variables: ToggleBookmarkVariables) => void;
}

export function useToggleBookmarkMutation(options?: UseToggleBookmarkMutationOptions) {
  const apiClient = useApiClient();
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ entryId, nextBookmarked }: ToggleBookmarkVariables) =>
      apiClient.overlays.patch(entryId, { bookmarked: nextBookmarked }),
    onSuccess: (updated, vars) => {
      queryClient.setQueryData(overlayKeys.detail(vars.entryId), updated);
      void queryClient.invalidateQueries({ queryKey: overlayKeys.lists() });
      void queryClient.invalidateQueries({ queryKey: overlayKeys.badges() });
      options?.onSuccess?.(updated, vars);
    },
    onError: (err, vars) => {
      options?.onError?.(err, vars);
    },
  });
}
