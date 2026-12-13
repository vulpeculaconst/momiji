import "./auth.css";
import { parseFragmentToken } from "@momiji/core/auth";
import { useMutation } from "@tanstack/react-query";
import { type FormEvent, useEffect, useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, Navigate } from "react-router";
import { apiClient } from "../../lib/api";
import { useAuth } from "./AuthProvider";
import { FieldErrorText, FormErrorBanner, hasFieldError } from "./FormFeedback";

export function RegisterPage() {
  const { t } = useTranslation("auth");
  const { status, user, applySession } = useAuth();

  const headingId = useId();
  const usernameId = useId();
  const usernameHintId = useId();
  const usernameErrId = useId();
  const displayNameId = useId();
  const displayNameErrId = useId();
  const emailId = useId();
  const emailErrId = useId();
  const passwordId = useId();
  const passwordErrId = useId();
  const inviteTokenId = useId();
  const inviteTokenErrId = useId();

  const [inviteToken, setInviteToken] = useState(() =>
    typeof window !== "undefined" ? (parseFragmentToken(window.location.hash) ?? "") : "",
  );
  const [tokenScrubbed, setTokenScrubbed] = useState(false);
  const [username, setUsername] = useState("");
  const [displayName, setDisplayName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");

  useEffect(() => {
    document.title = t("register.meta_title");
  }, [t]);

  useEffect(() => {
    if (typeof window === "undefined") {
      return;
    }
    const fromHash = parseFragmentToken(window.location.hash);
    if (fromHash) {
      setInviteToken(fromHash);
      setTokenScrubbed(true);
      window.history.replaceState(
        window.history.state,
        "",
        `${window.location.pathname}${window.location.search}`,
      );
    }
  }, []);

  const registerMutation = useMutation({
    mutationFn: () =>
      apiClient.auth.register({
        username: username.trim(),
        password,
        clientType: "web",
        ...(displayName.trim() ? { displayName: displayName.trim() } : {}),
        ...(email.trim() ? { email: email.trim() } : {}),
        ...(status?.registrationMode === "invite" ? { inviteToken: inviteToken.trim() } : {}),
      }),
    onSuccess: async (session) => {
      await applySession(session);
    },
  });

  if (status?.setupRequired) {
    return <Navigate to="/setup" replace />;
  }

  if (user) {
    return <Navigate to={user.mustChangePassword ? "/account/password-required" : "/"} replace />;
  }

  if (status?.registrationMode === "closed") {
    return (
      <section className="auth-folio" aria-labelledby={headingId}>
        <div className="auth-card">
          <div className="auth-card-head">
            <span className="eyebrow">{t("register.eyebrow")}</span>
            <h1 id={headingId}>{t("register.closed_title")}</h1>
            <p className="hero-lead">{t("register.closed_body")}</p>
          </div>
          <div className="auth-footer-links">
            <Link className="auth-footer-link" to="/login">
              {t("register.login_link")}
            </Link>
          </div>
        </div>
      </section>
    );
  }

  const isInviteMode = status?.registrationMode === "invite";

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    registerMutation.mutate();
  };

  return (
    <section className="auth-folio" aria-labelledby={headingId}>
      <div className="auth-card">
        <div className="auth-card-head">
          <span className="eyebrow">{t("register.eyebrow")}</span>
          <h1 id={headingId}>
            {isInviteMode ? t("register.title_invite") : t("register.title_open")}
          </h1>
          <p className="hero-lead">
            {isInviteMode ? t("register.lead_invite") : t("register.lead_open")}
          </p>
        </div>

        {tokenScrubbed && (
          <div className="auth-alert auth-alert-info" role="status">
            <span>{t("register.token_ready_note")}</span>
          </div>
        )}

        <FormErrorBanner
          error={registerMutation.error}
          highlightedFields={
            isInviteMode
              ? ["inviteToken", "username", "displayName", "email", "password"]
              : ["username", "displayName", "email", "password"]
          }
        />

        <form className="auth-form" onSubmit={handleSubmit}>
          {isInviteMode && (
            <div className="field-stack">
              <label className="field-label" htmlFor={inviteTokenId}>
                {t("fields.invite_token")}
              </label>
              <input
                id={inviteTokenId}
                type="text"
                className="field-control"
                autoComplete="one-time-code"
                required
                aria-invalid={hasFieldError(registerMutation.error, "inviteToken") || undefined}
                aria-describedby={
                  hasFieldError(registerMutation.error, "inviteToken")
                    ? inviteTokenErrId
                    : undefined
                }
                value={inviteToken}
                onChange={(e) => setInviteToken(e.target.value)}
              />
              <FieldErrorText
                id={inviteTokenErrId}
                error={registerMutation.error}
                field="inviteToken"
              />
            </div>
          )}

          <div className="field-stack">
            <label className="field-label" htmlFor={usernameId}>
              {t("fields.username")}
            </label>
            <input
              id={usernameId}
              type="text"
              className="field-control"
              autoComplete="username"
              required
              aria-invalid={hasFieldError(registerMutation.error, "username") || undefined}
              aria-describedby={
                hasFieldError(registerMutation.error, "username")
                  ? `${usernameHintId} ${usernameErrId}`
                  : usernameHintId
              }
              value={username}
              onChange={(e) => setUsername(e.target.value)}
            />
            <span id={usernameHintId} className="field-hint">
              {t("fields.username_hint")}
            </span>
            <FieldErrorText id={usernameErrId} error={registerMutation.error} field="username" />
          </div>

          <div className="field-stack">
            <label className="field-label" htmlFor={displayNameId}>
              {t("fields.display_name_optional")}
            </label>
            <input
              id={displayNameId}
              type="text"
              className="field-control"
              autoComplete="name"
              aria-invalid={hasFieldError(registerMutation.error, "displayName") || undefined}
              aria-describedby={
                hasFieldError(registerMutation.error, "displayName") ? displayNameErrId : undefined
              }
              value={displayName}
              onChange={(e) => setDisplayName(e.target.value)}
            />
            <FieldErrorText
              id={displayNameErrId}
              error={registerMutation.error}
              field="displayName"
            />
          </div>

          <div className="field-stack">
            <label className="field-label" htmlFor={emailId}>
              {t("fields.email_optional")}
            </label>
            <input
              id={emailId}
              type="email"
              className="field-control"
              autoComplete="email"
              aria-invalid={hasFieldError(registerMutation.error, "email") || undefined}
              aria-describedby={
                hasFieldError(registerMutation.error, "email") ? emailErrId : undefined
              }
              value={email}
              onChange={(e) => setEmail(e.target.value)}
            />
            <FieldErrorText id={emailErrId} error={registerMutation.error} field="email" />
          </div>

          <div className="field-stack">
            <label className="field-label" htmlFor={passwordId}>
              {t("fields.password")}
            </label>
            <input
              id={passwordId}
              type="password"
              className="field-control"
              autoComplete="new-password"
              required
              aria-invalid={hasFieldError(registerMutation.error, "password") || undefined}
              aria-describedby={
                hasFieldError(registerMutation.error, "password") ? passwordErrId : undefined
              }
              value={password}
              onChange={(e) => setPassword(e.target.value)}
            />
            <FieldErrorText id={passwordErrId} error={registerMutation.error} field="password" />
          </div>

          <div className="auth-actions">
            <button type="submit" className="btn btn-primary" disabled={registerMutation.isPending}>
              {t("actions.register")}
            </button>
          </div>
        </form>

        <div className="auth-footer-links">
          <Link className="auth-footer-link" to="/login">
            {t("register.login_link")}
          </Link>
        </div>
      </div>
    </section>
  );
}
