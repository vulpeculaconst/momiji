import type { CollectionItemDTO, KanjiMeaning, KanjiReading } from "@momiji/core/api";
import { COLLECTION_LIMITS, collectionKeys } from "@momiji/core/collections";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useEffect, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { apiClient } from "../../lib/api";
import { FormField, ModalDialog, useToast } from "../../ui";
import {
  createEmptyOverlayValue,
  EntryOverlayEditor,
  type EntryOverlayValue,
  editorValueToPutCollectionOverlay,
  OverlayErrorBanner,
  overlayDtoToEditorValue,
} from "../overlays";
import type { EntryOverlayEditorHandle } from "../overlays/EntryOverlayEditor";
import { getCollectionFieldErrorText } from "./CollectionFieldError";
import { useEditableDeckTree } from "./deckTree";
import type { useCollectionsLocale } from "./shared";

export function CreateChildDeckDialog({
  open,
  onClose,
  parentId,
}: {
  open: boolean;
  onClose: () => void;
  parentId: string;
}) {
  const { t } = useTranslation(["collections", "common"]);
  const queryClient = useQueryClient();
  const toast = useToast();
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");

  const createChildMutation = useMutation({
    mutationFn: () =>
      apiClient.collections.createChild(parentId, {
        title: title.trim(),
        description: description.trim() || undefined,
      }),
    onSuccess: async (created) => {
      toast.show(
        t("collections:decks_tree.created_child_toast", { title: created.title }),
        "success",
      );
      await queryClient.invalidateQueries({ queryKey: collectionKeys.detail(parentId) });
      await queryClient.invalidateQueries({ queryKey: collectionKeys.lists() });
      onClose();
    },
  });

  const resetMutation = createChildMutation.reset;
  const wasOpenRef = useRef(open);
  useEffect(() => {
    const wasOpen = wasOpenRef.current;
    wasOpenRef.current = open;
    if (wasOpen && !open) {
      resetMutation();
      setTitle("");
      setDescription("");
    }
  }, [open, resetMutation]);

  const titleError = getCollectionFieldErrorText(createChildMutation.error, "title", t);
  const descError = getCollectionFieldErrorText(createChildMutation.error, "description", t);

  return (
    <ModalDialog
      open={open}
      onClose={onClose}
      busy={createChildMutation.isPending}
      size="sm"
      title={t("collections:form.create_child_title")}
    >
      <form
        onSubmit={(event: FormEvent<HTMLFormElement>) => {
          event.preventDefault();
          if (title.trim()) {
            createChildMutation.mutate();
          }
        }}
      >
        <ModalDialog.Body className="collection-dialog-form">
          <FormField error={titleError} disabled={createChildMutation.isPending}>
            <FormField.Label>{t("collections:form.title_label")}</FormField.Label>
            <FormField.Input
              type="text"
              maxLength={COLLECTION_LIMITS.maxTitle}
              placeholder={t("collections:form.title_placeholder")}
              required
              value={title}
              onChange={(event) => setTitle(event.target.value)}
              onClear={() => setTitle("")}
            />
            <FormField.Error />
          </FormField>

          <FormField error={descError} disabled={createChildMutation.isPending}>
            <FormField.Label>{t("collections:form.description_label")}</FormField.Label>
            <FormField.Textarea
              className="collection-textarea"
              maxLength={COLLECTION_LIMITS.maxDescription}
              placeholder={t("collections:form.description_placeholder")}
              value={description}
              onChange={(event) => setDescription(event.target.value)}
              onClear={() => setDescription("")}
            />
            <FormField.Error />
          </FormField>

          {createChildMutation.isError && (
            <OverlayErrorBanner
              error={createChildMutation.error}
              namespace="collections"
              highlightedFields={["title", "description"]}
            />
          )}
        </ModalDialog.Body>

        <ModalDialog.Footer>
          <button
            type="button"
            className="btn btn-ghost"
            disabled={createChildMutation.isPending}
            onClick={onClose}
          >
            {t("collections:actions.cancel")}
          </button>
          <button
            type="submit"
            className="btn btn-primary"
            disabled={createChildMutation.isPending || !title.trim()}
            aria-busy={createChildMutation.isPending || undefined}
          >
            {t("collections:form.create_submit")}
          </button>
        </ModalDialog.Footer>
      </form>
    </ModalDialog>
  );
}

