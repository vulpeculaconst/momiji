import type { RadicalListItem } from "@momiji/core/api";
import {
  buildLexiconSearchEntries,
  countActiveRadicalFilters,
  countSecondaryRadicalFilters,
  getDefaultRadicalSortOrder,
  getEffectiveRadicalSort,
  getEffectiveRadicalSortOrder,
  type LexiconSortOrder,
  type LexiconViewMode,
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
import { useCallback, useEffect, useId, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { useSearchParams } from "react-router";
import { apiClient } from "../../lib/api";
import { Icon, ThemedSelect, type ThemedSelectOption } from "../../ui";
import { useOptionalAuth } from "../auth";
import { useOverlayBadgesLookup } from "../overlays";
import { LexiconNoMatchesEmpty } from "./LexiconNoMatchesEmpty";
import { LexiconPagination } from "./LexiconPagination";
import { LexiconUnsyncedEmpty } from "./LexiconUnsyncedEmpty";
import { RadicalResultList } from "./RadicalResultList";
import {
  getPositionIconName,
  LEXICON_PAGE_SIZE,
  useCurrentLocale,
  useLexiconErrorMessage,
  usePositionLabel,
  useResolvedCrossFilterLabel,
} from "./shared";
import { ViewModeToggle } from "./ViewModeToggle";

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

export interface RadicalsLexiconViewProps {
  q: string | undefined;
  viewMode: LexiconViewMode;
  onViewModeChange: (mode: LexiconViewMode) => void;
  onResetSearch: () => void;
}

export function RadicalsLexiconView({
  q,
  viewMode,
  onViewModeChange,
  onResetSearch,
}: RadicalsLexiconViewProps) {
  const { t } = useTranslation("lexicon");
  const locale = useCurrentLocale();
  const baseId = useId();
  const sortId = `${baseId}-sort`;
  const sortLabelId = `${baseId}-sort-label`;
  const posId = `${baseId}-position`;
  const posLabelId = `${baseId}-position-label`;
  const morePanelId = `${baseId}-more-panel`;
  const formatPosition = usePositionLabel();
  const [searchParams, setSearchParams] = useSearchParams();
  const auth = useOptionalAuth();
  const isAuthenticated = Boolean(auth?.user && !auth.user.mustChangePassword);

  const filters = useMemo<RadicalFilterState>(
    () => ({ ...parseRadicalFilters(searchParams), q }),
    [q, searchParams],
  );
  const activeCount = useMemo(() => countActiveRadicalFilters(filters), [filters]);
  const secondaryCount = useMemo(() => countSecondaryRadicalFilters(filters), [filters]);
  const effectiveSort = getEffectiveRadicalSort(filters);
  const defaultOrder = getDefaultRadicalSortOrder(effectiveSort);
  const effectiveOrder = getEffectiveRadicalSortOrder(filters);
  const hasCustomOrder = defaultOrder !== undefined && effectiveOrder !== defaultOrder;
  const hasClearableFilters = activeCount > 0 || Boolean(filters.sort) || hasCustomOrder;

  const [moreOpen, setMoreOpen] = useState<boolean>(() => secondaryCount > 0);
  useEffect(() => {
    if (secondaryCount > 0) {
      setMoreOpen(true);
    }
  }, [secondaryCount]);

  const updateFilters = useCallback(
    (next: RadicalFilterState, replace = false) => {
      setSearchParams(buildLexiconSearchEntries("radicals", serializeRadicalFilters(next)), {
        replace,
      });
    },
    [setSearchParams],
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
    onResetSearch();
    setSearchParams(buildLexiconSearchEntries("radicals"), { replace: false });
  }, [onResetSearch, setSearchParams]);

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
    <div className="lexicon-main-col">
      <section className="lexicon-filter-bar" aria-label={t("filters.heading")}>
        <div className="lexicon-filter-bar-row">
          <label className="check-row lexicon-filter-check">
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

          <div className="lexicon-filter-inline">
            <label className="lexicon-filter-inline-label" htmlFor="radical-filter-strokes">
              {t("filters.exact_strokes_label")}
            </label>
            <input
              id="radical-filter-strokes"
              className="field-control lexicon-filter-strokes-input"
              type="number"
              min={1}
              max={32}
              inputMode="numeric"
              value={strokesDraft}
              onChange={(event) => handleStrokesChange(event.target.value)}
            />
          </div>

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

            <div className="lexicon-filter-field">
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
        )}
      </section>

      <div className="lexicon-toolbar">
        <div className="lexicon-toolbar-meta">
          <p className="lexicon-results-summary" aria-live="polite">
            {radicalsQuery.isPending
              ? t("pagination.loading")
              : t("pagination.showing", { shown: items.length, total })}
          </p>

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
        </div>

        <ViewModeToggle viewMode={viewMode} onChange={onViewModeChange} />
      </div>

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
  );
}
