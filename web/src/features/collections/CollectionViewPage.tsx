import "./collections.css";
import { ApiError, type OverlayEntryKind } from "@momiji/core/api";
import { collectionKeys } from "@momiji/core/collections";
import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Fragment, useCallback, useId, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useNavigate, useParams } from "react-router";
import { apiClient } from "../../lib/api";
import { useDebouncedSearch } from "../../lib/useDebouncedSearch";
import {
  BookmarkShubunBadge,
  ConfirmDialog,
  EntryRow,
  FormattedTime,
  FormField,
  Icon,
  Popover,
  SegmentedControl,
  type SegmentedControlOption,
  UserAvatar,
  useToast,
} from "../../ui";
import { useOptionalAuth } from "../auth";
import { RadicalEmblem } from "../lexicon/RadicalEmblem";
import { useOverlayBadgesLookup } from "../overlays";
import { OverlayErrorBanner } from "../overlays/OverlayErrorBanner";
import { CloneCollectionDialog } from "./CloneCollectionDialog";
import { ShareCollectionDialog } from "./ShareCollectionDialog";
import {
  formatCollectionEntryReadings,
  formatCollectionOverlayMicroSummary,
  getEntryLexiconPath,
  useCollectionsLocale,
  useDocumentTitle,
} from "./shared";

const VIEW_ITEMS_PAGE_SIZE = 50;

