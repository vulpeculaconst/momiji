import type { RichDocCalloutTone, RichDocTermHighlightKind } from "@momiji/core/richtext";
import type { MouseEvent as ReactMouseEvent } from "react";
import { Icon, type IconName } from "../Icon/Icon";

const TOOLBAR_CONTROL_SELECTOR =
  'button.rte-tool-btn:not([data-rte-skip-roving="true"]), [role="button"].rte-tool-btn:not([data-rte-skip-roving="true"])';

export function getToolbarControls(toolbar: HTMLElement | null): HTMLElement[] {
  if (!toolbar) {
    return [];
  }
  return Array.from(toolbar.querySelectorAll<HTMLElement>(TOOLBAR_CONTROL_SELECTOR)).filter(
    (el) => !el.closest('[role="menu"]'),
  );
}

export function syncToolbarTabIndex(controls: HTMLElement[], active: HTMLElement | undefined) {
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
export function closeOpenToolbarMenu(toolbar: HTMLElement | null): boolean {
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

export function keepEditorFocus(event: ReactMouseEvent<HTMLButtonElement>) {
  event.preventDefault();
}

export interface TermHighlightOption {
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

export const TERM_HIGHLIGHT_OPTIONS: readonly TermHighlightOption[] = [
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

export interface CalloutOption {
  readonly tone: RichDocCalloutTone;
  readonly icon: IconName;
  readonly labelKey:
    | "richtext_editor.callout_note"
    | "richtext_editor.callout_tip"
    | "richtext_editor.callout_warning";
  readonly defaultLabel: string;
}

export const CALLOUT_OPTIONS: readonly CalloutOption[] = [
  {
    tone: "note",
    icon: "info",
    labelKey: "richtext_editor.callout_note",
    defaultLabel: "Note",
  },
  {
    tone: "tip",
    icon: "check",
    labelKey: "richtext_editor.callout_tip",
    defaultLabel: "Tip",
  },
  {
    tone: "warning",
    icon: "alert",
    labelKey: "richtext_editor.callout_warning",
    defaultLabel: "Warning",
  },
];

export interface ToolbarButtonProps {
  icon: IconName;
  label: string;
  pressed?: boolean;
  disabled?: boolean;
  onClick: () => void;
}

export function ToolbarButton({
  icon,
  label,
  pressed,
  disabled = false,
  onClick,
}: ToolbarButtonProps) {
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
