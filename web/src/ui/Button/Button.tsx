import "./Button.css";
import type { ComponentPropsWithRef, ReactNode, Ref } from "react";
import { Link, type LinkProps, type To } from "react-router";
import { Icon, type IconName } from "../Icon/Icon";

export type ButtonVariant =
  "primary" | "secondary" | "ghost" | "danger" | "danger-ghost" | "suggest";
export type ButtonSize = "default" | "sm";
export type IconButtonVariant = "secondary" | "ghost" | "danger-ghost";
export type IconButtonSize = "sm" | "md";

interface ButtonOwnProps {
  variant?: ButtonVariant;
  size?: ButtonSize;
  leadingIcon?: IconName;
  trailingIcon?: IconName;
  children?: ReactNode;
}

type ButtonElementProps = { as?: "button"; href?: never; to?: never } & Omit<
  ComponentPropsWithRef<"button">,
  keyof ButtonOwnProps
>;

type AnchorButtonProps = { as: "a"; href: string; to?: never; type?: never } & Omit<
  ComponentPropsWithRef<"a">,
  keyof ButtonOwnProps | "type"
>;

type RouterLinkButtonProps = {
  as: typeof Link;
  to: To;
  href?: never;
  type?: never;
} & Omit<LinkProps, keyof ButtonOwnProps | "type"> & {
    ref?: Ref<HTMLAnchorElement>;
  };

export type ButtonProps =
  | (ButtonOwnProps & ButtonElementProps)
  | (ButtonOwnProps & AnchorButtonProps)
  | (ButtonOwnProps & RouterLinkButtonProps);

export interface IconButtonProps
  extends Omit<ComponentPropsWithRef<"button">, "aria-label" | "children"> {
  "aria-label": string;
  icon: IconName;
  iconSize?: IconButtonSize;
  variant?: IconButtonVariant;
  pressed?: boolean;
}

function isAnchorButtonProps(props: ButtonProps): props is ButtonOwnProps & AnchorButtonProps {
  return props.as === "a";
}

function isRouterLinkButtonProps(
  props: ButtonProps,
): props is ButtonOwnProps & RouterLinkButtonProps {
  return props.as === Link;
}

function buildButtonClasses(variant: ButtonVariant, size: ButtonSize, className?: string): string {
  return ["btn", `btn-${variant}`, size === "sm" ? "btn-sm" : undefined, className]
    .filter(Boolean)
    .join(" ");
}

/**
 * Tactile squircle button composing global `.btn` and `.btn-${variant}` classes.
 * Supports `"button"` (default), `"a"` (external/native anchor), and React Router `Link`.
 *
 * @example
 * ```tsx
 * <Button variant="primary" onClick={save}>Save</Button>
 * <Button as={Link} to="/lexicon" variant="ghost">Browse</Button>
 * <Button as="a" href="https://example.com" target="_blank" rel="noreferrer">Docs</Button>
 * ```
 */
export function Button(props: ButtonProps) {
  const {
    variant = "secondary",
    size = "default",
    leadingIcon,
    trailingIcon,
    className,
    children,
  } = props;
  const classes = buildButtonClasses(variant, size, className);
  const content = (
    <>
      {leadingIcon && <Icon name={leadingIcon} className="icon-sm" />}
      {children}
      {trailingIcon && <Icon name={trailingIcon} className="icon-sm" />}
    </>
  );

  if (isAnchorButtonProps(props)) {
    const {
      as: _as,
      variant: _variant,
      size: _size,
      leadingIcon: _leadingIcon,
      trailingIcon: _trailingIcon,
      className: _className,
      children: _children,
      to: _to,
      type: _type,
      ...anchorProps
    } = props;
    return (
      <a className={classes} {...anchorProps}>
        {content}
      </a>
    );
  }

  if (isRouterLinkButtonProps(props)) {
    const {
      as: _as,
      variant: _variant,
      size: _size,
      leadingIcon: _leadingIcon,
      trailingIcon: _trailingIcon,
      className: _className,
      children: _children,
      href: _href,
      type: _type,
      ...linkProps
    } = props;
    return (
      <Link className={classes} {...linkProps}>
        {content}
      </Link>
    );
  }

  const {
    as: _as,
    variant: _variant,
    size: _size,
    leadingIcon: _leadingIcon,
    trailingIcon: _trailingIcon,
    className: _className,
    children: _children,
    href: _href,
    to: _to,
    type = "button",
    ...buttonProps
  } = props;
  return (
    <button type={type} className={classes} {...buttonProps}>
      {content}
    </button>
  );
}

/**
 * Square `>= 44x44px` icon-only button requiring an accessible `aria-label`.
 *
 * @example
 * ```tsx
 * <IconButton aria-label="Close dialog" icon="close" variant="ghost" onClick={onClose} />
 * ```
 */
export function IconButton({
  icon,
  iconSize = "sm",
  variant = "secondary",
  pressed,
  type = "button",
  className,
  "aria-pressed": ariaPressed,
  ...props
}: IconButtonProps) {
  const classes = ["btn", `btn-${variant}`, "btn-icon", className].filter(Boolean).join(" ");
  return (
    <button type={type} className={classes} aria-pressed={pressed ?? ariaPressed} {...props}>
      <Icon name={icon} className={iconSize === "md" ? "icon-md" : "icon-sm"} />
    </button>
  );
}
