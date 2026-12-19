import type { CollectionItemDTO, KanjiMeaning, KanjiReading } from "@momiji/core/api";
import { collectionKeys, getEntryLexiconPath } from "@momiji/core/collections";
import type { LocaleCode } from "@momiji/core/i18n";
import {
  createEmptyOverlayValue,
  type EntryOverlayValue,
  editorValueToPutCollectionOverlay,
  overlayDtoToEditorValue,
} from "@momiji/core/overlays";
import { collectionEffectiveItemQueryOptions } from "@momiji/react/collections";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useMemo, useRef } from "react";
import { useTranslation } from "react-i18next";
import { apiClient } from "../../lib/api";
import { ApiErrorBanner, Button, Icon, ModalDialog, useToast } from "../../ui";
import { RadicalEmblem } from "../lexicon/RadicalEmblem";
import { EntryOverlayEditor, type EntryOverlayEditorHandle } from "../overlays";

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
        onSubmit={(event: FormEvent<HTMLFormElement>) => {
          event.preventDefault();
          editorRef.current?.submit();
        }}
      >
        <ModalDialog.Body>
          {item && (
            <div className="collection-overlay-identity">
              {item.entry.kind === "kanji" && item.entry.character ? (
                <span className="collection-overlay-glyph" lang="ja" aria-hidden="true">
                  {item.entry.character}
                </span>
              ) : item.entry.kind === "radical" ? (
                <span className="collection-overlay-glyph" aria-hidden="true">
                  <RadicalEmblem
                    character={item.entry.character}
                    slug={item.entry.slug ?? item.entry.id}
                    charClassName="collection-overlay-radical-char"
                    slugClassName="radical-slug-emblem"
                  />
                </span>
              ) : null}
              <div className="collection-overlay-scope-copy">
                <span>{t("collections:items.deck_scope_compact", { title: collectionTitle })}</span>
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
