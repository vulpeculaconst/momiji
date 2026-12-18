import { ApiError } from "@momiji/core/api";
import type { LocaleCode } from "@momiji/core/i18n";
import { useQuery } from "@tanstack/react-query";
import { apiClient } from "../../lib/api";

export type CrossFilterKind = "radical" | "component" | "phonetic" | "canonicalRadical";

function formatRadicalLabel(character: string | null | undefined, name: string): string {
  return character ? `${character} (${name})` : name;
}

export function useResolvedCrossFilterLabel(
  kind: CrossFilterKind,
  id: string | undefined,
  locale: LocaleCode,
): string | undefined {
  const query = useQuery({
    queryKey: ["lexicon", "crossFilterLabel", kind, id, locale],
    enabled: Boolean(id),
    queryFn: async ({ signal }) => {
      if (!id) {
        return null;
      }

      if (kind === "radical" || kind === "canonicalRadical") {
        try {
          const rad = await apiClient.radicals.get(id, { locale }, { signal });
          return formatRadicalLabel(rad.character, rad.name);
        } catch {
          return id;
        }
      }

      try {
        const kanji = await apiClient.kanji.get(id, { locale }, { signal });
        return kanji.character;
      } catch (err) {
        if (err instanceof ApiError && err.status === 404) {
          try {
            const rad = await apiClient.radicals.get(id, { locale }, { signal });
            return formatRadicalLabel(rad.character, rad.name);
          } catch {
            return id;
          }
        }
        return id;
      }
    },
  });

  if (!id) {
    return undefined;
  }
  return query.data ?? id;
}
