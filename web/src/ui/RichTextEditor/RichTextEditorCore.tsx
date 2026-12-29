import "../RichTextRenderer/RichTextRenderer.css";
import "./RichTextEditor.css";
import {
  areRichDocsEqual,
  countRichDocRunes,
  isRichDocCalloutTone,
  isRichDocTermHighlightKind,
  normalizeRichDoc,
  type RichDoc,
  type RichDocCalloutTone,
  type RichDocTermHighlightKind,
} from "@momiji/core/richtext";
import { isImeComposingEvent } from "@momiji/core/shortcuts";
import { NodeSelection } from "@tiptap/pm/state";
import { EditorContent, useEditor, useEditorState } from "@tiptap/react";
import {
  type MouseEvent as ReactMouseEvent,
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
} from "react";
import { useTranslation } from "react-i18next";
import { CalloutTitleBar } from "./CalloutTitleBar";
import {
  createRichTextExtensions,
  isImeComposingProseMirror,
  RICH_TEXT_EDITOR_OPTIONS,
  richDocToTipTapJSON,
  tipTapJSONToRichDocCandidate,
  transformPastedHTML,
} from "./extensions";
import { LinkBar } from "./LinkBar";
import type { RichTextEditorProps } from "./RichTextEditor";
import { RichTextToolbar, type RichTextToolbarState } from "./RichTextToolbar";
import { RubyBar } from "./RubyBar";
import { closeOpenToolbarMenu } from "./toolbarUtils";

export interface RichTextEditorCoreProps extends RichTextEditorProps {
  ariaLabelledBy?: string;
}

type ActiveEditorBar = null | "link" | "ruby" | "calloutTitle";

const EMPTY_TOOLBAR_STATE: RichTextToolbarState = {
  bold: false,
  italic: false,
  strike: false,
  code: false,
  link: false,
  ruby: false,
  bulletList: false,
  orderedList: false,
  blockquote: false,
  codeBlock: false,
  headingLevel: 0,
  inTable: false,
  canUndo: false,
  canRedo: false,
  termHighlightKind: null,
  calloutTone: null,
};

/**
 * Headless TipTap v3 rich-text editor body. Always loaded lazily through
 * `RichTextEditor` so read-only pages never download ProseMirror/TipTap.
 */
