import type { KeyValueStorage } from "@momiji/core/storage";
import {
  DEFAULT_WRITING_PREFERENCES,
  loadWritingPreferences,
  saveWritingPreferences,
  type WritingHandedness,
  type WritingPreferences,
} from "@momiji/core/writing";
import { useCallback, useEffect, useLayoutEffect, useRef, useState } from "react";

/** Options for {@link useWritingPreferences}. */
export interface UseWritingPreferencesOptions {
  /** Platform-agnostic key-value store (IndexedDB on Web, AsyncStorage/SecureStore on Expo). */
  readonly storage?: KeyValueStorage | null;
  /** Initial preferences used before async storage hydration completes. */
  readonly defaultPreferences?: WritingPreferences;
}

/** Reactive writing preferences state and persistence helpers. */
export interface UseWritingPreferencesResult {
  readonly preferences: WritingPreferences;
  readonly isLoaded: boolean;
  readonly setSnapAcceptedStrokes: (enabled: boolean) => void;
  readonly setHandedness: (handedness: WritingHandedness) => void;
  readonly setFocusCanvas: (enabled: boolean) => void;
  readonly updatePreferences: (patch: Partial<WritingPreferences>) => void;
}

/**
 * DOM-free hook managing persisted writing practice preferences via {@link KeyValueStorage}.
 * Optimistically applies local updates and guards against stale async hydration overwrites.
 */
export function useWritingPreferences({
  storage = null,
  defaultPreferences = DEFAULT_WRITING_PREFERENCES,
}: UseWritingPreferencesOptions = {}): UseWritingPreferencesResult {
  const [preferences, setPreferences] = useState<WritingPreferences>(defaultPreferences);
  const [isLoaded, setIsLoaded] = useState(storage === null);

  const storageRef = useRef(storage);
  const preferencesRef = useRef(preferences);
  const hasUserMutatedRef = useRef(false);

  useLayoutEffect(() => {
    storageRef.current = storage;
    preferencesRef.current = preferences;
  }, [storage, preferences]);

  useEffect(() => {
    hasUserMutatedRef.current = false;
    if (storage === null) {
      setIsLoaded(true);
      return;
    }
    let cancelled = false;
    setIsLoaded(false);
    void loadWritingPreferences(storage).then((loaded) => {
      if (cancelled) {
        return;
      }
      if (!hasUserMutatedRef.current) {
        preferencesRef.current = loaded;
        setPreferences(loaded);
      }
      setIsLoaded(true);
    });
    return () => {
      cancelled = true;
    };
  }, [storage]);

  const updatePreferences = useCallback((patch: Partial<WritingPreferences>) => {
    hasUserMutatedRef.current = true;
    const prev = preferencesRef.current;
    const next: WritingPreferences = {
      snapAcceptedStrokes: patch.snapAcceptedStrokes ?? prev.snapAcceptedStrokes,
      handedness: patch.handedness ?? prev.handedness,
      focusCanvas: patch.focusCanvas ?? prev.focusCanvas,
    };
    preferencesRef.current = next;
    setPreferences(next);
    const activeStorage = storageRef.current;
    if (activeStorage !== null) {
      void saveWritingPreferences(activeStorage, next).catch(() => {
        // Keep in-memory state responsive when storage quota or private mode blocks writes.
      });
    }
  }, []);

  const setSnapAcceptedStrokes = useCallback(
    (enabled: boolean) => {
      updatePreferences({ snapAcceptedStrokes: enabled });
    },
    [updatePreferences],
  );

  const setHandedness = useCallback(
    (handedness: WritingHandedness) => {
      updatePreferences({ handedness });
    },
    [updatePreferences],
  );

  const setFocusCanvas = useCallback(
    (enabled: boolean) => {
      updatePreferences({ focusCanvas: enabled });
    },
    [updatePreferences],
  );

  return {
    preferences,
    isLoaded,
    setSnapAcceptedStrokes,
    setHandedness,
    setFocusCanvas,
    updatePreferences,
  };
}