export function CollectionViewPage() {
  const { collectionId } = useParams<{ collectionId: string }>();
  const { t } = useTranslation(["collections", "lexicon", "overlays", "common"]);
  const locale = useCollectionsLocale();
  const auth = useOptionalAuth();
  const isAuthenticated = Boolean(auth?.user && !auth.user.mustChangePassword);
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const toast = useToast();

  const headingId = useId();

  const [kindFilter, setKindFilter] = useState<"" | OverlayEntryKind>("");
  const [debouncedQuery, setDebouncedQuery] = useState<string | undefined>(undefined);
  const [shareOpen, setShareOpen] = useState(false);
  const [cloneOpen, setCloneOpen] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);

  const search = useDebouncedSearch(
    debouncedQuery,
    useCallback((nextQ) => {
      setDebouncedQuery(nextQ);
    }, []),
  );

  const detailQuery = useQuery({
    queryKey: collectionKeys.detail(collectionId ?? "", locale),
    enabled: Boolean(collectionId),
    queryFn: ({ signal }) => apiClient.collections.get(collectionId ?? "", { locale }, { signal }),
  });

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
      limit: VIEW_ITEMS_PAGE_SIZE,
    }),
    [debouncedQuery, kindFilter, locale],
  );

  const itemsQuery = useInfiniteQuery({
    queryKey: collectionKeys.itemList(collectionId ?? "", itemListParams),
    enabled: Boolean(collectionId && collection),
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam, signal }) =>
      apiClient.collections.listItems(
        collectionId ?? "",
        { ...itemListParams, cursor: pageParam },
        { signal },
      ),
    getNextPageParam: (lastPage) => lastPage.nextCursor || undefined,
  });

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

  const deleteMutation = useMutation({
    mutationFn: () => apiClient.collections.remove(collectionId ?? ""),
    onSuccess: async () => {
      const parentId = collection?.parentId;
      setDeleteOpen(false);
      await queryClient.invalidateQueries({ queryKey: collectionKeys.lists() });
      if (collection?.title) {
        toast.show(
          t("collections:delete_dialog.deleted_toast", { title: collection.title }),
          "success",
        );
      }
      if (parentId) {
        await queryClient.invalidateQueries({ queryKey: collectionKeys.detail(parentId) });
        void navigate(`/decks/${encodeURIComponent(parentId)}`, { replace: true });
      } else {
        void navigate("/decks", { replace: true });
      }
    },
  });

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
    const isNotFound = detailQuery.error instanceof ApiError && detailQuery.error.status === 404;
    return (
      <section className="collections-page">
        <div className="collection-breadcrumb">
          <Link className="collection-back-link" to="/decks">
            <Icon name="arrow-left" className="icon-sm" />
            <span>{t("collections:actions.back_to_collections")}</span>
          </Link>
        </div>
        {isNotFound ? (
          <div className="collections-empty">
            <h1>{t("collections:err.collection.not_found")}</h1>
            <Link className="btn btn-secondary" to="/decks">
              {t("collections:actions.back_to_collections")}
            </Link>
          </div>
        ) : (
          <OverlayErrorBanner error={detailQuery.error} namespace="collections" />
        )}
      </section>
    );
  }

  if (!collection) {
    return null;
  }

  const ownerName = collection.owner.displayName.trim() || `@${collection.owner.username}`;
  const hasChildren = collection.children.length > 0;
  const showEntriesSection =
    items.length > 0 || !hasChildren || Boolean(kindFilter) || Boolean(debouncedQuery);
  const deleteBody =
    hasChildren || collection.depth > 0
      ? t("collections:delete_dialog.body_nested", { title: collection.title })
      : t("collections:delete_dialog.body_deck", { title: collection.title });
  const personalOverlaysAllowed = collection.effectiveSettings.learnerOverlayPolicy.allowOverlays;
  const showOverflowMenu =
    collection.permissions.canClone || collection.permissions.canDelete || isAuthenticated;

  return (
    <section className="collections-page" aria-labelledby={headingId}>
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

      <header className="collections-head">
        <div className="collections-head-copy">
          <div className="collection-card-badges">
            <span className="badge">{t(`collections:visibility.${collection.visibility}`)}</span>
            {collection.isSubscribed && (
              <span className="chip">
                <Icon name="bookmark-shiori" className="icon-sm" />
                <span>{t("collections:actions.subscribed")}</span>
              </span>
            )}
          </div>
          <h1 id={headingId}>{collection.title}</h1>
          {collection.description.trim() && (
            <p className="hero-lead prose">{collection.description}</p>
          )}
          <div className="collection-card-meta">
            <span className="collection-owner-inline">
              <UserAvatar
                username={collection.owner.username}
                displayName={collection.owner.displayName}
                size="xs"
              />
              <span>{ownerName}</span>
            </span>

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
        </div>

        <div className="collections-head-actions">
          {collection.permissions.canEdit && (
            <Link
              className="btn btn-primary"
              to={`/decks/${encodeURIComponent(collection.id)}/edit`}
            >
              <Icon name="pencil" className="icon-sm" />
              <span>{t("collections:actions.edit")}</span>
            </Link>
          )}
          {collection.permissions.canManageMembers && (
            <button type="button" className="btn btn-secondary" onClick={() => setShareOpen(true)}>
              <Icon name="users" className="icon-sm" />
              <span>{t("collections:actions.share")}</span>
            </button>
          )}
          {collection.permissions.canSubscribe && (
            <button
              type="button"
              className="btn btn-secondary"
              aria-pressed={collection.isSubscribed}
              disabled={subscribeMutation.isPending}
              onClick={() => subscribeMutation.mutate(!collection.isSubscribed)}
            >
              <span>
                {collection.isSubscribed
                  ? t("collections:actions.subscribed")
                  : t("collections:actions.subscribe")}
              </span>
            </button>
          )}
          {showOverflowMenu && (
            <Popover align="end">
              <Popover.Trigger
                className="btn btn-secondary collection-overflow-btn"
                aria-label={t("collections:actions.more_actions")}
              >
                <Icon name="more-horizontal" className="icon-sm" />
              </Popover.Trigger>
              <Popover.Content
                className="collection-overflow-popover"
                ariaLabel={t("collections:actions.more_actions")}
              >
                {({ close }) => (
                  <>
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
                        <div className="collection-overflow-divider" />
                      )}

                    {collection.permissions.canClone && (
                      <button
                        type="button"
                        className="collection-overflow-item"
                        onClick={() => {
                          close();
                          setCloneOpen(true);
                        }}
                      >
                        <Icon name="copy" className="icon-sm" />
                        <span>{t("collections:actions.clone")}</span>
                      </button>
                    )}

                    {collection.permissions.canDelete && (
                      <button
                        type="button"
                        className="collection-overflow-item collection-overflow-danger"
                        onClick={() => {
                          close();
                          deleteMutation.reset();
                          setDeleteOpen(true);
                        }}
                      >
                        <Icon name="trash" className="icon-sm" />
                        <span>{t("collections:actions.delete")}</span>
                      </button>
                    )}
                  </>
                )}
              </Popover.Content>
            </Popover>
          )}
        </div>
      </header>

      {subscribeMutation.isError && (
        <OverlayErrorBanner error={subscribeMutation.error} namespace="collections" />
      )}
      {preferencesMutation.isError && (
        <OverlayErrorBanner error={preferencesMutation.error} namespace="collections" />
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
            <OverlayErrorBanner error={itemsQuery.error} namespace="collections" />
          )}

          {itemsQuery.isPending ? (
            <p className="loading-indicator" role="status">
              {t("collections:hub.loading")}
            </p>
          ) : items.length === 0 ? (
            <div className="collections-empty">
              <h3>{t("collections:items.empty_title")}</h3>
              <p className="prose">{t("collections:items.empty_body")}</p>
            </div>
          ) : (
            <ul className="collection-entry-list">
              {items.map((item) => {
                const entryPath = getEntryLexiconPath(item.entry, collection.id);
                const isBookmarked = badgeMap.get(item.entry.id)?.bookmarked === true;
                const readingsText = formatCollectionEntryReadings(item);
                const overlayMicro = formatCollectionOverlayMicroSummary(item, t);
                const summaryParts = [overlayMicro, item.note.trim()].filter(Boolean);

                return (
                  <li key={item.entry.id} className="collection-entry-list-item">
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
                  </li>
                );
              })}
            </ul>
          )}

          {itemsQuery.hasNextPage && (
            <div className="bookmarks-pagination">
              <button
                type="button"
                className="btn btn-secondary"
                disabled={itemsQuery.isFetchingNextPage}
                onClick={() => void itemsQuery.fetchNextPage()}
              >
                {t("collections:hub.load_more")}
              </button>
            </div>
          )}
        </section>
      )}

      {(collection.prevSibling || collection.nextSibling) && (
        <nav className="collection-unit-nav" aria-label={t("collections:decks_tree.heading")}>
          {collection.prevSibling ? (
            <Link
              className="btn btn-secondary"
              to={`/decks/${encodeURIComponent(collection.prevSibling.id)}`}
            >
              <Icon name="arrow-left" className="icon-sm" />
              <span>
                {t("collections:decks_tree.prev_sibling", {
                  title: collection.prevSibling.title,
                })}
              </span>
            </Link>
          ) : (
            <span />
          )}
          {collection.nextSibling && (
            <Link
              className="btn btn-secondary"
              to={`/decks/${encodeURIComponent(collection.nextSibling.id)}`}
            >
              <span>
                {t("collections:decks_tree.next_sibling", {
                  title: collection.nextSibling.title,
                })}
              </span>
              <Icon name="arrow-right" className="icon-sm" />
            </Link>
          )}
        </nav>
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

      <ConfirmDialog
        open={deleteOpen}
        title={t("collections:delete_dialog.title")}
        description={deleteBody}
        confirmLabel={t("collections:delete_dialog.confirm")}
        cancelLabel={t("collections:actions.cancel")}
        variant="danger"
        busy={deleteMutation.isPending}
        onConfirm={() => deleteMutation.mutate()}
        onCancel={() => {
          deleteMutation.reset();
          setDeleteOpen(false);
        }}
      >
        {deleteMutation.isError && (
          <OverlayErrorBanner error={deleteMutation.error} namespace="collections" />
        )}
      </ConfirmDialog>
    </section>
  );
}
