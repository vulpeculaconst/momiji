import "./collections.css";
import type { Announcements, UniqueIdentifier } from "@dnd-kit/core";
import {
  ApiError,
  type ChildCollectionSummaryDTO,
  type CollectionDetailDTO,
  type CollectionItemDTO,
} from "@momiji/core/api";
import { collectionKeys, moveIdByOffset, reorderIdsByIndex } from "@momiji/core/collections";
import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Fragment, useEffect, useId, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useParams } from "react-router";
import { apiClient } from "../../lib/api";
import {
  ConfirmDialog,
  EntryRow,
  getTabId,
  Icon,
  ReorderControls,
  SortableList,
  type TabItem,
  Tabs,
  useToast,
} from "../../ui";
import { useAuth } from "../auth";
import { RadicalEmblem } from "../lexicon/RadicalEmblem";
import { OverlayErrorBanner } from "../overlays/OverlayErrorBanner";
import {
  CollectionItemOverlayModal,
  CreateChildDeckDialog,
  MoveItemDialog,
} from "./CollectionEditModals";
import { CollectionSettingsTab } from "./CollectionSettingsTab";
import { QuickAddBar } from "./QuickAddBar";
import {
  canPublishCollections,
  formatCollectionEntryReadings,
  formatCollectionOverlayMicroSummary,
  useCollectionsLocale,
  useDocumentTitle,
} from "./shared";

const EDIT_ITEMS_PAGE_SIZE = 200;
type EditTab = "content" | "settings";

export function CollectionEditPage() {
  const { collectionId } = useParams<{ collectionId: string }>();
  const { t } = useTranslation(["collections", "overlays", "lexicon", "common"]);
  const { user } = useAuth();
  const locale = useCollectionsLocale();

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

  // When permissions.canEdit is false, render calm read-only notice and NEVER fire edit mutations.
  if (!collection.permissions.canEdit) {
    return (
      <section className="collections-page">
        <div className="collection-breadcrumb">
          <Link className="collection-back-link" to={`/decks/${encodeURIComponent(collection.id)}`}>
            <Icon name="arrow-left" className="icon-sm" />
            <span>{t("collections:actions.back_to_deck", { title: collection.title })}</span>
          </Link>
        </div>
        <div className="collections-empty">
          <h1>{t("common:err.auth.forbidden")}</h1>
          <Link className="btn btn-secondary" to={`/decks/${encodeURIComponent(collection.id)}`}>
            {t("collections:actions.done")}
          </Link>
        </div>
      </section>
    );
  }

  return (
    <CollectionEditWorkbench
      collection={collection}
      currentUserId={user?.id}
      locale={locale}
      allowPublish={canPublishCollections(user)}
    />
  );
}

