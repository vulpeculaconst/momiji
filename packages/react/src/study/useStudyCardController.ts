import type {
  RecordCardResultInput,
  StudyCardDTO,
  StudyCardOutcome,
  StudySessionSettingsDTO,
} from "@momiji/core/api";
import { finalizeKanaInput } from "@momiji/core/kana";
import {
  evaluateDontKnowPartial,
  evaluateReadingAnswer,
  evaluateStudyCard,
  getRequiredMeaningTargets,
  type MeaningCardDTO,
  normalizeMeaning,
  resolveKanaInputMode,
  type StudyEvaluationResult,
  type StudyGradedResult,
  type StudyGuardResult,
} from "@momiji/core/study";
import { useCallback, useMemo, useRef, useState } from "react";

export type StudyCardPhase = "front" | "revealed";

export type StudyCardEvalSettings = Pick<
  StudySessionSettingsDTO,
  "meaningStrictness" | "readingStrictness" | "okuriganaMode"
>;

export interface UseStudyCardControllerOptions {
  card: StudyCardDTO | null;
  settings: StudyCardEvalSettings;
  /** Optional clock override for deterministic duration tests. Defaults to `Date.now`. */
  now?: () => number;
}

export interface StudyCardController {
  readonly phase: StudyCardPhase;
  readonly singleValue: string;
  readonly slotValues: readonly string[];
  readonly chipEntries: readonly string[];
  readonly chipDraft: string;
  readonly guard: StudyGuardResult["guard"] | null;
  readonly evaluation: StudyGradedResult | null;
  readonly settledOutcome: StudyCardOutcome | null;
  readonly overridden: boolean;
  readonly synonymAdded: boolean;
  readonly addedSynonymText: string | null;
  readonly attemptKey: string;
  readonly startedAtMs: number;
  readonly setSingleValue: (value: string) => void;
  readonly setSlotValue: (index: number, value: string) => void;
  readonly setChipDraft: (value: string) => void;
  readonly addChipEntry: (rawOverride?: string) => boolean;
  readonly removeChipEntry: (index: number) => void;
  readonly submitTyped: () => StudyEvaluationResult | null;
  readonly submitDontKnow: () => void;
  readonly completeWriting: (
    outcome: Exclude<StudyCardOutcome, "dont_know">,
    evaluation?: StudyGradedResult,
  ) => void;
  readonly revealFlip: () => void;
  readonly gradeFlip: (outcome: StudyCardOutcome) => void;
  readonly toggleOverride: () => void;
  readonly markSynonymAdded: (text: string) => void;
  readonly buildCommitInput: () => RecordCardResultInput | null;
}

interface CardControllerState {
  readonly cardKey: string | null;
  readonly phase: StudyCardPhase;
  readonly singleValue: string;
  readonly slotValues: readonly string[];
  readonly chipEntries: readonly string[];
  readonly chipDraft: string;
  readonly guard: StudyGuardResult["guard"] | null;
  readonly evaluation: StudyGradedResult | null;
  readonly baseOutcome: StudyCardOutcome | null;
  readonly settledOutcome: StudyCardOutcome | null;
  readonly overridden: boolean;
  readonly synonymAdded: boolean;
  readonly addedSynonymText: string | null;
  readonly attemptKey: string;
  readonly startedAtMs: number;
}

interface CryptoHost {
  readonly crypto?: {
    randomUUID?: () => string;
  };
}

const OKURIGANA_DOT_VARIANT_RE = /[・．･]/g;
const MAX_DURATION_MS = 86_400_000;
let fallbackAttemptCounter = 0;

function createAttemptKey(card: StudyCardDTO | null): string {
  if (!card) {
    return "";
  }
  const cryptoObj = (globalThis as unknown as CryptoHost).crypto;
  if (cryptoObj && typeof cryptoObj.randomUUID === "function") {
    return cryptoObj.randomUUID();
  }
  fallbackAttemptCounter += 1;
  const entropy = Math.random().toString(36).slice(2, 10);
  return `${card.id}-${String(card.attemptCount)}-${Date.now().toString(36)}-${fallbackAttemptCounter.toString(36)}-${entropy}`.slice(
    0,
    64,
  );
}

function getCardKey(card: StudyCardDTO | null): string | null {
  return card ? `${card.id}:${String(card.attemptCount)}` : null;
}

function isMeaningCard(card: StudyCardDTO): card is MeaningCardDTO {
  return (
    card.cardType === "radical_naming" ||
    card.cardType === "kanji_meaning" ||
    card.cardType === "vocab_meaning"
  );
}

