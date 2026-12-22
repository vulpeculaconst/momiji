import type { StudyCardDTO, StudyModality, StudySessionSettingsDTO } from "@momiji/core/api";
import type { KanaInputMode } from "@momiji/core/kana";
import { isImeComposingEvent } from "@momiji/core/shortcuts";
import { resolveKanaInputMode, type StudyGuardResult } from "@momiji/core/study";
import {
  type FormEvent,
  type KeyboardEvent as ReactKeyboardEvent,
  useEffect,
  useId,
  useRef,
} from "react";
import { useTranslation } from "react-i18next";
import { Button, Icon, useKanaInputProps } from "../../ui";

export interface StudyAnswerInputProps {
  card: StudyCardDTO;
  modality: StudyModality;
  settings: Pick<
    StudySessionSettingsDTO,
    "meaningStrictness" | "readingStrictness" | "okuriganaMode"
  >;
  singleValue: string;
  slotValues: readonly string[];
  chipEntries: readonly string[];
  chipDraft: string;
  guard: StudyGuardResult["guard"] | null;
  autoFocus?: boolean;
  onSingleValueChange: (value: string) => void;
  onSlotValueChange: (index: number, value: string) => void;
  onChipDraftChange: (value: string) => void;
  onAddChipEntry: () => boolean;
  onRemoveChipEntry: (index: number) => void;
  onSubmitTyped: () => void;
  onDontKnow: () => void;
  onRevealFlip: () => void;
}

const MAX_ANSWER_LENGTH = 256;

interface KanaFieldProps {
  id?: string;
  inputRef?: (node: HTMLInputElement | null) => void;
  value: string;
  onValueChange: (value: string) => void;
  mode: KanaInputMode;
  preserveDot: boolean;
  placeholder: string;
  ariaLabel: string;
  describedBy?: string;
  className: string;
  autoFocus?: boolean;
  onKeyDown?: (event: ReactKeyboardEvent<HTMLInputElement>) => void;
}

function StudyKanaField({
  id,
  inputRef,
  value,
  onValueChange,
  mode,
  preserveDot,
  placeholder,
  ariaLabel,
  describedBy,
  className,
  autoFocus,
  onKeyDown,
}: KanaFieldProps) {
  const { inputProps } = useKanaInputProps({
    ref: inputRef,
    value,
    onValueChange,
    mode,
    preserveDot,
    finalizeOnBlur: false,
  });

  return (
    <input
      {...inputProps}
      id={id}
      type="text"
      inputMode="text"
      enterKeyHint="go"
      maxLength={MAX_ANSWER_LENGTH}
      data-script="kana"
      className={className}
      placeholder={placeholder}
      aria-label={ariaLabel}
      aria-describedby={describedBy}
      // biome-ignore lint/a11y/noAutofocus: active recall study runner focuses answer input on card mount
      autoFocus={autoFocus}
      onKeyDown={onKeyDown}
    />
  );
}

function isReadingCard(card: StudyCardDTO): boolean {
  return card.cardType === "kanji_reading" || card.cardType === "vocab_reading";
}

function getScriptPlaceholder(
  card: StudyCardDTO,
  kanaMode: KanaInputMode,
  meaningPlaceholder: string,
): string {
  if (!isReadingCard(card)) {
    return meaningPlaceholder;
  }
  if (kanaMode === "katakana") {
    return "カタカナ";
  }
  if (kanaMode === "auto") {
    return "かな";
  }
  return "ひらがな";
}

function getOkuriganaSuffix(
  card: StudyCardDTO,
  slotIndex: number,
  okuriganaMode: StudySessionSettingsDTO["okuriganaMode"],
): string {
  if (
    card.cardType !== "kanji_reading" ||
    card.payload.readingType !== "kun" ||
    okuriganaMode !== "guided"
  ) {
    return "";
  }
  return card.payload.readings[slotIndex]?.okurigana ?? "";
}

/**
 * Decoupled Front answer input supporting Flip reveal, single recall, N-slot recall
 * (with guided Kun'yomi okurigana), and Hard-mode multi-item chip entry with explicit Add button.
 */
