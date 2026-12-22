import { useState } from "react";
import { useTranslation } from "react-i18next";
import {
  EntitySpecimen,
  EntityStamp,
  SegmentedControl,
  type SegmentedControlOption,
} from "../../../ui";
import { GuideDemoFrame } from "../GuideDemoFrame";

type LegendContext = "deck-rows" | "card-caps";

export function EntityLegendDemo() {
  const { t } = useTranslation("guides");
  const [context, setContext] = useState<LegendContext>("deck-rows");

  const options: readonly SegmentedControlOption<LegendContext>[] = [
    { value: "deck-rows", label: t("demos.entity_legend.mode_deck_rows") },
    { value: "card-caps", label: t("demos.entity_legend.mode_card_caps") },
  ];

  const items = [
    {
      kind: "radical" as const,
      char: "木",
      label: t("demos.entity_legend.radical_label"),
      pigment: t("demos.entity_legend.radical_pigment"),
      name: t("demos.entity_legend.radical_name"),
      desc: t("demos.entity_legend.radical_desc"),
      cue: t("demos.entity_legend.radical_label"),
    },
    {
      kind: "kanji" as const,
      char: "生",
      label: t("demos.entity_legend.kanji_label"),
      pigment: t("demos.entity_legend.kanji_pigment"),
      name: t("demos.entity_legend.kanji_name"),
      desc: t("demos.entity_legend.kanji_desc"),
      cue: "On'yomi",
    },
    {
      kind: "vocab" as const,
      char: "学生",
      label: t("demos.entity_legend.vocab_label"),
      pigment: t("demos.entity_legend.vocab_pigment"),
      name: t("demos.entity_legend.vocab_name"),
      desc: t("demos.entity_legend.vocab_desc"),
      cue: t("demos.entity_legend.vocab_label"),
    },
  ];

  return (
    <GuideDemoFrame
      title={t("demos.entity_legend.title")}
      caption={t("demos.entity_legend.caption")}
      toolbar={
        <SegmentedControl
          size="sm"
          ariaLabel={t("demos.entity_legend.context_label")}
          value={context}
          onChange={setContext}
          options={options}
        />
      }
    >
      {context === "deck-rows" ? (
        <ul className="guide-legend-rows">
          {items.map((item) => (
            <li key={item.kind} className="guide-legend-row" data-entity={item.kind}>
              <EntitySpecimen kind={item.kind} character={item.char} size="sm" />
              <div className="guide-legend-copy">
                <div className="guide-legend-title-line">
                  <strong>{item.label}</strong>
                  <span className="guide-legend-pigment">{item.pigment}</span>
                </div>
                <span className="guide-legend-name">{item.name}</span>
                <span className="guide-legend-desc">{item.desc}</span>
              </div>
              <span className="guide-legend-seal">
                <EntityStamp kind={item.kind} size="sm" decorative />
              </span>
            </li>
          ))}
        </ul>
      ) : (
        <div className="guide-legend-caps">
          {items.map((item) => (
            <div key={item.kind} className="guide-legend-cap" data-entity={item.kind}>
              <div className="guide-legend-cap-top">
                <EntityStamp kind={item.kind} size="md" decorative />
                <span className="guide-legend-cap-cue">{item.cue}</span>
              </div>
              <span className="guide-legend-cap-glyph" lang="ja">
                {item.char}
              </span>
              <span className="guide-legend-cap-label">{item.pigment}</span>
            </div>
          ))}
        </div>
      )}
    </GuideDemoFrame>
  );
}
