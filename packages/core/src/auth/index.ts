import type { components } from "../api/schema.js";

export type GlobalRole = "user" | "curator" | "admin";

export type Capability =
  | "lexicon.read"
  | "lexicon.write"
  | "lexicon.sync"
  | "jobs.read"
  | "jobs.cancel"
  | "admin.users"
  | "admin.invites";

export type RegistrationMode = components["schemas"]["AuthStatusDTO"]["registrationMode"];
export type AuthStatus = components["schemas"]["AuthStatusDTO"];
export type AuthenticatedUser = components["schemas"]["AuthenticatedUserDTO"];
export type AuthSession = components["schemas"]["AuthSessionDTO"];
export type MeProfile = components["schemas"]["MeProfileDTO"];
export type SessionItem = components["schemas"]["SessionDTO"];
export type SessionList = components["schemas"]["ListSessionsOutputBody"];
export type ChangePasswordResult = components["schemas"]["ChangePasswordDTO"];
export type AdminUser = components["schemas"]["AdminUserDTO"];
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
