import "./shared.css";
import "./LexiconAllPage.css";
import type { KanjiListItem, RadicalListItem } from "@momiji/core/api";
import {
  countActiveLexiconAllFilters,
  type LexiconAllFilterState,
  parseLexiconAllFilters,
  serializeLexiconAllFilters,
} from "@momiji/core/lexicon";
import { useInfiniteQuery } from "@tanstack/react-query";
import { useCallback, useEffect, useId, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useSearchParams } from "react-router";
import { apiClient } from "../../lib/api";
import { Icon } from "../../ui";
import { useOptionalAuth } from "../auth";
import { useOverlayBadgesLookup } from "../overlays";
import {
  KanjiResultList,
  LexiconNoMatchesEmpty,
  LexiconPagination,
  LexiconUnsyncedEmpty,
  RadicalResultList,
  ViewModeToggle,
} from "./components";
import { LexiconSearchHeader } from "./LexiconSearchHeader";
import { appendSearchSnippet } from "./SearchSyntaxHelp";
import {
  useCurrentLocale,
  useDebouncedSearch,
  useDocumentTitle,
  useLexiconErrorMessage,
  useLexiconViewMode,
  usePositionLabel,
} from "./shared";

const ALL_SECTION_PAGE_SIZE = 12;
const DIGITS_RE = /^\d+$/;
const EMPTY_KANJI_ITEMS: readonly KanjiListItem[] = [];
const EMPTY_RADICAL_ITEMS: readonly RadicalListItem[] = [];

function parseIntInBounds(raw: string, min: number, max: number): number | undefined {
  const trimmed = raw.trim();
  if (!DIGITS_RE.test(trimmed)) {
    return undefined;
  }
  const value = Number.parseInt(trimmed, 10);
  return value >= min && value <= max ? value : undefined;
}

function buildKanjiScopeHref(filters: LexiconAllFilterState): string {
  const params = new URLSearchParams();
  if (filters.q) {
    params.set("q", filters.q);
  }
  if (filters.strokes !== undefined) {
    params.set("minStrokes", String(filters.strokes));
    params.set("maxStrokes", String(filters.strokes));
  }
  const search = params.toString();
  return search ? `/lexicon/kanji?${search}` : "/lexicon/kanji";
}

function buildRadicalsScopeHref(filters: LexiconAllFilterState): string {
  const params = new URLSearchParams();
  if (filters.q) {
    params.set("q", filters.q);
  }
  if (filters.strokes !== undefined && filters.strokes <= 32) {
    params.set("strokes", String(filters.strokes));
  }
  const search = params.toString();
  return search ? `/lexicon/radicals?${search}` : "/lexicon/radicals";
}

