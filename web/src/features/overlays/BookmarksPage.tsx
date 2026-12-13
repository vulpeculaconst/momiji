import "./BookmarksPage.css";
import type { OverlayEntryKind } from "@momiji/core/api";
import { isSupportedLocale, type LocaleCode } from "@momiji/core/i18n";
import {
  OVERLAY_SORT_OPTIONS,
  type OverlayFilterState,
  type OverlaySortOption,
  overlayKeys,
  parseOverlayFilters,
  serializeOverlayFilters,
  toOverlayListParams,
} from "@momiji/core/overlays";
import { useInfiniteQuery } from "@tanstack/react-query";
import { useCallback, useEffect, useId, useMemo } from "react";
import { useTranslation } from "react-i18next";
import { Link, useSearchParams } from "react-router";
import { apiClient } from "../../lib/api";
import { useDebouncedSearch } from "../../lib/useDebouncedSearch";
import {
  BookmarkButton,
  FormattedTime,
  getTabId,
  Icon,
  type TabItem,
  Tabs,
  ThemedSelect,
  type ThemedSelectOption,
} from "../../ui";
import { useOverlayTags, useToggleBookmarkMutation } from "./hooks";
import { OverlayErrorBanner } from "./OverlayErrorBanner";

const BOOKMARKS_PAGE_SIZE = 24;
type BookmarksTab = "bookmarks" | "all";

