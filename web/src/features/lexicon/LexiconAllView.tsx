import "./LexiconLayout.css";
import "./LexiconFilterBar.css";
import "./LexiconAllView.css";
import type { LexiconEntryListItem } from "@momiji/core/api";
import {
  buildLexiconSearchEntries,
  countActiveLexiconAllFilters,
  getDefaultLexiconAllSortOrder,
  getEffectiveLexiconAllSort,
  getEffectiveLexiconAllSortOrder,
  LEXICON_ALL_SORT_OPTIONS,
  type LexiconAllFilterState,
  type LexiconAllSortOption,
  type LexiconViewMode,
  parseLexiconAllFilters,
  serializeLexiconAllFilters,
  toLexiconEntryListParams,
} from "@momiji/core/lexicon";
import { useOverlayBadgesLookup } from "@momiji/react";
import { useInfiniteQuery } from "@tanstack/react-query";
import { useCallback, useId, useMemo } from "react";
import { useTranslation } from "react-i18next";
import { useSearchParams } from "react-router";
import { apiClient } from "../../lib/api";
import {
  AlertBanner,
  Button,
  Divider,
  Icon,
  Popover,
  StrokeRangeSlider,
  type ThemedSelectOption,
} from "../../ui";
import { useOptionalAuth } from "../auth";
import { LexiconEntryResultList } from "./LexiconEntryResultList";
import { LexiconNoMatchesEmpty } from "./LexiconNoMatchesEmpty";
import { LexiconPagination } from "./LexiconPagination";
import { LexiconUnsyncedEmpty } from "./LexiconUnsyncedEmpty";
import { useCurrentLocale } from "./lexiconLocale";
import { LEXICON_PAGE_SIZE } from "./lexiconPaginationConfig";
import { SortControl } from "./SortControl";
import { useLexiconErrorMessage } from "./useLexiconErrorMessage";
import { usePositionLabel } from "./usePositionLabel";
import { ViewModeToggle } from "./ViewModeToggle";

const EMPTY_LEXICON_ITEMS: readonly LexiconEntryListItem[] = [];

function formatStrokeBadge(
  minStrokes: number | undefined,
  maxStrokes: number | undefined,
): string | undefined {
  if (minStrokes === undefined && maxStrokes === undefined) {
    return undefined;
  }
  if (minStrokes !== undefined && maxStrokes !== undefined) {
    return minStrokes === maxStrokes ? String(minStrokes) : `${minStrokes}–${maxStrokes}`;
  }
  if (minStrokes !== undefined) {
    return `${minStrokes}+`;
  }
  return `≤${maxStrokes}`;
}

export interface LexiconAllViewProps {
  q: string | undefined;
  viewMode: LexiconViewMode;
  onViewModeChange: (mode: LexiconViewMode) => void;
  onResetSearch: () => void;
}

