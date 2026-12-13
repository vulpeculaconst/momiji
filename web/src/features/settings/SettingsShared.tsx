import type { GeneratedTokenLink } from "@momiji/core/auth";
import { hasCapability } from "@momiji/core/auth";
import { isSupportedLocale, type LocaleCode } from "@momiji/core/i18n";
import { isImeComposingEvent } from "@momiji/core/shortcuts";
import {
  type ReactNode,
  type PointerEvent as ReactPointerEvent,
  useEffect,
  useId,
  useRef,
  useState,
} from "react";
import { useTranslation } from "react-i18next";
import { NavLink } from "react-router";
import { Icon, useToast } from "../../ui";
import { useAuth } from "../auth";

function isOutsideDialog(
  event: ReactPointerEvent<HTMLDialogElement>,
  dialog: HTMLDialogElement | null,
): boolean {
  if (!dialog || event.target !== dialog) {
    return false;
  }
  const rect = dialog.getBoundingClientRect();
  if (rect.width === 0 && rect.height === 0) {
    return true;
  }
  return (
    event.clientX < rect.left ||
    event.clientX > rect.right ||
    event.clientY < rect.top ||
    event.clientY > rect.bottom
  );
}

export function useLocaleDateFormatter(): (iso: string) => string {
  const { i18n } = useTranslation();
  const locale: LocaleCode = isSupportedLocale(i18n.resolvedLanguage)
    ? i18n.resolvedLanguage
    : "en";

  return (iso: string) => {
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) {
      return iso;
    }
    return new Intl.DateTimeFormat(locale, {
      dateStyle: "medium",
      timeStyle: "short",
    }).format(d);
  };
}

export function SettingsTabs() {
  const { t } = useTranslation("auth");
  const { user } = useAuth();
  const canManageUsers = hasCapability(user, "admin.users");
  const canManageInvites = hasCapability(user, "admin.invites");

  return (
    <nav className="settings-tabs" aria-label={t("settings.nav_label")}>
      <div className="mode-tabs">
        <NavLink to="/settings/account" className="mode-tab">
          <Icon name="user" className="icon-sm" />
          <span>{t("settings.account_tab")}</span>
        </NavLink>
        {canManageUsers && (
          <NavLink to="/settings/admin/users" className="mode-tab">
            <Icon name="shield" className="icon-sm" />
            <span>{t("settings.users_tab")}</span>
          </NavLink>
        )}
        {canManageInvites && (
          <NavLink to="/settings/admin/invites" className="mode-tab">
            <Icon name="link" className="icon-sm" />
            <span>{t("settings.invites_tab")}</span>
          </NavLink>
        )}
      </div>
    </nav>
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
  const dialogRef = useRef<HTMLDialogElement>(null);
  const previousFocusRef = useRef<HTMLElement | null>(null);
  const pointerDownOutsideRef = useRef(false);
  const titleId = useId();

  useEffect(() => {
    const dialog = dialogRef.current;
    if (!dialog) {
      return;
    }
    if (open) {
      if (
        document.activeElement instanceof HTMLElement &&
        !dialog.contains(document.activeElement)
      ) {
        previousFocusRef.current = document.activeElement;
      }
      if (!dialog.open) {
        if (typeof dialog.showModal === "function") {
          dialog.showModal();
        } else {
          dialog.setAttribute("open", "");
        }
      }
    } else if (dialog.open || dialog.hasAttribute("open")) {
      if (typeof dialog.close === "function") {
        dialog.close();
      } else {
        dialog.removeAttribute("open");
      }
      const prev = previousFocusRef.current;
      previousFocusRef.current = null;
      if (prev?.isConnected) {
        prev.focus();
      }
    }
  }, [open]);

  const requestClose = () => {
    if (!preventClose) {
      onClose();
    }
  };

  return (
    <dialog
      ref={dialogRef}
      className="settings-dialog"
      aria-labelledby={titleId}
      onCancel={(e) => {
        e.preventDefault();
        requestClose();
      }}
      onKeyDown={(e) => {
        if (e.key === "Escape" && !isImeComposingEvent(e.nativeEvent)) {
          e.preventDefault();
          requestClose();
        }
      }}
      onPointerDown={(e) => {
        pointerDownOutsideRef.current = isOutsideDialog(e, dialogRef.current);
      }}
      onPointerUp={(e) => {
        if (pointerDownOutsideRef.current && isOutsideDialog(e, dialogRef.current)) {
          requestClose();
        }
        pointerDownOutsideRef.current = false;
      }}
    >
      <div className="settings-dialog-inner">
        <div className="settings-dialog-head">
          <h2 id={titleId}>{title}</h2>
          <button
            type="button"
            className="btn btn-ghost settings-dialog-close"
            disabled={preventClose}
            onClick={requestClose}
            aria-label={t("actions.close")}
          >
            <Icon name="close" className="icon-sm" />
          </button>
        </div>
        <div className="settings-dialog-body">{children}</div>
      </div>
    </dialog>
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
