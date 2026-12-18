import { createApiClient } from "@momiji/core/api";
import { adminKeys, authKeys } from "@momiji/core/auth";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, renderHook, waitFor } from "@testing-library/react";
import type { ReactNode } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ApiClientProvider } from "../api/ApiClientProvider.js";
import {
  adminConfigQueryOptions,
  adminInvitesQueryOptions,
  adminUsersInfiniteOptions,
  meSessionsQueryOptions,
  useAdminConfigQuery,
  useAdminInvitesQuery,
  useAdminUsersQuery,
  useMeSessionsQuery,
} from "./index.js";

function jsonResponse(payload: unknown, status = 200): Response {
  return new Response(JSON.stringify(payload), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

describe("@momiji/react/settings", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("exposes queryOptions factories with canonical keys and infinite pagination", async () => {
    const requestedUrls: string[] = [];
    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      const url = typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
      requestedUrls.push(url);
      if (url.endsWith("/api/v1/admin/config")) {
        return jsonResponse({
          resetLinkDefaultTtlSeconds: 1800,
          resetLinkMaxTtlSeconds: 86_400,
          inviteDefaultTtlSeconds: 604_800,
          registrationMode: "invite",
        });
      }
      if (url.includes("/api/v1/admin/users")) {
        if (url.includes("cursor=c2")) {
          return jsonResponse({
            total: 2,
            items: [
              {
                id: "usr_2",
                username: "ren",
                globalRole: "user",
                mustChangePassword: false,
                createdAt: "2026-12-13T00:00:00Z",
                updatedAt: "2026-12-13T00:00:00Z",
              },
            ],
          });
        }
        return jsonResponse({
          total: 2,
          nextCursor: "c2",
          items: [
            {
              id: "usr_1",
              username: "kenji",
              globalRole: "curator",
              mustChangePassword: false,
              createdAt: "2026-12-13T00:00:00Z",
              updatedAt: "2026-12-13T00:00:00Z",
            },
          ],
        });
      }
      if (url.includes("/api/v1/admin/invites")) {
        return jsonResponse({ total: 0, items: [] });
      }
      if (url.endsWith("/api/v1/me/sessions")) {
        return jsonResponse({ total: 0, items: [] });
      }
      return jsonResponse({ code: "not_found", message: "Not found" }, 404);
    });

    const client = createApiClient({ baseUrl: "https://example.test", fetch: fetchMock });
    const qc = new QueryClient({
      defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
    });

    const configOpts = adminConfigQueryOptions(client);
    const usersOpts = adminUsersInfiniteOptions(client, { q: "ken", role: "curator" });
    const invitesOpts = adminInvitesQueryOptions(client);
    const sessionsOpts = meSessionsQueryOptions(client);

    expect(configOpts.queryKey).toEqual(adminKeys.config);
    expect(usersOpts.queryKey).toEqual(adminKeys.userList({ q: "ken", role: "curator" }));
    expect(invitesOpts.queryKey).toEqual(adminKeys.inviteList({ limit: 50 }));
    expect(sessionsOpts.queryKey).toEqual(authKeys.sessions);

    const wrapper = ({ children }: { children: ReactNode }) => (
      <QueryClientProvider client={qc}>
        <ApiClientProvider client={client}>{children}</ApiClientProvider>
      </QueryClientProvider>
    );

    const configHook = renderHook(() => useAdminConfigQuery(), { wrapper });
    const usersHook = renderHook(
      () => useAdminUsersQuery({ q: "ken", role: "curator", status: "active" }),
      { wrapper },
    );
    const invitesHook = renderHook(() => useAdminInvitesQuery(), { wrapper });
    const sessionsHook = renderHook(() => useMeSessionsQuery(), { wrapper });

    await waitFor(() => {
      expect(configHook.result.current.data?.registrationMode).toBe("invite");
      expect(usersHook.result.current.data?.pages).toHaveLength(1);
      expect(invitesHook.result.current.data?.items).toEqual([]);
      expect(sessionsHook.result.current.data?.items).toEqual([]);
    });

    expect(usersHook.result.current.hasNextPage).toBe(true);
    await usersHook.result.current.fetchNextPage();
    await waitFor(() => {
      expect(usersHook.result.current.data?.pages).toHaveLength(2);
    });

    expect(
      requestedUrls.some(
        (u) =>
          u.includes("/api/v1/admin/users") &&
          u.includes("q=ken") &&
          u.includes("role=curator") &&
          u.includes("status=active") &&
          u.includes("limit=20"),
      ),
    ).toBe(true);
    expect(requestedUrls.some((u) => u.includes("/api/v1/admin/invites?limit=50"))).toBe(true);
  });
});
