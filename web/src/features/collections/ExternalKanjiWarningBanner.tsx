import type { ExternalKanjiParams } from "@momiji/core/api";
import type { LocaleCode } from "@momiji/core/i18n";
import { externalKanjiQueryOptions } from "@momiji/react/collections";
import { useQuery } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { apiClient } from "../../lib/api";
import { AlertBanner } from "../../ui";

export interface ExternalKanjiWarningBannerProps {
  collectionId: string;
  locale: LocaleCode;
  variant: "share" | "publish";
  includeSubcollections?: boolean;
  enabled?: boolean;
}

/**
 * Non-blocking Oxblood warning banner surfacing kanji required by vocab inside this deck
 * tree that are not introduced by the deck itself.
 */
export function ExternalKanjiWarningBanner({
  collectionId,
  locale,
  variant,
  includeSubcollections = true,
  enabled = true,
}: ExternalKanjiWarningBannerProps) {
  const { t } = useTranslation("collections");
  const params: ExternalKanjiParams = { locale, includeSubcollections };
  const query = useQuery(externalKanjiQueryOptions(apiClient, collectionId, params, enabled));

  const report = query.data;
  if (!report || report.externalKanjiCount === 0 || report.items.length === 0) {
    return null;
  }

  const kanjiChars = report.items.map((item) => item.character).join("、");
  const title =
    variant === "publish"
      ? t("external_kanji_warning.publish_title")
      : t("external_kanji_warning.share_title");

  return (
    <AlertBanner tone="error" title={title}>
      <p>
        {t("external_kanji_warning.body", {
          count: report.externalKanjiCount,
          kanji: kanjiChars,
        })}{" "}
        {t("external_kanji_warning.affected_vocab", {
          count: report.affectedVocabCount,
        })}
      </p>
    </AlertBanner>
  );
}
