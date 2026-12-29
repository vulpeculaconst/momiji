import "./srs.css";
import type { SRSLessonCandidateEntryDTO } from "@momiji/core/api";
import { formatLocaleNumber } from "@momiji/core/srs";
import { useTranslation } from "react-i18next";
import { Button, EntityStamp, ModalDialog } from "../../ui";

export interface LockedPrereqDialogProps {
  entry: SRSLessonCandidateEntryDTO | null;
  onClose: () => void;
  onBypass: (entry: SRSLessonCandidateEntryDTO) => void;
}

/**
 * Prerequisite inspection `<dialog>` opened when clicking a locked tile inside
 * `LessonPickerPage`. Displays each unsatisfied prerequisite with stability progress
 * (CSP-safe SVG `<rect>`) and an explicit bypass confirmation button.
 */
export function LockedPrereqDialog({ entry, onClose, onBypass }: LockedPrereqDialogProps) {
  const { t, i18n } = useTranslation("srs");
  const locale = i18n.resolvedLanguage || "en";

  return (
    <ModalDialog
      open={Boolean(entry)}
      size="sm"
      title={t("picker.locked_title")}
      description={
        entry
          ? t("picker.locked_intro", {
              display: entry.display,
              meaning: entry.primaryMeaning,
            })
          : undefined
      }
      onClose={onClose}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            {t("configure.cancel")}
          </Button>
          {entry && (
            <Button
              variant="secondary"
              leadingIcon="unlock"
              onClick={() => {
                onBypass(entry);
                onClose();
              }}
            >
              {t("picker.bypass_lock")}
            </Button>
          )}
        </>
      }
    >
      {entry && (
        <ul className="srs-prereq-list">
          {entry.missingPrerequisites.map((prereq) => {
            const current = prereq.currentStability ?? 0;
            const required = prereq.requiredStability ?? 0;
            const progressPct =
              prereq.reason === "below_stability" && required > 0
                ? Math.min(100, Math.max(0, (current / required) * 100))
                : 0;

            return (
              <li key={prereq.entryId} className="srs-prereq-row">
                <EntityStamp kind={prereq.entryKind} size="sm" decorative />
                <span className="srs-prereq-glyph" lang="ja">
                  {prereq.display}
                </span>
                <div className="srs-prereq-info">
                  <span className="srs-prereq-label">
                    {prereq.reason === "below_stability"
                      ? t("picker.prereq_stability", {
                          current: formatLocaleNumber(current, locale, {
                            minimumFractionDigits: 1,
                            maximumFractionDigits: 1,
                          }),
                          required: formatLocaleNumber(required, locale, {
                            minimumFractionDigits: 1,
                            maximumFractionDigits: 1,
                          }),
                        })
                      : t("picker.prereq_unlearned")}
                  </span>
                  {prereq.reason === "below_stability" && required > 0 && (
                    <div className="srs-prereq-bar" aria-hidden="true">
                      <svg
                        className="srs-prereq-bar-svg"
                        viewBox="0 0 100 6"
                        preserveAspectRatio="none"
                        aria-hidden="true"
                        focusable="false"
                      >
                        <rect
                          className="srs-prereq-bar-fill"
                          x={0}
                          y={0}
                          width={progressPct}
                          height={6}
                        />
                      </svg>
                    </div>
                  )}
                </div>
              </li>
            );
          })}
        </ul>
      )}
    </ModalDialog>
  );
}
