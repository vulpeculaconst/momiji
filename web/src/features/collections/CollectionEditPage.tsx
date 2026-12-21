import "./collections.css";
import type { Announcements, UniqueIdentifier } from "@dnd-kit/core";
import type {
  ChildCollectionSummaryDTO,
  CollectionDetailDTO,
  CollectionItemDTO,
} from "@momiji/core/api";
import {
  COLLECTION_EDIT_ITEMS_PAGE_SIZE,
  canPublishCollections,
  collectionKeys,
  formatCollectionEntryReadings,
  formatCollectionOverlayMicroSummary,
  getEntryLexiconPath,
  moveIdByOffset,
  reorderIdsByIndex,
} from "@momiji/core/collections";
import type { LocaleCode } from "@momiji/core/i18n";
import { useLocale } from "@momiji/react";
import {
  collectionDetailQueryOptions,
  collectionItemsInfiniteOptions,
} from "@momiji/react/collections";
import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Fragment, useEffect, useId, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useNavigate, useParams } from "react-router";
import { apiClient } from "../../lib/api";
import { useDocumentTitle } from "../../lib/useDocumentTitle";
import {
  ApiErrorBanner,
  Button,
  ConfirmDialog,
  Divider,
  EmptyState,
  EntitySpecimen,
  EntryRow,
  getTabId,
  Icon,
  IconButton,
  PageHeader,
  Popover,
  ReorderControls,
  SortableList,
  type TabItem,
  Tabs,
  useToast,
} from "../../ui";
import { useAuth } from "../auth";
import { CollectionItemOverlayDialog } from "./CollectionItemOverlayDialog";
import { CollectionNotFoundState } from "./CollectionNotFoundState";
import { CollectionSettingsTab } from "./CollectionSettingsTab";
import { CreateChildDeckDialog } from "./CreateChildDeckDialog";
import { MoveItemDialog } from "./MoveItemDialog";
import { QuickAddBar } from "./QuickAddBar";

type EditTab = "content" | "settings";

