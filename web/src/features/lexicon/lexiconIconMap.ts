import type { RikushoType } from "@momiji/core/lexicon";
import type { IconName } from "../../ui";

const POSITION_ICON_MAP: Record<string, IconName> = {
  hen: "position-hen",
  tsukuri: "position-tsukuri",
  kanmuri: "position-kanmuri",
  ashi: "position-ashi",
  tare: "position-tare",
  nyou: "position-nyou",
  kamae: "position-kamae",
  inside: "position-inside",
  standalone: "position-standalone",
};

export function getPositionIconName(position: string): IconName | undefined {
  return POSITION_ICON_MAP[position];
}

const RIKUSHO_ICON_MAP: Record<RikushoType, IconName> = {
  pictograph: "rikusho-pictograph",
  ideograph: "rikusho-ideograph",
  compound_ideograph: "rikusho-compound",
  phono_semantic: "rikusho-phonetic",
  derivative: "rikusho-derivative",
  borrowing: "rikusho-borrowing",
};

export function getRikushoIconName(type: RikushoType): IconName {
  return RIKUSHO_ICON_MAP[type];
}
