import "./EntryOverlayControls.css";
import type {
  CustomReadingDTO,
  KanjiMeaning,
  OverlayDTO,
  OverlayEntryKind,
} from "@momiji/core/api";
import { isSupportedLocale } from "@momiji/core/i18n";
import { formatReadingDisplay } from "@momiji/core/lexicon";
import {
  type EntryOverlayDeckReference,
  type EntryOverlayLockedCategory,
  type EntryOverlayValue,
  editorValueToPatchPersonalOverlay,
  entryKindSupportsReadings,
  fromApiRichDoc,
  OVERLAY_LIMITS,
  type OverlayCanonicalReading,
  overlayDtoToEditorValue,
  toApiRichDoc,
  validateOverlayToken,
} from "@momiji/core/overlays";
import { areRichDocsEqual, isEmptyRichDoc, type RichDoc } from "@momiji/core/richtext";
import { isImeComposingEvent } from "@momiji/core/shortcuts";
import { useOverlayTags, usePatchOverlayMutation, useToggleBookmarkMutation } from "@momiji/react";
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
import {
  ApiErrorBanner,
  BookmarkButton,
  Button,
  ConfirmDialog,
  FormField,
  Icon,
  IconButton,
  ModalDialog,
  RichTextEditor,
  RichTextRenderer,
  Surface,
  TokenChipInput,
  useToast,
} from "../../ui";
import { AddToCollectionDialog } from "../collections/AddToCollectionDialog";
import { EntryOverlayEditor, type EntryOverlayEditorHandle } from "./EntryOverlayEditor";
import { isEnterKeyEvent, preventImplicitOverlayFormSubmit } from "./overlayKeyGuards";

