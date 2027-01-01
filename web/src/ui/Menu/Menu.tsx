import "./Menu.css";
import { isImeComposingEvent } from "@momiji/core/shortcuts";
import {
  type ComponentPropsWithRef,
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
import { Link, type LinkProps, type To } from "react-router";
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

interface MenuItemOwnProps {
  variant?: MenuItemVariant;
  icon?: IconName;
  closeOnClick?: boolean;
  children?: ReactNode;
}

type MenuItemButtonProps = { as?: "button"; href?: never; to?: never } & Omit<
  ComponentPropsWithRef<"button">,
  keyof MenuItemOwnProps
>;

type MenuItemAnchorProps = { as: "a"; href: string; to?: never; type?: never } & Omit<
  ComponentPropsWithRef<"a">,
  keyof MenuItemOwnProps | "type" | "role"
> & {
    role?: "menuitem";
  };

type MenuItemRouterLinkProps = {
  as: typeof Link;
  to: To;
  href?: never;
  type?: never;
} & Omit<LinkProps, keyof MenuItemOwnProps | "type" | "role"> & {
    ref?: Ref<HTMLAnchorElement>;
    role?: "menuitem";
  };

export type MenuItemProps =
  | (MenuItemOwnProps & MenuItemButtonProps)
  | (MenuItemOwnProps & MenuItemAnchorProps)
  | (MenuItemOwnProps & MenuItemRouterLinkProps);

function isAnchorMenuItemProps(
  props: MenuItemProps,
): props is MenuItemOwnProps & MenuItemAnchorProps {
  return props.as === "a";
}

function isRouterLinkMenuItemProps(
  props: MenuItemProps,
): props is MenuItemOwnProps & MenuItemRouterLinkProps {
  return props.as === Link;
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
    const menu = menuRef.current;
    if (!isOpen || !menu) {
      return;
    }
    if (!menu) {
      return;
    }
    const sync = () => {
      const items = getEnabledMenuItems(menu);
      const active =
        items.find((item) => item === document.activeElement) ??
        items.find((item) => item.tabIndex === 0) ??
        items[0];
      syncMenuRovingTabIndex(items, active);
    };
    sync();
    if (typeof MutationObserver === "undefined") {
      return;
    }
    const observer = new MutationObserver(sync);
    observer.observe(menu, {
      childList: true,
      subtree: true,
      attributes: true,
      attributeFilter: ["disabled", "aria-disabled"],
    });
    return () => {
      observer.disconnect();
    };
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

function isAriaDisabledValue(value: unknown): boolean {
  return value === true || value === "true";
}

function handleLinkMenuItemKeyDown<T extends HTMLAnchorElement>(
  event: ReactKeyboardEvent<T>,
  ariaDisabled: boolean,
  onKeyDown?: (event: ReactKeyboardEvent<T>) => void,
) {
  onKeyDown?.(event);
  if (event.defaultPrevented || isImeComposingEvent(event.nativeEvent) || event.key !== " ") {
    return;
  }
  event.preventDefault();
  if (!ariaDisabled) {
    event.currentTarget.click();
  }
}

/**
 * Accessible `role="menuitem"` action item supporting `"button"` (default), `"a"`, and
 * React Router `Link`. Closes the enclosing menu on click by default.
 */
function MenuItem(props: MenuItemProps) {
  const {
    variant = "default",
    icon,
    closeOnClick = true,
    role = "menuitem",
    className,
    children,
  } = props;
  const close = usePopoverClose();
  const itemClasses = className ? `momiji-menu-item ${className}` : "momiji-menu-item";
  const dataVariant = variant === "danger" ? "danger" : undefined;
  const ariaDisabled = isAriaDisabledValue(props["aria-disabled"]);
  const content = (
    <>
      {icon && <Icon name={icon} className="icon-sm" />}
      {children}
    </>
  );

  if (isAnchorMenuItemProps(props)) {
    const {
      as: _as,
      variant: _variant,
      icon: _icon,
      closeOnClick: _closeOnClick,
      role: _role,
      className: _className,
      children: _children,
      to: _to,
      type: _type,
      onClick,
      onKeyDown,
      ...anchorProps
    } = props;
    return (
      <a
        {...anchorProps}
        role="menuitem"
        className={itemClasses}
        data-variant={dataVariant}
        onKeyDown={(event) => handleLinkMenuItemKeyDown(event, ariaDisabled, onKeyDown)}
        // biome-ignore lint/a11y/useValidAnchor: genuine navigation anchor that closes the enclosing menu on click
        onClick={(event) => {
          if (ariaDisabled) {
            event.preventDefault();
            return;
          }
          onClick?.(event);
          if (closeOnClick && !event.defaultPrevented) {
            close();
          }
        }}
      >
        {content}
      </a>
    );
  }

  if (isRouterLinkMenuItemProps(props)) {
    const {
      as: _as,
      variant: _variant,
      icon: _icon,
      closeOnClick: _closeOnClick,
      role: _role,
      className: _className,
      children: _children,
      href: _href,
      type: _type,
      onClick,
      onKeyDown,
      ...linkProps
    } = props;
    return (
      <Link
        {...linkProps}
        role="menuitem"
        className={itemClasses}
        data-variant={dataVariant}
        onKeyDown={(event) => handleLinkMenuItemKeyDown(event, ariaDisabled, onKeyDown)}
        onClick={(event) => {
          if (ariaDisabled) {
            event.preventDefault();
            return;
          }
          onClick?.(event);
          if (closeOnClick && !event.defaultPrevented) {
            close();
          }
        }}
      >
        {content}
      </Link>
    );
  }

  const {
    as: _as,
    variant: _variant,
    icon: _icon,
    closeOnClick: _closeOnClick,
    role: _role,
    className: _className,
    children: _children,
    href: _href,
    to: _to,
    type = "button",
    onClick,
    ...buttonProps
  } = props;
  return (
    <button
      {...buttonProps}
      type={type}
      role={role}
      className={itemClasses}
      data-variant={dataVariant}
      onClick={(event) => {
        if (ariaDisabled) {
          event.preventDefault();
          return;
        }
        onClick?.(event);
        if (closeOnClick && !event.defaultPrevented) {
          close();
        }
      }}
    >
      {content}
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
