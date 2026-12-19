import type { KeyValueStorage } from "../storage/adapter.js";

/** Storage key for persisted writing practice preferences. */
export const WRITING_PREFERENCES_STORAGE_KEY = "momiji:writing-prefs:v1";

/** User preferences governing writing practice rendering and feel. */
export interface WritingPreferences {
  /** Replace accepted freehand strokes with canonical KanjiVG SVG paths when `true`. */
  readonly snapAcceptedStrokes: boolean;
}

/** Secure, calm defaults for writing preferences. */
export const DEFAULT_WRITING_PREFERENCES: WritingPreferences = {
  snapAcceptedStrokes: true,
};

/** Parses a persisted JSON payload into validated {@link WritingPreferences}. */
export function parseWritingPreferences(raw: string | null | undefined): WritingPreferences {
  if (!raw) {
    return DEFAULT_WRITING_PREFERENCES;
  }
  let parsed: unknown;
  try {
    parsed = JSON.parse(raw);
  } catch {
    return DEFAULT_WRITING_PREFERENCES;
  }
  if (typeof parsed !== "object" || parsed === null || Array.isArray(parsed)) {
    return DEFAULT_WRITING_PREFERENCES;
  }
  const record = parsed as Record<string, unknown>;
  return {
    snapAcceptedStrokes:
      typeof record.snapAcceptedStrokes === "boolean"
        ? record.snapAcceptedStrokes
        : DEFAULT_WRITING_PREFERENCES.snapAcceptedStrokes,
  };
}

/** Serializes {@link WritingPreferences} to a JSON string for {@link KeyValueStorage}. */
export function serializeWritingPreferences(preferences: WritingPreferences): string {
  return JSON.stringify({
    snapAcceptedStrokes: preferences.snapAcceptedStrokes,
  });
}

/** Loads persisted writing preferences, falling back to defaults when missing or unreadable. */
export async function loadWritingPreferences(
  storage: KeyValueStorage,
): Promise<WritingPreferences> {
  try {
    const raw = await storage.getItem(WRITING_PREFERENCES_STORAGE_KEY);
    return parseWritingPreferences(raw);
  } catch {
    return DEFAULT_WRITING_PREFERENCES;
  }
}

/** Persists writing preferences via the supplied {@link KeyValueStorage} adapter. */
export async function saveWritingPreferences(
  storage: KeyValueStorage,
  preferences: WritingPreferences,
): Promise<void> {
  await storage.setItem(WRITING_PREFERENCES_STORAGE_KEY, serializeWritingPreferences(preferences));
}
