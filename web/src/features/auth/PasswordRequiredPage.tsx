import { authKeys } from "@momiji/core/auth";
import { useApiClient, useApiFieldError, useAuth } from "@momiji/react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useState } from "react";
import { useTranslation } from "react-i18next";
import { Navigate } from "react-router";
import { useDocumentTitle } from "../../lib/useDocumentTitle";
import { ApiErrorBanner, Button, FormField, useToast } from "../../ui";
import { AuthFolioCard } from "./AuthFolioCard";

export function PasswordRequiredPage() {
  const { t } = useTranslation("auth");
  const apiClient = useApiClient();
  const { user, logout } = useAuth();
  const queryClient = useQueryClient();
  const toast = useToast();
  const getFieldError = useApiFieldError("auth");

  const [currentPassword, setCurrentPassword] = useState("");
  const [newPassword, setNewPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [mismatchError, setMismatchError] = useState<string | null>(null);

  useDocumentTitle(t("password_required.meta_title"));

  const changeMutation = useMutation({
    mutationFn: () =>
      apiClient.me.changePassword({
        currentPassword,
        newPassword,
      }),
    onSuccess: async (res) => {
      queryClient.setQueryData(authKeys.me, res.user);
      await queryClient.invalidateQueries({ queryKey: authKeys.me });
      toast.show(t("account.password_saved"), "success");
    },
  });

  if (user && !user.mustChangePassword) {
    return <Navigate to="/" replace />;
  }

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (newPassword !== confirmPassword) {
      setMismatchError(t("account.password_mismatch"));
      return;
    }
    setMismatchError(null);
    changeMutation.mutate();
  };

  const currentPasswordError = getFieldError(changeMutation.error, "currentPassword");
  const newPasswordError = getFieldError(changeMutation.error, "newPassword");

  return (
    <AuthFolioCard
      eyebrow={t("password_required.eyebrow")}
      title={t("password_required.title")}
      lead={t("password_required.lead")}
    >
      <ApiErrorBanner
        error={changeMutation.error}
        namespace="auth"
        inlineMessage={mismatchError}
        highlightedFields={["currentPassword", "newPassword"]}
      />

      <form className="auth-form" onSubmit={handleSubmit}>
        <FormField error={currentPasswordError}>
          <FormField.Label>{t("fields.current_password")}</FormField.Label>
          <FormField.Input
            type="password"
            autoComplete="current-password"
            required
            value={currentPassword}
            onChange={(e) => setCurrentPassword(e.target.value)}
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
          <Button type="submit" variant="primary" disabled={changeMutation.isPending}>
            {t("actions.update_password")}
          </Button>
          <Button variant="ghost" onClick={() => void logout()}>
            {t("password_required.sign_out")}
          </Button>
        </div>
      </form>
    </AuthFolioCard>
  );
}
