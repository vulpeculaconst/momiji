import "./EntryOverlayEditor.css";
import type { KanjiMeaning, OverlayEntryKind } from "@momiji/core/api";
import {
  cloneOverlayValue,
  createEmptyOverlayValue,
  type EntryOverlayDeckReference,
  type EntryOverlayEditorMode,
  type EntryOverlayLockedCategory,
  type EntryOverlayValue,
  entryKindSupportsReadings,
  type OverlayCanonicalReading,
  resetPersonalOverlayValue,
} from "@momiji/core/overlays";
import {
  type FormEvent,
  type Ref,
  useEffect,
  useImperativeHandle,
  useMemo,
  useRef,
  useState,
} from "react";
import { useTranslation } from "react-i18next";
import { AlertBanner, ApiErrorBanner, Button, Divider } from "../../ui";
import { OverlayMeaningsSection } from "./OverlayMeaningsSection";
import { OverlayMnemonicsSection } from "./OverlayMnemonicsSection";
import { OverlayReadingsSection } from "./OverlayReadingsSection";
import { preventImplicitOverlayFormSubmit } from "./overlayKeyGuards";

export interface EntryOverlayEditorHandle {
  submit: () => void;
  resetPersonal: () => void;
  resetToDefaults: () => void;
}

export interface EntryOverlayEditorProps {
  ref?: Ref<EntryOverlayEditorHandle>;
  mode: EntryOverlayEditorMode;
  entryKind: OverlayEntryKind;
  canonicalReadings?: readonly OverlayCanonicalReading[];
  canonicalMeanings?: readonly KanjiMeaning[];
  locale?: string;
  value: EntryOverlayValue;
  resetKey?: string;
  deckReference?: EntryOverlayDeckReference;
  suggestedSynonyms?: readonly string[];
  onChange?: (nextValue: EntryOverlayValue) => void;
  onSave: (nextValue: EntryOverlayValue) => void | Promise<void>;
  onCancel?: () => void;
  hideFooter?: boolean;
  isSaving?: boolean;
  error?: unknown;
  className?: string;
}

const EMPTY_READINGS: readonly OverlayCanonicalReading[] = [];
const EMPTY_MEANINGS: readonly KanjiMeaning[] = [];

/**
 * Pure data-prop overlay editor shared by collection entry authoring (`mode="collection"`)
 * and personal learner overlays (`mode="personal"`), orchestrating readings, meanings, and
 * collapsed-by-default mnemonics sections with creator-locked read-only presentation.
 */
