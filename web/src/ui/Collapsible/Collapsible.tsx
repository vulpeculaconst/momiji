import "./Collapsible.css";
import type { HTMLAttributes, ReactNode, Ref } from "react";
import { useTranslation } from "react-i18next";
import { Button } from "../Button/Button";
import {
  type CollapsibleToggleState,
  type UseCollapsibleOptions,
  useCollapsible,
} from "./useCollapsible";

export type CollapsibleSize = "sm" | "md" | "lg";

const SIZE_FALLBACK_PX: Record<CollapsibleSize, number> = {
  sm: 128,
  md: 176,
  lg: 256,
};

type CollapsibleToggleProps =
  | {
      /** Derives the label inside Momiji's standard ghost toggle button with chevron and ARIA wiring. */
      toggleLabel?: (state: { expanded: boolean }) => ReactNode;
      renderToggle?: never;
    }
  | {
      /** Escape hatch to render a fully custom toggle element (mutually exclusive with `toggleLabel`). */
      renderToggle: (state: CollapsibleToggleState) => ReactNode;
      toggleLabel?: never;
    };

export type CollapsibleProps = Omit<HTMLAttributes<HTMLDivElement>, "children"> &
  Omit<UseCollapsibleOptions, "fallbackCapPx"> &
  CollapsibleToggleProps & {
    /** Semantic cap preset backed by `--collapsible-max-height` (override in CSS for custom stops). */
    size?: CollapsibleSize;
    ref?: Ref<HTMLDivElement>;
    children: ReactNode;
  };

/**
 * Height-clamped collapsible wrapper built on headless `useCollapsible`.
 * Uses a CSS `mask-image` bottom fade (safe for `<ruby>`, nested blocks, light/dark themes, and
 * strict CSP), only shows a toggle when content exceeds the cap plus `hysteresisPx`, and
 * auto-expands when keyboard focus enters a clipped descendant.
 *
 * @example
 * ```tsx
 * <Collapsible resetKey={collection.id}>
 *   <RichTextRenderer doc={descriptionDoc} className="prose" />
 * </Collapsible>
 * ```
 */
export function Collapsible({
  size = "md",
  expanded: controlledExpanded,
  defaultExpanded,
  onExpandedChange,
  resetKey,
  hysteresisPx,
  toggleLabel,
  renderToggle,
  className,
  ref,
  children,
  ...props
}: CollapsibleProps) {
  const { t } = useTranslation("common");
  const collapsible = useCollapsible({
    expanded: controlledExpanded,
    defaultExpanded,
    onExpandedChange,
    resetKey,
    hysteresisPx,
    fallbackCapPx: SIZE_FALLBACK_PX[size],
  });

  const classes = className ? `momiji-collapsible ${className}` : "momiji-collapsible";

  const assignRootRef = (node: HTMLDivElement | null) => {
    collapsible.containerRef.current = node;
    if (typeof ref === "function") {
      return ref(node);
    }
    if (ref) {
      ref.current = node;
    }
  };

  const resolvedLabel = toggleLabel
    ? toggleLabel({ expanded: collapsible.expanded })
    : collapsible.expanded
      ? t("actions.show_less")
      : t("actions.show_more");

  return (
    <div {...props} ref={assignRootRef} className={classes} data-size={size}>
      <div
        ref={collapsible.capProbeRef}
        className="momiji-collapsible-cap-probe"
        aria-hidden="true"
      />
      <div
        id={collapsible.contentId}
        ref={collapsible.contentRef}
        className="momiji-collapsible-content"
        data-overflow={collapsible.isOverflowing ? "true" : undefined}
        data-collapsed={collapsible.isCollapsed ? "true" : undefined}
        onFocusCapture={collapsible.onFocusCapture}
      >
        {children}
      </div>
      {collapsible.isOverflowing &&
        (renderToggle ? (
          renderToggle({
            expanded: collapsible.expanded,
            isOverflowing: collapsible.isOverflowing,
            contentId: collapsible.contentId,
            expand: collapsible.expand,
            collapse: collapsible.collapse,
            toggle: collapsible.toggle,
          })
        ) : (
          <Button
            variant="ghost"
            size="sm"
            trailingIcon="chevron-down"
            className="momiji-collapsible-toggle"
            aria-expanded={collapsible.expanded}
            aria-controls={collapsible.contentId}
            onClick={collapsible.toggle}
          >
            {resolvedLabel}
          </Button>
        ))}
    </div>
  );
}
