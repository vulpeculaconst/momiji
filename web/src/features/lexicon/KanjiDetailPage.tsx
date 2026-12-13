import "./shared.css";
import "./KanjiDetailPage.css";
import { ApiError } from "@momiji/core/api";
import {
  formatReadingDisplay,
  groupKanjiReadings,
  isLocaleFallback,
  JOYO_GRADES,
  splitKanjiMeanings,
} from "@momiji/core/lexicon";
import { useQuery } from "@tanstack/react-query";
import { useMemo } from "react";
import { useTranslation } from "react-i18next";
import { Link, useParams } from "react-router";
import { apiClient } from "../../lib/api";
import { Icon } from "../../ui";
import { RadicalEmblem } from "./components";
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
  const { t } = useTranslation("lexicon");
  const locale = useCurrentLocale();
  const formatPosition = usePositionLabel();

  const detailQuery = useQuery({
    queryKey: ["kanji", "detail", kanjiId, locale],
    enabled: Boolean(kanjiId),
    queryFn: ({ signal }) => apiClient.kanji.get(kanjiId ?? "", { locale }, { signal }),
  });

  const kanji = detailQuery.data;

  const usedInQuery = useQuery({
    queryKey: ["kanji", "usedInPreview", kanji?.id, locale],
    enabled: Boolean(kanji && kanji.usedInKanjiCount > 0),
    queryFn: ({ signal }) =>
      apiClient.kanji.list({ componentId: kanji?.id, locale, limit: 12 }, { signal }),
  });

  useDocumentTitle(
    kanji ? t("meta.title_kanji_detail", { character: kanji.character }) : t("meta.title_kanji"),
  );

  const errorMessage = useLexiconErrorMessage(detailQuery.error);

  const splitMeanings = useMemo(
    () => (kanji ? splitKanjiMeanings(kanji.meanings) : { primary: [], secondary: [] }),
    [kanji],
  );

  const groupedReadings = useMemo(
    () => (kanji ? groupKanjiReadings(kanji.readings) : { on: [], kun: [], nanori: [] }),
    [kanji],
  );

  const sortedComponents = useMemo(
    () => (kanji ? [...kanji.components].sort((a, b) => a.sortOrder - b.sortOrder) : []),
    [kanji],
  );

  const backLink = (
    <Link className="lexicon-back-link" to="/lexicon/kanji">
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
  const hasNotes =
    Boolean(kanji.meaningMnemonic.trim()) ||
    Boolean(kanji.readingMnemonic.trim()) ||
    Boolean(kanji.etymologyNote.trim());

  return (
    <div className="kanji-detail-wrap">
      {backLink}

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

            <div>
              <h1>{primaryTitle || kanji.character}</h1>
              {secondaryText && <p className="kanji-secondary-meanings">{secondaryText}</p>}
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
              <span className="chip chip-mono">
                {t("kanji_detail.codepoint")} {kanji.codepoint}
              </span>
            </div>

            <section aria-labelledby="kanji-readings-heading">
              <h2 id="kanji-readings-heading" className="visually-hidden">
                {t("kanji_detail.readings_heading")}
              </h2>

              {!hasAnyReadings ? (
                <p className="loading-indicator">{t("kanji_detail.readings_empty")}</p>
              ) : (
                <dl className="monograph-readings-dl">
                  {groupedReadings.on.length > 0 && (
                    <div className="reading-group-row">
                      <dt>{t("kanji_detail.readings_on")}</dt>
                      <dd>
                        <ul className="kanji-reading-list">
                          {groupedReadings.on.map((reading) => (
                            <li
                              key={`on:${reading.reading}:${reading.sortOrder}`}
                              className="kanji-reading-pill"
                            >
                              <span className="kanji-reading-kana" lang="ja">
                                {formatReadingDisplay(reading)}
                              </span>
                              {reading.isPrimary && (
                                <span className="badge">{t("kanji_detail.reading_primary")}</span>
                              )}
                              <span className="badge">
                                {reading.isJoyo
                                  ? t("kanji_detail.reading_joyo")
                                  : t("kanji_detail.reading_non_joyo")}
                              </span>
                            </li>
                          ))}
                        </ul>
                      </dd>
                    </div>
                  )}

                  {groupedReadings.kun.length > 0 && (
                    <div className="reading-group-row">
                      <dt>{t("kanji_detail.readings_kun")}</dt>
                      <dd>
                        <ul className="kanji-reading-list">
                          {groupedReadings.kun.map((reading) => (
                            <li
                              key={`kun:${reading.reading}:${reading.okurigana}:${reading.sortOrder}`}
                              className="kanji-reading-pill"
                            >
                              <span className="kanji-reading-kana" lang="ja">
                                {formatReadingDisplay(reading)}
                              </span>
                              {reading.isPrimary && (
                                <span className="badge">{t("kanji_detail.reading_primary")}</span>
                              )}
                              <span className="badge">
                                {reading.isJoyo
                                  ? t("kanji_detail.reading_joyo")
                                  : t("kanji_detail.reading_non_joyo")}
                              </span>
                            </li>
                          ))}
                        </ul>
                      </dd>
                    </div>
                  )}

                  {groupedReadings.nanori.length > 0 && (
                    <div className="reading-group-row">
                      <dt>{t("kanji_detail.readings_nanori")}</dt>
                      <dd>
                        <ul className="kanji-reading-list">
                          {groupedReadings.nanori.map((reading) => (
                            <li
                              key={`nanori:${reading.reading}:${reading.sortOrder}`}
                              className="kanji-reading-pill"
                            >
                              <span className="kanji-reading-kana" lang="ja">
                                {formatReadingDisplay(reading)}
                              </span>
                              {reading.isPrimary && (
                                <span className="badge">{t("kanji_detail.reading_primary")}</span>
                              )}
                            </li>
                          ))}
                        </ul>
                      </dd>
                    </div>
                  )}
                </dl>
              )}
            </section>
          </div>
        </div>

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
                            to={`/lexicon/kanji?phoneticId=${encodeURIComponent(comp.componentId)}`}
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
              {kanji.etymologyNote.trim() && (
                <div className="kanji-note-entry">
                  <dt>{t("kanji_detail.etymology")}</dt>
                  <dd className="prose">{kanji.etymologyNote}</dd>
                </div>
              )}
            </dl>
          </section>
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
                to={`/lexicon/kanji?componentId=${encodeURIComponent(kanji.id)}`}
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
                        <span className="monograph-kanji-card-char" lang="ja">
                          {item.character}
                        </span>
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
      </article>
    </div>
  );
}
