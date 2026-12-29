import { isEmptyRichDoc } from "./plaintext.js";
import {
  CODE_LANGUAGE_PATTERN,
  RICHTEXT_CALLOUT_TONES,
  RICHTEXT_LIMITS,
  RICHTEXT_MARK_SPECS,
  RICHTEXT_NODE_SPECS,
  RICHTEXT_TERM_HIGHLIGHT_KINDS,
  RICHTEXT_VERSION,
  type RichDoc,
  type RichDocCalloutTone,
  type RichDocMark,
  type RichDocMarkType,
  type RichDocNode,
  type RichDocNodeType,
  type RichDocTermHighlightKind,
} from "./types.js";

function isDisallowedUrlChar(ch: string): boolean {
  if (ch === "\\" || /\s/.test(ch)) {
    return true;
  }
  const cp = ch.codePointAt(0);
  if (cp === undefined) {
    return true;
  }
  if (cp <= 0x1f || (cp >= 0x7f && cp <= 0x9f)) {
    return true;
  }
  // Bidi mark / overrides / isolates
  if (cp === 0x061c || (cp >= 0x202a && cp <= 0x202e) || (cp >= 0x2066 && cp <= 0x2069)) {
    return true;
  }
  return false;
}

function isValidHttpAuthority(authority: string): boolean {
  if (authority.length === 0 || authority.includes("@")) {
    return false;
  }
  let host = authority;
  let port = "";

  if (authority.startsWith("[")) {
    const closeIdx = authority.indexOf("]");
    if (closeIdx <= 1) {
      return false;
    }
    host = authority.slice(1, closeIdx);
    const rest = authority.slice(closeIdx + 1);
    if (rest.length > 0) {
      if (!rest.startsWith(":")) {
        return false;
      }
      port = rest.slice(1);
    }
  } else {
    const colonIdx = authority.indexOf(":");
    if (colonIdx !== -1) {
      if (authority.indexOf(":", colonIdx + 1) !== -1) {
        return false;
      }
      host = authority.slice(0, colonIdx);
      port = authority.slice(colonIdx + 1);
    }
  }

  if (host.length === 0) {
    return false;
  }
  if (authority.startsWith("[")) {
    if (!/^[0-9A-Fa-f:.]+$/.test(host) || !host.includes(":")) {
      return false;
    }
  } else if (/["<>`{}|^%[\]]/.test(host)) {
    return false;
  }
  if (port.length > 0) {
    if (!/^\d+$/.test(port)) {
      return false;
    }
    const portNum = Number(port);
    if (portNum < 1 || portNum > 65535) {
      return false;
    }
  }
  return true;
}

/**
 * Validates a rich-text link URL against the closed Momiji allowlist:
 * - `http://` and `https://` with non-empty host (and no embedded userinfo)
 * - `mailto:` with non-empty target address
 * - single-slash relative paths `/...` (rejecting `//` protocol-relative and `/\`)
 * Rejects `javascript:`, `data:`, `vbscript:`, whitespace, controls, bidi
 * overrides, backslashes, malformed percent-escapes, and URLs longer than 2048 code points.
 */
export function isSafeRichTextUrl(href: string): boolean {
  if (typeof href !== "string" || href.length === 0) {
    return false;
  }
  const normalized = href.normalize("NFC");
  if (normalized.length === 0) {
    return false;
  }

  let runeCount = 0;
  for (const ch of normalized) {
    runeCount += 1;
    if (runeCount > RICHTEXT_LIMITS.maxUrlLen) {
      return false;
    }
    if (isDisallowedUrlChar(ch)) {
      return false;
    }
  }

  if (normalized.startsWith("/")) {
    if (normalized.startsWith("//")) {
      return false;
    }
    return !/%(?![0-9A-Fa-f]{2})/.test(normalized);
  }

  const lower = normalized.toLowerCase();
  if (lower.startsWith("http://") || lower.startsWith("https://")) {
    const prefixLen = lower.startsWith("https://") ? 8 : 7;
    const afterScheme = normalized.slice(prefixLen);
    if (afterScheme.length === 0) {
      return false;
    }
    const authorityEnd = afterScheme.search(/[/?#]/);
    const authority = authorityEnd === -1 ? afterScheme : afterScheme.slice(0, authorityEnd);
    if (authority.includes("@") || !isValidHttpAuthority(authority)) {
      return false;
    }
    return !/%(?![0-9A-Fa-f]{2})/.test(afterScheme);
  }

  if (lower.startsWith("mailto:")) {
    const rest = normalized.slice("mailto:".length);
    if (rest.length === 0 || rest.startsWith("/") || rest.startsWith("#")) {
      return false;
    }
    const endIdx = rest.search(/[?#]/);
    const target = endIdx === -1 ? rest : rest.slice(0, endIdx);
    return target.trim().length > 0;
  }

  return false;
}

function isKnownNodeType(type: unknown): type is RichDocNodeType {
  return typeof type === "string" && Object.hasOwn(RICHTEXT_NODE_SPECS, type);
}

function isKnownMarkType(type: unknown): type is RichDocMarkType {
  return typeof type === "string" && Object.hasOwn(RICHTEXT_MARK_SPECS, type);
}

export function isRichDocCalloutTone(value: unknown): value is RichDocCalloutTone {
  return typeof value === "string" && (RICHTEXT_CALLOUT_TONES as readonly string[]).includes(value);
}

export function isRichDocTermHighlightKind(value: unknown): value is RichDocTermHighlightKind {
  return (
    typeof value === "string" &&
    (RICHTEXT_TERM_HIGHLIGHT_KINDS as readonly string[]).includes(value)
  );
}

function isPositiveIntInRange(value: unknown, min: number, max: number): value is number {
  return typeof value === "number" && Number.isInteger(value) && value >= min && value <= max;
}

type AttrNormalizer = (
  attrs: Readonly<Record<string, unknown>>,
) => Record<string, unknown> | undefined;

type MarkAttrNormalizer = (
  attrs: Readonly<Record<string, unknown>> | undefined,
) => { readonly keep: true; readonly attrs?: Record<string, unknown> } | { readonly keep: false };

const MARK_ATTR_NORMALIZERS: Partial<Record<RichDocMarkType, MarkAttrNormalizer>> = {
  link: (attrs) => {
    const rawHref = attrs?.href;
    if (typeof rawHref !== "string") {
      return { keep: false };
    }
    const href = rawHref.normalize("NFC");
    if (!isSafeRichTextUrl(href)) {
      return { keep: false };
    }
    return { keep: true, attrs: { href } };
  },
  termHighlight: (attrs) => {
    const kind = attrs?.kind;
    if (!isRichDocTermHighlightKind(kind)) {
      return { keep: false };
    }
    return { keep: true, attrs: { kind } };
  },
};

function normalizeMarks(
  marks: readonly RichDocMark[] | undefined,
  disallowed?: readonly RichDocMarkType[],
): RichDocMark[] | undefined {
  if (!Array.isArray(marks) || marks.length === 0) {
    return undefined;
  }

  const disallowedSet = disallowed ? new Set(disallowed) : undefined;
  const byType = new Map<RichDocMarkType, RichDocMark>();
  for (const mark of marks) {
    if (!mark || typeof mark !== "object" || !isKnownMarkType(mark.type)) {
      continue;
    }
    const markType: RichDocMarkType = mark.type;
    if (disallowedSet?.has(markType) || byType.has(markType)) {
      continue;
    }
    const normalizer = MARK_ATTR_NORMALIZERS[markType];
    if (normalizer) {
      const normalized = normalizer(mark.attrs);
      if (!normalized.keep) {
        continue;
      }
      byType.set(
        markType,
        normalized.attrs ? { type: markType, attrs: normalized.attrs } : { type: markType },
      );
    } else {
      byType.set(markType, { type: markType });
    }
  }

  if (byType.size === 0) {
    return undefined;
  }
  return Array.from(byType.values()).sort(
    (a, b) => RICHTEXT_MARK_SPECS[a.type].order - RICHTEXT_MARK_SPECS[b.type].order,
  );
}

const normalizeTableCellAttrs: AttrNormalizer = (attrs) => {
  const out: Record<string, unknown> = {};
  if (isPositiveIntInRange(attrs.colspan, 2, RICHTEXT_LIMITS.maxColSpan)) {
    out.colspan = attrs.colspan;
  }
  if (isPositiveIntInRange(attrs.rowspan, 2, RICHTEXT_LIMITS.maxRowSpan)) {
    out.rowspan = attrs.rowspan;
  }
  return Object.keys(out).length > 0 ? out : undefined;
};

/**
 * Reports whether `text` contains ASCII/C1 control characters, Unicode bidi
 * override/isolate/mark characters, or BOM (`U+FEFF`).
 */
export function hasDisallowedRichTextControlChar(text: string): boolean {
  for (const ch of text) {
    const cp = ch.codePointAt(0);
    if (cp === undefined) {
      return true;
    }
    if (
      cp <= 0x1f ||
      (cp >= 0x7f && cp <= 0x9f) ||
      cp === 0x061c ||
      cp === 0xfeff ||
      (cp >= 0x202a && cp <= 0x202e) ||
      (cp >= 0x2066 && cp <= 0x2069)
    ) {
      return true;
    }
  }
  return false;
}

/**
 * Validates and normalizes a single-line RichDoc attribute value (`ruby.base`,
 * `ruby.rt`, `callout.title`) with a pre-NFC length guard to prevent CPU spikes
 * on oversized clipboard payloads.
 */
export function normalizeSingleLineRichTextAttr(
  raw: unknown,
  maxRunes: number,
  allowEmpty = false,
): string | null | false {
  if (typeof raw !== "string") {
    return false;
  }
  // Generous pre-NFC cap prevents huge combining-mark strings from stalling normalize().
  if (raw.length > maxRunes * 16) {
    return false;
  }
  if (hasDisallowedRichTextControlChar(raw)) {
    return false;
  }
  const normalized = raw.normalize("NFC").trim();
  if (normalized.length === 0) {
    return allowEmpty ? null : false;
  }
  let count = 0;
  for (const _ of normalized) {
    count += 1;
    if (count > maxRunes) {
      return false;
    }
  }
  return normalized;
}

const NODE_ATTR_NORMALIZERS: Partial<Record<RichDocNodeType, AttrNormalizer>> = {
  heading: (attrs) => {
    const level = attrs.level;
    if (level === 2 || level === 3 || level === 4) {
      return { level };
    }
    return undefined;
  },
  orderedList: (attrs) => {
    const start = attrs.start;
    if (isPositiveIntInRange(start, 2, RICHTEXT_LIMITS.maxOrderedListStart)) {
      return { start };
    }
    return undefined;
  },
  codeBlock: (attrs) => {
    const language = attrs.language;
    if (typeof language === "string" && CODE_LANGUAGE_PATTERN.test(language)) {
      return { language };
    }
    return undefined;
  },
  ruby: (attrs) => {
    const base = normalizeSingleLineRichTextAttr(attrs.base, RICHTEXT_LIMITS.maxRubyBaseRunes);
    const rt = normalizeSingleLineRichTextAttr(attrs.rt, RICHTEXT_LIMITS.maxRubyTextRunes);
    if (!base || !rt) {
      return undefined;
    }
    return { base, rt };
  },
  callout: (attrs) => {
    if (!isRichDocCalloutTone(attrs.tone)) {
      return undefined;
    }
    if (attrs.title === undefined || attrs.title === null) {
      return { tone: attrs.tone };
    }
    const title = normalizeSingleLineRichTextAttr(
      attrs.title,
      RICHTEXT_LIMITS.maxCalloutTitleRunes,
      true,
    );
    if (title === false) {
      return undefined;
    }
    return title ? { tone: attrs.tone, title } : { tone: attrs.tone };
  },
  tableHeader: normalizeTableCellAttrs,
  tableCell: normalizeTableCellAttrs,
};

function normalizeNodeAttrs(
  type: RichDocNodeType,
  attrs: Readonly<Record<string, unknown>> | undefined,
): Record<string, unknown> | undefined {
  if (!attrs || typeof attrs !== "object") {
    return undefined;
  }
  const normalizer = NODE_ATTR_NORMALIZERS[type];
  return normalizer ? normalizer(attrs) : undefined;
}

const CTX_IN_CODE_BLOCK = 1;
const CTX_IN_CALLOUT = 2;
const CTX_IN_TABLE_CELL = 4;

function normalizeNode(node: RichDocNode, ctxFlags: number): RichDocNode | null {
  if (!node || typeof node !== "object" || !isKnownNodeType(node.type)) {
    return null;
  }

  if (
    (ctxFlags & CTX_IN_CALLOUT) !== 0 &&
    (node.type === "callout" || node.type === "blockquote" || node.type === "table")
  ) {
    return null;
  }
  if ((ctxFlags & CTX_IN_TABLE_CELL) !== 0 && (node.type === "callout" || node.type === "table")) {
    return null;
  }

  const spec = RICHTEXT_NODE_SPECS[node.type];
  const inCodeBlock = (ctxFlags & CTX_IN_CODE_BLOCK) !== 0;

  if (node.type === "text") {
    if (typeof node.text !== "string" || node.text.length === 0) {
      return null;
    }
    const text = node.text.normalize("NFC");
    if (text.length === 0) {
      return null;
    }
    if (inCodeBlock || !spec.allowMarks) {
      return { type: "text", text };
    }
    const marks = normalizeMarks(node.marks, spec.disallowedMarks);
    return marks ? { type: "text", text, marks } : { type: "text", text };
  }

  if (spec.contentKind === "none") {
    const attrs = normalizeNodeAttrs(node.type, node.attrs);
    if (spec.allowedAttrs && spec.allowedAttrs.length > 0 && attrs === undefined) {
      return null;
    }
    const marks =
      spec.allowMarks && !inCodeBlock
        ? normalizeMarks(node.marks, spec.disallowedMarks)
        : undefined;
    return {
      type: node.type,
      ...(attrs ? { attrs } : {}),
      ...(marks ? { marks } : {}),
    };
  }

  let childFlags = ctxFlags;
  if (spec.allowMarksOnText === false) {
    childFlags |= CTX_IN_CODE_BLOCK;
  }
  if (node.type === "callout") {
    childFlags |= CTX_IN_CALLOUT;
  }
  if (node.type === "tableCell" || node.type === "tableHeader") {
    childFlags |= CTX_IN_TABLE_CELL;
  }

  const attrs = normalizeNodeAttrs(node.type, node.attrs);
  if (spec.requiresValidAttrs && attrs === undefined) {
    return null;
  }
  const allowedChildren = spec.allowedChildren ? new Set(spec.allowedChildren) : undefined;
  const content: RichDocNode[] = [];

  if (Array.isArray(node.content)) {
    for (const child of node.content) {
      const normalizedChild = normalizeNode(child, childFlags);
      if (!normalizedChild) {
        continue;
      }
      if (allowedChildren && !allowedChildren.has(normalizedChild.type)) {
        continue;
      }
      content.push(normalizedChild);
    }
  }

  if (spec.minChildren && content.length < spec.minChildren) {
    return null;
  }

  return {
    type: node.type,
    ...(attrs ? { attrs } : {}),
    ...(content.length > 0 ? { content } : {}),
  };
}

/**
 * Canonicalizes a RichDoc v1 AST:
 * - NFC-normalizes text and link hrefs
 * - sorts marks deterministically (`bold < italic < strike < code < link < termHighlight`)
 * - deduplicates mark types and strips marks inside `codeBlock`
 * - strips disallowed attrs and omits default `start=1`, `colspan=1`, `rowspan=1`, empty `language`
 * - drops unknown node/mark types, unsafe link marks, and empty text nodes
 * - returns `null` when the resulting document is empty with no meaningful leaf
 */
export function normalizeRichDoc(doc: RichDoc | null | undefined): RichDoc | null {
  if (
    !doc ||
    typeof doc !== "object" ||
    doc.version !== RICHTEXT_VERSION ||
    doc.type !== "doc" ||
    !Array.isArray(doc.content)
  ) {
    return null;
  }

  const content: RichDocNode[] = [];
  for (const node of doc.content) {
    const normalized = normalizeNode(node, 0);
    if (normalized) {
      content.push(normalized);
    }
  }

  const result: RichDoc = {
    version: RICHTEXT_VERSION,
    type: "doc",
    content,
  };

  return isEmptyRichDoc(result) ? null : result;
}

function canonicalizeValue(value: unknown): unknown {
  if (Array.isArray(value)) {
    return value.map(canonicalizeValue);
  }
  if (value && typeof value === "object") {
    const sorted: Record<string, unknown> = {};
    for (const key of Object.keys(value).sort()) {
      const entry = (value as Record<string, unknown>)[key];
      if (entry !== undefined) {
        sorted[key] = canonicalizeValue(entry);
      }
    }
    return sorted;
  }
  return value;
}

/**
 * Compares two RichDoc values after normalization using deterministic canonical
 * JSON serialization for accurate form dirty checks.
 */
export function areRichDocsEqual(
  a: RichDoc | null | undefined,
  b: RichDoc | null | undefined,
): boolean {
  const normA = normalizeRichDoc(a);
  const normB = normalizeRichDoc(b);
  if (normA === null && normB === null) {
    return true;
  }
  if (normA === null || normB === null) {
    return false;
  }
  return JSON.stringify(canonicalizeValue(normA)) === JSON.stringify(canonicalizeValue(normB));
}
