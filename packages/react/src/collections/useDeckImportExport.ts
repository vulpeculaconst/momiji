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
 * Invalidates collection lists and, when `parentId` is provided, the parent collection detail.
 */
export function useImportCollection(apiClient?: MomijiApiClient) {
  const client = useResolvedApiClient(apiClient);
  const queryClient = useQueryClient();

  return useMutation<DeckImportResultDTO, Error, ImportCollectionInput>({
    mutationFn: (body) => client.collections.import(body),
    onSuccess: async (_result, variables) => {
      await queryClient.invalidateQueries({ queryKey: collectionKeys.lists() });
      if (variables.parentId) {
        await queryClient.invalidateQueries({
          queryKey: collectionKeys.detail(variables.parentId),
        });
      }
    },
  });
}
