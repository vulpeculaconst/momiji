import type { AdminConfigDTO, AdminPatchUserInput } from "@momiji/core/api";
import { type AdminUser, formatTtlDuration, type GlobalRole } from "@momiji/core/auth";

export const ADMIN_USERS_QUERY_KEY = ["admin", "users"] as const;

export const RESET_TTL_PRESETS = [
  { seconds: 900, key: "admin_users.ttl_15m" },
  { seconds: 3600, key: "admin_users.ttl_1h" },
  { seconds: 86_400, key: "admin_users.ttl_24h" },
  { seconds: 604_800, key: "admin_users.ttl_7d" },
] as const;

export type ResetTtlPresetKey = (typeof RESET_TTL_PRESETS)[number]["key"];

export type ResetTtlTranslationKey =
  "admin_users.ttl_default" | "admin_users.ttl_default_value" | ResetTtlPresetKey;

export interface ResetTtlOption {
  value: string;
  label: string;
}

export interface EditUserDraft {
  displayName: string;
  email: string;
  role: GlobalRole;
  mustChange: boolean;
  disabled: boolean;
}

export function buildDirtyUserPatch(target: AdminUser, next: EditUserDraft): AdminPatchUserInput {
  const patch: AdminPatchUserInput = {};
  const trimmedDisplayName = next.displayName.trim();
  if (trimmedDisplayName !== (target.displayName ?? "")) {
    patch.displayName = trimmedDisplayName;
  }
  const trimmedEmail = next.email.trim();
  const prevEmail = target.email ?? "";
  if (trimmedEmail !== prevEmail) {
    patch.email = trimmedEmail === "" ? null : trimmedEmail;
  }
  if (next.role !== target.globalRole) {
    patch.globalRole = next.role;
  }
  if (next.mustChange !== target.mustChangePassword) {
    patch.mustChangePassword = next.mustChange;
  }
  if (next.disabled !== Boolean(target.disabledAt)) {
    patch.disabled = next.disabled;
  }
  return patch;
}

export function buildResetTtlOptions(
  config: AdminConfigDTO | undefined,
  translate: (key: ResetTtlTranslationKey, params?: { duration: string }) => string,
): ResetTtlOption[] {
  const defaultLabel = config
    ? translate("admin_users.ttl_default_value", {
        duration: formatTtlDuration(config.resetLinkDefaultTtlSeconds),
      })
    : translate("admin_users.ttl_default");
  const options: ResetTtlOption[] = [{ value: "", label: defaultLabel }];

  if (!config) {
    for (const preset of RESET_TTL_PRESETS) {
      options.push({ value: String(preset.seconds), label: translate(preset.key) });
    }
    return options;
  }

  const maxSeconds = config.resetLinkMaxTtlSeconds;
  const defaultSeconds = config.resetLinkDefaultTtlSeconds;
  const keptSeconds = new Set<number>();

  for (const preset of RESET_TTL_PRESETS) {
    if (preset.seconds <= maxSeconds && preset.seconds !== defaultSeconds) {
      options.push({ value: String(preset.seconds), label: translate(preset.key) });
      keptSeconds.add(preset.seconds);
    }
  }

  if (maxSeconds > 0 && maxSeconds !== defaultSeconds && !keptSeconds.has(maxSeconds)) {
    options.push({ value: String(maxSeconds), label: formatTtlDuration(maxSeconds) });
  }

  return options;
}
