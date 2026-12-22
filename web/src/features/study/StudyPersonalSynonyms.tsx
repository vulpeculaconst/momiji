import { OVERLAY_LIMITS, validateOverlayToken } from "@momiji/core/overlays";
import { isImeComposingEvent } from "@momiji/core/shortcuts";
import {
  type KeyboardEvent as ReactKeyboardEvent,
  useEffect,
  useId,
  useRef,
  useState,
} from "react";
import { useTranslation } from "react-i18next";
import { ApiErrorBanner, Button, Icon, IconButton } from "../../ui";

export interface StudyPersonalSynonymsProps {
  cardId: string;
  synonyms: readonly string[];
  saving: boolean;
  onAddSynonym: (synonym: string) => Promise<void>;
  onRemoveSynonym: (synonym: string, index: number) => Promise<void>;
}

/**
 * Compact inline personal synonym editor for `kanji_meaning` and `vocab_meaning` card backs.
 * Saves strictly to the learner's private `user_overlays` without mutating deck synonyms.
 */
export function StudyPersonalSynonyms({
  cardId,
  synonyms,
  saving,
  onAddSynonym,
  onRemoveSynonym,
}: StudyPersonalSynonymsProps) {
  const { t } = useTranslation(["study", "overlays"]);
  const inputId = useId();
  const errorId = useId();
  const headingId = useId();
  const inputRef = useRef<HTMLInputElement | null>(null);
  const addTriggerRef = useRef<HTMLButtonElement | null>(null);
  const listRef = useRef<HTMLUListElement | null>(null);
  const shouldRestoreFocusRef = useRef(false);
  const activeCardIdRef = useRef(cardId);
  activeCardIdRef.current = cardId;

  const [trackedCardId, setTrackedCardId] = useState(cardId);
  const [adding, setAdding] = useState(false);
  const [draftValue, setDraftValue] = useState("");
  const [localError, setLocalError] = useState<string | null>(null);
  const [saveError, setSaveError] = useState<unknown>(null);

  if (trackedCardId !== cardId) {
    setTrackedCardId(cardId);
    setAdding(false);
    setDraftValue("");
    setLocalError(null);
    setSaveError(null);
    shouldRestoreFocusRef.current = false;
  }

  useEffect(() => {
    if (adding) {
      inputRef.current?.focus();
    } else if (shouldRestoreFocusRef.current) {
      shouldRestoreFocusRef.current = false;
      const trigger = addTriggerRef.current;
      if (trigger && !trigger.disabled) {
        trigger.focus();
      } else {
        const lastRemove = listRef.current?.querySelector<HTMLButtonElement>(
          "li:last-child .study-synonym-remove",
        );
        lastRemove?.focus();
      }
    }
  }, [adding]);

  const atLimit = synonyms.length >= OVERLAY_LIMITS.maxSynonyms;

  const startAdding = () => {
    if (saving || atLimit) {
      return;
    }
    setLocalError(null);
    setSaveError(null);
    setDraftValue("");
    setAdding(true);
  };

  const closeComposer = (restoreFocus: boolean) => {
    setLocalError(null);
    setSaveError(null);
    setDraftValue("");
    shouldRestoreFocusRef.current = restoreFocus;
    setAdding(false);
  };

  const handleCommit = async () => {
    if (saving) {
      return;
    }
    const validation = validateOverlayToken(draftValue, synonyms, "synonym");
    if (!validation.ok) {
      switch (validation.reason) {
        case "empty":
          closeComposer(true);
          return;
        case "invalid":
          setLocalError(t("overlays:token_validation.invalid"));
          return;
        case "too_long":
          setLocalError(
            t("overlays:token_validation.too_long", { max: OVERLAY_LIMITS.maxSynonymLength }),
          );
          return;
        case "duplicate":
          setLocalError(t("overlays:token_validation.duplicate"));
          return;
        case "too_many":
          setLocalError(
            t("overlays:token_validation.too_many", { max: OVERLAY_LIMITS.maxSynonyms }),
          );
          return;
      }
    }

    const originCardId = cardId;
    setLocalError(null);
    setSaveError(null);
    try {
      await onAddSynonym(validation.display);
      if (activeCardIdRef.current !== originCardId) {
        return;
      }
      setDraftValue("");
      shouldRestoreFocusRef.current = true;
      setAdding(false);
    } catch (err) {
      if (activeCardIdRef.current === originCardId) {
        setSaveError(err);
      }
    }
  };

  const handleRemove = async (synonym: string, index: number) => {
    if (saving) {
      return;
    }
    const originCardId = cardId;
    const isLast = synonyms.length <= 1;
    const targetIdx = index >= synonyms.length - 1 ? index - 1 : index;
    setLocalError(null);
    setSaveError(null);
    try {
      await onRemoveSynonym(synonym, index);
      if (activeCardIdRef.current !== originCardId) {
        return;
      }
      requestAnimationFrame(() => {
        if (activeCardIdRef.current !== originCardId) {
          return;
        }
        if (isLast) {
          addTriggerRef.current?.focus();
          return;
        }
        const buttons =
          listRef.current?.querySelectorAll<HTMLButtonElement>(".study-synonym-remove");
        const nextFocus = buttons?.[targetIdx] ?? addTriggerRef.current;
        if (nextFocus && !nextFocus.disabled) {
          nextFocus.focus();
        }
      });
    } catch (err) {
      if (activeCardIdRef.current === originCardId) {
        setSaveError(err);
      }
    }
  };

  const handleKeyDown = (event: ReactKeyboardEvent<HTMLInputElement>) => {
    if (saving) {
      return;
    }
    if (isImeComposingEvent(event.nativeEvent)) {
      if (event.key === "Enter") {
        event.preventDefault();
      }
      return;
    }
    if (event.key === "Enter") {
      event.preventDefault();
      void handleCommit();
      return;
    }
    if (event.key === "Escape") {
      event.preventDefault();
      closeComposer(true);
    }
  };

  const handleBlur = () => {
    if (!saving && draftValue.trim().length === 0) {
      closeComposer(false);
    }
  };

  return (
    <div className="study-synonyms-region" data-inline-editing={adding ? "true" : undefined}>
      {synonyms.length > 0 && (
        <h3 id={headingId} className="study-ref-label">
          {t("study:cards.your_synonyms")}
        </h3>
      )}

      <div className="study-synonyms-row">
        {synonyms.length > 0 && (
          <ul ref={listRef} className="study-synonyms-list" aria-labelledby={headingId}>
            {synonyms.map((synonym, index) => (
              <li key={synonym} className="study-synonym-pill">
                <span className="study-synonym-text">{synonym}</span>
                <button
                  type="button"
                  className="study-synonym-remove"
                  disabled={saving}
                  aria-label={t("overlays:synonyms.remove_aria", { value: synonym })}
                  onClick={() => void handleRemove(synonym, index)}
                >
                  <Icon name="close" className="icon-sm" />
                </button>
              </li>
            ))}
          </ul>
        )}

        {adding ? (
          <span className="study-synonym-inline-form">
            <input
              ref={inputRef}
              id={inputId}
              type="text"
              className="field-control study-synonym-inline-input"
              value={draftValue}
              placeholder={t("overlays:synonyms.add_placeholder")}
              aria-label={t("overlays:synonyms.add_aria")}
              aria-invalid={localError ? "true" : undefined}
              aria-describedby={localError ? errorId : undefined}
              disabled={saving}
              onChange={(event) => {
                setLocalError(null);
                setSaveError(null);
                setDraftValue(event.target.value);
              }}
              onKeyDown={handleKeyDown}
              onBlur={handleBlur}
            />
            <IconButton
              variant="secondary"
              icon="check"
              aria-label={t("overlays:synonyms.confirm")}
              disabled={saving || draftValue.trim().length === 0}
              onPointerDown={(event) => event.preventDefault()}
              onClick={() => void handleCommit()}
            />
            <IconButton
              variant="ghost"
              icon="close"
              aria-label={t("overlays:synonyms.cancel")}
              disabled={saving}
              onPointerDown={(event) => event.preventDefault()}
              onClick={() => closeComposer(true)}
            />
          </span>
        ) : (
          <Button
            ref={addTriggerRef}
            variant="suggest"
            leadingIcon="plus"
            disabled={atLimit || saving}
            onClick={startAdding}
          >
            {t("overlays:synonyms.add_button")}
          </Button>
        )}
      </div>

      {localError && (
        <p id={errorId} className="field-error study-inline-error" role="alert">
          <Icon name="alert" className="icon-sm" />
          <span>{localError}</span>
        </p>
      )}
      {saveError !== null && <ApiErrorBanner error={saveError} namespace="overlays" />}
    </div>
  );
}
