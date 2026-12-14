import { ApiError } from "@momiji/core/api";
import {
  isSupportedLocale,
  type LocaleCode,
  resolveApiErrorTranslation,
  resolveValidationIssueTranslation,
} from "@momiji/core/i18n";
import { LEXICON_VIEW_MODES, type LexiconViewMode, type RikushoType } from "@momiji/core/lexicon";
import { useQuery } from "@tanstack/react-query";
import { useCallback, useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { apiClient } from "../../lib/api";
import type { IconName } from "../../ui";

export { useDebouncedSearch } from "../../lib/useDebouncedSearch";

const VIEW_MODE_STORAGE_KEY = "momiji_lexicon_view_mode";

export const LEXICON_PAGE_SIZE = 24;

function isLexiconViewMode(value: string | null): value is LexiconViewMode {
  return value !== null && (LEXICON_VIEW_MODES as readonly string[]).includes(value);
}

export function readLexiconViewMode(): LexiconViewMode {
  try {
    const stored = localStorage.getItem(VIEW_MODE_STORAGE_KEY);
    if (isLexiconViewMode(stored)) {
      return stored;
    }
  } catch {
    // Ignore storage errors when site data is restricted.
  }
  return "rows";
}

export function writeLexiconViewMode(mode: LexiconViewMode): void {
  try {
    localStorage.setItem(VIEW_MODE_STORAGE_KEY, mode);
  } catch {
    // Ignore storage errors when site data is restricted.
  }
}

export function useLexiconViewMode(): [LexiconViewMode, (mode: LexiconViewMode) => void] {
  const [viewMode, setViewModeState] = useState<LexiconViewMode>(() => readLexiconViewMode());

  const setViewMode = useCallback((next: LexiconViewMode) => {
    writeLexiconViewMode(next);
    setViewModeState(next);
  }, []);

  return [viewMode, setViewMode];
}

export function useCurrentLocale(): LocaleCode {
  const { i18n } = useTranslation();
  return isSupportedLocale(i18n.resolvedLanguage) ? i18n.resolvedLanguage : "en";
}

export function useDocumentTitle(title: string): void {
  useEffect(() => {
    if (typeof document !== "undefined") {
      document.title = title;
    }
  }, [title]);
}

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

export function useLexiconErrorMessage(error: unknown): string {
  const { t } = useTranslation(["lexicon", "common"]);
  if (
    error instanceof ApiError &&
    error.code === "validation.failed" &&
    error.issues &&
    error.issues.length > 0
  ) {
    const issue = error.issues[0];
    if (issue) {
      const issueLookup = resolveValidationIssueTranslation(issue, "lexicon");
      return t(issueLookup.keys, issueLookup.params);
    }
  }
  const lookup = resolveApiErrorTranslation(error, "lexicon");
  return t(lookup.keys, lookup.params);
}

export function formatRadicalDisplayGlyph(
  character: string | null | undefined,
  slug: string,
): string {
  return character || slug;
}

const KNOWN_POSITIONS: ReadonlySet<string> = new Set([
  "hen",
  "tsukuri",
  "kanmuri",
  "ashi",
  "tare",
  "nyou",
  "kamae",
  "inside",
  "standalone",
]);

export function usePositionLabel(): (position: string) => string {
  const { t } = useTranslation("lexicon");
  return useCallback(
    (position: string) => (KNOWN_POSITIONS.has(position) ? t(`positions.${position}`) : position),
    [t],
  );
}

const POSITION_ICON_MAP: Record<string, IconName> = {
  hen: "position-hen",
  tsukuri: "position-tsukuri",
  kanmuri: "position-kanmuri",
  ashi: "position-ashi",
  tare: "position-tare",
  nyou: "position-nyou",
  kamae: "position-kamae",
  inside: "position-inside",
  standalone: "position-standalone",
};

export function getPositionIconName(position: string): IconName | undefined {
  return POSITION_ICON_MAP[position];
}

const RIKUSHO_ICON_MAP: Record<RikushoType, IconName> = {
  pictograph: "rikusho-pictograph",
  ideograph: "rikusho-ideograph",
  compound_ideograph: "rikusho-compound",
  phono_semantic: "rikusho-phonetic",
  derivative: "rikusho-derivative",
  borrowing: "rikusho-borrowing",
};

export function getRikushoIconName(type: RikushoType): IconName {
  return RIKUSHO_ICON_MAP[type];
}