export function CollectionItemOverlayModal({
  item,
  collectionId,
  locale,
  onClose,
}: {
  item: CollectionItemDTO | null;
  collectionId: string;
  locale: ReturnType<typeof useCollectionsLocale>;
  onClose: () => void;
}) {
  const { t } = useTranslation(["collections", "overlays", "common"]);
  const queryClient = useQueryClient();
  const toast = useToast();
  const editorRef = useRef<EntryOverlayEditorHandle | null>(null);

  const entryId = item?.entry.id ?? "";
  const effectiveQuery = useQuery({
    queryKey: collectionKeys.effectiveItem(collectionId, entryId, locale),
    enabled: Boolean(item),
    queryFn: ({ signal }) =>
      apiClient.collections.getEffectiveItem(collectionId, entryId, { locale }, { signal }),
  });

  const saveOverlayMutation = useMutation({
    mutationFn: (nextValue: EntryOverlayValue) => {
      if (!item) {
        return Promise.reject(new Error("No entry selected"));
      }
      return apiClient.collections.updateItemOverlay(
        collectionId,
        item.entry.id,
        editorValueToPutCollectionOverlay(nextValue, item.entry.kind, locale),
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

  const canonicalReadings = useMemo<readonly KanjiReading[]>(
    () =>
      (item?.entry.readings ?? []).map((r) => ({
        type: r.type,
        reading: r.reading,
        okurigana: r.okurigana,
        isPrimary: r.isPrimary,
        isJoyo: r.isJoyo,
        sortOrder: r.sortOrder,
      })),
    [item?.entry.readings],
  );

  const canonicalMeanings = useMemo<readonly KanjiMeaning[]>(
    () =>
      (item?.entry.meanings ?? []).map((m) => ({
        text: m.text,
        isPrimary: m.isPrimary,
        sortOrder: m.sortOrder,
      })),
    [item?.entry.meanings],
  );

  const editorValue = useMemo<EntryOverlayValue>(() => {
    if (effectiveQuery.data?.deckOverlay) {
      return overlayDtoToEditorValue(effectiveQuery.data.deckOverlay);
    }
    return createEmptyOverlayValue();
  }, [effectiveQuery.data?.deckOverlay]);

  const entryDisplay = item?.entry.character
    ? `${item.entry.character} (${item.entry.displayName})`
    : (item?.entry.displayName ?? "");

  return (
    <ModalDialog
      open={Boolean(item)}
      onClose={onClose}
      busy={saveOverlayMutation.isPending}
      size="lg"
      title={t("collections:items.customize_title", { entry: entryDisplay })}
    >
      <form
        onSubmit={(event: FormEvent<HTMLFormElement>) => {
          event.preventDefault();
          editorRef.current?.submit();
        }}
      >
        <ModalDialog.Body>
          {effectiveQuery.isPending ? (
            <p className="loading-indicator" role="status">
              {t("collections:hub.loading")}
            </p>
          ) : effectiveQuery.isError ? (
            <OverlayErrorBanner error={effectiveQuery.error} namespace="collections" />
          ) : (
            item && (
              <EntryOverlayEditor
                ref={editorRef}
                hideFooter
                mode="collection"
                entryKind={item.entry.kind}
                canonicalReadings={canonicalReadings}
                canonicalMeanings={canonicalMeanings}
                locale={locale}
                value={editorValue}
                resetKey={`${collectionId}:${item.entry.id}`}
                isSaving={saveOverlayMutation.isPending}
                error={saveOverlayMutation.error}
                onCancel={onClose}
                onSave={(nextVal) => saveOverlayMutation.mutateAsync(nextVal).then(() => undefined)}
              />
            )
          )}
        </ModalDialog.Body>

        <ModalDialog.Footer>
          <button
            type="button"
            className="btn btn-ghost"
            disabled={saveOverlayMutation.isPending}
            onClick={onClose}
          >
            {t("overlays:editor.cancel")}
          </button>
          <button
            type="submit"
            className="btn btn-primary"
            disabled={
              saveOverlayMutation.isPending ||
              effectiveQuery.isPending ||
              effectiveQuery.isError ||
              !item
            }
            aria-busy={saveOverlayMutation.isPending || undefined}
          >
            {t("overlays:editor.save")}
          </button>
        </ModalDialog.Footer>
      </form>
    </ModalDialog>
  );
}

export function MoveItemDialog({
  item,
  collectionId,
  locale,
  onClose,
}: {
  item: CollectionItemDTO | null;
  collectionId: string;
  locale: ReturnType<typeof useCollectionsLocale>;
  onClose: () => void;
}) {
  const { t } = useTranslation(["collections", "common"]);
  const queryClient = useQueryClient();
  const toast = useToast();

  const editableQuery = useEditableDeckTree(Boolean(item));
  const targets = useMemo(
    () => editableQuery.nodes.filter((d) => d.id !== collectionId),
    [collectionId, editableQuery.nodes],
  );

  const [targetId, setTargetId] = useState("");

  useEffect(() => {
    if (!item) {
      setTargetId("");
      return;
    }
    if (targets.length > 0 && !targets.some((d) => d.id === targetId)) {
      setTargetId(targets[0]?.id ?? "");
    }
  }, [item, targetId, targets]);

  const moveMutation = useMutation({
    mutationFn: () => {
      if (!item) {
        return Promise.reject(new Error("No entry selected"));
      }
      return apiClient.collections.moveItem(
        collectionId,
        item.entry.id,
        { targetCollectionId: targetId },
        { locale },
      );
    },
    onSuccess: async () => {
      const targetTitle = targets.find((d) => d.id === targetId)?.title ?? "";
      const entryName = item?.entry.character ?? item?.entry.displayName ?? "";
      toast.show(
        t("collections:items.moved_toast", { entry: entryName, title: targetTitle }),
        "success",
      );
      await queryClient.invalidateQueries({ queryKey: collectionKeys.items(collectionId) });
      await queryClient.invalidateQueries({ queryKey: collectionKeys.items(targetId) });
      await queryClient.invalidateQueries({ queryKey: collectionKeys.details() });
      await queryClient.invalidateQueries({ queryKey: collectionKeys.lists() });
      onClose();
    },
  });

  const resetMove = moveMutation.reset;
  useEffect(() => {
    if (!item) {
      resetMove();
    }
  }, [item, resetMove]);

  const entryDisplay = item?.entry.character ?? item?.entry.displayName ?? "";

  return (
    <ModalDialog
      open={Boolean(item)}
      onClose={onClose}
      busy={moveMutation.isPending}
      size="sm"
      title={t("collections:items.move_title", { entry: entryDisplay })}
    >
      <form
        onSubmit={(event: FormEvent<HTMLFormElement>) => {
          event.preventDefault();
          if (targetId) {
            moveMutation.mutate();
          }
        }}
      >
        <ModalDialog.Body className="collection-dialog-form">
          {editableQuery.isPending ? (
            <p className="loading-indicator" role="status">
              {t("collections:hub.loading")}
            </p>
          ) : targets.length === 0 ? (
            <p className="prose">{t("collections:items.move_empty")}</p>
          ) : (
            <div className="momiji-field">
              <span className="field-label">{t("collections:items.move_select_label")}</span>
              <ul className="collection-dialog-target-list">
                {targets.map((deck) => (
                  <li
                    key={deck.id}
                    className={deck.depth > 0 ? "collection-target-children" : undefined}
                  >
                    <button
                      type="button"
                      className="collection-target-btn"
                      aria-pressed={targetId === deck.id}
                      onClick={() => setTargetId(deck.id)}
                    >
                      <span>{deck.title}</span>
                      <span className="collection-tabular-meta">
                        {t("collections:counts.items", { count: deck.itemCount })}
                      </span>
                    </button>
                  </li>
                ))}
              </ul>
            </div>
          )}

          {moveMutation.isError && (
            <OverlayErrorBanner error={moveMutation.error} namespace="collections" />
          )}
        </ModalDialog.Body>

        <ModalDialog.Footer>
          <button
            type="button"
            className="btn btn-ghost"
            disabled={moveMutation.isPending}
            onClick={onClose}
          >
            {t("collections:actions.cancel")}
          </button>
          <button
            type="submit"
            className="btn btn-primary"
            disabled={moveMutation.isPending || !targetId}
            aria-busy={moveMutation.isPending || undefined}
          >
            {t("collections:actions.move")}
          </button>
        </ModalDialog.Footer>
      </form>
    </ModalDialog>
  );
}
