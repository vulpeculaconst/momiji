import { describe, expect, it } from "vitest";
import {
  colorSchemeMetaContent,
  computeNextSchemeOverride,
  parseColorScheme,
  resolveEffectiveScheme,
} from "./index.js";

describe("theme state logic", () => {
  it("parses only valid literal color schemes", () => {
    expect(parseColorScheme("light")).toBe("light");
    expect(parseColorScheme("dark")).toBe("dark");
    expect(parseColorScheme("system")).toBeNull();
    expect(parseColorScheme(null)).toBeNull();
  });

  it("toggles relative to effective scheme and reverts to system when matching", () => {
    // OS is light, no override -> toggle pins dark.
    expect(resolveEffectiveScheme(null, "light")).toBe("light");
    expect(computeNextSchemeOverride(null, "light")).toBe("dark");
    expect(colorSchemeMetaContent("dark")).toBe("dark");

    // If OS later shifts to dark while pinned dark, override stays pinned;
    // toggling from dark -> light differs from system dark, so pins light.
    expect(computeNextSchemeOverride("dark", "dark")).toBe("light");

    // If OS shifts back to light while pinned dark -> toggling targets light (matches system) -> clears override.
    expect(computeNextSchemeOverride("dark", "light")).toBeNull();
    expect(colorSchemeMetaContent(null)).toBe("light dark");
  });
});
