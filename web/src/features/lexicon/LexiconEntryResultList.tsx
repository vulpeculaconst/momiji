import "./LexiconEntryResultList.css";
import "./shared.css";
import type { LexiconEntryListItem, OverlayBadgeDTO } from "@momiji/core/api";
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
import { BookmarkShubunBadge, Icon } from "../../ui";
import { RadicalEmblem } from "./RadicalEmblem";
import { getPositionIconName } from "./shared";

export interface LexiconEntryResultListProps {
  items: readonly LexiconEntryListItem[];
  viewMode: LexiconViewMode;
  locale: LocaleCode;
  badgeMap: ReadonlyMap<string, OverlayBadgeDTO>;
  formatPosition: (position: string) => string;
}

function buildKanjiPreview(item: LexiconEntryListItem): {
  meaningText: string;
  readingsText: string;
} {
  const kanji = item.kanji;
  if (!kanji) {
    return { meaningText: item.character ?? item.id, readingsText: "" };
  }
  const { primary, secondary } = splitKanjiMeanings(kanji.meanings);
  const meaningList = primary.length > 0 ? primary : secondary;
  const meaningText = meaningList.map((m) => m.text).join(", ");
  const grouped = groupKanjiReadings(kanji.readings);
  const onPreview = grouped.on
    .slice(0, 2)
    .map((r) => formatReadingDisplay(r))
    .join(" · ");
  const kunPreview = grouped.kun
    .slice(0, 2)
    .map((r) => formatReadingDisplay(r))
    .join(" · ");
  const readingsText = [onPreview, kunPreview].filter(Boolean).join(" / ");
  return { meaningText, readingsText };
}

/**
 * Renders a unified editorial index (rows or scholar tiles) containing both Kanji and Radicals
 * with quiet structural differentiation (open Mincho Kanji vs. washi-framed Radical seals).
 */
