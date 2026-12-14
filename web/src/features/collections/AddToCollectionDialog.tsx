import "./collections.css";
import type { IncludeComponentsMode, OverlayEntryKind } from "@momiji/core/api";
import {
  COLLECTION_LIMITS,
  collectionKeys,
  formatAddItemsOutcome,
  INCLUDE_COMPONENTS_MODES,
} from "@momiji/core/collections";
import { isImeComposingEvent } from "@momiji/core/shortcuts";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useEffect, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { apiClient } from "../../lib/api";
import { FormField, Icon, ModalDialog, Popover, useToast } from "../../ui";
import { OverlayErrorBanner } from "../overlays/OverlayErrorBanner";
import { getCollectionFieldErrorText } from "./CollectionFieldError";
import { type EditableDeckNode, useEditableDeckTree } from "./deckTree";
import { formatAddItemsToast, useCollectionsLocale } from "./shared";

export interface AddToCollectionDialogProps {
  open: boolean;
  onClose: () => void;
  entryId: string;
  entryKind: OverlayEntryKind;
  entryLabel: string;
}

function getDepthIndentClass(depth: number): string {
  if (depth <= 0) {
    return "";
  }
  return "collection-target-children";
}

export function AddToCollectionDialog({
  open,
  onClose,
  entryId,
  entryKind,
  entryLabel,
}: AddToCollectionDialogProps) {
  const { t } = useTranslation(["collections", "lexicon", "overlays", "common"]);
  const locale = useCollectionsLocale();
  const queryClient = useQueryClient();
  const toast = useToast();

  const editableQuery = useEditableDeckTree(open && Boolean(entryId), entryId);
  const decks = editableQuery.nodes;

  const [selectedTargetId, setSelectedTargetId] = useState<string>("");
  const [includeComponents, setIncludeComponents] = useState<IncludeComponentsMode>("none");
  const [skipEarlierItems, setSkipEarlierItems] = useState(true);
  const [note, setNote] = useState("");
  const [creatingDeck, setCreatingDeck] = useState(false);
  const [newDeckTitle, setNewDeckTitle] = useState("");

  const selectedDeck: EditableDeckNode | undefined = useMemo(
    () => decks.find((d) => d.id === selectedTargetId),
    [decks, selectedTargetId],
  );

  const applyDeckDefaults = (deck: EditableDeckNode) => {
    setSelectedTargetId(deck.id);
    setIncludeComponents(deck.effectiveSettings.defaultIncludeComponents);
    setSkipEarlierItems(deck.effectiveSettings.defaultSkipEarlierItems);
  };

  const createDeckMutation = useMutation({
    mutationFn: (title: string) =>
      apiClient.collections.create({
        title: title.trim(),
        visibility: "private",
      }),
    onSuccess: async (created) => {
      setCreatingDeck(false);
      setNewDeckTitle("");
      setSelectedTargetId(created.id);
      setIncludeComponents(created.effectiveSettings.defaultIncludeComponents);
      setSkipEarlierItems(created.effectiveSettings.defaultSkipEarlierItems);
      await queryClient.invalidateQueries({ queryKey: collectionKeys.lists() });
    },
  });

  const addItemsMutation = useMutation({
    mutationFn: () =>
      apiClient.collections.addItems(
        selectedTargetId,
        {
          entries: [{ entryId, ...(note.trim() ? { note: note.trim() } : {}) }],
          includeComponents: entryKind === "kanji" ? includeComponents : "none",
          ...(selectedDeck && selectedDeck.depth > 0 ? { skipEarlierItems } : {}),
        },
        { locale },
      ),
    onSuccess: (result) => {
      const summary = formatAddItemsOutcome(result);
      void queryClient.invalidateQueries({ queryKey: collectionKeys.lists() });
      void queryClient.invalidateQueries({ queryKey: collectionKeys.details() });
      void queryClient.invalidateQueries({ queryKey: collectionKeys.items(selectedTargetId) });
      const feedback = formatAddItemsToast(summary, entryLabel, t);
      toast.show(feedback.message, feedback.variant);
      if (summary.hasAdded) {
        onClose();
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
      setNote("");
      setIncludeComponents("none");
      setSkipEarlierItems(true);
      setCreatingDeck(false);
      setNewDeckTitle("");
    }
  }, [open, resetAddItems, resetCreateDeck]);

  useEffect(() => {
    if (!open || decks.length === 0) {
      return;
    }
    const isSelectedAvailable =
      selectedTargetId.length > 0 && decks.some((d) => d.id === selectedTargetId);
    if (isSelectedAvailable) {
      return;
    }
    if (selectedTargetId.length > 0 && (editableQuery.isPending || editableQuery.isFetching)) {
      return;
    }
    const first = decks[0];
    if (first) {
      setSelectedTargetId(first.id);
      setIncludeComponents(first.effectiveSettings.defaultIncludeComponents);
      setSkipEarlierItems(first.effectiveSettings.defaultSkipEarlierItems);
    }
  }, [decks, editableQuery.isFetching, editableQuery.isPending, open, selectedTargetId]);

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (!selectedTargetId) {
      return;
    }
    addItemsMutation.mutate();
  };

  const handleCreateDeck = () => {
    if (!newDeckTitle.trim()) {
      return;
    }
    createDeckMutation.mutate(newDeckTitle);
  };

  const busy = addItemsMutation.isPending || createDeckMutation.isPending;
  const quickTitleError = getCollectionFieldErrorText(createDeckMutation.error, "title", t);
  const noteError = getCollectionFieldErrorText(addItemsMutation.error, "note", t);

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

          {!editableQuery.isPending && decks.length === 0 && !creatingDeck && (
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
            <div className="collection-add-child-form">
              <FormField error={quickTitleError} disabled={busy}>
                <FormField.Label>{t("collections:form.title_label")}</FormField.Label>
                <FormField.Input
                  type="text"
                  maxLength={COLLECTION_LIMITS.maxTitle}
                  placeholder={t("collections:form.title_placeholder")}
                  value={newDeckTitle}
                  onChange={(event) => setNewDeckTitle(event.target.value)}
                  onClear={() => setNewDeckTitle("")}
                  onKeyDown={(event) => {
                    if (isImeComposingEvent(event.nativeEvent)) {
                      event.preventDefault();
                      return;
                    }
                    if (event.key === "Enter") {
                      event.preventDefault();
                      handleCreateDeck();
                    }
                  }}
                />
                <FormField.Error />
              </FormField>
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

          {decks.length > 0 && (
            <div className="momiji-field">
              <span className="field-label">{t("collections:add_dialog.select_collection")}</span>
              <ul className="collection-dialog-target-list">
                {decks.map((deck) => {
                  const isSelected = selectedTargetId === deck.id;
                  return (
                    <li key={deck.id} className={getDepthIndentClass(deck.depth)}>
                      <button
                        type="button"
                        className="collection-target-btn"
                        aria-pressed={isSelected}
                        onClick={() => applyDeckDefaults(deck)}
                      >
                        <span>
                          {deck.title}{" "}
                          <span className="collection-tabular-meta">
                            ({t("collections:counts.items", { count: deck.itemCount })})
                          </span>
                        </span>
                        {deck.containsEntry && deck.depth === 0 && (
                          <span className="badge">
                            {t("collections:items.already_in_collection")}
                          </span>
                        )}
                      </button>
                    </li>
                  );
                })}
              </ul>
            </div>
          )}

          {entryKind === "kanji" && (
            <div className="collection-inline-actions">
              <Popover align="start">
                <Popover.Trigger className="btn btn-secondary" disabled={busy}>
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
                  )}
                </Popover.Content>
              </Popover>
            </div>
          )}

          {selectedDeck && selectedDeck.depth > 0 && (
            <label className="check-row">
              <input
                type="checkbox"
                checked={skipEarlierItems}
                disabled={busy}
                onChange={(event) => setSkipEarlierItems(event.target.checked)}
              />
              <span>{t("collections:add_dialog.skip_earlier_items")}</span>
            </label>
          )}

          <FormField error={noteError} disabled={busy}>
            <FormField.Label>{t("collections:add_dialog.note_label")}</FormField.Label>
            <FormField.Input
              type="text"
              maxLength={COLLECTION_LIMITS.maxItemNote}
              placeholder={t("collections:add_dialog.note_placeholder")}
              value={note}
              onChange={(event) => setNote(event.target.value)}
              onClear={() => setNote("")}
            />
            <FormField.Error />
          </FormField>

          {addItemsMutation.isError && (
            <OverlayErrorBanner
              error={addItemsMutation.error}
              namespace="collections"
              highlightedFields={["note"]}
            />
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
