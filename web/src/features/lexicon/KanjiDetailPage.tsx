import "./LexiconMonograph.css";
import "./KanjiDetailPage.css";
import { ApiError, type KanjiReading } from "@momiji/core/api";
import {
  buildLexiconPath,
  groupKanjiReadings,
  isLocaleFallback,
  JOYO_GRADES,
} from "@momiji/core/lexicon";
import { useEntryOverlay, useOverlayBadgesLookup, usePatchOverlayMutation } from "@momiji/react";
import { useQuery } from "@tanstack/react-query";
import { useMemo } from "react";
import { useTranslation } from "react-i18next";
import { Link, useParams, useSearchParams } from "react-router";
import { apiClient } from "../../lib/api";
import { useDocumentTitle } from "../../lib/useDocumentTitle";
import { AlertBanner, Button, EmptyState, Icon, Surface } from "../../ui";
import { useOptionalAuth } from "../auth";
import {
  EntryOverlayHeaderActions,
  EntrySynonymsSection,
  PersonalStudyNotesSection,
} from "../overlays";
import {
  buildDeckReferenceFromEffective,
  DeckContextBanner,
  toLockedCategories,
  useDeckStudyContext,
} from "./DeckStudyContext";
import { KanjiNotesSection } from "./KanjiNotesSection";
import { KanjiReadingsSection } from "./KanjiReadingsSection";
import { KanjiStructureSection } from "./KanjiStructureSection";
import {
  deriveCustomReadingKeys,
  deriveDisplayReadings,
  deriveHiddenReadings,
  deriveSortedComponents,
  deriveSplitMeanings,
  deriveToggledReadingRules,
} from "./kanjiDetailDerivations";
import { getRikushoIconName } from "./lexiconIconMap";
import { useCurrentLocale } from "./lexiconLocale";
import { MonographKanjiPreviewGrid } from "./MonographKanjiPreviewGrid";
import { StrokeOrderDiagram } from "./StrokeOrderDiagram";
import { useLexiconErrorMessage } from "./useLexiconErrorMessage";

