import { describe, expect, it } from "vitest";
import {
  detectShortcutPlatform,
  formatShortcutHint,
  isImeComposingEvent,
  matchesShortcutEvent,
  parseShortcutBinding,
} from "./index.js";

describe("detectShortcutPlatform", () => {
  it("detects Apple platforms from navigator.platform and userAgent strings", () => {
    expect(detectShortcutPlatform("MacIntel")).toBe("apple");
    expect(detectShortcutPlatform("macOS")).toBe("apple");
    expect(detectShortcutPlatform("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)")).toBe("apple");
    expect(detectShortcutPlatform("iPad")).toBe("apple");
    expect(detectShortcutPlatform("iPhone")).toBe("apple");
  });

  it("defaults to other for non-Apple or empty strings", () => {
    expect(detectShortcutPlatform("Linux x86_64")).toBe("other");
    expect(detectShortcutPlatform("Win32")).toBe("other");
    expect(detectShortcutPlatform("")).toBe("other");
    expect(detectShortcutPlatform(undefined)).toBe("other");
  });
});

describe("parseShortcutBinding", () => {
  it("parses modifiers, punctuation, named keys, and digits", () => {
    expect(parseShortcutBinding("Mod+K")).toEqual({
      key: "k",
      displayKey: "K",
      mod: true,
      ctrl: false,
      meta: false,
      alt: false,
      shift: false,
    });
    expect(parseShortcutBinding("Shift+?")).toEqual({
      key: "?",
      displayKey: "?",
      mod: false,
      ctrl: false,
      meta: false,
      alt: false,
      shift: true,
    });
    expect(parseShortcutBinding("/")).toEqual({
      key: "/",
      displayKey: "/",
      mod: false,
      ctrl: false,
      meta: false,
      alt: false,
      shift: false,
    });
    expect(parseShortcutBinding("Space")).toEqual({
      key: " ",
      displayKey: "Space",
      mod: false,
      ctrl: false,
      meta: false,
      alt: false,
      shift: false,
    });
    expect(parseShortcutBinding("Escape")).toEqual({
      key: "escape",
      displayKey: "Esc",
      mod: false,
      ctrl: false,
      meta: false,
      alt: false,
      shift: false,
    });
    expect(parseShortcutBinding("1")).toEqual({
      key: "1",
      displayKey: "1",
      mod: false,
      ctrl: false,
      meta: false,
      alt: false,
      shift: false,
    });
    expect(parseShortcutBinding("Mod++")).toEqual({
      key: "+",
      displayKey: "+",
      mod: true,
      ctrl: false,
      meta: false,
      alt: false,
      shift: false,
    });
  });

  it("rejects empty or malformed bindings", () => {
    expect(() => parseShortcutBinding("")).toThrow();
    expect(() => parseShortcutBinding("Mod+")).toThrow();
    expect(() => parseShortcutBinding("Shift")).toThrow();
    expect(() => parseShortcutBinding("Super+K")).toThrow();
  });
});

describe("isImeComposingEvent", () => {
  it("detects both isComposing and legacy keyCode 229", () => {
    expect(isImeComposingEvent({ key: "Process", isComposing: true })).toBe(true);
    expect(isImeComposingEvent({ key: "k", keyCode: 229 })).toBe(true);
    expect(isImeComposingEvent({ key: "k", isComposing: false, keyCode: 75 })).toBe(false);
  });
});

describe("matchesShortcutEvent", () => {
  it("maps Mod to metaKey on apple and ctrlKey on other with exact modifier matching", () => {
    expect(matchesShortcutEvent("Mod+K", { key: "k", metaKey: true }, "apple")).toBe(true);
    expect(matchesShortcutEvent("Mod+K", { key: "K", metaKey: true }, "apple")).toBe(true);
    expect(matchesShortcutEvent("Mod+K", { key: "k", ctrlKey: true }, "apple")).toBe(false);
    expect(matchesShortcutEvent("Mod+K", { key: "k", ctrlKey: true }, "other")).toBe(true);
    expect(matchesShortcutEvent("Mod+K", { key: "k", metaKey: true }, "other")).toBe(false);
    expect(
      matchesShortcutEvent("Mod+K", { key: "k", ctrlKey: true, shiftKey: true }, "other"),
    ).toBe(false);
  });

  it("matches single keys, Space, Escape, Shift+?, and digits", () => {
    expect(matchesShortcutEvent("/", { key: "/" }, "other")).toBe(true);
    expect(matchesShortcutEvent("Shift+?", { key: "?", shiftKey: true }, "other")).toBe(true);
    expect(matchesShortcutEvent("Space", { key: " " }, "other")).toBe(true);
    expect(matchesShortcutEvent("Escape", { key: "Escape" }, "apple")).toBe(true);
    expect(matchesShortcutEvent("1", { key: "1" }, "other")).toBe(true);
  });

  it("ignores defaultPrevented and IME composition events", () => {
    expect(
      matchesShortcutEvent("Mod+K", { key: "k", metaKey: true, defaultPrevented: true }, "apple"),
    ).toBe(false);
    expect(matchesShortcutEvent("/", { key: "/", isComposing: true }, "other")).toBe(false);
    expect(matchesShortcutEvent("1", { key: "1", keyCode: 229 }, "other")).toBe(false);
  });
});

describe("formatShortcutHint", () => {
  it("formats bindings idiomatically per platform", () => {
    expect(formatShortcutHint("Mod+K", "apple")).toBe("⌘K");
    expect(formatShortcutHint("Mod+K", "other")).toBe("Ctrl+K");
    expect(formatShortcutHint("Mod+Shift+K", "apple")).toBe("⇧⌘K");
    expect(formatShortcutHint("Mod+Shift+K", "other")).toBe("Ctrl+Shift+K");
    expect(formatShortcutHint("Escape", "apple")).toBe("Esc");
    expect(formatShortcutHint("Space", "other")).toBe("Space");
    expect(formatShortcutHint("/", "other")).toBe("/");
  });
});
