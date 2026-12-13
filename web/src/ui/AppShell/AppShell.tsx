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
import { Icon } from "../Icon/Icon";
import { LocaleSwitcher } from "../LocaleSwitcher/LocaleSwitcher";
import { PwaStatus } from "../PwaStatus/PwaStatus";
import { ThemeToggle } from "../ThemeToggle/ThemeToggle";

export interface AppShellProps {
  children: ReactNode;
  buildInfo?: BuildInfo;
  onOpenSpotlight?: () => void;
  spotlightShortcutHint?: string;
}

export function AppShell({
  children,
  buildInfo,
  onOpenSpotlight,
  spotlightShortcutHint,
}: AppShellProps) {
  const { t } = useTranslation("common");
  const { pathname } = useLocation();
  const isHome = pathname === "/";
  const isLexicon = pathname.startsWith("/lexicon");

  const versionLabel = buildInfo ? formatVersion(buildInfo) : null;
  const versionDetails = buildInfo ? formatBuildDetails(buildInfo) : undefined;
  const versionValue = buildInfo ? normalizeVersion(buildInfo.version) : "";

  const spotlightAriaLabel = spotlightShortcutHint
    ? t("nav.search_aria", { shortcut: spotlightShortcutHint })
    : t("nav.search");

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
                {spotlightShortcutHint && (
                  <kbd className="kbd-pill" aria-hidden="true">
                    {spotlightShortcutHint}
                  </kbd>
                )}
              </button>
            )}
            <PwaStatus />
            <LocaleSwitcher />
            <ThemeToggle />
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
          {onOpenSpotlight && (
            <li>
              <button type="button" className="mobile-nav-item" onClick={onOpenSpotlight}>
                <Icon name="search" className="icon-md" />
                <span>{t("nav.search")}</span>
              </button>
            </li>
          )}
        </ul>
      </nav>
    </>
  );
}
