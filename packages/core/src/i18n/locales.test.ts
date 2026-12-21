import { describe, expect, it } from "vitest";
import { ApiError } from "../api/client.js";
import {
  createI18nInstance,
  DEFAULT_LOCALE,
  resolveApiErrorTranslation,
  resolveValidationIssueTranslation,
  resources,
  SUPPORTED_LOCALES,
} from "./index.js";

function flattenStrings(obj: Record<string, unknown>, prefix = ""): Record<string, string> {
  const out: Record<string, string> = {};
  for (const [key, value] of Object.entries(obj)) {
    const fullKey = prefix ? `${prefix}.${key}` : key;
    if (typeof value === "string") {
      out[fullKey] = value;
    } else if (value && typeof value === "object" && !Array.isArray(value)) {
      Object.assign(out, flattenStrings(value as Record<string, unknown>, fullKey));
    } else {
      throw new Error(`Unsupported value at ${fullKey}: expected string or plain object`);
    }
  }
  return out;
}

function extractPlaceholders(text: string): string[] {
  const matches = text.match(/\{\{[^}]+\}\}/g) ?? [];
  return [...new Set(matches)].sort();
}

function extractTags(text: string): string[] {
  const matches = text.match(/<\/?[a-zA-Z0-9_]+\/?>/g) ?? [];
  return [...matches].sort();
}

