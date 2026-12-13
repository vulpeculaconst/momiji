import i18next, { type i18n, type Module } from "i18next";
import deAuth from "./locales/de/auth.json" with { type: "json" };
import deCommon from "./locales/de/common.json" with { type: "json" };
import deLexicon from "./locales/de/lexicon.json" with { type: "json" };
import enAuth from "./locales/en/auth.json" with { type: "json" };
import enCommon from "./locales/en/common.json" with { type: "json" };
import enLexicon from "./locales/en/lexicon.json" with { type: "json" };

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
    common: enCommon,
    lexicon: enLexicon,
  },
  de: {
    auth: deAuth,
    common: deCommon,
    lexicon: deLexicon,
  },
} as const;

export function isSupportedLocale(value: string | null | undefined): value is LocaleCode {
  return value === "en" || value === "de";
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
    ns: ["auth", "common", "lexicon"],
    interpolation: {
      escapeValue: false,
    },
  });
  return instance;
}
