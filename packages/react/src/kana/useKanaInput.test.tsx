import { act, renderHook } from "@testing-library/react";
import { useState } from "react";
import { describe, expect, it, vi } from "vitest";
import { useKanaInput } from "./useKanaInput.js";

describe("useKanaInput", () => {
  it("converts romaji in uncontrolled mode and finalizes trailing n on blur", () => {
    const onValueChange = vi.fn();
    const { result } = renderHook(() => useKanaInput({ defaultValue: "", onValueChange }));

    let outcome: { value: string; caret: number | null; changed: boolean } | undefined;
    act(() => {
      outcome = result.current.handleTextChange("nihon", 5);
    });
    expect(outcome).toEqual({ value: "にほn", caret: 3, changed: true });
    expect(result.current.value).toBe("にほn");
    expect(onValueChange).toHaveBeenLastCalledWith("にほn");

    let finalized = "";
    act(() => {
      finalized = result.current.handleBlur();
    });
    expect(finalized).toBe("にほん");
    expect(result.current.value).toBe("にほん");
    expect(onValueChange).toHaveBeenLastCalledWith("にほん");
  });

  it("supports controlled mode with external state updates and resets", () => {
    const onValueChange = vi.fn();
    const { result } = renderHook(() => {
      const [val, setVal] = useState("");
      return {
        kana: useKanaInput({
          value: val,
          onValueChange: (next) => {
            onValueChange(next);
            setVal(next);
          },
          mode: "katakana",
        }),
        setVal,
      };
    });

    act(() => {
      result.current.kana.handleTextChange("shoku", 5);
    });
    expect(result.current.kana.value).toBe("ショク");

    act(() => {
      result.current.setVal("");
    });
    expect(result.current.kana.value).toBe("");

    onValueChange.mockClear();
    act(() => {
      result.current.kana.setValue("");
    });
    expect(onValueChange).not.toHaveBeenCalled();
  });

  it("passes raw text through during IME composition and converts on compositionEnd", () => {
    const { result } = renderHook(() => useKanaInput());

    act(() => {
      result.current.handleCompositionStart();
    });
    expect(result.current.isComposing).toBe(true);

    let during: { value: string; caret: number | null; changed: boolean } | undefined;
    act(() => {
      during = result.current.handleTextChange("ta", 2);
    });
    expect(during).toEqual({ value: "ta", caret: null, changed: true });
    expect(result.current.value).toBe("ta");

    let after: { value: string; caret: number | null; changed: boolean } | undefined;
    act(() => {
      after = result.current.handleCompositionEnd("ta", 2);
    });
    expect(result.current.isComposing).toBe(false);
    expect(after).toEqual({ value: "た", caret: 1, changed: true });
    expect(result.current.value).toBe("た");
  });

  it("does not convert pre-existing Latin text on cancelled IME composition", () => {
    const { result } = renderHook(() => useKanaInput({ defaultValue: "a" }));

    act(() => {
      result.current.handleCompositionStart();
    });
    let after: { value: string; caret: number | null; changed: boolean } | undefined;
    act(() => {
      after = result.current.handleCompositionEnd("a", 1);
    });
    expect(after).toEqual({ value: "a", caret: null, changed: false });
    expect(result.current.value).toBe("a");
    expect(result.current.isComposing).toBe(false);
  });

  it("recovers from blur during active IME composition without finalizing preedit", () => {
    const { result } = renderHook(() => useKanaInput());

    act(() => {
      result.current.handleCompositionStart();
      result.current.handleTextChange("nihon", 5);
    });
    expect(result.current.isComposing).toBe(true);
    expect(result.current.value).toBe("nihon");

    act(() => {
      result.current.handleBlur();
    });
    expect(result.current.isComposing).toBe(false);
    expect(result.current.value).toBe("nihon");

    act(() => {
      result.current.handleTextChange("ta", 2);
    });
    expect(result.current.value).toBe("た");
  });

  it("respects finalizeOnBlur=false and allows manual finalize()", () => {
    const { result } = renderHook(() => useKanaInput({ finalizeOnBlur: false }));

    act(() => {
      result.current.handleTextChange("NIHON", 5);
    });
    expect(result.current.value).toBe("ニホN");

    act(() => {
      result.current.handleBlur();
    });
    expect(result.current.value).toBe("ニホN");

    act(() => {
      result.current.finalize();
    });
    expect(result.current.value).toBe("ニホン");
  });

  it("applies updated mode without rewriting existing kana", () => {
    const { result, rerender } = renderHook(
      ({ mode }: { mode: "hiragana" | "katakana" }) => useKanaInput({ mode }),
      { initialProps: { mode: "hiragana" } },
    );

    act(() => {
      result.current.handleTextChange("ta.", 3);
    });
    expect(result.current.value).toBe("た.");

    rerender({ mode: "katakana" });
    act(() => {
      result.current.handleTextChange("た.be", 5);
    });
    expect(result.current.value).toBe("た.ベ");
  });
});
