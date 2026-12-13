/**
 * Platform-agnostic key-value storage contract implemented by IndexedDB on Web
 * and expo-sqlite / SecureStore on React Native.
 */
export interface KeyValueStorage {
  getItem(key: string): Promise<string | null>;
  setItem(key: string, value: string): Promise<void>;
  removeItem(key: string): Promise<void>;
  clear(): Promise<void>;
}
