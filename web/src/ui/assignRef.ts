import type { Ref } from "react";

export function assignRef<T>(ref: Ref<T> | undefined, node: T | null): undefined | (() => void) {
  if (typeof ref === "function") {
    const cleanup = ref(node);
    return typeof cleanup === "function" ? cleanup : undefined;
  }
  if (ref) {
    ref.current = node;
  }
  return undefined;
}
