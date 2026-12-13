import createClient, { type ClientOptions } from "openapi-fetch";
import type { LocaleCode } from "../i18n/index.js";
import type { components, paths } from "./schema.js";

export type ApiPaths = paths;
export type ApiErrorPayload = components["schemas"]["APIError"];
export type ValidationIssue = components["schemas"]["ValidationIssue"];

export type KanjiList = components["schemas"]["KanjiListDTO"];
export type KanjiListItem = components["schemas"]["KanjiListItemDTO"];
export type KanjiDetail = components["schemas"]["KanjiDetailDTO"];
export type KanjiReading = components["schemas"]["KanjiReadingDTO"];
export type KanjiMeaning = components["schemas"]["KanjiMeaningDTO"];
export type KanjiComponentRef = components["schemas"]["KanjiComponentRefDTO"];
export type KangxiRadicalRef = components["schemas"]["KangxiRadicalRefDTO"];
export type DerivedRadicalRef = components["schemas"]["DerivedRadicalRefDTO"];
export type KanjiTag = components["schemas"]["KanjiTagDTO"];
export type KanjiTranslation = components["schemas"]["KanjiTranslationDTO"];

export type RadicalList = components["schemas"]["RadicalListDTO"];
export type RadicalListItem = components["schemas"]["RadicalListItemDTO"];
export type RadicalDetail = components["schemas"]["RadicalDetailDTO"];
export type RadicalVariant = components["schemas"]["RadicalVariantDTO"];
export type RadicalOriginKanjiRef = components["schemas"]["RadicalOriginKanjiRefDTO"];
export type RadicalTag = components["schemas"]["RadicalTagDTO"];
export type RadicalTranslation = components["schemas"]["RadicalTranslationDTO"];

export type Attribution = components["schemas"]["AttributionDTO"];
export type AttributionList = components["schemas"]["AttributionListDTO"];

export type KanjiListParams = NonNullable<paths["/api/v1/kanji"]["get"]["parameters"]["query"]>;
export type RadicalListParams = NonNullable<
  paths["/api/v1/radicals"]["get"]["parameters"]["query"]
>;

export type RequestSignal = NonNullable<ClientOptions["signal"]>;

export interface RequestOptions {
  signal?: RequestSignal;
}

export class ApiError extends Error {
  readonly status: number;
  readonly code: string;
  readonly requestId?: string;
  readonly issues: ValidationIssue[];

  constructor(params: {
    status: number;
    code: string;
    message: string;
    requestId?: string;
    issues?: ValidationIssue[];
  }) {
    super(params.message);
    this.name = "ApiError";
    this.status = params.status;
    this.code = params.code;
    this.requestId = params.requestId;
    this.issues = params.issues ?? [];
  }

  get isNetworkError(): boolean {
    return this.status === 0 || this.code === "network.error";
  }

  get isValidationError(): boolean {
    return this.status === 422 && this.issues.length > 0;
  }

  issueFor(field: string): ValidationIssue | undefined {
    return this.issues.find((issue) => issue.field === field);
  }
}

export function parseApiError(status: number, payload: unknown): ApiError {
  if (payload && typeof payload === "object") {
    const obj = payload as Record<string, unknown>;
    const code = typeof obj.code === "string" && obj.code ? obj.code : defaultErrorCode(status);
    const message =
      typeof obj.message === "string" && obj.message
        ? obj.message
        : `Request failed with status ${status}`;
    const requestId = typeof obj.requestId === "string" ? obj.requestId : undefined;
    const issues = Array.isArray(obj.issues) ? obj.issues.filter(isValidationIssue) : [];

    return new ApiError({ status, code, message, requestId, issues });
  }

  return new ApiError({
    status,
    code: defaultErrorCode(status),
    message: `Request failed with status ${status}`,
  });
}

function isValidationIssue(value: unknown): value is ValidationIssue {
  if (!value || typeof value !== "object") {
    return false;
  }
  const candidate = value as Record<string, unknown>;
  return typeof candidate.code === "string" && candidate.code.length > 0;
}

function defaultErrorCode(status: number): string {
  switch (status) {
    case 400:
      return "request.invalid";
    case 401:
      return "auth.unauthorized";
    case 403:
      return "csrf.blocked";
    case 404:
      return "not_found";
    case 409:
      return "conflict";
    case 413:
      return "request.too_large";
    case 415:
      return "request.unsupported_media_type";
    case 422:
      return "validation.failed";
    case 429:
      return "rate_limited";
    default:
      return status >= 500 ? "internal_error" : "request.error";
  }
}

export function toNetworkApiError(cause: unknown): ApiError {
  const message = cause instanceof Error ? cause.message : "Network request failed";
  return new ApiError({
    status: 0,
    code: "network.error",
    message,
  });
}

