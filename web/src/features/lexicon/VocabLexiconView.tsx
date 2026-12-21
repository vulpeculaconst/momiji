import "./LexiconLayout.css";
import "./LexiconFilterBar.css";
import type { VocabListItem } from "@momiji/core/api";
import {
  buildLexiconSearchEntries,
  countActiveVocabFilters,
  getDefaultVocabSortOrder,
  getEffectiveVocabSort,
  getEffectiveVocabSortOrder,
  JLPT_LEVELS,
  type JlptLevel,
  type LexiconViewMode,
  parseVocabFilters,
  serializeVocabFilters,
  VOCAB_POS_CATEGORIES,
  VOCAB_SORT_OPTIONS,
  type VocabFilterState,
  type VocabPOSCategory,
  type VocabSortOption,
} from "@momiji/core/lexicon";
import {
  useLexiconErrorMessage,
  useLocale,
  useOverlayBadgesLookup,
  useResolvedCrossFilterLabel,
  useVocabListQuery,
} from "@momiji/react";
import { useCallback, useId, useMemo } from "react";
import { useTranslation } from "react-i18next";
import { useSearchParams } from "react-router";
import {
  AlertBanner,
  Button,
  Divider,
  Icon,
  SegmentedControl,
  type SegmentedControlOption,
  ThemedSelect,
  type ThemedSelectOption,
} from "../../ui";
import { useOptionalAuth } from "../auth";
import { LexiconNoMatchesEmpty } from "./LexiconNoMatchesEmpty";
import { LexiconPagination } from "./LexiconPagination";
import { LexiconUnsyncedEmpty } from "./LexiconUnsyncedEmpty";
import { SortControl } from "./SortControl";
import { ViewModeToggle } from "./ViewModeToggle";
import { VocabResultList } from "./VocabResultList";

const EMPTY_VOCAB_ITEMS: readonly VocabListItem[] = [];

export interface VocabLexiconViewProps {
  q: string | undefined;
  viewMode: LexiconViewMode;
  onViewModeChange: (mode: LexiconViewMode) => void;
  onResetSearch: () => void;
}

