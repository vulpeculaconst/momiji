import { act, renderHook } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { useMediaQuery } from "./useMediaQuery";

describe("useMediaQuery", () => {
  const originalMatchMedia = Object.getOwnPropertyDescriptor(window, "matchMedia");

  afterEach(() => {
    vi.restoreAllMocks();
    if (originalMatchMedia) {
      Object.defineProperty(window, "matchMedia", originalMatchMedia);
    } else {
      Reflect.deleteProperty(window, "matchMedia");
    }
  });

  it("returns false when window.matchMedia is unavailable", () => {
    Object.defineProperty(window, "matchMedia", {
      configurable: true,
      writable: true,
      value: undefined,
    });
    const { result } = renderHook(() => useMediaQuery("(min-width: 74rem)"));
    expect(result.current).toBe(false);
  });

  it("tracks initial match, change events, and query updates using addEventListener", () => {
    const listeners = new Map<string, Set<(event: MediaQueryListEvent) => void>>();
    const state = new Map<string, boolean>([
      ["(min-width: 74rem)", true],
      ["(max-width: 36rem)", false],
    ]);

    Object.defineProperty(window, "matchMedia", {
      configurable: true,
      writable: true,
      value: vi.fn((query: string) => {
        const queryListeners = listeners.get(query) ?? new Set<(e: MediaQueryListEvent) => void>();
        listeners.set(query, queryListeners);
        return {
          media: query,
          get matches() {
            return state.get(query) ?? false;
          },
          addEventListener: (_type: string, listener: (e: MediaQueryListEvent) => void) => {
            queryListeners.add(listener);
          },
          removeEventListener: (_type: string, listener: (e: MediaQueryListEvent) => void) => {
            queryListeners.delete(listener);
          },
        };
      }),
    });

    const { result, rerender, unmount } = renderHook(({ q }) => useMediaQuery(q), {
      initialProps: { q: "(min-width: 74rem)" },
    });
    expect(result.current).toBe(true);

    act(() => {
      state.set("(min-width: 74rem)", false);
      for (const listener of listeners.get("(min-width: 74rem)") ?? []) {
        listener({ matches: false } as MediaQueryListEvent);
      }
    });
    expect(result.current).toBe(false);

    act(() => {
      state.set("(max-width: 36rem)", true);
    });
    rerender({ q: "(max-width: 36rem)" });
    expect(result.current).toBe(true);

    unmount();
    expect(listeners.get("(max-width: 36rem)")?.size).toBe(0);
  });

  it("falls back to legacy addListener and removeListener", () => {
    const addListener = vi.fn();
    const removeListener = vi.fn();
    let capturedListener: ((event: MediaQueryListEvent) => void) | undefined;
    addListener.mockImplementation((listener: (event: MediaQueryListEvent) => void) => {
      capturedListener = listener;
    });

    Object.defineProperty(window, "matchMedia", {
      configurable: true,
      writable: true,
      value: vi.fn((query: string) => ({
        media: query,
        matches: false,
        addListener,
        removeListener,
      })),
    });

    const { result, unmount } = renderHook(() => useMediaQuery("(max-width: 36rem)"));
    expect(result.current).toBe(false);
    expect(addListener).toHaveBeenCalledTimes(1);

    act(() => {
      capturedListener?.({ matches: true } as MediaQueryListEvent);
    });
    expect(result.current).toBe(true);

    unmount();
    expect(removeListener).toHaveBeenCalledTimes(1);
  });
});