const EMPTY_SYNONYMS: readonly string[] = [];
const EMPTY_LOCKED_CATEGORIES: readonly EntryOverlayLockedCategory[] = [];
const EMPTY_TAGS: readonly string[] = [];
const EMPTY_CUSTOM_READINGS: readonly CustomReadingDTO[] = [];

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
  const { t } = useTranslation(["bookmarks", "collections"]);
  const toast = useToast();
  const toggleBookmark = useToggleBookmarkMutation({
    onSuccess: (_updated, vars) => {
      toast.show(
        t(
          vars.nextBookmarked
            ? "bookmarks:bookmark.saved_toast"
            : "bookmarks:bookmark.removed_toast",
        ),
        "success",
      );
    },
  });
  const [addDialogOpen, setAddDialogOpen] = useState(false);

  const bookmarked = overlay?.bookmarked ?? false;

  return (
    <div className="monograph-header-actions">
      <BookmarkButton
        bookmarked={bookmarked}
        ariaLabel={t(
          bookmarked ? "bookmarks:bookmark.aria_remove" : "bookmarks:bookmark.aria_add",
          {
            label: entryLabel,
          },
        )}
        busy={toggleBookmark.isPending}
        onToggle={() =>
          toggleBookmark.mutate({
            entryId,
            nextBookmarked: !bookmarked,
          })
        }
      />
      <Button variant="secondary" leadingIcon="layers" onClick={() => setAddDialogOpen(true)}>
        {t("collections:actions.add_to_collection")}
      </Button>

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
  synonymsOverride,
  readOnly = false,
}: {
  entryId: string;
  overlay: OverlayDTO | undefined;
  synonymsOverride?: readonly string[];
  readOnly?: boolean;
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

  const synonyms = synonymsOverride ?? overlay?.synonyms ?? EMPTY_SYNONYMS;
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
    if (readOnly || atLimit || patchMutation.isPending) {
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
    if (readOnly || patchMutation.isPending) {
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
      const baseSynonyms = overlay?.synonyms ?? synonyms;
      await patchMutation.mutateAsync({ synonyms: [...baseSynonyms, validation.display] });
      setDraftValue("");
      setLocalError(null);
      shouldFocusTriggerRef.current = true;
      setAdding(false);
    } catch {
      // Surfaced via ApiErrorBanner.
    }
  };

  const handleRemoveSynonym = async (index: number) => {
    if (readOnly || patchMutation.isPending) {
      return;
    }
    setLocalError(null);
    patchMutation.reset();
    try {
      const baseSynonyms = overlay?.synonyms ?? synonyms;
      await patchMutation.mutateAsync({
        synonyms: baseSynonyms.filter((_, itemIndex) => itemIndex !== index),
      });
    } catch {
      // Surfaced via ApiErrorBanner.
    }
  };

  const handleKeyDown = (event: ReactKeyboardEvent<HTMLInputElement>) => {
    if (isImeComposingEvent(event.nativeEvent)) {
      if (isEnterKeyEvent(event)) {
        event.preventDefault();
        event.stopPropagation();
      }
      return;
    }
    if (patchMutation.isPending) {
      return;
    }
    if (isEnterKeyEvent(event)) {
      event.preventDefault();
      event.stopPropagation();
      void handleCommit();
      return;
    }
    if (event.key === "Escape") {
      event.preventDefault();
      event.stopPropagation();
      cancelAdding(true);
    }
  };

  const handleBlur = () => {
    if (!patchMutation.isPending && draftValue.trim().length === 0) {
      cancelAdding(false);
    }
  };

  if (readOnly && synonyms.length === 0) {
    return null;
  }

  return (
    <div className="overlay-synonyms-region">
      <div className="overlay-synonyms-row">
        {synonyms.length > 0 && (
          <>
            <span className="field-kicker">{t("overlays:synonyms.heading")}</span>
            <ul className="overlay-synonyms-list" aria-label={t("overlays:synonyms.heading")}>
              {synonyms.map((synonym, index) => (
                <li key={synonym} className="overlay-synonym-pill">
                  <span className="overlay-synonym-text">{synonym}</span>
                  {!readOnly && (
                    <button
                      type="button"
                      className="overlay-synonym-remove"
                      disabled={patchMutation.isPending}
                      aria-label={t("overlays:synonyms.remove_aria", { value: synonym })}
                      onClick={() => void handleRemoveSynonym(index)}
                    >
                      <Icon name="close" className="icon-sm" />
                    </button>
                  )}
                </li>
              ))}
            </ul>
          </>
        )}

        {!readOnly &&
          (adding ? (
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
              <IconButton
                variant="secondary"
                icon="check"
                aria-label={t("overlays:synonyms.confirm")}
                disabled={patchMutation.isPending || draftValue.trim().length === 0}
                onMouseDown={(event) => event.preventDefault()}
                onClick={() => void handleCommit()}
              />
              <IconButton
                variant="ghost"
                icon="close"
                aria-label={t("overlays:synonyms.cancel")}
                disabled={patchMutation.isPending}
                onMouseDown={(event) => event.preventDefault()}
                onClick={() => cancelAdding(true)}
              />
            </span>
          ) : (
            <button
              ref={addTriggerRef}
              type="button"
              className="token-suggest-btn"
              disabled={atLimit || patchMutation.isPending}
              onClick={startAdding}
            >
              <Icon name="plus" className="icon-sm" />
              <span>{t("overlays:synonyms.add_button")}</span>
            </button>
          ))}
      </div>

      {localError && (
        <p id={errorId} className="field-error overlay-synonym-error" role="alert">
          <Icon name="alert" className="icon-sm" />
          <span>{localError}</span>
        </p>
      )}
      {patchMutation.isError && <ApiErrorBanner error={patchMutation.error} namespace="overlays" />}
    </div>
  );
}

