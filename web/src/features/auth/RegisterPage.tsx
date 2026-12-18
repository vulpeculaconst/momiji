import { useApiFieldError } from "@momiji/react";
import { useMutation } from "@tanstack/react-query";
import { type FormEvent, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, Navigate } from "react-router";
import { apiClient } from "../../lib/api";
import { useDocumentTitle } from "../../lib/useDocumentTitle";
import { AlertBanner, ApiErrorBanner, Button, FormField } from "../../ui";
import { AuthFolioCard } from "./AuthFolioCard";
import { useAuth } from "./AuthProvider";
import { useFragmentToken } from "./useFragmentToken";

export function RegisterPage() {
  const { t } = useTranslation("auth");
  const { status, user, applySession } = useAuth();
  const getFieldError = useApiFieldError("auth");

  const { token: inviteToken, setToken: setInviteToken, tokenScrubbed } = useFragmentToken();
  const [username, setUsername] = useState("");
  const [displayName, setDisplayName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");

  useDocumentTitle(t("register.meta_title"));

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
      <AuthFolioCard
        eyebrow={t("register.eyebrow")}
        title={t("register.closed_title")}
        lead={t("register.closed_body")}
        footer={
          <Link className="auth-footer-link" to="/login">
            {t("register.login_link")}
          </Link>
        }
      />
    );
  }

  const isInviteMode = status?.registrationMode === "invite";

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    registerMutation.mutate();
  };

  const inviteTokenError = getFieldError(registerMutation.error, "inviteToken");
  const usernameError = getFieldError(registerMutation.error, "username");
  const displayNameError = getFieldError(registerMutation.error, "displayName");
  const emailError = getFieldError(registerMutation.error, "email");
  const passwordError = getFieldError(registerMutation.error, "password");

  return (
    <AuthFolioCard
      eyebrow={t("register.eyebrow")}
      title={isInviteMode ? t("register.title_invite") : t("register.title_open")}
      lead={isInviteMode ? t("register.lead_invite") : t("register.lead_open")}
      footer={
        <Link className="auth-footer-link" to="/login">
          {t("register.login_link")}
        </Link>
      }
    >
      {tokenScrubbed && (
        <AlertBanner tone="info" surface="recessed">
          {t("register.token_ready_note")}
        </AlertBanner>
      )}

      <ApiErrorBanner
        error={registerMutation.error}
        namespace="auth"
        highlightedFields={
          isInviteMode
            ? ["inviteToken", "username", "displayName", "email", "password"]
            : ["username", "displayName", "email", "password"]
        }
      />

      <form className="auth-form" onSubmit={handleSubmit}>
        {isInviteMode && (
          <FormField error={inviteTokenError}>
            <FormField.Label>{t("fields.invite_token")}</FormField.Label>
            <FormField.Input
              type="text"
              autoComplete="one-time-code"
              required
              value={inviteToken}
              onChange={(e) => setInviteToken(e.target.value)}
            />
            <FormField.Error />
          </FormField>
        )}

        <FormField hint={t("fields.username_hint")} error={usernameError}>
          <FormField.Label>{t("fields.username")}</FormField.Label>
          <FormField.Input
            type="text"
            autoComplete="username"
            required
            value={username}
            onChange={(e) => setUsername(e.target.value)}
          />
          <FormField.Hint />
          <FormField.Error />
        </FormField>

        <FormField error={displayNameError}>
          <FormField.Label>{t("fields.display_name_optional")}</FormField.Label>
          <FormField.Input
            type="text"
            autoComplete="name"
            value={displayName}
            onChange={(e) => setDisplayName(e.target.value)}
          />
          <FormField.Error />
        </FormField>

        <FormField error={emailError}>
          <FormField.Label>{t("fields.email_optional")}</FormField.Label>
          <FormField.Input
            type="email"
            autoComplete="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
          />
          <FormField.Error />
        </FormField>

        <FormField error={passwordError}>
          <FormField.Label>{t("fields.password")}</FormField.Label>
          <FormField.Input
            type="password"
            autoComplete="new-password"
            required
            value={password}
            onChange={(e) => setPassword(e.target.value)}
          />
          <FormField.Error />
        </FormField>

        <div className="auth-actions">
          <Button type="submit" variant="primary" disabled={registerMutation.isPending}>
            {t("actions.register")}
          </Button>
        </div>
      </form>
    </AuthFolioCard>
  );
}
