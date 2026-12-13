import createClient, { type ClientOptions } from "openapi-fetch";
import type { components, paths } from "./schema.js";

export type ApiPaths = paths;
export type SmokeNote = components["schemas"]["NoteDTO"];
export type SmokeNoteList = components["schemas"]["NoteListDTO"];
export type CreateSmokeNoteBody = components["schemas"]["CreateNoteBody"];
export type ApiErrorPayload = components["schemas"]["APIError"];
export type ValidationIssue = components["schemas"]["ValidationIssue"];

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
    const issues = Array.isArray(obj.issues)
      ? obj.issues.filter(isValidationIssue)
      : [];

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

export type MomijiRawClient = ReturnType<typeof createClient<paths>>;

export interface MomijiApiClient {
  raw: MomijiRawClient;
  smoke: {
    listNotes: () => Promise<SmokeNoteList>;
    createNote: (input: CreateSmokeNoteBody) => Promise<SmokeNote>;
    deleteNote: (noteId: number) => Promise<void>;
  };
}

export function createApiClient(
  baseUrlOrOptions: string | ClientOptions = "",
): MomijiApiClient {
  const opts: ClientOptions =
    typeof baseUrlOrOptions === "string" ? { baseUrl: baseUrlOrOptions } : baseUrlOrOptions;

  const raw = createClient<paths>(opts);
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
    smoke: {
      async listNotes(): Promise<SmokeNoteList> {
        let res;
        try {
          res = await raw.GET("/api/v1/smoke/notes");
        } catch (err) {
          throw toNetworkApiError(err);
        }
        if (!res.response.ok || res.error !== undefined) {
          throw parseApiError(res.response.status, res.error);
        }
        if (!res.data) {
          throw new ApiError({
            status: res.response.status,
            code: "unexpected_response",
            message: "Empty response payload",
          });
        }
        return res.data;
      },

      async createNote(input: CreateSmokeNoteBody): Promise<SmokeNote> {
        let res;
        try {
          res = await raw.POST("/api/v1/smoke/notes", {
            body: input,
          });
        } catch (err) {
          throw toNetworkApiError(err);
        }
        if (!res.response.ok || res.error !== undefined) {
          throw parseApiError(res.response.status, res.error);
        }
        if (!res.data) {
          throw new ApiError({
            status: res.response.status,
            code: "unexpected_response",
            message: "Empty response payload",
          });
        }
        return res.data;
      },

      async deleteNote(noteId: number): Promise<void> {
        let res;
        try {
          res = await raw.DELETE("/api/v1/smoke/notes/{noteId}", {
            params: { path: { noteId } },
          });
        } catch (err) {
          throw toNetworkApiError(err);
        }
        if (!res.response.ok || res.error !== undefined) {
          throw parseApiError(res.response.status, res.error);
        }
      },
    },
  };
}