export function LexiconAllPage() {
  const { t } = useTranslation("lexicon");
  const locale = useCurrentLocale();
  const baseId = useId();
  const kanjiSectionId = `${baseId}-kanji-heading`;
  const radicalsSectionId = `${baseId}-radicals-heading`;
  const formatPosition = usePositionLabel();
  const [searchParams, setSearchParams] = useSearchParams();
  const [viewMode, setViewMode] = useLexiconViewMode();
  const auth = useOptionalAuth();
  const isAuthenticated = Boolean(auth?.user && !auth.user.mustChangePassword);
  const searchInputRef = useRef<HTMLInputElement | null>(null);

  useDocumentTitle(t("meta.title_all"));

  const filters = useMemo(() => parseLexiconAllFilters(searchParams), [searchParams]);
  const activeCount = useMemo(() => countActiveLexiconAllFilters(filters), [filters]);

  const updateFilters = useCallback(
    (next: LexiconAllFilterState, replace = false) => {
      setSearchParams(serializeLexiconAllFilters(next), { replace });
    },
    [setSearchParams],
  );

  const search = useDebouncedSearch(
    filters.q,
    useCallback(
      (nextQ) => {
        updateFilters({ ...filters, q: nextQ }, true);
      },
      [filters, updateFilters],
    ),
  );

  const handleInsertExample = useCallback(
    (snippet: string) => {
      const nextValue = appendSearchSnippet(search.inputValue, snippet);
      search.handleChange(nextValue);
      search.commitNow(nextValue);
      searchInputRef.current?.focus();
    },
    [search],
  );

  const [strokesDraft, setStrokesDraft] = useState<string>(
    filters.strokes !== undefined ? String(filters.strokes) : "",
  );

  useEffect(() => {
    setStrokesDraft(filters.strokes !== undefined ? String(filters.strokes) : "");
  }, [filters.strokes]);

  const handleStrokesChange = (raw: string) => {
    setStrokesDraft(raw);
    if (raw.trim() === "") {
      updateFilters({ ...filters, strokes: undefined });
      return;
    }
    const parsed = parseIntInBounds(raw, 1, 64);
    if (parsed !== undefined) {
      updateFilters({ ...filters, strokes: parsed });
    }
  };

  const kanjiQuery = useInfiniteQuery({
    queryKey: ["lexicon", "all", "kanji", locale, filters],
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam, signal }) =>
      apiClient.kanji.list(
        {
          locale,
          q: filters.q,
          minStrokes: filters.strokes,
          maxStrokes: filters.strokes,
          sort: filters.q ? "relevance" : "frequency",
          cursor: pageParam,
          limit: ALL_SECTION_PAGE_SIZE,
        },
        { signal },
      ),
    getNextPageParam: (lastPage) => lastPage.nextCursor || undefined,
  });

  const radicalsEnabled = filters.strokes === undefined || filters.strokes <= 32;
  const radicalsQuery = useInfiniteQuery({
    queryKey: ["lexicon", "all", "radicals", locale, filters],
    initialPageParam: undefined as string | undefined,
    enabled: radicalsEnabled,
    queryFn: ({ pageParam, signal }) =>
      apiClient.radicals.list(
        {
          locale,
          q: filters.q,
          strokes: filters.strokes,
          sort: filters.q ? "relevance" : "kangxi",
          cursor: pageParam,
          limit: ALL_SECTION_PAGE_SIZE,
        },
        { signal },
      ),
    getNextPageParam: (lastPage) => lastPage.nextCursor || undefined,
  });

  const kanjiItems = useMemo(
    () => kanjiQuery.data?.pages.flatMap((page) => page.items) ?? EMPTY_KANJI_ITEMS,
    [kanjiQuery.data],
  );
  const radicalItems = useMemo(
    () =>
      radicalsEnabled
        ? (radicalsQuery.data?.pages.flatMap((page) => page.items) ?? EMPTY_RADICAL_ITEMS)
        : EMPTY_RADICAL_ITEMS,
    [radicalsEnabled, radicalsQuery.data],
  );

  const kanjiTotal = kanjiQuery.data?.pages[0]?.total ?? 0;
  const radicalsTotal = radicalsEnabled ? (radicalsQuery.data?.pages[0]?.total ?? 0) : 0;

  const combinedItemIds = useMemo(
    () => [...kanjiItems.map((item) => item.id), ...radicalItems.map((item) => item.id)],
    [kanjiItems, radicalItems],
  );
  const { badgeMap } = useOverlayBadgesLookup(combinedItemIds, isAuthenticated);

  const clearAllFilters = useCallback(() => {
    setStrokesDraft("");
    setSearchParams([], { replace: false });
  }, [setSearchParams]);

  const firstError = kanjiQuery.error ?? (radicalsEnabled ? radicalsQuery.error : null);
  const errorMessage = useLexiconErrorMessage(firstError);
  const hasError = kanjiQuery.isError || (radicalsEnabled && radicalsQuery.isError);
  const isPending = kanjiQuery.isPending || (radicalsEnabled && radicalsQuery.isPending);

  const kanjiFilterHref = useMemo(() => buildKanjiScopeHref(filters), [filters]);
  const radicalsFilterHref = useMemo(() => buildRadicalsScopeHref(filters), [filters]);

  return (
    <section className="lexicon-all-workspace" aria-label={t("tabs.all")}>
      <h1 className="visually-hidden">{t("all.heading")}</h1>

      <LexiconSearchHeader
        scope="all"
        inputId="all-filter-q"
        label={t("filters.search_all_label")}
        placeholder={t("filters.search_all_placeholder")}
        clearLabel={t("filters.remove_pill", { label: t("filters.search_all_label") })}
        value={search.inputValue}
        inputRef={searchInputRef}
        onChange={search.handleChange}
        onSubmit={() => search.commitNow(search.inputValue)}
        onClear={search.clear}
        onCompositionStart={search.handleCompositionStart}
        onCompositionEnd={search.handleCompositionEnd}
        onInsertExample={handleInsertExample}
      />

      <div className="lexicon-main-col">
        <div className="lexicon-toolbar">
          <p className="lexicon-results-summary" aria-live="polite">
            {isPending
              ? t("pagination.loading")
              : t("all.total_summary", { kanji: kanjiTotal, radicals: radicalsTotal })}
          </p>

          <div className="lexicon-all-toolbar-actions">
            <div className="lexicon-all-strokes-filter">
              <label className="lexicon-all-strokes-label" htmlFor="all-filter-strokes">
                {t("filters.exact_strokes_label")}
              </label>
              <input
                id="all-filter-strokes"
                className="field-control lexicon-all-strokes-input"
                type="number"
                min={1}
                max={64}
                inputMode="numeric"
                value={strokesDraft}
                onChange={(event) => handleStrokesChange(event.target.value)}
              />
            </div>

            {activeCount > 0 && (
              <button
                type="button"
                className="btn btn-ghost"
                aria-label={t("filters.clear_all")}
                onClick={clearAllFilters}
              >
                {t("filters.clear")}
              </button>
            )}

            <ViewModeToggle viewMode={viewMode} onChange={setViewMode} />
          </div>
        </div>

        {hasError && (
          <section className="lexicon-empty-state" role="alert">
            <p>{errorMessage}</p>
            <button
              type="button"
              className="btn btn-secondary"
              onClick={() => {
                if (kanjiQuery.isError) {
                  void kanjiQuery.refetch();
                }
                if (radicalsEnabled && radicalsQuery.isError) {
                  void radicalsQuery.refetch();
                }
              }}
            >
              {t("pagination.retry")}
            </button>
          </section>
        )}

        {!isPending &&
          !hasError &&
          kanjiItems.length === 0 &&
          radicalItems.length === 0 &&
          (activeCount === 0 && kanjiTotal === 0 && radicalsTotal === 0 ? (
            <LexiconUnsyncedEmpty />
          ) : (
            <LexiconNoMatchesEmpty
              title={t("all.empty_title")}
              body={t("all.empty_body")}
              onClearFilters={clearAllFilters}
            />
          ))}

        {(kanjiItems.length > 0 || radicalItems.length > 0) && (
          <div className="lexicon-all-sections">
            {kanjiItems.length > 0 && (
              <section className="lexicon-all-section" aria-labelledby={kanjiSectionId}>
                <div className="lexicon-all-section-head">
                  <h2 id={kanjiSectionId} className="lexicon-all-section-title">
                    {t("all.kanji_section", { count: kanjiTotal })}
                  </h2>
                  <Link className="btn btn-ghost lexicon-all-section-link" to={kanjiFilterHref}>
                    <span>{t("all.filter_in_kanji")}</span>
                    <Icon name="arrow-right" className="icon-sm" />
                  </Link>
                </div>

                <KanjiResultList
                  items={kanjiItems}
                  viewMode={viewMode}
                  locale={locale}
                  badgeMap={badgeMap}
                />

                <LexiconPagination
                  hasNextPage={Boolean(kanjiQuery.hasNextPage)}
                  isFetchingNextPage={kanjiQuery.isFetchingNextPage}
                  total={kanjiTotal}
                  shown={kanjiItems.length}
                  onLoadMore={() => void kanjiQuery.fetchNextPage()}
                />
              </section>
            )}

            {radicalItems.length > 0 && (
              <section className="lexicon-all-section" aria-labelledby={radicalsSectionId}>
                <div className="lexicon-all-section-head">
                  <h2 id={radicalsSectionId} className="lexicon-all-section-title">
                    {t("all.radicals_section", { count: radicalsTotal })}
                  </h2>
                  <Link className="btn btn-ghost lexicon-all-section-link" to={radicalsFilterHref}>
                    <span>{t("all.filter_in_radicals")}</span>
                    <Icon name="arrow-right" className="icon-sm" />
                  </Link>
                </div>

                <RadicalResultList
                  items={radicalItems}
                  viewMode={viewMode}
                  locale={locale}
                  badgeMap={badgeMap}
                  formatPosition={formatPosition}
                />

                <LexiconPagination
                  hasNextPage={Boolean(radicalsQuery.hasNextPage)}
                  isFetchingNextPage={radicalsQuery.isFetchingNextPage}
                  total={radicalsTotal}
                  shown={radicalItems.length}
                  onLoadMore={() => void radicalsQuery.fetchNextPage()}
                />
              </section>
            )}
          </div>
        )}
      </div>
    </section>
  );
}
