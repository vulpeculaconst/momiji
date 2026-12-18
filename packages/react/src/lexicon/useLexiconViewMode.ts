import {
  isLexiconViewMode,
  LEXICON_VIEW_MODE_STORAGE_KEY,
  type LexiconViewMode,
} from "@momiji/core/lexicon";
import type { KeyValueStorage } from "@momiji/core/storage";
import { useCallback, useEffect, useRef, useState } from "react";

/**
 * Manages the user's lexicon display mode (`"rows"` or `"grid"`) backed by an
 * injected platform-agnostic `KeyValueStorage`.
 */
export function useLexiconViewMode(
  storage?: KeyValueStorage,
  initialMode: LexiconViewMode = "rows",
): [LexiconViewMode, (mode: LexiconViewMode) => void] {
  const [viewMode, setViewModeState] = useState<LexiconViewMode>(initialMode);
  const hasUserChangedRef = useRef(false);

  useEffect(() => {
    if (!storage) {
      return;
    }
    let cancelled = false;
    void Promise.resolve(storage.getItem(LEXICON_VIEW_MODE_STORAGE_KEY))
      .then((stored) => {
        if (!cancelled && !hasUserChangedRef.current && isLexiconViewMode(stored)) {
          setViewModeState(stored);
        }
      })
      .catch(() => {
        // Ignore storage errors when site data is restricted.
      });
    return () => {
      cancelled = true;
    };
  }, [storage]);

  const setViewMode = useCallback(
    (next: LexiconViewMode) => {
      hasUserChangedRef.current = true;
      setViewModeState(next);
      if (storage) {
        void Promise.resolve(storage.setItem(LEXICON_VIEW_MODE_STORAGE_KEY, next)).catch(() => {
          // Ignore storage errors when site data is restricted.
        });
      }
    },
    [storage],
  );

  return [viewMode, setViewMode];
}
