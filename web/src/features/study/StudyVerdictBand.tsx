import type { StudyCardOutcome, StudyModality } from "@momiji/core/api";
import type { StudyGradedResult } from "@momiji/core/study";
import { useEffect, useRef } from "react";
import { useTranslation } from "react-i18next";
import { Button, Divider, Icon } from "../../ui";

export interface StudyVerdictBandProps {
  modality: StudyModality;
  isKana: boolean;
  evaluation: StudyGradedResult | null;
  settledOutcome: StudyCardOutcome | null;
  overridden: boolean;
  retryMissed: boolean;
  submitting: boolean;
  summaryBadge?: string;
  onGradeFlip: (outcome: StudyCardOutcome) => void;
  onToggleOverride: () => void;
  onNextCard: () => void;
}

/**
 * Flush in-place Verdict / Flip Self-Grade bar rendered directly under the stationary hero cap.
 * Avoids a 4th beige escape strip: Correct cards host `Mark incorrect` inline left of `Next`.
 */
export function StudyVerdictBand({
  modality,
  isKana,
  evaluation,
  settledOutcome,
  overridden,
  retryMissed,
  submitting,
  summaryBadge,
  onGradeFlip,
  onToggleOverride,
  onNextCard,
}: StudyVerdictBandProps) {
  const { t } = useTranslation("study");
  const nextButtonRef = useRef<HTMLButtonElement | null>(null);
  const prevStateRef = useRef<{
    settledOutcome: StudyCardOutcome | null;
    overridden: boolean;
  } | null>(null);

  // Restore focus to Next card when override, add-synonym, or flip self-grade unmounts its trigger button.
  useEffect(() => {
    const prev = prevStateRef.current;
    prevStateRef.current = { settledOutcome, overridden };
    if (
      prev === null ||
      (prev.settledOutcome === settledOutcome && prev.overridden === overridden) ||
      settledOutcome === null
    ) {
      return;
    }
    const active = document.activeElement;
    if (!active || active === document.body || active === document.documentElement) {
      nextButtonRef.current?.focus();
    }
  }, [settledOutcome, overridden]);

  if (settledOutcome === null) {
    return (
      <div className="study-verdict-bar" data-verdict="flip">
        <div className="study-flip-grade-row">
          <Button
            variant="secondary"
            disabled={submitting}
            onClick={() => onGradeFlip("incorrect")}
          >
            {t("actions.missed_it")}
          </Button>
          <Button variant="primary" disabled={submitting} onClick={() => onGradeFlip("correct")}>
            {t("actions.got_it")}
          </Button>
        </div>
      </div>
    );
  }

  const isCorrect = settledOutcome === "correct";
  const typedText = evaluation?.normalizedEntries.join(" · ") ?? "";
  const hasDiffMismatch = Boolean(
    evaluation?.diff?.some((item) => item.status === "wrong" || item.status === "missing"),
  );
  const showDiffChips = Boolean(
    evaluation?.diff &&
      evaluation.diff.length > 0 &&
      (settledOutcome === "dont_know" || hasDiffMismatch),
  );

  let primaryLabel: string;
  let primaryShowsTyped = false;
  if (overridden) {
    primaryLabel = isCorrect ? t("verdict.overridden_correct") : t("verdict.overridden_incorrect");
  } else if (settledOutcome === "dont_know") {
    primaryLabel = t("verdict.dont_know");
  } else if (showDiffChips) {
    primaryLabel = t("verdict.incorrect");
  } else if (isCorrect && !evaluation?.closeMatch) {
    primaryLabel = t("verdict.correct");
  } else if (typedText) {
    primaryLabel = typedText;
    primaryShowsTyped = true;
  } else {
    primaryLabel = isCorrect ? t("verdict.correct") : t("verdict.incorrect");
  }

  const overrideLabel = overridden ? t("actions.undo_override") : t("actions.mark_incorrect");
  const showInlineCorrectEscape = isCorrect && modality === "typed" && settledOutcome !== null;

  return (
    <div
      className="study-verdict-bar"
      data-verdict={isCorrect ? "correct" : "wrong"}
      role="status"
      aria-live="polite"
    >
      <div className="study-verdict-line">
        <div className="study-verdict-summary">
          <span
            className="study-verdict-answer"
            data-script={isKana && primaryShowsTyped ? "kana" : undefined}
          >
            <Icon name={isCorrect ? "check" : "x-circle"} className="icon-sm" />
            <span>{primaryLabel}</span>
          </span>
          {isCorrect && !overridden && evaluation?.closeMatch && (
            <span className="study-verdict-badge">{t("verdict.close_match")}</span>
          )}
          {summaryBadge && <span className="study-verdict-badge">{summaryBadge}</span>}
        </div>

        <div className="study-verdict-actions">
          {showInlineCorrectEscape && (
            <Button
              variant="ghost"
              size="sm"
              className="study-verdict-ghost"
              disabled={submitting}
              onClick={onToggleOverride}
            >
              {overrideLabel}
            </Button>
          )}
          <Button
            ref={nextButtonRef}
            variant="primary"
            trailingIcon="arrow-right"
            disabled={submitting}
            aria-busy={submitting || undefined}
            onClick={onNextCard}
          >
            {t("actions.next_card")}
          </Button>
        </div>
      </div>

      {showDiffChips && evaluation?.diff && (
        <ul className="study-diff-list">
          {evaluation.diff.map((item, idx) => (
            <li
              key={`${item.status}-${item.text}-${String(idx)}`}
              className="study-diff-chip"
              data-diff={item.status}
              data-script={isKana ? "kana" : undefined}
            >
              <Icon
                name={item.status === "hit" ? "check" : item.status === "wrong" ? "close" : "minus"}
                className="icon-sm"
              />
              <span>{item.text}</span>
              <span className="visually-hidden">
                {item.status === "hit"
                  ? ` (${t("verdict.diff_hit")})`
                  : item.status === "wrong"
                    ? ` (${t("verdict.diff_wrong")})`
                    : ` (${t("verdict.diff_missing")})`}
              </span>
            </li>
          ))}
        </ul>
      )}

      {!isCorrect && retryMissed && (
        <p className="study-verdict-hint">{t("session.requeued_hint")}</p>
      )}
    </div>
  );
}

