import type {
  AddCollectionItemsResultDTO,
  CollectionContentOverlayDTO,
  CollectionItemDTO,
  PatchCollectionItemOverlayInput,
} from "@momiji/core/api";
import { buildAtomicAddVocabEntries, collectionKeys } from "@momiji/core/collections";
import type { LocaleCode } from "@momiji/core/i18n";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useCallback, useRef } from "react";
import { useApiClient } from "../api/ApiClientProvider.js";

export interface AttachItemVars {
  entryId: string;
  parentEntryId: string;
}

export interface AddVocabToKanjiVars {
  vocabEntryId: string;
  parentKanjiId: string;
  missingKanjiIds?: readonly string[];
  insertMissingBeforeEntryId?: string;
}

export interface PatchKanjiReadingsVars {
  entryId: string;
  patch: PatchCollectionItemOverlayInput;
}

/**
 * DOM-free TanStack Query mutations for Kanji->Vocab deck composition:
 * attach, detach, atomic add-vocab (+ optional missing kanji), and serialized quick
 * active-reading PATCHes so rapid multi-taps cannot race out of order.
 */
export function useCollectionItemCompositionMutations(collectionId: string, locale: LocaleCode) {
  const apiClient = useApiClient();
  const queryClient = useQueryClient();
  const overlayQueuesRef = useRef(new Map<string, Promise<unknown>>());

  const invalidateDeckComposition = useCallback(async () => {
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: collectionKeys.items(collectionId) }),
      queryClient.invalidateQueries({ queryKey: collectionKeys.detail(collectionId) }),
      queryClient.invalidateQueries({ queryKey: collectionKeys.effectiveItems(collectionId) }),
      queryClient.invalidateQueries({
        queryKey: collectionKeys.vocabSuggestionsPrefix(collectionId),
      }),
      queryClient.invalidateQueries({
        queryKey: collectionKeys.externalKanjiPrefix(collectionId),
      }),
      queryClient.invalidateQueries({ queryKey: collectionKeys.presencePrefix(collectionId) }),
    ]);
  }, [collectionId, queryClient]);

  const attachItem = useMutation<CollectionItemDTO, Error, AttachItemVars>({
    mutationFn: ({ entryId, parentEntryId }) =>
      apiClient.collections.patchItem(collectionId, entryId, { parentEntryId }, { locale }),
    onSuccess: invalidateDeckComposition,
  });

  const detachItem = useMutation<CollectionItemDTO, Error, string>({
    mutationFn: (entryId) =>
      apiClient.collections.patchItem(collectionId, entryId, { parentEntryId: null }, { locale }),
    onSuccess: invalidateDeckComposition,
  });

  const addVocabToKanji = useMutation<AddCollectionItemsResultDTO, Error, AddVocabToKanjiVars>({
    mutationFn: (vars) =>
      apiClient.collections.addItems(
        collectionId,
        {
          entries: buildAtomicAddVocabEntries({
            vocabEntryId: vars.vocabEntryId,
            parentKanjiId: vars.parentKanjiId,
            missingKanjiIds: vars.missingKanjiIds,
            insertMissingBeforeEntryId: vars.insertMissingBeforeEntryId,
          }),
          includeComponents: "none",
        },
        { locale },
      ),
    onSuccess: invalidateDeckComposition,
  });

  const patchKanjiReadings = useMutation<
    CollectionContentOverlayDTO,
    Error,
    PatchKanjiReadingsVars
  >({
    mutationFn: ({ entryId, patch }) => {
      const queues = overlayQueuesRef.current;
      const previous = queues.get(entryId) ?? Promise.resolve();
      const next = previous
        .catch(() => undefined)
        .then(() => apiClient.collections.patchItemOverlay(collectionId, entryId, patch));
      queues.set(entryId, next);
      return next.finally(() => {
        if (queues.get(entryId) === next) {
          queues.delete(entryId);
        }
      });
    },
    onSuccess: async (_data, vars) => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: collectionKeys.items(collectionId) }),
        queryClient.invalidateQueries({
          queryKey: collectionKeys.effectiveItem(collectionId, vars.entryId),
        }),
        queryClient.invalidateQueries({
          queryKey: collectionKeys.vocabSuggestionsPrefix(collectionId),
        }),
      ]);
    },
  });

  return {
    attachItem,
    detachItem,
    addVocabToKanji,
    patchKanjiReadings,
    invalidateDeckComposition,
  };
}
