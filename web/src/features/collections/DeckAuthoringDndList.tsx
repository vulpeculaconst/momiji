import {
  type Announcements,
  closestCenter,
  DndContext,
  type DragEndEvent,
  DragOverlay,
  type DragStartEvent,
  KeyboardSensor,
  PointerSensor,
  TouchSensor,
  type UniqueIdentifier,
  useSensor,
  useSensors,
} from "@dnd-kit/core";
import {
  SortableContext,
  sortableKeyboardCoordinates,
  useSortable,
  verticalListSortingStrategy,
} from "@dnd-kit/sortable";
import { CSS } from "@dnd-kit/utilities";
import type { CollectionItemDTO } from "@momiji/core/api";
import {
  computeKanjiGroupReorderIds,
  type DeckEntryNode,
  getDeckItemDisplayName,
  getDeckVocabGloss,
  getValidKanjiParentsForVocab,
  isValidVocabDropTarget,
  moveIdByOffset,
} from "@momiji/core/collections";
import type { LocaleCode } from "@momiji/core/i18n";
import type { KanjiReadingPatchPayload } from "@momiji/core/overlays";
import { type ReactNode, useCallback, useLayoutEffect, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { EntitySpecimen, ReorderControls } from "../../ui";
import type { KanjiReadingPatchCallbacks } from "./KanjiReadingsPopover";
import {
  DeckAttachedComponentSubrow,
  DeckAttachedVocabSubrow,
  DeckKanjiGroupRow,
  DeckRadicalRow,
  DeckStandaloneVocabRow,
} from "./UnifiedDeckRows";

function prefersReducedMotion(): boolean {
  return (
    typeof window !== "undefined" &&
    typeof window.matchMedia === "function" &&
    window.matchMedia("(prefers-reduced-motion: reduce)").matches
  );
}

interface SortableDeckRowProps {
  id: string;
  index: number;
  disabled: boolean;
  children: (ctx: {
    dragHandleRef: (el: HTMLElement | null) => void;
    dragHandleAttributes: ReturnType<typeof useSortable>["attributes"];
    dragHandleListeners: ReturnType<typeof useSortable>["listeners"];
  }) => ReactNode;
}

function SortableDeckRow({ id, index, disabled, children }: SortableDeckRowProps) {
  const {
    active,
    activeIndex,
    attributes,
    isDragging,
    isOver,
    listeners,
    setActivatorNodeRef,
    setNodeRef,
    transform,
    transition,
  } = useSortable({ id, disabled });

  const rowRef = useRef<HTMLLIElement | null>(null);
  const mergedRef = useCallback(
    (node: HTMLLIElement | null) => {
      rowRef.current = node;
      setNodeRef(node);
    },
    [setNodeRef],
  );

  useLayoutEffect(() => {
    const el = rowRef.current;
    if (!el) {
      return;
    }
    if (prefersReducedMotion()) {
      el.style.removeProperty("--dnd-transform");
      el.style.removeProperty("--dnd-transition");
      return;
    }
    const transformValue = CSS.Transform.toString(transform);
    if (transformValue) {
      el.style.setProperty("--dnd-transform", transformValue);
    } else {
      el.style.removeProperty("--dnd-transform");
    }
    if (transition) {
      el.style.setProperty("--dnd-transition", transition);
    } else {
      el.style.removeProperty("--dnd-transition");
    }
  }, [transform, transition]);

  const showDropTarget = isOver && active !== null && active.id !== id && activeIndex !== -1;
  const dropPosition = showDropTarget ? (activeIndex > index ? "before" : "after") : undefined;

  return (
    <li
      ref={mergedRef}
      className="deck-sortable-row"
      data-dragging={isDragging ? "true" : undefined}
      data-over={showDropTarget ? "true" : undefined}
      data-drop-position={dropPosition}
    >
      {children({
        dragHandleRef: setActivatorNodeRef,
        dragHandleAttributes: attributes,
        dragHandleListeners: disabled ? undefined : listeners,
      })}
    </li>
  );
}

export interface DeckAuthoringDndListProps {
  nodes: readonly DeckEntryNode[];
  itemsById: ReadonlyMap<string, CollectionItemDTO>;
  kanjiItems: readonly CollectionItemDTO[];
  collectionId: string;
  locale: LocaleCode;
  openKanjiIds: ReadonlySet<string>;
  pickingKanjiId: string | null;
  readingsOpenKanjiId: string | null;
  disabled?: boolean;
  onToggleKanji: (kanjiId: string) => void;
  onOpenPicker: (kanjiId: string) => void;
  onReadingsOpenChange: (kanjiId: string, open: boolean) => void;
  onPatchReadings: (
    entryId: string,
    patch: KanjiReadingPatchPayload,
    callbacks?: KanjiReadingPatchCallbacks,
  ) => void;
  onCommitGroupOrder: (nextEntryIds: string[]) => void;
  onAttachVocab: (vocabId: string, parentKanjiId: string) => void;
  onDetachItem: (entryId: string) => void;
  onEditOverlay: (item: CollectionItemDTO) => void;
  onMoveToDeck: (item: CollectionItemDTO) => void;
  onRemoveItem: (item: CollectionItemDTO) => void;
}

/**
 * Strict-CSP `@dnd-kit` unified deck list supporting atomic kanji+vocab group reordering,
 * constituent-kanji drop-target highlighting when dragging vocab, and full keyboard parity
 * via `ReorderControls` / `KeyboardSensor` / `⋮` menu.
 */
export function DeckAuthoringDndList({
  nodes,
  itemsById,
  kanjiItems,
  collectionId,
  locale,
  openKanjiIds,
  pickingKanjiId,
  readingsOpenKanjiId,
  disabled = false,
  onToggleKanji,
  onOpenPicker,
  onReadingsOpenChange,
  onPatchReadings,
  onCommitGroupOrder,
  onAttachVocab,
  onDetachItem,
  onEditOverlay,
  onMoveToDeck,
  onRemoveItem,
}: DeckAuthoringDndListProps) {
  const { t } = useTranslation("collections");
  const [activeId, setActiveId] = useState<UniqueIdentifier | null>(null);

  const sensors = useSensors(
    useSensor(PointerSensor, { activationConstraint: { distance: 6 } }),
    useSensor(TouchSensor, { activationConstraint: { delay: 180, tolerance: 6 } }),
    useSensor(KeyboardSensor, { coordinateGetter: sortableKeyboardCoordinates }),
  );

  const topIds = useMemo(() => nodes.map((n) => n.id), [nodes]);
  const draggedItem = activeId !== null ? itemsById.get(String(activeId)) : undefined;
  const isDraggingVocab = draggedItem?.entry.kind === "vocab";
  const getItemTitle = (item: CollectionItemDTO): string =>
    item.entry.kind === "vocab" ? getDeckVocabGloss(item) : getDeckItemDisplayName(item);
  const draggedVocabLabel = draggedItem
    ? (draggedItem.entry.vocab?.displayForm ?? getItemTitle(draggedItem))
    : "";

  const announcements = useMemo<Announcements>(() => {
    const labelFor = (id: UniqueIdentifier | undefined): string => {
      if (id === undefined) {
        return "";
      }
      const match = itemsById.get(String(id));
      if (!match) {
        return String(id);
      }
      const title =
        match.entry.kind === "vocab" ? getDeckVocabGloss(match) : getDeckItemDisplayName(match);
      const glyph = match.entry.vocab?.displayForm ?? match.entry.character;
      return glyph ? `${glyph} (${title})` : title;
    };
    return {
      onDragStart: ({ active }) => t("decks_tree.dnd_picked_up", { item: labelFor(active.id) }),
      onDragOver: ({ active, over }) =>
        over
          ? t("decks_tree.dnd_moved_over", { item: labelFor(active.id), target: labelFor(over.id) })
          : undefined,
      onDragEnd: ({ active, over }) =>
        over
          ? t("decks_tree.dnd_dropped_on", { item: labelFor(active.id), target: labelFor(over.id) })
          : t("decks_tree.dnd_dropped", { item: labelFor(active.id) }),
      onDragCancel: ({ active }) => t("decks_tree.dnd_cancelled", { item: labelFor(active.id) }),
    };
  }, [itemsById, t]);

  const handleDragStart = (event: DragStartEvent) => {
    setActiveId(event.active.id);
  };

  const handleDragCancel = () => {
    setActiveId(null);
  };

  const handleDragEnd = (event: DragEndEvent) => {
    setActiveId(null);
    const { active, over } = event;
    if (!over || active.id === over.id) {
      return;
    }

    const activeKey = String(active.id);
    const overKey = String(over.id);
    const activeEntry = itemsById.get(activeKey);
    const overEntry = itemsById.get(overKey);

    if (
      activeEntry?.entry.kind === "vocab" &&
      overEntry?.entry.kind === "kanji" &&
      isValidVocabDropTarget(activeEntry, overEntry)
    ) {
      onAttachVocab(activeKey, overKey);
      return;
    }

    const oldIndex = topIds.indexOf(activeKey);
    const newIndex = topIds.indexOf(overKey);
    if (oldIndex !== -1 && newIndex !== -1 && oldIndex !== newIndex) {
      onCommitGroupOrder(computeKanjiGroupReorderIds(nodes, oldIndex, newIndex));
    }
  };

  return (
    <DndContext
      sensors={sensors}
      collisionDetection={closestCenter}
      accessibility={{ announcements }}
      onDragStart={handleDragStart}
      onDragCancel={handleDragCancel}
      onDragEnd={handleDragEnd}
    >
      <SortableContext items={topIds} strategy={verticalListSortingStrategy}>
        <ul className="deck-group-list" aria-label={t("items.reorder_items_label")}>
          {nodes.map((node, index) => {
            const handleMoveOffset = (delta: -1 | 1) => {
              const movedIds = moveIdByOffset(topIds, node.id, delta);
              const nextIndex = movedIds.indexOf(node.id);
              if (nextIndex !== -1 && nextIndex !== index) {
                onCommitGroupOrder(computeKanjiGroupReorderIds(nodes, index, nextIndex));
              }
            };

            return (
              <SortableDeckRow key={node.id} id={node.id} index={index} disabled={disabled}>
                {({ dragHandleRef, dragHandleAttributes, dragHandleListeners }) => {
                  const controls = (
                    <ReorderControls
                      showDragHandle
                      index={index}
                      total={nodes.length}
                      itemLabel={getItemTitle(node.item)}
                      dragHandleRef={dragHandleRef}
                      dragHandleAttributes={dragHandleAttributes}
                      dragHandleListeners={dragHandleListeners}
                      disabled={disabled}
                      onMoveUp={() => handleMoveOffset(-1)}
                      onMoveDown={() => handleMoveOffset(1)}
                    />
                  );

                  if (node.kind === "radical") {
                    return (
                      <DeckRadicalRow
                        item={node.item}
                        collectionId={collectionId}
                        editable
                        showSeal
                        leadingSlot={controls}
                        disabled={disabled}
                        onEditOverlay={() => onEditOverlay(node.item)}
                        onMoveToDeck={() => onMoveToDeck(node.item)}
                        onRemove={() => onRemoveItem(node.item)}
                      />
                    );
                  }

                  if (node.kind === "vocab") {
                    const validParents = getValidKanjiParentsForVocab(node.item, kanjiItems);
                    return (
                      <DeckStandaloneVocabRow
                        item={node.item}
                        collectionId={collectionId}
                        editable
                        showSeal
                        leadingSlot={controls}
                        validParents={validParents}
                        disabled={disabled}
                        onEditOverlay={() => onEditOverlay(node.item)}
                        onAttachUnder={(parentId) => onAttachVocab(node.id, parentId)}
                        onMoveToDeck={() => onMoveToDeck(node.item)}
                        onRemove={() => onRemoveItem(node.item)}
                      />
                    );
                  }

                  const isDropValid = Boolean(
                    isDraggingVocab &&
                      draggedItem &&
                      isValidVocabDropTarget(draggedItem, node.item),
                  );
                  const isDropDim = Boolean(isDraggingVocab && !isDropValid);

                  return (
                    <DeckKanjiGroupRow
                      item={node.item}
                      attachedComponents={node.attachedComponents}
                      attachedVocab={node.attachedVocab}
                      collectionId={collectionId}
                      locale={locale}
                      panelId={`deck-kanji-panel-${node.id}`}
                      isOpen={openKanjiIds.has(node.id)}
                      editable
                      showSeal
                      isPicking={pickingKanjiId === node.id}
                      isDropValid={isDropValid}
                      isDropDim={isDropDim}
                      draggedVocabLabel={isDropValid ? draggedVocabLabel : undefined}
                      readingsOpen={readingsOpenKanjiId === node.id}
                      onReadingsOpenChange={(nextOpen) => onReadingsOpenChange(node.id, nextOpen)}
                      leadingSlot={controls}
                      disabled={disabled}
                      onToggleOpen={() => onToggleKanji(node.id)}
                      onOpenPicker={() => onOpenPicker(node.id)}
                      onPatchReadings={onPatchReadings}
                      onEditOverlay={() => onEditOverlay(node.item)}
                      onMoveToDeck={() => onMoveToDeck(node.item)}
                      onRemove={() => onRemoveItem(node.item)}
                      renderAttachedComponent={(componentItem) => (
                        <DeckAttachedComponentSubrow
                          item={componentItem}
                          collectionId={collectionId}
                          editable
                          disabled={disabled}
                          onEditOverlay={() => onEditOverlay(componentItem)}
                          onDetach={() => onDetachItem(componentItem.entry.id)}
                          onMoveToDeck={() => onMoveToDeck(componentItem)}
                          onRemove={() => onRemoveItem(componentItem)}
                        />
                      )}
                      renderAttachedItem={(vocabItem) => {
                        const validParents = getValidKanjiParentsForVocab(vocabItem, kanjiItems);
                        return (
                          <DeckAttachedVocabSubrow
                            item={vocabItem}
                            collectionId={collectionId}
                            editable
                            validParents={validParents}
                            disabled={disabled}
                            onEditOverlay={() => onEditOverlay(vocabItem)}
                            onAttachUnder={(parentId) =>
                              onAttachVocab(vocabItem.entry.id, parentId)
                            }
                            onDetach={() => onDetachItem(vocabItem.entry.id)}
                            onMoveToDeck={() => onMoveToDeck(vocabItem)}
                            onRemove={() => onRemoveItem(vocabItem)}
                          />
                        );
                      }}
                    />
                  );
                }}
              </SortableDeckRow>
            );
          })}
        </ul>
      </SortableContext>

      <DragOverlay>
        {draggedItem ? (
          <div className="deck-flat-row" data-entity={draggedItem.entry.kind}>
            <EntitySpecimen
              kind={draggedItem.entry.kind}
              character={
                draggedItem.entry.kind === "vocab"
                  ? (draggedItem.entry.vocab?.displayForm ?? draggedItem.entry.character)
                  : draggedItem.entry.character
              }
              size="sm"
              compact={draggedItem.entry.kind === "vocab"}
            />
            <span className="deck-row-title">{getItemTitle(draggedItem)}</span>
          </div>
        ) : null}
      </DragOverlay>
    </DndContext>
  );
}
