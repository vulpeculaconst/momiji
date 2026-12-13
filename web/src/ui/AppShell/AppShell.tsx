import {
  type BuildInfo,
  formatBuildDetails,
  formatVersion,
  normalizeVersion,
} from "@momiji/core/version";
import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { Icon } from "../Icon/Icon";
import { LocaleSwitcher } from "../LocaleSwitcher/LocaleSwitcher";
import { PwaStatus } from "../PwaStatus/PwaStatus";
import { ThemeToggle } from "../ThemeToggle/ThemeToggle";

export function AppShell({ children, buildInfo }: { children: ReactNode; buildInfo?: BuildInfo }) {
  const { t } = useTranslation("common");
  const versionLabel = buildInfo ? formatVersion(buildInfo) : null;
  const versionDetails = buildInfo ? formatBuildDetails(buildInfo) : undefined;
  const versionValue = buildInfo ? normalizeVersion(buildInfo.version) : "";

  return (
    <>
      <a className="skip-link visually-hidden" href="#main-content">
        {t("skip_to_content")}
      </a>
      <header className="site-header">
        <div className="container site-header-inner">
          <Link className="brand" to="/">
            <Icon name="momiji-mark" className="momiji-mark" />
            <span className="brand-wordmark">Momiji</span>
            <span className="brand-kanji" lang="ja">
              紅葉
            </span>
          </Link>
          <div className="header-actions">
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
          <span>
            Momiji (<span lang="ja">紅葉</span>) · {t("footer.tagline")}
          </span>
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
    </>
  );
}
