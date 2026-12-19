import type { LocaleCode } from "@momiji/core/i18n";
import { useQuery } from "@tanstack/react-query";
import { useApiClient } from "../api/ApiClientProvider.js";
import {
  collectionDetailQueryOptions,
  collectionEffectiveItemQueryOptions,
} from "./collectionQueries.js";

/** Loads deck detail and the effective deck item for lexicon detail pages opened with `?deck=`. */
export function useDeckStudyContext(
  deckId: string | undefined,
  entryId: string | undefined,
  enabled: boolean,
  locale: LocaleCode,
) {
  const apiClient = useApiClient();
  const deckQuery = useQuery(collectionDetailQueryOptions(apiClient, deckId, locale, enabled));
  const effectiveQuery = useQuery(
    collectionEffectiveItemQueryOptions(apiClient, deckId, entryId, locale, enabled),
  );

  return { deckQuery, effectiveQuery };
}
