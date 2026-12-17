import { act, cleanup, renderHook } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { useDebouncedSearch } from "./useDebouncedSearch";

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
