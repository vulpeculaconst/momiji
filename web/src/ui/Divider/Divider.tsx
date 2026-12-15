import "./Divider.css";

export type DividerVariant = "section" | "inset" | "subtle";
export type DividerSpacing = "none" | "sm" | "md" | "lg";

export interface DividerProps {
  variant?: DividerVariant;
  spacing?: DividerSpacing;
  decorative?: boolean;
  className?: string;
}

/** Tapered sumi-ink horizontal separator replacing straight 1px hairlines. */
export function Divider({
  variant = "section",
  spacing = "md",
  decorative = true,
  className,
}: DividerProps) {
  const classes = ["momiji-divider", className].filter(Boolean).join(" ");
  return (
    <hr
      className={classes}
      data-variant={variant}
      data-spacing={spacing}
      aria-hidden={decorative ? "true" : undefined}
    />
  );
}
