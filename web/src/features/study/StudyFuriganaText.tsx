import type { StudyFuriganaSegmentDTO } from "@momiji/core/api";

export type HeadwordLengthBucket = "short" | "medium" | "long";

export function getHeadwordLengthBucket(text: string): HeadwordLengthBucket {
  const len = Array.from(text.trim()).length;
  if (len <= 2) {
    return "short";
  }
  if (len <= 4) {
    return "medium";
  }
  return "long";
}

export interface StudyFuriganaTextProps {
  segments: readonly StudyFuriganaSegmentDTO[];
  displayForm: string;
  revealed: boolean;
  lang?: string;
  className?: string;
}

/**
 * Renders a vocabulary headword with optional furigana `<ruby>` annotations.
 * Never places `<rt>` readings into the DOM while `revealed` is `false`.
 */
export function StudyFuriganaText({
  segments,
  displayForm,
  revealed,
  lang = "ja",
  className,
}: StudyFuriganaTextProps) {
  const classes = className ? `study-vocab-headword ${className}` : "study-vocab-headword";
  const lengthBucket = getHeadwordLengthBucket(displayForm);

  if (!revealed || segments.length === 0 || !segments.some((seg) => Boolean(seg.ruby))) {
    return (
      <span className={classes} data-len={lengthBucket} lang={lang}>
        {displayForm}
      </span>
    );
  }

  return (
    <span className={classes} data-len={lengthBucket} lang={lang}>
      {segments.map((seg, index) =>
        seg.ruby ? (
          <ruby key={`${seg.text}-${seg.ruby}-${String(index)}`}>
            {seg.text}
            <rt>{seg.ruby}</rt>
          </ruby>
        ) : (
          <span key={`${seg.text}-${String(index)}`}>{seg.text}</span>
        ),
      )}
    </span>
  );
}
