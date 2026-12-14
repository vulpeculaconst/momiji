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
