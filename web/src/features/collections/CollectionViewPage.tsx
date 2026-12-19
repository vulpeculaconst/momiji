import "./collections.css";
import type { CollectionItemDTO, OverlayEntryKind } from "@momiji/core/api";
import {
  COLLECTION_VIEW_ITEMS_PAGE_SIZE,
  collectionKeys,
  formatCollectionEntryReadings,
  formatCollectionOverlayMicroSummary,
  getEntryLexiconPath,
} from "@momiji/core/collections";
import { useDebouncedSearch, useLocale, useOverlayBadgesLookup } from "@momiji/react";
import {
  collectionDetailQueryOptions,
  collectionItemsInfiniteOptions,
} from "@momiji/react/collections";
import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Fragment, useCallback, useId, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useParams } from "react-router";
import { apiClient } from "../../lib/api";
import { useDocumentTitle } from "../../lib/useDocumentTitle";
import {
  ApiErrorBanner,
  BookmarkShubunBadge,
  Button,
  Divider,
  EmptyState,
  EntryRow,
  FormattedTime,
  FormField,
  Icon,
  ListPagination,
  PageHeader,
  Popover,
  SegmentedControl,
  type SegmentedControlOption,
  UserIdentity,
  useToast,
} from "../../ui";
import { useOptionalAuth } from "../auth";
import { RadicalEmblem } from "../lexicon/RadicalEmblem";
import { CloneCollectionDialog } from "./CloneCollectionDialog";
import { CollectionItemOverlayDialog } from "./CollectionItemOverlayDialog";
import { CollectionNotFoundState } from "./CollectionNotFoundState";
import { DeleteCollectionConfirm } from "./DeleteCollectionConfirm";
import { ShareCollectionDialog } from "./ShareCollectionDialog";
import { useDeleteCollectionDialog } from "./useDeleteCollectionDialog";

