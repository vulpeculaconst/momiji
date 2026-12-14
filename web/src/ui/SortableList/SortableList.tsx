import "./SortableList.css";
import {
  type Announcements,
  closestCenter,
  DndContext,
  type DragEndEvent,
  type DraggableAttributes,
  type DraggableSyntheticListeners,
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
import { type ReactNode, useCallback, useLayoutEffect, useMemo, useRef, useState } from "react";

export interface SortableItemRenderContext {
  index: number;
  isDragging: boolean;
  isOver: boolean;
  dragHandleRef: (element: HTMLElement | null) => void;
  dragHandleAttributes: DraggableAttributes;
  dragHandleListeners: DraggableSyntheticListeners;
}

export interface SortableListProps<T> {
  items: readonly T[];
  getItemId: (item: T) => UniqueIdentifier;
  onReorder: (
    activeId: UniqueIdentifier,
    overId: UniqueIdentifier,
    oldIndex: number,
    newIndex: number,
  ) => void;
  renderItem: (item: T, context: SortableItemRenderContext) => ReactNode;
  renderOverlay?: (item: T) => ReactNode;
  disabled?: boolean;
  ariaLabel?: string;
  className?: string;
  itemClassName?: string;
  announcements?: Announcements;
}

const NOOP_REF = () => {};

const OVERLAY_HANDLE_ATTRIBUTES: DraggableAttributes = {
  role: "button",
  tabIndex: -1,
  "aria-disabled": true,
  "aria-pressed": undefined,
  "aria-roledescription": "sortable",
  "aria-describedby": "",
};

function prefersReducedMotion(): boolean {
  return (
    typeof window !== "undefined" &&
    typeof window.matchMedia === "function" &&
    window.matchMedia("(prefers-reduced-motion: reduce)").matches
  );
}

interface SortableRowProps<T> {
  id: UniqueIdentifier;
  item: T;
  index: number;
  disabled: boolean;
  itemClassName?: string;
  renderItem: (item: T, context: SortableItemRenderContext) => ReactNode;
}

function SortableRow<T>({
  id,
  item,
  index,
  disabled,
  itemClassName,
  renderItem,
}: SortableRowProps<T>) {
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

  const classes = itemClassName ? `sortable-list-item ${itemClassName}` : "sortable-list-item";

  return (
    <li
      ref={mergedRef}
      className={classes}
      data-dragging={isDragging ? "true" : undefined}
      data-over={showDropTarget ? "true" : undefined}
      data-drop-position={dropPosition}
    >
      {renderItem(item, {
        index,
        isDragging,
        isOver: showDropTarget,
        dragHandleRef: setActivatorNodeRef,
        dragHandleAttributes: attributes,
        dragHandleListeners: disabled ? undefined : listeners,
      })}
    </li>
  );
}

/**
 * Accessible, strict-CSP drag-and-drop vertical sortable list built on `@dnd-kit/core` +
 * `@dnd-kit/sortable` with CSSOM-only transform properties, Tatsutagawa recessed origin sockets,
 * elevated DragOverlay slip, and reduced-motion drop-line indicators.
 */
export function SortableList<T>({
  items,
  getItemId,
  onReorder,
  renderItem,
  renderOverlay,
  disabled = false,
  ariaLabel,
  className,
  itemClassName,
  announcements,
}: SortableListProps<T>) {
  const [activeId, setActiveId] = useState<UniqueIdentifier | null>(null);

  const sensors = useSensors(
    useSensor(PointerSensor, {
      activationConstraint: { distance: 6 },
    }),
    useSensor(TouchSensor, {
      activationConstraint: { delay: 180, tolerance: 6 },
    }),
    useSensor(KeyboardSensor, {
      coordinateGetter: sortableKeyboardCoordinates,
    }),
  );

  const itemIds = useMemo(() => items.map(getItemId), [getItemId, items]);

  const activeIndex = activeId !== null ? itemIds.indexOf(activeId) : -1;
  const activeItem = activeIndex >= 0 ? items[activeIndex] : undefined;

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
    const oldIndex = itemIds.indexOf(active.id);
    const newIndex = itemIds.indexOf(over.id);
    if (oldIndex !== -1 && newIndex !== -1 && oldIndex !== newIndex) {
      onReorder(active.id, over.id, oldIndex, newIndex);
    }
  };

  const listClasses = className ? `sortable-list ${className}` : "sortable-list";

  return (
    <DndContext
      sensors={sensors}
      collisionDetection={closestCenter}
      accessibility={announcements ? { announcements } : undefined}
      onDragStart={handleDragStart}
      onDragCancel={handleDragCancel}
      onDragEnd={handleDragEnd}
    >
      <SortableContext items={itemIds} strategy={verticalListSortingStrategy}>
        <ul className={listClasses} aria-label={ariaLabel}>
          {items.map((item, index) => {
            const id = itemIds[index];
            if (id === undefined) {
              return null;
            }
            return (
              <SortableRow
                key={id}
                id={id}
                item={item}
                index={index}
                disabled={disabled}
                itemClassName={itemClassName}
                renderItem={renderItem}
              />
            );
          })}
        </ul>
      </SortableContext>

      <DragOverlay className="sortable-list-overlay">
        {activeItem !== undefined
          ? renderOverlay
            ? renderOverlay(activeItem)
            : renderItem(activeItem, {
                index: activeIndex,
                isDragging: false,
                isOver: false,
                dragHandleRef: NOOP_REF,
                dragHandleAttributes: OVERLAY_HANDLE_ATTRIBUTES,
                dragHandleListeners: undefined,
              })
          : null}
      </DragOverlay>
    </DndContext>
  );
}
