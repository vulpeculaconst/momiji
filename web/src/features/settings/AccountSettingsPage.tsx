import "./settings.css";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useEffect, useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { apiClient } from "../../lib/api";
import { ConfirmDialog, Icon, UserAvatar, useToast } from "../../ui";
import { FieldErrorText, FormErrorBanner, hasFieldError, ME_QUERY_KEY, useAuth } from "../auth";
import { SettingsLayout, useLocaleDateFormatter } from "./SettingsShared";

const ME_SESSIONS_QUERY_KEY = ["me", "sessions"] as const;

export function AccountSettingsPage() {
  const { t } = useTranslation(["auth", "common"]);
  const { user, logout } = useAuth();
  const queryClient = useQueryClient();
  const toast = useToast();
  const formatDate = useLocaleDateFormatter();

  const headingId = useId();
  const profileHeadingId = useId();
  const passwordHeadingId = useId();
  const sessionsHeadingId = useId();

  const displayNameId = useId();
  const displayNameErrId = useId();
  const emailId = useId();
  const emailErrId = useId();
  const currentPwId = useId();
  const currentPwErrId = useId();
  const newPwId = useId();
  const newPwErrId = useId();
  const confirmPwId = useId();
  const confirmPwErrId = useId();

  const [displayName, setDisplayName] = useState(user?.displayName ?? "");
  const [email, setEmail] = useState(user?.email ?? "");
  const [profileDirty, setProfileDirty] = useState(false);
  const [currentPassword, setCurrentPassword] = useState("");
  const [newPassword, setNewPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [mismatchError, setMismatchError] = useState<string | null>(null);
  const [confirmRevokeOthers, setConfirmRevokeOthers] = useState(false);

  useEffect(() => {
    document.title = t("account.meta_title");
  }, [t]);

  useEffect(() => {
    if (user && !profileDirty) {
      setDisplayName(user.displayName ?? "");
      setEmail(user.email ?? "");
    }
  }, [user, profileDirty]);

  const sessionsQuery = useQuery({
    queryKey: ME_SESSIONS_QUERY_KEY,
    queryFn: ({ signal }) => apiClient.me.listSessions({ signal }),
  });

  const patchProfileMutation = useMutation({
    mutationFn: (vars: { displayName: string; email: string }) => {
      const trimmedEmail = vars.email.trim();
      return apiClient.me.patch({
        displayName: vars.displayName.trim(),
        email: trimmedEmail === "" ? null : trimmedEmail,
      });
    },
    onSuccess: (updated) => {
      setProfileDirty(false);
      queryClient.setQueryData(ME_QUERY_KEY, updated);
      toast.show(t("account.profile_saved"), "success");
    },
  });

  const changePasswordMutation = useMutation({
    mutationFn: (vars: { currentPassword: string; newPassword: string }) =>
      apiClient.me.changePassword({
        currentPassword: vars.currentPassword,
        newPassword: vars.newPassword,
      }),
    onSuccess: async (res) => {
      queryClient.setQueryData(ME_QUERY_KEY, res.user);
      setCurrentPassword("");
      setNewPassword("");
      setConfirmPassword("");
      toast.show(t("account.password_saved"), "success");
      await queryClient.invalidateQueries({ queryKey: ME_SESSIONS_QUERY_KEY });
    },
  });

  const revokeSessionMutation = useMutation({
    mutationFn: (sessionId: string) => apiClient.me.revokeSession(sessionId),
    onSuccess: async () => {
      toast.show(t("account.session_revoked"), "success");
      await queryClient.invalidateQueries({ queryKey: ME_SESSIONS_QUERY_KEY });
    },
  });

  const revokeOthersMutation = useMutation({
    mutationFn: () => apiClient.me.revokeOtherSessions(),
    onSuccess: async () => {
      setConfirmRevokeOthers(false);
      toast.show(t("account.sessions_others_revoked"), "success");
      await queryClient.invalidateQueries({ queryKey: ME_SESSIONS_QUERY_KEY });
    },
  });

  const handleProfileSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    patchProfileMutation.mutate({ displayName, email });
  };

  const handlePasswordSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (newPassword !== confirmPassword) {
      setMismatchError(t("admin_users.confirm_password_mismatch"));
      return;
    }
    setMismatchError(null);
    changePasswordMutation.mutate({ currentPassword, newPassword });
  };

  const sessions = sessionsQuery.data?.items ?? [];
  const otherSessionCount = sessions.filter((s) => !s.current).length;

  return (
    <SettingsLayout
      headingId={headingId}
      eyebrow={t("account.eyebrow")}
      title={t("account.title")}
      lead={t("account.lead")}
    >
      <section className="settings-section" aria-labelledby={profileHeadingId}>
        <div className="settings-section-title">
          <h2 id={profileHeadingId}>{t("account.profile_heading")}</h2>
          {user && (
            <p className="hero-lead prose">
              {t("account.profile_lead", {
                username: user.username,
                role: t(`roles.${user.globalRole}`),
              })}
            </p>
          )}
        </div>

        {user && (
          <div className="settings-profile-header">
            <UserAvatar username={user.username} displayName={user.displayName} size="lg" />
            <div className="settings-profile-meta">
              <strong className="settings-profile-name">
                {user.displayName?.trim() || user.username}
              </strong>
              <div className="settings-profile-sub">
                <span className="settings-profile-username">@{user.username}</span>
                <span aria-hidden="true">·</span>
                <span>{t(`roles.${user.globalRole}`)}</span>
              </div>
            </div>
          </div>
        )}

        <FormErrorBanner
          error={patchProfileMutation.error}
          highlightedFields={["displayName", "email"]}
        />

        <form className="settings-form" onSubmit={handleProfileSubmit}>
          <div className="field-stack">
            <label className="field-label" htmlFor={displayNameId}>
              {t("fields.display_name_optional")}
            </label>
            <input
              id={displayNameId}
              type="text"
              className="field-control"
              aria-invalid={hasFieldError(patchProfileMutation.error, "displayName") || undefined}
              aria-describedby={
                hasFieldError(patchProfileMutation.error, "displayName")
                  ? displayNameErrId
                  : undefined
              }
              value={displayName}
              onChange={(e) => {
                setProfileDirty(true);
                setDisplayName(e.target.value);
              }}
            />
            <FieldErrorText
              id={displayNameErrId}
              error={patchProfileMutation.error}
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
              aria-invalid={hasFieldError(patchProfileMutation.error, "email") || undefined}
              aria-describedby={
                hasFieldError(patchProfileMutation.error, "email") ? emailErrId : undefined
              }
              value={email}
              onChange={(e) => {
                setProfileDirty(true);
                setEmail(e.target.value);
              }}
            />
            <FieldErrorText id={emailErrId} error={patchProfileMutation.error} field="email" />
          </div>

          <div>
            <button
              type="submit"
              className="btn btn-primary"
              disabled={!profileDirty || patchProfileMutation.isPending}
              aria-busy={patchProfileMutation.isPending || undefined}
            >
              {t("actions.save_profile")}
            </button>
          </div>
        </form>
      </section>

      <section className="settings-section" aria-labelledby={passwordHeadingId}>
        <div className="settings-section-title">
          <h2 id={passwordHeadingId}>{t("account.password_heading")}</h2>
          <p className="hero-lead prose">{t("account.password_lead")}</p>
        </div>

        <FormErrorBanner
          error={changePasswordMutation.error}
          inlineMessage={mismatchError ? t("common:err.validation.failed") : null}
          highlightedFields={["currentPassword", "newPassword"]}
        />

        <form className="settings-form" onSubmit={handlePasswordSubmit}>
          <div className="field-stack">
            <label className="field-label" htmlFor={currentPwId}>
              {t("fields.current_password")}
            </label>
            <input
              id={currentPwId}
              type="password"
              className="field-control"
              autoComplete="current-password"
              required
              aria-invalid={
                hasFieldError(changePasswordMutation.error, "currentPassword") || undefined
              }
              aria-describedby={
                hasFieldError(changePasswordMutation.error, "currentPassword")
                  ? currentPwErrId
                  : undefined
              }
              value={currentPassword}
              onChange={(e) => setCurrentPassword(e.target.value)}
            />
            <FieldErrorText
              id={currentPwErrId}
              error={changePasswordMutation.error}
              field="currentPassword"
            />
          </div>

          <div className="field-stack">
            <label className="field-label" htmlFor={newPwId}>
              {t("fields.new_password")}
            </label>
            <input
              id={newPwId}
              type="password"
              className="field-control"
              autoComplete="new-password"
              required
              aria-invalid={hasFieldError(changePasswordMutation.error, "newPassword") || undefined}
              aria-describedby={
                hasFieldError(changePasswordMutation.error, "newPassword") ? newPwErrId : undefined
              }
              value={newPassword}
              onChange={(e) => {
                setMismatchError(null);
                setNewPassword(e.target.value);
              }}
            />
            <FieldErrorText
              id={newPwErrId}
              error={changePasswordMutation.error}
              field="newPassword"
            />
          </div>

          <div className="field-stack">
            <label className="field-label" htmlFor={confirmPwId}>
              {t("fields.confirm_password")}
            </label>
            <input
              id={confirmPwId}
              type="password"
              className="field-control"
              autoComplete="new-password"
              required
              aria-invalid={mismatchError !== null || undefined}
              aria-describedby={mismatchError !== null ? confirmPwErrId : undefined}
              value={confirmPassword}
              onChange={(e) => {
                setMismatchError(null);
                setConfirmPassword(e.target.value);
              }}
            />
            {mismatchError && (
              <p id={confirmPwErrId} className="field-error">
                <Icon name="alert" className="icon-sm" />
                <span>{mismatchError}</span>
              </p>
            )}
          </div>

          <div>
            <button
              type="submit"
              className="btn btn-primary"
              disabled={changePasswordMutation.isPending}
              aria-busy={changePasswordMutation.isPending || undefined}
            >
              <Icon name="key" className="icon-sm" />
              <span>{t("actions.update_password")}</span>
            </button>
          </div>
        </form>
      </section>

      <section className="settings-section" aria-labelledby={sessionsHeadingId}>
        <div className="settings-section-head">
          <div className="settings-section-title">
            <h2 id={sessionsHeadingId}>{t("account.sessions_heading")}</h2>
            <p className="hero-lead prose">{t("account.sessions_lead")}</p>
          </div>
          {otherSessionCount > 0 && (
            <button
              type="button"
              className="btn btn-danger"
              onClick={() => {
                revokeOthersMutation.reset();
                setConfirmRevokeOthers(true);
              }}
            >
              <Icon name="log-out" className="icon-sm" />
              <span>{t("actions.revoke_other_sessions")}</span>
            </button>
          )}
        </div>

        <FormErrorBanner error={sessionsQuery.error || revokeSessionMutation.error} />

        {sessionsQuery.isPending ? (
          <p className="loading-indicator" role="status">
            {t("account.sessions_loading")}
          </p>
        ) : sessions.length === 0 ? (
          <p className="status-card-body">{t("account.sessions_empty")}</p>
        ) : (
          <ul className="settings-list">
            {sessions.map((session) => (
              <li key={session.id} className="settings-row">
                <div className="settings-row-main">
                  <div className="settings-row-title">
                    <span>
                      {session.label ||
                        (session.kind === "bearer"
                          ? t("account.session_kind_bearer")
                          : t("account.session_kind_web"))}
                    </span>
                    <span className="badge badge-muted">
                      {session.kind === "bearer"
                        ? t("account.session_kind_bearer")
                        : t("account.session_kind_web")}
                    </span>
                    {session.current && (
                      <span className="badge badge-success">{t("account.session_current")}</span>
                    )}
                  </div>
                  <div className="settings-row-meta">
                    <time dateTime={session.lastSeenAt}>
                      {t("account.session_last_seen", { date: formatDate(session.lastSeenAt) })}
                    </time>
                    <time dateTime={session.expiresAt}>
                      {t("account.session_expires", { date: formatDate(session.expiresAt) })}
                    </time>
                  </div>
                </div>
                <div className="settings-row-actions">
                  {session.current ? (
                    <button
                      type="button"
                      className="btn btn-danger-ghost"
                      onClick={() => void logout()}
                    >
                      <Icon name="log-out" className="icon-sm" />
                      <span>{t("account.sign_out")}</span>
                    </button>
                  ) : (
                    <button
                      type="button"
                      className="btn btn-danger-ghost"
                      disabled={revokeSessionMutation.isPending}
                      onClick={() => revokeSessionMutation.mutate(session.id)}
                    >
                      <Icon name="trash" className="icon-sm" />
                      <span>{t("actions.revoke_session")}</span>
                    </button>
                  )}
                </div>
              </li>
            ))}
          </ul>
        )}
      </section>

      <ConfirmDialog
        open={confirmRevokeOthers}
        title={t("account.revoke_others_title")}
        description={t("account.revoke_others_body")}
        confirmLabel={t("actions.revoke_other_sessions")}
        cancelLabel={t("actions.cancel")}
        closeLabel={t("actions.close")}
        variant="danger"
        confirmIcon="log-out"
        busy={revokeOthersMutation.isPending}
        onConfirm={() => revokeOthersMutation.mutate()}
        onCancel={() => setConfirmRevokeOthers(false)}
      >
        <FormErrorBanner error={revokeOthersMutation.error} />
      </ConfirmDialog>
    </SettingsLayout>
  );
}
