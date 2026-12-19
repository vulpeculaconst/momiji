import type { CollectionVisibility, IncludeComponentsMode } from "@momiji/core/api";
import { formatDeckLocalesBadge, INCLUDE_COMPONENTS_MODES } from "@momiji/core/collections";
import { formatLocaleDisplayName, SUPPORTED_LOCALES } from "@momiji/core/i18n";
import { useApiFieldError } from "@momiji/react";
import { useMemo } from "react";
import { useTranslation } from "react-i18next";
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
  enabledLocales: readonly string[];
  onEnabledLocalesChange?: (next: string[]) => void;
  primaryLocale: string;
  onPrimaryLocaleChange?: (next: string) => void;
  error?: unknown;
  disabled?: boolean;
  variant?: "modal" | "settings";
}

/** Shared visibility, add-item defaults, and study language fields for create modal and settings tab. */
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
  enabledLocales,
  onEnabledLocalesChange,
  primaryLocale,
  onPrimaryLocaleChange,
  error,
  disabled = false,
  variant = "settings",
}: CollectionPolicyFieldsProps) {
  const { t, i18n } = useTranslation(["collections", "common"]);
  const uiLocale = i18n.resolvedLanguage || "en";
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

  const formatLanguageName = (loc: string) => formatLocaleDisplayName(loc, uiLocale);

  const primaryLocaleOptions = useMemo<readonly SegmentedControlOption<string>[]>(
    () =>
      enabledLocales.map((loc) => ({
        value: loc,
        label: formatLocaleDisplayName(loc, uiLocale),
      })),
    [enabledLocales, uiLocale],
  );

  const handleToggleLocale = (loc: string, checked: boolean) => {
    if (!onEnabledLocalesChange) {
      return;
    }
    if (checked) {
      const nextSet = new Set(enabledLocales);
      nextSet.add(loc);
      const ordered: string[] = SUPPORTED_LOCALES.map((entry) => entry.code).filter((code) =>
        nextSet.has(code),
      );
      for (const extra of nextSet) {
        if (!ordered.includes(extra)) {
          ordered.push(extra);
        }
      }
      onEnabledLocalesChange(ordered);
      return;
    }
    if (enabledLocales.length <= 1) {
      return;
    }
    const next = enabledLocales.filter((item) => item !== loc);
    onEnabledLocalesChange(next);
    if (primaryLocale === loc && next[0] && onPrimaryLocaleChange) {
      onPrimaryLocaleChange(next[0]);
    }
  };

  const isModal = variant === "modal";
  const defaultsDisabled = disabled || (isChildDeck && inheritDefaults);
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
            {t("collections:settings.languages_heading")}
          </h3>
        ) : (
          <h2 className="collection-settings-group-title">
            {t("collections:settings.languages_heading")}
          </h2>
        )}

        {isChildDeck ? (
          <p className="field-hint">
            {formatDeckLocalesBadge(enabledLocales)} ·{" "}
            {t("collections:settings.languages_inherited_hint")}
          </p>
        ) : (
          <>
            {!isModal && <p className="field-hint">{t("collections:settings.languages_help")}</p>}
            <div className="collection-policy-checks">
              {SUPPORTED_LOCALES.map((loc) => {
                const checked = enabledLocales.includes(loc.code);
                const isLastEnabled = checked && enabledLocales.length <= 1;
                return (
                  <label key={loc.code} className="check-row">
                    <input
                      type="checkbox"
                      checked={checked}
                      disabled={disabled || isLastEnabled}
                      onChange={(event) => handleToggleLocale(loc.code, event.target.checked)}
                    />
                    <span>{formatLanguageName(loc.code)}</span>
                  </label>
                );
              })}
            </div>
            {enabledLocales.length > 1 && onPrimaryLocaleChange && (
              <>
                <SegmentedFieldGroup
                  label={t("collections:settings.primary_language_label")}
                  value={primaryLocale}
                  options={primaryLocaleOptions}
                  error={fieldError(error, "settings.primaryLocale")}
                  disabled={disabled}
                  onChange={onPrimaryLocaleChange}
                />
                {!isModal && (
                  <p className="field-hint">{t("collections:settings.primary_language_help")}</p>
                )}
              </>
            )}
          </>
        )}
      </div>
    </>
  );
}