function CollectionEditWorkbench({
  collection,
  currentUserId,
  locale,
  allowPublish,
}: {
  collection: CollectionDetailDTO;
  currentUserId?: string;
  locale: ReturnType<typeof useCollectionsLocale>;
  allowPublish: boolean;
}) {
  const { t } = useTranslation(["collections", "overlays", "lexicon", "common"]);
  const queryClient = useQueryClient();
  const toast = useToast();

  const headingId = useId();
  const tabBaseId = useId();
  const tabPanelId = useId();

  const [activeTab, setActiveTab] = useState<EditTab>("content");
  const [newChildOpen, setNewChildOpen] = useState(false);
  const [childToDelete, setChildToDelete] = useState<ChildCollectionSummaryDTO | null>(null);
  const [overlayItem, setOverlayItem] = useState<CollectionItemDTO | null>(null);
  const [moveItemTarget, setMoveItemTarget] = useState<CollectionItemDTO | null>(null);

  // --- Child Decks Ordering & Delete ---
  const [childrenDraft, setChildrenDraft] = useState<ChildCollectionSummaryDTO[]>(
    collection.children,
  );
  useEffect(() => {
    setChildrenDraft(collection.children);
  }, [collection.children]);

  const reorderChildrenMutation = useMutation({
    mutationFn: (childIds: string[]) =>
      apiClient.collections.reorderChildren(collection.id, { childIds }),
    onError: () => {
      setChildrenDraft(collection.children);
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: collectionKeys.detail(collection.id) });
      await queryClient.invalidateQueries({ queryKey: collectionKeys.lists() });
    },
  });

  const deleteChildMutation = useMutation({
    mutationFn: (childId: string) => apiClient.collections.remove(childId),
    onSuccess: async () => {
      const deletedTitle = childToDelete?.title ?? "";
      setChildToDelete(null);
      if (deletedTitle) {
        toast.show(
          t("collections:delete_dialog.deleted_toast", { title: deletedTitle }),
          "success",
        );
      }
      await queryClient.invalidateQueries({ queryKey: collectionKeys.detail(collection.id) });
      await queryClient.invalidateQueries({ queryKey: collectionKeys.lists() });
    },
  });

  const commitChildOrder = (nextIds: string[]) => {
    const byId = new Map(childrenDraft.map((c) => [c.id, c]));
    const reordered = nextIds
      .map((id, idx) => {
        const child = byId.get(id);
        return child ? { ...child, position: idx } : null;
      })
      .filter((c): c is ChildCollectionSummaryDTO => c !== null);
    setChildrenDraft(reordered);
    reorderChildrenMutation.mutate(nextIds);
  };

  // --- Direct Entries Listing, Reordering, Removal ---
  const itemsQuery = useInfiniteQuery({
    queryKey: collectionKeys.itemList(collection.id, { locale, limit: EDIT_ITEMS_PAGE_SIZE }),
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam, signal }) =>
      apiClient.collections.listItems(
        collection.id,
        { locale, limit: EDIT_ITEMS_PAGE_SIZE, cursor: pageParam },
        { signal },
      ),
    getNextPageParam: (lastPage) => lastPage.nextCursor || undefined,
  });

  useEffect(() => {
    if (
      itemsQuery.hasNextPage &&
      !itemsQuery.isFetchingNextPage &&
      !itemsQuery.isFetchNextPageError &&
      !itemsQuery.isError
    ) {
      void itemsQuery.fetchNextPage();
    }
  }, [
    itemsQuery.hasNextPage,
    itemsQuery.isFetchingNextPage,
    itemsQuery.isFetchNextPageError,
    itemsQuery.isError,
    itemsQuery.fetchNextPage,
  ]);

  const serverItems = useMemo(
    () => itemsQuery.data?.pages.flatMap((page) => page.items) ?? [],
    [itemsQuery.data],
  );
  const [itemsDraft, setItemsDraft] = useState<CollectionItemDTO[]>(serverItems);

  useEffect(() => {
    setItemsDraft(serverItems);
  }, [serverItems]);

  const reorderItemsMutation = useMutation({
    mutationFn: (entryIds: string[]) =>
      apiClient.collections.reorderItems(collection.id, { entryIds }),
    onError: () => {
      setItemsDraft(serverItems);
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: collectionKeys.items(collection.id) });
    },
  });

  const removeItemMutation = useMutation({
    mutationFn: ({ entryId }: { entryId: string; label: string }) =>
      apiClient.collections.removeItem(collection.id, entryId),
    onSuccess: async (_data, vars) => {
      toast.show(t("collections:items.removed_toast", { entry: vars.label }), "success");
      await queryClient.invalidateQueries({ queryKey: collectionKeys.items(collection.id) });
      await queryClient.invalidateQueries({ queryKey: collectionKeys.detail(collection.id) });
      await queryClient.invalidateQueries({ queryKey: collectionKeys.lists() });
      await queryClient.invalidateQueries({
        queryKey: [...collectionKeys.all, "presence", collection.id],
      });
    },
  });

  const commitItemOrder = (nextIds: string[]) => {
    const byId = new Map(itemsDraft.map((item) => [item.entry.id, item]));
    const reordered = nextIds
      .map((id, idx) => {
        const item = byId.get(id);
        return item ? { ...item, position: idx } : null;
      })
      .filter((item): item is CollectionItemDTO => item !== null);
    setItemsDraft(reordered);
    reorderItemsMutation.mutate(nextIds);
  };

  const existingEntryIds = useMemo(
    () => new Set(itemsDraft.map((item) => item.entry.id)),
    [itemsDraft],
  );
  const allItemsLoaded = !itemsQuery.hasNextPage;

  const childAnnouncements = useMemo<Announcements>(() => {
    const labelFor = (id: UniqueIdentifier | undefined): string => {
      if (id === undefined) {
        return "";
      }
      return childrenDraft.find((c) => c.id === id)?.title ?? String(id);
    };
    return {
      onDragStart({ active }) {
        return t("collections:decks_tree.dnd_picked_up", { item: labelFor(active.id) });
      },
      onDragOver({ active, over }) {
        if (!over) {
          return undefined;
        }
        return t("collections:decks_tree.dnd_moved_over", {
          item: labelFor(active.id),
          target: labelFor(over.id),
        });
      },
      onDragEnd({ active, over }) {
        const item = labelFor(active.id);
        return over
          ? t("collections:decks_tree.dnd_dropped_on", { item, target: labelFor(over.id) })
          : t("collections:decks_tree.dnd_dropped", { item });
      },
      onDragCancel({ active }) {
        return t("collections:decks_tree.dnd_cancelled", { item: labelFor(active.id) });
      },
    };
  }, [childrenDraft, t]);

  const itemAnnouncements = useMemo<Announcements>(() => {
    const labelFor = (id: UniqueIdentifier | undefined): string => {
      if (id === undefined) {
        return "";
      }
      const match = itemsDraft.find((item) => item.entry.id === id);
      if (!match) {
        return String(id);
      }
      return match.entry.character
        ? `${match.entry.character} (${match.entry.displayName})`
        : match.entry.displayName;
    };
    return {
      onDragStart({ active }) {
        return t("collections:decks_tree.dnd_picked_up", { item: labelFor(active.id) });
      },
      onDragOver({ active, over }) {
        if (!over) {
          return undefined;
        }
        return t("collections:decks_tree.dnd_moved_over", {
          item: labelFor(active.id),
          target: labelFor(over.id),
        });
      },
      onDragEnd({ active, over }) {
        const item = labelFor(active.id);
        return over
          ? t("collections:decks_tree.dnd_dropped_on", { item, target: labelFor(over.id) })
          : t("collections:decks_tree.dnd_dropped", { item });
      },
      onDragCancel({ active }) {
        return t("collections:decks_tree.dnd_cancelled", { item: labelFor(active.id) });
      },
    };
  }, [itemsDraft, t]);

  const tabItems = useMemo<readonly TabItem<EditTab>[]>(
    () => [
      { id: "content", label: t("collections:settings.tab_content") },
      { id: "settings", label: t("collections:settings.tab_settings") },
    ],
    [t],
  );

  return (
    <section className="collections-page" aria-labelledby={headingId}>
      <nav
        className="collection-breadcrumb"
        aria-label={t("collections:actions.back_to_deck", { title: collection.title })}
      >
        <Link className="collection-back-link" to={`/decks/${encodeURIComponent(collection.id)}`}>
          <Icon name="arrow-left" className="icon-sm" />
          <span>{t("collections:actions.back_to_deck", { title: collection.title })}</span>
        </Link>
        {collection.ancestors.map((anc) => (
          <Fragment key={anc.id}>
            <span className="collection-breadcrumb-sep" aria-hidden="true">
              /
            </span>
            <Link
              className="collection-breadcrumb-link"
              to={`/decks/${encodeURIComponent(anc.id)}/edit`}
            >
              {anc.title}
            </Link>
          </Fragment>
        ))}
      </nav>

      <header className="collections-head">
        <div className="collections-head-copy">
          <h1 id={headingId}>{collection.title}</h1>
        </div>
        <div className="collections-head-actions">
          <Link className="btn btn-secondary" to={`/decks/${encodeURIComponent(collection.id)}`}>
            {t("collections:actions.done")}
          </Link>
        </div>
      </header>

      <Tabs
        idBase={tabBaseId}
        panelId={tabPanelId}
        ariaLabel={collection.title}
        bordered
        items={tabItems}
        value={activeTab}
        onChange={setActiveTab}
      />

      <div
        id={tabPanelId}
        role="tabpanel"
        aria-labelledby={getTabId(tabBaseId, activeTab)}
        className="collections-tabpanel"
      >
        {activeTab === "content" ? (
          <>
            <section className="collection-section">
              <QuickAddBar
                collection={collection}
                currentUserId={currentUserId}
                existingEntryIds={existingEntryIds}
                onOpenNewDeckDialog={() => setNewChildOpen(true)}
              />
            </section>

            {childrenDraft.length > 0 && (
              <section className="collection-section">
                <div className="collection-section-head">
                  <h2>{t("collections:decks_tree.heading")}</h2>
                  <span className="collection-tabular-meta">
                    {t("collections:counts.decks", { count: childrenDraft.length })}
                  </span>
                </div>

                {reorderChildrenMutation.isError && (
                  <OverlayErrorBanner
                    error={reorderChildrenMutation.error}
                    namespace="collections"
                  />
                )}

                <SortableList
                  items={childrenDraft}
                  getItemId={(c) => c.id}
                  disabled={reorderChildrenMutation.isPending}
                  ariaLabel={t("collections:decks_tree.reorder_label")}
                  announcements={childAnnouncements}
                  onReorder={(_activeId, _overId, oldIndex, newIndex) => {
                    const childIds = childrenDraft.map((c) => c.id);
                    commitChildOrder(reorderIdsByIndex(childIds, oldIndex, newIndex));
                  }}
                  renderItem={(child, ctx) => {
                    const childIds = childrenDraft.map((c) => c.id);
                    const countText =
                      child.childCount > 0
                        ? `${t("collections:counts.decks", { count: child.childCount })} · ${t("collections:counts.items", { count: child.totalItemCount })}`
                        : t("collections:counts.items", { count: child.itemCount });

                    return (
                      <div className="collection-sortable-row">
                        <EntryRow
                          className="collection-child-row"
                          leadingSlot={
                            <ReorderControls
                              showDragHandle
                              index={ctx.index}
                              total={childrenDraft.length}
                              itemLabel={child.title}
                              dragHandleRef={ctx.dragHandleRef}
                              dragHandleAttributes={ctx.dragHandleAttributes}
                              dragHandleListeners={ctx.dragHandleListeners}
                              disabled={reorderChildrenMutation.isPending}
                              onMoveUp={() =>
                                commitChildOrder(moveIdByOffset(childIds, child.id, -1))
                              }
                              onMoveDown={() =>
                                commitChildOrder(moveIdByOffset(childIds, child.id, 1))
                              }
                            />
                          }
                          emblem={
                            <span className="entry-row-deck-frame">
                              <Icon name="book-wahon" className="icon-md" />
                            </span>
                          }
                          title={child.title}
                          subtitle={child.description.trim() || undefined}
                          summary={countText}
                          trailingSlot={
                            <div className="collection-row-actions">
                              <Link
                                className="btn btn-secondary"
                                to={`/decks/${encodeURIComponent(child.id)}/edit`}
                              >
                                <Icon name="pencil" className="icon-sm" />
                                <span className="collection-action-label-sm">
                                  {t("collections:actions.edit")}
                                </span>
                              </Link>
                              <button
                                type="button"
                                className="btn btn-danger-ghost collection-icon-remove-btn"
                                aria-label={`${t("collections:actions.delete")} ${child.title}`}
                                onClick={() => {
                                  deleteChildMutation.reset();
                                  setChildToDelete(child);
                                }}
                              >
                                <Icon name="trash" className="icon-sm" />
                              </button>
                            </div>
                          }
                        />
                      </div>
                    );
                  }}
                />
              </section>
            )}

            <section className="collection-section">
              <div className="collection-section-head">
                <h2>{t("collections:items.heading")}</h2>
                <span className="collection-tabular-meta">
                  {t("collections:counts.items", { count: itemsDraft.length })}
                </span>
              </div>

              {itemsQuery.isError && (
                <OverlayErrorBanner error={itemsQuery.error} namespace="collections" />
              )}
              {reorderItemsMutation.isError && (
                <OverlayErrorBanner error={reorderItemsMutation.error} namespace="collections" />
              )}
              {removeItemMutation.isError && (
                <OverlayErrorBanner error={removeItemMutation.error} namespace="collections" />
              )}

              {itemsQuery.isPending ? (
                <p className="loading-indicator" role="status">
                  {t("collections:hub.loading")}
                </p>
              ) : itemsDraft.length === 0 ? (
                <div className="collections-empty">
                  <h3>{t("collections:items.empty_title")}</h3>
                  <p className="prose">{t("collections:items.empty_body")}</p>
                </div>
              ) : (
                <SortableList
                  items={itemsDraft}
                  getItemId={(item) => item.entry.id}
                  disabled={!allItemsLoaded || reorderItemsMutation.isPending}
                  ariaLabel={t("collections:items.reorder_items_label")}
                  announcements={itemAnnouncements}
                  onReorder={(_activeId, _overId, oldIndex, newIndex) => {
                    if (!allItemsLoaded) {
                      return;
                    }
                    const entryIds = itemsDraft.map((item) => item.entry.id);
                    commitItemOrder(reorderIdsByIndex(entryIds, oldIndex, newIndex));
                  }}
                  renderItem={(item, ctx) => {
                    const entryIds = itemsDraft.map((entryItem) => entryItem.entry.id);
                    const readingsText = formatCollectionEntryReadings(item);
                    const overlayMicro = formatCollectionOverlayMicroSummary(item, t);
                    const summaryParts = [overlayMicro, item.note.trim()].filter(Boolean);
                    const entryLabel = item.entry.character ?? item.entry.displayName;

                    return (
                      <div className="collection-sortable-row">
                        <EntryRow
                          className="collection-item-row"
                          leadingSlot={
                            <ReorderControls
                              showDragHandle
                              index={ctx.index}
                              total={itemsDraft.length}
                              itemLabel={item.entry.displayName}
                              dragHandleRef={ctx.dragHandleRef}
                              dragHandleAttributes={ctx.dragHandleAttributes}
                              dragHandleListeners={ctx.dragHandleListeners}
                              disabled={!allItemsLoaded || reorderItemsMutation.isPending}
                              onMoveUp={() =>
                                commitItemOrder(moveIdByOffset(entryIds, item.entry.id, -1))
                              }
                              onMoveDown={() =>
                                commitItemOrder(moveIdByOffset(entryIds, item.entry.id, 1))
                              }
                            />
                          }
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
                          subtitle={readingsText || undefined}
                          subtitleLang={readingsText ? "ja" : undefined}
                          summary={summaryParts.length > 0 ? summaryParts.join(" · ") : undefined}
                          trailingSlot={
                            <div className="collection-row-actions">
                              <button
                                type="button"
                                className="btn btn-secondary"
                                aria-label={`${t("collections:actions.customize")} ${entryLabel}`}
                                onClick={() => setOverlayItem(item)}
                              >
                                <Icon name="sliders" className="icon-sm" />
                                <span className="collection-action-label-sm">
                                  {t("collections:actions.customize")}
                                </span>
                              </button>
                              <button
                                type="button"
                                className="btn btn-secondary"
                                aria-label={`${t("collections:actions.move_to_deck")} ${entryLabel}`}
                                onClick={() => setMoveItemTarget(item)}
                              >
                                <Icon name="arrow-right" className="icon-sm" />
                                <span className="collection-action-label-sm">
                                  {t("collections:actions.move_to_deck")}
                                </span>
                              </button>
                              <button
                                type="button"
                                className="btn btn-danger-ghost collection-icon-remove-btn"
                                disabled={removeItemMutation.isPending}
                                aria-label={`${t("collections:items.remove_item")} ${item.entry.displayName}`}
                                onClick={() =>
                                  removeItemMutation.mutate({
                                    entryId: item.entry.id,
                                    label: entryLabel,
                                  })
                                }
                              >
                                <Icon name="trash" className="icon-sm" />
                              </button>
                            </div>
                          }
                        />
                      </div>
                    );
                  }}
                />
              )}
            </section>
          </>
        ) : (
          <CollectionSettingsTab
            collection={collection}
            locale={locale}
            allowPublish={allowPublish}
          />
        )}
      </div>

      <CreateChildDeckDialog
        open={newChildOpen}
        onClose={() => setNewChildOpen(false)}
        parentId={collection.id}
      />

      <ConfirmDialog
        open={childToDelete !== null}
        title={t("collections:decks_tree.delete_child_title")}
        description={
          childToDelete
            ? t("collections:decks_tree.delete_child_body", { title: childToDelete.title })
            : undefined
        }
        confirmLabel={t("collections:actions.delete")}
        cancelLabel={t("collections:actions.cancel")}
        variant="danger"
        busy={deleteChildMutation.isPending}
        onConfirm={() => {
          if (childToDelete) {
            deleteChildMutation.mutate(childToDelete.id);
          }
        }}
        onCancel={() => {
          deleteChildMutation.reset();
          setChildToDelete(null);
        }}
      >
        {deleteChildMutation.isError && (
          <OverlayErrorBanner error={deleteChildMutation.error} namespace="collections" />
        )}
      </ConfirmDialog>

      <CollectionItemOverlayModal
        item={overlayItem}
        collectionId={collection.id}
        locale={locale}
        onClose={() => setOverlayItem(null)}
      />

      <MoveItemDialog
        item={moveItemTarget}
        collectionId={collection.id}
        locale={locale}
        onClose={() => setMoveItemTarget(null)}
      />
    </section>
  );
}
