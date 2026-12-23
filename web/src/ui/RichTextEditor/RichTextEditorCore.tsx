import "../RichTextRenderer/RichTextRenderer.css";
import "./RichTextEditor.css";
import {
  areRichDocsEqual,
  countRichDocRunes,
  isRichDocTermHighlightKind,
  isSafeRichTextUrl,
  normalizeRichDoc,
  type RichDoc,
  type RichDocTermHighlightKind,
} from "@momiji/core/richtext";
import { isImeComposingEvent } from "@momiji/core/shortcuts";
import { EditorContent, useEditor, useEditorState } from "@tiptap/react";
import {
  type FocusEvent as ReactFocusEvent,
  type KeyboardEvent as ReactKeyboardEvent,
  type MouseEvent as ReactMouseEvent,
  useCallback,
  useEffect,
  useId,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
} from "react";
import { useTranslation } from "react-i18next";
import { Icon, type IconName } from "../Icon/Icon";
import { Menu } from "../Menu/Menu";
import {
  createRichTextExtensions,
  isImeComposingProseMirror,
  RICH_TEXT_EDITOR_OPTIONS,
  richDocToTipTapJSON,
  tipTapJSONToRichDocCandidate,
  transformPastedHTML,
} from "./extensions";
import type { RichTextEditorProps } from "./RichTextEditor";

export interface RichTextEditorCoreProps extends RichTextEditorProps {
  ariaLabelledBy?: string;
}

const TOOLBAR_CONTROL_SELECTOR =
  'button.rte-tool-btn:not([data-rte-skip-roving="true"]), [role="button"].rte-tool-btn:not([data-rte-skip-roving="true"])';

function getToolbarControls(toolbar: HTMLElement | null): HTMLElement[] {
  if (!toolbar) {
    return [];
  }
  return Array.from(toolbar.querySelectorAll<HTMLElement>(TOOLBAR_CONTROL_SELECTOR)).filter(
    (el) => !el.closest('[role="menu"]'),
  );
}

function syncToolbarTabIndex(controls: HTMLElement[], active: HTMLElement | undefined) {
  for (const control of controls) {
    control.tabIndex = control === active ? 0 : -1;
  }
}

function isPanelOpen(panel: HTMLElement): boolean {
  if (panel.getAttribute("data-open") === "true") {
    return true;
  }
  try {
    return panel.matches(":popover-open");
  } catch {
    return false;
  }
}

/**
 * Closes a toolbar `Menu` popover that is currently open (pointer-opened menus keep focus in
 * the editor, so Escape reaches ProseMirror first). Returns `true` when a menu was closed.
 */
function closeOpenToolbarMenu(toolbar: HTMLElement | null): boolean {
  if (!toolbar) {
    return false;
  }
  const panels = Array.from(toolbar.querySelectorAll<HTMLElement>(".momiji-popover-panel"));
  const openPanel = panels.find(isPanelOpen);
  if (!openPanel) {
    return false;
  }
  if (typeof openPanel.hidePopover === "function" && openPanel.hasAttribute("popover")) {
    openPanel.hidePopover();
    return true;
  }
  const trigger = Array.from(toolbar.querySelectorAll<HTMLElement>("[aria-controls]")).find(
    (el) => el.getAttribute("aria-controls") === openPanel.id,
  );
  trigger?.click();
  return true;
}

function keepEditorFocus(event: ReactMouseEvent<HTMLButtonElement>) {
  event.preventDefault();
}

interface TermHighlightOption {
  readonly kind: RichDocTermHighlightKind;
  readonly icon: IconName;
  readonly labelKey:
    | "richtext_editor.highlight_radical"
    | "richtext_editor.highlight_kanji"
    | "richtext_editor.highlight_vocab"
    | "richtext_editor.highlight_reading";
  readonly defaultLabel: string;
  readonly dataEntity?: "radical" | "kanji" | "vocab";
  readonly dataTermKind?: "reading";
}

