import "./collections.css";
import "./deckAuthoring.css";
import type { Announcements, UniqueIdentifier } from "@dnd-kit/core";
import type {
  ChildCollectionSummaryDTO,
  CollectionDetailDTO,
  CollectionItemDTO,
  VocabSuggestionDTO,
} from "@momiji/core/api";
import {
  buildUnifiedDeckEntries,
  COLLECTION_EDIT_ITEMS_PAGE_SIZE,
  canPublishCollections,
  collectionKeys,
  computeDeckKindCounts,
  computeDetachOrderIds,
  type DeckKanjiNode,
  moveIdByOffset,
  reorderIdsByIndex,
} from "@momiji/core/collections";
import type { LocaleCode } from "@momiji/core/i18n";
import type { KanjiReadingPatchPayload } from "@momiji/core/overlays";
import { type RichDoc, richDocExcerpt } from "@momiji/core/richtext";
import { useLocale } from "@momiji/react";
import {
  collectionDetailQueryOptions,
  collectionItemsInfiniteOptions,
  useCollectionItemCompositionMutations,
  useSmartVocabPickerState,
} from "@momiji/react/collections";
import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Fragment, useEffect, useId, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useParams } from "react-router";
import { apiClient } from "../../lib/api";
import { useDocumentTitle } from "../../lib/useDocumentTitle";
import { useMediaQuery } from "../../lib/useMediaQuery";
import {
  ApiErrorBanner,
  Button,
  ConfirmDialog,
  Divider,
  EmptyState,
  EntryRow,
  getTabId,
  Icon,
  IconButton,
  PageHeader,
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
import { DeckAuthoringDndList } from "./DeckAuthoringDndList";
import { MoveItemDialog } from "./MoveItemDialog";
import { QuickAddBar } from "./QuickAddBar";
import { SmartVocabPickerDock, SmartVocabPickerModal } from "./SmartVocabPicker";

type EditTab = "content" | "settings";

const WIDE_WORKBENCH_QUERY = "(min-width: 74rem)";
const EMPTY_ITEMS: CollectionItemDTO[] = [];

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
  const isWideDesktop = useMediaQuery(WIDE_WORKBENCH_QUERY);

  const headingId = useId();
  const tabBaseId = useId();
  const tabPanelId = useId();

  const [activeTab, setActiveTab] = useState<EditTab>("content");
  const [newChildOpen, setNewChildOpen] = useState(false);
  const [childToDelete, setChildToDelete] = useState<ChildCollectionSummaryDTO | null>(null);
  const [overlayItem, setOverlayItem] = useState<CollectionItemDTO | null>(null);
  const [pendingQuickEditEntryId, setPendingQuickEditEntryId] = useState<string | null>(null);
  const [moveItemTarget, setMoveItemTarget] = useState<CollectionItemDTO | null>(null);
  const [openKanjiIds, setOpenKanjiIds] = useState<ReadonlySet<string>>(() => new Set());
  const [readingsOpenKanjiId, setReadingsOpenKanjiId] = useState<string | null>(null);

  const picker = useSmartVocabPickerState({ initialScope: "deck" });
  const composition = useCollectionItemCompositionMutations(collection.id, locale);

  // --- Child Decks Ordering & Delete ---
  const [childrenDraft, setChildrenDraft] = useState<ChildCollectionSummaryDTO[]>(
    collection.children,
  );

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

  useEffect(() => {
    if (!reorderChildrenMutation.isPending) {
      setChildrenDraft(collection.children);
    }
  }, [collection.children, reorderChildrenMutation.isPending]);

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
    () => itemsQuery.data?.pages.flatMap((page) => page.items) ?? EMPTY_ITEMS,
    [itemsQuery.data],
  );
  const [itemsDraft, setItemsDraft] = useState<CollectionItemDTO[]>(serverItems);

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

  useEffect(() => {
    if (!reorderItemsMutation.isPending) {
      setItemsDraft(serverItems);
    }
  }, [reorderItemsMutation.isPending, serverItems]);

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

  const removeItemMutation = useMutation({
    mutationFn: ({ entryId }: { entryId: string; label: string }) =>
      apiClient.collections.removeItem(collection.id, entryId),
    onSuccess: async (_data, vars) => {
      setPendingQuickEditEntryId((prev) => (prev === vars.entryId ? null : prev));
      if (picker.activeKanjiId === vars.entryId) {
        picker.closePicker();
      }
      if (readingsOpenKanjiId === vars.entryId) {
        setReadingsOpenKanjiId(null);
      }
      toast.show(t("collections:items.removed_toast", { entry: vars.label }), "success");
      await composition.invalidateDeckComposition();
      await queryClient.invalidateQueries({ queryKey: collectionKeys.lists() });
    },
  });

  const deckNodes = useMemo(() => buildUnifiedDeckEntries(itemsDraft), [itemsDraft]);
  const counts = useMemo(() => computeDeckKindCounts(deckNodes), [deckNodes]);
  const itemsById = useMemo(
    () => new Map(itemsDraft.map((item) => [item.entry.id, item])),
    [itemsDraft],
  );
  const kanjiItems = useMemo(
    () =>
      deckNodes
        .filter((node): node is DeckKanjiNode => node.kind === "kanji")
        .map((node) => node.item),
    [deckNodes],
  );
  const kanjiCharById = useMemo(() => {
    const map = new Map<string, string>();
    for (const item of itemsDraft) {
      if (item.entry.kind === "kanji") {
        map.set(item.entry.id, item.entry.character?.trim() || item.entry.displayName);
      }
    }
    return map;
  }, [itemsDraft]);

  const allKanjiExpanded =
    kanjiItems.length > 0 && kanjiItems.every((k) => openKanjiIds.has(k.entry.id));

  const expandKanji = (kanjiId: string) => {
    setOpenKanjiIds((prev) => {
      if (prev.has(kanjiId)) {
        return prev;
      }
      const next = new Set(prev);
      next.add(kanjiId);
      return next;
    });
  };

  const handleToggleKanji = (kanjiId: string) => {
    setOpenKanjiIds((prev) => {
      const next = new Set(prev);
      if (next.has(kanjiId)) {
        next.delete(kanjiId);
      } else {
        next.add(kanjiId);
      }
      return next;
    });
  };

  const handleToggleAllKanji = () => {
    if (allKanjiExpanded) {
      setOpenKanjiIds(new Set());
    } else {
      setOpenKanjiIds(new Set(kanjiItems.map((k) => k.entry.id)));
    }
  };

  const commitItemOrder = (nextIds: string[]) => {
    const reordered = nextIds
      .map((id, idx) => {
        const item = itemsById.get(id);
        return item ? { ...item, position: idx } : null;
      })
      .filter((item): item is CollectionItemDTO => item !== null);
    setItemsDraft(reordered);
    reorderItemsMutation.mutate(nextIds);
  };

  const handleAttachVocab = (vocabId: string, parentKanjiId: string) => {
    const wordLabel = itemsById.get(vocabId)?.entry.vocab?.displayForm ?? vocabId;
    const kanjiLabel = kanjiCharById.get(parentKanjiId) ?? parentKanjiId;
    composition.attachItem.mutate(
      { entryId: vocabId, parentEntryId: parentKanjiId },
      {
        onSuccess: () => {
          expandKanji(parentKanjiId);
          toast.show(
            t("collections:items.attached_toast", { word: wordLabel, kanji: kanjiLabel }),
            "success",
          );
        },
      },
    );
  };

  const handleDetachItem = (entryId: string) => {
    const item = itemsById.get(entryId);
    const entryLabel =
      item?.entry.vocab?.displayForm ?? item?.entry.character ?? item?.entry.displayName ?? entryId;
    const kanjiLabel = item?.parentEntryId
      ? (kanjiCharById.get(item.parentEntryId) ?? item.parentEntryId)
      : "";
    const isComponent = Boolean(
      item && (item.parentRole === "component" || item.entry.kind !== "vocab"),
    );
    const nextComponentOrder =
      isComponent && allItemsLoaded ? computeDetachOrderIds(itemsDraft, entryId) : null;

    composition.detachItem.mutate(entryId, {
      onSuccess: () => {
        if (nextComponentOrder) {
          const reordered = nextComponentOrder
            .map((id, idx) => {
              const found = itemsById.get(id);
              if (!found) {
                return null;
              }
              return id === entryId
                ? { ...found, parentEntryId: null, parentRole: null, position: idx }
                : { ...found, position: idx };
            })
            .filter((it): it is CollectionItemDTO => it !== null);
          setItemsDraft(reordered);
          reorderItemsMutation.mutate(nextComponentOrder);
        }
        toast.show(
          isComponent
            ? t("collections:items.detached_component_toast", {
                entry: entryLabel,
                kanji: kanjiLabel,
              })
            : t("collections:items.detached_toast", { word: entryLabel, kanji: kanjiLabel }),
          "success",
        );
      },
    });
  };

  const handlePatchReadings = (
    entryId: string,
    patch: KanjiReadingPatchPayload,
    callbacks?: { onError?: () => void; onSettled?: () => void },
  ) => {
    composition.patchKanjiReadings.mutate(
      { entryId, patch },
      {
        onError: () => callbacks?.onError?.(),
        onSettled: () => callbacks?.onSettled?.(),
      },
    );
  };

  const activePickerKanjiItem = picker.activeKanjiId
    ? (itemsById.get(picker.activeKanjiId) ?? null)
    : null;
  const activePickerAttachedCount = useMemo(() => {
    if (!picker.activeKanjiId) {
      return 0;
    }
    const match = deckNodes.find(
      (node) => node.kind === "kanji" && node.id === picker.activeKanjiId,
    );
    return match?.kind === "kanji" ? match.attachedVocab.length : 0;
  }, [deckNodes, picker.activeKanjiId]);

  const commitAddSuggestion = (suggestion: VocabSuggestionDTO, addMissingKanji: boolean) => {
    if (!activePickerKanjiItem) {
      return;
    }
    const parentKanjiId = activePickerKanjiItem.entry.id;
    const parentChar = kanjiCharById.get(parentKanjiId) ?? activePickerKanjiItem.entry.displayName;
    const missingKanjiIds = addMissingKanji ? suggestion.missingKanji.map((k) => k.entryId) : [];

    composition.addVocabToKanji.mutate(
      {
        vocabEntryId: suggestion.entryId,
        parentKanjiId,
        missingKanjiIds,
      },
      {
        onSuccess: () => {
          picker.setWarningVocabId(null);
          expandKanji(parentKanjiId);
          toast.show(
            addMissingKanji && suggestion.missingKanji.length > 0
              ? t("collections:items.added_vocab_with_kanji_toast", {
                  word: suggestion.displayForm,
                  kanji: suggestion.missingKanji.map((k) => k.literal).join("、"),
                })
              : t("collections:items.added_vocab_toast", {
                  word: suggestion.displayForm,
                  kanji: parentChar,
                }),
            "success",
          );
        },
      },
    );
  };

  const handleAddSuggestionClick = (suggestion: VocabSuggestionDTO) => {
    if (suggestion.missingKanji.length > 0) {
      picker.setWarningVocabId(suggestion.entryId);
      return;
    }
    commitAddSuggestion(suggestion, false);
  };

  const existingEntryIds = useMemo(
    () => new Set(itemsDraft.map((item) => item.entry.id)),
    [itemsDraft],
  );
  const allItemsLoaded = !itemsQuery.hasNextPage;
  const splitActive = Boolean(activePickerKanjiItem && isWideDesktop && activeTab === "content");

  const childAnnouncements = useMemo<Announcements>(() => {
    const labelFor = (id: UniqueIdentifier | undefined): string => {
      if (id === undefined) {
        return "";
      }
      return childrenDraft.find((c) => c.id === id)?.title ?? String(id);
    };
    return {
      onDragStart: ({ active }) =>
        t("collections:decks_tree.dnd_picked_up", { item: labelFor(active.id) }),
      onDragOver: ({ active, over }) =>
        over
          ? t("collections:decks_tree.dnd_moved_over", {
              item: labelFor(active.id),
              target: labelFor(over.id),
            })
          : undefined,
      onDragEnd: ({ active, over }) =>
        over
          ? t("collections:decks_tree.dnd_dropped_on", {
              item: labelFor(active.id),
              target: labelFor(over.id),
            })
          : t("collections:decks_tree.dnd_dropped", { item: labelFor(active.id) }),
      onDragCancel: ({ active }) =>
        t("collections:decks_tree.dnd_cancelled", { item: labelFor(active.id) }),
    };
  }, [childrenDraft, t]);

  const tabItems = useMemo<readonly TabItem<EditTab>[]>(
    () => [
      { id: "content", label: t("collections:settings.tab_content") },
      { id: "settings", label: t("collections:settings.tab_settings") },
    ],
    [t],
  );

  const deckPath = `/decks/${encodeURIComponent(collection.id)}`;

  const countsSummary = [
    t("collections:items.radical_count", { count: counts.radicals }),
    t("collections:items.kanji_count", { count: counts.kanji }),
    t("collections:items.vocab_count", { count: counts.vocab }),
  ].join(" · ");

  const compositionError =
    composition.attachItem.error ??
    composition.detachItem.error ??
    composition.addVocabToKanji.error ??
    composition.patchKanjiReadings.error;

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
                            subtitle={
                              richDocExcerpt(child.description as RichDoc | null, 160) || undefined
                            }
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

            <div
              className={splitActive ? "deck-workbench deck-workbench--split" : "deck-workbench"}
            >
              <section
                className="collection-section"
                aria-label={t("collections:items.deck_entries_heading")}
              >
                <div className="deck-toolbar">
                  <div className="deck-toolbar-left">
                    <h2>{t("collections:items.deck_entries_heading")}</h2>
                    <span className="deck-counts">{countsSummary}</span>
                  </div>
                  {kanjiItems.length > 0 && (
                    <div className="deck-toolbar-right">
                      <Button
                        as={Link}
                        to="/guides/deck-authoring"
                        variant="ghost"
                        size="sm"
                        leadingIcon="book-open"
                      >
                        {t("collections:guides.authoring_link")}
                      </Button>
                      <Button
                        variant="secondary"
                        size="sm"
                        aria-expanded={allKanjiExpanded}
                        onClick={handleToggleAllKanji}
                      >
                        {allKanjiExpanded
                          ? t("collections:items.collapse_all")
                          : t("collections:items.expand_all")}
                      </Button>
                    </div>
                  )}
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
                {compositionError && (
                  <ApiErrorBanner error={compositionError} namespace="collections" />
                )}

                {itemsQuery.isPending ? (
                  <p className="loading-indicator" role="status">
                    {t("collections:hub.loading")}
                  </p>
                ) : deckNodes.length === 0 ? (
                  <EmptyState
                    density="compact"
                    title={t("collections:items.empty_title")}
                    description={t("collections:items.empty_body")}
                    action={
                      <Button
                        as={Link}
                        to="/guides/deck-authoring"
                        variant="secondary"
                        leadingIcon="book-open"
                      >
                        {t("collections:guides.authoring_link")}
                      </Button>
                    }
                  />
                ) : (
                  <DeckAuthoringDndList
                    nodes={deckNodes}
                    itemsById={itemsById}
                    kanjiItems={kanjiItems}
                    collectionId={collection.id}
                    locale={locale}
                    openKanjiIds={openKanjiIds}
                    pickingKanjiId={picker.activeKanjiId}
                    readingsOpenKanjiId={readingsOpenKanjiId}
                    disabled={!allItemsLoaded || reorderItemsMutation.isPending}
                    onToggleKanji={handleToggleKanji}
                    onOpenPicker={(kanjiId) => {
                      picker.openPicker(kanjiId);
                      expandKanji(kanjiId);
                    }}
                    onReadingsOpenChange={(kanjiId, nextOpen) => {
                      setReadingsOpenKanjiId((prev) =>
                        nextOpen ? kanjiId : prev === kanjiId ? null : prev,
                      );
                    }}
                    onPatchReadings={handlePatchReadings}
                    onCommitGroupOrder={commitItemOrder}
                    onAttachVocab={handleAttachVocab}
                    onDetachItem={handleDetachItem}
                    onEditOverlay={(item) => {
                      setPendingQuickEditEntryId(null);
                      setOverlayItem(item);
                    }}
                    onMoveToDeck={(item) => setMoveItemTarget(item)}
                    onRemoveItem={(item) => {
                      const entryLabel =
                        item.entry.vocab?.displayForm ??
                        item.entry.character ??
                        item.entry.displayName;
                      removeItemMutation.mutate({ entryId: item.entry.id, label: entryLabel });
                    }}
                  />
                )}
              </section>

              {splitActive && activePickerKanjiItem && (
                <SmartVocabPickerDock
                  collectionId={collection.id}
                  locale={locale}
                  kanjiItem={activePickerKanjiItem}
                  attachedCount={activePickerAttachedCount}
                  kanjiCharById={kanjiCharById}
                  picker={picker}
                  isAdding={composition.addVocabToKanji.isPending}
                  onAddSuggestion={handleAddSuggestionClick}
                  onConfirmAddWithKanji={(s) => commitAddSuggestion(s, true)}
                  onConfirmAddOnly={(s) => commitAddSuggestion(s, false)}
                />
              )}
            </div>
          </>
        ) : (
          <CollectionSettingsTab
            collection={collection}
            locale={locale}
            allowPublish={allowPublish}
          />
        )}
      </div>

      {!isWideDesktop && activePickerKanjiItem && activeTab === "content" && (
        <SmartVocabPickerModal
          open
          collectionId={collection.id}
          locale={locale}
          kanjiItem={activePickerKanjiItem}
          attachedCount={activePickerAttachedCount}
          kanjiCharById={kanjiCharById}
          picker={picker}
          isAdding={composition.addVocabToKanji.isPending}
          onAddSuggestion={handleAddSuggestionClick}
          onConfirmAddWithKanji={(s) => commitAddSuggestion(s, true)}
          onConfirmAddOnly={(s) => commitAddSuggestion(s, false)}
        />
      )}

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
