import { overlayKeys } from "@momiji/core/overlays";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { apiClient } from "../../lib/api";
import { useToast } from "../../ui";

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