export function CollectionViewPage() {
  const { collectionId } = useParams<{ collectionId: string }>();
  const { t } = useTranslation(["collections", "lexicon", "overlays", "common"]);
  const locale = useLocale();
  const auth = useOptionalAuth();
  const isAuthenticated = Boolean(auth?.user && !auth.user.mustChangePassword);
  const queryClient = useQueryClient();
  const toast = useToast();

  const headingId = useId();

  const [kindFilter, setKindFilter] = useState<"" | OverlayEntryKind>("");
  const [debouncedQuery, setDebouncedQuery] = useState<string | undefined>(undefined);
  const [shareOpen, setShareOpen] = useState(false);
  const [cloneOpen, setCloneOpen] = useState(false);
  const [overlayItem, setOverlayItem] = useState<CollectionItemDTO | null>(null);

  const search = useDebouncedSearch(
    debouncedQuery,
    useCallback((nextQ) => {
      setDebouncedQuery(nextQ);
    }, []),
  );

  const detailQuery = useQuery(collectionDetailQueryOptions(apiClient, collectionId, locale));

  const collection = detailQuery.data;

  useDocumentTitle(
    collection
      ? t("collections:meta.detail_title", { title: collection.title })
      : t("collections:meta.hub_title"),
  );

  const itemListParams = useMemo(
    () => ({
      locale,
      ...(kindFilter ? { kind: kindFilter } : {}),
      ...(debouncedQuery ? { q: debouncedQuery } : {}),
      limit: COLLECTION_VIEW_ITEMS_PAGE_SIZE,
    }),
    [debouncedQuery, kindFilter, locale],
  );

  const itemsQuery = useInfiniteQuery(
    collectionItemsInfiniteOptions(apiClient, collectionId, itemListParams, Boolean(collection)),
  );

  const items = useMemo(
    () => itemsQuery.data?.pages.flatMap((page) => page.items) ?? [],
    [itemsQuery.data],
  );
  const itemTotal = itemsQuery.data?.pages[0]?.total ?? 0;

  const entryIds = useMemo(() => items.map((item) => item.entry.id), [items]);
  const kindFilterOptions = useMemo<readonly SegmentedControlOption<"" | OverlayEntryKind>[]>(
    () => [
      { value: "", label: t("collections:quick_add.scope_all") },
      { value: "kanji", label: t("overlays:bookmarks_page.kind_kanji") },
      { value: "radical", label: t("overlays:bookmarks_page.kind_radical") },
    ],
    [t],
  );
  const { badgeMap } = useOverlayBadgesLookup(entryIds, isAuthenticated && Boolean(collection));

  const subscribeMutation = useMutation({
    mutationFn: async (nextSubscribed: boolean): Promise<void> => {
      if (nextSubscribed) {
        await apiClient.collections.subscribe(collectionId ?? "");
      } else {
        await apiClient.collections.unsubscribe(collectionId ?? "");
      }
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: collectionKeys.detail(collectionId ?? "") });
      await queryClient.invalidateQueries({ queryKey: collectionKeys.lists() });
    },
  });

  const preferencesMutation = useMutation({
    mutationFn: (applyPersonalOverlays: boolean) =>
      apiClient.collections.updatePreferences(collectionId ?? "", { applyPersonalOverlays }),
    onSuccess: async (prefs) => {
      await queryClient.invalidateQueries({ queryKey: collectionKeys.detail(collectionId ?? "") });
      await queryClient.invalidateQueries({
        queryKey: collectionKeys.effectiveItems(collectionId ?? ""),
      });
      toast.show(
        prefs.applyPersonalOverlays
          ? t("collections:settings.personal_overlays_on_toast")
          : t("collections:settings.personal_overlays_off_toast"),
        "success",
      );
    },
  });

  const deleteDialog = useDeleteCollectionDialog(collection);

  if (detailQuery.isPending) {
    return (
      <section className="collections-page">
        <p className="loading-indicator" role="status">
          {t("collections:hub.loading")}
        </p>
      </section>
    );
  }

  if (detailQuery.isError) {
    return <CollectionNotFoundState error={detailQuery.error} />;
  }

  if (!collection) {
    return null;
  }

  const hasChildren = collection.children.length > 0;
  const showEntriesSection =
    items.length > 0 || !hasChildren || Boolean(kindFilter) || Boolean(debouncedQuery);
  const personalOverlaysAllowed = collection.effectiveSettings.learnerOverlayPolicy.allowOverlays;
  const showOverflowMenu =
    collection.permissions.canClone || collection.permissions.canDelete || isAuthenticated;

  return (
    <section className="collections-page" aria-labelledby={headingId}>
      {collection.ancestors.length > 0 && (
        <nav
          className="collection-breadcrumb"
          aria-label={t("collections:actions.back_to_collections")}
        >
          <Link className="collection-breadcrumb-link" to="/decks">
            {t("collections:hub.title")}
          </Link>
          {collection.ancestors.map((ancestor) => (
            <Fragment key={ancestor.id}>
              <span className="collection-breadcrumb-sep" aria-hidden="true">
                /
              </span>
              <Link
                className="collection-breadcrumb-link"
                to={`/decks/${encodeURIComponent(ancestor.id)}`}
              >
                {ancestor.title}
              </Link>
            </Fragment>
          ))}
          <span className="collection-breadcrumb-sep" aria-hidden="true">
            /
          </span>
          <span className="collection-breadcrumb-current" aria-current="page">
            {collection.title}
          </span>
        </nav>
      )}

      <PageHeader
        backLink={
          collection.ancestors.length === 0
            ? { to: "/decks", label: t("collections:actions.back_to_collections") }
            : undefined
        }
        title={collection.title}
        titleId={headingId}
        lead={collection.description.trim() || undefined}
        divider
        actions={
          <div className="collections-head-actions">
            {collection.permissions.canEdit && (
              <Button
                as={Link}
                variant="primary"
                to={`/decks/${encodeURIComponent(collection.id)}/edit`}
              >
                {t("collections:actions.edit")}
              </Button>
            )}
            {collection.permissions.canManageMembers && (
              <Button variant="secondary" leadingIcon="users" onClick={() => setShareOpen(true)}>
                {t("collections:actions.share")}
              </Button>
            )}
            {collection.permissions.canSubscribe && (
              <Button
                variant="secondary"
                leadingIcon={collection.isSubscribed ? "check" : "plus"}
                aria-pressed={collection.isSubscribed}
                disabled={subscribeMutation.isPending}
                onClick={() => subscribeMutation.mutate(!collection.isSubscribed)}
              >
                {collection.isSubscribed
                  ? t("collections:actions.subscribed")
                  : t("collections:actions.subscribe")}
              </Button>
            )}
            {showOverflowMenu && (
              <Popover align="end">
                <Popover.Trigger
                  className="btn btn-secondary btn-icon"
                  aria-label={t("collections:actions.more_actions")}
                >
                  <Icon name="more-horizontal" className="icon-sm" />
                </Popover.Trigger>
                <Popover.Content ariaLabel={t("collections:actions.more_actions")}>
                  {isAuthenticated &&
                    (personalOverlaysAllowed ? (
                      <label className="check-row collection-overflow-toggle">
                        <input
                          type="checkbox"
                          checked={collection.applyPersonalOverlays}
                          disabled={preferencesMutation.isPending}
                          onChange={(event) => {
                            preferencesMutation.mutate(event.target.checked);
                          }}
                        />
                        <span>{t("collections:settings.apply_personal_overlays_label")}</span>
                      </label>
                    ) : (
                      <p className="collection-overflow-notice">
                        <Icon name="lock" className="icon-sm" />
                        <span>{t("collections:settings.personal_overlays_disabled_notice")}</span>
                      </p>
                    ))}

                  {isAuthenticated &&
                    (collection.permissions.canClone || collection.permissions.canDelete) && (
                      <Popover.Divider />
                    )}

                  {collection.permissions.canClone && (
                    <Popover.MenuItem icon="copy" onClick={() => setCloneOpen(true)}>
                      {t("collections:actions.clone")}
                    </Popover.MenuItem>
                  )}

                  {collection.permissions.canDelete && (
                    <Popover.MenuItem
                      variant="danger"
                      icon="trash"
                      onClick={deleteDialog.openConfirm}
                    >
                      {t("collections:actions.delete")}
                    </Popover.MenuItem>
                  )}
                </Popover.Content>
              </Popover>
            )}
          </div>
        }
      />

      <div className="collection-card-meta">
        <span className="collection-card-badges">
          <span className="badge">{t(`collections:visibility.${collection.visibility}`)}</span>
          {collection.isSubscribed && (
            <span className="chip">
              <Icon name="bookmark-shiori" className="icon-sm" />
              <span>{t("collections:actions.subscribed")}</span>
            </span>
          )}
        </span>

        <UserIdentity
          displayName={collection.owner.displayName}
          username={collection.owner.username}
          size="xs"
        />

        <span className="collection-tabular-meta">
          {collection.childCount > 0
            ? `${t("collections:counts.decks", { count: collection.childCount })} · ${t("collections:counts.items", { count: collection.totalItemCount })}`
            : t("collections:counts.items", { count: collection.itemCount })}
        </span>

        <FormattedTime
          value={collection.updatedAt}
          mode="auto"
          className="collection-tabular-meta"
        />
      </div>

      {subscribeMutation.isError && (
        <ApiErrorBanner error={subscribeMutation.error} namespace="collections" />
      )}
      {preferencesMutation.isError && (
        <ApiErrorBanner error={preferencesMutation.error} namespace="collections" />
      )}

      {hasChildren && (
        <section className="collection-section">
          <div className="collection-section-head">
            <h2>{t("collections:decks_tree.heading")}</h2>
            <span className="collection-tabular-meta">
              {t("collections:counts.decks", { count: collection.children.length })}
            </span>
          </div>

          <ul className="collection-entry-list">
            {collection.children.map((child) => (
              <li key={child.id} className="collection-entry-list-item">
                <EntryRow
                  className="collection-child-row"
                  to={`/decks/${encodeURIComponent(child.id)}`}
                  emblem={
                    <span className="entry-row-deck-frame">
                      <Icon name="book-wahon" className="icon-md" />
                    </span>
                  }
                  title={child.title}
                  subtitle={child.description.trim() || undefined}
                  meta={
                    <span className="badge collection-tabular-meta">
                      {child.childCount > 0
                        ? `${t("collections:counts.decks", { count: child.childCount })} · ${t("collections:counts.items", { count: child.totalItemCount })}`
                        : t("collections:counts.items", { count: child.itemCount })}
                    </span>
                  }
                />
              </li>
            ))}
          </ul>
        </section>
      )}

      {hasChildren && showEntriesSection && <Divider variant="section" spacing="none" />}

      {showEntriesSection && (
        <section className="collection-section">
          <div className="collection-section-head">
            <h2>{t("collections:items.heading")}</h2>
            <span className="collection-tabular-meta">
              {t("collections:counts.items", { count: itemTotal })}
            </span>
          </div>

          {(collection.itemCount > 0 || Boolean(kindFilter) || Boolean(debouncedQuery)) && (
            <div className="collections-toolbar">
              <FormField as="search" className="collections-search-field">
                <FormField.Label className="visually-hidden">
                  {t("collections:items.search_placeholder")}
                </FormField.Label>
                <FormField.Input
                  type="search"
                  startIcon="search"
                  placeholder={t("collections:items.search_placeholder")}
                  autoComplete="off"
                  value={search.inputValue}
                  onChange={(event) => search.handleChange(event.target.value)}
                  onClear={search.clear}
                  clearLabel={t("common:spotlight.clear_search")}
                  onCompositionStart={search.handleCompositionStart}
                  onCompositionEnd={(event) =>
                    search.handleCompositionEnd(event.currentTarget.value)
                  }
                />
              </FormField>

              <SegmentedControl
                mode="toggle"
                ariaLabel={t("collections:items.kind_filter_label")}
                value={kindFilter}
                options={kindFilterOptions}
                onChange={setKindFilter}
              />
            </div>
          )}

          {itemsQuery.isError && (
            <ApiErrorBanner error={itemsQuery.error} namespace="collections" />
          )}

          {itemsQuery.isPending ? (
            <p className="loading-indicator" role="status">
              {t("collections:hub.loading")}
            </p>
          ) : items.length === 0 ? (
            <EmptyState
              density="compact"
              title={t("collections:items.empty_title")}
              description={t("collections:items.view_empty_body")}
            />
          ) : (
            <ul className="collection-entry-list">
              {items.map((item) => {
                const entryPath = getEntryLexiconPath(item.entry, collection.id);
                const isBookmarked = badgeMap.get(item.entry.id)?.bookmarked === true;
                const readingsText = formatCollectionEntryReadings(item);
                const overlayMicro = formatCollectionOverlayMicroSummary(item, t);
                const summaryParts = [overlayMicro, item.note.trim()].filter(Boolean);
                const entryLabel = item.entry.character ?? item.entry.displayName;
                const entryRow = (
                  <EntryRow
                    className="collection-item-row"
                    to={entryPath}
                    emblem={
                      item.entry.kind === "kanji" ? (
                        <span className="entry-row-kanji" lang="ja">
                          {item.entry.character}
                        </span>
                      ) : (
                        <RadicalEmblem
                          character={item.entry.character}
                          slug={item.entry.slug ?? item.entry.id}
                          charClassName="entry-row-radical-frame"
                          slugClassName="radical-slug-emblem"
                        />
                      )
                    }
                    title={item.entry.displayName}
                    titleBadges={isBookmarked ? <BookmarkShubunBadge size="xs" /> : undefined}
                    subtitle={readingsText || undefined}
                    subtitleLang={readingsText ? "ja" : undefined}
                    summary={summaryParts.length > 0 ? summaryParts.join(" · ") : undefined}
                    meta={
                      <>
                        {item.entry.jlptLevel !== null && item.entry.jlptLevel !== undefined && (
                          <span className="badge">
                            {t("lexicon:jlpt.short", { level: item.entry.jlptLevel })}
                          </span>
                        )}
                        <span className="badge collection-tabular-meta">
                          {t("lexicon:counts.strokes", { count: item.entry.strokeCount })}
                        </span>
                      </>
                    }
                  />
                );

                if (!collection.permissions.canEdit) {
                  return (
                    <li key={item.entry.id} className="collection-entry-list-item">
                      {entryRow}
                    </li>
                  );
                }

                return (
                  <li
                    key={item.entry.id}
                    className="collection-entry-list-item collection-entry-list-item--editable"
                  >
                    {entryRow}
                    <Button
                      variant="ghost"
                      leadingIcon="book-wahon"
                      className="collection-view-edit-card-btn"
                      aria-label={`${t("collections:actions.edit_card")} ${entryLabel}`}
                      onClick={() => setOverlayItem(item)}
                    >
                      {t("collections:actions.edit_card")}
                    </Button>
                  </li>
                );
              })}
            </ul>
          )}

          {items.length > 0 && (
            <ListPagination
              summary={t("collections:hub.showing", { shown: items.length, total: itemTotal })}
              hasMore={itemsQuery.hasNextPage}
              isLoading={itemsQuery.isFetchingNextPage}
              onLoadMore={() => void itemsQuery.fetchNextPage()}
              loadMoreLabel={t("collections:hub.load_more")}
            />
          )}
        </section>
      )}

      {(collection.prevSibling || collection.nextSibling) && (
        <>
          <Divider variant="section" spacing="none" />
          <nav className="collection-unit-nav" aria-label={t("collections:decks_tree.heading")}>
            {collection.prevSibling ? (
              <Button
                as={Link}
                variant="secondary"
                leadingIcon="arrow-left"
                to={`/decks/${encodeURIComponent(collection.prevSibling.id)}`}
              >
                {t("collections:decks_tree.prev_sibling", {
                  title: collection.prevSibling.title,
                })}
              </Button>
            ) : (
              <span />
            )}
            {collection.nextSibling && (
              <Button
                as={Link}
                variant="secondary"
                trailingIcon="arrow-right"
                to={`/decks/${encodeURIComponent(collection.nextSibling.id)}`}
              >
                {t("collections:decks_tree.next_sibling", {
                  title: collection.nextSibling.title,
                })}
              </Button>
            )}
          </nav>
        </>
      )}

      <ShareCollectionDialog
        open={shareOpen}
        onClose={() => setShareOpen(false)}
        collectionId={collection.id}
        collectionTitle={collection.title}
      />

      <CloneCollectionDialog
        open={cloneOpen}
        onClose={() => setCloneOpen(false)}
        collectionId={collection.id}
        initialTitle={collection.title}
        initialDescription={collection.description}
      />

      {collection.permissions.canEdit && (
        <CollectionItemOverlayDialog
          item={overlayItem}
          collectionId={collection.id}
          collectionTitle={collection.title}
          locale={locale}
          onClose={() => setOverlayItem(null)}
        />
      )}

      <DeleteCollectionConfirm
        open={deleteDialog.open}
        collectionTitle={collection.title}
        isNested={hasChildren || collection.depth > 0}
        isPending={deleteDialog.isPending}
        error={deleteDialog.error}
        onConfirm={deleteDialog.confirmDelete}
        onCancel={deleteDialog.closeConfirm}
      />
    </section>
  );
}
