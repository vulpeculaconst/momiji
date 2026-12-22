import { OVERLAY_LIMITS } from "@momiji/core/overlays";
import { isImeComposingEvent } from "@momiji/core/shortcuts";
import {
  type FormEvent,
  type KeyboardEvent as ReactKeyboardEvent,
  useEffect,
  useId,
  useRef,
  useState,
} from "react";
import { useTranslation } from "react-i18next";
import { ApiErrorBanner, Button, FormField } from "../../ui";

export interface StudyMnemonicSectionProps {
  cardId: string;
  kind: "meaning" | "reading";
  userMnemonic: string;
  referenceMnemonic: string;
  referenceSource: "base" | "collection";
  referenceLocale: string;
  activeLocale: string;
  saving: boolean;
  onSaveMnemonic: (nextValue: string) => Promise<void>;
}

type MnemonicViewSource = "personal" | "reference";

/**
 * Always-rendered mnemonic section for all 4 study card backs.
 * Shows only the learner's personal mnemonic by default when set (with a quiet footer toggle
 * to peek at the deck/canonical mnemonic), falls back to the reference mnemonic with `Add yours`,
 * or renders a bare `+ Add mnemonic` trigger without an empty recessed well.
 */
export function StudyMnemonicSection({
  cardId,
  kind,
  userMnemonic,
  referenceMnemonic,
  referenceSource,
  referenceLocale,
  activeLocale,
  saving,
  onSaveMnemonic,
}: StudyMnemonicSectionProps) {
  const { t } = useTranslation(["study", "overlays"]);
  const headingId = useId();
  const triggerRef = useRef<HTMLButtonElement | null>(null);
  const textareaRef = useRef<HTMLTextAreaElement | null>(null);
  const shouldRestoreFocusRef = useRef(false);
  const activeCardIdRef = useRef(cardId);
  activeCardIdRef.current = cardId;

  const [trackedCardId, setTrackedCardId] = useState(cardId);
  const [editing, setEditing] = useState(false);
  const [draft, setDraft] = useState("");
  const [viewSource, setViewSource] = useState<MnemonicViewSource>("personal");
  const [saveError, setSaveError] = useState<unknown>(null);

  if (trackedCardId !== cardId) {
    setTrackedCardId(cardId);
    setEditing(false);
    setDraft("");
    setViewSource("personal");
    setSaveError(null);
    shouldRestoreFocusRef.current = false;
  }

  useEffect(() => {
    if (editing) {
      const el = textareaRef.current;
      if (el) {
        el.focus();
        const end = el.value.length;
        el.setSelectionRange(end, end);
        el.scrollIntoView?.({ block: "nearest" });
      }
    } else if (shouldRestoreFocusRef.current) {
      shouldRestoreFocusRef.current = false;
      triggerRef.current?.focus();
    }
  }, [editing]);

  const trimmedUser = userMnemonic.trim();
  const trimmedRef = referenceMnemonic.trim();
  const hasUser = trimmedUser.length > 0;
  const hasRef = trimmedRef.length > 0;
  const refIsFallback =
    hasRef &&
    Boolean(referenceLocale) &&
    referenceLocale.toLowerCase() !== activeLocale.toLowerCase();

  const heading =
    kind === "meaning" ? t("study:cards.meaning_mnemonic") : t("study:cards.reading_mnemonic");
  const placeholder =
    kind === "meaning"
      ? t("study:actions.mnemonic_placeholder_meaning")
      : t("study:actions.mnemonic_placeholder_reading");
  const clearLabel =
    kind === "meaning"
      ? t("overlays:notes.clear_meaning_mnemonic")
      : t("overlays:notes.clear_reading_mnemonic");
  const maxLength =
    kind === "meaning" ? OVERLAY_LIMITS.meaningMnemonic : OVERLAY_LIMITS.readingMnemonic;

  const isDirty = draft.trim() !== trimmedUser;
  const showingPersonal = hasUser && viewSource === "personal";

  const startEdit = () => {
    if (saving) {
      return;
    }
    setSaveError(null);
    setDraft(userMnemonic);
    setEditing(true);
  };

  const cancelEdit = () => {
    if (saving) {
      return;
    }
    setSaveError(null);
    setDraft("");
    shouldRestoreFocusRef.current = true;
    setEditing(false);
  };

  const commitSave = async () => {
    if (saving || !isDirty) {
      return;
    }
    const originCardId = cardId;
    setSaveError(null);
    try {
      await onSaveMnemonic(draft.trim());
      if (activeCardIdRef.current !== originCardId) {
        return;
      }
      setViewSource("personal");
      setDraft("");
      shouldRestoreFocusRef.current = true;
      setEditing(false);
    } catch (err) {
      if (activeCardIdRef.current === originCardId) {
        setSaveError(err);
      }
    }
  };

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    void commitSave();
  };

  const handleTextareaKeyDown = (event: ReactKeyboardEvent<HTMLTextAreaElement>) => {
    if (saving || isImeComposingEvent(event.nativeEvent)) {
      return;
    }
    if ((event.metaKey || event.ctrlKey) && event.key === "Enter") {
      event.preventDefault();
      void commitSave();
      return;
    }
    if (event.key === "Escape") {
      event.preventDefault();
      cancelEdit();
    }
  };

  const refSourceLabel =
    referenceSource === "collection"
      ? t("study:cards.mnemonic_source_deck")
      : t("study:cards.mnemonic_source_base");
  const showRefToggleLabel =
    referenceSource === "collection"
      ? t("study:actions.show_deck_mnemonic")
      : t("study:actions.show_base_mnemonic");

  // State 1: Neither personal nor deck/base mnemonic exists (no empty recessed well).
  if (!editing && !hasUser && !hasRef) {
    return (
      <section className="study-ref-section" aria-labelledby={headingId}>
        <h2 id={headingId} className="study-ref-label">
          {heading}
        </h2>
        <div>
          <Button
            ref={triggerRef}
            variant="suggest"
            leadingIcon="plus"
            disabled={saving}
            onClick={startEdit}
          >
            {t("study:actions.add_mnemonic")}
          </Button>
        </div>
      </section>
    );
  }

  return (
    <section
      className="study-ref-section"
      aria-labelledby={headingId}
      data-inline-editing={editing ? "true" : undefined}
    >
      <div className="study-ref-header">
        <h2 id={headingId} className="study-ref-label">
          {heading}
        </h2>
        {!editing && (
          <Button
            ref={triggerRef}
            variant="ghost"
            size="sm"
            className="study-ref-action"
            disabled={saving}
            onClick={startEdit}
          >
            {hasUser ? t("study:actions.edit_mnemonic") : t("study:actions.add_your_mnemonic")}
          </Button>
        )}
      </div>

      <div className="study-notes-well">
        {editing ? (
          <>
            {hasRef && (
              <div className="study-mnemonic-reference">
                <div className="study-notes-meta">
                  <span className="study-notes-source">{refSourceLabel}</span>
                  {refIsFallback && (
                    <span className="study-fallback-pill">
                      {t("study:cards.locale_fallback", {
                        locale: referenceLocale.toUpperCase(),
                      })}
                    </span>
                  )}
                </div>
                <p
                  className="study-mnemonic-reference-text"
                  lang={refIsFallback ? referenceLocale : undefined}
                >
                  {referenceMnemonic}
                </p>
              </div>
            )}
            <form className="study-mnemonic-form" onSubmit={handleSubmit}>
              <FormField disabled={saving}>
                <FormField.Label className="visually-hidden">{heading}</FormField.Label>
                <FormField.Textarea
                  ref={textareaRef}
                  rows={3}
                  className="study-mnemonic-textarea"
                  maxLength={maxLength}
                  placeholder={placeholder}
                  value={draft}
                  onChange={(event) => {
                    setSaveError(null);
                    setDraft(event.target.value);
                  }}
                  onClear={() => {
                    setSaveError(null);
                    setDraft("");
                  }}
                  clearLabel={clearLabel}
                  onKeyDown={handleTextareaKeyDown}
                />
                <FormField.Hint className="study-mnemonic-hint">
                  {t("study:actions.mnemonic_shortcut_hint")}
                </FormField.Hint>
              </FormField>

              {saveError !== null && <ApiErrorBanner error={saveError} namespace="overlays" />}

              <div className="study-mnemonic-actions">
                <Button variant="ghost" size="sm" disabled={saving} onClick={cancelEdit}>
                  {t("study:actions.cancel")}
                </Button>
                <Button
                  type="submit"
                  variant="secondary"
                  size="sm"
                  disabled={saving || !isDirty}
                  aria-busy={saving || undefined}
                >
                  {t("study:actions.save")}
                </Button>
              </div>
            </form>
          </>
        ) : (
          <>
            <p
              className="study-notes-text"
              lang={!showingPersonal && refIsFallback ? referenceLocale : undefined}
            >
              {showingPersonal ? userMnemonic : referenceMnemonic}
            </p>

            {!hasUser && refIsFallback && (
              <div className="study-notes-meta">
                <span className="study-fallback-pill">
                  {t("study:cards.locale_fallback", {
                    locale: referenceLocale.toUpperCase(),
                  })}
                </span>
              </div>
            )}

            {hasUser && hasRef && (
              <div className="study-notes-footer">
                <span className="study-notes-source-group">
                  <span className="study-notes-source">
                    {showingPersonal ? t("study:cards.mnemonic_source_yours") : refSourceLabel}
                  </span>
                  {!showingPersonal && refIsFallback && (
                    <span className="study-fallback-pill">
                      {t("study:cards.locale_fallback", {
                        locale: referenceLocale.toUpperCase(),
                      })}
                    </span>
                  )}
                </span>
                <Button
                  variant="ghost"
                  size="sm"
                  leadingIcon={showingPersonal ? "eye" : "eye-off"}
                  className="study-notes-toggle"
                  onClick={() =>
                    setViewSource((prev) => (prev === "personal" ? "reference" : "personal"))
                  }
                >
                  {showingPersonal ? showRefToggleLabel : t("study:actions.show_your_mnemonic")}
                </Button>
              </div>
            )}
          </>
        )}
      </div>
    </section>
  );
}
