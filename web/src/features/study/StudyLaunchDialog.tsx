import "./studyLaunch.css";
import type {
  CollectionDetailDTO,
  StudyCardType,
  StudyMeaningStrictness,
  StudyModality,
  StudyOkuriganaMode,
  StudyQueueOrder,
  StudyReadingStrictness,
  StudySessionSummaryDTO,
} from "@momiji/core/api";
import { formatStudyProgress } from "@momiji/core/study";
import { useLocale } from "@momiji/react";
import { useActiveStudySessionsQuery, useCreateStudySessionMutation } from "@momiji/react/study";
import { type FormEvent, useEffect, useId, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useNavigate } from "react-router";
import {
  ApiErrorBanner,
  Button,
  Icon,
  ModalDialog,
  SegmentedControl,
  type SegmentedControlOption,
  Surface,
} from "../../ui";

const ALL_CARD_TYPES: readonly StudyCardType[] = [
  "radical_naming",
  "kanji_meaning",
  "kanji_reading",
  "kanji_writing",
  "vocab_meaning",
  "vocab_reading",
];

const EMPTY_SESSIONS: readonly StudySessionSummaryDTO[] = [];

export interface StudyLaunchDialogProps {
  open: boolean;
  onClose: () => void;
  collection: Pick<CollectionDetailDTO, "id" | "title" | "childCount">;
  /** Optional pre-fetched active sessions for this collection to avoid duplicate queries. */
  activeSessions?: readonly StudySessionSummaryDTO[];
}

/**
 * Compact modal dialog for launching an ad-hoc practice session from a deck.
 * Surfaces a quiet recessed resume strip if active session(s) already exist for this deck.
 */
