import {
  isRichDocCalloutTone,
  isRichDocTermHighlightKind,
  isSafeRichTextUrl,
  RICHTEXT_LIMITS,
} from "@momiji/core/richtext";
import { normalizeCalloutTitle } from "./callout";
import { normalizeRubyText } from "./ruby";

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

export function parseBoundedPositiveInt(
  raw: string | null,
  min: number,
  max: number,
): number | null {
  if (!raw || !/^\d+$/.test(raw.trim())) {
    return null;
  }
  const value = Number.parseInt(raw.trim(), 10);
  if (!Number.isInteger(value) || value < min || value > max) {
    return null;
  }
  return value;
}

const MAX_PASTE_HTML_LEN = 256 * 1024;
const MAX_PASTE_DEPTH = 32;
const MAX_PASTE_NODES = 5000;

/**
 * Strips untrusted markup and attributes from pasted HTML before ProseMirror parses it.
 * Removes `style`, `class`, `id`, `data-*`, `on*`, active/embedded elements, and unsafe URLs,
 * and enforces bounded HTML size, nesting depth, and node counts.
 */
export function transformPastedHTML(html: string): string {
  if (!html || html.length > MAX_PASTE_HTML_LEN) {
    return "";
  }
  const doc = new DOMParser().parseFromString(html, "text/html");
  const { body } = doc;
  let seenNodes = 0;

  const sanitizeNode = (node: globalThis.Node, depth: number) => {
    if (depth > MAX_PASTE_DEPTH) {
      while (node.firstChild) {
        node.firstChild.remove();
      }
      return;
    }
    const children = Array.from(node.childNodes);
    for (const child of children) {
      seenNodes += 1;
      if (seenNodes > MAX_PASTE_NODES) {
        child.remove();
        continue;
      }
      if (child.nodeType === 1) {
        const el = child as HTMLElement;
        const tag = el.tagName.toLowerCase();

        if (FORBIDDEN_PASTE_TAGS.has(tag)) {
          el.remove();
          continue;
        }

        sanitizeNode(el, depth + 1);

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
        } else if (tag === "ruby") {
          const base = normalizeRubyText(
            el.getAttribute("data-ruby-base"),
            RICHTEXT_LIMITS.maxRubyBaseRunes,
          );
          const rt = normalizeRubyText(
            el.getAttribute("data-ruby-rt"),
            RICHTEXT_LIMITS.maxRubyTextRunes,
          );
          if (base && rt) {
            keptAttrs.set("data-ruby-base", base);
            keptAttrs.set("data-ruby-rt", rt);
          }
        } else if (tag === "aside" || tag === "div") {
          const rawTone = el.getAttribute("data-callout-tone") ?? el.getAttribute("data-tone");
          if (isRichDocCalloutTone(rawTone)) {
            keptAttrs.set("data-callout-tone", rawTone);
            const title = normalizeCalloutTitle(el.getAttribute("data-callout-title"));
            if (title) {
              keptAttrs.set("data-callout-title", title);
            }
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

  sanitizeNode(body, 0);
  return body.innerHTML;
}
