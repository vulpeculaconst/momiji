import "../srs/srs.css";
import { useSRSSettingsQuery, useUpdateSRSSettingsMutation } from "@momiji/react/srs";
import { type FormEvent, useEffect, useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { ApiErrorBanner, Button, Divider, FormField, useToast } from "../../ui";

/**
 * FSRS-6 & Review UI preferences section mounted directly inside `AccountSettingsPage`.
 * Degrades to `null` when settings are unavailable or unmocked in non-SRS account tests.
 */
export function SRSSettingsSection() {
  const { t } = useTranslation("srs");
  const toast = useToast();
  const headingId = useId();
  const settingsQuery = useSRSSettingsQuery();
  const updateMutation = useUpdateSRSSettingsMutation();

  const [dirty, setDirty] = useState(false);
  const [defaultBatchSize, setDefaultBatchSize] = useState("10");
  const [desiredRetention, setDesiredRetention] = useState("0.9");
  const [maxIntervalDays, setMaxIntervalDays] = useState("36500");
  const [learningStepMinutes, setLearningStepMinutes] = useState("15");
  const [prereqThresholdDays, setPrereqThresholdDays] = useState("0");
  const [rolloverHour, setRolloverHour] = useState("4");
  const [timezone, setTimezone] = useState("UTC");
  const [enableFuzz, setEnableFuzz] = useState(true);
  const [burySiblings, setBurySiblings] = useState(false);
  const [showGradeTuning, setShowGradeTuning] = useState(false);
  const [flipFourButtons, setFlipFourButtons] = useState(false);

  useEffect(() => {
    const data = settingsQuery.data;
    if (!data || dirty) {
      return;
    }
    setDefaultBatchSize(String(data.defaultLessonFacetBudget));
    setDesiredRetention(String(data.desiredRetention));
    setMaxIntervalDays(String(data.maxIntervalDays));
    setLearningStepMinutes(String(data.learningStepMinutes));
    setPrereqThresholdDays(String(data.prereqThresholdDays));
    setRolloverHour(String(data.rolloverHour));
    setTimezone(data.timezone);
    setEnableFuzz(data.enableFuzz);
    setBurySiblings(data.burySiblings);
    setShowGradeTuning(data.showGradeTuning);
    setFlipFourButtons(data.flipFourButtons);
  }, [dirty, settingsQuery.data]);

  if (settingsQuery.isPending || settingsQuery.isError || !settingsQuery.data) {
    return null;
  }

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    try {
      await updateMutation.mutateAsync({
        defaultLessonFacetBudget: Number(defaultBatchSize),
        desiredRetention: Number(desiredRetention),
        maxIntervalDays: Number(maxIntervalDays),
        learningStepMinutes: Number(learningStepMinutes),
        prereqThresholdDays: Number(prereqThresholdDays),
        rolloverHour: Number(rolloverHour),
        timezone: timezone.trim(),
        enableFuzz,
        burySiblings,
        showGradeTuning,
        flipFourButtons,
      });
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
        <div className="settings-section-title">
          <h2 id={headingId}>{t("settings.title")}</h2>
        </div>

        {updateMutation.isError && <ApiErrorBanner error={updateMutation.error} namespace="srs" />}

        <form className="settings-form" onSubmit={(e) => void handleSubmit(e)}>
          <div className="srs-settings-grid">
            <FormField>
              <FormField.Label>{t("settings.default_batch_size")}</FormField.Label>
              <FormField.Input
                type="number"
                required
                min={4}
                max={30}
                value={defaultBatchSize}
                onChange={(e) => {
                  setDefaultBatchSize(e.target.value);
                  setDirty(true);
                }}
              />
            </FormField>

            <FormField>
              <FormField.Label>{t("settings.desired_retention")}</FormField.Label>
              <FormField.Input
                type="number"
                required
                min={0.7}
                max={0.97}
                step={0.01}
                value={desiredRetention}
                onChange={(e) => {
                  setDesiredRetention(e.target.value);
                  setDirty(true);
                }}
              />
            </FormField>

            <FormField>
              <FormField.Label>{t("settings.max_interval_days")}</FormField.Label>
              <FormField.Input
                type="number"
                required
                min={1}
                max={36500}
                value={maxIntervalDays}
                onChange={(e) => {
                  setMaxIntervalDays(e.target.value);
                  setDirty(true);
                }}
              />
            </FormField>

            <FormField>
              <FormField.Label>{t("settings.learning_step_minutes")}</FormField.Label>
              <FormField.Input
                type="number"
                required
                min={0}
                max={30}
                value={learningStepMinutes}
                onChange={(e) => {
                  setLearningStepMinutes(e.target.value);
                  setDirty(true);
                }}
              />
            </FormField>

            <FormField>
              <FormField.Label>{t("settings.prereq_threshold_days")}</FormField.Label>
              <FormField.Input
                type="number"
                required
                min={0}
                max={3650}
                step={0.5}
                value={prereqThresholdDays}
                onChange={(e) => {
                  setPrereqThresholdDays(e.target.value);
                  setDirty(true);
                }}
              />
            </FormField>

            <FormField>
              <FormField.Label>{t("settings.rollover_hour")}</FormField.Label>
              <FormField.Input
                type="number"
                required
                min={0}
                max={23}
                value={rolloverHour}
                onChange={(e) => {
                  setRolloverHour(e.target.value);
                  setDirty(true);
                }}
              />
            </FormField>

            <FormField>
              <FormField.Label>{t("settings.timezone")}</FormField.Label>
              <FormField.Input
                type="text"
                required
                maxLength={64}
                value={timezone}
                onChange={(e) => {
                  setTimezone(e.target.value);
                  setDirty(true);
                }}
              />
            </FormField>
          </div>

          <div className="srs-settings-toggles">
            <label className="srs-check-item">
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
            <label className="srs-check-item">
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
            <label className="srs-check-item">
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
            <label className="srs-check-item">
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
