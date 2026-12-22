import type { EffectiveCollectionItemDTO, PutCollectionItemOverlayInput } from "../api/client.js";
import { isSupportedLocale } from "../i18n/index.js";
import { validateOverlayToken } from "../overlays/index.js";

const FORBIDDEN_TRANSLATION_KEYS = new Set(["__proto__", "constructor", "prototype"]);

export type DeckSynonymErrorReason =
  "invalid_locale" | "empty" | "invalid" | "too_long" | "too_many";

/** Typed error thrown when a deck synonym cannot be added to an overlay payload. */
export class DeckSynonymError extends Error {
  readonly reason: DeckSynonymErrorReason;

  constructor(reason: DeckSynonymErrorReason, message: string) {
    super(message);
    this.name = "DeckSynonymError";
    this.reason = reason;
  }
}

/**
 * Clones `effective.deckOverlay` into a full `PUT .../overlay` payload preserving `note`,
 * `readingSelectionMode`, `readingRules`, `customReadings`, and every existing locale entry,
 * then appends `rawSynonym` to `translations[activeLocale].synonyms` with case-insensitive dedupe
 * and the backend's 20-synonym cap.
 *
 * Duplicate synonyms are treated idempotently (existing list preserved without error).
 * Invalid locales, empty strings, unsafe text, overlong strings, and over-cap additions throw
 * {@link DeckSynonymError}.
 */
export function buildDeckOverlayWithAddedSynonym(
  effective: EffectiveCollectionItemDTO,
  activeLocale: string,
  rawSynonym: string,
): PutCollectionItemOverlayInput {
  const locale = activeLocale.trim().toLowerCase();
  if (!isSupportedLocale(locale)) {
    throw new DeckSynonymError("invalid_locale", "Active locale is not supported.");
  }
  if (
    Array.isArray(effective.enabledLocales) &&
    effective.enabledLocales.length > 0 &&
    !effective.enabledLocales.some((code) => code.trim().toLowerCase() === locale)
  ) {
    throw new DeckSynonymError("invalid_locale", "Active locale is not enabled for this deck.");
  }

  const { deckOverlay } = effective;
  const translations: NonNullable<PutCollectionItemOverlayInput["translations"]> =
    Object.create(null);
  for (const [key, value] of Object.entries(deckOverlay.translations ?? {})) {
    if (FORBIDDEN_TRANSLATION_KEYS.has(key) || !value || typeof value !== "object") {
      continue;
    }
    translations[key] = {
      meaningSelectionMode: value.meaningSelectionMode,
      meaningRules: [...value.meaningRules],
      synonyms: [...value.synonyms],
      meaningMnemonic: value.meaningMnemonic,
      readingMnemonic: value.readingMnemonic,
    };
  }

  const existingLocale = Object.hasOwn(translations, locale) ? translations[locale] : undefined;
  const resolvedLocale = existingLocale ?? {
    meaningSelectionMode: "all_except_hidden" as const,
    meaningRules: [],
    synonyms: [],
    meaningMnemonic: "",
    readingMnemonic: "",
  };
  const existingSynonyms = resolvedLocale.synonyms ?? [];

  const validation = validateOverlayToken(rawSynonym, existingSynonyms, "synonym");
  if (!validation.ok) {
    if (validation.reason === "duplicate") {
      translations[locale] = { ...resolvedLocale, synonyms: [...existingSynonyms] };
      return {
        note: deckOverlay.note,
        readingSelectionMode: deckOverlay.readingSelectionMode,
        readingRules: deckOverlay.readingRules.map((r) => ({ ...r })),
        customReadings: deckOverlay.customReadings.map((cr) => ({ ...cr })),
        translations,
      };
    }
    const messages: Record<Exclude<typeof validation.reason, "duplicate">, string> = {
      empty: "Synonym must not be empty.",
      invalid: "Synonym contains unsupported characters.",
      too_long: "Synonym exceeds maximum length.",
      too_many: "Maximum of 20 synonyms reached.",
    };
    throw new DeckSynonymError(validation.reason, messages[validation.reason]);
  }

  translations[locale] = {
    ...resolvedLocale,
    synonyms: [...existingSynonyms, validation.display],
  };

  return {
    note: deckOverlay.note,
    readingSelectionMode: deckOverlay.readingSelectionMode,
    readingRules: deckOverlay.readingRules.map((r) => ({ ...r })),
    customReadings: deckOverlay.customReadings.map((cr) => ({ ...cr })),
    translations,
  };
}
