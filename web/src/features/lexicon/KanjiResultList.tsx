import "./LexiconResults.css";
import type { KanjiListItem, OverlayBadgeDTO } from "@momiji/core/api";
import type { LocaleCode } from "@momiji/core/i18n";
import { isLocaleFallback, type LexiconViewMode } from "@momiji/core/lexicon";
import { useTranslation } from "react-i18next";
import { BookmarkShubunBadge, EntryRow } from "../../ui";
import { buildKanjiPreviewCopy } from "./LexiconEntryResultList";
import { ScholarTile, ScholarTileBadge } from "./ScholarTile";

export interface KanjiResultListProps {
  items: readonly KanjiListItem[];
  viewMode: LexiconViewMode;
  locale: LocaleCode;
  badgeMap: ReadonlyMap<string, OverlayBadgeDTO>;
}

/** Renders Kanji search results as unified `<EntryRow>` index rows or scholar grid tiles. */
export function KanjiResultList({ items, viewMode, locale, badgeMap }: KanjiResultListProps) {
  const { t } = useTranslation("lexicon");

  return (
    <ul className={viewMode === "rows" ? "index-row-list" : "scholar-tile-grid"}>
      {items.map((item) => {
        const { meaningText, readingsText } = buildKanjiPreviewCopy(
          item.meanings,
          item.readings,
          item.character,
        );
        const fallback = isLocaleFallback(locale, item.resolvedLocale);
        const isBookmarked = badgeMap.get(item.id)?.bookmarked === true;
        const hasFootMeta = item.compositionType === "phono_semantic" || fallback;
        const path = `/lexicon/kanji/${encodeURIComponent(item.id)}`;

        if (viewMode === "rows") {
          return (
            <li key={item.id}>
              <EntryRow
                to={path}
                emblem={
                  <span className="entry-row-kanji index-row-char" lang="ja">
                    {item.character}
                  </span>
                }
                title={meaningText}
                subtitle={readingsText || undefined}
                subtitleLang={readingsText ? "ja" : undefined}
                footerSlot={
                  hasFootMeta ? (
                    <>
                      {item.compositionType === "phono_semantic" && (
                        <span className="chip chip-phonetic">
                          {t("composition.phono_semantic")}
                        </span>
                      )}
                      {fallback && (
                        <span className="badge">
                          {locale}→{item.resolvedLocale}
                        </span>
                      )}
                    </>
                  ) : undefined
                }
                meta={
                  <>
                    {isBookmarked && <BookmarkShubunBadge size="sm" />}
                    {item.jlptLevel !== null && item.jlptLevel !== undefined && (
                      <span className="badge lexicon-tabular-badge">
                        {t("jlpt.short", { level: item.jlptLevel })}
                      </span>
                    )}
                    <span className="badge lexicon-tabular-badge">
                      {t("counts.strokes", { count: item.strokeCount })}
                    </span>
                  </>
                }
              />
            </li>
          );
        }

        return (
          <ScholarTile
            key={item.id}
            to={path}
            emblem={
              <span className="index-row-char" lang="ja">
                {item.character}
              </span>
            }
            meta={
              <>
                {isBookmarked && <BookmarkShubunBadge size="sm" />}
                {item.jlptLevel !== null && item.jlptLevel !== undefined && (
                  <span className="badge lexicon-tabular-badge">
                    {t("jlpt.short", { level: item.jlptLevel })}
                  </span>
                )}
                <ScholarTileBadge
                  shortLabel={item.strokeCount}
                  srLabel={t("counts.strokes", { count: item.strokeCount })}
                />
              </>
            }
            title={meaningText}
            subtitle={readingsText || undefined}
            subtitleLang={readingsText ? "ja" : undefined}
          />
        );
      })}
    </ul>
  );
}
