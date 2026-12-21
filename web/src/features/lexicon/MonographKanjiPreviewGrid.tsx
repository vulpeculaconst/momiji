import "./LexiconMonograph.css";
import "./LexiconResults.css";
import type { KanjiListItem, OverlayBadgeDTO } from "@momiji/core/api";
import { splitKanjiMeanings } from "@momiji/core/lexicon";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { BookmarkShubunBadge, EntitySpecimen, Icon } from "../../ui";

export interface MonographKanjiPreviewGridProps {
  headingId: string;
  heading: string;
  countLabel: string;
  viewAllTo: string;
  viewAllLabel: string;
  isLoading: boolean;
  items: readonly KanjiListItem[] | undefined;
  badgeMap: ReadonlyMap<string, OverlayBadgeDTO>;
}

/** Shared "Used in kanji" preview band and interactive carved kanji card grid. */
export function MonographKanjiPreviewGrid({
  headingId,
  heading,
  countLabel,
  viewAllTo,
  viewAllLabel,
  isLoading,
  items,
  badgeMap,
}: MonographKanjiPreviewGridProps) {
  const { t } = useTranslation("lexicon");

  return (
    <section className="monograph-section" aria-labelledby={headingId}>
      <div className="monograph-section-head">
        <div>
          <h2 id={headingId}>{heading}</h2>
          <p className="loading-indicator">{countLabel}</p>
        </div>
        <Link className="monograph-view-all-link" to={viewAllTo}>
          <span>{viewAllLabel}</span>
          <Icon name="arrow-right" className="icon-sm" />
        </Link>
      </div>

      {isLoading && (
        <p className="loading-indicator" role="status">
          {t("pagination.loading")}
        </p>
      )}

      {items && items.length > 0 && (
        <ul className="monograph-kanji-grid">
          {items.map((item) => {
            const itemMeanings = splitKanjiMeanings(item.meanings);
            const gloss = (
              itemMeanings.primary.length > 0 ? itemMeanings.primary : itemMeanings.secondary
            )
              .map((m) => m.text)
              .join(", ");

            return (
              <li key={item.id}>
                <Link
                  className="momiji-surface monograph-kanji-card"
                  data-variant="interactive"
                  data-entity="kanji"
                  data-radius="squircle-sm"
                  data-padding="sm"
                  to={`/lexicon/kanji/${item.id}`}
                >
                  <div className="monograph-kanji-card-head">
                    <EntitySpecimen
                      kind="kanji"
                      character={item.character}
                      size="md"
                      surface="elevated"
                    />
                    {badgeMap.get(item.id)?.bookmarked && <BookmarkShubunBadge size="xs" />}
                  </div>
                  <span className="monograph-kanji-card-gloss">{gloss}</span>
                  <span className="badge lexicon-tabular-badge">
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
  );
}
