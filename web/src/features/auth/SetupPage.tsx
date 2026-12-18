import { useApiFieldError } from "@momiji/react";
import { useMutation } from "@tanstack/react-query";
import { type FormEvent, useState } from "react";
import { useTranslation } from "react-i18next";
import { Navigate } from "react-router";
import { apiClient } from "../../lib/api";
import { useDocumentTitle } from "../../lib/useDocumentTitle";
import { ApiErrorBanner, Button, FormField } from "../../ui";
import { AuthFolioCard } from "./AuthFolioCard";
import { useAuth } from "./AuthProvider";

export function SetupPage() {
  const { t } = useTranslation("auth");
  const { user, applySession } = useAuth();
  const getFieldError = useApiFieldError("auth");

  const [username, setUsername] = useState("");
  const [displayName, setDisplayName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [setupToken, setSetupToken] = useState("");

  useDocumentTitle(t("setup.meta_title"));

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

  const setupTokenError = getFieldError(setupMutation.error, "setupToken");
  const usernameError = getFieldError(setupMutation.error, "username");
  const displayNameError = getFieldError(setupMutation.error, "displayName");
  const emailError = getFieldError(setupMutation.error, "email");
  const passwordError = getFieldError(setupMutation.error, "password");

  return (
    <AuthFolioCard
      eyebrow={t("setup.eyebrow")}
      title={t("setup.title")}
      lead={t("setup.lead")}
      footer={<p>{t("setup.token_note")}</p>}
    >
      <ApiErrorBanner
        error={setupMutation.error}
        namespace="auth"
        highlightedFields={["setupToken", "username", "displayName", "email", "password"]}
      />

      <form className="auth-form" onSubmit={handleSubmit}>
        <FormField error={setupTokenError}>
          <FormField.Label>{t("fields.setup_token")}</FormField.Label>
          <FormField.Input
            type="text"
            autoComplete="one-time-code"
            required
            value={setupToken}
            onChange={(e) => setSetupToken(e.target.value)}
          />
          <FormField.Error />
        </FormField>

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
          <Button type="submit" variant="primary" disabled={setupMutation.isPending}>
            {t("actions.submit_setup")}
          </Button>
        </div>
      </form>
    </AuthFolioCard>
  );
}
