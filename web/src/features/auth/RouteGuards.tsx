import { type Capability, hasCapability, resolveAuthGate } from "@momiji/core/auth";
import { useTranslation } from "react-i18next";
import { Navigate, Outlet, useLocation } from "react-router";
import { Button, ButtonLink } from "../../ui";
import { AuthFolioCard } from "./AuthFolioCard";
import { useAuth } from "./AuthProvider";
import { AuthErrorBanner } from "./FormFeedback";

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
  return (
    <AuthFolioCard title={t("status.error_title")} lead={t("status.error_body")}>
      <AuthErrorBanner error={error} />
      <div className="auth-actions">
        <Button variant="primary" onClick={onRetry}>
          {t("status.retry")}
        </Button>
      </div>
    </AuthFolioCard>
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
      <AuthFolioCard
        title={t("common:err.auth.forbidden")}
        footer={
          <ButtonLink variant="secondary" to="/">
            {t("auth:settings.back_home")}
          </ButtonLink>
        }
      />
    );
  }
  return <Outlet />;
}
