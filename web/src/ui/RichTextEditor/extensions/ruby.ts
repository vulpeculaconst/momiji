import { RICHTEXT_LIMITS } from "@momiji/core/richtext";
import { Node } from "@tiptap/core";
import { NodeSelection } from "@tiptap/pm/state";

export interface RubyAttrs {
  base: string;
  rt: string;
}

declare module "@tiptap/core" {
  interface Commands<ReturnType> {
    ruby: {
      setRuby: (attrs: RubyAttrs) => ReturnType;
      removeRuby: () => ReturnType;
    };
  }
}

function isDisallowedControlOrBidi(text: string): boolean {
  for (const ch of text) {
    const cp = ch.codePointAt(0);
    if (cp === undefined) {
      return true;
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

export function normalizeRubyText(raw: unknown, maxRunes: number): string | null {
  if (typeof raw !== "string" || isDisallowedControlOrBidi(raw)) {
    return null;
  }
  const normalized = raw.normalize("NFC").trim();
  if (normalized.length === 0) {
    return null;
  }
  let count = 0;
  for (const _ of normalized) {
    count += 1;
    if (count > maxRunes) {
      return null;
    }
  }
  return normalized;
}

function extractRubyFromElement(el: HTMLElement): RubyAttrs | null {
  const attrBase = el.getAttribute("data-ruby-base");
  const attrRT = el.getAttribute("data-ruby-rt");
  if (attrBase !== null || attrRT !== null) {
    const base = normalizeRubyText(attrBase, RICHTEXT_LIMITS.maxRubyBaseRunes);
    const rt = normalizeRubyText(attrRT, RICHTEXT_LIMITS.maxRubyTextRunes);
    return base && rt ? { base, rt } : null;
  }

  let rawBase = "";
  let rawRT = "";
  for (const child of Array.from(el.childNodes)) {
    if (child.nodeType === 3) {
      rawBase += child.textContent ?? "";
    } else if (child.nodeType === 1) {
      const childEl = child as HTMLElement;
      const tag = childEl.tagName.toLowerCase();
      if (tag === "rt") {
        rawRT += childEl.textContent ?? "";
      } else if (tag !== "rp") {
        rawBase += childEl.textContent ?? "";
      }
    }
  }

  const base = normalizeRubyText(rawBase, RICHTEXT_LIMITS.maxRubyBaseRunes);
  const rt = normalizeRubyText(rawRT, RICHTEXT_LIMITS.maxRubyTextRunes);
  return base && rt ? { base, rt } : null;
}

export const MomijiRuby = Node.create({
  name: "ruby",
  group: "inline",
  inline: true,
  atom: true,
  selectable: true,
  marks: "bold italic strike link termHighlight",

  addAttributes() {
    return {
      base: {
        default: null,
        parseHTML: (element: HTMLElement) => extractRubyFromElement(element)?.base ?? null,
        renderHTML: (attributes) =>
          typeof attributes.base === "string" ? { "data-ruby-base": attributes.base } : {},
      },
      rt: {
        default: null,
        parseHTML: (element: HTMLElement) => extractRubyFromElement(element)?.rt ?? null,
        renderHTML: (attributes) =>
          typeof attributes.rt === "string" ? { "data-ruby-rt": attributes.rt } : {},
      },
    };
  },

  parseHTML() {
    return [
      {
        tag: "ruby",
        getAttrs: (el) => {
          if (!(el instanceof HTMLElement)) {
            return false;
          }
          const parsed = extractRubyFromElement(el);
          return parsed ?? false;
        },
      },
    ];
  },

  renderHTML({ node }) {
    const base = typeof node.attrs.base === "string" ? node.attrs.base : "";
    const rt = typeof node.attrs.rt === "string" ? node.attrs.rt : "";
    return [
      "ruby",
      {
        class: "rich-text-ruby",
        lang: "ja",
        "data-ruby-base": base,
        "data-ruby-rt": rt,
      },
      base,
      ["rp", {}, "("],
      ["rt", {}, rt],
      ["rp", {}, ")"],
    ];
  },

  addCommands() {
    return {
      setRuby:
        (rawAttrs: RubyAttrs) =>
        ({ state, dispatch }) => {
          const base = normalizeRubyText(rawAttrs.base, RICHTEXT_LIMITS.maxRubyBaseRunes);
          const rt = normalizeRubyText(rawAttrs.rt, RICHTEXT_LIMITS.maxRubyTextRunes);
          if (!base || !rt) {
            return false;
          }

          const rubyType = state.schema.nodes[this.name];
          if (!rubyType) {
            return false;
          }

          const { selection, tr } = state;
          const allowedMarks = (
            selection instanceof NodeSelection && selection.node.type === rubyType
              ? selection.node.marks
              : selection.$from.marks()
          ).filter((mark) => mark.type.name !== "code");

          const node = rubyType.create({ base, rt }, null, allowedMarks);
          if (!node) {
            return false;
          }

          if (dispatch) {
            tr.replaceSelectionWith(node, false);
            dispatch(tr.scrollIntoView());
          }
          return true;
        },

      removeRuby:
        () =>
        ({ state, dispatch }) => {
          const { selection, tr } = state;
          if (!(selection instanceof NodeSelection) || selection.node.type.name !== this.name) {
            return false;
          }
          const base =
            typeof selection.node.attrs.base === "string" ? selection.node.attrs.base : "";
          if (!base) {
            return false;
          }
          const textNode = state.schema.text(base, selection.node.marks);
          if (dispatch) {
            tr.replaceSelectionWith(textNode, false);
            dispatch(tr.scrollIntoView());
          }
          return true;
        },
    };
  },
});
