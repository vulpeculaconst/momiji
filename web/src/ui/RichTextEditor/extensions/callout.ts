import {
  isRichDocCalloutTone,
  normalizeSingleLineRichTextAttr,
  RICHTEXT_LIMITS,
  type RichDocCalloutTone,
} from "@momiji/core/richtext";
import { Node } from "@tiptap/core";
import type { ResolvedPos } from "@tiptap/pm/model";

export interface CalloutAttrs {
  tone: RichDocCalloutTone;
  title?: string | null;
}

export type CalloutLabels = Readonly<Record<RichDocCalloutTone, string>>;

const DEFAULT_CALLOUT_LABELS: CalloutLabels = {
  note: "Note",
  tip: "Tip",
  warning: "Warning",
};

declare module "@tiptap/core" {
  interface Commands<ReturnType> {
    callout: {
      setCallout: (attrs: CalloutAttrs) => ReturnType;
      toggleCallout: (tone: RichDocCalloutTone) => ReturnType;
      setCalloutTitle: (title: string | null) => ReturnType;
      unsetCallout: () => ReturnType;
    };
  }
}

/**
 * Validates and normalizes an optional single-line callout title.
 * Returns `null` for empty/whitespace-only input, or `false` if invalid/too long.
 */
export function normalizeCalloutTitle(raw: unknown): string | null | false {
  if (raw === undefined || raw === null) {
    return null;
  }
  return normalizeSingleLineRichTextAttr(raw, RICHTEXT_LIMITS.maxCalloutTitleRunes, true);
}

function isInsideAncestor(pos: ResolvedPos, names: readonly string[]): boolean {
  for (let d = pos.depth; d > 0; d -= 1) {
    if (names.includes(pos.node(d).type.name)) {
      return true;
    }
  }
  return false;
}

function findEnclosingCalloutDepth(pos: ResolvedPos, nodeName: string): number {
  for (let d = pos.depth; d > 0; d -= 1) {
    if (pos.node(d).type.name === nodeName) {
      return d;
    }
  }
  return -1;
}

const SVG_NS = "http://www.w3.org/2000/svg";

function buildCalloutIconSvg(tone: RichDocCalloutTone): SVGSVGElement {
  const svg = document.createElementNS(SVG_NS, "svg");
  svg.setAttribute("viewBox", "0 0 24 24");
  svg.setAttribute("width", "18");
  svg.setAttribute("height", "18");
  svg.setAttribute("fill", "none");
  svg.setAttribute("stroke", "currentColor");
  svg.setAttribute("stroke-width", "1.75");
  svg.setAttribute("stroke-linecap", "round");
  svg.setAttribute("stroke-linejoin", "round");
  svg.setAttribute("aria-hidden", "true");
  svg.setAttribute("focusable", "false");
  svg.setAttribute("class", "icon icon-sm rich-text-callout-icon");

  const addPath = (d: string) => {
    const p = document.createElementNS(SVG_NS, "path");
    p.setAttribute("d", d);
    svg.appendChild(p);
  };
  const addCircle = () => {
    const c = document.createElementNS(SVG_NS, "circle");
    c.setAttribute("cx", "12");
    c.setAttribute("cy", "12");
    c.setAttribute("r", "9");
    svg.appendChild(c);
  };

  if (tone === "tip") {
    addPath("M20 6 9 17l-5-5");
  } else if (tone === "warning") {
    addCircle();
    addPath("M12 8v4");
    addPath("M12 16h.01");
  } else {
    addCircle();
    addPath("M12 11.5v4.5");
    addPath("M12 8h.01");
  }
  return svg;
}

export interface MomijiCalloutOptions {
  labels: CalloutLabels;
}