export function EntryOverlayEditor({
  ref,
  mode,
  entryKind,
  canonicalReadings = EMPTY_READINGS,
  canonicalMeanings = EMPTY_MEANINGS,
  locale = "en",
  value,
  resetKey,
  deckReference,
  suggestedSynonyms,
  onChange,
  onSave,
  onCancel,
  hideFooter = false,
  isSaving = false,
  error,
  className,
}: EntryOverlayEditorProps) {
  const { t } = useTranslation(["overlays", "common"]);

  const [draft, setDraft] = useState<EntryOverlayValue>(() => cloneOverlayValue(value));
  const draftRef = useRef<EntryOverlayValue>(draft);
  const [composerResetCount, setComposerResetCount] = useState(0);
  const [disclosureResetCount, setDisclosureResetCount] = useState(0);
  const isDirtyRef = useRef(false);
  const prevResetKeyRef = useRef(resetKey);

  const updateUnlocked = (
    locked: boolean,
    updater: (prev: EntryOverlayValue) => EntryOverlayValue,
  ) => {
    if (isSaving || locked) {
      return;
    }
    isDirtyRef.current = true;
    const next = updater(draftRef.current);
    draftRef.current = next;
    setDraft(next);
    onChange?.(next);
  };

  useEffect(() => {
    const resetKeyChanged = prevResetKeyRef.current !== resetKey;
    prevResetKeyRef.current = resetKey;
    if (resetKeyChanged) {
      isDirtyRef.current = false;
    }
    if (!resetKeyChanged && isDirtyRef.current) {
      return;
    }
    const next = cloneOverlayValue(value);
    draftRef.current = next;
    setDraft(next);
    setComposerResetCount((count) => count + 1);
    setDisclosureResetCount((count) => count + 1);
  }, [resetKey, value]);

  const lockedSet = useMemo(
    () =>
      new Set<EntryOverlayLockedCategory>(
        mode === "personal" ? (deckReference?.lockedCategories ?? []) : [],
      ),
    [deckReference?.lockedCategories, mode],
  );
  const readingsLocked = lockedSet.has("readings");
  const meaningsLocked = lockedSet.has("meanings");
  const mnemonicsLocked = lockedSet.has("mnemonics");

  const handleResetPersonal = () => {
    if (isSaving || mode !== "personal") {
      return;
    }
    setComposerResetCount((count) => count + 1);
    setDisclosureResetCount((count) => count + 1);
    isDirtyRef.current = true;
    const next = resetPersonalOverlayValue(draftRef.current, lockedSet);
    draftRef.current = next;
    setDraft(next);
    onChange?.(next);
  };

  const handleResetToDefaults = () => {
    if (isSaving || mode !== "collection") {
      return;
    }
    setComposerResetCount((count) => count + 1);
    setDisclosureResetCount((count) => count + 1);
    isDirtyRef.current = true;
    const empty = createEmptyOverlayValue();
    draftRef.current = empty;
    setDraft(empty);
    onChange?.(empty);
  };

  const submitDraft = () => {
    if (!isSaving) {
      void onSave(draftRef.current);
    }
  };

  useImperativeHandle(ref, () => ({
    submit: submitDraft,
    resetPersonal: handleResetPersonal,
    resetToDefaults: handleResetToDefaults,
  }));

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    submitDraft();
  };

  const hasAnyResettableUnlock =
    mode === "personal" && (!readingsLocked || !meaningsLocked || !mnemonicsLocked);
  const classes = className ? `entry-overlay-editor ${className}` : "entry-overlay-editor";
  const wellTone = hideFooter ? "recessed" : "default";

  const editorBody = (
    <>
      {entryKindSupportsReadings(entryKind) && (
        <>
          <OverlayReadingsSection
            entryKind={entryKind}
            canonicalReadings={canonicalReadings}
            selectionMode={draft.readingSelectionMode}
            readingRules={draft.readingRules}
            customReadings={draft.customReadings}
            isLocked={readingsLocked}
            lockedByDeckTitle={deckReference?.lockedByDeckTitle}
            effectiveReadings={deckReference?.effectiveReadings}
            wellTone={wellTone}
            isSaving={isSaving}
            resetCount={composerResetCount}
            disclosureResetCount={disclosureResetCount}
            onUpdateDraft={(updater) => updateUnlocked(readingsLocked, updater)}
          />
          <Divider variant="inset" spacing="none" />
        </>
      )}

      <OverlayMeaningsSection
        canonicalMeanings={canonicalMeanings}
        locale={locale}
        selectionMode={draft.meaningSelectionMode}
        meaningRules={draft.meaningRules}
        synonyms={draft.synonyms}
        suggestedSynonyms={suggestedSynonyms}
        isLocked={meaningsLocked}
        lockedByDeckTitle={deckReference?.lockedByDeckTitle}
        effectiveMeanings={deckReference?.effectiveMeanings}
        wellTone={wellTone}
        isSaving={isSaving}
        resetCount={composerResetCount}
        onUpdateDraft={(updater) => updateUnlocked(meaningsLocked, updater)}
      />

      <Divider variant="inset" spacing="none" />

      <OverlayMnemonicsSection
        mode={mode}
        entryKind={entryKind}
        meaningMnemonic={draft.meaningMnemonic}
        readingMnemonic={draft.readingMnemonic}
        note={draft.note}
        isLocked={mnemonicsLocked}
        deckReference={deckReference}
        wellTone={wellTone}
        isSaving={isSaving}
        disclosureResetCount={disclosureResetCount}
        onChangeField={(field, nextValue) =>
          updateUnlocked(mnemonicsLocked, (prev) => ({ ...prev, [field]: nextValue }))
        }
      />

      {typeof error === "string" && error.length > 0 ? (
        <AlertBanner tone="error">{error}</AlertBanner>
      ) : (
        <ApiErrorBanner
          error={error}
          namespace={mode === "collection" ? ["collections", "overlays"] : "overlays"}
        />
      )}
    </>
  );

  if (hideFooter) {
    return <div className={classes}>{editorBody}</div>;
  }

  return (
    <form className={classes} onSubmit={handleSubmit} onKeyDown={preventImplicitOverlayFormSubmit}>
      {editorBody}
      <Divider variant="inset" spacing="none" />
      <div className="entry-overlay-editor-footer">
        {hasAnyResettableUnlock ? (
          <Button variant="ghost" disabled={isSaving} onClick={handleResetPersonal}>
            {deckReference
              ? t("overlays:editor.reset_to_deck")
              : t("overlays:editor.reset_to_base")}
          </Button>
        ) : mode === "collection" ? (
          <Button variant="ghost" disabled={isSaving} onClick={handleResetToDefaults}>
            {t("overlays:editor.reset_to_defaults")}
          </Button>
        ) : (
          <span />
        )}
        <div className="entry-overlay-footer-actions">
          {onCancel && (
            <Button variant="ghost" disabled={isSaving} onClick={onCancel}>
              {t("overlays:editor.cancel")}
            </Button>
          )}
          <Button
            type="submit"
            variant="primary"
            disabled={isSaving}
            aria-busy={isSaving || undefined}
          >
            {t("overlays:editor.save")}
          </Button>
        </div>
      </div>
    </form>
  );
}
