import type { CollectionItemDTO, VocabSuggestionDTO } from "@momiji/core/api";
import {
  sortVocabSuggestionsForCuration,
  VOCAB_PICKER_PAGE_SIZE,
  type VocabPickerScope,
} from "@momiji/core/collections";
import type { LocaleCode } from "@momiji/core/i18n";
import { isImeComposingEvent } from "@momiji/core/shortcuts";
import { vocabSuggestionsInfiniteOptions } from "@momiji/react/collections";
import { useInfiniteQuery } from "@tanstack/react-query";
import { useId, useMemo } from "react";
import { useTranslation } from "react-i18next";
import { apiClient } from "../../lib/api";
import {
  AlertBanner,
  ApiErrorBanner,
  Button,
  Divider,
  EntitySpecimen,
  FormField,
  IconButton,
  ListPagination,
  ModalDialog,
  SegmentedControl,
  type SegmentedControlOption,
} from "../../ui";
import { SmartVocabSuggestionRow } from "./SmartVocabSuggestionRow";

export interface SmartVocabPickerStateBag {
  activeKanjiId: string | null;
  reading: string;
  scope: VocabPickerScope;
  includeUsuallyKana: boolean;
  query: string | undefined;
  inputValue: string;
  warningVocabId: string | null;
  setReading: (reading: string) => void;
  setScope: (scope: VocabPickerScope) => void;
  setIncludeUsuallyKana: (value: boolean) => void;
  setWarningVocabId: (id: string | null) => void;
  handleSearchChange: (raw: string) => void;
  handleCompositionStart: () => void;
  handleCompositionEnd: (raw: string) => void;
  clearSearch: () => void;
  widenScopeToAll: () => void;
  closePicker: () => void;
}

export interface SmartVocabPickerProps {
  collectionId: string;
  locale: LocaleCode;
  kanjiItem: CollectionItemDTO;
  attachedCount: number;
  kanjiCharById: ReadonlyMap<string, string>;
  picker: SmartVocabPickerStateBag;
  isAdding?: boolean;
  onAddSuggestion: (suggestion: VocabSuggestionDTO) => void;
  onConfirmAddWithKanji: (suggestion: VocabSuggestionDTO) => void;
  onConfirmAddOnly: (suggestion: VocabSuggestionDTO) => void;
}

function useSmartVocabSuggestionsQuery(
  collectionId: string,
  locale: LocaleCode,
  kanjiItem: CollectionItemDTO,
  picker: SmartVocabPickerStateBag,
) {
  const params = useMemo(
    () => ({
      scope: picker.scope,
      ...(picker.reading !== "all" ? { reading: picker.reading } : {}),
      ...(picker.includeUsuallyKana ? { includeUsuallyKana: true } : {}),
      ...(picker.query ? { q: picker.query } : {}),
      locale,
      limit: VOCAB_PICKER_PAGE_SIZE,
    }),
    [locale, picker.includeUsuallyKana, picker.query, picker.reading, picker.scope],
  );

  return useInfiniteQuery(
    vocabSuggestionsInfiniteOptions(apiClient, collectionId, kanjiItem.entry.id, params, true),
  );
}

function usePickerMetaText(
  kanjiChar: string,
  scope: VocabPickerScope,
  deckKanjiCount: number,
  externalLearnedKanjiCount: number,
  totalCount: number,
) {
  const { t } = useTranslation("collections");
  const scopeDesc =
    scope === "deck"
      ? t("vocab_picker.scope_desc_deck", { count: deckKanjiCount })
      : scope === "learned"
        ? t("vocab_picker.scope_desc_learned", { external: externalLearnedKanjiCount })
        : t("vocab_picker.scope_desc_all", { kanji: kanjiChar });

  const footerText = `${t("vocab_picker.footer_showing", { count: totalCount })} · ${
    scope === "learned"
      ? t("vocab_picker.footer_learned_warning")
      : t("vocab_picker.footer_rapid_hint")
  }`;

  return { scopeDesc, footerText };
}

