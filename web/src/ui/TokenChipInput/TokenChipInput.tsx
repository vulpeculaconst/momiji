import "./TokenChipInput.css";
import {
  countOverlayCodePoints,
  hasUnsafeOverlayText,
  normalizeOverlayToken,
} from "@momiji/core/overlays";
import { isImeComposingEvent } from "@momiji/core/shortcuts";
import {
  type KeyboardEvent as ReactKeyboardEvent,
  type ReactNode,
  useId,
  useMemo,
  useRef,
  useState,
} from "react";
import { useTranslation } from "react-i18next";
import { useOptionalFormField } from "../FormField/FormField";
import { Icon } from "../Icon/Icon";

export interface TokenChipInputMessages {
  duplicate?: string;
  maxTokens?: string;
  maxLength?: string;
  invalid?: string;
}

export interface TokenChipInputProps {
  id?: string;
  label?: string;
  labelAction?: ReactNode;
  clearAllLabel?: string;
  clearAllAriaLabel?: string;
  ariaLabel?: string;
  tokens: readonly string[];
  onChange: (nextTokens: string[]) => void;
  placeholder?: string;
  addLabel?: string;
  formatRemoveLabel?: (token: string) => string;
  commitOnEnter?: boolean;
  commitOnComma?: boolean;
  maxTokens?: number;
  maxLength?: number;
  suggestions?: readonly string[];
  suggestionsLabel?: string;
  hint?: string;
  error?: string | null;
  invalid?: boolean;
  describedBy?: string;
  messages?: TokenChipInputMessages;
  disabled?: boolean;
  className?: string;
}

