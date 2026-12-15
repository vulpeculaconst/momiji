import "./Popover.css";
import {
  type ButtonHTMLAttributes,
  createContext,
  type ReactNode,
  type ToggleEvent as ReactToggleEvent,
  type Ref,
  type RefObject,
  useContext,
  useRef,
} from "react";
import { Icon, type IconName } from "../Icon/Icon";
import { type PopoverAlign, type PopoverPlacement, useAnchorPopover } from "./useAnchorPopover";

export type { PopoverAlign, PopoverPlacement };

export interface PopoverProps {
  align?: PopoverAlign;
  placement?: PopoverPlacement;
  className?: string;
  open?: boolean;
  onOpenChange?: (open: boolean) => void;
  children: ReactNode;
}

export type PopoverTriggerProps = Omit<ButtonHTMLAttributes<HTMLButtonElement>, "type">;

export interface PopoverContentProps {
  ariaLabel?: string;
  ariaLabelledBy?: string;
  className?: string;
  children: ReactNode | ((controls: { close: () => void }) => ReactNode);
}

export type PopoverCloseProps = Omit<ButtonHTMLAttributes<HTMLButtonElement>, "type">;

export type PopoverMenuItemVariant = "default" | "danger";

export interface PopoverMenuItemProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  ref?: Ref<HTMLButtonElement>;
  variant?: PopoverMenuItemVariant;
  icon?: IconName;
  closeOnClick?: boolean;
}

export interface PopoverDividerProps {
  className?: string;
}

interface PopoverContextValue {
  align: PopoverAlign;
  placement: PopoverPlacement;
  resolvedPlacement: PopoverPlacement;
  useNativePopover: boolean;
  isOpen: boolean;
  triggerId: string;
  panelId: string;
  triggerRef: RefObject<HTMLButtonElement | null>;
  panelRef: RefObject<HTMLElement | null>;
  toggle: () => void;
  close: () => void;
  handleToggle: (event: ReactToggleEvent<HTMLElement>) => void;
}

const PopoverContext = createContext<PopoverContextValue | null>(null);
const PopoverCloseContext = createContext<(() => void) | null>(null);

function usePopoverContext(componentName: string): PopoverContextValue {
  const ctx = useContext(PopoverContext);
  if (!ctx) {
    throw new Error(`${componentName} must be used within Popover`);
  }
  return ctx;
}

/** Returns a callback that closes the nearest enclosing `<Popover>`. */
export function usePopoverClose(): () => void {
  const close = useContext(PopoverCloseContext);
  if (!close) {
    throw new Error("usePopoverClose must be used within Popover");
  }
  return close;
}

/**
 * Accessible disclosure popover primitive using native Top Layer + CSS Anchor Positioning
 * when supported, CSSOM coordinates when Top Layer lacks anchor positioning, and a
 * wrapper-positioned fallback for legacy browsers and test environments.
 */
function PopoverRoot({
  align = "start",
  placement = "bottom",
  className,
  open,
  onOpenChange,
  children,
}: PopoverProps) {
  const triggerRef = useRef<HTMLButtonElement | null>(null);
  const panelRef = useRef<HTMLElement | null>(null);

  const {
    useNativePopover,
    isOpen,
    resolvedPlacement,
    triggerId,
    panelId,
    close,
    toggle,
    handleToggle,
  } = useAnchorPopover({
    align,
    placement,
    open,
    onOpenChange,
    triggerRef,
    panelRef,
  });

  const wrapClasses = className ? `momiji-popover-wrap ${className}` : "momiji-popover-wrap";

  return (
    <PopoverCloseContext.Provider value={close}>
      <PopoverContext.Provider
        value={{
          align,
          placement,
          resolvedPlacement,
          useNativePopover,
          isOpen,
          triggerId,
          panelId,
          triggerRef,
          panelRef,
          toggle,
          close,
          handleToggle,
        }}
      >
        <div className={wrapClasses}>{children}</div>
      </PopoverContext.Provider>
    </PopoverCloseContext.Provider>
  );
}

