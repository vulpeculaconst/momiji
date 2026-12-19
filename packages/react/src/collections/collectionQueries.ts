import type { CollectionItemListParams, MomijiApiClient } from "@momiji/core/api";
import {
  COLLECTIONS_PAGE_SIZE,
  type CollectionFilterState,
  collectionKeys,
  toCollectionListParams,
} from "@momiji/core/collections";
import type { LocaleCode } from "@momiji/core/i18n";
import { infiniteQueryOptions, queryOptions } from "@tanstack/react-query";

/** Cursor-paginated query options for the collections hub listing. */
export function collectionListInfiniteOptions(
  client: MomijiApiClient,
  filters: CollectionFilterState,
  limit: number = COLLECTIONS_PAGE_SIZE,
) {
  return infiniteQueryOptions({
    queryKey: collectionKeys.list(toCollectionListParams(filters, { limit })),
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam, signal }) =>
      client.collections.list(toCollectionListParams(filters, { cursor: pageParam, limit }), {
        signal,
      }),
    getNextPageParam: (lastPage) => lastPage.nextCursor || undefined,
  });
}

/** Query options for a single collection detail in the given locale. */
export function collectionDetailQueryOptions(
  client: MomijiApiClient,
  collectionId: string | undefined,
  locale: LocaleCode,
  enabled = true,
) {
  return queryOptions({
    queryKey: collectionKeys.detail(collectionId ?? "", locale),
    enabled: Boolean(enabled && collectionId),
    queryFn: ({ signal }) => client.collections.get(collectionId ?? "", { locale }, { signal }),
  });
}

/** Cursor-paginated query options for a collection's direct items. */
export function collectionItemsInfiniteOptions(
  client: MomijiApiClient,
  collectionId: string | undefined,
  params: Omit<CollectionItemListParams, "cursor">,
  enabled = true,
) {
  return infiniteQueryOptions({
    queryKey: collectionKeys.itemList(collectionId ?? "", params),
    enabled: Boolean(enabled && collectionId),
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam, signal }) =>
      client.collections.listItems(
        collectionId ?? "",
        { ...params, cursor: pageParam },
        { signal },
      ),
    getNextPageParam: (lastPage) => lastPage.nextCursor || undefined,
  });
}

/** Query options for the effective (merged deck + personal overlay) view of a collection item. */
export function collectionEffectiveItemQueryOptions(
  client: MomijiApiClient,
  collectionId: string | undefined,
  entryId: string | undefined,
  locale: LocaleCode,
  enabled = true,
) {
  return queryOptions({
    queryKey: collectionKeys.effectiveItem(collectionId ?? "", entryId ?? "", locale),
    enabled: Boolean(enabled && collectionId && entryId),
    queryFn: ({ signal }) =>
      client.collections.getEffectiveItem(
        collectionId ?? "",
        entryId ?? "",
        { locale },
        { signal },
      ),
  });
}
