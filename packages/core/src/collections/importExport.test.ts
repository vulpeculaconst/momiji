import { describe, expect, it } from "vitest";
import {
  buildDeckExportFilename,
  DECK_EXPORT_FORMAT_V1,
  MAX_DECK_IMPORT_BYTES,
  parseDeckImportJson,
  UNRESOLVED_ENTRY_POLICIES,
} from "./importExport.js";

describe("deck import/export constants", () => {
  it("exposes expected format, size limit, and unresolved policies", () => {
    expect(DECK_EXPORT_FORMAT_V1).toBe("momiji.deck.v1");
    expect(MAX_DECK_IMPORT_BYTES).toBe(5 * 1024 * 1024);
    expect(UNRESOLVED_ENTRY_POLICIES).toEqual(["skip", "fail"]);
  });
});

describe("buildDeckExportFilename", () => {
  it("sanitizes ASCII titles and collapses whitespace and dashes", () => {
    expect(buildDeckExportFilename("JLPT N5   Core -- Kanji")).toBe(
      "JLPT-N5-Core-Kanji.momiji-deck.json",
    );
  });

  it("preserves Japanese characters while replacing unsafe punctuation", () => {
    expect(buildDeckExportFilename("初級 漢字: 第1課 / 基礎")).toBe(
      "初級-漢字-第1課-基礎.momiji-deck.json",
    );
  });

  it("strips control and bidi formatting characters and unsafe path characters", () => {
    expect(buildDeckExportFilename('  <My> "Deck" | A?B*C\\D\u0000\u202E  ')).toBe(
      "My-Deck-A-B-C-D.momiji-deck.json",
    );
    expect(buildDeckExportFilename("Line 1\nLine 2\tTab")).toBe(
      "Line-1-Line-2-Tab.momiji-deck.json",
    );
  });

  it("falls back to 'deck' for empty, whitespace, dots-only, or punctuation-only titles", () => {
    expect(buildDeckExportFilename("")).toBe("deck.momiji-deck.json");
    expect(buildDeckExportFilename("   \t\n  ")).toBe("deck.momiji-deck.json");
    expect(buildDeckExportFilename('<>:"/\\|?*')).toBe("deck.momiji-deck.json");
    expect(buildDeckExportFilename("...---...")).toBe("deck.momiji-deck.json");
    expect(buildDeckExportFilename("\u202E\uFEFF\u0007")).toBe("deck.momiji-deck.json");
  });

  it("trims overly long titles to 80 code points without splitting multi-byte characters", () => {
    const longAscii = "a".repeat(120);
    expect(buildDeckExportFilename(longAscii)).toBe(`${"a".repeat(80)}.momiji-deck.json`);

    const longTrailingDash = `${"b".repeat(79)}-trailing`;
    expect(buildDeckExportFilename(longTrailingDash)).toBe(`${"b".repeat(79)}.momiji-deck.json`);

    const longEmoji = "🍁".repeat(90);
    expect(buildDeckExportFilename(longEmoji)).toBe(`${"🍁".repeat(80)}.momiji-deck.json`);
  });
});

