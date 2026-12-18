import { act, cleanup, renderHook } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { useDebouncedSearch } from "./useDebouncedSearch.js";

describe("useDebouncedSearch", () => {
  afterEach(() => {
    cleanup();
    vi.useRealTimers();
    vi.restoreAllMocks();
  });

  it("debounces non-empty input and commits empty or whitespace changes immediately", () => {
    const onCommit = vi.fn();
    const { result } = renderHook(() => useDebouncedSearch(undefined, onCommit, 180));

    vi.useFakeTimers();
    act(() => {
      result.current.handleChange("water");
    });
    expect(result.current.inputValue).toBe("water");
    expect(onCommit).not.toHaveBeenCalled();

    act(() => {
      vi.advanceTimersByTime(179);
    });
    expect(onCommit).not.toHaveBeenCalled();
    act(() => {
      vi.advanceTimersByTime(1);
    });
    expect(onCommit).toHaveBeenLastCalledWith("water");

    act(() => {
      result.current.handleChange("water2");
    });
    act(() => {
      result.current.handleChange("   ");
    });
    expect(result.current.inputValue).toBe("   ");
    expect(onCommit).toHaveBeenLastCalledWith(undefined);
    expect(onCommit).not.toHaveBeenCalledWith("water2");

    act(() => {
      vi.advanceTimersByTime(500);
    });
    expect(onCommit).not.toHaveBeenCalledWith("water2");
  });

  it("preserves raw trailing/leading spaces across internal urlQuery echoes while syncing external query changes", () => {
    const onCommit = vi.fn();
    const { result, rerender } = renderHook(
      ({ urlQuery }: { urlQuery: string | undefined }) =>
        useDebouncedSearch(urlQuery, onCommit, 180),
      { initialProps: { urlQuery: undefined as string | undefined } },
    );

    vi.useFakeTimers();
    act(() => {
      result.current.handleChange(" kanji ");
    });
    act(() => {
      vi.advanceTimersByTime(180);
    });
    expect(onCommit).toHaveBeenLastCalledWith("kanji");

    // Parent echoes the trimmed committed search back as urlQuery without rewriting raw input.
    rerender({ urlQuery: "kanji" });
    expect(result.current.inputValue).toBe(" kanji ");

    // Intentional external query changes still sync the input.
    rerender({ urlQuery: "water" });
    expect(result.current.inputValue).toBe("water");

    act(() => {
      result.current.handleChange(" water ");
    });
    act(() => {
      vi.advanceTimersByTime(180);
    });
    expect(onCommit).toHaveBeenLastCalledWith("water");
    rerender({ urlQuery: "water" });
    expect(result.current.inputValue).toBe(" water ");
  });

  it("does not commit during IME composition and commits immediately when composition ends empty", () => {
    const onCommit = vi.fn();
    const { result } = renderHook(() => useDebouncedSearch(undefined, onCommit, 180));

    vi.useFakeTimers();
    act(() => {
      result.current.handleCompositionStart();
      result.current.handleChange("ひび");
    });
    act(() => {
      vi.advanceTimersByTime(300);
    });
    expect(onCommit).not.toHaveBeenCalled();

    act(() => {
      result.current.handleCompositionEnd("響");
    });
    act(() => {
      vi.advanceTimersByTime(180);
    });
    expect(onCommit).toHaveBeenLastCalledWith("響");

    act(() => {
      result.current.handleCompositionEnd("");
    });
    expect(onCommit).toHaveBeenLastCalledWith(undefined);
  });
});
