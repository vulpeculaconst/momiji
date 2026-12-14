import type { KanjiListItem } from "@momiji/core/api";
import {
  buildLexiconSearchEntries,
  countActiveKanjiFilters,
  countSecondaryKanjiFilters,
  getDefaultKanjiSortOrder,
  getEffectiveKanjiSort,
  getEffectiveKanjiSortOrder,
  JLPT_LEVELS,
  type JlptLevel,
  JOYO_GRADES,
  KANJI_SORT_OPTIONS,
  type KanjiFilterState,
  type KanjiSortOption,
  type LexiconSortOrder,
  type LexiconViewMode,
  parseKanjiFilters,
  RIKU_SHO_TYPES,
  type RikushoType,
  serializeKanjiFilters,
  toKanjiListParams,
} from "@momiji/core/lexicon";
import { useInfiniteQuery } from "@tanstack/react-query";
import { useCallback, useEffect, useId, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { useSearchParams } from "react-router";
import { apiClient } from "../../lib/api";
import {
  Icon,
  SegmentedControl,
  type SegmentedControlOption,
  StrokeRangeSlider,
  ThemedSelect,
  type ThemedSelectOption,
} from "../../ui";
import { useOptionalAuth } from "../auth";
import { useOverlayBadgesLookup } from "../overlays";
import { KanjiResultList } from "./KanjiResultList";
import { LexiconNoMatchesEmpty } from "./LexiconNoMatchesEmpty";
import { LexiconPagination } from "./LexiconPagination";
import { LexiconUnsyncedEmpty } from "./LexiconUnsyncedEmpty";
import {
  getRikushoIconName,
  LEXICON_PAGE_SIZE,
  useCurrentLocale,
  useLexiconErrorMessage,
  useResolvedCrossFilterLabel,
} from "./shared";
import { ViewModeToggle } from "./ViewModeToggle";

const EMPTY_KANJI_ITEMS: readonly KanjiListItem[] = [];

export interface KanjiLexiconViewProps {
  q: string | undefined;
  viewMode: LexiconViewMode;
  onViewModeChange: (mode: LexiconViewMode) => void;
  onResetSearch: () => void;
}

export function KanjiLexiconView({
  q,
  viewMode,
  onViewModeChange,
  onResetSearch,
}: KanjiLexiconViewProps) {
  const { t } = useTranslation("lexicon");
  const locale = useCurrentLocale();
  const baseId = useId();
  const sortId = `${baseId}-sort`;
  const sortLabelId = `${baseId}-sort-label`;
  const gradeId = `${baseId}-grade`;
  const gradeLabelId = `${baseId}-grade-label`;
  const compId = `${baseId}-composition`;
  const compLabelId = `${baseId}-composition-label`;
  const morePanelId = `${baseId}-more-panel`;
  const [searchParams, setSearchParams] = useSearchParams();
  const auth = useOptionalAuth();
  const isAuthenticated = Boolean(auth?.user && !auth.user.mustChangePassword);

  const filters = useMemo<KanjiFilterState>(
    () => ({ ...parseKanjiFilters(searchParams), q }),
    [q, searchParams],
  );
  const activeCount = useMemo(() => countActiveKanjiFilters(filters), [filters]);
  const secondaryCount = useMemo(() => countSecondaryKanjiFilters(filters), [filters]);
  const effectiveSort = getEffectiveKanjiSort(filters);
  const defaultOrder = getDefaultKanjiSortOrder(effectiveSort);
  const effectiveOrder = getEffectiveKanjiSortOrder(filters);
  const hasCustomOrder = defaultOrder !== undefined && effectiveOrder !== defaultOrder;
  const hasClearableFilters = activeCount > 0 || Boolean(filters.sort) || hasCustomOrder;

  const [moreOpen, setMoreOpen] = useState<boolean>(() => secondaryCount > 0);
  useEffect(() => {
    if (secondaryCount > 0) {
      setMoreOpen(true);
    }
  }, [secondaryCount]);

  const updateFilters = useCallback(
    (next: KanjiFilterState, replace = false) => {
      setSearchParams(buildLexiconSearchEntries("kanji", serializeKanjiFilters(next)), {
        replace,
      });
    },
    [setSearchParams],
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
    () => kanjiQuery.data?.pages.flatMap((page) => page.items) ?? EMPTY_KANJI_ITEMS,
    [kanjiQuery.data],
  );
  const total = kanjiQuery.data?.pages[0]?.total ?? 0;
  const itemIds = useMemo(() => items.map((item) => item.id), [items]);
  const { badgeMap } = useOverlayBadgesLookup(itemIds, isAuthenticated);

  const clearAllFilters = useCallback(() => {
    onResetSearch();
    setSearchParams(buildLexiconSearchEntries("kanji"), { replace: false });
  }, [onResetSearch, setSearchParams]);

  const jlptOptions = useMemo<readonly SegmentedControlOption<string>[]>(
    () =>
      JLPT_LEVELS.map((level) => ({
        value: String(level),
        label: t("jlpt.short", { level }),
        ariaLabel: t(`jlpt.n${level}`),
      })),
    [t],
  );

  const selectedJlptValues = useMemo(() => (filters.jlpt ?? []).map(String), [filters.jlpt]);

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
    <div className="lexicon-main-col">
      <section className="lexicon-filter-bar" aria-label={t("filters.heading")}>
        <div className="lexicon-filter-bar-row">
          <SegmentedControl
            multiple
            size="sm"
            ariaLabel={t("filters.jlpt_label")}
            className="lexicon-filter-jlpt"
            options={jlptOptions}
            value={selectedJlptValues}
            onChange={(nextValues) => {
              const nextJlpt = nextValues
                .map((val) => Number.parseInt(val, 10) as JlptLevel)
                .filter((level) => level >= 1 && level <= 5);
              updateFilters({
                ...filters,
                jlpt: nextJlpt.length > 0 ? nextJlpt : undefined,
              });
            }}
          />

          <div className="lexicon-filter-sort">
            <label id={sortLabelId} className="lexicon-filter-inline-label" htmlFor={sortId}>
              {t("filters.sort_label")}
            </label>
            <div className="lexicon-sort-pair">
              <ThemedSelect
                id={sortId}
                labelId={sortLabelId}
                value={effectiveSort}
                options={sortOptions}
                onChange={(val) => updateFilters({ ...filters, sort: val, order: undefined })}
              />
              {(() => {
                const directionLabel =
                  effectiveOrder === undefined
                    ? t("sort.direction_relevance_disabled")
                    : effectiveOrder === "asc"
                      ? t("sort.direction_asc")
                      : t("sort.direction_desc");
                return (
                  <button
                    type="button"
                    className="lexicon-sort-dir-btn"
                    disabled={effectiveOrder === undefined}
                    aria-label={directionLabel}
                    title={directionLabel}
                    onClick={() => {
                      if (effectiveOrder === undefined) {
                        return;
                      }
                      const nextOrder: LexiconSortOrder = effectiveOrder === "asc" ? "desc" : "asc";
                      updateFilters({
                        ...filters,
                        order: nextOrder === defaultOrder ? undefined : nextOrder,
                      });
                    }}
                  >
                    <Icon
                      name={effectiveOrder === "asc" ? "sort-asc" : "sort-desc"}
                      className="icon-sm"
                    />
                  </button>
                );
              })()}
            </div>
          </div>

          <button
            type="button"
            className="btn btn-secondary lexicon-more-toggle"
            aria-expanded={moreOpen}
            aria-controls={morePanelId}
            data-active={secondaryCount > 0 ? "true" : undefined}
            onClick={() => setMoreOpen((prev) => !prev)}
          >
            <Icon name="sliders" className="icon-sm" />
            <span>{t("filters.more_filters")}</span>
            {secondaryCount > 0 && (
              <span className="badge lexicon-more-badge">{secondaryCount}</span>
            )}
            <Icon name="chevron-down" className="icon-sm lexicon-more-chevron" />
          </button>

          {hasClearableFilters && (
            <button
              type="button"
              className="btn btn-ghost"
              aria-label={t("filters.clear_all")}
              onClick={clearAllFilters}
            >
              {t("filters.clear")}
            </button>
          )}
        </div>

        {moreOpen && (
          <div id={morePanelId} className="lexicon-filter-more-panel">
            <div className="lexicon-filter-field">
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

            <div className="lexicon-filter-field">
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
        )}
      </section>

      <div className="lexicon-toolbar">
        <div className="lexicon-toolbar-meta">
          <p className="lexicon-results-summary" aria-live="polite">
            {kanjiQuery.isPending
              ? t("pagination.loading")
              : t("pagination.showing", { shown: items.length, total })}
          </p>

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
        </div>

        <ViewModeToggle viewMode={viewMode} onChange={onViewModeChange} />
      </div>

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
        <KanjiResultList items={items} viewMode={viewMode} locale={locale} badgeMap={badgeMap} />
      )}

      <LexiconPagination
        hasNextPage={Boolean(kanjiQuery.hasNextPage)}
        isFetchingNextPage={kanjiQuery.isFetchingNextPage}
        total={total}
        shown={items.length}
        onLoadMore={() => void kanjiQuery.fetchNextPage()}
      />
    </div>
  );
}
