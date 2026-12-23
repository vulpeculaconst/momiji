import "./LexiconMonograph.css";
import "./KanjiDetailPage.css";
import {
  ApiError,
  type CollectionItemDTO,
  type KanjiListItem,
  type KanjiReading,
  type VocabListItem,
} from "@momiji/core/api";
import { getEntryLexiconPath } from "@momiji/core/collections";
import {
  buildLexiconPath,
  deriveCustomReadingKeys,
  deriveDisplayReadings,
  deriveHiddenReadings,
  deriveSortedComponents,
  deriveSplitMeanings,
  deriveToggledReadingRules,
  getRikushoIconName,
  groupKanjiReadings,
  isLocaleFallback,
  JOYO_GRADES,
} from "@momiji/core/lexicon";
import { fromApiRichDoc } from "@momiji/core/overlays";
import { isEmptyRichDoc } from "@momiji/core/richtext";
import {
  useEntryOverlay,
  useKanjiDetailQuery,
  useKanjiUsedInPreviewQuery,
  useKanjiVocabPreviewQuery,
  useLexiconErrorMessage,
  useLocale,
  useOverlayBadgesLookup,
  usePatchOverlayMutation,
} from "@momiji/react";
import { useDeckStudyContext } from "@momiji/react/collections";
import { useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useParams, useSearchParams } from "react-router";
import { useDocumentTitle } from "../../lib/useDocumentTitle";
import { AlertBanner, Button, EmptyState, EntitySpecimen, Icon, Surface } from "../../ui";
import { useOptionalAuth } from "../auth";
import { CollectionItemOverlayDialog } from "../collections/CollectionItemOverlayDialog";
import {
  EntryOverlayHeaderActions,
  EntrySynonymsSection,
  PersonalStudyNotesSection,
} from "../overlays";
import { DeckContextBanner } from "./DeckStudyContext";
import { KanjiNotesSection } from "./KanjiNotesSection";
import { KanjiReadingsSection } from "./KanjiReadingsSection";
import { KanjiStructureSection } from "./KanjiStructureSection";
import { KanjiWriteSection } from "./KanjiWriteSection";
import { MonographKanjiPreviewGrid } from "./MonographKanjiPreviewGrid";
import { VocabResultList } from "./VocabResultList";

const EMPTY_KANJI_ITEMS: readonly KanjiListItem[] = [];
const EMPTY_VOCAB_ITEMS: readonly VocabListItem[] = [];

