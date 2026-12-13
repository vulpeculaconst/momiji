import { describe, expect, it, vi } from "vitest";
import { ApiError, createApiClient, parseApiError, toNetworkApiError } from "./client.js";

function fakeResponse(status: number, body?: unknown) {
  const hasBody = body !== undefined;
  const serialized = hasBody ? JSON.stringify(body) : "";
  const headerMap = new Map<string, string>(
    hasBody ? [["content-type", "application/json"]] : [],
  );
  return {
    ok: status >= 200 && status < 300,
    status,
    statusText: String(status),
    headers: {
      get: (name: string) => headerMap.get(name.toLowerCase()) ?? null,
    },
    text: async () => serialized,
    json: async () => body,
    clone: () => fakeResponse(status, body),
  };
}

describe("ApiError and parseApiError", () => {
  it("parses structured validation issues and requestId", () => {
    const err = parseApiError(422, {
      code: "validation.failed",
      message: "One or more fields failed validation.",
      requestId: "abc123",
      issues: [
        {
          field: "body",
          code: "smoke.note.too_long",
          params: { max: 200 },
        },
      ],
    });

    expect(err).toBeInstanceOf(ApiError);
    expect(err.status).toBe(422);
    expect(err.code).toBe("validation.failed");
    expect(err.requestId).toBe("abc123");
    expect(err.isValidationError).toBe(true);
    expect(err.issueFor("body")).toEqual({
      field: "body",
      code: "smoke.note.too_long",
      params: { max: 200 },
    });
  });

  it("falls back cleanly on malformed or missing payloads", () => {
    const err = parseApiError(403, null);
    expect(err.status).toBe(403);
    expect(err.code).toBe("csrf.blocked");
    expect(err.issues).toEqual([]);
  });

  it("marks network errors explicitly", () => {
    const err = toNetworkApiError(new TypeError("Failed to fetch"));
    expect(err.isNetworkError).toBe(true);
    expect(err.code).toBe("network.error");
  });
});

describe("createApiClient", () => {
  it("throws ApiError on empty-body non-2xx responses across GET, POST, and DELETE", async () => {
    const fetchMock = vi.fn(async (req: { headers: { get: (k: string) => string | null } }) => {
      expect(req.headers.get("Accept")).toBe("application/json");
      expect(req.headers.get("X-Custom")).toBe("ok");
      return fakeResponse(502);
    });

    const client = createApiClient({
      baseUrl: "http://localhost",
      headers: { "X-Custom": "ok" },
      fetch: fetchMock as never,
    });

    await expect(client.smoke.listNotes()).rejects.toMatchObject({
      status: 502,
      code: "internal_error",
    });
    await expect(client.smoke.createNote({ body: "test" })).rejects.toMatchObject({
      status: 502,
      code: "internal_error",
    });
    await expect(client.smoke.deleteNote(1)).rejects.toMatchObject({
      status: 502,
      code: "internal_error",
    });
  });

  it("performs list, create, and delete calls cleanly", async () => {
    const fetchMock = vi.fn(async (req: { method: string }) => {
      if (req.method === "GET") {
        return fakeResponse(200, {
          items: [{ id: 1, body: "漢", createdAt: "2026-12-13T00:00:00Z" }],
          total: 1,
        });
      }
      if (req.method === "POST") {
        return fakeResponse(201, {
          id: 2,
          body: "火",
          createdAt: "2026-12-13T00:00:00Z",
        });
      }
      return fakeResponse(204);
    });

    const client = createApiClient({
      baseUrl: "http://localhost",
      fetch: fetchMock as never,
    });

    const list = await client.smoke.listNotes();
    expect(list.total).toBe(1);
    const created = await client.smoke.createNote({ body: "火" });
    expect(created.id).toBe(2);
    await expect(client.smoke.deleteNote(2)).resolves.toBeUndefined();
  });
});
