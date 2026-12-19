import type { CollectionDetailDTO } from "@momiji/core/api";
import { useDeleteCollection } from "@momiji/react/collections";
import { useTranslation } from "react-i18next";
import { useNavigate } from "react-router";
import { useToast } from "../../ui";

/** Wires the shared delete-collection hook to web toast feedback and router navigation. */
export function useDeleteCollectionDialog(
  collection: Pick<CollectionDetailDTO, "id" | "title" | "parentId"> | undefined,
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
      if (deleted.parentId) {
        void navigate(`/decks/${encodeURIComponent(deleted.parentId)}`, { replace: true });
      } else {
        void navigate("/decks", { replace: true });
      }
    },
  });
}