function getRequiredSlotCount(card: StudyCardDTO | null, settings: StudyCardEvalSettings): number {
  if (!card || card.cardType === "kanji_writing") {
    return 0;
  }
  if (isMeaningCard(card)) {
    return settings.meaningStrictness === "all_shown"
      ? getRequiredMeaningTargets(card.payload.meanings).length
      : 0;
  }
  return settings.readingStrictness === "count_shown" ? card.payload.readings.length : 0;
}

function resizeSlots(slots: readonly string[], targetLength: number): string[] {
  if (slots.length === targetLength) {
    return slots as string[];
  }
  const next = new Array<string>(targetLength).fill("");
  const copyCount = Math.min(slots.length, targetLength);
  for (let i = 0; i < copyCount; i++) {
    next[i] = slots[i] ?? "";
  }
  return next;
}

function isHardChipMode(card: StudyCardDTO, settings: StudyCardEvalSettings): boolean {
  if (card.cardType === "kanji_writing") {
    return false;
  }
  if (isMeaningCard(card)) {
    return settings.meaningStrictness === "all_hidden";
  }
  return settings.readingStrictness === "count_hidden";
}

function createInitialState(
  card: StudyCardDTO | null,
  cardKey: string | null,
  settings: StudyCardEvalSettings,
  clock: () => number,
): CardControllerState {
  const slotCount = getRequiredSlotCount(card, settings);
  return {
    cardKey,
    phase: "front",
    singleValue: "",
    slotValues: new Array<string>(slotCount).fill(""),
    chipEntries: [],
    chipDraft: "",
    guard: null,
    evaluation: null,
    baseOutcome: null,
    settledOutcome: null,
    overridden: false,
    synonymAdded: false,
    addedSynonymText: null,
    attemptKey: createAttemptKey(card),
    startedAtMs: card ? clock() : 0,
  };
}

function computeOverriddenOutcome(base: StudyCardOutcome, overridden: boolean): StudyCardOutcome {
  if (!overridden) {
    return base;
  }
  return base === "correct" ? "incorrect" : "correct";
}

function validateChipCandidate(
  card: StudyCardDTO,
  raw: string,
  existingEntries: readonly string[],
  settings: StudyCardEvalSettings,
): { ok: true; value: string } | { ok: false; guard: StudyGuardResult["guard"] } {
  if (card.cardType === "kanji_writing") {
    return { ok: false, guard: { code: "empty_input", index: 0 } };
  }
  const trimmed = raw.trim();
  const nextIndex = existingEntries.length;

  if (isMeaningCard(card)) {
    const normalized = normalizeMeaning(trimmed);
    if (!normalized) {
      return { ok: false, guard: { code: "empty_input", index: 0 } };
    }
    const isDuplicate = existingEntries.some((entry) => normalizeMeaning(entry) === normalized);
    if (isDuplicate) {
      return { ok: false, guard: { code: "duplicate_entry", index: nextIndex } };
    }
    return { ok: true, value: trimmed };
  }

  const isKunKanji = card.cardType === "kanji_reading" && card.payload.readingType === "kun";
  const prepped = trimmed.normalize("NFKC");
  const dotted = isKunKanji ? prepped.replace(OKURIGANA_DOT_VARIANT_RE, ".") : prepped;
  const normalized = finalizeKanaInput(dotted, {
    mode: resolveKanaInputMode(card),
    preserveDot: true,
  }).trim();

  if (!normalized) {
    return { ok: false, guard: { code: "empty_input", index: 0 } };
  }

  const check = evaluateReadingAnswer(
    card,
    [normalized],
    settings.readingStrictness,
    settings.okuriganaMode,
  );
  if (check.status === "guard") {
    return { ok: false, guard: { code: check.guard.code, index: nextIndex } };
  }

  if (existingEntries.includes(normalized)) {
    return { ok: false, guard: { code: "duplicate_entry", index: nextIndex } };
  }

  return { ok: true, value: normalized };
}

/**
 * DOM-free per-card study state machine keyed on `(card?.id, card?.attemptCount)`.
 * Handles typed single/multi-slot/chip answers, non-penalizing guards, Flip reveal & grading,
 * reversible escape-hatch overrides, synonym-added tracking, and stable idempotency keys.
 */
