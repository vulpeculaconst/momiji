import "./study.css";
import { ApiError, type PatchStudySessionSettingsDTO, type StudyCardDTO } from "@momiji/core/api";
import type { LocaleCode } from "@momiji/core/i18n";
import { toApiRichDoc, validateOverlayToken } from "@momiji/core/overlays";
import { isEmptyRichDoc, type RichDoc } from "@momiji/core/richtext";
import { isImeComposingEvent } from "@momiji/core/shortcuts";
import { normalizeMeaning, type StudyGradedResult } from "@momiji/core/study";
import { useLocale } from "@momiji/react";
import {
  isStudyConflictError,
  useAbandonStudySessionMutation,
  useCreateStudySessionMutation,
  usePatchStudyUserOverlayMutation,
  useRecordCardResultMutation,
  useStudyCardController,
  useStudySessionQuery,
  useUpdateStudySettingsMutation,
} from "@momiji/react/study";
import { useWritingPreferences } from "@momiji/react/writing";
import { useCallback, useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useNavigate, useParams } from "react-router";
import { useDocumentTitle } from "../../lib/useDocumentTitle";
import { webWritingPrefsStorage } from "../../lib/writingPrefsStorage";
import { ApiErrorBanner, Button, ConfirmDialog, EmptyState, useToast } from "../../ui";
import { StudyKanjiCard } from "./StudyKanjiCardBack";
import { StudyRadicalCard } from "./StudyRadicalCard";
import { StudyShell } from "./StudyShell";
import { StudySummaryCard } from "./StudySummaryCard";
import { StudyVocabCard } from "./StudyVocabCard";
import { StudyWritingCard } from "./StudyWritingCard";

function isEditableElement(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) {
    return false;
  }
  const tag = target.tagName;
  return (
    tag === "INPUT" ||
    tag === "TEXTAREA" ||
    tag === "SELECT" ||
    target.isContentEditable ||
    Boolean(target.closest("[contenteditable='true'], [contenteditable='']"))
  );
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

function hasOpenInlineEditor(): boolean {
  return Boolean(document.querySelector(".study-card [data-inline-editing='true']"));
}

function hasOpenPracticeWell(): boolean {
  return Boolean(document.querySelector(".study-card .kanji-write-well"));
}

