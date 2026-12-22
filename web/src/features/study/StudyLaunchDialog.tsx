import "./studyLaunch.css";
import type {
  CollectionDetailDTO,
  StudyCardType,
  StudyQueueOrder,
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
  ModalDialog,
  SegmentedControl,
  type SegmentedControlOption,
  Surface,
} from "../../ui";

const ALL_CARD_TYPES: readonly StudyCardType[] = [
  "kanji_meaning",
  "kanji_reading",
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
  const noCardTypesId = useId();

  const [cardTypes, setCardTypes] = useState<StudyCardType[]>([...ALL_CARD_TYPES]);
  const [order, setOrder] = useState<StudyQueueOrder>("shuffled_interleaved");
  const [retryMissed, setRetryMissed] = useState(true);
  const [includeSubcollections, setIncludeSubcollections] = useState(collection.childCount > 0);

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
    }
  }, [collection.childCount, open, resetCreate]);

  const orderOptions = useMemo<readonly SegmentedControlOption<StudyQueueOrder>[]>(
    () => [
      { value: "shuffled_interleaved", label: t("study:launcher.orders.shuffled_interleaved") },
      { value: "deck_interleaved", label: t("study:launcher.orders.deck_interleaved") },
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
      size="sm"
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
