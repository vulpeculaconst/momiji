import "./collections.css";
import { ApiError, type OverlayEntryKind } from "@momiji/core/api";
import { collectionKeys } from "@momiji/core/collections";
import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useCallback, useId, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useNavigate, useParams } from "react-router";
import { apiClient } from "../../lib/api";
import { useDebouncedSearch } from "../../lib/useDebouncedSearch";
import {
  BookmarkShubunBadge,
  ConfirmDialog,
  FormattedTime,
  Icon,
  UserAvatar,
  useToast,
} from "../../ui";
import { useOptionalAuth } from "../auth";
import { useOverlayBadgesLookup } from "../overlays";
import { OverlayErrorBanner } from "../overlays/OverlayErrorBanner";
import { CloneCollectionDialog } from "./CloneCollectionDialog";
import { ShareCollectionDialog } from "./ShareCollectionDialog";
import { useCollectionsLocale, useDocumentTitle } from "./shared";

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
  const itemSearchId = useId();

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
  const isDeckOrUnit = Boolean(collection && collection.kind === "deck");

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
    enabled: Boolean(collectionId && isDeckOrUnit),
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
  const { badgeMap } = useOverlayBadgesLookup(entryIds, isAuthenticated && isDeckOrUnit);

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

  const deleteMutation = useMutation({
    mutationFn: () => apiClient.collections.delete(collectionId ?? ""),
    onSuccess: async () => {
      const parentId = collection?.parent?.id;
      setDeleteOpen(false);
      await queryClient.invalidateQueries({ queryKey: collectionKeys.lists() });
      if (parentId) {
        await queryClient.invalidateQueries({ queryKey: collectionKeys.detail(parentId) });
        toast.show(collection.title, "success");
        void navigate(`/collections/${encodeURIComponent(parentId)}`, { replace: true });
      } else {
        void navigate("/collections", { replace: true });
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
          <Link className="collection-back-link" to="/collections">
            <Icon name="arrow-left" className="icon-sm" />
            <span>{t("collections:actions.back_to_collections")}</span>
          </Link>
        </div>
        {isNotFound ? (
          <div className="collections-empty">
            <h1>{t("collections:err.collection.not_found")}</h1>
            <Link className="btn btn-secondary" to="/collections">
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
  const isChildUnit = Boolean(collection.parent);
  const deleteBody = isChildUnit
    ? t("collections:delete_dialog.body_unit", { title: collection.title })
    : collection.kind === "course"
      ? t("collections:delete_dialog.body_course", { title: collection.title })
      : t("collections:delete_dialog.body_deck", { title: collection.title });

  return (
    <section className="collections-page" aria-labelledby={headingId}>
      <nav
        className="collection-breadcrumb"
        aria-label={t("collections:actions.back_to_collections")}
      >
        {collection.parent ? (
          <>
            <Link
              className="collection-back-link"
              to={`/collections/${encodeURIComponent(collection.parent.id)}`}
            >
              <Icon name="arrow-left" className="icon-sm" />
              <span>
                {t("collections:actions.back_to_course", { title: collection.parent.title })}
              </span>
            </Link>
            {collection.position !== null && collection.position !== undefined && (
              <span className="badge">
                {t("collections:course.unit_position", { position: collection.position + 1 })}
              </span>
            )}
          </>
        ) : (
          <Link className="collection-back-link" to="/collections">
            <Icon name="arrow-left" className="icon-sm" />
            <span>{t("collections:actions.back_to_collections")}</span>
          </Link>
        )}
      </nav>

      <header className="collections-head">
        <div className="collections-head-copy">
          <div className="collection-card-badges">
            <span className="chip">{t(`collections:kind.${collection.kind}`)}</span>
            <span className="badge">{t(`collections:visibility.${collection.visibility}`)}</span>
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
              {collection.kind === "course"
                ? `${t("collections:counts.units", { count: collection.unitCount })} · ${t("collections:counts.items", { count: collection.itemCount })}`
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
              className="btn btn-secondary"
              to={`/collections/${encodeURIComponent(collection.id)}/edit`}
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
          {collection.permissions.canClone && (
            <button type="button" className="btn btn-secondary" onClick={() => setCloneOpen(true)}>
              <Icon name="copy" className="icon-sm" />
              <span>{t("collections:actions.clone")}</span>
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
          {collection.permissions.canDelete && (
            <button
              type="button"
              className="btn btn-danger"
              onClick={() => {
                deleteMutation.reset();
                setDeleteOpen(true);
              }}
            >
              <Icon name="trash" className="icon-sm" />
              <span>{t("collections:actions.delete")}</span>
            </button>
          )}
        </div>
      </header>

      {subscribeMutation.isError && (
        <OverlayErrorBanner error={subscribeMutation.error} namespace="collections" />
      )}

      {collection.kind === "course" ? (
        <section className="collection-section">
          <div className="collection-section-head">
            <h2>{t("collections:course.units_heading")}</h2>
          </div>

          {collection.units.length === 0 ? (
            <div className="collections-empty">
              <h3>{t("collections:course.empty_units_title")}</h3>
              <p className="prose">{t("collections:course.empty_units_body")}</p>
            </div>
          ) : (
            <ul className="collection-unit-list">
              {collection.units.map((unit) => (
                <li key={unit.id} className="collection-unit-row">
                  <Link
                    className="collection-unit-link"
                    to={`/collections/${encodeURIComponent(unit.id)}`}
                  >
                    <span className="collection-unit-title-row">
                      <span className="collection-unit-pos">
                        {t("collections:course.unit_position", { position: unit.position + 1 })}
                      </span>
                      <span className="collection-unit-title">{unit.title}</span>
                    </span>
                    {unit.description?.trim() && (
                      <span className="collection-card-desc prose">{unit.description}</span>
                    )}
                  </Link>
                  <span className="badge collection-tabular-meta">
                    {t("collections:counts.items", { count: unit.itemCount })}
                  </span>
                </li>
              ))}
            </ul>
          )}
        </section>
      ) : (
        <section className="collection-section">
          <div className="collection-section-head">
            <h2>{t("collections:items.heading")}</h2>
            <span className="collection-tabular-meta">
              {t("collections:counts.items", { count: itemTotal })}
            </span>
          </div>

          <div className="collections-toolbar">
            <search className="collections-search-field">
              <label className="visually-hidden" htmlFor={itemSearchId}>
                {t("collections:items.search_placeholder")}
              </label>
              <div className="collections-search-wrap">
                <input
                  id={itemSearchId}
                  type="search"
                  className="field-control collections-search-input"
                  placeholder={t("collections:items.search_placeholder")}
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
                    className="collections-search-clear"
                    aria-label={t("collections:hub.empty.clear_filters")}
                    onClick={search.clear}
                  >
                    <Icon name="close" className="icon-sm" />
                  </button>
                )}
              </div>
            </search>

            {/* biome-ignore lint/a11y/useSemanticElements: segmented button strip uses CSS grid children */}
            <div
              className="btn-strip"
              role="group"
              aria-label={t("collections:items.kind_filter_label")}
            >
              <button
                type="button"
                aria-pressed={kindFilter === ""}
                onClick={() => setKindFilter("")}
              >
                {t("collections:hub.filters.kind_all")}
              </button>
              <button
                type="button"
                aria-pressed={kindFilter === "kanji"}
                onClick={() => setKindFilter("kanji")}
              >
                {t("overlays:bookmarks_page.kind_kanji")}
              </button>
              <button
                type="button"
                aria-pressed={kindFilter === "radical"}
                onClick={() => setKindFilter("radical")}
              >
                {t("overlays:bookmarks_page.kind_radical")}
              </button>
            </div>
          </div>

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
            <ul className="collection-items-list">
              {items.map((item) => {
                const entryPath =
                  item.entry.kind === "kanji"
                    ? `/lexicon/kanji/${encodeURIComponent(item.entry.id)}`
                    : `/lexicon/radicals/${encodeURIComponent(item.entry.id)}`;
                const isBookmarked = badgeMap.get(item.entry.id)?.bookmarked === true;

                return (
                  <li key={item.entry.id} className="collection-item-row">
                    <div className="collection-item-main">
                      <Link className="collection-item-link" to={entryPath}>
                        {item.entry.character ? (
                          <span className="collection-item-glyph" lang="ja">
                            {item.entry.character}
                          </span>
                        ) : (
                          <span className="collection-item-slug">{item.entry.slug}</span>
                        )}
                        <span className="collection-item-copy">
                          <span className="collection-item-title-row">
                            <span className="collection-item-title">{item.entry.displayName}</span>
                            {isBookmarked && <BookmarkShubunBadge size="xs" />}
                          </span>
                        </span>
                      </Link>
                      {item.note.trim() && (
                        <p className="collection-item-note prose">{item.note}</p>
                      )}
                    </div>

                    <div className="collection-item-actions">
                      {item.entry.jlptLevel !== null && item.entry.jlptLevel !== undefined && (
                        <span className="badge">
                          {t("lexicon:jlpt.short", { level: item.entry.jlptLevel })}
                        </span>
                      )}
                      <span className="badge collection-tabular-meta">
                        {t("lexicon:counts.strokes", { count: item.entry.strokeCount })}
                      </span>
                    </div>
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

      {(collection.prevUnit || collection.nextUnit) && (
        <nav className="collection-unit-nav" aria-label={t("collections:course.units_heading")}>
          {collection.prevUnit ? (
            <Link
              className="btn btn-secondary"
              to={`/collections/${encodeURIComponent(collection.prevUnit.id)}`}
            >
              <Icon name="arrow-left" className="icon-sm" />
              <span>{t("collections:course.prev_unit", { title: collection.prevUnit.title })}</span>
            </Link>
          ) : (
            <span />
          )}
          {collection.nextUnit && (
            <Link
              className="btn btn-secondary"
              to={`/collections/${encodeURIComponent(collection.nextUnit.id)}`}
            >
              <span>{t("collections:course.next_unit", { title: collection.nextUnit.title })}</span>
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
