import "./LexiconMonograph.css";
import "./KanjiDetailPage.css";
import type { DerivedRadicalRef, KangxiRadicalRef, KanjiComponentRef } from "@momiji/core/api";
import { buildLexiconPath } from "@momiji/core/lexicon";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { Icon, Surface } from "../../ui";
import { getPositionIconName } from "./lexiconIconMap";
import { RadicalEmblem } from "./RadicalEmblem";
import { usePositionLabel } from "./usePositionLabel";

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
            <Link className="kanji-structure-link" to={`/lexicon/radicals/${kangxiRadical.id}`}>
              <RadicalEmblem
                character={kangxiRadical.character}
                slug={kangxiRadical.slug}
                charClassName="kanji-component-glyph"
                slugClassName="radical-slug-emblem"
              />
              <span>{kangxiRadical.name}</span>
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
  );
}
