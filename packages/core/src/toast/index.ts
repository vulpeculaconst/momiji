export type ToastLevel = "info" | "success" | "error";

export const AUTO_DISMISS_MS = 5000;
export const RESUME_MIN_MS = 1000;
export const MAX_ACTIVE_TOASTS = 4;

export interface ToastRecord {
  id: string;
  message: string;
  level: ToastLevel;
  closing: boolean;
}

export function normalizeToastMessage(message: string): string | null {
  const trimmed = message.trim();
  return trimmed.length > 0 ? trimmed : null;
}

export function enqueueToast<T extends ToastRecord>(
  queue: readonly T[],
  item: T,
  maxActive = MAX_ACTIVE_TOASTS,
): { next: T[]; evicted: T[] } {
  const limit = Math.max(1, maxActive);
  const overflow = queue.length >= limit ? queue.length - limit + 1 : 0;
  const evicted = overflow > 0 ? queue.slice(0, overflow) : [];
  const kept = overflow > 0 ? queue.slice(overflow) : queue.slice();
  return {
    next: [...kept, item],
    evicted,
  };
}

export function markToastClosing<T extends ToastRecord>(
  queue: readonly T[],
  id: string,
): T[] {
  return queue.map((item) => (item.id === id ? { ...item, closing: true } : item));
}

export function removeToast<T extends ToastRecord>(
  queue: readonly T[],
  id: string,
): T[] {
  return queue.filter((item) => item.id !== id);
}
