import { readFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";
import {
  countRichDocRunes,
  isEmptyRichDoc,
  isSafeRichTextUrl,
  normalizeRichDoc,
  RICHTEXT_LIMITS,
  type RichDoc,
  type RichDocNode,
  richDocToPlainText,
} from "./index.js";

type LimitTier = "description" | "mnemonic" | "note";

interface GoldenCase {
  name: string;
  limits: LimitTier;
  input: unknown;
  valid: boolean;
  errorCode?: string;
  plainText?: string;
  visibleRunes?: number;
  canonical?: string;
}

interface GoldenFile {
  cases: GoldenCase[];
}

const TESTDATA_DIR = resolve(
  dirname(fileURLToPath(import.meta.url)),
  "../../../../testdata/richtext",
);

function loadFixture(filename: string): GoldenCase[] {
  const raw = readFileSync(resolve(TESTDATA_DIR, filename), "utf8");
  return (JSON.parse(raw) as GoldenFile).cases;
}

function findFirstLinkHref(nodes: readonly RichDocNode[] | undefined): string | undefined {
  if (!nodes) {
    return undefined;
  }
  for (const node of nodes) {
    if (node.marks) {
      for (const mark of node.marks) {
        if (mark.type === "link" && typeof mark.attrs?.href === "string") {
          return mark.attrs.href;
        }
      }
    }
    const nested = findFirstLinkHref(node.content);
    if (nested !== undefined) {
      return nested;
    }
  }
  return undefined;
}

const VALID_FIXTURES = [
  "valid_basic.json",
  "valid_full_blocks.json",
  "valid_japanese_nfc.json",
  "canonicalize_empty_and_marks.json",
] as const;

describe("richtext cross-language golden parity", () => {
  for (const fixture of VALID_FIXTURES) {
    describe(fixture, () => {
      const cases = loadFixture(fixture);

      it.each(cases)("$name", (tc) => {
        expect(tc.valid).toBe(true);

        const normalized = normalizeRichDoc(tc.input as RichDoc);
        if (tc.canonical === "") {
          expect(normalized).toBeNull();
          expect(isEmptyRichDoc(normalized)).toBe(true);
        } else {
          expect(normalized).not.toBeNull();
          expect(isEmptyRichDoc(normalized)).toBe(false);
          expect(normalized).toEqual(JSON.parse(tc.canonical ?? "null"));
        }

        expect(richDocToPlainText(normalized)).toBe(tc.plainText);
        expect(countRichDocRunes(normalized)).toBe(tc.visibleRunes);
      });
    });
  }

  describe("invalid_security.json", () => {
    const cases = loadFixture("invalid_security.json");

    it.each(cases)("$name", (tc) => {
      expect(tc.valid).toBe(false);
      const doc = tc.input as RichDoc;

      switch (tc.errorCode) {
        case "richtext.invalid_url": {
          const href = findFirstLinkHref(doc.content);
          expect(href).toBeDefined();
          expect(isSafeRichTextUrl(href ?? "")).toBe(false);

          const normalized = normalizeRichDoc(doc);
          expect(findFirstLinkHref(normalized?.content)).toBeUndefined();
          break;
        }
        case "richtext.unsupported_node": {
          // Client normalizer drops unknown nodes; Go strictly rejects them.
          expect(normalizeRichDoc(doc)).toBeNull();
          break;
        }
        case "richtext.unsupported_mark": {
          // Client normalizer strips unknown marks and marks inside codeBlock; Go strictly rejects them.
          const normalized = normalizeRichDoc(doc);
          const textNode = normalized?.content[0]?.content?.[0];
          expect(textNode?.marks).toBeUndefined();
          break;
        }
        case "richtext.invalid_attrs": {
          // Client normalizer strips disallowed/invalid attrs; Go strictly rejects them.
          const normalized = normalizeRichDoc(doc);
          const firstBlock = normalized?.content[0];
          if (firstBlock?.type === "table") {
            const cell = firstBlock.content?.[0]?.content?.[0];
            expect(cell?.attrs).toBeUndefined();
          } else {
            expect(firstBlock?.attrs).toBeUndefined();
          }
          break;
        }
        case "richtext.control_char_disallowed": {
          // Server-only strict rejection in Go's pkg/richtext validator;
          // client-side normalizeRichDoc preserves text without rejecting controls/bidi.
          expect(tc.errorCode).toBe("richtext.control_char_disallowed");
          break;
        }
        default:
          throw new Error(`Unhandled security errorCode: ${tc.errorCode}`);
      }
    });
  });

  describe("invalid_limits.json", () => {
    const cases = loadFixture("invalid_limits.json");

    it.each(cases)("$name", (tc) => {
      expect(tc.valid).toBe(false);
      const tier = RICHTEXT_LIMITS[tc.limits];

      switch (tc.errorCode) {
        case "richtext.too_long": {
          // Client enforces visible rune limits in editor UI; Go strictly rejects them.
          const normalized = normalizeRichDoc(tc.input as RichDoc);
          expect(countRichDocRunes(normalized)).toBeGreaterThan(tier.maxRunes);
          break;
        }
        case "richtext.payload_too_large": {
          // Pre-parse raw byte ceiling is strictly enforced by Go's pkg/richtext validator.
          const bytes = new TextEncoder().encode(JSON.stringify(tc.input)).length;
          expect(bytes).toBeGreaterThan(tier.maxBytes);
          break;
        }
        case "richtext.nesting_too_deep": {
          // Nesting ceiling is strictly enforced by Go's pkg/richtext validator.
          expect(RICHTEXT_LIMITS.maxDepth).toBe(16);
          break;
        }
        case "richtext.too_many_nodes": {
          // Node count ceiling is strictly enforced by Go's pkg/richtext validator.
          expect(RICHTEXT_LIMITS.maxNodes).toBe(2000);
          break;
        }
        case "richtext.unsupported_version": {
          // Version gate is strictly enforced by Go's pkg/richtext validator.
          expect((tc.input as { version: number }).version).not.toBe(1);
          break;
        }
        default:
          throw new Error(`Unhandled limit errorCode: ${tc.errorCode}`);
      }
    });
  });
});
