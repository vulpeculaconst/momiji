export {
  createGeometricStrokeEvaluator,
  GEOMETRIC_SCORER_PRESETS,
  type GeometricScorerOptions,
  type GeometricScorerPreset,
} from "./geometricEvaluator.js";
export {
  DEFAULT_WRITING_PREFERENCES,
  loadWritingPreferences,
  parseWritingPreferences,
  saveWritingPreferences,
  serializeWritingPreferences,
  WRITING_PREFERENCES_STORAGE_KEY,
  type WritingHandedness,
  type WritingPreferences,
} from "./preferences.js";
export {
  type AcceptedStroke,
  type CreateWritingSessionOptions,
  createWritingSessionState,
  type WritingSessionAction,
  type WritingSessionReducerOptions,
  type WritingSessionState,
  type WritingSessionStatus,
  writingSessionReducer,
} from "./session.js";
export {
  isFiniteStrokePoint,
  type ParseSvgPathOptions,
  type PrepareCanonicalStrokesOptions,
  parseSvgPathToPoints,
  polylineLength,
  prepareCanonicalStrokes,
  resamplePolyline,
} from "./svgPath.js";
export {
  type CanonicalStroke,
  KANJIVG_VIEWBOX,
  type StrokeEvaluation,
  type StrokeEvaluationContext,
  type StrokeEvaluationMetrics,
  type StrokeEvaluator,
  type StrokePoint,
  type StrokeRejectionReason,
  type WritingViewBox,
} from "./types.js";
