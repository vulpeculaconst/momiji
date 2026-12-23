import "./LexiconMonograph.css";
import "./RadicalDetailPage.css";
import {
  ApiError,
  type CollectionItemDTO,
  type KanjiListItem,
  type KanjiMeaning,
} from "@momiji/core/api";
import { getEntryLexiconPath } from "@momiji/core/collections";
import { buildLexiconPath, getPositionIconName, isLocaleFallback } from "@momiji/core/lexicon";
import { fromApiRichDoc } from "@momiji/core/overlays";
import { isEmptyRichDoc } from "@momiji/core/richtext";
import {
  useEntryOverlay,
  useLexiconErrorMessage,
  useLocale,
  useOverlayBadgesLookup,
  usePositionLabel,
  useRadicalCanonicalQuery,
  useRadicalDetailQuery,
  useRadicalUsedInQuery,
} from "@momiji/react";
import { useDeckStudyContext } from "@momiji/react/collections";
import { useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useParams, useSearchParams } from "react-router";
import { useDocumentTitle } from "../../lib/useDocumentTitle";
import {
  AlertBanner,
  Button,
  EmptyState,
  EntitySpecimen,
  Icon,
  RichTextRenderer,
  Surface,
} from "../../ui";
import { useOptionalAuth } from "../auth";
import { CollectionItemOverlayDialog } from "../collections/CollectionItemOverlayDialog";
import {
  EntryOverlayHeaderActions,
  EntrySynonymsSection,
  PersonalStudyNotesSection,
} from "../overlays";
import { DeckContextBanner, MnemonicWithPeek } from "./DeckStudyContext";
import { MonographKanjiPreviewGrid } from "./MonographKanjiPreviewGrid";

const EMPTY_KANJI_ITEMS: readonly KanjiListItem[] = [];