describe("parseDeckImportJson", () => {
  it("parses a minimal valid momiji.deck.v1 payload", () => {
    const raw = JSON.stringify({
      format: DECK_EXPORT_FORMAT_V1,
      deck: {
        title: "  JLPT N5  ",
      },
    });

    const result = parseDeckImportJson(raw);
    expect(result.ok).toBe(true);
    if (!result.ok) {
      return;
    }

    expect(result.summary).toEqual({
      title: "JLPT N5",
      deckCount: 1,
      itemCount: 0,
    });
    expect(result.payload.format).toBe(DECK_EXPORT_FORMAT_V1);
    expect(result.payload.deck.title).toBe("  JLPT N5  ");
  });

  it("counts top-level items, attached items, and nested child decks recursively", () => {
    const raw = JSON.stringify({
      format: DECK_EXPORT_FORMAT_V1,
      exportedAt: "2026-12-30T00:00:00Z",
      deck: {
        title: "Course Root",
        items: [
          {
            entry: { kind: "kanji", character: "海" },
            attachedItems: [
              { role: "component", entry: { kind: "radical", slug: "water-left" } },
              {
                role: "vocab",
                entry: { kind: "vocab", displayForm: "海外", primaryReading: "かいがい" },
              },
            ],
          },
          { entry: { kind: "kanji", character: "山" } },
        ],
        children: [
          {
            title: "Lesson 1",
            items: [{ entry: { kind: "radical", slug: "water" } }],
            children: [
              {
                title: "Lesson 1A",
                items: [
                  {
                    entry: { kind: "kanji", character: "川" },
                    attachedItems: [
                      {
                        role: "vocab",
                        entry: { kind: "vocab", displayForm: "河川", primaryReading: "かせん" },
                      },
                    ],
                  },
                ],
              },
            ],
          },
          {
            title: "Lesson 2",
            items: [],
            children: [],
          },
        ],
      },
    });

    const result = parseDeckImportJson(raw);
    expect(result.ok).toBe(true);
    if (!result.ok) {
      return;
    }

    expect(result.summary).toEqual({
      title: "Course Root",
      deckCount: 4,
      itemCount: 7,
    });
  });

  it("bounds walking on deeply nested payloads without throwing", () => {
    type RawNode = {
      title: string;
      items?: Array<{ entry: { kind: string; character: string } }>;
      children?: RawNode[];
    };
    let node: RawNode = {
      title: "Leaf",
      items: [{ entry: { kind: "kanji", character: "木" } }],
    };
    for (let depth = 0; depth < 60; depth += 1) {
      node = {
        title: `Level ${depth}`,
        items: [{ entry: { kind: "kanji", character: "日" } }],
        children: [node],
      };
    }

    const result = parseDeckImportJson(
      JSON.stringify({ format: DECK_EXPORT_FORMAT_V1, deck: node }),
    );
    expect(result.ok).toBe(true);
    if (!result.ok) {
      return;
    }
    expect(result.summary.deckCount).toBe(33);
    expect(result.summary.itemCount).toBe(33);
  });

  it("returns too_large when UTF-8 byte length exceeds MAX_DECK_IMPORT_BYTES", () => {
    // 2,000,000 Japanese characters = 6,000,000 UTF-8 bytes (> 5 MiB) even though string.length < 5 MiB.
    const multiByteOversized = "漢".repeat(2_000_000);
    expect(multiByteOversized.length).toBeLessThan(MAX_DECK_IMPORT_BYTES);
    expect(parseDeckImportJson(multiByteOversized)).toEqual({
      ok: false,
      errorCode: "too_large",
    });

    const asciiOversized = "a".repeat(MAX_DECK_IMPORT_BYTES + 1);
    expect(parseDeckImportJson(asciiOversized)).toEqual({
      ok: false,
      errorCode: "too_large",
    });
  });

  it("returns invalid_json for malformed JSON or non-object top-level values", () => {
    expect(parseDeckImportJson("")).toEqual({ ok: false, errorCode: "invalid_json" });
    expect(parseDeckImportJson("{broken")).toEqual({ ok: false, errorCode: "invalid_json" });
    expect(parseDeckImportJson("null")).toEqual({ ok: false, errorCode: "invalid_json" });
    expect(parseDeckImportJson("[]")).toEqual({ ok: false, errorCode: "invalid_json" });
    expect(parseDeckImportJson('"hello"')).toEqual({ ok: false, errorCode: "invalid_json" });
    expect(parseDeckImportJson("123")).toEqual({ ok: false, errorCode: "invalid_json" });
  });

  it("returns invalid_format when format is missing or unsupported", () => {
    expect(parseDeckImportJson(JSON.stringify({ deck: { title: "Deck" } }))).toEqual({
      ok: false,
      errorCode: "invalid_format",
    });
    expect(
      parseDeckImportJson(JSON.stringify({ format: "momiji.deck.v2", deck: { title: "Deck" } })),
    ).toEqual({
      ok: false,
      errorCode: "invalid_format",
    });
  });

  it("returns missing_title when deck is absent, non-object, or has an empty/blank title", () => {
    expect(parseDeckImportJson(JSON.stringify({ format: DECK_EXPORT_FORMAT_V1 }))).toEqual({
      ok: false,
      errorCode: "missing_title",
    });
    expect(
      parseDeckImportJson(JSON.stringify({ format: DECK_EXPORT_FORMAT_V1, deck: null })),
    ).toEqual({
      ok: false,
      errorCode: "missing_title",
    });
    expect(
      parseDeckImportJson(JSON.stringify({ format: DECK_EXPORT_FORMAT_V1, deck: [] })),
    ).toEqual({
      ok: false,
      errorCode: "missing_title",
    });
    expect(
      parseDeckImportJson(
        JSON.stringify({ format: DECK_EXPORT_FORMAT_V1, deck: { title: "   " } }),
      ),
    ).toEqual({
      ok: false,
      errorCode: "missing_title",
    });
    expect(
      parseDeckImportJson(JSON.stringify({ format: DECK_EXPORT_FORMAT_V1, deck: { title: 42 } })),
    ).toEqual({
      ok: false,
      errorCode: "missing_title",
    });
  });
});
