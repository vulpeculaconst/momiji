import { RICHTEXT_LIMITS } from "@momiji/core/richtext";
import { isImeComposingEvent } from "@momiji/core/shortcuts";
import type { Editor } from "@tiptap/react";
import {
  type KeyboardEvent as ReactKeyboardEvent,
  useCallback,
  useEffect,
  useId,
  useRef,
  useState,
} from "react";
import { useTranslation } from "react-i18next";
import { Icon } from "../Icon/Icon";
import { isImeComposingProseMirror } from "./extensions";
import { normalizeCalloutTitle } from "./extensions/callout";

export interface CalloutTitleBarProps {
  editor: Editor | null;
  disabled: boolean;
  initialTitle: string;
  onClose: () => void;
}

export function CalloutTitleBar({ editor, disabled, initialTitle, onClose }: CalloutTitleBarProps) {
  const { t } = useTranslation("common");
  const inputRef = useRef<HTMLInputElement | null>(null);
  const inputId = useId();
  const errorId = `${inputId}-error`;
  const [title, setTitle] = useState(initialTitle);
  const [touched, setTouched] = useState(false);

  // Focus input on initial open only; don't steal focus on cursor moves.
  useEffect(() => {
    inputRef.current?.focus();
  }, []);

  useEffect(() => {
    setTitle(initialTitle);
    setTouched(false);
  }, [initialTitle]);

  const parsed = normalizeCalloutTitle(title);
  const isValid = parsed !== false;
  const showError = touched && !isValid;

  const applyTitle = useCallback(() => {
    if (!editor || disabled) {
      return;
    }
    setTouched(true);
    if (parsed === false) {
      return;
    }
    editor.chain().focus().setCalloutTitle(parsed).run();
    onClose();
  }, [disabled, editor, onClose, parsed]);

  const clearTitle = useCallback(() => {
    if (!editor || disabled) {
      return;
    }
    editor.chain().focus().setCalloutTitle(null).run();
    onClose();
  }, [disabled, editor, onClose]);

  const handleKeyDown = useCallback(
    (event: ReactKeyboardEvent<HTMLInputElement>) => {
      if (
        isImeComposingEvent(event.nativeEvent) ||
        isImeComposingProseMirror(editor?.view ?? null)
      ) {
        return;
      }
      if (event.key === "Escape") {
        event.preventDefault();
        event.stopPropagation();
        onClose();
      } else if (event.key === "Enter") {
        event.preventDefault();
        event.stopPropagation();
        applyTitle();
      }
    },
    [applyTitle, editor?.view, onClose],
  );

  return (
    <fieldset className="rte-link-bar" aria-label={t("richtext_editor.callout", "Callout")}>
      <label htmlFor={inputId} className="visually-hidden">
        {t("richtext_editor.callout_title_label", "Callout title")}
      </label>
      <div className="rte-link-bar-row">
        <input
          ref={inputRef}
          id={inputId}
          type="text"
          className="field-control rte-link-input"
          value={title}
          placeholder={t("richtext_editor.callout_title_placeholder", "Optional short title")}
          aria-invalid={showError || undefined}
          aria-describedby={showError ? errorId : undefined}
          onChange={(event) => {
            setTitle(event.target.value);
            if (!touched && event.target.value.length > 0) {
              setTouched(true);
            }
          }}
          onKeyDown={handleKeyDown}
        />
        <div className="rte-link-actions">
          <button
            type="button"
            className="btn btn-secondary rte-link-btn"
            disabled={!isValid}
            onClick={applyTitle}
          >
            {t("richtext_editor.link_apply", "Apply")}
          </button>
          {initialTitle && (
            <button type="button" className="btn btn-ghost rte-link-btn" onClick={clearTitle}>
              {t("richtext_editor.callout_title_clear", "Clear title")}
            </button>
          )}
          <button type="button" className="btn btn-ghost rte-link-btn" onClick={onClose}>
            {t("richtext_editor.link_cancel", "Cancel")}
          </button>
        </div>
      </div>
      {showError && (
        <p id={errorId} className="field-error" role="alert">
          <Icon name="alert" className="icon-sm" />
          <span>
            {t("richtext_editor.callout_title_too_long", {
              max: RICHTEXT_LIMITS.maxCalloutTitleRunes,
              defaultValue: "Title must be {{max}} characters or fewer.",
            })}
          </span>
        </p>
      )}
    </fieldset>
  );
}
