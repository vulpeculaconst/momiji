import "./shared.css";
import {
  countActiveKanjiFilters,
  countSecondaryKanjiFilters,
  formatReadingDisplay,
  groupKanjiReadings,
  isLocaleFallback,
  JLPT_LEVELS,
  JOYO_GRADES,
  KANJI_SORT_OPTIONS,
  type KanjiFilterState,
  type KanjiSortOption,
  parseKanjiFilters,
  RIKU_SHO_TYPES,
  type RikushoType,
  serializeKanjiFilters,
  splitKanjiMeanings,
  toKanjiListParams,
} from "@momiji/core/lexicon";
import { useInfiniteQuery } from "@tanstack/react-query";
import { useCallback, useEffect, useId, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useSearchParams } from "react-router";
import { apiClient } from "../../lib/api";
import {
  BookmarkShubunBadge,
  Icon,
  StrokeRangeSlider,
  ThemedSelect,
  type ThemedSelectOption,
} from "../../ui";
import { useOptionalAuth } from "../auth";
import { useOverlayBadgesLookup } from "../overlays";
import {
  LexiconNoMatchesEmpty,
  LexiconPagination,
  LexiconUnsyncedEmpty,
  ViewModeToggle,
} from "./components";
import {
  getRikushoIconName,
  LEXICON_PAGE_SIZE,
  useCurrentLocale,
  useDebouncedSearch,
  useDocumentTitle,
  useLexiconErrorMessage,
  useLexiconViewMode,
  useRailDetailsState,
  useResolvedCrossFilterLabel,
} from "./shared";