export function RichTextEditorCore({
  value,
  onChange,
  variant = "full",
  maxRunes,
  placeholder,
  disabled = false,
  invalid = false,
  describedBy,
  id,
  clearLabel,
  onClear,
  onCommitShortcut,
  onCancelShortcut,
  autoFocus = false,
  className,
  ariaLabel,
  ariaLabelledBy,
}: RichTextEditorCoreProps) {
  const { t } = useTranslation("common");
  const toolbarRef = useRef<HTMLDivElement | null>(null);
  const lastEmittedRef = useRef<RichDoc | null>(normalizeRichDoc(value));
  const runeCacheRef = useRef<{ doc: unknown; runeCount: number }>({
    doc: null,
    runeCount: countRichDocRunes(value),
  });
  const onChangeRef = useRef(onChange);
  const onCommitRef = useRef(onCommitShortcut);
  const onCancelRef = useRef(onCancelShortcut);
  const activeBarRef = useRef<ActiveEditorBar>(null);

  const [activeBar, setActiveBar] = useState<ActiveEditorBar>(null);
  const [rubyDraft, setRubyDraft] = useState<{
    base: string;
    rt: string;
    isEditingExisting: boolean;
  }>({ base: "", rt: "", isEditingExisting: false });

  onChangeRef.current = onChange;
  onCommitRef.current = onCommitShortcut;
  onCancelRef.current = onCancelShortcut;
  activeBarRef.current = activeBar;

  const calloutLabels = useMemo(
    () => ({
      note: t("richtext_editor.callout_note", "Note"),
      tip: t("richtext_editor.callout_tip", "Tip"),
      warning: t("richtext_editor.callout_warning", "Warning"),
    }),
    [t],
  );
  const extensions = useMemo(
    () => createRichTextExtensions({ placeholder, calloutLabels }),
    [calloutLabels, placeholder],
  );

  const editor = useEditor({
    extensions,
    content: richDocToTipTapJSON(value),
    editable: !disabled,
    autofocus: autoFocus && !disabled ? "end" : false,
    injectCSS: RICH_TEXT_EDITOR_OPTIONS.injectCSS,
    immediatelyRender: true,
    editorProps: {
      attributes: {
        class: "rich-text rich-text-editor-prose",
        role: "textbox",
        "aria-multiline": "true",
        ...(id ? { id } : {}),
        ...(ariaLabel ? { "aria-label": ariaLabel } : {}),
        ...(!ariaLabel && ariaLabelledBy ? { "aria-labelledby": ariaLabelledBy } : {}),
        ...(invalid ? { "aria-invalid": "true" } : {}),
        ...(describedBy ? { "aria-describedby": describedBy } : {}),
        ...(disabled ? { "aria-disabled": "true" } : {}),
      },
      transformPastedHTML,
      handleKeyDown(view, event) {
        if (isImeComposingEvent(event) || isImeComposingProseMirror(view)) {
          return false;
        }
        if ((event.metaKey || event.ctrlKey) && event.key === "Enter" && onCommitRef.current) {
          event.preventDefault();
          onCommitRef.current();
          return true;
        }
        if (event.key === "Escape") {
          if (closeOpenToolbarMenu(toolbarRef.current)) {
            event.preventDefault();
            return true;
          }
          if (activeBarRef.current !== null) {
            event.preventDefault();
            setActiveBar(null);
            return true;
          }
          if (onCancelRef.current) {
            event.preventDefault();
            onCancelRef.current();
            return true;
          }
          // prosemirror-view captures Escape and calls preventDefault(), which blocks
          // enclosing <dialog> onKeyDown handlers; forward a fresh Escape on the dialog.
          const enclosingDialog = view.dom.closest("dialog");
          if (enclosingDialog) {
            event.preventDefault();
            enclosingDialog.dispatchEvent(
              new KeyboardEvent("keydown", { key: "Escape", bubbles: true, cancelable: true }),
            );
            return true;
          }
        }
        return false;
      },
    },
    onUpdate({ editor: updatedEditor }) {
      const normalized = normalizeRichDoc(tipTapJSONToRichDocCandidate(updatedEditor.getJSON()));
      lastEmittedRef.current = normalized;
      runeCacheRef.current = {
        doc: updatedEditor.state.doc,
        runeCount: countRichDocRunes(normalized),
      };
      onChangeRef.current(normalized);
    },
  });

  // Keep editable state and dynamic ARIA attributes synchronized with props.
  useEffect(() => {
    if (!editor || editor.isDestroyed) {
      return;
    }
    editor.setEditable(!disabled, false);
    const dom = editor.view.dom;
    if (id) {
      dom.id = id;
    }
    if (ariaLabel) {
      dom.setAttribute("aria-label", ariaLabel);
      dom.removeAttribute("aria-labelledby");
    } else if (ariaLabelledBy) {
      dom.setAttribute("aria-labelledby", ariaLabelledBy);
      dom.removeAttribute("aria-label");
    }
    if (invalid) {
      dom.setAttribute("aria-invalid", "true");
    } else {
      dom.removeAttribute("aria-invalid");
    }
    if (describedBy) {
      dom.setAttribute("aria-describedby", describedBy);
    } else {
      dom.removeAttribute("aria-describedby");
    }
    if (disabled) {
      dom.setAttribute("aria-disabled", "true");
    } else {
      dom.removeAttribute("aria-disabled");
    }
  }, [ariaLabel, ariaLabelledBy, describedBy, disabled, editor, id, invalid]);

  // Sync external value changes without disrupting cursor or active IME composition.
  useEffect(() => {
    if (!editor || editor.isDestroyed || isImeComposingProseMirror(editor.view)) {
      return;
    }
    const currentDoc = normalizeRichDoc(tipTapJSONToRichDocCandidate(editor.getJSON()));
    if (areRichDocsEqual(value, currentDoc)) {
      lastEmittedRef.current = currentDoc;
      return;
    }
    const normalizedNext = normalizeRichDoc(value);
    if (areRichDocsEqual(normalizedNext, lastEmittedRef.current)) {
      return;
    }
    lastEmittedRef.current = normalizedNext;
    editor.commands.setContent(richDocToTipTapJSON(normalizedNext), { emitUpdate: false });
    runeCacheRef.current = {
      doc: editor.state.doc,
      runeCount: countRichDocRunes(normalizedNext),
    };
  }, [editor, value]);

  const editorState = useEditorState({
    editor,
    selector: ({ editor: e }) => {
      if (!e) {
        return {
          ...EMPTY_TOOLBAR_STATE,
          runeCount: countRichDocRunes(value),
          activeLinkHref: "",
          activeCalloutTitle: "",
        };
      }
      // Reuse cached rune count when only selection changed (ProseMirror doc is immutable).
      let runeCount = runeCacheRef.current.runeCount;
      if (runeCacheRef.current.doc !== e.state.doc) {
        const normalized = normalizeRichDoc(tipTapJSONToRichDocCandidate(e.getJSON()));
        runeCount = countRichDocRunes(normalized);
        runeCacheRef.current = { doc: e.state.doc, runeCount };
      }
      let headingLevel: 0 | 2 | 3 | 4 = 0;
      if (e.isActive("heading", { level: 2 })) {
        headingLevel = 2;
      } else if (e.isActive("heading", { level: 3 })) {
        headingLevel = 3;
      } else if (e.isActive("heading", { level: 4 })) {
        headingLevel = 4;
      }
      const linkAttrs = e.getAttributes("link") as { href?: unknown };
      const { selection } = e.state;
      const isRubySelected =
        selection instanceof NodeSelection && selection.node.type.name === "ruby";
      const termHighlightAttrs = e.getAttributes("termHighlight") as { kind?: unknown };
      const termHighlightKind: RichDocTermHighlightKind | null =
        e.isActive("termHighlight") && isRichDocTermHighlightKind(termHighlightAttrs.kind)
          ? termHighlightAttrs.kind
          : null;
      const calloutAttrs = e.getAttributes("callout") as { tone?: unknown; title?: unknown };
      const calloutTone: RichDocCalloutTone | null =
        e.isActive("callout") && isRichDocCalloutTone(calloutAttrs.tone) ? calloutAttrs.tone : null;
      const activeCalloutTitle =
        calloutTone && typeof calloutAttrs.title === "string" ? calloutAttrs.title : "";
      return {
        bold: e.isActive("bold"),
        italic: e.isActive("italic"),
        strike: e.isActive("strike"),
        code: e.isActive("code"),
        link: e.isActive("link"),
        ruby: isRubySelected,
        bulletList: e.isActive("bulletList"),
        orderedList: e.isActive("orderedList"),
        blockquote: e.isActive("blockquote"),
        codeBlock: e.isActive("codeBlock"),
        headingLevel,
        inTable: e.isActive("table"),
        canUndo: e.can().chain().undo().run(),
        canRedo: e.can().chain().redo().run(),
        runeCount,
        activeLinkHref: typeof linkAttrs.href === "string" ? linkAttrs.href : "",
        termHighlightKind,
        calloutTone,
        activeCalloutTitle,
      };
    },
  });

  const toggleLinkBar = useCallback(() => {
    if (!editor || disabled) {
      return;
    }
    setActiveBar((prev) => (prev === "link" ? null : "link"));
  }, [disabled, editor]);

  // Close any open contextual bar if the editor becomes disabled.
  useEffect(() => {
    if (disabled && activeBarRef.current !== null) {
      setActiveBar(null);
    }
  }, [disabled]);

  const toggleRubyBar = useCallback(() => {
    if (!editor || disabled || editor.isActive("codeBlock")) {
      return;
    }
    if (activeBarRef.current === "ruby") {
      setActiveBar(null);
      return;
    }
    const { selection, doc } = editor.state;
    if (selection instanceof NodeSelection && selection.node.type.name === "ruby") {
      setRubyDraft({
        base: typeof selection.node.attrs.base === "string" ? selection.node.attrs.base : "",
        rt: typeof selection.node.attrs.rt === "string" ? selection.node.attrs.rt : "",
        isEditingExisting: true,
      });
    } else {
      const selected = selection.empty
        ? ""
        : doc.textBetween(selection.from, selection.to, "", (leaf) =>
            leaf.type.name === "ruby" && typeof leaf.attrs.base === "string" ? leaf.attrs.base : "",
          );
      setRubyDraft({
        base: selected,
        rt: "",
        isEditingExisting: false,
      });
    }
    setActiveBar("ruby");
  }, [disabled, editor]);

  const openCalloutTitleBar = useCallback(() => {
    if (!editor || disabled || !editor.isActive("callout")) {
      return;
    }
    setActiveBar("calloutTitle");
  }, [disabled, editor]);

  const closeActiveBar = useCallback(() => {
    setActiveBar(null);
    editor?.commands.focus();
  }, [editor]);

  const runeCount = editorState?.runeCount ?? 0;
  const isOverLimit = runeCount > maxRunes;
  const isNearLimit = !isOverLimit && maxRunes > 0 && runeCount >= Math.floor(maxRunes * 0.9);
  const counterText = isOverLimit
    ? t("richtext_editor.char_count_over", {
        count: runeCount,
        max: maxRunes,
        defaultValue: "{{count}} / {{max}} (over limit)",
      })
    : t("richtext_editor.char_count", {
        count: runeCount,
        max: maxRunes,
        defaultValue: "{{count}} / {{max}}",
      });

  const frameClasses = [
    "rte-frame",
    variant === "compact" ? "rte-frame--compact" : "rte-frame--full",
    className,
  ]
    .filter(Boolean)
    .join(" ");

  const handleSurfaceMouseDown = useCallback(
    (event: ReactMouseEvent<HTMLDivElement>) => {
      if (disabled || !editor || editor.isDestroyed) {
        return;
      }
      if (event.target instanceof Node && editor.view.dom.contains(event.target)) {
        return;
      }
      event.preventDefault();
      editor.commands.focus("end");
    },
    [disabled, editor],
  );

  return (
    <div
      className={frameClasses}
      data-invalid={invalid ? "true" : undefined}
      data-disabled={disabled ? "true" : undefined}
    >
      <RichTextToolbar
        toolbarRef={toolbarRef}
        editor={editor}
        editorId={id}
        variant={variant}
        disabled={disabled}
        state={editorState ?? EMPTY_TOOLBAR_STATE}
        linkBarOpen={activeBar === "link"}
        rubyBarOpen={activeBar === "ruby"}
        calloutTitleBarOpen={activeBar === "calloutTitle"}
        onToggleLinkBar={toggleLinkBar}
        onToggleRubyBar={toggleRubyBar}
        onOpenCalloutTitleBar={openCalloutTitleBar}
      />

      {activeBar === "link" && (
        <LinkBar
          editor={editor}
          disabled={disabled}
          initialHref={editorState?.activeLinkHref ?? ""}
          hasActiveLink={Boolean(editorState?.link)}
          onClose={closeActiveBar}
        />
      )}

      {activeBar === "ruby" && (
        <RubyBar
          editor={editor}
          disabled={disabled}
          initialBase={rubyDraft.base}
          initialRt={rubyDraft.rt}
          isEditingExisting={rubyDraft.isEditingExisting}
          onClose={closeActiveBar}
        />
      )}

      {activeBar === "calloutTitle" && (
        <CalloutTitleBar
          editor={editor}
          disabled={disabled}
          initialTitle={editorState?.activeCalloutTitle ?? ""}
          onClose={closeActiveBar}
        />
      )}

      {/* Pointer-only convenience: any click inside the writing box focuses the editor. The
          contenteditable itself stays the sole keyboard/AT target. */}
      {/* biome-ignore lint/a11y/noStaticElementInteractions: forwards pointer focus to the textbox */}
      <div className="rte-surface" onMouseDown={handleSurfaceMouseDown}>
        <EditorContent editor={editor} />
      </div>

      <div className="rte-footer">
        <span
          className="rte-counter"
          data-state={isOverLimit ? "over" : isNearLimit ? "near" : undefined}
          aria-live={isOverLimit ? "polite" : undefined}
        >
          {counterText}
        </span>
        {onClear && runeCount > 0 && (
          <button
            type="button"
            className="btn btn-ghost rte-clear-btn"
            aria-label={clearLabel ?? t("richtext_editor.clear_content", "Clear content")}
            disabled={disabled}
            onClick={() => {
              if (!disabled) {
                editor?.commands.clearContent(false);
                lastEmittedRef.current = null;
                runeCacheRef.current = { doc: editor?.state.doc ?? null, runeCount: 0 };
                setActiveBar(null);
                onClear();
                editor?.commands.focus();
              }
            }}
          >
            {t("richtext_editor.clear_short", "Clear")}
          </button>
        )}
      </div>
    </div>
  );
}
