import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import type { LexiconScope } from "@momiji/core/lexicon";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { afterEach, describe, expect, it, vi } from "vitest";
import { appendSearchSnippet, SearchSyntaxHelp } from "./SearchSyntaxHelp";

async function renderHelp({
  scope,
  onInsertExample,
  locale = "en",
}: {
  scope: LexiconScope;
  onInsertExample?: (snippet: string) => void;
  locale?: "en" | "de";
}) {
  const i18n = await createI18nInstance({
    lng: locale,
    plugins: [initReactI18next],
  });

  return render(
    <I18nextProvider i18n={i18n}>
      <SearchSyntaxHelp scope={scope} onInsertExample={onInsertExample} />
    </I18nextProvider>,
  );
}

const SHARED_KEYS = ["mnemonic:", "tag:", "strokes:"] as const;
const KANJI_KEYS = [
  "on:",
  "kun:",
  "nanori:",
  "reading:",
  "meaning:",
  "etymology:",
  "jlpt:",
  "grade:",
  "type:",
] as const;
const RADICAL_KEYS = ["name:", "ja:", "slug:", "kangxi:", "pos:"] as const;

describe("SearchSyntaxHelp", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("shows Shared, Kanji, and Radicals sections with all authoritative filters in all scope", async () => {
    await renderHelp({ scope: "all", onInsertExample: vi.fn() });

    fireEvent.click(screen.getByRole("button", { name: "Search syntax and romaji help" }));

    expect(screen.getByRole("heading", { name: "Search Syntax & Romaji" })).toBeVisible();
    expect(screen.getByText(/Katakana searches On'yomi/i)).toBeVisible();
    expect(screen.getByText('"quoted phrase"')).toBeVisible();

    expect(screen.getByRole("heading", { name: "Shared" })).toBeVisible();
    expect(screen.getByRole("heading", { name: "Kanji" })).toBeVisible();
    expect(screen.getByRole("heading", { name: "Radicals" })).toBeVisible();

    for (const prefix of [...SHARED_KEYS, ...KANJI_KEYS, ...RADICAL_KEYS]) {
      expect(screen.getByRole("button", { name: `Insert ${prefix} filter` })).toBeVisible();
    }

    // Spot-check aliases and accepted value hints from internal/search/schema.go.
    expect(screen.getAllByText("r:").length).toBeGreaterThanOrEqual(2);
    expect(screen.getByText("m:")).toBeVisible();
    expect(screen.getByText("ety:")).toBeVisible();
    expect(screen.getByText("comp:")).toBeVisible();
    expect(screen.getByText("position:")).toBeVisible();

    for (const value of [
      "1–5",
      "n1–n5",
      "1–6",
      "8",
      "pictograph",
      "ideograph",
      "compound_ideograph",
      "phono_semantic",
      "derivative",
      "borrowing",
      "1–214",
      "hen",
      "tsukuri",
      "kanmuri",
      "ashi",
      "tare",
      "nyou",
      "kamae",
      "standalone",
    ]) {
      expect(screen.getByText(value)).toBeVisible();
    }
  });

  it("shows Kanji and Shared filters in kanji scope and omits Radical-only keys", async () => {
    await renderHelp({ scope: "kanji", onInsertExample: vi.fn() });

    fireEvent.click(screen.getByRole("button", { name: "Search syntax and romaji help" }));

    for (const prefix of [...KANJI_KEYS, ...SHARED_KEYS]) {
      expect(screen.getByRole("button", { name: `Insert ${prefix} filter` })).toBeVisible();
    }

    for (const prefix of ["kangxi:", "pos:", "ja:", "slug:", "name:"]) {
      expect(
        screen.queryByRole("button", { name: `Insert ${prefix} filter` }),
      ).not.toBeInTheDocument();
    }
  });

  it("shows Radical and Shared filters in radicals scope and omits Kanji-only keys", async () => {
    await renderHelp({ scope: "radicals", onInsertExample: vi.fn() });

    fireEvent.click(screen.getByRole("button", { name: "Search syntax and romaji help" }));

    for (const prefix of [...RADICAL_KEYS, ...SHARED_KEYS]) {
      expect(screen.getByRole("button", { name: `Insert ${prefix} filter` })).toBeVisible();
    }

    expect(screen.getByText("1–32")).toBeVisible();

    for (const prefix of [
      "on:",
      "kun:",
      "nanori:",
      "jlpt:",
      "grade:",
      "meaning:",
      "etymology:",
      "type:",
    ]) {
      expect(
        screen.queryByRole("button", { name: `Insert ${prefix} filter` }),
      ).not.toBeInTheDocument();
    }
  });

  it("inserts the clean filter prefix and closes the popover when a filter key is clicked", async () => {
    const onInsertExample = vi.fn();
    await renderHelp({ scope: "kanji", onInsertExample });

    const trigger = screen.getByRole("button", { name: "Search syntax and romaji help" });
    fireEvent.click(trigger);
    expect(trigger).toHaveAttribute("aria-expanded", "true");

    fireEvent.click(screen.getByRole("button", { name: "Insert on: filter" }));

    expect(onInsertExample).toHaveBeenCalledTimes(1);
    expect(onInsertExample).toHaveBeenCalledWith("on:");
    expect(trigger).toHaveAttribute("aria-expanded", "false");
    expect(
      screen.queryByRole("heading", { name: "Search Syntax & Romaji" }),
    ).not.toBeInTheDocument();
  });

  it("renders localized German filter reference cleanly", async () => {
    await renderHelp({ scope: "all", locale: "de", onInsertExample: vi.fn() });

    fireEvent.click(screen.getByRole("button", { name: "Hilfe zu Suchsyntax und Romaji" }));

    expect(screen.getByRole("heading", { name: "Suchsyntax & Romaji" })).toBeVisible();
    expect(screen.getByRole("heading", { name: "Gemeinsam" })).toBeVisible();
    expect(screen.getByRole("heading", { name: "Kanji" })).toBeVisible();
    expect(screen.getByRole("heading", { name: "Radikale" })).toBeVisible();
    expect(screen.getByRole("button", { name: "Filter pos: einfügen" })).toBeVisible();
  });
});

describe("appendSearchSnippet", () => {
  it("returns the trimmed snippet when the current query is empty or whitespace", () => {
    expect(appendSearchSnippet("", "on:")).toBe("on:");
    expect(appendSearchSnippet("   ", "jlpt:")).toBe("jlpt:");
    expect(appendSearchSnippet("", "  pos:  ")).toBe("pos:");
  });

  it("appends a snippet separated by a single space", () => {
    expect(appendSearchSnippet("water", "on:")).toBe("water on:");
    expect(appendSearchSnippet("  water   ", "strokes:")).toBe("water strokes:");
  });

  it("avoids duplicating an identical query or trailing token", () => {
    expect(appendSearchSnippet("on:", "on:")).toBe("on:");
    expect(appendSearchSnippet("water on:", "on:")).toBe("water on:");
    expect(appendSearchSnippet("water on:   ", "on:")).toBe("water on:");
  });

  it("appends another prefix when the previous token already has a value", () => {
    expect(appendSearchSnippet("on:ichi", "on:")).toBe("on:ichi on:");
    expect(appendSearchSnippet("water on:ichi", "jlpt:")).toBe("water on:ichi jlpt:");
  });

  it("returns the trimmed query unchanged when the snippet is empty", () => {
    expect(appendSearchSnippet("  water  ", "")).toBe("water");
    expect(appendSearchSnippet("  water  ", "   ")).toBe("water");
  });
});
