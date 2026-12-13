import { formatShortcutHint } from "@momiji/core/shortcuts";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, Navigate, Route, Routes } from "react-router";
import { AttributionsPage } from "./features/attributions/AttributionsPage";
import { HomePage } from "./features/home/HomePage";
import {
  KanjiDetailPage,
  KanjiListPage,
  LexiconLayout,
  RadicalDetailPage,
  RadicalsListPage,
} from "./features/lexicon";
import { SpotlightDialog } from "./features/spotlight/SpotlightDialog";
import { appBuildInfo } from "./lib/buildInfo";
import { ShortcutProvider, useShortcutPlatform } from "./lib/shortcuts";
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

function AppContent() {
  const [spotlightOpen, setSpotlightOpen] = useState(false);
  const platform = useShortcutPlatform();
  const spotlightShortcutHint = formatShortcutHint("Mod+K", platform);

  return (
    <>
      <AppShell
        buildInfo={appBuildInfo}
        onOpenSpotlight={() => setSpotlightOpen(true)}
        spotlightShortcutHint={spotlightShortcutHint}
      >
        <Routes>
          <Route path="/" element={<HomePage />} />
          <Route path="/lexicon" element={<LexiconLayout />}>
            <Route index element={<Navigate to="/lexicon/kanji" replace />} />
            <Route path="kanji" element={<KanjiListPage />} />
            <Route path="kanji/:kanjiId" element={<KanjiDetailPage />} />
            <Route path="radicals" element={<RadicalsListPage />} />
            <Route path="radicals/:radicalId" element={<RadicalDetailPage />} />
          </Route>
          <Route path="/attributions" element={<AttributionsPage />} />
          <Route path="*" element={<NotFoundPage />} />
        </Routes>
      </AppShell>
      <SpotlightDialog open={spotlightOpen} onOpenChange={setSpotlightOpen} />
    </>
  );
}

export function App() {
  return (
    <ShortcutProvider>
      <AppContent />
    </ShortcutProvider>
  );
}
