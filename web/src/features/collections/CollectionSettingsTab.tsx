import type {
  CollectionDetailDTO,
  CollectionVisibility,
  IncludeComponentsMode,
} from "@momiji/core/api";
import {
  COLLECTION_LIMITS,
  collectionKeys,
  INCLUDE_COMPONENTS_MODES,
} from "@momiji/core/collections";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useEffect, useId, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { useNavigate } from "react-router";
import { apiClient } from "../../lib/api";
import {
  ConfirmDialog,
  FormField,
  Icon,
  SegmentedControl,
  type SegmentedControlOption,
  useToast,
} from "../../ui";
import { OverlayErrorBanner } from "../overlays/OverlayErrorBanner";
import {
  CollectionFieldError,
  getCollectionFieldErrorText,
  hasCollectionFieldError,
} from "./CollectionFieldError";
import type { useCollectionsLocale } from "./shared";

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
  const navigate = useNavigate();
  const toast = useToast();

  const visLabelId = useId();
  const visErrId = useId();
  const compLabelId = useId();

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

  const [deleteOpen, setDeleteOpen] = useState(false);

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

  const deleteMutation = useMutation({
    mutationFn: () => apiClient.collections.remove(collection.id),
    onSuccess: async () => {
      const parentId = collection.parentId;
      setDeleteOpen(false);
      await queryClient.invalidateQueries({ queryKey: collectionKeys.lists() });
      toast.show(
        t("collections:delete_dialog.deleted_toast", { title: collection.title }),
        "success",
      );
      if (parentId) {
        await queryClient.invalidateQueries({ queryKey: collectionKeys.detail(parentId) });
        void navigate(`/decks/${encodeURIComponent(parentId)}`, { replace: true });
      } else {
        void navigate("/decks", { replace: true });
      }
    },
  });

  const visibilityOptions = useMemo<readonly SegmentedControlOption<CollectionVisibility>[]>(() => {
    const opts: SegmentedControlOption<CollectionVisibility>[] = [
      { value: "private", label: t("collections:visibility.private") },
    ];
    if (allowPublish || collection.visibility === "published") {
      opts.push({ value: "published", label: t("collections:visibility.published") });
    }
    return opts;
  }, [allowPublish, collection.visibility, t]);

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
    if (!title.trim()) {
      return;
    }
    updateMutation.mutate();
  };

  const titleError = getCollectionFieldErrorText(updateMutation.error, "title", t);
  const descError = getCollectionFieldErrorText(updateMutation.error, "description", t);
  const hasVisErr = hasCollectionFieldError(updateMutation.error, "visibility");
  const defaultsDisabled = updateMutation.isPending || (isChildDeck && inheritDefaults);
  const policyDisabled = updateMutation.isPending || (isChildDeck && inheritPolicy);
  const deleteBody =
    collection.children.length > 0 || collection.depth > 0
      ? t("collections:delete_dialog.body_nested", { title: collection.title })
      : t("collections:delete_dialog.body_deck", { title: collection.title });

  return (
    <section className="collection-section">
      <form className="collection-form-grid" onSubmit={handleSubmit}>
        <FormField error={titleError} disabled={updateMutation.isPending}>
          <FormField.Label>{t("collections:form.title_label")}</FormField.Label>
          <FormField.Input
            type="text"
            maxLength={COLLECTION_LIMITS.maxTitle}
            required
            value={title}
            onChange={(event) => setTitle(event.target.value)}
            onClear={() => setTitle("")}
          />
          <FormField.Error />
        </FormField>

        <FormField error={descError} disabled={updateMutation.isPending}>
          <FormField.Label>{t("collections:form.description_label")}</FormField.Label>
          <FormField.Textarea
            className="collection-textarea"
            maxLength={COLLECTION_LIMITS.maxDescription}
            value={description}
            onChange={(event) => setDescription(event.target.value)}
            onClear={() => setDescription("")}
          />
          <FormField.Error />
        </FormField>

        {!isChildDeck && collection.permissions.canChangeVisibility && (
          <div className="momiji-field">
            <span id={visLabelId} className="field-label">
              {t("collections:form.visibility_label")}
            </span>
            <SegmentedControl
              mode="radio"
              ariaLabelledBy={visLabelId}
              value={visibility}
              options={visibilityOptions}
              invalid={hasVisErr}
              describedBy={hasVisErr ? visErrId : undefined}
              disabled={updateMutation.isPending}
              onChange={setVisibility}
            />
            <CollectionFieldError id={visErrId} error={updateMutation.error} field="visibility" />
          </div>
        )}

        <div className="collection-settings-group">
          <h2 className="collection-settings-group-title">
            {t("collections:settings.defaults_heading")}
          </h2>

          {isChildDeck && (
            <label className="check-row">
              <input
                type="checkbox"
                checked={inheritDefaults}
                disabled={updateMutation.isPending}
                onChange={(event) => setInheritDefaults(event.target.checked)}
              />
              <span>{t("collections:settings.inherit_from_parent")}</span>
            </label>
          )}

          <div className="momiji-field">
            <span id={compLabelId} className="field-label">
              {t("collections:settings.default_components_label")}
            </span>
            <SegmentedControl
              mode="radio"
              ariaLabelledBy={compLabelId}
              value={defaultIncludeComponents}
              options={includeCompOptions}
              disabled={defaultsDisabled}
              onChange={setDefaultIncludeComponents}
            />
          </div>

          <label className="check-row">
            <input
              type="checkbox"
              checked={defaultSkipEarlier}
              disabled={defaultsDisabled}
              onChange={(event) => setDefaultSkipEarlier(event.target.checked)}
            />
            <span>{t("collections:settings.default_skip_earlier_label")}</span>
          </label>
          <p className="field-hint">{t("collections:settings.default_skip_earlier_help")}</p>
        </div>

        <div className="collection-settings-group">
          <h2 className="collection-settings-group-title">
            {t("collections:settings.learner_policy_heading")}
          </h2>

          {isChildDeck && (
            <label className="check-row">
              <input
                type="checkbox"
                checked={inheritPolicy}
                disabled={updateMutation.isPending}
                onChange={(event) => setInheritPolicy(event.target.checked)}
              />
              <span>{t("collections:settings.inherit_from_parent")}</span>
            </label>
          )}

          <label className="check-row">
            <input
              type="checkbox"
              checked={allowOverlays}
              disabled={policyDisabled}
              onChange={(event) => setAllowOverlays(event.target.checked)}
            />
            <span>{t("collections:settings.allow_overlays_label")}</span>
          </label>
          <p className="field-hint">{t("collections:settings.allow_overlays_help")}</p>

          <div className="collection-policy-checks">
            <label className="check-row">
              <input
                type="checkbox"
                checked={allowReadings}
                disabled={policyDisabled || !allowOverlays}
                onChange={(event) => setAllowReadings(event.target.checked)}
              />
              <span>{t("collections:settings.allow_readings_label")}</span>
            </label>
            <label className="check-row">
              <input
                type="checkbox"
                checked={allowMeanings}
                disabled={policyDisabled || !allowOverlays}
                onChange={(event) => setAllowMeanings(event.target.checked)}
              />
              <span>{t("collections:settings.allow_meanings_label")}</span>
            </label>
            <label className="check-row">
              <input
                type="checkbox"
                checked={allowMnemonics}
                disabled={policyDisabled || !allowOverlays}
                onChange={(event) => setAllowMnemonics(event.target.checked)}
              />
              <span>{t("collections:settings.allow_mnemonics_label")}</span>
            </label>
          </div>
          {!allowOverlays && (
            <p className="field-hint">{t("collections:settings.policy_master_off_hint")}</p>
          )}
        </div>

        {updateMutation.isError && (
          <OverlayErrorBanner
            error={updateMutation.error}
            namespace="collections"
            highlightedFields={["title", "description", "visibility"]}
          />
        )}

        <div className="collection-save-row">
          <button
            type="submit"
            className="btn btn-primary"
            disabled={!title.trim() || updateMutation.isPending}
            aria-busy={updateMutation.isPending || undefined}
          >
            {t("collections:settings.save_settings")}
          </button>
        </div>
      </form>

      {collection.permissions.canDelete && (
        <div className="collection-danger-zone">
          <h2 className="collection-settings-group-title">
            {t("collections:settings.danger_zone")}
          </h2>
          <p className="field-hint">{t("collections:settings.danger_delete_help")}</p>
          <button
            type="button"
            className="btn btn-danger"
            onClick={() => {
              deleteMutation.reset();
              setDeleteOpen(true);
            }}
          >
            <Icon name="trash" className="icon-sm" />
            <span>{t("collections:actions.delete")}</span>
          </button>
        </div>
      )}

      <ConfirmDialog
        open={deleteOpen}
        title={t("collections:delete_dialog.title")}
        description={deleteBody}
        confirmLabel={t("collections:delete_dialog.confirm")}
        cancelLabel={t("collections:actions.cancel")}
        variant="danger"
        busy={deleteMutation.isPending}
        onConfirm={() => deleteMutation.mutate()}
        onCancel={() => {
          deleteMutation.reset();
          setDeleteOpen(false);
        }}
      >
        {deleteMutation.isError && (
          <OverlayErrorBanner error={deleteMutation.error} namespace="collections" />
        )}
      </ConfirmDialog>
    </section>
  );
}
