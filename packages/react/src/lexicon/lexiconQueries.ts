import {
  ApiError,
  type KanjiList,
  type MomijiApiClient,
  type RadicalList,
  type VocabList,
} from "@momiji/core/api";
import type { LocaleCode } from "@momiji/core/i18n";
import {
  type CrossFilterKind,
  formatRadicalLabel,
  type KanjiFilterState,
  LEXICON_PAGE_SIZE,
  type LexiconAllFilterState,
  lexiconKeys,
  type RadicalFilterState,
  SPOTLIGHT_INITIAL_EMPTY_LIMIT,
  SPOTLIGHT_INITIAL_SEARCH_LIMIT,
  SPOTLIGHT_SUBSEQUENT_LIMIT,
  toKanjiListParams,
  toLexiconEntryListParams,
  toRadicalListParams,
  toVocabListParams,
  type VocabFilterState,
} from "@momiji/core/lexicon";
import {
  infiniteQueryOptions,
  queryOptions,
  useInfiniteQuery,
  useQuery,
} from "@tanstack/react-query";
import { useApiClient } from "../api/ApiClientProvider.js";

export function kanjiDetailQueryOptions(
  client: MomijiApiClient,
  kanjiId: string | undefined,
  locale: LocaleCode,
) {
  return queryOptions({
    queryKey: lexiconKeys.kanjiDetail(kanjiId, locale),
    enabled: Boolean(kanjiId),
    queryFn: ({ signal }) => client.kanji.get(kanjiId ?? "", { locale }, { signal }),
  });
}

export function useKanjiDetailQuery(kanjiId: string | undefined, locale: LocaleCode) {
  const apiClient = useApiClient();
  return useQuery(kanjiDetailQueryOptions(apiClient, kanjiId, locale));
}

export function kanjiUsedInPreviewQueryOptions(
  client: MomijiApiClient,
  kanjiId: string | undefined,
  locale: LocaleCode,
  enabled = true,
  limit = 12,
) {
  return queryOptions({
    queryKey: lexiconKeys.usedInPreview(kanjiId, locale),
    enabled: Boolean(enabled && kanjiId),
    queryFn: ({ signal }) => client.kanji.list({ componentId: kanjiId, locale, limit }, { signal }),
  });
}

export function useKanjiUsedInPreviewQuery(
  kanjiId: string | undefined,
  locale: LocaleCode,
  enabled = true,
  limit = 12,
) {
  const apiClient = useApiClient();
  return useQuery(kanjiUsedInPreviewQueryOptions(apiClient, kanjiId, locale, enabled, limit));
}

export function vocabDetailQueryOptions(
  client: MomijiApiClient,
  vocabId: string | undefined,
  locale: LocaleCode,
) {
  return queryOptions({
    queryKey: lexiconKeys.vocabDetail(vocabId, locale),
    enabled: Boolean(vocabId),
    queryFn: ({ signal }) => client.vocab.get(vocabId ?? "", { locale }, { signal }),
  });
}

export function useVocabDetailQuery(vocabId: string | undefined, locale: LocaleCode) {
  const apiClient = useApiClient();
  return useQuery(vocabDetailQueryOptions(apiClient, vocabId, locale));
}

export function vocabListInfiniteOptions(
  client: MomijiApiClient,
  filters: VocabFilterState,
  locale: LocaleCode,
  limit: number = LEXICON_PAGE_SIZE,
) {
  return infiniteQueryOptions({
    queryKey: lexiconKeys.vocabList(locale, filters),
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam, signal }) =>
      client.vocab.list(toVocabListParams(filters, locale, pageParam, limit), { signal }),
    getNextPageParam: (lastPage) => lastPage.nextCursor || undefined,
  });
}

export function useVocabListQuery(
  filters: VocabFilterState,
  locale: LocaleCode,
  limit: number = LEXICON_PAGE_SIZE,
) {
  const apiClient = useApiClient();
  return useInfiniteQuery(vocabListInfiniteOptions(apiClient, filters, locale, limit));
}

export function kanjiVocabPreviewQueryOptions(
  client: MomijiApiClient,
  kanjiId: string | undefined,
  locale: LocaleCode,
  enabled = true,
  limit = 8,
) {
  return queryOptions<VocabList>({
    queryKey: lexiconKeys.usedInVocabPreview(kanjiId, locale),
    enabled: Boolean(enabled && kanjiId),
    queryFn: ({ signal }) =>
      client.vocab.list({ kanjiId, locale, limit, sort: "frequency" }, { signal }),
  });
}

