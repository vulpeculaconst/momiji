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
export type AdminUserListParams = NonNullable<
  paths["/api/v1/admin/users"]["get"]["parameters"]["query"]
>;
export type AdminInviteListParams = NonNullable<
  paths["/api/v1/admin/invites"]["get"]["parameters"]["query"]
>;

export type SetupInput = components["schemas"]["SetupInputDTOBody"];
export type LoginInput = components["schemas"]["LoginInputDTOBody"];
export type RegisterInput = components["schemas"]["RegisterInputDTOBody"];
export type ConfirmPasswordResetInput = components["schemas"]["ConfirmPasswordResetInputDTOBody"];
export type PatchMeInput = components["schemas"]["PatchMeInputDTOBody"];
export type ChangePasswordInput = components["schemas"]["ChangePasswordInputDTOBody"];
export type AdminCreateUserInput = components["schemas"]["AdminCreateUserInputDTOBody"];
export type AdminPatchUserInput = components["schemas"]["AdminPatchUserInputDTOBody"];
export type CreateResetLinkInput = components["schemas"]["CreateResetLinkInputDTOBody"];
export type CreateInviteInput = components["schemas"]["CreateInviteInputDTOBody"];

export type AuthStatusResponse = components["schemas"]["AuthStatusDTO"];
export type AuthSessionResponse = components["schemas"]["AuthSessionDTO"];
export type MeProfileResponse = components["schemas"]["MeProfileDTO"];
export type SessionListResponse = components["schemas"]["ListSessionsOutputBody"];
export type ChangePasswordResponse = components["schemas"]["ChangePasswordDTO"];
export type AdminUserResponse = components["schemas"]["AdminUserDTO"];
export type AdminUserListResponse = components["schemas"]["ListAdminUsersOutputBody"];
export type AdminCreateUserResponse = components["schemas"]["AdminCreateUserOutputBody"];
export type GeneratedTokenLinkResponse = components["schemas"]["GeneratedTokenLinkDTO"];
export type InviteListResponse = components["schemas"]["ListInvitesOutputBody"];
export type CreateInviteResponse = components["schemas"]["CreateInviteOutputBody"];

export interface MomijiClientOptions extends ClientOptions {
  /** Optional async/sync bearer token provider for native/mobile clients. */
  getBearerToken?: () => string | null | undefined | Promise<string | null | undefined>;
  /** Fires on HTTP 401/403 API error responses before throwing ApiError. */
  onAuthError?: (error: ApiError) => void;
}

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
      return "auth.forbidden";
    case 404:
      return "not_found";
    case 405:
      return "request.method_not_allowed";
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
    case 503:
      return "service_unavailable";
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

type AuthErrorHook = (error: ApiError) => void;

function handleErrorResponse(
  res: { error?: unknown; response: { ok: boolean; status: number } },
  onAuthError?: AuthErrorHook,
): never {
  const err = parseApiError(res.response.status, res.error);
  if (err.status === 401 || err.status === 403) {
    onAuthError?.(err);
  }
  throw err;
}

