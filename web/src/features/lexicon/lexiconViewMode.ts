import { LEXICON_VIEW_MODES, type LexiconViewMode } from "@momiji/core/lexicon";
import { useCallback, useState } from "react";

const VIEW_MODE_STORAGE_KEY = "momiji_lexicon_view_mode";

function isLexiconViewMode(value: string | null): value is LexiconViewMode {
  return value !== null && (LEXICON_VIEW_MODES as readonly string[]).includes(value);
}

export function readLexiconViewMode(): LexiconViewMode {
  try {
    const stored = localStorage.getItem(VIEW_MODE_STORAGE_KEY);
    if (isLexiconViewMode(stored)) {
      return stored;
    }
  } catch {
    // Ignore storage errors when site data is restricted.
  }
  return "rows";
}

export function writeLexiconViewMode(mode: LexiconViewMode): void {
  try {
    localStorage.setItem(VIEW_MODE_STORAGE_KEY, mode);
  } catch {
    // Ignore storage errors when site data is restricted.
  }
}

export function useLexiconViewMode(): [LexiconViewMode, (mode: LexiconViewMode) => void] {
  const [viewMode, setViewModeState] = useState<LexiconViewMode>(() => readLexiconViewMode());

  const setViewMode = useCallback((next: LexiconViewMode) => {
    writeLexiconViewMode(next);
    setViewModeState(next);
  }, []);

  return [viewMode, setViewMode];
}
