import "./EntityStamp.css";
import type { EntityKind } from "@momiji/core/lexicon";
import type { IconName } from "@momiji/icons";
import { useTranslation } from "react-i18next";
import { Icon } from "../Icon/Icon";

export type EntityStampSize = "sm" | "md" | "hero";

export interface EntityStampProps {
  kind: EntityKind;
  size?: EntityStampSize;
  label?: string;
  decorative?: boolean;
  className?: string;
}

const SEAL_SM_ICON_MAP: Record<EntityKind, IconName> = {
  radical: "entity-radical-seal-sm",
  kanji: "entity-kanji-seal-sm",
  vocab: "entity-vocab-seal-sm",
};

const HANKO_HERO_ICON_MAP: Record<EntityKind, IconName> = {
  radical: "entity-radical-hanko",
  kanji: "entity-kanji-hanko",
  vocab: "entity-vocab-hanko",
};

/** Flat-pressed Momiji Hanko stamp dual-coding radical, kanji, and vocabulary entities. */
export function EntityStamp({
  kind,
  size = "sm",
  label,
  decorative = false,
  className,
}: EntityStampProps) {
  const { t } = useTranslation("common");
  const resolvedLabel = label ?? t(`entity.${kind}`);
  const iconName = size === "hero" ? HANKO_HERO_ICON_MAP[kind] : SEAL_SM_ICON_MAP[kind];
  const hiddenLabel = decorative ? label : undefined;

  return (
    <span
      className={className ? `entity-stamp ${className}` : "entity-stamp"}
      data-entity={kind}
      data-size={size}
    >
      <Icon
        name={iconName}
        className="entity-stamp-icon"
        label={decorative ? undefined : resolvedLabel}
      />
      {hiddenLabel && <span className="visually-hidden">{hiddenLabel}</span>}
    </span>
  );
}
