import "./LexiconResults.css";
import "./ScholarTile.css";
import type { EntityKind } from "@momiji/core/lexicon";
import type { ReactNode } from "react";
import { Link } from "react-router";

export interface ScholarTileBadgeProps {
  shortLabel: ReactNode;
  srLabel: string;
}

/** Tabular badge rendering a compact visual glyph/number with a screen-reader label. */
export function ScholarTileBadge({ shortLabel, srLabel }: ScholarTileBadgeProps) {
  return (
    <span className="badge lexicon-tabular-badge">
      <span aria-hidden="true">{shortLabel}</span>
      <span className="visually-hidden">{srLabel}</span>
    </span>
  );
}

export interface ScholarTileProps {
  to: string;
  entity?: EntityKind;
  emblem: ReactNode;
  meta: ReactNode;
  title: string;
  subtitle?: ReactNode;
  subtitleLang?: string;
  summary?: ReactNode;
  footerStart?: ReactNode;
  footerEnd?: ReactNode;
  className?: string;
}

/** Interactive carved reference tile shared across All, Kanji, and Radical scholar grids. */
export function ScholarTile({
  to,
  entity,
  emblem,
  meta,
  title,
  subtitle,
  subtitleLang,
  summary,
  footerStart,
  footerEnd,
  className,
}: ScholarTileProps) {
  const hasFooter = Boolean(footerStart || footerEnd);
  const linkClasses = ["scholar-tile-link", className].filter(Boolean).join(" ");

  return (
    <li>
      <Link className={linkClasses} to={to} data-entity={entity}>
        <div className="scholar-tile-head">
          {emblem}
          <span className="scholar-tile-meta">{meta}</span>
        </div>

        <div className="lexicon-tile-body">
          <span className="index-row-meaning lexicon-tile-meaning">{title}</span>
          {subtitle && (
            <span className="index-row-readings lexicon-tile-sub" lang={subtitleLang}>
              {subtitle}
            </span>
          )}
          {summary && <span className="lexicon-tile-summary">{summary}</span>}
        </div>

        {hasFooter && (
          <div className="lexicon-tile-foot">
            {footerStart}
            {footerEnd && <span className="lexicon-tile-foot-meta">{footerEnd}</span>}
          </div>
        )}
      </Link>
    </li>
  );
}
