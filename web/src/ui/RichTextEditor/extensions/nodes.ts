import { isSafeRichTextUrl, RICHTEXT_LIMITS } from "@momiji/core/richtext";
import Link from "@tiptap/extension-link";
import { OrderedList } from "@tiptap/extension-list";
import { Table, TableCell, TableHeader } from "@tiptap/extension-table";
import { parseBoundedPositiveInt } from "./paste";

export const MomijiOrderedList = OrderedList.extend({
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

export const MomijiLink = Link.extend({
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

export const MomijiTable = Table.extend({
  renderHTML() {
    return [
      "div",
      { class: "rich-text-table-wrap" },
      ["table", { class: "rich-text-table" }, ["tbody", 0]],
    ];
  },
});

const CELL_BLOCK_CONTENT =
  "(paragraph | heading | bulletList | orderedList | blockquote | codeBlock | horizontalRule)+";

export const MomijiTableHeader = TableHeader.extend({
  content: CELL_BLOCK_CONTENT,
  addAttributes() {
    return {
      colspan: { default: 1 },
      rowspan: { default: 1 },
    };
  },
});

export const MomijiTableCell = TableCell.extend({
  content: CELL_BLOCK_CONTENT,
  addAttributes() {
    return {
      colspan: { default: 1 },
      rowspan: { default: 1 },
    };
  },
});