export function useStudyCardController({
  card,
  settings,
  now = Date.now,
}: UseStudyCardControllerOptions): StudyCardController {
  const nowRef = useRef(now);
  nowRef.current = now;

  const cardKey = getCardKey(card);
  const [state, setState] = useState<CardControllerState>(() =>
    createInitialState(card, cardKey, settings, nowRef.current),
  );

  // Reset synchronously on card or attemptCount change so consumers never observe a stale frame.
  let activeState = state;
  if (state.cardKey !== cardKey) {
    const next = createInitialState(card, cardKey, settings, nowRef.current);
    setState(next);
    activeState = next;
  }

  const requiredSlotCount = getRequiredSlotCount(card, settings);
  const slotValues = useMemo(
    () => resizeSlots(activeState.slotValues, requiredSlotCount),
    [activeState.slotValues, requiredSlotCount],
  );

  const setSingleValue = useCallback((value: string) => {
    setState((prev) => ({
      ...prev,
      singleValue: value,
      guard: prev.phase === "front" ? null : prev.guard,
    }));
  }, []);

  const setSlotValue = useCallback(
    (index: number, value: string) => {
      if (index < 0) {
        return;
      }
      setState((prev) => {
        const nextLen = Math.max(requiredSlotCount, prev.slotValues.length, index + 1);
        const nextSlots = resizeSlots(prev.slotValues, nextLen);
        nextSlots[index] = value;
        return {
          ...prev,
          slotValues: nextSlots,
          guard: prev.phase === "front" ? null : prev.guard,
        };
      });
    },
    [requiredSlotCount],
  );

  const setChipDraft = useCallback((value: string) => {
    setState((prev) => ({
      ...prev,
      chipDraft: value,
      guard: prev.phase === "front" ? null : prev.guard,
    }));
  }, []);

  const addChipEntry = useCallback(
    (rawOverride?: string): boolean => {
      if (!card || activeState.phase !== "front") {
        return false;
      }
      const raw = rawOverride ?? activeState.chipDraft;
      const candidate = validateChipCandidate(card, raw, activeState.chipEntries, settings);
      if (!candidate.ok) {
        setState((prev) => (prev.phase === "front" ? { ...prev, guard: candidate.guard } : prev));
        return false;
      }
      setState((prev) => {
        if (prev.phase !== "front") {
          return prev;
        }
        return {
          ...prev,
          chipEntries: [...prev.chipEntries, candidate.value],
          chipDraft: rawOverride === undefined ? "" : prev.chipDraft,
          guard: null,
        };
      });
      return true;
    },
    [activeState.chipDraft, activeState.chipEntries, activeState.phase, card, settings],
  );

  const removeChipEntry = useCallback((index: number) => {
    setState((prev) => {
      if (prev.phase !== "front" || index < 0 || index >= prev.chipEntries.length) {
        return prev;
      }
      return {
        ...prev,
        chipEntries: prev.chipEntries.filter((_, i) => i !== index),
        guard: null,
      };
    });
  }, []);

  const submitDontKnow = useCallback(() => {
    if (!card) {
      return;
    }
    setState((prev) => {
      if (prev.phase !== "front") {
        return prev;
      }
      const hardMode = isHardChipMode(card, settings);
      const trimmedDraft = prev.chipDraft.trim();
      const rawEntries: string[] = hardMode
        ? [...prev.chipEntries, ...(trimmedDraft ? [trimmedDraft] : [])]
        : requiredSlotCount > 0
          ? resizeSlots(prev.slotValues, requiredSlotCount)
          : [prev.singleValue];
      const partialEvaluation = evaluateDontKnowPartial(card, settings, rawEntries);
      return {
        ...prev,
        phase: "revealed",
        guard: null,
        evaluation: partialEvaluation,
        baseOutcome: "dont_know",
        settledOutcome: "dont_know",
        overridden: false,
      };
    });
  }, [card, requiredSlotCount, settings]);

  const submitTyped = useCallback((): StudyEvaluationResult | null => {
    if (!card || card.cardType === "kanji_writing" || activeState.phase !== "front") {
      return null;
    }

    const hardMode = isHardChipMode(card, settings);
    const trimmedDraft = activeState.chipDraft.trim();
    const rawEntries: string[] = hardMode
      ? [...activeState.chipEntries, ...(trimmedDraft ? [trimmedDraft] : [])]
      : requiredSlotCount > 0
        ? slotValues
        : [activeState.singleValue];

    const result = evaluateStudyCard(card, rawEntries, settings);
    if (result.status === "guard") {
      if (result.guard.code === "empty_input" && activeState.guard?.code === "empty_input") {
        submitDontKnow();
        return null;
      }
      setState((prev) => (prev.phase === "front" ? { ...prev, guard: result.guard } : prev));
      return result;
    }

    setState((prev) => {
      if (prev.phase !== "front") {
        return prev;
      }
      let committedDraft: string | null = null;
      if (hardMode && trimmedDraft) {
        if (isMeaningCard(card)) {
          committedDraft = normalizeMeaning(trimmedDraft) ? trimmedDraft : null;
        } else if (result.normalizedEntries.length > prev.chipEntries.length) {
          committedDraft = result.normalizedEntries[result.normalizedEntries.length - 1] ?? null;
        }
      }
      const nextChips =
        committedDraft !== null ? [...prev.chipEntries, committedDraft] : prev.chipEntries;
      return {
        ...prev,
        phase: "revealed",
        chipEntries: nextChips,
        chipDraft: hardMode && trimmedDraft ? "" : prev.chipDraft,
        guard: null,
        evaluation: result,
        baseOutcome: result.outcome,
        settledOutcome: result.outcome,
        overridden: false,
      };
    });
    return result;
  }, [
    activeState.chipDraft,
    activeState.chipEntries,
    activeState.guard?.code,
    activeState.phase,
    activeState.singleValue,
    card,
    requiredSlotCount,
    settings,
    slotValues,
    submitDontKnow,
  ]);

  const completeWriting = useCallback(
    (outcome: Exclude<StudyCardOutcome, "dont_know">, evaluation?: StudyGradedResult) => {
      if (card?.cardType !== "kanji_writing") {
        return;
      }
      setState((prev) => {
        if (prev.phase !== "front") {
          return prev;
        }
        return {
          ...prev,
          phase: "revealed",
          guard: null,
          evaluation: evaluation ?? {
            status: "graded",
            outcome,
            closeMatch: false,
            normalizedEntries: [],
          },
          baseOutcome: outcome,
          settledOutcome: outcome,
          overridden: false,
        };
      });
    },
    [card],
  );

  const revealFlip = useCallback(() => {
    if (!card) {
      return;
    }
    setState((prev) => {
      if (prev.phase !== "front") {
        return prev;
      }
      return {
        ...prev,
        phase: "revealed",
        guard: null,
        evaluation: null,
        baseOutcome: null,
        settledOutcome: null,
        overridden: false,
      };
    });
  }, [card]);

  const gradeFlip = useCallback(
    (outcome: StudyCardOutcome) => {
      if (!card) {
        return;
      }
      setState((prev) => {
        if (prev.phase !== "revealed") {
          return prev;
        }
        return {
          ...prev,
          baseOutcome: outcome,
          settledOutcome: outcome,
          overridden: false,
        };
      });
    },
    [card],
  );

  const toggleOverride = useCallback(() => {
    if (!card) {
      return;
    }
    setState((prev) => {
      if (prev.phase !== "revealed" || prev.baseOutcome === null) {
        return prev;
      }
      const nextOverridden = !prev.overridden;
      return {
        ...prev,
        overridden: nextOverridden,
        settledOutcome: computeOverriddenOutcome(prev.baseOutcome, nextOverridden),
      };
    });
  }, [card]);

  const markSynonymAdded = useCallback(
    (text: string) => {
      if (!card) {
        return;
      }
      const cleaned = text.trim();
      setState((prev) => ({
        ...prev,
        synonymAdded: true,
        addedSynonymText: cleaned || prev.addedSynonymText,
      }));
    },
    [card],
  );

  const buildCommitInput = useCallback((): RecordCardResultInput | null => {
    if (!card || activeState.settledOutcome === null) {
      return null;
    }
    return {
      outcome: activeState.settledOutcome,
      overridden: activeState.overridden,
      durationMs: Math.min(
        MAX_DURATION_MS,
        Math.max(0, Math.round(nowRef.current() - activeState.startedAtMs)),
      ),
      attemptKey: activeState.attemptKey,
    };
  }, [
    activeState.attemptKey,
    activeState.overridden,
    activeState.settledOutcome,
    activeState.startedAtMs,
    card,
  ]);

  return {
    phase: activeState.phase,
    singleValue: activeState.singleValue,
    slotValues,
    chipEntries: activeState.chipEntries,
    chipDraft: activeState.chipDraft,
    guard: activeState.guard,
    evaluation: activeState.evaluation,
    settledOutcome: activeState.settledOutcome,
    overridden: activeState.overridden,
    synonymAdded: activeState.synonymAdded,
    addedSynonymText: activeState.addedSynonymText,
    attemptKey: activeState.attemptKey,
    startedAtMs: activeState.startedAtMs,
    setSingleValue,
    setSlotValue,
    setChipDraft,
    addChipEntry,
    removeChipEntry,
    submitTyped,
    submitDontKnow,
    completeWriting,
    revealFlip,
    gradeFlip,
    toggleOverride,
    markSynonymAdded,
    buildCommitInput,
  };
}
