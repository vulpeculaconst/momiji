import { collectionKeys } from "@momiji/core/collections";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useApiClient } from "../api/ApiClientProvider.js";

export interface ToggleCollectionSubscriptionVariables {
  collectionId: string;
  subscribe: boolean;
}

/** Mutation hook subscribing or unsubscribing from a root collection and invalidating detail + list caches. */
export function useToggleCollectionSubscription() {
  const apiClient = useApiClient();
  const queryClient = useQueryClient();

  return useMutation<void, Error, ToggleCollectionSubscriptionVariables>({
    mutationFn: async ({ collectionId, subscribe }) => {
      if (subscribe) {
        await apiClient.collections.subscribe(collectionId);
      } else {
        await apiClient.collections.unsubscribe(collectionId);
      }
    },
    onSuccess: async (_data, { collectionId }) => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: collectionKeys.detail(collectionId) }),
        queryClient.invalidateQueries({ queryKey: collectionKeys.lists() }),
      ]);
    },
  });
}
