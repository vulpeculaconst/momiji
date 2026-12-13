import type { components } from "../api/schema.js";

export type GlobalRole = "user" | "curator" | "admin";

export const CAPABILITIES = [
  "lexicon.read",
  "lexicon.write",
  "lexicon.sync",
  "collections.publish",
  "jobs.read",
  "jobs.cancel",
  "admin.users",
  "admin.invites",
] as const;

export type Capability = (typeof CAPABILITIES)[number];

export type RegistrationMode = components["schemas"]["AuthStatusDTO"]["registrationMode"];
export type AuthStatus = components["schemas"]["AuthStatusDTO"];
export type AuthenticatedUser = components["schemas"]["AuthenticatedUserDTO"];
export type AuthSession = components["schemas"]["AuthSessionDTO"];
export type MeProfile = components["schemas"]["MeProfileDTO"];
export type SessionItem = components["schemas"]["SessionDTO"];
export type SessionList = components["schemas"]["ListSessionsOutputBody"];
export type ChangePasswordResult = components["schemas"]["ChangePasswordDTO"];
export type AdminUser = components["schemas"]["AdminUserDTO"];
export type AdminConfig = components["schemas"]["AdminConfigDTO"];
export type AdminUserList = components["schemas"]["ListAdminUsersOutputBody"];
export type AdminCreateUserResult = components["schemas"]["AdminCreateUserOutputBody"];
export type InviteItem = components["schemas"]["InviteDTO"];
export type InviteList = components["schemas"]["ListInvitesOutputBody"];
export type CreateInviteResult = components["schemas"]["CreateInviteOutputBody"];
export type GeneratedTokenLink = components["schemas"]["GeneratedTokenLinkDTO"];

export type AuthGateState = "loading" | "setup" | "login" | "password_change" | "ready";

export interface AuthGateOptions {
  /** Whether the current route is readable when MOMIJI_PUBLIC_LEXICON_READ=true. */
  isLexiconPublicRoute?: boolean;
}

const DISALLOWED_RETURN_PREFIXES = [
  "/login",
  "/register",
  "/setup",
  "/reset-password",
  "/account/password-required",
] as const;

/** Reports whether the authenticated user holds the specified capability. */
export function hasCapability(
  user: Pick<AuthenticatedUser, "capabilities"> | null | undefined,
  capability: Capability,
): boolean {
  return Boolean(user?.capabilities.includes(capability));
}

/** Reports whether the user has instance administration privileges. */
export function isAdmin(
  user: Pick<AuthenticatedUser, "globalRole" | "capabilities"> | null | undefined,
): boolean {
  if (!user) {
    return false;
  }
  return (
    user.globalRole === "admin" ||
    hasCapability(user, "admin.users") ||
    hasCapability(user, "admin.invites")
  );
}

/** Reports whether the user can edit canonical lexicon entries. */
export function canEditLexicon(
  user: Pick<AuthenticatedUser, "globalRole" | "capabilities"> | null | undefined,
): boolean {
  if (!user) {
    return false;
  }
  return (
    user.globalRole === "admin" ||
    user.globalRole === "curator" ||
    hasCapability(user, "lexicon.write")
  );
}

/** Resolves the required gate state for an application route given auth status and current user. */
export function resolveAuthGate(
  status: AuthStatus | undefined,
  user: AuthenticatedUser | null | undefined,
  options: AuthGateOptions = {},
): AuthGateState {
  if (!status) {
    return "loading";
  }
  if (status.setupRequired) {
    return "setup";
  }
  if (user) {
    return user.mustChangePassword ? "password_change" : "ready";
  }
  if (options.isLexiconPublicRoute && status.publicLexiconRead) {
    return "ready";
  }
  return "login";
}

/** Extracts a one-time invite or reset token from a URL fragment string (e.g. `#abc123`). */
export function parseFragmentToken(hash: string | null | undefined): string | null {
  if (!hash) {
    return null;
  }
  const withoutHash = hash.startsWith("#") ? hash.slice(1) : hash;
  const trimmed = withoutHash.trim();
  if (!trimmed) {
    return null;
  }
  const raw = trimmed.startsWith("token=") ? trimmed.slice("token=".length) : trimmed;
  if (!raw || /\s/.test(raw)) {
    return null;
  }
  try {
    const decoded = decodeURIComponent(raw).trim();
    if (!decoded || /\s/.test(decoded)) {
      return null;
    }
    return decoded;
  } catch {
    return null;
  }
}

/** Builds a relative password-reset SPA path placing the secret token only in the fragment. */
export function buildResetPath(token: string): string {
  return `/reset-password#${token.trim()}`;
}

/** Builds a relative registration invite SPA path placing the secret token only in the fragment. */
export function buildInvitePath(token: string): string {
  return `/register#${token.trim()}`;
}