function compactQuery<T extends Record<string, unknown>>(params?: T): T | undefined {
  if (!params) {
    return undefined;
  }
  const cleaned: Record<string, unknown> = {};
  let hasEntries = false;
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined) {
      cleaned[key] = value;
      hasEntries = true;
    }
  }
  return hasEntries ? (cleaned as T) : undefined;
}

function unwrapJsonResponse<T>(res: {
  data?: T;
  error?: unknown;
  response: { ok: boolean; status: number };
}): T {
  const { status } = res.response;
  if (!res.response.ok || res.error !== undefined) {
    throw parseApiError(status, res.error);
  }
  if (res.data === undefined) {
    throw new ApiError({
      status,
      code: "unexpected_response",
      message: "Empty response payload",
    });
  }
  return res.data;
}

export type MomijiRawClient = ReturnType<typeof createClient<paths>>;

export interface MomijiApiClient {
  raw: MomijiRawClient;
  kanji: {
    list: (params?: KanjiListParams, opts?: RequestOptions) => Promise<KanjiList>;
    get: (
      kanjiId: string,
      params?: { locale?: LocaleCode },
      opts?: RequestOptions,
    ) => Promise<KanjiDetail>;
  };
  radicals: {
    list: (params?: RadicalListParams, opts?: RequestOptions) => Promise<RadicalList>;
    get: (
      radicalId: string,
      params?: { locale?: LocaleCode },
      opts?: RequestOptions,
    ) => Promise<RadicalDetail>;
  };
  lexicon: {
    listAttributions: (opts?: RequestOptions) => Promise<AttributionList>;
  };
}

export function createApiClient(baseUrlOrOptions: string | ClientOptions = ""): MomijiApiClient {
  const clientOpts: ClientOptions =
    typeof baseUrlOrOptions === "string" ? { baseUrl: baseUrlOrOptions } : baseUrlOrOptions;

  const raw = createClient<paths>(clientOpts);
  raw.use({
    onRequest({ request }) {
      if (!request.headers.has("Accept")) {
        request.headers.set("Accept", "application/json");
      }
      return request;
    },
  });

  return {
    raw,
    kanji: {
      async list(params?: KanjiListParams, opts?: RequestOptions): Promise<KanjiList> {
        const query = compactQuery(params);
        const res = await raw
          .GET("/api/v1/kanji", {
            ...(query ? { params: { query } } : {}),
            ...(opts?.signal !== undefined ? { signal: opts.signal } : {}),
          })
          .catch((err: unknown) => {
            throw toNetworkApiError(err);
          });
        return unwrapJsonResponse(res);
      },

      async get(
        kanjiId: string,
        params?: { locale?: LocaleCode },
        opts?: RequestOptions,
      ): Promise<KanjiDetail> {
        const query = compactQuery(params);
        const res = await raw
          .GET("/api/v1/kanji/{kanjiId}", {
            params: {
              path: { kanjiId },
              ...(query ? { query } : {}),
            },
            ...(opts?.signal !== undefined ? { signal: opts.signal } : {}),
          })
          .catch((err: unknown) => {
            throw toNetworkApiError(err);
          });
        return unwrapJsonResponse(res);
      },
    },

    radicals: {
      async list(params?: RadicalListParams, opts?: RequestOptions): Promise<RadicalList> {
        const query = compactQuery(params);
        const res = await raw
          .GET("/api/v1/radicals", {
            ...(query ? { params: { query } } : {}),
            ...(opts?.signal !== undefined ? { signal: opts.signal } : {}),
          })
          .catch((err: unknown) => {
            throw toNetworkApiError(err);
          });
        return unwrapJsonResponse(res);
      },

      async get(
        radicalId: string,
        params?: { locale?: LocaleCode },
        opts?: RequestOptions,
      ): Promise<RadicalDetail> {
        const query = compactQuery(params);
        const res = await raw
          .GET("/api/v1/radicals/{radicalId}", {
            params: {
              path: { radicalId },
              ...(query ? { query } : {}),
            },
            ...(opts?.signal !== undefined ? { signal: opts.signal } : {}),
          })
          .catch((err: unknown) => {
            throw toNetworkApiError(err);
          });
        return unwrapJsonResponse(res);
      },
    },

    lexicon: {
      async listAttributions(opts?: RequestOptions): Promise<AttributionList> {
        const res = await (
          opts?.signal !== undefined
            ? raw.GET("/api/v1/lexicon/attributions", { signal: opts.signal })
            : raw.GET("/api/v1/lexicon/attributions")
        ).catch((err: unknown) => {
          throw toNetworkApiError(err);
        });
        return unwrapJsonResponse(res);
      },
    },
  };
}
