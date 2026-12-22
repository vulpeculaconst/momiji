import { buildLexiconPath, type LexiconScope } from "@momiji/core/lexicon";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { Button, Surface } from "../../../ui";
import { useAuth } from "../../auth";
import { GuideDemoFrame } from "../GuideDemoFrame";

interface SearchRecipe {
  readonly id:
    | "jlpt_strokes"
    | "on_reading"
    | "kun_reading"
    | "phono_semantic"
    | "left_radical"
    | "quoted_meaning";
  readonly scope: LexiconScope;
  readonly query: string;
}

const RECIPES: readonly SearchRecipe[] = [
  { id: "jlpt_strokes", scope: "kanji", query: "jlpt:n4 strokes:4..8" },
  { id: "on_reading", scope: "kanji", query: "on:せい" },
  { id: "kun_reading", scope: "kanji", query: "kun:い" },
  { id: "phono_semantic", scope: "kanji", query: "type:phono_semantic" },
  { id: "left_radical", scope: "radicals", query: "pos:hen" },
  { id: "quoted_meaning", scope: "vocab", query: 'meaning:"to live"' },
];

export function SearchQueryPlaygroundDemo() {
  const { t } = useTranslation("guides");
  const { canBrowseLexicon } = useAuth();
  const [selectedId, setSelectedId] = useState<SearchRecipe["id"]>("jlpt_strokes");

  const active = RECIPES.find((r) => r.id === selectedId) ?? RECIPES[0];
  const targetPath = active ? buildLexiconPath(active.scope, [["q", active.query]]) : "/lexicon";

  return (
    <GuideDemoFrame
      title={t("demos.search_playground.title")}
      caption={t("demos.search_playground.caption")}
      onReset={() => setSelectedId("jlpt_strokes")}
    >
      <div className="guide-search-playground">
        <fieldset className="guide-search-chips" aria-label={t("demos.search_playground.title")}>
          {RECIPES.map((recipe) => {
            const isSelected = recipe.id === selectedId;
            return (
              <button
                key={recipe.id}
                type="button"
                className={isSelected ? "guide-recipe-chip is-selected" : "guide-recipe-chip"}
                aria-pressed={isSelected}
                onClick={() => setSelectedId(recipe.id)}
              >
                <span className="guide-recipe-label">
                  {t(`demos.search_playground.recipes.${recipe.id}.label`)}
                </span>
                <code className="guide-recipe-code">{recipe.query}</code>
              </button>
            );
          })}
        </fieldset>

        {active && (
          <Surface
            variant="carved"
            padding="md"
            radius="squircle-sm"
            className="guide-search-detail"
          >
            <div className="guide-search-detail-top">
              <div>
                <p className="field-kicker">{t("demos.search_playground.breakdown_label")}</p>
                <code className="guide-search-active-query">{active.query}</code>
              </div>
              {canBrowseLexicon && (
                <Button as={Link} to={targetPath} variant="secondary" trailingIcon="arrow-right">
                  {t("demos.search_playground.open_lexicon")}
                </Button>
              )}
            </div>
            <p className="guide-search-desc">
              {t(`demos.search_playground.recipes.${active.id}.desc`)}
            </p>
          </Surface>
        )}
      </div>
    </GuideDemoFrame>
  );
}
