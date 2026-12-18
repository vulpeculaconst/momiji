import type { AdminUser } from "@momiji/core/auth";
import { useTranslation } from "react-i18next";
import { Button, Surface, UserIdentity, useLocaleDateFormatter } from "../../ui";

export interface AdminUserRowProps {
  account: AdminUser;
  onEdit: (account: AdminUser) => void;
  onResetLink: (account: AdminUser) => void;
  onRevokeSessions: (account: AdminUser) => void;
}

export function AdminUserRow({
  account,
  onEdit,
  onResetLink,
  onRevokeSessions,
}: AdminUserRowProps) {
  const { t } = useTranslation("auth");
  const formatDate = useLocaleDateFormatter();

  return (
    <Surface as="li" variant="well" padding="md" radius="squircle-sm" className="settings-row">
      <div className="settings-row-main">
        <UserIdentity
          displayName={account.displayName}
          username={account.username}
          size="sm"
          trailingBadge={
            <>
              <span className="badge badge-muted">{t(`roles.${account.globalRole}`)}</span>
              {account.disabledAt ? (
                <span className="badge badge-danger">{t("admin_users.status_disabled")}</span>
              ) : (
                <span className="badge badge-success">{t("admin_users.status_active")}</span>
              )}
              {account.mustChangePassword && (
                <span className="badge">{t("admin_users.must_change_badge")}</span>
              )}
            </>
          }
        />
        <div className="settings-row-meta">
          {account.email && <span>{account.email}</span>}
          {account.lastLoginAt ? (
            <time dateTime={account.lastLoginAt}>
              {t("admin_users.last_login", { date: formatDate(account.lastLoginAt) })}
            </time>
          ) : (
            <span>{t("admin_users.never_logged_in")}</span>
          )}
        </div>
      </div>

      <div className="settings-row-actions">
        <Button variant="secondary" leadingIcon="pencil" onClick={() => onEdit(account)}>
          {t("admin_users.edit_action")}
        </Button>
        <Button
          variant="secondary"
          leadingIcon="key"
          disabled={Boolean(account.disabledAt)}
          onClick={() => onResetLink(account)}
        >
          {t("admin_users.reset_link_action")}
        </Button>
        <Button
          variant="danger-ghost"
          leadingIcon="log-out"
          onClick={() => onRevokeSessions(account)}
        >
          {t("admin_users.revoke_sessions_action")}
        </Button>
      </div>
    </Surface>
  );
}
