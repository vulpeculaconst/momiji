import "./auth.css";
import { validateReturnPath } from "@momiji/core/auth";
import { useMutation } from "@tanstack/react-query";
import { type FormEvent, useEffect, useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, Navigate, useSearchParams } from "react-router";
import { apiClient } from "../../lib/api";
import { useAuth } from "./AuthProvider";
import { FieldErrorText, FormErrorBanner, hasFieldError } from "./FormFeedback";

export function LoginPage() {
  const { t } = useTranslation("auth");
  const { status, user, applySession } = useAuth();
  const [searchParams] = useSearchParams();

  const headingId = useId();
  const identifierId = useId();
  const identifierErrId = useId();
  const passwordId = useId();
  const passwordErrId = useId();
  const labelId = useId();

  const [identifier, setIdentifier] = useState("");
  const [password, setPassword] = useState("");
  const [label, setLabel] = useState("");

  useEffect(() => {
    document.title = t("login.meta_title");
  }, [t]);

  const nextPath = validateReturnPath(searchParams.get("next"));

  const loginMutation = useMutation({
    mutationFn: () =>
      apiClient.auth.login({
        identifier: identifier.trim(),
        password,
        clientType: "web",
        ...(label.trim() ? { label: label.trim() } : {}),
      }),
    onSuccess: async (session) => {
      await applySession(session);
    },
  });

  if (status?.setupRequired) {
    return <Navigate to="/setup" replace />;
  }

  if (user) {
    return (
      <Navigate to={user.mustChangePassword ? "/account/password-required" : nextPath} replace />
    );
  }

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    loginMutation.mutate();
  };

  return (
    <section className="auth-folio" aria-labelledby={headingId}>
      <div className="auth-card">
        <div className="auth-card-head">
          <span className="eyebrow">{t("login.eyebrow")}</span>
          <h1 id={headingId}>{t("login.title")}</h1>
          <p className="hero-lead">{t("login.lead")}</p>
        </div>

        <FormErrorBanner
          error={loginMutation.error}
          highlightedFields={["identifier", "password"]}
        />

        <form className="auth-form" onSubmit={handleSubmit}>
          <div className="field-stack">
            <label className="field-label" htmlFor={identifierId}>
              {t("fields.identifier")}
            </label>
            <input
              id={identifierId}
              type="text"
              className="field-control"
              autoComplete="username"
              required
              aria-invalid={hasFieldError(loginMutation.error, "identifier") || undefined}
              aria-describedby={
                hasFieldError(loginMutation.error, "identifier") ? identifierErrId : undefined
              }
              value={identifier}
              onChange={(e) => setIdentifier(e.target.value)}
            />
            <FieldErrorText id={identifierErrId} error={loginMutation.error} field="identifier" />
          </div>

          <div className="field-stack">
            <label className="field-label" htmlFor={passwordId}>
              {t("fields.password")}
            </label>
            <input
              id={passwordId}
              type="password"
              className="field-control"
              autoComplete="current-password"
              required
              aria-invalid={hasFieldError(loginMutation.error, "password") || undefined}
              aria-describedby={
                hasFieldError(loginMutation.error, "password") ? passwordErrId : undefined
              }
              value={password}
              onChange={(e) => setPassword(e.target.value)}
            />
            <FieldErrorText id={passwordErrId} error={loginMutation.error} field="password" />
          </div>

          <div className="field-stack">
            <label className="field-label" htmlFor={labelId}>
              {t("fields.device_label")}
            </label>
            <input
              id={labelId}
              type="text"
              className="field-control"
              autoComplete="off"
              value={label}
              onChange={(e) => setLabel(e.target.value)}
            />
          </div>

          <div className="auth-actions">
            <button type="submit" className="btn btn-primary" disabled={loginMutation.isPending}>
              {t("actions.sign_in")}
            </button>
          </div>
        </form>

        <div className="auth-footer-links">
          {status?.registrationMode === "open" && (
            <Link className="auth-footer-link" to="/register">
              {t("login.register_cta")}
            </Link>
          )}
          {status?.registrationMode === "invite" && (
            <Link className="auth-footer-link" to="/register">
              {t("login.invite_cta")}
            </Link>
          )}
          {status?.registrationMode === "closed" && <p>{t("login.closed_note")}</p>}
          <p>{t("login.reset_hint")}</p>
        </div>
      </div>
    </section>
  );
}