function getSynonymCandidate(
  card: StudyCardDTO | null,
  singleValue: string,
  evaluation: StudyGradedResult | null,
): string | null {
  if (!card) {
    return null;
  }
  if (
    card.cardType !== "radical_naming" &&
    card.cardType !== "kanji_meaning" &&
    card.cardType !== "vocab_meaning"
  ) {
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

  const alreadyInMeanings = card.payload.meanings.some(
    (item) => normalizeMeaning(item.text) === normalized,
  );
  if (alreadyInMeanings) {
    return null;
  }
  const alreadyInUserSynonyms = card.payload.userSynonyms.some(
    (item) => normalizeMeaning(item) === normalized,
  );
  if (alreadyInUserSynonyms) {
    return null;
  }
  return validateOverlayToken(candidate, card.payload.userSynonyms, "synonym").ok
    ? candidate
    : null;
}

function resolveSessionLocale(raw: string | undefined, fallback: LocaleCode): LocaleCode {
  return raw === "de" || raw === "en" ? raw : fallback;
}

/**
 * Distraction-free ad-hoc practice session runner mounted at `/study/:sessionId`
 * outside `AppShell`. Supports Variant D Radical, Kanji (recall & writing), & Vocab cards,
 * Typed/Flip modalities, IME-safe shortcuts, additive personal synonym/mnemonic editing,
 * and Summary.
 */
export function StudySessionPage() {
  const { sessionId } = useParams<{ sessionId: string }>();
  const navigate = useNavigate();
  const uiLocale = useLocale();
  const toast = useToast();
  const { t } = useTranslation(["study", "common"]);

  const [legendOpen, setLegendOpen] = useState(false);
  const [confirmEndOpen, setConfirmEndOpen] = useState(false);
  const [actionError, setActionError] = useState<unknown>(null);
  const [overlayError, setOverlayError] = useState<unknown>(null);
  const activeCardIdRef = useRef<string | null>(null);
  const overlayMutationInFlightRef = useRef(false);

  const sessionQuery = useStudySessionQuery(sessionId);
  const session = sessionQuery.data;
  const currentCard = session?.currentCard ?? null;
  activeCardIdRef.current = currentCard?.id ?? null;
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
  const patchUserOverlayMutation = usePatchStudyUserOverlayMutation(sessionId ?? "");

  const activeLocale = resolveSessionLocale(session?.source.activeLocale, uiLocale);

  const {
    preferences: writingPreferences,
    setSnapAcceptedStrokes,
    setHandedness,
    setFocusCanvas,
  } = useWritingPreferences({
    storage: webWritingPrefsStorage,
  });

  const controller = useStudyCardController({
    card: currentCard,
    settings,
  });

  const isFocusCanvasActive = Boolean(
    session?.status === "active" &&
      currentCard?.cardType === "kanji_writing" &&
      controller.phase === "front" &&
      settings.modality === "typed" &&
      writingPreferences.focusCanvas,
  );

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
    if (!currentCard || recordResultMutation.isPending || overlayMutationInFlightRef.current) {
      return;
    }
    const input = controller.buildCommitInput();
    if (!input) {
      return;
    }
    setActionError(null);
    setOverlayError(null);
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
  );

  const handleAddSynonym = useCallback(async () => {
    if (
      !currentCard ||
      !synonymCandidate ||
      overlayMutationInFlightRef.current ||
      patchUserOverlayMutation.isPending ||
      (currentCard.cardType !== "radical_naming" &&
        currentCard.cardType !== "kanji_meaning" &&
        currentCard.cardType !== "vocab_meaning")
    ) {
      return;
    }
    const originCardId = currentCard.id;
    overlayMutationInFlightRef.current = true;
    setOverlayError(null);
    try {
      await patchUserOverlayMutation.mutateAsync({
        entryId: currentCard.entryId,
        patch: { synonyms: [...currentCard.payload.userSynonyms, synonymCandidate] },
      });
      if (activeCardIdRef.current !== originCardId) {
        return;
      }
      controller.markSynonymAdded(synonymCandidate);
      if (controller.settledOutcome !== "correct" && !controller.overridden) {
        controller.toggleOverride();
      }
      toast.show(t("actions.synonym_added", { ns: "study", synonym: synonymCandidate }), "success");
    } catch (err) {
      if (activeCardIdRef.current === originCardId) {
        setOverlayError(err);
      }
    } finally {
      overlayMutationInFlightRef.current = false;
    }
  }, [controller, currentCard, patchUserOverlayMutation, synonymCandidate, t, toast]);

  const handleAddUserSynonym = useCallback(
    async (synonym: string) => {
      if (
        !currentCard ||
        overlayMutationInFlightRef.current ||
        (currentCard.cardType !== "radical_naming" &&
          currentCard.cardType !== "kanji_meaning" &&
          currentCard.cardType !== "vocab_meaning")
      ) {
        return;
      }
      const originCardId = currentCard.id;
      overlayMutationInFlightRef.current = true;
      setOverlayError(null);
      try {
        await patchUserOverlayMutation.mutateAsync({
          entryId: currentCard.entryId,
          patch: { synonyms: [...currentCard.payload.userSynonyms, synonym] },
        });
        if (activeCardIdRef.current === originCardId) {
          toast.show(t("actions.synonym_added", { ns: "study", synonym }), "success");
        }
      } finally {
        overlayMutationInFlightRef.current = false;
      }
    },
    [currentCard, patchUserOverlayMutation, t, toast],
  );

  const handleRemoveUserSynonym = useCallback(
    async (synonym: string, index: number) => {
      if (
        !currentCard ||
        overlayMutationInFlightRef.current ||
        (currentCard.cardType !== "radical_naming" &&
          currentCard.cardType !== "kanji_meaning" &&
          currentCard.cardType !== "vocab_meaning")
      ) {
        return;
      }
      const originCardId = currentCard.id;
      overlayMutationInFlightRef.current = true;
      setOverlayError(null);
      try {
        const next = currentCard.payload.userSynonyms.filter((_, itemIndex) => itemIndex !== index);
        await patchUserOverlayMutation.mutateAsync({
          entryId: currentCard.entryId,
          patch: { synonyms: next },
        });
        if (activeCardIdRef.current === originCardId) {
          toast.show(t("actions.synonym_removed", { ns: "study", synonym }), "success");
        }
      } finally {
        overlayMutationInFlightRef.current = false;
      }
    },
    [currentCard, patchUserOverlayMutation, t, toast],
  );

  const handleSaveUserMnemonic = useCallback(
    async (nextValue: RichDoc | null) => {
      if (!currentCard || overlayMutationInFlightRef.current) {
        return;
      }
      const originCardId = currentCard.id;
      const isMeaning =
        currentCard.cardType === "radical_naming" ||
        currentCard.cardType === "kanji_meaning" ||
        currentCard.cardType === "kanji_writing" ||
        currentCard.cardType === "vocab_meaning";
      const payload = toApiRichDoc(nextValue);
      overlayMutationInFlightRef.current = true;
      setOverlayError(null);
      try {
        await patchUserOverlayMutation.mutateAsync({
          entryId: currentCard.entryId,
          patch: isMeaning ? { meaningMnemonic: payload } : { readingMnemonic: payload },
        });
        if (activeCardIdRef.current === originCardId) {
          toast.show(
            t(!isEmptyRichDoc(nextValue) ? "actions.mnemonic_saved" : "actions.mnemonic_cleared", {
              ns: "study",
            }),
            "success",
          );
        }
      } finally {
        overlayMutationInFlightRef.current = false;
      }
    },
    [currentCard, patchUserOverlayMutation, t, toast],
  );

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

      if (event.key === "Escape") {
        if (isFocusCanvasActive && !hasOpenOverlay() && !hasOpenInlineEditor()) {
          event.preventDefault();
          setFocusCanvas(false);
        }
        return;
      }

      if (
        (event.key === "i" || event.key === "I") &&
        !isFocusCanvasActive &&
        !isEditableElement(event.target)
      ) {
        event.preventDefault();
        setLegendOpen((prev) => !prev);
        return;
      }

      if (session?.status !== "active" || !currentCard || hasOpenOverlay()) {
        return;
      }

      if (
        controller.phase === "front" &&
        settings.modality === "typed" &&
        currentCard.cardType === "kanji_writing" &&
        (event.key === "f" || event.key === "F") &&
        !isEditableElement(event.target)
      ) {
        event.preventDefault();
        setFocusCanvas(!writingPreferences.focusCanvas);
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
        const isAdvanceKey =
          event.key === "Enter" ||
          (currentCard.cardType === "kanji_writing" && event.key === "ArrowRight");
        if (
          canAdvance &&
          isAdvanceKey &&
          !isInteractiveElement(event.target) &&
          !hasOpenInlineEditor() &&
          !hasOpenPracticeWell()
        ) {
          event.preventDefault();
          void handleNextCard();
        }
      }
    };

    window.addEventListener("keydown", onKeyDown);
    return () => {
      window.removeEventListener("keydown", onKeyDown);
    };
  }, [
    confirmEndOpen,
    controller,
    currentCard,
    handleNextCard,
    isFocusCanvasActive,
    session,
    setFocusCanvas,
    settings.modality,
    writingPreferences.focusCanvas,
  ]);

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
  const hasWritingCards =
    session.cardTypes.includes("kanji_writing") || currentCard?.cardType === "kanji_writing";

  return (
    <StudyShell
      progress={session.progress}
      settings={isSummary ? undefined : session.settings}
      savingSettings={updateSettingsMutation.isPending}
      showEndPractice={session.status === "active"}
      hasWritingCards={hasWritingCards}
      snapAcceptedStrokes={writingPreferences.snapAcceptedStrokes}
      focusCanvasActive={isFocusCanvasActive}
      legendOpen={legendOpen}
      onLegendOpenChange={setLegendOpen}
      onUpdateSettings={isSummary ? undefined : handleUpdateSettings}
      onSnapAcceptedStrokesChange={setSnapAcceptedStrokes}
      onRequestEndPractice={() => setConfirmEndOpen(true)}
    >
      {actionError !== null && (
        <div className="study-card">
          <ApiErrorBanner error={actionError} namespace="study" />
        </div>
      )}
      {overlayError !== null && (
        <div className="study-card">
          <ApiErrorBanner error={overlayError} namespace="overlays" />
        </div>
      )}

      {isSummary ? (
        <StudySummaryCard
          session={session}
          restarting={createSessionMutation.isPending}
          onPracticeAgain={() => void handlePracticeAgain()}
        />
      ) : currentCard.cardType === "radical_naming" ? (
        <StudyRadicalCard
          card={currentCard}
          phase={controller.phase}
          modality={session.settings.modality}
          settings={session.settings}
          sourceCollectionId={session.source.collectionId}
          retryMissed={session.retryMissed}
          submitting={recordResultMutation.isPending || patchUserOverlayMutation.isPending}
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
          addingSynonym={patchUserOverlayMutation.isPending}
          savingUserOverlay={patchUserOverlayMutation.isPending}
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
          onAddUserSynonym={handleAddUserSynonym}
          onRemoveUserSynonym={handleRemoveUserSynonym}
          onSaveUserMnemonic={handleSaveUserMnemonic}
        />
      ) : currentCard.cardType === "kanji_writing" ? (
        <StudyWritingCard
          card={currentCard}
          phase={controller.phase}
          modality={session.settings.modality}
          sourceCollectionId={session.source.collectionId}
          retryMissed={session.retryMissed}
          submitting={recordResultMutation.isPending || patchUserOverlayMutation.isPending}
          evaluation={controller.evaluation}
          settledOutcome={controller.settledOutcome}
          overridden={controller.overridden}
          savingUserOverlay={patchUserOverlayMutation.isPending}
          snapAcceptedStrokes={writingPreferences.snapAcceptedStrokes}
          handedness={writingPreferences.handedness}
          focusCanvas={writingPreferences.focusCanvas}
          shortcutsBlocked={confirmEndOpen}
          onHandednessChange={setHandedness}
          onFocusCanvasChange={setFocusCanvas}
          onSnapAcceptedStrokesChange={setSnapAcceptedStrokes}
          onCompleteWriting={controller.completeWriting}
          onDontKnow={controller.submitDontKnow}
          onRevealFlip={controller.revealFlip}
          onGradeFlip={controller.gradeFlip}
          onToggleOverride={controller.toggleOverride}
          onNextCard={() => void handleNextCard()}
          onSaveUserMnemonic={handleSaveUserMnemonic}
        />
      ) : currentCard.cardType === "kanji_meaning" || currentCard.cardType === "kanji_reading" ? (
        <StudyKanjiCard
          card={currentCard}
          phase={controller.phase}
          modality={session.settings.modality}
          settings={session.settings}
          sourceCollectionId={session.source.collectionId}
          retryMissed={session.retryMissed}
          submitting={recordResultMutation.isPending || patchUserOverlayMutation.isPending}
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
          addingSynonym={patchUserOverlayMutation.isPending}
          savingUserOverlay={patchUserOverlayMutation.isPending}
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
          onAddUserSynonym={handleAddUserSynonym}
          onRemoveUserSynonym={handleRemoveUserSynonym}
          onSaveUserMnemonic={handleSaveUserMnemonic}
        />
      ) : (
        <StudyVocabCard
          card={currentCard}
          phase={controller.phase}
          modality={session.settings.modality}
          settings={session.settings}
          sourceCollectionId={session.source.collectionId}
          retryMissed={session.retryMissed}
          submitting={recordResultMutation.isPending || patchUserOverlayMutation.isPending}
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
          addingSynonym={patchUserOverlayMutation.isPending}
          savingUserOverlay={patchUserOverlayMutation.isPending}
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
          onAddUserSynonym={handleAddUserSynonym}
          onRemoveUserSynonym={handleRemoveUserSynonym}
          onSaveUserMnemonic={handleSaveUserMnemonic}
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
