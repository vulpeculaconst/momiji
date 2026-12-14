import "./shared.css";
import "./RadicalDetailPage.css";
import { ApiError } from "@momiji/core/api";
import { buildLexiconPath, isLocaleFallback, splitKanjiMeanings } from "@momiji/core/lexicon";
import { useQuery } from "@tanstack/react-query";
import { useMemo } from "react";
import { useTranslation } from "react-i18next";
import { Link, useParams } from "react-router";
import { apiClient } from "../../lib/api";
import { BookmarkShubunBadge, Icon } from "../../ui";
import { useOptionalAuth } from "../auth";
import {
  EntryOverlayHeaderActions,
  EntrySynonymsSection,
  PersonalStudyNotesSection,
  useEntryOverlay,
  useOverlayBadgesLookup,
} from "../overlays";
import { RadicalEmblem } from "./RadicalEmblem";
import {
  getPositionIconName,
  useCurrentLocale,
  useDocumentTitle,
  useLexiconErrorMessage,
  usePositionLabel,
} from "./shared";

export function RadicalDetailPage() {
  const { radicalId } = useParams<{ radicalId: string }>();
  const { t } = useTranslation("lexicon");
  const locale = useCurrentLocale();
  const formatPosition = usePositionLabel();
  const auth = useOptionalAuth();
  const isAuthenticated = Boolean(auth?.user && !auth.user.mustChangePassword);

  const detailQuery = useQuery({
    queryKey: ["radicals", "detail", radicalId, locale],
    enabled: Boolean(radicalId),
    queryFn: ({ signal }) => apiClient.radicals.get(radicalId ?? "", { locale }, { signal }),
  });

  const radical = detailQuery.data;

  const overlayQuery = useEntryOverlay(radical?.id, isAuthenticated);

  const canonicalQuery = useQuery({
    queryKey: ["radicals", "canonicalDetail", radical?.canonicalRadicalId, locale],
    enabled: Boolean(radical?.canonicalRadicalId),
    queryFn: ({ signal }) =>
      apiClient.radicals.get(radical?.canonicalRadicalId ?? "", { locale }, { signal }),
  });

  const usedInQuery = useQuery({
    queryKey: ["radicals", "usedInKanji", radical?.id, locale],
    enabled: Boolean(radical && radical.usedInKanjiCount > 0),
    queryFn: ({ signal }) =>
      apiClient.kanji.list({ radicalId: radical?.id, locale, limit: 16 }, { signal }),
  });

  const usedInIds = useMemo(
    () => (usedInQuery.data?.items ?? []).map((item) => item.id),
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
        <section className="lexicon-empty-state" role={isNotFound ? undefined : "alert"}>
          <h1>{isNotFound ? t("radical_detail.not_found_title") : errorMessage}</h1>
          {isNotFound ? (
            <p className="prose">{t("radical_detail.not_found_body")}</p>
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

  if (!radical) {
    return null;
  }

  const fallback = isLocaleFallback(locale, radical.resolvedLocale);

  return (
    <div className="radical-detail-wrap">
      {backLink}

      <article className="monograph-shell">
        <div className="monograph-top-grid">
          <div className="monograph-hero-box">
            <div className="monograph-kanji-halo">
              <RadicalEmblem
                character={radical.character}
                slug={radical.slug}
                charClassName="monograph-hero-char"
                slugClassName="monograph-hero-slug"
              />
            </div>
          </div>

          <div className="radical-header-block">
            {fallback && (
              <p className="locale-fallback-notice" role="status">
                {t("locale_fallback.notice")}
              </p>
            )}

            <div className="monograph-header-row">
              <div className="monograph-header-title-wrap">
                <h1>{radical.name}</h1>
                {radical.japaneseName.trim() && (
                  <p className="radical-japanese-name" lang="ja">
                    <span className="visually-hidden">{t("radical_detail.japanese_name")}: </span>
                    {radical.japaneseName}
                  </p>
                )}
                {isAuthenticated && (
                  <EntrySynonymsSection
                    key={radical.id}
                    entryId={radical.id}
                    overlay={overlayQuery.data}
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
                <dt>{t("radical_detail.positions_heading")}</dt>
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
                  <dt>{t("radical_detail.canonical_heading")}</dt>
                  <dd>
                    <Link
                      className="radical-variant-link"
                      to={`/lexicon/radicals/${radical.canonicalRadicalId}`}
                    >
                      {canonicalQuery.data ? (
                        <>
                          <RadicalEmblem
                            character={canonicalQuery.data.character}
                            slug={canonicalQuery.data.slug}
                            charClassName="radical-variant-char"
                            slugClassName="radical-slug-emblem"
                          />
                          <span>{canonicalQuery.data.name}</span>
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
                  <dt>{t("radical_detail.origin_kanji_heading")}</dt>
                  <dd>
                    <Link
                      className="radical-variant-link"
                      to={`/lexicon/kanji/${radical.originKanji.id}`}
                    >
                      <span className="radical-variant-char" lang="ja">
                        {radical.originKanji.character}
                      </span>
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
            <div className="radical-section-head">
              <div>
                <h2 id="radical-variants-heading">{t("radical_detail.variants_heading")}</h2>
                <p className="loading-indicator">
                  {t("counts.variants", { count: radical.variants.length })}
                </p>
              </div>
              <Link
                className="radical-view-all-link"
                to={buildLexiconPath("radicals", [["canonicalRadicalId", radical.id]])}
              >
                <span>{t("radical_detail.variants_heading")}</span>
                <Icon name="arrow-right" className="icon-sm" />
              </Link>
            </div>

            <ul className="radical-variants-list">
              {radical.variants.map((variant) => (
                <li key={variant.id}>
                  <Link className="radical-variant-link" to={`/lexicon/radicals/${variant.id}`}>
                    <RadicalEmblem
                      character={variant.character}
                      slug={variant.slug}
                      charClassName="radical-variant-char"
                      slugClassName="radical-slug-emblem"
                    />
                    <span>{variant.name}</span>
                  </Link>
                </li>
              ))}
            </ul>
          </section>
        )}

        {radical.mnemonic.trim() && (
          <section className="monograph-section" aria-labelledby="radical-mnemonic-heading">
            <h2 id="radical-mnemonic-heading">{t("radical_detail.mnemonic_heading")}</h2>
            <p className="prose">{radical.mnemonic}</p>
          </section>
        )}

        {isAuthenticated && (
          <PersonalStudyNotesSection
            key={radical.id}
            entryId={radical.id}
            entryKind="radical"
            overlay={overlayQuery.data}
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
          <section className="monograph-section" aria-labelledby="radical-used-in-heading">
            <div className="radical-section-head">
              <div>
                <h2 id="radical-used-in-heading">{t("radical_detail.used_in_heading")}</h2>
                <p className="loading-indicator">
                  {t("counts.used_in_kanji", { count: radical.usedInKanjiCount })}
                </p>
              </div>
              <Link
                className="radical-view-all-link"
                to={buildLexiconPath("kanji", [["radicalId", radical.id]])}
              >
                <span>{t("radical_detail.used_in_view_all")}</span>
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

        {radical.character && (
          <footer className="monograph-colophon">
            <span>{t("radical_detail.slug_colophon", { slug: radical.slug })}</span>
          </footer>
        )}
      </article>
    </div>
  );
}
