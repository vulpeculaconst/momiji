import type { KeyValueStorage } from "@momiji/core/storage";

/** Browser `localStorage` adapter for writing practice preferences with restricted-storage guards. */
export const webWritingPrefsStorage: KeyValueStorage = {
  getItem: async (key) => {
    try {
      return localStorage.getItem(key);
    } catch {
      return null;
    }
  },
  setItem: async (key, value) => {
    try {
      localStorage.setItem(key, value);
    } catch {
      // Ignore storage errors when site data is restricted.
    }
  },
  removeItem: async (key) => {
    try {
      localStorage.removeItem(key);
    } catch {
      // Ignore storage errors when site data is restricted.
    }
  },
  clear: async () => {
    try {
      localStorage.clear();
    } catch {
      // Ignore storage errors when site data is restricted.
    }
  },
};
