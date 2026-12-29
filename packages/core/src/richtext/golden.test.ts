import { readdirSync, readFileSync } from "node:fs";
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

function maxNodeDepth(nodes: readonly RichDocNode[] | undefined, depth = 1): number {
  if (!nodes || nodes.length === 0) {
    return 0;
  }
  let best = depth;
  for (const node of nodes) {
    if (node.content && node.content.length > 0) {
      best = Math.max(best, maxNodeDepth(node.content, depth + 1));
    }
  }
  return best;
}

function countNodes(nodes: readonly RichDocNode[] | undefined): number {
  if (!nodes || nodes.length === 0) {
    return 0;
  }
  let total = 0;
  for (const node of nodes) {
    total += 1 + countNodes(node.content);
  }
  return total;
}

function hasDisallowedControlOrBidi(text: string): boolean {
  for (const ch of text) {
    const cp = ch.codePointAt(0);
    if (cp === undefined) {
      continue;
    }
    if (
      cp <= 0x1f ||
      (cp >= 0x7f && cp <= 0x9f) ||
      cp === 0x061c ||
      (cp >= 0x202a && cp <= 0x202e) ||
      (cp >= 0x2066 && cp <= 0x2069)
    ) {
      return true;
    }
  }
  return false;
}

const ALL_FIXTURES = readdirSync(TESTDATA_DIR)
  .filter((name) => name.endsWith(".json"))
  .sort();

const VALID_FIXTURES = ALL_FIXTURES.filter((name) => loadFixture(name).every((tc) => tc.valid));
const INVALID_SECURITY_FIXTURES = ALL_FIXTURES.filter((name) => name === "invalid_security.json");
const INVALID_LIMIT_FIXTURES = ALL_FIXTURES.filter((name) => name === "invalid_limits.json");

describe("richtext cross-language golden parity", () => {
  it("discovers all golden fixture files", () => {
    expect(ALL_FIXTURES.length).toBeGreaterThanOrEqual(6);
    expect(
      VALID_FIXTURES.length + INVALID_SECURITY_FIXTURES.length + INVALID_LIMIT_FIXTURES.length,
    ).toBe(ALL_FIXTURES.length);
  });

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
          // Client normalizer drops invalid headings/ruby/callouts and strips disallowed/invalid attrs; Go strictly rejects them.
          const normalized = normalizeRichDoc(doc);
          const inputBlock = doc.content[0];
          if (
            inputBlock?.type === "heading" ||
            inputBlock?.type === "callout" ||
            inputBlock?.content?.[0]?.type === "ruby"
          ) {
            expect(normalized).toBeNull();
          } else {
            const firstBlock = normalized?.content[0];
            if (firstBlock?.type === "table") {
              const cell = firstBlock.content?.[0]?.content?.[0];
              expect(cell?.attrs).toBeUndefined();
            } else {
              expect(firstBlock?.attrs).toBeUndefined();
            }
          }
          break;
        }
        case "richtext.invalid_structure": {
          // Client normalizer filters disallowed children (e.g. ruby in codeBlock); Go strictly rejects them.
          const normalized = normalizeRichDoc(doc);
          expect(normalized).toBeNull();
          break;
        }
        case "richtext.control_char_disallowed": {
          // Server-only strict rejection in Go's pkg/richtext validator;
          // confirm the fixture input actually contains a disallowed control/bidi code point.
          const plain = richDocToPlainText(doc);
          expect(hasDisallowedControlOrBidi(plain)).toBe(true);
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
      const doc = tc.input as RichDoc;

      switch (tc.errorCode) {
        case "richtext.too_long": {
          // Client enforces visible rune limits in editor UI; Go strictly rejects them.
          const normalized = normalizeRichDoc(doc);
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
          // Confirm the fixture input exceeds the shared depth ceiling.
          expect(maxNodeDepth(doc.content)).toBeGreaterThan(RICHTEXT_LIMITS.maxDepth);
          break;
        }
        case "richtext.too_many_nodes": {
          // Confirm the fixture input exceeds the shared node ceiling.
          expect(countNodes(doc.content)).toBeGreaterThan(RICHTEXT_LIMITS.maxNodes);
          break;
        }
        case "richtext.unsupported_version": {
          // Client normalizer rejects non-v1 documents instead of rewriting their version.
          expect(doc.version).not.toBe(1);
          expect(normalizeRichDoc(doc)).toBeNull();
          break;
        }
        default:
          throw new Error(`Unhandled limit errorCode: ${tc.errorCode}`);
      }
    });
  });
});