/** Native button trigger wired automatically to `Popover.Content`. */
function PopoverTrigger({ onClick, children, ...props }: PopoverTriggerProps) {
  const ctx = usePopoverContext("Popover.Trigger");
  return (
    <button
      type="button"
      {...props}
      id={ctx.triggerId}
      ref={ctx.triggerRef}
      aria-expanded={ctx.isOpen}
      aria-controls={ctx.panelId}
      popoverTarget={ctx.useNativePopover ? ctx.panelId : undefined}
      onClick={(event) => {
        onClick?.(event);
        if (!event.defaultPrevented && !ctx.useNativePopover) {
          ctx.toggle();
        }
      }}
    >
      {children}
    </button>
  );
}

/** Top-layer disclosure panel anchored to `Popover.Trigger`. */
function PopoverContent({ ariaLabel, ariaLabelledBy, className, children }: PopoverContentProps) {
  const ctx = usePopoverContext("Popover.Content");
  const panelClasses = className ? `momiji-popover-panel ${className}` : "momiji-popover-panel";
  const content = typeof children === "function" ? children({ close: ctx.close }) : children;

  return (
    <section
      id={ctx.panelId}
      ref={ctx.panelRef}
      className={panelClasses}
      aria-label={ariaLabel}
      aria-labelledby={ariaLabelledBy}
      popover={ctx.useNativePopover ? "auto" : undefined}
      data-align={ctx.align}
      data-placement={ctx.placement}
      data-resolved-placement={ctx.resolvedPlacement}
      data-open={!ctx.useNativePopover && ctx.isOpen ? "true" : undefined}
      hidden={!ctx.useNativePopover && !ctx.isOpen ? true : undefined}
      onToggle={ctx.useNativePopover ? ctx.handleToggle : undefined}
    >
      {content}
    </section>
  );
}

/** Native button that closes the nearest enclosing `<Popover>`. */
function PopoverClose({ onClick, children, ...props }: PopoverCloseProps) {
  const close = usePopoverClose();
  return (
    <button
      type="button"
      {...props}
      onClick={(event) => {
        onClick?.(event);
        if (!event.defaultPrevented) {
          close();
        }
      }}
    >
      {children}
    </button>
  );
}

/** Accessible action item inside `Popover.Content` that optionally closes the popover on click. */
function PopoverMenuItem({
  variant = "default",
  icon,
  closeOnClick = true,
  type = "button",
  className,
  onClick,
  children,
  ref,
  ...props
}: PopoverMenuItemProps) {
  const close = usePopoverClose();
  const itemClasses = className ? `momiji-popover-item ${className}` : "momiji-popover-item";
  return (
    <button
      ref={ref}
      type={type}
      className={itemClasses}
      data-variant={variant === "danger" ? "danger" : undefined}
      onClick={(event) => {
        onClick?.(event);
        if (closeOnClick && !event.defaultPrevented) {
          close();
        }
      }}
      {...props}
    >
      {icon && <Icon name={icon} className="icon-sm" />}
      {children}
    </button>
  );
}

/** Tapered sumi ink separator for grouping items inside `Popover.Content`. */
function PopoverDivider({ className }: PopoverDividerProps) {
  const dividerClasses = className
    ? `momiji-popover-divider ${className}`
    : "momiji-popover-divider";
  // biome-ignore lint/a11y/noAriaHiddenOnFocusable: <hr> is a non-focusable decorative separator
  return <hr className={dividerClasses} aria-hidden="true" />;
}

export const Popover = Object.assign(PopoverRoot, {
  Trigger: PopoverTrigger,
  Content: PopoverContent,
  Close: PopoverClose,
  MenuItem: PopoverMenuItem,
  Divider: PopoverDivider,
});