export function RadicalDetailPage() {
  const { radicalId } = useParams<{ radicalId: string }>();
  const [searchParams] = useSearchParams();
  const deckId = searchParams.get("deck")?.trim() || undefined;
  const { t } = useTranslation(["lexicon", "collections"]);
  const locale = useLocale();
  const formatPosition = usePositionLabel();
  const auth = useOptionalAuth();
  const isAuthenticated = Boolean(auth?.user && !auth.user.mustChangePassword);

  const detailQuery = useRadicalDetailQuery(radicalId, locale);

  const radical = detailQuery.data;

  const overlayQuery = useEntryOverlay(radical?.id, isAuthenticated);
  const { deckQuery, effectiveQuery } = useDeckStudyContext(
    deckId,
    radical?.id,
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
        activeReadingCount: 0,
        totalReadingCount: 0,
        activeReadings: [],
        customReadings: [],
        effectiveMeanings: [],
        hasMnemonic: !isEmptyRichDoc(fromApiRichDoc(effective.meaningMnemonic)),
        hasNote: !isEmptyRichDoc(fromApiRichDoc(effective.deckNote)),
      },
      createdAt: "",
      updatedAt: "",
    };
  }, [deckEditOpen, effective]);
  const canonicalMeanings = useMemo<KanjiMeaning[]>(
    () =>
      radical
        ? [
            {
              text: radical.name,
              isPrimary: true,
              sortOrder: 0,
              resolvedLocale: radical.resolvedLocale,
            },
          ]
        : [],
    [radical],
  );

  const canonicalQuery = useRadicalCanonicalQuery(radical?.canonicalRadicalId, locale);

  const usedInQuery = useRadicalUsedInQuery(
    radical?.id,
    locale,
    Boolean(radical && radical.usedInKanjiCount > 0),
  );

  const usedInIds = useMemo(
    () => (usedInQuery.data?.items ?? EMPTY_KANJI_ITEMS).map((item) => item.id),
    [usedInQuery.data],
  );
  const { badgeMap: usedInBadges } = useOverlayBadgesLookup(usedInIds, isAuthenticated);

  useDocumentTitle(
    radical ? t("meta.title_radical_detail", { name: radical.name }) : t("meta.title_radicals"),
  );

  const errorMessage = useLexiconErrorMessage(detailQuery.error);

  const backLink = (
    <Link className="lexicon-back-link" to={buildLexiconPath("radicals")}>
      <Icon name="arrow-left" className="icon-sm" />
      <span>{t("radical_detail.back_to_index")}</span>
    </Link>
  );

  if (detailQuery.isPending) {
    return (
      <div className="radical-detail-wrap">
        {backLink}
        <p className="loading-indicator" role="status">
          {t("radical_detail.loading")}
        </p>
      </div>
    );
  }

  if (detailQuery.isError) {
    const isNotFound = detailQuery.error instanceof ApiError && detailQuery.error.status === 404;
    return (
      <div className="radical-detail-wrap">
        {backLink}
        {isNotFound ? (
          <EmptyState
            title={t("radical_detail.not_found_title")}
            description={t("radical_detail.not_found_body")}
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

  if (!radical) {
    return null;
  }

  const fallback = isLocaleFallback(locale, radical.resolvedLocale);
  const effectiveRadicalMeanings = effective?.meanings.filter((m) => m.source === "base") ?? [];
  const resolvedHeadingName =
    effectiveRadicalMeanings.length > 0
      ? effectiveRadicalMeanings.map((m) => m.meaning).join(", ")
      : effective && effective.meanings.length > 0
        ? effective.meanings.map((m) => m.meaning).join(", ")
        : radical.name;
  const baseMnemonicDoc = fromApiRichDoc(radical.mnemonic);
  const effMeaningMnemonicDoc = fromApiRichDoc(effective?.meaningMnemonic);
  const effCanonicalMeaningDoc = fromApiRichDoc(effective?.canonicalMeaningMnemonic);
  const effDeckNoteDoc = fromApiRichDoc(effective?.deckNote);
  const hasMnemonicSection = effective
    ? !isEmptyRichDoc(effMeaningMnemonicDoc) || !isEmptyRichDoc(effDeckNoteDoc)
    : !isEmptyRichDoc(baseMnemonicDoc);

  return (
    <div className="radical-detail-wrap">
      {backLink}

      {deckId && isAuthenticated && (deckQuery.data || effective) && (
        <DeckContextBanner
          deckId={deckId}
          deckTitle={deckTitle || deckId}
          lexiconPath={getEntryLexiconPath({ id: radical.id, kind: "radical" })}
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
            <EntitySpecimen kind="radical" character={radical.character} size="hero" />
          </div>

          <div className="radical-header-block">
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
                <h1 lang={effective?.resolvedMeaningLocale || undefined}>{resolvedHeadingName}</h1>
                {radical.japaneseName.trim() && (
                  <p className="radical-japanese-name" lang="ja">
                    <span className="visually-hidden">{t("radical_detail.japanese_name")}: </span>
                    {radical.japaneseName}
                  </p>
                )}
                {!radical.character?.trim() && (
                  <p className="lexicon-radical-slug">{radical.slug}</p>
                )}
                {isAuthenticated && (
                  <EntrySynonymsSection
                    key={radical.id}
                    entryId={radical.id}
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
                  entryId={radical.id}
                  entryKind="radical"
                  entryLabel={radical.name}
                  overlay={overlayQuery.data}
                />
              )}
            </div>

            <div className="monograph-chips-row">
              <span className="chip">
                {radical.kangxiNumber !== null
                  ? t("radical_detail.kangxi_number", { number: radical.kangxiNumber })
                  : t("radical_detail.non_kangxi")}
              </span>
              <span className="chip">{t("counts.strokes", { count: radical.strokeCount })}</span>
            </div>

            <dl className="radical-meta-dl">
              <div className="reading-group-row">
                <dt className="field-kicker">{t("radical_detail.positions_heading")}</dt>
                <dd>
                  {radical.positions.length === 0 ? (
                    <span className="loading-indicator">{t("radical_detail.positions_empty")}</span>
                  ) : (
                    radical.positions.map((pos) => {
                      const posIcon = getPositionIconName(pos);
                      return (
                        <span key={pos} className="badge">
                          {posIcon && <Icon name={posIcon} className="icon-sm" />}
                          <span>{formatPosition(pos)}</span>
                        </span>
                      );
                    })
                  )}
                </dd>
              </div>

              {radical.canonicalRadicalId && (
                <div className="reading-group-row">
                  <dt className="field-kicker">{t("radical_detail.canonical_heading")}</dt>
                  <dd>
                    <Link
                      className="radical-variant-link"
                      data-entity="radical"
                      to={`/lexicon/radicals/${radical.canonicalRadicalId}`}
                    >
                      {canonicalQuery.data ? (
                        <>
                          <EntitySpecimen
                            kind="radical"
                            character={canonicalQuery.data.character}
                            size="xs"
                          />
                          <span>{canonicalQuery.data.name}</span>
                          {!canonicalQuery.data.character?.trim() && (
                            <span className="lexicon-radical-slug">{canonicalQuery.data.slug}</span>
                          )}
                        </>
                      ) : (
                        <span>{t("radical_detail.canonical_link")}</span>
                      )}
                    </Link>
                  </dd>
                </div>
              )}

              {radical.originKanji && (
                <div className="reading-group-row">
                  <dt className="field-kicker">{t("radical_detail.origin_kanji_heading")}</dt>
                  <dd>
                    <Link
                      className="radical-variant-link"
                      data-entity="kanji"
                      to={`/lexicon/kanji/${radical.originKanji.id}`}
                    >
                      <EntitySpecimen
                        kind="kanji"
                        character={radical.originKanji.character}
                        size="xs"
                      />
                      <span className="badge">
                        {t("counts.strokes", { count: radical.originKanji.strokeCount })}
                      </span>
                    </Link>
                  </dd>
                </div>
              )}
            </dl>
          </div>
        </div>

        {radical.variants.length > 0 && (
          <section className="monograph-section" aria-labelledby="radical-variants-heading">
            <div className="monograph-section-head">
              <div>
                <h2 id="radical-variants-heading">{t("radical_detail.variants_heading")}</h2>
                <p className="loading-indicator">
                  {t("counts.variants", { count: radical.variants.length })}
                </p>
              </div>
              <Link
                className="monograph-view-all-link"
                to={buildLexiconPath("radicals", [["canonicalRadicalId", radical.id]])}
              >
                <span>{t("radical_detail.variants_heading")}</span>
                <Icon name="arrow-right" className="icon-sm" />
              </Link>
            </div>

            <ul className="radical-variants-list">
              {radical.variants.map((variant) => (
                <li key={variant.id}>
                  <Link
                    className="radical-variant-link"
                    data-entity="radical"
                    to={`/lexicon/radicals/${variant.id}`}
                  >
                    <EntitySpecimen kind="radical" character={variant.character} size="xs" />
                    <span>{variant.name}</span>
                    {!variant.character?.trim() && (
                      <span className="lexicon-radical-slug">{variant.slug}</span>
                    )}
                  </Link>
                </li>
              ))}
            </ul>
          </section>
        )}

        {hasMnemonicSection && (
          <section className="monograph-section" aria-labelledby="radical-mnemonic-heading">
            <h2 id="radical-mnemonic-heading">{t("radical_detail.mnemonic_heading")}</h2>
            {effective ? (
              <dl className="kanji-notes-list">
                {!isEmptyRichDoc(effMeaningMnemonicDoc) && (
                  <MnemonicWithPeek
                    label={t("radical_detail.mnemonic_heading")}
                    doc={effMeaningMnemonicDoc}
                    source={effective.meaningMnemonicSource}
                    locale={effective.meaningMnemonicLocale}
                    activeLocale={effective.activeLocale}
                    baseMnemonic={
                      !isEmptyRichDoc(effCanonicalMeaningDoc)
                        ? effCanonicalMeaningDoc
                        : baseMnemonicDoc
                    }
                  />
                )}
                {!isEmptyRichDoc(effDeckNoteDoc) && (
                  <div className="kanji-note-entry">
                    <dt className="field-kicker">
                      {t("collections:study_context.deck_note_heading")}
                    </dt>
                    <dd className="prose">
                      <RichTextRenderer doc={effDeckNoteDoc} headingLevelOffset={1} />
                    </dd>
                  </div>
                )}
              </dl>
            ) : (
              <div className="prose">
                <RichTextRenderer doc={baseMnemonicDoc} headingLevelOffset={1} />
              </div>
            )}
          </section>
        )}

        {isAuthenticated && (
          <PersonalStudyNotesSection
            key={radical.id}
            entryId={radical.id}
            entryKind="radical"
            entryLabel={resolvedHeadingName}
            overlay={overlayQuery.data}
            canonicalMeanings={canonicalMeanings}
            hideCustomizeAction={isDeckContext}
          />
        )}

        {radical.tags.length > 0 && (
          <section className="monograph-section" aria-labelledby="radical-tags-heading">
            <h2 id="radical-tags-heading">{t("radical_detail.tags_heading")}</h2>
            <div className="monograph-chips-row">
              {radical.tags.map((tag) => (
                <span key={`${tag.key}:${tag.value}`} className="chip">
                  {tag.value ? `${tag.key}: ${tag.value}` : tag.key}
                </span>
              ))}
            </div>
          </section>
        )}

        {radical.usedInKanjiCount > 0 && (
          <MonographKanjiPreviewGrid
            headingId="radical-used-in-heading"
            heading={t("radical_detail.used_in_heading")}
            countLabel={t("counts.used_in_kanji", { count: radical.usedInKanjiCount })}
            viewAllTo={buildLexiconPath("kanji", [["radicalId", radical.id]])}
            viewAllLabel={t("radical_detail.used_in_view_all")}
            isLoading={usedInQuery.isPending}
            items={usedInQuery.data?.items}
            badgeMap={usedInBadges}
          />
        )}

        {radical.character && (
          <footer className="monograph-colophon">
            <span>{t("radical_detail.slug_colophon", { slug: radical.slug })}</span>
          </footer>
        )}
      </article>
    </div>
  );
}
