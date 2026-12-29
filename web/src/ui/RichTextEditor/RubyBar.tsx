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
import { normalizeRubyText } from "./extensions/ruby";

export interface RubyBarProps {
  editor: Editor | null;
  disabled: boolean;
  initialBase: string;
  initialRt: string;
  isEditingExisting: boolean;
  onClose: () => void;
}

export function RubyBar({
  editor,
  disabled,
  initialBase,
  initialRt,
  isEditingExisting,
  onClose,
}: RubyBarProps) {
  const { t } = useTranslation("common");
  const baseInputRef = useRef<HTMLInputElement | null>(null);
  const rtInputRef = useRef<HTMLInputElement | null>(null);
  const didFocusRef = useRef(false);
  const baseId = useId();
  const rtId = useId();
  const errorId = `${baseId}-error`;
  const [base, setBase] = useState(initialBase);
  const [rt, setRt] = useState(initialRt);
  const [touched, setTouched] = useState(false);

  // Focus on initial open only; focus reading directly when base was pre-filled from selection.
  useEffect(() => {
    setBase(initialBase);
    setRt(initialRt);
    setTouched(false);
    if (!didFocusRef.current) {
      didFocusRef.current = true;
      if (initialBase && !initialRt) {
        rtInputRef.current?.focus();
      } else {
        baseInputRef.current?.focus();
      }
    }
  }, [initialBase, initialRt]);

  const trimmedBase = base.normalize("NFC").trim();
  const trimmedRt = rt.normalize("NFC").trim();
  const normalizedBase = normalizeRubyText(base, RICHTEXT_LIMITS.maxRubyBaseRunes);
  const normalizedRt = normalizeRubyText(rt, RICHTEXT_LIMITS.maxRubyTextRunes);

  const isEmptyError = trimmedBase.length === 0 || trimmedRt.length === 0;
  const isValid = normalizedBase !== null && normalizedRt !== null;
  const showError = touched && !isValid;

  const errorMessage = isEmptyError
    ? t("richtext_editor.ruby_invalid_empty", "Enter both base text and reading.")
    : t("richtext_editor.ruby_invalid_length", {
        baseMax: RICHTEXT_LIMITS.maxRubyBaseRunes,
        rtMax: RICHTEXT_LIMITS.maxRubyTextRunes,
        defaultValue: "Base text (max {{baseMax}}) or reading (max {{rtMax}}) is too long.",
      });

  const applyRuby = useCallback(() => {
    if (!editor || disabled) {
      return;
    }
    setTouched(true);
    if (!normalizedBase || !normalizedRt) {
      return;
    }
    const ok = editor.chain().focus().setRuby({ base: normalizedBase, rt: normalizedRt }).run();
    if (ok) {
      onClose();
    }
  }, [disabled, editor, normalizedBase, normalizedRt, onClose]);

  const removeRuby = useCallback(() => {
    if (!editor || disabled) {
      return;
    }
    const ok = editor.chain().focus().removeRuby().run();
    if (ok) {
      onClose();
    }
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
        applyRuby();
      }
    },
    [applyRuby, editor?.view, onClose],
  );

  return (
    <fieldset
      className="rte-link-bar rte-ruby-bar"
      aria-label={t("richtext_editor.ruby", "Furigana")}
    >
      <div className="rte-link-bar-row">
        <div className="rte-ruby-field">
          <label htmlFor={baseId} className="rte-ruby-label">
            {t("richtext_editor.ruby_base_label", "Base text")}
          </label>
          <input
            ref={baseInputRef}
            id={baseId}
            type="text"
            lang="ja"
            className="field-control rte-ruby-input"
            value={base}
            placeholder={t("richtext_editor.ruby_base_placeholder", "e.g. 学生")}
            aria-invalid={showError && !normalizedBase ? "true" : undefined}
            aria-describedby={showError ? errorId : undefined}
            onChange={(event) => {
              setBase(event.target.value);
              if (!touched && event.target.value.length > 0) {
                setTouched(true);
              }
            }}
            onKeyDown={handleKeyDown}
          />
        </div>
        <div className="rte-ruby-field">
          <label htmlFor={rtId} className="rte-ruby-label">
            {t("richtext_editor.ruby_rt_label", "Reading")}
          </label>
          <input
            ref={rtInputRef}
            id={rtId}
            type="text"
            lang="ja"
            className="field-control rte-ruby-input"
            value={rt}
            placeholder={t("richtext_editor.ruby_rt_placeholder", "e.g. がくせい")}
            aria-invalid={showError && !normalizedRt ? "true" : undefined}
            aria-describedby={showError ? errorId : undefined}
            onChange={(event) => {
              setRt(event.target.value);
              if (!touched && event.target.value.length > 0) {
                setTouched(true);
              }
            }}
            onKeyDown={handleKeyDown}
          />
        </div>
        <div className="rte-link-actions">
          <button
            type="button"
            className="btn btn-secondary rte-link-btn"
            disabled={!isValid}
            onClick={applyRuby}
          >
            {t("richtext_editor.ruby_apply", "Apply")}
          </button>
          {isEditingExisting && (
            <button type="button" className="btn btn-ghost rte-link-btn" onClick={removeRuby}>
              {t("richtext_editor.ruby_remove", "Remove furigana")}
            </button>
          )}
          <button type="button" className="btn btn-ghost rte-link-btn" onClick={onClose}>
            {t("richtext_editor.ruby_cancel", "Cancel")}
          </button>
        </div>
      </div>
      {showError && (
        <p id={errorId} className="field-error" role="alert">
          <Icon name="alert" className="icon-sm" />
          <span>{errorMessage}</span>
        </p>
      )}
    </fieldset>
  );
}
