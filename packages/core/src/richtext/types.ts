export const RICHTEXT_VERSION = 1 as const;

export const RICHTEXT_STRUCTURAL_LIMITS = {
  maxDepth: 16,
  maxNodes: 2000,
  maxUrlLen: 2048,
  maxColSpan: 10,
  maxRowSpan: 10,
  maxOrderedListStart: 9999,
  maxCodeLanguageLen: 32,
  maxRubyBaseRunes: 64,
  maxRubyTextRunes: 128,
  maxCalloutTitleRunes: 120,
} as const;

export interface RichTextFieldLimits {
  readonly maxRunes: number;
  readonly maxBytes: number;
}

export interface RichTextLimits extends RichTextFieldLimits {
  readonly maxDepth: number;
  readonly maxNodes: number;
  readonly maxUrlLen: number;
  readonly maxColSpan: number;
  readonly maxRowSpan: number;
  readonly maxOrderedListStart: number;
  readonly maxCodeLanguageLen: number;
  readonly maxRubyBaseRunes: number;
  readonly maxRubyTextRunes: number;
  readonly maxCalloutTitleRunes: number;
}

export const RICHTEXT_LIMITS = {
  description: { ...RICHTEXT_STRUCTURAL_LIMITS, maxRunes: 2000, maxBytes: 32768 },
  mnemonic: { ...RICHTEXT_STRUCTURAL_LIMITS, maxRunes: 4000, maxBytes: 65536 },
  note: { ...RICHTEXT_STRUCTURAL_LIMITS, maxRunes: 8000, maxBytes: 131072 },
  ...RICHTEXT_STRUCTURAL_LIMITS,
} as const;

export type RichDocBlockNodeType =
  | "paragraph"
  | "heading"
  | "bulletList"
  | "orderedList"
  | "listItem"
  | "blockquote"
  | "codeBlock"
  | "horizontalRule"
  | "table"
  | "callout";

export type RichDocTableStructuralNodeType = "tableRow" | "tableHeader" | "tableCell";

export type RichDocInlineNodeType = "text" | "hardBreak" | "ruby";

export type RichDocNodeType =
  RichDocBlockNodeType | RichDocTableStructuralNodeType | RichDocInlineNodeType;

export const RICHTEXT_CALLOUT_TONES = ["note", "tip", "warning"] as const;
export type RichDocCalloutTone = (typeof RICHTEXT_CALLOUT_TONES)[number];

export const RICHTEXT_TERM_HIGHLIGHT_KINDS = ["radical", "kanji", "vocab", "reading"] as const;
export type RichDocTermHighlightKind = (typeof RICHTEXT_TERM_HIGHLIGHT_KINDS)[number];

export type RichDocMarkType = "bold" | "italic" | "strike" | "code" | "link" | "termHighlight";

export const RICHTEXT_MARK_ORDER: readonly RichDocMarkType[] = [
  "bold",
  "italic",
  "strike",
  "code",
  "link",
  "termHighlight",
];

export const CODE_LANGUAGE_PATTERN = /^[a-z0-9_+-]{1,32}$/;

export const HEADING_LEVELS = [2, 3, 4] as const;
export type HeadingLevel = (typeof HEADING_LEVELS)[number];

export interface RichDocMark {
  readonly type: RichDocMarkType;
  readonly attrs?: Readonly<Record<string, unknown>>;
}

export interface RichDocNode {
  readonly type: RichDocNodeType;
  readonly attrs?: Readonly<Record<string, unknown>>;
  readonly content?: readonly RichDocNode[];
  readonly text?: string;
  readonly marks?: readonly RichDocMark[];
}

export interface RichDoc {
  readonly version: typeof RICHTEXT_VERSION;
  readonly type: "doc";
  readonly content: readonly RichDocNode[];
}

export type RichDocNodeCategory = "block" | "inline" | "tableStructural";

export type RichDocContentKind =
  "none" | "inline" | "block" | "listItem" | "tableRow" | "tableCell" | "textOnly";

/**
 * Modular node specification table entry. Future Slice 2 constructs (entryRef,
 * ruby, callout) plug in here without rewriting walkers.
 */
export interface RichDocNodeSpec {
  readonly type: RichDocNodeType;
  readonly category: RichDocNodeCategory;
  readonly contentKind: RichDocContentKind;
  readonly isMeaningfulLeaf?: boolean;
  readonly allowMarks?: boolean;
  readonly allowMarksOnText?: boolean;
  readonly disallowedMarks?: readonly RichDocMarkType[];
  readonly allowedChildren?: readonly RichDocNodeType[];
  readonly minChildren?: number;
  readonly requiresValidAttrs?: boolean;
  readonly allowedAttrs?: readonly string[];
}

