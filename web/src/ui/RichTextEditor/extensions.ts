import {
  isRichDocTermHighlightKind,
  isSafeRichTextUrl,
  RICHTEXT_LIMITS,
  RICHTEXT_VERSION,
  type RichDoc,
  type RichDocTermHighlightKind,
} from "@momiji/core/richtext";
import { type AnyExtension, Mark } from "@tiptap/core";
import Blockquote from "@tiptap/extension-blockquote";
import Bold from "@tiptap/extension-bold";
import Code from "@tiptap/extension-code";
import CodeBlock from "@tiptap/extension-code-block";
import Document from "@tiptap/extension-document";
import HardBreak from "@tiptap/extension-hard-break";
import Heading from "@tiptap/extension-heading";
import HorizontalRule from "@tiptap/extension-horizontal-rule";
import Italic from "@tiptap/extension-italic";
import Link from "@tiptap/extension-link";
import { BulletList, ListItem, OrderedList } from "@tiptap/extension-list";
import Paragraph from "@tiptap/extension-paragraph";
import Strike from "@tiptap/extension-strike";
import { Table, TableCell, TableHeader, TableRow } from "@tiptap/extension-table";
import Text from "@tiptap/extension-text";
import { Placeholder, UndoRedo } from "@tiptap/extensions";

export const RICH_TEXT_EDITOR_OPTIONS = {
  injectCSS: false,
} as const;

const FORBIDDEN_PASTE_TAGS = new Set([
  "script",
  "style",
  "iframe",
  "img",
  "svg",
  "object",
  "embed",
  "noscript",
  "template",
  "meta",
  "link",
  "base",
  "form",
  "input",
  "button",
  "textarea",
  "select",
  "video",
  "audio",
  "canvas",
  "math",
  "xmp",
  "noembed",
  "noframes",
  "plaintext",
  "title",
  "applet",
  "frame",
  "frameset",
]);

function parseBoundedPositiveInt(raw: string | null, min: number, max: number): number | null {
  if (!raw || !/^\d+$/.test(raw.trim())) {
    return null;
  }
  const value = Number.parseInt(raw.trim(), 10);
  if (!Number.isInteger(value) || value < min || value > max) {
    return null;
  }
  return value;
}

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

/**
 * Strips untrusted markup and attributes from pasted HTML before ProseMirror parses it.
 * Removes `style`, `class`, `id`, `data-*`, `on*`, active/embedded elements, and unsafe URLs.
 */
export function transformPastedHTML(html: string): string {
  if (!html) {
    return "";
  }
  const doc = new DOMParser().parseFromString(html, "text/html");
  const { body } = doc;

  const sanitizeNode = (node: globalThis.Node) => {
    const children = Array.from(node.childNodes);
    for (const child of children) {
      if (child.nodeType === 1) {
        const el = child as HTMLElement;
        const tag = el.tagName.toLowerCase();

        if (FORBIDDEN_PASTE_TAGS.has(tag)) {
          el.remove();
          continue;
        }

        sanitizeNode(el);

        const keptAttrs = new Map<string, string>();
        if (tag === "a") {
          const rawHref = el.getAttribute("href");
          if (rawHref) {
            const normalizedHref = rawHref.trim().normalize("NFC");
            if (isSafeRichTextUrl(normalizedHref)) {
              keptAttrs.set("href", normalizedHref);
            }
          }
        } else if (tag === "td" || tag === "th") {
          const colspan = parseBoundedPositiveInt(
            el.getAttribute("colspan"),
            2,
            RICHTEXT_LIMITS.maxColSpan,
          );
          if (colspan !== null) {
            keptAttrs.set("colspan", String(colspan));
          }
          const rowspan = parseBoundedPositiveInt(
            el.getAttribute("rowspan"),
            2,
            RICHTEXT_LIMITS.maxRowSpan,
          );
          if (rowspan !== null) {
            keptAttrs.set("rowspan", String(rowspan));
          }
        } else if (tag === "ol") {
          const start = parseBoundedPositiveInt(
            el.getAttribute("start"),
            2,
            RICHTEXT_LIMITS.maxOrderedListStart,
          );
          if (start !== null) {
            keptAttrs.set("start", String(start));
          }
        } else if (tag === "mark") {
          const kind = el.getAttribute("data-term-kind");
          if (isRichDocTermHighlightKind(kind)) {
            keptAttrs.set("data-term-kind", kind);
          }
        }

        for (const attr of Array.from(el.attributes)) {
          el.removeAttribute(attr.name);
        }
        for (const [name, value] of keptAttrs) {
          el.setAttribute(name, value);
        }

        if (tag === "a" && !el.hasAttribute("href")) {
          const fragment = doc.createDocumentFragment();
          while (el.firstChild) {
            fragment.appendChild(el.firstChild);
          }
          el.replaceWith(fragment);
        }
      } else if (child.nodeType === 8) {
        // Drop HTML comments
        child.remove();
      }
    }
  };

  sanitizeNode(body);
  return body.innerHTML;
}