export function KanjiDetailPage() {
  const { kanjiId } = useParams<{ kanjiId: string }>();
  const [searchParams] = useSearchParams();
  const deckId = searchParams.get("deck")?.trim() || undefined;
  const { t } = useTranslation(["lexicon", "collections"]);
  const locale = useCurrentLocale();
  const auth = useOptionalAuth();
  const isAuthenticated = Boolean(auth?.user && !auth.user.mustChangePassword);

  const detailQuery = useQuery({
    queryKey: ["kanji", "detail", kanjiId, locale],
    enabled: Boolean(kanjiId),
    queryFn: ({ signal }) => apiClient.kanji.get(kanjiId ?? "", { locale }, { signal }),
  });

  const kanji = detailQuery.data;

  const overlayQuery = useEntryOverlay(kanji?.id, isAuthenticated);
  const patchOverlay = usePatchOverlayMutation(kanji?.id ?? "");
  const { deckQuery, effectiveQuery } = useDeckStudyContext(
    deckId,
    kanji?.id,
    isAuthenticated,
    locale,
  );
  const effective = deckId && isAuthenticated ? effectiveQuery.data : undefined;
  const lockedCategories = useMemo(
    () => toLockedCategories(effective?.lockedCategories),
    [effective?.lockedCategories],
  );
  const readingsLocked = Boolean(
    effective && (!effective.applyPersonalOverlays || lockedCategories.includes("readings")),
  );
  const meaningsLocked = Boolean(
    effective && (!effective.applyPersonalOverlays || lockedCategories.includes("meanings")),
  );
  const deckTitle = deckQuery.data?.title ?? effective?.lockedByDeckTitle ?? "";
  const deckReference = useMemo(
    () => buildDeckReferenceFromEffective(effective, deckQuery.data?.title),
    [effective, deckQuery.data?.title],
  );

  const usedInQuery = useQuery({
    queryKey: ["kanji", "usedInPreview", kanji?.id, locale],
    enabled: Boolean(kanji && kanji.usedInKanjiCount > 0),
    queryFn: ({ signal }) =>
      apiClient.kanji.list({ componentId: kanji?.id, locale, limit: 12 }, { signal }),
  });

  const usedInIds = useMemo(
    () => (usedInQuery.data?.items ?? []).map((item) => item.id),
    [usedInQuery.data],
  );
  const { badgeMap: usedInBadges } = useOverlayBadgesLookup(usedInIds, isAuthenticated);

  useDocumentTitle(
    kanji ? t("meta.title_kanji_detail", { character: kanji.character }) : t("meta.title_kanji"),
  );

  const errorMessage = useLexiconErrorMessage(detailQuery.error);

  const splitMeanings = useMemo(() => deriveSplitMeanings(kanji, effective), [effective, kanji]);
  const personalCustomReadingKeys = useMemo(
    () => deriveCustomReadingKeys(overlayQuery.data?.customReadings),
    [overlayQuery.data?.customReadings],
  );
  const allDisplayReadings = useMemo(
    () =>
      deriveDisplayReadings(kanji, effective, isAuthenticated, overlayQuery.data?.customReadings),
    [effective, isAuthenticated, kanji, overlayQuery.data?.customReadings],
  );
  const groupedReadings = useMemo(
    () => groupKanjiReadings(allDisplayReadings),
    [allDisplayReadings],
  );
  const validHiddenReadings = useMemo(
    () => deriveHiddenReadings(kanji, effective, isAuthenticated, overlayQuery.data),
    [effective, isAuthenticated, kanji, overlayQuery.data],
  );
  const sortedComponents = useMemo(
    () => deriveSortedComponents(kanji?.components),
    [kanji?.components],
  );

  const backLink = (
    <Link className="lexicon-back-link" to={buildLexiconPath("kanji")}>
      <Icon name="arrow-left" className="icon-sm" />
      <span>{t("kanji_detail.back_to_index")}</span>
    </Link>
  );

  if (detailQuery.isPending) {
    return (
      <div className="kanji-detail-wrap">
        {backLink}
        <p className="loading-indicator" role="status">
          {t("kanji_detail.loading")}
        </p>
      </div>
    );
  }

  if (detailQuery.isError) {
    const isNotFound = detailQuery.error instanceof ApiError && detailQuery.error.status === 404;
    return (
      <div className="kanji-detail-wrap">
        {backLink}
        {isNotFound ? (
          <EmptyState
            title={t("kanji_detail.not_found_title")}
            description={t("kanji_detail.not_found_body")}
          />
        ) : (
          <AlertBanner
            tone="error"
            action={
              <Button variant="secondary" onClick={() => void detailQuery.refetch()}>
                {t("pagination.retry")}
              </Button>
            }
          >
            {errorMessage}
          </AlertBanner>
        )}
      </div>
    );
  }

  if (!kanji) {
    return null;
  }

  const primaryTitle =
    splitMeanings.primary.length > 0
      ? splitMeanings.primary.map((m) => m.text).join(", ")
      : splitMeanings.secondary.map((m) => m.text).join(", ");
  const secondaryText =
    splitMeanings.primary.length > 0 ? splitMeanings.secondary.map((m) => m.text).join(", ") : "";
  const fallback = isLocaleFallback(locale, kanji.resolvedLocale);

  const handleToggleReading = (reading: KanjiReading) => {
    if (!isAuthenticated || readingsLocked) {
      return;
    }
    const mode = overlayQuery.data?.readingSelectionMode ?? "all_except_hidden";
    const nextRules = deriveToggledReadingRules(
      kanji.readings,
      overlayQuery.data?.readingRules,
      reading,
    );
    patchOverlay.mutate({
      readingSelectionMode: mode,
      readingRules: nextRules,
    });
  };

  return (
    <div className="kanji-detail-wrap">
      {backLink}

      {deckId && isAuthenticated && (deckQuery.data || effective) && (
        <DeckContextBanner
          deckId={deckId}
          deckTitle={deckTitle || deckId}
          allowOverlays={effective ? effective.effectivePolicy.allowOverlays : true}
        />
      )}

      <article className="monograph-shell">
        <div className="monograph-top-grid">
          <div className="monograph-hero-box">
            <Surface
              variant="carved"
              padding="sm"
              radius="squircle"
              className="monograph-kanji-halo"
            >
              <span className="monograph-hero-char" lang="ja">
                {kanji.character}
              </span>
            </Surface>
          </div>

          <div className="kanji-meanings-block">
            {fallback && (
              <Surface
                variant="well"
                padding="none"
                radius="squircle-sm"
                className="locale-fallback-notice"
                role="status"
              >
                {t("locale_fallback.notice")}
              </Surface>
            )}

            <div className="monograph-header-row">
              <div className="monograph-header-title-wrap">
                <h1>{primaryTitle || kanji.character}</h1>
                {secondaryText && <p className="kanji-secondary-meanings">{secondaryText}</p>}
                {isAuthenticated && (
                  <EntrySynonymsSection
                    key={kanji.id}
                    entryId={kanji.id}
                    overlay={overlayQuery.data}
                    readOnly={meaningsLocked}
                    synonymsOverride={
                      effective && meaningsLocked
                        ? effective.meanings
                            .filter((m) => m.source !== "base")
                            .map((m) => m.meaning)
                        : undefined
                    }
                  />
                )}
              </div>
              {isAuthenticated && (
                <EntryOverlayHeaderActions
                  entryId={kanji.id}
                  entryKind="kanji"
                  entryLabel={primaryTitle || kanji.character}
                  overlay={overlayQuery.data}
                />
              )}
            </div>

            <div className="monograph-chips-row">
              <span className="chip">{t("counts.strokes", { count: kanji.strokeCount })}</span>
              {kanji.jlptLevel !== null && kanji.jlptLevel !== undefined && (
                <span className="chip">{t(`jlpt.n${kanji.jlptLevel}`)}</span>
              )}
              {kanji.joyoGrade !== null && kanji.joyoGrade !== undefined && (
                <span className="chip">
                  {(JOYO_GRADES as readonly number[]).includes(kanji.joyoGrade)
                    ? t(`grade.g${kanji.joyoGrade}`)
                    : t("grade.short", { grade: kanji.joyoGrade })}
                </span>
              )}
              {kanji.frequencyRank !== null && kanji.frequencyRank !== undefined && (
                <span className="chip">
                  {t("kanji_detail.frequency", { rank: kanji.frequencyRank })}
                </span>
              )}
              {kanji.compositionType && (
                <span
                  className={
                    kanji.compositionType === "phono_semantic" ? "chip chip-phonetic" : "chip"
                  }
                >
                  <Icon name={getRikushoIconName(kanji.compositionType)} className="icon-sm" />
                  <span>{t(`composition.${kanji.compositionType}`)}</span>
                </span>
              )}
            </div>

            <KanjiReadingsSection
              key={kanji.id}
              groupedReadings={groupedReadings}
              hiddenReadings={validHiddenReadings}
              personalCustomReadingKeys={personalCustomReadingKeys}
              isAuthenticated={isAuthenticated}
              isReadingsLocked={readingsLocked}
              isMutating={patchOverlay.isPending}
              mutationError={patchOverlay.isError ? patchOverlay.error : null}
              onToggleReading={handleToggleReading}
              onResetMutationError={() => patchOverlay.reset()}
            />
          </div>
        </div>

        <StrokeOrderDiagram character={kanji.character} strokePaths={kanji.strokePaths} />

        <KanjiStructureSection
          kangxiRadical={kanji.kangxiRadical}
          components={sortedComponents}
          derivedRadicals={kanji.derivedRadicals}
        />

        <KanjiNotesSection
          meaningMnemonic={kanji.meaningMnemonic}
          readingMnemonic={kanji.readingMnemonic}
          etymologyNote={kanji.etymologyNote}
          effective={effective}
        />

        {isAuthenticated && (
          <PersonalStudyNotesSection
            key={kanji.id}
            entryId={kanji.id}
            entryKind="kanji"
            entryLabel={primaryTitle || kanji.character}
            overlay={overlayQuery.data}
            canonicalReadings={kanji.readings}
            canonicalMeanings={kanji.meanings}
            deckReference={deckReference}
          />
        )}

        {kanji.tags.length > 0 && (
          <section className="monograph-section" aria-labelledby="kanji-tags-heading">
            <h2 id="kanji-tags-heading">{t("kanji_detail.tags_heading")}</h2>
            <div className="monograph-chips-row">
              {kanji.tags.map((tag) => (
                <span key={`${tag.key}:${tag.value}`} className="chip">
                  {tag.value ? `${tag.key}: ${tag.value}` : tag.key}
                </span>
              ))}
            </div>
          </section>
        )}

        {kanji.usedInKanjiCount > 0 && (
          <MonographKanjiPreviewGrid
            headingId="kanji-used-in-heading"
            heading={t("kanji_detail.used_in_heading")}
            countLabel={t("counts.used_in_kanji", { count: kanji.usedInKanjiCount })}
            viewAllTo={buildLexiconPath("kanji", [["componentId", kanji.id]])}
            viewAllLabel={t("kanji_detail.used_in_view_all", { character: kanji.character })}
            isLoading={usedInQuery.isPending}
            items={usedInQuery.data?.items}
            badgeMap={usedInBadges}
          />
        )}

        <footer className="monograph-colophon">
          <span>{t("kanji_detail.unicode_colophon", { codepoint: kanji.codepoint })}</span>
        </footer>
      </article>
    </div>
  );
}
