import { isSupportedLocale, type LocaleCode } from "@momiji/core/i18n";
import { useTranslation } from "react-i18next";

export function useCollectionsLocale(): LocaleCode {
  const { i18n } = useTranslation();
  return isSupportedLocale(i18n.resolvedLanguage) ? i18n.resolvedLanguage : "en";
}