export function StudyLaunchDialog({
  open,
  onClose,
  collection,
  activeSessions,
}: StudyLaunchDialogProps) {
  const { t } = useTranslation(["study", "collections"]);
  const locale = useLocale();
  const navigate = useNavigate();
  const orderLabelId = useId();
  const modalityLabelId = useId();
  const meaningStrictnessLabelId = useId();
  const readingStrictnessLabelId = useId();
  const okuriganaModeLabelId = useId();
  const noCardTypesId = useId();

  const [cardTypes, setCardTypes] = useState<StudyCardType[]>([...ALL_CARD_TYPES]);
  const [order, setOrder] = useState<StudyQueueOrder>("shuffled_interleaved");
  const [retryMissed, setRetryMissed] = useState(true);
  const [includeSubcollections, setIncludeSubcollections] = useState(collection.childCount > 0);
  const [modality, setModality] = useState<StudyModality>("typed");
  const [meaningStrictness, setMeaningStrictness] = useState<StudyMeaningStrictness>("any_one");
  const [readingStrictness, setReadingStrictness] = useState<StudyReadingStrictness>("count_shown");
  const [okuriganaMode, setOkuriganaMode] = useState<StudyOkuriganaMode>("guided");

  const hasSubcollections = collection.childCount > 0;
  const activeQuery = useActiveStudySessionsQuery(
    collection.id,
    open && activeSessions === undefined,
  );
  const resolvedActiveSessions = activeSessions ?? activeQuery.data?.items ?? EMPTY_SESSIONS;

  const createMutation = useCreateStudySessionMutation();
  const resetCreate = createMutation.reset;
  const wasOpenRef = useRef(open);

  useEffect(() => {
    const wasOpen = wasOpenRef.current;
    wasOpenRef.current = open;
    if (wasOpen && !open) {
      resetCreate();
      return;
    }
    if (!open) {
      return;
    }
    if (!wasOpen) {
      resetCreate();
      setCardTypes([...ALL_CARD_TYPES]);
      setOrder("shuffled_interleaved");
      setRetryMissed(true);
      setIncludeSubcollections(collection.childCount > 0);
      setModality("typed");
      setMeaningStrictness("any_one");
      setReadingStrictness("count_shown");
      setOkuriganaMode("guided");
    }
  }, [collection.childCount, open, resetCreate]);

  const orderOptions = useMemo<readonly SegmentedControlOption<StudyQueueOrder>[]>(
    () => [
      { value: "shuffled_interleaved", label: t("study:launcher.orders.shuffled_interleaved") },
      { value: "deck_interleaved", label: t("study:launcher.orders.deck_interleaved") },
    ],
    [t],
  );

  const modalityOptions = useMemo<readonly SegmentedControlOption<StudyModality>[]>(
    () => [
      { value: "typed", label: t("study:settings.modality.typed"), icon: "keyboard" },
      { value: "flip", label: t("study:settings.modality.flip"), icon: "flip-card" },
    ],
    [t],
  );

  const meaningStrictnessOptions = useMemo<
    readonly SegmentedControlOption<StudyMeaningStrictness>[]
  >(
    () => [
      { value: "any_one", label: t("study:settings.meaning_strictness.any") },
      { value: "all_shown", label: t("study:settings.meaning_strictness.all_shown") },
      { value: "all_hidden", label: t("study:settings.meaning_strictness.all_hidden") },
    ],
    [t],
  );

  const readingStrictnessOptions = useMemo<
    readonly SegmentedControlOption<StudyReadingStrictness>[]
  >(
    () => [
      { value: "count_shown", label: t("study:settings.reading_strictness.count_shown") },
      { value: "count_hidden", label: t("study:settings.reading_strictness.count_hidden") },
    ],
    [t],
  );

  const okuriganaModeOptions = useMemo<readonly SegmentedControlOption<StudyOkuriganaMode>[]>(
    () => [
      { value: "guided", label: t("study:settings.okurigana_mode.guided") },
      { value: "strict", label: t("study:settings.okurigana_mode.strict") },
    ],
    [t],
  );

  const toggleCardType = (type: StudyCardType) => {
    setCardTypes((prev) => {
      const next = new Set(prev);
      if (next.has(type)) {
        next.delete(type);
      } else {
        next.add(type);
      }
      return ALL_CARD_TYPES.filter((item) => next.has(item));
    });
  };

  const handleClose = () => {
    resetCreate();
    onClose();
  };

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (cardTypes.length === 0 || createMutation.isPending) {
      return;
    }
    createMutation.mutate(
      {
        source: {
          kind: "collection",
          collectionId: collection.id,
          includeSubcollections: hasSubcollections ? includeSubcollections : false,
        },
        options: {
          cardTypes,
          order,
          retryMissed,
          locale,
          settings: {
            modality,
            meaningStrictness,
            readingStrictness,
            okuriganaMode,
          },
        },
      },
      {
        onSuccess: (created) => {
          onClose();
          void navigate(`/study/${encodeURIComponent(created.id)}`);
        },
      },
    );
  };

  const hasNoCardTypes = cardTypes.length === 0;

  return (
    <ModalDialog
      open={open}
      onClose={handleClose}
      busy={createMutation.isPending}
      size="md"
      title={t("study:launcher.title")}
      description={t("study:launcher.description", { deck: collection.title })}
    >
      <form onSubmit={handleSubmit}>
        <ModalDialog.Body className="study-launch-form">
          {resolvedActiveSessions.length > 0 && (
            <Surface
              variant="well"
              tone="recessed"
              padding="sm"
              radius="squircle-sm"
              className="study-launch-resume"
            >
              <p className="study-launch-resume-title">{t("study:launcher.resume_title")}</p>
              <ul className="study-launch-resume-list">
                {resolvedActiveSessions.map((session) => (
                  <li key={session.id} className="study-launch-resume-row">
                    <span className="study-active-progress">
                      {t("study:launcher.resume_progress", {
                        progress: formatStudyProgress(session.progress),
                      })}
                    </span>
                    <Button
                      as={Link}
                      variant="secondary"
                      trailingIcon="arrow-right"
                      to={`/study/${encodeURIComponent(session.id)}`}
                      onClick={handleClose}
                    >
                      {t("study:actions.resume_practice")}
                    </Button>
                  </li>
                ))}
              </ul>
            </Surface>
          )}

          <fieldset
            className="study-launch-fieldset"
            aria-describedby={hasNoCardTypes ? noCardTypesId : undefined}
          >
            <legend className="study-launch-legend">{t("study:launcher.card_types_label")}</legend>
            <div className="study-launch-card-types">
              {ALL_CARD_TYPES.map((type) => (
                <label key={type} className="check-row">
                  <input
                    type="checkbox"
                    checked={cardTypes.includes(type)}
                    disabled={createMutation.isPending}
                    onChange={() => toggleCardType(type)}
                  />
                  <span>{t(`study:launcher.card_types.${type}`)}</span>
                </label>
              ))}
            </div>
            {hasNoCardTypes && (
              <p id={noCardTypesId} className="study-launch-hint" role="status">
                {t("study:launcher.no_card_types")}
              </p>
            )}
          </fieldset>

          <div className="study-launch-pair">
            <div className="study-launch-group">
              <span id={orderLabelId} className="study-launch-group-label">
                {t("study:launcher.order_label")}
              </span>
              <SegmentedControl
                ariaLabelledBy={orderLabelId}
                value={order}
                options={orderOptions}
                disabled={createMutation.isPending}
                onChange={setOrder}
              />
            </div>

            <div className="study-launch-group">
              <span id={modalityLabelId} className="study-launch-group-label">
                {t("study:settings.modality_label")}
              </span>
              <SegmentedControl
                ariaLabelledBy={modalityLabelId}
                value={modality}
                options={modalityOptions}
                disabled={createMutation.isPending}
                onChange={setModality}
              />
            </div>
          </div>

          {modality === "typed" && (
            <details className="study-launch-advanced">
              <summary className="study-launch-advanced-summary">
                <span>{t("study:launcher.grading_settings")}</span>
                <Icon name="chevron-down" className="icon-sm study-launch-chevron" />
              </summary>
              <div className="study-launch-advanced-body">
                <div className="study-launch-group">
                  <span id={meaningStrictnessLabelId} className="study-launch-group-label">
                    {t("study:settings.meaning_strictness_label")}
                  </span>
                  <SegmentedControl
                    ariaLabelledBy={meaningStrictnessLabelId}
                    size="md"
                    value={meaningStrictness}
                    options={meaningStrictnessOptions}
                    disabled={createMutation.isPending}
                    onChange={setMeaningStrictness}
                  />
                </div>

                <div className="study-launch-group">
                  <span id={readingStrictnessLabelId} className="study-launch-group-label">
                    {t("study:settings.reading_strictness_label")}
                  </span>
                  <SegmentedControl
                    ariaLabelledBy={readingStrictnessLabelId}
                    size="md"
                    value={readingStrictness}
                    options={readingStrictnessOptions}
                    disabled={createMutation.isPending}
                    onChange={setReadingStrictness}
                  />
                </div>

                <div className="study-launch-group">
                  <span id={okuriganaModeLabelId} className="study-launch-group-label">
                    {t("study:settings.okurigana_mode_label")}
                  </span>
                  <SegmentedControl
                    ariaLabelledBy={okuriganaModeLabelId}
                    size="md"
                    value={okuriganaMode}
                    options={okuriganaModeOptions}
                    disabled={createMutation.isPending || readingStrictness === "count_hidden"}
                    onChange={setOkuriganaMode}
                  />
                </div>
              </div>
            </details>
          )}

          <div className="study-launch-options">
            <label className="check-row">
              <input
                type="checkbox"
                checked={retryMissed}
                disabled={createMutation.isPending}
                onChange={(event) => setRetryMissed(event.target.checked)}
              />
              <span>{t("study:launcher.retry_missed")}</span>
            </label>

            {hasSubcollections && (
              <label className="check-row">
                <input
                  type="checkbox"
                  checked={includeSubcollections}
                  disabled={createMutation.isPending}
                  onChange={(event) => setIncludeSubcollections(event.target.checked)}
                />
                <span>{t("study:launcher.include_subcollections")}</span>
              </label>
            )}
          </div>

          <Link
            to="/guides/study-and-practice"
            className="study-launch-guide-link"
            onClick={handleClose}
          >
            <Icon name="book-open" className="icon-sm" />
            <span>{t("study:guides.practice_link")}</span>
          </Link>

          {createMutation.isError && (
            <ApiErrorBanner error={createMutation.error} namespace="study" />
          )}
        </ModalDialog.Body>

        <ModalDialog.Footer>
          <Button variant="ghost" disabled={createMutation.isPending} onClick={handleClose}>
            {t("collections:actions.cancel")}
          </Button>
          <Button
            type="submit"
            variant="primary"
            disabled={createMutation.isPending || hasNoCardTypes}
            aria-busy={createMutation.isPending || undefined}
          >
            {createMutation.isPending
              ? t("study:launcher.starting")
              : t("study:actions.start_practice")}
          </Button>
        </ModalDialog.Footer>
      </form>
    </ModalDialog>
  );
}
