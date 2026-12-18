import { ApiError, createApiClient } from "@momiji/core/api";
import { authKeys } from "@momiji/core/auth";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, cleanup, renderHook, waitFor } from "@testing-library/react";
import type { ReactNode } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ApiClientProvider } from "../api/ApiClientProvider.js";
import {
  AUTH_STATUS_QUERY_KEY,
  AuthProvider,
  authStatusQueryOptions,
  clearUserQueries,
  ME_QUERY_KEY,
  meQueryOptions,
  useAuth,
  useOptionalAuth,
} from "./index.js";

function jsonResponse(payload: unknown, status = 200): Response {
  return new Response(JSON.stringify(payload), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

function createTestQueryClient() {
  return new QueryClient({
    defaultOptions: {
      queries: { retry: false },
      mutations: { retry: false },
    },
  });
}

describe("@momiji/react/auth", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("throws from useAuth and returns null from useOptionalAuth outside AuthProvider", () => {
    expect(() => renderHook(() => useAuth())).toThrow("useAuth must be used inside AuthProvider");
    const { result } = renderHook(() => useOptionalAuth());
    expect(result.current).toBeNull();
  });

  it("builds queryOptions and clears user queries without removing status or me", async () => {
    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      const url = typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
      if (url.endsWith("/api/v1/auth/status")) {
        return jsonResponse({
          setupRequired: false,
          registrationMode: "invite",
          publicLexiconRead: true,
        });
      }
      if (url.endsWith("/api/v1/me")) {
        return jsonResponse({ code: "auth.unauthorized", message: "Unauthorized" }, 401);
      }
      return jsonResponse({ code: "not_found", message: "Not found" }, 404);
    });
    const client = createApiClient({ baseUrl: "https://example.test", fetch: fetchMock });

    expect(AUTH_STATUS_QUERY_KEY).toEqual(["auth", "status"]);
    expect(ME_QUERY_KEY).toEqual(["me"]);

    const statusOpts = authStatusQueryOptions(client);
    const meOpts = meQueryOptions(client);
    expect(statusOpts.queryKey).toEqual(authKeys.status);
    expect(meOpts.queryKey).toEqual(authKeys.me);

    const qc = createTestQueryClient();
    await expect(qc.fetchQuery(statusOpts)).resolves.toEqual({
      setupRequired: false,
      registrationMode: "invite",
      publicLexiconRead: true,
    });
    await expect(qc.fetchQuery(meOpts)).resolves.toBeNull();

    qc.setQueryData(authKeys.sessions, { total: 1, items: [] });
    qc.setQueryData(["kanji", "list"], { total: 5, items: [] });
    clearUserQueries(qc);

    expect(qc.getQueryData(authKeys.status)).toBeDefined();
    expect(qc.getQueryData(authKeys.me)).toBeNull();
    expect(qc.getQueryData(authKeys.sessions)).toBeUndefined();
    expect(qc.getQueryData(["kanji", "list"])).toBeUndefined();
  });

  it("handles auth bootstrap, subscribeAuthError, applySession, refreshAuth, retryAuth, and logout", async () => {
    let authErrorListener: ((error: ApiError) => void) | null = null;
    let statusFails = true;
    const onLogoutNavigate = vi.fn();

    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      const url = typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
      if (url.endsWith("/api/v1/auth/status")) {
        if (statusFails) {
          return jsonResponse({ code: "service_unavailable", message: "Starting" }, 503);
        }
        return jsonResponse({
          setupRequired: false,
          registrationMode: "invite",
          publicLexiconRead: false,
        });
      }
      if (url.endsWith("/api/v1/me")) {
        return jsonResponse({
          id: "usr_1",
          username: "akari",
          displayName: "Akari",
          globalRole: "user",
          mustChangePassword: false,
          capabilities: ["lexicon.read"],
          createdAt: "2026-12-13T00:00:00Z",
          updatedAt: "2026-12-13T00:00:00Z",
        });
      }
      if (url.endsWith("/api/v1/auth/logout")) {
        return new Response(null, { status: 204 });
      }
      return jsonResponse({ code: "not_found", message: "Not found" }, 404);
    });

    const client = createApiClient({ baseUrl: "https://example.test", fetch: fetchMock });
    const qc = createTestQueryClient();
    const subscribeAuthError = (listener: (error: ApiError) => void) => {
      authErrorListener = listener;
      return () => {
        if (authErrorListener === listener) {
          authErrorListener = null;
        }
      };
    };

    const wrapper = ({ children }: { children: ReactNode }) => (
      <QueryClientProvider client={qc}>
        <ApiClientProvider client={client}>
          <AuthProvider onLogoutNavigate={onLogoutNavigate} subscribeAuthError={subscribeAuthError}>
            {children}
          </AuthProvider>
        </ApiClientProvider>
      </QueryClientProvider>
    );

    const { result } = renderHook(() => ({ auth: useAuth(), optional: useOptionalAuth() }), {
      wrapper,
    });

    await waitFor(() => {
      expect(result.current.auth.bootstrapError).not.toBeNull();
    });
    expect(result.current.optional).toBe(result.current.auth);
    expect(result.current.auth.canBrowseLexicon).toBe(false);

    statusFails = false;
    await act(async () => {
      await result.current.auth.retryAuth();
    });

    await waitFor(() => {
      expect(result.current.auth.user?.username).toBe("akari");
      expect(result.current.auth.canBrowseLexicon).toBe(true);
    });

    // Global 403 invalid_current_password does NOT clear cached user queries
    qc.setQueryData(["kanji", "list"], { total: 1 });
    act(() => {
      authErrorListener?.(
        new ApiError({
          status: 403,
          code: "auth.invalid_current_password",
          message: "Wrong password",
        }),
      );
    });
    expect(qc.getQueryData(["kanji", "list"])).toEqual({ total: 1 });
    expect(result.current.auth.user?.username).toBe("akari");

    // Global 401 auth.unauthorized clears user queries and resets user
    act(() => {
      authErrorListener?.(
        new ApiError({
          status: 401,
          code: "auth.unauthorized",
          message: "Expired",
        }),
      );
    });
    await waitFor(() => {
      expect(result.current.auth.user).toBeNull();
    });
    expect(qc.getQueryData(["kanji", "list"])).toBeUndefined();

    // applySession seeds user and invalidates
    await act(async () => {
      await result.current.auth.applySession({
        expiresAt: "2026-12-20T00:00:00Z",
        user: {
          id: "usr_2",
          username: "hana",
          displayName: "Hana",
          globalRole: "admin",
          mustChangePassword: false,
          capabilities: ["lexicon.read", "admin.users"],
        },
      });
    });

    // logout clears queries and calls onLogoutNavigate
    qc.setQueryData(["kanji", "list"], { total: 2 });
    await act(async () => {
      await result.current.auth.logout();
    });

    expect(onLogoutNavigate).toHaveBeenCalledTimes(1);
    expect(qc.getQueryData(["kanji", "list"])).toBeUndefined();
    expect(result.current.auth.user).toBeNull();
  });
});
