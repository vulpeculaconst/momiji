import "./shared.css";
import "./KanjiListPage.css";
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
import { useCallback, useEffect, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useSearchParams } from "react-router";
import { apiClient } from "../../lib/api";
import { Icon } from "../../ui";
import {
  LexiconNoMatchesEmpty,
  LexiconPagination,
  LexiconUnsyncedEmpty,
  ViewModeToggle,
} from "./components";
import {
  LEXICON_PAGE_SIZE,
  useCurrentLocale,
  useDebouncedSearch,
  useDocumentTitle,
  useLexiconErrorMessage,
  useLexiconViewMode,
  useRailDetailsState,
  useResolvedCrossFilterLabel,
} from "./shared";

const STROKE_INPUT_RE = /^\d+$/;

function parseStrokeBound(raw: string): number | undefined {
  const trimmed = raw.trim();
  if (!STROKE_INPUT_RE.test(trimmed)) {
    return undefined;
  }
  const value = Number.parseInt(trimmed, 10);
  return value >= 1 && value <= 64 ? value : undefined;
}

export function KanjiListPage() {
  const { t } = useTranslation("lexicon");
  const locale = useCurrentLocale();
  const [searchParams, setSearchParams] = useSearchParams();
  const [viewMode, setViewMode] = useLexiconViewMode();
  const railState = useRailDetailsState();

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

  const [minStrokesDraft, setMinStrokesDraft] = useState<string>(
    filters.minStrokes !== undefined ? String(filters.minStrokes) : "",
  );
  const [maxStrokesDraft, setMaxStrokesDraft] = useState<string>(
    filters.maxStrokes !== undefined ? String(filters.maxStrokes) : "",
  );

  useEffect(() => {
    setMinStrokesDraft(filters.minStrokes !== undefined ? String(filters.minStrokes) : "");
  }, [filters.minStrokes]);

  useEffect(() => {
    setMaxStrokesDraft(filters.maxStrokes !== undefined ? String(filters.maxStrokes) : "");
  }, [filters.maxStrokes]);

  const hasInvalidStrokeRange =
    filters.minStrokes !== undefined &&
    filters.maxStrokes !== undefined &&
    filters.minStrokes > filters.maxStrokes;

  const radicalLabel = useResolvedCrossFilterLabel("radical", filters.radicalId, locale);
  const componentLabel = useResolvedCrossFilterLabel("component", filters.componentId, locale);
  const phoneticLabel = useResolvedCrossFilterLabel("phonetic", filters.phoneticId, locale);

  const kanjiQuery = useInfiniteQuery({
    queryKey: ["kanji", "list", locale, filters],
    initialPageParam: undefined as string | undefined,
    enabled: !hasInvalidStrokeRange,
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

  const clearAllFilters = useCallback(() => {
    setMinStrokesDraft("");
    setMaxStrokesDraft("");
    setSearchParams([], { replace: false });
  }, [setSearchParams]);

  const handleMinStrokesChange = (raw: string) => {
    setMinStrokesDraft(raw);
    if (raw.trim() === "") {
      updateFilters({ ...filters, minStrokes: undefined });
      return;
    }
    const parsed = parseStrokeBound(raw);
    if (parsed !== undefined) {
      updateFilters({ ...filters, minStrokes: parsed });
    }
  };

  const handleMaxStrokesChange = (raw: string) => {
    setMaxStrokesDraft(raw);
    if (raw.trim() === "") {
      updateFilters({ ...filters, maxStrokes: undefined });
      return;
    }
    const parsed = parseStrokeBound(raw);
    if (parsed !== undefined) {
      updateFilters({ ...filters, maxStrokes: parsed });
    }
  };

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
                <label className="lexicon-field-label" htmlFor="kanji-filter-sort">
                  {t("filters.sort_label")}
                </label>
                <div className="lexicon-select-wrap">
                  <select
                    id="kanji-filter-sort"
                    className="field-select"
                    value={filters.sort ?? "id"}
                    onChange={(event) => {
                      const val = event.target.value as KanjiSortOption;
                      updateFilters({ ...filters, sort: val === "id" ? undefined : val });
                    }}
                  >
                    {KANJI_SORT_OPTIONS.map((option) => (
                      <option key={option} value={option}>
                        {t(`sort.${option}`)}
                      </option>
                    ))}
                  </select>
                  <Icon name="chevron-down" className="icon-sm lexicon-select-chevron" />
                </div>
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
                    <label className="lexicon-field-label" htmlFor="kanji-filter-grade">
                      {t("filters.grade_label")}
                    </label>
                    <div className="lexicon-select-wrap">
                      <select
                        id="kanji-filter-grade"
                        className="field-select"
                        value={filters.grade !== undefined ? String(filters.grade) : ""}
                        onChange={(event) => {
                          const raw = event.target.value;
                          updateFilters({
                            ...filters,
                            grade: raw ? Number.parseInt(raw, 10) : undefined,
                          });
                        }}
                      >
                        <option value="">{t("grade.all")}</option>
                        {JOYO_GRADES.map((grade) => (
                          <option key={grade} value={String(grade)}>
                            {t(`grade.g${grade}`)}
                          </option>
                        ))}
                      </select>
                      <Icon name="chevron-down" className="icon-sm lexicon-select-chevron" />
                    </div>
                  </div>

                  <fieldset className="lexicon-fieldset">
                    <legend className="lexicon-field-label">{t("filters.strokes_label")}</legend>
                    <div className="kanji-stroke-pair">
                      <div className="kanji-stroke-field">
                        <label className="lexicon-sub-label" htmlFor="kanji-min-strokes">
                          {t("filters.min_strokes_label")}
                        </label>
                        <input
                          id="kanji-min-strokes"
                          className="field-control"
                          type="number"
                          min={1}
                          max={64}
                          inputMode="numeric"
                          aria-invalid={hasInvalidStrokeRange ? "true" : undefined}
                          value={minStrokesDraft}
                          onChange={(event) => handleMinStrokesChange(event.target.value)}
                        />
                      </div>
                      <div className="kanji-stroke-field">
                        <label className="lexicon-sub-label" htmlFor="kanji-max-strokes">
                          {t("filters.max_strokes_label")}
                        </label>
                        <input
                          id="kanji-max-strokes"
                          className="field-control"
                          type="number"
                          min={1}
                          max={64}
                          inputMode="numeric"
                          aria-invalid={hasInvalidStrokeRange ? "true" : undefined}
                          value={maxStrokesDraft}
                          onChange={(event) => handleMaxStrokesChange(event.target.value)}
                        />
                      </div>
                    </div>
                    {hasInvalidStrokeRange && (
                      <p className="lexicon-field-error" role="alert">
                        <Icon name="alert" className="icon-sm" />
                        <span>{t("err.kanji.stroke_range.invalid")}</span>
                      </p>
                    )}
                  </fieldset>

                  <div className="lexicon-rail-group">
                    <label className="lexicon-field-label" htmlFor="kanji-filter-composition">
                      {t("filters.composition_label")}
                    </label>
                    <div className="lexicon-select-wrap">
                      <select
                        id="kanji-filter-composition"
                        className="field-select"
                        value={filters.compositionType ?? ""}
                        onChange={(event) => {
                          const raw = event.target.value;
                          updateFilters({
                            ...filters,
                            compositionType: raw ? (raw as RikushoType) : undefined,
                          });
                        }}
                      >
                        <option value="">{t("filters.any")}</option>
                        {RIKU_SHO_TYPES.map((type) => (
                          <option key={type} value={type}>
                            {t(`composition.${type}`)}
                          </option>
                        ))}
                      </select>
                      <Icon name="chevron-down" className="icon-sm lexicon-select-chevron" />
                    </div>
                  </div>
                </div>
              </details>

              <button
                type="button"
                className="btn btn-ghost"
                disabled={activeCount === 0 && !filters.sort}
                onClick={clearAllFilters}
              >
                {t("empty.clear_filters")}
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
                          {item.jlptLevel !== null && item.jlptLevel !== undefined && (
                            <span className="badge">
                              {t("jlpt.short", { level: item.jlptLevel })}
                            </span>
                          )}
                          <span className="badge">
                            {t("counts.strokes", { count: item.strokeCount })}
                          </span>
                          {item.compositionType === "phono_semantic" && (
                            <span className="chip chip-phonetic" lang="ja">
                              形声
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
