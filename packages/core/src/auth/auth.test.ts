import { describe, expect, it } from "vitest";
import {
  AVATAR_TONES,
  buildInvitePath,
  buildResetPath,
  CAPABILITIES,
  canEditLexicon,
  extractAvatarInitials,
  formatTtlDuration,
  hasCapability,
  isAdmin,
  parseFragmentToken,
  resolveAuthGate,
  resolveAvatarTone,
  validateReturnPath,
} from "./index.js";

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
});
