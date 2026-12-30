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
      "guides",
      "lexicon",
      "overlays",
      "srs",
      "study",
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

    expect(i18nEn.t("srs:picker.start_lesson", { count: 1 })).toBe("Start lesson (1 facet)");
    expect(i18nEn.t("srs:picker.start_lesson", { count: 8 })).toBe("Start lesson (8 facets)");
    expect(i18nDe.t("srs:picker.start_lesson", { count: 1 })).toBe("Lektion starten (1 Karte)");
    expect(i18nDe.t("srs:picker.start_lesson", { count: 8 })).toBe("Lektion starten (8 Karten)");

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

    const importLimitErr = resolveApiErrorTranslation(
      new ApiError({
        status: 422,
        code: "collection.import.limit_exceeded",
        message: "limit",
      }),
      "collections",
    );
    expect(i18nEn.t(importLimitErr.keys, importLimitErr.params)).toBe(
      "Imported deck exceeds maximum deck or entry limits.",
    );
    expect(i18nDe.t(importLimitErr.keys, importLimitErr.params)).toBe(
      "Der importierte Stapel überschreitet die maximale Anzahl an Stapeln oder Einträgen.",
    );

    const importUnresolvedIssue = resolveValidationIssueTranslation(
      {
        field: "payload.deck.items[0].entry",
        code: "collection.import.entry_unresolved",
        params: { kind: "kanji", key: "龍", reason: "not_found" },
      },
      "collections",
    );
    expect(i18nEn.t(importUnresolvedIssue.keys, importUnresolvedIssue.params)).toBe(
      'Entry "龍" could not be resolved in the local lexicon.',
    );
    expect(i18nDe.t(importUnresolvedIssue.keys, importUnresolvedIssue.params)).toBe(
      "Eintrag „龍“ konnte im lokalen Lexikon nicht aufgelöst werden.",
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

    expect(i18nEn.t("study:actions.practice_deck")).toBe("Practice deck");
    expect(i18nDe.t("study:actions.practice_deck")).toBe("Stapel üben");
    expect(i18nDe.t("study:actions.back_to_deck")).toBe("Zurück zum Stapel");
    expect(i18nDe.t("study:actions.show_deck_mnemonic")).toBe("Stapel anzeigen");
    expect(i18nDe.t("study:launcher.title")).toBe("Stapel üben");
    expect(i18nDe.t("study:launcher.orders.deck_interleaved")).toBe("Stapel-Reihenfolge");
    expect(i18nDe.t("study:launcher.include_subcollections")).toBe("Unterstapel einbeziehen");
    expect(i18nDe.t("study:cards.deck_note")).toBe("Stapelnotiz");
    expect(i18nDe.t("study:cards.deck_synonyms")).toBe("Stapel-Synonyme");
    expect(i18nDe.t("study:cards.mnemonic_source_deck")).toBe("Stapel");
    expect(i18nEn.t("study:actions.resume_practice")).toBe("Resume practice");
    expect(i18nDe.t("study:actions.resume_practice")).toBe("Übung fortsetzen");
    expect(i18nEn.t("study:actions.practice_again")).toBe("Practice again");
    expect(i18nDe.t("study:actions.practice_again")).toBe("Erneut üben");
    expect(i18nEn.t("study:actions.start_practice")).toBe("Start practice");
    expect(i18nDe.t("study:actions.start_practice")).toBe("Übung starten");
    expect(i18nEn.t("study:actions.end_practice")).toBe("End practice");
    expect(i18nDe.t("study:actions.end_practice")).toBe("Übung beenden");

    expect(i18nEn.t("study:counts.cards", { count: 1 })).toBe("1 card");
    expect(i18nEn.t("study:counts.cards", { count: 12 })).toBe("12 cards");
    expect(i18nDe.t("study:counts.cards", { count: 1 })).toBe("1 Karte");
    expect(i18nDe.t("study:counts.cards", { count: 12 })).toBe("12 Karten");
    expect(i18nEn.t("study:counts.entries", { count: 1 })).toBe("1 entry");
    expect(i18nDe.t("study:counts.entries", { count: 3 })).toBe("3 Einträge");
    expect(i18nEn.t("study:counts.attempts", { count: 1 })).toBe("1 attempt");
    expect(i18nDe.t("study:counts.attempts", { count: 4 })).toBe("4 Versuche");

    const studyCodes = [
      "study.session_not_found",
      "study.card_not_found",
      "study.session_not_active",
      "study.card_not_current",
      "study.card_already_resolved",
      "study.session_incompatible",
    ] as const;
    for (const code of studyCodes) {
      const lookup = resolveApiErrorTranslation(
        new ApiError({ status: 409, code, message: code }),
        "study",
      );
      expect(i18nEn.t(lookup.keys, lookup.params)).toBe(i18nEn.t(`study:err.${code}`));
      expect(i18nDe.t(lookup.keys, lookup.params)).toBe(i18nDe.t(`study:err.${code}`));
    }

    const emptyCardsIssue = resolveValidationIssueTranslation(
      { field: "source", code: "study.session.empty_cards" },
      "study",
    );
    expect(i18nEn.t(emptyCardsIssue.keys, emptyCardsIssue.params)).toBe(
      "No eligible practice cards could be generated from this source.",
    );
    expect(i18nDe.t(emptyCardsIssue.keys, emptyCardsIssue.params)).toBe(
      "Aus dieser Quelle konnten keine passenden Übungskarten erzeugt werden.",
    );

    const unsupportedSourceIssue = resolveValidationIssueTranslation(
      { field: "source.kind", code: "study.source.unsupported" },
      "study",
    );
    expect(i18nEn.t(unsupportedSourceIssue.keys, unsupportedSourceIssue.params)).toBe(
      "Selected practice source is not supported.",
    );
    expect(i18nDe.t(unsupportedSourceIssue.keys, unsupportedSourceIssue.params)).toBe(
      "Die gewählte Übungsquelle wird nicht unterstützt.",
    );

    const tooLargeIssue = resolveValidationIssueTranslation(
      {
        field: "source",
        code: "study.session.too_large",
        params: { cardCount: 612, maxCards: 500 },
      },
      "study",
    );
    expect(i18nEn.t(tooLargeIssue.keys, tooLargeIssue.params)).toBe(
      "This source exceeds the maximum session size of 500 cards (612 generated).",
    );
    expect(i18nDe.t(tooLargeIssue.keys, tooLargeIssue.params)).toBe(
      "Diese Quelle überschreitet das Limit von 500 Karten pro Sitzung (612 erzeugt).",
    );
  });
});
