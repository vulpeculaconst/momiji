import "./auth.css";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useEffect, useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { Navigate } from "react-router";
import { apiClient } from "../../lib/api";
import { useToast } from "../../ui";
import { ME_QUERY_KEY, useAuth } from "./AuthProvider";
import { FieldErrorText, FormErrorBanner, hasFieldError } from "./FormFeedback";

export function PasswordRequiredPage() {
  const { t } = useTranslation("auth");
  const { user, logout } = useAuth();
  const queryClient = useQueryClient();
  const toast = useToast();

  const headingId = useId();
  const currentPasswordId = useId();
  const currentPasswordErrId = useId();
  const newPasswordId = useId();
  const newPasswordErrId = useId();
  const confirmPasswordId = useId();

  const [currentPassword, setCurrentPassword] = useState("");
  const [newPassword, setNewPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [mismatchError, setMismatchError] = useState<string | null>(null);

  useEffect(() => {
    document.title = t("password_required.meta_title");
  }, [t]);

  const changeMutation = useMutation({
    mutationFn: () =>
      apiClient.me.changePassword({
        currentPassword,
        newPassword,
      }),
    onSuccess: async (res) => {
      queryClient.setQueryData(ME_QUERY_KEY, res.user);
      await queryClient.invalidateQueries({ queryKey: ME_QUERY_KEY });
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

  return (
    <section className="auth-folio" aria-labelledby={headingId}>
      <div className="auth-card">
        <div className="auth-card-head">
          <span className="eyebrow">{t("password_required.eyebrow")}</span>
          <h1 id={headingId}>{t("password_required.title")}</h1>
          <p className="hero-lead">{t("password_required.lead")}</p>
        </div>

        <FormErrorBanner
          error={changeMutation.error}
          inlineMessage={mismatchError}
          highlightedFields={["currentPassword", "newPassword"]}
        />

        <form className="auth-form" onSubmit={handleSubmit}>
          <div className="field-stack">
            <label className="field-label" htmlFor={currentPasswordId}>
              {t("fields.current_password")}
            </label>
            <input
              id={currentPasswordId}
              type="password"
              className="field-control"
              autoComplete="current-password"
              required
              aria-invalid={hasFieldError(changeMutation.error, "currentPassword") || undefined}
              aria-describedby={
                hasFieldError(changeMutation.error, "currentPassword")
                  ? currentPasswordErrId
                  : undefined
              }
              value={currentPassword}
              onChange={(e) => setCurrentPassword(e.target.value)}
            />
            <FieldErrorText
              id={currentPasswordErrId}
              error={changeMutation.error}
              field="currentPassword"
            />
          </div>

          <div className="field-stack">
            <label className="field-label" htmlFor={newPasswordId}>
              {t("fields.new_password")}
            </label>
            <input
              id={newPasswordId}
              type="password"
              className="field-control"
              autoComplete="new-password"
              required
              aria-invalid={hasFieldError(changeMutation.error, "newPassword") || undefined}
              aria-describedby={
                hasFieldError(changeMutation.error, "newPassword") ? newPasswordErrId : undefined
              }
              value={newPassword}
              onChange={(e) => setNewPassword(e.target.value)}
            />
            <FieldErrorText
              id={newPasswordErrId}
              error={changeMutation.error}
              field="newPassword"
            />
          </div>

          <div className="field-stack">
            <label className="field-label" htmlFor={confirmPasswordId}>
              {t("fields.confirm_password")}
            </label>
            <input
              id={confirmPasswordId}
              type="password"
              className="field-control"
              autoComplete="new-password"
              required
              aria-invalid={mismatchError !== null || undefined}
              value={confirmPassword}
              onChange={(e) => setConfirmPassword(e.target.value)}
            />
          </div>

          <div className="auth-actions">
            <button type="submit" className="btn btn-primary" disabled={changeMutation.isPending}>
              {t("actions.update_password")}
            </button>
            <button type="button" className="btn btn-ghost" onClick={() => void logout()}>
              {t("password_required.sign_out")}
            </button>
          </div>
        </form>
      </div>
    </section>
  );
}
