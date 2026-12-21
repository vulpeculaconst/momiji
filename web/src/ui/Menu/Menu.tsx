import "./Menu.css";
import { isImeComposingEvent } from "@momiji/core/shortcuts";
import {
  type ButtonHTMLAttributes,
  createContext,
  type FocusEvent as ReactFocusEvent,
  type KeyboardEvent as ReactKeyboardEvent,
  type ReactNode,
  type Ref,
  useContext,
  useLayoutEffect,
  useRef,
  useState,
} from "react";
import { Icon, type IconName } from "../Icon/Icon";
import {
  Popover,
  type PopoverAlign,
  type PopoverPlacement,
  type PopoverTriggerProps,
  usePopoverClose,
} from "../Popover/Popover";

export interface MenuProps {
  align?: PopoverAlign;
  placement?: PopoverPlacement;
  className?: string;
  open?: boolean;
  onOpenChange?: (open: boolean) => void;
  children: ReactNode;
}

export type MenuTriggerProps = PopoverTriggerProps;

export interface MenuContentProps {
  ariaLabel?: string;
  ariaLabelledBy?: string;
  className?: string;
  children: ReactNode | ((controls: { close: () => void }) => ReactNode);
}

export type MenuItemVariant = "default" | "danger";

export interface MenuItemProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  ref?: Ref<HTMLButtonElement>;
  variant?: MenuItemVariant;
  icon?: IconName;
  closeOnClick?: boolean;
}

export interface MenuDividerProps {
  className?: string;
}

interface MenuContextValue {
  isOpen: boolean;
}

const MenuContext = createContext<MenuContextValue>({ isOpen: false });

const MENU_ITEM_SELECTOR =
  '[role="menuitem"]:not(:disabled):not([aria-disabled="true"]), [role="menuitemcheckbox"]:not(:disabled):not([aria-disabled="true"]), [role="menuitemradio"]:not(:disabled):not([aria-disabled="true"])';

function getEnabledMenuItems(menu: HTMLElement | null): HTMLElement[] {
  if (!menu) {
    return [];
  }
  return Array.from(menu.querySelectorAll<HTMLElement>(MENU_ITEM_SELECTOR));
}

function syncMenuRovingTabIndex(items: HTMLElement[], activeItem: HTMLElement | undefined) {
  for (const item of items) {
    item.tabIndex = item === activeItem ? 0 : -1;
  }
}

/**
 * Accessible Top-Layer action menu composed on top of `<Popover>` with `role="menu"`,
 * `aria-haspopup="menu"`, and IME-safe roving `ArrowUp`/`ArrowDown`/`Home`/`End` navigation.
 */
function MenuRoot({
  align = "start",
  placement = "bottom",
  className,
  open,
  onOpenChange,
  children,
}: MenuProps) {
  const [uncontrolledOpen, setUncontrolledOpen] = useState(false);
  const isControlled = open !== undefined;
  const isOpen = isControlled ? open : uncontrolledOpen;

  const handleOpenChange = (nextOpen: boolean) => {
    if (!isControlled) {
      setUncontrolledOpen(nextOpen);
    }
    onOpenChange?.(nextOpen);
  };

  return (
    <MenuContext.Provider value={{ isOpen }}>
      <Popover
        align={align}
        placement={placement}
        className={className}
        open={open}
        onOpenChange={handleOpenChange}
      >
        {children}
      </Popover>
    </MenuContext.Provider>
  );
}

/** Trigger button wired with `aria-haspopup="menu"` to `Menu.Content`. */
function MenuTrigger({ "aria-haspopup": ariaHasPopup = "menu", ...props }: MenuTriggerProps) {
  return <Popover.Trigger aria-haspopup={ariaHasPopup} {...props} />;
}

/** Anchored `role="menu"` container supporting roving keyboard navigation across enabled items. */
function MenuContent({ ariaLabel, ariaLabelledBy, className, children }: MenuContentProps) {
  const { isOpen } = useContext(MenuContext);
  const menuRef = useRef<HTMLDivElement | null>(null);

  useLayoutEffect(() => {
    if (!isOpen) {
      return;
    }
    const items = getEnabledMenuItems(menuRef.current);
    const active =
      items.find((item) => item === document.activeElement) ??
      items.find((item) => item.tabIndex === 0) ??
      items[0];
    syncMenuRovingTabIndex(items, active);
  }, [isOpen]);

  const handleKeyDown = (event: ReactKeyboardEvent<HTMLDivElement>) => {
    if (event.defaultPrevented || isImeComposingEvent(event.nativeEvent)) {
      return;
    }
    const items = getEnabledMenuItems(menuRef.current);
    if (items.length === 0) {
      return;
    }
    const currentIndex = items.indexOf(document.activeElement as HTMLElement);
    let nextIndex = -1;
    switch (event.key) {
      case "ArrowDown":
        nextIndex = currentIndex < 0 ? 0 : (currentIndex + 1) % items.length;
        break;
      case "ArrowUp":
        nextIndex =
          currentIndex < 0 ? items.length - 1 : (currentIndex - 1 + items.length) % items.length;
        break;
      case "Home":
        nextIndex = 0;
        break;
      case "End":
        nextIndex = items.length - 1;
        break;
      default:
        return;
    }
    event.preventDefault();
    const target = items[nextIndex];
    syncMenuRovingTabIndex(items, target);
    target?.focus();
  };

  const handleFocusCapture = (event: ReactFocusEvent<HTMLDivElement>) => {
    if (!(event.target instanceof HTMLElement)) {
      return;
    }
    const items = getEnabledMenuItems(menuRef.current);
    if (items.includes(event.target)) {
      syncMenuRovingTabIndex(items, event.target);
    }
  };

  return (
    <Popover.Content className={className ? `momiji-menu-panel ${className}` : "momiji-menu-panel"}>
      {({ close }) => (
        <div
          ref={menuRef}
          role="menu"
          aria-label={ariaLabel}
          aria-labelledby={ariaLabelledBy}
          onKeyDown={handleKeyDown}
          onFocusCapture={handleFocusCapture}
        >
          {typeof children === "function" ? children({ close }) : children}
        </div>
      )}
    </Popover.Content>
  );
}

/** Accessible `role="menuitem"` action item that closes the enclosing menu on click by default. */
function MenuItem({
  variant = "default",
  icon,
  closeOnClick = true,
  type = "button",
  role = "menuitem",
  className,
  onClick,
  children,
  ref,
  ...props
}: MenuItemProps) {
  const close = usePopoverClose();
  const itemClasses = className ? `momiji-menu-item ${className}` : "momiji-menu-item";
  return (
    <button
      ref={ref}
      type={type}
      role={role}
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

/** Semantic `<hr>` separator grouping actions inside `Menu.Content`. */
function MenuDivider({ className }: MenuDividerProps) {
  const dividerClasses = className ? `momiji-menu-divider ${className}` : "momiji-menu-divider";
  return <hr className={dividerClasses} />;
}

export const Menu = Object.assign(MenuRoot, {
  Trigger: MenuTrigger,
  Content: MenuContent,
  Item: MenuItem,
  Divider: MenuDivider,
});
