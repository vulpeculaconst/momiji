import { useState } from "react";
import { useTranslation } from "react-i18next";
import { EntitySpecimen, SegmentedControl, type SegmentedControlOption } from "../../../ui";
import { GuideDemoFrame } from "../GuideDemoFrame";

type OverlayContext = "deck" | "lexicon";

export function OverlayLayersDemo() {
  const { t } = useTranslation("guides");
  const [context, setContext] = useState<OverlayContext>("deck");

  const options: readonly SegmentedControlOption<OverlayContext>[] = [
    { value: "deck", label: t("demos.overlay_layers.mode_deck") },
    { value: "lexicon", label: t("demos.overlay_layers.mode_lexicon") },
  ];

  const layers =
    context === "deck"
      ? [
          {
            id: "base",
            title: t("demos.overlay_layers.layer_base"),
            value: t("demos.overlay_layers.deck_base_val"),
            badge: t("demos.overlay_layers.badge_shared"),
            tone: "active" as const,
          },
          {
            id: "deck",
            title: t("demos.overlay_layers.layer_deck"),
            value: t("demos.overlay_layers.deck_author_val"),
            badge: t("demos.overlay_layers.badge_shared"),
            tone: "active" as const,
          },
          {
            id: "personal",
            title: t("demos.overlay_layers.layer_personal"),
            value: t("demos.overlay_layers.deck_personal_val"),
            badge: t("demos.overlay_layers.badge_private"),
            tone: "private" as const,
          },
        ]
      : [
          {
            id: "base",
            title: t("demos.overlay_layers.layer_base"),
            value: t("demos.overlay_layers.lexicon_base_val"),
            badge: t("demos.overlay_layers.badge_shared"),
            tone: "active" as const,
          },
          {
            id: "deck",
            title: t("demos.overlay_layers.layer_deck"),
            value: t("demos.overlay_layers.lexicon_deck_val"),
            badge: t("demos.overlay_layers.badge_inactive"),
            tone: "inactive" as const,
          },
          {
            id: "personal",
            title: t("demos.overlay_layers.layer_personal"),
            value: t("demos.overlay_layers.lexicon_personal_val"),
            badge: t("demos.overlay_layers.badge_private"),
            tone: "private" as const,
          },
        ];

  return (
    <GuideDemoFrame
      title={t("demos.overlay_layers.title")}
      caption={t("demos.overlay_layers.caption")}
      toolbar={
        <SegmentedControl
          size="sm"
          ariaLabel={t("demos.overlay_layers.context_label")}
          value={context}
          onChange={setContext}
          options={options}
        />
      }
    >
      <div className="guide-overlay-stack">
        <div className="guide-overlay-specimen">
          <EntitySpecimen kind="kanji" character="生" size="sm" />
          <span className="guide-overlay-context-label">
            {context === "deck"
              ? t("demos.overlay_layers.mode_deck")
              : t("demos.overlay_layers.mode_lexicon")}
          </span>
        </div>

        <ol className="guide-overlay-list">
          {layers.map((layer) => (
            <li key={layer.id} className="guide-overlay-row" data-tone={layer.tone}>
              <div className="guide-overlay-row-head">
                <strong>{layer.title}</strong>
                <span className={layer.tone === "inactive" ? "badge badge-muted" : "badge"}>
                  {layer.badge}
                </span>
              </div>
              <p className="guide-overlay-row-val">{layer.value}</p>
            </li>
          ))}
        </ol>
      </div>
    </GuideDemoFrame>
  );
}
