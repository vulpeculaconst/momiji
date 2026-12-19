import type { CollectionDetailDTO } from "@momiji/core/api";
import { collectionKeys } from "@momiji/core/collections";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { useApiClient } from "../api/ApiClientProvider.js";

export type DeletableCollection = Pick<CollectionDetailDTO, "id" | "title" | "parentId">;

export interface UseDeleteCollectionOptions {
  /**
   * Called after a successful delete once list (and parent detail) caches are invalidated.
   * Platform shells inject navigation and toast feedback here.
   */
  onDeleted?: (deleted: DeletableCollection) => void;
}

/** Delete mutation plus confirmation-dialog open state for a collection. */
export function useDeleteCollection(
  collection: DeletableCollection | undefined,
  { onDeleted }: UseDeleteCollectionOptions = {},
) {
  const apiClient = useApiClient();
  const queryClient = useQueryClient();
  const [open, setOpen] = useState(false);

  const mutation = useMutation({
    mutationFn: () => apiClient.collections.remove(collection?.id ?? ""),
    onSuccess: async () => {
      setOpen(false);
      await queryClient.invalidateQueries({ queryKey: collectionKeys.lists() });
      if (!collection) {
        return;
      }
      if (collection.parentId) {
        await queryClient.invalidateQueries({
          queryKey: collectionKeys.detail(collection.parentId),
        });
      }
      onDeleted?.(collection);
    },
  });

  const reset = mutation.reset;

  return {
    open,
    isPending: mutation.isPending,
    error: mutation.error,
    openConfirm: () => {
      reset();
      setOpen(true);
    },
    closeConfirm: () => {
      reset();
      setOpen(false);
    },
    confirmDelete: () => mutation.mutate(),
  };
}
