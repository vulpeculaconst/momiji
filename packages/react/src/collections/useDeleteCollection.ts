import type { CollectionDetailDTO } from "@momiji/core/api";
import { collectionKeys } from "@momiji/core/collections";
import { srsKeys } from "@momiji/core/srs";
import { studyKeys } from "@momiji/core/study";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { useApiClient } from "../api/ApiClientProvider.js";

export type DeletableCollection = Pick<CollectionDetailDTO, "id" | "title" | "parentId">;

export interface UseDeleteCollectionOptions {
  /**
   * Called after a successful delete once list, parent detail, and SRS caches are invalidated.
   * Platform shells inject navigation and toast feedback here.
   */
  onDeleted?: (deleted: DeletableCollection) => void;
}

/**
 * Delete mutation plus confirmation-dialog open state for a collection.
 * Supports either a fixed `collection` prop or dynamic targets via `openConfirm(target)`.
 */
export function useDeleteCollection(
  collection?: DeletableCollection,
  { onDeleted }: UseDeleteCollectionOptions = {},
) {
  const apiClient = useApiClient();
  const queryClient = useQueryClient();
  const [open, setOpen] = useState(false);
  const [activeTarget, setActiveTarget] = useState<DeletableCollection | undefined>(collection);

  const mutation = useMutation<void, Error, DeletableCollection>({
    mutationFn: (target) => apiClient.collections.remove(target.id),
    onSuccess: async (_data, deleted) => {
      setOpen(false);
      queryClient.removeQueries({
        queryKey: collectionKeys.detail(deleted.id),
        exact: true,
      });
      const invalidations: Promise<unknown>[] = [
        queryClient.invalidateQueries({ queryKey: collectionKeys.lists() }),
        queryClient.invalidateQueries({ queryKey: srsKeys.enrollments() }),
        queryClient.invalidateQueries({ queryKey: srsKeys.cardsRoot() }),
        queryClient.invalidateQueries({ queryKey: srsKeys.summary() }),
        queryClient.invalidateQueries({ queryKey: srsKeys.deckSummaries() }),
        queryClient.invalidateQueries({ queryKey: srsKeys.lessonCandidatesRoot() }),
        queryClient.invalidateQueries({ queryKey: srsKeys.lessonSessionLists() }),
        queryClient.invalidateQueries({ queryKey: srsKeys.reviewQueues() }),
        queryClient.invalidateQueries({ queryKey: studyKeys.lists() }),
      ];
      if (deleted.parentId) {
        invalidations.push(
          queryClient.invalidateQueries({
            queryKey: collectionKeys.detail(deleted.parentId),
          }),
        );
      }
      await Promise.all(invalidations);
      onDeleted?.(deleted);
    },
  });

  const reset = mutation.reset;
  const resolvedTarget = activeTarget ?? collection;

  return {
    open,
    target: resolvedTarget,
    isPending: mutation.isPending,
    error: mutation.error,
    openConfirm: () => {
      reset();
      if (collection !== undefined) {
        setActiveTarget(collection);
      }
      setOpen(true);
    },
    openConfirmFor: (explicitTarget: DeletableCollection) => {
      reset();
      setActiveTarget(explicitTarget);
      setOpen(true);
    },
    closeConfirm: () => {
      reset();
      setOpen(false);
    },
    confirmDelete: () => {
      const target = activeTarget ?? collection;
      if (target) {
        mutation.mutate(target);
      }
    },
  };
}