const MomijiOrderedList = OrderedList.extend({
  addAttributes() {
    return {
      start: {
        default: 1,
        parseHTML: (element: HTMLElement) => {
          const parsed = parseBoundedPositiveInt(
            element.getAttribute("start"),
            1,
            RICHTEXT_LIMITS.maxOrderedListStart,
          );
          return parsed ?? 1;
        },
      },
    };
  },
});

const MomijiLink = Link.extend({
  addAttributes() {
    return {
      href: {
        default: null,
        parseHTML: (element: HTMLElement) => {
          const rawHref = element.getAttribute("href");
          if (!rawHref) {
            return null;
          }
          const normalized = rawHref.trim().normalize("NFC");
          return isSafeRichTextUrl(normalized) ? normalized : null;
        },
      },
    };
  },
  renderHTML({ HTMLAttributes }) {
    const rawHref = typeof HTMLAttributes.href === "string" ? HTMLAttributes.href : "";
    const href = rawHref.normalize("NFC");
    if (!isSafeRichTextUrl(href)) {
      return ["span", {}, 0];
    }
    const isExternal = /^https?:\/\//i.test(href);
    return isExternal
      ? ["a", { class: "rich-text-link", href, rel: "noopener noreferrer" }, 0]
      : ["a", { class: "rich-text-link", href }, 0];
  },
});

const MomijiTable = Table.extend({
  renderHTML() {
    return [
      "div",
      { class: "rich-text-table-wrap" },
      ["table", { class: "rich-text-table" }, ["tbody", 0]],
    ];
  },
});

const MomijiTableHeader = TableHeader.extend({
  addAttributes() {
    return {
      colspan: { default: 1 },
      rowspan: { default: 1 },
    };
  },
});

const MomijiTableCell = TableCell.extend({
  addAttributes() {
    return {
      colspan: { default: 1 },
      rowspan: { default: 1 },
    };
  },
});

declare module "@tiptap/core" {
  interface Commands<ReturnType> {
    termHighlight: {
      setTermHighlight: (kind: RichDocTermHighlightKind) => ReturnType;
      toggleTermHighlight: (kind: RichDocTermHighlightKind) => ReturnType;
      unsetTermHighlight: () => ReturnType;
    };
  }
}

const MomijiTermHighlight = Mark.create({
  name: "termHighlight",
  inclusive: false,

  addAttributes() {
    return {
      kind: {
        default: null,
        parseHTML: (element: HTMLElement) => {
          const kind = element.getAttribute("data-term-kind");
          return isRichDocTermHighlightKind(kind) ? kind : null;
        },
        renderHTML: (attributes) => {
          if (!isRichDocTermHighlightKind(attributes.kind)) {
            return {};
          }
          return { "data-term-kind": attributes.kind };
        },
      },
    };
  },

  parseHTML() {
    return [
      {
        tag: "mark[data-term-kind]",
        getAttrs: (el) =>
          el instanceof HTMLElement && isRichDocTermHighlightKind(el.getAttribute("data-term-kind"))
            ? {}
            : false,
      },
    ];
  },

  renderHTML({ HTMLAttributes }) {
    const kind = HTMLAttributes["data-term-kind"];
    if (!isRichDocTermHighlightKind(kind)) {
      return ["span", {}, 0];
    }
    return ["mark", { class: "rich-text-highlight", "data-term-kind": kind }, 0];
  },

  addCommands() {
    return {
      setTermHighlight:
        (kind: RichDocTermHighlightKind) =>
        ({ chain, state }) => {
          if (!isRichDocTermHighlightKind(kind)) {
            return false;
          }
          if (state.selection.empty) {
            return chain().extendMarkRange(this.name).setMark(this.name, { kind }).run();
          }
          return chain().setMark(this.name, { kind }).run();
        },
      toggleTermHighlight:
        (kind: RichDocTermHighlightKind) =>
        ({ commands, editor }) => {
          if (!isRichDocTermHighlightKind(kind)) {
            return false;
          }
          if (editor.isActive(this.name, { kind })) {
            return commands.unsetTermHighlight();
          }
          return commands.setTermHighlight(kind);
        },
      unsetTermHighlight:
        () =>
        ({ commands }) =>
          commands.unsetMark(this.name, { extendEmptyMarkRange: true }),
    };
  },
});

export interface CreateRichTextExtensionsOptions {
  placeholder?: string;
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