function SmartVocabPickerBody({
  collectionId,
  locale,
  kanjiItem,
  kanjiCharById,
  picker,
  isAdding = false,
  onAddSuggestion,
  onConfirmAddWithKanji,
  onConfirmAddOnly,
  query,
}: SmartVocabPickerProps & {
  query: ReturnType<typeof useSmartVocabSuggestionsQuery>;
}) {
  const { t } = useTranslation("collections");
  const kanjiChar = kanjiItem.entry.character?.trim() || kanjiItem.entry.displayName;
  const firstPage = query.data?.pages[0];
  const readingFacets = firstPage?.readingFacets ?? [];
  const scopeMeta = firstPage?.scopeMeta;
  const totalCount = firstPage?.total ?? 0;

  const suggestions = useMemo(() => {
    const raw = query.data?.pages.flatMap((page) => page.items) ?? [];
    return sortVocabSuggestionsForCuration(raw);
  }, [query.data]);

  const scopeOptions = useMemo<readonly SegmentedControlOption<VocabPickerScope>[]>(
    () => [
      { value: "deck", label: t("vocab_picker.scope_deck") },
      { value: "learned", label: t("vocab_picker.scope_learned") },
      { value: "all", label: t("vocab_picker.scope_all") },
    ],
    [t],
  );

  const showLearnedFallbackNotice =
    scopeMeta?.requestedScope === "learned" && !scopeMeta.learnedScopeAvailable;

  return (
    <div className="deck-picker-body" data-collection-id={collectionId} data-locale={locale}>
      <div className="deck-picker-controls">
        <fieldset
          className="deck-reading-chip-bar"
          aria-label={t("vocab_picker.reading_filter_label")}
        >
          <button
            type="button"
            className="deck-reading-chip-btn deck-reading-chip-btn--sans"
            aria-pressed={picker.reading === "all"}
            onClick={() => picker.setReading("all")}
          >
            {t("vocab_picker.reading_all")}
          </button>
          {readingFacets.map((facet) => {
            const isIrregular = facet.readingType === "irregular";
            return (
              <button
                key={facet.filterValue}
                type="button"
                className={
                  isIrregular
                    ? "deck-reading-chip-btn deck-reading-chip-btn--sans"
                    : "deck-reading-chip-btn"
                }
                lang={isIrregular ? undefined : "ja"}
                aria-pressed={picker.reading === facet.filterValue}
                onClick={() => picker.setReading(facet.filterValue)}
              >
                {isIrregular ? t("vocab_picker.reading_irregular") : facet.label}
              </button>
            );
          })}
        </fieldset>

        <FormField as="search">
          <FormField.Label className="visually-hidden">
            {t("vocab_picker.search_aria")}
          </FormField.Label>
          <FormField.Input
            type="search"
            startIcon="search"
            placeholder={t("vocab_picker.search_placeholder")}
            autoComplete="off"
            value={picker.inputValue}
            onChange={(event) => picker.handleSearchChange(event.target.value)}
            onClear={picker.clearSearch}
            clearLabel={t("actions.clear")}
            onCompositionStart={picker.handleCompositionStart}
            onCompositionEnd={(event) => picker.handleCompositionEnd(event.currentTarget.value)}
            onKeyDown={(event) => {
              if (event.key === "Enter" && isImeComposingEvent(event.nativeEvent)) {
                event.preventDefault();
              }
            }}
          />
        </FormField>

        <div className="deck-picker-filter-row">
          <SegmentedControl
            size="sm"
            mode="toggle"
            ariaLabel={t("vocab_picker.scope_label")}
            value={picker.scope}
            options={scopeOptions}
            onChange={picker.setScope}
          />
          <label className="check-row">
            <input
              type="checkbox"
              checked={picker.includeUsuallyKana}
              onChange={(event) => picker.setIncludeUsuallyKana(event.target.checked)}
            />
            <span>{t("vocab_picker.include_usually_kana")}</span>
          </label>
        </div>

        {showLearnedFallbackNotice && (
          <AlertBanner tone="info" surface="recessed">
            <p>{t("vocab_picker.learned_unavailable_notice")}</p>
          </AlertBanner>
        )}
      </div>

      <Divider variant="inset" spacing="none" />

      {query.isError && <ApiErrorBanner error={query.error} namespace="collections" />}

      {query.isPending ? (
        <p className="loading-indicator" role="status">
          {t("vocab_picker.loading")}
        </p>
      ) : suggestions.length === 0 ? (
        <div className="deck-picker-empty">
          <p className="deck-picker-empty-title">{t("vocab_picker.empty_title")}</p>
          <p className="deck-picker-empty-body">
            {t("vocab_picker.empty_body", {
              reading:
                picker.reading === "all"
                  ? kanjiChar
                  : picker.reading === "irregular"
                    ? t("vocab_picker.reading_irregular")
                    : picker.reading,
            })}
          </p>
          {picker.scope !== "all" && (
            <Button variant="secondary" size="sm" onClick={picker.widenScopeToAll}>
              {t("vocab_picker.widen_scope_action")}
            </Button>
          )}
        </div>
      ) : (
        <>
          <ul className="deck-picker-results">
            {suggestions.map((suggestion) => (
              <SmartVocabSuggestionRow
                key={suggestion.entryId}
                suggestion={suggestion}
                parentKanjiChar={kanjiChar}
                kanjiCharById={kanjiCharById}
                includeUsuallyKana={picker.includeUsuallyKana}
                showWarning={picker.warningVocabId === suggestion.entryId}
                busy={isAdding}
                onAddClick={onAddSuggestion}
                onConfirmAddWithKanji={onConfirmAddWithKanji}
                onConfirmAddOnly={onConfirmAddOnly}
                onCancelWarning={() => picker.setWarningVocabId(null)}
              />
            ))}
          </ul>

          {query.hasNextPage && (
            <ListPagination
              summary={t("vocab_picker.footer_showing", { count: totalCount })}
              hasMore={query.hasNextPage}
              isLoading={query.isFetchingNextPage}
              onLoadMore={() => void query.fetchNextPage()}
              loadMoreLabel={t("vocab_picker.load_more")}
            />
          )}
        </>
      )}
    </div>
  );
}

