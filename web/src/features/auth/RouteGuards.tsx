import { type Capability, hasCapability, resolveAuthGate } from "@momiji/core/auth";
import { useId } from "react";
import { useTranslation } from "react-i18next";
import { Link, Navigate, Outlet, useLocation } from "react-router";
import { useAuth } from "./AuthProvider";
import { FormErrorBanner } from "./FormFeedback";

function AuthLoadingState() {
  const { t } = useTranslation("auth");
  return (
    <div className="auth-loading" role="status" aria-live="polite">
      <p className="loading-indicator">{t("status.loading")}</p>
    </div>
  );
}

function AuthErrorState({ error, onRetry }: { error: unknown; onRetry: () => void }) {
  const { t } = useTranslation("auth");
  const headingId = useId();
  return (
    <section className="auth-folio" aria-labelledby={headingId}>
      <div className="auth-card">
        <div className="auth-card-head">
          <h1 id={headingId}>{t("status.error_title")}</h1>
          <p className="hero-lead">{t("status.error_body")}</p>
        </div>
        <FormErrorBanner error={error} />
        <div className="auth-actions">
          <button type="button" className="btn btn-primary" onClick={onRetry}>
            {t("status.retry")}
          </button>
        </div>
      </div>
    </section>
  );
}

function buildLoginRedirect(pathname: string, search: string): string {
  const target = `${pathname}${search}`;
  return `/login?next=${encodeURIComponent(target)}`;
}

/** Redirects all application routes to `/setup` when initial setup is required. */
export function SetupGate() {
  const { status, isLoading, bootstrapError, retryAuth } = useAuth();

  if (isLoading && !status) {
    return <AuthLoadingState />;
  }
  if (bootstrapError && !status) {
    return <AuthErrorState error={bootstrapError} onRetry={() => void retryAuth()} />;
  }
  if (status?.setupRequired) {
    return <Navigate to="/setup" replace />;
  }
  return <Outlet />;
}

/** Allows `/setup` only when `setupRequired` is true; otherwise redirects home or to login. */
export function SetupOnlyRoute() {
  const { status, user, isLoading, bootstrapError, retryAuth } = useAuth();

  if (isLoading && !status) {
    return <AuthLoadingState />;
  }
  if (bootstrapError) {
    return <AuthErrorState error={bootstrapError} onRetry={() => void retryAuth()} />;
  }
  if (!status?.setupRequired) {
    return (
      <Navigate
        to={user ? (user.mustChangePassword ? "/account/password-required" : "/") : "/login"}
        replace
      />
    );
  }
  return <Outlet />;
}

/** Gates canonical lexicon and home routes on auth unless publicLexiconRead is enabled. */
export function LexiconAccessGate() {
  const { status, user, isLoading, bootstrapError, retryAuth } = useAuth();
  const location = useLocation();
  const gate = resolveAuthGate(status, user, { isLexiconPublicRoute: true });

  if (isLoading) {
    return <AuthLoadingState />;
  }
  if (bootstrapError) {
    return <AuthErrorState error={bootstrapError} onRetry={() => void retryAuth()} />;
  }
  if (gate === "setup") {
    return <Navigate to="/setup" replace />;
  }
  if (gate === "password_change") {
    return <Navigate to="/account/password-required" replace />;
  }
  if (gate === "login") {
    return <Navigate to={buildLoginRedirect(location.pathname, location.search)} replace />;
  }
  return <Outlet />;
}

/** Requires a signed-in user whose password rotation requirement is cleared. */
export function RequireAuth() {
  const { status, user, isLoading, bootstrapError, retryAuth } = useAuth();
  const location = useLocation();
  const gate = resolveAuthGate(status, user);

  if (isLoading) {
    return <AuthLoadingState />;
  }
  if (bootstrapError) {
    return <AuthErrorState error={bootstrapError} onRetry={() => void retryAuth()} />;
  }
  if (gate === "setup") {
    return <Navigate to="/setup" replace />;
  }
  if (gate === "login") {
    return <Navigate to={buildLoginRedirect(location.pathname, location.search)} replace />;
  }
  if (gate === "password_change") {
    return <Navigate to="/account/password-required" replace />;
  }
  return <Outlet />;
}

/** Allows `/account/password-required` only while authenticated with `mustChangePassword=true`. */
export function RequirePasswordChangeRoute() {
  const { status, user, isLoading, bootstrapError, retryAuth } = useAuth();
  const gate = resolveAuthGate(status, user);

  if (isLoading) {
    return <AuthLoadingState />;
  }
  if (bootstrapError) {
    return <AuthErrorState error={bootstrapError} onRetry={() => void retryAuth()} />;
  }
  if (gate === "setup") {
    return <Navigate to="/setup" replace />;
  }
  if (gate === "login") {
    return <Navigate to="/login" replace />;
  }
  if (gate !== "password_change") {
    return <Navigate to="/" replace />;
  }
  return <Outlet />;
}

/** Requires an authenticated user holding the given capability. */
export function RequireCapability({ capability }: { capability: Capability }) {
  const { status, user, isLoading, bootstrapError, retryAuth } = useAuth();
  const { t } = useTranslation(["auth", "common"]);
  const location = useLocation();
  const gate = resolveAuthGate(status, user);

  if (isLoading) {
    return <AuthLoadingState />;
  }
  if (bootstrapError) {
    return <AuthErrorState error={bootstrapError} onRetry={() => void retryAuth()} />;
  }
  if (gate === "setup") {
    return <Navigate to="/setup" replace />;
  }
  if (gate === "login") {
    return <Navigate to={buildLoginRedirect(location.pathname, location.search)} replace />;
  }
  if (gate === "password_change") {
    return <Navigate to="/account/password-required" replace />;
  }
  if (!hasCapability(user, capability)) {
    return (
      <section className="auth-folio">
        <div className="auth-card">
          <h1>{t("common:err.auth.forbidden")}</h1>
          <div className="auth-footer-links">
            <Link className="btn btn-secondary" to="/">
              {t("auth:settings.back_home")}
            </Link>
          </div>
        </div>
      </section>
    );
  }
  return <Outlet />;
}
