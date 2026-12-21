import type {
  ExternalKanjiParams,
  MomijiApiClient,
  VocabSuggestionsParams,
} from "@momiji/core/api";
import { collectionKeys, VOCAB_PICKER_PAGE_SIZE } from "@momiji/core/collections";
import { infiniteQueryOptions, keepPreviousData, queryOptions } from "@tanstack/react-query";

/**
 * Cursor-paginated query options for Smart Vocab Picker suggestions under a deck kanji.
 * Uses `keepPreviousData` so switching reading chips, scopes, or search stays flicker-free.
 */
export function vocabSuggestionsInfiniteOptions(
  client: MomijiApiClient,
  collectionId: string | undefined,
  kanjiId: string | undefined,
  params: Omit<VocabSuggestionsParams, "cursor"> = {},
  enabled = true,
) {
  const normalizedParams: Omit<VocabSuggestionsParams, "cursor"> = {
    limit: VOCAB_PICKER_PAGE_SIZE,
    ...params,
  };
  return infiniteQueryOptions({
    queryKey: collectionKeys.vocabSuggestions(collectionId ?? "", kanjiId ?? "", normalizedParams),
    enabled: Boolean(enabled && collectionId && kanjiId),
    initialPageParam: undefined as string | undefined,
    placeholderData: keepPreviousData,
    queryFn: ({ pageParam, signal }) =>
      client.collections.listVocabSuggestions(
        collectionId ?? "",
        kanjiId ?? "",
        { ...normalizedParams, cursor: pageParam },
        { signal },
      ),
    getNextPageParam: (lastPage) => lastPage.nextCursor || undefined,
  });
}

/** Query options for external-kanji dependency warnings used in Share and Publish flows. */
export function externalKanjiQueryOptions(
  client: MomijiApiClient,
  collectionId: string | undefined,
  params: ExternalKanjiParams = {},
  enabled = true,
) {
  return queryOptions({
    queryKey: collectionKeys.externalKanji(collectionId ?? "", params),
    enabled: Boolean(enabled && collectionId),
    queryFn: ({ signal }) =>
      client.collections.getExternalKanji(collectionId ?? "", params, { signal }),
  });
}
