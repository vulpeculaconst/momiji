import "./LexiconLayout.css";
import {
  appendSearchSnippet,
  buildLexiconPath,
  buildLexiconScopeSwitchPath,
  buildLexiconSearchEntries,
  isLexiconViewMode,
  LEXICON_VIEW_MODE_STORAGE_KEY,
  type LexiconScope,
  type LexiconViewMode,
  parseLexiconScope,
} from "@momiji/core/lexicon";
import type { KeyValueStorage } from "@momiji/core/storage";
import { useDebouncedSearch, useLexiconViewMode } from "@momiji/react";
import { useCallback, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Navigate, useLocation, useNavigate, useSearchParams } from "react-router";
import { useDocumentTitle } from "../../lib/useDocumentTitle";
import { KanjiLexiconView } from "./KanjiLexiconView";
import { LexiconAllView } from "./LexiconAllView";
import { LexiconSearchHeader } from "./LexiconSearchHeader";
import { RadicalsLexiconView } from "./RadicalsLexiconView";
import { VocabLexiconView } from "./VocabLexiconView";

const webLexiconViewModeStorage: KeyValueStorage = {
  getItem: async (key) => {
    try {
      return localStorage.getItem(key);
    } catch {
      return null;
    }
  },
  setItem: async (key, value) => {
    try {
      localStorage.setItem(key, value);
    } catch {
      // Ignore storage errors when site data is restricted.
    }
  },
  removeItem: async (key) => {
    try {
      localStorage.removeItem(key);
    } catch {
      // Ignore storage errors when site data is restricted.
    }
  },
  clear: async () => {
    try {
      localStorage.clear();
    } catch {
      // Ignore storage errors when site data is restricted.
    }
  },
};

function readInitialLexiconViewMode(): LexiconViewMode {
  try {
    const stored = localStorage.getItem(LEXICON_VIEW_MODE_STORAGE_KEY);
    return isLexiconViewMode(stored) ? stored : "rows";
  } catch {
    return "rows";
  }
}

/**
 * Unified `/lexicon` index view that owns the shared `LexiconSearchHeader`, debounced `?q=`
 * query state, and view mode while rendering the `All`, `Kanji`, or `Radicals` scope body
 * selected by the canonical `kind` URL query parameter.
 */
