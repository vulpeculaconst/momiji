import "./LexiconLayout.css";
import { useTranslation } from "react-i18next";
import { Link, Outlet } from "react-router";

export function LexiconLayout() {
  const { t } = useTranslation("common");

  return (
    <div className="lexicon-shell">
      <header className="lexicon-subnav-bar">
        <Link className="lexicon-attributions-link" to="/attributions">
          {t("footer.attributions")}
        </Link>
      </header>

      <div className="lexicon-outlet">
        <Outlet />
      </div>
    </div>
  );
}
