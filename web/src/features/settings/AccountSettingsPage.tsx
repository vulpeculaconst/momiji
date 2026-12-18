import "./settings.css";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useEffect, useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { ApiErrorBanner, useApiFieldError } from "../../lib/ApiErrorBanner";
import { apiClient } from "../../lib/api";
import { useDocumentTitle } from "../../lib/useDocumentTitle";
import {
  Button,
  ConfirmDialog,
  Divider,
  EmptyState,
  FormField,
  Surface,
  UserIdentity,
  useLocaleDateFormatter,
  useToast,
} from "../../ui";
import { ME_QUERY_KEY, useAuth } from "../auth";
import { SettingsLayout } from "./SettingsLayout";

const ME_SESSIONS_QUERY_KEY = ["me", "sessions"] as const;

export function AccountSettingsPage() {
  const { t } = useTranslation(["auth", "common"]);
  const { user, logout } = useAuth();
  const queryClient = useQueryClient();
  const toast = useToast();
  const formatDate = useLocaleDateFormatter();
  const getFieldError = useApiFieldError("auth");

  const headingId = useId();
  const profileHeadingId = useId();
  const passwordHeadingId = useId();
  const sessionsHeadingId = useId();

  const [displayName, setDisplayName] = useState(user?.displayName ?? "");
  const [email, setEmail] = useState(user?.email ?? "");
  const [profileDirty, setProfileDirty] = useState(false);
  const [currentPassword, setCurrentPassword] = useState("");
  const [newPassword, setNewPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [mismatchError, setMismatchError] = useState<string | null>(null);
  const [confirmRevokeOthers, setConfirmRevokeOthers] = useState(false);

  useDocumentTitle(t("account.meta_title"));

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
          <UserIdentity
            displayName={user.displayName}
            username={user.username}
            size="lg"
            className="settings-profile-header"
            trailingBadge={
              <span className="badge badge-muted">{t(`roles.${user.globalRole}`)}</span>
            }
          />
        )}

        <ApiErrorBanner
          namespace="auth"
          error={patchProfileMutation.error}
          highlightedFields={["displayName", "email"]}
        />

        <form className="settings-form" onSubmit={handleProfileSubmit}>
          <FormField error={getFieldError(patchProfileMutation.error, "displayName")}>
            <FormField.Label>{t("fields.display_name_optional")}</FormField.Label>
            <FormField.Input
              type="text"
              value={displayName}
              onChange={(e) => {
                setProfileDirty(true);
                setDisplayName(e.target.value);
              }}
            />
            <FormField.Error />
          </FormField>

          <FormField error={getFieldError(patchProfileMutation.error, "email")}>
            <FormField.Label>{t("fields.email_optional")}</FormField.Label>
            <FormField.Input
              type="email"
              value={email}
              onChange={(e) => {
                setProfileDirty(true);
                setEmail(e.target.value);
              }}
            />
            <FormField.Error />
          </FormField>

          <div>
            <Button
              type="submit"
              variant="primary"
              disabled={!profileDirty || patchProfileMutation.isPending}
              aria-busy={patchProfileMutation.isPending || undefined}
            >
              {t("actions.save_profile")}
            </Button>
          </div>
        </form>
      </section>

      <Divider variant="section" spacing="none" />

      <section className="settings-section" aria-labelledby={passwordHeadingId}>
        <div className="settings-section-title">
          <h2 id={passwordHeadingId}>{t("account.password_heading")}</h2>
          <p className="hero-lead prose">{t("account.password_lead")}</p>
        </div>

        <ApiErrorBanner
          namespace="auth"
          error={changePasswordMutation.error}
          highlightedFields={["currentPassword", "newPassword"]}
        />

        <form className="settings-form" onSubmit={handlePasswordSubmit}>
          <FormField error={getFieldError(changePasswordMutation.error, "currentPassword")}>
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

          <FormField error={getFieldError(changePasswordMutation.error, "newPassword")}>
            <FormField.Label>{t("fields.new_password")}</FormField.Label>
            <FormField.Input
              type="password"
              autoComplete="new-password"
              required
              value={newPassword}
              onChange={(e) => {
                setMismatchError(null);
                setNewPassword(e.target.value);
              }}
            />
            <FormField.Error />
          </FormField>

          <FormField error={mismatchError ?? undefined}>
            <FormField.Label>{t("fields.confirm_password")}</FormField.Label>
            <FormField.Input
              type="password"
              autoComplete="new-password"
              required
              value={confirmPassword}
              onChange={(e) => {
                setMismatchError(null);
                setConfirmPassword(e.target.value);
              }}
            />
            <FormField.Error />
          </FormField>

          <div>
            <Button
              type="submit"
              variant="primary"
              disabled={changePasswordMutation.isPending}
              aria-busy={changePasswordMutation.isPending || undefined}
            >
              {t("actions.update_password")}
            </Button>
          </div>
        </form>
      </section>

      <Divider variant="section" spacing="none" />

      <section className="settings-section" aria-labelledby={sessionsHeadingId}>
        <div className="settings-section-head">
          <div className="settings-section-title">
            <h2 id={sessionsHeadingId}>{t("account.sessions_heading")}</h2>
            <p className="hero-lead prose">{t("account.sessions_lead")}</p>
          </div>
          {otherSessionCount > 0 && (
            <Button
              variant="danger"
              leadingIcon="log-out"
              onClick={() => {
                revokeOthersMutation.reset();
                setConfirmRevokeOthers(true);
              }}
            >
              {t("actions.revoke_other_sessions")}
            </Button>
          )}
        </div>

        <ApiErrorBanner
          namespace="auth"
          error={sessionsQuery.error || revokeSessionMutation.error}
        />

        {sessionsQuery.isPending ? (
          <p className="loading-indicator" role="status">
            {t("account.sessions_loading")}
          </p>
        ) : sessions.length === 0 ? (
          <EmptyState density="compact" title={t("account.sessions_empty")} />
        ) : (
          <ul className="settings-list">
            {sessions.map((session) => (
              <Surface
                as="li"
                key={session.id}
                variant="well"
                padding="md"
                radius="squircle-sm"
                className="settings-row"
              >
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
                    <Button
                      variant="danger-ghost"
                      leadingIcon="log-out"
                      onClick={() => void logout()}
                    >
                      {t("account.sign_out")}
                    </Button>
                  ) : (
                    <Button
                      variant="danger-ghost"
                      leadingIcon="trash"
                      disabled={revokeSessionMutation.isPending}
                      onClick={() => revokeSessionMutation.mutate(session.id)}
                    >
                      {t("actions.revoke_session")}
                    </Button>
                  )}
                </div>
              </Surface>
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
        <ApiErrorBanner namespace="auth" error={revokeOthersMutation.error} />
      </ConfirmDialog>
    </SettingsLayout>
  );
}