describe("i18n catalog parity", () => {
  const baseLocale = resources[DEFAULT_LOCALE];
  const namespaces = Object.keys(baseLocale) as (keyof typeof baseLocale)[];

  it("enforces 100% key, plural, placeholder, and rich-tag parity across locales", () => {
    expect(namespaces.slice().sort()).toEqual([
      "auth",
      "bookmarks",
      "collections",
      "common",
      "lexicon",
      "overlays",
    ]);

    for (const { code } of SUPPORTED_LOCALES) {
      if (code === DEFAULT_LOCALE) {
        continue;
      }
      const targetLocale = resources[code];
      expect(Object.keys(targetLocale).sort()).toEqual(namespaces.slice().sort());

      for (const ns of namespaces) {
        const baseFlat = flattenStrings(baseLocale[ns] as Record<string, unknown>);
        const targetFlat = flattenStrings(targetLocale[ns] as Record<string, unknown>);

        expect(Object.keys(targetFlat).sort(), `${code}/${ns} keys`).toEqual(
          Object.keys(baseFlat).sort(),
        );

        for (const [key, baseValue] of Object.entries(baseFlat)) {
          const targetValue = targetFlat[key];
          expect(targetValue, `${code}/${ns}:${key} missing`).toBeTypeOf("string");
          expect(targetValue?.trim().length, `${code}/${ns}:${key} empty`).toBeGreaterThan(0);

          expect(
            extractPlaceholders(targetValue ?? ""),
            `${code}/${ns}:${key} placeholders`,
          ).toEqual(extractPlaceholders(baseValue));

          expect(extractTags(targetValue ?? ""), `${code}/${ns}:${key} rich tags`).toEqual(
            extractTags(baseValue),
          );
        }

        // Enforce _one / _other plural pairing inside every catalog.
        for (const key of Object.keys(targetFlat)) {
          if (key.endsWith("_one")) {
            const pair = `${key.slice(0, -4)}_other`;
            expect(targetFlat[pair], `${code}/${ns} missing plural pair ${pair}`).toBeDefined();
          }
          if (key.endsWith("_other")) {
            const pair = `${key.slice(0, -6)}_one`;
            expect(targetFlat[pair], `${code}/${ns} missing plural pair ${pair}`).toBeDefined();
          }
        }
      }
    }
  });

  it("initializes i18next in en and de with lexicon plurals and error lookups", async () => {
    const i18nEn = await createI18nInstance({ lng: "en" });
    expect(i18nEn.t("lexicon:counts.radicals", { count: 1 })).toBe("1 radical");
    expect(i18nEn.t("lexicon:counts.radicals", { count: 4 })).toBe("4 radicals");
    expect(i18nEn.t("lexicon:counts.strokes", { count: 1 })).toBe("1 stroke");
    expect(i18nEn.t("lexicon:counts.strokes", { count: 9 })).toBe("9 strokes");
    expect(i18nEn.t("lexicon:pagination.showing", { shown: 24, total: 2136 })).toBe(
      "Showing 24 of 2136",
    );

    const i18nDe = await createI18nInstance({ lng: "de" });
    expect(i18nDe.t("lexicon:counts.radicals", { count: 1 })).toBe("1 Radikal");
    expect(i18nDe.t("lexicon:counts.radicals", { count: 4 })).toBe("4 Radikale");
    expect(i18nDe.t("lexicon:counts.strokes", { count: 1 })).toBe("1 Strich");
    expect(i18nDe.t("lexicon:counts.strokes", { count: 9 })).toBe("9 Striche");
    expect(i18nDe.t("common:attributions.count", { count: 1 })).toBe("1 Quelle");
    expect(i18nDe.t("common:attributions.count", { count: 3 })).toBe("3 Quellen");

    const notFoundErr = new ApiError({
      status: 404,
      code: "kanji.not_found",
      message: "not found",
    });
    const notFoundLookup = resolveApiErrorTranslation(notFoundErr, "lexicon");
    expect(i18nDe.t(notFoundLookup.keys, notFoundLookup.params)).toBe("Kanji nicht gefunden.");

    const csrfErr = new ApiError({
      status: 403,
      code: "csrf.blocked",
      message: "blocked",
    });
    const csrfLookup = resolveApiErrorTranslation(csrfErr, "lexicon");
    expect(i18nDe.t(csrfLookup.keys, csrfLookup.params)).toBe(
      "Anfrage durch Cross-Origin-Schutz blockiert.",
    );

    const issueLookup = resolveValidationIssueTranslation(
      { field: "minStrokes", code: "kanji.stroke_range.invalid" },
      "lexicon",
    );
    expect(i18nDe.t(issueLookup.keys, issueLookup.params)).toBe(
      "Die minimale Strichzahl darf die maximale Strichzahl nicht überschreiten.",
    );

    expect(i18nEn.t("bookmarks:bookmarks_page.total", { count: 1 })).toBe("1 entry");
    expect(i18nDe.t("bookmarks:bookmarks_page.total", { count: 3 })).toBe("3 Einträge");
    expect(i18nEn.t("overlays:readings.show_hidden", { count: 2 })).toBe("Show 2 hidden");
    expect(i18nDe.t("overlays:readings.show_hidden", { count: 2 })).toBe(
      "2 ausgeblendete anzeigen",
    );
    expect(i18nEn.t("collections:counts.decks", { count: 1 })).toBe("1 deck");
    expect(i18nDe.t("collections:counts.decks", { count: 3 })).toBe("3 Stapel");

    const overlayErr = resolveApiErrorTranslation(
      new ApiError({ status: 422, code: "overlay.reading_rules.kanji_only", message: "kanji" }),
      "overlays",
    );
    expect(i18nEn.t(overlayErr.keys, overlayErr.params)).toBe(
      "Reading rules are only available for kanji and vocabulary entries.",
    );

    const collectionErr = resolveApiErrorTranslation(
      new ApiError({
        status: 422,
        code: "collection.items.limit_reached",
        message: "limit",
      }),
      "collections",
    );
    expect(i18nDe.t(collectionErr.keys, collectionErr.params)).toBe(
      "Dieser Stapel hat die maximale Anzahl an Einträgen erreicht.",
    );

    const ttlMaxIssue = resolveValidationIssueTranslation(
      {
        field: "resetLinkTtlSeconds",
        code: "admin.reset_link.invalid_ttl",
        params: { maxSeconds: 86400 },
      },
      "auth",
    );
    expect(i18nEn.t(ttlMaxIssue.keys, ttlMaxIssue.params)).toBe(
      "Reset link lifetime must be between 1s and 1d.",
    );
    expect(i18nDe.t(ttlMaxIssue.keys, ttlMaxIssue.params)).toBe(
      "Die Gültigkeitsdauer muss zwischen 1s und 1d liegen.",
    );

    const ttlFallbackIssue = resolveValidationIssueTranslation(
      { field: "resetLinkTtlSeconds", code: "admin.reset_link.invalid_ttl" },
      "auth",
    );
    expect(i18nEn.t(ttlFallbackIssue.keys, ttlFallbackIssue.params)).toBe(
      "Reset link lifetime must be a positive duration.",
    );
    expect(i18nDe.t(ttlFallbackIssue.keys, ttlFallbackIssue.params)).toBe(
      "Die Gültigkeitsdauer muss positiv sein.",
    );

    expect(i18nEn.t("auth:admin_users.ttl_default_value", { duration: "30m" })).toBe(
      "30m (default)",
    );
    expect(i18nDe.t("auth:admin_users.ttl_default_value", { duration: "30m" })).toBe(
      "30m (Standard)",
    );
    expect(i18nEn.t("lexicon:kanji_detail.unicode_colophon", { codepoint: "U+6D77" })).toBe(
      "Unicode U+6D77",
    );
    expect(i18nDe.t("lexicon:radical_detail.slug_colophon", { slug: "water-left" })).toBe(
      "Kürzel water-left",
    );
  });
});
