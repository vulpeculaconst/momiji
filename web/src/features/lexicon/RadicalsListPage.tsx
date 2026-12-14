import "./shared.css";
import "./RadicalsListPage.css";
import type { RadicalListItem } from "@momiji/core/api";
import {
  countActiveRadicalFilters,
  countSecondaryRadicalFilters,
  getEffectiveRadicalSort,
  parseRadicalFilters,
  RADICAL_POSITIONS,
  RADICAL_SORT_OPTIONS,
  type RadicalFilterState,
  type RadicalPosition,
  type RadicalSortOption,
  serializeRadicalFilters,
  toRadicalListParams,
} from "@momiji/core/lexicon";
import { useInfiniteQuery } from "@tanstack/react-query";
import { useCallback, useEffect, useId, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { useSearchParams } from "react-router";
import { apiClient } from "../../lib/api";
import { Icon, ThemedSelect, type ThemedSelectOption } from "../../ui";
import { useOptionalAuth } from "../auth";
import { useOverlayBadgesLookup } from "../overlays";
import {
  LexiconNoMatchesEmpty,
  LexiconPagination,
  LexiconUnsyncedEmpty,
  RadicalResultList,
  ViewModeToggle,
} from "./components";
import { LexiconScopeControl } from "./LexiconScopeControl";
import { appendSearchSnippet, SearchSyntaxHelp } from "./SearchSyntaxHelp";
import {
  getPositionIconName,
  LEXICON_PAGE_SIZE,
  useCurrentLocale,
  useDebouncedSearch,
  useDocumentTitle,
  useLexiconErrorMessage,
  useLexiconViewMode,
  usePositionLabel,
  useRailDetailsState,
  useResolvedCrossFilterLabel,
} from "./shared";

const DIGITS_RE = /^\d+$/;
const EMPTY_RADICAL_ITEMS: readonly RadicalListItem[] = [];

function parseIntInBounds(raw: string, min: number, max: number): number | undefined {
  const trimmed = raw.trim();
  if (!DIGITS_RE.test(trimmed)) {
    return undefined;
  }
  const value = Number.parseInt(trimmed, 10);
  return value >= min && value <= max ? value : undefined;
}

export function RadicalsListPage() {
  const { t } = useTranslation("lexicon");
  const locale = useCurrentLocale();
  const baseId = useId();
  const sortId = `${baseId}-sort`;
  const sortLabelId = `${baseId}-sort-label`;
  const posId = `${baseId}-position`;
  const posLabelId = `${baseId}-position-label`;
  const formatPosition = usePositionLabel();
  const [searchParams, setSearchParams] = useSearchParams();
  const [viewMode, setViewMode] = useLexiconViewMode();
  const railState = useRailDetailsState();
  const auth = useOptionalAuth();
  const isAuthenticated = Boolean(auth?.user && !auth.user.mustChangePassword);
  const searchInputRef = useRef<HTMLInputElement | null>(null);

  useDocumentTitle(t("meta.title_radicals"));

  const filters = useMemo(() => parseRadicalFilters(searchParams), [searchParams]);
  const activeCount = useMemo(() => countActiveRadicalFilters(filters), [filters]);
  const secondaryCount = useMemo(() => countSecondaryRadicalFilters(filters), [filters]);

  const [moreOpen, setMoreOpen] = useState<boolean>(() => secondaryCount > 0);
  useEffect(() => {
    if (secondaryCount > 0) {
      setMoreOpen(true);
    }
  }, [secondaryCount]);

  const updateFilters = useCallback(
    (next: RadicalFilterState, replace = false) => {
      setSearchParams(serializeRadicalFilters(next), { replace });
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
  const [kangxiNumDraft, setKangxiNumDraft] = useState<string>(
    filters.kangxiNumber !== undefined ? String(filters.kangxiNumber) : "",
  );

  useEffect(() => {
    setStrokesDraft(filters.strokes !== undefined ? String(filters.strokes) : "");
  }, [filters.strokes]);

  useEffect(() => {
    setKangxiNumDraft(filters.kangxiNumber !== undefined ? String(filters.kangxiNumber) : "");
  }, [filters.kangxiNumber]);

  const canonicalLabel = useResolvedCrossFilterLabel(
    "canonicalRadical",
    filters.canonicalRadicalId,
    locale,
  );

  const radicalsQuery = useInfiniteQuery({
    queryKey: ["radicals", "list", locale, filters],
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam, signal }) =>
      apiClient.radicals.list(toRadicalListParams(filters, locale, pageParam, LEXICON_PAGE_SIZE), {
        signal,
      }),
    getNextPageParam: (lastPage) => lastPage.nextCursor || undefined,
  });

  const errorMessage = useLexiconErrorMessage(radicalsQuery.error);

  const items = useMemo(
    () => radicalsQuery.data?.pages.flatMap((page) => page.items) ?? EMPTY_RADICAL_ITEMS,
    [radicalsQuery.data],
  );
  const total = radicalsQuery.data?.pages[0]?.total ?? 0;
  const itemIds = useMemo(() => items.map((item) => item.id), [items]);
  const { badgeMap } = useOverlayBadgesLookup(itemIds, isAuthenticated);

  const clearAllFilters = useCallback(() => {
    setStrokesDraft("");
    setKangxiNumDraft("");
    setSearchParams([], { replace: false });
  }, [setSearchParams]);

  const sortOptions = useMemo<readonly ThemedSelectOption<RadicalSortOption>[]>(
    () =>
      RADICAL_SORT_OPTIONS.map((option) => ({
        value: option,
        label: t(`sort.${option}`),
      })),
    [t],
  );

  const positionOptions = useMemo<readonly ThemedSelectOption<"" | RadicalPosition>[]>(
    () => [
      { value: "", label: t("filters.any") },
      ...RADICAL_POSITIONS.map((pos) => ({
        value: pos,
        label: t(`positions.${pos}`),
        icon: getPositionIconName(pos),
      })),
    ],
    [t],
  );

  const handleStrokesChange = (raw: string) => {
    setStrokesDraft(raw);
    if (raw.trim() === "") {
      updateFilters({ ...filters, strokes: undefined });
      return;
    }
    const parsed = parseIntInBounds(raw, 1, 32);
    if (parsed !== undefined) {
      updateFilters({ ...filters, strokes: parsed });
    }
  };

  const handleKangxiNumberChange = (raw: string) => {
    setKangxiNumDraft(raw);
    if (raw.trim() === "") {
      updateFilters({ ...filters, kangxiNumber: undefined });
      return;
    }
    const parsed = parseIntInBounds(raw, 1, 214);
    if (parsed !== undefined) {
      updateFilters({ ...filters, kangxiNumber: parsed });
    }
  };

  return (
    <section className="lexicon-workspace" aria-label={t("tabs.radicals")}>
      <h1 className="visually-hidden">{t("meta.title_radicals")}</h1>

      <aside aria-label={t("filters.heading")}>
        <details
          className="lexicon-rail-details"
          open={railState.isOpen}
          onToggle={(event) => railState.setOpen(event.currentTarget.open)}
        >
          <summary className="lexicon-rail-summary">
            <span className="lexicon-rail-summary-left">
              <Icon name="sliders" className="icon-sm" />
              <span>
                {activeCount > 0
                  ? t("filters.open_drawer_count", { count: activeCount })
                  : t("filters.open_drawer")}
              </span>
            </span>
            <span className="lexicon-rail-summary-right">
              {activeCount > 0 && <span className="badge">{activeCount}</span>}
              <Icon name="chevron-down" className="icon-sm lexicon-rail-chevron" />
            </span>
          </summary>

          <search>
            <form
              className="lexicon-rail-form"
              onSubmit={(event) => {
                event.preventDefault();
                search.commitNow(search.inputValue);
              }}
            >
              <div className="lexicon-rail-group">
                <label className="lexicon-field-label" htmlFor="radical-filter-q">
                  {t("filters.search_radicals_label")}
                </label>
                <div className="lexicon-search-row">
                  <div className="lexicon-search-wrap">
                    <input
                      ref={searchInputRef}
                      id="radical-filter-q"
                      className="field-control lexicon-search-input"
                      type="search"
                      placeholder={t("filters.search_radicals_placeholder")}
                      autoComplete="off"
                      value={search.inputValue}
                      onChange={(event) => search.handleChange(event.target.value)}
                      onCompositionStart={search.handleCompositionStart}
                      onCompositionEnd={(event) =>
                        search.handleCompositionEnd(event.currentTarget.value)
                      }
                    />
                    {search.inputValue.length > 0 && (
                      <button
                        type="button"
                        className="lexicon-search-clear"
                        aria-label={t("filters.remove_pill", {
                          label: t("filters.search_radicals_label"),
                        })}
                        onClick={search.clear}
                      >
                        <Icon name="close" className="icon-sm" />
                      </button>
                    )}
                  </div>
                  <SearchSyntaxHelp
                    scope="radicals"
                    align="end"
                    onInsertExample={handleInsertExample}
                  />
                </div>
              </div>

              <LexiconScopeControl value="radicals" />

              <label className="check-row">
                <input
                  type="checkbox"
                  checked={filters.kangxiOnly === true}
                  onChange={(event) =>
                    updateFilters({
                      ...filters,
                      kangxiOnly: event.target.checked ? true : undefined,
                    })
                  }
                />
                <span>{t("filters.kangxi_only_label")}</span>
              </label>

              <div className="lexicon-rail-group">
                <label className="lexicon-field-label" htmlFor="radical-filter-strokes">
                  {t("filters.exact_strokes_label")}
                </label>
                <input
                  id="radical-filter-strokes"
                  className="field-control"
                  type="number"
                  min={1}
                  max={32}
                  inputMode="numeric"
                  value={strokesDraft}
                  onChange={(event) => handleStrokesChange(event.target.value)}
                />
              </div>

              <div className="lexicon-rail-group">
                <label id={sortLabelId} className="lexicon-field-label" htmlFor={sortId}>
                  {t("filters.sort_label")}
                </label>
                <ThemedSelect
                  id={sortId}
                  labelId={sortLabelId}
                  value={getEffectiveRadicalSort(filters)}
                  options={sortOptions}
                  onChange={(val) => updateFilters({ ...filters, sort: val })}
                />
              </div>

              <details
                className="lexicon-more-details"
                open={moreOpen}
                onToggle={(event) => setMoreOpen(event.currentTarget.open)}
              >
                <summary className="lexicon-more-summary">
                  <span>
                    {secondaryCount > 0
                      ? t("filters.more_filters_count", { count: secondaryCount })
                      : t("filters.more_filters")}
                  </span>
                  <Icon name="chevron-down" className="icon-sm lexicon-more-chevron" />
                </summary>

                <div className="lexicon-more-body">
                  <div className="lexicon-rail-group">
                    <label id={posLabelId} className="lexicon-field-label" htmlFor={posId}>
                      {t("filters.position_label")}
                    </label>
                    <ThemedSelect
                      id={posId}
                      labelId={posLabelId}
                      value={filters.position ?? ""}
                      options={positionOptions}
                      onChange={(val) =>
                        updateFilters({
                          ...filters,
                          position: val === "" ? undefined : val,
                        })
                      }
                    />
                  </div>

                  <div className="lexicon-rail-group">
                    <label className="lexicon-field-label" htmlFor="radical-filter-kangxi-num">
                      {t("filters.kangxi_number_label")}
                    </label>
                    <input
                      id="radical-filter-kangxi-num"
                      className="field-control"
                      type="number"
                      min={1}
                      max={214}
                      inputMode="numeric"
                      placeholder={t("filters.kangxi_number_placeholder")}
                      value={kangxiNumDraft}
                      onChange={(event) => handleKangxiNumberChange(event.target.value)}
                    />
                  </div>
                </div>
              </details>

              <button
                type="button"
                className="btn btn-ghost"
                aria-label={t("filters.clear_all")}
                disabled={activeCount === 0 && !filters.sort}
                onClick={clearAllFilters}
              >
                {t("filters.clear")}
              </button>
            </form>
          </search>
        </details>
      </aside>

      <div className="lexicon-main-col">
        <div className="lexicon-toolbar">
          <p className="lexicon-results-summary" aria-live="polite">
            {radicalsQuery.isPending
              ? t("pagination.loading")
              : t("pagination.showing", { shown: items.length, total })}
          </p>

          <ViewModeToggle viewMode={viewMode} onChange={setViewMode} />
        </div>

        {filters.canonicalRadicalId && canonicalLabel && (
          <section className="lexicon-active-strip" aria-label={t("filters.active_label")}>
            {(() => {
              const pillLabel = t("cross_filter.canonical_radical", { label: canonicalLabel });
              return (
                <button
                  type="button"
                  className="cross-filter-pill"
                  aria-label={t("filters.remove_pill", { label: pillLabel })}
                  onClick={() => updateFilters({ ...filters, canonicalRadicalId: undefined })}
                >
                  <span>{pillLabel}</span>
                  <Icon name="close" className="icon-sm" />
                </button>
              );
            })()}
          </section>
        )}

        {radicalsQuery.isError && (
          <section className="lexicon-empty-state" role="alert">
            <p>{errorMessage}</p>
            <button
              type="button"
              className="btn btn-secondary"
              onClick={() => void radicalsQuery.refetch()}
            >
              {t("pagination.retry")}
            </button>
          </section>
        )}

        {!radicalsQuery.isPending &&
          !radicalsQuery.isError &&
          items.length === 0 &&
          (activeCount === 0 && total === 0 ? (
            <LexiconUnsyncedEmpty />
          ) : (
            <LexiconNoMatchesEmpty
              title={t("empty.no_radical_matches_title")}
              body={t("empty.no_radical_matches_body")}
              onClearFilters={clearAllFilters}
            />
          ))}

        {items.length > 0 && (
          <RadicalResultList
            items={items}
            viewMode={viewMode}
            locale={locale}
            badgeMap={badgeMap}
            formatPosition={formatPosition}
          />
        )}

        <LexiconPagination
          hasNextPage={Boolean(radicalsQuery.hasNextPage)}
          isFetchingNextPage={radicalsQuery.isFetchingNextPage}
          total={total}
          shown={items.length}
          onLoadMore={() => void radicalsQuery.fetchNextPage()}
        />
      </div>
    </section>
  );
}
