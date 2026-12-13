import { describe, expect, it, vi } from "vitest";
import {
  ApiError,
  type AttributionList,
  createApiClient,
  type KanjiDetail,
  type KanjiList,
  type KanjiListItem,
  parseApiError,
  type RadicalDetail,
  type RadicalList,
  type RadicalListItem,
  type RequestSignal,
  toNetworkApiError,
} from "./client.js";

interface MockRequest {
  url: string;
  method: string;
  signal?: { aborted: boolean };
  headers: { get: (name: string) => string | null };
}

function fakeResponse(status: number, body?: unknown) {
  const hasBody = body !== undefined;
  const serialized = hasBody ? JSON.stringify(body) : "";
  const headerMap = new Map<string, string>(hasBody ? [["content-type", "application/json"]] : []);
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

function createRuntimeAbortController(): { signal: RequestSignal; abort: () => void } {
  const AbortControllerCtor = (
    globalThis as unknown as {
      AbortController: new () => { signal: RequestSignal; abort: () => void };
    }
  ).AbortController;
  return new AbortControllerCtor();
}

const sampleKanjiItem: KanjiListItem = {
  id: "kanji_umi",
  character: "海",
  codepoint: "U+6D77",
  strokeCount: 9,
  jlptLevel: 4,
  joyoGrade: 2,
  frequencyRank: 200,
  compositionType: "phono_semantic",
  kangxiRadicalId: "rad_mizu",
  resolvedLocale: "en",
  meanings: [{ text: "sea", isPrimary: true, sortOrder: 0 }],
  readings: [
    {
      type: "on",
      reading: "カイ",
      okurigana: "",
      isPrimary: true,
      isJoyo: true,
      sortOrder: 0,
    },
  ],
  tags: [],
  createdAt: "2026-12-13T00:00:00Z",
  updatedAt: "2026-12-13T00:00:00Z",
};

const sampleKanjiList: KanjiList = {
  items: [sampleKanjiItem],
  nextCursor: "cursor_next",
  total: 1,
};

const sampleKanjiDetail: KanjiDetail = {
  ...sampleKanjiItem,
  components: [],
  derivedRadicals: [],
  meaningMnemonic: "Water every day makes a sea.",
  readingMnemonic: "",
  etymologyNote: "",
  translations: {
    en: {
      locale: "en",
      meanings: [{ text: "sea", isPrimary: true, sortOrder: 0 }],
      meaningMnemonic: "Water every day makes a sea.",
      readingMnemonic: "",
      etymologyNote: "",
    },
  },
  usedInKanjiCount: 0,
};

const sampleRadicalItem: RadicalListItem = {
  id: "rad_sanzui",
  slug: "water-left",
  character: "氵",
  strokeCount: 3,
  kangxiNumber: 85,
  canonicalRadicalId: "rad_mizu",
  japaneseName: "さんずい",
  positions: ["hen"],
  name: "Water",
  mnemonic: "Three drops of water on the left.",
  resolvedLocale: "en",
  tags: [],
  createdAt: "2026-12-13T00:00:00Z",
  updatedAt: "2026-12-13T00:00:00Z",
};

const sampleRadicalList: RadicalList = {
  items: [sampleRadicalItem],
  total: 1,
};

const sampleRadicalDetail: RadicalDetail = {
  ...sampleRadicalItem,
  translations: {
    en: {
      name: "Water",
      mnemonic: "Three drops of water on the left.",
    },
  },
  variants: [],
  usedInKanjiCount: 42,
};

const sampleAttributions: AttributionList = {
  items: [
    {
      key: "kanjidic2",
      name: "KANJIDIC2",
      holder: "EDRDG",
      license: "CC-BY-SA-4.0",
      licenseUrl: "https://creativecommons.org/licenses/by-sa/4.0/",
      sourceUrl: "https://www.edrdg.org/wiki/index.php/KANJIDIC_Project",
      notice: "Derived from KANJIDIC2.",
      adaptations: ["Normalized readings and meanings into Momiji schema."],
      active: true,
      syncedAt: "2026-12-13T00:00:00Z",
    },
  ],
  total: 1,
};

describe("ApiError and parseApiError", () => {
  it("parses structured validation issues and requestId", () => {
    const err = parseApiError(422, {
      code: "validation.failed",
      message: "One or more fields failed validation.",
      requestId: "abc123",
      issues: [
        {
          field: "minStrokes",
          code: "kanji.stroke_count.out_of_range",
          params: { min: 1, max: 64 },
        },
      ],
    });

    expect(err).toBeInstanceOf(ApiError);
    expect(err.status).toBe(422);
    expect(err.code).toBe("validation.failed");
    expect(err.requestId).toBe("abc123");
    expect(err.isValidationError).toBe(true);
    expect(err.issueFor("minStrokes")).toEqual({
      field: "minStrokes",
      code: "kanji.stroke_count.out_of_range",
      params: { min: 1, max: 64 },
    });
  });

  it("falls back cleanly on malformed or missing payloads", () => {
    const err = parseApiError(403, null);
    expect(err.status).toBe(403);
    expect(err.code).toBe("auth.forbidden");
    expect(err.issues).toEqual([]);
  });

  it("marks network errors explicitly", () => {
    const err = toNetworkApiError(new TypeError("Failed to fetch"));
    expect(err.isNetworkError).toBe(true);
    expect(err.code).toBe("network.error");
  });
});

describe("createApiClient", () => {
  it("calls all five read-only lexicon endpoints with cleaned query params", async () => {
    const seenUrls: string[] = [];
    const fetchMock = vi.fn(async (req: MockRequest) => {
      seenUrls.push(req.url);
      expect(req.method).toBe("GET");
      expect(req.headers.get("Accept")).toBe("application/json");
      expect(req.headers.get("X-Custom")).toBe("ok");

      if (req.url.includes("/api/v1/kanji/kanji_umi")) {
        return fakeResponse(200, sampleKanjiDetail);
      }
      if (req.url.includes("/api/v1/kanji")) {
        return fakeResponse(200, sampleKanjiList);
      }
      if (req.url.includes("/api/v1/radicals/rad_sanzui")) {
        return fakeResponse(200, sampleRadicalDetail);
      }
      if (req.url.includes("/api/v1/radicals")) {
        return fakeResponse(200, sampleRadicalList);
      }
      if (req.url.includes("/api/v1/lexicon/attributions")) {
        return fakeResponse(200, sampleAttributions);
      }
      return fakeResponse(404);
    });

    const client = createApiClient({
      baseUrl: "http://localhost",
      headers: { "X-Custom": "ok" },
      fetch: fetchMock as never,
    });

    const kanjiList = await client.kanji.list({
      locale: "de",
      q: "sea",
      jlpt: 4,
      grade: undefined,
      sort: "strokes",
      limit: 24,
    });
    expect(kanjiList.total).toBe(1);
    expect(seenUrls[0]).toContain("/api/v1/kanji?");
    expect(seenUrls[0]).toContain("locale=de");
    expect(seenUrls[0]).toContain("q=sea");
    expect(seenUrls[0]).toContain("jlpt=4");
    expect(seenUrls[0]).toContain("sort=strokes");
    expect(seenUrls[0]).toContain("limit=24");
    expect(seenUrls[0]).not.toContain("grade=");
    expect(seenUrls[0]).not.toContain("undefined");

    const kanjiDetail = await client.kanji.get("kanji_umi", { locale: "de" });
    expect(kanjiDetail.character).toBe("海");
    expect(seenUrls[1]).toBe("http://localhost/api/v1/kanji/kanji_umi?locale=de");

    const radicalList = await client.radicals.list({
      locale: "en",
      kangxiOnly: true,
      strokes: 3,
      position: "hen",
      kangxiNumber: undefined,
    });
    expect(radicalList.total).toBe(1);
    expect(seenUrls[2]).toContain("/api/v1/radicals?");
    expect(seenUrls[2]).toContain("locale=en");
    expect(seenUrls[2]).toContain("kangxiOnly=true");
    expect(seenUrls[2]).toContain("strokes=3");
    expect(seenUrls[2]).toContain("position=hen");
    expect(seenUrls[2]).not.toContain("kangxiNumber=");

    const radicalDetail = await client.radicals.get("rad_sanzui", { locale: undefined });
    expect(radicalDetail.slug).toBe("water-left");
    expect(seenUrls[3]).toBe("http://localhost/api/v1/radicals/rad_sanzui");

    const attributions = await client.lexicon.listAttributions();
    expect(attributions.total).toBe(1);
    expect(attributions.items[0]?.key).toBe("kanjidic2");
    expect(seenUrls[4]).toBe("http://localhost/api/v1/lexicon/attributions");
  });

  it("forwards AbortSignal to fetch and converts rejections into network ApiError", async () => {
    const controller = createRuntimeAbortController();
    const seenAbortedStates: boolean[] = [];

    const fetchMock = vi.fn(async (req: MockRequest) => {
      seenAbortedStates.push(Boolean(req.signal?.aborted));
      if (req.signal?.aborted) {
        throw new Error("The operation was aborted.");
      }
      return fakeResponse(200, sampleAttributions);
    });

    const client = createApiClient({
      baseUrl: "http://localhost",
      fetch: fetchMock as never,
    });

    await client.lexicon.listAttributions({ signal: controller.signal });
    expect(seenAbortedStates).toEqual([false]);

    controller.abort();
    await expect(
      client.kanji.list({ locale: "en" }, { signal: controller.signal }),
    ).rejects.toMatchObject({
      status: 0,
      code: "network.error",
      isNetworkError: true,
    });
    expect(seenAbortedStates).toEqual([false, true]);
  });

  it("throws ApiError on structured 404, empty-body 502, and empty 200 payloads", async () => {
    const fetchMock = vi.fn(async (req: MockRequest) => {
      if (req.url.includes("/api/v1/kanji/missing")) {
        return fakeResponse(404, {
          code: "kanji.not_found",
          message: "Kanji not found.",
          requestId: "req-404",
        });
      }
      if (req.url.includes("/api/v1/radicals/empty")) {
        return fakeResponse(200);
      }
      if (req.url.includes("/api/v1/kanji/method_not_allowed")) {
        return fakeResponse(405);
      }
      if (req.url.includes("/api/v1/kanji/service_unavailable")) {
        return fakeResponse(503);
      }
      return fakeResponse(502);
    });

    const client = createApiClient({
      baseUrl: "http://localhost",
      fetch: fetchMock as never,
    });

    await expect(client.kanji.get("missing")).rejects.toMatchObject({
      status: 404,
      code: "kanji.not_found",
      requestId: "req-404",
    });

    await expect(client.radicals.get("empty")).rejects.toMatchObject({
      status: 200,
      code: "unexpected_response",
    });

    await expect(client.radicals.list()).rejects.toMatchObject({
      status: 502,
      code: "internal_error",
    });

    await expect(client.kanji.get("method_not_allowed")).rejects.toMatchObject({
      status: 405,
      code: "request.method_not_allowed",
    });

    await expect(client.kanji.get("service_unavailable")).rejects.toMatchObject({
      status: 503,
      code: "service_unavailable",
    });
  });

  it("injects bearer token when configured, handles 204 void auth endpoints, and fires onAuthError on 401/403", async () => {
    const authErrors: Array<{ status: number; code: string }> = [];
    const seenHeaders: Array<{ auth: string | null; method: string; url: string }> = [];

    const fetchMock = vi.fn(async (req: MockRequest) => {
      seenHeaders.push({
        auth: req.headers.get("Authorization"),
        method: req.method,
        url: req.url,
      });
      if (req.url.endsWith("/api/v1/auth/status")) {
        return fakeResponse(200, {
          setupRequired: false,
          registrationMode: "invite",
          publicLexiconRead: false,
        });
      }
      if (req.url.endsWith("/api/v1/auth/logout")) {
        return fakeResponse(204);
      }
      if (req.url.endsWith("/api/v1/me")) {
        return fakeResponse(401, {
          code: "auth.unauthorized",
          message: "Authentication required.",
        });
      }
      if (req.url.endsWith("/api/v1/me/password")) {
        return fakeResponse(403, {
          code: "auth.invalid_current_password",
          message: "Current password incorrect.",
        });
      }
      return fakeResponse(404);
    });

    const client = createApiClient({
      baseUrl: "http://localhost",
      getBearerToken: async () => "momiji_tok_secret",
      onAuthError: (err) => authErrors.push({ status: err.status, code: err.code }),
      fetch: fetchMock as never,
    });

    const status = await client.auth.status();
    expect(status.registrationMode).toBe("invite");
    await client.auth.logout();

    await expect(client.me.get()).rejects.toMatchObject({
      status: 401,
      code: "auth.unauthorized",
    });
    await expect(
      client.me.changePassword({ currentPassword: "wrong", newPassword: "new-password-123" }),
    ).rejects.toMatchObject({
      status: 403,
      code: "auth.invalid_current_password",
    });

    expect(seenHeaders[0]?.auth).toBe("Bearer momiji_tok_secret");
    expect(authErrors).toEqual([
      { status: 401, code: "auth.unauthorized" },
      { status: 403, code: "auth.invalid_current_password" },
    ]);
  });
});