export function PersonalStudyNotesSection({
  entryId,
  entryKind,
  entryLabel,
  overlay,
  canonicalReadings,
  canonicalMeanings,
  deckReference,
  hideCustomizeAction = false,
  customizeOpen: externalCustomizeOpen,
  onCustomizeOpenChange,
}: {
  entryId: string;
  entryKind: OverlayEntryKind;
  entryLabel?: string;
  overlay: OverlayDTO | undefined;
  canonicalReadings?: readonly OverlayCanonicalReading[];
  canonicalMeanings?: readonly KanjiMeaning[];
  deckReference?: EntryOverlayDeckReference;
  hideCustomizeAction?: boolean;
  customizeOpen?: boolean;
  onCustomizeOpenChange?: (open: boolean) => void;
}) {
  const { t, i18n } = useTranslation(["overlays", "common"]);
  const locale = isSupportedLocale(i18n.resolvedLanguage) ? i18n.resolvedLanguage : "en";
  const toast = useToast();
  const patchMutation = usePatchOverlayMutation(entryId);
  const headingId = useId();

  const editTriggerRef = useRef<HTMLButtonElement | null>(null);
  const shouldFocusEditTriggerRef = useRef(false);
  const overlayEditorRef = useRef<EntryOverlayEditorHandle | null>(null);

  const [editing, setEditing] = useState(false);
  const [internalCustomizeOpen, setInternalCustomizeOpen] = useState(false);
  const [confirmClearOpen, setConfirmClearOpen] = useState(false);
  const [meaningMnemonic, setMeaningMnemonic] = useState<RichDoc | null>(null);
  const [readingMnemonic, setReadingMnemonic] = useState<RichDoc | null>(null);
  const [note, setNote] = useState<RichDoc | null>(null);
  const [tags, setTags] = useState<string[]>([]);
  const [trackedEntryId, setTrackedEntryId] = useState(entryId);

  const customizeOpen = externalCustomizeOpen ?? internalCustomizeOpen;
  const setCustomizeOpen = onCustomizeOpenChange ?? setInternalCustomizeOpen;

  if (trackedEntryId !== entryId) {
    setTrackedEntryId(entryId);
    setEditing(false);
    setInternalCustomizeOpen(false);
    setConfirmClearOpen(false);
    shouldFocusEditTriggerRef.current = false;
  }

  useEffect(() => {
    if (!editing && shouldFocusEditTriggerRef.current) {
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
      setMeaningMnemonic(fromApiRichDoc(overlay?.meaningMnemonic));
      setReadingMnemonic(fromApiRichDoc(overlay?.readingMnemonic));
      setNote(fromApiRichDoc(overlay?.note));
      setTags(overlay?.tags ?? []);
    }
  }, [editing, overlay?.meaningMnemonic, overlay?.readingMnemonic, overlay?.note, overlay?.tags]);

  const lockedCategories = deckReference?.lockedCategories ?? EMPTY_LOCKED_CATEGORIES;
  const mnemonicsLocked = lockedCategories.includes("mnemonics");
  const allCategoriesLocked =
    lockedCategories.includes("readings") &&
    lockedCategories.includes("meanings") &&
    mnemonicsLocked;

  const supportsReadings = entryKindSupportsReadings(entryKind);
  const savedMeaning = hideCustomizeAction ? null : fromApiRichDoc(overlay?.meaningMnemonic);
  const savedReading =
    hideCustomizeAction || !supportsReadings ? null : fromApiRichDoc(overlay?.readingMnemonic);
  const savedNote = fromApiRichDoc(overlay?.note);
  const savedTags = overlay?.tags ?? EMPTY_TAGS;
  const savedCustomReadings = hideCustomizeAction
    ? EMPTY_CUSTOM_READINGS
    : (overlay?.customReadings ?? EMPTY_CUSTOM_READINGS);
  const hasSavedNotes = Boolean(
    !isEmptyRichDoc(savedMeaning) ||
      !isEmptyRichDoc(savedReading) ||
      !isEmptyRichDoc(savedNote) ||
      savedTags.length > 0 ||
      savedCustomReadings.length > 0,
  );

  const isInlineDirty =
    (!hideCustomizeAction && !areRichDocsEqual(meaningMnemonic, savedMeaning)) ||
    (!hideCustomizeAction &&
      supportsReadings &&
      !areRichDocsEqual(readingMnemonic, savedReading)) ||
    !areRichDocsEqual(note, savedNote) ||
    tags.length !== savedTags.length ||
    tags.some((tag, idx) => tag !== savedTags[idx]);

  const startEdit = () => {
    if (mnemonicsLocked) {
      return;
    }
    patchMutation.reset();
    setMeaningMnemonic(fromApiRichDoc(overlay?.meaningMnemonic));
    setReadingMnemonic(fromApiRichDoc(overlay?.readingMnemonic));
    setNote(fromApiRichDoc(overlay?.note));
    setTags(overlay?.tags ?? []);
    setEditing(true);
  };

  const cancelEdit = () => {
    if (patchMutation.isPending) {
      return;
    }
    patchMutation.reset();
    shouldFocusEditTriggerRef.current = true;
    setEditing(false);
  };

  const commitInlineSave = async () => {
    if (patchMutation.isPending || !isInlineDirty) {
      return;
    }
    try {
      await patchMutation.mutateAsync(
        hideCustomizeAction
          ? { note: toApiRichDoc(note), tags }
          : {
              meaningMnemonic: toApiRichDoc(meaningMnemonic),
              note: toApiRichDoc(note),
              tags,
              ...(supportsReadings ? { readingMnemonic: toApiRichDoc(readingMnemonic) } : {}),
            },
      );
      shouldFocusEditTriggerRef.current = true;
      setEditing(false);
      toast.show(t("overlays:notes.saved_toast"), "success");
    } catch {
      // Surfaced via ApiErrorBanner.
    }
  };

  const handleSave = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    void commitInlineSave();
  };

  const handleConfirmClear = async () => {
    try {
      await patchMutation.mutateAsync(
        hideCustomizeAction
          ? { note: null, tags: [] }
          : {
              meaningMnemonic: null,
              note: null,
              tags: [],
              ...(supportsReadings ? { readingMnemonic: null } : {}),
            },
      );
      setConfirmClearOpen(false);
      shouldFocusEditTriggerRef.current = true;
      setEditing(false);
      toast.show(t("overlays:notes.cleared_toast"), "success");
    } catch {
      // Surfaced via ApiErrorBanner.
    }
  };

  const editorValue = useMemo(() => overlayDtoToEditorValue(overlay), [overlay]);

  const handleEditorSave = async (nextValue: EntryOverlayValue) => {
    const payload = editorValueToPatchPersonalOverlay(
      nextValue,
      entryKind,
      locale,
      lockedCategories,
    );
    await patchMutation.mutateAsync(payload);
    setCustomizeOpen(false);
    toast.show(t("overlays:notes.saved_toast"), "success");
  };

  return (
    <section className="monograph-section" aria-labelledby={headingId}>
      <div className="overlay-notes-header">
        <h2 id={headingId}>{t("overlays:notes.heading")}</h2>
        {!editing && !allCategoriesLocked && (
          <div className="overlay-notes-actions">
            {!hideCustomizeAction && (
              <Button
                variant="secondary"
                leadingIcon={deckReference ? "user" : "sliders"}
                onClick={() => {
                  patchMutation.reset();
                  setCustomizeOpen(true);
                }}
              >
                {deckReference
                  ? t("overlays:notes.customize_personal_button")
                  : t("overlays:notes.customize_button")}
              </Button>
            )}
            {!mnemonicsLocked && (
              <Button
                ref={editTriggerRef}
                variant="secondary"
                leadingIcon="pencil"
                onClick={startEdit}
              >
                {t("overlays:notes.edit")}
              </Button>
            )}
          </div>
        )}
      </div>

      {allCategoriesLocked && (
        <p className="overlay-locked-notice">
          <Icon name="lock" className="icon-sm" />
          <span>
            {deckReference?.lockedByDeckTitle
              ? t("overlays:editor.locked_by_deck", { title: deckReference.lockedByDeckTitle })
              : t("overlays:editor.locked_by_policy")}
          </span>
        </p>
      )}

      {editing ? (
        <form
          className="overlay-notes-form"
          onKeyDown={preventImplicitOverlayFormSubmit}
          onSubmit={handleSave}
        >
          {!hideCustomizeAction && (
            <FormField className="overlay-notes-field" disabled={patchMutation.isPending}>
              <FormField.Label>{t("overlays:notes.meaning_mnemonic")}</FormField.Label>
              <RichTextEditor
                variant="full"
                autoFocus
                maxRunes={OVERLAY_LIMITS.meaningMnemonic}
                value={meaningMnemonic}
                onChange={setMeaningMnemonic}
                onClear={() => setMeaningMnemonic(null)}
                clearLabel={t("overlays:notes.clear_meaning_mnemonic")}
                onCommitShortcut={() => void commitInlineSave()}
                onCancelShortcut={cancelEdit}
              />
            </FormField>
          )}

          {!hideCustomizeAction && supportsReadings && (
            <FormField className="overlay-notes-field" disabled={patchMutation.isPending}>
              <FormField.Label>{t("overlays:notes.reading_mnemonic")}</FormField.Label>
              <RichTextEditor
                variant="full"
                maxRunes={OVERLAY_LIMITS.readingMnemonic}
                value={readingMnemonic}
                onChange={setReadingMnemonic}
                onClear={() => setReadingMnemonic(null)}
                clearLabel={t("overlays:notes.clear_reading_mnemonic")}
                onCommitShortcut={() => void commitInlineSave()}
                onCancelShortcut={cancelEdit}
              />
            </FormField>
          )}

          <FormField className="overlay-notes-field" disabled={patchMutation.isPending}>
            <FormField.Label>{t("overlays:notes.note")}</FormField.Label>
            <RichTextEditor
              variant="full"
              autoFocus={hideCustomizeAction}
              maxRunes={OVERLAY_LIMITS.note}
              value={note}
              onChange={setNote}
              onClear={() => setNote(null)}
              clearLabel={t("overlays:notes.clear_personal_note")}
              onCommitShortcut={() => void commitInlineSave()}
              onCancelShortcut={cancelEdit}
            />
          </FormField>

          <TokenChipInput
            label={t("overlays:tags.heading")}
            clearAllLabel={t("overlays:notes.clear_field")}
            clearAllAriaLabel={t("overlays:notes.clear_tags")}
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

          {!confirmClearOpen && <ApiErrorBanner error={patchMutation.error} namespace="overlays" />}

          <div className="overlay-notes-footer">
            {hasSavedNotes ? (
              <Button
                variant="danger-ghost"
                leadingIcon="trash"
                disabled={patchMutation.isPending}
                onClick={() => {
                  patchMutation.reset();
                  setConfirmClearOpen(true);
                }}
              >
                {t("overlays:notes.clear")}
              </Button>
            ) : (
              <span />
            )}

            <div className="overlay-inline-actions">
              <Button variant="ghost" disabled={patchMutation.isPending} onClick={cancelEdit}>
                {t("overlays:notes.cancel")}
              </Button>
              <Button
                type="submit"
                variant="primary"
                disabled={patchMutation.isPending}
                aria-busy={patchMutation.isPending || undefined}
              >
                {t("overlays:notes.save")}
              </Button>
            </div>
          </div>
        </form>
      ) : !hasSavedNotes ? (
        <p className="field-hint">{t("overlays:notes.empty")}</p>
      ) : (
        <dl className="kanji-notes-list">
          {!isEmptyRichDoc(savedMeaning) && (
            <div className="kanji-note-entry">
              <dt>{t("overlays:notes.meaning_mnemonic")}</dt>
              <dd className="prose">
                <RichTextRenderer doc={savedMeaning} headingLevelOffset={2} />
              </dd>
            </div>
          )}
          {!isEmptyRichDoc(savedReading) && (
            <div className="kanji-note-entry">
              <dt>{t("overlays:notes.reading_mnemonic")}</dt>
              <dd className="prose">
                <RichTextRenderer doc={savedReading} headingLevelOffset={2} />
              </dd>
            </div>
          )}
          {!isEmptyRichDoc(savedNote) && (
            <div className="kanji-note-entry">
              <dt>{t("overlays:notes.note")}</dt>
              <dd className="prose">
                <RichTextRenderer doc={savedNote} headingLevelOffset={2} />
              </dd>
            </div>
          )}
          {savedCustomReadings.length > 0 && (
            <div className="kanji-note-entry">
              <dt>{t("overlays:notes.custom_readings_label")}</dt>
              <dd className="overlay-notes-tags">
                {savedCustomReadings.map((cr) => (
                  <span
                    key={`${cr.readingType}:${cr.reading}:${cr.okurigana}`}
                    className="chip"
                    lang="ja"
                  >
                    {formatReadingDisplay({ reading: cr.reading, okurigana: cr.okurigana })}
                  </span>
                ))}
              </dd>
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

      <ModalDialog
        open={customizeOpen}
        onClose={() => setCustomizeOpen(false)}
        busy={patchMutation.isPending}
        size="lg"
        mobilePresentation="sheet"
        title={t("overlays:notes.customize_title", { entry: entryLabel ?? entryId })}
      >
        <form
          onKeyDown={preventImplicitOverlayFormSubmit}
          onSubmit={(event) => {
            event.preventDefault();
            overlayEditorRef.current?.submit();
          }}
        >
          <ModalDialog.Body>
            {customizeOpen && (
              <>
                <Surface
                  variant="well"
                  tone="recessed"
                  padding="sm"
                  radius="squircle-sm"
                  className="overlay-scope-strip"
                >
                  <Icon name="user" className="icon-sm overlay-scope-strip-icon" />
                  <span>{t("overlays:editor.personal_scope_notice")}</span>
                </Surface>
                <EntryOverlayEditor
                  ref={overlayEditorRef}
                  hideFooter
                  mode="personal"
                  entryKind={entryKind}
                  canonicalReadings={canonicalReadings}
                  canonicalMeanings={canonicalMeanings}
                  locale={locale}
                  value={editorValue}
                  resetKey={entryId}
                  deckReference={deckReference}
                  isSaving={patchMutation.isPending}
                  error={patchMutation.error}
                  onCancel={() => setCustomizeOpen(false)}
                  onSave={handleEditorSave}
                />
              </>
            )}
          </ModalDialog.Body>

          <ModalDialog.Footer>
            {!allCategoriesLocked && (
              <Button
                variant="ghost"
                className="entry-overlay-reset-btn"
                disabled={patchMutation.isPending}
                onClick={() => overlayEditorRef.current?.resetPersonal()}
              >
                {deckReference
                  ? t("overlays:editor.reset_to_deck")
                  : t("overlays:editor.reset_to_base")}
              </Button>
            )}
            <Button
              variant="ghost"
              disabled={patchMutation.isPending}
              onClick={() => setCustomizeOpen(false)}
            >
              {t("overlays:editor.cancel")}
            </Button>
            <Button
              type="submit"
              variant="primary"
              disabled={patchMutation.isPending}
              aria-busy={patchMutation.isPending || undefined}
            >
              {t("overlays:editor.save")}
            </Button>
          </ModalDialog.Footer>
        </form>
      </ModalDialog>

      <ConfirmDialog
        open={confirmClearOpen}
        title={t("overlays:notes.clear_confirm_title")}
        description={
          hideCustomizeAction
            ? t("overlays:notes.clear_deck_confirm_body")
            : t("overlays:notes.clear_confirm_body")
        }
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
        <ApiErrorBanner error={patchMutation.error} namespace="overlays" />
      </ConfirmDialog>
    </section>
  );
}
