import type { CollectionVisibility, IncludeComponentsMode } from "@momiji/core/api";
import { INCLUDE_COMPONENTS_MODES } from "@momiji/core/collections";
import { useMemo } from "react";
import { useTranslation } from "react-i18next";
import { useApiFieldError } from "../../lib/ApiErrorBanner";
import {
  Divider,
  FormField,
  SegmentedControl,
  type SegmentedControlMode,
  type SegmentedControlOption,
  type SegmentedControlSize,
  useFormField,
} from "../../ui";

function BoundSegmentedControl<T extends string>({
  mode,
  size,
  value,
  options,
  onChange,
}: {
  mode: SegmentedControlMode;
  size: SegmentedControlSize;
  value: T;
  options: readonly SegmentedControlOption<T>[];
  onChange: (value: T) => void;
}) {
  const ctx = useFormField();
  return (
    <SegmentedControl
      mode={mode}
      size={size}
      ariaLabelledBy={ctx.labelId}
      value={value}
      options={options}
      invalid={ctx.isInvalid}
      describedBy={ctx.getDescribedBy()}
      disabled={ctx.disabled}
      onChange={onChange}
    />
  );
}

export interface SegmentedFieldGroupProps<T extends string> {
  label: string;
  value: T;
  options: readonly SegmentedControlOption<T>[];
  onChange: (value: T) => void;
  error?: string;
  disabled?: boolean;
  mode?: SegmentedControlMode;
  size?: SegmentedControlSize;
}

/** Accessible `<FormField>` + `<FormField.Group>` wrapper binding `SegmentedControl` to label, invalid, and error context. */
export function SegmentedFieldGroup<T extends string>({
  label,
  value,
  options,
  onChange,
  error,
  disabled = false,
  mode = "radio",
  size = "md",
}: SegmentedFieldGroupProps<T>) {
  return (
    <FormField error={error} disabled={disabled}>
      <FormField.Group as="div" label={label}>
        <BoundSegmentedControl
          mode={mode}
          size={size}
          value={value}
          options={options}
          onChange={onChange}
        />
      </FormField.Group>
      <FormField.Error />
    </FormField>
  );
}

export interface CollectionPolicyFieldsProps {
  showVisibility: boolean;
  visibility?: CollectionVisibility;
  onVisibilityChange?: (value: CollectionVisibility) => void;
  allowPublishedOption?: boolean;
  isChildDeck?: boolean;
  inheritDefaults?: boolean;
  onInheritDefaultsChange?: (next: boolean) => void;
  defaultIncludeComponents: IncludeComponentsMode;
  onDefaultIncludeComponentsChange: (value: IncludeComponentsMode) => void;
  defaultSkipEarlier: boolean;
  onDefaultSkipEarlierChange: (next: boolean) => void;
  inheritPolicy?: boolean;
  onInheritPolicyChange?: (next: boolean) => void;
  allowOverlays: boolean;
  onAllowOverlaysChange: (next: boolean) => void;
  allowReadings: boolean;
  onAllowReadingsChange: (next: boolean) => void;
  allowMeanings: boolean;
  onAllowMeaningsChange: (next: boolean) => void;
  allowMnemonics: boolean;
  onAllowMnemonicsChange: (next: boolean) => void;
  error?: unknown;
  disabled?: boolean;
  variant?: "modal" | "settings";
}

