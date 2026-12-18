import { describe, expect, it } from "vitest";
import { type AdminConfigDTO, ApiError } from "../api/client.js";
import {
  type AdminUser,
  AVATAR_TONES,
  adminKeys,
  authKeys,
  buildDirtyUserPatch,
  buildInvitePath,
  buildInviteTtlOptions,
  buildResetPath,
  buildResetTtlOptions,
  CAPABILITIES,
  canEditLexicon,
  extractAvatarInitials,
  formatTtlDuration,
  hasCapability,
  INVITE_TTL_PRESETS,
  type InviteItem,
  isAdmin,
  isClearableUserQuery,
  isUnauthorizedError,
  parseFragmentToken,
  RESET_TTL_PRESETS,
  resolveAuthGate,
  resolveAvatarTone,
  resolveInviteStatus,
  validateReturnPath,
} from "./index.js";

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

function makeInvite(overrides: Partial<InviteItem> = {}): InviteItem {
  return {
    id: "inv_1",
    role: "user",
    note: "",
    useCount: 0,
    createdAt: "2026-12-13T00:00:00Z",
    ...overrides,
  };
}

const mockTranslate = (key: string, params?: { duration: string }) =>
  params ? `${key}:${params.duration}` : key;

describe("@momiji/core/auth", () => {
  it("checks capabilities and role helpers cleanly", () => {
    const adminUser = {
      id: "usr_admin",
      username: "admin",
      displayName: "Admin",
      globalRole: "admin" as const,
      mustChangePassword: false,
      capabilities: ["lexicon.read", "lexicon.write", "admin.users", "admin.invites"],
    };
    const curatorUser = {
      id: "usr_curator",
      username: "curator",
      displayName: "Curator",
      globalRole: "curator" as const,
      mustChangePassword: false,
      capabilities: ["lexicon.read", "lexicon.write", "collections.publish"],
    };
    const basicUser = {
      id: "usr_basic",
      username: "reader",
      displayName: "Reader",
      globalRole: "user" as const,
      mustChangePassword: false,
      capabilities: ["lexicon.read"],
    };

    expect(CAPABILITIES).toContain("collections.publish");
    expect(hasCapability(adminUser, "admin.users")).toBe(true);
    expect(hasCapability(curatorUser, "collections.publish")).toBe(true);
    expect(hasCapability(basicUser, "collections.publish")).toBe(false);
    expect(hasCapability(basicUser, "lexicon.write")).toBe(false);
    expect(hasCapability(null, "lexicon.read")).toBe(false);

    expect(isAdmin(adminUser)).toBe(true);
    expect(isAdmin(curatorUser)).toBe(false);
    expect(isAdmin(null)).toBe(false);

    expect(canEditLexicon(adminUser)).toBe(true);
    expect(canEditLexicon(curatorUser)).toBe(true);
    expect(canEditLexicon(basicUser)).toBe(false);
  });

  it("resolves auth gate state across setup, login, forced password change, and public lexicon", () => {
    const user = {
      id: "usr_1",
      username: "akari",
      displayName: "Akari",
      globalRole: "user" as const,
      mustChangePassword: false,
      capabilities: ["lexicon.read"],
    };

    expect(resolveAuthGate(undefined, null)).toBe("loading");
    expect(
      resolveAuthGate(
        { setupRequired: true, registrationMode: "closed", publicLexiconRead: false },
        null,
      ),
    ).toBe("setup");
    expect(
      resolveAuthGate(
        { setupRequired: true, registrationMode: "closed", publicLexiconRead: true },
        user,
        { isLexiconPublicRoute: true },
      ),
    ).toBe("setup");
    expect(
      resolveAuthGate(
        { setupRequired: false, registrationMode: "invite", publicLexiconRead: false },
        null,
        { isLexiconPublicRoute: true },
      ),
    ).toBe("login");
    expect(
      resolveAuthGate(
        { setupRequired: false, registrationMode: "invite", publicLexiconRead: true },
        null,
        { isLexiconPublicRoute: true },
      ),
    ).toBe("ready");
    expect(
      resolveAuthGate(
        { setupRequired: false, registrationMode: "invite", publicLexiconRead: true },
        null,
        { isLexiconPublicRoute: false },
      ),
    ).toBe("login");
    expect(
      resolveAuthGate(
        { setupRequired: false, registrationMode: "invite", publicLexiconRead: false },
        { ...user, mustChangePassword: true },
      ),
    ).toBe("password_change");
    expect(
      resolveAuthGate(
        { setupRequired: false, registrationMode: "invite", publicLexiconRead: true },
        { ...user, mustChangePassword: true },
        { isLexiconPublicRoute: true },
      ),
    ).toBe("password_change");
    expect(
      resolveAuthGate(
        { setupRequired: false, registrationMode: "invite", publicLexiconRead: false },
        user,
      ),
    ).toBe("ready");
  });

  it("parses fragment tokens and builds fragment-only SPA links", () => {
    expect(parseFragmentToken("#abc_123-XYZ")).toBe("abc_123-XYZ");
    expect(parseFragmentToken("abc_123")).toBe("abc_123");
    expect(parseFragmentToken("#token=abc_123")).toBe("abc_123");
    expect(parseFragmentToken("#")).toBeNull();
    expect(parseFragmentToken("")).toBeNull();
    expect(parseFragmentToken("#has space")).toBeNull();
    expect(parseFragmentToken("#abc%20def")).toBeNull();
    expect(parseFragmentToken("#abc%0Adef")).toBeNull();

    expect(buildResetPath("tok_reset")).toBe("/reset-password#tok_reset");
    expect(buildInvitePath("tok_invite")).toBe("/register#tok_invite");
  });

  it("sanitizes return paths and rejects external or auth-loop URLs", () => {
    expect(validateReturnPath("/lexicon/kanji?jlpt=5#main")).toBe("/lexicon/kanji?jlpt=5#main");
    expect(validateReturnPath("//evil.example/steal")).toBe("/");
    expect(validateReturnPath("/\\evil.example")).toBe("/");
    expect(validateReturnPath("https://evil.example")).toBe("/");
    expect(validateReturnPath("/login")).toBe("/");
    expect(validateReturnPath("/Login")).toBe("/");
    expect(validateReturnPath("/register?next=/")).toBe("/");
    expect(validateReturnPath("/Register#tok")).toBe("/");
    expect(validateReturnPath("/setup")).toBe("/");
    expect(validateReturnPath("/SETUP?x=1")).toBe("/");
    expect(validateReturnPath("/reset-password")).toBe("/");
    expect(validateReturnPath("/account/password-required")).toBe("/");
    expect(validateReturnPath("/lexicon\u0000")).toBe("/");
    expect(validateReturnPath(null)).toBe("/");
  });

  it("deterministically resolves avatar tones from normalized usernames", () => {
    const toneA = resolveAvatarTone("Akari");
    const toneB = resolveAvatarTone("  akari  ");
    expect(AVATAR_TONES).toContain(toneA);
    expect(toneA).toBe(toneB);

    const seen = new Set(
      [
        "akari",
        "hana",
        "ren",
        "kenji",
        "yui",
        "sora",
        "haruto",
        "mei",
        "riku",
        "aoi",
        "momo",
        "taro",
        "admin",
        "curator",
        "reader",
        "momiji",
      ].map((name) => resolveAvatarTone(name)),
    );
    expect(seen.size).toBeGreaterThan(1);
    expect(AVATAR_TONES).toContain(resolveAvatarTone(""));
  });

  it("extracts avatar initials across Latin, CJK, Kana, surrogate pairs, and empty fallback", () => {
    expect(extractAvatarInitials("Hana Sato", "hana")).toBe("HS");
    expect(extractAvatarInitials("Hana Marie Sato", "hana")).toBe("HS");
    expect(extractAvatarInitials("akari", "akari")).toBe("AK");
    expect(extractAvatarInitials("a", "akari")).toBe("A");
    expect(extractAvatarInitials(null, "akari")).toBe("AK");
    expect(extractAvatarInitials("   ", "hana_s")).toBe("HA");
    expect(extractAvatarInitials("花子 田中", "hanako")).toBe("花");
    expect(extractAvatarInitials("  さくら ", "sakura")).toBe("さ");
    expect(extractAvatarInitials("アカリ", "akari")).toBe("ア");
    expect(extractAvatarInitials("𠮟る", "shikaru")).toBe("𠮟");
    expect(extractAvatarInitials(null, "")).toBe("?");
    expect(extractAvatarInitials("   ", "   ")).toBe("?");
  });

  it("formats TTL durations concisely to match Go pkg/duration.Format", () => {
    expect(formatTtlDuration(0)).toBe("0s");
    expect(formatTtlDuration(-0)).toBe("0s");
    expect(formatTtlDuration(Number.NaN)).toBe("0s");
    expect(formatTtlDuration(Number.POSITIVE_INFINITY)).toBe("0s");
    expect(formatTtlDuration(45)).toBe("45s");
    expect(formatTtlDuration(60)).toBe("1m");
    expect(formatTtlDuration(900)).toBe("15m");
    expect(formatTtlDuration(1800)).toBe("30m");
    expect(formatTtlDuration(3600)).toBe("1h");
    expect(formatTtlDuration(7205)).toBe("2h5s");
    expect(formatTtlDuration(86400)).toBe("1d");
    expect(formatTtlDuration(129600)).toBe("1d12h");
    expect(formatTtlDuration(604800)).toBe("7d");
    expect(formatTtlDuration(2592000)).toBe("30d");
    expect(formatTtlDuration(31536000)).toBe("365d");
    expect(formatTtlDuration(90061)).toBe("1d1h1m1s");
    expect(formatTtlDuration(-432000)).toBe("-5d");
  });

  it("exports stable authKeys, adminKeys, and TTL presets", () => {
    expect(authKeys.status).toEqual(["auth", "status"]);
    expect(authKeys.me).toEqual(["me"]);
    expect(authKeys.sessions).toEqual(["me", "sessions"]);
    expect(adminKeys.config).toEqual(["admin", "config"]);
    expect(adminKeys.users).toEqual(["admin", "users"]);
    expect(adminKeys.userList()).toEqual(["admin", "users", { q: "", role: "", status: "" }]);
    expect(adminKeys.userList({ q: "hana", role: "admin", status: "active" })).toEqual([
      "admin",
      "users",
      { q: "hana", role: "admin", status: "active" },
    ]);
    expect(adminKeys.invites).toEqual(["admin", "invites"]);
    expect(adminKeys.inviteList({ limit: 50 })).toEqual(["admin", "invites", { limit: 50 }]);
    expect(RESET_TTL_PRESETS.map((p) => p.seconds)).toEqual([900, 3600, 86_400, 604_800]);
    expect(INVITE_TTL_PRESETS.map((p) => p.seconds)).toEqual([86_400, 604_800, 2_592_000]);
  });

  it("identifies unauthorized errors and clearable user queries", () => {
    expect(
      isUnauthorizedError(
        new ApiError({ status: 401, code: "auth.unauthorized", message: "Unauthorized" }),
      ),
    ).toBe(true);
    expect(
      isUnauthorizedError(
        new ApiError({ status: 403, code: "auth.forbidden", message: "Forbidden" }),
      ),
    ).toBe(false);
    expect(
      isUnauthorizedError(new ApiError({ status: 401, code: "other.code", message: "Other" })),
    ).toBe(false);
    expect(isUnauthorizedError(new Error("boom"))).toBe(false);
    expect(isUnauthorizedError(null)).toBe(false);

    expect(isClearableUserQuery({ queryKey: ["auth", "status"] })).toBe(false);
    expect(isClearableUserQuery({ queryKey: ["me"] })).toBe(false);
    expect(isClearableUserQuery({ queryKey: ["me", "sessions"] })).toBe(true);
    expect(isClearableUserQuery({ queryKey: ["admin", "users"] })).toBe(true);
    expect(isClearableUserQuery({ queryKey: ["kanji", "list"] })).toBe(true);
  });

  it("resolves invite status across revoked, expired, exhausted, and active states", () => {
    const now = Date.parse("2026-12-15T12:00:00Z");
    expect(
      resolveInviteStatus(
        makeInvite({
          revokedAt: "2026-12-14T00:00:00Z",
          expiresAt: "2026-12-14T00:00:00Z",
          maxUses: 1,
          useCount: 1,
        }),
        now,
      ),
    ).toBe("revoked");
    expect(resolveInviteStatus(makeInvite({ expiresAt: "2026-12-15T12:00:00Z" }), now)).toBe(
      "expired",
    );
    expect(
      resolveInviteStatus(makeInvite({ expiresAt: "not-a-date", maxUses: 2, useCount: 2 }), now),
    ).toBe("exhausted");
    expect(
      resolveInviteStatus(
        makeInvite({ expiresAt: "2026-12-16T00:00:00Z", maxUses: 5, useCount: 1 }),
        now,
      ),
    ).toBe("active");
    expect(resolveInviteStatus(makeInvite({ useCount: 99 }), now)).toBe("active");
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

  describe("buildResetTtlOptions & buildInviteTtlOptions", () => {
    it("returns default plus all reset presets when config is not loaded", () => {
      expect(buildResetTtlOptions(undefined, mockTranslate)).toEqual([
        { value: "", label: "admin_users.ttl_default" },
        { value: "900", label: "admin_users.ttl_15m" },
        { value: "3600", label: "admin_users.ttl_1h" },
        { value: "86400", label: "admin_users.ttl_24h" },
        { value: "604800", label: "admin_users.ttl_7d" },
      ]);
    });

    it("filters reset presets above maxSeconds, deduplicates defaultSeconds, and appends custom maxSeconds", () => {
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

    it("builds invite TTL options and deduplicates against configured default", () => {
      expect(buildInviteTtlOptions(undefined, mockTranslate)).toEqual([
        { value: "", label: "admin_invites.ttl_default" },
        { value: "86400", label: "admin_invites.ttl_1d" },
        { value: "604800", label: "admin_invites.ttl_7d" },
        { value: "2592000", label: "admin_invites.ttl_30d" },
      ]);

      const config: AdminConfigDTO = {
        resetLinkDefaultTtlSeconds: 1800,
        resetLinkMaxTtlSeconds: 86_400,
        inviteDefaultTtlSeconds: 604_800,
        registrationMode: "invite",
      };

      expect(buildInviteTtlOptions(config, mockTranslate)).toEqual([
        { value: "", label: "admin_invites.ttl_default_value:7d" },
        { value: "86400", label: "admin_invites.ttl_1d" },
        { value: "2592000", label: "admin_invites.ttl_30d" },
      ]);
    });
  });
});