export interface StudyEscapeControlsProps {
  visible: boolean;
  overridden: boolean;
  synonymCandidate: string | null;
  synonymAdded: boolean;
  addingSynonym: boolean;
  submitting: boolean;
  onToggleOverride: () => void;
  onAddSynonym?: () => void;
}

/**
 * Wrong/missed escape controls rendered at the top of `.study-desk` on `--color-surface-elevated`
 * above a tapered `<Divider variant="inset" />`, eliminating the 4th beige stripe.
 */
export function StudyEscapeControls({
  visible,
  overridden,
  synonymCandidate,
  synonymAdded,
  addingSynonym,
  submitting,
  onToggleOverride,
  onAddSynonym,
}: StudyEscapeControlsProps) {
  const { t } = useTranslation("study");
  if (!visible) {
    return null;
  }

  return (
    <div className="study-escape-block">
      <div className="study-escape-row">
        <Button variant="secondary" disabled={submitting} onClick={onToggleOverride}>
          {overridden ? t("actions.undo_override") : t("actions.mark_correct")}
        </Button>

        {synonymCandidate && onAddSynonym && (
          <Button
            variant="suggest"
            leadingIcon={synonymAdded ? "check" : "plus"}
            disabled={synonymAdded || addingSynonym || submitting}
            aria-busy={addingSynonym || undefined}
            onClick={onAddSynonym}
          >
            {synonymAdded
              ? t("actions.synonym_added", { synonym: synonymCandidate })
              : t("actions.add_synonym", { text: synonymCandidate })}
          </Button>
        )}
      </div>
      <Divider variant="inset" />
    </div>
  );
}
