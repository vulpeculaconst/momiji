import { hasCapability } from "@momiji/core/auth";
import { formatShortcutHint } from "@momiji/core/shortcuts";
import { ApiClientProvider } from "@momiji/react";
import { useAutoSyncSRSTimezone } from "@momiji/react/srs";
import { useCallback, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, Navigate, Route, Routes, useMatch, useNavigate } from "react-router";
import { AttributionsPage } from "./features/attributions/AttributionsPage";
import {
  AuthProvider,
  LexiconAccessGate,
  LoginPage,
  PasswordRequiredPage,
  RegisterPage,
  RequireAuth,
  RequireCapability,
  RequirePasswordChangeRoute,
  ResetPasswordPage,
  SetupGate,
  SetupOnlyRoute,
  SetupPage,
  useAuth,
} from "./features/auth";
import { CollectionEditPage, CollectionsHubPage, CollectionViewPage } from "./features/collections";
import { GuideArticlePage, GuidesHubPage } from "./features/guides";
import { HomePage } from "./features/home/HomePage";
import {
  KanjiDetailPage,
  LexiconLayout,
  LexiconListRedirect,
  LexiconPage,
  RadicalDetailPage,
  VocabDetailPage,
} from "./features/lexicon";
import { BookmarksPage } from "./features/overlays";
import { AccountSettingsPage, AdminInvitesPage, AdminUsersPage } from "./features/settings";
import { SpotlightDialog } from "./features/spotlight/SpotlightDialog";
import { LessonPickerPage, SRSLessonSessionPage, SRSReviewPage } from "./features/srs";
import { StudySessionPage } from "./features/study";
import { apiClient, subscribeAuthError } from "./lib/api";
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
  const { status, user, canBrowseLexicon, logout } = useAuth();
  useAutoSyncSRSTimezone(user?.id, Boolean(user && !user.mustChangePassword));
  const platform = useShortcutPlatform();
  const spotlightShortcutHint = formatShortcutHint("Mod+K", platform);
  const studyMatch = useMatch("/study/:sessionId");
  const srsLessonMatch = useMatch("/srs/lessons/:sessionId");
  const srsReviewsMatch = useMatch("/srs/reviews");
  const isSRSLessonRoute = Boolean(
    srsLessonMatch && srsLessonMatch.params.sessionId?.toLowerCase() !== "picker",
  );

  if (studyMatch || isSRSLessonRoute || srsReviewsMatch) {
    return (
      <Routes>
        <Route element={<SetupGate />}>
          <Route element={<RequireAuth />}>
            <Route path="/study/:sessionId" element={<StudySessionPage />} />
            <Route path="/srs/lessons/:sessionId" element={<SRSLessonSessionPage />} />
            <Route path="/srs/reviews" element={<SRSReviewPage />} />
          </Route>
        </Route>
      </Routes>
    );
  }

  const accountSummary = user
    ? {
        username: user.username,
        displayName: user.displayName,
        canManageUsers: hasCapability(user, "admin.users"),
        canManageInvites: hasCapability(user, "admin.invites"),
      }
    : null;

  return (
    <>
      <AppShell
        buildInfo={appBuildInfo}
        showLexiconNav={canBrowseLexicon}
        showCollectionsNav={Boolean(user && !user.mustChangePassword)}
        account={accountSummary}
        showSignInLink={Boolean(status && !status.setupRequired && !user)}
        onLogout={() => void logout()}
        onOpenSpotlight={canBrowseLexicon ? () => setSpotlightOpen(true) : undefined}
        spotlightShortcutHint={spotlightShortcutHint}
      >
        <Routes>
          <Route path="/setup" element={<SetupOnlyRoute />}>
            <Route index element={<SetupPage />} />
          </Route>

          <Route element={<SetupGate />}>
            <Route path="/login" element={<LoginPage />} />
            <Route path="/register" element={<RegisterPage />} />
            <Route path="/reset-password" element={<ResetPasswordPage />} />
            <Route path="/guides" element={<GuidesHubPage />} />
            <Route path="/guides/:slug" element={<GuideArticlePage />} />
            <Route path="/attributions" element={<AttributionsPage />} />

            <Route path="/account/password-required" element={<RequirePasswordChangeRoute />}>
              <Route index element={<PasswordRequiredPage />} />
            </Route>

            <Route element={<LexiconAccessGate />}>
              <Route path="/" element={<HomePage />} />
              <Route path="/lexicon" element={<LexiconLayout />}>
                <Route index element={<LexiconPage />} />
                <Route path="kanji" element={<LexiconListRedirect scope="kanji" />} />
                <Route path="kanji/:kanjiId" element={<KanjiDetailPage />} />
                <Route path="radicals" element={<LexiconListRedirect scope="radicals" />} />
                <Route path="radicals/:radicalId" element={<RadicalDetailPage />} />
                <Route path="vocab" element={<LexiconListRedirect scope="vocab" />} />
                <Route path="vocab/:vocabId" element={<VocabDetailPage />} />
              </Route>
            </Route>

            <Route element={<RequireAuth />}>
              <Route path="/srs/lessons/picker" element={<LessonPickerPage />} />
              <Route path="/bookmarks" element={<BookmarksPage />} />
              <Route path="/decks" element={<CollectionsHubPage />} />
              <Route path="/decks/:collectionId" element={<CollectionViewPage />} />
              <Route path="/decks/:collectionId/edit" element={<CollectionEditPage />} />
            </Route>

            <Route path="/settings" element={<RequireAuth />}>
              <Route index element={<Navigate to="/settings/account" replace />} />
              <Route path="account" element={<AccountSettingsPage />} />
            </Route>

            <Route
              path="/settings/admin/users"
              element={<RequireCapability capability="admin.users" />}
            >
              <Route index element={<AdminUsersPage />} />
            </Route>

            <Route
              path="/settings/admin/invites"
              element={<RequireCapability capability="admin.invites" />}
            >
              <Route index element={<AdminInvitesPage />} />
            </Route>

            <Route path="*" element={<NotFoundPage />} />
          </Route>
        </Routes>
      </AppShell>
      {canBrowseLexicon && <SpotlightDialog open={spotlightOpen} onOpenChange={setSpotlightOpen} />}
    </>
  );
}

export function App() {
  const navigate = useNavigate();
  const handleLogoutNavigate = useCallback(() => {
    void navigate("/login", { replace: true });
  }, [navigate]);

  return (
    <ApiClientProvider client={apiClient}>
      <ShortcutProvider>
        <AuthProvider
          onLogoutNavigate={handleLogoutNavigate}
          subscribeAuthError={subscribeAuthError}
        >
          <AppContent />
        </AuthProvider>
      </ShortcutProvider>
    </ApiClientProvider>
  );
}
