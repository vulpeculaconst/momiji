import "./SpotlightDialog.css";
import type { LexiconEntryListItem } from "@momiji/core/api";
import { resolveApiErrorTranslation } from "@momiji/core/i18n";
import {
  appendSearchSnippet,
  buildKanjiPreviewCopy,
  buildLexiconPath,
  buildVocabPreviewCopy,
} from "@momiji/core/lexicon";
import { isImeComposingEvent } from "@momiji/core/shortcuts";
import { useDebouncedSearch, useLocale, useSpotlightEntriesQuery } from "@momiji/react";
import {
  type KeyboardEvent as ReactKeyboardEvent,
  useCallback,
  useEffect,
  useId,
  useMemo,
  useRef,
  useState,
} from "react";
import { useTranslation } from "react-i18next";
import { useNavigate } from "react-router";
import { JA_SPAN_TOKEN, renderWithJaSpan } from "../../lib/renderWithJaSpan";
import { useShortcut } from "../../lib/shortcuts";
import {
  AlertBanner,
  Button,
  Divider,
  EmptyState,
  EntitySpecimen,
  EntryRow,
  FormField,
  Icon,
  ModalDialog,
  Option,
} from "../../ui";
import { useOptionalAuth } from "../auth";
import { SearchSyntaxHelp } from "../lexicon/SearchSyntaxHelp";

export interface SpotlightDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

type SpotlightOption =
  | {
      id: string;
      kind: "entry";
      to: string;
      item: LexiconEntryListItem;
    }
  | {
      id: string;
      kind: "action";
      to: string;
      label: string;
    };

const EMPTY_ENTRY_ITEMS: readonly LexiconEntryListItem[] = [];

