import "./collections.css";
import type {
  CollectionSummaryDTO,
  IncludeComponentsMode,
  OverlayEntryKind,
} from "@momiji/core/api";
import {
  type AddItemsOutcomeSummary,
  COLLECTION_LIMITS,
  collectionKeys,
  formatAddItemsOutcome,
  INCLUDE_COMPONENTS_MODES,
  toCollectionListParams,
} from "@momiji/core/collections";
import { isImeComposingEvent } from "@momiji/core/shortcuts";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useEffect, useId, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { apiClient } from "../../lib/api";
import {
  Icon,
  ModalDialog,
  SegmentedControl,
  type SegmentedControlOption,
  useToast,
} from "../../ui";
import { OverlayErrorBanner } from "../overlays/OverlayErrorBanner";
import { CollectionFieldError, hasCollectionFieldError } from "./CollectionFieldError";
import { useCollectionsLocale } from "./shared";

const EMPTY_COLLECTIONS: readonly CollectionSummaryDTO[] = [];

export interface AddToCollectionDialogProps {
  open: boolean;
  onClose: () => void;
  entryId: string;
  entryKind: OverlayEntryKind;
  entryLabel: string;
}

export function AddToCollectionDialog({
  open,
  onClose,
  entryId,
  entryKind,
  entryLabel,
}: AddToCollectionDialogProps) {
  const { t } = useTranslation(["collections", "common"]);
  const locale = useCollectionsLocale();
  const queryClient = useQueryClient();
  const toast = useToast();

  const includeCompLabelId = useId();
  const noteId = useId();
  const noteErrId = useId();
  const quickTitleId = useId();
  const quickTitleErrId = useId();

  const listParams = useMemo(
    () =>
      toCollectionListParams(
        {},
        {
          editableOnly: true,
          includeUnits: true,
          containsEntryId: entryId,
          limit: 50,
        },
      ),
    [entryId],
  );

  const editableQuery = useQuery({
    queryKey: collectionKeys.list(listParams),
    enabled: open && Boolean(entryId),
    queryFn: ({ signal }) => apiClient.collections.list(listParams, { signal }),
  });

  const collections = editableQuery.data?.items ?? EMPTY_COLLECTIONS;

  const [selectedTargetId, setSelectedTargetId] = useState<string>("");
  const [selectedIsUnit, setSelectedIsUnit] = useState(false);
  const [includeComponents, setIncludeComponents] = useState<IncludeComponentsMode>("none");
  const [skipEarlierUnits, setSkipEarlierUnits] = useState(true);
  const [note, setNote] = useState("");
  const [outcome, setOutcome] = useState<AddItemsOutcomeSummary | null>(null);
  const [creatingDeck, setCreatingDeck] = useState(false);
  const [newDeckTitle, setNewDeckTitle] = useState("");

  const createDeckMutation = useMutation({
    mutationFn: (title: string) =>
      apiClient.collections.create({
        kind: "deck",
        title: title.trim(),
        visibility: "private",
      }),
    onSuccess: async (created) => {
      setCreatingDeck(false);
      setNewDeckTitle("");
      setSelectedTargetId(created.id);
      setSelectedIsUnit(false);
      await queryClient.invalidateQueries({ queryKey: collectionKeys.lists() });
    },
  });

  const addItemsMutation = useMutation({
    mutationFn: () =>
      apiClient.collections.addItems(
        selectedTargetId,
        {
          entries: [{ entryId, ...(note.trim() ? { note: note.trim() } : {}) }],
          includeComponents,
          ...(selectedIsUnit ? { skipEarlierUnits } : {}),
        },
        { locale },
      ),
    onSuccess: (result) => {
      const summary = formatAddItemsOutcome(result);
      setOutcome(summary);
      void queryClient.invalidateQueries({ queryKey: collectionKeys.lists() });
      void queryClient.invalidateQueries({ queryKey: collectionKeys.details() });
      void queryClient.invalidateQueries({ queryKey: collectionKeys.items(selectedTargetId) });
      if (summary.hasAdded) {
        toast.show(
          summary.componentAddedCount > 0
            ? t("collections:outcome.added_with_components", {
                count: summary.addedCount,
                components: summary.componentAddedCount,
              })
            : t("collections:outcome.added", { count: summary.addedCount }),
          "success",
        );
      }
    },
  });

  const resetCreateDeck = createDeckMutation.reset;
  const resetAddItems = addItemsMutation.reset;
  const wasOpenRef = useRef(open);

  useEffect(() => {
    const wasOpen = wasOpenRef.current;
    wasOpenRef.current = open;
    if (wasOpen && !open) {
      resetCreateDeck();
      resetAddItems();
      setSelectedTargetId("");
      setSelectedIsUnit(false);
      setOutcome(null);
      setNote("");
      setIncludeComponents("none");
      setSkipEarlierUnits(true);
      setCreatingDeck(false);
      setNewDeckTitle("");
    }
  }, [open, resetAddItems, resetCreateDeck]);

  useEffect(() => {
    if (!open) {
      return;
    }
    const isSelectedAvailable =
      selectedTargetId.length > 0 &&
      collections.some(
        (col) =>
          (col.kind === "deck" && col.id === selectedTargetId) ||
          (col.kind === "course" && col.units.some((unit) => unit.id === selectedTargetId)),
      );
    if (isSelectedAvailable) {
      return;
    }
    if (selectedTargetId.length > 0 && (editableQuery.isPending || editableQuery.isFetching)) {
      return;
    }
    let nextTargetId = "";
    let nextIsUnit = false;
    for (const col of collections) {
      if (col.kind === "deck") {
        nextTargetId = col.id;
        nextIsUnit = false;
        break;
      }
      if (col.kind === "course" && col.units.length > 0) {
        const firstUnit = col.units[0];
        if (firstUnit) {
          nextTargetId = firstUnit.id;
          nextIsUnit = true;
          break;
        }
      }
    }
    if (nextTargetId !== selectedTargetId) {
      setSelectedTargetId(nextTargetId);
      setSelectedIsUnit(nextIsUnit);
      if (nextIsUnit) {
        setSkipEarlierUnits(true);
      }
    }
  }, [collections, editableQuery.isFetching, editableQuery.isPending, open, selectedTargetId]);

  const includeCompOptions = useMemo<readonly SegmentedControlOption<IncludeComponentsMode>[]>(
    () =>
      INCLUDE_COMPONENTS_MODES.map((mode) => ({
        value: mode,
        label: t(`collections:add_dialog.include_${mode}`),
      })),
    [t],
  );

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (!selectedTargetId) {
      return;
    }
    setOutcome(null);
    addItemsMutation.mutate();
  };

  const handleCreateDeck = () => {
    if (!newDeckTitle.trim()) {
      return;
    }
    createDeckMutation.mutate(newDeckTitle);
  };

  const busy = addItemsMutation.isPending || createDeckMutation.isPending;
  const hasQuickTitleErr = hasCollectionFieldError(createDeckMutation.error, "title");
  const hasNoteErr = hasCollectionFieldError(addItemsMutation.error, "note");

  return (
    <ModalDialog
      open={open}
      onClose={onClose}
      busy={busy}
      size="md"
      title={t("collections:add_dialog.title")}
      description={entryLabel}
    >
      <form onSubmit={handleSubmit}>
        <ModalDialog.Body className="collection-dialog-form">
          {editableQuery.isPending && (
            <p className="loading-indicator" role="status">
              {t("collections:hub.loading")}
            </p>
          )}

          {editableQuery.isError && (
            <OverlayErrorBanner error={editableQuery.error} namespace="collections" />
          )}

          {!editableQuery.isPending && collections.length === 0 && !creatingDeck && (
            <p className="prose">{t("collections:add_dialog.empty_editable")}</p>
          )}

          {!creatingDeck ? (
            <div>
              <button
                type="button"
                className="btn btn-secondary"
                disabled={busy}
                onClick={() => {
                  createDeckMutation.reset();
                  setCreatingDeck(true);
                }}
              >
                <Icon name="plus" className="icon-sm" />
                <span>{t("collections:actions.new_collection")}</span>
              </button>
            </div>
          ) : (
            <div className="collection-add-unit-form">
              <div className="collection-field">
                <label className="collection-field-label" htmlFor={quickTitleId}>
                  {t("collections:form.title_label")}
                </label>
                <input
                  id={quickTitleId}
                  type="text"
                  className="field-control"
                  maxLength={COLLECTION_LIMITS.maxTitle}
                  placeholder={t("collections:form.title_placeholder")}
                  disabled={busy}
                  aria-invalid={hasQuickTitleErr || undefined}
                  aria-describedby={hasQuickTitleErr ? quickTitleErrId : undefined}
                  value={newDeckTitle}
                  onChange={(event) => setNewDeckTitle(event.target.value)}
                  onKeyDown={(event) => {
                    if (event.key === "Enter" && !isImeComposingEvent(event.nativeEvent)) {
                      event.preventDefault();
                      handleCreateDeck();
                    }
                  }}
                />
                <CollectionFieldError
                  id={quickTitleErrId}
                  error={createDeckMutation.error}
                  field="title"
                />
              </div>
              <OverlayErrorBanner
                error={createDeckMutation.error}
                namespace="collections"
                highlightedFields={["title"]}
              />
              <div className="collection-save-row">
                <button
                  type="button"
                  className="btn btn-primary"
                  disabled={busy || !newDeckTitle.trim()}
                  aria-busy={createDeckMutation.isPending || undefined}
                  onClick={handleCreateDeck}
                >
                  {t("collections:form.create_submit")}
                </button>
                <button
                  type="button"
                  className="btn btn-ghost"
                  disabled={busy}
                  onClick={() => {
                    createDeckMutation.reset();
                    setCreatingDeck(false);
                  }}
                >
                  {t("collections:actions.cancel")}
                </button>
              </div>
            </div>
          )}

          {collections.length > 0 && (
            <div className="collection-field">
              <span className="collection-field-label">
                {t("collections:add_dialog.select_collection")}
              </span>
              <ul className="collection-dialog-target-list">
                {collections.map((col) => {
                  if (col.kind === "deck") {
                    const isSelected = selectedTargetId === col.id;
                    return (
                      <li key={col.id} className="collection-target-group">
                        <button
                          type="button"
                          className="collection-target-btn"
                          aria-pressed={isSelected}
                          onClick={() => {
                            setSelectedTargetId(col.id);
                            setSelectedIsUnit(false);
                            setOutcome(null);
                          }}
                        >
                          <span>
                            {col.title}{" "}
                            <span className="collection-tabular-meta">
                              ({t("collections:counts.items", { count: col.itemCount })})
                            </span>
                          </span>
                          {col.containsEntry && (
                            <span className="badge">
                              {t("collections:items.already_in_collection")}
                            </span>
                          )}
                        </button>
                      </li>
                    );
                  }

                  return (
                    <li key={col.id} className="collection-target-group">
                      <div className="collection-card-top">
                        <strong>{col.title}</strong>
                        <span className="chip">{t("collections:kind.course")}</span>
                      </div>
                      {col.units.length === 0 ? (
                        <p className="loading-indicator">
                          {t("collections:add_dialog.no_units_in_course")}
                        </p>
                      ) : (
                        <ul className="collection-target-units">
                          {col.units.map((unit) => {
                            const isSelected = selectedTargetId === unit.id;
                            return (
                              <li key={unit.id}>
                                <button
                                  type="button"
                                  className="collection-target-btn"
                                  aria-pressed={isSelected}
                                  onClick={() => {
                                    setSelectedTargetId(unit.id);
                                    setSelectedIsUnit(true);
                                    setSkipEarlierUnits(true);
                                    setOutcome(null);
                                  }}
                                >
                                  <span>
                                    {t("collections:course.unit_position", {
                                      position: unit.position + 1,
                                    })}
                                    : {unit.title}
                                  </span>
                                  {unit.containsEntry && (
                                    <span className="badge">
                                      {t("collections:items.already_in_collection")}
                                    </span>
                                  )}
                                </button>
                              </li>
                            );
                          })}
                        </ul>
                      )}
                    </li>
                  );
                })}
              </ul>
            </div>
          )}

          {entryKind === "kanji" && (
            <div className="collection-field">
              <span id={includeCompLabelId} className="collection-field-label">
                {t("collections:add_dialog.include_components_label")}
              </span>
              <SegmentedControl
                mode="radio"
                ariaLabelledBy={includeCompLabelId}
                value={includeComponents}
                options={includeCompOptions}
                disabled={busy}
                onChange={setIncludeComponents}
              />
            </div>
          )}

          {selectedIsUnit && (
            <label className="check-row">
              <input
                type="checkbox"
                checked={skipEarlierUnits}
                disabled={busy}
                onChange={(event) => setSkipEarlierUnits(event.target.checked)}
              />
              <span>{t("collections:add_dialog.skip_earlier_units")}</span>
            </label>
          )}

          <div className="collection-field">
            <label className="collection-field-label" htmlFor={noteId}>
              {t("collections:add_dialog.note_label")}
            </label>
            <input
              id={noteId}
              type="text"
              className="field-control"
              maxLength={COLLECTION_LIMITS.maxItemNote}
              placeholder={t("collections:add_dialog.note_placeholder")}
              disabled={busy}
              aria-invalid={hasNoteErr || undefined}
              aria-describedby={hasNoteErr ? noteErrId : undefined}
              value={note}
              onChange={(event) => setNote(event.target.value)}
            />
            <CollectionFieldError id={noteErrId} error={addItemsMutation.error} field="note" />
          </div>

          {addItemsMutation.isError && (
            <OverlayErrorBanner
              error={addItemsMutation.error}
              namespace="collections"
              highlightedFields={["note"]}
            />
          )}

          {outcome && (
            <div className="collection-outcome-box" role="status">
              <p>
                {outcome.componentAddedCount > 0
                  ? t("collections:outcome.added_with_components", {
                      count: outcome.addedCount,
                      components: outcome.componentAddedCount,
                    })
                  : t("collections:outcome.added", { count: outcome.addedCount })}
              </p>
              {(outcome.skippedAlreadyPresentCount > 0 ||
                outcome.skippedCoveredByEarlierUnitsCount > 0) && (
                <ul className="collection-outcome-list">
                  {outcome.skippedAlreadyPresentCount > 0 && (
                    <li>
                      {t("collections:outcome.skipped_present", {
                        count: outcome.skippedAlreadyPresentCount,
                      })}
                    </li>
                  )}
                  {outcome.skippedCoveredByEarlierUnitsCount > 0 && (
                    <li>
                      {t("collections:outcome.skipped_earlier", {
                        count: outcome.skippedCoveredByEarlierUnitsCount,
                      })}{" "}
                      {outcome.distinctCoveringUnits
                        .map((u) =>
                          t("collections:items.in_unit", {
                            title: `${t("collections:course.unit_position", { position: u.position + 1 })}: ${u.title}`,
                          }),
                        )
                        .join(", ")}
                    </li>
                  )}
                </ul>
              )}
            </div>
          )}
        </ModalDialog.Body>

        <ModalDialog.Footer>
          <button type="button" className="btn btn-ghost" disabled={busy} onClick={onClose}>
            {t("collections:actions.cancel")}
          </button>
          <button
            type="submit"
            className="btn btn-primary"
            disabled={busy || !selectedTargetId}
            aria-busy={addItemsMutation.isPending || undefined}
          >
            {t("collections:actions.add")}
          </button>
        </ModalDialog.Footer>
      </form>
    </ModalDialog>
  );
}