export interface RichDocMarkSpec {
  readonly type: RichDocMarkType;
  readonly order: number;
  readonly allowedAttrs?: readonly string[];
}

const INLINE_CHILDREN: readonly RichDocNodeType[] = ["text", "hardBreak", "ruby"];
const BLOCK_CHILDREN: readonly RichDocNodeType[] = [
  "paragraph",
  "heading",
  "bulletList",
  "orderedList",
  "blockquote",
  "codeBlock",
  "horizontalRule",
  "table",
  "callout",
];
const CALLOUT_BLOCK_CHILDREN: readonly RichDocNodeType[] = [
  "paragraph",
  "heading",
  "bulletList",
  "orderedList",
  "codeBlock",
  "horizontalRule",
];
const CELL_BLOCK_CHILDREN: readonly RichDocNodeType[] = [
  "paragraph",
  "heading",
  "bulletList",
  "orderedList",
  "blockquote",
  "codeBlock",
  "horizontalRule",
];

export const RICHTEXT_NODE_SPECS: Readonly<Record<RichDocNodeType, RichDocNodeSpec>> = {
  paragraph: {
    type: "paragraph",
    category: "block",
    contentKind: "inline",
    allowedChildren: INLINE_CHILDREN,
    minChildren: 0,
    allowMarksOnText: true,
  },
  heading: {
    type: "heading",
    category: "block",
    contentKind: "inline",
    allowedChildren: INLINE_CHILDREN,
    minChildren: 0,
    allowMarksOnText: true,
    requiresValidAttrs: true,
    allowedAttrs: ["level"],
  },
  bulletList: {
    type: "bulletList",
    category: "block",
    contentKind: "listItem",
    allowedChildren: ["listItem"],
    minChildren: 1,
  },
  orderedList: {
    type: "orderedList",
    category: "block",
    contentKind: "listItem",
    allowedChildren: ["listItem"],
    minChildren: 1,
    allowedAttrs: ["start"],
  },
  listItem: {
    type: "listItem",
    category: "block",
    contentKind: "block",
    allowedChildren: BLOCK_CHILDREN,
    minChildren: 1,
  },
  blockquote: {
    type: "blockquote",
    category: "block",
    contentKind: "block",
    allowedChildren: BLOCK_CHILDREN,
    minChildren: 1,
  },
  codeBlock: {
    type: "codeBlock",
    category: "block",
    contentKind: "textOnly",
    allowedChildren: ["text"],
    minChildren: 0,
    allowMarksOnText: false,
    allowedAttrs: ["language"],
  },
  horizontalRule: {
    type: "horizontalRule",
    category: "block",
    contentKind: "none",
    isMeaningfulLeaf: true,
  },
  table: {
    type: "table",
    category: "block",
    contentKind: "tableRow",
    allowedChildren: ["tableRow"],
    minChildren: 1,
  },
  tableRow: {
    type: "tableRow",
    category: "tableStructural",
    contentKind: "tableCell",
    allowedChildren: ["tableHeader", "tableCell"],
    minChildren: 1,
  },
  tableHeader: {
    type: "tableHeader",
    category: "tableStructural",
    contentKind: "block",
    allowedChildren: CELL_BLOCK_CHILDREN,
    minChildren: 1,
    allowedAttrs: ["colspan", "rowspan"],
  },
  tableCell: {
    type: "tableCell",
    category: "tableStructural",
    contentKind: "block",
    allowedChildren: CELL_BLOCK_CHILDREN,
    minChildren: 1,
    allowedAttrs: ["colspan", "rowspan"],
  },
  text: {
    type: "text",
    category: "inline",
    contentKind: "none",
    allowMarks: true,
  },
  hardBreak: {
    type: "hardBreak",
    category: "inline",
    contentKind: "none",
  },
  ruby: {
    type: "ruby",
    category: "inline",
    contentKind: "none",
    isMeaningfulLeaf: true,
    allowMarks: true,
    disallowedMarks: ["code"],
    allowedAttrs: ["base", "rt"],
  },
  callout: {
    type: "callout",
    category: "block",
    contentKind: "block",
    allowedChildren: CALLOUT_BLOCK_CHILDREN,
    minChildren: 1,
    requiresValidAttrs: true,
    allowedAttrs: ["tone", "title"],
  },
};

export const RICHTEXT_MARK_SPECS: Readonly<Record<RichDocMarkType, RichDocMarkSpec>> = {
  bold: { type: "bold", order: 0 },
  italic: { type: "italic", order: 1 },
  strike: { type: "strike", order: 2 },
  code: { type: "code", order: 3 },
  link: { type: "link", order: 4, allowedAttrs: ["href"] },
  termHighlight: { type: "termHighlight", order: 5, allowedAttrs: ["kind"] },
};
