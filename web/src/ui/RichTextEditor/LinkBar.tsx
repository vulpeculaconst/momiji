import { isSafeRichTextUrl } from "@momiji/core/richtext";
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

export interface LinkBarProps {
  editor: Editor | null;
  disabled: boolean;
  initialHref: string;
  hasActiveLink: boolean;
  onClose: () => void;
}

export function LinkBar({ editor, disabled, initialHref, hasActiveLink, onClose }: LinkBarProps) {
  const { t } = useTranslation("common");
  const inputRef = useRef<HTMLInputElement | null>(null);
  const inputId = useId();
  const errorId = `${inputId}-error`;
  const [url, setUrl] = useState(initialHref);
  const [touched, setTouched] = useState(false);

  // Focus input on initial open only; don't steal focus on cursor moves.
  useEffect(() => {
    inputRef.current?.focus();
  }, []);

  useEffect(() => {
    setUrl(initialHref);
    setTouched(false);
  }, [initialHref]);

  const trimmedUrl = url.trim().normalize("NFC");
  const isValid = trimmedUrl.length > 0 && isSafeRichTextUrl(trimmedUrl);
  const showError = (touched || trimmedUrl.length > 0) && !isValid;

  const applyLink = useCallback(() => {
    if (!editor || disabled) {
      return;
    }
    setTouched(true);
    if (!isValid) {
      return;
    }
    editor.chain().focus().extendMarkRange("link").setLink({ href: trimmedUrl }).run();
    onClose();
  }, [disabled, editor, isValid, onClose, trimmedUrl]);

  const removeLink = useCallback(() => {
    if (!editor || disabled) {
      return;
    }
    editor.chain().focus().extendMarkRange("link").unsetLink().run();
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
        applyLink();
      }
    },
    [applyLink, editor?.view, onClose],
  );

  return (
    <fieldset className="rte-link-bar" aria-label={t("richtext_editor.link", "Add link")}>
      <label htmlFor={inputId} className="visually-hidden">
        {t("richtext_editor.link_url_label", "Link URL")}
      </label>
      <div className="rte-link-bar-row">
        <input
          ref={inputRef}
          id={inputId}
          type="text"
          inputMode="url"
          className="field-control rte-link-input"
          value={url}
          placeholder={t(
            "richtext_editor.link_url_placeholder",
            "https://example.com or /lexicon/kanji/…",
          )}
          aria-invalid={showError || undefined}
          aria-describedby={showError ? errorId : undefined}
          onChange={(event) => {
            setUrl(event.target.value);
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
            onClick={applyLink}
          >
            {t("richtext_editor.link_apply", "Apply")}
          </button>
          {hasActiveLink && (
            <button type="button" className="btn btn-ghost rte-link-btn" onClick={removeLink}>
              <Icon name="unlink" className="icon-sm" />
              <span>{t("richtext_editor.unlink", "Remove link")}</span>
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
            {t(
              "richtext_editor.link_invalid",
              "Enter a valid http://, https://, mailto:, or relative / URL.",
            )}
          </span>
        </p>
      )}
    </fieldset>
  );
}