export function CollectionEditPage() {
  const { collectionId } = useParams<{ collectionId: string }>();
  const { t } = useTranslation(["collections", "overlays", "lexicon", "common"]);
  const { user } = useAuth();
  const locale = useLocale();

  const detailQuery = useQuery(collectionDetailQueryOptions(apiClient, collectionId, locale));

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
    return <CollectionNotFoundState error={detailQuery.error} />;
  }

  if (!collection) {
    return null;
  }

  // When permissions.canEdit is false, render calm read-only notice and NEVER fire edit mutations.
  if (!collection.permissions.canEdit) {
    const deckPath = `/decks/${encodeURIComponent(collection.id)}`;
    return (
      <section className="collections-page">
        <div className="collection-back-row">
          <Button
            as={Link}
            to={deckPath}
            variant="ghost"
            size="sm"
            leadingIcon="arrow-left"
            className="collection-back-link"
          >
            {t("collections:actions.back_to_deck", { title: collection.title })}
          </Button>
        </div>
        <EmptyState
          title={t("common:err.auth.forbidden")}
          action={
            <Button as={Link} to={deckPath} variant="secondary">
              {t("collections:actions.done")}
            </Button>
          }
        />
      </section>
    );
  }

  return (
    <CollectionEditWorkbench
      key={collection.id}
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
  locale: LocaleCode;
  allowPublish: boolean;
}) {
  const { t } = useTranslation(["collections", "overlays", "lexicon", "common"]);
  const queryClient = useQueryClient();
  const toast = useToast();
  const navigate = useNavigate();

  const headingId = useId();
  const tabBaseId = useId();
  const tabPanelId = useId();

  const [activeTab, setActiveTab] = useState<EditTab>("content");
  const [newChildOpen, setNewChildOpen] = useState(false);
  const [childToDelete, setChildToDelete] = useState<ChildCollectionSummaryDTO | null>(null);
  const [overlayItem, setOverlayItem] = useState<CollectionItemDTO | null>(null);
  const [pendingQuickEditEntryId, setPendingQuickEditEntryId] = useState<string | null>(null);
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
  const itemsQuery = useInfiniteQuery(
    collectionItemsInfiniteOptions(apiClient, collection.id, {
      locale,
      limit: COLLECTION_EDIT_ITEMS_PAGE_SIZE,
    }),
  );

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

  useEffect(() => {
    if (!pendingQuickEditEntryId) {
      return;
    }
    if (activeTab !== "content" || itemsQuery.isError || itemsQuery.isFetchNextPageError) {
      setPendingQuickEditEntryId(null);
      return;
    }
    const match = serverItems.find((item) => item.entry.id === pendingQuickEditEntryId);
    if (match) {
      setOverlayItem(match);
      setPendingQuickEditEntryId(null);
    }
  }, [
    activeTab,
    itemsQuery.isError,
    itemsQuery.isFetchNextPageError,
    pendingQuickEditEntryId,
    serverItems,
  ]);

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
      setPendingQuickEditEntryId((prev) => (prev === vars.entryId ? null : prev));
      toast.show(t("collections:items.removed_toast", { entry: vars.label }), "success");
      await queryClient.invalidateQueries({ queryKey: collectionKeys.items(collection.id) });
      await queryClient.invalidateQueries({ queryKey: collectionKeys.detail(collection.id) });
      await queryClient.invalidateQueries({ queryKey: collectionKeys.lists() });
      await queryClient.invalidateQueries({
        queryKey: collectionKeys.presencePrefix(collection.id),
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
      const matchLabel = match.entry.vocab?.displayForm ?? match.entry.character;
      return matchLabel ? `${matchLabel} (${match.entry.displayName})` : match.entry.displayName;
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

  const deckPath = `/decks/${encodeURIComponent(collection.id)}`;

  return (
    <section className="collections-page" aria-labelledby={headingId}>
      <nav
        className="collection-breadcrumb"
        aria-label={t("collections:actions.back_to_deck", { title: collection.title })}
      >
        <Button
          as={Link}
          to={deckPath}
          variant="ghost"
          size="sm"
          leadingIcon="arrow-left"
          className="collection-back-link"
        >
          {t("collections:actions.back_to_deck", { title: collection.title })}
        </Button>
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

      <PageHeader
        title={collection.title}
        titleId={headingId}
        divider={false}
        actions={
          <Button as={Link} variant="secondary" to={deckPath}>
            {t("collections:actions.done")}
          </Button>
        }
      />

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
                onQuickEditEntry={(entryId) => {
                  const match = itemsDraft.find((item) => item.entry.id === entryId);
                  if (match) {
                    setPendingQuickEditEntryId(null);
                    setOverlayItem(match);
                  } else {
                    setPendingQuickEditEntryId(entryId);
                  }
                }}
              />
            </section>

            {childrenDraft.length > 0 && (
              <>
                <Divider variant="section" spacing="none" />
                <section className="collection-section">
                  <div className="collection-section-head">
                    <h2>{t("collections:decks_tree.heading")}</h2>
                    <span className="collection-tabular-meta">
                      {t("collections:counts.decks", { count: childrenDraft.length })}
                    </span>
                  </div>

                  {reorderChildrenMutation.isError && (
                    <ApiErrorBanner error={reorderChildrenMutation.error} namespace="collections" />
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
                                <Button
                                  as={Link}
                                  variant="secondary"
                                  leadingIcon="pencil"
                                  to={`/decks/${encodeURIComponent(child.id)}/edit`}
                                >
                                  {t("collections:actions.edit")}
                                </Button>
                                <IconButton
                                  variant="danger-ghost"
                                  icon="trash"
                                  aria-label={`${t("collections:actions.delete")} ${child.title}`}
                                  onClick={() => {
                                    deleteChildMutation.reset();
                                    setChildToDelete(child);
                                  }}
                                />
                              </div>
                            }
                          />
                        </div>
                      );
                    }}
                  />
                </section>
              </>
            )}

            <Divider variant="section" spacing="none" />

            <section className="collection-section">
              <div className="collection-section-head">
                <h2>{t("collections:items.heading")}</h2>
                <span className="collection-tabular-meta">
                  {t("collections:counts.items", { count: itemsDraft.length })}
                </span>
              </div>

              {itemsQuery.isError && (
                <ApiErrorBanner error={itemsQuery.error} namespace="collections" />
              )}
              {reorderItemsMutation.isError && (
                <ApiErrorBanner error={reorderItemsMutation.error} namespace="collections" />
              )}
              {removeItemMutation.isError && (
                <ApiErrorBanner error={removeItemMutation.error} namespace="collections" />
              )}

              {itemsQuery.isPending ? (
                <p className="loading-indicator" role="status">
                  {t("collections:hub.loading")}
                </p>
              ) : itemsDraft.length === 0 ? (
                <EmptyState
                  density="compact"
                  title={t("collections:items.empty_title")}
                  description={t("collections:items.empty_body")}
                />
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
                    const rawReadingsText = formatCollectionEntryReadings(item);
                    const readingsText =
                      item.entry.kind === "vocab" &&
                      rawReadingsText === item.entry.vocab?.displayForm
                        ? ""
                        : rawReadingsText;
                    const specimenChar =
                      item.entry.kind === "vocab"
                        ? (item.entry.vocab?.displayForm ?? item.entry.character)
                        : item.entry.character;
                    const overlayMicro = formatCollectionOverlayMicroSummary(item, t);
                    const radicalSlug =
                      item.entry.kind === "radical" && !item.entry.character?.trim()
                        ? (item.entry.slug ?? item.entry.id)
                        : "";
                    const summaryTailParts = [overlayMicro, item.note.trim()].filter(Boolean);
                    const summaryContent =
                      radicalSlug || summaryTailParts.length > 0 ? (
                        <>
                          {radicalSlug && (
                            <span className="collection-radical-slug">{radicalSlug}</span>
                          )}
                          {radicalSlug && summaryTailParts.length > 0 && " · "}
                          {summaryTailParts.join(" · ")}
                        </>
                      ) : undefined;
                    const entryLabel =
                      item.entry.vocab?.displayForm ??
                      item.entry.character ??
                      item.entry.displayName;

                    return (
                      <div className="collection-sortable-row">
                        <EntryRow
                          className="collection-item-row"
                          entity={item.entry.kind}
                          entitySeal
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
                            <EntitySpecimen
                              kind={item.entry.kind}
                              character={specimenChar}
                              size="sm"
                            />
                          }
                          title={item.entry.displayName}
                          subtitle={readingsText || undefined}
                          subtitleLang={readingsText ? "ja" : undefined}
                          summary={summaryContent}
                          trailingSlot={
                            <div className="collection-row-actions">
                              <Button
                                variant="secondary"
                                leadingIcon="book-wahon"
                                aria-label={`${t("collections:actions.edit_card")} ${entryLabel}`}
                                onClick={() => {
                                  setPendingQuickEditEntryId(null);
                                  setOverlayItem(item);
                                }}
                              >
                                {t("collections:actions.edit_card")}
                              </Button>
                              <Popover align="end">
                                <Popover.Trigger
                                  className="btn btn-secondary btn-icon"
                                  aria-label={`${t("collections:actions.more_actions")} ${entryLabel}`}
                                >
                                  <Icon name="more-horizontal" className="icon-sm" />
                                </Popover.Trigger>
                                <Popover.Content
                                  ariaLabel={`${t("collections:actions.more_actions")} ${entryLabel}`}
                                >
                                  <Popover.MenuItem
                                    icon="arrow-right"
                                    onClick={() => setMoveItemTarget(item)}
                                  >
                                    {t("collections:actions.move_to_deck")}
                                  </Popover.MenuItem>
                                  <Popover.MenuItem
                                    icon="book-open"
                                    onClick={() =>
                                      navigate(getEntryLexiconPath(item.entry, collection.id))
                                    }
                                  >
                                    {t("collections:actions.open_in_lexicon")}
                                  </Popover.MenuItem>
                                </Popover.Content>
                              </Popover>
                              <IconButton
                                variant="danger-ghost"
                                icon="trash"
                                disabled={removeItemMutation.isPending}
                                aria-label={`${t("collections:items.remove_item")} ${item.entry.displayName}`}
                                onClick={() =>
                                  removeItemMutation.mutate({
                                    entryId: item.entry.id,
                                    label: entryLabel,
                                  })
                                }
                              />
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
          <ApiErrorBanner error={deleteChildMutation.error} namespace="collections" />
        )}
      </ConfirmDialog>

      <CollectionItemOverlayDialog
        item={overlayItem}
        collectionId={collection.id}
        collectionTitle={collection.title}
        locale={locale}
        onClose={() => {
          setPendingQuickEditEntryId(null);
          setOverlayItem(null);
        }}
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