const TERM_HIGHLIGHT_OPTIONS: readonly TermHighlightOption[] = [
  {
    kind: "radical",
    icon: "entity-radical-seal-sm",
    labelKey: "richtext_editor.highlight_radical",
    defaultLabel: "Radical",
    dataEntity: "radical",
  },
  {
    kind: "kanji",
    icon: "entity-kanji-seal-sm",
    labelKey: "richtext_editor.highlight_kanji",
    defaultLabel: "Kanji",
    dataEntity: "kanji",
  },
  {
    kind: "vocab",
    icon: "entity-vocab-seal-sm",
    labelKey: "richtext_editor.highlight_vocab",
    defaultLabel: "Vocabulary",
    dataEntity: "vocab",
  },
  {
    kind: "reading",
    icon: "rikusho-phonetic",
    labelKey: "richtext_editor.highlight_reading",
    defaultLabel: "Reading",
    dataTermKind: "reading",
  },
];

interface ToolbarButtonProps {
  icon: IconName;
  label: string;
  pressed?: boolean;
  disabled?: boolean;
  onClick: () => void;
}

function ToolbarButton({ icon, label, pressed, disabled = false, onClick }: ToolbarButtonProps) {
  return (
    <button
      type="button"
      className="rte-tool-btn"
      aria-label={label}
      title={label}
      aria-pressed={pressed}
      aria-disabled={disabled ? "true" : undefined}
      onMouseDown={keepEditorFocus}
      onClick={() => {
        if (!disabled) {
          onClick();
        }
      }}
    >
      <Icon name={icon} className="icon-sm" />
    </button>
  );
}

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
  const linkInputRef = useRef<HTMLInputElement | null>(null);
  const lastEmittedRef = useRef<RichDoc | null>(normalizeRichDoc(value));
  const onChangeRef = useRef(onChange);
  const onCommitRef = useRef(onCommitShortcut);
  const onCancelRef = useRef(onCancelShortcut);
  const linkBarOpenRef = useRef(false);

  const linkInputId = useId();
  const linkErrorId = `${linkInputId}-error`;
  const [linkBarOpen, setLinkBarOpen] = useState(false);
  const [linkUrl, setLinkUrl] = useState("");
  const [linkTouched, setLinkTouched] = useState(false);

  onChangeRef.current = onChange;
  onCommitRef.current = onCommitShortcut;
  onCancelRef.current = onCancelShortcut;
  linkBarOpenRef.current = linkBarOpen;

  const extensions = useMemo(() => createRichTextExtensions({ placeholder }), [placeholder]);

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
          if (linkBarOpenRef.current) {
            event.preventDefault();
            setLinkBarOpen(false);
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
  }, [editor, value]);

  // Initialize roving tabindex on toolbar controls.
  useLayoutEffect(() => {
    const controls = getToolbarControls(toolbarRef.current);
    if (controls.length === 0) {
      return;
    }
    const active =
      controls.find((el) => el === document.activeElement) ??
      controls.find((el) => el.tabIndex === 0) ??
      controls[0];
    syncToolbarTabIndex(controls, active);
  });

  // Focus the URL input when the inline link bar opens.
  useEffect(() => {
    if (linkBarOpen) {
      linkInputRef.current?.focus();
    }
  }, [linkBarOpen]);

  const editorState = useEditorState({
    editor,
    selector: ({ editor: e }) => {
      if (!e) {
        return {
          bold: false,
          italic: false,
          strike: false,
          code: false,
          link: false,
          bulletList: false,
          orderedList: false,
          blockquote: false,
          codeBlock: false,
          headingLevel: 0 as 0 | 2 | 3 | 4,
          inTable: false,
          canUndo: false,
          canRedo: false,
          runeCount: countRichDocRunes(value),
          activeLinkHref: "",
          termHighlightKind: null as RichDocTermHighlightKind | null,
        };
      }
      const normalized = normalizeRichDoc(tipTapJSONToRichDocCandidate(e.getJSON()));
      let headingLevel: 0 | 2 | 3 | 4 = 0;
      if (e.isActive("heading", { level: 2 })) {
        headingLevel = 2;
      } else if (e.isActive("heading", { level: 3 })) {
        headingLevel = 3;
      } else if (e.isActive("heading", { level: 4 })) {
        headingLevel = 4;
      }
      const linkAttrs = e.getAttributes("link") as { href?: unknown };
      const termHighlightAttrs = e.getAttributes("termHighlight") as { kind?: unknown };
      const termHighlightKind =
        e.isActive("termHighlight") && isRichDocTermHighlightKind(termHighlightAttrs.kind)
          ? termHighlightAttrs.kind
          : null;
      return {
        bold: e.isActive("bold"),
        italic: e.isActive("italic"),
        strike: e.isActive("strike"),
        code: e.isActive("code"),
        link: e.isActive("link"),
        bulletList: e.isActive("bulletList"),
        orderedList: e.isActive("orderedList"),
        blockquote: e.isActive("blockquote"),
        codeBlock: e.isActive("codeBlock"),
        headingLevel,
        inTable: e.isActive("table"),
        canUndo: e.can().chain().undo().run(),
        canRedo: e.can().chain().redo().run(),
        runeCount: countRichDocRunes(normalized),
        activeLinkHref: typeof linkAttrs.href === "string" ? linkAttrs.href : "",
        termHighlightKind,
      };
    },
  });

  const handleToolbarKeyDown = useCallback((event: ReactKeyboardEvent<HTMLDivElement>) => {
    if (event.defaultPrevented || isImeComposingEvent(event.nativeEvent)) {
      return;
    }
    const toolbar = toolbarRef.current;
    const controls = getToolbarControls(toolbar);
    if (!toolbar || controls.length === 0) {
      return;
    }
    const currentIndex = controls.indexOf(document.activeElement as HTMLElement);
    if (currentIndex < 0) {
      return;
    }
    const rtl = getComputedStyle(toolbar).direction === "rtl";
    let nextIndex = -1;
    switch (event.key) {
      case "ArrowRight":
        nextIndex = (currentIndex + (rtl ? -1 : 1) + controls.length) % controls.length;
        break;
      case "ArrowLeft":
        nextIndex = (currentIndex + (rtl ? 1 : -1) + controls.length) % controls.length;
        break;
      case "Home":
        nextIndex = 0;
        break;
      case "End":
        nextIndex = controls.length - 1;
        break;
      default:
        return;
    }
    event.preventDefault();
    const target = controls[nextIndex];
    syncToolbarTabIndex(controls, target);
    target?.focus();
  }, []);

  const handleToolbarFocusCapture = useCallback((event: ReactFocusEvent<HTMLDivElement>) => {
    if (!(event.target instanceof HTMLElement)) {
      return;
    }
    const controls = getToolbarControls(toolbarRef.current);
    if (controls.includes(event.target)) {
      syncToolbarTabIndex(controls, event.target);
    }
  }, []);

  const openLinkBar = useCallback(() => {
    if (!editor || disabled) {
      return;
    }
    const currentHref = editorState?.activeLinkHref ?? "";
    setLinkUrl(currentHref);
    setLinkTouched(false);
    setLinkBarOpen((prev) => !prev);
  }, [disabled, editor, editorState?.activeLinkHref]);

  const closeLinkBar = useCallback(() => {
    setLinkBarOpen(false);
    setLinkTouched(false);
    editor?.commands.focus();
  }, [editor]);

  const trimmedLinkUrl = linkUrl.trim().normalize("NFC");
  const isLinkValid = trimmedLinkUrl.length > 0 && isSafeRichTextUrl(trimmedLinkUrl);
  const showLinkError = (linkTouched || trimmedLinkUrl.length > 0) && !isLinkValid;

  const applyLink = useCallback(() => {
    if (!editor || disabled) {
      return;
    }
    setLinkTouched(true);
    if (!isLinkValid) {
      return;
    }
    editor.chain().focus().extendMarkRange("link").setLink({ href: trimmedLinkUrl }).run();
    setLinkBarOpen(false);
    setLinkTouched(false);
  }, [disabled, editor, isLinkValid, trimmedLinkUrl]);

  const removeLink = useCallback(() => {
    if (!editor || disabled) {
      return;
    }
    editor.chain().focus().extendMarkRange("link").unsetLink().run();
    setLinkBarOpen(false);
    setLinkTouched(false);
  }, [disabled, editor]);

  const handleLinkInputKeyDown = useCallback(
    (event: ReactKeyboardEvent<HTMLInputElement>) => {
      if (
        isImeComposingEvent(event.nativeEvent) ||
        isImeComposingProseMirror(editor?.view ?? null)
      ) {
        return;
      }
      if (event.key === "Escape") {
        event.preventDefault();
        event.stopPropagation();
        closeLinkBar();
      } else if (event.key === "Enter") {
        event.preventDefault();
        event.stopPropagation();
        applyLink();
      }
    },
    [applyLink, closeLinkBar, editor?.view],
  );

  const headingLabel = (() => {
    switch (editorState?.headingLevel) {
      case 2:
        return t("richtext_editor.heading_h2", "Heading 2");
      case 3:
        return t("richtext_editor.heading_h3", "Heading 3");
      case 4:
        return t("richtext_editor.heading_h4", "Heading 4");
      default:
        return t("richtext_editor.heading", "Heading");
    }
  })();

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

  const renderHeadingMenuItems = () => (
    <>
      <Menu.Item
        role="menuitemradio"
        aria-checked={editorState?.headingLevel === 0}
        onClick={() => editor?.chain().focus().setParagraph().run()}
      >
        {t("richtext_editor.heading_p", "Paragraph")}
      </Menu.Item>
      <Menu.Item
        role="menuitemradio"
        aria-checked={editorState?.headingLevel === 2}
        onClick={() => editor?.chain().focus().toggleHeading({ level: 2 }).run()}
      >
        {t("richtext_editor.heading_h2", "Heading 2")}
      </Menu.Item>
      <Menu.Item
        role="menuitemradio"
        aria-checked={editorState?.headingLevel === 3}
        onClick={() => editor?.chain().focus().toggleHeading({ level: 3 }).run()}
      >
        {t("richtext_editor.heading_h3", "Heading 3")}
      </Menu.Item>
      <Menu.Item
        role="menuitemradio"
        aria-checked={editorState?.headingLevel === 4}
        onClick={() => editor?.chain().focus().toggleHeading({ level: 4 }).run()}
      >
        {t("richtext_editor.heading_h4", "Heading 4")}
      </Menu.Item>
    </>
  );

  const renderTableMenuItems = () => {
    const inTable = Boolean(editorState?.inTable);
    return (
      <>
        <Menu.Item
          icon="table"
          onClick={() =>
            editor?.chain().focus().insertTable({ rows: 2, cols: 3, withHeaderRow: true }).run()
          }
        >
          {t("richtext_editor.table_insert", "Insert table")}
        </Menu.Item>
        {inTable && (
          <>
            <Menu.Divider />
            <Menu.Item onClick={() => editor?.chain().focus().addRowAfter().run()}>
              {t("richtext_editor.table_add_row", "Add row")}
            </Menu.Item>
            <Menu.Item onClick={() => editor?.chain().focus().deleteRow().run()}>
              {t("richtext_editor.table_delete_row", "Delete row")}
            </Menu.Item>
            <Menu.Item onClick={() => editor?.chain().focus().addColumnAfter().run()}>
              {t("richtext_editor.table_add_col", "Add column")}
            </Menu.Item>
            <Menu.Item onClick={() => editor?.chain().focus().deleteColumn().run()}>
              {t("richtext_editor.table_delete_col", "Delete column")}
            </Menu.Item>
            <Menu.Divider />
            <Menu.Item
              variant="danger"
              icon="trash"
              onClick={() => editor?.chain().focus().deleteTable().run()}
            >
              {t("richtext_editor.table_delete", "Delete table")}
            </Menu.Item>
          </>
        )}
      </>
    );
  };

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

  const canUndo = Boolean(editorState?.canUndo) && !disabled;
  const canRedo = Boolean(editorState?.canRedo) && !disabled;

  const activeHighlightKind = editorState?.termHighlightKind ?? null;
  const activeHighlightOption = activeHighlightKind
    ? TERM_HIGHLIGHT_OPTIONS.find((opt) => opt.kind === activeHighlightKind)
    : undefined;
  const highlightTriggerLabel = activeHighlightOption
    ? `${t("richtext_editor.highlight", "Highlight term")}: ${t(activeHighlightOption.labelKey, activeHighlightOption.defaultLabel)}`
    : t("richtext_editor.highlight", "Highlight term");

  const inlineGroup = (
    <fieldset
      className="rte-tool-group"
      aria-label={t("richtext_editor.group_inline", "Inline formatting")}
    >
      <ToolbarButton
        icon="bold"
        label={t("richtext_editor.bold", "Bold")}
        pressed={Boolean(editorState?.bold)}
        disabled={disabled}
        onClick={() => editor?.chain().focus().toggleBold().run()}
      />
      <ToolbarButton
        icon="italic"
        label={t("richtext_editor.italic", "Italic")}
        pressed={Boolean(editorState?.italic)}
        disabled={disabled}
        onClick={() => editor?.chain().focus().toggleItalic().run()}
      />
      <ToolbarButton
        icon="strikethrough"
        label={t("richtext_editor.strike", "Strikethrough")}
        pressed={Boolean(editorState?.strike)}
        disabled={disabled}
        onClick={() => editor?.chain().focus().toggleStrike().run()}
      />
      <ToolbarButton
        icon="code"
        label={t("richtext_editor.code", "Inline code")}
        pressed={Boolean(editorState?.code)}
        disabled={disabled}
        onClick={() => editor?.chain().focus().toggleCode().run()}
      />
      <button
        type="button"
        className="rte-tool-btn"
        aria-label={t("richtext_editor.link", "Add link")}
        title={t("richtext_editor.link", "Add link")}
        aria-pressed={Boolean(editorState?.link) || linkBarOpen}
        aria-expanded={linkBarOpen}
        aria-disabled={disabled ? "true" : undefined}
        onMouseDown={keepEditorFocus}
        onClick={openLinkBar}
      >
        <Icon name="link" className="icon-sm" />
      </button>
      <Menu align="start" placement="bottom">
        <Menu.Trigger
          className="rte-tool-btn"
          aria-label={highlightTriggerLabel}
          title={highlightTriggerLabel}
          aria-pressed={Boolean(activeHighlightKind)}
          aria-disabled={disabled ? "true" : undefined}
          onMouseDown={keepEditorFocus}
          onClick={(event) => {
            if (disabled) {
              event.preventDefault();
            }
          }}
        >
          {activeHighlightOption ? (
            <span
              className="rte-highlight-icon"
              data-entity={activeHighlightOption.dataEntity}
              data-term-kind={activeHighlightOption.dataTermKind}
            >
              <Icon name={activeHighlightOption.icon} className="icon-sm" />
            </span>
          ) : (
            <Icon name="highlight" className="icon-sm" />
          )}
        </Menu.Trigger>
        <Menu.Content ariaLabel={t("richtext_editor.highlight", "Highlight term")}>
          {TERM_HIGHLIGHT_OPTIONS.map((opt) => (
            <Menu.Item
              key={opt.kind}
              role="menuitemradio"
              aria-checked={activeHighlightKind === opt.kind}
              onMouseDown={keepEditorFocus}
              onClick={() => editor?.chain().focus().toggleTermHighlight(opt.kind).run()}
            >
              <span
                className="rte-highlight-icon"
                data-entity={opt.dataEntity}
                data-term-kind={opt.dataTermKind}
              >
                <Icon name={opt.icon} className="icon-sm" />
              </span>
              {t(opt.labelKey, opt.defaultLabel)}
            </Menu.Item>
          ))}
          <Menu.Divider />
          <Menu.Item
            disabled={!activeHighlightKind}
            onMouseDown={keepEditorFocus}
            onClick={() => editor?.chain().focus().unsetTermHighlight().run()}
          >
            {t("richtext_editor.highlight_remove", "Remove highlight")}
          </Menu.Item>
        </Menu.Content>
      </Menu>
    </fieldset>
  );

  return (
    <div
      className={frameClasses}
      data-invalid={invalid ? "true" : undefined}
      data-disabled={disabled ? "true" : undefined}
    >
      <div
        ref={toolbarRef}
        className="rte-toolbar"
        role="toolbar"
        aria-label={t("richtext_editor.toolbar", "Formatting toolbar")}
        aria-controls={id}
        onKeyDown={handleToolbarKeyDown}
        onFocusCapture={handleToolbarFocusCapture}
      >
        {variant === "full" && (
          <Menu align="start" placement="bottom">
            <Menu.Trigger
              className="rte-tool-btn rte-tool-btn--label"
              aria-label={headingLabel}
              title={headingLabel}
              aria-disabled={disabled ? "true" : undefined}
              onMouseDown={keepEditorFocus}
              onClick={(event) => {
                if (disabled) {
                  event.preventDefault();
                }
              }}
            >
              <Icon name="heading" className="icon-sm" />
              <span className="rte-tool-short">
                {editorState?.headingLevel ? `H${editorState.headingLevel}` : "P"}
              </span>
              <Icon name="chevron-down" className="icon-sm" />
            </Menu.Trigger>
            <Menu.Content ariaLabel={t("richtext_editor.heading", "Heading")}>
              {renderHeadingMenuItems()}
            </Menu.Content>
          </Menu>
        )}

        {variant === "full" && inlineGroup}

        {variant === "full" ? (
          <>
            <fieldset
              className="rte-tool-group"
              aria-label={t("richtext_editor.group_blocks", "Blocks")}
            >
              <ToolbarButton
                icon="list"
                label={t("richtext_editor.bullet_list", "Bullet list")}
                pressed={Boolean(editorState?.bulletList)}
                disabled={disabled}
                onClick={() => editor?.chain().focus().toggleBulletList().run()}
              />
              <ToolbarButton
                icon="list-ordered"
                label={t("richtext_editor.ordered_list", "Numbered list")}
                pressed={Boolean(editorState?.orderedList)}
                disabled={disabled}
                onClick={() => editor?.chain().focus().toggleOrderedList().run()}
              />
              <ToolbarButton
                icon="quote"
                label={t("richtext_editor.blockquote", "Blockquote")}
                pressed={Boolean(editorState?.blockquote)}
                disabled={disabled}
                onClick={() => editor?.chain().focus().toggleBlockquote().run()}
              />
              <ToolbarButton
                icon="code-block"
                label={t("richtext_editor.code_block", "Code block")}
                pressed={Boolean(editorState?.codeBlock)}
                disabled={disabled}
                onClick={() => editor?.chain().focus().toggleCodeBlock().run()}
              />
              <ToolbarButton
                icon="horizontal-rule"
                label={t("richtext_editor.horizontal_rule", "Horizontal rule")}
                disabled={disabled}
                onClick={() => editor?.chain().focus().setHorizontalRule().run()}
              />
              <Menu align="start" placement="bottom">
                <Menu.Trigger
                  className="rte-tool-btn"
                  aria-label={t("richtext_editor.table", "Table")}
                  title={t("richtext_editor.table", "Table")}
                  aria-pressed={Boolean(editorState?.inTable)}
                  aria-disabled={disabled ? "true" : undefined}
                  onMouseDown={keepEditorFocus}
                  onClick={(event) => {
                    if (disabled) {
                      event.preventDefault();
                    }
                  }}
                >
                  <Icon name="table" className="icon-sm" />
                </Menu.Trigger>
                <Menu.Content ariaLabel={t("richtext_editor.table", "Table")}>
                  {renderTableMenuItems()}
                </Menu.Content>
              </Menu>
            </fieldset>

            <fieldset
              className="rte-tool-group rte-tool-group--end"
              aria-label={t("richtext_editor.group_history", "History")}
            >
              <ToolbarButton
                icon="undo"
                label={t("richtext_editor.undo", "Undo")}
                disabled={!canUndo}
                onClick={() => editor?.chain().focus().undo().run()}
              />
              <ToolbarButton
                icon="redo"
                label={t("richtext_editor.redo", "Redo")}
                disabled={!canRedo}
                onClick={() => editor?.chain().focus().redo().run()}
              />
            </fieldset>
          </>
        ) : (
          <>
            <div className="rte-toolbar-scroll">
              {inlineGroup}
              <ToolbarButton
                icon="list"
                label={t("richtext_editor.bullet_list", "Bullet list")}
                pressed={Boolean(editorState?.bulletList)}
                disabled={disabled}
                onClick={() => editor?.chain().focus().toggleBulletList().run()}
              />
            </div>
            <Menu align="end" placement="bottom" className="rte-toolbar-pin">
              <Menu.Trigger
                className="rte-tool-btn"
                aria-label={t("richtext_editor.more_formatting", "More formatting")}
                title={t("richtext_editor.more_formatting", "More formatting")}
                aria-disabled={disabled ? "true" : undefined}
                onMouseDown={keepEditorFocus}
                onClick={(event) => {
                  if (disabled) {
                    event.preventDefault();
                  }
                }}
              >
                <Icon name="ellipsis-vertical" className="icon-sm" />
              </Menu.Trigger>
              <Menu.Content
                ariaLabel={t("richtext_editor.more_formatting", "More formatting")}
                className="rte-overflow-menu"
              >
                {renderHeadingMenuItems()}
                <Menu.Divider />
                <Menu.Item
                  icon="list-ordered"
                  role="menuitemcheckbox"
                  aria-checked={Boolean(editorState?.orderedList)}
                  onClick={() => editor?.chain().focus().toggleOrderedList().run()}
                >
                  {t("richtext_editor.ordered_list", "Numbered list")}
                </Menu.Item>
                <Menu.Item
                  icon="quote"
                  role="menuitemcheckbox"
                  aria-checked={Boolean(editorState?.blockquote)}
                  onClick={() => editor?.chain().focus().toggleBlockquote().run()}
                >
                  {t("richtext_editor.blockquote", "Blockquote")}
                </Menu.Item>
                <Menu.Item
                  icon="code-block"
                  role="menuitemcheckbox"
                  aria-checked={Boolean(editorState?.codeBlock)}
                  onClick={() => editor?.chain().focus().toggleCodeBlock().run()}
                >
                  {t("richtext_editor.code_block", "Code block")}
                </Menu.Item>
                <Menu.Item
                  icon="horizontal-rule"
                  onClick={() => editor?.chain().focus().setHorizontalRule().run()}
                >
                  {t("richtext_editor.horizontal_rule", "Horizontal rule")}
                </Menu.Item>
                <Menu.Divider />
                {renderTableMenuItems()}
                <Menu.Divider />
                <Menu.Item
                  icon="undo"
                  disabled={!canUndo}
                  onClick={() => editor?.chain().focus().undo().run()}
                >
                  {t("richtext_editor.undo", "Undo")}
                </Menu.Item>
                <Menu.Item
                  icon="redo"
                  disabled={!canRedo}
                  onClick={() => editor?.chain().focus().redo().run()}
                >
                  {t("richtext_editor.redo", "Redo")}
                </Menu.Item>
              </Menu.Content>
            </Menu>
          </>
        )}
      </div>

      {linkBarOpen && (
        <fieldset className="rte-link-bar" aria-label={t("richtext_editor.link", "Add link")}>
          <label htmlFor={linkInputId} className="visually-hidden">
            {t("richtext_editor.link_url_label", "Link URL")}
          </label>
          <div className="rte-link-bar-row">
            <input
              ref={linkInputRef}
              id={linkInputId}
              type="text"
              inputMode="url"
              className="field-control rte-link-input"
              value={linkUrl}
              placeholder={t(
                "richtext_editor.link_url_placeholder",
                "https://example.com or /lexicon/kanji/…",
              )}
              aria-invalid={showLinkError || undefined}
              aria-describedby={showLinkError ? linkErrorId : undefined}
              onChange={(event) => {
                setLinkUrl(event.target.value);
                if (!linkTouched && event.target.value.length > 0) {
                  setLinkTouched(true);
                }
              }}
              onKeyDown={handleLinkInputKeyDown}
            />
            <div className="rte-link-actions">
              <button
                type="button"
                className="btn btn-secondary rte-link-btn"
                disabled={!isLinkValid}
                onClick={applyLink}
              >
                {t("richtext_editor.link_apply", "Apply")}
              </button>
              {editorState?.link && (
                <button type="button" className="btn btn-ghost rte-link-btn" onClick={removeLink}>
                  <Icon name="unlink" className="icon-sm" />
                  <span>{t("richtext_editor.unlink", "Remove link")}</span>
                </button>
              )}
              <button type="button" className="btn btn-ghost rte-link-btn" onClick={closeLinkBar}>
                {t("richtext_editor.link_cancel", "Cancel")}
              </button>
            </div>
          </div>
          {showLinkError && (
            <p id={linkErrorId} className="field-error" role="alert">
              <Icon name="alert" className="icon-sm" />
              <span>
                {t(
                  "richtext_editor.link_invalid",
                  "Enter a valid http://, https://, mailto:, or relative / URL.",
                )}
              </span>
            </p>
          )}
        </fieldset>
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
