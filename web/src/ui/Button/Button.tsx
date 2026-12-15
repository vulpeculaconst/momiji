import "./Button.css";
import type { ComponentPropsWithRef, ReactNode } from "react";
import { Link, type LinkProps } from "react-router";
import { Icon, type IconName } from "../Icon/Icon";

export type ButtonVariant = "primary" | "secondary" | "ghost" | "danger" | "danger-ghost";
export type ButtonSize = "default" | "sm";
export type IconButtonVariant = "secondary" | "ghost" | "danger-ghost";
export type IconButtonSize = "sm" | "md";

export interface ButtonProps extends ComponentPropsWithRef<"button"> {
  variant?: ButtonVariant;
  size?: ButtonSize;
  leadingIcon?: IconName;
  trailingIcon?: IconName;
  children?: ReactNode;
}

export interface ButtonLinkProps extends LinkProps {
  variant?: ButtonVariant;
  size?: ButtonSize;
  leadingIcon?: IconName;
  trailingIcon?: IconName;
  children?: ReactNode;
}

export interface IconButtonProps
  extends Omit<ComponentPropsWithRef<"button">, "aria-label" | "children"> {
  "aria-label": string;
  icon: IconName;
  iconSize?: IconButtonSize;
  variant?: IconButtonVariant;
  pressed?: boolean;
}

function buildButtonClasses(variant: ButtonVariant, size: ButtonSize, className?: string): string {
  return ["btn", `btn-${variant}`, size === "sm" ? "btn-sm" : undefined, className]
    .filter(Boolean)
    .join(" ");
}

/** Tactile squircle button composing global `.btn` and `.btn-${variant}` classes. */
export function Button({
  variant = "secondary",
  size = "default",
  leadingIcon,
  trailingIcon,
  type = "button",
  className,
  children,
  ...props
}: ButtonProps) {
  return (
    <button type={type} className={buildButtonClasses(variant, size, className)} {...props}>
      {leadingIcon && <Icon name={leadingIcon} className="icon-sm" />}
      {children}
      {trailingIcon && <Icon name={trailingIcon} className="icon-sm" />}
    </button>
  );
}

/** React Router `<Link>` styled identically to `<Button>`. */
export function ButtonLink({
  variant = "secondary",
  size = "default",
  leadingIcon,
  trailingIcon,
  className,
  children,
  ...props
}: ButtonLinkProps) {
  return (
    <Link className={buildButtonClasses(variant, size, className)} {...props}>
      {leadingIcon && <Icon name={leadingIcon} className="icon-sm" />}
      {children}
      {trailingIcon && <Icon name={trailingIcon} className="icon-sm" />}
    </Link>
  );
}

/** Square `>= 44x44px` icon-only button requiring an accessible `aria-label`. */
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
