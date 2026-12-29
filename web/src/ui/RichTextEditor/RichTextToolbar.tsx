import type { RichDocCalloutTone, RichDocTermHighlightKind } from "@momiji/core/richtext";
import { isImeComposingEvent } from "@momiji/core/shortcuts";
import type { Editor } from "@tiptap/react";
import {
  type FocusEvent as ReactFocusEvent,
  type KeyboardEvent as ReactKeyboardEvent,
  type RefObject,
  useCallback,
  useLayoutEffect,
} from "react";
import { useTranslation } from "react-i18next";
import { Icon } from "../Icon/Icon";
import { Menu } from "../Menu/Menu";
import type { RichTextEditorVariant } from "./RichTextEditor";
import {
  CALLOUT_OPTIONS,
  getToolbarControls,
  keepEditorFocus,
  syncToolbarTabIndex,
  TERM_HIGHLIGHT_OPTIONS,
  ToolbarButton,
} from "./toolbarUtils";

export interface RichTextToolbarState {
  bold: boolean;
  italic: boolean;
  strike: boolean;
  code: boolean;
  link: boolean;
  ruby: boolean;
  bulletList: boolean;
  orderedList: boolean;
  blockquote: boolean;
  codeBlock: boolean;
  headingLevel: 0 | 2 | 3 | 4;
  inTable: boolean;
  canUndo: boolean;
  canRedo: boolean;
  termHighlightKind: RichDocTermHighlightKind | null;
  calloutTone: RichDocCalloutTone | null;
}

export interface RichTextToolbarProps {
  toolbarRef: RefObject<HTMLDivElement | null>;
  editor: Editor | null;
  editorId?: string;
  variant: RichTextEditorVariant;
  disabled: boolean;
  state: RichTextToolbarState;
  linkBarOpen: boolean;
  rubyBarOpen: boolean;
  calloutTitleBarOpen: boolean;
  onToggleLinkBar: () => void;
  onToggleRubyBar: () => void;
  onOpenCalloutTitleBar: () => void;
}

const SUPPORTS_FOCUSGROUP =
  typeof HTMLElement !== "undefined" && "focusGroup" in HTMLElement.prototype;

