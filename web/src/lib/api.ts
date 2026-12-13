import { ApiError, createApiClient } from "@momiji/core/api";
import { QueryClient } from "@tanstack/react-query";

const defaultBaseUrl =
  typeof window !== "undefined" && window.location?.origin && window.location.origin !== "null"
    ? window.location.origin
    : "";

export const apiClient = createApiClient({
  baseUrl: defaultBaseUrl,
  Request: typeof Request === "function" ? Request : undefined,
  fetch: (request) => globalThis.fetch(request),
});

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30_000,
      retry(failureCount, error) {
        if (error instanceof ApiError && error.status >= 400 && error.status < 500) {
          return false;
        }
        return failureCount < 2;
      },
    },
    mutations: {
      retry: false,
    },
  },
});
