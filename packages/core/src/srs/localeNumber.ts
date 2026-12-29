/** Formats a number using the active UI locale via `Intl.NumberFormat`. */
export function formatLocaleNumber(
  value: number,
  locale = "en",
  options?: Intl.NumberFormatOptions,
): string {
  return new Intl.NumberFormat(locale, options).format(value);
}

/**
 * Parses a non-negative user-entered decimal string accepting either `.` or `,`
 * as a single decimal separator (e.g. `"2.5"`, `"2,5"`, `"0"`). Returns `null`
 * for empty, negative, grouped/ambiguous, or non-numeric input.
 */
export function parseLocaleDecimal(raw: string): number | null {
  const trimmed = raw.trim();
  if (!/^\d+(?:[.,]\d+)?$/.test(trimmed)) {
    return null;
  }
  const parsed = Number(trimmed.replace(",", "."));
  return Number.isFinite(parsed) ? parsed : null;
}

/** Converts an FSRS desired-retention ratio (e.g. `0.9`) to an integer percentage (`90`). */
export function retentionRatioToPercent(ratio: number): number {
  return Math.round(ratio * 100);
}

/** Converts an integer retention percentage (e.g. `85`) to an FSRS ratio (`0.85`) without float drift. */
export function retentionPercentToRatio(percent: number): number {
  return Math.round(percent) / 100;
}
