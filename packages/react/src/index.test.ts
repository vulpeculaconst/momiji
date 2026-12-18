import { renderHook } from "@testing-library/react";
import { useState } from "react";
import { describe, expect, it } from "vitest";
import { MOMIJI_REACT_PACKAGE } from "./index.js";

describe("@momiji/react scaffold", () => {
  it("exports package identifier without DOM dependencies", () => {
    expect(MOMIJI_REACT_PACKAGE).toBe("@momiji/react");
  });

  it("supports rendering React hooks in jsdom tests", () => {
    const { result } = renderHook(() => useState(MOMIJI_REACT_PACKAGE));
    expect(result.current[0]).toBe("@momiji/react");
  });
});
