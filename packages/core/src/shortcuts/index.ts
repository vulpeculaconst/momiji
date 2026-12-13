export type ShortcutPlatform = "apple" | "other";

export type ShortcutScope = "global" | "dialog" | "lexicon" | "study";

export interface ShortcutKeyEventLike {
  key: string;
  code?: string;
  ctrlKey?: boolean;
  metaKey?: boolean;
  altKey?: boolean;
  shiftKey?: boolean;
  isComposing?: boolean;
  keyCode?: number;
  defaultPrevented?: boolean;
}

export interface ParsedShortcutBinding {
  key: string;
  displayKey: string;
  mod: boolean;
  ctrl: boolean;
  meta: boolean;
  alt: boolean;
  shift: boolean;
}

export interface ShortcutDefinition {
  id: string;
  binding: string;
  scope: ShortcutScope;
  descriptionKey?: string;
  allowInInput?: boolean;
}

const APPLE_PLATFORM_RE = /mac|iphone|ipad|ipod|ios/i;

const KEY_ALIASES: Readonly<Record<string, { key: string; displayKey: string }>> = {
  space: { key: " ", displayKey: "Space" },
  spacebar: { key: " ", displayKey: "Space" },
  " ": { key: " ", displayKey: "Space" },
  esc: { key: "escape", displayKey: "Esc" },
  escape: { key: "escape", displayKey: "Esc" },
  enter: { key: "enter", displayKey: "Enter" },
  return: { key: "enter", displayKey: "Enter" },
  tab: { key: "tab", displayKey: "Tab" },
  backspace: { key: "backspace", displayKey: "Backspace" },
  delete: { key: "delete", displayKey: "Delete" },
  arrowup: { key: "arrowup", displayKey: "↑" },
  arrowdown: { key: "arrowdown", displayKey: "↓" },
  arrowleft: { key: "arrowleft", displayKey: "←" },
  arrowright: { key: "arrowright", displayKey: "→" },
};

const MODIFIER_NAMES = new Set([
  "mod",
  "ctrl",
  "control",
  "meta",
  "cmd",
  "command",
  "alt",
  "option",
  "opt",
  "shift",
]);

function normalizeBindingKey(rawKey: string): { key: string; displayKey: string } {
  const lower = rawKey.toLowerCase();
  const alias = KEY_ALIASES[lower];
  if (alias) {
    return alias;
  }
  if (rawKey.length === 1) {
    return {
      key: lower,
      displayKey: /^[a-z]$/i.test(rawKey) ? rawKey.toUpperCase() : rawKey,
    };
  }
  return {
    key: lower,
    displayKey: rawKey,
  };
}

function normalizeEventKey(rawKey: string): string {
  const lower = rawKey.toLowerCase();
  const alias = KEY_ALIASES[lower];
  if (alias) {
    return alias.key;
  }
  return lower;
}

export function detectShortcutPlatform(platformOrUA: string | undefined): ShortcutPlatform {
  if (!platformOrUA) {
    return "other";
  }
  return APPLE_PLATFORM_RE.test(platformOrUA) ? "apple" : "other";
}

export function parseShortcutBinding(binding: string): ParsedShortcutBinding {
  const trimmed = binding.trim();
  if (!trimmed) {
    throw new Error("Shortcut binding must not be empty.");
  }

  let rawKey: string;
  let modifierParts: string[];

  if (trimmed === "+") {
    rawKey = "+";
    modifierParts = [];
  } else if (trimmed.endsWith("++")) {
    rawKey = "+";
    const prefix = trimmed.slice(0, -2);
    modifierParts = prefix ? prefix.split("+").map((part) => part.trim()) : [];
    if (modifierParts.some((part) => part.length === 0)) {
      throw new Error(`Invalid shortcut binding: "${binding}"`);
    }
  } else {
    const parts = trimmed.split("+").map((part) => part.trim());
    if (parts.some((part) => part.length === 0)) {
      throw new Error(`Invalid shortcut binding: "${binding}"`);
    }
    rawKey = parts[parts.length - 1] ?? "";
    modifierParts = parts.slice(0, -1);
  }

  if (!rawKey || MODIFIER_NAMES.has(rawKey.toLowerCase())) {
    throw new Error(`Shortcut binding is missing a key: "${binding}"`);
  }

  let mod = false;
  let ctrl = false;
  let meta = false;
  let alt = false;
  let shift = false;

  for (const part of modifierParts) {
    switch (part.toLowerCase()) {
      case "mod":
        mod = true;
        break;
      case "ctrl":
      case "control":
        ctrl = true;
        break;
      case "meta":
      case "cmd":
      case "command":
        meta = true;
        break;
      case "alt":
      case "option":
      case "opt":
        alt = true;
        break;
      case "shift":
        shift = true;
        break;
      default:
        throw new Error(`Unknown shortcut modifier "${part}" in "${binding}"`);
    }
  }

  const normalized = normalizeBindingKey(rawKey);
  return {
    key: normalized.key,
    displayKey: normalized.displayKey,
    mod,
    ctrl,
    meta,
    alt,
    shift,
  };
}

export function isImeComposingEvent(event: ShortcutKeyEventLike): boolean {
  return Boolean(event.isComposing) || event.keyCode === 229;
}

export function matchesShortcutEvent(
  binding: string | ParsedShortcutBinding,
  event: ShortcutKeyEventLike,
  platform: ShortcutPlatform,
): boolean {
  if (event.defaultPrevented || isImeComposingEvent(event)) {
    return false;
  }

  const parsed = typeof binding === "string" ? parseShortcutBinding(binding) : binding;

  const expectedMeta = parsed.meta || (parsed.mod && platform === "apple");
  const expectedCtrl = parsed.ctrl || (parsed.mod && platform !== "apple");
  const expectedAlt = parsed.alt;
  const expectedShift = parsed.shift;

  if (
    Boolean(event.metaKey) !== expectedMeta ||
    Boolean(event.ctrlKey) !== expectedCtrl ||
    Boolean(event.altKey) !== expectedAlt ||
    Boolean(event.shiftKey) !== expectedShift
  ) {
    return false;
  }

  return normalizeEventKey(event.key) === parsed.key;
}

export function formatShortcutHint(binding: string, platform: ShortcutPlatform): string {
  const parsed = parseShortcutBinding(binding);

  if (platform === "apple") {
    let prefix = "";
    if (parsed.ctrl) {
      prefix += "⌃";
    }
    if (parsed.alt) {
      prefix += "⌥";
    }
    if (parsed.shift) {
      prefix += "⇧";
    }
    if (parsed.meta || parsed.mod) {
      prefix += "⌘";
    }
    return `${prefix}${parsed.displayKey}`;
  }

  const parts: string[] = [];
  if (parsed.ctrl || parsed.mod) {
    parts.push("Ctrl");
  }
  if (parsed.alt) {
    parts.push("Alt");
  }
  if (parsed.shift) {
    parts.push("Shift");
  }
  if (parsed.meta) {
    parts.push("Meta");
  }
  parts.push(parsed.displayKey);
  return parts.join("+");
}
