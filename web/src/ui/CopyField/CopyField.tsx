import "./CopyField.css";
import { type ReactNode, useEffect, useId, useRef, useState } from "react";
import { Button } from "../Button/Button";
import { Surface } from "../Surface/Surface";

export interface CopyFieldProps {
  label: string;
  value: string;
  copyLabel: string;
  copiedLabel: string;
  note?: ReactNode;
  unavailableLabel?: string;
  onCopy?: () => void;
  className?: string;
}

function selectInputContents(input: HTMLInputElement | null, length: number): boolean {
  if (!input) {
    return false;
  }
  input.focus();
  input.select();
  if (typeof input.setSelectionRange === "function") {
    input.setSelectionRange(0, length);
  }
  if (typeof document !== "undefined" && typeof document.execCommand === "function") {
    try {
      return document.execCommand("copy");
    } catch {
      return false;
    }
  }
  return false;
}

/**
 * Recessed tonal well displaying a read-only monospace token/link with one-click
 * Clipboard copy, selection fallback, icon transition, and `aria-live="polite"` feedback.
 */
export function CopyField({
  label,
  value,
  copyLabel,
  copiedLabel,
  note,
  unavailableLabel,
  onCopy,
  className,
}: CopyFieldProps) {
  const inputId = useId();
  const inputRef = useRef<HTMLInputElement | null>(null);
  const resetTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const [prevValue, setPrevValue] = useState(value);
  const [copied, setCopied] = useState(false);
  const [clipboardUnavailable, setClipboardUnavailable] = useState(false);

  if (prevValue !== value) {
    setPrevValue(value);
    setCopied(false);
    setClipboardUnavailable(false);
  }

  useEffect(() => {
    return () => {
      if (resetTimerRef.current !== null) {
        clearTimeout(resetTimerRef.current);
      }
    };
  }, []);

  const markCopied = () => {
    setCopied(true);
    setClipboardUnavailable(false);
    onCopy?.();
    if (resetTimerRef.current !== null) {
      clearTimeout(resetTimerRef.current);
    }
    resetTimerRef.current = setTimeout(() => {
      setCopied(false);
      resetTimerRef.current = null;
    }, 2500);
  };

  const handleCopy = async () => {
    if (typeof navigator !== "undefined" && typeof navigator.clipboard?.writeText === "function") {
      try {
        await navigator.clipboard.writeText(value);
        markCopied();
        return;
      } catch {
        // Fall through to selection fallback when async Clipboard API rejects.
      }
    }

    const fallbackCopied = selectInputContents(inputRef.current, value.length);
    if (fallbackCopied) {
      markCopied();
    } else {
      setCopied(false);
      setClipboardUnavailable(true);
    }
  };

  const hasNote = note !== undefined && note !== null && note !== false;
  const classes = ["momiji-copy-field", className].filter(Boolean).join(" ");

  return (
    <Surface variant="well" tone="recessed" padding="md" radius="squircle-sm" className={classes}>
      <div className="momiji-copy-field-head">
        <label className="momiji-copy-field-label" htmlFor={inputId}>
          {label}
        </label>
      </div>
      {hasNote && <p className="momiji-copy-field-note">{note}</p>}
      <div className="momiji-copy-field-row">
        <input
          ref={inputRef}
          id={inputId}
          type="text"
          readOnly
          className="field-control momiji-copy-field-input"
          value={value}
          onFocus={(event) => event.currentTarget.select()}
        />
        <Button
          variant="secondary"
          leadingIcon={copied ? "check" : "copy"}
          onClick={() => void handleCopy()}
        >
          {copied ? copiedLabel : copyLabel}
        </Button>
      </div>
      <span className="visually-hidden" aria-live="polite">
        {copied ? copiedLabel : ""}
      </span>
      {clipboardUnavailable && unavailableLabel && (
        <p className="momiji-copy-field-note" role="status">
          {unavailableLabel}
        </p>
      )}
    </Surface>
  );
}
