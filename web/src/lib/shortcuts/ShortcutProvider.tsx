import {
  detectShortcutPlatform,
  isImeComposingEvent,
  matchesShortcutEvent,
  type ShortcutDefinition,
  type ShortcutPlatform,
  type ShortcutScope,
} from "@momiji/core/shortcuts";
import {
  createContext,
  type ReactNode,
  type RefObject,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
} from "react";

export interface WebShortcutDefinition extends ShortcutDefinition {
  handler: (event: KeyboardEvent) => void;
  allowInInputs?: boolean;
  allowInDialog?: boolean;
  enabled?: boolean;
  preventDefault?: boolean;
}

export interface RegisteredShortcutInfo {
  id: string;
  binding: string;
  scope: ShortcutScope;
  descriptionKey?: string;
  allowInInputs: boolean;
  allowInDialog: boolean;
}

interface InternalRegisteredShortcut extends RegisteredShortcutInfo {
  handlerRef: RefObject<(event: KeyboardEvent) => void>;
  preventDefault: boolean;
}

interface ShortcutContextValue {
  platform: ShortcutPlatform;
  register: (entry: InternalRegisteredShortcut) => void;
  unregister: (id: string, entry: InternalRegisteredShortcut) => void;
}

const SCOPE_PRIORITY: Readonly<Record<ShortcutScope, number>> = {
  dialog: 0,
  study: 1,
  lexicon: 2,
  global: 3,
};

const ShortcutContext = createContext<ShortcutContextValue | null>(null);
const RegisteredShortcutsContext = createContext<readonly RegisteredShortcutInfo[]>([]);

function detectCurrentPlatform(): ShortcutPlatform {
  if (typeof navigator === "undefined") {
    return "other";
  }
  const navWithUaData = navigator as Navigator & {
    userAgentData?: { platform?: string };
  };
  return detectShortcutPlatform(
    navWithUaData.userAgentData?.platform || navigator.platform || navigator.userAgent,
  );
}

function isEditableElement(el: Element | null): boolean {
  if (!el) {
    return false;
  }
  const tag = el.tagName;
  if (tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT") {
    return true;
  }
  if (el instanceof HTMLElement && el.isContentEditable) {
    return true;
  }
  return Boolean(el.closest('[contenteditable="true"], [contenteditable=""]'));
}

function buildSnapshot(
  registry: ReadonlyMap<string, InternalRegisteredShortcut>,
): RegisteredShortcutInfo[] {
  return Array.from(
    registry.values(),
    ({ id, binding, scope, descriptionKey, allowInInputs, allowInDialog }) => ({
      id,
      binding,
      scope,
      descriptionKey,
      allowInInputs,
      allowInDialog,
    }),
  );
}

export function ShortcutProvider({
  children,
  platform: platformOverride,
}: {
  children: ReactNode;
  platform?: ShortcutPlatform;
}) {
  const platform = useMemo(
    () => platformOverride ?? detectCurrentPlatform(),
    [platformOverride],
  );
  const registryRef = useRef(new Map<string, InternalRegisteredShortcut>());
  const [snapshot, setSnapshot] = useState<RegisteredShortcutInfo[]>([]);

  const register = useCallback((entry: InternalRegisteredShortcut) => {
    registryRef.current.set(entry.id, entry);
    setSnapshot(buildSnapshot(registryRef.current));
  }, []);

  const unregister = useCallback((id: string, entry: InternalRegisteredShortcut) => {
    if (registryRef.current.get(id) === entry) {
      registryRef.current.delete(id);
      setSnapshot(buildSnapshot(registryRef.current));
    }
  }, []);

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.defaultPrevented || isImeComposingEvent(event)) {
        return;
      }

      const targetEl = event.target instanceof Element ? event.target : null;
      const activeEl = document.activeElement instanceof Element ? document.activeElement : null;
      const inInput = isEditableElement(targetEl) || isEditableElement(activeEl);
      const hasOpenDialog = Boolean(document.querySelector("dialog[open]"));

      const entries = Array.from(registryRef.current.values()).sort(
        (a, b) => SCOPE_PRIORITY[a.scope] - SCOPE_PRIORITY[b.scope],
      );

      for (const entry of entries) {
        if (hasOpenDialog && entry.scope !== "dialog" && !entry.allowInDialog) {
          continue;
        }
        if (inInput && !entry.allowInInputs) {
          continue;
        }
        if (!matchesShortcutEvent(entry.binding, event, platform)) {
          continue;
        }
        if (entry.preventDefault) {
          event.preventDefault();
        }
        entry.handlerRef.current(event);
        break;
      }
    };

    window.addEventListener("keydown", onKeyDown);
    return () => {
      window.removeEventListener("keydown", onKeyDown);
    };
  }, [platform]);

  const contextValue = useMemo<ShortcutContextValue>(
    () => ({ platform, register, unregister }),
    [platform, register, unregister],
  );

  return (
    <ShortcutContext.Provider value={contextValue}>
      <RegisteredShortcutsContext.Provider value={snapshot}>
        {children}
      </RegisteredShortcutsContext.Provider>
    </ShortcutContext.Provider>
  );
}

export function useShortcut(definition: WebShortcutDefinition): void {
  const ctx = useContext(ShortcutContext);
  const handlerRef = useRef(definition.handler);
  handlerRef.current = definition.handler;

  const allowInInputs = Boolean(definition.allowInInputs ?? definition.allowInInput);
  const allowInDialog = Boolean(definition.allowInDialog);
  const enabled = definition.enabled ?? true;
  const preventDefault = definition.preventDefault ?? true;

  useEffect(() => {
    if (!ctx || !enabled) {
      return;
    }

    const entry: InternalRegisteredShortcut = {
      id: definition.id,
      binding: definition.binding,
      scope: definition.scope,
      descriptionKey: definition.descriptionKey,
      allowInInputs,
      allowInDialog,
      preventDefault,
      handlerRef,
    };

    ctx.register(entry);
    return () => {
      ctx.unregister(definition.id, entry);
    };
  }, [
    ctx,
    enabled,
    definition.id,
    definition.binding,
    definition.scope,
    definition.descriptionKey,
    allowInInputs,
    allowInDialog,
    preventDefault,
  ]);
}

export function useRegisteredShortcuts(): readonly RegisteredShortcutInfo[] {
  return useContext(RegisteredShortcutsContext);
}

export function useShortcutPlatform(): ShortcutPlatform {
  const ctx = useContext(ShortcutContext);
  return ctx?.platform ?? detectCurrentPlatform();
}
