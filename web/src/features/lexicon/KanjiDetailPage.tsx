import "./shared.css";
import "./KanjiDetailPage.css";
import { ApiError, type KanjiReading, type ReadingRuleDTO } from "@momiji/core/api";
import {
  buildLexiconPath,
  formatReadingDisplay,
  groupKanjiReadings,
  isLocaleFallback,
  JOYO_GRADES,
  splitKanjiMeanings,
} from "@momiji/core/lexicon";
import { readingNaturalKey } from "@momiji/core/overlays";
import { useQuery } from "@tanstack/react-query";
import { useEffect, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useParams, useSearchParams } from "react-router";
import { apiClient } from "../../lib/api";
import { BookmarkShubunBadge, Icon } from "../../ui";
import { useOptionalAuth } from "../auth";
import {
  EntryOverlayHeaderActions,
  EntrySynonymsSection,
  OverlayErrorBanner,
  PersonalStudyNotesSection,
  useEntryOverlay,
  useOverlayBadgesLookup,
  usePatchOverlayMutation,
} from "../overlays";
import {
  buildDeckReferenceFromEffective,
  DeckContextBanner,
  effectiveReadingsToKanjiReadings,
  MnemonicWithPeek,
  toLockedCategories,
  useDeckStudyContext,
} from "./DeckStudyContext";
import { RadicalEmblem } from "./RadicalEmblem";
import { StrokeOrderDiagram } from "./StrokeOrderDiagram";
import {
  getPositionIconName,
  getRikushoIconName,
  useCurrentLocale,
  useDocumentTitle,
  useLexiconErrorMessage,
  usePositionLabel,
} from "./shared";

