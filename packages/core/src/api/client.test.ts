import { describe, expect, it, vi } from "vitest";
import { toApiRichDoc } from "../overlays/index.js";
import { plainTextToRichDoc } from "../richtext/index.js";
import {
  type AddCollectionItemsResultDTO,
  type AdminConfigDTO,
  ApiError,
  type AttributionList,
  type CollectionContentOverlayDTO,
  type CollectionDetailDTO,
  type CollectionItemDTO,
  type CollectionItemListDTO,
  type CollectionItemPresenceDTO,
  type CollectionListDTO,
  type CollectionMemberDTO,
  type CollectionMemberListDTO,
  type CollectionSubscriptionDTO,
  createApiClient,
  type DeckExportDTO,
  type DeckImportResultDTO,
  type EffectiveCollectionItemDTO,
  type ExternalKanjiReportDTO,
  type KanjiDetail,
  type KanjiList,
  type KanjiListItem,
  type LexiconEntryList,
  type ListStudySessionsResponseDTO,
  type OverlayBadgeListDTO,
  type OverlayDTO,
  type OverlayListDTO,
  type OverlayTagListDTO,
  parseApiError,
  type RadicalDetail,
  type RadicalList,
  type RadicalListItem,
  type ReorderResultDTO,
  type RequestSignal,
  type StudySessionDetailDTO,
  toNetworkApiError,
  type VocabSuggestionsDTO,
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

function rt(text: string) {
  return toApiRichDoc(plainTextToRichDoc(text));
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
  meaningMnemonic: rt("Water every day makes a sea."),
  readingMnemonic: null,
  etymologyNote: null,
  translations: {
    en: {
      locale: "en",
      meanings: [{ text: "sea", isPrimary: true, sortOrder: 0 }],
      meaningMnemonic: rt("Water every day makes a sea."),
      readingMnemonic: null,
      etymologyNote: null,
    },
  },
  usedInKanjiCount: 0,
  usedInVocabCount: 0,
  strokePaths: [],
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
  mnemonic: rt("Three drops of water on the left."),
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
      mnemonic: rt("Three drops of water on the left."),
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
      jlpt: [5, 4],
      grade: undefined,
      sort: "strokes",
      limit: 24,
    });
    expect(kanjiList.total).toBe(1);
    expect(seenUrls[0]).toContain("/api/v1/kanji?");
    expect(seenUrls[0]).toContain("locale=de");
    expect(seenUrls[0]).toContain("q=sea");
    expect(seenUrls[0]).toContain("jlpt=5&jlpt=4");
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

  it("wires all overlay endpoints cleanly", async () => {
    const calls: Array<{ method: string; url: string }> = [];
    const sampleOverlay: OverlayDTO = {
      entryId: "kanji_umi",
      entryKind: "kanji",
      exists: true,
      bookmarked: true,
      meaningMnemonic: rt("Water every day"),
      readingMnemonic: null,
      note: rt("Review"),
      synonyms: ["ocean"],
      tags: ["n4"],
      readingSelectionMode: "all_except_hidden",
      readingRules: [{ readingType: "on", reading: "カイ", okurigana: "" }],
      customReadings: [],
      meaningSelectionMode: "all_except_hidden",
      meaningRules: [],
      createdAt: "2026-12-13T00:00:00Z",
      updatedAt: "2026-12-13T00:00:00Z",
    };
    const sampleOverlayList: OverlayListDTO = {
      items: [
        {
          bookmarked: true,
          meaningMnemonic: rt("Water every day"),
          readingMnemonic: null,
          note: rt("Review"),
          synonyms: ["ocean"],
          tags: ["n4"],
          readingSelectionMode: "all_except_hidden",
          readingRules: [],
          customReadings: [],
          meaningSelectionMode: "all_except_hidden",
          meaningRules: [],
          createdAt: "2026-12-13T00:00:00Z",
          updatedAt: "2026-12-13T00:00:00Z",
          entry: {
            entryId: "kanji_umi",
            kind: "kanji",
            character: "海",
            displayName: "sea",
            primaryMeaning: "sea",
          },
        },
      ],
      total: 1,
    };
    const sampleBadges: OverlayBadgeListDTO = {
      items: [
        {
          entryId: "kanji_umi",
          bookmarked: true,
          hasMnemonic: true,
          hasNote: true,
          readingSelectionMode: "all_except_hidden",
          readingRuleCount: 1,
          customReadingCount: 0,
          meaningSelectionMode: "all_except_hidden",
          meaningRuleCount: 0,
          synonymCount: 1,
          tags: ["n4"],
        },
      ],
      total: 1,
    };
    const sampleTags: OverlayTagListDTO = {
      items: [{ tag: "n4", count: 1 }],
      total: 1,
    };

    const fetchMock = vi.fn(async (req: MockRequest) => {
      calls.push({ method: req.method, url: req.url });
      if (req.method === "GET" && req.url.includes("/api/v1/me/overlays?")) {
        return fakeResponse(200, sampleOverlayList);
      }
      if (req.method === "POST" && req.url.endsWith("/api/v1/me/overlays/lookup")) {
        return fakeResponse(200, sampleBadges);
      }
      if (req.method === "GET" && req.url.endsWith("/api/v1/me/overlay-tags")) {
        return fakeResponse(200, sampleTags);
      }
      if (req.method === "DELETE" && req.url.endsWith("/api/v1/me/overlays/kanji_umi")) {
        return fakeResponse(204);
      }
      if (req.url.endsWith("/api/v1/me/overlays/kanji_umi")) {
        return fakeResponse(200, sampleOverlay);
      }
      return fakeResponse(404);
    });

    const client = createApiClient({
      baseUrl: "http://localhost",
      fetch: fetchMock as never,
    });

    const list = await client.overlays.list({
      locale: "en",
      bookmarked: true,
      kind: undefined,
      tag: "n4",
    });
    expect(list.total).toBe(1);

    const badges = await client.overlays.lookup({ entryIds: ["kanji_umi"] });
    expect(badges.items[0]?.readingRuleCount).toBe(1);

    const tags = await client.overlays.listTags();
    expect(tags.items[0]?.tag).toBe("n4");

    const got = await client.overlays.get("kanji_umi");
    expect(got.exists).toBe(true);

    const put = await client.overlays.put("kanji_umi", {
      bookmarked: true,
      readingSelectionMode: "all_except_hidden",
      meaningSelectionMode: "all_except_hidden",
    });
    expect(put.bookmarked).toBe(true);

    const patched = await client.overlays.patch("kanji_umi", { synonyms: ["ocean"] });
    expect(patched.synonyms).toEqual(["ocean"]);

    await client.overlays.delete("kanji_umi");

    expect(calls).toEqual([
      {
        method: "GET",
        url: "http://localhost/api/v1/me/overlays?locale=en&bookmarked=true&tag=n4",
      },
      { method: "POST", url: "http://localhost/api/v1/me/overlays/lookup" },
      { method: "GET", url: "http://localhost/api/v1/me/overlay-tags" },
      { method: "GET", url: "http://localhost/api/v1/me/overlays/kanji_umi" },
      { method: "PUT", url: "http://localhost/api/v1/me/overlays/kanji_umi" },
      { method: "PATCH", url: "http://localhost/api/v1/me/overlays/kanji_umi" },
      { method: "DELETE", url: "http://localhost/api/v1/me/overlays/kanji_umi" },
    ]);
  });

  it("wires all collection and deck-tree endpoints cleanly", async () => {
    const calls: Array<{ method: string; url: string }> = [];
    const defaultEffectiveSettings = {
      defaultIncludeComponents: "none" as const,
      defaultSkipEarlierItems: true,
      enabledLocales: ["en"],
      primaryLocale: "en",
    };
    const defaultSettings = {
      defaultIncludeComponents: null,
      defaultSkipEarlierItems: null,
      enabledLocales: ["en"],
      primaryLocale: "en",
    };
    const sampleDetail: CollectionDetailDTO = {
      id: "col_1",
      parentId: null,
      depth: 0,
      ancestors: [],
      title: "Spring Deck",
      description: null,
      visibility: "private",
      myRole: "",
      isSubscribed: false,
      subscriberCount: 0,
      itemCount: 0,
      totalItemCount: 0,
      childCount: 1,
      totalChildCount: 1,
      earlierCollectionCount: 0,
      children: [],
      settings: defaultSettings,
      effectiveSettings: defaultEffectiveSettings,
      owner: { id: "usr_1", username: "akari", displayName: "Akari" },
      permissions: {
        canEdit: true,
        canDelete: true,
        canManageMembers: true,
        canChangeVisibility: false,
        canSubscribe: false,
        canClone: true,
      },
      createdAt: "2026-12-13T00:00:00Z",
      updatedAt: "2026-12-13T00:00:00Z",
    };
    const sampleList: CollectionListDTO = { items: [], total: 0 };
    const sampleItems: CollectionItemListDTO = { items: [], total: 0 };
    const sampleItem: CollectionItemDTO = {
      entry: {
        id: "kanji_umi",
        kind: "kanji",
        character: "海",
        displayName: "sea",
        strokeCount: 9,
        meanings: [],
        positions: [],
        readings: [],
      },
      parentEntryId: null,
      parentRole: null,
      note: rt("wave"),
      overlaySummary: {
        hasOverlay: false,
        readingSelectionMode: "all_except_hidden",
        activeReadingCount: 0,
        totalReadingCount: 0,
        activeReadings: [],
        customReadings: [],
        effectiveMeanings: [],
        hasMnemonic: false,
        hasNote: false,
      },
      position: 0,
      createdAt: "2026-12-13T00:00:00Z",
      updatedAt: "2026-12-13T00:00:00Z",
    };
    const sampleAddResult: AddCollectionItemsResultDTO = {
      added: [],
      skippedAlreadyPresent: [],
      skippedCoveredByEarlierItems: [],
      totalItems: 1,
    };
    const samplePresence: CollectionItemPresenceDTO = {
      presentIds: ["kanji_umi"],
      coveredByEarlier: {},
    };
    const sampleOverlay: CollectionContentOverlayDTO = {
      readingSelectionMode: "all_except_hidden",
      readingRules: [],
      customReadings: [],
      note: null,
      translations: {},
    };
    const sampleEffective: EffectiveCollectionItemDTO = {
      entry: sampleItem.entry,
      parentEntryId: null,
      parentRole: null,
      enabledLocales: ["en"],
      primaryLocale: "en",
      activeLocale: "en",
      resolvedMeaningLocale: "en",
      readings: [],
      hiddenCanonicalReadings: [],
      meanings: [],
      hiddenCanonicalMeanings: [],
      meaningMnemonic: null,
      meaningMnemonicSource: "base",
      meaningMnemonicLocale: "",
      readingMnemonic: null,
      readingMnemonicSource: "base",
      readingMnemonicLocale: "",
      canonicalMeaningMnemonic: null,
      canonicalReadingMnemonic: null,
      deckNote: null,
      deckOverlay: sampleOverlay,
    };
    const sampleReorder: ReorderResultDTO = { total: 1 };
    const sampleSub: CollectionSubscriptionDTO = {
      collectionId: "col_1",
      subscribedAt: "2026-12-13T00:00:00Z",
    };
    const sampleMember: CollectionMemberDTO = {
      userId: "usr_2",
      username: "ren",
      displayName: "Ren",
      role: "editor",
      createdAt: "2026-12-13T00:00:00Z",
      updatedAt: "2026-12-13T00:00:00Z",
    };
    const sampleMembers: CollectionMemberListDTO = { items: [sampleMember], total: 1 };
    const sampleExport: DeckExportDTO = {
      format: "momiji.deck.v1",
      exportedAt: "2026-12-30T00:00:00Z",
      deck: {
        title: "Spring Deck",
        items: [{ entry: { kind: "kanji", character: "海" } }],
        children: [],
      },
    };
    const sampleImportResult: DeckImportResultDTO = {
      collection: sampleDetail,
      deckCount: 1,
      importedItemCount: 1,
      skippedDuplicateCount: 0,
      unresolvedItems: [],
      warnings: [],
    };

    const fetchMock = vi.fn(async (req: MockRequest) => {
      calls.push({ method: req.method, url: req.url });
      if (req.method === "GET" && req.url.includes("/api/v1/collections?")) {
        return fakeResponse(200, sampleList);
      }
      if (req.method === "POST" && req.url.endsWith("/api/v1/collections")) {
        return fakeResponse(201, sampleDetail);
      }
      if (req.method === "POST" && req.url.endsWith("/api/v1/collections/col_1/children")) {
        return fakeResponse(201, sampleDetail);
      }
      if (req.method === "POST" && req.url.endsWith("/api/v1/collections/col_1/children/attach")) {
        return fakeResponse(200, sampleDetail);
      }
      if (req.method === "PUT" && req.url.endsWith("/api/v1/collections/col_1/children/order")) {
        return fakeResponse(200, sampleReorder);
      }
      if (req.method === "GET" && req.url.includes("/api/v1/collections/col_1/items?")) {
        return fakeResponse(200, sampleItems);
      }
      if (req.method === "POST" && req.url.includes("/api/v1/collections/col_1/items?")) {
        return fakeResponse(200, sampleAddResult);
      }
      if (req.method === "POST" && req.url.endsWith("/api/v1/collections/col_1/items/presence")) {
        return fakeResponse(200, samplePresence);
      }
      if (
        req.method === "POST" &&
        req.url.includes("/api/v1/collections/col_1/items/kanji_umi/move")
      ) {
        return fakeResponse(200, sampleItem);
      }
      if (
        req.method === "PUT" &&
        req.url.endsWith("/api/v1/collections/col_1/items/kanji_umi/overlay")
      ) {
        return fakeResponse(200, sampleOverlay);
      }
      if (
        req.method === "GET" &&
        req.url.includes("/api/v1/collections/col_1/items/kanji_umi/effective")
      ) {
        return fakeResponse(200, sampleEffective);
      }
      if (req.method === "PATCH" && req.url.includes("/api/v1/collections/col_1/items/kanji_umi")) {
        return fakeResponse(200, sampleItem);
      }
      if (
        req.method === "DELETE" &&
        req.url.endsWith("/api/v1/collections/col_1/items/kanji_umi")
      ) {
        return fakeResponse(204);
      }
      if (req.method === "PUT" && req.url.endsWith("/api/v1/collections/col_1/items/order")) {
        return fakeResponse(200, sampleReorder);
      }
      if (req.method === "POST" && req.url.endsWith("/api/v1/collections/col_1/clone")) {
        return fakeResponse(201, sampleDetail);
      }
      if (req.method === "GET" && req.url.includes("/api/v1/collections/col_1/export")) {
        return fakeResponse(200, sampleExport);
      }
      if (req.method === "POST" && req.url.endsWith("/api/v1/collections/import")) {
        return fakeResponse(201, sampleImportResult);
      }
      if (req.method === "PUT" && req.url.endsWith("/api/v1/collections/col_1/subscription")) {
        return fakeResponse(200, sampleSub);
      }
      if (req.method === "DELETE" && req.url.endsWith("/api/v1/collections/col_1/subscription")) {
        return fakeResponse(204);
      }
      if (req.method === "GET" && req.url.endsWith("/api/v1/collections/col_1/members")) {
        return fakeResponse(200, sampleMembers);
      }
      if (req.method === "POST" && req.url.endsWith("/api/v1/collections/col_1/members")) {
        return fakeResponse(201, sampleMember);
      }
      if (req.method === "PATCH" && req.url.endsWith("/api/v1/collections/col_1/members/usr_2")) {
        return fakeResponse(200, sampleMember);
      }
      if (req.method === "DELETE" && req.url.endsWith("/api/v1/collections/col_1/members/usr_2")) {
        return fakeResponse(204);
      }
      if (req.method === "DELETE" && req.url.endsWith("/api/v1/collections/col_1")) {
        return fakeResponse(204);
      }
      if (req.url.includes("/api/v1/collections/col_1")) {
        return fakeResponse(200, sampleDetail);
      }
      return fakeResponse(404);
    });

    const client = createApiClient({
      baseUrl: "http://localhost",
      fetch: fetchMock as never,
    });

    await client.collections.list({ scope: "mine", excludeSubtreeOf: "col_1" });
    await client.collections.create({ title: "Spring", visibility: "private" });
    await client.collections.get("col_1", { locale: "de" });
    await client.collections.update("col_1", { title: "Updated" });
    await client.collections.createChild("col_1", { title: "Chapter 1" });
    await client.collections.attachChild("col_1", {
      sourceCollectionId: "col_2",
      mode: "move",
    });
    await client.collections.reorderChildren("col_1", { childIds: ["child_1"] });
    await client.collections.listItems("col_1", { locale: "en", kind: "kanji" });
    await client.collections.addItems(
      "col_1",
      { entries: [{ entryId: "kanji_umi" }], includeComponents: "direct" },
      { locale: "en" },
    );
    await client.collections.checkPresence("col_1", { entryIds: ["kanji_umi"] });
    await client.collections.patchItem("col_1", "kanji_umi", { note: "wave" }, { locale: "en" });
    await client.collections.moveItem(
      "col_1",
      "kanji_umi",
      { targetCollectionId: "col_2" },
      { locale: "en" },
    );
    await client.collections.updateItemOverlay("col_1", "kanji_umi", {
      readingSelectionMode: "all_except_hidden",
      note: "lesson 1",
      translations: {},
    });
    await client.collections.getEffectiveItem("col_1", "kanji_umi", { locale: "en" });
    await client.collections.removeItem("col_1", "kanji_umi");
    await client.collections.reorderItems("col_1", { entryIds: ["kanji_umi"] });
    await client.collections.clone("col_1");
    const exportedDefault = await client.collections.export("col_1");
    expect(exportedDefault.format).toBe("momiji.deck.v1");
    const exportedNoNotes = await client.collections.export("col_1", { includeNotes: false });
    expect(exportedNoNotes.deck.title).toBe("Spring Deck");
    const imported = await client.collections.import({
      payload: sampleExport,
      unresolvedEntryPolicy: "skip",
    });
    expect(imported.deckCount).toBe(1);
    await client.collections.subscribe("col_1");
    await client.collections.unsubscribe("col_1");
    await client.collections.listMembers("col_1");
    await client.collections.addMember("col_1", { username: "ren", role: "editor" });
    await client.collections.updateMember("col_1", "usr_2", { role: "viewer" });
    await client.collections.removeMember("col_1", "usr_2");
    await client.collections.remove("col_1");

    expect(calls).toEqual([
      {
        method: "GET",
        url: "http://localhost/api/v1/collections?scope=mine&excludeSubtreeOf=col_1",
      },
      { method: "POST", url: "http://localhost/api/v1/collections" },
      { method: "GET", url: "http://localhost/api/v1/collections/col_1?locale=de" },
      { method: "PATCH", url: "http://localhost/api/v1/collections/col_1" },
      { method: "POST", url: "http://localhost/api/v1/collections/col_1/children" },
      { method: "POST", url: "http://localhost/api/v1/collections/col_1/children/attach" },
      { method: "PUT", url: "http://localhost/api/v1/collections/col_1/children/order" },
      {
        method: "GET",
        url: "http://localhost/api/v1/collections/col_1/items?locale=en&kind=kanji",
      },
      { method: "POST", url: "http://localhost/api/v1/collections/col_1/items?locale=en" },
      { method: "POST", url: "http://localhost/api/v1/collections/col_1/items/presence" },
      {
        method: "PATCH",
        url: "http://localhost/api/v1/collections/col_1/items/kanji_umi?locale=en",
      },
      {
        method: "POST",
        url: "http://localhost/api/v1/collections/col_1/items/kanji_umi/move?locale=en",
      },
      {
        method: "PUT",
        url: "http://localhost/api/v1/collections/col_1/items/kanji_umi/overlay",
      },
      {
        method: "GET",
        url: "http://localhost/api/v1/collections/col_1/items/kanji_umi/effective?locale=en",
      },
      { method: "DELETE", url: "http://localhost/api/v1/collections/col_1/items/kanji_umi" },
      { method: "PUT", url: "http://localhost/api/v1/collections/col_1/items/order" },
      { method: "POST", url: "http://localhost/api/v1/collections/col_1/clone" },
      { method: "GET", url: "http://localhost/api/v1/collections/col_1/export" },
      {
        method: "GET",
        url: "http://localhost/api/v1/collections/col_1/export?includeNotes=false",
      },
      { method: "POST", url: "http://localhost/api/v1/collections/import" },
      { method: "PUT", url: "http://localhost/api/v1/collections/col_1/subscription" },
      { method: "DELETE", url: "http://localhost/api/v1/collections/col_1/subscription" },
      { method: "GET", url: "http://localhost/api/v1/collections/col_1/members" },
      { method: "POST", url: "http://localhost/api/v1/collections/col_1/members" },
      { method: "PATCH", url: "http://localhost/api/v1/collections/col_1/members/usr_2" },
      { method: "DELETE", url: "http://localhost/api/v1/collections/col_1/members/usr_2" },
      { method: "DELETE", url: "http://localhost/api/v1/collections/col_1" },
    ]);
  });

  it("fetches admin config via GET /api/v1/admin/config", async () => {
    const sampleConfig: AdminConfigDTO = {
      registrationMode: "invite",
      resetLinkDefaultTtlSeconds: 1800,
      resetLinkMaxTtlSeconds: 86400,
      inviteDefaultTtlSeconds: 604800,
    };
    const calls: Array<{ method: string; url: string; aborted: boolean }> = [];
    const controller = createRuntimeAbortController();

    const fetchMock = vi.fn(async (req: MockRequest) => {
      calls.push({
        method: req.method,
        url: req.url,
        aborted: Boolean(req.signal?.aborted),
      });
      if (req.method === "GET" && req.url.endsWith("/api/v1/admin/config")) {
        return fakeResponse(200, sampleConfig);
      }
      return fakeResponse(404);
    });

    const client = createApiClient({
      baseUrl: "http://localhost",
      fetch: fetchMock as never,
    });

    const config = await client.admin.getConfig({ signal: controller.signal });
    expect(config).toEqual(sampleConfig);
    expect(calls).toEqual([
      {
        method: "GET",
        url: "http://localhost/api/v1/admin/config",
        aborted: false,
      },
    ]);
  });

  it("lists unified lexicon entries via GET /api/v1/lexicon/entries", async () => {
    const sampleEntries: LexiconEntryList = {
      items: [
        {
          id: "kanji_umi",
          kind: "kanji",
          character: "海",
          strokeCount: 9,
          resolvedLocale: "en",
          tags: [],
          kanji: {
            codepoint: "U+6D77",
            jlptLevel: 4,
            meanings: [{ text: "sea", isPrimary: true, sortOrder: 0 }],
            readings: [],
          },
          createdAt: "2026-12-13T00:00:00Z",
          updatedAt: "2026-12-13T00:00:00Z",
        },
      ],
      total: 1,
      kanjiTotal: 1,
      radicalTotal: 0,
      vocabTotal: 0,
    };

    const calls: string[] = [];
    const fetchMock = vi.fn(async (req: MockRequest) => {
      calls.push(req.url);
      if (req.method === "GET" && req.url.includes("/api/v1/lexicon/entries")) {
        return fakeResponse(200, sampleEntries);
      }
      return fakeResponse(404);
    });

    const client = createApiClient({
      baseUrl: "http://localhost",
      fetch: fetchMock as never,
    });

    const result = await client.lexicon.listEntries({
      locale: "en",
      q: "water",
      minStrokes: 3,
      maxStrokes: 9,
      sort: "strokes",
      order: "asc",
      limit: 24,
    });
    expect(result).toEqual(sampleEntries);
    expect(calls).toEqual([
      "http://localhost/api/v1/lexicon/entries?locale=en&q=water&minStrokes=3&maxStrokes=9&sort=strokes&order=asc&limit=24",
    ]);
  });

  it("calls vocab suggestions, external kanji, and patch item overlay endpoints", async () => {
    const calls: Array<{ method: string; url: string; body?: unknown }> = [];
    const sampleSuggestions: VocabSuggestionsDTO = {
      items: [],
      readingFacets: [],
      scopeMeta: {
        requestedScope: "deck",
        effectiveScope: "deck",
        deckKanjiCount: 4,
        earlierCollectionCount: 1,
        externalLearnedKanjiCount: 0,
        learnedScopeAvailable: false,
      },
      total: 0,
    };
    const sampleExternal: ExternalKanjiReportDTO = {
      affectedVocabCount: 0,
      externalKanjiCount: 0,
      items: [],
    };
    const sampleOverlay: CollectionContentOverlayDTO = {
      readingSelectionMode: "selected_only",
      readingRules: [{ readingType: "on", reading: "セイ", okurigana: "" }],
      customReadings: [],
      note: null,
      translations: {},
    };

    const fetchMock = vi.fn(
      async (req: MockRequest & { clone: () => { json: () => Promise<unknown> } }) => {
        let body: unknown;
        if (req.method === "PATCH") {
          body = await req.clone().json();
        }
        calls.push({ method: req.method, url: req.url, body });
        if (req.url.includes("/vocab-suggestions")) {
          return fakeResponse(200, sampleSuggestions);
        }
        if (req.url.includes("/external-kanji")) {
          return fakeResponse(200, sampleExternal);
        }
        if (req.url.includes("/overlay")) {
          return fakeResponse(200, sampleOverlay);
        }
        return fakeResponse(404);
      },
    );

    const client = createApiClient({
      baseUrl: "http://localhost",
      fetch: fetchMock as never,
    });

    expect(
      await client.collections.listVocabSuggestions("col_1", "k_sei", {
        scope: "learned",
        reading: "セイ",
        includeUsuallyKana: true,
        q: "生",
        locale: "en",
        limit: 25,
      }),
    ).toEqual(sampleSuggestions);

    expect(
      await client.collections.getExternalKanji("col_1", {
        locale: "de",
        includeSubcollections: true,
      }),
    ).toEqual(sampleExternal);

    expect(
      await client.collections.patchItemOverlay("col_1", "k_sei", {
        readingSelectionMode: "selected_only",
        readingRules: [{ readingType: "on", reading: "セイ", okurigana: "" }],
      }),
    ).toEqual(sampleOverlay);

    expect(calls[0]).toMatchObject({
      method: "GET",
      url: expect.stringContaining(
        "/api/v1/collections/col_1/kanji/k_sei/vocab-suggestions?scope=learned&reading=",
      ),
    });
    expect(calls[0]?.url).toContain("includeUsuallyKana=true");
    expect(calls[0]?.url).toContain("locale=en");
    expect(calls[0]?.url).toContain("limit=25");
    expect(calls[1]).toEqual({
      method: "GET",
      url: "http://localhost/api/v1/collections/col_1/external-kanji?locale=de&includeSubcollections=true",
      body: undefined,
    });
    expect(calls[2]).toEqual({
      method: "PATCH",
      url: "http://localhost/api/v1/collections/col_1/items/k_sei/overlay",
      body: {
        readingSelectionMode: "selected_only",
        readingRules: [{ readingType: "on", reading: "セイ", okurigana: "" }],
      },
    });
  });

  it("calls all 7 study session endpoints with compacted query params and bodies", async () => {
    const sampleSession: StudySessionDetailDTO = {
      id: "ses_12345678",
      kind: "adhoc",
      status: "active",
      source: {
        kind: "collection",
        collectionId: "col_12345678",
        collectionTitle: "Genki I",
        includeSubcollections: true,
        activeLocale: "en",
      },
      order: "deck_interleaved",
      retryMissed: true,
      cardTypes: ["kanji_meaning", "kanji_reading", "vocab_meaning", "vocab_reading"],
      settings: {
        modality: "typed",
        meaningStrictness: "any_one",
        readingStrictness: "count_shown",
        okuriganaMode: "guided",
      },
      progress: {
        totalCards: 4,
        clearedCards: 0,
        failedCards: 0,
        remainingCards: 4,
        firstTryCorrectCards: 0,
        totalAttempts: 0,
        accuracy: null,
      },
      currentCard: {
        id: "crd_12345678",
        cardType: "kanji_meaning",
        facetKey: "meaning",
        entryId: "k_umi",
        entryKind: "kanji",
        status: "pending",
        attemptCount: 0,
        wrongCount: 0,
        lastOutcome: null,
        lastOverridden: false,
        payload: {
          character: "海",
          activeLocale: "en",
          resolvedMeaningLocale: "en",
          meanings: [{ text: "sea", isPrimary: true, source: "base" }],
          userSynonyms: [],
          meaningMnemonic: rt("Water every day."),
          meaningMnemonicLocale: "en",
          meaningMnemonicSource: "base",
          userMeaningMnemonic: null,
          deckNote: null,
          components: [],
          strokeCount: 9,
          jlptLevel: 4,
          joyoGrade: 2,
        },
      },
      upcomingCards: [],
      createdAt: "2026-12-22T10:00:00Z",
      updatedAt: "2026-12-22T10:00:00Z",
      lastActivityAt: "2026-12-22T10:00:00Z",
      completedAt: null,
      expiresAt: "2027-01-21T10:00:00Z",
    };

    const sampleList: ListStudySessionsResponseDTO = {
      items: [
        {
          id: sampleSession.id,
          kind: sampleSession.kind,
          status: sampleSession.status,
          source: sampleSession.source,
          order: sampleSession.order,
          retryMissed: sampleSession.retryMissed,
          cardTypes: sampleSession.cardTypes,
          settings: sampleSession.settings,
          progress: sampleSession.progress,
          createdAt: sampleSession.createdAt,
          updatedAt: sampleSession.updatedAt,
          lastActivityAt: sampleSession.lastActivityAt,
          completedAt: sampleSession.completedAt,
          expiresAt: sampleSession.expiresAt,
        },
      ],
      total: 1,
    };

    const calls: Array<{ method: string; url: string; body: unknown; aborted?: boolean }> = [];
    const fetchMock = vi.fn(async (req: MockRequest & { text?: () => Promise<string> }) => {
      const rawBody = typeof req.text === "function" ? await req.text() : "";
      const body = rawBody ? JSON.parse(rawBody) : undefined;
      calls.push({ method: req.method, url: req.url, body, aborted: req.signal?.aborted });

      if (req.method === "DELETE") {
        return fakeResponse(204);
      }
      const path = req.url.replace(/^http:\/\/localhost/, "").split("?")[0] ?? "";
      if (req.method === "GET" && path === "/api/v1/study/sessions") {
        return fakeResponse(200, sampleList);
      }
      return fakeResponse(
        req.method === "POST" && path === "/api/v1/study/sessions" ? 201 : 200,
        sampleSession,
      );
    });

    const controller = createRuntimeAbortController();
    const client = createApiClient({
      baseUrl: "http://localhost",
      fetch: fetchMock as never,
    });

    expect(
      await client.study.create(
        {
          source: {
            kind: "collection",
            collectionId: "col_12345678",
            includeSubcollections: true,
          },
          options: {
            cardTypes: ["kanji_meaning"],
            order: "shuffled_interleaved",
            retryMissed: false,
            maxEntries: 50,
            settings: { meaningStrictness: "all_shown" },
          },
        },
        { signal: controller.signal },
      ),
    ).toEqual(sampleSession);

    expect(
      await client.study.list({
        status: "active",
        sourceCollectionId: undefined,
        limit: 10,
      }),
    ).toEqual(sampleList);

    expect(await client.study.get("ses_12345678")).toEqual(sampleSession);

    expect(
      await client.study.updateSettings("ses_12345678", {
        settings: { modality: "flip", okuriganaMode: "strict" },
      }),
    ).toEqual(sampleSession);

    expect(
      await client.study.recordResult("ses_12345678", "crd_12345678", {
        outcome: "correct",
        overridden: false,
        durationMs: 2400,
        attemptKey: "attempt-1",
      }),
    ).toEqual(sampleSession);

    expect(await client.study.abandon("ses_12345678")).toEqual(sampleSession);
    await expect(client.study.delete("ses_12345678")).resolves.toBeUndefined();

    expect(calls).toEqual([
      {
        method: "POST",
        url: "http://localhost/api/v1/study/sessions",
        body: {
          source: {
            kind: "collection",
            collectionId: "col_12345678",
            includeSubcollections: true,
          },
          options: {
            cardTypes: ["kanji_meaning"],
            order: "shuffled_interleaved",
            retryMissed: false,
            maxEntries: 50,
            settings: { meaningStrictness: "all_shown" },
          },
        },
        aborted: false,
      },
      {
        method: "GET",
        url: "http://localhost/api/v1/study/sessions?status=active&limit=10",
        body: undefined,
        aborted: false,
      },
      {
        method: "GET",
        url: "http://localhost/api/v1/study/sessions/ses_12345678",
        body: undefined,
        aborted: false,
      },
      {
        method: "PATCH",
        url: "http://localhost/api/v1/study/sessions/ses_12345678",
        body: { settings: { modality: "flip", okuriganaMode: "strict" } },
        aborted: false,
      },
      {
        method: "POST",
        url: "http://localhost/api/v1/study/sessions/ses_12345678/cards/crd_12345678/result",
        body: {
          outcome: "correct",
          overridden: false,
          durationMs: 2400,
          attemptKey: "attempt-1",
        },
        aborted: false,
      },
      {
        method: "POST",
        url: "http://localhost/api/v1/study/sessions/ses_12345678/abandon",
        body: undefined,
        aborted: false,
      },
      {
        method: "DELETE",
        url: "http://localhost/api/v1/study/sessions/ses_12345678",
        body: undefined,
        aborted: false,
      },
    ]);
  });
});
