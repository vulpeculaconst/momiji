import "@testing-library/jest-dom/vitest";
import { cleanup, screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  installOverlayTestEnvironment,
  jsonResponse,
  renderOverlayRoutes,
  SAMPLE_KANJI_LIST,
  SAMPLE_KANJI_SAKURA,
} from "./overlaysTestHarness";

describe("useOverlayBadgesLookup", () => {
  beforeEach(() => {
    installOverlayTestEnvironment();
  });

  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("fires zero overlay requests when anonymous and renders BookmarkShubunBadge only on bookmarked Kanji grid tiles when authenticated", async () => {
    const requestedUrls: string[] = [];

    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        requestedUrls.push(url);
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
        if (url.includes("/api/v1/kanji/k_sakura")) {
          return jsonResponse(SAMPLE_KANJI_SAKURA);
        }
        if (url.includes("/api/v1/kanji")) {
          return jsonResponse(SAMPLE_KANJI_LIST);
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    await renderOverlayRoutes("/lexicon/kanji/k_sakura");
    expect(await screen.findByRole("heading", { name: "cherry blossom" })).toBeInTheDocument();
    expect(requestedUrls.some((u) => u.includes("/api/v1/me/overlays"))).toBe(false);
    expect(screen.queryByRole("button", { name: "Add to deck" })).not.toBeInTheDocument();

    cleanup();
    requestedUrls.length = 0;
    localStorage.setItem("momiji_lexicon_view_mode", "grid");

    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        requestedUrls.push(url);
        if (url.endsWith("/api/v1/auth/status")) {
          return jsonResponse({
            setupRequired: false,
            registrationMode: "invite",
            publicLexiconRead: true,
          });
        }
        if (url.endsWith("/api/v1/me")) {
          return jsonResponse({
            id: "usr_1",
            username: "hana",
            displayName: "Hana",
            globalRole: "user",
            mustChangePassword: false,
            capabilities: ["lexicon.read"],
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          });
        }
        if (url.includes("/api/v1/kanji")) {
          return jsonResponse(SAMPLE_KANJI_LIST);
        }
        if (url.endsWith("/api/v1/me/overlays/lookup")) {
          return jsonResponse({
            items: [
              {
                entryId: "k_sakura",
                bookmarked: true,
                hasMnemonic: false,
                hasNote: false,
                readingSelectionMode: "all_except_hidden",
                readingRuleCount: 0,
                customReadingCount: 0,
                meaningSelectionMode: "all_except_hidden",
                meaningRuleCount: 0,
                synonymCount: 0,
                tags: [],
              },
              {
                entryId: "k_mizu",
                bookmarked: false,
                hasMnemonic: false,
                hasNote: true,
                readingSelectionMode: "all_except_hidden",
                readingRuleCount: 0,
                customReadingCount: 0,
                meaningSelectionMode: "all_except_hidden",
                meaningRuleCount: 0,
                synonymCount: 0,
                tags: [],
              },
            ],
          });
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    await renderOverlayRoutes("/lexicon?kind=kanji");
    expect(await screen.findByText("cherry blossom")).toBeInTheDocument();
    await waitFor(() => {
      expect(screen.getAllByRole("img", { name: "Bookmarked" })).toHaveLength(1);
    });
    const sakuraLink = screen.getByRole("link", { name: /桜.*cherry blossom/ });
    const mizuLink = screen.getByRole("link", { name: /水.*water/ });
    expect(within(sakuraLink).getByRole("img", { name: "Bookmarked" })).toBeInTheDocument();
    expect(within(mizuLink).queryByRole("img", { name: "Bookmarked" })).not.toBeInTheDocument();
  });

  it("chunks >100 entry IDs in useOverlayBadgesLookup", async () => {
    const lookupBatches: string[][] = [];
    const manyItems = Array.from({ length: 125 }, (_, i) => ({
      ...SAMPLE_KANJI_LIST.items[0],
      id: `k_${String(i).padStart(3, "0")}`,
      character: "日",
      meanings: [{ text: `meaning ${i}`, isPrimary: true, sortOrder: 0 }],
    }));

    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        const method = init?.method ?? (input instanceof Request ? input.method : "GET");
        if (url.endsWith("/api/v1/auth/status")) {
          return jsonResponse({
            setupRequired: false,
            registrationMode: "invite",
            publicLexiconRead: true,
          });
        }
        if (url.endsWith("/api/v1/me")) {
          return jsonResponse({
            id: "usr_1",
            username: "hana",
            displayName: "Hana",
            globalRole: "user",
            mustChangePassword: false,
            capabilities: ["lexicon.read"],
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          });
        }
        if (url.includes("/api/v1/kanji")) {
          return jsonResponse({ total: manyItems.length, items: manyItems });
        }
        if (url.endsWith("/api/v1/me/overlays/lookup") && method === "POST") {
          const rawBody =
            input instanceof Request ? await input.clone().text() : String(init?.body ?? "{}");
          const body = JSON.parse(rawBody) as { entryIds: string[] };
          lookupBatches.push(body.entryIds);
          return jsonResponse({
            items: body.entryIds.map((entryId) => ({
              entryId,
              bookmarked: entryId === "k_120",
              hasMnemonic: false,
              hasNote: false,
              readingSelectionMode: "all_except_hidden",
              readingRuleCount: 0,
              customReadingCount: 0,
              meaningSelectionMode: "all_except_hidden",
              meaningRuleCount: 0,
              synonymCount: 0,
              tags: [],
            })),
          });
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    localStorage.setItem("momiji_lexicon_view_mode", "grid");
    await renderOverlayRoutes("/lexicon?kind=kanji");
    expect(await screen.findByText("meaning 120")).toBeInTheDocument();

    await waitFor(() => {
      expect(lookupBatches).toHaveLength(2);
    });
    expect(lookupBatches[0]).toHaveLength(100);
    expect(lookupBatches[1]).toHaveLength(25);
    const item120Link = screen.getByRole("link", { name: /meaning 120/ });
    expect(await within(item120Link).findByRole("img", { name: "Bookmarked" })).toBeInTheDocument();
  });
});
