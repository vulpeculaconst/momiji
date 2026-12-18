import type { MomijiApiClient } from "@momiji/core/api";
import { createContext, type ReactNode, useContext } from "react";

const ApiClientContext = createContext<MomijiApiClient | null>(null);

export interface ApiClientProviderProps {
  client: MomijiApiClient;
  children: ReactNode;
}

/** Provides a platform-configured `MomijiApiClient` instance to `@momiji/react` hooks and providers. */
export function ApiClientProvider({ client, children }: ApiClientProviderProps) {
  return <ApiClientContext.Provider value={client}>{children}</ApiClientContext.Provider>;
}

/** Returns the active `MomijiApiClient`, throwing if mounted outside `ApiClientProvider`. */
export function useApiClient(): MomijiApiClient {
  const client = useContext(ApiClientContext);
  if (!client) {
    throw new Error("useApiClient must be used inside ApiClientProvider");
  }
  return client;
}

/** Returns the active `MomijiApiClient` when mounted inside `ApiClientProvider`, or `null` otherwise. */
export function useOptionalApiClient(): MomijiApiClient | null {
  return useContext(ApiClientContext);
}
