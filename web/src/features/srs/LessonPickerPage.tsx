import "./srs.css";
import type { OverlayEntryKind, SRSLessonCandidateEntryDTO } from "@momiji/core/api";
import { srsKeys } from "@momiji/core/srs";
import { useDebouncedSearch, useLocale } from "@momiji/react";
import {
  useCreateSRSLessonSessionMutation,
  useSRSLessonCandidatesQuery,
  useSRSSettingsQuery,
  useTriageSRSLessonsMutation,
  useUpdateSRSSettingsMutation,
} from "@momiji/react/srs";
import { useQueryClient } from "@tanstack/react-query";
import { useCallback, useEffect, useId, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { useNavigate, useSearchParams } from "react-router";
import { apiClient } from "../../lib/api";
import { useDocumentTitle } from "../../lib/useDocumentTitle";
import {
  ApiErrorBanner,
  Button,
  EmptyState,
  EntityStamp,
  FormField,
  Icon,
  IconButton,
  PageHeader,
  SegmentedControl,
  type SegmentedControlOption,
  useToast,
} from "../../ui";
import { LockedPrereqDialog } from "./LockedPrereqDialog";

const EMPTY_ENTRIES: SRSLessonCandidateEntryDTO[] = [];
const GROUP_ORDER: readonly OverlayEntryKind[] = ["radical", "kanji", "vocab"];
const MIN_BATCH_BUDGET = 4;
const MAX_BATCH_BUDGET = 30;
const DEFAULT_BATCH_BUDGET = 10;
const MAX_SESSION_ENTRIES = 30;

function matchesFilter(entry: SRSLessonCandidateEntryDTO, query: string): boolean {
  if (!query) {
    return true;
  }
  const normalized = query.toLowerCase();
  return (
    entry.display.toLowerCase().includes(normalized) ||
    entry.primaryMeaning.toLowerCase().includes(normalized)
  );
}

/**
 * Optional WaniKani-style grouped Lesson Picker:
 * `--entity-tint` squircle tiles grouped `Radicals → Kanji → Vocab`, search + type filters,
 * `Show locked (N)` toggle with prerequisite `<dialog>` bypass, `Batch size` stepper
 * (`Save as default`), sticky bottom selection bar with discrete proportional facet meter,
 * and Undoable `Already know` / `Skip` triage actions.
 */
export function LessonPickerPage() {
  const { t } = useTranslation(["srs", "common"]);
  const locale = useLocale();
  const navigate = useNavigate();
  const toast = useToast();
  const queryClient = useQueryClient();
  const [searchParams] = useSearchParams();
  const headingId = useId();

  const collectionId = searchParams.get("collectionId") || undefined;

  useDocumentTitle(t("srs:meta.picker_title"));

  const settingsQuery = useSRSSettingsQuery();
  const updateSettingsMutation = useUpdateSRSSettingsMutation();
  const triageMutation = useTriageSRSLessonsMutation();
  const createSessionMutation = useCreateSRSLessonSessionMutation();

  const [batchBudget, setBatchBudget] = useState<number>(DEFAULT_BATCH_BUDGET);
  const [showLocked, setShowLocked] = useState(false);
  const [kindFilter, setKindFilter] = useState<"" | OverlayEntryKind>("");
  const [debouncedQuery, setDebouncedQuery] = useState<string | undefined>(undefined);
  const [selectedIds, setSelectedIds] = useState<ReadonlySet<string>>(() => new Set());
  const [bypassedIds, setBypassedIds] = useState<ReadonlySet<string>>(() => new Set());
  const [inspectLockedEntry, setInspectLockedEntry] = useState<SRSLessonCandidateEntryDTO | null>(
    null,
  );
  const [undoError, setUndoError] = useState<unknown>(null);

  const syncedSettingsBudgetRef = useRef(false);
  const seededSelectionRef = useRef(false);
  const reseedOnBudgetChangeRef = useRef(false);

  const search = useDebouncedSearch(
    debouncedQuery,
    useCallback((nextQ) => {
      setDebouncedQuery(nextQ);
    }, []),
  );

  useEffect(() => {
    const budget = settingsQuery.data?.defaultLessonFacetBudget;
    if (typeof budget === "number" && !syncedSettingsBudgetRef.current) {
      syncedSettingsBudgetRef.current = true;
      setBatchBudget(Math.min(MAX_BATCH_BUDGET, Math.max(MIN_BATCH_BUDGET, budget)));
    }
  }, [settingsQuery.data?.defaultLessonFacetBudget]);

  const candidatesQuery = useSRSLessonCandidatesQuery({
    ...(collectionId ? { collectionId } : {}),
    facetBudget: batchBudget,
    includeLocked: showLocked,
    locale,
  });

  const recommendedBatch = candidatesQuery.data?.recommendedBatch ?? EMPTY_ENTRIES;
  const lockedEntries = candidatesQuery.data?.lockedEntries ?? EMPTY_ENTRIES;
  const lockedEntryCount = candidatesQuery.data?.lockedEntryCount ?? 0;

  useEffect(() => {
    if (!candidatesQuery.data) {
      return;
    }
    if (!seededSelectionRef.current || reseedOnBudgetChangeRef.current) {
      seededSelectionRef.current = true;
      reseedOnBudgetChangeRef.current = false;
      setSelectedIds(new Set(recommendedBatch.map((entry) => entry.entryId)));
      return;
    }
    const available = new Set<string>();
    for (const entry of recommendedBatch) {
      available.add(entry.entryId);
    }
    for (const entry of lockedEntries) {
      available.add(entry.entryId);
    }
    setSelectedIds((prev) => {
      let changed = false;
      const next = new Set<string>();
      for (const id of prev) {
        if (available.has(id)) {
          next.add(id);
        } else {
          changed = true;
        }
      }
      return changed ? next : prev;
    });
  }, [candidatesQuery.data, lockedEntries, recommendedBatch]);

  const allLoadedEntries = useMemo(() => {
    const byId = new Map<string, SRSLessonCandidateEntryDTO>();
    for (const entry of recommendedBatch) {
      byId.set(entry.entryId, entry);
    }
    for (const entry of lockedEntries) {
      if (!byId.has(entry.entryId)) {
        byId.set(entry.entryId, entry);
      }
    }
    return [...byId.values()];
  }, [lockedEntries, recommendedBatch]);

  const entryById = useMemo(() => {
    const map = new Map<string, SRSLessonCandidateEntryDTO>();
    for (const entry of allLoadedEntries) {
      map.set(entry.entryId, entry);
    }
    return map;
  }, [allLoadedEntries]);

  const visibleEntries = useMemo(() => {
    const trimmed = debouncedQuery?.trim() ?? "";
    return allLoadedEntries.filter((entry) => {
      if (kindFilter && entry.entryKind !== kindFilter) {
        return false;
      }
      if (!showLocked && entry.locked && !bypassedIds.has(entry.entryId)) {
        return false;
      }
      return matchesFilter(entry, trimmed);
    });
  }, [allLoadedEntries, bypassedIds, debouncedQuery, kindFilter, showLocked]);

  const groupedEntries = useMemo(() => {
    return GROUP_ORDER.map((kind) => ({
      kind,
      entries: visibleEntries.filter((entry) => entry.entryKind === kind),
    })).filter((group) => group.entries.length > 0);
  }, [visibleEntries]);

  const selectedEntries = useMemo(() => {
    const list: SRSLessonCandidateEntryDTO[] = [];
    for (const id of selectedIds) {
      const entry = entryById.get(id);
      if (entry) {
        list.push(entry);
      }
    }
    return list;
  }, [entryById, selectedIds]);

  const selectedFacetCount = useMemo(
    () => selectedEntries.reduce((sum, entry) => sum + entry.facets.length, 0),
    [selectedEntries],
  );

  const meterSegments = useMemo(() => {
    const segments: Array<{ key: string; entity?: OverlayEntryKind; empty?: boolean }> = [];
    let index = 0;
    for (const entry of selectedEntries) {
      for (const facet of entry.facets) {
        segments.push({ key: `${entry.entryId}:${facet.facetKey}`, entity: entry.entryKind });
        index++;
      }
    }
    while (index < batchBudget) {
      segments.push({ key: `empty:${index}`, empty: true });
      index++;
    }
    return segments;
  }, [batchBudget, selectedEntries]);

  const kindOptions = useMemo<readonly SegmentedControlOption<"" | OverlayEntryKind>[]>(
    () => [
      { value: "", label: t("srs:picker.filter_all") },
      { value: "radical", label: t("srs:picker.filter_radical") },
      { value: "kanji", label: t("srs:picker.filter_kanji") },
      { value: "vocab", label: t("srs:picker.filter_vocab") },
    ],
    [t],
  );

  const handleBatchStep = (delta: number) => {
    const next = Math.min(MAX_BATCH_BUDGET, Math.max(MIN_BATCH_BUDGET, batchBudget + delta));
    if (next === batchBudget) {
      return;
    }
    reseedOnBudgetChangeRef.current = true;
    setBatchBudget(next);
  };

  const handleSaveDefaultBudget = async () => {
    try {
      await updateSettingsMutation.mutateAsync({ defaultLessonFacetBudget: batchBudget });
      toast.show(t("srs:picker.saved_default_toast", { count: batchBudget }), "success");
    } catch {
      // Error surfaced inline via ApiErrorBanner
    }
  };

  const toggleEntry = (entry: SRSLessonCandidateEntryDTO) => {
    if (entry.locked && !bypassedIds.has(entry.entryId)) {
      setInspectLockedEntry(entry);
      return;
    }
    setSelectedIds((prev) => {
      const next = new Set(prev);
      if (next.has(entry.entryId)) {
        next.delete(entry.entryId);
      } else {
        next.add(entry.entryId);
      }
      return next;
    });
  };

  const handleBypassLock = (entry: SRSLessonCandidateEntryDTO) => {
    setBypassedIds((prev) => {
      const next = new Set(prev);
      next.add(entry.entryId);
      return next;
    });
    setSelectedIds((prev) => {
      const next = new Set(prev);
      next.add(entry.entryId);
      return next;
    });
  };

  const handleToggleGroup = (entries: readonly SRSLessonCandidateEntryDTO[]) => {
    const selectable = entries.filter((entry) => !entry.locked || bypassedIds.has(entry.entryId));
    if (selectable.length === 0) {
      return;
    }
    const allSelected = selectable.every((entry) => selectedIds.has(entry.entryId));
    setSelectedIds((prev) => {
      const next = new Set(prev);
      for (const entry of selectable) {
        if (allSelected) {
          next.delete(entry.entryId);
        } else {
          next.add(entry.entryId);
        }
      }
      return next;
    });
  };

  const handleStartLesson = async () => {
    if (selectedIds.size === 0 || selectedIds.size > MAX_SESSION_ENTRIES) {
      return;
    }
    try {
      const created = await createSessionMutation.mutateAsync({
        ...(collectionId ? { collectionId } : {}),
        entryIds: [...selectedIds],
      });
      void navigate(`/srs/lessons/${encodeURIComponent(created.id)}`);
    } catch {
      // Error surfaced inline via ApiErrorBanner
    }
  };

  const handleUndoTriage = useCallback(
    async (
      action: "mark_known" | "suspend",
      triagedEntryIds: string[],
      triagedPairs: ReadonlySet<string>,
    ) => {
      setUndoError(null);
      try {
        const status = action === "mark_known" ? "known" : "suspended";
        const toRestore: string[] = [];
        const matchedPairs = new Set<string>();
        let cursor: string | undefined;

        for (let page = 0; page < 20; page++) {
          const list = await apiClient.srs.listCards({
            status,
            limit: 50,
            ...(cursor ? { cursor } : {}),
          });
          for (const card of list.items) {
            const pairKey = `${card.entryId}:${card.facetKey}`;
            if (!card.graduated && triagedPairs.has(pairKey) && !matchedPairs.has(pairKey)) {
              matchedPairs.add(pairKey);
              toRestore.push(card.cardId);
            }
          }
          if (!list.nextCursor || matchedPairs.size >= triagedPairs.size) {
            break;
          }
          cursor = list.nextCursor;
        }

        await Promise.all(
          toRestore.map((cardId) => apiClient.srs.updateCard(cardId, { action: "unsuspend" })),
        );
        void queryClient.invalidateQueries({ queryKey: srsKeys.cardsRoot() });
        void queryClient.invalidateQueries({ queryKey: srsKeys.summary() });
        void queryClient.invalidateQueries({ queryKey: srsKeys.deckSummaries() });
        void queryClient.invalidateQueries({ queryKey: srsKeys.lessonCandidatesRoot() });
        void queryClient.invalidateQueries({ queryKey: srsKeys.reviewQueues() });
        setSelectedIds((prev) => {
          const next = new Set(prev);
          for (const id of triagedEntryIds) {
            next.add(id);
          }
          return next;
        });
      } catch (err) {
        setUndoError(err);
      }
    },
    [queryClient],
  );

  const handleTriage = async (action: "mark_known" | "suspend") => {
    if (selectedEntries.length === 0 || triageMutation.isPending) {
      return;
    }
    const triagedEntryIds = selectedEntries.map((entry) => entry.entryId);
    const triagedPairs = new Set<string>();
    const items = selectedEntries.map((entry) => {
      const facetKeys = entry.facets.map((facet) => {
        triagedPairs.add(`${entry.entryId}:${facet.facetKey}`);
        return facet.facetKey;
      });
      return { entryId: entry.entryId, facetKeys };
    });
    try {
      await triageMutation.mutateAsync({
        ...(collectionId ? { collectionId } : {}),
        items,
        action,
      });
      setSelectedIds((prev) => {
        const next = new Set(prev);
        for (const id of triagedEntryIds) {
          next.delete(id);
        }
        return next;
      });
      const message =
        action === "mark_known"
          ? t("srs:picker.marked_known", { count: triagedEntryIds.length })
          : t("srs:picker.skipped", { count: triagedEntryIds.length });
      toast.show(message, "success", {
        action: {
          label: t("srs:picker.undo"),
          onClick: () => void handleUndoTriage(action, triagedEntryIds, triagedPairs),
        },
      });
    } catch {
      // Error surfaced inline via ApiErrorBanner
    }
  };

  const backLinkTo = collectionId ? `/decks/${encodeURIComponent(collectionId)}` : "/";
  const backLinkLabel = t("srs:intro.back_home");
  const isInitialLoading = candidatesQuery.isPending && !candidatesQuery.data;
  const savedBudget = settingsQuery.data?.defaultLessonFacetBudget;
  const canSaveDefault = savedBudget !== undefined && savedBudget !== batchBudget;
  const hasSelection = selectedEntries.length > 0;

  return (
    <section className="srs-picker-shell" aria-labelledby={headingId}>
      <div className="srs-picker-header">
        <PageHeader
          backLink={{ to: backLinkTo, label: backLinkLabel }}
          title={t("srs:picker.title")}
          titleId={headingId}
          divider
        />

        <div className="srs-picker-controls">
          <FormField as="search" className="srs-picker-search">
            <FormField.Label className="visually-hidden">
              {t("srs:picker.filter_label")}
            </FormField.Label>
            <FormField.Input
              type="search"
              startIcon="search"
              placeholder={t("srs:picker.filter_placeholder")}
              autoComplete="off"
              value={search.inputValue}
              onChange={(event) => search.handleChange(event.target.value)}
              onClear={search.clear}
              clearLabel={t("common:spotlight.clear_search")}
              onCompositionStart={search.handleCompositionStart}
              onCompositionEnd={(event) => search.handleCompositionEnd(event.currentTarget.value)}
            />
          </FormField>

          <SegmentedControl
            mode="toggle"
            size="sm"
            ariaLabel={t("srs:picker.filter_group_label")}
            value={kindFilter}
            options={kindOptions}
            onChange={setKindFilter}
          />

          <label className="srs-check-item">
            <input
              type="checkbox"
              checked={showLocked}
              onChange={(event) => setShowLocked(event.target.checked)}
            />
            <span>{t("srs:picker.show_locked", { count: lockedEntryCount })}</span>
          </label>

          <div className="srs-picker-budget">
            <span className="srs-picker-budget-label">{t("srs:picker.batch_size")}</span>
            <div className="srs-stepper">
              <IconButton
                icon="minus"
                variant="secondary"
                iconSize="sm"
                aria-label={t("srs:picker.decrease_batch")}
                disabled={batchBudget <= MIN_BATCH_BUDGET}
                onClick={() => handleBatchStep(-1)}
              />
              <span className="srs-stepper-val">{batchBudget}</span>
              <IconButton
                icon="plus"
                variant="secondary"
                iconSize="sm"
                aria-label={t("srs:picker.increase_batch")}
                disabled={batchBudget >= MAX_BATCH_BUDGET}
                onClick={() => handleBatchStep(1)}
              />
            </div>
            {canSaveDefault && (
              <Button
                variant="ghost"
                size="sm"
                disabled={updateSettingsMutation.isPending}
                onClick={() => void handleSaveDefaultBudget()}
              >
                {t("srs:picker.save_default")}
              </Button>
            )}
          </div>
        </div>
      </div>

      {candidatesQuery.isError && <ApiErrorBanner error={candidatesQuery.error} namespace="srs" />}
      {updateSettingsMutation.isError && (
        <ApiErrorBanner error={updateSettingsMutation.error} namespace="srs" />
      )}
      {triageMutation.isError && <ApiErrorBanner error={triageMutation.error} namespace="srs" />}
      {createSessionMutation.isError && (
        <ApiErrorBanner error={createSessionMutation.error} namespace="srs" />
      )}
      {undoError !== null && <ApiErrorBanner error={undoError} namespace="srs" />}

      {isInitialLoading ? (
        <p className="loading-indicator" role="status">
          {t("srs:home.loading")}
        </p>
      ) : allLoadedEntries.length === 0 ? (
        <EmptyState density="compact" title={t("srs:picker.no_candidates")} />
      ) : groupedEntries.length === 0 ? (
        <EmptyState density="compact" title={t("srs:picker.empty")} />
      ) : (
        groupedEntries.map(({ kind, entries }) => {
          const selectable = entries.filter(
            (entry) => !entry.locked || bypassedIds.has(entry.entryId),
          );
          const allSelected =
            selectable.length > 0 && selectable.every((entry) => selectedIds.has(entry.entryId));
          const groupTitle = t(`srs:picker.group_${kind}`);

          return (
            <section key={kind} className="srs-picker-group" aria-label={groupTitle}>
              <div className="srs-picker-group-head">
                <h2 className="srs-picker-group-title">
                  <EntityStamp kind={kind} size="sm" decorative />
                  <span>{groupTitle}</span>
                  <span className="srs-picker-group-count">({entries.length})</span>
                </h2>
                {selectable.length > 0 && (
                  <Button variant="ghost" size="sm" onClick={() => handleToggleGroup(entries)}>
                    {allSelected ? t("srs:picker.clear_group") : t("srs:picker.select_all")}
                  </Button>
                )}
              </div>

              <ul className="srs-tile-grid">
                {entries.map((entry) => {
                  const isLockedTile = entry.locked && !bypassedIds.has(entry.entryId);
                  const isSelected = selectedIds.has(entry.entryId);
                  const facetCount = entry.facets.length;

                  return (
                    <li key={entry.entryId}>
                      <button
                        type="button"
                        className="srs-tile"
                        data-entity={entry.entryKind}
                        data-locked={isLockedTile ? "true" : undefined}
                        aria-pressed={isLockedTile ? undefined : isSelected}
                        aria-label={
                          isLockedTile
                            ? t("srs:picker.locked_aria", {
                                display: entry.display,
                                meaning: entry.primaryMeaning,
                              })
                            : undefined
                        }
                        onClick={() => toggleEntry(entry)}
                      >
                        {!isLockedTile && isSelected && (
                          <span className="srs-tile-check" aria-hidden="true">
                            <Icon name="check" />
                          </span>
                        )}
                        {isLockedTile ? (
                          <Icon name="lock" className="srs-tile-lock" />
                        ) : (
                          facetCount > 1 && (
                            <span className="srs-tile-badge">
                              {t("srs:picker.facet_badge", { count: facetCount })}
                            </span>
                          )
                        )}
                        <span className="srs-tile-glyph" lang="ja">
                          {entry.display}
                        </span>
                        <span className="srs-tile-gloss">{entry.primaryMeaning}</span>
                      </button>
                    </li>
                  );
                })}
              </ul>
            </section>
          );
        })
      )}

      <div className="srs-picker-bar">
        <div className="srs-picker-bar-inner">
          <div className="srs-picker-summary">
            <p className="srs-picker-count srs-mono">
              {t("srs:picker.selected_summary", {
                selected: selectedEntries.length,
                facets: selectedFacetCount,
                budget: batchBudget,
              })}
            </p>
            <div className="srs-facet-meter" aria-hidden="true">
              {meterSegments.map((seg) => (
                <span
                  key={seg.key}
                  className="srs-meter-seg"
                  data-entity={seg.entity}
                  data-empty={seg.empty ? "true" : undefined}
                />
              ))}
            </div>
          </div>

          <div className="srs-picker-actions">
            <Button
              variant="ghost"
              size="sm"
              disabled={!hasSelection}
              onClick={() => setSelectedIds(new Set())}
            >
              {t("srs:picker.clear")}
            </Button>
            <Button
              variant="secondary"
              size="sm"
              disabled={!hasSelection || triageMutation.isPending}
              onClick={() => void handleTriage("suspend")}
            >
              {t("srs:picker.skip")}
            </Button>
            <Button
              variant="secondary"
              size="sm"
              disabled={!hasSelection || triageMutation.isPending}
              onClick={() => void handleTriage("mark_known")}
            >
              {t("srs:picker.already_know")}
            </Button>
            <Button
              variant="primary"
              disabled={
                !hasSelection ||
                selectedEntries.length > MAX_SESSION_ENTRIES ||
                createSessionMutation.isPending
              }
              aria-busy={createSessionMutation.isPending || undefined}
              onClick={() => void handleStartLesson()}
            >
              {t("srs:picker.start_lesson", { count: selectedFacetCount })}
            </Button>
          </div>
        </div>
      </div>

      <LockedPrereqDialog
        entry={inspectLockedEntry}
        onClose={() => setInspectLockedEntry(null)}
        onBypass={handleBypassLock}
      />
    </section>
  );
}
