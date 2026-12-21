import "./LexiconEntryResultList.css";
import "./LexiconResults.css";
import "./VocabResultList.css";
import type { LexiconEntryListItem, OverlayBadgeDTO } from "@momiji/core/api";
import type { LocaleCode } from "@momiji/core/i18n";
import {
  buildKanjiPreviewCopy,
  buildVocabPreviewCopy,
  getPositionIconName,
  isLocaleFallback,
  type LexiconViewMode,
} from "@momiji/core/lexicon";
import { useTranslation } from "react-i18next";
import { JA_SPAN_TOKEN, renderWithJaSpan } from "../../lib/renderWithJaSpan";
import { BookmarkShubunBadge, EntitySpecimen, EntityStamp, EntryRow, Icon } from "../../ui";
import { ScholarTile, ScholarTileBadge } from "./ScholarTile";

export { buildKanjiPreviewCopy };

export interface LexiconEntryResultListProps {
  items: readonly LexiconEntryListItem[];
  viewMode: LexiconViewMode;
  locale: LocaleCode;
  badgeMap: ReadonlyMap<string, OverlayBadgeDTO>;
  formatPosition: (position: string) => string;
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
 * and Radicals with entity-tinted `<EntitySpecimen>` wells and dual-coded `<EntityStamp>` seals.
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
                  entity="kanji"
                  entitySeal
                  emblem={<EntitySpecimen kind="kanji" character={item.character} size="sm" />}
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
              entity="kanji"
              className="lexicon-entry-tile-link"
              emblem={
                <EntitySpecimen
                  kind="kanji"
                  character={item.character}
                  size="md"
                  surface="elevated"
                />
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
              footerEnd={<EntityStamp kind="kanji" size="sm" />}
            />
          );
        }

        if (item.kind === "vocab") {
          const preview = buildVocabPreviewCopy(item.vocab);
          const vocabPath = `/lexicon/vocab/${encodeURIComponent(item.id)}`;
          const hasSubtitle = Boolean(preview.readingText || preview.altKanjiText);

          if (viewMode === "rows") {
            return (
              <li key={item.id}>
                <EntryRow
                  to={vocabPath}
                  entity="vocab"
                  entitySeal
                  emblem={<EntitySpecimen kind="vocab" character={preview.displayForm} size="sm" />}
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
                      {preview.posCategories.map((cat) => (
                        <span key={cat} className="badge">
                          {t(`vocab.pos_category.${cat}`)}
                        </span>
                      ))}
                      {item.vocab.jlptLevel !== null && item.vocab.jlptLevel !== undefined && (
                        <span className="badge lexicon-tabular-badge">
                          {t("jlpt.short", { level: item.vocab.jlptLevel })}
                        </span>
                      )}
                    </>
                  }
                />
              </li>
            );
          }

          return (
            <ScholarTile
              key={item.id}
              to={vocabPath}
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
                  {item.vocab.jlptLevel !== null && item.vocab.jlptLevel !== undefined && (
                    <span className="badge lexicon-tabular-badge">
                      {t("jlpt.short", { level: item.vocab.jlptLevel })}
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
              footerEnd={<EntityStamp kind="vocab" size="sm" />}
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
        const hasCharacter = Boolean(item.character?.trim());
        const hasRadicalFootMeta = radicalPositions.length > 0 || fallback;
        const radicalPath = `/lexicon/radicals/${encodeURIComponent(item.id)}`;

        if (viewMode === "rows") {
          return (
            <li key={item.id}>
              <EntryRow
                to={radicalPath}
                entity="radical"
                entitySeal
                emblem={<EntitySpecimen kind="radical" character={item.character} size="sm" />}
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
                summary={
                  !hasCharacter ? (
                    <span className="lexicon-radical-slug">{radicalSlug}</span>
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
            entity="radical"
            className="lexicon-entry-tile-link"
            emblem={
              <EntitySpecimen
                kind="radical"
                character={item.character}
                size="md"
                surface="elevated"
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
            summary={
              !hasCharacter ? (
                <span className="lexicon-radical-slug">{radicalSlug}</span>
              ) : undefined
            }
            footerStart={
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
            footerEnd={<EntityStamp kind="radical" size="sm" />}
          />
        );
      })}
    </ul>
  );
}
