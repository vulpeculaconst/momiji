import "../srs/srs.css";
import {
  detectDeviceTimezone,
  filterTimezones,
  formatLocaleNumber,
  getSupportedTimezones,
  isValidIanaTimezone,
  parseLocaleDecimal,
  retentionPercentToRatio,
  retentionRatioToPercent,
} from "@momiji/core/srs";
import { useSRSSettingsQuery, useUpdateSRSSettingsMutation } from "@momiji/react/srs";
import { type FormEvent, useEffect, useId, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { ApiErrorBanner, Button, Combobox, Divider, FormField, Option, useToast } from "../../ui";

const PREREQ_MIN_DAYS = 0;
const PREREQ_MAX_DAYS = 3650;

/**
 * FSRS-6 & Review UI preferences section mounted directly inside `AccountSettingsPage`.
 * Degrades to `null` when settings are unavailable or unmocked in non-SRS account tests.
 */
export function SRSSettingsSection() {
  const { t, i18n } = useTranslation("srs");
  const locale = i18n.resolvedLanguage || "en";
  const toast = useToast();
  const headingId = useId();
  const settingsQuery = useSRSSettingsQuery();
  const updateMutation = useUpdateSRSSettingsMutation();

  const [dirty, setDirty] = useState(false);
  const [defaultBatchSize, setDefaultBatchSize] = useState("10");
  const [desiredRetentionPct, setDesiredRetentionPct] = useState("90");
  const [maxIntervalDays, setMaxIntervalDays] = useState("36500");
  const [learningStepMinutes, setLearningStepMinutes] = useState("15");
  const [prereqThresholdDays, setPrereqThresholdDays] = useState("0");
  const [prereqError, setPrereqError] = useState<string | null>(null);
  const [rolloverHour, setRolloverHour] = useState("4");
  const [timezone, setTimezone] = useState("UTC");
  const [timezoneError, setTimezoneError] = useState<string | null>(null);
  const [timezoneOpen, setTimezoneOpen] = useState(false);
  const [enableFuzz, setEnableFuzz] = useState(true);
  const [burySiblings, setBurySiblings] = useState(false);
  const [showGradeTuning, setShowGradeTuning] = useState(false);
  const [flipFourButtons, setFlipFourButtons] = useState(false);

  const supportedTimezones = useMemo(() => getSupportedTimezones(), []);
  const deviceTimezone = useMemo(() => detectDeviceTimezone(), []);
  const timezoneMatches = useMemo(
    () => filterTimezones(supportedTimezones, timezone, 50),
    [supportedTimezones, timezone],
  );

  useEffect(() => {
    const data = settingsQuery.data;
    if (!data || dirty) {
      return;
    }
    setDefaultBatchSize(String(data.defaultLessonFacetBudget));
    setDesiredRetentionPct(String(retentionRatioToPercent(data.desiredRetention)));
    setMaxIntervalDays(String(data.maxIntervalDays));
    setLearningStepMinutes(String(data.learningStepMinutes));
    setPrereqThresholdDays(
      formatLocaleNumber(data.prereqThresholdDays, locale, { maximumFractionDigits: 1 }),
    );
    setPrereqError(null);
    setRolloverHour(String(data.rolloverHour));
    setTimezone(data.timezone);
    setTimezoneError(null);
    setEnableFuzz(data.enableFuzz);
    setBurySiblings(data.burySiblings);
    setShowGradeTuning(data.showGradeTuning);
    setFlipFourButtons(data.flipFourButtons);
  }, [dirty, locale, settingsQuery.data]);

  if (settingsQuery.isPending || settingsQuery.isError || !settingsQuery.data) {
    return null;
  }

  const handlePrereqBlur = () => {
    const parsed = parseLocaleDecimal(prereqThresholdDays);
    if (parsed === null || parsed < PREREQ_MIN_DAYS || parsed > PREREQ_MAX_DAYS) {
      setPrereqError(t("settings.invalid_decimal", { min: PREREQ_MIN_DAYS, max: PREREQ_MAX_DAYS }));
      return;
    }
    setPrereqError(null);
    setPrereqThresholdDays(formatLocaleNumber(parsed, locale, { maximumFractionDigits: 1 }));
  };

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const parsedPrereq = parseLocaleDecimal(prereqThresholdDays);
    let hasError = false;
    if (parsedPrereq === null || parsedPrereq < PREREQ_MIN_DAYS || parsedPrereq > PREREQ_MAX_DAYS) {
      setPrereqError(t("settings.invalid_decimal", { min: PREREQ_MIN_DAYS, max: PREREQ_MAX_DAYS }));
      hasError = true;
    } else {
      setPrereqError(null);
    }
    const trimmedTimezone = timezone.trim();
    if (!isValidIanaTimezone(trimmedTimezone)) {
      setTimezoneError(t("settings.invalid_timezone"));
      hasError = true;
    } else {
      setTimezoneError(null);
    }
    if (hasError || parsedPrereq === null) {
      return;
    }
    try {
      await updateMutation.mutateAsync({
        defaultLessonFacetBudget: Number(defaultBatchSize),
        desiredRetention: retentionPercentToRatio(Number(desiredRetentionPct)),
        maxIntervalDays: Number(maxIntervalDays),
        learningStepMinutes: Number(learningStepMinutes),
        prereqThresholdDays: parsedPrereq,
        rolloverHour: Number(rolloverHour),
        timezone: trimmedTimezone,
        enableFuzz,
        burySiblings,
        showGradeTuning,
        flipFourButtons,
      });
      setPrereqThresholdDays(
        formatLocaleNumber(parsedPrereq, locale, { maximumFractionDigits: 1 }),
      );
      setDirty(false);
      toast.show(t("settings.saved"), "success");
    } catch {
      // Error surfaced inline via ApiErrorBanner
    }
  };

  return (
    <>
      <Divider variant="section" spacing="none" />
      <section className="settings-section" aria-labelledby={headingId}>
        <div className="settings-section-title srs-settings-head">
          <h2 id={headingId}>{t("settings.title")}</h2>
          <Button
            as={Link}
            variant="ghost"
            size="sm"
            leadingIcon="book-open"
            to="/guides/srs-and-scheduling"
          >
            {t("settings.guide_link")}
          </Button>
        </div>

        {updateMutation.isError && <ApiErrorBanner error={updateMutation.error} namespace="srs" />}

        <form className="settings-form" onSubmit={(e) => void handleSubmit(e)}>
          <div className="srs-settings-grid">
            <FormField>
              <FormField.Label>{t("settings.default_batch_size")}</FormField.Label>
              <FormField.Input
                type="number"
                inputMode="numeric"
                required
                min={4}
                max={30}
                value={defaultBatchSize}
                onChange={(e) => {
                  setDefaultBatchSize(e.target.value);
                  setDirty(true);
                }}
              />
              <FormField.Hint>{t("settings.hints.default_batch_size")}</FormField.Hint>
            </FormField>

            <FormField>
              <FormField.Label>{t("settings.desired_retention")}</FormField.Label>
              <FormField.Input
                type="number"
                inputMode="numeric"
                required
                min={70}
                max={97}
                step={1}
                value={desiredRetentionPct}
                onChange={(e) => {
                  setDesiredRetentionPct(e.target.value);
                  setDirty(true);
                }}
              />
              <FormField.Hint>{t("settings.hints.desired_retention")}</FormField.Hint>
            </FormField>

            <FormField>
              <FormField.Label>{t("settings.max_interval_days")}</FormField.Label>
              <FormField.Input
                type="number"
                inputMode="numeric"
                required
                min={1}
                max={36500}
                value={maxIntervalDays}
                onChange={(e) => {
                  setMaxIntervalDays(e.target.value);
                  setDirty(true);
                }}
              />
              <FormField.Hint>{t("settings.hints.max_interval_days")}</FormField.Hint>
            </FormField>

            <FormField>
              <FormField.Label>{t("settings.learning_step_minutes")}</FormField.Label>
              <FormField.Input
                type="number"
                inputMode="numeric"
                required
                min={0}
                max={30}
                value={learningStepMinutes}
                onChange={(e) => {
                  setLearningStepMinutes(e.target.value);
                  setDirty(true);
                }}
              />
              <FormField.Hint>{t("settings.hints.learning_step_minutes")}</FormField.Hint>
            </FormField>

            <FormField invalid={prereqError !== null}>
              <FormField.Label>{t("settings.prereq_threshold_days")}</FormField.Label>
              <FormField.Input
                type="text"
                inputMode="decimal"
                required
                value={prereqThresholdDays}
                onChange={(e) => {
                  setPrereqThresholdDays(e.target.value);
                  setPrereqError(null);
                  setDirty(true);
                }}
                onBlur={handlePrereqBlur}
              />
              <FormField.Hint>{t("settings.hints.prereq_threshold_days")}</FormField.Hint>
              {prereqError && <FormField.Error>{prereqError}</FormField.Error>}
            </FormField>

            <FormField>
              <FormField.Label>{t("settings.rollover_hour")}</FormField.Label>
              <FormField.Input
                type="number"
                inputMode="numeric"
                required
                min={0}
                max={23}
                value={rolloverHour}
                onChange={(e) => {
                  setRolloverHour(e.target.value);
                  setDirty(true);
                }}
              />
              <FormField.Hint>{t("settings.hints.rollover_hour")}</FormField.Hint>
            </FormField>

            <FormField invalid={timezoneError !== null}>
              <FormField.Label>{t("settings.timezone")}</FormField.Label>
              <Combobox
                inputValue={timezone}
                open={timezoneOpen}
                onOpenChange={setTimezoneOpen}
                onInputValueChange={(next) => {
                  setTimezone(next);
                  setTimezoneError(null);
                  setDirty(true);
                }}
                onSelect={(selected) => {
                  setTimezone(selected);
                  setTimezoneError(null);
                  setTimezoneOpen(false);
                  setDirty(true);
                }}
              >
                <Combobox.Input
                  required
                  maxLength={64}
                  placeholder={t("settings.timezone_placeholder")}
                  onFocus={() => setTimezoneOpen(true)}
                />
                <Combobox.Popover matchAnchorWidth>
                  <Combobox.Listbox ariaLabel={t("settings.timezone")}>
                    {timezoneMatches.map((tz) => (
                      <Option key={tz} value={tz} selected={tz === timezone.trim()}>
                        {tz}
                      </Option>
                    ))}
                  </Combobox.Listbox>
                  {timezoneMatches.length === 0 && (
                    <Combobox.Empty>{t("settings.timezone_no_matches")}</Combobox.Empty>
                  )}
                </Combobox.Popover>
              </Combobox>
              <FormField.Hint>{t("settings.hints.timezone")}</FormField.Hint>
              {deviceTimezone && deviceTimezone !== timezone.trim() && (
                <Button
                  type="button"
                  variant="ghost"
                  size="sm"
                  className="srs-tz-sync-btn"
                  onClick={() => {
                    setTimezone(deviceTimezone);
                    setTimezoneError(null);
                    setTimezoneOpen(false);
                    setDirty(true);
                  }}
                >
                  {t("settings.use_device_timezone", { timezone: deviceTimezone })}
                </Button>
              )}
              {timezoneError && <FormField.Error>{timezoneError}</FormField.Error>}
            </FormField>
          </div>

          <div className="srs-settings-toggles">
            <label className="check-row">
              <input
                type="checkbox"
                checked={enableFuzz}
                onChange={(e) => {
                  setEnableFuzz(e.target.checked);
                  setDirty(true);
                }}
              />
              <span>{t("settings.enable_fuzz")}</span>
            </label>
            <label className="check-row">
              <input
                type="checkbox"
                checked={burySiblings}
                onChange={(e) => {
                  setBurySiblings(e.target.checked);
                  setDirty(true);
                }}
              />
              <span>{t("settings.bury_siblings")}</span>
            </label>
            <label className="check-row">
              <input
                type="checkbox"
                checked={showGradeTuning}
                onChange={(e) => {
                  setShowGradeTuning(e.target.checked);
                  setDirty(true);
                }}
              />
              <span>{t("settings.show_grade_tuning")}</span>
            </label>
            <label className="check-row">
              <input
                type="checkbox"
                checked={flipFourButtons}
                onChange={(e) => {
                  setFlipFourButtons(e.target.checked);
                  setDirty(true);
                }}
              />
              <span>{t("settings.flip_four_buttons")}</span>
            </label>
          </div>

          <div>
            <Button
              type="submit"
              variant="primary"
              disabled={!dirty || updateMutation.isPending}
              aria-busy={updateMutation.isPending || undefined}
            >
              {t("settings.save")}
            </Button>
          </div>
        </form>
      </section>
    </>
  );
}
