import {
  createI18nInstance,
  isSupportedLocale,
  type LocaleCode,
  resolveLocale,
} from "@momiji/core/i18n";
import { initReactI18next } from "react-i18next";

const LOCALE_STORAGE_KEY = "momiji_locale";

export function detectInitialLocale(): LocaleCode {
  try {
    const stored = localStorage.getItem(LOCALE_STORAGE_KEY);
    if (isSupportedLocale(stored)) {
      return stored;
    }
  } catch {
    // Ignore storage restrictions.
  }

  if (typeof navigator !== "undefined") {
    return resolveLocale(navigator.languages ?? [navigator.language]);
  }
  return "en";
}

export function persistLocale(locale: LocaleCode): void {
  try {
    localStorage.setItem(LOCALE_STORAGE_KEY, locale);
  } catch {
    // Ignore storage restrictions.
  }
  if (typeof document !== "undefined") {
    document.documentElement.lang = locale;
  }
}

export async function initWebI18n() {
  const initial = detectInitialLocale();
  if (typeof document !== "undefined") {
    document.documentElement.lang = initial;
  }

  const instance = await createI18nInstance({
    lng: initial,
    plugins: [initReactI18next],
  });

  instance.on("languageChanged", (lng) => {
    if (isSupportedLocale(lng)) {
      persistLocale(lng);
    }
  });

  return instance;
}
