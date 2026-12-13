import { isSupportedLocale, type LocaleCode } from "@momiji/core/i18n";
import { useCallback } from "react";
import { useTranslation } from "react-i18next";

export type FormattedTimeMode = "absolute" | "relative" | "auto";

export interface FormattedTimeProps {
  value: string;
  mode?: FormattedTimeMode;
  dateStyle?: Intl.DateTimeFormatOptions["dateStyle"];
  timeStyle?: Intl.DateTimeFormatOptions["timeStyle"];
  nowMs?: number;
  className?: string;
}

const RELATIVE_UNITS: ReadonlyArray<{
  unit: Intl.RelativeTimeFormatUnit;
  ms: number;
  maxAbs: number;
}> = [
  { unit: "second", ms: 1000, maxAbs: 60 },
  { unit: "minute", ms: 60_000, maxAbs: 60 },
  { unit: "hour", ms: 3_600_000, maxAbs: 24 },
  { unit: "day", ms: 86_400_000, maxAbs: 30 },
  { unit: "month", ms: 2_592_000_000, maxAbs: 12 },
  { unit: "year", ms: 31_536_000_000, maxAbs: Number.POSITIVE_INFINITY },
];

const AUTO_RELATIVE_WINDOW_MS = 7 * 86_400_000;

/** Formats an ISO timestamp using `Intl.DateTimeFormat` for the given locale. */
export function formatAbsoluteTime(
  iso: string,
  locale: LocaleCode,
  options: Intl.DateTimeFormatOptions = { dateStyle: "medium", timeStyle: "short" },
): string {
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) {
    return iso;
  }
  return new Intl.DateTimeFormat(locale, options).format(date);
}

/** Formats an ISO timestamp as a locale-aware relative duration via `Intl.RelativeTimeFormat`. */
export function formatRelativeTime(
  iso: string,
  locale: LocaleCode,
  nowMs: number = Date.now(),
): string {
  const timestamp = Date.parse(iso);
  if (Number.isNaN(timestamp)) {
    return iso;
  }
  const diffMs = timestamp - nowMs;
  const absMs = Math.abs(diffMs);

  const rtf = new Intl.RelativeTimeFormat(locale, { numeric: "auto" });
  for (const entry of RELATIVE_UNITS) {
    const value = Math.round(diffMs / entry.ms);
    if (Math.abs(value) < entry.maxAbs || entry.unit === "year") {
      if (entry.unit === "second" && absMs < 45_000) {
        return rtf.format(0, "second");
      }
      return rtf.format(value, entry.unit);
    }
  }
  return formatAbsoluteTime(iso, locale);
}

/** Returns a memoized locale-aware date/time formatter bound to the active i18next locale. */
export function useLocaleDateFormatter(
  options?: Intl.DateTimeFormatOptions,
): (iso: string) => string {
  const { i18n } = useTranslation();
  const locale: LocaleCode = isSupportedLocale(i18n.resolvedLanguage)
    ? i18n.resolvedLanguage
    : "en";

  const dateStyle = options?.dateStyle ?? "medium";
  const timeStyle = options?.timeStyle ?? "short";

  return useCallback(
    (iso: string) => formatAbsoluteTime(iso, locale, { dateStyle, timeStyle }),
    [dateStyle, locale, timeStyle],
  );
}

/** Locale-aware `<time>` element supporting absolute, relative, and hybrid auto formatting. */
export function FormattedTime({
  value,
  mode = "absolute",
  dateStyle = "medium",
  timeStyle = "short",
  nowMs,
  className,
}: FormattedTimeProps) {
  const { i18n } = useTranslation();
  const locale: LocaleCode = isSupportedLocale(i18n.resolvedLanguage)
    ? i18n.resolvedLanguage
    : "en";

  const absoluteLabel = formatAbsoluteTime(value, locale, { dateStyle, timeStyle });
  const parsedMs = Date.parse(value);
  const referenceNow = nowMs ?? Date.now();
  const useRelative =
    mode === "relative" ||
    (mode === "auto" &&
      !Number.isNaN(parsedMs) &&
      Math.abs(parsedMs - referenceNow) <= AUTO_RELATIVE_WINDOW_MS);

  const text = useRelative ? formatRelativeTime(value, locale, referenceNow) : absoluteLabel;
  const title = useRelative && absoluteLabel !== text ? absoluteLabel : undefined;

  return (
    <time dateTime={value} title={title} className={className}>
      {text}
    </time>
  );
}
