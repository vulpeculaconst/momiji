import "./srs.css";
import type { SRSEnrollmentDTO, StudyCardType } from "@momiji/core/api";
import { useUpdateSRSEnrollmentMutation } from "@momiji/react/srs";
import { useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import {
  ApiErrorBanner,
  Button,
  Icon,
  IconButton,
  Popover,
  SegmentedControl,
  type SegmentedControlOption,
} from "../../ui";
import { UnenrollDeckDialog } from "./UnenrollDeckDialog";

/** Locked display order placing Kanji Writing first inside Deck Configure. */
const CONFIGURE_CARD_TYPE_ORDER: readonly StudyCardType[] = [
  "kanji_writing",
  "kanji_meaning",
  "kanji_reading",
  "radical_naming",
  "vocab_meaning",
  "vocab_reading",
];

const DAILY_CAP_STEP = 5;
const DAILY_CAP_MAX = 500;
const DAILY_CAP_FROM_UNLIMITED = 10;

export interface DeckConfigurePopoverProps {
  enrollment: SRSEnrollmentDTO;
  uniqueActiveCardCount: number;
  triggerClassName?: string;
}

/**
 * Anchored Top-Layer disclosure popover for per-deck SRS configuration:
 * status (`Active | Paused`), priority, daily new cap, card-type overrides (`Writing` first),
 * and `Un-enroll deck` confirmation trigger. Revoked decks keep only `Un-enroll deck` enabled.
 */
export function DeckConfigurePopover({
  enrollment,
  uniqueActiveCardCount,
  triggerClassName,
}: DeckConfigurePopoverProps) {
  const { t } = useTranslation("srs");
  const updateMutation = useUpdateSRSEnrollmentMutation();
  const [unenrollOpen, setUnenrollOpen] = useState(false);

  const deckTitle = enrollment.accessible ? enrollment.title : t("home.revoked_deck");
  const controlsDisabled = !enrollment.accessible || updateMutation.isPending;

  const statusOptions = useMemo<readonly SegmentedControlOption<"active" | "paused">[]>(
    () => [
      { value: "active", label: t("configure.active") },
      { value: "paused", label: t("configure.paused") },
    ],
    [t],
  );

  const effectiveSet = useMemo(
    () => new Set<StudyCardType>(enrollment.effectiveCardTypes),
    [enrollment.effectiveCardTypes],
  );

  const handleStatusChange = (status: "active" | "paused") => {
    if (!enrollment.accessible || status === enrollment.status) {
      return;
    }
    updateMutation.mutate({
      collectionId: enrollment.rootCollectionId,
      body: { status },
    });
  };

  const handlePriorityStep = (delta: number) => {
    if (!enrollment.accessible) {
      return;
    }
    const nextPriority = Math.min(1_000_000, Math.max(0, enrollment.priority + delta));
    if (nextPriority === enrollment.priority) {
      return;
    }
    updateMutation.mutate({
      collectionId: enrollment.rootCollectionId,
      body: { priority: nextPriority },
    });
  };

  const handleCapStep = (direction: -1 | 1) => {
    if (!enrollment.accessible) {
      return;
    }
    const current = enrollment.dailyNewFacetsLimit;
    let nextCap: number | null;
    if (direction === -1) {
      if (current === null) {
        return;
      }
      nextCap = current <= DAILY_CAP_STEP ? null : current - DAILY_CAP_STEP;
    } else {
      nextCap =
        current === null
          ? DAILY_CAP_FROM_UNLIMITED
          : Math.min(DAILY_CAP_MAX, current + DAILY_CAP_STEP);
    }
    if (nextCap === current) {
      return;
    }
    updateMutation.mutate({
      collectionId: enrollment.rootCollectionId,
      body: { dailyNewFacetsLimit: nextCap },
    });
  };

  const handleToggleCardType = (cardType: StudyCardType) => {
    if (!enrollment.accessible) {
      return;
    }
    const isChecked = effectiveSet.has(cardType);
    if (isChecked && effectiveSet.size <= 1) {
      return;
    }
    const nextSet = new Set(effectiveSet);
    if (isChecked) {
      nextSet.delete(cardType);
    } else {
      nextSet.add(cardType);
    }
    const nextTypes = CONFIGURE_CARD_TYPE_ORDER.filter((type) => nextSet.has(type));
    updateMutation.mutate({
      collectionId: enrollment.rootCollectionId,
      body: {
        overrideCardTypes: true,
        enabledCardTypes: nextTypes,
      },
    });
  };

  const triggerClasses = ["btn btn-ghost btn-sm", triggerClassName].filter(Boolean).join(" ");

  return (
    <>
      <Popover align="end">
        <Popover.Trigger
          className={triggerClasses}
          aria-label={t("home.configure_aria", { title: deckTitle })}
        >
          <Icon name="sliders" className="icon-sm" />
          <span>{t("home.configure")}</span>
        </Popover.Trigger>
        <Popover.Content
          role="dialog"
          size="wide"
          className="srs-config-popover"
          ariaLabel={t("home.configure_aria", { title: deckTitle })}
        >
          {({ close }) => (
            <>
              <div className="srs-pop-head">
                <h3 className="srs-pop-title">{deckTitle}</h3>
                <IconButton
                  icon="close"
                  variant="ghost"
                  aria-label={t("configure.close")}
                  onClick={close}
                />
              </div>

              <div className="srs-pop-section">
                <span className="srs-pop-label">{t("configure.status")}</span>
                <SegmentedControl
                  size="sm"
                  ariaLabel={t("configure.status")}
                  value={enrollment.status}
                  options={statusOptions}
                  disabled={controlsDisabled}
                  onChange={handleStatusChange}
                />
              </div>

              <div className="srs-pop-section">
                <div className="srs-pop-row">
                  <span className="srs-pop-label">{t("configure.priority")}</span>
                  <div className="srs-stepper">
                    <IconButton
                      icon="minus"
                      variant="secondary"
                      iconSize="sm"
                      aria-label={t("configure.decrease_priority")}
                      disabled={controlsDisabled || enrollment.priority <= 0}
                      onClick={() => handlePriorityStep(-1)}
                    />
                    <span className="srs-stepper-val">{enrollment.priority}</span>
                    <IconButton
                      icon="plus"
                      variant="secondary"
                      iconSize="sm"
                      aria-label={t("configure.increase_priority")}
                      disabled={controlsDisabled}
                      onClick={() => handlePriorityStep(1)}
                    />
                  </div>
                </div>

                <div className="srs-pop-row">
                  <span className="srs-pop-label">{t("configure.daily_cap")}</span>
                  <div className="srs-stepper">
                    <IconButton
                      icon="minus"
                      variant="secondary"
                      iconSize="sm"
                      aria-label={t("configure.decrease_cap")}
                      disabled={controlsDisabled || enrollment.dailyNewFacetsLimit === null}
                      onClick={() => handleCapStep(-1)}
                    />
                    <span className="srs-stepper-val">
                      {enrollment.dailyNewFacetsLimit ?? t("configure.daily_cap_unlimited")}
                    </span>
                    <IconButton
                      icon="plus"
                      variant="secondary"
                      iconSize="sm"
                      aria-label={t("configure.increase_cap")}
                      disabled={
                        controlsDisabled ||
                        (enrollment.dailyNewFacetsLimit !== null &&
                          enrollment.dailyNewFacetsLimit >= DAILY_CAP_MAX)
                      }
                      onClick={() => handleCapStep(1)}
                    />
                  </div>
                </div>
              </div>

              <Popover.Divider />

              <div className="srs-pop-section">
                <span className="srs-pop-label">{t("configure.card_types")}</span>
                <div className="srs-facet-list">
                  {CONFIGURE_CARD_TYPE_ORDER.map((cardType) => {
                    const checked = effectiveSet.has(cardType);
                    const isLastEnabled = checked && effectiveSet.size <= 1;
                    return (
                      <label key={cardType} className="srs-check-item">
                        <input
                          type="checkbox"
                          checked={checked}
                          disabled={controlsDisabled || isLastEnabled}
                          onChange={() => handleToggleCardType(cardType)}
                        />
                        <span>{t(`card_types.${cardType}`)}</span>
                      </label>
                    );
                  })}
                </div>
              </div>

              {updateMutation.isError && (
                <ApiErrorBanner error={updateMutation.error} namespace="srs" />
              )}

              <Popover.Divider />

              <Button
                variant="danger-ghost"
                size="sm"
                leadingIcon="trash"
                onClick={() => {
                  close();
                  setUnenrollOpen(true);
                }}
              >
                {t("configure.unenroll")}
              </Button>
            </>
          )}
        </Popover.Content>
      </Popover>

      <UnenrollDeckDialog
        open={unenrollOpen}
        collectionId={enrollment.rootCollectionId}
        deckTitle={deckTitle}
        uniqueActiveCardCount={uniqueActiveCardCount}
        onClose={() => setUnenrollOpen(false)}
      />
    </>
  );
}