export function LexiconAllView({
  q,
  viewMode,
  onViewModeChange,
  onResetSearch,
}: LexiconAllViewProps) {
  const { t } = useTranslation("lexicon");
  const locale = useCurrentLocale();
  const baseId = useId();
  const strokeTitleId = `${baseId}-strokes-title`;
  const formatPosition = usePositionLabel();
  const [searchParams, setSearchParams] = useSearchParams();
  const auth = useOptionalAuth();
  const isAuthenticated = Boolean(auth?.user && !auth.user.mustChangePassword);

  const filters = useMemo<LexiconAllFilterState>(
    () => ({ ...parseLexiconAllFilters(searchParams), q }),
    [q, searchParams],
  );
  const activeCount = useMemo(() => countActiveLexiconAllFilters(filters), [filters]);
  const effectiveSort = getEffectiveLexiconAllSort(filters);
  const defaultOrder = getDefaultLexiconAllSortOrder(effectiveSort);
  const effectiveOrder = getEffectiveLexiconAllSortOrder(filters);
  const hasCustomOrder = defaultOrder !== undefined && effectiveOrder !== defaultOrder;
  const hasStrokeFilter = filters.minStrokes !== undefined || filters.maxStrokes !== undefined;
  const hasClearableFilters = activeCount > 0 || Boolean(filters.sort) || hasCustomOrder;

  const updateFilters = useCallback(
    (next: LexiconAllFilterState, replace = false) => {
      setSearchParams(buildLexiconSearchEntries("all", serializeLexiconAllFilters(next)), {
        replace,
      });
    },
    [setSearchParams],
  );

  const entriesQuery = useInfiniteQuery({
    queryKey: ["lexicon", "entries", locale, filters],
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam, signal }) =>
      apiClient.lexicon.listEntries(
        toLexiconEntryListParams(filters, locale, pageParam, LEXICON_PAGE_SIZE),
        { signal },
      ),
    getNextPageParam: (lastPage) => lastPage.nextCursor || undefined,
  });

  const errorMessage = useLexiconErrorMessage(entriesQuery.error);

  const items = useMemo(
    () => entriesQuery.data?.pages.flatMap((page) => page.items) ?? EMPTY_LEXICON_ITEMS,
    [entriesQuery.data],
  );
  const total = entriesQuery.data?.pages[0]?.total ?? 0;
  const kanjiTotal = entriesQuery.data?.pages[0]?.kanjiTotal ?? 0;
  const radicalTotal = entriesQuery.data?.pages[0]?.radicalTotal ?? 0;

  const itemIds = useMemo(() => items.map((item) => item.id), [items]);
  const { badgeMap } = useOverlayBadgesLookup(itemIds, isAuthenticated);

  const clearAllFilters = useCallback(() => {
    onResetSearch();
    setSearchParams(buildLexiconSearchEntries("all"), { replace: false });
  }, [onResetSearch, setSearchParams]);

  const sortOptions = useMemo<readonly ThemedSelectOption<LexiconAllSortOption>[]>(
    () =>
      LEXICON_ALL_SORT_OPTIONS.map((option) => ({
        value: option,
        label: t(`sort.${option}`),
      })),
    [t],
  );

  const strokeBadge = formatStrokeBadge(filters.minStrokes, filters.maxStrokes);

  const strokeRangeSummary = useMemo(() => {
    if (!hasStrokeFilter) {
      return t("filters.any");
    }
    const minVal = filters.minStrokes ?? 1;
    const maxVal = filters.maxStrokes ?? Math.max(30, minVal);
    if (minVal === maxVal) {
      return t("counts.strokes", { count: minVal });
    }
    return `${minVal} – ${t("counts.strokes", { count: maxVal })}`;
  }, [filters.maxStrokes, filters.minStrokes, hasStrokeFilter, t]);

  return (
    <div className="lexicon-main-col">
      <section className="lexicon-filter-bar" aria-label={t("filters.heading")}>
        <div className="lexicon-filter-bar-row">
          <SortControl
            value={effectiveSort}
            options={sortOptions}
            order={effectiveOrder}
            defaultOrder={defaultOrder}
            onSortChange={(val) => updateFilters({ ...filters, sort: val, order: undefined })}
            onOrderChange={(nextOrder) => updateFilters({ ...filters, order: nextOrder })}
          />

          <Popover placement="bottom" align="start">
            <Popover.Trigger
              className="btn btn-secondary lexicon-more-toggle"
              data-active={hasStrokeFilter ? "true" : undefined}
            >
              <Icon name="sliders" className="icon-sm" />
              <span>{t("all.stroke_filter_label")}</span>
              {strokeBadge && <span className="badge lexicon-more-badge">{strokeBadge}</span>}
              <Icon name="chevron-down" className="icon-sm lexicon-more-chevron" />
            </Popover.Trigger>
            <Popover.Content ariaLabelledBy={strokeTitleId} className="lexicon-stroke-popover">
              {({ close }) => (
                <div className="lexicon-stroke-popover-body">
                  <fieldset className="lexicon-fieldset">
                    <legend id={strokeTitleId} className="field-kicker">
                      {t("filters.strokes_label")}
                    </legend>
                    <StrokeRangeSlider
                      minBound={1}
                      maxBound={30}
                      minValue={filters.minStrokes}
                      maxValue={filters.maxStrokes}
                      minAriaLabel={t("filters.min_strokes_label")}
                      maxAriaLabel={t("filters.max_strokes_label")}
                      rangeSummary={strokeRangeSummary}
                      onChange={(nextMin, nextMax) =>
                        updateFilters(
                          {
                            ...filters,
                            minStrokes: nextMin,
                            maxStrokes: nextMax,
                          },
                          true,
                        )
                      }
                    />
                  </fieldset>
                  {hasStrokeFilter && (
                    <>
                      <Divider variant="inset" spacing="none" />
                      <div className="lexicon-stroke-popover-actions">
                        <Button
                          variant="ghost"
                          onClick={() => {
                            updateFilters({
                              ...filters,
                              minStrokes: undefined,
                              maxStrokes: undefined,
                            });
                            close();
                          }}
                        >
                          {t("all.stroke_filter_reset")}
                        </Button>
                      </div>
                    </>
                  )}
                </div>
              )}
            </Popover.Content>
          </Popover>

          {hasClearableFilters && (
            <Button variant="ghost" aria-label={t("filters.clear_all")} onClick={clearAllFilters}>
              {t("filters.clear")}
            </Button>
          )}
        </div>
      </section>

      <Divider variant="section" spacing="none" />

      <div className="lexicon-toolbar">
        <div className="lexicon-toolbar-meta">
          {!(entriesQuery.isError && items.length === 0) && (
            <p className="lexicon-results-summary" aria-live="polite">
              {entriesQuery.isPending
                ? t("pagination.loading")
                : t("pagination.showing", { shown: items.length, total })}
            </p>
          )}
          {!entriesQuery.isPending && total > 0 && (
            <p className="lexicon-all-breakdown">
              {t("all.breakdown", {
                kanji: t("counts.kanji", { count: kanjiTotal }),
                radicals: t("counts.radicals", { count: radicalTotal }),
              })}
            </p>
          )}
        </div>

        <ViewModeToggle viewMode={viewMode} onChange={onViewModeChange} />
      </div>

      {entriesQuery.isError && (
        <AlertBanner
          tone="error"
          action={
            <Button
              variant="secondary"
              onClick={() =>
                void (entriesQuery.isFetchNextPageError
                  ? entriesQuery.fetchNextPage()
                  : entriesQuery.refetch())
              }
            >
              {t("pagination.retry")}
            </Button>
          }
        >
          {errorMessage}
        </AlertBanner>
      )}

      {!entriesQuery.isPending &&
        !entriesQuery.isError &&
        items.length === 0 &&
        (activeCount === 0 && total === 0 ? (
          <LexiconUnsyncedEmpty />
        ) : (
          <LexiconNoMatchesEmpty
            title={t("all.empty_title")}
            body={t("all.empty_body")}
            onClearFilters={clearAllFilters}
          />
        ))}

      {items.length > 0 && (
        <LexiconEntryResultList
          items={items}
          viewMode={viewMode}
          locale={locale}
          badgeMap={badgeMap}
          formatPosition={formatPosition}
        />
      )}

      <LexiconPagination
        hasNextPage={Boolean(entriesQuery.hasNextPage)}
        isFetchingNextPage={entriesQuery.isFetchingNextPage}
        total={total}
        shown={items.length}
        onLoadMore={() => void entriesQuery.fetchNextPage()}
      />
    </div>
  );
}
