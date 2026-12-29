import "./EntryRow.css";
import type { EntityKind } from "@momiji/core/lexicon";
import type {
  AriaAttributes,
  AriaRole,
  KeyboardEventHandler,
  MouseEventHandler,
  ReactNode,
  Ref,
} from "react";
import { Link } from "react-router";
import { EntityStamp } from "../EntityStamp/EntityStamp";

export type EntryRowDensity = "default" | "compact";
export type EntryRowAlign = "start" | "center";

export interface EntryRowProps {
  /** Destination route when rendering the row as a router `<Link>`. */
  to?: string;
  /** Explicit element mode (`"link"` requires `to`). Defaults to `"link"` if `to` is set, `"button"` if `onClick` or `role="option"` is set, otherwise `"div"`. */
  as?: "div" | "link" | "button";
  ref?: Ref<HTMLElement>;
  id?: string;
  role?: AriaRole;
  tabIndex?: number;
  disabled?: boolean;
  onClick?: MouseEventHandler<HTMLElement>;
  onMouseEnter?: MouseEventHandler<HTMLElement>;
  onKeyDown?: KeyboardEventHandler<HTMLElement>;
  "aria-label"?: string;
  "aria-selected"?: boolean;
  "aria-current"?: AriaAttributes["aria-current"];
  density?: EntryRowDensity;
  align?: EntryRowAlign;
  interactive?: boolean;
  active?: boolean;
  entity?: EntityKind;
  entitySeal?: boolean;
  className?: string;
  leadingSlot?: ReactNode;
  emblem?: ReactNode;
  title: ReactNode;
  titleBadges?: ReactNode;
  subtitle?: ReactNode;
  subtitleLang?: string;
  summary?: ReactNode;
  footerSlot?: ReactNode;
  meta?: ReactNode;
  trailingSlot?: ReactNode;
}

/**
 * Standardized Tatsutagawa Folio row grammar shared across Lexicon, Spotlight,
 * Quick-Add, and Decks with fixed leading emblem, top-anchored controls, and
 * container-responsive metadata placement.
 */
export function EntryRow({
  to,
  as,
  ref,
  id,
  role,
  tabIndex,
  disabled,
  onClick,
  onMouseEnter,
  onKeyDown,
  "aria-label": ariaLabel,
  "aria-selected": ariaSelected,
  "aria-current": ariaCurrent,
  density = "default",
  align = "start",
  interactive,
  active = false,
  entity,
  entitySeal = false,
  className,
  leadingSlot,
  emblem,
  title,
  titleBadges,
  subtitle,
  subtitleLang,
  summary,
  footerSlot,
  meta,
  trailingSlot,
}: EntryRowProps) {
  const resolvedAs =
    as ?? (to !== undefined ? "link" : onClick || role === "option" ? "button" : "div");
  const isInteractive = interactive ?? (resolvedAs === "link" || resolvedAs === "button");

  const classes = ["entry-row", isInteractive ? "entry-row--interactive" : undefined, className]
    .filter(Boolean)
    .join(" ");

  const hasMetaContent = meta !== undefined && meta !== null && meta !== false;
  const showEntitySeal = entity !== undefined && entitySeal;

  const innerContent = (
    <>
      {leadingSlot !== undefined && leadingSlot !== null && leadingSlot !== false && (
        <span className="entry-row-leading">{leadingSlot}</span>
      )}{" "}
      {emblem !== undefined && emblem !== null && emblem !== false && (
        <span className="entry-row-emblem">{emblem}</span>
      )}{" "}
      <span className="entry-row-content">
        <span className="entry-row-body">
          <span className="entry-row-title-row">
            <span className="entry-row-title">{title}</span>
            {titleBadges !== undefined && titleBadges !== null && titleBadges !== false && (
              <>
                {" "}
                <span className="entry-row-title-badges">{titleBadges}</span>
              </>
            )}
          </span>
          {subtitle !== undefined && subtitle !== null && subtitle !== false && (
            <>
              {" "}
              <span className="entry-row-subtitle" lang={subtitleLang}>
                {subtitle}
              </span>
            </>
          )}
          {summary !== undefined && summary !== null && summary !== false && (
            <>
              {" "}
              <span className="entry-row-summary">{summary}</span>
            </>
          )}
          {footerSlot !== undefined && footerSlot !== null && footerSlot !== false && (
            <>
              {" "}
              <span className="entry-row-footer">{footerSlot}</span>
            </>
          )}
        </span>
        {(hasMetaContent || showEntitySeal) && (
          <>
            {" "}
            <span className="entry-row-meta">
              {hasMetaContent && meta}
              {showEntitySeal && (
                <>
                  {" "}
                  <span className="entry-row-entity-seal">
                    <EntityStamp kind={entity} size="sm" />
                  </span>
                </>
              )}
            </span>
          </>
        )}
      </span>
      {trailingSlot !== undefined && trailingSlot !== null && trailingSlot !== false && (
        <>
          {" "}
          <span className="entry-row-trailing">{trailingSlot}</span>
        </>
      )}
    </>
  );

  const sharedDataProps = {
    id,
    role,
    tabIndex,
    "aria-label": ariaLabel,
    "aria-selected": ariaSelected,
    "aria-current": ariaCurrent,
    "data-density": density,
    "data-align": align,
    "data-interactive": isInteractive ? "true" : undefined,
    "data-active": active ? "true" : undefined,
    "data-entity": entity,
    className: classes,
    onMouseEnter,
    onKeyDown,
  };

  if (resolvedAs === "link" && to !== undefined) {
    return (
      <Link ref={ref as Ref<HTMLAnchorElement>} to={to} onClick={onClick} {...sharedDataProps}>
        {innerContent}
      </Link>
    );
  }

  if (resolvedAs === "button") {
    return (
      <button
        ref={ref as Ref<HTMLButtonElement>}
        type="button"
        disabled={disabled}
        onClick={onClick}
        {...sharedDataProps}
      >
        {innerContent}
      </button>
    );
  }

  return (
    <div ref={ref as Ref<HTMLDivElement>} {...sharedDataProps}>
      {innerContent}
    </div>
  );
}