export function RichTextToolbar({
  toolbarRef,
  editor,
  editorId,
  variant,
  disabled,
  state,
  linkBarOpen,
  rubyBarOpen,
  calloutTitleBarOpen,
  onToggleLinkBar,
  onToggleRubyBar,
  onOpenCalloutTitleBar,
}: RichTextToolbarProps) {
  const { t } = useTranslation("common");

  // Initialize roving tabindex fallback only when native focusgroup is unavailable.
  useLayoutEffect(() => {
    if (SUPPORTS_FOCUSGROUP || !variant || disabled === undefined) {
      return;
    }
    const controls = getToolbarControls(toolbarRef.current);
    if (controls.length === 0) {
      return;
    }
    const active =
      controls.find((el) => el === document.activeElement) ??
      controls.find((el) => el.tabIndex === 0) ??
      controls[0];
    syncToolbarTabIndex(controls, active);
  }, [disabled, toolbarRef, variant]);

  const handleToolbarKeyDown = useCallback(
    (event: ReactKeyboardEvent<HTMLDivElement>) => {
      if (SUPPORTS_FOCUSGROUP || event.defaultPrevented || isImeComposingEvent(event.nativeEvent)) {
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
    },
    [toolbarRef],
  );

  const handleToolbarFocusCapture = useCallback(
    (event: ReactFocusEvent<HTMLDivElement>) => {
      if (SUPPORTS_FOCUSGROUP || !(event.target instanceof HTMLElement)) {
        return;
      }
      const controls = getToolbarControls(toolbarRef.current);
      if (controls.includes(event.target)) {
        syncToolbarTabIndex(controls, event.target);
      }
    },
    [toolbarRef],
  );

  const headingLabel = (() => {
    switch (state.headingLevel) {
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

  const renderHeadingMenuItems = () => (
    <>
      <Menu.Item
        role="menuitemradio"
        aria-checked={state.headingLevel === 0}
        onClick={() => editor?.chain().focus().setParagraph().run()}
      >
        {t("richtext_editor.heading_p", "Paragraph")}
      </Menu.Item>
      <Menu.Item
        role="menuitemradio"
        aria-checked={state.headingLevel === 2}
        onClick={() => editor?.chain().focus().toggleHeading({ level: 2 }).run()}
      >
        {t("richtext_editor.heading_h2", "Heading 2")}
      </Menu.Item>
      <Menu.Item
        role="menuitemradio"
        aria-checked={state.headingLevel === 3}
        onClick={() => editor?.chain().focus().toggleHeading({ level: 3 }).run()}
      >
        {t("richtext_editor.heading_h3", "Heading 3")}
      </Menu.Item>
      <Menu.Item
        role="menuitemradio"
        aria-checked={state.headingLevel === 4}
        onClick={() => editor?.chain().focus().toggleHeading({ level: 4 }).run()}
      >
        {t("richtext_editor.heading_h4", "Heading 4")}
      </Menu.Item>
    </>
  );

  const renderTableMenuItems = () => (
    <>
      <Menu.Item
        icon="table"
        onClick={() =>
          editor?.chain().focus().insertTable({ rows: 2, cols: 3, withHeaderRow: true }).run()
        }
      >
        {t("richtext_editor.table_insert", "Insert table")}
      </Menu.Item>
      {state.inTable && (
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

  const canUndo = state.canUndo && !disabled;
  const canRedo = state.canRedo && !disabled;

  const activeHighlightKind = state.termHighlightKind;
  const activeHighlightOption = activeHighlightKind
    ? TERM_HIGHLIGHT_OPTIONS.find((opt) => opt.kind === activeHighlightKind)
    : undefined;
  const highlightTriggerLabel = activeHighlightOption
    ? `${t("richtext_editor.highlight", "Highlight term")}: ${t(activeHighlightOption.labelKey, activeHighlightOption.defaultLabel)}`
    : t("richtext_editor.highlight", "Highlight term");

  const activeCalloutTone = state.calloutTone;
  const activeCalloutOption = activeCalloutTone
    ? CALLOUT_OPTIONS.find((opt) => opt.tone === activeCalloutTone)
    : undefined;
  const calloutTriggerLabel = activeCalloutOption
    ? `${t("richtext_editor.callout", "Callout")}: ${t(activeCalloutOption.labelKey, activeCalloutOption.defaultLabel)}`
    : t("richtext_editor.callout", "Callout");

  const renderCalloutMenuItems = () => (
    <fieldset className="rte-menu-group" aria-label={t("richtext_editor.callout", "Callout")}>
      {CALLOUT_OPTIONS.map((opt) => (
        <Menu.Item
          key={opt.tone}
          role="menuitemradio"
          aria-checked={activeCalloutTone === opt.tone}
          disabled={state.inTable && !activeCalloutTone}
          onMouseDown={keepEditorFocus}
          onClick={() => editor?.chain().focus().toggleCallout(opt.tone).run()}
        >
          <span className="rte-callout-icon" data-callout-tone={opt.tone}>
            <Icon name={opt.icon} className="icon-sm" />
          </span>
          {t(opt.labelKey, opt.defaultLabel)}
        </Menu.Item>
      ))}
      <Menu.Divider />
      <Menu.Item
        disabled={!activeCalloutTone}
        onMouseDown={keepEditorFocus}
        onClick={onOpenCalloutTitleBar}
      >
        {t("richtext_editor.callout_edit_title", "Edit title…")}
      </Menu.Item>
      <Menu.Item
        disabled={!activeCalloutTone}
        onMouseDown={keepEditorFocus}
        onClick={() => editor?.chain().focus().unsetCallout().run()}
      >
        {t("richtext_editor.callout_remove", "Remove callout")}
      </Menu.Item>
    </fieldset>
  );

  const inlineGroup = (
    <fieldset
      className="rte-tool-group"
      aria-label={t("richtext_editor.group_inline", "Inline formatting")}
    >
      <ToolbarButton
        icon="bold"
        label={t("richtext_editor.bold", "Bold")}
        pressed={state.bold}
        disabled={disabled}
        onClick={() => editor?.chain().focus().toggleBold().run()}
      />
      <ToolbarButton
        icon="italic"
        label={t("richtext_editor.italic", "Italic")}
        pressed={state.italic}
        disabled={disabled}
        onClick={() => editor?.chain().focus().toggleItalic().run()}
      />
      <ToolbarButton
        icon="strikethrough"
        label={t("richtext_editor.strike", "Strikethrough")}
        pressed={state.strike}
        disabled={disabled}
        onClick={() => editor?.chain().focus().toggleStrike().run()}
      />
      <ToolbarButton
        icon="code"
        label={t("richtext_editor.code", "Inline code")}
        pressed={state.code}
        disabled={disabled}
        onClick={() => editor?.chain().focus().toggleCode().run()}
      />
      <button
        type="button"
        className="rte-tool-btn"
        aria-label={t("richtext_editor.link", "Add link")}
        title={t("richtext_editor.link", "Add link")}
        aria-pressed={state.link || linkBarOpen}
        aria-expanded={linkBarOpen}
        aria-disabled={disabled ? "true" : undefined}
        onMouseDown={keepEditorFocus}
        onClick={onToggleLinkBar}
      >
        <Icon name="link" className="icon-sm" />
      </button>
      <button
        type="button"
        className="rte-tool-btn"
        aria-label={t("richtext_editor.ruby", "Furigana")}
        title={t("richtext_editor.ruby", "Furigana")}
        aria-pressed={state.ruby || rubyBarOpen}
        aria-expanded={rubyBarOpen}
        aria-disabled={disabled || state.codeBlock ? "true" : undefined}
        onMouseDown={keepEditorFocus}
        onClick={() => {
          if (!disabled && !state.codeBlock) {
            onToggleRubyBar();
          }
        }}
      >
        <Icon name="ruby" className="icon-sm" />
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
      ref={toolbarRef}
      className="rte-toolbar"
      role="toolbar"
      aria-label={t("richtext_editor.toolbar", "Formatting toolbar")}
      aria-controls={editorId}
      onKeyDown={handleToolbarKeyDown}
      onFocusCapture={handleToolbarFocusCapture}
      {...({ focusgroup: "toolbar wrap" } as Record<string, string>)}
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
              {state.headingLevel ? `H${state.headingLevel}` : "P"}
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
              pressed={state.bulletList}
              disabled={disabled}
              onClick={() => editor?.chain().focus().toggleBulletList().run()}
            />
            <ToolbarButton
              icon="list-ordered"
              label={t("richtext_editor.ordered_list", "Numbered list")}
              pressed={state.orderedList}
              disabled={disabled}
              onClick={() => editor?.chain().focus().toggleOrderedList().run()}
            />
            <ToolbarButton
              icon="quote"
              label={t("richtext_editor.blockquote", "Blockquote")}
              pressed={state.blockquote}
              disabled={disabled}
              onClick={() => editor?.chain().focus().toggleBlockquote().run()}
            />
            <Menu align="start" placement="bottom">
              <Menu.Trigger
                className="rte-tool-btn"
                aria-label={calloutTriggerLabel}
                title={calloutTriggerLabel}
                aria-pressed={Boolean(activeCalloutTone) || calloutTitleBarOpen}
                aria-disabled={
                  disabled || (state.inTable && !activeCalloutTone) ? "true" : undefined
                }
                onMouseDown={keepEditorFocus}
                onClick={(event) => {
                  if (disabled || (state.inTable && !activeCalloutTone)) {
                    event.preventDefault();
                  }
                }}
              >
                {activeCalloutOption ? (
                  <span className="rte-callout-icon" data-callout-tone={activeCalloutOption.tone}>
                    <Icon name={activeCalloutOption.icon} className="icon-sm" />
                  </span>
                ) : (
                  <Icon name="callout" className="icon-sm" />
                )}
              </Menu.Trigger>
              <Menu.Content ariaLabel={t("richtext_editor.callout", "Callout")}>
                {renderCalloutMenuItems()}
              </Menu.Content>
            </Menu>
            <ToolbarButton
              icon="code-block"
              label={t("richtext_editor.code_block", "Code block")}
              pressed={state.codeBlock}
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
                aria-pressed={state.inTable}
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
              pressed={state.bulletList}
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
              <fieldset
                className="rte-menu-group"
                aria-label={t("richtext_editor.heading", "Heading")}
              >
                {renderHeadingMenuItems()}
              </fieldset>
              <Menu.Divider />
              <Menu.Item
                icon="list-ordered"
                role="menuitemcheckbox"
                aria-checked={state.orderedList}
                onClick={() => editor?.chain().focus().toggleOrderedList().run()}
              >
                {t("richtext_editor.ordered_list", "Numbered list")}
              </Menu.Item>
              <Menu.Item
                icon="quote"
                role="menuitemcheckbox"
                aria-checked={state.blockquote}
                onClick={() => editor?.chain().focus().toggleBlockquote().run()}
              >
                {t("richtext_editor.blockquote", "Blockquote")}
              </Menu.Item>
              <Menu.Item
                icon="code-block"
                role="menuitemcheckbox"
                aria-checked={state.codeBlock}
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
              {renderCalloutMenuItems()}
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
  );
}
