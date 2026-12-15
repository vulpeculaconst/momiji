import { cleanup, renderHook } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { useDocumentTitle } from "./useDocumentTitle";

describe("useDocumentTitle", () => {
  const originalTitle = document.title;

  afterEach(() => {
    cleanup();
    document.title = originalTitle;
  });

  it("sets document.title on mount and updates it when title changes", () => {
    const { rerender } = renderHook(({ title }) => useDocumentTitle(title), {
      initialProps: { title: "Momiji — Kanji" },
    });
    expect(document.title).toBe("Momiji — Kanji");

    rerender({ title: "Momiji — Radicals" });
    expect(document.title).toBe("Momiji — Radicals");
  });
});
