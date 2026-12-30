import type {
  DeckExportDTO,
  DeckImportResultDTO,
  ExportCollectionParams,
  ImportCollectionInput,
  MomijiApiClient,
} from "@momiji/core/api";
import { collectionKeys } from "@momiji/core/collections";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useOptionalApiClient } from "../api/ApiClientProvider.js";

export interface ExportCollectionVariables extends ExportCollectionParams {
  collectionId: string;
}

function useResolvedApiClient(explicit?: MomijiApiClient): MomijiApiClient {
  const fromContext = useOptionalApiClient();
  const client = explicit ?? fromContext;
  if (!client) {
    throw new Error("useApiClient must be used inside ApiClientProvider");
  }
  return client;
}

/**
 * Mutation hook exporting a collection subtree as a portable `momiji.deck.v1` JSON document.
 * Accepts an explicit `MomijiApiClient` or falls back to `ApiClientProvider`.
 */
export function useExportCollection(apiClient?: MomijiApiClient) {
  const client = useResolvedApiClient(apiClient);

  return useMutation<DeckExportDTO, Error, ExportCollectionVariables>({
    mutationFn: ({ collectionId, includeNotes }) =>
      client.collections.export(
        collectionId,
        includeNotes !== undefined ? { includeNotes } : undefined,
      ),
  });
}

/**
 * Mutation hook importing a portable `momiji.deck.v1` deck payload as a new root or nested deck.
 * Invalidates collection lists and, for nested imports, parent and ancestor collection details.
 */
export function useImportCollection(apiClient?: MomijiApiClient) {
  const client = useResolvedApiClient(apiClient);
  const queryClient = useQueryClient();

  return useMutation<DeckImportResultDTO, Error, ImportCollectionInput>({
    mutationFn: (body) => client.collections.import(body),
    onSuccess: async (result, variables) => {
      const detailIds = new Set<string>();
      if (variables.parentId) {
        detailIds.add(variables.parentId);
      }
      for (const ancestor of result.collection.ancestors) {
        if (ancestor.id) {
          detailIds.add(ancestor.id);
        }
      }
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: collectionKeys.lists() }),
        ...Array.from(detailIds, (id) =>
          queryClient.invalidateQueries({ queryKey: collectionKeys.detail(id) }),
        ),
      ]);
    },
  });
}
