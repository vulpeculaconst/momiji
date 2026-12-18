import type {
  CollectionDetailDTO,
  CollectionSummaryDTO,
  IncludeComponentsMode,
  LexiconEntryListItem,
} from "@momiji/core/api";
import {
  COLLECTION_LIMITS,
  collectionKeys,
  extractKanjiCharacters,
  formatAddItemsOutcome,
} from "@momiji/core/collections";
import { isImeComposingEvent } from "@momiji/core/shortcuts";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { ApiErrorBanner } from "../../lib/ApiErrorBanner";
import { apiClient } from "../../lib/api";
import { useDebouncedSearch } from "../../lib/useDebouncedSearch";
import {
  Button,
  Combobox,
  EntryRow,
  FormField,
  Icon,
  Option,
  SegmentedControl,
  type SegmentedControlOption,
  useToast,
} from "../../ui";
import { buildKanjiPreviewCopy } from "../lexicon/LexiconEntryResultList";
import { RadicalEmblem } from "../lexicon/RadicalEmblem";
import { formatAddItemsToast } from "./addItemsToast";
import { IncludeComponentsPicker } from "./IncludeComponentsPicker";
import { useCollectionsLocale } from "./useCollectionsLocale";

type QuickAddScope = "all" | "kanji" | "radical" | "decks";

const EMPTY_ENTRIES: readonly LexiconEntryListItem[] = [];
const EMPTY_DECKS: readonly CollectionSummaryDTO[] = [];

export interface QuickAddBarProps {
  collection: CollectionDetailDTO;
  currentUserId?: string;
  existingEntryIds: ReadonlySet<string>;
  onOpenNewDeckDialog: () => void;
}

function getEntryDisplayLabel(entry: LexiconEntryListItem): string {
  if (entry.kind === "kanji") {
    return entry.character ?? entry.kanji?.meanings[0]?.text ?? entry.id;
  }
  return entry.character ?? entry.radical?.name ?? entry.id;
}