export function KanjiListPage() {
  const { t } = useTranslation("lexicon");
  const locale = useCurrentLocale();
  const baseId = useId();
  const sortId = `${baseId}-sort`;
  const sortLabelId = `${baseId}-sort-label`;
  const gradeId = `${baseId}-grade`;
  const gradeLabelId = `${baseId}-grade-label`;
  const compId = `${baseId}-composition`;
  const compLabelId = `${baseId}-composition-label`;
  const [searchParams, setSearchParams] = useSearchParams();
  const [viewMode, setViewMode] = useLexiconViewMode();
  const railState = useRailDetailsState();
  const auth = useOptionalAuth();
  const isAuthenticated = Boolean(auth?.user && !auth.user.mustChangePassword);

  useDocumentTitle(t("meta.title_kanji"));

  const filters = useMemo(() => parseKanjiFilters(searchParams), [searchParams]);
  const activeCount = useMemo(() => countActiveKanjiFilters(filters), [filters]);
  const secondaryCount = useMemo(() => countSecondaryKanjiFilters(filters), [filters]);

  const [moreOpen, setMoreOpen] = useState<boolean>(() => secondaryCount > 0);
  useEffect(() => {
    if (secondaryCount > 0) {
      setMoreOpen(true);
    }
  }, [secondaryCount]);

  const updateFilters = useCallback(
    (next: KanjiFilterState, replace = false) => {
      setSearchParams(serializeKanjiFilters(next), { replace });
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

  const radicalLabel = useResolvedCrossFilterLabel("radical", filters.radicalId, locale);
  const componentLabel = useResolvedCrossFilterLabel("component", filters.componentId, locale);
  const phoneticLabel = useResolvedCrossFilterLabel("phonetic", filters.phoneticId, locale);

  const kanjiQuery = useInfiniteQuery({
    queryKey: ["kanji", "list", locale, filters],
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam, signal }) =>
      apiClient.kanji.list(toKanjiListParams(filters, locale, pageParam, LEXICON_PAGE_SIZE), {
        signal,
      }),
    getNextPageParam: (lastPage) => lastPage.nextCursor || undefined,
  });

  const errorMessage = useLexiconErrorMessage(kanjiQuery.error);

  const items = useMemo(
    () => kanjiQuery.data?.pages.flatMap((page) => page.items) ?? [],
    [kanjiQuery.data],
  );
  const total = kanjiQuery.data?.pages[0]?.total ?? 0;
  const itemIds = useMemo(() => items.map((item) => item.id), [items]);
  const { badgeMap } = useOverlayBadgesLookup(itemIds, isAuthenticated);

  const clearAllFilters = useCallback(() => {
    setSearchParams([], { replace: false });
  }, [setSearchParams]);

  const sortOptions = useMemo<readonly ThemedSelectOption<KanjiSortOption>[]>(
    () =>
      KANJI_SORT_OPTIONS.map((option) => ({
        value: option,
        label: t(`sort.${option}`),
      })),
    [t],
  );

  const gradeOptions = useMemo<readonly ThemedSelectOption<string>[]>(
    () => [
      { value: "all", label: t("grade.all") },
      ...JOYO_GRADES.map((grade) => ({
        value: String(grade),
        label: t(`grade.g${grade}`),
      })),
    ],
    [t],
  );

  const compositionOptions = useMemo<readonly ThemedSelectOption<"" | RikushoType>[]>(
    () => [
      { value: "", label: t("filters.any") },
      ...RIKU_SHO_TYPES.map((type) => ({
        value: type,
        label: t(`composition.${type}`),
        icon: getRikushoIconName(type),
      })),
    ],
    [t],
  );

  const strokeRangeSummary = useMemo(() => {
    if (filters.minStrokes === undefined && filters.maxStrokes === undefined) {
      return t("filters.any");
    }
    const minVal = filters.minStrokes ?? 1;
    const maxVal = filters.maxStrokes ?? 30;
    if (minVal === maxVal) {
      return t("counts.strokes", { count: minVal });
    }
    return `${minVal} – ${t("counts.strokes", { count: maxVal })}`;
  }, [filters.maxStrokes, filters.minStrokes, t]);

  const crossFilterPills: Array<{ key: string; label: string; onClear: () => void }> = [];
  if (filters.radicalId && radicalLabel) {
    crossFilterPills.push({
      key: `radical:${filters.radicalId}`,
      label: t("cross_filter.radical", { label: radicalLabel }),
      onClear: () => updateFilters({ ...filters, radicalId: undefined }),
    });
  }
  if (filters.componentId && componentLabel) {
    crossFilterPills.push({
      key: `component:${filters.componentId}`,
      label: t("cross_filter.component", { label: componentLabel }),
      onClear: () => updateFilters({ ...filters, componentId: undefined }),
    });
  }
  if (filters.phoneticId && phoneticLabel) {
    crossFilterPills.push({
      key: `phonetic:${filters.phoneticId}`,
      label: t("cross_filter.phonetic", { label: phoneticLabel }),
      onClear: () => updateFilters({ ...filters, phoneticId: undefined }),
    });
  }

  return (
    <section className="lexicon-workspace" aria-label={t("tabs.kanji")}>
      <h1 className="visually-hidden">{t("meta.title_kanji")}</h1>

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
                <label className="lexicon-field-label" htmlFor="kanji-filter-q">
                  {t("filters.search_kanji_label")}
                </label>
                <div className="lexicon-search-wrap">
                  <input
                    id="kanji-filter-q"
                    className="field-control lexicon-search-input"
                    type="search"
                    placeholder={t("filters.search_kanji_placeholder")}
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
                        label: t("filters.search_kanji_label"),
                      })}
                      onClick={search.clear}
                    >
                      <Icon name="close" className="icon-sm" />
                    </button>
                  )}
                </div>
              </div>

              <fieldset className="lexicon-fieldset">
                <legend className="lexicon-field-label">{t("filters.jlpt_label")}</legend>
                <div className="lexicon-pill-grid">
                  <button
                    type="button"
                    className="lexicon-rail-pill"
                    aria-pressed={filters.jlpt === undefined}
                    onClick={() => updateFilters({ ...filters, jlpt: undefined })}
                  >
                    {t("jlpt.all")}
                  </button>
                  {JLPT_LEVELS.map((level) => {
                    const active = filters.jlpt === level;
                    return (
                      <button
                        key={level}
                        type="button"
                        className="lexicon-rail-pill"
                        aria-label={t(`jlpt.n${level}`)}
                        aria-pressed={active}
                        onClick={() =>
                          updateFilters({ ...filters, jlpt: active ? undefined : level })
                        }
                      >
                        {t("jlpt.short", { level })}
                      </button>
                    );
                  })}
                </div>
              </fieldset>

              <div className="lexicon-rail-group">
                <label id={sortLabelId} className="lexicon-field-label" htmlFor={sortId}>
                  {t("filters.sort_label")}
                </label>
                <ThemedSelect
                  id={sortId}
                  labelId={sortLabelId}
                  value={filters.sort ?? "id"}
                  options={sortOptions}
                  onChange={(val) =>
                    updateFilters({ ...filters, sort: val === "id" ? undefined : val })
                  }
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
                    <label id={gradeLabelId} className="lexicon-field-label" htmlFor={gradeId}>
                      {t("filters.grade_label")}
                    </label>
                    <ThemedSelect
                      id={gradeId}
                      labelId={gradeLabelId}
                      value={filters.grade !== undefined ? String(filters.grade) : "all"}
                      options={gradeOptions}
                      onChange={(val) =>
                        updateFilters({
                          ...filters,
                          grade: val === "all" ? undefined : Number.parseInt(val, 10),
                        })
                      }
                    />
                  </div>

                  <fieldset className="lexicon-fieldset">
                    <legend className="lexicon-field-label">{t("filters.strokes_label")}</legend>
                    <StrokeRangeSlider
                      minBound={1}
                      maxBound={30}
                      minValue={filters.minStrokes}
                      maxValue={filters.maxStrokes}
                      minAriaLabel={t("filters.min_strokes_label")}
                      maxAriaLabel={t("filters.max_strokes_label")}
                      rangeSummary={strokeRangeSummary}
                      onChange={(nextMin, nextMax) =>
                        updateFilters({
                          ...filters,
                          minStrokes: nextMin,
                          maxStrokes: nextMax,
                        })
                      }
                    />
                  </fieldset>

                  <div className="lexicon-rail-group">
                    <label id={compLabelId} className="lexicon-field-label" htmlFor={compId}>
                      {t("filters.composition_label")}
                    </label>
                    <ThemedSelect
                      id={compId}
                      labelId={compLabelId}
                      value={filters.compositionType ?? ""}
                      options={compositionOptions}
                      onChange={(val) =>
                        updateFilters({
                          ...filters,
                          compositionType: val === "" ? undefined : val,
                        })
                      }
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
            {kanjiQuery.isPending
              ? t("pagination.loading")
              : t("pagination.showing", { shown: items.length, total })}
          </p>

          <ViewModeToggle viewMode={viewMode} onChange={setViewMode} />
        </div>

        {crossFilterPills.length > 0 && (
          <section className="lexicon-active-strip" aria-label={t("filters.active_label")}>
            {crossFilterPills.map((pill) => (
              <button
                key={pill.key}
                type="button"
                className="cross-filter-pill"
                aria-label={t("filters.remove_pill", { label: pill.label })}
                onClick={pill.onClear}
              >
                <span>{pill.label}</span>
                <Icon name="close" className="icon-sm" />
              </button>
            ))}
          </section>
        )}

        {kanjiQuery.isError && (
          <section className="lexicon-empty-state" role="alert">
            <p>{errorMessage}</p>
            <button
              type="button"
              className="btn btn-secondary"
              onClick={() => void kanjiQuery.refetch()}
            >
              {t("pagination.retry")}
            </button>
          </section>
        )}

        {!kanjiQuery.isPending &&
          !kanjiQuery.isError &&
          items.length === 0 &&
          (activeCount === 0 && total === 0 ? (
            <LexiconUnsyncedEmpty />
          ) : (
            <LexiconNoMatchesEmpty
              title={t("empty.no_kanji_matches_title")}
              body={t("empty.no_kanji_matches_body")}
              onClearFilters={clearAllFilters}
            />
          ))}

        {items.length > 0 && (
          <ul className={viewMode === "rows" ? "index-row-list" : "scholar-tile-grid"}>
            {items.map((item) => {
              const { primary, secondary } = splitKanjiMeanings(item.meanings);
              const meaningList = primary.length > 0 ? primary : secondary;
              const meaningText = meaningList.map((m) => m.text).join(", ");
              const grouped = groupKanjiReadings(item.readings);
              const onPreview = grouped.on
                .slice(0, 2)
                .map((r) => formatReadingDisplay(r))
                .join(" · ");
              const kunPreview = grouped.kun
                .slice(0, 2)
                .map((r) => formatReadingDisplay(r))
                .join(" · ");
              const readingsText = [onPreview, kunPreview].filter(Boolean).join(" / ");
              const fallback = isLocaleFallback(locale, item.resolvedLocale);

              return (
                <li key={item.id} className={viewMode === "rows" ? "index-row-item" : undefined}>
                  <Link
                    className={viewMode === "rows" ? "index-row-link" : "scholar-tile-link"}
                    to={`/lexicon/kanji/${item.id}`}
                  >
                    {viewMode === "rows" ? (
                      <>
                        <span className="index-row-char" lang="ja">
                          {item.character}
                        </span>
                        <span className="index-row-body">
                          <span className="index-row-top">
                            <span className="index-row-meaning">{meaningText}</span>
                          </span>
                          {readingsText && (
                            <span className="index-row-readings" lang="ja">
                              {readingsText}
                            </span>
                          )}
                        </span>
                        <span className="index-row-meta">
                          {badgeMap.get(item.id)?.bookmarked && <BookmarkShubunBadge size="sm" />}
                          {item.jlptLevel !== null && item.jlptLevel !== undefined && (
                            <span className="badge">
                              {t("jlpt.short", { level: item.jlptLevel })}
                            </span>
                          )}
                          <span className="badge">
                            {t("counts.strokes", { count: item.strokeCount })}
                          </span>
                          {item.compositionType === "phono_semantic" && (
                            <span className="chip chip-phonetic">
                              {t("composition.phono_semantic")}
                            </span>
                          )}
                          {fallback && (
                            <span className="badge">
                              {locale}→{item.resolvedLocale}
                            </span>
                          )}
                        </span>
                      </>
                    ) : (
                      <>
                        <div className="scholar-tile-head">
                          <span className="index-row-char" lang="ja">
                            {item.character}
                          </span>
                          <span className="scholar-tile-meta">
                            {badgeMap.get(item.id)?.bookmarked && <BookmarkShubunBadge size="sm" />}
                            {item.jlptLevel !== null && item.jlptLevel !== undefined && (
                              <span className="badge">
                                {t("jlpt.short", { level: item.jlptLevel })}
                              </span>
                            )}
                            <span className="badge">{item.strokeCount}</span>
                          </span>
                        </div>
                        <span className="index-row-meaning">{meaningText}</span>
                        {readingsText && (
                          <span className="index-row-readings" lang="ja">
                            {readingsText}
                          </span>
                        )}
                      </>
                    )}
                  </Link>
                </li>
              );
            })}
          </ul>
        )}

        <LexiconPagination
          hasNextPage={Boolean(kanjiQuery.hasNextPage)}
          isFetchingNextPage={kanjiQuery.isFetchingNextPage}
          total={total}
          shown={items.length}
          onLoadMore={() => void kanjiQuery.fetchNextPage()}
        />
      </div>
    </section>
  );
}
