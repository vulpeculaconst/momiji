import "./LexiconMonograph.css";
import "./StrokeOrderDiagram.css";
import { parseSvgPathStartPoint } from "@momiji/core/lexicon";
import { useId, useMemo } from "react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";

interface StrokeOrderDiagramProps {
  character: string;
  strokePaths: readonly string[];
}

export function StrokeOrderDiagram({ character, strokePaths }: StrokeOrderDiagramProps) {
  const { t } = useTranslation("lexicon");
  const headingId = useId();

  const strokes = useMemo(() => {
    const entries: Array<{
      key: string;
      d: string;
      stepNumber: number;
      startPoint: ReturnType<typeof parseSvgPathStartPoint>;
    }> = [];
    for (const rawPath of strokePaths) {
      const d = rawPath.trim();
      if (d.length === 0) {
        continue;
      }
      const stepNumber = entries.length + 1;
      entries.push({
        key: `${String(stepNumber)}:${d}`,
        d,
        stepNumber,
        startPoint: parseSvgPathStartPoint(d),
      });
    }
    return entries;
  }, [strokePaths]);

  if (strokes.length === 0) {
    return null;
  }

  const total = strokes.length;

  return (
    <section className="monograph-section" aria-labelledby={headingId}>
      <div className="stroke-order-head">
        <h2 id={headingId}>{t("kanji_detail.stroke_order_heading")}</h2>
        <Link
          to="/attributions"
          className="stroke-credit-link"
          aria-label={t("kanji_detail.stroke_order_source_aria")}
        >
          {t("kanji_detail.stroke_order_source_label")}
        </Link>
      </div>

      <ol
        className="stroke-order-grid"
        aria-label={t("kanji_detail.stroke_order_list_aria", { character })}
      >
        {strokes.map((stroke) => (
          <li key={stroke.key} className="stroke-step-cell">
            <span className="visually-hidden">
              {t("kanji_detail.stroke_order_step_aria", {
                step: stroke.stepNumber,
                total,
              })}
            </span>
            <svg
              className="stroke-step-svg"
              viewBox="-2 -2 113 113"
              aria-hidden="true"
              focusable="false"
            >
              <line className="stroke-guide-line" x1="54.5" y1="4" x2="54.5" y2="105" />
              <line className="stroke-guide-line" x1="4" y1="54.5" x2="105" y2="54.5" />
              {strokes.slice(0, stroke.stepNumber - 1).map((prior) => (
                <path key={prior.key} className="stroke-path-prior" d={prior.d} />
              ))}
              <path className="stroke-path-current" d={stroke.d} />
              {stroke.startPoint && (
                <circle
                  className="stroke-start-dot"
                  cx={stroke.startPoint.x}
                  cy={stroke.startPoint.y}
                  r="3.4"
                />
              )}
            </svg>
          </li>
        ))}
      </ol>
    </section>
  );
}
