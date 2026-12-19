import { type UseKanaInputOptions, useKanaInput } from "@momiji/react/kana";
import {
  type ChangeEvent,
  type CompositionEvent,
  type FocusEvent,
  type InputHTMLAttributes,
  type Ref,
  useCallback,
  useLayoutEffect,
  useRef,
} from "react";
import { assignRef } from "../assignRef";

export interface UseKanaInputPropsOptions extends UseKanaInputOptions {
  ref?: Ref<HTMLInputElement>;
  lang?: string;
  autoCapitalize?: InputHTMLAttributes<HTMLInputElement>["autoCapitalize"];
  autoCorrect?: InputHTMLAttributes<HTMLInputElement>["autoCorrect"];
  autoComplete?: InputHTMLAttributes<HTMLInputElement>["autoComplete"];
  spellCheck?: InputHTMLAttributes<HTMLInputElement>["spellCheck"];
  onCompositionStart?: InputHTMLAttributes<HTMLInputElement>["onCompositionStart"];
  onCompositionEnd?: InputHTMLAttributes<HTMLInputElement>["onCompositionEnd"];
  onBlur?: InputHTMLAttributes<HTMLInputElement>["onBlur"];
}

export interface KanaInputElementProps {
  ref: (node: HTMLInputElement | null) => undefined | (() => void);
  value: string;
  lang: string;
  autoCapitalize: InputHTMLAttributes<HTMLInputElement>["autoCapitalize"];
  autoCorrect: InputHTMLAttributes<HTMLInputElement>["autoCorrect"];
  autoComplete: InputHTMLAttributes<HTMLInputElement>["autoComplete"];
  spellCheck: InputHTMLAttributes<HTMLInputElement>["spellCheck"];
  onChange: (event: ChangeEvent<HTMLInputElement>) => void;
  onCompositionStart: (event: CompositionEvent<HTMLInputElement>) => void;
  onCompositionEnd: (event: CompositionEvent<HTMLInputElement>) => void;
  onBlur: (event: FocusEvent<HTMLInputElement>) => void;
}

export interface UseKanaInputPropsResult {
  inputProps: KanaInputElementProps;
  value: string;
  isComposing: boolean;
  finalize: () => string;
  setValue: (nextValue: string) => void;
}

/**
 * Reusable web hook ("directive") that attaches capitalization-based Hiragana/Katakana
 * conversion, IME-composition safety, and caret restoration to text/search `<input>` elements.
 */
export function useKanaInputProps({
  ref: externalRef,
  value: valueProp,
  defaultValue,
  onValueChange,
  mode,
  preserveDot,
  finalizeOnBlur,
  lang = "ja",
  autoCapitalize = "none",
  autoCorrect = "off",
  autoComplete = "off",
  spellCheck = false,
  onCompositionStart: onCompositionStartProp,
  onCompositionEnd: onCompositionEndProp,
  onBlur: onBlurProp,
}: UseKanaInputPropsOptions = {}): UseKanaInputPropsResult {
  const inputRef = useRef<HTMLInputElement | null>(null);
  const pendingCaretRef = useRef<number | null>(null);

  const {
    value,
    isComposing,
    handleTextChange,
    handleCompositionStart: startComposition,
    handleCompositionEnd: endComposition,
    handleBlur: blurKana,
    finalize,
    setValue: setKanaValue,
  } = useKanaInput({
    value: valueProp,
    defaultValue,
    onValueChange,
    mode,
    preserveDot,
    finalizeOnBlur,
  });

  const mergedRef = useCallback(
    (node: HTMLInputElement | null) => {
      inputRef.current = node;
      return assignRef(externalRef, node);
    },
    [externalRef],
  );

  // biome-ignore lint/correctness/useExhaustiveDependencies: caret restoration must run whenever value commits
  useLayoutEffect(() => {
    const caret = pendingCaretRef.current;
    const node = inputRef.current;
    if (caret === null || !node) {
      return;
    }
    pendingCaretRef.current = null;
    if (
      document.activeElement === node &&
      node.selectionStart !== null &&
      typeof node.setSelectionRange === "function"
    ) {
      const clamped = Math.max(0, Math.min(node.value.length, caret));
      node.setSelectionRange(clamped, clamped);
    }
  }, [value]);

  const setValue = useCallback(
    (nextValue: string) => {
      pendingCaretRef.current = null;
      setKanaValue(nextValue);
    },
    [setKanaValue],
  );

  const onChange = useCallback(
    (event: ChangeEvent<HTMLInputElement>) => {
      const target = event.currentTarget;
      const outcome = handleTextChange(target.value, target.selectionStart);
      if (outcome.changed && outcome.caret !== null) {
        pendingCaretRef.current = outcome.caret;
      } else {
        pendingCaretRef.current = null;
      }
    },
    [handleTextChange],
  );

  const onCompositionStart = useCallback(
    (event: CompositionEvent<HTMLInputElement>) => {
      pendingCaretRef.current = null;
      startComposition();
      onCompositionStartProp?.(event);
    },
    [onCompositionStartProp, startComposition],
  );

  const onCompositionEnd = useCallback(
    (event: CompositionEvent<HTMLInputElement>) => {
      const target = event.currentTarget;
      const outcome = endComposition(target.value, target.selectionStart);
      if (outcome.changed && outcome.caret !== null) {
        pendingCaretRef.current = outcome.caret;
      } else {
        pendingCaretRef.current = null;
      }
      onCompositionEndProp?.(event);
    },
    [endComposition, onCompositionEndProp],
  );

  const onBlur = useCallback(
    (event: FocusEvent<HTMLInputElement>) => {
      pendingCaretRef.current = null;
      blurKana();
      onBlurProp?.(event);
    },
    [blurKana, onBlurProp],
  );

  return {
    inputProps: {
      ref: mergedRef,
      value,
      lang,
      autoCapitalize,
      autoCorrect,
      autoComplete,
      spellCheck,
      onChange,
      onCompositionStart,
      onCompositionEnd,
      onBlur,
    },
    value,
    isComposing,
    finalize,
    setValue,
  };
}
