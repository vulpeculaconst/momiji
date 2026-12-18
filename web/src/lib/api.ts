import { ApiError, createApiClient } from "@momiji/core/api";
import { QueryClient } from "@tanstack/react-query";

const defaultBaseUrl =
  typeof window !== "undefined" && window.location?.origin && window.location.origin !== "null"
    ? window.location.origin
    : "";

type AuthErrorListener = (error: ApiError) => void;

let authErrorListener: AuthErrorListener | null = null;

export function subscribeAuthError(listener: AuthErrorListener): () => void {
  authErrorListener = listener;
  return () => {
    if (authErrorListener === listener) {
      authErrorListener = null;
    }
  };
}

export const apiClient = createApiClient({
  baseUrl: defaultBaseUrl,
  Request: typeof Request === "function" ? Request : undefined,
  fetch: (request) => globalThis.fetch(request),
  onAuthError: (error) => {
    authErrorListener?.(error);
  },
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
