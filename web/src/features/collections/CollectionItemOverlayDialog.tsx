import type { CollectionItemDTO, KanjiMeaning } from "@momiji/core/api";
import { collectionKeys, getEntryLexiconPath } from "@momiji/core/collections";
import {
  DEFAULT_LOCALE,
  formatLocaleDisplayName,
  isSupportedLocale,
  type LocaleCode,
} from "@momiji/core/i18n";
import {
  applyEntryValueToDeckLocale,
  createEmptyDeckOverlayValue,
  type DeckOverlayValue,
  deckEditorValueToPutCollectionOverlay,
  deckLocaleOverlayToEntryValue,
  deckOverlayDtoToEditorValue,
  type EntryOverlayValue,
  getSuggestedPersonalSynonyms,
  hasDeckLocaleContent,
  type OverlayCanonicalReading,
} from "@momiji/core/overlays";
import { useEntryOverlay } from "@momiji/react";
import { collectionEffectiveItemQueryOptions } from "@momiji/react/collections";
import {
  kanjiDetailQueryOptions,
  radicalDetailQueryOptions,
  vocabDetailQueryOptions,
} from "@momiji/react/lexicon";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useEffect, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { apiClient } from "../../lib/api";
import {
  ApiErrorBanner,
  Button,
  EntitySpecimen,
  EntityStamp,
  Icon,
  ModalDialog,
  SegmentedControl,
  type SegmentedControlOption,
  useToast,
} from "../../ui";
import {
  EntryOverlayEditor,
  type EntryOverlayEditorHandle,
  preventImplicitOverlayFormSubmit,
} from "../overlays";

