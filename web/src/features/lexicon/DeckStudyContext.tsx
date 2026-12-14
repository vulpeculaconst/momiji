import "./DeckStudyContext.css";
import type {
  CollectionDetailDTO,
  EffectiveCollectionItemDTO,
  EffectiveReadingDTO,
  KanjiReading,
} from "@momiji/core/api";
import { collectionKeys } from "@momiji/core/collections";
import type { LocaleCode } from "@momiji/core/i18n";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { apiClient } from "../../lib/api";
import { Icon } from "../../ui";
import type { EntryOverlayDeckReference, EntryOverlayLockedCategory } from "../overlays";

const VALID_LOCKED_CATEGORIES: ReadonlySet<string> = new Set(["readings", "meanings", "mnemonics"]);

export function toLockedCategories(
  raw: readonly string[] | undefined,
): EntryOverlayLockedCategory[] {
  if (!raw) {
    return [];
  }
  return raw.filter((cat): cat is EntryOverlayLockedCategory => VALID_LOCKED_CATEGORIES.has(cat));
}

export function useDeckStudyContext(
  deckId: string | undefined,
  entryId: string | undefined,
  enabled: boolean,
  locale: LocaleCode,
) {
  const active = Boolean(enabled && deckId && entryId);

  const deckQuery = useQuery<CollectionDetailDTO>({
    queryKey: collectionKeys.detail(deckId ?? "", locale),
    enabled: Boolean(enabled && deckId),
    queryFn: ({ signal }) => apiClient.collections.get(deckId ?? "", { locale }, { signal }),
  });

  const effectiveQuery = useQuery<EffectiveCollectionItemDTO>({
    queryKey: collectionKeys.effectiveItem(deckId ?? "", entryId ?? "", locale),
    enabled: active,
    queryFn: ({ signal }) =>
      apiClient.collections.getEffectiveItem(deckId ?? "", entryId ?? "", { locale }, { signal }),
  });

  return { deckQuery, effectiveQuery };
}

export function buildDeckReferenceFromEffective(
  effective: EffectiveCollectionItemDTO | undefined,
  deckTitle: string | undefined,
): EntryOverlayDeckReference | undefined {
  if (!effective) {
    return undefined;
  }
  return {
    deckTitle: deckTitle?.trim() || undefined,
    lockedCategories: toLockedCategories(effective.lockedCategories),
    lockedByDeckTitle: effective.lockedByDeckTitle || undefined,
    meaningMnemonic: effective.courseMeaningMnemonic,
    readingMnemonic: effective.courseReadingMnemonic,
    note: effective.deckNote,
    effectiveReadings: effective.readings.map((r) => ({
      type: r.readingType,
      reading: r.reading,
      okurigana: r.okurigana,
      isPrimary: r.isPrimary,
      sortOrder: r.sortOrder,
    })),
    effectiveMeanings: effective.meanings.map((m) => m.meaning),
  };
}

export function effectiveReadingsToKanjiReadings(
  readings: readonly EffectiveReadingDTO[],
): KanjiReading[] {
  return readings.map((r) => ({
    type: r.readingType,
    reading: r.reading,
    okurigana: r.okurigana,
    isPrimary: r.isPrimary,
    isJoyo: r.isJoyo,
    sortOrder: r.sortOrder,
  }));
}

export function DeckContextBanner({
  deckId,
  deckTitle,
  allowOverlays,
}: {
  deckId: string;
  deckTitle: string;
  allowOverlays: boolean;
}) {
  const { t } = useTranslation(["collections"]);

  return (
    <aside
      className="deck-context-banner"
      aria-label={t("collections:study_context.banner_label", { title: deckTitle })}
    >
      <div className="deck-context-banner-copy">
        <Icon name="book-wahon" className="icon-sm deck-context-banner-icon" />
        <span>{t("collections:study_context.banner_label", { title: deckTitle })}</span>
        {!allowOverlays && (
          <span className="badge">
            <Icon name="lock" className="icon-sm" />
            <span>
              {t("collections:study_context.personal_disabled_notice", { title: deckTitle })}
            </span>
          </span>
        )}
      </div>

      <Link className="btn btn-secondary" to={`/decks/${encodeURIComponent(deckId)}`}>
        <Icon name="arrow-left" className="icon-sm" />
        <span>{t("collections:study_context.back_to_deck", { title: deckTitle })}</span>
      </Link>
    </aside>
  );
}

export function MnemonicWithPeek({
  label,
  text,
  source,
  deckMnemonic,
  baseMnemonic,
}: {
  label: string;
  text: string;
  source?: "base" | "collection" | "user";
  deckMnemonic?: string;
  baseMnemonic?: string;
}) {
  const { t } = useTranslation(["collections"]);
  const [showDeck, setShowDeck] = useState(false);
  const [showBase, setShowBase] = useState(false);

  const trimmedDeck = deckMnemonic?.trim() ?? "";
  const trimmedBase = baseMnemonic?.trim() ?? "";
  const canPeekDeck = source === "user" && trimmedDeck.length > 0 && trimmedDeck !== text.trim();
  const canPeekBase =
    (source === "user" || source === "collection") &&
    trimmedBase.length > 0 &&
    trimmedBase !== text.trim();

  return (
    <div className="kanji-note-entry">
      <dt className="deck-mnemonic-head">
        <span>{label}</span>
        {source && <span className="badge">{t(`collections:study_context.source_${source}`)}</span>}
      </dt>
      <dd className="prose">
        {text}
        {(canPeekDeck || canPeekBase) && (
          <div className="deck-mnemonic-peeks">
            {canPeekDeck && (
              <button
                type="button"
                className="btn btn-ghost deck-mnemonic-peek-btn"
                aria-expanded={showDeck}
                onClick={() => setShowDeck((prev) => !prev)}
              >
                <Icon name={showDeck ? "eye-off" : "eye"} className="icon-sm" />
                <span>{t("collections:study_context.show_deck_mnemonic")}</span>
              </button>
            )}
            {canPeekBase && (
              <button
                type="button"
                className="btn btn-ghost deck-mnemonic-peek-btn"
                aria-expanded={showBase}
                onClick={() => setShowBase((prev) => !prev)}
              >
                <Icon name={showBase ? "eye-off" : "eye"} className="icon-sm" />
                <span>{t("collections:study_context.show_base_mnemonic")}</span>
              </button>
            )}
          </div>
        )}
        {showDeck && canPeekDeck && (
          <div className="deck-mnemonic-peek-box">
            <span className="deck-mnemonic-peek-label">
              {t("collections:study_context.source_collection")}
            </span>
            <p className="prose">{trimmedDeck}</p>
          </div>
        )}
        {showBase && canPeekBase && (
          <div className="deck-mnemonic-peek-box">
            <span className="deck-mnemonic-peek-label">
              {t("collections:study_context.source_base")}
            </span>
            <p className="prose">{trimmedBase}</p>
          </div>
        )}
      </dd>
    </div>
  );
}
