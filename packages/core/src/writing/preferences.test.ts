import { describe, expect, it, vi } from "vitest";
import type { KeyValueStorage } from "../storage/adapter.js";
import {
  DEFAULT_WRITING_PREFERENCES,
  loadWritingPreferences,
  parseWritingPreferences,
  saveWritingPreferences,
  serializeWritingPreferences,
  WRITING_PREFERENCES_STORAGE_KEY,
} from "./preferences.js";

function createMemoryStorage(initial?: Record<string, string>): KeyValueStorage {
  const map = new Map<string, string>(Object.entries(initial ?? {}));
  return {
    async getItem(key) {
      return map.get(key) ?? null;
    },
    async setItem(key, value) {
      map.set(key, value);
    },
    async removeItem(key) {
      map.delete(key);
    },
    async clear() {
      map.clear();
    },
  };
}

describe("writing preferences", () => {
  it("parses valid JSON and falls back cleanly on missing or malformed values", () => {
    expect(parseWritingPreferences(null)).toEqual(DEFAULT_WRITING_PREFERENCES);
    expect(parseWritingPreferences(undefined)).toEqual(DEFAULT_WRITING_PREFERENCES);
    expect(parseWritingPreferences("")).toEqual(DEFAULT_WRITING_PREFERENCES);
    expect(parseWritingPreferences("{bad json")).toEqual(DEFAULT_WRITING_PREFERENCES);
    expect(parseWritingPreferences("[]")).toEqual(DEFAULT_WRITING_PREFERENCES);
    expect(parseWritingPreferences('"string"')).toEqual(DEFAULT_WRITING_PREFERENCES);
    expect(parseWritingPreferences('{"snapAcceptedStrokes":"yes"}')).toEqual(
      DEFAULT_WRITING_PREFERENCES,
    );
    expect(parseWritingPreferences('{"snapAcceptedStrokes":false}')).toEqual({
      snapAcceptedStrokes: false,
      handedness: "right",
      focusCanvas: false,
    });
    expect(parseWritingPreferences('{"snapAcceptedStrokes":true}')).toEqual({
      snapAcceptedStrokes: true,
      handedness: "right",
      focusCanvas: false,
    });
    expect(
      parseWritingPreferences(
        '{"snapAcceptedStrokes":false,"handedness":"left","focusCanvas":true}',
      ),
    ).toEqual({
      snapAcceptedStrokes: false,
      handedness: "left",
      focusCanvas: true,
    });
    expect(
      parseWritingPreferences(
        '{"snapAcceptedStrokes":false,"handedness":"both","focusCanvas":"yes"}',
      ),
    ).toEqual({
      snapAcceptedStrokes: false,
      handedness: "right",
      focusCanvas: false,
    });
  });

  it("round-trips preferences through KeyValueStorage and handles read failures", async () => {
    const storage = createMemoryStorage();
    expect(await loadWritingPreferences(storage)).toEqual(DEFAULT_WRITING_PREFERENCES);

    const custom = { snapAcceptedStrokes: false, handedness: "left" as const, focusCanvas: true };
    await saveWritingPreferences(storage, custom);
    expect(await storage.getItem(WRITING_PREFERENCES_STORAGE_KEY)).toBe(
      serializeWritingPreferences(custom),
    );
    expect(await loadWritingPreferences(storage)).toEqual(custom);

    const failingStorage: KeyValueStorage = {
      getItem: vi.fn(async () => {
        throw new Error("storage unavailable");
      }),
      setItem: vi.fn(async () => {}),
      removeItem: vi.fn(async () => {}),
      clear: vi.fn(async () => {}),
    };
    expect(await loadWritingPreferences(failingStorage)).toEqual(DEFAULT_WRITING_PREFERENCES);
  });
});