function unwrapJsonResponse<T>(
  res: {
    data?: T;
    error?: unknown;
    response: { ok: boolean; status: number };
  },
  onAuthError?: AuthErrorHook,
): T {
  const { status } = res.response;
  if (!res.response.ok || res.error !== undefined) {
    handleErrorResponse(res, onAuthError);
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

function unwrapEmptyResponse(
  res: {
    error?: unknown;
    response: { ok: boolean; status: number };
  },
  onAuthError?: AuthErrorHook,
): void {
  if (!res.response.ok || res.error !== undefined) {
    handleErrorResponse(res, onAuthError);
  }
}

export type MomijiRawClient = ReturnType<typeof createClient<paths>>;

export interface MomijiApiClient {
  raw: MomijiRawClient;
  auth: {
    status: (opts?: RequestOptions) => Promise<AuthStatusResponse>;
    setup: (body: SetupInput, opts?: RequestOptions) => Promise<AuthSessionResponse>;
    login: (body: LoginInput, opts?: RequestOptions) => Promise<AuthSessionResponse>;
    register: (body: RegisterInput, opts?: RequestOptions) => Promise<AuthSessionResponse>;
    logout: (opts?: RequestOptions) => Promise<void>;
    confirmPasswordReset: (body: ConfirmPasswordResetInput, opts?: RequestOptions) => Promise<void>;
  };
  me: {
    get: (opts?: RequestOptions) => Promise<MeProfileResponse>;
    patch: (body: PatchMeInput, opts?: RequestOptions) => Promise<MeProfileResponse>;
    changePassword: (
      body: ChangePasswordInput,
      opts?: RequestOptions,
    ) => Promise<ChangePasswordResponse>;
    listSessions: (opts?: RequestOptions) => Promise<SessionListResponse>;
    revokeSession: (sessionId: string, opts?: RequestOptions) => Promise<void>;
    revokeOtherSessions: (opts?: RequestOptions) => Promise<void>;
  };
  admin: {
    listUsers: (
      params?: AdminUserListParams,
      opts?: RequestOptions,
    ) => Promise<AdminUserListResponse>;
    createUser: (
      body: AdminCreateUserInput,
      opts?: RequestOptions,
    ) => Promise<AdminCreateUserResponse>;
    getUser: (userId: string, opts?: RequestOptions) => Promise<AdminUserResponse>;
    patchUser: (
      userId: string,
      body: AdminPatchUserInput,
      opts?: RequestOptions,
    ) => Promise<AdminUserResponse>;
    createResetLink: (
      userId: string,
      body?: CreateResetLinkInput,
      opts?: RequestOptions,
    ) => Promise<GeneratedTokenLinkResponse>;
    revokeUserSessions: (userId: string, opts?: RequestOptions) => Promise<void>;
    listInvites: (
      params?: AdminInviteListParams,
      opts?: RequestOptions,
    ) => Promise<InviteListResponse>;
    createInvite: (
      body?: CreateInviteInput,
      opts?: RequestOptions,
    ) => Promise<CreateInviteResponse>;
    revokeInvite: (inviteId: string, opts?: RequestOptions) => Promise<void>;
  };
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

export function createApiClient(
  baseUrlOrOptions: string | MomijiClientOptions = "",
): MomijiApiClient {
  const { getBearerToken, onAuthError, ...rawInputOpts }: MomijiClientOptions =
    typeof baseUrlOrOptions === "string" ? { baseUrl: baseUrlOrOptions } : baseUrlOrOptions;

  const clientOpts: ClientOptions = {
    credentials: "same-origin",
    ...rawInputOpts,
  };

  const raw = createClient<paths>(clientOpts);
  raw.use({
    async onRequest({ request }) {
      if (!request.headers.has("Accept")) {
        request.headers.set("Accept", "application/json");
      }
      if (getBearerToken && !request.headers.has("Authorization")) {
        const token = await getBearerToken();
        if (token) {
          request.headers.set("Authorization", `Bearer ${token}`);
        }
      }
      return request;
    },
  });

  async function execJson<T>(
    call: Promise<{
      data?: T;
      error?: unknown;
      response: { ok: boolean; status: number };
    }>,
  ): Promise<T> {
    const res = await call.catch((err: unknown) => {
      throw toNetworkApiError(err);
    });
    return unwrapJsonResponse(res, onAuthError);
  }

  async function execEmpty(
    call: Promise<{
      error?: unknown;
      response: { ok: boolean; status: number };
    }>,
  ): Promise<void> {
    const res = await call.catch((err: unknown) => {
      throw toNetworkApiError(err);
    });
    unwrapEmptyResponse(res, onAuthError);
  }

  function signalOpt(opts?: RequestOptions) {
    return opts?.signal !== undefined ? { signal: opts.signal } : {};
  }

  return {
    raw,
    auth: {
      status: (opts) => execJson(raw.GET("/api/v1/auth/status", signalOpt(opts))),
      setup: (body, opts) => execJson(raw.POST("/api/v1/auth/setup", { body, ...signalOpt(opts) })),
      login: (body, opts) => execJson(raw.POST("/api/v1/auth/login", { body, ...signalOpt(opts) })),
      register: (body, opts) =>
        execJson(raw.POST("/api/v1/auth/register", { body, ...signalOpt(opts) })),
      logout: (opts) => execEmpty(raw.POST("/api/v1/auth/logout", signalOpt(opts))),
      confirmPasswordReset: (body, opts) =>
        execEmpty(raw.POST("/api/v1/auth/password-reset/confirm", { body, ...signalOpt(opts) })),
    },

    me: {
      get: (opts) => execJson(raw.GET("/api/v1/me", signalOpt(opts))),
      patch: (body, opts) => execJson(raw.PATCH("/api/v1/me", { body, ...signalOpt(opts) })),
      changePassword: (body, opts) =>
        execJson(raw.POST("/api/v1/me/password", { body, ...signalOpt(opts) })),
      listSessions: (opts) => execJson(raw.GET("/api/v1/me/sessions", signalOpt(opts))),
      revokeSession: (sessionId, opts) =>
        execEmpty(
          raw.DELETE("/api/v1/me/sessions/{sessionId}", {
            params: { path: { sessionId } },
            ...signalOpt(opts),
          }),
        ),
      revokeOtherSessions: (opts) =>
        execEmpty(raw.POST("/api/v1/me/sessions/revoke-others", signalOpt(opts))),
    },

    admin: {
      listUsers: (params, opts) => {
        const query = compactQuery(params);
        return execJson(
          raw.GET("/api/v1/admin/users", {
            ...(query ? { params: { query } } : {}),
            ...signalOpt(opts),
          }),
        );
      },
      createUser: (body, opts) =>
        execJson(raw.POST("/api/v1/admin/users", { body, ...signalOpt(opts) })),
      getUser: (userId, opts) =>
        execJson(
          raw.GET("/api/v1/admin/users/{userId}", {
            params: { path: { userId } },
            ...signalOpt(opts),
          }),
        ),
      patchUser: (userId, body, opts) =>
        execJson(
          raw.PATCH("/api/v1/admin/users/{userId}", {
            params: { path: { userId } },
            body,
            ...signalOpt(opts),
          }),
        ),
      createResetLink: (userId, body, opts) =>
        execJson(
          raw.POST("/api/v1/admin/users/{userId}/reset-link", {
            params: { path: { userId } },
            body: body ?? {},
            ...signalOpt(opts),
          }),
        ),
      revokeUserSessions: (userId, opts) =>
        execEmpty(
          raw.POST("/api/v1/admin/users/{userId}/revoke-sessions", {
            params: { path: { userId } },
            ...signalOpt(opts),
          }),
        ),
      listInvites: (params, opts) => {
        const query = compactQuery(params);
        return execJson(
          raw.GET("/api/v1/admin/invites", {
            ...(query ? { params: { query } } : {}),
            ...signalOpt(opts),
          }),
        );
      },
      createInvite: (body, opts) =>
        execJson(raw.POST("/api/v1/admin/invites", { body: body ?? {}, ...signalOpt(opts) })),
      revokeInvite: (inviteId, opts) =>
        execEmpty(
          raw.DELETE("/api/v1/admin/invites/{inviteId}", {
            params: { path: { inviteId } },
            ...signalOpt(opts),
          }),
        ),
    },

    kanji: {
      list: (params, opts) => {
        const query = compactQuery(params);
        return execJson(
          raw.GET("/api/v1/kanji", {
            ...(query ? { params: { query } } : {}),
            ...signalOpt(opts),
          }),
        );
      },

      get: (kanjiId, params, opts) => {
        const query = compactQuery(params);
        return execJson(
          raw.GET("/api/v1/kanji/{kanjiId}", {
            params: {
              path: { kanjiId },
              ...(query ? { query } : {}),
            },
            ...signalOpt(opts),
          }),
        );
      },
    },

    radicals: {
      list: (params, opts) => {
        const query = compactQuery(params);
        return execJson(
          raw.GET("/api/v1/radicals", {
            ...(query ? { params: { query } } : {}),
            ...signalOpt(opts),
          }),
        );
      },

      get: (radicalId, params, opts) => {
        const query = compactQuery(params);
        return execJson(
          raw.GET("/api/v1/radicals/{radicalId}", {
            params: {
              path: { radicalId },
              ...(query ? { query } : {}),
            },
            ...signalOpt(opts),
          }),
        );
      },
    },

    lexicon: {
      listAttributions: (opts) =>
        execJson(raw.GET("/api/v1/lexicon/attributions", signalOpt(opts))),
    },
  };
}
