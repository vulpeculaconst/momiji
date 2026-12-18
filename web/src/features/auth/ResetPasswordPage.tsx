import { authKeys } from "@momiji/core/auth";
import { clearUserQueries, useApiClient, useApiFieldError } from "@momiji/react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useNavigate } from "react-router";
import { useDocumentTitle } from "../../lib/useDocumentTitle";
import { AlertBanner, ApiErrorBanner, Button, FormField, useToast } from "../../ui";
import { AuthFolioCard } from "./AuthFolioCard";
import { useFragmentToken } from "./useFragmentToken";

export function ResetPasswordPage() {
  const { t } = useTranslation("auth");
  const apiClient = useApiClient();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const toast = useToast();
  const getFieldError = useApiFieldError("auth");

  const { token, setToken, tokenScrubbed } = useFragmentToken();
  const [newPassword, setNewPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [mismatchError, setMismatchError] = useState<string | null>(null);

  useDocumentTitle(t("reset.meta_title"));

  const resetMutation = useMutation({
    mutationFn: () =>
      apiClient.auth.confirmPasswordReset({
        token: token.trim(),
        newPassword,
      }),
    onSuccess: async () => {
      clearUserQueries(queryClient);
      queryClient.setQueryData(authKeys.me, null);
      toast.show(t("account.password_saved"), "success");
      void navigate("/login", { replace: true });
    },
  });

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (newPassword !== confirmPassword) {
      setMismatchError(t("account.password_mismatch"));
      return;
    }
    setMismatchError(null);
    resetMutation.mutate();
  };

  const tokenError = getFieldError(resetMutation.error, "token");
  const newPasswordError = getFieldError(resetMutation.error, "newPassword");

  return (
    <AuthFolioCard
      eyebrow={t("reset.eyebrow")}
      title={t("reset.title")}
      lead={t("reset.lead")}
      footer={
        <Link className="auth-footer-link" to="/login">
          {t("reset.login_link")}
        </Link>
      }
    >
      {tokenScrubbed && (
        <AlertBanner tone="info" surface="recessed">
          {t("reset.token_ready_note")}
        </AlertBanner>
      )}

      <ApiErrorBanner
        error={resetMutation.error}
        namespace="auth"
        inlineMessage={mismatchError}
        highlightedFields={["token", "newPassword"]}
      />

      <form className="auth-form" onSubmit={handleSubmit}>
        <FormField error={tokenError}>
          <FormField.Label>{t("fields.reset_token")}</FormField.Label>
          <FormField.Input
            type="text"
            autoComplete="one-time-code"
            required
            value={token}
            onChange={(e) => setToken(e.target.value)}
          />
          <FormField.Error />
        </FormField>

        <FormField error={newPasswordError}>
          <FormField.Label>{t("fields.new_password")}</FormField.Label>
          <FormField.Input
            type="password"
            autoComplete="new-password"
            required
            value={newPassword}
            onChange={(e) => setNewPassword(e.target.value)}
          />
          <FormField.Error />
        </FormField>

        <FormField invalid={mismatchError !== null}>
          <FormField.Label>{t("fields.confirm_password")}</FormField.Label>
          <FormField.Input
            type="password"
            autoComplete="new-password"
            required
            value={confirmPassword}
            onChange={(e) => setConfirmPassword(e.target.value)}
          />
        </FormField>

        <div className="auth-actions">
          <Button type="submit" variant="primary" disabled={resetMutation.isPending}>
            {t("actions.reset_password")}
          </Button>
        </div>
      </form>
    </AuthFolioCard>
  );
}
