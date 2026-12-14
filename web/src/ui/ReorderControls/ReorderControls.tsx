import "./ReorderControls.css";
import type { DraggableAttributes, DraggableSyntheticListeners } from "@dnd-kit/core";
import type { AriaRole, ButtonHTMLAttributes, HTMLAttributes, Ref } from "react";
import { useTranslation } from "react-i18next";
import { Icon } from "../Icon/Icon";

export interface ReorderControlsProps {
  index: number;
  total: number;
  itemLabel: string;
  onMoveUp: () => void;
  onMoveDown: () => void;
  moveUpLabel?: string;
  moveDownLabel?: string;
  disabled?: boolean;
  showDragHandle?: boolean;
  dragHandleLabel?: string;
  dragHandleRef?: Ref<HTMLButtonElement>;
  dragHandleAttributes?: DraggableAttributes | HTMLAttributes<HTMLButtonElement>;
  dragHandleListeners?: DraggableSyntheticListeners;
  dragHandleProps?: ButtonHTMLAttributes<HTMLButtonElement>;
  className?: string;
}

/** Accessible 44×44px top-anchored Up/Down move strip with optional `@dnd-kit` drag grip handle. */
export function ReorderControls({
  index,
  total,
  itemLabel,
  onMoveUp,
  onMoveDown,
  moveUpLabel,
  moveDownLabel,
  disabled = false,
  showDragHandle = false,
  dragHandleLabel,
  dragHandleRef,
  dragHandleAttributes,
  dragHandleListeners,
  dragHandleProps,
  className,
}: ReorderControlsProps) {
  const { t } = useTranslation("collections");
  const canMoveUp = !disabled && index > 0;
  const canMoveDown = !disabled && index < total - 1;

  const baseUpLabel = moveUpLabel ?? t("actions.move_up", "Move up");
  const baseDownLabel = moveDownLabel ?? t("actions.move_down", "Move down");
  const resolvedDragLabel = dragHandleLabel ?? t("actions.reorder_item", { item: itemLabel });

  const {
    className: handleClassName,
    disabled: handleDisabled,
    ...restHandleProps
  } = dragHandleProps ?? {};

  const { role: attrRole, ...restDragAttributes } = (dragHandleAttributes ??
    {}) as HTMLAttributes<HTMLButtonElement> & { role?: string };

  return (
    <div className={className ? `reorder-controls ${className}` : "reorder-controls"}>
      {showDragHandle && (
        <button
          ref={dragHandleRef}
          type="button"
          className={
            handleClassName ? `reorder-drag-handle ${handleClassName}` : "reorder-drag-handle"
          }
          aria-label={resolvedDragLabel}
          disabled={disabled || handleDisabled}
          {...restHandleProps}
          {...restDragAttributes}
          role={attrRole as AriaRole | undefined}
          {...(dragHandleListeners ?? {})}
        >
          <Icon name="grip-vertical" className="icon-sm" />
        </button>
      )}
      <fieldset className="btn-strip reorder-step-group" aria-label={itemLabel}>
        <button
          type="button"
          className="reorder-step-btn"
          aria-label={`${baseUpLabel}: ${itemLabel}`}
          disabled={!canMoveUp}
          onClick={onMoveUp}
        >
          <Icon name="chevron-up" className="icon-sm" />
        </button>
        <button
          type="button"
          className="reorder-step-btn"
          aria-label={`${baseDownLabel}: ${itemLabel}`}
          disabled={!canMoveDown}
          onClick={onMoveDown}
        >
          <Icon name="chevron-down" className="icon-sm" />
        </button>
      </fieldset>
    </div>
  );
}