/** Sticky docked Smart Vocab Picker rendered alongside the deck list at `>= 74rem`. */
export function SmartVocabPickerDock(props: SmartVocabPickerProps) {
  const { t } = useTranslation("collections");
  const titleId = useId();
  const query = useSmartVocabSuggestionsQuery(
    props.collectionId,
    props.locale,
    props.kanjiItem,
    props.picker,
  );
  const kanjiChar = props.kanjiItem.entry.character?.trim() || props.kanjiItem.entry.displayName;
  const firstPage = query.data?.pages[0];
  const { scopeDesc, footerText } = usePickerMetaText(
    kanjiChar,
    props.picker.scope,
    firstPage?.scopeMeta.deckKanjiCount ?? 0,
    firstPage?.scopeMeta.externalLearnedKanjiCount ?? 0,
    firstPage?.total ?? 0,
  );

  return (
    <aside className="deck-picker-dock" aria-labelledby={titleId}>
      <div className="deck-picker-header">
        <div className="deck-picker-title-row">
          <EntitySpecimen kind="kanji" character={kanjiChar} size="sm" compact />
          <div>
            <h2 className="deck-picker-title" id={titleId}>
              {t("vocab_picker.title", { kanji: kanjiChar })}
            </h2>
            <p className="deck-picker-subtitle">
              {t("vocab_picker.subtitle", { count: props.attachedCount, scope: scopeDesc })}
            </p>
          </div>
        </div>
        <IconButton
          variant="secondary"
          icon="close"
          aria-label={t("vocab_picker.close_aria")}
          onClick={props.picker.closePicker}
        />
      </div>

      <SmartVocabPickerBody {...props} query={query} />

      <div className="deck-picker-footer">
        <span>{footerText}</span>
        <Button variant="secondary" size="sm" onClick={props.picker.closePicker}>
          {t("vocab_picker.done")}
        </Button>
      </div>
    </aside>
  );
}

/** Carved modal Smart Vocab Picker rendered below `74rem` (`mobilePresentation="sheet"`). */
export function SmartVocabPickerModal(props: SmartVocabPickerProps & { open: boolean }) {
  const { t } = useTranslation("collections");
  const query = useSmartVocabSuggestionsQuery(
    props.collectionId,
    props.locale,
    props.kanjiItem,
    props.picker,
  );
  const kanjiChar = props.kanjiItem.entry.character?.trim() || props.kanjiItem.entry.displayName;
  const firstPage = query.data?.pages[0];
  const { scopeDesc, footerText } = usePickerMetaText(
    kanjiChar,
    props.picker.scope,
    firstPage?.scopeMeta.deckKanjiCount ?? 0,
    firstPage?.scopeMeta.externalLearnedKanjiCount ?? 0,
    firstPage?.total ?? 0,
  );
  const titleText = t("vocab_picker.title", { kanji: kanjiChar });

  return (
    <ModalDialog
      open={props.open}
      size="lg"
      mobilePresentation="sheet"
      closeLabel={t("vocab_picker.close_aria")}
      busy={props.isAdding}
      onClose={props.picker.closePicker}
    >
      <ModalDialog.Header variant="tonal">
        <div className="deck-picker-modal-header">
          <EntitySpecimen kind="kanji" character={kanjiChar} size="sm" compact />
          <div>
            <ModalDialog.Title className="deck-picker-title">{titleText}</ModalDialog.Title>
            <p className="deck-picker-subtitle">
              {t("vocab_picker.subtitle", { count: props.attachedCount, scope: scopeDesc })}
            </p>
          </div>
        </div>
      </ModalDialog.Header>
      <ModalDialog.Body className="deck-picker-modal-body">
        <SmartVocabPickerBody {...props} query={query} />
      </ModalDialog.Body>
      <ModalDialog.Footer className="deck-picker-modal-footer">
        <span className="deck-picker-modal-footer-text">{footerText}</span>
        <Button variant="secondary" size="sm" onClick={props.picker.closePicker}>
          {t("vocab_picker.done")}
        </Button>
      </ModalDialog.Footer>
    </ModalDialog>
  );
}
