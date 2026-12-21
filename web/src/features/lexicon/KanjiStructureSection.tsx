import "./LexiconMonograph.css";
import "./KanjiDetailPage.css";
import type { DerivedRadicalRef, KangxiRadicalRef, KanjiComponentRef } from "@momiji/core/api";
import { buildLexiconPath, getPositionIconName } from "@momiji/core/lexicon";
import { usePositionLabel } from "@momiji/react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { EntitySpecimen, EntityStamp, Icon, Surface } from "../../ui";

export interface KanjiStructureSectionProps {
  kangxiRadical: KangxiRadicalRef | null | undefined;
  components: readonly KanjiComponentRef[];
  derivedRadicals: readonly DerivedRadicalRef[];
}

export function KanjiStructureSection({
  kangxiRadical,
  components,
  derivedRadicals,
}: KanjiStructureSectionProps) {
  const { t } = useTranslation(["lexicon"]);
  const formatPosition = usePositionLabel();

  return (
    <section className="monograph-section" aria-labelledby="kanji-structure-heading">
      <h2 id="kanji-structure-heading">{t("kanji_detail.structure_heading")}</h2>

      {kangxiRadical && (
        <div className="kanji-structure-group">
          <span className="field-kicker">{t("kanji_detail.kangxi_radical")}</span>
          <div>
            <Link
              className="kanji-structure-link"
              data-entity="radical"
              to={`/lexicon/radicals/${kangxiRadical.id}`}
            >
              <EntitySpecimen
                kind="radical"
                character={kangxiRadical.character}
                slug={kangxiRadical.slug}
                size="xs"
              />
              <span>{kangxiRadical.name}</span>
              {!kangxiRadical.character?.trim() && (
                <span className="lexicon-radical-slug">{kangxiRadical.slug}</span>
              )}
              {kangxiRadical.kangxiNumber !== null && kangxiRadical.kangxiNumber !== undefined && (
                <span className="badge">
                  {t("radical_detail.kangxi_number", {
                    number: kangxiRadical.kangxiNumber,
                  })}
                </span>
              )}
            </Link>
          </div>
        </div>
      )}

      <div className="kanji-structure-group">
        <span className="field-kicker">{t("kanji_detail.components_heading")}</span>
        {components.length === 0 ? (
          <p className="loading-indicator">{t("kanji_detail.components_empty")}</p>
        ) : (
          <ul className="kanji-component-list">
            {components.map((comp) => {
              const targetPath =
                comp.kind === "radical"
                  ? `/lexicon/radicals/${comp.componentId}`
                  : `/lexicon/kanji/${comp.componentId}`;
              const isPhonetic = comp.role === "phonetic";
              const posIcon = comp.position ? getPositionIconName(comp.position) : undefined;
              return (
                <Surface
                  as="li"
                  key={`${comp.kind}:${comp.componentId}:${comp.role}:${comp.sortOrder}`}
                  variant="well"
                  padding="sm"
                  radius="squircle-sm"
                  className="kanji-component-row"
                >
                  <Link className="kanji-structure-link" data-entity={comp.kind} to={targetPath}>
                    <EntitySpecimen
                      kind={comp.kind}
                      character={comp.character}
                      slug={comp.slug ?? comp.displayName}
                      size="xs"
                    />
                    <span>{comp.displayName}</span>
                    {comp.kind === "radical" && !comp.character?.trim() && comp.slug && (
                      <span className="lexicon-radical-slug">{comp.slug}</span>
                    )}
                  </Link>

                  <div className="kanji-component-meta">
                    <span className={isPhonetic ? "chip chip-phonetic" : "chip"}>
                      {t(`roles.${comp.role}`)}
                    </span>
                    {comp.position && (
                      <span className="badge">
                        {posIcon && <Icon name={posIcon} className="icon-sm" />}
                        <span>{formatPosition(comp.position)}</span>
                      </span>
                    )}
                    {isPhonetic && (
                      <Link
                        className="kanji-phonetic-filter-link"
                        to={buildLexiconPath("kanji", [["phoneticId", comp.componentId]])}
                      >
                        <span>{t("kanji_detail.filter_by_phonetic")}</span>
                        <Icon name="arrow-right" className="icon-sm" />
                      </Link>
                    )}
                    <EntityStamp kind={comp.kind} size="sm" />
                  </div>
                </Surface>
              );
            })}
          </ul>
        )}
      </div>

      {derivedRadicals.length > 0 && (
        <div className="kanji-structure-group">
          <span className="field-kicker">{t("kanji_detail.derived_radicals_heading")}</span>
          <ul className="kanji-derived-list">
            {derivedRadicals.map((rad) => (
              <li key={rad.id}>
                <Link
                  className="kanji-structure-link"
                  data-entity="radical"
                  to={`/lexicon/radicals/${rad.id}`}
                >
                  <EntitySpecimen
                    kind="radical"
                    character={rad.character}
                    slug={rad.slug}
                    size="xs"
                  />
                  <span>{rad.name}</span>
                  {!rad.character?.trim() && (
                    <span className="lexicon-radical-slug">{rad.slug}</span>
                  )}
                </Link>
              </li>
            ))}
          </ul>
        </div>
      )}
    </section>
  );
}
