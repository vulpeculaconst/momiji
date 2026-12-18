import { useCallback } from "react";
import { useTranslation } from "react-i18next";

const KNOWN_POSITIONS: ReadonlySet<string> = new Set([
  "hen",
  "tsukuri",
  "kanmuri",
  "ashi",
  "tare",
  "nyou",
  "kamae",
  "inside",
  "standalone",
]);

export function usePositionLabel(): (position: string) => string {
  const { t } = useTranslation("lexicon");
  return useCallback(
    (position: string) => (KNOWN_POSITIONS.has(position) ? t(`positions.${position}`) : position),
    [t],
  );
}
