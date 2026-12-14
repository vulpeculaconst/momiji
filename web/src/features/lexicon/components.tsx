import "./RadicalsListPage.css";
import type { KanjiListItem, OverlayBadgeDTO, RadicalListItem } from "@momiji/core/api";
import type { LocaleCode } from "@momiji/core/i18n";
import {
  formatReadingDisplay,
  groupKanjiReadings,
  isLocaleFallback,
  type LexiconViewMode,
  splitKanjiMeanings,
} from "@momiji/core/lexicon";
import { Trans, useTranslation } from "react-i18next";
import { Link } from "react-router";
import FallenLeavesSvg from "../../icons/momiji-fallen-leaves.svg?react";
import { BookmarkShubunBadge, Icon, triggerMomijiBurst } from "../../ui";
import { getPositionIconName } from "./shared";

export function FallenLeavesIllustration({ className }: { className?: string }) {
  return (
    <span
      className={className ? `momiji-fallen-leaves ${className}` : "momiji-fallen-leaves"}
      aria-hidden="true"
      onClick={(event) => {
        triggerMomijiBurst(event.currentTarget, { origin: "center" });
      }}
    >
      <FallenLeavesSvg className="momiji-fallen-leaves-svg" aria-hidden="true" focusable="false" />
    </span>
  );
}

export function ViewModeToggle({
  viewMode,
  onChange,
}: {
  viewMode: LexiconViewMode;
  onChange: (mode: LexiconViewMode) => void;
}) {
  const { t } = useTranslation("lexicon");

  return (
    // biome-ignore lint/a11y/useSemanticElements: segmented button strip uses CSS grid children
    <div className="btn-strip" role="group" aria-label={t("view.label")}>
      <button type="button" aria-pressed={viewMode === "rows"} onClick={() => onChange("rows")}>
        <Icon name="list" className="icon-sm" />
        <span>{t("view.rows")}</span>
      </button>
      <button type="button" aria-pressed={viewMode === "grid"} onClick={() => onChange("grid")}>
        <Icon name="layout-grid" className="icon-sm" />
        <span>{t("view.grid")}</span>
      </button>
    </div>
  );
}

export function RadicalEmblem({
  character,
  slug,
  charClassName,
  slugClassName,
}: {
  character: string | null | undefined;
  slug: string;
  charClassName: string;
  slugClassName: string;
}) {
  if (character) {
    return (
      <span className={charClassName} lang="ja">
        {character}
      </span>
    );
  }
  return <span className={slugClassName}>{slug}</span>;
}

export function LexiconUnsyncedEmpty() {
  const { t } = useTranslation("lexicon");

  return (
    <section className="lexicon-empty-state" aria-live="polite">
      <div className="lexicon-empty-copy">
        <h2>{t("empty.unsynced_title")}</h2>
        <p className="prose">
          <Trans
            i18nKey="lexicon:empty.unsynced_body"
            components={{ cmd: <code>momiji sync</code> }}
          />
        </p>
      </div>
    </section>
  );
}

export function LexiconNoMatchesEmpty({
  title,
  body,
  onClearFilters,
}: {
  title: string;
  body: string;
  onClearFilters: () => void;
}) {
  const { t } = useTranslation("lexicon");

  return (
    <section className="lexicon-empty-state lexicon-empty-state--horizontal" aria-live="polite">
      <div className="lexicon-empty-top">
        <FallenLeavesIllustration />
        <div className="lexicon-empty-copy">
          <h2>{title}</h2>
          <p className="prose">{body}</p>
        </div>
      </div>
      <div className="lexicon-empty-actions">
        <button type="button" className="btn btn-secondary" onClick={onClearFilters}>
          {t("empty.clear_filters")}
        </button>
      </div>
    </section>
  );
}

export function LexiconPagination({
  hasNextPage,
  isFetchingNextPage,
  total,
  shown,
  onLoadMore,
}: {
  hasNextPage: boolean;
  isFetchingNextPage: boolean;
  total: number;
  shown: number;
  onLoadMore: () => void;
}) {
  const { t } = useTranslation("lexicon");

  if (total === 0) {
    return null;
  }

  return (
    <div className="lexicon-pagination">
      {hasNextPage ? (
        <button
          type="button"
          className="btn btn-secondary"
          disabled={isFetchingNextPage}
          onClick={onLoadMore}
        >
          {isFetchingNextPage ? t("pagination.loading_more") : t("pagination.load_more")}
        </button>
      ) : (
        shown >= total && <p className="lexicon-end-note">{t("pagination.end_of_list")}</p>
      )}
    </div>
  );
}

export function KanjiResultList({
  items,
  viewMode,
  locale,
  badgeMap,
}: {
  items: readonly KanjiListItem[];
  viewMode: LexiconViewMode;
  locale: LocaleCode;
  badgeMap: ReadonlyMap<string, OverlayBadgeDTO>;
}) {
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

export function RadicalResultList({
  items,
  viewMode,
  locale,
  badgeMap,
  formatPosition,
}: {
  items: readonly RadicalListItem[];
  viewMode: LexiconViewMode;
  locale: LocaleCode;
  badgeMap: ReadonlyMap<string, OverlayBadgeDTO>;
  formatPosition: (position: string) => string;
}) {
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