export function BookmarksPage() {
  const { t, i18n } = useTranslation(["overlays", "common"]);
  const locale: LocaleCode = isSupportedLocale(i18n.resolvedLanguage)
    ? i18n.resolvedLanguage
    : "en";

  const headingId = useId();
  const tabBaseId = useId();
  const tabPanelId = useId();
  const searchId = useId();
  const kindId = useId();
  const kindLabelId = useId();
  const tagId = useId();
  const tagLabelId = useId();
  const sortId = useId();
  const sortLabelId = useId();

  const [searchParams, setSearchParams] = useSearchParams();
  const filters = useMemo(() => parseOverlayFilters(searchParams), [searchParams]);
  const activeTab: BookmarksTab =
    searchParams.get("view") === "all" || filters.bookmarked === false ? "all" : "bookmarks";

  const effectiveFilters = useMemo<OverlayFilterState>(
    () => ({
      ...filters,
      bookmarked: activeTab === "bookmarks" ? true : undefined,
    }),
    [activeTab, filters],
  );

  useEffect(() => {
    document.title = t("meta.bookmarks_title");
  }, [t]);

  const updateFilters = useCallback(
    (next: OverlayFilterState, replace = false) => {
      const entries = serializeOverlayFilters({ ...next, bookmarked: undefined });
      if (activeTab === "all") {
        entries.push(["view", "all"]);
      }
      setSearchParams(entries, { replace });
    },
    [activeTab, setSearchParams],
  );

  const handleTabChange = useCallback(
    (nextTab: BookmarksTab) => {
      const entries = serializeOverlayFilters({ ...filters, bookmarked: undefined });
      if (nextTab === "all") {
        entries.push(["view", "all"]);
      }
      setSearchParams(entries, { replace: false });
    },
    [filters, setSearchParams],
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

  const tagsQuery = useOverlayTags(true);
  const toggleBookmark = useToggleBookmarkMutation();

  const listParams = useMemo(
    () => toOverlayListParams(effectiveFilters, locale, undefined, BOOKMARKS_PAGE_SIZE),
    [effectiveFilters, locale],
  );

  const overlaysQuery = useInfiniteQuery({
    queryKey: overlayKeys.list(listParams),
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam, signal }) =>
      apiClient.overlays.list(
        toOverlayListParams(effectiveFilters, locale, pageParam, BOOKMARKS_PAGE_SIZE),
        { signal },
      ),
    getNextPageParam: (lastPage) => lastPage.nextCursor || undefined,
  });

  const items = useMemo(
    () => overlaysQuery.data?.pages.flatMap((page) => page.items) ?? [],
    [overlaysQuery.data],
  );
  const total = overlaysQuery.data?.pages[0]?.total ?? 0;

  const hasActiveFilters =
    filters.kind !== undefined ||
    filters.tag !== undefined ||
    filters.q !== undefined ||
    filters.sort !== undefined;

  const clearFilters = useCallback(() => {
    setSearchParams(activeTab === "all" ? [["view", "all"]] : [], { replace: false });
  }, [activeTab, setSearchParams]);

  const tabItems = useMemo<readonly TabItem<BookmarksTab>[]>(
    () => [
      { id: "bookmarks", label: t("bookmarks_page.tab_bookmarks") },
      { id: "all", label: t("bookmarks_page.tab_all") },
    ],
    [t],
  );

  const kindOptions = useMemo<readonly ThemedSelectOption<"" | OverlayEntryKind>[]>(
    () => [
      { value: "", label: t("bookmarks_page.kind_all") },
      { value: "kanji", label: t("bookmarks_page.kind_kanji") },
      { value: "radical", label: t("bookmarks_page.kind_radical") },
    ],
    [t],
  );

  const tagOptions = useMemo<readonly ThemedSelectOption<string>[]>(() => {
    const base: ThemedSelectOption<string>[] = [{ value: "", label: t("bookmarks_page.tag_all") }];
    for (const entry of tagsQuery.data?.items ?? []) {
      base.push({
        value: entry.tag,
        label: `${entry.tag} (${entry.count})`,
      });
    }
    if (filters.tag && !base.some((opt) => opt.value === filters.tag)) {
      base.push({ value: filters.tag, label: filters.tag });
    }
    return base;
  }, [filters.tag, t, tagsQuery.data]);

  const sortOptions = useMemo<readonly ThemedSelectOption<OverlaySortOption>[]>(
    () =>
      OVERLAY_SORT_OPTIONS.map((option) => ({
        value: option,
        label: t(`bookmarks_page.sort_${option}`),
      })),
    [t],
  );

  const isEmpty = !overlaysQuery.isPending && !overlaysQuery.isError && items.length === 0;
  const emptyTitle = hasActiveFilters
    ? t("bookmarks_page.empty_filtered_title")
    : activeTab === "bookmarks"
      ? t("bookmarks_page.empty_bookmarks_title")
      : t("bookmarks_page.empty_title");
  const emptyBody = hasActiveFilters
    ? t("bookmarks_page.empty_filtered_body")
    : activeTab === "bookmarks"
      ? t("bookmarks_page.empty_bookmarks_body")
      : t("bookmarks_page.empty_body");

  return (
    <section className="bookmarks-page" aria-labelledby={headingId}>
      <header className="bookmarks-head">
        <div className="bookmarks-head-copy">
          <span className="eyebrow">{t("bookmarks_page.eyebrow")}</span>
          <h1 id={headingId}>{t("bookmarks_page.title")}</h1>
          <p className="hero-lead prose">{t("bookmarks_page.lead")}</p>
        </div>
        {!overlaysQuery.isPending && !overlaysQuery.isError && (
          <p className="bookmarks-count-summary" aria-live="polite">
            {t("bookmarks_page.total", { count: total })}
          </p>
        )}
      </header>

      <Tabs
        idBase={tabBaseId}
        panelId={tabPanelId}
        ariaLabel={t("bookmarks_page.tabs_aria")}
        bordered
        items={tabItems}
        value={activeTab}
        onChange={handleTabChange}
      />

      <div
        id={tabPanelId}
        role="tabpanel"
        aria-labelledby={getTabId(tabBaseId, activeTab)}
        className="bookmarks-tabpanel"
      >
        <div className="bookmarks-controls">
          <div className="bookmarks-controls-top">
            <search className="bookmarks-search-field">
              <label className="field-label" htmlFor={searchId}>
                {t("bookmarks_page.search_label")}
              </label>
              <div className="bookmarks-search-wrap">
                <input
                  id={searchId}
                  type="search"
                  className="field-control bookmarks-search-input"
                  placeholder={t("bookmarks_page.search_placeholder")}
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
                    className="bookmarks-search-clear"
                    aria-label={t("common:spotlight.clear_search")}
                    onClick={search.clear}
                  >
                    <Icon name="close" className="icon-sm" />
                  </button>
                )}
              </div>
            </search>
          </div>

          <div className="bookmarks-filter-row">
            <div className="bookmarks-filter-group">
              <label id={kindLabelId} className="field-label" htmlFor={kindId}>
                {t("bookmarks_page.kind_label")}
              </label>
              <ThemedSelect
                id={kindId}
                labelId={kindLabelId}
                value={filters.kind ?? ""}
                options={kindOptions}
                onChange={(val) =>
                  updateFilters({ ...filters, kind: val === "" ? undefined : val })
                }
              />
            </div>

            <div className="bookmarks-filter-group">
              <label id={tagLabelId} className="field-label" htmlFor={tagId}>
                {t("bookmarks_page.tag_label")}
              </label>
              <ThemedSelect
                id={tagId}
                labelId={tagLabelId}
                value={filters.tag ?? ""}
                options={tagOptions}
                onChange={(val) => updateFilters({ ...filters, tag: val === "" ? undefined : val })}
              />
            </div>

            <div className="bookmarks-filter-group">
              <label id={sortLabelId} className="field-label" htmlFor={sortId}>
                {t("bookmarks_page.sort_label")}
              </label>
              <ThemedSelect
                id={sortId}
                labelId={sortLabelId}
                value={filters.sort ?? "updated_desc"}
                options={sortOptions}
                onChange={(val) =>
                  updateFilters({ ...filters, sort: val === "updated_desc" ? undefined : val })
                }
              />
            </div>

            <button
              type="button"
              className="btn btn-ghost"
              aria-label={t("bookmarks_page.clear_filters")}
              disabled={!hasActiveFilters}
              onClick={clearFilters}
            >
              {t("bookmarks_page.clear")}
            </button>
          </div>
        </div>

        {overlaysQuery.isError && <OverlayErrorBanner error={overlaysQuery.error} />}
        {toggleBookmark.isError && <OverlayErrorBanner error={toggleBookmark.error} />}

        {overlaysQuery.isPending && (
          <p className="loading-indicator" role="status">
            {t("bookmarks_page.loading")}
          </p>
        )}

        {isEmpty && (
          <section className="bookmarks-empty-state" aria-label={emptyTitle} aria-live="polite">
            <div className="bookmarks-empty-top">
              <Icon name="bookmark-hanko-empty" className="bookmarks-empty-hanko" />
              <div className="bookmarks-empty-copy">
                <h2>{emptyTitle}</h2>
                <p className="prose">{emptyBody}</p>
              </div>
            </div>
            <div className="bookmarks-empty-actions">
              {hasActiveFilters ? (
                <button type="button" className="btn btn-secondary" onClick={clearFilters}>
                  {t("bookmarks_page.clear_filters")}
                </button>
              ) : (
                <Link className="btn btn-primary" to="/lexicon/kanji">
                  {t("bookmarks_page.browse_lexicon")}
                </Link>
              )}
            </div>
          </section>
        )}

        {items.length > 0 && (
          <ul className="bookmarks-list">
            {items.map((item) => {
              const entryPath =
                item.entry.kind === "kanji"
                  ? `/lexicon/kanji/${encodeURIComponent(item.entry.entryId)}`
                  : `/lexicon/radicals/${encodeURIComponent(item.entry.entryId)}`;
              const kindLabel =
                item.entry.kind === "kanji"
                  ? t("bookmarks_page.kind_kanji")
                  : t("bookmarks_page.kind_radical");
              const excerpt =
                item.meaningMnemonic.trim() ||
                item.personalNote.trim() ||
                item.readingMnemonic.trim();
              const isTogglingThis =
                toggleBookmark.isPending &&
                toggleBookmark.variables?.entryId === item.entry.entryId;

              return (
                <li key={item.entry.entryId} className="bookmark-row">
                  <Link className="bookmark-row-link" to={entryPath}>
                    {item.entry.character ? (
                      <span className="bookmark-row-glyph" lang="ja">
                        {item.entry.character}
                      </span>
                    ) : (
                      <span className="bookmark-row-slug">{item.entry.slug || kindLabel}</span>
                    )}

                    <span className="bookmark-row-body">
                      <span className="bookmark-row-heading">
                        <span className="bookmark-row-title">{item.entry.displayName}</span>
                        {item.synonyms.length > 0 && (
                          <span className="bookmark-row-synonyms">{item.synonyms.join(" · ")}</span>
                        )}
                      </span>
                      {excerpt && <span className="bookmark-row-excerpt">{excerpt}</span>}
                      <span className="bookmark-row-meta">
                        <span className="chip">{kindLabel}</span>
                        {item.tags.map((tag) => (
                          <span key={tag} className="quiet-tag">
                            #{tag}
                          </span>
                        ))}
                        <FormattedTime
                          value={item.updatedAt}
                          mode="auto"
                          className="bookmark-row-time"
                        />
                      </span>
                    </span>
                  </Link>

                  <BookmarkButton
                    className="bookmark-row-btn"
                    bookmarked={item.bookmarked}
                    ariaLabel={t(item.bookmarked ? "bookmark.aria_remove" : "bookmark.aria_add", {
                      label: item.entry.displayName,
                    })}
                    busy={isTogglingThis}
                    onToggle={() =>
                      toggleBookmark.mutate({
                        entryId: item.entry.entryId,
                        nextBookmarked: !item.bookmarked,
                      })
                    }
                  />
                </li>
              );
            })}
          </ul>
        )}

        {items.length > 0 && (
          <div className="bookmarks-pagination">
            <p className="bookmarks-count-summary">
              {t("bookmarks_page.showing", { shown: items.length, total })}
            </p>
            {overlaysQuery.hasNextPage && (
              <button
                type="button"
                className="btn btn-secondary"
                disabled={overlaysQuery.isFetchingNextPage}
                onClick={() => void overlaysQuery.fetchNextPage()}
              >
                {t("bookmarks_page.load_more")}
              </button>
            )}
          </div>
        )}
      </div>
    </section>
  );
}
