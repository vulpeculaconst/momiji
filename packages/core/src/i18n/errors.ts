import { ApiError, type ValidationIssue } from "../api/client.js";
import { formatTtlDuration } from "../auth/index.js";

export interface ErrorTranslationLookup {
  keys: string[];
  params: Record<string, unknown>;
}

function normalizeNamespaces(featureNamespace?: string | readonly string[]): readonly string[] {
  if (!featureNamespace) {
    return [];
  }
  return typeof featureNamespace === "string" ? [featureNamespace] : featureNamespace;
}

/**
 * Resolves i18next lookup keys and interpolation params for an API or network error.
 */
export function resolveApiErrorTranslation(
  err: unknown,
  featureNamespace?: string | readonly string[],
): ErrorTranslationLookup {
  if (err instanceof ApiError) {
    const keys: string[] = [];
    for (const ns of normalizeNamespaces(featureNamespace)) {
      keys.push(`${ns}:err.${err.code}`);
    }
    keys.push(`common:err.${err.code}`, "common:err.generic");
    return { keys, params: {} };
  }

  return {
    keys: ["common:err.generic"],
    params: {},
  };
}

/**
 * Resolves i18next lookup keys and interpolation params for a 422 ValidationIssue.
 */
export function resolveValidationIssueTranslation(
  issue: ValidationIssue,
  featureNamespace?: string | readonly string[],
): ErrorTranslationLookup {
  const namespaces = normalizeNamespaces(featureNamespace);
  const keys: string[] = [];
  const params: Record<string, unknown> = { ...(issue.params ?? {}) };

  if (issue.code === "admin.reset_link.invalid_ttl") {
    const rawMaxSeconds = params.maxSeconds;
    const hasMaxSeconds =
      typeof rawMaxSeconds === "number" && Number.isFinite(rawMaxSeconds) && rawMaxSeconds > 0;
    const hasMaxDuration =
      typeof params.maxDuration === "string" && params.maxDuration.trim().length > 0;

    if (hasMaxSeconds && !hasMaxDuration) {
      params.maxDuration = formatTtlDuration(rawMaxSeconds);
    }

    if (hasMaxSeconds || hasMaxDuration) {
      for (const ns of namespaces) {
        keys.push(`${ns}:err.${issue.code}_with_max`);
      }
      keys.push(`common:err.${issue.code}_with_max`);
    }
  }

  for (const ns of namespaces) {
    keys.push(`${ns}:err.${issue.code}`);
  }
  keys.push(`common:err.${issue.code}`, "common:err.validation.invalid");
  return {
    keys,
    params,
  };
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
