import "./KanaInput.css";
import type { UseKanaInputOptions } from "@momiji/react/kana";
import {
  FieldInputFrame,
  FormField,
  type FormFieldInputProps,
  useOptionalFormField,
} from "../FormField/FormField";
import { useKanaInputProps } from "./useKanaInputProps";

export interface KanaInputProps
  extends Omit<FormFieldInputProps, "value" | "defaultValue" | "onChange" | "type">,
    UseKanaInputOptions {
  /** Selectable text input type supporting caret restoration. Defaults to `"text"`. */
  type?: "text" | "search";
}

/**
 * Kana input primitive built directly on `FormField.Input` / `FieldInputFrame`.
 * Converts lowercase romaji to Hiragana and UPPERCASE romaji to Katakana by default
 * (or forces a script via `mode`), while preserving native OS IME composition.
 *
 * When `onClear` is provided, internal state is cleared first before invoking `onClear` as a
 * post-clear callback.
 *
 * @example
 * ```tsx
 * <FormField>
 *   <FormField.Label>Reading</FormField.Label>
 *   <KanaInput value={reading} onValueChange={setReading} />
 * </FormField>
 * ```
 */
export function KanaInput({
  value,
  defaultValue,
  onValueChange,
  mode,
  preserveDot,
  finalizeOnBlur,
  type = "text",
  ref,
  className,
  lang,
  autoCapitalize,
  autoCorrect,
  autoComplete,
  spellCheck,
  onCompositionStart,
  onCompositionEnd,
  onBlur,
  onClear,
  ...rest
}: KanaInputProps) {
  const formField = useOptionalFormField();
  const { inputProps, setValue } = useKanaInputProps({
    ref,
    value,
    defaultValue,
    onValueChange,
    mode,
    preserveDot,
    finalizeOnBlur,
    lang,
    autoCapitalize,
    autoCorrect,
    autoComplete,
    spellCheck,
    onCompositionStart,
    onCompositionEnd,
    onBlur,
  });

  const mergedClassName = className ? `kana-input ${className}` : "kana-input";
  const wrappedOnClear = onClear
    ? () => {
        setValue("");
        onClear();
      }
    : undefined;

  const InputComponent = formField ? FormField.Input : FieldInputFrame;

  return (
    <InputComponent
      {...rest}
      {...inputProps}
      type={type}
      className={mergedClassName}
      onClear={wrappedOnClear}
    />
  );
}