export function QuickAddBar({
  collection,
  currentUserId,
  existingEntryIds,
  onOpenNewDeckDialog,
}: QuickAddBarProps) {
  const { t } = useTranslation(["collections", "lexicon", "overlays", "common"]);
  const locale = useCollectionsLocale();
  const queryClient = useQueryClient();
  const toast = useToast();
  const inputRef = useRef<HTMLInputElement | null>(null);
  const activationModalityRef = useRef<"keyboard" | "pointer">("keyboard");

  const [scope, setScope] = useState<QuickAddScope>("all");
  const [debouncedQuery, setDebouncedQuery] = useState<string | undefined>(undefined);
  const [includeComponents, setIncludeComponents] = useState<IncludeComponentsMode>(
    collection.effectiveSettings.defaultIncludeComponents,
  );
  const [skipEarlierItems, setSkipEarlierItems] = useState<boolean>(
    collection.effectiveSettings.defaultSkipEarlierItems,
  );
  const [open, setOpen] = useState(false);
  const [pendingEntryIds, setPendingEntryIds] = useState<ReadonlySet<string>>(() => new Set());
  const [pendingDeckIds, setPendingDeckIds] = useState<ReadonlySet<string>>(() => new Set());

  useEffect(() => {
    setIncludeComponents(collection.effectiveSettings.defaultIncludeComponents);
    setSkipEarlierItems(collection.effectiveSettings.defaultSkipEarlierItems);
  }, [
    collection.effectiveSettings.defaultIncludeComponents,
    collection.effectiveSettings.defaultSkipEarlierItems,
  ]);

  const search = useDebouncedSearch(
    debouncedQuery,
    useCallback((nextQ) => {
      setDebouncedQuery(nextQ);
    }, []),
  );

  const trimmedInput = search.inputValue.trim();
  const hasQuery = trimmedInput.length > 0;
  const activeQuery = (debouncedQuery ?? "").trim();
  const isStaleQuery = hasQuery && trimmedInput !== activeQuery;
  const showResults = hasQuery && activeQuery.length > 0 && !isStaleQuery;
  const canNestChild = collection.depth < COLLECTION_LIMITS.maxDepth;
  const effectiveScope = scope === "decks" && !canNestChild ? "all" : scope;

  useEffect(() => {
    if (!canNestChild && scope === "decks") {
      setScope("all");
    }
  }, [canNestChild, scope]);

  const extractedKanji = useMemo(
    () =>
      effectiveScope === "all" || effectiveScope === "kanji"
        ? extractKanjiCharacters(activeQuery)
        : [],
    [activeQuery, effectiveScope],
  );
  const isMultiKanjiQuery = extractedKanji.length >= 2;
  const decksScope = effectiveScope === "all" || effectiveScope === "decks";
  const entriesEnabled = showResults && effectiveScope !== "decks";
  const decksEnabled = showResults && canNestChild && decksScope;

  const entriesQuery = useQuery({
    queryKey: ["collections", "quickAdd", "entries", locale, effectiveScope, activeQuery],
    enabled: entriesEnabled,
    queryFn: async ({ signal }) => {
      if (isMultiKanjiQuery) {
        const chars = extractedKanji.slice(0, 20);
        const pages = await Promise.all(
          chars.map((ch) =>
            apiClient.lexicon.listEntries(
              { q: ch, kind: "kanji", locale, sort: "relevance", limit: 1 },
              { signal },
            ),
          ),
        );
        const seen = new Set<string>();
        const combined: LexiconEntryListItem[] = [];
        for (const page of pages) {
          for (const item of page.items) {
            if (!seen.has(item.id)) {
              seen.add(item.id);
              combined.push(item);
            }
          }
        }
        return combined;
      }

      const res = await apiClient.lexicon.listEntries(
        {
          q: activeQuery,
          ...(effectiveScope === "kanji" || effectiveScope === "radical"
            ? { kind: effectiveScope }
            : {}),
          locale,
          sort: "relevance",
          limit: 8,
        },
        { signal },
      );
      if (
        effectiveScope === "all" &&
        Array.from(activeQuery).length === 1 &&
        extractedKanji.length === 1
      ) {
        return [...res.items].sort((a, b) => {
          const aScore = a.character === activeQuery ? (a.kind === "kanji" ? 0 : 1) : 2;
          const bScore = b.character === activeQuery ? (b.kind === "kanji" ? 0 : 1) : 2;
          return aScore - bScore;
        });
      }
      return res.items;
    },
  });

  const entryResults = entriesEnabled ? (entriesQuery.data ?? EMPTY_ENTRIES) : EMPTY_ENTRIES;
  const resultEntryIds = useMemo(() => entryResults.map((e) => e.id), [entryResults]);

  const presenceQuery = useQuery({
    queryKey: collectionKeys.presence(collection.id, resultEntryIds),
    enabled: entriesEnabled && resultEntryIds.length > 0,
    queryFn: ({ signal }) =>
      apiClient.collections.checkPresence(collection.id, { entryIds: resultEntryIds }, { signal }),
  });

  const decksQuery = useQuery({
    queryKey: ["collections", "quickAdd", "decks", collection.id, activeQuery],
    enabled: decksEnabled,
    queryFn: async ({ signal }) => {
      const res = await apiClient.collections.list(
        { q: activeQuery, excludeSubtreeOf: collection.id, limit: 6 },
        { signal },
      );
      return res.items;
    },
  });

  const entriesError = entriesEnabled && entriesQuery.isError ? entriesQuery.error : null;
  const decksError = decksEnabled && decksQuery.isError ? decksQuery.error : null;
  const searchError = entriesError ?? decksError;
  const searchHasError = entriesError !== null || decksError !== null;

  const childIdSet = useMemo(
    () => new Set(collection.children.map((c) => c.id)),
    [collection.children],
  );

  const deckResults = useMemo(
    () =>
      decksEnabled
        ? (decksQuery.data ?? EMPTY_DECKS).filter((d) => !childIdSet.has(d.id))
        : EMPTY_DECKS,
    [childIdSet, decksEnabled, decksQuery.data],
  );

  const presentIdsSet = useMemo(() => {
    const combined = new Set(existingEntryIds);
    for (const id of presenceQuery.data?.presentIds ?? []) {
      combined.add(id);
    }
    return combined;
  }, [existingEntryIds, presenceQuery.data?.presentIds]);

  const coveredByEarlier = presenceQuery.data?.coveredByEarlier ?? {};

  const addMutation = useMutation({
    mutationFn: ({
      entryIds,
      label: _label,
      fromKeyboard: _fromKeyboard,
    }: {
      entryIds: readonly string[];
      label: string;
      fromKeyboard?: boolean;
    }) =>
      apiClient.collections.addItems(
        collection.id,
        {
          entries: entryIds.map((entryId) => ({ entryId })),
          includeComponents,
          ...(collection.earlierCollectionCount > 0 ? { skipEarlierItems } : {}),
        },
        { locale },
      ),
    onMutate: ({ entryIds }) => {
      setPendingEntryIds((prev) => {
        const next = new Set(prev);
        for (const id of entryIds) {
          next.add(id);
        }
        return next;
      });
    },
    onSettled: (_data, _err, vars) => {
      setPendingEntryIds((prev) => {
        const next = new Set(prev);
        for (const id of vars.entryIds) {
          next.delete(id);
        }
        return next;
      });
    },
    onSuccess: async (result, vars) => {
      setOpen(false);
      const summary = formatAddItemsOutcome(result);
      const feedback = formatAddItemsToast(summary, vars.label, t);
      toast.show(feedback.message, feedback.variant);
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: collectionKeys.items(collection.id) }),
        queryClient.invalidateQueries({ queryKey: collectionKeys.detail(collection.id) }),
        queryClient.invalidateQueries({ queryKey: collectionKeys.lists() }),
        queryClient.invalidateQueries({
          queryKey: [...collectionKeys.all, "presence", collection.id],
        }),
      ]);
      if (vars.fromKeyboard) {
        inputRef.current?.select();
      }
    },
  });

  const attachChildMutation = useMutation({
    mutationFn: ({
      sourceCollectionId,
      mode,
      title: _title,
    }: {
      sourceCollectionId: string;
      mode: "move" | "clone";
      title: string;
    }) => apiClient.collections.attachChild(collection.id, { sourceCollectionId, mode }),
    onMutate: ({ sourceCollectionId }) => {
      setPendingDeckIds((prev) => new Set(prev).add(sourceCollectionId));
    },
    onSettled: (_data, _err, vars) => {
      setPendingDeckIds((prev) => {
        const next = new Set(prev);
        next.delete(vars.sourceCollectionId);
        return next;
      });
    },
    onSuccess: async (_updated, vars) => {
      setOpen(false);
      toast.show(
        vars.mode === "move"
          ? t("collections:decks_tree.attach_moved_toast", { title: vars.title })
          : t("collections:decks_tree.attach_cloned_toast", { title: vars.title }),
        "success",
      );
      await queryClient.invalidateQueries({ queryKey: collectionKeys.detail(collection.id) });
      await queryClient.invalidateQueries({ queryKey: collectionKeys.lists() });
      await queryClient.invalidateQueries({
        queryKey: ["collections", "quickAdd", "decks", collection.id],
      });
    },
  });

  const createInlineDeckMutation = useMutation({
    mutationFn: (title: string) =>
      apiClient.collections.createChild(collection.id, { title: title.trim() }),
    onSuccess: async (created) => {
      search.clear();
      setOpen(false);
      toast.show(
        t("collections:decks_tree.created_child_toast", { title: created.title }),
        "success",
      );
      await queryClient.invalidateQueries({ queryKey: collectionKeys.detail(collection.id) });
      await queryClient.invalidateQueries({ queryKey: collectionKeys.lists() });
      inputRef.current?.focus();
    },
  });

  const addableBatchEntries = useMemo(
    () => entryResults.filter((entry) => !presentIdsSet.has(entry.id)),
    [entryResults, presentIdsSet],
  );
  const showCreateDeckOption = showResults && canNestChild && decksScope;
  const hasPendingQuickAddMutation =
    addMutation.isPending ||
    attachChildMutation.isPending ||
    createInlineDeckMutation.isPending ||
    pendingEntryIds.size > 0 ||
    pendingDeckIds.size > 0;
  const markPointerActivation = useCallback(() => {
    activationModalityRef.current = "pointer";
  }, []);

  const scopeOptions = useMemo<readonly SegmentedControlOption<QuickAddScope>[]>(() => {
    const options: SegmentedControlOption<QuickAddScope>[] = [
      { value: "all", label: t("collections:quick_add.scope_all") },
      { value: "kanji", label: t("collections:quick_add.scope_kanji") },
      { value: "radical", label: t("collections:quick_add.scope_radical") },
    ];
    if (canNestChild) {
      options.push({ value: "decks", label: t("collections:quick_add.scope_decks") });
    }
    return options;
  }, [canNestChild, t]);

  const isSearching =
    hasQuery &&
    (activeQuery.length === 0 ||
      isStaleQuery ||
      (entriesEnabled && entriesQuery.isFetching) ||
      (decksEnabled && decksQuery.isFetching));

  const resultCount = entryResults.length + deckResults.length;
  const showEmpty = showResults && !isSearching && !searchHasError && resultCount === 0;
  let statusText = "";
  if (hasQuery) {
    if (isSearching) {
      statusText = t("collections:quick_add.searching");
    } else if (!searchHasError && showResults) {
      statusText =
        resultCount > 0
          ? t("collections:quick_add.results", { count: resultCount })
          : t("collections:quick_add.no_matches");
    }
  }

  return (
    <div className="collection-quick-add">
      <div className="collection-quick-add-bar">
        <FormField as="search" className="collection-quick-add-search">
          <FormField.Label className="visually-hidden">
            {t("collections:quick_add.search_label")}
          </FormField.Label>
          <Combobox
            inputValue={search.inputValue}
            onInputValueChange={search.handleChange}
            open={open}
            onOpenChange={setOpen}
          >
            <Combobox.Input
              ref={inputRef}
              startIcon="search"
              placeholder={t("collections:quick_add.search_placeholder")}
              onClear={() => search.clear()}
              clearLabel={t("common:spotlight.clear_search")}
              onCompositionStart={search.handleCompositionStart}
              onCompositionEnd={(event) => search.handleCompositionEnd(event.currentTarget.value)}
              onKeyDown={(event) => {
                if (!isImeComposingEvent(event.nativeEvent)) {
                  activationModalityRef.current = "keyboard";
                }
              }}
            />
            <Combobox.Popover className="collection-quick-popover">
              {isSearching && (
                <div className="collection-quick-loading" aria-hidden="true">
                  <span className="collection-quick-spinner" />
                  <span>{t("collections:quick_add.searching")}</span>
                </div>
              )}
              <Combobox.Listbox ariaLabel={t("collections:quick_add.results_label")}>
                {showResults && isMultiKanjiQuery && addableBatchEntries.length >= 2 && (
                  <Option
                    key="batch-add"
                    value={`batch:${activeQuery}`}
                    disabled={addMutation.isPending}
                    aria-busy={addMutation.isPending || undefined}
                    className="collection-quick-option"
                    onPointerDown={markPointerActivation}
                    onSelect={() => {
                      if (addMutation.isPending) {
                        return;
                      }
                      const fromKeyboard = activationModalityRef.current === "keyboard";
                      addMutation.mutate({
                        entryIds: addableBatchEntries.map((e) => e.id),
                        label: t("collections:counts.items", {
                          count: addableBatchEntries.length,
                        }),
                        fromKeyboard,
                      });
                    }}
                  >
                    <EntryRow
                      density="compact"
                      align="center"
                      emblem={
                        <span className="entry-row-deck-frame">
                          <Icon name="plus" className="icon-sm" />
                        </span>
                      }
                      title={t("collections:actions.add_n_matches", {
                        count: addableBatchEntries.length,
                      })}
                      subtitle={extractedKanji.join(" · ")}
                      subtitleLang="ja"
                      trailingSlot={
                        addMutation.isPending ? (
                          <span className="collection-quick-spinner" aria-hidden="true" />
                        ) : undefined
                      }
                    />
                  </Option>
                )}

                {showResults && entryResults.length > 0 && (
                  <Combobox.Group
                    label={t("collections:items.heading")}
                    className="collection-quick-group"
                  >
                    {entryResults.map((entry) => {
                      const inDeck = presentIdsSet.has(entry.id);
                      const coveredRef = coveredByEarlier[entry.id];
                      const isRowPending = pendingEntryIds.has(entry.id);
                      const displayLabel = getEntryDisplayLabel(entry);

                      const previewCopy =
                        entry.kind === "kanji" && entry.kanji
                          ? buildKanjiPreviewCopy(
                              entry.kanji.meanings,
                              entry.kanji.readings,
                              entry.character ?? entry.id,
                            )
                          : {
                              meaningText: entry.radical?.name || entry.radical?.slug || entry.id,
                              readingsText: entry.radical?.japaneseName ?? "",
                            };

                      return (
                        <Option
                          key={entry.id}
                          value={`entry:${entry.id}`}
                          disabled={inDeck || isRowPending}
                          aria-busy={isRowPending || undefined}
                          className="collection-quick-option"
                          onPointerDown={markPointerActivation}
                          onSelect={() => {
                            if (inDeck || isRowPending) {
                              return;
                            }
                            const fromKeyboard = activationModalityRef.current === "keyboard";
                            addMutation.mutate({
                              entryIds: [entry.id],
                              label: displayLabel,
                              fromKeyboard,
                            });
                          }}
                        >
                          <EntryRow
                            density="compact"
                            align="center"
                            emblem={
                              entry.kind === "kanji" ? (
                                <span className="entry-row-kanji" lang="ja">
                                  {entry.character}
                                </span>
                              ) : (
                                <RadicalEmblem
                                  character={entry.character}
                                  slug={entry.radical?.slug ?? entry.id}
                                  charClassName="entry-row-radical-frame"
                                  slugClassName="radical-slug-emblem"
                                />
                              )
                            }
                            title={previewCopy.meaningText}
                            titleBadges={
                              coveredRef && !inDeck ? (
                                <span className="badge">
                                  {t("collections:quick_add.covered_in", {
                                    title: coveredRef.title,
                                  })}
                                </span>
                              ) : undefined
                            }
                            subtitle={previewCopy.readingsText || undefined}
                            subtitleLang={previewCopy.readingsText ? "ja" : undefined}
                            trailingSlot={
                              inDeck ? (
                                <span className="badge badge-success">
                                  <Icon name="check" className="icon-sm" />
                                  <span>{t("collections:actions.added_in_deck")}</span>
                                </span>
                              ) : isRowPending ? (
                                <span className="collection-quick-spinner" aria-hidden="true" />
                              ) : undefined
                            }
                          />
                        </Option>
                      );
                    })}
                  </Combobox.Group>
                )}

                {decksEnabled && deckResults.length > 0 && (
                  <Combobox.Group
                    label={t("collections:quick_add.matching_decks")}
                    className="collection-quick-group"
                  >
                    {deckResults.flatMap((deck) => {
                      const isOwner = Boolean(currentUserId && deck.owner.id === currentUserId);
                      const isPending = pendingDeckIds.has(deck.id);
                      const actions: Array<{ mode: "move" | "clone"; label: string }> = [];
                      if (isOwner) {
                        actions.push({ mode: "move", label: t("collections:actions.move_here") });
                      }
                      actions.push({ mode: "clone", label: t("collections:actions.clone_here") });

                      return actions.map(({ mode, label }) => (
                        <Option
                          key={`${deck.id}:${mode}`}
                          value={`deck-${mode}:${deck.id}`}
                          disabled={isPending}
                          aria-busy={isPending || undefined}
                          className="collection-quick-option"
                          onPointerDown={markPointerActivation}
                          onSelect={() => {
                            if (pendingDeckIds.has(deck.id)) {
                              return;
                            }
                            attachChildMutation.mutate({
                              sourceCollectionId: deck.id,
                              mode,
                              title: deck.title,
                            });
                          }}
                        >
                          <EntryRow
                            density="compact"
                            align="center"
                            emblem={
                              <span className="entry-row-deck-frame">
                                <Icon name="book-wahon" className="icon-sm" />
                              </span>
                            }
                            title={deck.title}
                            subtitle={deck.description.trim() || undefined}
                            summary={t("collections:counts.items", { count: deck.itemCount })}
                            trailingSlot={
                              <>
                                {isPending && (
                                  <span className="collection-quick-spinner" aria-hidden="true" />
                                )}
                                <span className="collection-quick-pill">{label}</span>
                              </>
                            }
                          />
                        </Option>
                      ));
                    })}
                  </Combobox.Group>
                )}

                {showCreateDeckOption && !isSearching && (
                  <Option
                    key="create-deck"
                    value={`create-deck:${activeQuery}`}
                    disabled={hasPendingQuickAddMutation}
                    aria-busy={hasPendingQuickAddMutation || undefined}
                    className="collection-quick-option"
                    onPointerDown={markPointerActivation}
                    onSelect={() => {
                      if (hasPendingQuickAddMutation) {
                        return;
                      }
                      createInlineDeckMutation.mutate(activeQuery);
                    }}
                  >
                    <EntryRow
                      density="compact"
                      align="center"
                      emblem={
                        <span className="entry-row-deck-frame">
                          <Icon name="plus" className="icon-sm" />
                        </span>
                      }
                      title={t("collections:decks_tree.create_inline", { query: activeQuery })}
                      trailingSlot={
                        hasPendingQuickAddMutation ? (
                          <span className="collection-quick-spinner" aria-hidden="true" />
                        ) : undefined
                      }
                    />
                  </Option>
                )}
              </Combobox.Listbox>
              {showEmpty && (
                <Combobox.Empty>{t("collections:quick_add.no_matches")}</Combobox.Empty>
              )}
            </Combobox.Popover>
            <Combobox.Status>{statusText}</Combobox.Status>
          </Combobox>
        </FormField>

        <div className="collection-quick-add-controls">
          <SegmentedControl
            size="sm"
            mode="toggle"
            ariaLabel={t("collections:quick_add.scope_label")}
            value={effectiveScope}
            options={scopeOptions}
            onChange={(nextScope) => {
              setScope(nextScope);
              if (search.inputValue.trim().length > 0) {
                setOpen(true);
                inputRef.current?.focus();
              }
            }}
          />

          {effectiveScope !== "decks" && (
            <IncludeComponentsPicker
              align="end"
              value={includeComponents}
              onChange={setIncludeComponents}
              showSkipEarlier={collection.earlierCollectionCount > 0}
              skipEarlierItems={skipEarlierItems}
              onSkipEarlierItemsChange={setSkipEarlierItems}
            />
          )}

          {canNestChild && (
            <Button variant="secondary" leadingIcon="plus" onClick={onOpenNewDeckDialog}>
              {t("collections:actions.new_child_deck")}
            </Button>
          )}
        </div>
      </div>

      {searchError !== null && <ApiErrorBanner error={searchError} namespace="collections" />}
      {addMutation.isError && <ApiErrorBanner error={addMutation.error} namespace="collections" />}
      {attachChildMutation.isError && (
        <ApiErrorBanner error={attachChildMutation.error} namespace="collections" />
      )}
      {createInlineDeckMutation.isError && (
        <ApiErrorBanner error={createInlineDeckMutation.error} namespace="collections" />
      )}
    </div>
  );
}
