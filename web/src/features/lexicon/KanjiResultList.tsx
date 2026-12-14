import type { KanjiListItem, OverlayBadgeDTO } from "@momiji/core/api";
import type { LocaleCode } from "@momiji/core/i18n";
import {
  formatReadingDisplay,
  groupKanjiReadings,
  isLocaleFallback,
  type LexiconViewMode,
  splitKanjiMeanings,
} from "@momiji/core/lexicon";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { BookmarkShubunBadge } from "../../ui";

export interface KanjiResultListProps {
  items: readonly KanjiListItem[];
  viewMode: LexiconViewMode;
  locale: LocaleCode;
  badgeMap: ReadonlyMap<string, OverlayBadgeDTO>;
}

export function KanjiResultList({ items, viewMode, locale, badgeMap }: KanjiResultListProps) {
  const { t } = useTranslation("lexicon");

  return (
    <ul className={viewMode === "rows" ? "index-row-list" : "scholar-tile-grid"}>
      {items.map((item) => {
        const { primary, secondary } = splitKanjiMeanings(item.meanings);
        const meaningList = primary.length > 0 ? primary : secondary;
        const meaningText = meaningList.map((m) => m.text).join(", ");
        const grouped = groupKanjiReadings(item.readings);
        const onPreview = grouped.on
          .slice(0, 2)
          .map((r) => formatReadingDisplay(r))
          .join(" · ");
        const kunPreview = grouped.kun
          .slice(0, 2)
          .map((r) => formatReadingDisplay(r))
          .join(" · ");
        const readingsText = [onPreview, kunPreview].filter(Boolean).join(" / ");
        const fallback = isLocaleFallback(locale, item.resolvedLocale);

        return (
          <li key={item.id} className={viewMode === "rows" ? "index-row-item" : undefined}>
            <Link
              className={viewMode === "rows" ? "index-row-link" : "scholar-tile-link"}
              to={`/lexicon/kanji/${item.id}`}
            >
              {viewMode === "rows" ? (
                <>
                  <span className="index-row-char" lang="ja">
                    {item.character}
                  </span>
                  <span className="index-row-body">
                    <span className="index-row-top">
                      <span className="index-row-meaning">{meaningText}</span>
                    </span>
                    {readingsText && (
                      <span className="index-row-readings" lang="ja">
                        {readingsText}
                      </span>
                    )}
                  </span>
                  <span className="index-row-meta">
                    {badgeMap.get(item.id)?.bookmarked && <BookmarkShubunBadge size="sm" />}
                    {item.jlptLevel !== null && item.jlptLevel !== undefined && (
                      <span className="badge">{t("jlpt.short", { level: item.jlptLevel })}</span>
                    )}
                    <span className="badge">
                      {t("counts.strokes", { count: item.strokeCount })}
                    </span>
                    {item.compositionType === "phono_semantic" && (
                      <span className="chip chip-phonetic">{t("composition.phono_semantic")}</span>
                    )}
                    {fallback && (
                      <span className="badge">
                        {locale}→{item.resolvedLocale}
                      </span>
                    )}
                  </span>
                </>
              ) : (
                <>
                  <div className="scholar-tile-head">
                    <span className="index-row-char" lang="ja">
                      {item.character}
                    </span>
                    <span className="scholar-tile-meta">
                      {badgeMap.get(item.id)?.bookmarked && <BookmarkShubunBadge size="sm" />}
                      {item.jlptLevel !== null && item.jlptLevel !== undefined && (
                        <span className="badge">{t("jlpt.short", { level: item.jlptLevel })}</span>
                      )}
                      <span className="badge">{item.strokeCount}</span>
                    </span>
                  </div>
                  <span className="index-row-meaning">{meaningText}</span>
                  {readingsText && (
                    <span className="index-row-readings" lang="ja">
                      {readingsText}
                    </span>
                  )}
                </>
              )}
            </Link>
          </li>
        );
      })}
    </ul>
  );
}
