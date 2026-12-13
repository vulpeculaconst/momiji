import { useTranslation } from "react-i18next";
import { Link, Route, Routes } from "react-router";
import { SmokeNotesPage } from "./features/smoke/SmokeNotesPage";
import { appBuildInfo } from "./lib/buildInfo";
import { AppShell } from "./ui";

function NotFoundPage() {
  const { t } = useTranslation("common");
  return (
    <section className="page-hero">
      <h1>{t("not_found.title")}</h1>
      <p className="hero-lead">{t("not_found.body")}</p>
      <div>
        <Link className="btn btn-primary" to="/">
          {t("not_found.back_home")}
        </Link>
      </div>
    </section>
  );
}

export function App() {
  return (
    <AppShell buildInfo={appBuildInfo}>
      <Routes>
        <Route path="/" element={<SmokeNotesPage />} />
        <Route path="*" element={<NotFoundPage />} />
      </Routes>
    </AppShell>
  );
}
