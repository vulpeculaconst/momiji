import "./AlertBanner.css";
import type { ReactNode } from "react";
import { Icon, type IconName } from "../Icon/Icon";

export type AlertBannerTone = "error" | "info" | "success";
export type AlertBannerSurface = "default" | "recessed";

export interface AlertBannerProps {
  tone?: AlertBannerTone;
  surface?: AlertBannerSurface;
  title?: ReactNode;
  children?: ReactNode;
  issues?: readonly string[];
  action?: ReactNode;
  role?: "alert" | "status";
  icon?: IconName | false;
  className?: string;
}

function defaultIconForTone(tone: AlertBannerTone): IconName | undefined {
  if (tone === "error") {
    return "alert";
  }
  if (tone === "success") {
    return "check";
  }
  return undefined;
}

/**
 * Semantic inline banner for `error` (oxblood danger), `info` (borderless tonal well,
 * zero indigo), and `success` (pine/moss), with optional issue list and action slot.
 */
export function AlertBanner({
  tone = "info",
  surface = "default",
  title,
  children,
  issues,
  action,
  role,
  icon,
  className,
}: AlertBannerProps) {
  const issueList = issues ?? [];
  const hasTitle = title !== undefined && title !== null && title !== false;
  const hasChildren = children !== undefined && children !== null && children !== false;
  const hasAction = action !== undefined && action !== null && action !== false;

  if (!hasTitle && !hasChildren && !hasAction && issueList.length === 0) {
    return null;
  }

  const resolvedRole = role ?? (tone === "error" ? "alert" : "status");
  const resolvedIcon = icon === false ? undefined : (icon ?? defaultIconForTone(tone));
  const classes = ["momiji-alert-banner", className].filter(Boolean).join(" ");

  return (
    <div
      className={classes}
      role={resolvedRole}
      data-tone={tone}
      data-surface={tone === "info" ? surface : undefined}
    >
      <div className="momiji-alert-main">
        {resolvedIcon && <Icon name={resolvedIcon} className="icon-sm momiji-alert-icon" />}
        <div className="momiji-alert-body">
          {hasTitle && <p className="momiji-alert-title">{title}</p>}
          {hasChildren && <div className="momiji-alert-content">{children}</div>}
          {issueList.length === 1 && !hasTitle && !hasChildren ? (
            <p>{issueList[0]}</p>
          ) : (
            issueList.length > 0 && (
              <ul className="momiji-alert-issues">
                {issueList.map((issue) => (
                  <li key={issue}>{issue}</li>
                ))}
              </ul>
            )
          )}
        </div>
      </div>
      {hasAction && <div className="momiji-alert-action">{action}</div>}
    </div>
  );
}
