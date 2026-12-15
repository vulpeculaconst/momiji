import "./AlertBanner.css";
import { ApiError, type ValidationIssue } from "@momiji/core/api";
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

export interface ResolvedFieldErrors {
  isValidation: boolean;
  issues: readonly ValidationIssue[];
  unhighlightedIssues: readonly ValidationIssue[];
  byField: Readonly<Record<string, ValidationIssue>>;
  bannerSuppressed: boolean;
}

function readErrorIssues(error: unknown): {
  issues: readonly ValidationIssue[];
  isValidation: boolean;
} {
  if (error instanceof ApiError) {
    return {
      issues: error.issues,
      isValidation: error.code === "validation.failed" || error.isValidationError,
    };
  }
  if (Array.isArray(error)) {
    const valid = error.filter(
      (item): item is ValidationIssue =>
        Boolean(item) && typeof item === "object" && typeof item.code === "string",
    );
    return { issues: valid, isValidation: valid.length > 0 };
  }
  return { issues: [], isValidation: false };
}

/**
 * Pure helper returning the first `ValidationIssue` matching `field` from an `ApiError`
 * or `ValidationIssue[]`.
 */
export function extractFieldError(error: unknown, field: string): ValidationIssue | undefined {
  if (!field) {
    return undefined;
  }
  if (error instanceof ApiError) {
    return error.issueFor(field);
  }
  const { issues } = readErrorIssues(error);
  return issues.find((issue) => issue.field === field);
}

/** Reports whether `error` carries a validation issue for `field`. */
export function hasApiFieldError(error: unknown, field: string): boolean {
  return Boolean(extractFieldError(error, field));
}

/**
 * Partitions 422 validation issues into a per-field lookup map and remaining banner issues
 * (excluding any fields already rendered inline via `highlightedFields`).
 */
export function resolveFieldErrors(
  error: unknown,
  highlightedFields?: readonly string[],
): ResolvedFieldErrors {
  const { issues, isValidation } = readErrorIssues(error);
  const byField: Record<string, ValidationIssue> = {};
  for (const issue of issues) {
    if (issue.field && byField[issue.field] === undefined) {
      byField[issue.field] = issue;
    }
  }
  const highlightedSet = highlightedFields ? new Set(highlightedFields) : null;
  const unhighlightedIssues =
    isValidation && highlightedSet
      ? issues.filter((issue) => !issue.field || !highlightedSet.has(issue.field))
      : issues;
  const bannerSuppressed = isValidation && issues.length > 0 && unhighlightedIssues.length === 0;

  return {
    isValidation,
    issues,
    unhighlightedIssues,
    byField,
    bannerSuppressed,
  };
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
