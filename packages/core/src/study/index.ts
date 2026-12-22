export {
  evaluateDontKnowPartial,
  evaluateMeaningAnswer,
  evaluateReadingAnswer,
  evaluateStudyCard,
  evaluateWritingCompletion,
  formatAccuracyPercent,
  formatStudyProgress,
  getRequiredMeaningTargets,
  levenshteinDistance,
  type MeaningCardDTO,
  type MeaningTarget,
  normalizeMeaning,
  type ReadingCardDTO,
  resolveKanaInputMode,
  type StudyDiffItem,
  type StudyEvaluationResult,
  type StudyGradedResult,
  type StudyGuardCode,
  type StudyGuardResult,
  type WritingCompletionEvaluationInput,
} from "./evaluator.js";
export { studyKeys } from "./queryKeys.js";
export {
  applyUserOverlayToStudyCard,
  applyUserOverlayToStudySession,
  type StudyCardUserOverlaySnapshot,
} from "./userOverlayPatch.js";
export {
  resolveWritingGuideKnobs,
  WRITING_PRACTICE_PRESETS,
  type WritingGuideKnobs,
  type WritingGuidePath,
  type WritingGuidePresetInput,
  type WritingPracticePreset,
} from "./writingPresets.js";
