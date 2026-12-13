import "./AppShell.css";
import { isImeComposingEvent } from "@momiji/core/shortcuts";
import {
  type BuildInfo,
  formatBuildDetails,
  formatVersion,
  normalizeVersion,
} from "@momiji/core/version";
import { type ReactNode, useCallback, useEffect, useId, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useLocation } from "react-router";
import { Icon } from "../Icon/Icon";
import { LocaleSwitcher } from "../LocaleSwitcher/LocaleSwitcher";
import { PwaStatus } from "../PwaStatus/PwaStatus";
import { ThemeToggle } from "../ThemeToggle/ThemeToggle";

export interface AppShellAccount {
  username: string;
  displayName?: string;
  canManageUsers?: boolean;
  canManageInvites?: boolean;
}

export interface AppShellProps {
  children: ReactNode;
  buildInfo?: BuildInfo;
  onOpenSpotlight?: () => void;
  spotlightShortcutHint?: string;
  showLexiconNav?: boolean;
  account?: AppShellAccount | null;
  showSignInLink?: boolean;
  onLogout?: () => void;
}

export function AppShell({
  children,
  buildInfo,
  onOpenSpotlight,
  spotlightShortcutHint,
  showLexiconNav = true,
  account = null,
  showSignInLink = false,
  onLogout,
}: AppShellProps) {
  const { t } = useTranslation("common");
  const { pathname } = useLocation();
  const isHome = pathname === "/";
  const isLexicon = pathname.startsWith("/lexicon");
  const isSettings = pathname.startsWith("/settings");

  const accountMenuId = useId();
  const accountWrapRef = useRef<HTMLDivElement>(null);
  const accountPopoverRef = useRef<HTMLDivElement>(null);
  const [fallbackMenuOpen, setFallbackMenuOpen] = useState(false);
  const [nativeMenuOpen, setNativeMenuOpen] = useState(false);
  const menuOpen = nativeMenuOpen || fallbackMenuOpen;

  const versionLabel = buildInfo ? formatVersion(buildInfo) : null;
  const versionDetails = buildInfo ? formatBuildDetails(buildInfo) : undefined;
  const versionValue = buildInfo ? normalizeVersion(buildInfo.version) : "";

  const spotlightAriaLabel = spotlightShortcutHint
    ? t("nav.search_aria", { shortcut: spotlightShortcutHint })
    : t("nav.search");

  const closeAccountMenu = useCallback(() => {
    setFallbackMenuOpen(false);
    setNativeMenuOpen(false);
    const popover = accountPopoverRef.current as
      | (HTMLDivElement & { hidePopover?: () => void })
      | null;
    if (popover && typeof popover.hidePopover === "function") {
      try {
        popover.hidePopover();
      } catch {
        // Ignore when already closed.
      }
    }
  }, []);

  useEffect(() => {
    if (!fallbackMenuOpen) {
      return;
    }
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape" && !isImeComposingEvent(event)) {
        event.preventDefault();
        closeAccountMenu();
      }
    };
    const onPointerDown = (event: PointerEvent) => {
      const wrap = accountWrapRef.current;
      if (wrap && event.target instanceof Node && !wrap.contains(event.target)) {
        closeAccountMenu();
      }
    };
    window.addEventListener("keydown", onKeyDown);
    window.addEventListener("pointerdown", onPointerDown);
    return () => {
      window.removeEventListener("keydown", onKeyDown);
      window.removeEventListener("pointerdown", onPointerDown);
    };
  }, [fallbackMenuOpen, closeAccountMenu]);

  const handleAccountTriggerClick = () => {
    const popover = accountPopoverRef.current as
      | (HTMLDivElement & { togglePopover?: () => void })
      | null;
    if (popover && typeof popover.togglePopover === "function") {
      return;
    }
    setFallbackMenuOpen((prev) => !prev);
  };

  const accountLabel = account ? account.displayName || account.username : t("nav.account");

  return (
    <>
      <a className="skip-link visually-hidden" href="#main-content">
        {t("skip_to_content")}
      </a>
      <header className="site-header">
        <div className="container site-header-inner">
          <div className="site-header-left">
            <Link className="brand" to="/">
              <Icon name="momiji-mark" className="momiji-mark" />
              <span className="brand-wordmark">Momiji</span>
              <span className="brand-kanji" lang="ja">
                紅葉
              </span>
            </Link>
            {showLexiconNav && (
              <nav className="site-header-nav" aria-label={t("nav.primary_label")}>
                <div className="mode-tabs">
                  <Link className="mode-tab" to="/" aria-current={isHome ? "page" : undefined}>
                    {t("nav.home")}
                  </Link>
                  <Link
                    className="mode-tab"
                    to="/lexicon/kanji"
                    aria-current={isLexicon ? "page" : undefined}
                  >
                    {t("nav.lexicon")}
                  </Link>
                </div>
              </nav>
            )}
          </div>
          <div className="header-actions">
            {onOpenSpotlight && (
              <button
                type="button"
                className="spotlight-trigger"
                aria-label={spotlightAriaLabel}
                onClick={onOpenSpotlight}
              >
                <span className="spotlight-trigger-label">
                  <Icon name="search" className="icon-sm" />
                  <span className="spotlight-trigger-text">{t("nav.search")}</span>
                </span>
                {spotlightShortcutHint && <kbd className="kbd-pill">{spotlightShortcutHint}</kbd>}
              </button>
            )}
            <PwaStatus />
            <LocaleSwitcher />
            <ThemeToggle />
            {account ? (
              <div ref={accountWrapRef} className="account-menu-wrap">
                <button
                  type="button"
                  className="btn btn-secondary account-menu-trigger"
                  popoverTarget={accountMenuId}
                  aria-haspopup="menu"
                  aria-expanded={menuOpen}
                  aria-controls={accountMenuId}
                  aria-label={`${accountLabel} — ${t("nav.account_menu_label")}`}
                  onClick={handleAccountTriggerClick}
                >
                  <Icon name="user" className="icon-sm" />
                  <span className="account-menu-name">{accountLabel}</span>
                  <Icon name="chevron-down" className="icon-sm" />
                </button>
                <div
                  id={accountMenuId}
                  ref={accountPopoverRef}
                  popover="auto"
                  className="account-popover"
                  data-fallback-open={fallbackMenuOpen ? "true" : undefined}
                  onToggle={(e) => {
                    const nextState =
                      (e.nativeEvent as unknown as { newState?: string }).newState ??
                      (e as unknown as { newState?: string }).newState;
                    if (nextState === "open" || nextState === "closed") {
                      setNativeMenuOpen(nextState === "open");
                    }
                  }}
                >
                  <div className="account-popover-head">
                    <span className="account-popover-username">{account.username}</span>
                  </div>
                  <Link
                    className="account-popover-item"
                    to="/settings/account"
                    onClick={closeAccountMenu}
                  >
                    <Icon name="user" className="icon-sm" />
                    <span>{t("nav.account_settings")}</span>
                  </Link>
                  {account.canManageUsers && (
                    <Link
                      className="account-popover-item"
                      to="/settings/admin/users"
                      onClick={closeAccountMenu}
                    >
                      <Icon name="shield" className="icon-sm" />
                      <span>{t("nav.admin_users")}</span>
                    </Link>
                  )}
                  {account.canManageInvites && (
                    <Link
                      className="account-popover-item"
                      to="/settings/admin/invites"
                      onClick={closeAccountMenu}
                    >
                      <Icon name="link" className="icon-sm" />
                      <span>{t("nav.admin_invites")}</span>
                    </Link>
                  )}
                  {onLogout && (
                    <button
                      type="button"
                      className="account-popover-item account-popover-danger"
                      onClick={() => {
                        closeAccountMenu();
                        onLogout();
                      }}
                    >
                      <Icon name="log-out" className="icon-sm" />
                      <span>{t("nav.sign_out")}</span>
                    </button>
                  )}
                </div>
              </div>
            ) : (
              showSignInLink && (
                <Link className="btn btn-secondary account-signin-link" to="/login">
                  {t("nav.sign_in")}
                </Link>
              )
            )}
          </div>
        </div>
      </header>
      <main id="main-content" className="container site-main" tabIndex={-1}>
        {children}
      </main>
      <footer className="site-footer">
        <div className="container site-footer-inner">
          <div className="site-footer-meta">
            <span>
              Momiji (<span lang="ja">紅葉</span>) · {t("footer.tagline")}
            </span>
            <Link className="site-footer-link" to="/attributions">
              {t("footer.attributions")}
            </Link>
          </div>
          {versionLabel && (
            <span className="site-footer-version" title={versionDetails}>
              <span className="visually-hidden">
                {t("footer.version_aria", { version: versionValue })}
              </span>
              <span aria-hidden="true">{versionLabel}</span>
            </span>
          )}
        </div>
      </footer>
      <nav className="mobile-bottom-nav" aria-label={t("nav.mobile_label")}>
        <ul className="mobile-bottom-list">
          {showLexiconNav && (
            <>
              <li>
                <Link className="mobile-nav-item" to="/" aria-current={isHome ? "page" : undefined}>
                  <Icon name="home" className="icon-md" />
                  <span>{t("nav.home")}</span>
                </Link>
              </li>
              <li>
                <Link
                  className="mobile-nav-item"
                  to="/lexicon/kanji"
                  aria-current={isLexicon ? "page" : undefined}
                >
                  <Icon name="book-open" className="icon-md" />
                  <span>{t("nav.lexicon")}</span>
                </Link>
              </li>
            </>
          )}
          {onOpenSpotlight && (
            <li>
              <button type="button" className="mobile-nav-item" onClick={onOpenSpotlight}>
                <Icon name="search" className="icon-md" />
                <span>{t("nav.search")}</span>
              </button>
            </li>
          )}
          {account ? (
            <li>
              <Link
                className="mobile-nav-item"
                to="/settings/account"
                aria-current={isSettings ? "page" : undefined}
              >
                <Icon name="user" className="icon-md" />
                <span>{t("nav.account")}</span>
              </Link>
            </li>
          ) : (
            showSignInLink && (
              <li>
                <Link
                  className="mobile-nav-item"
                  to="/login"
                  aria-current={pathname === "/login" ? "page" : undefined}
                >
                  <Icon name="user" className="icon-md" />
                  <span>{t("nav.sign_in")}</span>
                </Link>
              </li>
            )
          )}
        </ul>
      </nav>
    </>
  );
}
