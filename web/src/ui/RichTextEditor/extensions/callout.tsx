import {
  isRichDocCalloutTone,
  RICHTEXT_LIMITS,
  type RichDocCalloutTone,
} from "@momiji/core/richtext";
import { Node } from "@tiptap/core";
import {
  NodeViewContent,
  type NodeViewProps,
  NodeViewWrapper,
  ReactNodeViewRenderer,
} from "@tiptap/react";
import { useTranslation } from "react-i18next";
import { Icon, type IconName } from "../../Icon/Icon";

const CALLOUT_ICON: Readonly<Record<RichDocCalloutTone, IconName>> = {
  note: "info",
  tip: "check",
  warning: "alert",
};

export interface CalloutAttrs {
  tone: RichDocCalloutTone;
  title?: string | null;
}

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

/**
 * Validates and normalizes an optional single-line callout title.
 * Returns `null` for empty/whitespace-only input, or `false` if invalid/too long.
 */
export function normalizeCalloutTitle(raw: unknown): string | null | false {
  if (raw === undefined || raw === null) {
    return null;
  }
  if (typeof raw !== "string" || isDisallowedControlOrBidi(raw)) {
    return false;
  }
  const trimmed = raw.normalize("NFC").trim();
  if (trimmed.length === 0) {
    return null;
  }
  let count = 0;
  for (const _ of trimmed) {
    count += 1;
    if (count > RICHTEXT_LIMITS.maxCalloutTitleRunes) {
      return false;
    }
  }
  return trimmed;
}

function CalloutNodeView({ node }: NodeViewProps) {
  const { t } = useTranslation("common");
  const tone: RichDocCalloutTone = isRichDocCalloutTone(node.attrs.tone) ? node.attrs.tone : "note";
  const title = typeof node.attrs.title === "string" ? node.attrs.title.trim() : "";
  const fallbackLabel =
    tone === "tip"
      ? t("richtext_editor.callout_tip", "Tip")
      : tone === "warning"
        ? t("richtext_editor.callout_warning", "Warning")
        : t("richtext_editor.callout_note", "Note");

  return (
    <NodeViewWrapper as="aside" className="rich-text-callout" data-tone={tone} role="note">
      <div className="rich-text-callout-head" contentEditable={false}>
        <Icon name={CALLOUT_ICON[tone]} className="icon-sm rich-text-callout-icon" />
        <strong className="rich-text-callout-title">{title || fallbackLabel}</strong>
      </div>
      <NodeViewContent className="rich-text-callout-body" />
    </NodeViewWrapper>
  );
}

export const MomijiCallout = Node.create({
  name: "callout",
  group: "block",
  content: "(paragraph | heading | bulletList | orderedList | codeBlock | horizontalRule)+",
  defining: true,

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
      },
      {
        tag: "div[data-callout-tone]",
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

  addNodeView() {
    return ReactNodeViewRenderer(CalloutNodeView);
  },

  addCommands() {
    return {
      setCallout:
        (attrs: CalloutAttrs) =>
        ({ commands, editor }) => {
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
          return commands.wrapIn(this.name, { tone: attrs.tone, title: parsedTitle });
        },

      toggleCallout:
        (tone: RichDocCalloutTone) =>
        ({ commands, editor }) => {
          if (!isRichDocCalloutTone(tone)) {
            return false;
          }
          if (editor.isActive(this.name, { tone })) {
            return commands.lift(this.name);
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

      unsetCallout:
        () =>
        ({ commands }) =>
          commands.lift(this.name),
    };
  },
});
