import "./EntryOverlayControls.css";
import type { OverlayDTO, OverlayEntryKind } from "@momiji/core/api";
import { OVERLAY_LIMITS, validateOverlayToken } from "@momiji/core/overlays";
import { isImeComposingEvent } from "@momiji/core/shortcuts";
import {
  type FormEvent,
  type KeyboardEvent as ReactKeyboardEvent,
  useEffect,
  useId,
  useMemo,
  useRef,
  useState,
} from "react";
import { useTranslation } from "react-i18next";
import { BookmarkButton, ConfirmDialog, Icon, TokenChipInput, useToast } from "../../ui";
import { AddToCollectionDialog } from "../collections/AddToCollectionDialog";
import { useOverlayTags, usePatchOverlayMutation, useToggleBookmarkMutation } from "./hooks";
import { OverlayErrorBanner } from "./OverlayErrorBanner";

export function EntryOverlayHeaderActions({
  entryId,
  entryKind,
  entryLabel,
  overlay,
}: {
  entryId: string;
  entryKind: OverlayEntryKind;
  entryLabel: string;
  overlay: OverlayDTO | undefined;
}) {
  const { t } = useTranslation(["overlays", "collections"]);
  const toggleBookmark = useToggleBookmarkMutation();
  const [addDialogOpen, setAddDialogOpen] = useState(false);

  const bookmarked = overlay?.bookmarked ?? false;

  return (
    <div className="monograph-header-actions">
      <BookmarkButton
        bookmarked={bookmarked}
        ariaLabel={t(bookmarked ? "overlays:bookmark.aria_remove" : "overlays:bookmark.aria_add", {
          label: entryLabel,
        })}
        busy={toggleBookmark.isPending}
        onToggle={() =>
          toggleBookmark.mutate({
            entryId,
            nextBookmarked: !bookmarked,
          })
        }
      />
      <button type="button" className="btn btn-secondary" onClick={() => setAddDialogOpen(true)}>
        <Icon name="layers" className="icon-sm" />
        <span>{t("collections:actions.add_to_collection")}</span>
      </button>

      <AddToCollectionDialog
        open={addDialogOpen}
        onClose={() => setAddDialogOpen(false)}
        entryId={entryId}
        entryKind={entryKind}
        entryLabel={entryLabel}
      />
    </div>
  );
}

