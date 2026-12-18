import "./LexiconEntryResultList.css";
import "./LexiconResults.css";
import type {
  KanjiMeaning,
  KanjiReading,
  LexiconEntryListItem,
  OverlayBadgeDTO,
} from "@momiji/core/api";
import type { LocaleCode } from "@momiji/core/i18n";
import {
  formatReadingDisplay,
  groupKanjiReadings,
  isLocaleFallback,
  type LexiconViewMode,
  splitKanjiMeanings,
} from "@momiji/core/lexicon";
import { useTranslation } from "react-i18next";
import { BookmarkShubunBadge, EntryRow, Icon } from "../../ui";
import { getPositionIconName } from "./lexiconIconMap";
import { RadicalEmblem } from "./RadicalEmblem";
import { ScholarTile, ScholarTileBadge } from "./ScholarTile";

export interface LexiconEntryResultListProps {
  items: readonly LexiconEntryListItem[];
  viewMode: LexiconViewMode;
  locale: LocaleCode;
  badgeMap: ReadonlyMap<string, OverlayBadgeDTO>;
  formatPosition: (position: string) => string;
}

export function buildKanjiPreviewCopy(
  meanings: readonly KanjiMeaning[],
  readings: readonly KanjiReading[],
  fallbackText: string,
): {
  meaningText: string;
  readingsText: string;
} {
  const { primary, secondary } = splitKanjiMeanings(meanings);
  const meaningList = primary.length > 0 ? primary : secondary;
  const meaningText = meaningList.map((m) => m.text).join(", ") || fallbackText;
  const grouped = groupKanjiReadings(readings);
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

export function RadicalPositionsLine({
  positions,
  formatPosition,
}: {
  positions: readonly string[];
  formatPosition: (position: string) => string;
}) {
  if (positions.length === 0) {
    return null;
  }
  return (
    <span className="radical-row-positions">
      {positions.map((pos) => {
        const posIcon = getPositionIconName(pos);
        return (
          <span key={pos} className="radical-row-position-item">
            {posIcon && <Icon name={posIcon} className="icon-sm" />}
            <span>{formatPosition(pos)}</span>
          </span>
        );
      })}
    </span>
  );
}

/**
 * Renders a unified editorial index (rows via `<EntryRow>` or scholar tiles) containing both Kanji
 * and Radicals with quiet structural differentiation (open Mincho Kanji vs. washi-framed Radical seals).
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
          const { meaningText, readingsText } = kanji
            ? buildKanjiPreviewCopy(kanji.meanings, kanji.readings, item.character ?? item.id)
            : { meaningText: item.character ?? item.id, readingsText: "" };
          const hasKanjiFootMeta = kanji?.compositionType === "phono_semantic" || fallback;
          const kanjiPath = `/lexicon/kanji/${encodeURIComponent(item.id)}`;

          if (viewMode === "rows") {
            return (
              <li key={item.id}>
                <EntryRow
                  to={kanjiPath}
                  emblem={
                    <span className="entry-row-kanji index-row-char" lang="ja">
                      {item.character}
                    </span>
                  }
                  title={meaningText}
                  subtitle={readingsText || undefined}
                  subtitleLang={readingsText ? "ja" : undefined}
                  footerSlot={
                    hasKanjiFootMeta ? (
                      <>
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
                      </>
                    ) : undefined
                  }
                  meta={
                    <>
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
                    </>
                  }
                />
              </li>
            );
          }

          return (
            <ScholarTile
              key={item.id}
              to={kanjiPath}
              className="lexicon-entry-tile-link"
              emblem={
                <span className="index-row-char" lang="ja">
                  {item.character}
                </span>
              }
              meta={
                <>
                  {isBookmarked && <BookmarkShubunBadge size="sm" />}
                  {kanji?.jlptLevel !== null && kanji?.jlptLevel !== undefined && (
                    <span className="badge lexicon-tabular-badge">
                      {t("jlpt.short", { level: kanji.jlptLevel })}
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
              footerStart={
                <span className="lexicon-kind-tag lexicon-kind-tag--kanji">{t("kind.kanji")}</span>
              }
              footerEnd={
                hasKanjiFootMeta ? (
                  <>
                    {kanji?.compositionType === "phono_semantic" && (
                      <span className="chip chip-phonetic">{t("composition.phono_semantic")}</span>
                    )}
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

        const radical = item.radical;
        const radicalSlug = radical?.slug ?? item.id;
        const radicalName = radical?.name || radicalSlug;
        const radicalJa = radical?.japaneseName ?? "";
        const radicalPositions = radical?.positions ?? [];
        const kangxiNumber = radical?.kangxiNumber;
        const radicalPositionsText = radicalPositions.map(formatPosition).join(", ");
        const hasRadicalFootMeta = radicalPositions.length > 0 || fallback;
        const radicalPath = `/lexicon/radicals/${encodeURIComponent(item.id)}`;

        if (viewMode === "rows") {
          return (
            <li key={item.id}>
              <EntryRow
                to={radicalPath}
                emblem={
                  <RadicalEmblem
                    character={item.character}
                    slug={radicalSlug}
                    charClassName="entry-row-radical-frame"
                    slugClassName="radical-slug-emblem"
                  />
                }
                title={radicalName}
                titleBadges={
                  radicalJa ? (
                    <span className="index-row-readings" lang="ja">
                      {radicalJa}
                    </span>
                  ) : undefined
                }
                subtitle={
                  radicalPositions.length > 0 ? (
                    <RadicalPositionsLine
                      positions={radicalPositions}
                      formatPosition={formatPosition}
                    />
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
                  </>
                }
              />
            </li>
          );
        }

        return (
          <ScholarTile
            key={item.id}
            to={radicalPath}
            className="lexicon-entry-tile-link"
            emblem={
              <RadicalEmblem
                character={item.character}
                slug={radicalSlug}
                charClassName="entry-row-radical-frame scholar-tile-radical-frame"
                slugClassName="radical-slug-emblem"
              />
            }
            meta={
              <>
                {isBookmarked && <BookmarkShubunBadge size="sm" />}
                {kangxiNumber !== null && kangxiNumber !== undefined && (
                  <ScholarTileBadge
                    shortLabel={`#${kangxiNumber}`}
                    srLabel={t("radical_detail.kangxi_number", { number: kangxiNumber })}
                  />
                )}
                <ScholarTileBadge
                  shortLabel={item.strokeCount}
                  srLabel={t("counts.strokes", { count: item.strokeCount })}
                />
              </>
            }
            title={radicalName}
            subtitle={radicalJa || undefined}
            subtitleLang={radicalJa ? "ja" : undefined}
            footerStart={
              <span className="lexicon-kind-tag lexicon-kind-tag--radical">
                {t("kind.radical")}
              </span>
            }
            footerEnd={
              hasRadicalFootMeta ? (
                <>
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
                </>
              ) : undefined
            }
          />
        );
      })}
    </ul>
  );
}
