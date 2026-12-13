import type { MeProfile } from "@momiji/core/auth";
import { isSupportedLocale, type LocaleCode } from "@momiji/core/i18n";
import { useEffect } from "react";
import { useTranslation } from "react-i18next";

export function canPublishCollections(
  user: Pick<MeProfile, "capabilities"> | null | undefined,
): boolean {
  return Boolean(user?.capabilities.some((cap) => (cap as string) === "collections.publish"));
}

export function useCollectionsLocale(): LocaleCode {
  const { i18n } = useTranslation();
  return isSupportedLocale(i18n.resolvedLanguage) ? i18n.resolvedLanguage : "en";
}

export function useDocumentTitle(title: string): void {
  useEffect(() => {
    if (typeof document !== "undefined") {
      document.title = title;
    }
  }, [title]);
}
