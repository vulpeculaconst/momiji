import "./LexiconResults.css";
import "./VocabResultList.css";
import type { OverlayBadgeDTO, VocabListItem } from "@momiji/core/api";
import type { LocaleCode } from "@momiji/core/i18n";
import {
  buildVocabPreviewCopy,
  isLocaleFallback,
  type LexiconViewMode,
} from "@momiji/core/lexicon";
import { useTranslation } from "react-i18next";
import { JA_SPAN_TOKEN, renderWithJaSpan } from "../../lib/renderWithJaSpan";
import { BookmarkShubunBadge, EntitySpecimen, EntryRow } from "../../ui";
import { ScholarTile } from "./ScholarTile";

export interface VocabResultListProps {
  items: readonly VocabListItem[];
  viewMode?: LexiconViewMode;
  locale: LocaleCode;
  badgeMap: ReadonlyMap<string, OverlayBadgeDTO>;
  /** True only when `Common only` filter is OFF so the quiet neutral `Common` chip differentiates entries. */
  showCommonBadge: boolean;
  compact?: boolean;
}

/**
 * Renders vocabulary search results in Variant A2 unboxed `EntryRow` rhythm or `ScholarTile`
 * grid with fit-content Aizome headword specimens, unified kana-first reading suppression,
 * and approachable POS badges.
 */
export function VocabResultList({
  items,
  viewMode = "rows",
  locale,
  badgeMap,
  showCommonBadge,
  compact = false,
}: VocabResultListProps) {
  const { t } = useTranslation("lexicon");

  return (
    <ul className={viewMode === "rows" ? "index-row-list" : "scholar-tile-grid"}>
      {items.map((item) => {
        const preview = buildVocabPreviewCopy(item);
        const fallback = isLocaleFallback(locale, item.resolvedLocale);
        const isBookmarked = badgeMap.get(item.id)?.bookmarked === true;
        const path = `/lexicon/vocab/${encodeURIComponent(item.id)}`;
        const hasSubtitle = Boolean(preview.readingText || preview.altKanjiText);

        if (viewMode === "grid") {
          return (
            <ScholarTile
              key={item.id}
              to={path}
              entity="vocab"
              className="lexicon-entry-tile-link"
              emblem={
                <EntitySpecimen
                  kind="vocab"
                  character={preview.displayForm}
                  size="sm"
                  surface="elevated"
                />
              }
              meta={
                <>
                  {isBookmarked && <BookmarkShubunBadge size="sm" />}
                  {showCommonBadge && item.isCommon && (
                    <span className="badge">{t("vocab.common_badge")}</span>
                  )}
                  {item.jlptLevel !== null && item.jlptLevel !== undefined && (
                    <span className="badge lexicon-tabular-badge">
                      {t("jlpt.short", { level: item.jlptLevel })}
                    </span>
                  )}
                </>
              }
              title={preview.glossText}
              subtitle={
                preview.readingText ? (
                  preview.readingText
                ) : preview.altKanjiText ? (
                  <span className="vocab-row-alt-kanji">
                    {renderWithJaSpan(
                      t("vocab.kanji_form_inline", { forms: JA_SPAN_TOKEN }),
                      preview.altKanjiText,
                    )}
                  </span>
                ) : undefined
              }
              subtitleLang={preview.readingText ? "ja" : undefined}
              footerStart={
                fallback || preview.posCategories.length > 0 ? (
                  <>
                    {preview.posCategories.slice(0, 1).map((cat) => (
                      <span key={cat} className="badge">
                        {t(`vocab.pos_category.${cat}`)}
                      </span>
                    ))}
                    {fallback && (
                      <span className="badge">
                        {locale}→{item.resolvedLocale}
                      </span>
                    )}
                  </>
                ) : undefined
              }
            />
          );
        }

        return (
          <li key={item.id}>
            <EntryRow
              to={path}
              density={compact ? "compact" : "default"}
              entity="vocab"
              emblem={
                <EntitySpecimen
                  kind="vocab"
                  character={preview.displayForm}
                  size="sm"
                  compact={compact}
                />
              }
              title={preview.glossText}
              subtitle={
                hasSubtitle ? (
                  <span className="vocab-row-subtitle">
                    {preview.readingText && (
                      <span className="vocab-row-reading" lang="ja">
                        {preview.readingText}
                      </span>
                    )}
                    {preview.altKanjiText && (
                      <span className="vocab-row-alt-kanji">
                        {renderWithJaSpan(
                          t("vocab.kanji_form_inline", { forms: JA_SPAN_TOKEN }),
                          preview.altKanjiText,
                        )}
                      </span>
                    )}
                  </span>
                ) : undefined
              }
              footerSlot={
                fallback ? (
                  <span className="badge">
                    {locale}→{item.resolvedLocale}
                  </span>
                ) : undefined
              }
              meta={
                <>
                  {isBookmarked && <BookmarkShubunBadge size="sm" />}
                  {showCommonBadge && item.isCommon && (
                    <span className="badge">{t("vocab.common_badge")}</span>
                  )}
                  {preview.posCategories.map((cat) => (
                    <span key={cat} className="badge">
                      {t(`vocab.pos_category.${cat}`)}
                    </span>
                  ))}
                  {item.jlptLevel !== null && item.jlptLevel !== undefined && (
                    <span className="badge lexicon-tabular-badge">
                      {t("jlpt.short", { level: item.jlptLevel })}
                    </span>
                  )}
                </>
              }
            />
          </li>
        );
      })}
    </ul>
  );
}
