import type { AdminConfigDTO } from "@momiji/core/api";
import type { AdminUser } from "@momiji/core/auth";
import { describe, expect, it } from "vitest";
import {
  ADMIN_USERS_QUERY_KEY,
  buildDirtyUserPatch,
  buildResetTtlOptions,
  RESET_TTL_PRESETS,
} from "./adminUsersPatch";

function makeAdminUser(overrides: Partial<AdminUser> = {}): AdminUser {
  return {
    id: "usr_2",
    username: "kenji",
    displayName: "Kenji Mori",
    email: "kenji@example.edu",
    globalRole: "curator",
    mustChangePassword: false,
    disabledAt: undefined,
    createdAt: "2026-12-13T00:00:00Z",
    updatedAt: "2026-12-13T00:00:00Z",
    ...overrides,
  };
}

const mockTranslate = (key: string, params?: { duration: string }) =>
  params ? `${key}:${params.duration}` : key;

describe("adminUsersPatch", () => {
  it("exports stable query key and TTL presets", () => {
    expect(ADMIN_USERS_QUERY_KEY).toEqual(["admin", "users"]);
    expect(RESET_TTL_PRESETS.map((p) => p.seconds)).toEqual([900, 3600, 86_400, 604_800]);
  });

  describe("buildDirtyUserPatch", () => {
    it("returns an empty patch when nothing changed (even with surrounding whitespace)", () => {
      const target = makeAdminUser();
      const patch = buildDirtyUserPatch(target, {
        displayName: "  Kenji Mori  ",
        email: " kenji@example.edu ",
        role: "curator",
        mustChange: false,
        disabled: false,
      });

      expect(patch).toEqual({});
    });

    it("includes only modified fields and normalizes cleared email to null", () => {
      const target = makeAdminUser();
      const patch = buildDirtyUserPatch(target, {
        displayName: "Kenji M.",
        email: "   ",
        role: "admin",
        mustChange: true,
        disabled: true,
      });

      expect(patch).toEqual({
        displayName: "Kenji M.",
        email: null,
        globalRole: "admin",
        mustChangePassword: true,
        disabled: true,
      });
    });

    it("treats undefined displayName/email as empty string baseline", () => {
      const target = makeAdminUser({ displayName: undefined, email: undefined });
      expect(
        buildDirtyUserPatch(target, {
          displayName: "",
          email: "",
          role: "curator",
          mustChange: false,
          disabled: false,
        }),
      ).toEqual({});

      expect(
        buildDirtyUserPatch(target, {
          displayName: "Kenji",
          email: "kenji@example.edu",
          role: "curator",
          mustChange: false,
          disabled: false,
        }),
      ).toEqual({
        displayName: "Kenji",
        email: "kenji@example.edu",
      });
    });

    it("handles clearing disabledAt back to enabled", () => {
      const target = makeAdminUser({ disabledAt: "2026-12-14T00:00:00Z" });
      expect(
        buildDirtyUserPatch(target, {
          displayName: "Kenji Mori",
          email: "kenji@example.edu",
          role: "curator",
          mustChange: false,
          disabled: false,
        }),
      ).toEqual({ disabled: false });
    });
  });

  describe("buildResetTtlOptions", () => {
    it("returns default plus all presets when config is not loaded", () => {
      expect(buildResetTtlOptions(undefined, mockTranslate)).toEqual([
        { value: "", label: "admin_users.ttl_default" },
        { value: "900", label: "admin_users.ttl_15m" },
        { value: "3600", label: "admin_users.ttl_1h" },
        { value: "86400", label: "admin_users.ttl_24h" },
        { value: "604800", label: "admin_users.ttl_7d" },
      ]);
    });

    it("filters presets above maxSeconds, deduplicates defaultSeconds, and appends custom maxSeconds", () => {
      const config: AdminConfigDTO = {
        resetLinkDefaultTtlSeconds: 1800,
        resetLinkMaxTtlSeconds: 172_800,
        inviteDefaultTtlSeconds: 604_800,
        registrationMode: "invite",
      };

      expect(buildResetTtlOptions(config, mockTranslate)).toEqual([
        { value: "", label: "admin_users.ttl_default_value:30m" },
        { value: "900", label: "admin_users.ttl_15m" },
        { value: "3600", label: "admin_users.ttl_1h" },
        { value: "86400", label: "admin_users.ttl_24h" },
        { value: "172800", label: "2d" },
      ]);
    });

    it("does not duplicate defaultSeconds or maxSeconds when they match a preset", () => {
      const config: AdminConfigDTO = {
        resetLinkDefaultTtlSeconds: 3600,
        resetLinkMaxTtlSeconds: 86_400,
        inviteDefaultTtlSeconds: 604_800,
        registrationMode: "invite",
      };

      expect(buildResetTtlOptions(config, mockTranslate)).toEqual([
        { value: "", label: "admin_users.ttl_default_value:1h" },
        { value: "900", label: "admin_users.ttl_15m" },
        { value: "86400", label: "admin_users.ttl_24h" },
      ]);
    });

    it("does not append maxSeconds when maxSeconds equals defaultSeconds", () => {
      const config: AdminConfigDTO = {
        resetLinkDefaultTtlSeconds: 7200,
        resetLinkMaxTtlSeconds: 7200,
        inviteDefaultTtlSeconds: 604_800,
        registrationMode: "invite",
      };

      expect(buildResetTtlOptions(config, mockTranslate)).toEqual([
        { value: "", label: "admin_users.ttl_default_value:2h" },
        { value: "900", label: "admin_users.ttl_15m" },
        { value: "3600", label: "admin_users.ttl_1h" },
      ]);
    });
  });
});