export function EntrySynonymsSection({
  entryId,
  overlay,
}: {
  entryId: string;
  overlay: OverlayDTO | undefined;
}) {
  const { t } = useTranslation(["overlays", "common"]);
  const patchMutation = usePatchOverlayMutation(entryId);
  const inputId = useId();
  const errorId = useId();
  const inputRef = useRef<HTMLInputElement | null>(null);
  const addTriggerRef = useRef<HTMLButtonElement | null>(null);
  const shouldFocusTriggerRef = useRef(false);

  const [adding, setAdding] = useState(false);
  const [draftValue, setDraftValue] = useState("");
  const [localError, setLocalError] = useState<string | null>(null);
  const [trackedEntryId, setTrackedEntryId] = useState(entryId);

  const synonyms = overlay?.synonyms ?? [];
  const atLimit = synonyms.length >= OVERLAY_LIMITS.maxSynonyms;

  if (trackedEntryId !== entryId) {
    setTrackedEntryId(entryId);
    setAdding(false);
    setDraftValue("");
    setLocalError(null);
    shouldFocusTriggerRef.current = false;
  }

  useEffect(() => {
    if (adding) {
      inputRef.current?.focus();
    } else if (shouldFocusTriggerRef.current) {
      shouldFocusTriggerRef.current = false;
      addTriggerRef.current?.focus();
    }
  }, [adding]);

  const startAdding = () => {
    if (atLimit || patchMutation.isPending) {
      return;
    }
    patchMutation.reset();
    setLocalError(null);
    setDraftValue("");
    setAdding(true);
  };

  const cancelAdding = (restoreFocus: boolean) => {
    setLocalError(null);
    patchMutation.reset();
    setDraftValue("");
    shouldFocusTriggerRef.current = restoreFocus;
    setAdding(false);
  };

  const handleCommit = async () => {
    if (patchMutation.isPending) {
      return;
    }
    const validation = validateOverlayToken(draftValue, synonyms, "synonym");
    if (!validation.ok) {
      switch (validation.reason) {
        case "empty":
          cancelAdding(true);
          return;
        case "invalid":
          setLocalError(t("overlays:token_validation.invalid"));
          return;
        case "too_long":
          setLocalError(
            t("overlays:token_validation.too_long", { max: OVERLAY_LIMITS.maxSynonymLength }),
          );
          return;
        case "duplicate":
          setLocalError(t("overlays:token_validation.duplicate"));
          return;
        case "too_many":
          setLocalError(
            t("overlays:token_validation.too_many", { max: OVERLAY_LIMITS.maxSynonyms }),
          );
          return;
      }
    }

    setLocalError(null);
    try {
      await patchMutation.mutateAsync({ synonyms: [...synonyms, validation.display] });
      setDraftValue("");
      setLocalError(null);
      shouldFocusTriggerRef.current = true;
      setAdding(false);
    } catch {
      // Surfaced via OverlayErrorBanner.
    }
  };

  const handleRemoveSynonym = async (index: number) => {
    if (patchMutation.isPending) {
      return;
    }
    setLocalError(null);
    patchMutation.reset();
    try {
      await patchMutation.mutateAsync({
        synonyms: synonyms.filter((_, itemIndex) => itemIndex !== index),
      });
    } catch {
      // Surfaced via OverlayErrorBanner.
    }
  };

  const handleKeyDown = (event: ReactKeyboardEvent<HTMLInputElement>) => {
    if (patchMutation.isPending || isImeComposingEvent(event.nativeEvent)) {
      return;
    }
    if (event.key === "Enter") {
      event.preventDefault();
      void handleCommit();
      return;
    }
    if (event.key === "Escape") {
      event.preventDefault();
      cancelAdding(true);
    }
  };

  const handleBlur = () => {
    if (!patchMutation.isPending && draftValue.trim().length === 0) {
      cancelAdding(false);
    }
  };

  return (
    <div className="overlay-synonyms-region">
      <div className="overlay-synonyms-row">
        {synonyms.length > 0 && (
          <>
            <span className="overlay-synonyms-label">{t("overlays:synonyms.heading")}</span>
            <ul className="overlay-synonyms-list" aria-label={t("overlays:synonyms.heading")}>
              {synonyms.map((synonym, index) => (
                <li key={synonym} className="overlay-synonym-pill">
                  <span className="overlay-synonym-text">{synonym}</span>
                  <button
                    type="button"
                    className="overlay-synonym-remove"
                    disabled={patchMutation.isPending}
                    aria-label={t("overlays:synonyms.remove_aria", { value: synonym })}
                    onClick={() => void handleRemoveSynonym(index)}
                  >
                    <Icon name="close" className="icon-sm" />
                  </button>
                </li>
              ))}
            </ul>
          </>
        )}

        {adding ? (
          <span className="overlay-synonym-inline-form">
            <input
              ref={inputRef}
              id={inputId}
              type="text"
              className="field-control overlay-synonym-inline-input"
              value={draftValue}
              placeholder={t("overlays:synonyms.add_placeholder")}
              aria-label={t("overlays:synonyms.add_aria")}
              aria-invalid={localError ? "true" : undefined}
              aria-describedby={localError ? errorId : undefined}
              disabled={patchMutation.isPending}
              onChange={(event) => {
                setLocalError(null);
                patchMutation.reset();
                setDraftValue(event.target.value);
              }}
              onKeyDown={handleKeyDown}
              onBlur={handleBlur}
            />
            <button
              type="button"
              className="overlay-synonym-confirm-btn"
              aria-label={t("overlays:synonyms.confirm")}
              disabled={patchMutation.isPending || draftValue.trim().length === 0}
              onMouseDown={(event) => event.preventDefault()}
              onClick={() => void handleCommit()}
            >
              <Icon name="check" className="icon-sm" />
            </button>
            <button
              type="button"
              className="overlay-synonym-cancel-btn"
              aria-label={t("overlays:synonyms.cancel")}
              disabled={patchMutation.isPending}
              onMouseDown={(event) => event.preventDefault()}
              onClick={() => cancelAdding(true)}
            >
              <Icon name="close" className="icon-sm" />
            </button>
          </span>
        ) : (
          <button
            ref={addTriggerRef}
            type="button"
            className="overlay-add-synonym-btn"
            disabled={atLimit || patchMutation.isPending}
            onClick={startAdding}
          >
            <Icon name="plus" className="icon-sm" />
            <span>{t("overlays:synonyms.add_button")}</span>
          </button>
        )}
      </div>

      {localError && (
        <p id={errorId} className="field-error overlay-synonym-error" role="alert">
          <Icon name="alert" className="icon-sm" />
          <span>{localError}</span>
        </p>
      )}
      {patchMutation.isError && <OverlayErrorBanner error={patchMutation.error} />}
    </div>
  );
}

