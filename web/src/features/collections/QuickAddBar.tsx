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
  INCLUDE_COMPONENTS_MODES,
} from "@momiji/core/collections";
import { isImeComposingEvent } from "@momiji/core/shortcuts";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  type KeyboardEvent as ReactKeyboardEvent,
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
} from "react";
import { useTranslation } from "react-i18next";
import { apiClient } from "../../lib/api";
import { useDebouncedSearch } from "../../lib/useDebouncedSearch";
import {
  EntryRow,
  FormField,
  Icon,
  Popover,
  SegmentedControl,
  type SegmentedControlOption,
  useToast,
} from "../../ui";
import { buildKanjiPreviewCopy } from "../lexicon/LexiconEntryResultList";
import { RadicalEmblem } from "../lexicon/RadicalEmblem";
import { OverlayErrorBanner } from "../overlays/OverlayErrorBanner";
import { formatAddItemsToast, useCollectionsLocale } from "./shared";

type QuickAddScope = "all" | "kanji" | "radical" | "decks";

const EMPTY_ENTRIES: readonly LexiconEntryListItem[] = [];
const EMPTY_DECKS: readonly CollectionSummaryDTO[] = [];

type ActionableQuickOption =
  | { type: "entry"; id: string; entry: LexiconEntryListItem; label: string }
  | { type: "create_deck"; id: string; title: string };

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

  const [scope, setScope] = useState<QuickAddScope>("all");
  const [debouncedQuery, setDebouncedQuery] = useState<string | undefined>(undefined);
  const [includeComponents, setIncludeComponents] = useState<IncludeComponentsMode>(
    collection.effectiveSettings.defaultIncludeComponents,
  );
  const [skipEarlierItems, setSkipEarlierItems] = useState<boolean>(
    collection.effectiveSettings.defaultSkipEarlierItems,
  );
  const [activeIndex, setActiveIndex] = useState(0);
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
      setActiveIndex(0);
    }, []),
  );

  const trimmedInput = search.inputValue.trim();
  const activeQuery = (debouncedQuery ?? "").trim();
  const showResults = trimmedInput.length > 0 && activeQuery.length > 0;
  const extractedKanji = useMemo(
    () => (scope === "all" || scope === "kanji" ? extractKanjiCharacters(activeQuery) : []),
    [activeQuery, scope],
  );
  const isMultiKanjiQuery = extractedKanji.length >= 2;
  const canNestChild = collection.depth < COLLECTION_LIMITS.maxDepth;

  const entriesQuery = useQuery({
    queryKey: ["collections", "quickAdd", "entries", locale, scope, activeQuery],
    enabled: showResults && scope !== "decks",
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
          ...(scope === "kanji" || scope === "radical" ? { kind: scope } : {}),
          locale,
          sort: "relevance",
          limit: 8,
        },
        { signal },
      );
      if (scope === "all" && Array.from(activeQuery).length === 1 && extractedKanji.length === 1) {
        return [...res.items].sort((a, b) => {
          const aScore = a.character === activeQuery ? (a.kind === "kanji" ? 0 : 1) : 2;
          const bScore = b.character === activeQuery ? (b.kind === "kanji" ? 0 : 1) : 2;
          return aScore - bScore;
        });
      }
      return res.items;
    },
  });

  const entryResults = entriesQuery.data ?? EMPTY_ENTRIES;
  const resultEntryIds = useMemo(() => entryResults.map((e) => e.id), [entryResults]);

  const presenceQuery = useQuery({
    queryKey: collectionKeys.presence(collection.id, resultEntryIds),
    enabled: showResults && resultEntryIds.length > 0,
    queryFn: ({ signal }) =>
      apiClient.collections.checkPresence(collection.id, { entryIds: resultEntryIds }, { signal }),
  });

  const decksQuery = useQuery({
    queryKey: ["collections", "quickAdd", "decks", collection.id, activeQuery],
    enabled: showResults && canNestChild && (scope === "all" || scope === "decks"),
    queryFn: async ({ signal }) => {
      const res = await apiClient.collections.list(
        { q: activeQuery, excludeSubtreeOf: collection.id, limit: 6 },
        { signal },
      );
      return res.items;
    },
  });

  const childIdSet = useMemo(
    () => new Set(collection.children.map((c) => c.id)),
    [collection.children],
  );

  const deckResults = useMemo(
    () => (decksQuery.data ?? EMPTY_DECKS).filter((d) => !childIdSet.has(d.id)),
    [childIdSet, decksQuery.data],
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
        inputRef.current?.focus();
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

  const actionableOptions = useMemo<ActionableQuickOption[]>(() => {
    const opts: ActionableQuickOption[] = [];
    for (const entry of entryResults) {
      if (!presentIdsSet.has(entry.id)) {
        opts.push({
          type: "entry",
          id: entry.id,
          entry,
          label: getEntryDisplayLabel(entry),
        });
      }
    }
    if (canNestChild && (scope === "all" || scope === "decks") && activeQuery.length > 0) {
      opts.push({ type: "create_deck", id: "__create_deck__", title: activeQuery });
    }
    return opts;
  }, [activeQuery, canNestChild, entryResults, presentIdsSet, scope]);

  const safeActiveIndex =
    actionableOptions.length > 0
      ? Math.min(Math.max(activeIndex, 0), actionableOptions.length - 1)
      : -1;
  const activeOption = safeActiveIndex >= 0 ? actionableOptions[safeActiveIndex] : undefined;

  const handleInputKeyDown = (event: ReactKeyboardEvent<HTMLInputElement>) => {
    if (isImeComposingEvent(event.nativeEvent)) {
      return;
    }

    if (event.key === "Escape") {
      if (trimmedInput.length > 0) {
        event.preventDefault();
        search.clear();
        setActiveIndex(0);
      }
      return;
    }

    if (event.key === "ArrowDown") {
      if (actionableOptions.length === 0) {
        return;
      }
      event.preventDefault();
      setActiveIndex((prev) => (prev + 1) % actionableOptions.length);
      return;
    }

    if (event.key === "ArrowUp") {
      if (actionableOptions.length === 0) {
        return;
      }
      event.preventDefault();
      setActiveIndex((prev) => (prev - 1 + actionableOptions.length) % actionableOptions.length);
      return;
    }

    if (event.key === "Enter" && activeOption) {
      event.preventDefault();
      if (activeOption.type === "entry") {
        if (!pendingEntryIds.has(activeOption.entry.id)) {
          addMutation.mutate({
            entryIds: [activeOption.entry.id],
            label: activeOption.label,
            fromKeyboard: true,
          });
        }
      } else if (!createInlineDeckMutation.isPending) {
        createInlineDeckMutation.mutate(activeOption.title);
      }
    }
  };

  const scopeOptions = useMemo<readonly SegmentedControlOption<QuickAddScope>[]>(
    () => [
      { value: "all", label: t("collections:quick_add.scope_all") },
      { value: "kanji", label: t("collections:quick_add.scope_kanji") },
      { value: "radical", label: t("collections:quick_add.scope_radical") },
      { value: "decks", label: t("collections:quick_add.scope_decks") },
    ],
    [t],
  );

  const isSearching =
    showResults &&
    ((scope !== "decks" && entriesQuery.isFetching) ||
      ((scope === "all" || scope === "decks") && canNestChild && decksQuery.isFetching));

  return (
    <div className="collection-quick-add">
      <div className="collection-quick-add-bar">
        <FormField as="search" className="collection-quick-add-search">
          <FormField.Label className="visually-hidden">
            {t("collections:quick_add.search_label")}
          </FormField.Label>
          <FormField.Input
            ref={inputRef}
            type="search"
            startIcon="search"
            placeholder={t("collections:quick_add.search_placeholder")}
            autoComplete="off"
            value={search.inputValue}
            onChange={(event) => {
              search.handleChange(event.target.value);
              setActiveIndex(0);
            }}
            onClear={() => {
              search.clear();
              setActiveIndex(0);
            }}
            clearLabel={t("common:spotlight.clear_search")}
            onCompositionStart={search.handleCompositionStart}
            onCompositionEnd={(event) => search.handleCompositionEnd(event.currentTarget.value)}
            onKeyDown={handleInputKeyDown}
          />
        </FormField>

        <div className="collection-quick-add-controls">
          <SegmentedControl
            size="sm"
            mode="toggle"
            ariaLabel={t("collections:quick_add.scope_label")}
            value={scope}
            options={scopeOptions}
            onChange={(nextScope) => {
              setScope(nextScope);
              setActiveIndex(0);
            }}
          />

          {scope !== "decks" && (
            <Popover align="end">
              <Popover.Trigger className="btn btn-secondary">
                <span>
                  {t("collections:quick_add.components_chip", {
                    mode: t(`collections:add_dialog.include_${includeComponents}`),
                  })}
                </span>
                <Icon name="chevron-down" className="icon-sm" />
              </Popover.Trigger>
              <Popover.Content
                className="collection-components-popover"
                ariaLabel={t("collections:add_dialog.include_components_label")}
              >
                {({ close }) => (
                  <>
                    <div>
                      {INCLUDE_COMPONENTS_MODES.map((mode) => (
                        <button
                          key={mode}
                          type="button"
                          aria-pressed={includeComponents === mode}
                          className="collection-components-option"
                          onClick={() => {
                            setIncludeComponents(mode);
                            close();
                          }}
                        >
                          <span>{t(`collections:add_dialog.include_${mode}`)}</span>
                          {includeComponents === mode && <Icon name="check" className="icon-sm" />}
                        </button>
                      ))}
                    </div>
                    {collection.earlierCollectionCount > 0 && (
                      <>
                        <div className="collection-overflow-divider" />
                        <label className="check-row collection-overflow-toggle">
                          <input
                            type="checkbox"
                            checked={skipEarlierItems}
                            onChange={(event) => setSkipEarlierItems(event.target.checked)}
                          />
                          <span>{t("collections:add_dialog.skip_earlier_items")}</span>
                        </label>
                      </>
                    )}
                  </>
                )}
              </Popover.Content>
            </Popover>
          )}

          {canNestChild && (
            <button type="button" className="btn btn-secondary" onClick={onOpenNewDeckDialog}>
              <Icon name="plus" className="icon-sm" />
              <span>{t("collections:actions.new_child_deck")}</span>
            </button>
          )}
        </div>
      </div>

      {addMutation.isError && (
        <OverlayErrorBanner error={addMutation.error} namespace="collections" />
      )}
      {attachChildMutation.isError && (
        <OverlayErrorBanner error={attachChildMutation.error} namespace="collections" />
      )}
      {createInlineDeckMutation.isError && (
        <OverlayErrorBanner error={createInlineDeckMutation.error} namespace="collections" />
      )}

      {showResults && (
        <div className="collection-quick-results" aria-live="polite">
          {isSearching && (
            <p className="field-hint" role="status">
              {t("collections:quick_add.searching")}
            </p>
          )}

          {isMultiKanjiQuery && addableBatchEntries.length >= 2 && (
            <div className="collection-quick-batch-bar">
              <span className="field-hint">{extractedKanji.join(" · ")}</span>
              <button
                type="button"
                className="btn btn-secondary"
                disabled={addMutation.isPending}
                onClick={() =>
                  addMutation.mutate({
                    entryIds: addableBatchEntries.map((e) => e.id),
                    label: t("collections:counts.items", { count: addableBatchEntries.length }),
                    fromKeyboard: true,
                  })
                }
              >
                {t("collections:actions.add_n_matches", { count: addableBatchEntries.length })}
              </button>
            </div>
          )}

          {entryResults.length > 0 && (
            <ul className="collection-quick-result-list">
              {entryResults.map((entry) => {
                const inDeck = presentIdsSet.has(entry.id);
                const coveredRef = coveredByEarlier[entry.id];
                const isRowPending = pendingEntryIds.has(entry.id);
                const isActive =
                  activeOption?.type === "entry" && activeOption.entry.id === entry.id;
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
                  <li key={entry.id}>
                    <EntryRow
                      density="compact"
                      align="center"
                      active={isActive}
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
                            {t("collections:quick_add.covered_in", { title: coveredRef.title })}
                          </span>
                        ) : undefined
                      }
                      subtitle={previewCopy.readingsText || undefined}
                      subtitleLang={previewCopy.readingsText ? "ja" : undefined}
                      trailingSlot={
                        inDeck ? (
                          <span className="collection-in-deck-pill">
                            <Icon name="check" className="icon-sm" />
                            <span>{t("collections:actions.added_in_deck")}</span>
                          </span>
                        ) : (
                          <button
                            type="button"
                            className="btn btn-secondary"
                            disabled={isRowPending}
                            aria-busy={isRowPending || undefined}
                            onClick={() =>
                              addMutation.mutate({
                                entryIds: [entry.id],
                                label: displayLabel,
                              })
                            }
                          >
                            <Icon name="plus" className="icon-sm" />
                            <span>{t("collections:actions.add")}</span>
                          </button>
                        )
                      }
                    />
                  </li>
                );
              })}
            </ul>
          )}

          {deckResults.length > 0 && canNestChild && (
            <ul className="collection-quick-result-list">
              {deckResults.map((deck) => {
                const isOwner = Boolean(currentUserId && deck.owner.id === currentUserId);
                const isPending = pendingDeckIds.has(deck.id);
                return (
                  <li key={deck.id}>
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
                        <div className="collection-inline-actions">
                          {isOwner && (
                            <button
                              type="button"
                              className="btn btn-secondary"
                              disabled={isPending}
                              onClick={() =>
                                attachChildMutation.mutate({
                                  sourceCollectionId: deck.id,
                                  mode: "move",
                                  title: deck.title,
                                })
                              }
                            >
                              {t("collections:actions.move_here")}
                            </button>
                          )}
                          <button
                            type="button"
                            className="btn btn-secondary"
                            disabled={isPending}
                            onClick={() =>
                              attachChildMutation.mutate({
                                sourceCollectionId: deck.id,
                                mode: "clone",
                                title: deck.title,
                              })
                            }
                          >
                            {t("collections:actions.clone_here")}
                          </button>
                        </div>
                      }
                    />
                  </li>
                );
              })}
            </ul>
          )}

          {canNestChild && (scope === "all" || scope === "decks") && activeQuery.length > 0 && (
            <EntryRow
              as="button"
              density="compact"
              align="center"
              active={activeOption?.type === "create_deck"}
              disabled={createInlineDeckMutation.isPending}
              emblem={
                <span className="entry-row-deck-frame">
                  <Icon name="plus" className="icon-sm" />
                </span>
              }
              title={t("collections:decks_tree.create_inline", { query: activeQuery })}
              onClick={() => createInlineDeckMutation.mutate(activeQuery)}
            />
          )}

          {!isSearching &&
            entryResults.length === 0 &&
            deckResults.length === 0 &&
            !(canNestChild && (scope === "all" || scope === "decks")) && (
              <p className="field-hint">{t("collections:quick_add.no_matches")}</p>
            )}
        </div>
      )}
    </div>
  );
}
