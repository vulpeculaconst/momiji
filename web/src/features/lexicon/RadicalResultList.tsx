import "./shared.css";
import type { OverlayBadgeDTO, RadicalListItem } from "@momiji/core/api";
import type { LocaleCode } from "@momiji/core/i18n";
import { isLocaleFallback, type LexiconViewMode } from "@momiji/core/lexicon";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { BookmarkShubunBadge, EntryRow } from "../../ui";
import { RadicalPositionsLine } from "./LexiconEntryResultList";
import { RadicalEmblem } from "./RadicalEmblem";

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

        if (viewMode === "rows") {
          return (
            <li key={item.id} className="index-row-item">
              <EntryRow
                to={`/lexicon/radicals/${encodeURIComponent(item.id)}`}
                emblem={
                  <RadicalEmblem
                    character={item.character}
                    slug={item.slug}
                    charClassName="index-row-char entry-row-radical-frame"
                    slugClassName="radical-slug-emblem"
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
          <li key={item.id}>
            <Link
              className="scholar-tile-link"
              to={`/lexicon/radicals/${encodeURIComponent(item.id)}`}
            >
              <div className="scholar-tile-head">
                <RadicalEmblem
                  character={item.character}
                  slug={item.slug}
                  charClassName="index-row-char"
                  slugClassName="radical-slug-emblem"
                />
                <span className="scholar-tile-meta">
                  {isBookmarked && <BookmarkShubunBadge size="sm" />}
                  {item.kangxiNumber !== null && (
                    <span className="badge">#{item.kangxiNumber}</span>
                  )}
                  <span className="badge">{item.strokeCount}</span>
                </span>
              </div>
              <span className="index-row-meaning">{item.name}</span>
              {item.japaneseName && (
                <span className="index-row-readings" lang="ja">
                  {item.japaneseName}
                </span>
              )}
            </Link>
          </li>
        );
      })}
    </ul>
  );
}