export function useKanjiVocabPreviewQuery(
  kanjiId: string | undefined,
  locale: LocaleCode,
  enabled = true,
  limit = 8,
) {
  const apiClient = useApiClient();
  return useQuery(kanjiVocabPreviewQueryOptions(apiClient, kanjiId, locale, enabled, limit));
}

export function kanjiListInfiniteOptions(
  client: MomijiApiClient,
  filters: KanjiFilterState,
  locale: LocaleCode,
  limit: number = LEXICON_PAGE_SIZE,
) {
  return infiniteQueryOptions({
    queryKey: lexiconKeys.kanjiList(locale, filters),
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam, signal }) =>
      client.kanji.list(toKanjiListParams(filters, locale, pageParam, limit), { signal }),
    getNextPageParam: (lastPage) => lastPage.nextCursor || undefined,
  });
}

export function useKanjiListQuery(
  filters: KanjiFilterState,
  locale: LocaleCode,
  limit: number = LEXICON_PAGE_SIZE,
) {
  const apiClient = useApiClient();
  return useInfiniteQuery(kanjiListInfiniteOptions(apiClient, filters, locale, limit));
}

export function radicalDetailQueryOptions(
  client: MomijiApiClient,
  radicalId: string | undefined,
  locale: LocaleCode,
) {
  return queryOptions({
    queryKey: lexiconKeys.radicalDetail(radicalId, locale),
    enabled: Boolean(radicalId),
    queryFn: ({ signal }) => client.radicals.get(radicalId ?? "", { locale }, { signal }),
  });
}

export function useRadicalDetailQuery(radicalId: string | undefined, locale: LocaleCode) {
  const apiClient = useApiClient();
  return useQuery(radicalDetailQueryOptions(apiClient, radicalId, locale));
}

export function radicalCanonicalQueryOptions(
  client: MomijiApiClient,
  canonicalRadicalId: string | null | undefined,
  locale: LocaleCode,
) {
  return queryOptions({
    queryKey: lexiconKeys.radicalCanonical(canonicalRadicalId, locale),
    enabled: Boolean(canonicalRadicalId),
    queryFn: ({ signal }) => client.radicals.get(canonicalRadicalId ?? "", { locale }, { signal }),
  });
}

export function useRadicalCanonicalQuery(
  canonicalRadicalId: string | null | undefined,
  locale: LocaleCode,
) {
  const apiClient = useApiClient();
  return useQuery(radicalCanonicalQueryOptions(apiClient, canonicalRadicalId, locale));
}

export function radicalUsedInQueryOptions(
  client: MomijiApiClient,
  radicalId: string | undefined,
  locale: LocaleCode,
  enabled = true,
  limit = 16,
) {
  return queryOptions({
    queryKey: lexiconKeys.radicalUsedIn(radicalId, locale),
    enabled: Boolean(enabled && radicalId),
    queryFn: ({ signal }) => client.kanji.list({ radicalId, locale, limit }, { signal }),
  });
}

export function useRadicalUsedInQuery(
  radicalId: string | undefined,
  locale: LocaleCode,
  enabled = true,
  limit = 16,
) {
  const apiClient = useApiClient();
  return useQuery(radicalUsedInQueryOptions(apiClient, radicalId, locale, enabled, limit));
}

export function radicalListInfiniteOptions(
  client: MomijiApiClient,
  filters: RadicalFilterState,
  locale: LocaleCode,
  limit: number = LEXICON_PAGE_SIZE,
) {
  return infiniteQueryOptions({
    queryKey: lexiconKeys.radicalList(locale, filters),
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam, signal }) =>
      client.radicals.list(toRadicalListParams(filters, locale, pageParam, limit), { signal }),
    getNextPageParam: (lastPage) => lastPage.nextCursor || undefined,
  });
}

export function useRadicalListQuery(
  filters: RadicalFilterState,
  locale: LocaleCode,
  limit: number = LEXICON_PAGE_SIZE,
) {
  const apiClient = useApiClient();
  return useInfiniteQuery(radicalListInfiniteOptions(apiClient, filters, locale, limit));
}

