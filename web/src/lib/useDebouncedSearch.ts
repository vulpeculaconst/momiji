import { useCallback, useEffect, useRef, useState } from "react";

export function useDebouncedSearch(
  urlQuery: string | undefined,
  onCommit: (nextQuery: string | undefined) => void,
  delayMs = 200,
) {
  const [inputValue, setInputValue] = useState<string>(urlQuery ?? "");
  const isComposingRef = useRef(false);
  const timerRef = useRef<number | null>(null);
  const onCommitRef = useRef(onCommit);
  onCommitRef.current = onCommit;

  const cancelPending = useCallback(() => {
    if (timerRef.current !== null) {
      window.clearTimeout(timerRef.current);
      timerRef.current = null;
    }
  }, []);

  useEffect(() => {
    cancelPending();
    setInputValue(urlQuery ?? "");
  }, [urlQuery, cancelPending]);

  useEffect(() => cancelPending, [cancelPending]);

  const scheduleCommit = useCallback(
    (rawValue: string) => {
      cancelPending();
      const trimmed = rawValue.trim();
      if (trimmed.length === 0) {
        onCommitRef.current(undefined);
        return;
      }
      timerRef.current = window.setTimeout(() => {
        timerRef.current = null;
        onCommitRef.current(trimmed);
      }, delayMs);
    },
    [cancelPending, delayMs],
  );

  const handleChange = useCallback(
    (rawValue: string) => {
      setInputValue(rawValue);
      if (!isComposingRef.current) {
        scheduleCommit(rawValue);
      }
    },
    [scheduleCommit],
  );

  const handleCompositionStart = useCallback(() => {
    isComposingRef.current = true;
    cancelPending();
  }, [cancelPending]);

  const handleCompositionEnd = useCallback(
    (rawValue: string) => {
      isComposingRef.current = false;
      setInputValue(rawValue);
      scheduleCommit(rawValue);
    },
    [scheduleCommit],
  );

  const commitNow = useCallback(
    (rawValue: string) => {
      cancelPending();
      const trimmed = rawValue.trim();
      onCommitRef.current(trimmed.length > 0 ? trimmed : undefined);
    },
    [cancelPending],
  );

  const clear = useCallback(() => {
    cancelPending();
    isComposingRef.current = false;
    setInputValue("");
    onCommitRef.current(undefined);
  }, [cancelPending]);

  const resetInput = useCallback(() => {
    cancelPending();
    isComposingRef.current = false;
    setInputValue("");
  }, [cancelPending]);

  return {
    inputValue,
    handleChange,
    handleCompositionStart,
    handleCompositionEnd,
    commitNow,
    clear,
    resetInput,
    cancelPending,
  };
}
