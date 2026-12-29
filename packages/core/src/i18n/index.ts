import i18next, { type i18n, type Module } from "i18next";
import deAuth from "./locales/de/auth.json" with { type: "json" };
import deBookmarks from "./locales/de/bookmarks.json" with { type: "json" };
import deCollections from "./locales/de/collections.json" with { type: "json" };
import deCommon from "./locales/de/common.json" with { type: "json" };
import deGuides from "./locales/de/guides.json" with { type: "json" };
import deLexicon from "./locales/de/lexicon.json" with { type: "json" };
import deOverlays from "./locales/de/overlays.json" with { type: "json" };
import deSrs from "./locales/de/srs.json" with { type: "json" };
import deStudy from "./locales/de/study.json" with { type: "json" };
import enAuth from "./locales/en/auth.json" with { type: "json" };
import enBookmarks from "./locales/en/bookmarks.json" with { type: "json" };
import enCollections from "./locales/en/collections.json" with { type: "json" };
import enCommon from "./locales/en/common.json" with { type: "json" };
import enGuides from "./locales/en/guides.json" with { type: "json" };
import enLexicon from "./locales/en/lexicon.json" with { type: "json" };
import enOverlays from "./locales/en/overlays.json" with { type: "json" };
import enSrs from "./locales/en/srs.json" with { type: "json" };
import enStudy from "./locales/en/study.json" with { type: "json" };

export * from "./errors.js";

export const DEFAULT_LOCALE = "en" as const;

export const SUPPORTED_LOCALES = [
  { code: "en", nativeName: "English" },
  { code: "de", nativeName: "Deutsch" },
] as const;

export type LocaleCode = (typeof SUPPORTED_LOCALES)[number]["code"];

export const resources = {
  en: {
    auth: enAuth,
    bookmarks: enBookmarks,
    collections: enCollections,
    common: enCommon,
    guides: enGuides,
    lexicon: enLexicon,
    overlays: enOverlays,
    srs: enSrs,
    study: enStudy,
  },
  de: {
    auth: deAuth,
    bookmarks: deBookmarks,
    collections: deCollections,
    common: deCommon,
    guides: deGuides,
    lexicon: deLexicon,
    overlays: deOverlays,
    srs: deSrs,
    study: deStudy,
  },
} as const;

const SUPPORTED_LOCALE_CODES: ReadonlySet<string> = new Set(
  SUPPORTED_LOCALES.map((entry) => entry.code),
);

export function isSupportedLocale(value: string | null | undefined): value is LocaleCode {
  return typeof value === "string" && SUPPORTED_LOCALE_CODES.has(value);
}

/**
 * Formats a locale code into a human-readable display name localized for `uiLocale`,
 * falling back to `SUPPORTED_LOCALES` native names and finally uppercase tags for arbitrary locales.
 */
export function formatLocaleDisplayName(code: string, uiLocale: string = DEFAULT_LOCALE): string {
  const normalized = code.trim().toLowerCase();
  if (!normalized) {
    return "";
  }
  try {
    if (typeof Intl !== "undefined" && typeof Intl.DisplayNames === "function") {
      const displayNames = new Intl.DisplayNames([uiLocale], { type: "language" });
      const resolved = displayNames.of(normalized);
      if (resolved && resolved.toLowerCase() !== normalized) {
        return resolved;
      }
    }
  } catch {
    // Fall back to static registry / uppercase code when Intl.DisplayNames rejects a tag.
  }
  const known = SUPPORTED_LOCALES.find((entry) => entry.code === normalized);
  return known ? known.nativeName : normalized.toUpperCase();
}

export function resolveLocale(candidates: readonly (string | null | undefined)[]): LocaleCode {
  for (const raw of candidates) {
    if (!raw) {
      continue;
    }
    const normalized = raw.trim().toLowerCase();
    if (isSupportedLocale(normalized)) {
      return normalized;
    }
    const base = normalized.split(/[-_]/)[0];
    if (isSupportedLocale(base)) {
      return base;
    }
  }
  return DEFAULT_LOCALE;
}

export interface CreateI18nOptions {
  lng?: LocaleCode;
  plugins?: readonly Module[];
}

export async function createI18nInstance(options: CreateI18nOptions = {}): Promise<i18n> {
  const instance = i18next.createInstance();
  for (const plugin of options.plugins ?? []) {
    instance.use(plugin);
  }
  await instance.init({
    resources,
    lng: options.lng ?? DEFAULT_LOCALE,
    fallbackLng: DEFAULT_LOCALE,
    supportedLngs: SUPPORTED_LOCALES.map((l) => l.code),
    defaultNS: "common",
    ns: [
      "auth",
      "bookmarks",
      "collections",
      "common",
      "guides",
      "lexicon",
      "overlays",
      "srs",
      "study",
    ],
    interpolation: {
      escapeValue: false,
    },
  });
  return instance;
}
