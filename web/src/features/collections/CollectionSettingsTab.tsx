import type {
  CollectionDetailDTO,
  CollectionVisibility,
  IncludeComponentsMode,
} from "@momiji/core/api";
import { collectionKeys, isDefaultsInherited } from "@momiji/core/collections";
import type { LocaleCode } from "@momiji/core/i18n";
import { areRichDocsEqual, normalizeRichDoc, type RichDoc } from "@momiji/core/richtext";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { apiClient } from "../../lib/api";
import { ApiErrorBanner, Button, Divider, useToast } from "../../ui";
import { CollectionMetaFields, toApiRichDoc } from "./CollectionMetaFields";
import { CollectionPolicyFields } from "./CollectionPolicyFields";
import { DeleteCollectionConfirm } from "./DeleteCollectionConfirm";
import { ExternalKanjiWarningBanner } from "./ExternalKanjiWarningBanner";
import { useDeleteCollectionDialog } from "./useDeleteCollectionDialog";

export interface CollectionSettingsTabProps {
  collection: CollectionDetailDTO;
  locale: LocaleCode;
  allowPublish: boolean;
}

export function CollectionSettingsTab({
  collection,
  locale,
  allowPublish,
}: CollectionSettingsTabProps) {
  const { t } = useTranslation(["collections", "common"]);
  const queryClient = useQueryClient();
  const toast = useToast();

  const isChildDeck = collection.depth > 0 || Boolean(collection.parentId);

  const initialDescription = normalizeRichDoc(collection.description as RichDoc | null);
  const [title, setTitle] = useState(collection.title);
  const [description, setDescription] = useState<RichDoc | null>(initialDescription);
  const [visibility, setVisibility] = useState<CollectionVisibility>(collection.visibility);

  const [inheritDefaults, setInheritDefaults] = useState<boolean>(
    isChildDeck && isDefaultsInherited(collection),
  );
  const [defaultIncludeComponents, setDefaultIncludeComponents] = useState<IncludeComponentsMode>(
    collection.effectiveSettings.defaultIncludeComponents,
  );
  const [defaultSkipEarlier, setDefaultSkipEarlier] = useState<boolean>(
    collection.effectiveSettings.defaultSkipEarlierItems,
  );

  const [enabledLocales, setEnabledLocales] = useState<string[]>(
    collection.effectiveSettings.enabledLocales,
  );
  const [primaryLocale, setPrimaryLocale] = useState<string>(
    collection.effectiveSettings.primaryLocale,
  );

  useEffect(() => {
    setTitle(collection.title);
    setDescription(normalizeRichDoc(collection.description as RichDoc | null));
    setVisibility(collection.visibility);
    setInheritDefaults(isChildDeck && isDefaultsInherited(collection));
    setDefaultIncludeComponents(collection.effectiveSettings.defaultIncludeComponents);
    setDefaultSkipEarlier(collection.effectiveSettings.defaultSkipEarlierItems);
    setEnabledLocales(collection.effectiveSettings.enabledLocales);
    setPrimaryLocale(collection.effectiveSettings.primaryLocale);
  }, [collection, isChildDeck]);

  const updateMutation = useMutation({
    mutationFn: () =>
      apiClient.collections.update(collection.id, {
        ...(title !== collection.title ? { title: title.trim() } : {}),
        ...(!areRichDocsEqual(description, collection.description as RichDoc | null)
          ? { description: toApiRichDoc(description) }
          : {}),
        ...(!isChildDeck &&
        collection.permissions.canChangeVisibility &&
        visibility !== collection.visibility
          ? { visibility }
          : {}),
        settings: {
          defaultIncludeComponents:
            isChildDeck && inheritDefaults ? null : defaultIncludeComponents,
          defaultSkipEarlierItems: isChildDeck && inheritDefaults ? null : defaultSkipEarlier,
          ...(!isChildDeck ? { enabledLocales, primaryLocale } : {}),
        },
      }),
    onSuccess: async (updated) => {
      queryClient.setQueryData(collectionKeys.detail(collection.id, locale), updated);
      await queryClient.invalidateQueries({ queryKey: collectionKeys.details() });
      await queryClient.invalidateQueries({ queryKey: collectionKeys.lists() });
      await queryClient.invalidateQueries({ queryKey: collectionKeys.allEffectiveItems() });
      toast.show(t("collections:settings.saved_toast"), "success");
    },
  });

  const deleteDialog = useDeleteCollectionDialog(collection);

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (!title.trim()) {
      return;
    }
    updateMutation.mutate();
  };

  return (
    <section className="collection-section">
      <form className="collection-form-grid" onSubmit={handleSubmit}>
        <CollectionMetaFields
          title={title}
          onTitleChange={setTitle}
          description={description}
          onDescriptionChange={setDescription}
          descriptionEditorVariant="full"
          error={updateMutation.error}
          disabled={updateMutation.isPending}
          descriptionPlaceholder=""
        />

        <CollectionPolicyFields
          variant="settings"
          showVisibility={!isChildDeck && collection.permissions.canChangeVisibility}
          visibility={visibility}
          onVisibilityChange={setVisibility}
          allowPublishedOption={allowPublish}
          isChildDeck={isChildDeck}
          inheritDefaults={inheritDefaults}
          onInheritDefaultsChange={setInheritDefaults}
          defaultIncludeComponents={defaultIncludeComponents}
          onDefaultIncludeComponentsChange={setDefaultIncludeComponents}
          defaultSkipEarlier={defaultSkipEarlier}
          onDefaultSkipEarlierChange={setDefaultSkipEarlier}
          enabledLocales={enabledLocales}
          onEnabledLocalesChange={isChildDeck ? undefined : setEnabledLocales}
          primaryLocale={primaryLocale}
          onPrimaryLocaleChange={isChildDeck ? undefined : setPrimaryLocale}
          error={updateMutation.error}
          disabled={updateMutation.isPending}
        />

        {!isChildDeck && visibility === "published" && (
          <ExternalKanjiWarningBanner
            collectionId={collection.id}
            locale={locale}
            variant="publish"
            enabled
          />
        )}

        {updateMutation.isError && (
          <ApiErrorBanner
            error={updateMutation.error}
            namespace="collections"
            highlightedFields={["title", "description", "visibility"]}
          />
        )}

        <div className="collection-save-row">
          <Button
            type="submit"
            variant="primary"
            disabled={!title.trim() || updateMutation.isPending}
            aria-busy={updateMutation.isPending || undefined}
          >
            {t("collections:settings.save_settings")}
          </Button>
        </div>
      </form>

      {collection.permissions.canDelete && (
        <>
          <Divider variant="section" spacing="none" />
          <div className="collection-danger-zone">
            <h2 className="collection-settings-group-title">
              {t("collections:settings.danger_zone")}
            </h2>
            <p className="field-hint">{t("collections:settings.danger_delete_help")}</p>
            <Button variant="danger" leadingIcon="trash" onClick={deleteDialog.openConfirm}>
              {t("collections:actions.delete")}
            </Button>
          </div>
        </>
      )}

      <DeleteCollectionConfirm
        open={deleteDialog.open}
        collectionTitle={collection.title}
        isNested={collection.children.length > 0 || collection.depth > 0}
        isPending={deleteDialog.isPending}
        error={deleteDialog.error}
        onConfirm={deleteDialog.confirmDelete}
        onCancel={deleteDialog.closeConfirm}
      />
    </section>
  );
}