export function LexiconEntryResultList({
  items,
  viewMode,
  locale,
  badgeMap,
  formatPosition,
}: LexiconEntryResultListProps) {
  const { t } = useTranslation("lexicon");

  return (
    <ul className={viewMode === "rows" ? "index-row-list" : "scholar-tile-grid"}>
      {items.map((item) => {
        const isBookmarked = badgeMap.get(item.id)?.bookmarked === true;
        const fallback = isLocaleFallback(locale, item.resolvedLocale);

        if (item.kind === "kanji") {
          const kanji = item.kanji;
          const { meaningText, readingsText } = buildKanjiPreview(item);
          const hasKanjiFootMeta = kanji?.compositionType === "phono_semantic" || fallback;

          return (
            <li key={item.id} className={viewMode === "rows" ? "index-row-item" : undefined}>
              <Link
                className={
                  viewMode === "rows"
                    ? "index-row-link"
                    : "scholar-tile-link lexicon-entry-tile-link"
                }
                to={`/lexicon/kanji/${encodeURIComponent(item.id)}`}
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
                      {isBookmarked && <BookmarkShubunBadge size="sm" />}
                      <span className="lexicon-kind-tag lexicon-kind-tag--kanji">
                        {t("kind.kanji")}
                      </span>
                      {kanji?.jlptLevel !== null && kanji?.jlptLevel !== undefined && (
                        <span className="badge lexicon-tabular-badge">
                          {t("jlpt.short", { level: kanji.jlptLevel })}
                        </span>
                      )}
                      <span className="badge lexicon-tabular-badge">
                        {t("counts.strokes", { count: item.strokeCount })}
                      </span>
                      {kanji?.compositionType === "phono_semantic" && (
                        <span className="chip chip-phonetic">
                          {t("composition.phono_semantic")}
                        </span>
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
                        {isBookmarked && <BookmarkShubunBadge size="sm" />}
                        {kanji?.jlptLevel !== null && kanji?.jlptLevel !== undefined && (
                          <span className="badge lexicon-tabular-badge">
                            {t("jlpt.short", { level: kanji.jlptLevel })}
                          </span>
                        )}
                        <span className="badge lexicon-tabular-badge">
                          <span aria-hidden="true">{item.strokeCount}</span>
                          <span className="visually-hidden">
                            {t("counts.strokes", { count: item.strokeCount })}
                          </span>
                        </span>
                      </span>
                    </div>

                    <div className="lexicon-tile-body">
                      <span className="index-row-meaning lexicon-tile-meaning">{meaningText}</span>
                      {readingsText && (
                        <span className="index-row-readings lexicon-tile-sub" lang="ja">
                          {readingsText}
                        </span>
                      )}
                    </div>

                    <div className="lexicon-tile-foot">
                      <span className="lexicon-kind-tag lexicon-kind-tag--kanji">
                        {t("kind.kanji")}
                      </span>
                      {hasKanjiFootMeta && (
                        <span className="lexicon-tile-foot-meta">
                          {kanji?.compositionType === "phono_semantic" && (
                            <span className="chip chip-phonetic">
                              {t("composition.phono_semantic")}
                            </span>
                          )}
                          {fallback && (
                            <span className="badge">
                              {locale}→{item.resolvedLocale}
                            </span>
                          )}
                        </span>
                      )}
                    </div>
                  </>
                )}
              </Link>
            </li>
          );
        }

        const radical = item.radical;
        const radicalSlug = radical?.slug ?? item.id;
        const radicalName = radical?.name || radicalSlug;
        const radicalJa = radical?.japaneseName ?? "";
        const radicalPositions = radical?.positions ?? [];
        const kangxiNumber = radical?.kangxiNumber;
        const radicalPositionsText = radicalPositions.map(formatPosition).join(", ");
        const hasRadicalFootMeta = radicalPositions.length > 0 || fallback;

        return (
          <li key={item.id} className={viewMode === "rows" ? "index-row-item" : undefined}>
            <Link
              className={
                viewMode === "rows" ? "index-row-link" : "scholar-tile-link lexicon-entry-tile-link"
              }
              to={`/lexicon/radicals/${encodeURIComponent(item.id)}`}
            >
              {viewMode === "rows" ? (
                <>
                  <span className="lexicon-entry-glyph-slot">
                    <RadicalEmblem
                      character={item.character}
                      slug={radicalSlug}
                      charClassName="lexicon-radical-glyph-frame"
                      slugClassName="radical-slug-emblem"
                    />
                  </span>
                  <span className="index-row-body">
                    <span className="index-row-top">
                      <span className="index-row-meaning">{radicalName}</span>
                      {radicalJa && (
                        <span className="index-row-readings" lang="ja">
                          {radicalJa}
                        </span>
                      )}
                    </span>
                    {radicalPositions.length > 0 && (
                      <span className="radical-row-positions">
                        {radicalPositions.map((pos) => {
                          const posIcon = getPositionIconName(pos);
                          return (
                            <span key={pos} className="radical-row-position-item">
                              {posIcon && <Icon name={posIcon} className="icon-sm" />}
                              <span>{formatPosition(pos)}</span>
                            </span>
                          );
                        })}
                      </span>
                    )}
                  </span>
                  <span className="index-row-meta">
                    {isBookmarked && <BookmarkShubunBadge size="sm" />}
                    <span className="lexicon-kind-tag lexicon-kind-tag--radical">
                      {t("kind.radical")}
                    </span>
                    {kangxiNumber !== null && kangxiNumber !== undefined && (
                      <span className="badge lexicon-tabular-badge">
                        {t("radical_detail.kangxi_number", { number: kangxiNumber })}
                      </span>
                    )}
                    <span className="badge lexicon-tabular-badge">
                      {t("counts.strokes", { count: item.strokeCount })}
                    </span>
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
                    <RadicalEmblem
                      character={item.character}
                      slug={radicalSlug}
                      charClassName="lexicon-radical-glyph-frame lexicon-radical-glyph-frame--tile"
                      slugClassName="radical-slug-emblem"
                    />
                    <span className="scholar-tile-meta">
                      {isBookmarked && <BookmarkShubunBadge size="sm" />}
                      {kangxiNumber !== null && kangxiNumber !== undefined && (
                        <span className="badge lexicon-tabular-badge">
                          <span aria-hidden="true">#{kangxiNumber}</span>
                          <span className="visually-hidden">
                            {t("radical_detail.kangxi_number", { number: kangxiNumber })}
                          </span>
                        </span>
                      )}
                      <span className="badge lexicon-tabular-badge">
                        <span aria-hidden="true">{item.strokeCount}</span>
                        <span className="visually-hidden">
                          {t("counts.strokes", { count: item.strokeCount })}
                        </span>
                      </span>
                    </span>
                  </div>

                  <div className="lexicon-tile-body">
                    <span className="index-row-meaning lexicon-tile-meaning">{radicalName}</span>
                    {radicalJa && (
                      <span className="index-row-readings lexicon-tile-sub" lang="ja">
                        {radicalJa}
                      </span>
                    )}
                  </div>

                  <div className="lexicon-tile-foot">
                    <span className="lexicon-kind-tag lexicon-kind-tag--radical">
                      {t("kind.radical")}
                    </span>
                    {hasRadicalFootMeta && (
                      <span className="lexicon-tile-foot-meta">
                        {radicalPositions.length > 0 && (
                          <span className="lexicon-tile-positions" title={radicalPositionsText}>
                            {radicalPositions.slice(0, 3).map((pos) => {
                              const posIcon = getPositionIconName(pos);
                              return posIcon ? (
                                <Icon key={pos} name={posIcon} className="icon-sm" />
                              ) : null;
                            })}
                            <span className="visually-hidden">{radicalPositionsText}</span>
                          </span>
                        )}
                        {fallback && (
                          <span className="badge">
                            {locale}→{item.resolvedLocale}
                          </span>
                        )}
                      </span>
                    )}
                  </div>
                </>
              )}
            </Link>
          </li>
        );
      })}
    </ul>
  );
}
