import "./KanjiWriteSection.css";
import { isImeComposingEvent } from "@momiji/core/shortcuts";
import { resolveWritingGuideKnobs, type WritingPracticePreset } from "@momiji/core/study";
import { useStrokePractice, useWritingPreferences } from "@momiji/react/writing";
import { type KeyboardEvent, useEffect, useId, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { webWritingPrefsStorage } from "../../lib/writingPrefsStorage";
import {
  Button,
  Icon,
  Popover,
  SegmentedControl,
  type SegmentedControlOption,
  StrokeCanvas,
  Surface,
} from "../../ui";
import { StrokeOrderDiagram } from "./StrokeOrderDiagram";

export interface KanjiWriteSectionProps {
  character: string;
  strokePaths: readonly string[];
  /** Optional controlled override so parent study shells stay in sync without double storage reads. */
  snapAcceptedStrokes?: boolean;
  onSnapAcceptedStrokesChange?: (enabled: boolean) => void;
}

/**
 * Expandable Hybrid C + B writing practice section wrapping {@link StrokeOrderDiagram}.
 * Stays collapsed to a calm single `Write` button until opened, revealing a recessed
 * practice studio beside the highlight-only stroke-order grid on desktop and above it on mobile.
 */
export function KanjiWriteSection({
  character,
  strokePaths,
  snapAcceptedStrokes,
  onSnapAcceptedStrokesChange,
}: KanjiWriteSectionProps) {
  const { t } = useTranslation("lexicon");
  const wellId = useId();
  const toggleButtonRef = useRef<HTMLButtonElement | null>(null);
  const focusButtonRef = useRef<HTMLButtonElement | null>(null);
  const [trackedCharacter, setTrackedCharacter] = useState(character);
  const [isOpen, setIsOpen] = useState(false);
  const [isInfoOpen, setIsInfoOpen] = useState(false);
  const [isFocusCanvas, setIsFocusCanvas] = useState(false);
  const [preset, setPreset] = useState<WritingPracticePreset>("try");
  const [statusMessage, setStatusMessage] = useState("");

  if (trackedCharacter !== character) {
    setTrackedCharacter(character);
    setIsFocusCanvas(false);
  }

  const prevFocusCanvasRef = useRef(isOpen && isFocusCanvas);
  useEffect(() => {
    const activeFocus = isOpen && isFocusCanvas;
    const enteredFocus = !prevFocusCanvasRef.current && activeFocus;
    prevFocusCanvasRef.current = activeFocus;
    if (enteredFocus) {
      focusButtonRef.current?.focus();
    }
  }, [isFocusCanvas, isOpen]);

  useEffect(() => {
    if (!isOpen || !isFocusCanvas) {
      return;
    }
    const onWindowKeyDown = (event: globalThis.KeyboardEvent) => {
      if (
        event.key !== "Escape" ||
        event.defaultPrevented ||
        isInfoOpen ||
        isImeComposingEvent(event)
      ) {
        return;
      }
      event.preventDefault();
      event.stopPropagation();
      setIsFocusCanvas(false);
      focusButtonRef.current?.focus();
    };
    window.addEventListener("keydown", onWindowKeyDown);
    return () => {
      window.removeEventListener("keydown", onWindowKeyDown);
    };
  }, [isFocusCanvas, isInfoOpen, isOpen]);

  const cleanedPaths = useMemo(
    () => strokePaths.map((path) => path.trim()).filter((path) => path.length > 0),
    [strokePaths],
  );

  const internalPrefs = useWritingPreferences({
    storage: onSnapAcceptedStrokesChange ? null : webWritingPrefsStorage,
  });
  const resolvedSnapAcceptedStrokes =
    snapAcceptedStrokes ?? internalPrefs.preferences.snapAcceptedStrokes;
  const handleSnapAcceptedStrokesChange =
    onSnapAcceptedStrokesChange ?? internalPrefs.setSnapAcceptedStrokes;

  const practice = useStrokePractice({
    strokePaths: cleanedPaths,
    onStrokeEvaluated: (evaluation, strokeIndex) => {
      const total = cleanedPaths.length;
      if (evaluation.accepted) {
        const nextCount = strokeIndex + 1;
        if (nextCount < total) {
          setStatusMessage(t("kanji_detail.write_status_accepted", { step: nextCount, total }));
        }
        return;
      }
      setStatusMessage(t(`kanji_detail.write_status_rejected_${evaluation.reason}`));
    },
    onComplete: ({ totalStrokes }) => {
      setStatusMessage(t("kanji_detail.write_status_completed", { total: totalStrokes }));
    },
  });

  const acceptedStrokes = useMemo(
    () =>
      practice.acceptedStrokes.map((stroke) => ({
        key: `${String(stroke.strokeIndex)}:${stroke.svgPath}`,
        svgPath: stroke.svgPath,
        drawnPoints: stroke.drawnPoints,
      })),
    [practice.acceptedStrokes],
  );

  const guideKnobs = useMemo(
    () =>
      resolveWritingGuideKnobs(preset, {
        strokes: practice.canonicalStrokes,
        currentStrokeIndex: practice.currentStrokeIndex,
        activeHintStroke: practice.activeHintStroke,
        isCompleted: practice.isCompleted,
      }),
    [
      preset,
      practice.canonicalStrokes,
      practice.currentStrokeIndex,
      practice.activeHintStroke,
      practice.isCompleted,
    ],
  );

  const presetOptions = useMemo<readonly SegmentedControlOption<WritingPracticePreset>[]>(
    () => [
      {
        value: "try",
        label: t("kanji_detail.write_preset_try"),
        title: t("kanji_detail.write_preset_try_tip"),
      },
      {
        value: "guided",
        label: t("kanji_detail.write_preset_guided"),
        title: t("kanji_detail.write_preset_guided_tip"),
      },
      {
        value: "trace",
        label: t("kanji_detail.write_preset_trace"),
        title: t("kanji_detail.write_preset_trace_tip"),
      },
    ],
    [t],
  );

  if (cleanedPaths.length === 0) {
    return null;
  }

  const canPractice = practice.totalStrokes > 0;
  const effectiveStatus =
    statusMessage ||
    (practice.isCompleted
      ? t("kanji_detail.write_status_completed", { total: practice.totalStrokes })
      : t("kanji_detail.write_status_ready", {
          step: practice.currentStrokeIndex + 1,
          total: practice.totalStrokes,
        }));

  const handleToggle = () => {
    setIsOpen((prev) => {
      const next = !prev;
      if (next) {
        setStatusMessage("");
      } else {
        setIsInfoOpen(false);
        setIsFocusCanvas(false);
      }
      return next;
    });
  };

  const handleWellKeyDown = (event: KeyboardEvent<HTMLElement>) => {
    if (event.key !== "Escape" || event.defaultPrevented || isInfoOpen) {
      return;
    }
    event.preventDefault();
    event.stopPropagation();
    if (isFocusCanvas) {
      setIsFocusCanvas(false);
      focusButtonRef.current?.focus();
      return;
    }
    setIsOpen(false);
    toggleButtonRef.current?.focus();
  };

  const handleHint = () => {
    practice.requestHint();
    setStatusMessage(
      t("kanji_detail.write_status_hint", {
        step: practice.currentStrokeIndex + 1,
      }),
    );
  };

  const handleClear = () => {
    practice.clear();
    setStatusMessage(
      t("kanji_detail.write_status_ready", {
        step: 1,
        total: practice.totalStrokes,
      }),
    );
  };

  const headerAction = canPractice ? (
    <Button
      ref={toggleButtonRef}
      variant="secondary"
      size="sm"
      leadingIcon={isOpen ? "close" : "pencil"}
      aria-expanded={isOpen}
      aria-controls={wellId}
      onClick={handleToggle}
    >
      {isOpen ? t("kanji_detail.write_close") : t("kanji_detail.write_open")}
    </Button>
  ) : null;

  const panel = isOpen ? (
    <Surface
      id={wellId}
      variant="well"
      tone="recessed"
      padding="none"
      radius="squircle"
      className="kanji-write-well"
      data-focus-canvas={isFocusCanvas ? "true" : undefined}
      role={isFocusCanvas ? "dialog" : undefined}
      aria-modal={isFocusCanvas ? true : undefined}
      aria-label={isFocusCanvas ? t("kanji_detail.write_open") : undefined}
      onKeyDown={handleWellKeyDown}
    >
      <div className="kanji-write-studio">
        <div className="kanji-write-mode-row">
          <SegmentedControl
            ariaLabel={t("kanji_detail.write_preset_label")}
            size="sm"
            value={preset}
            onChange={setPreset}
            options={presetOptions}
            className="kanji-write-mode-strip"
          />
          <Popover placement="bottom" align="end" open={isInfoOpen} onOpenChange={setIsInfoOpen}>
            <Popover.Trigger
              className="btn btn-ghost kanji-write-info-trigger"
              aria-label={t("kanji_detail.write_preset_info_aria")}
            >
              <Icon name="help-circle" className="icon-sm" />
            </Popover.Trigger>
            <Popover.Content
              ariaLabel={t("kanji_detail.write_preset_info_title")}
              className="kanji-write-info-popover"
            >
              <dl className="kanji-write-info-list">
                <div>
                  <dt>{t("kanji_detail.write_preset_try")}</dt>
                  <dd>{t("kanji_detail.write_preset_try_tip")}</dd>
                </div>
                <div>
                  <dt>{t("kanji_detail.write_preset_guided")}</dt>
                  <dd>{t("kanji_detail.write_preset_guided_tip")}</dd>
                </div>
                <div>
                  <dt>{t("kanji_detail.write_preset_trace")}</dt>
                  <dd>{t("kanji_detail.write_preset_trace_tip")}</dd>
                </div>
              </dl>
            </Popover.Content>
          </Popover>
          <button
            ref={focusButtonRef}
            type="button"
            className="btn btn-ghost kanji-write-info-trigger"
            aria-pressed={isFocusCanvas}
            aria-label={
              isFocusCanvas
                ? t("kanji_detail.write_exit_focus")
                : t("kanji_detail.write_focus_canvas")
            }
            title={
              isFocusCanvas
                ? t("kanji_detail.write_exit_focus")
                : t("kanji_detail.write_focus_canvas")
            }
            onClick={() => setIsFocusCanvas((prev) => !prev)}
          >
            <Icon name={isFocusCanvas ? "minimize" : "maximize"} className="icon-sm" />
          </button>
        </div>

        <div className="kanji-write-canvas-wrap">
          <StrokeCanvas
            viewBox={practice.viewBox}
            guidePaths={guideKnobs.guidePaths}
            startDot={guideKnobs.startDot}
            acceptedStrokes={acceptedStrokes}
            snapAcceptedStrokes={resolvedSnapAcceptedStrokes}
            activePoints={practice.activePoints}
            rejectedPoints={practice.rejectedStroke?.points ?? null}
            rejectedAttemptId={practice.rejectedStroke?.attemptId}
            disabled={practice.isCompleted}
            aria-label={t("kanji_detail.write_canvas_aria", { character })}
            onBeginStroke={practice.beginStroke}
            onAppendPoint={practice.appendPoint}
            onEndStroke={practice.endStroke}
            onCancelStroke={practice.cancelStroke}
          />
          <span className="kanji-write-counter" aria-hidden="true">
            {practice.acceptedStrokes.length} / {practice.totalStrokes}
          </span>
          {practice.isCompleted && (
            <span className="kanji-write-complete-badge" aria-hidden="true">
              <Icon name="check" className="icon-sm" />
              <span>{t("kanji_detail.write_completed")}</span>
            </span>
          )}
        </div>

        <div className="btn-strip kanji-write-strip">
          <button
            type="button"
            title={t("kanji_detail.write_hint_tip")}
            disabled={guideKnobs.isHintRedundant}
            onClick={handleHint}
          >
            {t("kanji_detail.write_hint")}
          </button>
          <button
            type="button"
            disabled={!practice.canClear}
            data-tone={practice.isCompleted ? "primary" : undefined}
            onClick={handleClear}
          >
            {practice.isCompleted
              ? t("kanji_detail.write_practice_again")
              : t("kanji_detail.write_clear")}
          </button>
        </div>

        <label className="check-row kanji-write-snap-row">
          <input
            type="checkbox"
            checked={resolvedSnapAcceptedStrokes}
            onChange={(event) => handleSnapAcceptedStrokesChange(event.target.checked)}
          />
          <span>{t("kanji_detail.write_snap_strokes")}</span>
        </label>

        <p className="visually-hidden" aria-live="polite">
          {effectiveStatus}
        </p>
      </div>
    </Surface>
  ) : null;

  return (
    <StrokeOrderDiagram
      character={character}
      strokePaths={cleanedPaths}
      headerAction={headerAction}
      panel={panel}
      practiceStep={
        isOpen && canPractice
          ? {
              currentStrokeIndex: practice.currentStrokeIndex,
              completedCount: practice.acceptedStrokes.length,
            }
          : undefined
      }
    />
  );
}
