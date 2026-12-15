import "./EmptyState.css";
import type { ReactNode } from "react";
import { FallenLeavesIllustration } from "../FallenLeavesIllustration/FallenLeavesIllustration";

export type EmptyStateDensity = "spacious" | "compact";

export interface EmptyStateProps {
  illustration?: ReactNode | "fallen-leaves";
  title: ReactNode;
  description?: ReactNode;
  action?: ReactNode;
  density?: EmptyStateDensity;
  role?: "status" | "alert";
  "aria-label"?: string;
  className?: string;
}

/**
 * Responsive empty/error editorial state supporting custom SVG art or `"fallen-leaves"`,
 * title, description, and aligned action slot across pages and modals.
 */
export function EmptyState({
  illustration,
  title,
  description,
  action,
  density = "spacious",
  role = "status",
  "aria-label": ariaLabel,
  className,
}: EmptyStateProps) {
  const hasIllustration =
    illustration !== undefined && illustration !== null && illustration !== false;
  const hasDescription = description !== undefined && description !== null && description !== false;
  const hasAction = action !== undefined && action !== null && action !== false;

  const classes = ["momiji-empty-state", className].filter(Boolean).join(" ");

  return (
    <section className={classes} role={role} aria-label={ariaLabel}>
      <div
        className="momiji-empty-inner"
        data-density={density}
        data-has-illustration={hasIllustration ? "true" : undefined}
      >
        <div className="momiji-empty-top">
          {hasIllustration && (
            <div className="momiji-empty-illustration" aria-hidden="true">
              {illustration === "fallen-leaves" ? <FallenLeavesIllustration /> : illustration}
            </div>
          )}
          <div className="momiji-empty-copy">
            <h2>{title}</h2>
            {hasDescription && <p className="momiji-empty-description">{description}</p>}
          </div>
        </div>
        {hasAction && <div className="momiji-empty-actions">{action}</div>}
      </div>
    </section>
  );
}
