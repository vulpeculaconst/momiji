import "./AppShell.css";
import {
  type BuildInfo,
  formatBuildDetails,
  formatVersion,
  normalizeVersion,
} from "@momiji/core/version";
import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { Link, useLocation } from "react-router";
import { useMediaQuery } from "../../lib/useMediaQuery";
import { Icon, type IconName } from "../Icon/Icon";
import { LocaleSwitcher } from "../LocaleSwitcher/LocaleSwitcher";
import { Popover } from "../Popover/Popover";
import { PwaStatus } from "../PwaStatus/PwaStatus";
import { ThemeToggle } from "../ThemeToggle/ThemeToggle";
import { UserAvatar } from "../UserAvatar/UserAvatar";

const COMPACT_HEADER_QUERY = "(max-width: 36rem)";

export interface AppShellAccount {
  username: string;
  displayName?: string | null;
  avatarUrl?: string | null;
  canManageUsers?: boolean;
  canManageInvites?: boolean;
}

type MobileNavItem =
  | {
      kind: "link";
      id: string;
      to: string;
      icon: IconName;
      label: string;
      current: boolean;
    }
  | {
      kind: "search";
      id: "search";
      label: string;
    };

export interface AppShellProps {
  children: ReactNode;
  buildInfo?: BuildInfo;
  onOpenSpotlight?: () => void;
  spotlightShortcutHint?: string;
  showLexiconNav?: boolean;
  showCollectionsNav?: boolean;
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
  showCollectionsNav,
  account = null,
  showSignInLink = false,
  onLogout,
}: AppShellProps) {
  const { t } = useTranslation("common");
  const { pathname } = useLocation();
  const compactHeader = useMediaQuery(COMPACT_HEADER_QUERY);
  const isHome = pathname === "/" || pathname.startsWith("/srs");
  const isLexicon = pathname.startsWith("/lexicon");
  const isCollections = pathname.startsWith("/decks");
  const isBookmarks = pathname.startsWith("/bookmarks");
  const isGuides = pathname.startsWith("/guides");
  const showPersonalNav = showCollectionsNav ?? Boolean(account);

  const versionLabel = buildInfo ? formatVersion(buildInfo) : null;
  const versionDetails = buildInfo ? formatBuildDetails(buildInfo) : undefined;
  const versionValue = buildInfo ? normalizeVersion(buildInfo.version) : "";

  const spotlightAriaLabel = spotlightShortcutHint
    ? t("nav.search_aria", { shortcut: spotlightShortcutHint })
    : t("nav.search");

  const accountDisplayName = account?.displayName?.trim() || null;
  const accountLabel = account ? accountDisplayName || account.username : t("nav.account");

  const mobileDestinations: Extract<MobileNavItem, { kind: "link" }>[] = [];
  if (showLexiconNav) {
    mobileDestinations.push(
      { id: "home", kind: "link", to: "/", icon: "home", label: t("nav.home"), current: isHome },
      {
        id: "lexicon",
        kind: "link",
        to: "/lexicon",
        icon: "book-open",
        label: t("nav.lexicon"),
        current: isLexicon,
      },
    );
    if (showPersonalNav) {
      mobileDestinations.push(
        {
          id: "decks",
          kind: "link",
          to: "/decks",
          icon: "layers",
          label: t("nav.collections"),
          current: isCollections,
        },
        {
          id: "bookmarks",
          kind: "link",
          to: "/bookmarks",
          icon: isBookmarks ? "bookmark-hanko-stamped" : "bookmark-hanko",
          label: t("nav.bookmarks"),
          current: isBookmarks,
        },
      );
    }
  }
  if (!account && showSignInLink) {
    mobileDestinations.push({
      id: "sign-in",
      kind: "link",
      to: "/login",
      icon: "user",
      label: t("nav.sign_in"),
      current: pathname === "/login",
    });
  }

  const mobileNavItems: MobileNavItem[] = [...mobileDestinations];
  if (onOpenSpotlight) {
    mobileNavItems.splice(Math.ceil(mobileDestinations.length / 2), 0, {
      kind: "search",
      id: "search",
      label: t("nav.search"),
    });
  }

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
                    to="/lexicon"
                    aria-current={isLexicon ? "page" : undefined}
                  >
                    {t("nav.lexicon")}
                  </Link>
                  {showPersonalNav && (
                    <>
                      <Link
                        className="mode-tab"
                        to="/decks"
                        aria-current={isCollections ? "page" : undefined}
                      >
                        {t("nav.collections")}
                      </Link>
                      <Link
                        className="mode-tab"
                        to="/bookmarks"
                        aria-current={isBookmarks ? "page" : undefined}
                      >
                        {t("nav.bookmarks")}
                      </Link>
                    </>
                  )}
                  <Link
                    className="mode-tab"
                    to="/guides"
                    aria-current={isGuides ? "page" : undefined}
                  >
                    {t("nav.guides")}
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
            {compactHeader ? (
              <Popover align="end">
                <Popover.Trigger
                  className="btn btn-secondary btn-icon header-prefs-trigger"
                  aria-label={t("nav.preferences_menu_label")}
                >
                  <Icon name="sliders" className="icon-sm" />
                </Popover.Trigger>
                <Popover.Content
                  className="header-prefs-popover"
                  ariaLabel={t("nav.preferences_menu_label")}
                >
                  {({ close }) => (
                    <>
                      <div className="header-prefs-row">
                        <span className="field-kicker">{t("locale.switch_label")}</span>
                        <LocaleSwitcher />
                      </div>
                      <Popover.Divider />
                      <div className="header-prefs-row">
                        <span className="field-kicker">{t("theme.label")}</span>
                        <ThemeToggle />
                      </div>
                      <Popover.Divider />
                      <Link className="account-popover-item" to="/guides" onClick={close}>
                        <Icon name="book-open" className="icon-sm" />
                        <span>{t("nav.guides")}</span>
                      </Link>
                    </>
                  )}
                </Popover.Content>
              </Popover>
            ) : (
              <>
                <LocaleSwitcher />
                <ThemeToggle />
              </>
            )}
            {account ? (
              <Popover align="end">
                <Popover.Trigger
                  className="account-avatar-trigger"
                  aria-label={`${accountLabel} — ${t("nav.account_menu_label")}`}
                >
                  <UserAvatar
                    username={account.username}
                    displayName={account.displayName}
                    src={account.avatarUrl}
                    size="sm"
                  />
                </Popover.Trigger>
                <Popover.Content
                  className="account-popover"
                  ariaLabel={t("nav.account_menu_label")}
                >
                  {({ close }) => (
                    <>
                      <div className="account-popover-head">
                        <UserAvatar
                          username={account.username}
                          displayName={account.displayName}
                          src={account.avatarUrl}
                          size="md"
                        />
                        <div className="account-popover-identity">
                          <strong className="account-popover-display">
                            {accountDisplayName ?? `@${account.username}`}
                          </strong>
                          {accountDisplayName && (
                            <span className="account-popover-username">@{account.username}</span>
                          )}
                        </div>
                      </div>
                      <Link className="account-popover-item" to="/guides" onClick={close}>
                        <Icon name="book-open" className="icon-sm" />
                        <span>{t("nav.guides")}</span>
                      </Link>
                      <Link className="account-popover-item" to="/settings" onClick={close}>
                        <Icon name="settings" className="icon-sm" />
                        <span>{t("nav.settings")}</span>
                      </Link>
                      {onLogout && (
                        <Popover.Close
                          className="account-popover-item account-popover-danger"
                          onClick={onLogout}
                        >
                          <Icon name="log-out" className="icon-sm" />
                          <span>{t("nav.sign_out")}</span>
                        </Popover.Close>
                      )}
                    </>
                  )}
                </Popover.Content>
              </Popover>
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
            <Link className="site-footer-link" to="/guides">
              {t("footer.guides")}
            </Link>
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
      {mobileNavItems.length > 0 && (
        <nav className="mobile-bottom-nav" aria-label={t("nav.mobile_label")}>
          <ul className="mobile-bottom-list">
            {mobileNavItems.map((item) =>
              item.kind === "search" ? (
                <li key={item.id}>
                  <button
                    type="button"
                    className="mobile-nav-item mobile-nav-search"
                    onClick={onOpenSpotlight}
                  >
                    <Icon name="search" className="icon-md" />
                    <span className="mobile-nav-label">{item.label}</span>
                  </button>
                </li>
              ) : (
                <li key={item.id}>
                  <Link
                    className="mobile-nav-item"
                    to={item.to}
                    aria-current={item.current ? "page" : undefined}
                  >
                    <Icon name={item.icon} className="icon-md" />
                    <span className="mobile-nav-label">{item.label}</span>
                  </Link>
                </li>
              ),
            )}
          </ul>
        </nav>
      )}
    </>
  );
}
