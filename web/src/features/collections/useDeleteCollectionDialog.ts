import type { CollectionDetailDTO } from "@momiji/core/api";
import { type DeletableCollection, useDeleteCollection } from "@momiji/react/collections";
import { useTranslation } from "react-i18next";
import { useNavigate } from "react-router";
import { useToast } from "../../ui";

export interface UseDeleteCollectionDialogOptions {
  /** Navigate away to parent or `/decks` after deleting. Set `false` on the `/decks` hub to preserve URL filters. */
  navigateOnDelete?: boolean;
  /** Optional callback invoked after cache invalidation and toast feedback. */
  onAfterDelete?: (deleted: DeletableCollection) => void;
}

/** Wires the shared delete-collection hook to web toast feedback and optional router navigation. */
export function useDeleteCollectionDialog(
  collection?: Pick<CollectionDetailDTO, "id" | "title" | "parentId">,
  { navigateOnDelete = true, onAfterDelete }: UseDeleteCollectionDialogOptions = {},
) {
  const { t } = useTranslation(["collections", "common"]);
  const navigate = useNavigate();
  const toast = useToast();

  return useDeleteCollection(collection, {
    onDeleted: (deleted) => {
      if (deleted.title) {
        toast.show(
          t("collections:delete_dialog.deleted_toast", { title: deleted.title }),
          "success",
        );
      }
      onAfterDelete?.(deleted);
      if (navigateOnDelete) {
        if (deleted.parentId) {
          void navigate(`/decks/${encodeURIComponent(deleted.parentId)}`, { replace: true });
        } else {
          void navigate("/decks", { replace: true });
        }
      }
    },
  });
}