export function LexiconPage() {
  const { t } = useTranslation("lexicon");
  const navigate = useNavigate();
  const [searchParams, setSearchParams] = useSearchParams();
  const [initialViewMode] = useState<LexiconViewMode>(() => readInitialLexiconViewMode());
  const [viewMode, setViewMode] = useLexiconViewMode(webLexiconViewModeStorage, initialViewMode);
  const searchInputRef = useRef<HTMLInputElement | null>(null);

  const scope = parseLexiconScope(searchParams);
  const urlQuery = useMemo(() => {
    const trimmed = searchParams.get("q")?.trim();
    return trimmed ? trimmed : undefined;
  }, [searchParams]);

  const scopeMeta = useMemo(() => {
    switch (scope) {
      case "kanji":
        return {
          title: t("meta.title_kanji"),
          ariaLabel: t("tabs.kanji"),
          heading: t("meta.title_kanji"),
          searchLabel: t("filters.search_kanji_label"),
          searchPlaceholder: t("filters.search_kanji_placeholder"),
        };
      case "radicals":
        return {
          title: t("meta.title_radicals"),
          ariaLabel: t("tabs.radicals"),
          heading: t("meta.title_radicals"),
          searchLabel: t("filters.search_radicals_label"),
          searchPlaceholder: t("filters.search_radicals_placeholder"),
        };
      case "vocab":
        return {
          title: t("meta.title_vocab"),
          ariaLabel: t("tabs.vocab"),
          heading: t("meta.title_vocab"),
          searchLabel: t("vocab.search_label"),
          searchPlaceholder: t("vocab.search_placeholder"),
        };
      default:
        return {
          title: t("meta.title_all"),
          ariaLabel: t("tabs.all"),
          heading: t("all.heading"),
          searchLabel: t("filters.search_all_label"),
          searchPlaceholder: t("filters.search_all_placeholder"),
        };
    }
  }, [scope, t]);

  useDocumentTitle(scopeMeta.title);

  const handleCommitQuery = useCallback(
    (nextQ: string | undefined) => {
      setSearchParams(
        (prev) => {
          const currentScope = parseLexiconScope(prev);
          const entries: Array<[string, string]> = [];
          if (nextQ !== undefined) {
            entries.push(["q", nextQ]);
          }
          for (const [key, value] of prev.entries()) {
            if (key !== "kind" && key !== "q") {
              entries.push([key, value]);
            }
          }
          return new URLSearchParams(buildLexiconSearchEntries(currentScope, entries));
        },
        { replace: true },
      );
    },
    [setSearchParams],
  );

  const {
    inputValue,
    handleChange,
    handleCompositionStart,
    handleCompositionEnd,
    commitNow,
    clear,
    resetInput,
    cancelPending,
  } = useDebouncedSearch(urlQuery, handleCommitQuery);

  const handleInsertExample = useCallback(
    (snippet: string) => {
      const nextValue = appendSearchSnippet(inputValue, snippet);
      handleChange(nextValue);
      commitNow(nextValue);
      searchInputRef.current?.focus();
    },
    [commitNow, handleChange, inputValue],
  );

  const handleScopeChange = useCallback(
    (nextScope: LexiconScope) => {
      if (nextScope === scope) {
        return;
      }
      cancelPending();
      const pendingQ = inputValue.trim();
      const entries: Array<[string, string]> = [];
      if (pendingQ.length > 0) {
        entries.push(["q", pendingQ]);
      }
      for (const [key, value] of searchParams.entries()) {
        if (key !== "q") {
          entries.push([key, value]);
        }
      }
      void navigate(buildLexiconScopeSwitchPath(scope, nextScope, entries));
    },
    [cancelPending, inputValue, navigate, scope, searchParams],
  );

  return (
    <section className="lexicon-page" aria-label={scopeMeta.ariaLabel}>
      <h1 className="visually-hidden">{scopeMeta.heading}</h1>

      <LexiconSearchHeader
        scope={scope}
        inputId="lexicon-filter-q"
        label={scopeMeta.searchLabel}
        placeholder={scopeMeta.searchPlaceholder}
        clearLabel={t("filters.remove_pill", { label: scopeMeta.searchLabel })}
        value={inputValue}
        inputRef={searchInputRef}
        onChange={handleChange}
        onSubmit={() => commitNow(inputValue)}
        onClear={clear}
        onCompositionStart={handleCompositionStart}
        onCompositionEnd={handleCompositionEnd}
        onInsertExample={handleInsertExample}
        onScopeChange={handleScopeChange}
      />

      {scope === "kanji" ? (
        <KanjiLexiconView
          q={urlQuery}
          viewMode={viewMode}
          onViewModeChange={setViewMode}
          onResetSearch={resetInput}
        />
      ) : scope === "radicals" ? (
        <RadicalsLexiconView
          q={urlQuery}
          viewMode={viewMode}
          onViewModeChange={setViewMode}
          onResetSearch={resetInput}
        />
      ) : scope === "vocab" ? (
        <VocabLexiconView
          q={urlQuery}
          viewMode={viewMode}
          onViewModeChange={setViewMode}
          onResetSearch={resetInput}
        />
      ) : (
        <LexiconAllView
          q={urlQuery}
          viewMode={viewMode}
          onViewModeChange={setViewMode}
          onResetSearch={resetInput}
        />
      )}
    </section>
  );
}

export interface LexiconListRedirectProps {
  scope: Exclude<LexiconScope, "all">;
}

/** Query-preserving redirect from legacy `/lexicon/kanji` and `/lexicon/radicals` list paths. */
export function LexiconListRedirect({ scope }: LexiconListRedirectProps) {
  const location = useLocation();
  const path = buildLexiconPath(scope, new URLSearchParams(location.search));
  const target = location.hash ? `${path}${location.hash}` : path;
  return <Navigate to={target} replace />;
}
