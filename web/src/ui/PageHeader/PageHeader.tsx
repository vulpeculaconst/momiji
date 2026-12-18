import "./PageHeader.css";
import type { ReactNode } from "react";
import { Link } from "react-router";
import { Button } from "../Button/Button";
import { Divider } from "../Divider/Divider";

export interface PageHeaderBackLink {
  to: string;
  label: string;
}

export interface PageHeaderProps {
  backLink?: PageHeaderBackLink;
  eyebrow?: ReactNode;
  title: ReactNode;
  titleJa?: string;
  titleId?: string;
  lead?: ReactNode;
  actions?: ReactNode;
  divider?: boolean;
  className?: string;
}

/**
 * Standardized editorial page header with optional back link, eyebrow, bilingual
 * Japanese sub-title, prose lead, trailing actions, and opt-in tapered divider.
 */
export function PageHeader({
  backLink,
  eyebrow,
  title,
  titleJa,
  titleId,
  lead,
  actions,
  divider = false,
  className,
}: PageHeaderProps) {
  const hasEyebrow = eyebrow !== undefined && eyebrow !== null && eyebrow !== false;
  const hasLead = lead !== undefined && lead !== null && lead !== false;
  const hasActions = actions !== undefined && actions !== null && actions !== false;
  const classes = ["momiji-page-header", className].filter(Boolean).join(" ");

  return (
    <header className={classes}>
      {backLink && (
        <div className="momiji-page-header-back-row">
          <Button
            as={Link}
            to={backLink.to}
            variant="ghost"
            size="sm"
            leadingIcon="arrow-left"
            className="momiji-page-header-back"
          >
            {backLink.label}
          </Button>
        </div>
      )}
      <div className="momiji-page-header-main">
        <div className="momiji-page-header-copy">
          {hasEyebrow && <p className="eyebrow">{eyebrow}</p>}
          <h1 id={titleId} className="momiji-page-header-title">
            <span>{title}</span>
            {titleJa && (
              <span className="heading-ja" lang="ja">
                {titleJa}
              </span>
            )}
          </h1>
          {hasLead && <p className="hero-lead prose">{lead}</p>}
        </div>
        {hasActions && <div className="momiji-page-header-actions">{actions}</div>}
      </div>
      {divider && <Divider variant="section" spacing="none" />}
    </header>
  );
}
