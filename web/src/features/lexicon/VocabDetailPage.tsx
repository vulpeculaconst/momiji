import "./LexiconMonograph.css";
import "./KanjiDetailPage.css";
import "./VocabDetailPage.css";
import {
  ApiError,
  type CollectionItemDTO,
  type KanjiMeaning,
  type VocabDetail,
} from "@momiji/core/api";
import { getEntryLexiconPath } from "@momiji/core/collections";
import { buildLexiconPath, getVocabPOSCodeI18nKey, isLocaleFallback } from "@momiji/core/lexicon";
import {
  fromApiRichDoc,
  isReadingSelected,
  type OverlayCanonicalReading,
  readingNaturalKey,
} from "@momiji/core/overlays";
import { isEmptyRichDoc } from "@momiji/core/richtext";
import {
  useEntryOverlay,
  useLexiconErrorMessage,
  useLocale,
  usePatchOverlayMutation,
  useVocabDetailQuery,
} from "@momiji/react";
import { useDeckStudyContext } from "@momiji/react/collections";
import { useEffect, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useParams, useSearchParams } from "react-router";
import { JA_SPAN_TOKEN, renderWithJaSpan } from "../../lib/renderWithJaSpan";
import { useDocumentTitle } from "../../lib/useDocumentTitle";
import {
  AlertBanner,
  ApiErrorBanner,
  Button,
  EmptyState,
  EntitySpecimen,
  Icon,
  IconButton,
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

function buildVocabCanonicalMeanings(vocab: VocabDetail): KanjiMeaning[] {
  const seen = new Set<string>();
  const out: KanjiMeaning[] = [];
  for (let sIdx = 0; sIdx < vocab.senses.length; sIdx++) {
    const sense = vocab.senses[sIdx];
    if (!sense) {
      continue;
    }
    for (const gloss of sense.glosses) {
      const text = gloss.text.trim();
      const norm = text.toLowerCase();
      if (!text || seen.has(norm)) {
        continue;
      }
      seen.add(norm);
      out.push({
        text,
        isPrimary: sIdx === 0,
        sortOrder: out.length,
      });
    }
  }
  return out;
}

export function VocabDetailPage() {
  const { vocabId } = useParams<{ vocabId: string }>();
  const [searchParams] = useSearchParams();
  const deckId = searchParams.get("deck")?.trim() || undefined;
  const { t } = useTranslation(["lexicon", "collections", "overlays"]);
  const locale = useLocale();
  const auth = useOptionalAuth();
  const isAuthenticated = Boolean(auth?.user && !auth.user.mustChangePassword);

  const detailQuery = useVocabDetailQuery(vocabId, locale);
  const vocab = detailQuery.data;

  const overlayQuery = useEntryOverlay(vocab?.id, isAuthenticated);
  const patchOverlay = usePatchOverlayMutation(vocab?.id ?? "");
  const { deckQuery, effectiveQuery } = useDeckStudyContext(
    deckId,
    vocab?.id,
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

  const [showHiddenReadings, setShowHiddenReadings] = useState(false);
  const [managingReadings, setManagingReadings] = useState(false);
  const manageReadingsBtnRef = useRef<HTMLButtonElement | null>(null);
  const doneManagingBtnRef = useRef<HTMLButtonElement | null>(null);
  const shouldFocusReadingsToggleRef = useRef(false);
  const prevVocabIdRef = useRef(vocabId);
  const resetPatchOverlay = patchOverlay.reset;

  useEffect(() => {
    if (prevVocabIdRef.current !== vocabId) {
      prevVocabIdRef.current = vocabId;
      setManagingReadings(false);
      setShowHiddenReadings(false);
      setDeckEditOpen(false);
      resetPatchOverlay();
    }
  }, [vocabId, resetPatchOverlay]);

  useEffect(() => {
    if (!shouldFocusReadingsToggleRef.current) {
      return;
    }
    shouldFocusReadingsToggleRef.current = false;
    if (managingReadings) {
      doneManagingBtnRef.current?.focus();
    } else {
      manageReadingsBtnRef.current?.focus();
    }
  }, [managingReadings]);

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

  useDocumentTitle(
    vocab ? t("meta.title_vocab_detail", { word: vocab.displayForm }) : t("meta.title_vocab"),
  );

  const errorMessage = useLexiconErrorMessage(detailQuery.error);

  const canonicalReadings = useMemo<OverlayCanonicalReading[]>(() => {
    if (!vocab) {
      return [];
    }
    return vocab.readings
      .filter((r) => !r.isSearchOnly)
      .map((r) => ({
        type: "vocab" as const,
        reading: r.text,
        okurigana: "",
        isPrimary: r.isPrimary,
        isJoyo: true,
        sortOrder: r.sortOrder,
      }));
  }, [vocab]);

  const canonicalMeanings = useMemo<KanjiMeaning[]>(
    () => (vocab ? buildVocabCanonicalMeanings(vocab) : []),
    [vocab],
  );

  const personalCustomReadingKeys = useMemo(() => {
    const set = new Set<string>();
    for (const cr of overlayQuery.data?.customReadings ?? []) {
      set.add(readingNaturalKey(cr));
    }
    return set;
  }, [overlayQuery.data?.customReadings]);

  const allDisplayReadings = useMemo<OverlayCanonicalReading[]>(() => {
    if (!vocab) {
      return [];
    }
    if (effective) {
      const visible: OverlayCanonicalReading[] = effective.readings.map((r) => ({
        type: r.readingType,
        reading: r.reading,
        okurigana: r.okurigana,
        isPrimary: r.isPrimary,
        isJoyo: true,
        sortOrder: r.sortOrder,
      }));
      const hidden: OverlayCanonicalReading[] = effective.hiddenCanonicalReadings.map((r, idx) => ({
        type: r.readingType,
        reading: r.reading,
        okurigana: r.okurigana,
        isPrimary: false,
        isJoyo: true,
        sortOrder: 1000 + idx,
      }));
      return [...visible, ...hidden];
    }
    const base = [...canonicalReadings];
    if (isAuthenticated && overlayQuery.data?.customReadings?.length) {
      const existingKeys = new Set(base.map((r) => readingNaturalKey(r)));
      for (const cr of overlayQuery.data.customReadings) {
        const key = readingNaturalKey(cr);
        if (!existingKeys.has(key)) {
          existingKeys.add(key);
          base.push({
            type: cr.readingType,
            reading: cr.reading,
            okurigana: cr.okurigana,
            isPrimary: cr.isPrimary,
            isJoyo: true,
            sortOrder: base.length + 1,
          });
        }
      }
    }
    return base;
  }, [canonicalReadings, effective, isAuthenticated, overlayQuery.data?.customReadings, vocab]);

  const hiddenKeysSet = useMemo(() => {
    const set = new Set<string>();
    if (!isAuthenticated) {
      return set;
    }
    if (effective) {
      for (const r of effective.hiddenCanonicalReadings) {
        set.add(readingNaturalKey(r));
      }
      return set;
    }
    const mode = overlayQuery.data?.readingSelectionMode ?? "all_except_hidden";
    const ruleKeys = new Set(
      (overlayQuery.data?.readingRules ?? []).map((rule) => readingNaturalKey(rule)),
    );
    for (const r of canonicalReadings) {
      if (!isReadingSelected(r, mode, ruleKeys)) {
        set.add(readingNaturalKey(r));
      }
    }
    return set;
  }, [canonicalReadings, effective, isAuthenticated, overlayQuery.data]);

  const backLink = (
    <Link className="lexicon-back-link" to={buildLexiconPath("vocab")}>
      <Icon name="arrow-left" className="icon-sm" />
      <span>{t("vocab.back_to_index")}</span>
    </Link>
  );

  if (detailQuery.isPending) {
    return (
      <div className="vocab-detail-wrap">
        {backLink}
        <p className="loading-indicator" role="status">
          {t("vocab.loading")}
        </p>
      </div>
    );
  }

  if (detailQuery.isError) {
    const isNotFound = detailQuery.error instanceof ApiError && detailQuery.error.status === 404;
    return (
      <div className="vocab-detail-wrap">
        {backLink}
        {isNotFound ? (
          <EmptyState title={t("vocab.not_found_title")} description={t("vocab.not_found_body")} />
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

  if (!vocab) {
    return null;
  }

  const firstSense = vocab.senses[0];
  const primaryTitle = effective
    ? effective.meanings
        .filter((m) => m.isPrimary)
        .map((m) => m.meaning)
        .join("; ") ||
      effective.meanings.map((m) => m.meaning).join("; ") ||
      vocab.displayForm
    : firstSense?.glosses.map((g) => g.text).join("; ") || vocab.displayForm;

  const altKanjiForms = vocab.forms
    .filter(
      (f) =>
        !f.isSearchOnly &&
        f.text.trim().length > 0 &&
        f.text.trim() !== vocab.displayForm &&
        f.text.trim() !== vocab.primaryReading,
    )
    .map((f) => f.text);
  const otherForms = vocab.forms.filter(
    (f) => !f.isSearchOnly && f.text.trim().length > 0 && f.text.trim() !== vocab.displayForm,
  );
  const baseMeaningDoc = fromApiRichDoc(vocab.meaningMnemonic);
  const baseReadingDoc = fromApiRichDoc(vocab.readingMnemonic);
  const usageNoteDoc = fromApiRichDoc(vocab.usageNote);
  const effMeaningDoc = fromApiRichDoc(effective?.meaningMnemonic);
  const effReadingDoc = fromApiRichDoc(effective?.readingMnemonic);
  const effCanonicalMeaningDoc = fromApiRichDoc(effective?.canonicalMeaningMnemonic);
  const effCanonicalReadingDoc = fromApiRichDoc(effective?.canonicalReadingMnemonic);
  const effDeckNoteDoc = fromApiRichDoc(effective?.deckNote);
  const hasNotesContent = Boolean(
    effective
      ? !isEmptyRichDoc(effMeaningDoc) ||
          !isEmptyRichDoc(effReadingDoc) ||
          !isEmptyRichDoc(effDeckNoteDoc) ||
          !isEmptyRichDoc(usageNoteDoc)
      : !isEmptyRichDoc(baseMeaningDoc) ||
          !isEmptyRichDoc(baseReadingDoc) ||
          !isEmptyRichDoc(usageNoteDoc),
  );
  const fallback = isLocaleFallback(locale, firstSense?.resolvedLocale ?? vocab.resolvedLocale);

  const effectiveManaging = managingReadings && !isDeckContext;
  const visibleReadings =
    !isAuthenticated || effectiveManaging || showHiddenReadings
      ? allDisplayReadings
      : allDisplayReadings.filter((r) => !hiddenKeysSet.has(readingNaturalKey(r)));
  const hiddenCount = hiddenKeysSet.size;

  const hasLocalizedTitle = Boolean(
    effective
      ? effective.meanings.some((m) => m.meaning.trim().length > 0)
      : firstSense?.glosses.length,
  );
  const titleLang = hasLocalizedTitle
    ? effective?.resolvedMeaningLocale ||
      firstSense?.resolvedLocale ||
      vocab.resolvedLocale ||
      undefined
    : "ja";

  const handleToggleReading = (reading: OverlayCanonicalReading) => {
    if (!isAuthenticated || isDeckContext || overlayQuery.isPending) {
      return;
    }
    const mode = overlayQuery.data?.readingSelectionMode ?? "all_except_hidden";
    const canonicalKeys = new Set(canonicalReadings.map((r) => readingNaturalKey(r)));
    const validRules = (overlayQuery.data?.readingRules ?? []).filter((rule) =>
      canonicalKeys.has(readingNaturalKey(rule)),
    );
    const targetKey = readingNaturalKey(reading);
    const exists = validRules.some((rule) => readingNaturalKey(rule) === targetKey);
    const nextRules = exists
      ? validRules.filter((rule) => readingNaturalKey(rule) !== targetKey)
      : [
          ...validRules,
          {
            readingType: reading.type,
            reading: reading.reading,
            okurigana: "",
          },
        ];
    patchOverlay.mutate({
      readingSelectionMode: mode,
      readingRules: nextRules,
    });
  };

  return (
    <div className="vocab-detail-wrap">
      {backLink}

      {deckId && isAuthenticated && (deckQuery.data || effective) && (
        <DeckContextBanner
          deckId={deckId}
          deckTitle={deckTitle || deckId}
          lexiconPath={getEntryLexiconPath({ id: vocab.id, kind: "vocab" })}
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
        <div className="vocab-top-grid">
          <div className="vocab-hero-box">
            <EntitySpecimen kind="vocab" character={vocab.displayForm} size="hero" />
          </div>

          <div className="vocab-meanings-block">
            {fallback && !effective && (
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
                <h1 lang={titleLang}>{primaryTitle}</h1>
                {isAuthenticated && (
                  <EntrySynonymsSection
                    key={vocab.id}
                    entryId={vocab.id}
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
                  entryId={vocab.id}
                  entryKind="vocab"
                  entryLabel={vocab.displayForm}
                  overlay={overlayQuery.data}
                />
              )}
            </div>

            <div className="monograph-chips-row">
              {vocab.isCommon && <span className="chip">{t("vocab.common_badge")}</span>}
              {vocab.jlptLevel !== null && vocab.jlptLevel !== undefined && (
                <span className="chip">{t(`jlpt.n${vocab.jlptLevel}`)}</span>
              )}
              {vocab.frequencyRank !== null && vocab.frequencyRank !== undefined && (
                <span className="chip">{t("vocab.freq_badge", { rank: vocab.frequencyRank })}</span>
              )}
            </div>

            {vocab.usuallyKana && altKanjiForms.length > 0 && (
              <p className="vocab-usually-kana-note">
                {renderWithJaSpan(
                  t("vocab.usually_kana_note", { forms: JA_SPAN_TOKEN }),
                  altKanjiForms.join(" · "),
                )}
              </p>
            )}

            <section
              className="primary-readings-panel"
              aria-labelledby="vocab-readings-forms-heading"
              data-managing={effectiveManaging ? "true" : undefined}
            >
              <div className="kanji-readings-header">
                <h2 id="vocab-readings-forms-heading" className="field-kicker">
                  {t("vocab.readings_forms_heading")}
                </h2>
                {isAuthenticated && allDisplayReadings.length > 0 && !isDeckContext && (
                  <div className="kanji-readings-header-actions">
                    {!effectiveManaging ? (
                      <Button
                        ref={manageReadingsBtnRef}
                        variant="ghost"
                        leadingIcon="sliders"
                        className="manage-readings-btn"
                        onClick={() => {
                          patchOverlay.reset();
                          shouldFocusReadingsToggleRef.current = true;
                          setManagingReadings(true);
                        }}
                      >
                        {t("overlays:readings.manage")}
                      </Button>
                    ) : (
                      <Button
                        ref={doneManagingBtnRef}
                        variant="secondary"
                        className="manage-readings-done-btn"
                        onClick={() => {
                          shouldFocusReadingsToggleRef.current = true;
                          setManagingReadings(false);
                        }}
                      >
                        {t("overlays:readings.done")}
                      </Button>
                    )}
                  </div>
                )}
              </div>

              <dl className="monograph-readings-dl">
                <div className="reading-group-row">
                  <dt className="field-kicker">{t("vocab.readings_heading")}</dt>
                  <dd>
                    {allDisplayReadings.length === 0 ? (
                      <p className="loading-indicator">{t("vocab.readings_empty")}</p>
                    ) : visibleReadings.length === 0 ? (
                      <p className="loading-indicator">{t("overlays:readings.all_hidden_hint")}</p>
                    ) : (
                      <ul className="kanji-reading-list">
                        {visibleReadings.map((reading) => {
                          const naturalKey = readingNaturalKey(reading);
                          const isHidden = isAuthenticated && hiddenKeysSet.has(naturalKey);
                          const itemClassName = [
                            "kanji-reading-pill",
                            effectiveManaging ? "kanji-reading-pill-managing" : "",
                            isHidden ? "kanji-reading-pill-hidden" : "",
                          ]
                            .filter(Boolean)
                            .join(" ");

                          return (
                            <li key={naturalKey} className={itemClassName}>
                              <span
                                className="kanji-reading-kana"
                                data-primary={reading.isPrimary ? "true" : undefined}
                                lang="ja"
                              >
                                {reading.reading}
                              </span>
                              {reading.isPrimary && (
                                <span className="visually-hidden">
                                  {t("overlays:readings.primary_sr")}
                                </span>
                              )}
                              {isAuthenticated &&
                                effectiveManaging &&
                                !personalCustomReadingKeys.has(naturalKey) && (
                                  <IconButton
                                    variant="ghost"
                                    icon={isHidden ? "eye" : "eye-off"}
                                    pressed={isHidden}
                                    className="reading-toggle-btn"
                                    aria-label={t(
                                      isHidden
                                        ? "overlays:readings.unhide_aria"
                                        : "overlays:readings.hide_aria",
                                      { reading: reading.reading },
                                    )}
                                    disabled={overlayQuery.isPending || patchOverlay.isPending}
                                    onClick={() => handleToggleReading(reading)}
                                  />
                                )}
                            </li>
                          );
                        })}
                      </ul>
                    )}
                  </dd>
                </div>

                {otherForms.length > 0 && (
                  <div className="reading-group-row">
                    <dt className="field-kicker">{t("vocab.other_forms_heading")}</dt>
                    <dd>
                      <ul className="vocab-forms-list">
                        {otherForms.map((form) => (
                          <li key={form.text} className="vocab-form-item">
                            <span className="vocab-form-text" lang="ja">
                              {form.text}
                            </span>
                            {form.isPrimary && (
                              <span className="badge">{t("vocab.primary_tag")}</span>
                            )}
                            {vocab.usuallyKana && !form.isPrimary && (
                              <span className="badge">{t("vocab.kanji_form_tag")}</span>
                            )}
                            {!form.isCommon && !form.isPrimary && (
                              <span className="badge">{t("vocab.rare_tag")}</span>
                            )}
                          </li>
                        ))}
                      </ul>
                    </dd>
                  </div>
                )}
              </dl>

              {isAuthenticated && hiddenCount > 0 && !effectiveManaging && (
                <div className="hidden-readings-bar">
                  <Button
                    variant="ghost"
                    leadingIcon={showHiddenReadings ? "eye-off" : "eye"}
                    className="reveal-hidden-btn"
                    onClick={() => setShowHiddenReadings((prev) => !prev)}
                  >
                    {showHiddenReadings
                      ? t("overlays:readings.hide_hidden")
                      : t("overlays:readings.show_hidden", { count: hiddenCount })}
                  </Button>
                </div>
              )}

              {patchOverlay.isError && (
                <ApiErrorBanner error={patchOverlay.error} namespace="overlays" />
              )}
            </section>
          </div>
        </div>

        <section className="monograph-section" aria-labelledby="vocab-senses-heading">
          <h2 id="vocab-senses-heading">{t("vocab.senses_heading")}</h2>
          <ol className="vocab-senses-list">
            {vocab.senses
              .filter((sense) => sense.glosses.length > 0)
              .map((sense, idx) => {
                const seenLabels = new Set<string>();
                const posLabels: string[] = [];
                for (const code of sense.pos) {
                  const resolved = getVocabPOSCodeI18nKey(code);
                  if (!resolved) {
                    continue;
                  }
                  const label = t(resolved.key);
                  if (!seenLabels.has(label)) {
                    seenLabels.add(label);
                    posLabels.push(label);
                  }
                }
                const restrictions = [...sense.appliesToForms, ...sense.appliesToReadings].filter(
                  Boolean,
                );
                return (
                  <li key={sense.sortOrder} className="vocab-sense-item">
                    <span className="vocab-sense-index">{idx + 1}.</span>
                    <div className="vocab-sense-body">
                      {posLabels.length > 0 && (
                        <div className="vocab-sense-badges">
                          {posLabels.map((label) => (
                            <span key={label} className="badge">
                              {label}
                            </span>
                          ))}
                        </div>
                      )}
                      <p className="vocab-sense-glosses" lang={sense.resolvedLocale || undefined}>
                        {sense.glosses.map((g) => g.text).join("; ")}
                      </p>
                      {restrictions.length > 0 && (
                        <p className="vocab-sense-restriction">
                          {renderWithJaSpan(
                            t("vocab.applies_to", { targets: JA_SPAN_TOKEN }),
                            restrictions.join(" · "),
                          )}
                        </p>
                      )}
                    </div>
                  </li>
                );
              })}
          </ol>
        </section>

        {vocab.kanji.length > 0 && (
          <section className="monograph-section" aria-labelledby="vocab-kanji-heading">
            <h2 id="vocab-kanji-heading">{t("vocab.constituent_kanji_heading")}</h2>
            <ul className="monograph-kanji-grid">
              {vocab.kanji.map((k) => (
                <li key={k.id}>
                  <Link
                    className="monograph-kanji-card"
                    data-entity="kanji"
                    to={`/lexicon/kanji/${encodeURIComponent(k.id)}`}
                  >
                    <div className="monograph-kanji-card-head">
                      <EntitySpecimen
                        kind="kanji"
                        character={k.character}
                        size="md"
                        surface="elevated"
                      />
                      {k.jlptLevel !== null && k.jlptLevel !== undefined && (
                        <span className="badge lexicon-tabular-badge">
                          {t("jlpt.short", { level: k.jlptLevel })}
                        </span>
                      )}
                    </div>
                    <span className="monograph-kanji-card-gloss">
                      {k.primaryMeaning || k.character}
                    </span>
                  </Link>
                </li>
              ))}
            </ul>
          </section>
        )}

        {hasNotesContent && (
          <section className="monograph-section" aria-labelledby="vocab-notes-heading">
            <h2 id="vocab-notes-heading">{t("vocab.mnemonics_heading")}</h2>
            <dl className="kanji-notes-list">
              {effective ? (
                <>
                  {!isEmptyRichDoc(effMeaningDoc) && (
                    <MnemonicWithPeek
                      label={t("kanji_detail.meaning_mnemonic")}
                      doc={effMeaningDoc}
                      source={effective.meaningMnemonicSource}
                      locale={effective.meaningMnemonicLocale}
                      activeLocale={effective.activeLocale}
                      baseMnemonic={
                        !isEmptyRichDoc(effCanonicalMeaningDoc)
                          ? effCanonicalMeaningDoc
                          : baseMeaningDoc
                      }
                    />
                  )}
                  {!isEmptyRichDoc(effReadingDoc) && (
                    <MnemonicWithPeek
                      label={t("kanji_detail.reading_mnemonic")}
                      doc={effReadingDoc}
                      source={effective.readingMnemonicSource}
                      locale={effective.readingMnemonicLocale}
                      activeLocale={effective.activeLocale}
                      baseMnemonic={
                        !isEmptyRichDoc(effCanonicalReadingDoc)
                          ? effCanonicalReadingDoc
                          : baseReadingDoc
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
                </>
              ) : (
                <>
                  {!isEmptyRichDoc(baseMeaningDoc) && (
                    <div className="kanji-note-entry">
                      <dt className="field-kicker">{t("kanji_detail.meaning_mnemonic")}</dt>
                      <dd className="prose">
                        <RichTextRenderer doc={baseMeaningDoc} headingLevelOffset={1} />
                      </dd>
                    </div>
                  )}
                  {!isEmptyRichDoc(baseReadingDoc) && (
                    <div className="kanji-note-entry">
                      <dt className="field-kicker">{t("kanji_detail.reading_mnemonic")}</dt>
                      <dd className="prose">
                        <RichTextRenderer doc={baseReadingDoc} headingLevelOffset={1} />
                      </dd>
                    </div>
                  )}
                </>
              )}
              {!isEmptyRichDoc(usageNoteDoc) && (
                <div className="kanji-note-entry">
                  <dt className="field-kicker">{t("vocab.usage_note_label")}</dt>
                  <dd className="prose">
                    <RichTextRenderer doc={usageNoteDoc} headingLevelOffset={1} />
                  </dd>
                </div>
              )}
            </dl>
          </section>
        )}

        {isAuthenticated && (
          <PersonalStudyNotesSection
            key={`notes:${vocab.id}`}
            entryId={vocab.id}
            entryKind="vocab"
            entryLabel={vocab.displayForm}
            overlay={overlayQuery.data}
            canonicalReadings={canonicalReadings}
            canonicalMeanings={canonicalMeanings}
            hideCustomizeAction={isDeckContext}
          />
        )}

        {vocab.tags.length > 0 && (
          <section className="monograph-section" aria-labelledby="vocab-tags-heading">
            <h2 id="vocab-tags-heading">{t("kanji_detail.tags_heading")}</h2>
            <div className="monograph-chips-row">
              {vocab.tags.map((tag) => (
                <span key={`${tag.key}:${tag.value}`} className="chip">
                  {tag.value ? `${tag.key}: ${tag.value}` : tag.key}
                </span>
              ))}
            </div>
          </section>
        )}

        <footer className="monograph-colophon">
          <span>{t("vocab.colophon_label", { id: vocab.id })}</span>
        </footer>
      </article>
    </div>
  );
}