export function StudyAnswerInput({
  card,
  modality,
  settings,
  singleValue,
  slotValues,
  chipEntries,
  chipDraft,
  guard,
  autoFocus = true,
  onSingleValueChange,
  onSlotValueChange,
  onChipDraftChange,
  onAddChipEntry,
  onRemoveChipEntry,
  onSubmitTyped,
  onDontKnow,
  onRevealFlip,
}: StudyAnswerInputProps) {
  const { t } = useTranslation("study");
  const guardId = useId();
  const chipInputRef = useRef<HTMLInputElement | null>(null);
  const slotRefs = useRef(new Map<number, HTMLInputElement>());
  const cardKey = `${card.id}:${String(card.attemptCount)}`;
  const lastFocusedKeyRef = useRef<string | null>(null);

  const reading = isReadingCard(card);
  const kanaMode = reading ? resolveKanaInputMode(card) : "hiragana";
  const preserveDot = reading;
  const hardMode = reading
    ? settings.readingStrictness === "count_hidden"
    : settings.meaningStrictness === "all_hidden";
  const multiSlot = !hardMode && slotValues.length > 1;

  const placeholder = getScriptPlaceholder(
    card,
    kanaMode,
    card.cardType === "radical_naming"
      ? t("cards.radical_name_placeholder")
      : hardMode
        ? t("cards.add_meaning_placeholder")
        : t("cards.meaning_placeholder"),
  );
  const guardDescribedBy = guard ? guardId : undefined;

  useEffect(() => {
    if (!autoFocus || modality !== "typed" || lastFocusedKeyRef.current === cardKey) {
      return;
    }
    lastFocusedKeyRef.current = cardKey;
    const target = hardMode ? chipInputRef.current : slotRefs.current.get(0);
    target?.focus();
  }, [autoFocus, cardKey, hardMode, modality]);

  if (modality === "flip") {
    return (
      <div className="study-action-row study-action-row--flip">
        <Button variant="primary" onClick={onRevealFlip}>
          {t("actions.reveal_answer")}
        </Button>
      </div>
    );
  }

  const handleFormSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    onSubmitTyped();
  };

  const handleSingleKeyDown = (event: ReactKeyboardEvent<HTMLInputElement>) => {
    if (event.key === "Enter" && isImeComposingEvent(event.nativeEvent)) {
      event.preventDefault();
    }
  };

  const handleSlotKeyDown = (index: number, event: ReactKeyboardEvent<HTMLInputElement>) => {
    if (event.key !== "Enter") {
      return;
    }
    if (isImeComposingEvent(event.nativeEvent)) {
      event.preventDefault();
      return;
    }
    if (multiSlot && index < slotValues.length - 1) {
      const currentVal = slotValues[index] ?? "";
      const nextVal = slotValues[index + 1] ?? "";
      if (currentVal.trim().length > 0 && nextVal.trim().length === 0) {
        event.preventDefault();
        slotRefs.current.get(index + 1)?.focus();
      }
    }
  };

  const handleChipDraftKeyDown = (event: ReactKeyboardEvent<HTMLInputElement>) => {
    if (event.key !== "Enter") {
      return;
    }
    if (isImeComposingEvent(event.nativeEvent)) {
      event.preventDefault();
      return;
    }
    if (chipDraft.trim().length > 0) {
      event.preventDefault();
      onAddChipEntry();
    } else if (chipEntries.length > 0) {
      event.preventDefault();
      onSubmitTyped();
    }
  };

  const handleAddButtonClick = () => {
    onAddChipEntry();
    chipInputRef.current?.focus();
  };

  return (
    <form className="study-answer-form" onSubmit={handleFormSubmit} noValidate>
      {hardMode ? (
        <fieldset className="study-multi-input-box" aria-label={t("cards.entry_list_label")}>
          {chipEntries.map((entry, idx) => (
            <span
              key={`${entry}-${String(idx)}`}
              className="study-entered-chip"
              data-script={reading ? "kana" : undefined}
            >
              <span>{entry}</span>
              <button
                type="button"
                className="study-entered-chip-remove"
                aria-label={t("actions.remove_entry", { value: entry })}
                onClick={() => onRemoveChipEntry(idx)}
              >
                <Icon name="close" className="icon-sm" />
              </button>
            </span>
          ))}

          {reading ? (
            <StudyKanaField
              inputRef={(node) => {
                chipInputRef.current = node;
              }}
              value={chipDraft}
              onValueChange={onChipDraftChange}
              mode={kanaMode}
              preserveDot={preserveDot}
              placeholder={placeholder}
              ariaLabel={placeholder}
              describedBy={guardDescribedBy}
              className="study-multi-input-field"
              autoFocus={autoFocus}
              onKeyDown={handleChipDraftKeyDown}
            />
          ) : (
            <input
              ref={chipInputRef}
              type="text"
              inputMode="text"
              enterKeyHint="enter"
              maxLength={MAX_ANSWER_LENGTH}
              className="study-multi-input-field"
              value={chipDraft}
              placeholder={placeholder}
              aria-label={placeholder}
              aria-describedby={guardDescribedBy}
              // biome-ignore lint/a11y/noAutofocus: active recall study runner focuses answer input on card mount
              autoFocus={autoFocus}
              onChange={(event) => onChipDraftChange(event.currentTarget.value)}
              onKeyDown={handleChipDraftKeyDown}
            />
          )}

          <Button
            variant="secondary"
            className="study-multi-add-btn"
            onClick={handleAddButtonClick}
          >
            {t("actions.add_entry")}
          </Button>
        </fieldset>
      ) : multiSlot ? (
        <div className="study-slot-group">
          {slotValues.map((val, idx) => {
            const okurigana = getOkuriganaSuffix(card, idx, settings.okuriganaMode);
            const label = t("cards.slot_label", { index: idx + 1, total: slotValues.length });
            const describedBy = guard?.index === idx ? guardDescribedBy : undefined;
            return (
              <div key={`slot-${String(idx)}`} className="study-slot-row">
                {reading ? (
                  <StudyKanaField
                    inputRef={(node) => {
                      if (node) {
                        slotRefs.current.set(idx, node);
                      } else {
                        slotRefs.current.delete(idx);
                      }
                    }}
                    value={val}
                    onValueChange={(next) => onSlotValueChange(idx, next)}
                    mode={kanaMode}
                    preserveDot={preserveDot}
                    placeholder={placeholder}
                    ariaLabel={label}
                    describedBy={describedBy}
                    className="study-answer-input"
                    autoFocus={autoFocus && idx === 0}
                    onKeyDown={(event) => handleSlotKeyDown(idx, event)}
                  />
                ) : (
                  <input
                    ref={(node) => {
                      if (node) {
                        slotRefs.current.set(idx, node);
                      } else {
                        slotRefs.current.delete(idx);
                      }
                    }}
                    type="text"
                    inputMode="text"
                    enterKeyHint={idx === slotValues.length - 1 ? "go" : "next"}
                    maxLength={MAX_ANSWER_LENGTH}
                    className="study-answer-input"
                    value={val}
                    placeholder={placeholder}
                    aria-label={label}
                    aria-describedby={describedBy}
                    // biome-ignore lint/a11y/noAutofocus: active recall study runner focuses first slot on mount
                    autoFocus={autoFocus && idx === 0}
                    onChange={(event) => onSlotValueChange(idx, event.currentTarget.value)}
                    onKeyDown={(event) => handleSlotKeyDown(idx, event)}
                  />
                )}
                {okurigana && (
                  <span className="study-okurigana-suffix" lang="ja">
                    {okurigana}
                  </span>
                )}
              </div>
            );
          })}
        </div>
      ) : (
        (() => {
          const singleSlotMode = slotValues.length === 1;
          const activeValue = singleSlotMode ? (slotValues[0] ?? "") : singleValue;
          const handleChange = (next: string) => {
            if (singleSlotMode) {
              onSlotValueChange(0, next);
            } else {
              onSingleValueChange(next);
            }
          };
          const okurigana = singleSlotMode
            ? getOkuriganaSuffix(card, 0, settings.okuriganaMode)
            : "";

          return (
            <div className="study-slot-row">
              {reading ? (
                <StudyKanaField
                  inputRef={(node) => {
                    if (node) {
                      slotRefs.current.set(0, node);
                    } else {
                      slotRefs.current.delete(0);
                    }
                  }}
                  value={activeValue}
                  onValueChange={handleChange}
                  mode={kanaMode}
                  preserveDot={preserveDot}
                  placeholder={placeholder}
                  ariaLabel={placeholder}
                  describedBy={guardDescribedBy}
                  className="study-answer-input"
                  autoFocus={autoFocus}
                  onKeyDown={handleSingleKeyDown}
                />
              ) : (
                <input
                  ref={(node) => {
                    if (node) {
                      slotRefs.current.set(0, node);
                    } else {
                      slotRefs.current.delete(0);
                    }
                  }}
                  type="text"
                  inputMode="text"
                  enterKeyHint="go"
                  maxLength={MAX_ANSWER_LENGTH}
                  className="study-answer-input"
                  value={activeValue}
                  placeholder={placeholder}
                  aria-label={placeholder}
                  aria-describedby={guardDescribedBy}
                  // biome-ignore lint/a11y/noAutofocus: active recall study runner focuses answer input on card mount
                  autoFocus={autoFocus}
                  onChange={(event) => handleChange(event.currentTarget.value)}
                  onKeyDown={handleSingleKeyDown}
                />
              )}
              {okurigana && (
                <span className="study-okurigana-suffix" lang="ja">
                  {okurigana}
                </span>
              )}
            </div>
          );
        })()
      )}

      {guard && (
        <div id={guardId} className="study-input-guard" role="status" aria-live="polite">
          <Icon name="alert" className="icon-sm study-input-guard-icon" />
          <span>{t(`guards.${guard.code}`)}</span>
        </div>
      )}

      <div className="study-action-row">
        <Button variant="ghost" className="study-btn-dont-know" onClick={onDontKnow}>
          {t("actions.dont_know")}
        </Button>
        <Button type="submit" variant="primary" className="study-btn-submit">
          {t("actions.submit")}
        </Button>
      </div>
    </form>
  );
}