/** Shared visibility, add-item defaults, and learner overlay policy fields for create modal and settings tab. */
export function CollectionPolicyFields({
  showVisibility,
  visibility = "private",
  onVisibilityChange,
  allowPublishedOption = true,
  isChildDeck = false,
  inheritDefaults = false,
  onInheritDefaultsChange,
  defaultIncludeComponents,
  onDefaultIncludeComponentsChange,
  defaultSkipEarlier,
  onDefaultSkipEarlierChange,
  inheritPolicy = false,
  onInheritPolicyChange,
  allowOverlays,
  onAllowOverlaysChange,
  allowReadings,
  onAllowReadingsChange,
  allowMeanings,
  onAllowMeaningsChange,
  allowMnemonics,
  onAllowMnemonicsChange,
  error,
  disabled = false,
  variant = "settings",
}: CollectionPolicyFieldsProps) {
  const { t } = useTranslation(["collections", "common"]);
  const fieldError = useApiFieldError("collections");

  const visibilityOptions = useMemo<readonly SegmentedControlOption<CollectionVisibility>[]>(() => {
    const opts: SegmentedControlOption<CollectionVisibility>[] = [
      { value: "private", label: t("collections:visibility.private") },
    ];
    if (allowPublishedOption || visibility === "published") {
      opts.push({ value: "published", label: t("collections:visibility.published") });
    }
    return opts;
  }, [allowPublishedOption, t, visibility]);

  const includeCompOptions = useMemo<readonly SegmentedControlOption<IncludeComponentsMode>[]>(
    () =>
      INCLUDE_COMPONENTS_MODES.map((mode) => ({
        value: mode,
        label: t(`collections:add_dialog.include_${mode}`),
      })),
    [t],
  );

  const isModal = variant === "modal";
  const defaultsDisabled = disabled || (isChildDeck && inheritDefaults);
  const policyDisabled = disabled || (isChildDeck && inheritPolicy);
  const dividerVariant = isModal ? "inset" : "section";

  return (
    <>
      {showVisibility && onVisibilityChange && (
        <SegmentedFieldGroup
          label={t("collections:form.visibility_label")}
          value={visibility}
          options={visibilityOptions}
          error={fieldError(error, "visibility")}
          disabled={disabled}
          onChange={onVisibilityChange}
        />
      )}

      {!isModal && <Divider variant={dividerVariant} spacing="none" />}

      <div className="collection-settings-group">
        {!isModal && (
          <h2 className="collection-settings-group-title">
            {t("collections:settings.defaults_heading")}
          </h2>
        )}

        {isChildDeck && onInheritDefaultsChange && (
          <label className="check-row">
            <input
              type="checkbox"
              checked={inheritDefaults}
              disabled={disabled}
              onChange={(event) => onInheritDefaultsChange(event.target.checked)}
            />
            <span>{t("collections:settings.inherit_from_parent")}</span>
          </label>
        )}

        <SegmentedFieldGroup
          label={t("collections:settings.default_components_label")}
          value={defaultIncludeComponents}
          options={includeCompOptions}
          disabled={defaultsDisabled}
          onChange={onDefaultIncludeComponentsChange}
        />

        <label className="check-row">
          <input
            type="checkbox"
            checked={defaultSkipEarlier}
            disabled={defaultsDisabled}
            onChange={(event) => onDefaultSkipEarlierChange(event.target.checked)}
          />
          <span>{t("collections:settings.default_skip_earlier_label")}</span>
        </label>
        {!isModal && (
          <p className="field-hint">{t("collections:settings.default_skip_earlier_help")}</p>
        )}
      </div>

      <Divider variant={dividerVariant} spacing="none" />

      <div className="collection-settings-group">
        {isModal ? (
          <h3 className="collection-settings-group-title">
            {t("collections:settings.learner_policy_heading")}
          </h3>
        ) : (
          <h2 className="collection-settings-group-title">
            {t("collections:settings.learner_policy_heading")}
          </h2>
        )}

        {isChildDeck && onInheritPolicyChange && (
          <label className="check-row">
            <input
              type="checkbox"
              checked={inheritPolicy}
              disabled={disabled}
              onChange={(event) => onInheritPolicyChange(event.target.checked)}
            />
            <span>{t("collections:settings.inherit_from_parent")}</span>
          </label>
        )}

        <label className="check-row">
          <input
            type="checkbox"
            checked={allowOverlays}
            disabled={policyDisabled}
            onChange={(event) => onAllowOverlaysChange(event.target.checked)}
          />
          <span>{t("collections:settings.allow_overlays_label")}</span>
        </label>
        {!isModal && <p className="field-hint">{t("collections:settings.allow_overlays_help")}</p>}

        <div className="collection-policy-checks">
          <label className="check-row">
            <input
              type="checkbox"
              checked={allowReadings}
              disabled={policyDisabled || !allowOverlays}
              onChange={(event) => onAllowReadingsChange(event.target.checked)}
            />
            <span>{t("collections:settings.allow_readings_label")}</span>
          </label>
          <label className="check-row">
            <input
              type="checkbox"
              checked={allowMeanings}
              disabled={policyDisabled || !allowOverlays}
              onChange={(event) => onAllowMeaningsChange(event.target.checked)}
            />
            <span>{t("collections:settings.allow_meanings_label")}</span>
          </label>
          <label className="check-row">
            <input
              type="checkbox"
              checked={allowMnemonics}
              disabled={policyDisabled || !allowOverlays}
              onChange={(event) => onAllowMnemonicsChange(event.target.checked)}
            />
            <span>{t("collections:settings.allow_mnemonics_label")}</span>
          </label>
        </div>
        {!isModal && !allowOverlays && (
          <p className="field-hint">{t("collections:settings.policy_master_off_hint")}</p>
        )}
      </div>
    </>
  );
}
