import type { GeneratedTokenLink } from "@momiji/core/auth";
import { hasCapability } from "@momiji/core/auth";
import { type ReactNode, useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { NavLink } from "react-router";
import { Icon, ModalDialog, useLocaleDateFormatter, useToast } from "../../ui";
import { useAuth } from "../auth";

export { useLocaleDateFormatter };

export function SettingsSidebar() {
  const { t } = useTranslation("auth");
  const { user } = useAuth();
  const canManageUsers = hasCapability(user, "admin.users");
  const canManageInvites = hasCapability(user, "admin.invites");
  const hasAdminGroup = canManageUsers || canManageInvites;

  if (!hasAdminGroup) {
    return null;
  }

  return (
    <nav className="settings-sidebar" aria-label={t("settings.nav_label")}>
      <div className="settings-nav-group">
        <span className="settings-group-label">{t("settings.personal_group")}</span>
        <NavLink to="/settings/account" className="settings-nav-link">
          <Icon name="user" className="icon-sm" />
          <span>{t("settings.account_tab")}</span>
        </NavLink>
      </div>
      <span className="settings-group-divider" aria-hidden="true" />
      <div className="settings-nav-group">
        <span className="settings-group-label">{t("settings.admin_group")}</span>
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
      <div className="settings-head">
        <span className="eyebrow">{eyebrow}</span>
        <div className="settings-section-head">
          <div className="settings-section-title">
            <h1 id={headingId}>{title}</h1>
            {lead && <p className="hero-lead prose">{lead}</p>}
          </div>
          {actions}
        </div>
      </div>

      <div className="settings-shell" data-solo={isSolo ? "true" : "false"}>
        {!isSolo && <SettingsSidebar />}
        <div className="settings-content">{children}</div>
      </div>
    </section>
  );
}

export function SettingsDialog({
  open,
  title,
  onClose,
  preventClose = false,
  children,
}: {
  open: boolean;
  title: string;
  onClose: () => void;
  preventClose?: boolean;
  children: ReactNode;
}) {
  const { t } = useTranslation("auth");
  return (
    <ModalDialog
      open={open}
      title={title}
      busy={preventClose}
      closeLabel={t("actions.close")}
      onClose={onClose}
    >
      {children}
    </ModalDialog>
  );
}

export function CopyOnceLinkBox({
  heading,
  note,
  link,
}: {
  heading: string;
  note: string;
  link: GeneratedTokenLink;
}) {
  const { t } = useTranslation("auth");
  const toast = useToast();
  const formatDate = useLocaleDateFormatter();
  const inputId = useId();
  const [copied, setCopied] = useState(false);
  const [clipboardUnavailable, setClipboardUnavailable] = useState(false);

  const shareUrl =
    link.url ||
    (typeof window !== "undefined" ? `${window.location.origin}${link.path}` : link.path);

  const handleCopy = async () => {
    if (typeof navigator === "undefined" || typeof navigator.clipboard?.writeText !== "function") {
      setCopied(false);
      setClipboardUnavailable(true);
      return;
    }
    try {
      await navigator.clipboard.writeText(shareUrl);
      setCopied(true);
      setClipboardUnavailable(false);
      toast.show(t("actions.copied"), "success");
    } catch {
      setCopied(false);
      setClipboardUnavailable(true);
    }
  };

  return (
    <div className="copy-once-box" role="status">
      <div className="copy-once-head">
        <h3>{heading}</h3>
        {link.expiresAt && (
          <time className="field-hint" dateTime={link.expiresAt}>
            {t("account.session_expires", { date: formatDate(link.expiresAt) })}
          </time>
        )}
      </div>
      <p className="field-hint">{note}</p>
      <div className="copy-once-row">
        <label className="visually-hidden" htmlFor={inputId}>
          {heading}
        </label>
        <input
          id={inputId}
          type="text"
          readOnly
          className="field-control copy-once-input"
          value={shareUrl}
          onFocus={(e) => e.currentTarget.select()}
        />
        <button type="button" className="btn btn-secondary" onClick={() => void handleCopy()}>
          <Icon name={copied ? "check" : "copy"} className="icon-sm" />
          <span>{copied ? t("actions.copied") : t("actions.copy")}</span>
        </button>
      </div>
      {clipboardUnavailable && <p className="field-hint">{t("links.clipboard_unavailable")}</p>}
    </div>
  );
}
