import { createApiClient } from "@momiji/core/api";
import { cleanup, renderHook } from "@testing-library/react";
import type { ReactNode } from "react";
import { afterEach, describe, expect, it } from "vitest";
import { ApiClientProvider, useApiClient, useOptionalApiClient } from "./index.js";

describe("ApiClientProvider", () => {
  afterEach(() => {
    cleanup();
  });

  it("throws from useApiClient when mounted outside ApiClientProvider", () => {
    expect(() => renderHook(() => useApiClient())).toThrow(
      "useApiClient must be used inside ApiClientProvider",
    );
  });

  it("returns null from useOptionalApiClient outside ApiClientProvider", () => {
    const { result } = renderHook(() => useOptionalApiClient());
    expect(result.current).toBeNull();
  });

  it("provides the injected MomijiApiClient to useApiClient and useOptionalApiClient", () => {
    const client = createApiClient({ baseUrl: "https://example.test" });
    const wrapper = ({ children }: { children: ReactNode }) => (
      <ApiClientProvider client={client}>{children}</ApiClientProvider>
    );

    const required = renderHook(() => useApiClient(), { wrapper });
    const optional = renderHook(() => useOptionalApiClient(), { wrapper });

    expect(required.result.current).toBe(client);
    expect(optional.result.current).toBe(client);
  });
});
