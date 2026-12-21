import "./LexiconResults.css";
import type { OverlayBadgeDTO, RadicalListItem } from "@momiji/core/api";
import type { LocaleCode } from "@momiji/core/i18n";
import { isLocaleFallback, type LexiconViewMode } from "@momiji/core/lexicon";
import { useTranslation } from "react-i18next";
import { BookmarkShubunBadge, EntitySpecimen, EntryRow } from "../../ui";
import { RadicalPositionsLine } from "./LexiconEntryResultList";
import { ScholarTile, ScholarTileBadge } from "./ScholarTile";

export interface RadicalResultListProps {
  items: readonly RadicalListItem[];
  viewMode: LexiconViewMode;
  locale: LocaleCode;
  badgeMap: ReadonlyMap<string, OverlayBadgeDTO>;
  formatPosition: (position: string) => string;
}

/** Renders Radical search results as unified `<EntryRow>` index rows or scholar grid tiles. */
export function RadicalResultList({
  items,
  viewMode,
  locale,
  badgeMap,
  formatPosition,
}: RadicalResultListProps) {
  const { t } = useTranslation("lexicon");

  return (
    <ul className={viewMode === "rows" ? "index-row-list" : "scholar-tile-grid"}>
      {items.map((item) => {
        const fallback = isLocaleFallback(locale, item.resolvedLocale);
        const isBookmarked = badgeMap.get(item.id)?.bookmarked === true;
        const hasCharacter = Boolean(item.character?.trim());
        const path = `/lexicon/radicals/${encodeURIComponent(item.id)}`;

        if (viewMode === "rows") {
          return (
            <li key={item.id}>
              <EntryRow
                to={path}
                entity="radical"
                emblem={
                  <EntitySpecimen
                    kind="radical"
                    character={item.character}
                    slug={item.slug}
                    size="sm"
                  />
                }
                title={item.name}
                titleBadges={
                  item.japaneseName ? (
                    <span className="index-row-readings" lang="ja">
                      {item.japaneseName}
                    </span>
                  ) : undefined
                }
                subtitle={
                  item.positions.length > 0 ? (
                    <RadicalPositionsLine
                      positions={item.positions}
                      formatPosition={formatPosition}
                    />
                  ) : undefined
                }
                summary={
                  !hasCharacter ? (
                    <span className="lexicon-radical-slug">{item.slug}</span>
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
                    {item.kangxiNumber !== null && (
                      <span className="badge lexicon-tabular-badge">
                        {t("radical_detail.kangxi_number", { number: item.kangxiNumber })}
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
            entity="radical"
            emblem={
              <EntitySpecimen
                kind="radical"
                character={item.character}
                slug={item.slug}
                size="md"
                surface="elevated"
              />
            }
            meta={
              <>
                {isBookmarked && <BookmarkShubunBadge size="sm" />}
                {item.kangxiNumber !== null && (
                  <ScholarTileBadge
                    shortLabel={`#${item.kangxiNumber}`}
                    srLabel={t("radical_detail.kangxi_number", { number: item.kangxiNumber })}
                  />
                )}
                <ScholarTileBadge
                  shortLabel={item.strokeCount}
                  srLabel={t("counts.strokes", { count: item.strokeCount })}
                />
              </>
            }
            title={item.name}
            subtitle={item.japaneseName || undefined}
            subtitleLang={item.japaneseName ? "ja" : undefined}
            summary={
              !hasCharacter ? <span className="lexicon-radical-slug">{item.slug}</span> : undefined
            }
          />
        );
      })}
    </ul>
  );
}
