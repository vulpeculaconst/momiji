import { KNOWN_POSITIONS } from "@momiji/core/lexicon";
import { useCallback } from "react";
import { useTranslation } from "react-i18next";

/** Returns a memoized formatter translating known radical/component structural positions. */
export function usePositionLabel(): (position: string) => string {
  const { t } = useTranslation("lexicon");
  return useCallback(
    (position: string) => (KNOWN_POSITIONS.has(position) ? t(`positions.${position}`) : position),
    [t],
  );
}