export function PersonalStudyNotesSection({
  entryId,
  entryKind,
  overlay,
}: {
  entryId: string;
  entryKind: OverlayEntryKind;
  overlay: OverlayDTO | undefined;
}) {
  const { t } = useTranslation(["overlays", "common"]);
  const toast = useToast();
  const patchMutation = usePatchOverlayMutation(entryId);
  const headingId = useId();
  const meaningId = useId();
  const readingId = useId();
  const noteId = useId();
  const tagsInputId = useId();

  const meaningRef = useRef<HTMLTextAreaElement | null>(null);
  const readingRef = useRef<HTMLTextAreaElement | null>(null);
  const noteRef = useRef<HTMLTextAreaElement | null>(null);
  const editTriggerRef = useRef<HTMLButtonElement | null>(null);
  const shouldFocusEditTriggerRef = useRef(false);

  const [editing, setEditing] = useState(false);
  const [confirmClearOpen, setConfirmClearOpen] = useState(false);
  const [meaningMnemonic, setMeaningMnemonic] = useState("");
  const [readingMnemonic, setReadingMnemonic] = useState("");
  const [personalNote, setPersonalNote] = useState("");
  const [tags, setTags] = useState<string[]>([]);
  const [trackedEntryId, setTrackedEntryId] = useState(entryId);

  if (trackedEntryId !== entryId) {
    setTrackedEntryId(entryId);
    setEditing(false);
    setConfirmClearOpen(false);
    shouldFocusEditTriggerRef.current = false;
  }

  useEffect(() => {
    if (editing) {
      meaningRef.current?.focus();
    } else if (shouldFocusEditTriggerRef.current) {
      shouldFocusEditTriggerRef.current = false;
      editTriggerRef.current?.focus();
    }
  }, [editing]);

  const tagsQuery = useOverlayTags(editing);
  const tagSuggestions = useMemo(
    () => (tagsQuery.data?.items ?? []).map((item) => item.tag),
    [tagsQuery.data],
  );

  useEffect(() => {
    if (!editing) {
      setMeaningMnemonic(overlay?.meaningMnemonic ?? "");
      setReadingMnemonic(overlay?.readingMnemonic ?? "");
      setPersonalNote(overlay?.personalNote ?? "");
      setTags(overlay?.tags ?? []);
    }
  }, [
    editing,
    overlay?.meaningMnemonic,
    overlay?.readingMnemonic,
    overlay?.personalNote,
    overlay?.tags,
  ]);

  const savedMeaning = overlay?.meaningMnemonic?.trim() ?? "";
  const savedReading = entryKind === "kanji" ? (overlay?.readingMnemonic?.trim() ?? "") : "";
  const savedNote = overlay?.personalNote?.trim() ?? "";
  const savedTags = overlay?.tags ?? [];
  const hasSavedNotes = Boolean(savedMeaning || savedReading || savedNote || savedTags.length > 0);

  const startEdit = () => {
    patchMutation.reset();
    setMeaningMnemonic(overlay?.meaningMnemonic ?? "");
    setReadingMnemonic(overlay?.readingMnemonic ?? "");
    setPersonalNote(overlay?.personalNote ?? "");
    setTags(overlay?.tags ?? []);
    setEditing(true);
  };

  const handleSave = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    try {
      await patchMutation.mutateAsync({
        meaningMnemonic,
        personalNote,
        tags,
        ...(entryKind === "kanji" ? { readingMnemonic } : {}),
      });
      shouldFocusEditTriggerRef.current = true;
      setEditing(false);
      toast.show(t("overlays:notes.saved_toast"), "success");
    } catch {
      // Surfaced via OverlayErrorBanner.
    }
  };

  const handleConfirmClear = async () => {
    try {
      await patchMutation.mutateAsync({
        meaningMnemonic: "",
        personalNote: "",
        tags: [],
        ...(entryKind === "kanji" ? { readingMnemonic: "" } : {}),
      });
      setConfirmClearOpen(false);
      shouldFocusEditTriggerRef.current = true;
      setEditing(false);
      toast.show(t("overlays:notes.cleared_toast"), "success");
    } catch {
      // Surfaced via OverlayErrorBanner.
    }
  };

  return (
    <section className="monograph-section" aria-labelledby={headingId}>
      <div className="overlay-notes-header">
        <h2 id={headingId}>{t("overlays:notes.heading")}</h2>
        {!editing && (
          <button
            ref={editTriggerRef}
            type="button"
            className="btn btn-secondary"
            onClick={startEdit}
          >
            <Icon name="pencil" className="icon-sm" />
            <span>{t("overlays:notes.edit")}</span>
          </button>
        )}
      </div>

      {editing ? (
        <form className="overlay-notes-form" onSubmit={(event) => void handleSave(event)}>
          <div className="overlay-notes-field">
            <div className="overlay-field-head">
              <label className="field-label" htmlFor={meaningId}>
                {t("overlays:notes.meaning_mnemonic")}
              </label>
              {meaningMnemonic.length > 0 && (
                <button
                  type="button"
                  className="overlay-field-clear-btn"
                  aria-label={t("overlays:notes.clear_meaning_mnemonic")}
                  disabled={patchMutation.isPending}
                  onClick={() => {
                    setMeaningMnemonic("");
                    meaningRef.current?.focus();
                  }}
                >
                  {t("overlays:notes.clear_field")}
                </button>
              )}
            </div>
            <textarea
              ref={meaningRef}
              id={meaningId}
              className="field-control overlay-notes-textarea"
              maxLength={OVERLAY_LIMITS.meaningMnemonic}
              disabled={patchMutation.isPending}
              value={meaningMnemonic}
              onChange={(event) => setMeaningMnemonic(event.target.value)}
            />
          </div>

          {entryKind === "kanji" && (
            <div className="overlay-notes-field">
              <div className="overlay-field-head">
                <label className="field-label" htmlFor={readingId}>
                  {t("overlays:notes.reading_mnemonic")}
                </label>
                {readingMnemonic.length > 0 && (
                  <button
                    type="button"
                    className="overlay-field-clear-btn"
                    aria-label={t("overlays:notes.clear_reading_mnemonic")}
                    disabled={patchMutation.isPending}
                    onClick={() => {
                      setReadingMnemonic("");
                      readingRef.current?.focus();
                    }}
                  >
                    {t("overlays:notes.clear_field")}
                  </button>
                )}
              </div>
              <textarea
                ref={readingRef}
                id={readingId}
                className="field-control overlay-notes-textarea"
                maxLength={OVERLAY_LIMITS.readingMnemonic}
                disabled={patchMutation.isPending}
                value={readingMnemonic}
                onChange={(event) => setReadingMnemonic(event.target.value)}
              />
            </div>
          )}

          <div className="overlay-notes-field">
            <div className="overlay-field-head">
              <label className="field-label" htmlFor={noteId}>
                {t("overlays:notes.note")}
              </label>
              {personalNote.length > 0 && (
                <button
                  type="button"
                  className="overlay-field-clear-btn"
                  aria-label={t("overlays:notes.clear_personal_note")}
                  disabled={patchMutation.isPending}
                  onClick={() => {
                    setPersonalNote("");
                    noteRef.current?.focus();
                  }}
                >
                  {t("overlays:notes.clear_field")}
                </button>
              )}
            </div>
            <textarea
              ref={noteRef}
              id={noteId}
              className="field-control overlay-notes-textarea"
              maxLength={OVERLAY_LIMITS.personalNote}
              disabled={patchMutation.isPending}
              value={personalNote}
              onChange={(event) => setPersonalNote(event.target.value)}
            />
          </div>

          <TokenChipInput
            id={tagsInputId}
            label={t("overlays:tags.heading")}
            labelAction={
              tags.length > 0 ? (
                <button
                  type="button"
                  className="overlay-field-clear-btn"
                  aria-label={t("overlays:notes.clear_tags")}
                  disabled={patchMutation.isPending}
                  onClick={() => {
                    setTags([]);
                    document.getElementById(tagsInputId)?.focus();
                  }}
                >
                  {t("overlays:notes.clear_field")}
                </button>
              ) : undefined
            }
            tokens={tags}
            onChange={setTags}
            placeholder={t("overlays:tags.placeholder")}
            addLabel={t("overlays:tags.add")}
            formatRemoveLabel={(value) => t("overlays:tags.remove_aria", { value })}
            commitOnComma={true}
            maxTokens={OVERLAY_LIMITS.maxTags}
            maxLength={OVERLAY_LIMITS.maxTagLength}
            suggestions={tagSuggestions}
            suggestionsLabel={t("overlays:tags.suggestions_label")}
            disabled={patchMutation.isPending}
          />

          {!confirmClearOpen && <OverlayErrorBanner error={patchMutation.error} />}

          <div className="overlay-notes-footer">
            {hasSavedNotes ? (
              <button
                type="button"
                className="btn btn-danger-ghost"
                disabled={patchMutation.isPending}
                onClick={() => {
                  patchMutation.reset();
                  setConfirmClearOpen(true);
                }}
              >
                <Icon name="trash" className="icon-sm" />
                <span>{t("overlays:notes.clear")}</span>
              </button>
            ) : (
              <span />
            )}

            <div className="overlay-inline-actions">
              <button
                type="button"
                className="btn btn-ghost"
                disabled={patchMutation.isPending}
                onClick={() => {
                  patchMutation.reset();
                  shouldFocusEditTriggerRef.current = true;
                  setEditing(false);
                }}
              >
                {t("overlays:notes.cancel")}
              </button>
              <button
                type="submit"
                className="btn btn-primary"
                disabled={patchMutation.isPending}
                aria-busy={patchMutation.isPending || undefined}
              >
                {t("overlays:notes.save")}
              </button>
            </div>
          </div>
        </form>
      ) : !hasSavedNotes ? (
        <p className="loading-indicator">{t("overlays:notes.empty")}</p>
      ) : (
        <dl className="kanji-notes-list">
          {savedMeaning && (
            <div className="kanji-note-entry">
              <dt>{t("overlays:notes.meaning_mnemonic")}</dt>
              <dd className="prose">{savedMeaning}</dd>
            </div>
          )}
          {savedReading && (
            <div className="kanji-note-entry">
              <dt>{t("overlays:notes.reading_mnemonic")}</dt>
              <dd className="prose">{savedReading}</dd>
            </div>
          )}
          {savedNote && (
            <div className="kanji-note-entry">
              <dt>{t("overlays:notes.note")}</dt>
              <dd className="prose">{savedNote}</dd>
            </div>
          )}
          {savedTags.length > 0 && (
            <div className="kanji-note-entry">
              <dt>{t("overlays:tags.heading")}</dt>
              <dd className="overlay-notes-tags">
                {savedTags.map((tag) => (
                  <span key={tag} className="chip overlay-tag-chip">
                    #{tag}
                  </span>
                ))}
              </dd>
            </div>
          )}
        </dl>
      )}

      <ConfirmDialog
        open={confirmClearOpen}
        title={t("overlays:notes.clear_confirm_title")}
        description={t("overlays:notes.clear_confirm_body")}
        confirmLabel={t("overlays:notes.clear")}
        cancelLabel={t("overlays:notes.cancel")}
        variant="danger"
        busy={patchMutation.isPending}
        onConfirm={() => void handleConfirmClear()}
        onCancel={() => {
          patchMutation.reset();
          setConfirmClearOpen(false);
        }}
      >
        <OverlayErrorBanner error={patchMutation.error} />
      </ConfirmDialog>
    </section>
  );
}