export function VocabLexiconView({
  q,
  viewMode,
  onViewModeChange,
  onResetSearch,
}: VocabLexiconViewProps) {
  const { t } = useTranslation("lexicon");
  const locale = useLocale();
  const baseId = useId();
  const posId = `${baseId}-pos`;
  const posLabelId = `${baseId}-pos-label`;
  const [searchParams, setSearchParams] = useSearchParams();
  const auth = useOptionalAuth();
  const isAuthenticated = Boolean(auth?.user && !auth.user.mustChangePassword);

  const filters = useMemo<VocabFilterState>(
    () => ({ ...parseVocabFilters(searchParams), q }),
    [q, searchParams],
  );
  const commonOnly = filters.commonOnly !== false;
  const activeCount = useMemo(() => countActiveVocabFilters(filters), [filters]);
  const effectiveSort = getEffectiveVocabSort(filters);
  const defaultOrder = getDefaultVocabSortOrder(effectiveSort);
  const effectiveOrder = getEffectiveVocabSortOrder(filters);
  const hasCustomOrder = defaultOrder !== undefined && effectiveOrder !== defaultOrder;
  const hasClearableFilters = activeCount > 0 || Boolean(filters.sort) || hasCustomOrder;

  const updateFilters = useCallback(
    (next: VocabFilterState, replace = false) => {
      setSearchParams(buildLexiconSearchEntries("vocab", serializeVocabFilters(next)), {
        replace,
      });
    },
    [setSearchParams],
  );

  const kanjiLabel = useResolvedCrossFilterLabel("component", filters.kanjiId, locale);

  const vocabQuery = useVocabListQuery(filters, locale);
  const errorMessage = useLexiconErrorMessage(vocabQuery.error);

  const items = useMemo(
    () => vocabQuery.data?.pages.flatMap((page) => page.items) ?? EMPTY_VOCAB_ITEMS,
    [vocabQuery.data],
  );
  const total = vocabQuery.data?.pages[0]?.total ?? 0;
  const itemIds = useMemo(() => items.map((item) => item.id), [items]);
  const { badgeMap } = useOverlayBadgesLookup(itemIds, isAuthenticated);

  const clearAllFilters = useCallback(() => {
    onResetSearch();
    setSearchParams(buildLexiconSearchEntries("vocab"), { replace: false });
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

  const posOptions = useMemo<readonly ThemedSelectOption<"" | VocabPOSCategory>[]>(
    () => [
      { value: "", label: t("vocab.pos_all") },
      ...VOCAB_POS_CATEGORIES.map((category) => ({
        value: category,
        label: t(`vocab.pos_category.${category}`),
      })),
    ],
    [t],
  );
  const selectedPos: "" | VocabPOSCategory = filters.pos?.[0] ?? "";

  const sortOptions = useMemo<readonly ThemedSelectOption<VocabSortOption>[]>(
    () =>
      VOCAB_SORT_OPTIONS.map((option) => ({
        value: option,
        label: t(`vocab.sort_${option}`),
      })),
    [t],
  );

  return (
    <div className="lexicon-main-col">
      <section className="lexicon-filter-bar" aria-label={t("filters.heading")}>
        <div className="lexicon-filter-bar-row">
          <Button
            variant="secondary"
            aria-pressed={commonOnly}
            onClick={() =>
              updateFilters({
                ...filters,
                commonOnly: commonOnly ? false : undefined,
              })
            }
          >
            {t("vocab.common_only")}
          </Button>

          <div className="lexicon-filter-inline-select">
            <label id={posLabelId} className="visually-hidden" htmlFor={posId}>
              {t("vocab.pos_filter_label")}
            </label>
            <ThemedSelect
              id={posId}
              labelId={posLabelId}
              value={selectedPos}
              options={posOptions}
              onChange={(value) =>
                updateFilters({
                  ...filters,
                  pos: value ? [value] : undefined,
                })
              }
            />
          </div>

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

          <SortControl
            value={effectiveSort}
            options={sortOptions}
            order={effectiveOrder}
            defaultOrder={defaultOrder}
            onSortChange={(val) => updateFilters({ ...filters, sort: val, order: undefined })}
            onOrderChange={(nextOrder) => updateFilters({ ...filters, order: nextOrder })}
          />

          {hasClearableFilters && (
            <Button variant="ghost" aria-label={t("filters.clear_all")} onClick={clearAllFilters}>
              {t("filters.clear")}
            </Button>
          )}
        </div>

        {filters.kanjiId && kanjiLabel && (
          <section className="lexicon-active-strip" aria-label={t("filters.active_label")}>
            <button
              type="button"
              className="cross-filter-pill"
              aria-label={t("filters.remove_pill", {
                label: t("vocab.kanji_filter_pill", { label: kanjiLabel }),
              })}
              onClick={() => updateFilters({ ...filters, kanjiId: undefined })}
            >
              <span>{t("vocab.kanji_filter_pill", { label: kanjiLabel })}</span>
              <Icon name="close" className="icon-sm" />
            </button>
          </section>
        )}
      </section>

      <Divider variant="section" spacing="none" />

      <div className="lexicon-toolbar">
        {!(vocabQuery.isError && items.length === 0) && (
          <p className="lexicon-results-summary" aria-live="polite">
            {vocabQuery.isPending
              ? t("pagination.loading")
              : t("pagination.showing", { shown: items.length, total })}
          </p>
        )}
        <ViewModeToggle viewMode={viewMode} onChange={onViewModeChange} />
      </div>

      {vocabQuery.isError && (
        <AlertBanner
          tone="error"
          action={
            <Button
              variant="secondary"
              onClick={() =>
                void (vocabQuery.isFetchNextPageError
                  ? vocabQuery.fetchNextPage()
                  : vocabQuery.refetch())
              }
            >
              {t("pagination.retry")}
            </Button>
          }
        >
          {errorMessage}
        </AlertBanner>
      )}

      {!vocabQuery.isPending &&
        !vocabQuery.isError &&
        items.length === 0 &&
        (activeCount === 0 && total === 0 ? (
          <LexiconUnsyncedEmpty />
        ) : (
          <LexiconNoMatchesEmpty
            title={t("vocab.empty_title")}
            body={t("vocab.empty_body")}
            onClearFilters={clearAllFilters}
          />
        ))}

      {items.length > 0 && (
        <VocabResultList
          items={items}
          viewMode={viewMode}
          locale={locale}
          badgeMap={badgeMap}
          showCommonBadge={!commonOnly}
        />
      )}

      <LexiconPagination
        hasNextPage={Boolean(vocabQuery.hasNextPage)}
        isFetchingNextPage={vocabQuery.isFetchingNextPage}
        total={total}
        shown={items.length}
        onLoadMore={() => void vocabQuery.fetchNextPage()}
      />
    </div>
  );
}
