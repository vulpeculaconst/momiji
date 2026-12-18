import { useCallback, useEffect, useRef, useState } from "react";

type TimerHandle = unknown;

interface TimerHost {
  setTimeout(callback: () => void, delayMs?: number): TimerHandle;
  clearTimeout(handle: TimerHandle): void;
}

const timerHost = globalThis as unknown as TimerHost;

export function useDebouncedSearch(
  urlQuery: string | undefined,
  onCommit: (nextQuery: string | undefined) => void,
  delayMs = 200,
) {
  const [inputValue, setInputValue] = useState<string>(urlQuery ?? "");
  const isComposingRef = useRef(false);
  const timerRef = useRef<TimerHandle | null>(null);
  const onCommitRef = useRef(onCommit);
  onCommitRef.current = onCommit;
  const pendingInternalCommitRef = useRef<{ value: string | undefined } | null>(null);

  const cancelPending = useCallback(() => {
    if (timerRef.current !== null) {
      timerHost.clearTimeout(timerRef.current);
      timerRef.current = null;
    }
  }, []);

  useEffect(() => {
    const pending = pendingInternalCommitRef.current;
    if (pending && (pending.value ?? "") === (urlQuery ?? "")) {
      pendingInternalCommitRef.current = null;
      return;
    }
    cancelPending();
    pendingInternalCommitRef.current = null;
    setInputValue(urlQuery ?? "");
  }, [urlQuery, cancelPending]);

  useEffect(() => cancelPending, [cancelPending]);

  const commit = useCallback((nextQuery: string | undefined) => {
    pendingInternalCommitRef.current = { value: nextQuery };
    onCommitRef.current(nextQuery);
  }, []);

  const scheduleCommit = useCallback(
    (rawValue: string) => {
      cancelPending();
      const trimmed = rawValue.trim();
      if (trimmed.length === 0) {
        commit(undefined);
        return;
      }
      timerRef.current = timerHost.setTimeout(() => {
        timerRef.current = null;
        commit(trimmed);
      }, delayMs);
    },
    [cancelPending, commit, delayMs],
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
      commit(trimmed.length > 0 ? trimmed : undefined);
    },
    [cancelPending, commit],
  );

  const clear = useCallback(() => {
    cancelPending();
    isComposingRef.current = false;
    setInputValue("");
    commit(undefined);
  }, [cancelPending, commit]);

  const resetInput = useCallback(() => {
    cancelPending();
    isComposingRef.current = false;
    pendingInternalCommitRef.current = null;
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
