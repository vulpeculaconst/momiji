import "./srs.css";
import { useTranslation } from "react-i18next";

export interface CoverageBarProps {
  known: number;
  learning: number;
  newCount: number;
  suspended?: number;
  total?: number;
  className?: string;
}

/**
 * CSP-safe segmented coverage bar rendered with SVG `<rect>` geometry
 * (zero inline `style` attributes) showing known, learning, suspended, and new shares.
 */
export function CoverageBar({
  known,
  learning,
  newCount,
  suspended = 0,
  total,
  className,
}: CoverageBarProps) {
  const { t } = useTranslation("srs");
  const safeKnown = Math.max(0, known);
  const safeLearning = Math.max(0, learning);
  const safeSuspended = Math.max(0, suspended);
  const safeNew = Math.max(0, newCount);
  const denominator = total ?? safeKnown + safeLearning + safeSuspended + safeNew;

  const knownWidth = denominator > 0 ? (safeKnown / denominator) * 100 : 0;
  const learningWidth = denominator > 0 ? (safeLearning / denominator) * 100 : 0;
  const suspendedWidth = denominator > 0 ? (safeSuspended / denominator) * 100 : 0;

  const classes = className ? `srs-cov-track ${className}` : "srs-cov-track";

  return (
    <div
      className={classes}
      role="img"
      aria-label={t("home.coverage_aria", {
        known: safeKnown,
        learning: safeLearning,
        new: safeNew,
      })}
    >
      <svg
        className="srs-cov-svg"
        viewBox="0 0 100 6"
        preserveAspectRatio="none"
        aria-hidden="true"
        focusable="false"
      >
        {knownWidth > 0 && (
          <rect className="srs-cov-seg-known" x={0} y={0} width={knownWidth} height={6} />
        )}
        {learningWidth > 0 && (
          <rect
            className="srs-cov-seg-learning"
            x={knownWidth}
            y={0}
            width={learningWidth}
            height={6}
          />
        )}
        {suspendedWidth > 0 && (
          <rect
            className="srs-cov-seg-suspended"
            x={knownWidth + learningWidth}
            y={0}
            width={suspendedWidth}
            height={6}
          />
        )}
      </svg>
    </div>
  );
}
