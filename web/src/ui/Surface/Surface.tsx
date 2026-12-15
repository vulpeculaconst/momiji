import "./Surface.css";
import type { HTMLAttributes, ReactNode } from "react";

export type SurfaceElement = "div" | "section" | "article" | "aside" | "li";
export type SurfaceVariant = "well" | "carved" | "interactive";
export type SurfaceTone = "default" | "recessed";
export type SurfacePadding = "none" | "sm" | "md" | "lg";
export type SurfaceRadius = "squircle" | "squircle-sm";

export interface SurfaceProps extends HTMLAttributes<HTMLElement> {
  as?: SurfaceElement;
  variant?: SurfaceVariant;
  tone?: SurfaceTone;
  padding?: SurfacePadding;
  radius?: SurfaceRadius;
  children?: ReactNode;
}

/**
 * 3-tier Tatsutagawa Folio surface container: borderless tonal `well`,
 * flat `carved` woodblock focal frame, or detented `interactive` card/tile.
 */
export function Surface({
  as: Component = "div",
  variant = "well",
  tone = "default",
  padding = "md",
  radius = "squircle",
  className,
  children,
  ...props
}: SurfaceProps) {
  const classes = ["momiji-surface", className].filter(Boolean).join(" ");
  return (
    <Component
      className={classes}
      data-variant={variant}
      data-tone={tone}
      data-padding={padding}
      data-radius={radius}
      {...props}
    >
      {children}
    </Component>
  );
}
