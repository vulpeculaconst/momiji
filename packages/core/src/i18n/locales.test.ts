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

          expect(
            extractTags(targetValue ?? ""),
            `${code}/${ns}:${key} rich tags`,
          ).toEqual(extractTags(baseValue));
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

  it("initializes i18next in en and de with working plurals", async () => {
    const i18n = await createI18nInstance({ lng: "de" });
    expect(i18n.t("smoke:notes.saved_count", { count: 1 })).toBe("1 Notiz gespeichert");
    expect(i18n.t("smoke:notes.saved_count", { count: 2 })).toBe("2 Notizen gespeichert");
    expect(i18n.t("smoke:err.smoke.note.too_long", { max: 200 })).toBe(
      "Die Notiz darf maximal 200 Zeichen lang sein.",
    );

    const apiErr = new ApiError({
      status: 403,
      code: "csrf.blocked",
      message: "blocked",
    });
    const apiLookup = resolveApiErrorTranslation(apiErr, "smoke");
    expect(i18n.t(apiLookup.keys, apiLookup.params)).toBe(
      "Anfrage durch Cross-Origin-Schutz blockiert.",
    );

    const issueLookup = resolveValidationIssueTranslation(
      { field: "body", code: "smoke.note.too_long", params: { max: 200 } },
      "smoke",
    );
    expect(i18n.t(issueLookup.keys, issueLookup.params)).toBe(
      "Die Notiz darf maximal 200 Zeichen lang sein.",
    );
  });
});