export function KanjiDetailPage() {
  const { kanjiId } = useParams<{ kanjiId: string }>();
  const [searchParams] = useSearchParams();
  const deckId = searchParams.get("deck")?.trim() || undefined;
  const { t } = useTranslation(["lexicon", "overlays", "collections"]);
  const locale = useCurrentLocale();
  const formatPosition = usePositionLabel();
  const auth = useOptionalAuth();
  const isAuthenticated = Boolean(auth?.user && !auth.user.mustChangePassword);
  const [showHiddenReadings, setShowHiddenReadings] = useState(false);
  const [managingReadings, setManagingReadings] = useState(false);
  const [trackedKanjiId, setTrackedKanjiId] = useState(kanjiId);
  const manageReadingsBtnRef = useRef<HTMLButtonElement | null>(null);
  const doneManagingBtnRef = useRef<HTMLButtonElement | null>(null);
  const shouldFocusReadingsToggleRef = useRef(false);

  if (trackedKanjiId !== kanjiId) {
    setTrackedKanjiId(kanjiId);
    setShowHiddenReadings(false);
    setManagingReadings(false);
    shouldFocusReadingsToggleRef.current = false;
  }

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

  const splitMeanings = useMemo(() => {
    if (!kanji) {
      return { primary: [], secondary: [] };
    }
    if (effective) {
      const baseVisible = effective.meanings
        .filter((m) => m.source === "base")
        .map((m) => ({
          text: m.meaning,
          isPrimary: m.isPrimary,
          sortOrder: m.sortOrder,
          resolvedLocale: (m.locale === "de" ? "de" : "en") as "en" | "de",
        }));
      if (baseVisible.length > 0) {
        return splitKanjiMeanings(baseVisible);
      }
      if (effective.meanings.length > 0) {
        const synVisible = effective.meanings.map((m) => ({
          text: m.meaning,
          isPrimary: m.isPrimary,
          sortOrder: m.sortOrder,
          resolvedLocale: (m.locale === "de" ? "de" : "en") as "en" | "de",
        }));
        return splitKanjiMeanings(synVisible);
      }
    }
    return splitKanjiMeanings(kanji.meanings);
  }, [effective, kanji]);

  const personalCustomReadingKeys = useMemo(() => {
    const keys = new Set<string>();
    for (const r of overlayQuery.data?.customReadings ?? []) {
      keys.add(readingNaturalKey(r));
    }
    return keys;
  }, [overlayQuery.data?.customReadings]);

  const allDisplayReadings = useMemo<KanjiReading[]>(() => {
    if (!kanji) {
      return [];
    }
    if (effective) {
      const visible = effectiveReadingsToKanjiReadings(effective.readings);
      const hidden = effective.hiddenCanonicalReadings.map((r, index) => ({
        type: r.readingType,
        reading: r.reading,
        okurigana: r.okurigana,
        isPrimary: false,
        isJoyo: true,
        sortOrder: 1000 + index,
      }));
      return [...visible, ...hidden];
    }
    if (!isAuthenticated || !overlayQuery.data?.customReadings?.length) {
      return kanji.readings;
    }
    const canonicalKeys = new Set(kanji.readings.map((r) => readingNaturalKey(r)));
    const extraCustom: KanjiReading[] = overlayQuery.data.customReadings
      .filter((r) => !canonicalKeys.has(readingNaturalKey(r)))
      .map((r, index) => ({
        type: r.readingType,
        reading: r.reading,
        okurigana: r.okurigana,
        isPrimary: r.isPrimary ?? false,
        isJoyo: true,
        sortOrder: r.sortOrder ?? kanji.readings.length + index + 1,
      }));
    return [...kanji.readings, ...extraCustom];
  }, [effective, isAuthenticated, kanji, overlayQuery.data?.customReadings]);

  const groupedReadings = useMemo(
    () => groupKanjiReadings(allDisplayReadings),
    [allDisplayReadings],
  );

  const validHiddenReadings = useMemo(() => {
    if (!kanji || !isAuthenticated) {
      return [];
    }
    if (effective) {
      return effective.hiddenCanonicalReadings.map((r, index) => ({
        type: r.readingType,
        reading: r.reading,
        okurigana: r.okurigana,
        isPrimary: false,
        isJoyo: true,
        sortOrder: 1000 + index,
      }));
    }
    const mode = overlayQuery.data?.readingSelectionMode ?? "all_except_hidden";
    const ruleKeys = new Set(
      (overlayQuery.data?.readingRules ?? []).map((rule) => readingNaturalKey(rule)),
    );
    if (mode === "selected_only") {
      return kanji.readings.filter((r) => !ruleKeys.has(readingNaturalKey(r)));
    }
    return kanji.readings.filter((r) => ruleKeys.has(readingNaturalKey(r)));
  }, [
    effective,
    isAuthenticated,
    kanji,
    overlayQuery.data?.readingRules,
    overlayQuery.data?.readingSelectionMode,
  ]);

  const hiddenKeysSet = useMemo(
    () => new Set(validHiddenReadings.map((reading) => readingNaturalKey(reading))),
    [validHiddenReadings],
  );

  const sortedComponents = useMemo(
    () => (kanji ? [...kanji.components].sort((a, b) => a.sortOrder - b.sortOrder) : []),
    [kanji],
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
        <section className="lexicon-empty-state" role={isNotFound ? undefined : "alert"}>
          <h1>{isNotFound ? t("kanji_detail.not_found_title") : errorMessage}</h1>
          {isNotFound ? (
            <p className="prose">{t("kanji_detail.not_found_body")}</p>
          ) : (
            <button
              type="button"
              className="btn btn-secondary"
              onClick={() => void detailQuery.refetch()}
            >
              {t("pagination.retry")}
            </button>
          )}
        </section>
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
  const hasAnyReadings =
    groupedReadings.on.length > 0 ||
    groupedReadings.kun.length > 0 ||
    groupedReadings.nanori.length > 0;
  const effectiveHasMnemonicOrNote = Boolean(
    effective &&
      (effective.meaningMnemonic.trim() ||
        effective.readingMnemonic.trim() ||
        effective.deckNote.trim() ||
        kanji.etymologyNote.trim()),
  );
  const hasNotes = effective
    ? effectiveHasMnemonicOrNote
    : Boolean(kanji.meaningMnemonic.trim()) ||
      Boolean(kanji.readingMnemonic.trim()) ||
      Boolean(kanji.etymologyNote.trim());

  const handleToggleReading = (reading: KanjiReading) => {
    if (!kanji || !isAuthenticated || readingsLocked) {
      return;
    }
    const mode = overlayQuery.data?.readingSelectionMode ?? "all_except_hidden";
    const canonicalKeys = new Set(kanji.readings.map((r) => readingNaturalKey(r)));
    const validRules: ReadingRuleDTO[] = (overlayQuery.data?.readingRules ?? []).filter((rule) =>
      canonicalKeys.has(readingNaturalKey(rule)),
    );
    const targetKey = readingNaturalKey(reading);
    const exists = validRules.some((rule) => readingNaturalKey(rule) === targetKey);
    const nextRules: ReadingRuleDTO[] = exists
      ? validRules.filter((rule) => readingNaturalKey(rule) !== targetKey)
      : [
          ...validRules,
          {
            readingType: reading.type,
            reading: reading.reading,
            okurigana: reading.okurigana,
          },
        ];
    patchOverlay.mutate({
      readingSelectionMode: mode,
      readingRules: nextRules,
    });
  };

  const renderReadingGroup = (
    groupKey: "on" | "kun" | "nanori",
    readings: readonly KanjiReading[],
    showJoyoBadge: boolean,
  ) => {
    if (readings.length === 0) {
      return null;
    }
    const displayReadings =
      !isAuthenticated || managingReadings || showHiddenReadings
        ? readings
        : readings.filter((r) => !hiddenKeysSet.has(readingNaturalKey(r)));

    const dtLabel =
      groupKey === "on"
        ? t("kanji_detail.readings_on")
        : groupKey === "kun"
          ? t("kanji_detail.readings_kun")
          : t("kanji_detail.readings_nanori");

    return (
      <div className="reading-group-row">
        <dt>{dtLabel}</dt>
        <dd>
          {displayReadings.length === 0 ? (
            <p className="loading-indicator">{t("overlays:readings.all_hidden_hint")}</p>
          ) : (
            <ul className="kanji-reading-list">
              {displayReadings.map((reading) => {
                const display = formatReadingDisplay(reading);
                const isHidden = isAuthenticated && hiddenKeysSet.has(readingNaturalKey(reading));
                const showPrimaryDot = reading.isPrimary && displayReadings.length > 1;
                const itemClassName = [
                  "kanji-reading-pill",
                  managingReadings ? "kanji-reading-pill-managing" : "",
                  isHidden ? "kanji-reading-pill-hidden" : "",
                ]
                  .filter(Boolean)
                  .join(" ");

                return (
                  <li
                    key={`${groupKey}:${reading.reading}:${reading.okurigana}:${reading.sortOrder}`}
                    className={itemClassName}
                  >
                    <span
                      className="kanji-reading-kana"
                      data-primary={reading.isPrimary ? "true" : undefined}
                      lang="ja"
                    >
                      {display}
                    </span>
                    {showPrimaryDot && (
                      <span
                        className="reading-primary-dot"
                        aria-hidden="true"
                        title={t("kanji_detail.reading_primary")}
                      />
                    )}
                    {reading.isPrimary && (
                      <span className="visually-hidden">{t("overlays:readings.primary_sr")}</span>
                    )}
                    {showJoyoBadge && !reading.isJoyo && (
                      <span className="reading-non-joyo-tag">
                        {t("kanji_detail.reading_non_joyo")}
                      </span>
                    )}
                    {isAuthenticated &&
                      managingReadings &&
                      !readingsLocked &&
                      !personalCustomReadingKeys.has(readingNaturalKey(reading)) && (
                        <button
                          type="button"
                          className="reading-toggle-btn"
                          aria-pressed={isHidden}
                          aria-label={t(
                            isHidden
                              ? "overlays:readings.unhide_aria"
                              : "overlays:readings.hide_aria",
                            { reading: display },
                          )}
                          disabled={patchOverlay.isPending}
                          onClick={() => handleToggleReading(reading)}
                        >
                          <Icon name={isHidden ? "eye" : "eye-off"} className="icon-sm" />
                        </button>
                      )}
                  </li>
                );
              })}
            </ul>
          )}
        </dd>
      </div>
    );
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
            <div className="monograph-kanji-halo">
              <span className="monograph-hero-char" lang="ja">
                {kanji.character}
              </span>
            </div>
          </div>

          <div className="kanji-meanings-block">
            {fallback && (
              <p className="locale-fallback-notice" role="status">
                {t("locale_fallback.notice")}
              </p>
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

            <section
              className="primary-readings-panel"
              aria-labelledby="kanji-readings-heading"
              data-managing={managingReadings ? "true" : undefined}
            >
              <div className="kanji-readings-header">
                <h2 id="kanji-readings-heading" className="lexicon-field-label">
                  {t("kanji_detail.readings_heading")}
                </h2>
                {isAuthenticated && hasAnyReadings && !readingsLocked && (
                  <div className="kanji-readings-header-actions">
                    {!managingReadings ? (
                      <button
                        ref={manageReadingsBtnRef}
                        type="button"
                        className="btn btn-ghost manage-readings-btn"
                        onClick={() => {
                          patchOverlay.reset();
                          shouldFocusReadingsToggleRef.current = true;
                          setManagingReadings(true);
                        }}
                      >
                        <Icon name="sliders" className="icon-sm" />
                        <span>{t("overlays:readings.manage")}</span>
                      </button>
                    ) : (
                      <button
                        ref={doneManagingBtnRef}
                        type="button"
                        className="btn btn-secondary manage-readings-done-btn"
                        onClick={() => {
                          shouldFocusReadingsToggleRef.current = true;
                          setManagingReadings(false);
                        }}
                      >
                        <span>{t("overlays:readings.done")}</span>
                      </button>
                    )}
                  </div>
                )}
              </div>

              {!hasAnyReadings ? (
                <p className="loading-indicator">{t("kanji_detail.readings_empty")}</p>
              ) : (
                <>
                  <dl className="monograph-readings-dl">
                    {renderReadingGroup("on", groupedReadings.on, true)}
                    {renderReadingGroup("kun", groupedReadings.kun, true)}
                    {renderReadingGroup("nanori", groupedReadings.nanori, false)}
                  </dl>
                  {isAuthenticated && validHiddenReadings.length > 0 && !managingReadings && (
                    <div className="hidden-readings-bar">
                      <button
                        type="button"
                        className="btn btn-ghost reveal-hidden-btn"
                        onClick={() => setShowHiddenReadings((prev) => !prev)}
                      >
                        <Icon name={showHiddenReadings ? "eye-off" : "eye"} className="icon-sm" />
                        <span>
                          {showHiddenReadings
                            ? t("overlays:readings.hide_hidden")
                            : t("overlays:readings.show_hidden", {
                                count: validHiddenReadings.length,
                              })}
                        </span>
                      </button>
                    </div>
                  )}
                  {patchOverlay.isError && <OverlayErrorBanner error={patchOverlay.error} />}
                </>
              )}
            </section>
          </div>
        </div>

        <StrokeOrderDiagram character={kanji.character} strokePaths={kanji.strokePaths} />

        <section className="monograph-section" aria-labelledby="kanji-structure-heading">
          <h2 id="kanji-structure-heading">{t("kanji_detail.structure_heading")}</h2>

          {kanji.kangxiRadical && (
            <div className="kanji-structure-group">
              <span className="lexicon-field-label">{t("kanji_detail.kangxi_radical")}</span>
              <div>
                <Link
                  className="kanji-structure-link"
                  to={`/lexicon/radicals/${kanji.kangxiRadical.id}`}
                >
                  <RadicalEmblem
                    character={kanji.kangxiRadical.character}
                    slug={kanji.kangxiRadical.slug}
                    charClassName="kanji-component-glyph"
                    slugClassName="radical-slug-emblem"
                  />
                  <span>{kanji.kangxiRadical.name}</span>
                  {kanji.kangxiRadical.kangxiNumber !== null &&
                    kanji.kangxiRadical.kangxiNumber !== undefined && (
                      <span className="badge">
                        {t("radical_detail.kangxi_number", {
                          number: kanji.kangxiRadical.kangxiNumber,
                        })}
                      </span>
                    )}
                </Link>
              </div>
            </div>
          )}

          <div className="kanji-structure-group">
            <span className="lexicon-field-label">{t("kanji_detail.components_heading")}</span>
            {sortedComponents.length === 0 ? (
              <p className="loading-indicator">{t("kanji_detail.components_empty")}</p>
            ) : (
              <ul className="kanji-component-list">
                {sortedComponents.map((comp) => {
                  const targetPath =
                    comp.kind === "radical"
                      ? `/lexicon/radicals/${comp.componentId}`
                      : `/lexicon/kanji/${comp.componentId}`;
                  const isPhonetic = comp.role === "phonetic";
                  return (
                    <li
                      key={`${comp.kind}:${comp.componentId}:${comp.role}:${comp.sortOrder}`}
                      className="kanji-component-row"
                    >
                      <Link className="kanji-structure-link" to={targetPath}>
                        <RadicalEmblem
                          character={comp.character}
                          slug={comp.slug ?? comp.displayName}
                          charClassName="kanji-component-glyph"
                          slugClassName="radical-slug-emblem"
                        />
                        <span>{comp.displayName}</span>
                      </Link>

                      <div className="kanji-component-meta">
                        <span className={isPhonetic ? "chip chip-phonetic" : "chip"}>
                          {t(`roles.${comp.role}`)}
                        </span>
                        {comp.position &&
                          (() => {
                            const posIcon = getPositionIconName(comp.position);
                            return (
                              <span className="badge">
                                {posIcon && <Icon name={posIcon} className="icon-sm" />}
                                <span>{formatPosition(comp.position)}</span>
                              </span>
                            );
                          })()}
                        {isPhonetic && (
                          <Link
                            className="kanji-phonetic-filter-link"
                            to={buildLexiconPath("kanji", [["phoneticId", comp.componentId]])}
                          >
                            <span>{t("kanji_detail.filter_by_phonetic")}</span>
                            <Icon name="arrow-right" className="icon-sm" />
                          </Link>
                        )}
                      </div>
                    </li>
                  );
                })}
              </ul>
            )}
          </div>

          {kanji.derivedRadicals.length > 0 && (
            <div className="kanji-structure-group">
              <span className="lexicon-field-label">
                {t("kanji_detail.derived_radicals_heading")}
              </span>
              <ul className="kanji-derived-list">
                {kanji.derivedRadicals.map((rad) => (
                  <li key={rad.id}>
                    <Link className="kanji-structure-link" to={`/lexicon/radicals/${rad.id}`}>
                      <RadicalEmblem
                        character={rad.character}
                        slug={rad.slug}
                        charClassName="kanji-component-glyph"
                        slugClassName="radical-slug-emblem"
                      />
                      <span>{rad.name}</span>
                    </Link>
                  </li>
                ))}
              </ul>
            </div>
          )}
        </section>

        {hasNotes && (
          <section className="monograph-section" aria-labelledby="kanji-notes-heading">
            <h2 id="kanji-notes-heading">{t("kanji_detail.notes_heading")}</h2>
            <dl className="kanji-notes-list">
              {effective ? (
                <>
                  {effective.meaningMnemonic.trim() && (
                    <MnemonicWithPeek
                      label={t("kanji_detail.meaning_mnemonic")}
                      text={effective.meaningMnemonic}
                      source={effective.meaningMnemonicSource}
                      deckMnemonic={effective.courseMeaningMnemonic}
                      baseMnemonic={kanji.meaningMnemonic}
                    />
                  )}
                  {effective.readingMnemonic.trim() && (
                    <MnemonicWithPeek
                      label={t("kanji_detail.reading_mnemonic")}
                      text={effective.readingMnemonic}
                      source={effective.readingMnemonicSource}
                      deckMnemonic={effective.courseReadingMnemonic}
                      baseMnemonic={kanji.readingMnemonic}
                    />
                  )}
                  {effective.deckNote.trim() && (
                    <div className="kanji-note-entry">
                      <dt>{t("collections:study_context.deck_note_heading")}</dt>
                      <dd className="prose">{effective.deckNote}</dd>
                    </div>
                  )}
                </>
              ) : (
                <>
                  {kanji.meaningMnemonic.trim() && (
                    <div className="kanji-note-entry">
                      <dt>{t("kanji_detail.meaning_mnemonic")}</dt>
                      <dd className="prose">{kanji.meaningMnemonic}</dd>
                    </div>
                  )}
                  {kanji.readingMnemonic.trim() && (
                    <div className="kanji-note-entry">
                      <dt>{t("kanji_detail.reading_mnemonic")}</dt>
                      <dd className="prose">{kanji.readingMnemonic}</dd>
                    </div>
                  )}
                </>
              )}
              {kanji.etymologyNote.trim() && (
                <div className="kanji-note-entry">
                  <dt>{t("kanji_detail.etymology")}</dt>
                  <dd className="prose">{kanji.etymologyNote}</dd>
                </div>
              )}
            </dl>
          </section>
        )}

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
          <section className="monograph-section" aria-labelledby="kanji-used-in-heading">
            <div className="kanji-section-head">
              <div>
                <h2 id="kanji-used-in-heading">{t("kanji_detail.used_in_heading")}</h2>
                <p className="loading-indicator">
                  {t("counts.used_in_kanji", { count: kanji.usedInKanjiCount })}
                </p>
              </div>
              <Link
                className="kanji-view-all-link"
                to={buildLexiconPath("kanji", [["componentId", kanji.id]])}
              >
                <span>{t("kanji_detail.used_in_view_all", { character: kanji.character })}</span>
                <Icon name="arrow-right" className="icon-sm" />
              </Link>
            </div>

            {usedInQuery.isPending && (
              <p className="loading-indicator" role="status">
                {t("pagination.loading")}
              </p>
            )}

            {usedInQuery.data && usedInQuery.data.items.length > 0 && (
              <ul className="monograph-kanji-grid">
                {usedInQuery.data.items.map((item) => {
                  const itemMeanings = splitKanjiMeanings(item.meanings);
                  const gloss = (
                    itemMeanings.primary.length > 0 ? itemMeanings.primary : itemMeanings.secondary
                  )
                    .map((m) => m.text)
                    .join(", ");

                  return (
                    <li key={item.id}>
                      <Link className="monograph-kanji-card" to={`/lexicon/kanji/${item.id}`}>
                        <div className="monograph-kanji-card-head">
                          <span className="monograph-kanji-card-char" lang="ja">
                            {item.character}
                          </span>
                          {usedInBadges.get(item.id)?.bookmarked && (
                            <BookmarkShubunBadge size="xs" />
                          )}
                        </div>
                        <span className="monograph-kanji-card-gloss">{gloss}</span>
                        <span className="badge">
                          {item.jlptLevel
                            ? `${t("jlpt.short", { level: item.jlptLevel })} · ${item.strokeCount}`
                            : t("counts.strokes", { count: item.strokeCount })}
                        </span>
                      </Link>
                    </li>
                  );
                })}
              </ul>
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
