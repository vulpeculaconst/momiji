import "./auth.css";
import { parseFragmentToken } from "@momiji/core/auth";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useEffect, useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useNavigate } from "react-router";
import { apiClient } from "../../lib/api";
import { useToast } from "../../ui";
import { clearUserQueries, ME_QUERY_KEY } from "./AuthProvider";
import { FieldErrorText, FormErrorBanner, hasFieldError } from "./FormFeedback";

export function ResetPasswordPage() {
  const { t } = useTranslation("auth");
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const toast = useToast();

  const headingId = useId();
  const tokenId = useId();
  const tokenErrId = useId();
  const newPasswordId = useId();
  const newPasswordErrId = useId();
  const confirmPasswordId = useId();

  const [token, setToken] = useState(() =>
    typeof window !== "undefined" ? (parseFragmentToken(window.location.hash) ?? "") : "",
  );
  const [tokenScrubbed, setTokenScrubbed] = useState(false);
  const [newPassword, setNewPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [mismatchError, setMismatchError] = useState<string | null>(null);

  useEffect(() => {
    document.title = t("reset.meta_title");
  }, [t]);

  useEffect(() => {
    if (typeof window === "undefined") {
      return;
    }
    const fromHash = parseFragmentToken(window.location.hash);
    if (fromHash) {
      setToken(fromHash);
      setTokenScrubbed(true);
      window.history.replaceState(
        window.history.state,
        "",
        `${window.location.pathname}${window.location.search}`,
      );
    }
  }, []);

  const resetMutation = useMutation({
    mutationFn: () =>
      apiClient.auth.confirmPasswordReset({
        token: token.trim(),
        newPassword,
      }),
    onSuccess: async () => {
      clearUserQueries(queryClient);
      queryClient.setQueryData(ME_QUERY_KEY, null);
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

  return (
    <section className="auth-folio" aria-labelledby={headingId}>
      <div className="auth-card">
        <div className="auth-card-head">
          <span className="eyebrow">{t("reset.eyebrow")}</span>
          <h1 id={headingId}>{t("reset.title")}</h1>
          <p className="hero-lead">{t("reset.lead")}</p>
        </div>

        {tokenScrubbed && (
          <div className="auth-alert auth-alert-info" role="status">
            <span>{t("reset.token_ready_note")}</span>
          </div>
        )}

        <FormErrorBanner
          error={resetMutation.error}
          inlineMessage={mismatchError}
          highlightedFields={["token", "newPassword"]}
        />

        <form className="auth-form" onSubmit={handleSubmit}>
          <div className="field-stack">
            <label className="field-label" htmlFor={tokenId}>
              {t("fields.reset_token")}
            </label>
            <input
              id={tokenId}
              type="text"
              className="field-control"
              autoComplete="one-time-code"
              required
              aria-invalid={hasFieldError(resetMutation.error, "token") || undefined}
              aria-describedby={
                hasFieldError(resetMutation.error, "token") ? tokenErrId : undefined
              }
              value={token}
              onChange={(e) => setToken(e.target.value)}
            />
            <FieldErrorText id={tokenErrId} error={resetMutation.error} field="token" />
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
              aria-invalid={hasFieldError(resetMutation.error, "newPassword") || undefined}
              aria-describedby={
                hasFieldError(resetMutation.error, "newPassword") ? newPasswordErrId : undefined
              }
              value={newPassword}
              onChange={(e) => setNewPassword(e.target.value)}
            />
            <FieldErrorText id={newPasswordErrId} error={resetMutation.error} field="newPassword" />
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
            <button type="submit" className="btn btn-primary" disabled={resetMutation.isPending}>
              {t("actions.reset_password")}
            </button>
          </div>
        </form>

        <div className="auth-footer-links">
          <Link className="auth-footer-link" to="/login">
            {t("reset.login_link")}
          </Link>
        </div>
      </div>
    </section>
  );
}
