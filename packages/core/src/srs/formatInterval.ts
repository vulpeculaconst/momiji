const SECONDS_PER_MINUTE = 60;
const SECONDS_PER_HOUR = 3600;
const SECONDS_PER_DAY = 86_400;
const SECONDS_PER_MONTH = 30 * SECONDS_PER_DAY;
const SECONDS_PER_YEAR = 365 * SECONDS_PER_DAY;

export type IntervalUnit = "less_than_minute" | "minute" | "hour" | "day" | "month" | "year";

export interface DescribedInterval {
  readonly unit: IntervalUnit;
  readonly value: number;
}

/** Breaks an FSRS-6 interval in seconds into a rounded unit/value pair for localization. */
export function describeInterval(intervalSeconds: number): DescribedInterval {
  if (!Number.isFinite(intervalSeconds) || intervalSeconds < SECONDS_PER_MINUTE) {
    return { unit: "less_than_minute", value: 1 };
  }
  if (intervalSeconds < SECONDS_PER_HOUR) {
    return { unit: "minute", value: Math.max(1, Math.round(intervalSeconds / SECONDS_PER_MINUTE)) };
  }
  if (intervalSeconds < SECONDS_PER_DAY) {
    const hours = Math.round(intervalSeconds / SECONDS_PER_HOUR);
    if (hours >= 24) {
      return { unit: "day", value: 1 };
    }
    return { unit: "hour", value: Math.max(1, hours) };
  }
  if (intervalSeconds < SECONDS_PER_MONTH) {
    const days = Math.round(intervalSeconds / SECONDS_PER_DAY);
    if (days >= 30) {
      return { unit: "month", value: 1 };
    }
    return { unit: "day", value: Math.max(1, days) };
  }
  if (intervalSeconds < SECONDS_PER_YEAR) {
    const months = Math.round(intervalSeconds / SECONDS_PER_MONTH);
    if (months >= 12) {
      return { unit: "year", value: 1 };
    }
    return { unit: "month", value: Math.max(1, months) };
  }
  const rawYears = intervalSeconds / SECONDS_PER_YEAR;
  const years = rawYears < 10 ? Math.round(rawYears * 10) / 10 : Math.round(rawYears);
  return { unit: "year", value: Math.max(1, years) };
}

/** Formats an FSRS-6 interval in seconds as a compact tabular label (e.g. `15m`, `4d`, `2mo`, `1.5y`). */
export function formatCompactInterval(intervalSeconds: number): string {
  const { unit, value } = describeInterval(intervalSeconds);
  switch (unit) {
    case "less_than_minute":
      return "<1m";
    case "minute":
      return `${value}m`;
    case "hour":
      return `${value}h`;
    case "day":
      return `${value}d`;
    case "month":
      return `${value}mo`;
    case "year":
      return `${value}y`;
  }
}