export function CollectionItemOverlayDialog({
  item,
  collectionId,
  collectionTitle,
  locale,
  onClose,
}: {
  item: CollectionItemDTO | null;
  collectionId: string;
  collectionTitle: string;
  locale: LocaleCode;
  onClose: () => void;
}) {
  const { t } = useTranslation(["collections", "overlays", "common"]);
  const queryClient = useQueryClient();
  const toast = useToast();
  const editorRef = useRef<EntryOverlayEditorHandle | null>(null);

  const entryId = item?.entry.id ?? "";
  const effectiveQuery = useQuery(
    collectionEffectiveItemQueryOptions(apiClient, collectionId, entryId, locale, Boolean(item)),
  );
  const personalOverlayQuery = useEntryOverlay(entryId, Boolean(item));

  const enabledLocales = useMemo<readonly string[]>(() => {
    const raw = effectiveQuery.data?.enabledLocales;
    return raw && raw.length > 0 ? raw : [locale];
  }, [effectiveQuery.data?.enabledLocales, locale]);

  const currentSeedKey = item && effectiveQuery.data ? `${collectionId}:${item.entry.id}` : "";

  const hydratedFromQuery = useMemo<DeckOverlayValue>(
    () =>
      effectiveQuery.data
        ? deckOverlayDtoToEditorValue(effectiveQuery.data.deckOverlay)
        : createEmptyDeckOverlayValue(),
    [effectiveQuery.data],
  );

  const defaultTabLocale = effectiveQuery.data?.activeLocale || enabledLocales[0] || locale;

  const [draftState, setDraftState] = useState<{
    seedKey: string;
    value: DeckOverlayValue;
    activeTab: string;
  } | null>(null);

  const deckDraft =
    draftState && draftState.seedKey === currentSeedKey ? draftState.value : hydratedFromQuery;
  const activeTabLocale =
    draftState && draftState.seedKey === currentSeedKey ? draftState.activeTab : defaultTabLocale;
  const deckDraftRef = useRef<DeckOverlayValue>(deckDraft);

  useEffect(() => {
    deckDraftRef.current = deckDraft;
  }, [deckDraft]);

  const resetSeedKey = currentSeedKey;

  const setActiveTabLocale = (nextLocale: string) => {
    setDraftState({
      seedKey: currentSeedKey,
      value: deckDraftRef.current,
      activeTab: nextLocale,
    });
  };

  // Load canonical meanings for the active tab locale when viewing a different locale than the item summary.
  const tabLocaleCode: LocaleCode = isSupportedLocale(activeTabLocale)
    ? activeTabLocale
    : DEFAULT_LOCALE;
  const needsAlternateLocale =
    Boolean(item) && Boolean(effectiveQuery.data) && activeTabLocale !== defaultTabLocale;
  const needsAlternateKanjiMeanings = needsAlternateLocale && item?.entry.kind === "kanji";
  const needsAlternateRadicalMeanings = needsAlternateLocale && item?.entry.kind === "radical";
  const needsAlternateVocabMeanings = needsAlternateLocale && item?.entry.kind === "vocab";

  const altKanjiQuery = useQuery({
    ...kanjiDetailQueryOptions(apiClient, entryId, tabLocaleCode),
    enabled: needsAlternateKanjiMeanings,
  });
  const altRadicalQuery = useQuery({
    ...radicalDetailQueryOptions(apiClient, entryId, tabLocaleCode),
    enabled: needsAlternateRadicalMeanings,
  });
  const altVocabQuery = useQuery({
    ...vocabDetailQueryOptions(apiClient, entryId, tabLocaleCode),
    enabled: needsAlternateVocabMeanings,
  });

  const altLocalePending =
    (needsAlternateKanjiMeanings && altKanjiQuery.isPending) ||
    (needsAlternateRadicalMeanings && altRadicalQuery.isPending) ||
    (needsAlternateVocabMeanings && altVocabQuery.isPending);
  const altLocaleError =
    (needsAlternateKanjiMeanings && altKanjiQuery.error) ||
    (needsAlternateRadicalMeanings && altRadicalQuery.error) ||
    (needsAlternateVocabMeanings && altVocabQuery.error) ||
    null;

  const saveOverlayMutation = useMutation({
    mutationFn: (nextActiveLocaleValue: EntryOverlayValue) => {
      if (!item) {
        return Promise.reject(new Error("No entry selected"));
      }
      const merged = applyEntryValueToDeckLocale(
        deckDraftRef.current,
        activeTabLocale,
        nextActiveLocaleValue,
      );
      return apiClient.collections.updateItemOverlay(
        collectionId,
        item.entry.id,
        deckEditorValueToPutCollectionOverlay(merged, item.entry.kind, enabledLocales),
      );
    },
    onSuccess: async () => {
      toast.show(t("collections:items.overlay_saved_toast"), "success");
      await queryClient.invalidateQueries({ queryKey: collectionKeys.items(collectionId) });
      await queryClient.invalidateQueries({
        queryKey: collectionKeys.effectiveItems(collectionId),
      });
      onClose();
    },
  });

  const resetSaveMutation = saveOverlayMutation.reset;
  useEffect(() => {
    resetSaveMutation();
    if (!item) {
      setDraftState(null);
    }
  }, [item, resetSaveMutation]);

  const canonicalReadings = useMemo<readonly OverlayCanonicalReading[]>(
    () =>
      (item?.entry.readings ?? []).map((r) => ({
        type: r.type,
        reading: r.reading,
        okurigana: r.okurigana,
        isPrimary: r.isPrimary,
        isJoyo: r.isJoyo,
        sortOrder: r.sortOrder,
      })),
    [item],
  );

  const canonicalMeanings = useMemo<readonly KanjiMeaning[]>(() => {
    if (needsAlternateKanjiMeanings) {
      return altKanjiQuery.data?.meanings ?? [];
    }
    if (needsAlternateRadicalMeanings) {
      if (!altRadicalQuery.data?.name) {
        return [];
      }
      return [
        {
          text: altRadicalQuery.data.name,
          isPrimary: true,
          sortOrder: 0,
          resolvedLocale: altRadicalQuery.data.resolvedLocale,
        },
      ];
    }
    if (needsAlternateVocabMeanings) {
      const seen = new Set<string>();
      const out: KanjiMeaning[] = [];
      for (const [sIdx, sense] of (altVocabQuery.data?.senses ?? []).entries()) {
        for (const gloss of sense.glosses) {
          const text = gloss.text.trim();
          const norm = text.toLowerCase();
          if (!text || seen.has(norm)) {
            continue;
          }
          seen.add(norm);
          out.push({ text, isPrimary: sIdx === 0, sortOrder: out.length });
        }
      }
      return out;
    }
    const source = effectiveQuery.data?.entry.meanings ?? item?.entry.meanings ?? [];
    return source.map((m) => ({
      text: m.text,
      isPrimary: m.isPrimary,
      sortOrder: m.sortOrder,
    }));
  }, [
    altKanjiQuery.data,
    altRadicalQuery.data,
    altVocabQuery.data,
    effectiveQuery.data?.entry.meanings,
    item?.entry.meanings,
    needsAlternateKanjiMeanings,
    needsAlternateRadicalMeanings,
    needsAlternateVocabMeanings,
  ]);

  const activeLocaleValue = useMemo<EntryOverlayValue>(
    () => deckLocaleOverlayToEntryValue(deckDraft, activeTabLocale),
    [activeTabLocale, deckDraft],
  );

  const suggestedSynonyms = useMemo(
    () =>
      getSuggestedPersonalSynonyms(personalOverlayQuery.data?.synonyms, activeLocaleValue.synonyms),
    [activeLocaleValue.synonyms, personalOverlayQuery.data?.synonyms],
  );

  const localeTabOptions = useMemo<readonly SegmentedControlOption<string>[]>(
    () =>
      enabledLocales.map((loc) => {
        const name = formatLocaleDisplayName(loc, locale);
        const filled = hasDeckLocaleContent(deckDraft.translations[loc]);
        return {
          value: loc,
          label: filled ? `${name} •` : name,
        };
      }),
    [deckDraft.translations, enabledLocales, locale],
  );

  const handleEditorChange = (nextVal: EntryOverlayValue) => {
    const merged = applyEntryValueToDeckLocale(deckDraftRef.current, activeTabLocale, nextVal);
    deckDraftRef.current = merged;
    setDraftState({
      seedKey: currentSeedKey,
      value: merged,
      activeTab: activeTabLocale,
    });
  };

  const dialogTitle = item?.entry.displayName ?? "";

  return (
    <ModalDialog
      open={Boolean(item)}
      onClose={onClose}
      busy={saveOverlayMutation.isPending}
      size="lg"
      mobilePresentation="sheet"
      title={dialogTitle}
    >
      <form
        onKeyDown={preventImplicitOverlayFormSubmit}
        onSubmit={(event: FormEvent<HTMLFormElement>) => {
          event.preventDefault();
          editorRef.current?.submit();
        }}
      >
        <ModalDialog.Body>
          {item && (
            <div className="collection-overlay-identity">
              <EntitySpecimen
                kind={item.entry.kind}
                character={
                  item.entry.kind === "vocab"
                    ? (item.entry.vocab?.displayForm ?? item.entry.character)
                    : item.entry.character
                }
                size="sm"
                compact
              />
              <EntityStamp kind={item.entry.kind} size="sm" />
              <div className="collection-overlay-scope-copy">
                <span>{t("collections:items.deck_scope_compact", { title: collectionTitle })}</span>
                {item.entry.kind === "radical" && !item.entry.character?.trim() && (
                  <span className="collection-radical-slug">
                    {" · "}
                    {item.entry.slug ?? item.entry.id}
                  </span>
                )}
              </div>
              <a
                className="btn btn-ghost collection-overlay-lexicon-link"
                href={getEntryLexiconPath(item.entry, collectionId)}
                target="_blank"
                rel="noopener noreferrer"
              >
                <span>{t("collections:actions.open_in_lexicon")}</span>
                <Icon name="external-link" className="icon-sm" />
                <span className="visually-hidden"> {t("common:opens_in_new_tab")}</span>
              </a>
            </div>
          )}

          {enabledLocales.length > 1 && !effectiveQuery.isPending && !effectiveQuery.isError && (
            <div className="collection-overlay-locale-bar">
              <SegmentedControl
                mode="radio"
                size="sm"
                ariaLabel={t("overlays:editor.locale_tabs_label")}
                value={activeTabLocale}
                options={localeTabOptions}
                disabled={saveOverlayMutation.isPending}
                onChange={setActiveTabLocale}
              />
            </div>
          )}

          {effectiveQuery.isPending || altLocalePending ? (
            <p className="loading-indicator" role="status">
              {t("collections:hub.loading")}
            </p>
          ) : effectiveQuery.isError ? (
            <ApiErrorBanner error={effectiveQuery.error} namespace="collections" />
          ) : altLocaleError ? (
            <ApiErrorBanner error={altLocaleError} namespace="collections" />
          ) : (
            item && (
              <EntryOverlayEditor
                ref={editorRef}
                hideFooter
                mode="collection"
                entryKind={item.entry.kind}
                canonicalReadings={canonicalReadings}
                canonicalMeanings={canonicalMeanings}
                locale={activeTabLocale}
                value={activeLocaleValue}
                suggestedSynonyms={suggestedSynonyms}
                resetKey={`${resetSeedKey}:${activeTabLocale}`}
                isSaving={saveOverlayMutation.isPending}
                error={saveOverlayMutation.error}
                onChange={handleEditorChange}
                onCancel={onClose}
                onSave={(nextVal) =>
                  saveOverlayMutation.mutateAsync(nextVal).then(
                    () => undefined,
                    () => undefined,
                  )
                }
              />
            )
          )}
        </ModalDialog.Body>

        <ModalDialog.Footer>
          <Button
            variant="ghost"
            className="entry-overlay-reset-btn"
            disabled={
              saveOverlayMutation.isPending ||
              effectiveQuery.isPending ||
              effectiveQuery.isError ||
              !item
            }
            onClick={() => editorRef.current?.resetToDefaults()}
          >
            {t("overlays:editor.reset_to_defaults")}
          </Button>
          <Button variant="ghost" disabled={saveOverlayMutation.isPending} onClick={onClose}>
            {t("overlays:editor.cancel")}
          </Button>
          <Button
            type="submit"
            variant="primary"
            disabled={
              saveOverlayMutation.isPending ||
              effectiveQuery.isPending ||
              effectiveQuery.isError ||
              !item
            }
            aria-busy={saveOverlayMutation.isPending || undefined}
          >
            {t("overlays:editor.save")}
          </Button>
        </ModalDialog.Footer>
      </form>
    </ModalDialog>
  );
}