export function lexiconEntriesInfiniteOptions(
  client: MomijiApiClient,
  filters: LexiconAllFilterState,
  locale: LocaleCode,
  limit: number = LEXICON_PAGE_SIZE,
) {
  return infiniteQueryOptions({
    queryKey: lexiconKeys.entries(locale, filters),
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam, signal }) =>
      client.lexicon.listEntries(toLexiconEntryListParams(filters, locale, pageParam, limit), {
        signal,
      }),
    getNextPageParam: (lastPage) => lastPage.nextCursor || undefined,
  });
}

export function useLexiconEntriesQuery(
  filters: LexiconAllFilterState,
  locale: LocaleCode,
  limit: number = LEXICON_PAGE_SIZE,
) {
  const apiClient = useApiClient();
  return useInfiniteQuery(lexiconEntriesInfiniteOptions(apiClient, filters, locale, limit));
}

export function spotlightEntriesInfiniteOptions(
  client: MomijiApiClient,
  locale: LocaleCode,
  debouncedQuery: string,
  enabled = true,
) {
  const initialLimit = debouncedQuery
    ? SPOTLIGHT_INITIAL_SEARCH_LIMIT
    : SPOTLIGHT_INITIAL_EMPTY_LIMIT;
  return infiniteQueryOptions({
    queryKey: lexiconKeys.spotlightEntries(locale, debouncedQuery, initialLimit),
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam, signal }) =>
      client.lexicon.listEntries(
        {
          q: debouncedQuery || undefined,
          locale,
          sort: debouncedQuery ? "relevance" : "strokes",
          cursor: pageParam,
          limit: pageParam === undefined ? initialLimit : SPOTLIGHT_SUBSEQUENT_LIMIT,
        },
        { signal },
      ),
    getNextPageParam: (lastPage) => lastPage.nextCursor || undefined,
    enabled,
  });
}

export function useSpotlightEntriesQuery(
  locale: LocaleCode,
  debouncedQuery: string,
  enabled = true,
) {
  const apiClient = useApiClient();
  return useInfiniteQuery(
    spotlightEntriesInfiniteOptions(apiClient, locale, debouncedQuery, enabled),
  );
}

export function attributionsQueryOptions(client: MomijiApiClient) {
  return queryOptions({
    queryKey: lexiconKeys.attributions(),
    queryFn: ({ signal }) => client.lexicon.listAttributions({ signal }),
  });
}

export function useAttributionsQuery() {
  const apiClient = useApiClient();
  return useQuery(attributionsQueryOptions(apiClient));
}

export function homeLedgerQueryOptions(client: MomijiApiClient, kind: "kanji" | "radicals") {
  return queryOptions({
    queryKey: lexiconKeys.homeLedger(kind),
    queryFn: ({ signal }): Promise<KanjiList | RadicalList> =>
      kind === "kanji"
        ? client.kanji.list({ limit: 1 }, { signal })
        : client.radicals.list({ limit: 1 }, { signal }),
  });
}

export function useHomeLedgerQuery(kind: "kanji" | "radicals") {
  const apiClient = useApiClient();
  return useQuery(homeLedgerQueryOptions(apiClient, kind));
}

export function crossFilterLabelQueryOptions(
  client: MomijiApiClient,
  kind: CrossFilterKind,
  id: string | undefined,
  locale: LocaleCode,
) {
  return queryOptions({
    queryKey: lexiconKeys.crossFilterLabel(kind, id, locale),
    enabled: Boolean(id),
    queryFn: async ({ signal }) => {
      if (!id) {
        return null;
      }

      if (kind === "radical" || kind === "canonicalRadical") {
        try {
          const rad = await client.radicals.get(id, { locale }, { signal });
          return formatRadicalLabel(rad.character, rad.name);
        } catch {
          return id;
        }
      }

      try {
        const kanji = await client.kanji.get(id, { locale }, { signal });
        return kanji.character;
      } catch (err) {
        if (err instanceof ApiError && err.status === 404) {
          try {
            const rad = await client.radicals.get(id, { locale }, { signal });
            return formatRadicalLabel(rad.character, rad.name);
          } catch {
            return id;
          }
        }
        return id;
      }
    },
  });
}

export function useResolvedCrossFilterLabel(
  kind: CrossFilterKind,
  id: string | undefined,
  locale: LocaleCode,
): string | undefined {
  const apiClient = useApiClient();
  const query = useQuery(crossFilterLabelQueryOptions(apiClient, kind, id, locale));

  if (!id) {
    return undefined;
  }
  return query.data ?? id;
}