/** Validates an internal post-login redirect target, falling back to `/` on unsafe or auth URLs. */
export function validateReturnPath(raw: string | null | undefined): string {
  if (!raw) {
    return "/";
  }
  const trimmed = raw.trim();
  if (
    !trimmed.startsWith("/") ||
    trimmed.startsWith("//") ||
    trimmed.startsWith("/\\") ||
    trimmed.includes("\\")
  ) {
    return "/";
  }
  for (let i = 0; i < trimmed.length; i++) {
    const code = trimmed.charCodeAt(i);
    if (code <= 0x1f || code === 0x7f) {
      return "/";
    }
  }
  const queryIdx = trimmed.indexOf("?");
  const hashIdx = trimmed.indexOf("#");
  let pathEnd = trimmed.length;
  if (queryIdx !== -1 && queryIdx < pathEnd) {
    pathEnd = queryIdx;
  }
  if (hashIdx !== -1 && hashIdx < pathEnd) {
    pathEnd = hashIdx;
  }
  const pathname = trimmed.slice(0, pathEnd).toLowerCase();
  if (
    DISALLOWED_RETURN_PREFIXES.some(
      (prefix) => pathname === prefix || pathname.startsWith(`${prefix}/`),
    )
  ) {
    return "/";
  }
  return trimmed;
}

export const AVATAR_TONES = [
  "vermilion",
  "indigo",
  "pine",
  "walnut",
  "ume",
  "teal",
  "terracotta",
  "slate",
] as const;

export type AvatarTone = (typeof AVATAR_TONES)[number];

const FNV_OFFSET_BASIS_32 = 0x811c9dc5;
const FNV_PRIME_32 = 0x01000193;
const CJK_KANA_RE =
  /[\u3040-\u309F\u30A0-\u30FF\u31F0-\u31FF\u3400-\u4DBF\u4E00-\u9FFF\uF900-\uFAFF\uFF65-\uFF9F\u{20000}-\u{2FA1F}]/u;

const graphemeSegmenter =
  typeof Intl !== "undefined" && typeof Intl.Segmenter === "function"
    ? new Intl.Segmenter(undefined, { granularity: "grapheme" })
    : null;

function toGraphemes(text: string): string[] {
  if (graphemeSegmenter) {
    return Array.from(graphemeSegmenter.segment(text), (part) => part.segment);
  }
  return Array.from(text);
}

/**
 * Deterministically maps a username to one of the 8 Momiji avatar pigment tones
 * using a 32-bit FNV-1a hash of the trimmed lowercase username.
 */
export function resolveAvatarTone(username: string): AvatarTone {
  const normalized = username.trim().toLowerCase();
  let hash = FNV_OFFSET_BASIS_32;
  for (let i = 0; i < normalized.length; i++) {
    hash ^= normalized.charCodeAt(i);
    hash = Math.imul(hash, FNV_PRIME_32);
  }
  return AVATAR_TONES[(hash >>> 0) % AVATAR_TONES.length] ?? "vermilion";
}

/**
 * Extracts crisp avatar initials: 1 glyph for CJK/Kana names, or 2 uppercase
 * initials for Latin names (first letter of first and last word, or first 2
 * characters for single-word names), falling back to `"?"` when empty.
 */
export function extractAvatarInitials(displayName?: string | null, username?: string): string {
  const preferred = displayName?.trim();
  const fallback = username?.trim();
  const source =
    preferred && preferred.length > 0 ? preferred : fallback && fallback.length > 0 ? fallback : "";
  if (!source) {
    return "?";
  }

  const compact = source.replace(/\s+/g, "");
  const compactGraphemes = toGraphemes(compact);
  const firstGlyph = compactGraphemes[0];
  if (!firstGlyph) {
    return "?";
  }

  if (CJK_KANA_RE.test(firstGlyph) || CJK_KANA_RE.test(source)) {
    return firstGlyph;
  }

  const words = source.split(/\s+/).filter(Boolean);
  if (words.length >= 2) {
    const firstWord = words[0] ?? "";
    const lastWord = words[words.length - 1] ?? "";
    const first = toGraphemes(firstWord)[0] ?? "";
    const last = toGraphemes(lastWord)[0] ?? "";
    const combined = `${first}${last}`.toUpperCase();
    return combined || "?";
  }

  const singleWord = words[0] ?? source;
  const twoChars = toGraphemes(singleWord).slice(0, 2).join("").toUpperCase();
  return twoChars || "?";
}

const DURATION_UNITS = [
  [86_400, "d"],
  [3_600, "h"],
  [60, "m"],
  [1, "s"],
] as const;

/**
 * Formats a duration in seconds into a compact string without trailing zero
 * components (e.g. `"30m"`, `"1d"`, `"7d"`, `"30d"`, `"1d12h"`), matching
 * Go `pkg/duration.Format`.
 */
export function formatTtlDuration(seconds: number): string {
  if (!Number.isFinite(seconds)) {
    return "0s";
  }
  const whole = Math.trunc(seconds);
  if (whole === 0) {
    return "0s";
  }
  const prefix = whole < 0 ? "-" : "";
  let remaining = Math.abs(whole);
  let out = "";
  for (const [size, suffix] of DURATION_UNITS) {
    if (remaining >= size) {
      const count = Math.floor(remaining / size);
      remaining %= size;
      out += `${count}${suffix}`;
    }
  }
  return out ? `${prefix}${out}` : "0s";
}
