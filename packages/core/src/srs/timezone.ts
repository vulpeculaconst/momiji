import type { SRSSettingsDTO } from "../api/client.js";

export const MAX_TIMEZONE_LENGTH = 64;

const FALLBACK_TIMEZONES: readonly string[] = [
  "UTC",
  "Africa/Cairo",
  "Africa/Johannesburg",
  "America/Chicago",
  "America/Denver",
  "America/Los_Angeles",
  "America/New_York",
  "America/Sao_Paulo",
  "America/Toronto",
  "Asia/Bangkok",
  "Asia/Dubai",
  "Asia/Hong_Kong",
  "Asia/Jakarta",
  "Asia/Kolkata",
  "Asia/Seoul",
  "Asia/Shanghai",
  "Asia/Singapore",
  "Asia/Taipei",
  "Asia/Tokyo",
  "Australia/Melbourne",
  "Australia/Sydney",
  "Europe/Amsterdam",
  "Europe/Berlin",
  "Europe/London",
  "Europe/Madrid",
  "Europe/Paris",
  "Europe/Rome",
  "Europe/Stockholm",
  "Europe/Vienna",
  "Europe/Zurich",
  "Pacific/Auckland",
  "Pacific/Honolulu",
];

/**
 * Validates an explicit trimmed IANA timezone name (matching backend rules in
 * `internal/srs/rollover.go`: non-empty, <= 64 chars, not `"Local"`, recognized by `Intl`).
 */
export function isValidIanaTimezone(tz: string): boolean {
  if (!tz || tz !== tz.trim() || tz.length > MAX_TIMEZONE_LENGTH || tz === "Local") {
    return false;
  }
  try {
    new Intl.DateTimeFormat(undefined, { timeZone: tz });
    return true;
  } catch {
    return false;
  }
}

/** Reads the device's current IANA timezone via `Intl`, or returns `null` if unavailable/invalid. */
export function detectDeviceTimezone(): string | null {
  try {
    const resolved = Intl.DateTimeFormat().resolvedOptions().timeZone;
    if (typeof resolved !== "string") {
      return null;
    }
    const trimmed = resolved.trim();
    return isValidIanaTimezone(trimmed) ? trimmed : null;
  } catch {
    return null;
  }
}

/** Returns sorted unique IANA timezone identifiers supported by the runtime (always includes `UTC`). */
export function getSupportedTimezones(): string[] {
  const unique = new Set<string>(["UTC"]);
  try {
    const intlWithSupported = Intl as typeof Intl & {
      supportedValuesOf?: (key: string) => string[];
    };
    const values = intlWithSupported.supportedValuesOf?.("timeZone");
    if (Array.isArray(values) && values.length > 0) {
      for (const value of values) {
        if (typeof value === "string" && isValidIanaTimezone(value)) {
          unique.add(value);
        }
      }
      return Array.from(unique).sort((a, b) => a.localeCompare(b));
    }
  } catch {
    // Fall through to curated fallback list.
  }
  for (const tz of FALLBACK_TIMEZONES) {
    unique.add(tz);
  }
  return Array.from(unique).sort((a, b) => a.localeCompare(b));
}

/**
 * Returns `true` only on first-time accounts that have never saved SRS settings
 * (`isDefault === true` and `timezone === "UTC"`) when a valid non-UTC device timezone is known.
 */
export function shouldAutoSyncTimezone(
  settings: Pick<SRSSettingsDTO, "isDefault" | "timezone">,
  deviceTimezone: string | null,
): deviceTimezone is string {
  return (
    settings.isDefault === true &&
    settings.timezone === "UTC" &&
    deviceTimezone !== null &&
    deviceTimezone !== "UTC" &&
    isValidIanaTimezone(deviceTimezone)
  );
}

/** Filters IANA timezone identifiers case-insensitively (matching spaces against `_`), prioritizing city/prefix hits. */
export function filterTimezones(
  allTimezones: readonly string[],
  query: string,
  limit = 50,
): string[] {
  const normalized = query.trim().toLowerCase().replace(/\s+/g, " ");
  if (!normalized) {
    return allTimezones.slice(0, limit);
  }
  const normalizedUnderscore = normalized.replace(/ /g, "_");
  const prefixMatches: string[] = [];
  const cityPrefixMatches: string[] = [];
  const otherMatches: string[] = [];

  for (const tz of allTimezones) {
    const lower = tz.toLowerCase();
    const spaced = lower.replace(/_/g, " ");
    const cityPart = lower.split("/").pop() ?? lower;
    const citySpaced = cityPart.replace(/_/g, " ");

    if (lower.startsWith(normalizedUnderscore) || spaced.startsWith(normalized)) {
      prefixMatches.push(tz);
    } else if (cityPart.startsWith(normalizedUnderscore) || citySpaced.startsWith(normalized)) {
      cityPrefixMatches.push(tz);
    } else if (lower.includes(normalizedUnderscore) || spaced.includes(normalized)) {
      otherMatches.push(tz);
    }
  }

  return [...prefixMatches, ...cityPrefixMatches, ...otherMatches].slice(0, limit);
}
