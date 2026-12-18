import type {
  CollectionDetailDTO,
  CollectionVisibility,
  IncludeComponentsMode,
} from "@momiji/core/api";
import { collectionKeys } from "@momiji/core/collections";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { ApiErrorBanner } from "../../lib/ApiErrorBanner";
import { apiClient } from "../../lib/api";
import { Button, Divider, useToast } from "../../ui";
import { CollectionMetaFields } from "./CollectionMetaFields";
import { CollectionPolicyFields } from "./CollectionPolicyFields";
import { DeleteCollectionConfirm, useDeleteCollection } from "./DeleteCollectionConfirm";
import type { useCollectionsLocale } from "./useCollectionsLocale";

export interface CollectionSettingsTabProps {
  collection: CollectionDetailDTO;
  locale: ReturnType<typeof useCollectionsLocale>;
  allowPublish: boolean;
}

function isPolicyInherited(collection: CollectionDetailDTO): boolean {
  const policy = collection.settings.learnerOverlayPolicy;
  return (
    policy.allowOverlays === null &&
    policy.allowReadings === null &&
    policy.allowMeanings === null &&
    policy.allowMnemonics === null
  );
}

function isDefaultsInherited(collection: CollectionDetailDTO): boolean {
  return (
    collection.settings.defaultIncludeComponents === null &&
    collection.settings.defaultSkipEarlierItems === null
  );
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

  const [title, setTitle] = useState(collection.title);
  const [description, setDescription] = useState(collection.description);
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

  const [inheritPolicy, setInheritPolicy] = useState<boolean>(
    isChildDeck && isPolicyInherited(collection),
  );
  const [allowOverlays, setAllowOverlays] = useState<boolean>(
    collection.effectiveSettings.learnerOverlayPolicy.allowOverlays,
  );
  const [allowReadings, setAllowReadings] = useState<boolean>(
    collection.effectiveSettings.learnerOverlayPolicy.allowReadings,
  );
  const [allowMeanings, setAllowMeanings] = useState<boolean>(
    collection.effectiveSettings.learnerOverlayPolicy.allowMeanings,
  );
  const [allowMnemonics, setAllowMnemonics] = useState<boolean>(
    collection.effectiveSettings.learnerOverlayPolicy.allowMnemonics,
  );

  useEffect(() => {
    setTitle(collection.title);
    setDescription(collection.description);
    setVisibility(collection.visibility);
    setInheritDefaults(isChildDeck && isDefaultsInherited(collection));
    setDefaultIncludeComponents(collection.effectiveSettings.defaultIncludeComponents);
    setDefaultSkipEarlier(collection.effectiveSettings.defaultSkipEarlierItems);
    setInheritPolicy(isChildDeck && isPolicyInherited(collection));
    setAllowOverlays(collection.effectiveSettings.learnerOverlayPolicy.allowOverlays);
    setAllowReadings(collection.effectiveSettings.learnerOverlayPolicy.allowReadings);
    setAllowMeanings(collection.effectiveSettings.learnerOverlayPolicy.allowMeanings);
    setAllowMnemonics(collection.effectiveSettings.learnerOverlayPolicy.allowMnemonics);
  }, [collection, isChildDeck]);

  const updateMutation = useMutation({
    mutationFn: () =>
      apiClient.collections.update(collection.id, {
        ...(title !== collection.title ? { title: title.trim() } : {}),
        ...(description !== collection.description ? { description } : {}),
        ...(!isChildDeck &&
        collection.permissions.canChangeVisibility &&
        visibility !== collection.visibility
          ? { visibility }
          : {}),
        settings: {
          defaultIncludeComponents:
            isChildDeck && inheritDefaults ? null : defaultIncludeComponents,
          defaultSkipEarlierItems: isChildDeck && inheritDefaults ? null : defaultSkipEarlier,
          learnerOverlayPolicy:
            isChildDeck && inheritPolicy
              ? {
                  allowOverlays: null,
                  allowReadings: null,
                  allowMeanings: null,
                  allowMnemonics: null,
                }
              : {
                  allowOverlays,
                  allowReadings,
                  allowMeanings,
                  allowMnemonics,
                },
        },
      }),
    onSuccess: async (updated) => {
      queryClient.setQueryData(collectionKeys.detail(collection.id, locale), updated);
      await queryClient.invalidateQueries({ queryKey: collectionKeys.details() });
      await queryClient.invalidateQueries({ queryKey: collectionKeys.lists() });
      toast.show(t("collections:settings.saved_toast"), "success");
    },
  });

  const deleteDialog = useDeleteCollection(collection);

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
          inheritPolicy={inheritPolicy}
          onInheritPolicyChange={setInheritPolicy}
          allowOverlays={allowOverlays}
          onAllowOverlaysChange={setAllowOverlays}
          allowReadings={allowReadings}
          onAllowReadingsChange={setAllowReadings}
          allowMeanings={allowMeanings}
          onAllowMeaningsChange={setAllowMeanings}
          allowMnemonics={allowMnemonics}
          onAllowMnemonicsChange={setAllowMnemonics}
          error={updateMutation.error}
          disabled={updateMutation.isPending}
        />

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
