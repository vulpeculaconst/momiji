import type { LexiconEntryListItem, MomijiApiClient } from "@momiji/core/api";
import {
  COLLECTION_LIMITS,
  collectionKeys,
  extractKanjiCharacters,
  type QuickAddScope,
  sortQuickAddEntriesForSingleChar,
} from "@momiji/core/collections";
import type { LocaleCode } from "@momiji/core/i18n";
import { queryOptions } from "@tanstack/react-query";

const QUICK_ADD_LOOKUP_CONCURRENCY = 8;
const QUICK_ADD_ENTRY_LIMIT = 8;
const QUICK_ADD_DECK_LIMIT = 6;

async function mapWithConcurrency<T, R>(
  items: readonly T[],
  concurrency: number,
  signal: { readonly aborted: boolean } | undefined,
  mapper: (item: T, index: number) => Promise<R>,
): Promise<Array<R | undefined>> {
  const results: Array<R | undefined> = Array.from({ length: items.length });
  let nextIndex = 0;
  let failed = false;

  async function worker() {
    while (nextIndex < items.length) {
      if (failed || signal?.aborted) {
        return;
      }
      const currentIndex = nextIndex;
      nextIndex += 1;
      const item = items[currentIndex];
      if (item === undefined) {
        continue;
      }
      try {
        results[currentIndex] = await mapper(item, currentIndex);
      } catch (err) {
        failed = true;
        throw err;
      }
    }
  }

  const workerCount = Math.min(Math.max(1, concurrency), items.length);
  await Promise.all(Array.from({ length: workerCount }, () => worker()));
  return results;
}

/**
 * Query options for QuickAdd lexicon entry search. Multi-kanji pastes resolve each unique
 * character (capped at `COLLECTION_LIMITS.maxBatchAddEntries` with bounded concurrency);
 * single-character "all" searches rank exact kanji/radical hits first.
 */
export function quickAddEntriesQueryOptions(
  client: MomijiApiClient,
  locale: LocaleCode,
  scope: QuickAddScope,
  query: string,
  enabled = true,
) {
  return queryOptions({
    queryKey: collectionKeys.quickAddEntries(locale, scope, query),
    enabled,
    queryFn: async ({ signal }): Promise<LexiconEntryListItem[]> => {
      const extractedKanji =
        scope === "all" || scope === "kanji" ? extractKanjiCharacters(query) : [];

      if (extractedKanji.length >= 2) {
        const pages = await mapWithConcurrency(
          extractedKanji.slice(0, COLLECTION_LIMITS.maxBatchAddEntries),
          QUICK_ADD_LOOKUP_CONCURRENCY,
          signal,
          (ch) =>
            client.lexicon.listEntries(
              { q: ch, kind: "kanji", locale, sort: "relevance", limit: 1 },
              { signal },
            ),
        );
        const seen = new Set<string>();
        const combined: LexiconEntryListItem[] = [];
        for (const page of pages) {
          if (!page) {
            continue;
          }
          for (const item of page.items) {
            if (!seen.has(item.id)) {
              seen.add(item.id);
              combined.push(item);
            }
          }
        }
        return combined;
      }

      const res = await client.lexicon.listEntries(
        {
          q: query,
          ...(scope === "kanji" || scope === "radical" || scope === "vocab" ? { kind: scope } : {}),
          locale,
          sort: "relevance",
          limit: QUICK_ADD_ENTRY_LIMIT,
        },
        { signal },
      );
      if (scope === "all" && Array.from(query).length === 1 && extractedKanji.length === 1) {
        return sortQuickAddEntriesForSingleChar(res.items, query);
      }
      return res.items;
    },
  });
}

/** Query options for QuickAdd deck search, excluding the target deck's own subtree. */
export function quickAddDecksQueryOptions(
  client: MomijiApiClient,
  collectionId: string,
  query: string,
  enabled = true,
) {
  return queryOptions({
    queryKey: collectionKeys.quickAddDecks(collectionId, query),
    enabled,
    queryFn: async ({ signal }) => {
      const res = await client.collections.list(
        { q: query, excludeSubtreeOf: collectionId, limit: QUICK_ADD_DECK_LIMIT },
        { signal },
      );
      return res.items;
    },
  });
}