export function SpotlightDialog({ open, onOpenChange }: SpotlightDialogProps) {
  const { t } = useTranslation(["common", "lexicon"]);
  const locale = useLocale();
  const navigate = useNavigate();
  const auth = useOptionalAuth();
  const canAccessPersonal = Boolean(auth?.user && !auth.user.mustChangePassword);

  const listboxId = useId();
  const entriesGroupId = useId();

  const inputRef = useRef<HTMLInputElement | null>(null);
  const optionRefs = useRef(new Map<string, HTMLElement>());

  const [debouncedQuery, setDebouncedQuery] = useState("");
  const [activeIndex, setActiveIndex] = useState(0);
  const [helpOpen, setHelpOpen] = useState(false);
  const handleDebouncedQuery = useCallback((nextQuery: string | undefined) => {
    setDebouncedQuery(nextQuery ?? "");
  }, []);
  const {
    inputValue: query,
    handleChange,
    handleCompositionStart,
    handleCompositionEnd,
    commitNow,
    clear,
    resetInput,
  } = useDebouncedSearch("", handleDebouncedQuery, 180);

  const trimmedQuery = query.trim();

  const closeDialog = useCallback(() => {
    setHelpOpen(false);
    onOpenChange(false);
  }, [onOpenChange]);

  useShortcut({
    id: "spotlight.toggle",
    binding: "Mod+K",
    scope: "global",
    allowInInputs: true,
    allowInDialog: open,
    handler: () => {
      onOpenChange(!open);
    },
  });

  useShortcut({
    id: "spotlight.close",
    binding: "Escape",
    scope: "dialog",
    allowInInputs: true,
    enabled: open && !helpOpen,
    handler: closeDialog,
  });

  useEffect(() => {
    if (!open) {
      resetInput();
      setDebouncedQuery("");
      setActiveIndex(0);
      setHelpOpen(false);
    }
  }, [open, resetInput]);

  const entriesQuery = useSpotlightEntriesQuery(locale, debouncedQuery, open);

  const isStaleQuery =
    trimmedQuery !== debouncedQuery || (trimmedQuery.length > 0 && entriesQuery.isPending);

  const entryItems = useMemo(
    () =>
      isStaleQuery
        ? EMPTY_ENTRY_ITEMS
        : (entriesQuery.data?.pages.flatMap((page) => page.items) ?? EMPTY_ENTRY_ITEMS),
    [entriesQuery.data, isStaleQuery],
  );

  const total = isStaleQuery ? 0 : (entriesQuery.data?.pages[0]?.total ?? entryItems.length);
  const kanjiTotal = isStaleQuery ? 0 : (entriesQuery.data?.pages[0]?.kanjiTotal ?? 0);
  const radicalTotal = isStaleQuery ? 0 : (entriesQuery.data?.pages[0]?.radicalTotal ?? 0);
  const vocabTotal = isStaleQuery ? 0 : (entriesQuery.data?.pages[0]?.vocabTotal ?? 0);

  const options = useMemo<SpotlightOption[]>(() => {
    if (isStaleQuery) {
      return [];
    }
    const list: SpotlightOption[] = [];
    let shownKanji = 0;
    let shownRadicals = 0;
    let shownVocab = 0;

    for (const item of entryItems) {
      if (item.kind === "kanji") {
        shownKanji += 1;
        list.push({
          id: `spotlight-kanji-${item.id}`,
          kind: "entry",
          to: `/lexicon/kanji/${encodeURIComponent(item.id)}`,
          item,
        });
      } else if (item.kind === "vocab") {
        shownVocab += 1;
        list.push({
          id: `spotlight-vocab-${item.id}`,
          kind: "entry",
          to: `/lexicon/vocab/${encodeURIComponent(item.id)}`,
          item,
        });
      } else {
        shownRadicals += 1;
        list.push({
          id: `spotlight-radical-${item.id}`,
          kind: "entry",
          to: `/lexicon/radicals/${encodeURIComponent(item.id)}`,
          item,
        });
      }
    }

    const queryEntries: Array<[string, string]> =
      trimmedQuery.length > 0 ? [["q", trimmedQuery]] : [];
    const kanjiTarget = buildLexiconPath("kanji", queryEntries);
    const radicalsTarget = buildLexiconPath("radicals", queryEntries);
    const vocabTarget = buildLexiconPath("vocab", queryEntries);

    if (kanjiTotal > shownKanji) {
      list.push({
        id: "spotlight-open-all-kanji",
        kind: "action",
        to: kanjiTarget,
        label: t("spotlight.open_all_kanji", { count: kanjiTotal }),
      });
    }

    if (radicalTotal > shownRadicals) {
      list.push({
        id: "spotlight-open-all-radicals",
        kind: "action",
        to: radicalsTarget,
        label: t("spotlight.open_all_radicals", { count: radicalTotal }),
      });
    }

    if (vocabTotal > shownVocab) {
      list.push({
        id: "spotlight-open-all-vocab",
        kind: "action",
        to: vocabTarget,
        label: t("spotlight.open_all_vocab", { count: vocabTotal }),
      });
    }

    if (trimmedQuery.length > 0) {
      list.push({
        id: "spotlight-open-all-lexicon",
        kind: "action",
        to: buildLexiconPath("all", queryEntries),
        label: t("spotlight.open_all_lexicon"),
      });
    } else if (!entriesQuery.isPending && entryItems.length === 0) {
      list.push({
        id: "spotlight-browse-kanji",
        kind: "action",
        to: buildLexiconPath("kanji"),
        label: t("home.jumps.browse_kanji"),
      });
      list.push({
        id: "spotlight-browse-radicals",
        kind: "action",
        to: buildLexiconPath("radicals"),
        label: t("home.jumps.browse_radicals"),
      });
      list.push({
        id: "spotlight-browse-vocab",
        kind: "action",
        to: buildLexiconPath("vocab"),
        label: t("home.jumps.browse_vocab"),
      });
    }

    if (canAccessPersonal) {
      const normalizedQuery = trimmedQuery.toLowerCase();
      const collectionsLabel = t("nav.collections");
      const bookmarksLabel = t("nav.bookmarks");
      if (!normalizedQuery || collectionsLabel.toLowerCase().includes(normalizedQuery)) {
        list.push({
          id: "spotlight-go-collections",
          kind: "action",
          to: "/decks",
          label: collectionsLabel,
        });
      }
      if (!normalizedQuery || bookmarksLabel.toLowerCase().includes(normalizedQuery)) {
        list.push({
          id: "spotlight-go-bookmarks",
          kind: "action",
          to: "/bookmarks",
          label: bookmarksLabel,
        });
      }
    }

    return list;
  }, [
    canAccessPersonal,
    entriesQuery.isPending,
    entryItems,
    isStaleQuery,
    kanjiTotal,
    radicalTotal,
    vocabTotal,
    t,
    trimmedQuery,
  ]);

  const optionIndexById = useMemo(() => {
    const map = new Map<string, number>();
    options.forEach((opt, idx) => {
      map.set(opt.id, idx);
    });
    return map;
  }, [options]);

  const safeActiveIndex =
    options.length > 0 ? Math.min(Math.max(activeIndex, 0), options.length - 1) : -1;
  const activeOption = safeActiveIndex >= 0 ? options[safeActiveIndex] : undefined;

  useEffect(() => {
    if (!activeOption) {
      return;
    }
    const el = optionRefs.current.get(activeOption.id);
    if (el && typeof el.scrollIntoView === "function") {
      el.scrollIntoView({ block: "nearest" });
    }
  }, [activeOption]);

  const handleSelectOption = useCallback(
    (option: SpotlightOption) => {
      setHelpOpen(false);
      onOpenChange(false);
      void navigate(option.to);
    },
    [navigate, onOpenChange],
  );

  const handleInsertExample = useCallback(
    (snippet: string) => {
      const nextValue = appendSearchSnippet(query, snippet);
      handleChange(nextValue);
      commitNow(nextValue);
      setActiveIndex(0);
      inputRef.current?.focus();
    },
    [commitNow, handleChange, query],
  );

  const handleInputKeyDown = (event: ReactKeyboardEvent<HTMLInputElement>) => {
    if (isImeComposingEvent(event.nativeEvent)) {
      return;
    }

    if (event.key === "ArrowDown") {
      if (options.length === 0) {
        return;
      }
      event.preventDefault();
      setActiveIndex((prev) => (prev + 1) % options.length);
      return;
    }

    if (event.key === "ArrowUp") {
      if (options.length === 0) {
        return;
      }
      event.preventDefault();
      setActiveIndex((prev) => (prev - 1 + options.length) % options.length);
      return;
    }

    if (event.key === "Enter" && activeOption) {
      event.preventDefault();
      handleSelectOption(activeOption);
    }
  };

  const isLoading =
    trimmedQuery !== debouncedQuery ||
    entriesQuery.isPending ||
    (entriesQuery.isFetching && !entriesQuery.isFetchingNextPage);
  const matchCount = entryItems.length;
  const errorLookup = entriesQuery.error
    ? resolveApiErrorTranslation(entriesQuery.error, "common")
    : null;

  const entryOptions = options.filter(
    (opt): opt is Extract<SpotlightOption, { kind: "entry" }> => opt.kind === "entry",
  );
  const actionOptions = options.filter(
    (opt): opt is Extract<SpotlightOption, { kind: "action" }> => opt.kind === "action",
  );

  const groupSummary =
    vocabTotal > 0
      ? t("lexicon:all.breakdown_with_vocab", {
          kanji: t("lexicon:counts.kanji", { count: kanjiTotal }),
          radicals: t("lexicon:counts.radicals", { count: radicalTotal }),
          vocab: t("lexicon:vocab.count", { count: vocabTotal }),
        })
      : t("lexicon:all.breakdown", {
          kanji: t("lexicon:counts.kanji", { count: kanjiTotal }),
          radicals: t("lexicon:counts.radicals", { count: radicalTotal }),
        });

  return (
    <ModalDialog
      open={open}
      title={t("spotlight.title")}
      closeLabel={t("spotlight.close")}
      size="lg"
      initialFocusRef={inputRef}
      onClose={closeDialog}
      className="spotlight-dialog"
    >
      <ModalDialog.Body className="spotlight-dialog-body">
        <div className="spotlight-search-row">
          <FormField as="search" className="spotlight-search-field">
            <FormField.Label className="visually-hidden">
              {t("spotlight.input_label")}
            </FormField.Label>
            <FormField.Input
              ref={inputRef}
              type="search"
              inputMode="search"
              enterKeyHint="search"
              startIcon="search"
              role="combobox"
              aria-expanded={open}
              aria-controls={listboxId}
              aria-autocomplete="list"
              aria-activedescendant={activeOption?.id}
              placeholder={t("spotlight.placeholder")}
              autoComplete="off"
              autoCorrect="off"
              autoCapitalize="none"
              spellCheck={false}
              value={query}
              onChange={(event) => {
                handleChange(event.target.value);
                setActiveIndex(0);
              }}
              onCompositionStart={handleCompositionStart}
              onCompositionEnd={(event) => handleCompositionEnd(event.currentTarget.value)}
              onClear={() => {
                clear();
                setActiveIndex(0);
              }}
              clearLabel={t("spotlight.clear_search")}
              onKeyDown={handleInputKeyDown}
            />
          </FormField>
          <SearchSyntaxHelp
            scope="all"
            align="end"
            open={helpOpen}
            onOpenChange={setHelpOpen}
            onInsertExample={handleInsertExample}
          />
        </div>

        {isLoading && <p className="spotlight-status-line">{t("spotlight.loading")}</p>}

        {errorLookup && (
          <AlertBanner tone="error">{t(errorLookup.keys, errorLookup.params)}</AlertBanner>
        )}

        {!isLoading &&
          !errorLookup &&
          matchCount === 0 &&
          (debouncedQuery ? (
            <EmptyState
              illustration="fallen-leaves"
              density="compact"
              title={t("spotlight.no_results", { query: debouncedQuery })}
              className="spotlight-empty-state"
            />
          ) : (
            <p className="spotlight-status-line">{t("spotlight.empty_prompt")}</p>
          ))}

        {!isLoading && matchCount > 0 && (
          <p className="visually-hidden" aria-live="polite">
            {t("spotlight.results_summary", { count: matchCount })}
          </p>
        )}

        <div
          id={listboxId}
          className="spotlight-listbox"
          role="listbox"
          aria-label={t("spotlight.title")}
        >
          {entryOptions.length > 0 && (
            /* biome-ignore lint/a11y/useSemanticElements: ARIA listbox group inside custom combobox */
            <div className="spotlight-results-group" role="group" aria-labelledby={entriesGroupId}>
              <div className="field-kicker" id={entriesGroupId}>
                {groupSummary}
              </div>
              <ul className="spotlight-result-list" role="presentation">
                {entryOptions.map((opt) => {
                  const idx = optionIndexById.get(opt.id) ?? -1;
                  const isActive = idx === safeActiveIndex;
                  const item = opt.item;

                  const setOptionRef = (node: HTMLElement | null) => {
                    if (node) {
                      optionRefs.current.set(opt.id, node);
                    } else {
                      optionRefs.current.delete(opt.id);
                    }
                  };

                  if (item.kind === "kanji") {
                    const kanji = item.kanji;
                    const { meaningText, readingsText } = kanji
                      ? buildKanjiPreviewCopy(
                          kanji.meanings,
                          kanji.readings,
                          item.character ?? item.id,
                        )
                      : { meaningText: item.character ?? item.id, readingsText: "" };

                    return (
                      <li key={opt.id} role="presentation">
                        <Option
                          ref={setOptionRef}
                          id={opt.id}
                          tabIndex={-1}
                          selected={isActive}
                          active={isActive}
                          onMouseEnter={() => {
                            if (idx >= 0) {
                              setActiveIndex(idx);
                            }
                          }}
                          onClick={() => handleSelectOption(opt)}
                        >
                          <EntryRow
                            density="compact"
                            align="center"
                            entity="kanji"
                            entitySeal
                            emblem={
                              <EntitySpecimen
                                kind="kanji"
                                character={item.character}
                                size="sm"
                                compact
                              />
                            }
                            title={meaningText}
                            subtitle={readingsText || undefined}
                            subtitleLang={readingsText ? "ja" : undefined}
                            meta={
                              <>
                                {kanji?.jlptLevel !== null && kanji?.jlptLevel !== undefined && (
                                  <span className="badge lexicon-tabular-badge">
                                    {t("lexicon:jlpt.short", { level: kanji.jlptLevel })}
                                  </span>
                                )}
                                <span className="badge lexicon-tabular-badge">
                                  {t("lexicon:counts.strokes", { count: item.strokeCount })}
                                </span>
                              </>
                            }
                          />
                        </Option>
                      </li>
                    );
                  }

                  if (item.kind === "vocab") {
                    const preview = buildVocabPreviewCopy(item.vocab);
                    const subtitleNode =
                      preview.readingText || preview.altKanjiText ? (
                        <>
                          {preview.readingText && <span lang="ja">{preview.readingText}</span>}
                          {preview.readingText && preview.altKanjiText && " · "}
                          {preview.altKanjiText &&
                            renderWithJaSpan(
                              t("lexicon:vocab.kanji_form_inline", { forms: JA_SPAN_TOKEN }),
                              preview.altKanjiText,
                            )}
                        </>
                      ) : undefined;

                    return (
                      <li key={opt.id} role="presentation">
                        <Option
                          ref={setOptionRef}
                          id={opt.id}
                          tabIndex={-1}
                          selected={isActive}
                          active={isActive}
                          onMouseEnter={() => {
                            if (idx >= 0) {
                              setActiveIndex(idx);
                            }
                          }}
                          onClick={() => handleSelectOption(opt)}
                        >
                          <EntryRow
                            density="compact"
                            align="center"
                            entity="vocab"
                            entitySeal
                            emblem={
                              <EntitySpecimen
                                kind="vocab"
                                character={preview.displayForm}
                                size="sm"
                                compact
                              />
                            }
                            title={preview.glossText}
                            subtitle={subtitleNode}
                            meta={
                              <>
                                {preview.posCategories.map((cat) => (
                                  <span key={cat} className="badge">
                                    {t(`lexicon:vocab.pos_category.${cat}`)}
                                  </span>
                                ))}
                                {item.vocab.jlptLevel !== null &&
                                  item.vocab.jlptLevel !== undefined && (
                                    <span className="badge lexicon-tabular-badge">
                                      {t("lexicon:jlpt.short", { level: item.vocab.jlptLevel })}
                                    </span>
                                  )}
                              </>
                            }
                          />
                        </Option>
                      </li>
                    );
                  }

                  const radical = item.radical;
                  const radicalSlug = radical?.slug ?? item.id;
                  const radicalName = radical?.name || radicalSlug;
                  const radicalJa = radical?.japaneseName ?? "";
                  const kangxiNumber = radical?.kangxiNumber;
                  const isCharacterless = !item.character?.trim();

                  return (
                    <li key={opt.id} role="presentation">
                      <Option
                        ref={setOptionRef}
                        id={opt.id}
                        tabIndex={-1}
                        selected={isActive}
                        active={isActive}
                        onMouseEnter={() => {
                          if (idx >= 0) {
                            setActiveIndex(idx);
                          }
                        }}
                        onClick={() => handleSelectOption(opt)}
                      >
                        <EntryRow
                          density="compact"
                          align="center"
                          entity="radical"
                          entitySeal
                          emblem={
                            <EntitySpecimen
                              kind="radical"
                              character={item.character}
                              size="sm"
                              compact
                            />
                          }
                          title={radicalName}
                          titleBadges={
                            radicalJa ? (
                              <span className="entry-row-subtitle" lang="ja">
                                {radicalJa}
                              </span>
                            ) : undefined
                          }
                          summary={
                            isCharacterless ? (
                              <span className="spotlight-radical-slug">{radicalSlug}</span>
                            ) : undefined
                          }
                          meta={
                            <>
                              {kangxiNumber !== null && kangxiNumber !== undefined && (
                                <span className="badge lexicon-tabular-badge">
                                  {t("lexicon:radical_detail.kangxi_number", {
                                    number: kangxiNumber,
                                  })}
                                </span>
                              )}
                              <span className="badge lexicon-tabular-badge">
                                {t("lexicon:counts.strokes", { count: item.strokeCount })}
                              </span>
                            </>
                          }
                        />
                      </Option>
                    </li>
                  );
                })}
              </ul>
            </div>
          )}

          {entryOptions.length > 0 && actionOptions.length > 0 && (
            <Divider variant="inset" spacing="none" />
          )}

          {actionOptions.length > 0 && (
            <ul className="spotlight-result-list" role="presentation">
              {actionOptions.map((opt) => {
                const idx = optionIndexById.get(opt.id) ?? -1;
                const isActive = idx === safeActiveIndex;

                return (
                  <li key={opt.id} role="presentation">
                    <Option
                      ref={(node) => {
                        if (node) {
                          optionRefs.current.set(opt.id, node);
                        } else {
                          optionRefs.current.delete(opt.id);
                        }
                      }}
                      id={opt.id}
                      tabIndex={-1}
                      selected={isActive}
                      active={isActive}
                      className="spotlight-action-btn"
                      trailing={<Icon name="arrow-right" className="icon-sm" />}
                      onMouseEnter={() => {
                        if (idx >= 0) {
                          setActiveIndex(idx);
                        }
                      }}
                      onClick={() => handleSelectOption(opt)}
                    >
                      <span>{opt.label}</span>
                    </Option>
                  </li>
                );
              })}
            </ul>
          )}
        </div>
        {entryOptions.length > 0 &&
          total > entryItems.length &&
          Boolean(entriesQuery.hasNextPage) && (
            <Button
              variant="secondary"
              className="spotlight-show-more-btn"
              disabled={entriesQuery.isFetchingNextPage}
              onClick={() => void entriesQuery.fetchNextPage()}
            >
              {entriesQuery.isFetchingNextPage
                ? t("spotlight.loading_more")
                : t("lexicon:pagination.load_more")}
            </Button>
          )}
      </ModalDialog.Body>

      <ModalDialog.Footer className="spotlight-dialog-footer">
        <span>
          <kbd className="kbd-pill">↑</kbd> <kbd className="kbd-pill">↓</kbd>{" "}
          {t("spotlight.hints.navigate")} · <kbd className="kbd-pill">Enter</kbd>{" "}
          {t("spotlight.hints.open")}
        </span>
        <span>
          <kbd className="kbd-pill">Esc</kbd> {t("spotlight.hints.close")}
        </span>
      </ModalDialog.Footer>
    </ModalDialog>
  );
}