/** Accessible multi-token chip input with zero-reflow inline chip box, IME-safe commit, and suggestions. */
export function TokenChipInput({
  id,
  label,
  labelAction,
  clearAllLabel,
  clearAllAriaLabel,
  ariaLabel,
  tokens,
  onChange,
  placeholder,
  addLabel,
  formatRemoveLabel,
  commitOnEnter = true,
  commitOnComma = false,
  maxTokens,
  maxLength,
  suggestions,
  suggestionsLabel,
  hint,
  error: externalError,
  invalid,
  describedBy,
  messages,
  disabled,
  className,
}: TokenChipInputProps) {
  const { t } = useTranslation("overlays");
  const formField = useOptionalFormField();
  const generatedId = useId();
  const resolvedDisabled = disabled ?? formField?.disabled ?? false;
  const inputId = id ?? formField?.inputId ?? generatedId;
  const hintId = formField ? `${inputId}-token-hint` : `${inputId}-hint`;
  const errorId = formField ? `${inputId}-token-error` : `${inputId}-error`;
  const inputRef = useRef<HTMLInputElement | null>(null);

  const [inputValue, setInputValue] = useState("");
  const [localError, setLocalError] = useState<string | null>(null);

  const activeError = externalError ?? localError;

  const existingNorms = useMemo(() => {
    const set = new Set<string>();
    for (const token of tokens) {
      const normalized = normalizeOverlayToken(token);
      if (normalized) {
        set.add(normalized.norm);
      }
    }
    return set;
  }, [tokens]);

  const availableSuggestions = useMemo(() => {
    if (!suggestions || suggestions.length === 0) {
      return [];
    }
    return suggestions.filter((item) => {
      const normalized = normalizeOverlayToken(item);
      return normalized !== null && !existingNorms.has(normalized.norm);
    });
  }, [existingNorms, suggestions]);

  const validateAndAddTokens = (rawCandidates: readonly string[]): boolean => {
    const next = [...tokens];
    const seen = new Set(existingNorms);
    let addedAny = false;

    for (const raw of rawCandidates) {
      const normalized = normalizeOverlayToken(raw);
      if (!normalized) {
        continue;
      }
      if (hasUnsafeOverlayText(normalized.display, false)) {
        setLocalError(
          messages?.invalid ??
            t("token_validation.invalid", "Contains unsupported control characters."),
        );
        return false;
      }
      if (
        maxLength !== undefined &&
        (countOverlayCodePoints(normalized.display) > maxLength ||
          countOverlayCodePoints(normalized.norm) > maxLength)
      ) {
        setLocalError(
          messages?.maxLength ??
            t("token_validation.too_long", {
              max: maxLength,
              defaultValue: `Must be ${maxLength} characters or fewer.`,
            }),
        );
        return false;
      }
      if (seen.has(normalized.norm)) {
        setLocalError(messages?.duplicate ?? t("token_validation.duplicate", "Already added."));
        return false;
      }
      if (maxTokens !== undefined && next.length >= maxTokens) {
        setLocalError(
          messages?.maxTokens ??
            t("token_validation.too_many", {
              max: maxTokens,
              defaultValue: `Maximum of ${maxTokens} reached.`,
            }),
        );
        return false;
      }
      seen.add(normalized.norm);
      next.push(normalized.display);
      addedAny = true;
    }

    if (addedAny) {
      setLocalError(null);
      onChange(next);
      return true;
    }
    return false;
  };

  const commitInputValue = (raw: string) => {
    if (resolvedDisabled) {
      return;
    }
    const candidates = commitOnComma ? raw.split(",") : [raw];
    const committed = validateAndAddTokens(candidates);
    if (committed) {
      setInputValue("");
    }
  };

  const removeTokenAt = (index: number) => {
    if (resolvedDisabled) {
      return;
    }
    setLocalError(null);
    onChange(tokens.filter((_, idx) => idx !== index));
  };

  const handleKeyDown = (event: ReactKeyboardEvent<HTMLInputElement>) => {
    if (isImeComposingEvent(event.nativeEvent)) {
      event.preventDefault();
      return;
    }
    if (resolvedDisabled) {
      return;
    }
    if (commitOnEnter && event.key === "Enter") {
      event.preventDefault();
      commitInputValue(inputValue);
      return;
    }
    if (commitOnComma && event.key === ",") {
      event.preventDefault();
      commitInputValue(inputValue);
      return;
    }
    if (event.key === "Backspace" && inputValue === "" && tokens.length > 0) {
      event.preventDefault();
      removeTokenAt(tokens.length - 1);
    }
  };

  const handleInputChange = (nextRaw: string) => {
    setLocalError(null);
    if (commitOnComma && nextRaw.includes(",")) {
      const parts = nextRaw.split(",");
      const remainder = parts.pop() ?? "";
      const committed = validateAndAddTokens(parts);
      if (committed || parts.every((part) => part.trim() === "")) {
        setInputValue(remainder);
      } else {
        setInputValue(nextRaw);
      }
      return;
    }
    setInputValue(nextRaw);
  };

  const localDescribedBy =
    [hint ? hintId : null, activeError ? errorId : null].filter(Boolean).join(" ") || undefined;
  const mergedExtraDescribedBy =
    [describedBy, localDescribedBy].filter(Boolean).join(" ") || undefined;
  const resolvedDescribedBy = formField
    ? formField.getDescribedBy(mergedExtraDescribedBy)
    : mergedExtraDescribedBy;
  const isInvalid = Boolean(activeError) || (invalid ?? Boolean(formField?.isInvalid));

  const resolvedAddLabel = addLabel ?? t("tags.add", "Add");
  const atTokenLimit = maxTokens !== undefined && tokens.length >= maxTokens;

  return (
    <div className={className ? `token-input-shell ${className}` : "token-input-shell"}>
      {(label || labelAction) && (
        <div className="token-input-header">
          {label && (
            <label className="field-label" htmlFor={inputId}>
              {label}
            </label>
          )}
          {labelAction}
        </div>
      )}
      <div className="token-input-row">
        {/* biome-ignore lint/a11y/useKeyWithClickEvents: embedded input is directly keyboard-focusable */}
        {/* biome-ignore lint/a11y/noStaticElementInteractions: clicking inside the chip box delegates focus to the embedded input */}
        <div
          className="token-chip-box"
          data-invalid={isInvalid ? "true" : undefined}
          data-disabled={resolvedDisabled ? "true" : undefined}
          onClick={(event) => {
            if (resolvedDisabled) {
              return;
            }
            if (event.target instanceof Element && event.target.closest("button, input")) {
              return;
            }
            inputRef.current?.focus();
          }}
        >
          {tokens.length > 0 && (
            <ul className="token-chip-list">
              {tokens.map((token, index) => (
                <li key={token} className="token-chip">
                  <span className="token-chip-text">{token}</span>
                  <button
                    type="button"
                    className="token-chip-remove"
                    disabled={resolvedDisabled}
                    aria-label={
                      formatRemoveLabel
                        ? formatRemoveLabel(token)
                        : t("tags.remove_aria", {
                            value: token,
                            defaultValue: `Remove ${token}`,
                          })
                    }
                    onClick={() => removeTokenAt(index)}
                  >
                    <Icon name="close" className="icon-sm" />
                  </button>
                </li>
              ))}
            </ul>
          )}
          <input
            ref={inputRef}
            id={inputId}
            type="text"
            className="token-chip-input"
            value={inputValue}
            placeholder={placeholder}
            disabled={resolvedDisabled}
            aria-label={!label ? ariaLabel : undefined}
            aria-invalid={isInvalid ? "true" : undefined}
            aria-describedby={resolvedDescribedBy}
            onChange={(e) => handleInputChange(e.target.value)}
            onKeyDown={handleKeyDown}
          />
          {clearAllLabel && tokens.length > 0 && (
            <button
              type="button"
              className="token-chip-clear-btn"
              aria-label={clearAllAriaLabel ?? clearAllLabel}
              disabled={resolvedDisabled}
              onClick={() => {
                setLocalError(null);
                onChange([]);
                inputRef.current?.focus();
              }}
            >
              {clearAllLabel}
            </button>
          )}
        </div>
        <button
          type="button"
          className="btn btn-secondary"
          disabled={resolvedDisabled || inputValue.trim().length === 0}
          onClick={() => commitInputValue(inputValue)}
        >
          {resolvedAddLabel}
        </button>
      </div>
      {hint && (
        <p id={hintId} className="token-input-hint">
          {hint}
        </p>
      )}
      {activeError && (
        <p id={errorId} className="field-error token-input-error" role="alert">
          <Icon name="alert" className="icon-sm" />
          <span>{activeError}</span>
        </p>
      )}
      {availableSuggestions.length > 0 && (
        <div className="token-suggestions">
          {suggestionsLabel && <span className="token-suggestions-label">{suggestionsLabel}</span>}
          {availableSuggestions.map((suggestion) => (
            <button
              key={suggestion}
              type="button"
              className="token-suggest-btn"
              disabled={resolvedDisabled || atTokenLimit}
              onClick={() => {
                validateAndAddTokens([suggestion]);
              }}
            >
              <Icon name="plus" className="icon-sm" />
              <span>{suggestion}</span>
            </button>
          ))}
        </div>
      )}
    </div>
  );
}
