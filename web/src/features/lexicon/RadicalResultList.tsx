import "./RadicalResultList.css";
import type { OverlayBadgeDTO, RadicalListItem } from "@momiji/core/api";
import type { LocaleCode } from "@momiji/core/i18n";
import { isLocaleFallback, type LexiconViewMode } from "@momiji/core/lexicon";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { BookmarkShubunBadge, Icon } from "../../ui";
import { RadicalEmblem } from "./RadicalEmblem";
import { getPositionIconName } from "./shared";

export interface RadicalResultListProps {
  items: readonly RadicalListItem[];
  viewMode: LexiconViewMode;
  locale: LocaleCode;
  badgeMap: ReadonlyMap<string, OverlayBadgeDTO>;
  formatPosition: (position: string) => string;
}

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

        return (
          <li key={item.id} className={viewMode === "rows" ? "index-row-item" : undefined}>
            <Link
              className={viewMode === "rows" ? "index-row-link" : "scholar-tile-link"}
              to={`/lexicon/radicals/${item.id}`}
            >
              {viewMode === "rows" ? (
                <>
                  <RadicalEmblem
                    character={item.character}
                    slug={item.slug}
                    charClassName="index-row-char"
                    slugClassName="radical-slug-emblem"
                  />
                  <span className="index-row-body">
                    <span className="index-row-top">
                      <span className="index-row-meaning">{item.name}</span>
                      {item.japaneseName && (
                        <span className="index-row-readings" lang="ja">
                          {item.japaneseName}
                        </span>
                      )}
                    </span>
                    {item.positions.length > 0 && (
                      <span className="radical-row-positions">
                        {item.positions.map((pos) => {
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
                    {badgeMap.get(item.id)?.bookmarked && <BookmarkShubunBadge size="sm" />}
                    {item.kangxiNumber !== null && (
                      <span className="badge">
                        {t("radical_detail.kangxi_number", { number: item.kangxiNumber })}
                      </span>
                    )}
                    <span className="badge">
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
                      slug={item.slug}
                      charClassName="index-row-char"
                      slugClassName="radical-slug-emblem"
                    />
                    <span className="scholar-tile-meta">
                      {badgeMap.get(item.id)?.bookmarked && <BookmarkShubunBadge size="sm" />}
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
                </>
              )}
            </Link>
          </li>
        );
      })}
    </ul>
  );
}
