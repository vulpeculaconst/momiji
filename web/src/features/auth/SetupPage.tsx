import "./auth.css";
import { useMutation } from "@tanstack/react-query";
import { type FormEvent, useEffect, useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { Navigate } from "react-router";
import { apiClient } from "../../lib/api";
import { useAuth } from "./AuthProvider";
import { FieldErrorText, FormErrorBanner, hasFieldError } from "./FormFeedback";

export function SetupPage() {
  const { t } = useTranslation("auth");
  const { user, applySession } = useAuth();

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
  const tokenId = useId();
  const tokenErrId = useId();

  const [username, setUsername] = useState("");
  const [displayName, setDisplayName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [setupToken, setSetupToken] = useState("");

  useEffect(() => {
    document.title = t("setup.meta_title");
  }, [t]);

  const setupMutation = useMutation({
    mutationFn: () =>
      apiClient.auth.setup({
        username: username.trim(),
        password,
        setupToken: setupToken.trim(),
        ...(displayName.trim() ? { displayName: displayName.trim() } : {}),
        ...(email.trim() ? { email: email.trim() } : {}),
      }),
    onSuccess: async (session) => {
      await applySession(session);
    },
  });

  if (user) {
    return <Navigate to={user.mustChangePassword ? "/account/password-required" : "/"} replace />;
  }

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setupMutation.mutate();
  };

  return (
    <section className="auth-folio" aria-labelledby={headingId}>
      <div className="auth-card">
        <div className="auth-card-head">
          <span className="eyebrow">{t("setup.eyebrow")}</span>
          <h1 id={headingId}>{t("setup.title")}</h1>
          <p className="hero-lead">{t("setup.lead")}</p>
        </div>

        <FormErrorBanner
          error={setupMutation.error}
          highlightedFields={["setupToken", "username", "displayName", "email", "password"]}
        />

        <form className="auth-form" onSubmit={handleSubmit}>
          <div className="field-stack">
            <label className="field-label" htmlFor={tokenId}>
              {t("fields.setup_token")}
            </label>
            <input
              id={tokenId}
              type="text"
              className="field-control"
              autoComplete="one-time-code"
              required
              aria-invalid={hasFieldError(setupMutation.error, "setupToken") || undefined}
              aria-describedby={
                hasFieldError(setupMutation.error, "setupToken") ? tokenErrId : undefined
              }
              value={setupToken}
              onChange={(e) => setSetupToken(e.target.value)}
            />
            <FieldErrorText id={tokenErrId} error={setupMutation.error} field="setupToken" />
          </div>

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
              aria-invalid={hasFieldError(setupMutation.error, "username") || undefined}
              aria-describedby={
                hasFieldError(setupMutation.error, "username")
                  ? `${usernameHintId} ${usernameErrId}`
                  : usernameHintId
              }
              value={username}
              onChange={(e) => setUsername(e.target.value)}
            />
            <span id={usernameHintId} className="field-hint">
              {t("fields.username_hint")}
            </span>
            <FieldErrorText id={usernameErrId} error={setupMutation.error} field="username" />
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
              aria-invalid={hasFieldError(setupMutation.error, "displayName") || undefined}
              aria-describedby={
                hasFieldError(setupMutation.error, "displayName") ? displayNameErrId : undefined
              }
              value={displayName}
              onChange={(e) => setDisplayName(e.target.value)}
            />
            <FieldErrorText id={displayNameErrId} error={setupMutation.error} field="displayName" />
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
              aria-invalid={hasFieldError(setupMutation.error, "email") || undefined}
              aria-describedby={
                hasFieldError(setupMutation.error, "email") ? emailErrId : undefined
              }
              value={email}
              onChange={(e) => setEmail(e.target.value)}
            />
            <FieldErrorText id={emailErrId} error={setupMutation.error} field="email" />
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
              aria-invalid={hasFieldError(setupMutation.error, "password") || undefined}
              aria-describedby={
                hasFieldError(setupMutation.error, "password") ? passwordErrId : undefined
              }
              value={password}
              onChange={(e) => setPassword(e.target.value)}
            />
            <FieldErrorText id={passwordErrId} error={setupMutation.error} field="password" />
          </div>

          <div className="auth-actions">
            <button type="submit" className="btn btn-primary" disabled={setupMutation.isPending}>
              {t("actions.submit_setup")}
            </button>
          </div>
        </form>

        <div className="auth-footer-links">
          <p>{t("setup.token_note")}</p>
        </div>
      </div>
    </section>
  );
}
