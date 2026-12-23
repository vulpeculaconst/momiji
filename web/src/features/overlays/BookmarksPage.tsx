import "./BookmarksPage.css";
import type { OverlayEntryKind, OverlayListItemDTO } from "@momiji/core/api";
import { isSupportedLocale, type LocaleCode } from "@momiji/core/i18n";
import {
  OVERLAY_LIST_PAGE_SIZE,
  OVERLAY_SORT_OPTIONS,
  type OverlayFilterState,
  type OverlaySortOption,
  parseOverlayFilters,
  serializeOverlayFilters,
} from "@momiji/core/overlays";
import { isEmptyRichDoc, type RichDoc, richDocExcerpt } from "@momiji/core/richtext";
import {
  useDebouncedSearch,
  useOverlayListQuery,
  useOverlayTags,
  useToggleBookmarkMutation,
} from "@momiji/react";
import { useCallback, useId, useMemo } from "react";
import { useTranslation } from "react-i18next";
import { Link, useSearchParams } from "react-router";
import { useDocumentTitle } from "../../lib/useDocumentTitle";
import {
  ApiErrorBanner,
  BookmarkButton,
  Button,
  EmptyState,
  EntitySpecimen,
  EntryRow,
  FormattedTime,
  FormField,
  getTabId,
  Icon,
  ListPagination,
  PageHeader,
  type TabItem,
  Tabs,
  ThemedSelect,
  type ThemedSelectOption,
  useToast,
} from "../../ui";

const EMPTY_OVERLAY_ITEMS: readonly OverlayListItemDTO[] = [];
type BookmarksTab = "bookmarks" | "all";

