import "./study.css";
import { ApiError, type PatchStudySessionSettingsDTO, type StudyCardDTO } from "@momiji/core/api";
import type { LocaleCode } from "@momiji/core/i18n";
import { validateOverlayToken } from "@momiji/core/overlays";
import { isImeComposingEvent } from "@momiji/core/shortcuts";
import { DeckSynonymError, normalizeMeaning, type StudyGradedResult } from "@momiji/core/study";
import { useApiClient, useLocale } from "@momiji/react";
import { collectionDetailQueryOptions } from "@momiji/react/collections";
import {
  isStudyConflictError,
  useAbandonStudySessionMutation,
  useAddDeckStudySynonymMutation,
  useCreateStudySessionMutation,
  useRecordCardResultMutation,
  useStudyCardController,
  useStudySessionQuery,
  useUpdateStudySettingsMutation,
} from "@momiji/react/study";
import { useQuery } from "@tanstack/react-query";
import { useCallback, useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useNavigate, useParams } from "react-router";
import { useDocumentTitle } from "../../lib/useDocumentTitle";
import { ApiErrorBanner, Button, ConfirmDialog, EmptyState, useToast } from "../../ui";
import { StudyKanjiCard } from "./StudyKanjiCardBack";
import { StudyShell } from "./StudyShell";
import { StudySummaryCard } from "./StudySummaryCard";
import { StudyVocabCard } from "./StudyVocabCard";

function isEditableElement(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) {
    return false;
  }
  const tag = target.tagName;
  return tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT" || target.isContentEditable;
}

function isInteractiveElement(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) {
    return false;
  }
  return Boolean(
    target.closest("button, a, input, textarea, select, [role='button'], [role='radio']"),
  );
}

function hasOpenOverlay(): boolean {
  return Boolean(document.querySelector("[popover]:popover-open, dialog[open]"));
}

function getSynonymCandidate(
  card: StudyCardDTO | null,
  singleValue: string,
  evaluation: StudyGradedResult | null,
  canEditDeck: boolean,
  sourceCollectionId: string | undefined,
): string | null {
  if (!card || !canEditDeck || !sourceCollectionId) {
    return null;
  }
  if (card.cardType !== "kanji_meaning" && card.cardType !== "vocab_meaning") {
    return null;
  }
  if (evaluation?.outcome !== "incorrect") {
    return null;
  }

  let candidate = "";
  if (evaluation.diff && evaluation.diff.length > 0) {
    const firstWrong = evaluation.diff.find((item) => item.status === "wrong");
    candidate = firstWrong?.text.trim() ?? "";
  } else {
    candidate = singleValue.trim();
  }

  const normalized = normalizeMeaning(candidate);
  if (!normalized) {
    return null;
  }

  const alreadyPresent = card.payload.meanings.some(
    (item) => normalizeMeaning(item.text) === normalized,
  );
  if (alreadyPresent) {
    return null;
  }
  return validateOverlayToken(candidate, [], "synonym").ok ? candidate : null;
}

function resolveSessionLocale(raw: string | undefined, fallback: LocaleCode): LocaleCode {
  return raw === "de" || raw === "en" ? raw : fallback;
}

/**
 * Distraction-free ad-hoc practice session runner mounted at `/study/:sessionId`
 * outside `AppShell`. Supports Variant D stationary-cap Kanji & Vocab cards,
 * Typed/Flip modalities, IME-safe shortcuts, deck synonym write-back, and Summary.
 */
