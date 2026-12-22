import { useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { EntitySpecimen, EntityStamp, Icon } from "../../../ui";
import { GuideDemoFrame } from "../GuideDemoFrame";

export function DeckTreeEquivalenceDemo() {
  const { t } = useTranslation("guides");
  const checkboxId = useId();
  const [skipEarlier, setSkipEarlier] = useState(true);

  return (
    <GuideDemoFrame
      title={t("demos.deck_tree.title")}
      caption={t("demos.deck_tree.caption")}
      onReset={() => setSkipEarlier(true)}
      toolbar={
        <label htmlFor={checkboxId} className="check-row guide-equiv-toggle">
          <input
            id={checkboxId}
            type="checkbox"
            checked={skipEarlier}
            onChange={(event) => setSkipEarlier(event.currentTarget.checked)}
          />
          <span>{t("demos.deck_tree.skip_label")}</span>
        </label>
      }
    >
      <div className="guide-equiv-grid">
        <div className="guide-equiv-lesson">
          <p className="guide-equiv-heading">{t("demos.deck_tree.lesson_1")}</p>
          <ul className="guide-equiv-list">
            <li className="guide-equiv-row" data-entity="kanji">
              <EntitySpecimen kind="kanji" character="木" size="sm" />
              <div className="guide-equiv-text">
                <strong>{t("demos.deck_tree.kanji_wood")}</strong>
              </div>
              <span className="badge badge-success">{t("demos.deck_tree.status_added")}</span>
              <EntityStamp kind="kanji" size="sm" decorative />
            </li>
          </ul>
        </div>

        <div className="guide-equiv-lesson">
          <p className="guide-equiv-heading">{t("demos.deck_tree.lesson_2")}</p>
          <ul className="guide-equiv-list">
            <li
              className={
                skipEarlier ? "guide-equiv-row guide-equiv-row--skipped" : "guide-equiv-row"
              }
              data-entity="radical"
            >
              <EntitySpecimen kind="radical" character="木" size="sm" />
              <div className="guide-equiv-text">
                <strong>{t("demos.deck_tree.rad_wood")}</strong>
              </div>
              <span className={skipEarlier ? "badge badge-muted" : "badge badge-success"}>
                {skipEarlier
                  ? t("demos.deck_tree.status_skipped")
                  : t("demos.deck_tree.status_added")}
              </span>
              <EntityStamp kind="radical" size="sm" decorative />
            </li>

            <li className="guide-equiv-row" data-entity="kanji">
              <EntitySpecimen kind="kanji" character="桜" size="sm" />
              <div className="guide-equiv-text">
                <strong>{t("demos.deck_tree.kanji_sakura")}</strong>
              </div>
              <span className="badge badge-success">{t("demos.deck_tree.status_added")}</span>
              <EntityStamp kind="kanji" size="sm" decorative />
            </li>

            <li className="guide-equiv-row" data-entity="radical">
              <EntitySpecimen kind="radical" character="氵" size="sm" />
              <div className="guide-equiv-text">
                <strong>{t("demos.deck_tree.rad_water")}</strong>
              </div>
              <span className="badge guide-equiv-variant-badge">
                <Icon name="info" className="icon-sm" />
                <span>{t("demos.deck_tree.status_kept_variant")}</span>
              </span>
              <EntityStamp kind="radical" size="sm" decorative />
            </li>

            <li className="guide-equiv-row" data-entity="kanji">
              <EntitySpecimen kind="kanji" character="海" size="sm" />
              <div className="guide-equiv-text">
                <strong>{t("demos.deck_tree.kanji_sea")}</strong>
              </div>
              <span className="badge badge-success">{t("demos.deck_tree.status_added")}</span>
              <EntityStamp kind="kanji" size="sm" decorative />
            </li>
          </ul>
        </div>
      </div>
    </GuideDemoFrame>
  );
}
