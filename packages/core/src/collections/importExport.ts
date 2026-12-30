import type { DeckImportPayloadInput, UnresolvedEntryPolicy } from "../api/client.js";

export const DECK_EXPORT_FORMAT_V1 = "momiji.deck.v1" as const;

export const MAX_DECK_IMPORT_BYTES = 5 * 1024 * 1024;

export const UNRESOLVED_ENTRY_POLICIES: readonly UnresolvedEntryPolicy[] = [
  "skip",
  "fail",
] as const;

export const DECK_EXPORT_FILE_EXTENSION = ".momiji-deck.json" as const;

const MAX_EXPORT_FILENAME_STEM_LENGTH = 80;
const FALLBACK_EXPORT_FILENAME_STEM = "deck";
const MAX_SUMMARY_WALK_DEPTH = 32;
const MAX_SUMMARY_WALK_NODES = 10_000;

const FILESYSTEM_UNSAFE_CHARS = new Set(["<", ">", ":", '"', "/", "\\", "|", "?", "*"]);

export type DeckImportParseErrorCode =
  "too_large" | "invalid_json" | "invalid_format" | "missing_title";

export interface DeckImportSummary {
  title: string;
  deckCount: number;
  itemCount: number;
}

export type DeckImportParseResult =
  | { ok: true; payload: DeckImportPayloadInput; summary: DeckImportSummary }
  | { ok: false; errorCode: DeckImportParseErrorCode };

type Utf8EncoderCtor = new () => { encode: (input: string) => Uint8Array };

function utf8ByteLength(text: string): number {
  const Encoder = (globalThis as { TextEncoder?: Utf8EncoderCtor }).TextEncoder;
  if (typeof Encoder === "function") {
    return new Encoder().encode(text).byteLength;
  }
  let bytes = 0;
  for (const ch of text) {
    const cp = ch.codePointAt(0) ?? 0;
    if (cp <= 0x7f) {
      bytes += 1;
    } else if (cp <= 0x7ff) {
      bytes += 2;
    } else if (cp <= 0xffff) {
      bytes += 3;
    } else {
      bytes += 4;
    }
  }
  return bytes;
}

function isPlainObject(value: unknown): value is Record<string, unknown> {
  return value !== null && typeof value === "object" && !Array.isArray(value);
}

function isBidiOrFormatChar(cp: number): boolean {
  return (
    cp === 0x061c ||
    cp === 0x200e ||
    cp === 0x200f ||
    (cp >= 0x202a && cp <= 0x202e) ||
    (cp >= 0x2066 && cp <= 0x2069) ||
    cp === 0xfeff
  );
}

function isControlChar(cp: number): boolean {
  return cp <= 0x1f || (cp >= 0x7f && cp <= 0x9f);
}

/**
 * Builds a portable, filesystem-safe download filename for an exported deck title.
 * Strips control/bidi characters, replaces unsafe path characters, collapses runs of
 * whitespace and dashes, trims length to 80 code points, and appends `.momiji-deck.json`.
 */
export function buildDeckExportFilename(title: string): string {
  const parts: string[] = [];

  for (const ch of title) {
    const cp = ch.codePointAt(0);
    if (cp === undefined) {
      continue;
    }
    if (cp === 0x09 || cp === 0x0a || cp === 0x0d) {
      parts.push("-");
      continue;
    }
    if (isControlChar(cp) || isBidiOrFormatChar(cp)) {
      continue;
    }
    if (FILESYSTEM_UNSAFE_CHARS.has(ch)) {
      parts.push("-");
      continue;
    }
    parts.push(ch);
  }

  let stem = parts
    .join("")
    .replace(/[\s-]+/g, "-")
    .replace(/^[.-]+|[.-]+$/g, "");

  const codePoints = Array.from(stem);
  if (codePoints.length > MAX_EXPORT_FILENAME_STEM_LENGTH) {
    stem = codePoints
      .slice(0, MAX_EXPORT_FILENAME_STEM_LENGTH)
      .join("")
      .replace(/[.-]+$/g, "");
  }

  if (stem.length === 0) {
    stem = FALLBACK_EXPORT_FILENAME_STEM;
  }

  return `${stem}${DECK_EXPORT_FILE_EXTENSION}`;
}

/**
 * Performs lightweight, DOM-free client validation and summary extraction on raw
 * `momiji.deck.v1` JSON text before submitting to `POST /api/v1/collections/import`.
 */
export function parseDeckImportJson(rawText: string): DeckImportParseResult {
  if (rawText.length > MAX_DECK_IMPORT_BYTES || utf8ByteLength(rawText) > MAX_DECK_IMPORT_BYTES) {
    return { ok: false, errorCode: "too_large" };
  }

  let parsed: unknown;
  try {
    parsed = JSON.parse(rawText);
  } catch {
    return { ok: false, errorCode: "invalid_json" };
  }

  if (!isPlainObject(parsed)) {
    return { ok: false, errorCode: "invalid_json" };
  }

  if (parsed.format !== DECK_EXPORT_FORMAT_V1) {
    return { ok: false, errorCode: "invalid_format" };
  }

  const rootDeck = parsed.deck;
  if (!isPlainObject(rootDeck) || typeof rootDeck.title !== "string") {
    return { ok: false, errorCode: "missing_title" };
  }

  const trimmedTitle = rootDeck.title.trim();
  if (trimmedTitle.length === 0) {
    return { ok: false, errorCode: "missing_title" };
  }

  let deckCount = 0;
  let itemCount = 0;
  const stack: Array<{ node: Record<string, unknown>; depth: number }> = [
    { node: rootDeck, depth: 0 },
  ];

  while (stack.length > 0 && deckCount < MAX_SUMMARY_WALK_NODES) {
    const current = stack.pop();
    if (!current) {
      break;
    }
    deckCount += 1;

    if (Array.isArray(current.node.items)) {
      for (const item of current.node.items) {
        if (!isPlainObject(item)) {
          continue;
        }
        itemCount += 1;
        if (Array.isArray(item.attachedItems)) {
          for (const attached of item.attachedItems) {
            if (isPlainObject(attached)) {
              itemCount += 1;
            }
          }
        }
      }
    }

    if (current.depth < MAX_SUMMARY_WALK_DEPTH && Array.isArray(current.node.children)) {
      for (let i = current.node.children.length - 1; i >= 0; i -= 1) {
        const child = current.node.children[i];
        if (isPlainObject(child)) {
          stack.push({ node: child, depth: current.depth + 1 });
        }
      }
    }
  }

  return {
    ok: true,
    payload: parsed as unknown as DeckImportPayloadInput,
    summary: {
      title: trimmedTitle,
      deckCount,
      itemCount,
    },
  };
}