export function StudySessionPage() {
  const { sessionId } = useParams<{ sessionId: string }>();
  const navigate = useNavigate();
  const apiClient = useApiClient();
  const uiLocale = useLocale();
  const toast = useToast();
  const { t } = useTranslation(["study", "common"]);

  const [legendOpen, setLegendOpen] = useState(false);
  const [confirmEndOpen, setConfirmEndOpen] = useState(false);
  const [actionError, setActionError] = useState<unknown>(null);

  const sessionQuery = useStudySessionQuery(sessionId);
  const session = sessionQuery.data;
  const currentCard = session?.currentCard ?? null;
  const settings = session?.settings ?? {
    modality: "typed" as const,
    meaningStrictness: "any_one" as const,
    readingStrictness: "count_shown" as const,
    okuriganaMode: "guided" as const,
  };

  useDocumentTitle(`${t("title", { ns: "study" })} — Momiji`);

  const updateSettingsMutation = useUpdateStudySettingsMutation(sessionId ?? "");
  const recordResultMutation = useRecordCardResultMutation(sessionId ?? "");
  const abandonMutation = useAbandonStudySessionMutation();
  const createSessionMutation = useCreateStudySessionMutation();
  const addSynonymMutation = useAddDeckStudySynonymMutation();

  const cardSourceCollectionId =
    currentCard?.sourceCollectionId ?? session?.source.collectionId ?? undefined;
  const activeLocale = resolveSessionLocale(session?.source.activeLocale, uiLocale);

  const deckQuery = useQuery(
    collectionDetailQueryOptions(
      apiClient,
      cardSourceCollectionId,
      activeLocale,
      Boolean(cardSourceCollectionId && session?.status === "active"),
    ),
  );
  const canEditDeck =
    deckQuery.data?.id === cardSourceCollectionId && Boolean(deckQuery.data?.permissions?.canEdit);

  const controller = useStudyCardController({
    card: currentCard,
    settings,
  });

  const handleUpdateSettings = useCallback(
    (patch: PatchStudySessionSettingsDTO) => {
      if (!sessionId) {
        return;
      }
      setActionError(null);
      updateSettingsMutation.mutate(
        { settings: patch },
        {
          onError: (err) => {
            setActionError(err);
          },
        },
      );
    },
    [sessionId, updateSettingsMutation],
  );

  const handleNextCard = useCallback(async () => {
    if (!currentCard || recordResultMutation.isPending) {
      return;
    }
    const input = controller.buildCommitInput();
    if (!input) {
      return;
    }
    setActionError(null);
    try {
      await recordResultMutation.mutateAsync({
        cardId: currentCard.id,
        input,
      });
    } catch (err) {
      if (!isStudyConflictError(err)) {
        setActionError(err);
      }
    }
  }, [controller, currentCard, recordResultMutation]);

  const handleConfirmEndPractice = useCallback(async () => {
    if (!session || abandonMutation.isPending) {
      return;
    }
    setActionError(null);
    try {
      await abandonMutation.mutateAsync(session.id);
      setConfirmEndOpen(false);
    } catch (err) {
      setActionError(err);
    }
  }, [abandonMutation, session]);

  const handlePracticeAgain = useCallback(async () => {
    if (!session || createSessionMutation.isPending) {
      return;
    }
    setActionError(null);
    try {
      const created = await createSessionMutation.mutateAsync({
        source: {
          kind: "collection",
          collectionId: session.source.collectionId,
          includeSubcollections: session.source.includeSubcollections,
        },
        options: {
          locale: activeLocale,
          cardTypes: session.cardTypes,
          order: session.order,
          retryMissed: session.retryMissed,
          settings: session.settings,
        },
      });
      void navigate(`/study/${encodeURIComponent(created.id)}`);
    } catch (err) {
      setActionError(err);
    }
  }, [activeLocale, createSessionMutation, navigate, session]);

  const synonymCandidate = getSynonymCandidate(
    currentCard,
    controller.singleValue,
    controller.evaluation,
    canEditDeck,
    cardSourceCollectionId,
  );

  const handleAddSynonym = useCallback(async () => {
    if (
      !currentCard ||
      !cardSourceCollectionId ||
      !synonymCandidate ||
      addSynonymMutation.isPending
    ) {
      return;
    }
    setActionError(null);
    try {
      await addSynonymMutation.mutateAsync({
        collectionId: cardSourceCollectionId,
        entryId: currentCard.entryId,
        locale: activeLocale,
        synonym: synonymCandidate,
      });
      controller.markSynonymAdded(synonymCandidate);
      if (controller.settledOutcome !== "correct" && !controller.overridden) {
        controller.toggleOverride();
      }
      toast.show(t("actions.synonym_added", { ns: "study", synonym: synonymCandidate }), "success");
    } catch (err) {
      setActionError(err);
    }
  }, [
    activeLocale,
    addSynonymMutation,
    cardSourceCollectionId,
    controller,
    currentCard,
    synonymCandidate,
    t,
    toast,
  ]);

  // IME-safe global keyboard shortcuts
  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if (
        event.defaultPrevented ||
        isImeComposingEvent(event) ||
        event.metaKey ||
        event.ctrlKey ||
        event.altKey ||
        confirmEndOpen
      ) {
        return;
      }

      if ((event.key === "i" || event.key === "I") && !isEditableElement(event.target)) {
        event.preventDefault();
        setLegendOpen((prev) => !prev);
        return;
      }

      if (session?.status !== "active" || !currentCard || hasOpenOverlay()) {
        return;
      }

      if (controller.phase === "front" && settings.modality === "flip") {
        if ((event.key === " " || event.key === "Enter") && !isInteractiveElement(event.target)) {
          event.preventDefault();
          controller.revealFlip();
        }
        return;
      }

      if (controller.phase === "revealed") {
        const canAdvance = controller.settledOutcome !== null;
        if (canAdvance && event.key === "Enter" && !isInteractiveElement(event.target)) {
          event.preventDefault();
          void handleNextCard();
        }
      }
    };

    window.addEventListener("keydown", onKeyDown);
    return () => {
      window.removeEventListener("keydown", onKeyDown);
    };
  }, [confirmEndOpen, controller, currentCard, handleNextCard, session, settings.modality]);

  if (sessionQuery.isPending) {
    return (
      <StudyShell legendOpen={legendOpen} onLegendOpenChange={setLegendOpen}>
        <div className="study-status-shell" role="status" aria-live="polite">
          <p className="study-status-text">{t("session.loading", { ns: "study" })}</p>
        </div>
      </StudyShell>
    );
  }

  if (sessionQuery.isError || !session) {
    const isNotFound = sessionQuery.error instanceof ApiError && sessionQuery.error.status === 404;
    return (
      <StudyShell legendOpen={legendOpen} onLegendOpenChange={setLegendOpen}>
        <div className="study-status-shell">
          {isNotFound ? (
            <EmptyState
              title={t("err.study.session_not_found", { ns: "study" })}
              action={
                <Button as={Link} variant="primary" to="/">
                  {t("nav.home", { ns: "common" })}
                </Button>
              }
            />
          ) : (
            <>
              <ApiErrorBanner error={sessionQuery.error} namespace="study" />
              <div className="study-summary-actions">
                <Button variant="primary" onClick={() => void sessionQuery.refetch()}>
                  {t("attributions.retry", { ns: "common" })}
                </Button>
                <Button as={Link} variant="ghost" to="/">
                  {t("nav.home", { ns: "common" })}
                </Button>
              </div>
            </>
          )}
        </div>
      </StudyShell>
    );
  }

  const isSummary = session.status !== "active" || !currentCard;

  return (
    <StudyShell
      progress={session.progress}
      settings={isSummary ? undefined : session.settings}
      savingSettings={updateSettingsMutation.isPending}
      showEndPractice={session.status === "active"}
      legendOpen={legendOpen}
      onLegendOpenChange={setLegendOpen}
      onUpdateSettings={isSummary ? undefined : handleUpdateSettings}
      onRequestEndPractice={() => setConfirmEndOpen(true)}
    >
      {actionError !== null && (
        <div className="study-card">
          {actionError instanceof DeckSynonymError ? (
            <ApiErrorBanner
              inlineMessage={t(`synonym_err.${actionError.reason}`, { ns: "study" })}
            />
          ) : (
            <ApiErrorBanner error={actionError} namespace="study" />
          )}
        </div>
      )}

      {isSummary ? (
        <StudySummaryCard
          session={session}
          restarting={createSessionMutation.isPending}
          onPracticeAgain={() => void handlePracticeAgain()}
        />
      ) : currentCard.cardType === "kanji_meaning" || currentCard.cardType === "kanji_reading" ? (
        <StudyKanjiCard
          card={currentCard}
          phase={controller.phase}
          modality={session.settings.modality}
          settings={session.settings}
          sourceCollectionId={session.source.collectionId}
          retryMissed={session.retryMissed}
          submitting={recordResultMutation.isPending}
          singleValue={controller.singleValue}
          slotValues={controller.slotValues}
          chipEntries={controller.chipEntries}
          chipDraft={controller.chipDraft}
          guard={controller.guard}
          evaluation={controller.evaluation}
          settledOutcome={controller.settledOutcome}
          overridden={controller.overridden}
          synonymCandidate={synonymCandidate}
          synonymAdded={controller.synonymAdded}
          addingSynonym={addSynonymMutation.isPending}
          onSingleValueChange={controller.setSingleValue}
          onSlotValueChange={controller.setSlotValue}
          onChipDraftChange={controller.setChipDraft}
          onAddChipEntry={controller.addChipEntry}
          onRemoveChipEntry={controller.removeChipEntry}
          onSubmitTyped={controller.submitTyped}
          onDontKnow={controller.submitDontKnow}
          onRevealFlip={controller.revealFlip}
          onGradeFlip={controller.gradeFlip}
          onToggleOverride={controller.toggleOverride}
          onNextCard={() => void handleNextCard()}
          onAddSynonym={synonymCandidate ? () => void handleAddSynonym() : undefined}
        />
      ) : (
        <StudyVocabCard
          card={currentCard}
          phase={controller.phase}
          modality={session.settings.modality}
          settings={session.settings}
          sourceCollectionId={session.source.collectionId}
          retryMissed={session.retryMissed}
          submitting={recordResultMutation.isPending}
          singleValue={controller.singleValue}
          slotValues={controller.slotValues}
          chipEntries={controller.chipEntries}
          chipDraft={controller.chipDraft}
          guard={controller.guard}
          evaluation={controller.evaluation}
          settledOutcome={controller.settledOutcome}
          overridden={controller.overridden}
          synonymCandidate={synonymCandidate}
          synonymAdded={controller.synonymAdded}
          addingSynonym={addSynonymMutation.isPending}
          onSingleValueChange={controller.setSingleValue}
          onSlotValueChange={controller.setSlotValue}
          onChipDraftChange={controller.setChipDraft}
          onAddChipEntry={controller.addChipEntry}
          onRemoveChipEntry={controller.removeChipEntry}
          onSubmitTyped={controller.submitTyped}
          onDontKnow={controller.submitDontKnow}
          onRevealFlip={controller.revealFlip}
          onGradeFlip={controller.gradeFlip}
          onToggleOverride={controller.toggleOverride}
          onNextCard={() => void handleNextCard()}
          onAddSynonym={synonymCandidate ? () => void handleAddSynonym() : undefined}
        />
      )}

      <ConfirmDialog
        open={confirmEndOpen}
        title={t("session.confirm_end_title", { ns: "study" })}
        description={t("session.confirm_end_body", { ns: "study" })}
        confirmLabel={t("actions.end_practice", { ns: "study" })}
        cancelLabel={t("actions.keep_practicing", { ns: "study" })}
        closeLabel={t("actions.close", { ns: "study" })}
        variant="danger"
        confirmIcon="log-out"
        busy={abandonMutation.isPending}
        onConfirm={() => void handleConfirmEndPractice()}
        onCancel={() => setConfirmEndOpen(false)}
      />
    </StudyShell>
  );
}
