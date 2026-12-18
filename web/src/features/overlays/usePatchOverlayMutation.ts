import type { OverlayDTO, PatchOverlayInput } from "@momiji/core/api";
import { collectionKeys } from "@momiji/core/collections";
import { overlayKeys } from "@momiji/core/overlays";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "../../lib/api";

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
