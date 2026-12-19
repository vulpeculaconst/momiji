import { convertKanaInput, finalizeKanaInput, type KanaConversionOptions } from "@momiji/core/kana";
import { useCallback, useLayoutEffect, useRef, useState } from "react";

export interface UseKanaInputOptions extends KanaConversionOptions {
  /** Controlled input value. */
  value?: string;
  /** Initial value when uncontrolled. */
  defaultValue?: string;
  /** Called whenever the kana input value updates. */
  onValueChange?: (nextValue: string) => void;
  /** Finalize pending trailing `n`/`N` into `ん`/`ン` on blur. Defaults to `true`. */
  finalizeOnBlur?: boolean;
}

export interface KanaInputChangeOutcome {
  value: string;
  /** Caret offset to restore after conversion, or `null` while OS IME composition is active. */
  caret: number | null;
  /** Whether the hook committed a value change different from the previous value. */
  changed: boolean;
}

export interface UseKanaInputResult {
  value: string;
  isComposing: boolean;
  handleTextChange: (rawValue: string, caret?: number | null) => KanaInputChangeOutcome;
  handleCompositionStart: () => void;
  handleCompositionEnd: (rawValue: string, caret?: number | null) => KanaInputChangeOutcome;
  handleBlur: () => string;
  finalize: () => string;
  setValue: (nextValue: string) => void;
}

/**
 * DOM-free controller hook for capitalization-based Hiragana/Katakana input with native OS IME
 * composition safety. Shared across Web and future React Native / Expo inputs.
 */
export function useKanaInput({
  value: valueProp,
  defaultValue = "",
  onValueChange,
  mode = "auto",
  preserveDot = true,
  finalizeOnBlur = true,
}: UseKanaInputOptions = {}): UseKanaInputResult {
  const isControlled = valueProp !== undefined;
  const [internalValue, setInternalValue] = useState(defaultValue);
  const [isComposing, setIsComposing] = useState(false);

  const value = isControlled ? valueProp : internalValue;
  const latestValueRef = useRef(value);
  const onValueChangeRef = useRef(onValueChange);
  const isComposingRef = useRef(false);
  const preCompositionValueRef = useRef<string | null>(null);

  useLayoutEffect(() => {
    latestValueRef.current = value;
    onValueChangeRef.current = onValueChange;
  }, [value, onValueChange]);

  const commitValue = useCallback(
    (nextValue: string): boolean => {
      if (nextValue === latestValueRef.current) {
        return false;
      }
      latestValueRef.current = nextValue;
      if (!isControlled) {
        setInternalValue(nextValue);
      }
      onValueChangeRef.current?.(nextValue);
      return true;
    },
    [isControlled],
  );

  const setValue = useCallback(
    (nextValue: string) => {
      if (nextValue === "") {
        isComposingRef.current = false;
        preCompositionValueRef.current = null;
        setIsComposing(false);
      }
      commitValue(nextValue);
    },
    [commitValue],
  );

  const handleCompositionStart = useCallback(() => {
    isComposingRef.current = true;
    preCompositionValueRef.current = latestValueRef.current;
    setIsComposing(true);
  }, []);

  const handleTextChange = useCallback(
    (rawValue: string, caret?: number | null): KanaInputChangeOutcome => {
      if (isComposingRef.current) {
        const changed = commitValue(rawValue);
        return { value: rawValue, caret: null, changed };
      }
      const next = convertKanaInput(rawValue, caret ?? rawValue.length, { mode, preserveDot });
      const changed = commitValue(next.value);
      return { value: next.value, caret: changed ? next.caret : null, changed };
    },
    [commitValue, mode, preserveDot],
  );

  const handleCompositionEnd = useCallback(
    (rawValue: string, caret?: number | null): KanaInputChangeOutcome => {
      const preCompositionValue = preCompositionValueRef.current;
      isComposingRef.current = false;
      preCompositionValueRef.current = null;
      setIsComposing(false);

      // Cancelled or no-op IME composition: leave pre-existing text untouched.
      if (preCompositionValue !== null && rawValue === preCompositionValue) {
        return { value: rawValue, caret: null, changed: false };
      }

      const next = convertKanaInput(rawValue, caret ?? rawValue.length, { mode, preserveDot });
      const changed = commitValue(next.value);
      return { value: next.value, caret: changed ? next.caret : null, changed };
    },
    [commitValue, mode, preserveDot],
  );

  const finalize = useCallback((): string => {
    const finalized = finalizeKanaInput(latestValueRef.current, { mode, preserveDot });
    commitValue(finalized);
    return finalized;
  }, [commitValue, mode, preserveDot]);

  const handleBlur = useCallback((): string => {
    if (isComposingRef.current) {
      isComposingRef.current = false;
      preCompositionValueRef.current = null;
      setIsComposing(false);
      return latestValueRef.current;
    }
    if (!finalizeOnBlur) {
      return latestValueRef.current;
    }
    return finalize();
  }, [finalize, finalizeOnBlur]);

  return {
    value,
    isComposing,
    handleTextChange,
    handleCompositionStart,
    handleCompositionEnd,
    handleBlur,
    finalize,
    setValue,
  };
}
