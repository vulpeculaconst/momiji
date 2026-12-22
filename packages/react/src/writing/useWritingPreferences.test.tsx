import type { KeyValueStorage } from "@momiji/core/storage";
import { WRITING_PREFERENCES_STORAGE_KEY } from "@momiji/core/writing";
import { act, renderHook, waitFor } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { useWritingPreferences } from "./useWritingPreferences.js";

function createDeferredStorage(initialValue: string | null) {
  let resolveGet!: (value: string | null) => void;
  const store = new Map<string, string>();
  if (initialValue !== null) {
    store.set(WRITING_PREFERENCES_STORAGE_KEY, initialValue);
  }
  const storage: KeyValueStorage = {
    getItem: vi.fn(
      () =>
        new Promise<string | null>((resolve) => {
          resolveGet = resolve;
        }),
    ),
    setItem: vi.fn(async (key, value) => {
      store.set(key, value);
    }),
    removeItem: vi.fn(async (key) => {
      store.delete(key);
    }),
    clear: vi.fn(async () => {
      store.clear();
    }),
  };
  return {
    storage,
    store,
    resolveInitialGet: () => resolveGet(store.get(WRITING_PREFERENCES_STORAGE_KEY) ?? null),
  };
}

describe("useWritingPreferences", () => {
  it("hydrates from storage and persists updates", async () => {
    const { storage, store, resolveInitialGet } = createDeferredStorage(
      JSON.stringify({ snapAcceptedStrokes: false }),
    );

    const { result } = renderHook(() => useWritingPreferences({ storage }));
    expect(result.current.isLoaded).toBe(false);
    expect(result.current.preferences.snapAcceptedStrokes).toBe(true);

    await act(async () => {
      resolveInitialGet();
    });
    await waitFor(() => expect(result.current.isLoaded).toBe(true));
    expect(result.current.preferences.snapAcceptedStrokes).toBe(false);

    act(() => {
      result.current.setSnapAcceptedStrokes(true);
    });
    expect(result.current.preferences.snapAcceptedStrokes).toBe(true);
    expect(store.get(WRITING_PREFERENCES_STORAGE_KEY)).toBe(
      '{"snapAcceptedStrokes":true,"handedness":"right","focusCanvas":false}',
    );

    act(() => {
      result.current.setHandedness("left");
    });
    expect(result.current.preferences.handedness).toBe("left");
    expect(store.get(WRITING_PREFERENCES_STORAGE_KEY)).toBe(
      '{"snapAcceptedStrokes":true,"handedness":"left","focusCanvas":false}',
    );

    act(() => {
      result.current.setFocusCanvas(true);
    });
    expect(result.current.preferences.focusCanvas).toBe(true);
    expect(store.get(WRITING_PREFERENCES_STORAGE_KEY)).toBe(
      '{"snapAcceptedStrokes":true,"handedness":"left","focusCanvas":true}',
    );
  });

  it("does not overwrite a user toggle made before async hydration resolves", async () => {
    const { storage, resolveInitialGet } = createDeferredStorage(
      JSON.stringify({ snapAcceptedStrokes: true }),
    );

    const { result } = renderHook(() => useWritingPreferences({ storage }));

    act(() => {
      result.current.setSnapAcceptedStrokes(false);
    });
    expect(result.current.preferences.snapAcceptedStrokes).toBe(false);

    await act(async () => {
      resolveInitialGet();
    });
    await waitFor(() => expect(result.current.isLoaded).toBe(true));
    expect(result.current.preferences.snapAcceptedStrokes).toBe(false);
  });

  it("works in-memory when storage is null and swallows write failures", async () => {
    const { result } = renderHook(() => useWritingPreferences());
    expect(result.current.isLoaded).toBe(true);
    expect(result.current.preferences.snapAcceptedStrokes).toBe(true);

    act(() => {
      result.current.setSnapAcceptedStrokes(false);
    });
    expect(result.current.preferences.snapAcceptedStrokes).toBe(false);

    const failingStorage: KeyValueStorage = {
      getItem: vi.fn(async () => null),
      setItem: vi.fn(async () => {
        throw new Error("quota exceeded");
      }),
      removeItem: vi.fn(async () => {}),
      clear: vi.fn(async () => {}),
    };
    const failed = renderHook(() => useWritingPreferences({ storage: failingStorage }));
    await waitFor(() => expect(failed.result.current.isLoaded).toBe(true));

    act(() => {
      failed.result.current.setSnapAcceptedStrokes(false);
    });
    expect(failed.result.current.preferences.snapAcceptedStrokes).toBe(false);
  });
});
