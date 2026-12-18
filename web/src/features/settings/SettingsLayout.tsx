import { hasCapability } from "@momiji/core/auth";
import { useAuth } from "@momiji/react";
import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { NavLink } from "react-router";
import { Divider, Icon, PageHeader, Surface } from "../../ui";

function SettingsSidebar() {
  const { t } = useTranslation("auth");
  const { user } = useAuth();
  const canManageUsers = hasCapability(user, "admin.users");
  const canManageInvites = hasCapability(user, "admin.invites");
  const hasAdminGroup = canManageUsers || canManageInvites;

  if (!hasAdminGroup) {
    return null;
  }

  return (
    <Surface as="aside" variant="well" padding="sm" radius="squircle" className="settings-sidebar">
      <nav className="settings-sidebar-nav" aria-label={t("settings.nav_label")}>
        <div className="settings-nav-group">
          <span className="field-kicker settings-group-label">{t("settings.personal_group")}</span>
          <NavLink to="/settings/account" className="settings-nav-link">
            <Icon name="user" className="icon-sm" />
            <span>{t("settings.account_tab")}</span>
          </NavLink>
        </div>
        <Divider variant="inset" spacing="none" className="settings-group-divider" />
        <div className="settings-nav-group">
          <span className="field-kicker settings-group-label">{t("settings.admin_group")}</span>
          {canManageUsers && (
            <NavLink to="/settings/admin/users" className="settings-nav-link">
              <Icon name="users" className="icon-sm" />
              <span>{t("settings.users_tab")}</span>
            </NavLink>
          )}
          {canManageInvites && (
            <NavLink to="/settings/admin/invites" className="settings-nav-link">
              <Icon name="link" className="icon-sm" />
              <span>{t("settings.invites_tab")}</span>
            </NavLink>
          )}
        </div>
      </nav>
    </Surface>
  );
}

export function SettingsLayout({
  headingId,
  eyebrow,
  title,
  lead,
  actions,
  children,
}: {
  headingId: string;
  eyebrow: string;
  title: string;
  lead?: string;
  actions?: ReactNode;
  children: ReactNode;
}) {
  const { user } = useAuth();
  const canManageUsers = hasCapability(user, "admin.users");
  const canManageInvites = hasCapability(user, "admin.invites");
  const navItemCount = 1 + (canManageUsers ? 1 : 0) + (canManageInvites ? 1 : 0);
  const isSolo = navItemCount <= 1;

  return (
    <section className="settings-page" aria-labelledby={headingId}>
      <PageHeader
        titleId={headingId}
        eyebrow={eyebrow}
        title={title}
        lead={lead}
        actions={actions}
        divider={isSolo}
      />

      <div className="settings-shell" data-solo={isSolo ? "true" : "false"}>
        {!isSolo && <SettingsSidebar />}
        <div className="settings-content">{children}</div>
      </div>
    </section>
  );
}
