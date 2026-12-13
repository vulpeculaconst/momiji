import "./EntryOverlayControls.css";
import type { OverlayDTO, OverlayEntryKind } from "@momiji/core/api";
import { OVERLAY_LIMITS } from "@momiji/core/overlays";
import { type FormEvent, useEffect, useId, useMemo, useState } from "react";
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
  const [editing, setEditing] = useState(false);
  const [draftSynonyms, setDraftSynonyms] = useState<string[]>([]);
  const [trackedEntryId, setTrackedEntryId] = useState(entryId);

  const synonyms = overlay?.synonyms ?? [];

  if (trackedEntryId !== entryId) {
    setTrackedEntryId(entryId);
    setEditing(false);
    setDraftSynonyms(synonyms);
  }

  useEffect(() => {
    if (!editing) {
      setDraftSynonyms(overlay?.synonyms ?? []);
    }
  }, [editing, overlay?.synonyms]);

  const startEdit = () => {
    patchMutation.reset();
    setDraftSynonyms(synonyms);
    setEditing(true);
  };

  const handleSave = async () => {
    try {
      await patchMutation.mutateAsync({ synonyms: draftSynonyms });
      setEditing(false);
    } catch {
      // Error surfaced via OverlayErrorBanner.
    }
  };

  if (editing) {
    return (
      <div className="overlay-synonyms-region">
        <div className="overlay-synonyms-editor">
          <TokenChipInput
            label={t("overlays:synonyms.heading")}
            tokens={draftSynonyms}
            onChange={setDraftSynonyms}
            placeholder={t("overlays:synonyms.placeholder")}
            addLabel={t("overlays:tags.add")}
            formatRemoveLabel={(value) => t("overlays:synonyms.remove_aria", { value })}
            commitOnComma={true}
            maxTokens={OVERLAY_LIMITS.maxSynonyms}
            maxLength={OVERLAY_LIMITS.maxSynonymLength}
            hint={t("overlays:synonyms.hint")}
            disabled={patchMutation.isPending}
          />
          <OverlayErrorBanner error={patchMutation.error} />
          <div className="overlay-inline-actions">
            <button
              type="button"
              className="btn btn-ghost"
              disabled={patchMutation.isPending}
              onClick={() => {
                patchMutation.reset();
                setDraftSynonyms(synonyms);
                setEditing(false);
              }}
            >
              {t("overlays:notes.cancel")}
            </button>
            <button
              type="button"
              className="btn btn-primary"
              disabled={patchMutation.isPending}
              aria-busy={patchMutation.isPending || undefined}
              onClick={() => void handleSave()}
            >
              {t("overlays:notes.save")}
            </button>
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className="overlay-synonyms-region">
      {synonyms.length > 0 ? (
        <div className="overlay-synonyms-view">
          <span className="overlay-synonyms-label">{t("overlays:synonyms.heading")}</span>
          <span className="overlay-synonyms-values">{synonyms.join(" · ")}</span>
          <button
            type="button"
            className="overlay-inline-icon-btn"
            aria-label={t("overlays:synonyms.edit_aria")}
            onClick={startEdit}
          >
            <Icon name="pencil" className="icon-sm" />
          </button>
        </div>
      ) : (
        <button type="button" className="btn btn-ghost overlay-add-synonym-btn" onClick={startEdit}>
          <Icon name="plus" className="icon-sm" />
          <span>{t("overlays:synonyms.add_trigger")}</span>
        </button>
      )}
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
  }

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
          <button type="button" className="btn btn-secondary" onClick={startEdit}>
            <Icon name="pencil" className="icon-sm" />
            <span>{t("overlays:notes.edit")}</span>
          </button>
        )}
      </div>

      {editing ? (
        <form className="overlay-notes-form" onSubmit={(event) => void handleSave(event)}>
          <div className="overlay-notes-field">
            <label className="field-label" htmlFor={meaningId}>
              {t("overlays:notes.meaning_mnemonic")}
            </label>
            <textarea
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
              <label className="field-label" htmlFor={readingId}>
                {t("overlays:notes.reading_mnemonic")}
              </label>
              <textarea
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
            <label className="field-label" htmlFor={noteId}>
              {t("overlays:notes.note")}
            </label>
            <textarea
              id={noteId}
              className="field-control overlay-notes-textarea"
              maxLength={OVERLAY_LIMITS.personalNote}
              disabled={patchMutation.isPending}
              value={personalNote}
              onChange={(event) => setPersonalNote(event.target.value)}
            />
          </div>

          <TokenChipInput
            label={t("overlays:tags.heading")}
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