export const MomijiCallout = Node.create<MomijiCalloutOptions>({
  name: "callout",
  group: "block",
  content: "(paragraph | heading | bulletList | orderedList | codeBlock | horizontalRule)+",
  defining: true,

  addOptions() {
    return {
      labels: DEFAULT_CALLOUT_LABELS,
    };
  },

  addAttributes() {
    return {
      tone: {
        default: "note",
        parseHTML: (element: HTMLElement) => {
          const raw =
            element.getAttribute("data-callout-tone") ?? element.getAttribute("data-tone");
          return isRichDocCalloutTone(raw) ? raw : "note";
        },
        renderHTML: (attributes) => {
          const tone = isRichDocCalloutTone(attributes.tone) ? attributes.tone : "note";
          return { "data-callout-tone": tone, "data-tone": tone };
        },
      },
      title: {
        default: null,
        parseHTML: (element: HTMLElement) => {
          const parsed = normalizeCalloutTitle(element.getAttribute("data-callout-title"));
          return parsed === false ? null : parsed;
        },
        renderHTML: (attributes) => {
          const parsed = normalizeCalloutTitle(attributes.title);
          return parsed ? { "data-callout-title": parsed } : {};
        },
      },
    };
  },

  parseHTML() {
    return [
      {
        tag: "aside[data-callout-tone]",
        getAttrs: (el) =>
          el instanceof HTMLElement && isRichDocCalloutTone(el.getAttribute("data-callout-tone"))
            ? {}
            : false,
      },
      {
        tag: "div[data-callout-tone]",
        getAttrs: (el) =>
          el instanceof HTMLElement && isRichDocCalloutTone(el.getAttribute("data-callout-tone"))
            ? {}
            : false,
      },
      {
        tag: "aside[data-tone]",
        getAttrs: (el) =>
          el instanceof HTMLElement && isRichDocCalloutTone(el.getAttribute("data-tone"))
            ? {}
            : false,
      },
    ];
  },

  renderHTML({ HTMLAttributes }) {
    const tone = isRichDocCalloutTone(HTMLAttributes["data-callout-tone"])
      ? HTMLAttributes["data-callout-tone"]
      : "note";
    const attrs: Record<string, string> = {
      class: "rich-text-callout",
      role: "note",
      "data-tone": tone,
      "data-callout-tone": tone,
    };
    if (typeof HTMLAttributes["data-callout-title"] === "string") {
      attrs["data-callout-title"] = HTMLAttributes["data-callout-title"];
    }
    return ["aside", attrs, 0];
  },

  // Plain DOM NodeView avoids @tiptap/react's inline style="white-space:..." injections.
  addNodeView() {
    return ({ node }) => {
      const labels = this.options.labels ?? DEFAULT_CALLOUT_LABELS;
      const dom = document.createElement("aside");
      dom.className = "rich-text-callout";
      dom.setAttribute("role", "note");

      const head = document.createElement("div");
      head.className = "rich-text-callout-head";
      head.setAttribute("contenteditable", "false");

      const titleEl = document.createElement("strong");
      titleEl.className = "rich-text-callout-title";

      const contentDOM = document.createElement("div");
      contentDOM.className = "rich-text-callout-body";

      let currentTone: RichDocCalloutTone | null = null;
      let currentTitle: string | null = null;

      const sync = (n: typeof node) => {
        const tone: RichDocCalloutTone = isRichDocCalloutTone(n.attrs.tone) ? n.attrs.tone : "note";
        const title = typeof n.attrs.title === "string" ? n.attrs.title.trim() : "";
        if (tone !== currentTone) {
          currentTone = tone;
          dom.setAttribute("data-tone", tone);
          dom.setAttribute("data-callout-tone", tone);
          const existingSvg = head.querySelector("svg");
          const nextSvg = buildCalloutIconSvg(tone);
          if (existingSvg) {
            existingSvg.replaceWith(nextSvg);
          } else {
            head.prepend(nextSvg);
          }
        }
        const displayTitle = title || labels[tone];
        if (displayTitle !== currentTitle) {
          currentTitle = displayTitle;
          titleEl.textContent = displayTitle;
        }
        if (title) {
          dom.setAttribute("data-callout-title", title);
        } else {
          dom.removeAttribute("data-callout-title");
        }
      };

      head.appendChild(titleEl);
      dom.appendChild(head);
      dom.appendChild(contentDOM);
      sync(node);

      return {
        dom,
        contentDOM,
        update(updatedNode) {
          if (updatedNode.type !== node.type) {
            return false;
          }
          sync(updatedNode);
          return true;
        },
      };
    };
  },

  addCommands() {
    return {
      setCallout:
        (attrs: CalloutAttrs) =>
        ({ commands, editor, state }) => {
          if (!isRichDocCalloutTone(attrs.tone)) {
            return false;
          }
          const parsedTitle = normalizeCalloutTitle(attrs.title);
          if (parsedTitle === false) {
            return false;
          }
          if (editor.isActive(this.name)) {
            const current = editor.getAttributes(this.name) as { title?: unknown };
            const title =
              attrs.title === undefined
                ? normalizeCalloutTitle(current.title) || null
                : parsedTitle;
            return commands.updateAttributes(this.name, { tone: attrs.tone, title });
          }
          if (
            isInsideAncestor(state.selection.$from, [
              "tableCell",
              "tableHeader",
              "callout",
              "blockquote",
            ])
          ) {
            return false;
          }
          return commands.wrapIn(this.name, { tone: attrs.tone, title: parsedTitle });
        },

      toggleCallout:
        (tone: RichDocCalloutTone) =>
        ({ commands, editor }) => {
          if (!isRichDocCalloutTone(tone)) {
            return false;
          }
          if (editor.isActive(this.name, { tone })) {
            return commands.unsetCallout();
          }
          return commands.setCallout({ tone });
        },

      setCalloutTitle:
        (title: string | null) =>
        ({ commands, editor }) => {
          if (!editor.isActive(this.name)) {
            return false;
          }
          const parsed = normalizeCalloutTitle(title);
          if (parsed === false) {
            return false;
          }
          return commands.updateAttributes(this.name, { title: parsed });
        },

      // Unwrap the entire enclosing callout node so multi-block callouts and lists stay intact.
      unsetCallout:
        () =>
        ({ state, dispatch }) => {
          const depth = findEnclosingCalloutDepth(state.selection.$from, this.name);
          if (depth < 0) {
            return false;
          }
          const pos = state.selection.$from.before(depth);
          const node = state.selection.$from.node(depth);
          if (dispatch) {
            const tr = state.tr.replaceWith(pos, pos + node.nodeSize, node.content);
            dispatch(tr.scrollIntoView());
          }
          return true;
        },
    };
  },
});
