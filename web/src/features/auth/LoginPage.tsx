import { validateReturnPath } from "@momiji/core/auth";
import { useApiFieldError } from "@momiji/react";
import { useMutation } from "@tanstack/react-query";
import { type FormEvent, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, Navigate, useSearchParams } from "react-router";
import { apiClient } from "../../lib/api";
import { useDocumentTitle } from "../../lib/useDocumentTitle";
import { ApiErrorBanner, Button, FormField } from "../../ui";
import { AuthFolioCard } from "./AuthFolioCard";
import { useAuth } from "./AuthProvider";

export function LoginPage() {
  const { t } = useTranslation("auth");
  const { status, user, applySession } = useAuth();
  const [searchParams] = useSearchParams();
  const getFieldError = useApiFieldError("auth");

  const [identifier, setIdentifier] = useState("");
  const [password, setPassword] = useState("");
  const [label, setLabel] = useState("");

  useDocumentTitle(t("login.meta_title"));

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

  const identifierError = getFieldError(loginMutation.error, "identifier");
  const passwordError = getFieldError(loginMutation.error, "password");

  return (
    <AuthFolioCard
      eyebrow={t("login.eyebrow")}
      title={t("login.title")}
      lead={t("login.lead")}
      footer={
        <>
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
        </>
      }
    >
      <ApiErrorBanner
        error={loginMutation.error}
        namespace="auth"
        highlightedFields={["identifier", "password"]}
      />

      <form className="auth-form" onSubmit={handleSubmit}>
        <FormField error={identifierError}>
          <FormField.Label>{t("fields.identifier")}</FormField.Label>
          <FormField.Input
            type="text"
            autoComplete="username"
            required
            value={identifier}
            onChange={(e) => setIdentifier(e.target.value)}
          />
          <FormField.Error />
        </FormField>

        <FormField error={passwordError}>
          <FormField.Label>{t("fields.password")}</FormField.Label>
          <FormField.Input
            type="password"
            autoComplete="current-password"
            required
            value={password}
            onChange={(e) => setPassword(e.target.value)}
          />
          <FormField.Error />
        </FormField>

        <FormField>
          <FormField.Label>{t("fields.device_label")}</FormField.Label>
          <FormField.Input
            type="text"
            autoComplete="off"
            value={label}
            onChange={(e) => setLabel(e.target.value)}
          />
        </FormField>

        <div className="auth-actions">
          <Button type="submit" variant="primary" disabled={loginMutation.isPending}>
            {t("actions.sign_in")}
          </Button>
        </div>
      </form>
    </AuthFolioCard>
  );
}