export function KanjiDetailPage() {
  const { kanjiId } = useParams<{ kanjiId: string }>();
  const [searchParams] = useSearchParams();
  const deckId = searchParams.get("deck")?.trim() || undefined;
  const { t } = useTranslation(["lexicon", "collections"]);
  const locale = useLocale();
  const auth = useOptionalAuth();
  const isAuthenticated = Boolean(auth?.user && !auth.user.mustChangePassword);

  const detailQuery = useKanjiDetailQuery(kanjiId, locale);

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
  const isDeckContext = Boolean(
    deckId && isAuthenticated && (effective || effectiveQuery.isPending),
  );
  const deckTitle = deckQuery.data?.title ?? "";
  const canEditDeckCard = Boolean(deckId && effective && deckQuery.data?.permissions?.canEdit);
  const [deckEditOpen, setDeckEditOpen] = useState(false);

  const deckItemForDialog = useMemo<CollectionItemDTO | null>(() => {
    if (!deckEditOpen || !effective) {
      return null;
    }
    return {
      entry: effective.entry,
      parentEntryId: null,
      parentRole: null,
      note: effective.deckNote,
      position: 0,
      overlaySummary: {
        hasOverlay: true,
        readingSelectionMode: effective.deckOverlay.readingSelectionMode,
        activeReadingCount: effective.readings.length,
        totalReadingCount: effective.readings.length + effective.hiddenCanonicalReadings.length,
        activeReadings: effective.readings,
        customReadings: effective.deckOverlay.customReadings,
        effectiveMeanings: [],
        hasMnemonic:
          !isEmptyRichDoc(fromApiRichDoc(effective.meaningMnemonic)) ||
          !isEmptyRichDoc(fromApiRichDoc(effective.readingMnemonic)),
        hasNote: !isEmptyRichDoc(fromApiRichDoc(effective.deckNote)),
      },
      createdAt: "",
      updatedAt: "",
    };
  }, [deckEditOpen, effective]);

  const usedInQuery = useKanjiUsedInPreviewQuery(
    kanji?.id,
    locale,
    Boolean(kanji && kanji.usedInKanjiCount > 0),
  );

  const usedInIds = useMemo(
    () => (usedInQuery.data?.items ?? EMPTY_KANJI_ITEMS).map((item) => item.id),
    [usedInQuery.data],
  );
  const { badgeMap: usedInBadges } = useOverlayBadgesLookup(usedInIds, isAuthenticated);

  const usedInVocabQuery = useKanjiVocabPreviewQuery(
    kanji?.id,
    locale,
    Boolean(kanji && kanji.usedInVocabCount > 0),
  );
  const usedInVocabIds = useMemo(
    () => (usedInVocabQuery.data?.items ?? EMPTY_VOCAB_ITEMS).map((item) => item.id),
    [usedInVocabQuery.data],
  );
  const { badgeMap: usedInVocabBadges } = useOverlayBadgesLookup(usedInVocabIds, isAuthenticated);

  useDocumentTitle(
    kanji ? t("meta.title_kanji_detail", { character: kanji.character }) : t("meta.title_kanji"),
  );

  const errorMessage = useLexiconErrorMessage(detailQuery.error);
  const usedInVocabErrorMessage = useLexiconErrorMessage(usedInVocabQuery.error);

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
    if (!isAuthenticated || isDeckContext) {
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
          lexiconPath={getEntryLexiconPath({ id: kanji.id, kind: "kanji" })}
          enabledLocales={
            effective?.enabledLocales ?? deckQuery.data?.effectiveSettings.enabledLocales
          }
          onEditDeckCard={canEditDeckCard ? () => setDeckEditOpen(true) : undefined}
        />
      )}

      {deckId && canEditDeckCard && (
        <CollectionItemOverlayDialog
          item={deckItemForDialog}
          collectionId={deckId}
          collectionTitle={deckTitle || deckId}
          locale={locale}
          onClose={() => setDeckEditOpen(false)}
        />
      )}

      <article className="monograph-shell">
        <div className="monograph-top-grid">
          <div className="monograph-hero-box">
            <EntitySpecimen kind="kanji" character={kanji.character} size="hero" />
          </div>

          <div className="kanji-meanings-block">
            {effective
              ? effective.resolvedMeaningLocale &&
                effective.resolvedMeaningLocale !== effective.activeLocale && (
                  <Surface
                    variant="well"
                    padding="none"
                    radius="squircle-sm"
                    className="locale-fallback-notice"
                    role="status"
                  >
                    {t("collections:study_context.meaning_fallback_notice", {
                      locale: effective.resolvedMeaningLocale.toUpperCase(),
                      requested: effective.activeLocale.toUpperCase(),
                    })}
                  </Surface>
                )
              : fallback && (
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
                <h1 lang={effective?.resolvedMeaningLocale || undefined}>
                  {primaryTitle || kanji.character}
                </h1>
                {secondaryText && (
                  <p
                    className="kanji-secondary-meanings"
                    lang={effective?.resolvedMeaningLocale || undefined}
                  >
                    {secondaryText}
                  </p>
                )}
                {isAuthenticated && (
                  <EntrySynonymsSection
                    key={kanji.id}
                    entryId={kanji.id}
                    overlay={overlayQuery.data}
                    readOnly={isDeckContext}
                    synonymsOverride={
                      effective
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
              isReadingsLocked={isDeckContext}
              isMutating={patchOverlay.isPending}
              mutationError={patchOverlay.isError ? patchOverlay.error : null}
              onToggleReading={handleToggleReading}
              onResetMutationError={() => patchOverlay.reset()}
            />
          </div>
        </div>

        <KanjiWriteSection
          key={`write:${kanji.id}`}
          character={kanji.character}
          strokePaths={kanji.strokePaths}
        />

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
            key={`notes:${kanji.id}`}
            entryId={kanji.id}
            entryKind="kanji"
            entryLabel={primaryTitle || kanji.character}
            overlay={overlayQuery.data}
            canonicalReadings={kanji.readings}
            canonicalMeanings={kanji.meanings}
            hideCustomizeAction={isDeckContext}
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

        {kanji.usedInVocabCount > 0 && (
          <section className="monograph-section" aria-labelledby="kanji-used-in-vocab-heading">
            <div className="monograph-section-head">
              <h2 id="kanji-used-in-vocab-heading">
                {t("vocab.used_in_vocab_heading", { character: kanji.character })}
              </h2>
              <Link
                className="monograph-view-all-link"
                to={buildLexiconPath("vocab", [["kanjiId", kanji.id]])}
              >
                <span>{t("vocab.view_all_vocab", { count: kanji.usedInVocabCount })}</span>
                <Icon name="arrow-right" className="icon-sm" />
              </Link>
            </div>
            {usedInVocabQuery.isPending ? (
              <p className="loading-indicator" role="status">
                {t("vocab.loading")}
              </p>
            ) : usedInVocabQuery.isError ? (
              <AlertBanner
                tone="error"
                action={
                  <Button variant="secondary" onClick={() => void usedInVocabQuery.refetch()}>
                    {t("pagination.retry")}
                  </Button>
                }
              >
                {usedInVocabErrorMessage}
              </AlertBanner>
            ) : (
              usedInVocabQuery.data &&
              usedInVocabQuery.data.items.length > 0 && (
                <VocabResultList
                  items={usedInVocabQuery.data.items}
                  locale={locale}
                  badgeMap={usedInVocabBadges}
                  showCommonBadge={false}
                  compact
                />
              )
            )}
          </section>
        )}

        <footer className="monograph-colophon">
          <span>{t("kanji_detail.unicode_colophon", { codepoint: kanji.codepoint })}</span>
        </footer>
      </article>
    </div>
  );
}
