import "../../collections/deckAuthoring.css";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import {
  Button,
  Divider,
  EntitySpecimen,
  EntityStamp,
  Icon,
  SegmentedControl,
  type SegmentedControlOption,
} from "../../../ui";
import { GuideDemoFrame } from "../GuideDemoFrame";

type ReadingStrategy = "anchor" | "multi" | "vocab_only";

export function AnchorReadingDemo() {
  const { t } = useTranslation("guides");
  const [strategy, setStrategy] = useState<ReadingStrategy>("anchor");
  const [expanded, setExpanded] = useState(true);

  const strategyOptions: readonly SegmentedControlOption<ReadingStrategy>[] = [
    { value: "anchor", label: t("demos.anchor_reading.mode_anchor") },
    { value: "multi", label: t("demos.anchor_reading.mode_multi") },
    { value: "vocab_only", label: t("demos.anchor_reading.mode_vocab_only") },
  ];

  const attachedVocab = [
    {
      id: "gakusei",
      form: "学生",
      reading: "がくせい",
      gloss: t("demos.anchor_reading.vocab_student"),
      note: t("demos.anchor_reading.vocab_student_note"),
    },
    {
      id: "ikiru",
      form: "生きる",
      reading: "いきる",
      gloss: t("demos.anchor_reading.vocab_live"),
      note: t("demos.anchor_reading.vocab_live_note"),
    },
    {
      id: "umareru",
      form: "生まれる",
      reading: "うまれる",
      gloss: t("demos.anchor_reading.vocab_born"),
      note: t("demos.anchor_reading.vocab_born_note"),
    },
  ];

  const activeReadingLabel =
    strategy === "anchor" ? "セイ" : strategy === "multi" ? "セイ、ショウ、い.きる" : null;

  const handleReset = () => {
    setStrategy("anchor");
    setExpanded(true);
  };

  return (
    <GuideDemoFrame
      title={t("demos.anchor_reading.title")}
      caption={t("demos.anchor_reading.caption")}
      onReset={handleReset}
      toolbar={
        <SegmentedControl
          size="sm"
          ariaLabel={t("demos.anchor_reading.strategy_label")}
          value={strategy}
          onChange={setStrategy}
          options={strategyOptions}
        />
      }
    >
      <div className="guide-anchor-demo">
        <div className="deck-kanji-group">
          <div className="deck-kanji-head" data-entity="kanji">
            <EntitySpecimen kind="kanji" character="生" size="sm" />
            <div className="deck-row-text">
              <div className="deck-row-title-line">
                <span className="deck-row-title">{t("demos.anchor_reading.kanji_meaning")}</span>
              </div>
              <div className="deck-row-sub">
                {activeReadingLabel ? (
                  <span className="guide-anchor-readings" lang="ja">
                    {activeReadingLabel}
                  </span>
                ) : (
                  <span className="guide-anchor-vocab-only">
                    <em>{t("demos.anchor_reading.via_vocab_only")}</em>
                    <span className="guide-anchor-add-chip">
                      {t("demos.anchor_reading.add_readings")}
                    </span>
                  </span>
                )}
              </div>
            </div>
            <div className="deck-row-tail">
              <Button
                variant="ghost"
                size="sm"
                aria-expanded={expanded}
                onClick={() => setExpanded((prev) => !prev)}
              >
                <Icon name={expanded ? "chevron-up" : "chevron-down"} className="icon-sm" />
                <span>
                  {expanded
                    ? t("demos.anchor_reading.collapse_vocab", { count: attachedVocab.length })
                    : t("demos.anchor_reading.expand_vocab", { count: attachedVocab.length })}
                </span>
              </Button>
              <span className="deck-trail-seal">
                <EntityStamp kind="kanji" size="sm" decorative />
              </span>
            </div>
          </div>

          {expanded && (
            <ul className="guide-anchor-attached">
              {attachedVocab.map((word) => (
                <li
                  key={word.id}
                  className="deck-flat-row guide-anchor-vocab-row"
                  data-entity="vocab"
                >
                  <EntitySpecimen kind="vocab" character={word.form} size="sm" />
                  <div className="deck-row-text">
                    <div className="deck-row-title-line">
                      <span className="deck-row-title">{word.gloss}</span>
                      <span className="guide-anchor-reading-kana" lang="ja">
                        {word.reading}
                      </span>
                    </div>
                    <span className="guide-anchor-vocab-note">{word.note}</span>
                  </div>
                  <span className="deck-trail-seal">
                    <EntityStamp kind="vocab" size="sm" decorative />
                  </span>
                </li>
              ))}
            </ul>
          )}
        </div>

        <Divider variant="inset" spacing="none" />

        <div className="guide-anchor-standalone">
          <div className="deck-flat-row" data-entity="vocab">
            <EntitySpecimen kind="vocab" character="今日" size="sm" />
            <div className="deck-row-text">
              <div className="deck-row-title-line">
                <span className="deck-row-title">{t("demos.anchor_reading.vocab_today")}</span>
                <span className="guide-anchor-reading-kana" lang="ja">
                  きょう
                </span>
                <span className="badge">{t("demos.anchor_reading.standalone_label")}</span>
              </div>
              <span className="guide-anchor-vocab-note">
                {t("demos.anchor_reading.standalone_note")}
              </span>
            </div>
            <span className="deck-trail-seal">
              <EntityStamp kind="vocab" size="sm" decorative />
            </span>
          </div>
        </div>
      </div>
    </GuideDemoFrame>
  );
}
