import "./LexiconLayout.css";
import { useTranslation } from "react-i18next";
import { Link, NavLink, Outlet } from "react-router";

export function LexiconLayout() {
  const { t } = useTranslation(["lexicon", "common"]);

  return (
    <div className="lexicon-shell">
      <header className="lexicon-subnav-bar">
        <nav className="mode-tabs" aria-label={t("lexicon:tabs.label")}>
          <NavLink className="mode-tab" to="/lexicon/kanji">
            <span>{t("lexicon:tabs.kanji")}</span>
          </NavLink>
          <NavLink className="mode-tab" to="/lexicon/radicals">
            <span>{t("lexicon:tabs.radicals")}</span>
          </NavLink>
        </nav>

        <Link className="lexicon-attributions-link" to="/attributions">
          {t("common:footer.attributions")}
        </Link>
      </header>

      <div className="lexicon-outlet">
        <Outlet />
      </div>
    </div>
  );
}
