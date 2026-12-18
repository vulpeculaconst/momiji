import type { CollectionItemDTO, KanjiMeaning, KanjiReading } from "@momiji/core/api";
import { collectionKeys } from "@momiji/core/collections";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useMemo, useRef } from "react";
import { useTranslation } from "react-i18next";
import { ApiErrorBanner } from "../../lib/ApiErrorBanner";
import { apiClient } from "../../lib/api";
import { Button, ModalDialog, useToast } from "../../ui";
import {
  createEmptyOverlayValue,
  EntryOverlayEditor,
  type EntryOverlayValue,
  editorValueToPutCollectionOverlay,
  overlayDtoToEditorValue,
} from "../overlays";
import type { EntryOverlayEditorHandle } from "../overlays/EntryOverlayEditor";
import type { useCollectionsLocale } from "./useCollectionsLocale";

export function CollectionItemOverlayDialog({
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
            <ApiErrorBanner error={effectiveQuery.error} namespace="collections" />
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
