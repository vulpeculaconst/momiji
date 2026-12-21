import type { LexiconEntryListItem, MomijiApiClient } from "@momiji/core/api";
import {
  collectionKeys,
  extractKanjiCharacters,
  type QuickAddScope,
  sortQuickAddEntriesForSingleChar,
} from "@momiji/core/collections";
import type { LocaleCode } from "@momiji/core/i18n";
import { queryOptions } from "@tanstack/react-query";

const QUICK_ADD_MAX_PASTED_KANJI = 20;
const QUICK_ADD_ENTRY_LIMIT = 8;
const QUICK_ADD_DECK_LIMIT = 6;

/**
 * Query options for QuickAdd lexicon entry search. Multi-kanji pastes resolve each character
 * (deduplicated, first 20); single-character "all" searches rank exact kanji/radical hits first.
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
        const pages = await Promise.all(
          extractedKanji
            .slice(0, QUICK_ADD_MAX_PASTED_KANJI)
            .map((ch) =>
              client.lexicon.listEntries(
                { q: ch, kind: "kanji", locale, sort: "relevance", limit: 1 },
                { signal },
              ),
            ),
        );
        const seen = new Set<string>();
        const combined: LexiconEntryListItem[] = [];
        for (const page of pages) {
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
