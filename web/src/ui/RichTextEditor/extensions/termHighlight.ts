import { isRichDocTermHighlightKind, type RichDocTermHighlightKind } from "@momiji/core/richtext";
import { Mark } from "@tiptap/core";

declare module "@tiptap/core" {
  interface Commands<ReturnType> {
    termHighlight: {
      setTermHighlight: (kind: RichDocTermHighlightKind) => ReturnType;
      toggleTermHighlight: (kind: RichDocTermHighlightKind) => ReturnType;
      unsetTermHighlight: () => ReturnType;
    };
  }
}

export const MomijiTermHighlight = Mark.create({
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
