import type { components } from "../api/schema.js";
import { isEmptyRichDoc, plainTextToRichDoc } from "./plaintext.js";
import type { RichDoc } from "./types.js";

export type ApiRichDoc = components["schemas"]["RichDoc"];

/**
 * Adapts a generated OpenAPI RichDoc (or legacy string) into a readonly
 * `@momiji/core/richtext` `RichDoc | null`.
 */
export function fromApiRichDoc(
  doc: ApiRichDoc | RichDoc | string | null | undefined,
): RichDoc | null {
  if (doc == null) {
    return null;
  }
  if (typeof doc === "string") {
    return plainTextToRichDoc(doc);
  }
  if (doc.type !== "doc" || !Array.isArray(doc.content)) {
    return null;
  }
  return doc as unknown as RichDoc;
}

/**
 * Adapts a `@momiji/core/richtext` `RichDoc | null` to the mutable OpenAPI
 * write schema, mapping empty/null docs to `null` so writes clear cleanly.
 */
export function toApiRichDoc(doc: RichDoc | null | undefined): ApiRichDoc | null {
  if (!doc || isEmptyRichDoc(doc)) {
    return null;
  }
  return doc as unknown as ApiRichDoc;
}