export function BookmarksPage() {
  const { t, i18n } = useTranslation(["bookmarks", "common"]);
  const locale: LocaleCode = isSupportedLocale(i18n.resolvedLanguage)
    ? i18n.resolvedLanguage
    : "en";

  const headingId = useId();
  const tabBaseId = useId();
  const tabPanelId = useId();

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

  useDocumentTitle(t("meta.bookmarks_title"));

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

  const toast = useToast();
  const tagsQuery = useOverlayTags(true);
  const toggleBookmark = useToggleBookmarkMutation({
    onSuccess: (_updated, vars) => {
      toast.show(
        t(vars.nextBookmarked ? "bookmark.saved_toast" : "bookmark.removed_toast"),
        "success",
      );
    },
  });

  const overlaysQuery = useOverlayListQuery(effectiveFilters, locale, OVERLAY_LIST_PAGE_SIZE);

  const items = useMemo(
    () => overlaysQuery.data?.pages.flatMap((page) => page.items) ?? EMPTY_OVERLAY_ITEMS,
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
      { value: "vocab", label: t("bookmarks_page.kind_vocab") },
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
      <PageHeader
        titleId={headingId}
        eyebrow={t("bookmarks_page.eyebrow")}
        title={t("bookmarks_page.title")}
        lead={t("bookmarks_page.lead")}
        divider={false}
        actions={
          !overlaysQuery.isPending && !overlaysQuery.isError ? (
            <p className="bookmarks-count-summary" aria-live="polite">
              {t("bookmarks_page.total", { count: total })}
            </p>
          ) : undefined
        }
      />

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
            <FormField as="search" className="bookmarks-search-field">
              <FormField.Label>{t("bookmarks_page.search_label")}</FormField.Label>
              <FormField.Input
                type="search"
                className="bookmarks-search-input"
                placeholder={t("bookmarks_page.search_placeholder")}
                autoComplete="off"
                value={search.inputValue}
                onChange={(event) => search.handleChange(event.target.value)}
                onCompositionStart={search.handleCompositionStart}
                onCompositionEnd={(event) => search.handleCompositionEnd(event.currentTarget.value)}
                onClear={search.clear}
                clearLabel={t("common:spotlight.clear_search")}
              />
            </FormField>
          </div>

          <div className="bookmarks-filter-row">
            <FormField className="bookmarks-filter-group">
              <FormField.Label>{t("bookmarks_page.kind_label")}</FormField.Label>
              <ThemedSelect
                value={filters.kind ?? ""}
                options={kindOptions}
                onChange={(val) =>
                  updateFilters({ ...filters, kind: val === "" ? undefined : val })
                }
              />
            </FormField>

            <FormField className="bookmarks-filter-group">
              <FormField.Label>{t("bookmarks_page.tag_label")}</FormField.Label>
              <ThemedSelect
                value={filters.tag ?? ""}
                options={tagOptions}
                onChange={(val) => updateFilters({ ...filters, tag: val === "" ? undefined : val })}
              />
            </FormField>

            <FormField className="bookmarks-filter-group">
              <FormField.Label>{t("bookmarks_page.sort_label")}</FormField.Label>
              <ThemedSelect
                value={filters.sort ?? "updated_desc"}
                options={sortOptions}
                onChange={(val) =>
                  updateFilters({ ...filters, sort: val === "updated_desc" ? undefined : val })
                }
              />
            </FormField>

            <Button
              variant="ghost"
              aria-label={t("bookmarks_page.clear_filters")}
              disabled={!hasActiveFilters}
              onClick={clearFilters}
            >
              {t("bookmarks_page.clear")}
            </Button>
          </div>
        </div>

        {overlaysQuery.isError && (
          <ApiErrorBanner error={overlaysQuery.error} namespace="overlays" />
        )}
        {toggleBookmark.isError && (
          <ApiErrorBanner error={toggleBookmark.error} namespace="overlays" />
        )}

        {overlaysQuery.isPending && (
          <p className="loading-indicator" role="status">
            {t("bookmarks_page.loading")}
          </p>
        )}

        {isEmpty && (
          <EmptyState
            illustration={<Icon name="bookmark-hanko-empty" className="bookmarks-empty-hanko" />}
            title={emptyTitle}
            description={emptyBody}
            aria-label={emptyTitle}
            action={
              hasActiveFilters ? (
                <Button variant="secondary" onClick={clearFilters}>
                  {t("bookmarks_page.clear_filters")}
                </Button>
              ) : (
                <Button as={Link} variant="primary" to="/lexicon">
                  {t("bookmarks_page.browse_lexicon")}
                </Button>
              )
            }
          />
        )}

        {items.length > 0 && (
          <ul className="bookmarks-list">
            {items.map((item) => {
              const entryPath =
                item.entry.kind === "kanji"
                  ? `/lexicon/kanji/${encodeURIComponent(item.entry.entryId)}`
                  : item.entry.kind === "vocab"
                    ? `/lexicon/vocab/${encodeURIComponent(item.entry.entryId)}`
                    : `/lexicon/radicals/${encodeURIComponent(item.entry.entryId)}`;
              const specimenChar =
                item.entry.kind === "vocab"
                  ? (item.entry.vocab?.displayForm ?? item.entry.character)
                  : item.entry.character;
              const vocabReading =
                item.entry.kind === "vocab" &&
                item.entry.vocab &&
                item.entry.vocab.primaryReading !== item.entry.vocab.displayForm
                  ? item.entry.vocab.primaryReading
                  : "";
              const meaningDoc = item.meaningMnemonic as RichDoc | null;
              const noteDoc = item.note as RichDoc | null;
              const readingDoc = item.readingMnemonic as RichDoc | null;
              const excerptDoc = !isEmptyRichDoc(meaningDoc)
                ? meaningDoc
                : !isEmptyRichDoc(noteDoc)
                  ? noteDoc
                  : !isEmptyRichDoc(readingDoc)
                    ? readingDoc
                    : null;
              const excerpt = richDocExcerpt(excerptDoc, 160);
              const radicalSlug =
                item.entry.kind === "radical" && !item.entry.character?.trim()
                  ? item.entry.slug
                  : "";
              const isTogglingThis =
                toggleBookmark.isPending &&
                toggleBookmark.variables?.entryId === item.entry.entryId;

              return (
                <li key={item.entry.entryId} className="bookmark-row">
                  <EntryRow
                    to={entryPath}
                    className="bookmark-row-link"
                    entity={item.entry.kind}
                    entitySeal
                    emblem={
                      <EntitySpecimen kind={item.entry.kind} character={specimenChar} size="sm" />
                    }
                    title={
                      item.entry.kind === "vocab"
                        ? item.entry.primaryMeaning || item.entry.displayName
                        : item.entry.displayName
                    }
                    subtitle={vocabReading || undefined}
                    subtitleLang={vocabReading ? "ja" : undefined}
                    titleBadges={
                      item.synonyms.length > 0 ? (
                        <span className="bookmark-row-synonyms">{item.synonyms.join(" · ")}</span>
                      ) : undefined
                    }
                    summary={
                      radicalSlug || excerpt ? (
                        <>
                          {radicalSlug && (
                            <span className="bookmark-row-meta-slug">{radicalSlug}</span>
                          )}
                          {excerpt && <span className="bookmark-row-excerpt">{excerpt}</span>}
                        </>
                      ) : undefined
                    }
                    meta={
                      <>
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
                      </>
                    }
                  />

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
          <ListPagination
            summary={t("bookmarks_page.showing", { shown: items.length, total })}
            hasMore={Boolean(overlaysQuery.hasNextPage)}
            isLoading={overlaysQuery.isFetchingNextPage}
            loadMoreLabel={t("bookmarks_page.load_more")}
            onLoadMore={() => void overlaysQuery.fetchNextPage()}
          />
        )}
      </div>
    </section>
  );
}
