import { isSupportedLocale, type LocaleCode } from "@momiji/core/i18n";
import { useTranslation } from "react-i18next";

/** Returns the active supported `LocaleCode` from i18next, falling back to `"en"`. */
export function useLocale(): LocaleCode {
  const { i18n } = useTranslation();
  return isSupportedLocale(i18n.resolvedLanguage) ? i18n.resolvedLanguage : "en";
}
