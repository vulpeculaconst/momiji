import { isSafeRichTextUrl, RICHTEXT_VERSION, type RichDoc } from "@momiji/core/richtext";
import type { AnyExtension } from "@tiptap/core";
import Blockquote from "@tiptap/extension-blockquote";
import Bold from "@tiptap/extension-bold";
import Code from "@tiptap/extension-code";
import CodeBlock from "@tiptap/extension-code-block";
import Document from "@tiptap/extension-document";
import HardBreak from "@tiptap/extension-hard-break";
import Heading from "@tiptap/extension-heading";
import HorizontalRule from "@tiptap/extension-horizontal-rule";
import Italic from "@tiptap/extension-italic";
import { BulletList, ListItem } from "@tiptap/extension-list";
import Paragraph from "@tiptap/extension-paragraph";
import Strike from "@tiptap/extension-strike";
import { TableRow } from "@tiptap/extension-table";
import Text from "@tiptap/extension-text";
import { Placeholder, UndoRedo } from "@tiptap/extensions";
import { type CalloutLabels, MomijiCallout } from "./callout";
import {
  MomijiLink,
  MomijiOrderedList,
  MomijiTable,
  MomijiTableCell,
  MomijiTableHeader,
} from "./nodes";
import { MomijiRuby } from "./ruby";
import { MomijiTermHighlight } from "./termHighlight";

export { transformPastedHTML } from "./paste";

export const RICH_TEXT_EDITOR_OPTIONS = {
  injectCSS: false,
} as const;

/**
 * Checks whether ProseMirror is currently in an active IME composition session
 * (essential for Japanese kanji conversion where Enter/Escape commit or cancel candidates).
 */
export function isImeComposingProseMirror(
  view: { readonly composing?: boolean } | null | undefined,
  tr?: { getMeta: (key: string) => unknown } | null,
): boolean {
  if (tr?.getMeta("composition")) {
    return true;
  }
  return Boolean(view?.composing);
}

export interface CreateRichTextExtensionsOptions {
  placeholder?: string;
  calloutLabels?: CalloutLabels;
}

/**
 * Headless, CSP-safe TipTap v3 extension set matching Momiji's closed RichDoc v1 schema.
 * Omits colwidth/align/style/target/rel attrs so zero inline styles enter the DOM or AST.
 */
export function createRichTextExtensions(
  options: CreateRichTextExtensionsOptions = {},
): AnyExtension[] {
  const extensions: AnyExtension[] = [
    Document,
    Paragraph,
    Text,
    Bold,
    Italic,
    Strike,
    Code,
    Heading.configure({ levels: [2, 3, 4] }),
    BulletList,
    MomijiOrderedList,
    ListItem,
    Blockquote,
    CodeBlock.configure({ HTMLAttributes: { class: "rich-text-code-block" } }),
    HardBreak,
    HorizontalRule.configure({ HTMLAttributes: { class: "rich-text-divider" } }),
    MomijiLink.configure({
      openOnClick: false,
      autolink: true,
      linkOnPaste: true,
      HTMLAttributes: {},
      isAllowedUri: (url) => isSafeRichTextUrl(url),
      validate: (url) => isSafeRichTextUrl(url),
    }),
    MomijiTermHighlight,
    MomijiRuby,
    MomijiCallout.configure(options.calloutLabels ? { labels: options.calloutLabels } : undefined),
    MomijiTable.configure({
      resizable: false,
      View: null,
    }),
    TableRow,
    MomijiTableHeader,
    MomijiTableCell,
    UndoRedo,
  ];

  if (options.placeholder) {
    extensions.push(
      Placeholder.configure({
        placeholder: options.placeholder,
      }),
    );
  }

  return extensions;
}

/** Converts a nullable `RichDoc` into a TipTap JSON document payload. */
export function richDocToTipTapJSON(doc: RichDoc | null | undefined) {
  if (!doc || !Array.isArray(doc.content) || doc.content.length === 0) {
    return { type: "doc", content: [{ type: "paragraph" }] };
  }
  return {
    type: "doc",
    content: doc.content,
  };
}

/** Wraps raw TipTap JSON with the Momiji RichDoc version header for normalization. */
export function tipTapJSONToRichDocCandidate(json: unknown): RichDoc | null {
  if (!json || typeof json !== "object") {
    return null;
  }
  const record = json as { type?: unknown; content?: unknown };
  if (record.type !== "doc" || !Array.isArray(record.content)) {
    return null;
  }
  return {
    version: RICHTEXT_VERSION,
    type: "doc",
    content: record.content,
  };
}
