export interface BuildInfo {
  readonly version: string;
  readonly commit?: string;
  readonly buildDate?: string;
}

const SEMVER_PREFIX_RE = /^v?(\d+\.\d+\.\d+(?:[-+].+)?)$/;

export function normalizeVersion(raw: string | undefined): string {
  const trimmed = raw?.trim() ?? "";
  if (!trimmed) {
    return "dev";
  }
  const match = SEMVER_PREFIX_RE.exec(trimmed);
  return match?.[1] ?? trimmed;
}

export function formatVersion(info: BuildInfo): string {
  const normalized = normalizeVersion(info.version);
  if (SEMVER_PREFIX_RE.test(normalized)) {
    return `v${normalized}`;
  }
  return normalized;
}

export function formatBuildDetails(info: BuildInfo): string {
  const label = formatVersion(info);
  const parts: string[] = [];

  const commit = info.commit?.trim() ?? "";
  if (commit && commit !== "unknown") {
    const shortCommit = commit.length > 7 ? commit.slice(0, 7) : commit;
    parts.push(shortCommit);
  }

  const buildDate = info.buildDate?.trim() ?? "";
  if (buildDate && buildDate !== "unknown") {
    parts.push(buildDate);
  }

  return parts.length > 0 ? `${label} (${parts.join(", ")})` : label;
}
