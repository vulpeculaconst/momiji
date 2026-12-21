import type { VocabPickerScope } from "@momiji/core/collections";
import { useCallback, useState } from "react";
import { useDebouncedSearch } from "../search/useDebouncedSearch.js";

export interface UseSmartVocabPickerStateOptions {
  initialScope?: VocabPickerScope;
  debounceMs?: number;
}

/**
 * DOM-free state hook for the responsive Hybrid Smart Vocab Picker.
 * Preserves state across docked-split <-> modal viewport transitions and resets filters
 * whenever a different target kanji is opened.
 */
export function useSmartVocabPickerState(options: UseSmartVocabPickerStateOptions = {}) {
  const initialScope = options.initialScope ?? "deck";
  const debounceMs = options.debounceMs ?? 200;

  const [activeKanjiId, setActiveKanjiId] = useState<string | null>(null);
  const [reading, setReadingState] = useState<string>("all");
  const [scope, setScopeState] = useState<VocabPickerScope>(initialScope);
  const [includeUsuallyKana, setIncludeUsuallyKanaState] = useState<boolean>(false);
  const [query, setQuery] = useState<string | undefined>(undefined);
  const [warningVocabId, setWarningVocabId] = useState<string | null>(null);

  const search = useDebouncedSearch(
    query,
    useCallback((nextQ: string | undefined) => {
      setQuery(nextQ);
      setWarningVocabId(null);
    }, []),
    debounceMs,
  );

  const resetFilters = useCallback(() => {
    setReadingState("all");
    setScopeState(initialScope);
    setIncludeUsuallyKanaState(false);
    setQuery(undefined);
    setWarningVocabId(null);
    search.resetInput();
  }, [initialScope, search.resetInput]);

  const openPicker = useCallback(
    (kanjiId: string) => {
      if (activeKanjiId !== kanjiId) {
        setReadingState("all");
        setScopeState(initialScope);
        setIncludeUsuallyKanaState(false);
        setQuery(undefined);
        setWarningVocabId(null);
        search.resetInput();
      }
      setActiveKanjiId(kanjiId);
    },
    [activeKanjiId, initialScope, search.resetInput],
  );

  const closePicker = useCallback(() => {
    setActiveKanjiId(null);
    setWarningVocabId(null);
    search.cancelPending();
  }, [search.cancelPending]);

  const setReading = useCallback((nextReading: string) => {
    setReadingState(nextReading);
    setWarningVocabId(null);
  }, []);

  const setScope = useCallback((nextScope: VocabPickerScope) => {
    setScopeState(nextScope);
    setWarningVocabId(null);
  }, []);

  const setIncludeUsuallyKana = useCallback((next: boolean) => {
    setIncludeUsuallyKanaState(next);
    setWarningVocabId(null);
  }, []);

  const widenScopeToAll = useCallback(() => {
    setScopeState("all");
    setWarningVocabId(null);
  }, []);

  return {
    activeKanjiId,
    isOpen: activeKanjiId !== null,
    reading,
    scope,
    includeUsuallyKana,
    query,
    inputValue: search.inputValue,
    warningVocabId,
    openPicker,
    closePicker,
    setReading,
    setScope,
    setIncludeUsuallyKana,
    setWarningVocabId,
    handleSearchChange: search.handleChange,
    handleCompositionStart: search.handleCompositionStart,
    handleCompositionEnd: search.handleCompositionEnd,
    clearSearch: search.clear,
    widenScopeToAll,
    resetFilters,
  };
}
