import type { ReactNode } from "react";
import { Link } from "react-router";
import { useTranslation } from "react-i18next";
import { Icon } from "../Icon/Icon";
import { LocaleSwitcher } from "../LocaleSwitcher/LocaleSwitcher";
import { PwaStatus } from "../PwaStatus/PwaStatus";
import { ThemeToggle } from "../ThemeToggle/ThemeToggle";

export function AppShell({ children }: { children: ReactNode }) {
  const { t } = useTranslation("common");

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
        </div>
      </footer>
    </>
  );
}
