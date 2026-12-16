import "./EntryOverlayEditor.css";
import type {
  CollectionContentOverlayDTO,
  KanjiMeaning,
  KanjiReading,
  OverlayDTO,
  OverlayEntryKind,
  OverlayReadingType,
  PatchOverlayInput,
  PutCollectionItemOverlayInput,
} from "@momiji/core/api";
import { formatReadingDisplay, groupKanjiReadings, splitKanjiMeanings } from "@momiji/core/lexicon";
import {
  countOverlayCodePoints,
  hasUnsafeOverlayText,
  normalizeOverlayToken,
  OVERLAY_LIMITS,
  readingNaturalKey,
} from "@momiji/core/overlays";
import { isImeComposingEvent } from "@momiji/core/shortcuts";
import type { TFunction } from "i18next";
import {
  type FormEvent,
  type KeyboardEvent as ReactKeyboardEvent,
  type Ref,
  useEffect,
  useId,
  useImperativeHandle,
  useMemo,
  useRef,
  useState,
} from "react";
import { useTranslation } from "react-i18next";
import { ApiErrorBanner } from "../../lib/ApiErrorBanner";
import {
  AlertBanner,
  Button,
  Divider,
  FormField,
  Icon,
  SegmentedControl,
  Surface,
  TokenChipInput,
} from "../../ui";

export type EntryOverlayEditorMode = "collection" | "personal";
export type EntryOverlaySelectionMode = "all_except_hidden" | "selected_only";
export type EntryOverlayLockedCategory = "readings" | "meanings" | "mnemonics";

export interface EntryOverlayReadingRule {
  type: OverlayReadingType;
  reading: string;
  okurigana: string;
}

export interface EntryOverlayCustomReading {
  type: OverlayReadingType;
  reading: string;
  okurigana: string;
  isPrimary?: boolean;
  sortOrder?: number;
}

export interface EntryOverlayMeaningRule {
  locale?: string;
  meaningNorm: string;
}

export interface EntryOverlayValue {
  readingSelectionMode: EntryOverlaySelectionMode;
  readingRules: readonly EntryOverlayReadingRule[];
  customReadings: readonly EntryOverlayCustomReading[];
  meaningSelectionMode: EntryOverlaySelectionMode;
  meaningRules: readonly EntryOverlayMeaningRule[];
  synonyms: readonly string[];
  meaningMnemonic: string;
  readingMnemonic: string;
  note: string;
}

export interface EntryOverlayDeckReference {
  deckTitle?: string;
  lockedCategories?: readonly EntryOverlayLockedCategory[];
  lockedByDeckTitle?: string;
  meaningMnemonic?: string;
  readingMnemonic?: string;
  note?: string;
  effectiveReadings?: readonly EntryOverlayCustomReading[];
  effectiveMeanings?: readonly string[];
}

export interface EntryOverlayEditorHandle {
  submit: () => void;
  resetPersonal: () => void;
}

export interface EntryOverlayEditorProps {
  ref?: Ref<EntryOverlayEditorHandle>;
  mode: EntryOverlayEditorMode;
  entryKind: OverlayEntryKind;
  canonicalReadings?: readonly KanjiReading[];
  canonicalMeanings?: readonly KanjiMeaning[];
  locale?: string;
  value: EntryOverlayValue;
  resetKey?: string;
  deckReference?: EntryOverlayDeckReference;
  onSave: (nextValue: EntryOverlayValue) => void | Promise<void>;
  onCancel?: () => void;
  hideFooter?: boolean;
  isSaving?: boolean;
  error?: unknown;
  className?: string;
}

const MAX_CUSTOM_READINGS = 20;
const EMPTY_READINGS: readonly KanjiReading[] = [];
const EMPTY_MEANINGS: readonly KanjiMeaning[] = [];

type ParsedDotReading =
  | { ok: true; reading: string; okurigana: string }
  | { ok: false; reason: "empty" | "invalid" | "too_long" };

export function parseDotReading(raw: string): ParsedDotReading {
  const normalized = raw.trim().normalize("NFC");
  if (!normalized) {
    return { ok: false, reason: "empty" };
  }
  if (hasUnsafeOverlayText(normalized, false)) {
    return { ok: false, reason: "invalid" };
  }
  const parts = normalized.split(".");
  if (parts.length > 2) {
    return { ok: false, reason: "invalid" };
  }
  const stem = parts[0]?.trim() ?? "";
  const okurigana = parts[1]?.trim() ?? "";
  if (!stem || (parts.length === 2 && !okurigana)) {
    return { ok: false, reason: "invalid" };
  }
  if (
    countOverlayCodePoints(stem) > OVERLAY_LIMITS.maxReadingLength ||
    countOverlayCodePoints(okurigana) > OVERLAY_LIMITS.maxOkuriganaLength
  ) {
    return { ok: false, reason: "too_long" };
  }
  return { ok: true, reading: stem, okurigana };
}

export function formatReadingWithOkuriganaPreview(reading: string, okurigana: string): string {
  return okurigana ? `${reading}（${okurigana}）` : reading;
}

function normalizeMeaningKey(text: string): string {
  return normalizeOverlayToken(text)?.norm ?? text.trim().normalize("NFC").toLowerCase();
}

export function createEmptyOverlayValue(): EntryOverlayValue {
  return {
    readingSelectionMode: "all_except_hidden",
    readingRules: [],
    customReadings: [],
    meaningSelectionMode: "all_except_hidden",
    meaningRules: [],
    synonyms: [],
    meaningMnemonic: "",
    readingMnemonic: "",
    note: "",
  };
}

/** Converts a personal OverlayDTO or deck CollectionContentOverlayDTO to EntryOverlayValue. */
export function overlayDtoToEditorValue(
  dto:
    | Pick<
        OverlayDTO | CollectionContentOverlayDTO,
        | "readingSelectionMode"
        | "readingRules"
        | "customReadings"
        | "meaningSelectionMode"
        | "meaningRules"
        | "synonyms"
        | "meaningMnemonic"
        | "readingMnemonic"
        | "note"
      >
    | null
    | undefined,
): EntryOverlayValue {
  if (!dto) {
    return createEmptyOverlayValue();
  }
  return {
    readingSelectionMode: dto.readingSelectionMode,
    readingRules: dto.readingRules.map((rule) => ({
      type: rule.readingType,
      reading: rule.reading,
      okurigana: rule.okurigana,
    })),
    customReadings: dto.customReadings.map((cr) => ({
      type: cr.readingType,
      reading: cr.reading,
      okurigana: cr.okurigana,
      isPrimary: cr.isPrimary,
      sortOrder: cr.sortOrder,
    })),
    meaningSelectionMode: dto.meaningSelectionMode,
    meaningRules: dto.meaningRules.map((rule) => ({
      locale: rule.locale,
      meaningNorm: rule.meaningNorm,
    })),
    synonyms: [...dto.synonyms],
    meaningMnemonic: dto.meaningMnemonic,
    readingMnemonic: dto.readingMnemonic,
    note: dto.note,
  };
}

/** Converts an EntryOverlayValue to PUT /collections/{id}/items/{entryId}/overlay payload. */
export function editorValueToPutCollectionOverlay(
  value: EntryOverlayValue,
  entryKind: OverlayEntryKind,
  defaultLocale: "en" | "de" = "en",
): PutCollectionItemOverlayInput {
  return {
    readingSelectionMode: entryKind === "kanji" ? value.readingSelectionMode : "all_except_hidden",
    readingRules:
      entryKind === "kanji"
        ? value.readingRules.map((r) => ({
            readingType: r.type,
            reading: r.reading,
            okurigana: r.okurigana,
          }))
        : [],
    customReadings:
      entryKind === "kanji"
        ? value.customReadings.map((cr, idx) => ({
            readingType: cr.type,
            reading: cr.reading,
            okurigana: cr.okurigana,
            isPrimary: cr.isPrimary ?? true,
            sortOrder: cr.sortOrder ?? idx,
          }))
        : [],
    meaningSelectionMode: value.meaningSelectionMode,
    meaningRules: value.meaningRules.map((r) => ({
      locale: r.locale === "de" ? "de" : defaultLocale,
      meaningNorm: r.meaningNorm,
    })),
    synonyms: [...value.synonyms],
    meaningMnemonic: value.meaningMnemonic,
    readingMnemonic: entryKind === "kanji" ? value.readingMnemonic : "",
    note: value.note,
  };
}

/** Converts an EntryOverlayValue to PATCH /me/overlays/{entryId} payload. */
export function editorValueToPatchPersonalOverlay(
  value: EntryOverlayValue,
  entryKind: OverlayEntryKind,
  defaultLocale: "en" | "de" = "en",
  lockedCategories: readonly EntryOverlayLockedCategory[] = [],
): PatchOverlayInput {
  const locked = new Set(lockedCategories);
  const payload: PatchOverlayInput = {};

  if (!locked.has("readings") && entryKind === "kanji") {
    payload.readingSelectionMode = value.readingSelectionMode;
    payload.readingRules = value.readingRules.map((r) => ({
      readingType: r.type,
      reading: r.reading,
      okurigana: r.okurigana,
    }));
    payload.customReadings = value.customReadings.map((cr, idx) => ({
      readingType: cr.type,
      reading: cr.reading,
      okurigana: cr.okurigana,
      isPrimary: cr.isPrimary ?? true,
      sortOrder: cr.sortOrder ?? idx,
    }));
  }

  if (!locked.has("meanings")) {
    payload.meaningSelectionMode = value.meaningSelectionMode;
    payload.meaningRules = value.meaningRules.map((r) => ({
      locale: r.locale === "de" ? "de" : defaultLocale,
      meaningNorm: r.meaningNorm,
    }));
    payload.synonyms = [...value.synonyms];
  }

  if (!locked.has("mnemonics")) {
    payload.meaningMnemonic = value.meaningMnemonic;
    payload.note = value.note;
    if (entryKind === "kanji") {
      payload.readingMnemonic = value.readingMnemonic;
    }
  }

  return payload;
}

function cloneOverlayValue(value: EntryOverlayValue): EntryOverlayValue {
  return {
    readingSelectionMode: value.readingSelectionMode,
    readingRules: value.readingRules.map((rule) => ({ ...rule })),
    customReadings: value.customReadings.map((reading) => ({ ...reading })),
    meaningSelectionMode: value.meaningSelectionMode,
    meaningRules: value.meaningRules.map((rule) => ({ ...rule })),
    synonyms: [...value.synonyms],
    meaningMnemonic: value.meaningMnemonic,
    readingMnemonic: value.readingMnemonic,
    note: value.note,
  };
}

function isReadingSelected(
  reading: Pick<KanjiReading, "type" | "reading" | "okurigana">,
  mode: EntryOverlaySelectionMode,
  ruleKeys: ReadonlySet<string>,
): boolean {
  const inRules = ruleKeys.has(readingNaturalKey(reading));
  return mode === "all_except_hidden" ? !inRules : inRules;
}

function isMeaningSelected(
  meaningText: string,
  mode: EntryOverlaySelectionMode,
  ruleNorms: ReadonlySet<string>,
): boolean {
  const inRules = ruleNorms.has(normalizeMeaningKey(meaningText));
  return mode === "all_except_hidden" ? !inRules : inRules;
}

function LockedBadge({
  deckTitle,
  t,
}: {
  deckTitle?: string;
  t: TFunction<readonly ["overlays", "common"]>;
}) {
  return (
    <span className="badge">
      <Icon name="lock" className="icon-sm" />
      <span>
        {deckTitle
          ? t("overlays:editor.locked_by_deck", { title: deckTitle })
          : t("overlays:editor.locked_by_policy")}
      </span>
    </span>
  );
}

/**
 * Pure data-prop overlay editor shared by collection entry authoring (`mode="collection"`)
 * and personal learner overlays (`mode="personal"`), supporting canonical reading/meaning
 * selection modes, dot-notation custom readings, custom synonyms, mnemonics, and read-only
 * creator-locked category presentation.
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
  onSave,
  onCancel,
  hideFooter = false,
  isSaving = false,
  error,
  className,
}: EntryOverlayEditorProps) {
  const { t } = useTranslation(["overlays", "common"]);
  const readingsHeadingId = useId();
  const meaningsHeadingId = useId();
  const mnemonicsHeadingId = useId();

  const [draft, setDraft] = useState<EntryOverlayValue>(() => cloneOverlayValue(value));
  const [composerOpen, setComposerOpen] = useState(false);
  const [customType, setCustomType] = useState<OverlayReadingType>("kun");
  const [customDotInput, setCustomDotInput] = useState("");
  const [customError, setCustomError] = useState<string | null>(null);
  const isDirtyRef = useRef(false);
  const prevResetKeyRef = useRef(resetKey);

  const updateDraft = (updater: (prev: EntryOverlayValue) => EntryOverlayValue) => {
    isDirtyRef.current = true;
    setDraft(updater);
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
    setDraft(cloneOverlayValue(value));
    setComposerOpen(false);
    setCustomDotInput("");
    setCustomError(null);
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

  const groupedReadings = useMemo(() => groupKanjiReadings(canonicalReadings), [canonicalReadings]);
  const readingRuleKeys = useMemo(
    () => new Set(draft.readingRules.map((rule) => readingNaturalKey(rule))),
    [draft.readingRules],
  );

  const sortedMeanings = useMemo(() => {
    const { primary, secondary } = splitKanjiMeanings(canonicalMeanings);
    return [...primary, ...secondary];
  }, [canonicalMeanings]);
  const meaningRuleNorms = useMemo(
    () => new Set(draft.meaningRules.map((rule) => normalizeMeaningKey(rule.meaningNorm))),
    [draft.meaningRules],
  );

  const parsedPreview = useMemo(() => {
    const trimmed = customDotInput.trim();
    if (!trimmed) {
      return null;
    }
    const parsed = parseDotReading(trimmed);
    return parsed.ok ? formatReadingWithOkuriganaPreview(parsed.reading, parsed.okurigana) : null;
  }, [customDotInput]);

  const readingTypeLabels: Record<OverlayReadingType, string> = {
    on: t("overlays:editor.group_on"),
    kun: t("overlays:editor.group_kun"),
    nanori: t("overlays:editor.group_nanori"),
  };

  const handleToggleCanonicalReading = (reading: KanjiReading) => {
    if (isSaving || readingsLocked) {
      return;
    }
    const targetKey = readingNaturalKey(reading);
    updateDraft((prev) => {
      const exists = prev.readingRules.some((r) => readingNaturalKey(r) === targetKey);
      const nextRules = exists
        ? prev.readingRules.filter((r) => readingNaturalKey(r) !== targetKey)
        : [
            ...prev.readingRules,
            {
              type: reading.type,
              reading: reading.reading.normalize("NFC").trim(),
              okurigana: reading.okurigana.normalize("NFC").trim(),
            },
          ];
      return { ...prev, readingRules: nextRules };
    });
  };

  const handleChangeReadingMode = (nextMode: EntryOverlaySelectionMode) => {
    if (isSaving || readingsLocked || nextMode === draft.readingSelectionMode) {
      return;
    }
    updateDraft((prev) => {
      const prevKeys = new Set(prev.readingRules.map((r) => readingNaturalKey(r)));
      const nextRules: EntryOverlayReadingRule[] = [];
      for (const r of canonicalReadings) {
        const active = isReadingSelected(r, prev.readingSelectionMode, prevKeys);
        const shouldStoreRule = nextMode === "all_except_hidden" ? !active : active;
        if (shouldStoreRule) {
          nextRules.push({
            type: r.type,
            reading: r.reading.normalize("NFC").trim(),
            okurigana: r.okurigana.normalize("NFC").trim(),
          });
        }
      }
      return {
        ...prev,
        readingSelectionMode: nextMode,
        readingRules: nextRules,
      };
    });
  };

  const handleQuickReadings = (preset: "all" | "primary") => {
    if (isSaving || readingsLocked) {
      return;
    }
    if (preset === "all") {
      updateDraft((prev) => ({
        ...prev,
        readingSelectionMode: "all_except_hidden",
        readingRules: [],
      }));
      return;
    }
    const primaryRules = canonicalReadings
      .filter((r) => r.isPrimary)
      .map((r) => ({
        type: r.type,
        reading: r.reading.normalize("NFC").trim(),
        okurigana: r.okurigana.normalize("NFC").trim(),
      }));
    updateDraft((prev) => ({
      ...prev,
      readingSelectionMode: "selected_only",
      readingRules: primaryRules,
    }));
  };

  const handleAddCustomReading = () => {
    if (isSaving || readingsLocked) {
      return;
    }
    const parsed = parseDotReading(customDotInput);
    if (!parsed.ok) {
      switch (parsed.reason) {
        case "empty":
          setCustomError(t("overlays:editor.reading_err_empty"));
          return;
        case "invalid":
          setCustomError(t("overlays:editor.reading_err_invalid"));
          return;
        case "too_long":
          setCustomError(t("overlays:editor.reading_err_too_long"));
          return;
      }
    }

    const candidate: EntryOverlayCustomReading = {
      type: customType,
      reading: parsed.reading,
      okurigana: parsed.okurigana,
      isPrimary: true,
      sortOrder: draft.customReadings.length,
    };
    const candidateKey = readingNaturalKey(candidate);
    if (draft.customReadings.some((r) => readingNaturalKey(r) === candidateKey)) {
      setCustomError(t("overlays:editor.reading_err_duplicate"));
      return;
    }
    if (draft.customReadings.length >= MAX_CUSTOM_READINGS) {
      setCustomError(t("overlays:editor.reading_err_too_many", { max: MAX_CUSTOM_READINGS }));
      return;
    }

    setCustomError(null);
    setCustomDotInput("");
    setComposerOpen(false);
    updateDraft((prev) => ({
      ...prev,
      customReadings: [...prev.customReadings, candidate],
    }));
  };

  const handleRemoveCustomReading = (index: number) => {
    if (isSaving || readingsLocked) {
      return;
    }
    updateDraft((prev) => ({
      ...prev,
      customReadings: prev.customReadings.filter((_, idx) => idx !== index),
    }));
  };

  const handleToggleCanonicalMeaning = (meaning: KanjiMeaning) => {
    if (isSaving || meaningsLocked) {
      return;
    }
    const norm = normalizeMeaningKey(meaning.text);
    updateDraft((prev) => {
      const exists = prev.meaningRules.some((r) => normalizeMeaningKey(r.meaningNorm) === norm);
      const nextRules = exists
        ? prev.meaningRules.filter((r) => normalizeMeaningKey(r.meaningNorm) !== norm)
        : [...prev.meaningRules, { locale, meaningNorm: norm }];
      return { ...prev, meaningRules: nextRules };
    });
  };

  const handleChangeMeaningMode = (nextMode: EntryOverlaySelectionMode) => {
    if (isSaving || meaningsLocked || nextMode === draft.meaningSelectionMode) {
      return;
    }
    updateDraft((prev) => {
      const prevNorms = new Set(prev.meaningRules.map((r) => normalizeMeaningKey(r.meaningNorm)));
      const nextRules: EntryOverlayMeaningRule[] = [];
      for (const m of sortedMeanings) {
        const active = isMeaningSelected(m.text, prev.meaningSelectionMode, prevNorms);
        const shouldStore = nextMode === "all_except_hidden" ? !active : active;
        if (shouldStore) {
          nextRules.push({ locale, meaningNorm: normalizeMeaningKey(m.text) });
        }
      }
      return {
        ...prev,
        meaningSelectionMode: nextMode,
        meaningRules: nextRules,
      };
    });
  };

  const handleQuickMeanings = (preset: "all" | "primary") => {
    if (isSaving || meaningsLocked) {
      return;
    }
    if (preset === "all") {
      updateDraft((prev) => ({
        ...prev,
        meaningSelectionMode: "all_except_hidden",
        meaningRules: [],
      }));
      return;
    }
    const primaryRules = sortedMeanings
      .filter((m) => m.isPrimary)
      .map((m) => ({ locale, meaningNorm: normalizeMeaningKey(m.text) }));
    updateDraft((prev) => ({
      ...prev,
      meaningSelectionMode: "selected_only",
      meaningRules: primaryRules,
    }));
  };

  const handleResetPersonal = () => {
    if (isSaving || mode !== "personal") {
      return;
    }
    setCustomError(null);
    setComposerOpen(false);
    setCustomDotInput("");
    updateDraft((prev) => ({
      ...prev,
      ...(readingsLocked
        ? {}
        : {
            readingSelectionMode: "all_except_hidden",
            readingRules: [],
            customReadings: [],
          }),
      ...(meaningsLocked
        ? {}
        : {
            meaningSelectionMode: "all_except_hidden",
            meaningRules: [],
            synonyms: [],
          }),
      ...(mnemonicsLocked
        ? {}
        : {
            meaningMnemonic: "",
            readingMnemonic: "",
            note: "",
          }),
    }));
  };

  const submitDraft = () => {
    if (isSaving) {
      return;
    }
    void onSave(draft);
  };

  useImperativeHandle(ref, () => ({
    submit: submitDraft,
    resetPersonal: handleResetPersonal,
  }));

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    submitDraft();
  };

  const handleComposerKeyDown = (event: ReactKeyboardEvent<HTMLInputElement>) => {
    if (isImeComposingEvent(event.nativeEvent)) {
      event.preventDefault();
      return;
    }
    if (event.key === "Enter") {
      event.preventDefault();
      handleAddCustomReading();
    } else if (event.key === "Escape") {
      event.preventDefault();
      setCustomError(null);
      setCustomDotInput("");
      setComposerOpen(false);
    }
  };

  const hasDeckReferenceText =
    mode === "personal" &&
    Boolean(
      deckReference?.meaningMnemonic?.trim() ||
        (entryKind === "kanji" && deckReference?.readingMnemonic?.trim()) ||
        deckReference?.note?.trim(),
    );

  const hasAnyResettableUnlock =
    mode === "personal" && (!readingsLocked || !meaningsLocked || !mnemonicsLocked);

  const readingGroups: Array<{ type: OverlayReadingType; label: string; items: KanjiReading[] }> = [
    { type: "on", label: t("overlays:editor.group_on"), items: groupedReadings.on },
    { type: "kun", label: t("overlays:editor.group_kun"), items: groupedReadings.kun },
    { type: "nanori", label: t("overlays:editor.group_nanori"), items: groupedReadings.nanori },
  ];

  const classes = className ? `entry-overlay-editor ${className}` : "entry-overlay-editor";
  const referenceDeckTitle = deckReference?.deckTitle ?? deckReference?.lockedByDeckTitle;
  const wellTone = hideFooter ? "recessed" : "default";

  const editorBody = (
    <>
      {entryKind === "kanji" && (
        <section className="entry-overlay-section" aria-labelledby={readingsHeadingId}>
          <div className="entry-overlay-section-head">
            <h3 id={readingsHeadingId} className="entry-overlay-section-title">
              {t("overlays:editor.readings_heading")}
            </h3>
            {readingsLocked && <LockedBadge deckTitle={deckReference?.lockedByDeckTitle} t={t} />}
          </div>

          {readingsLocked ? (
            <Surface
              variant="well"
              tone={wellTone}
              padding="sm"
              radius="squircle-sm"
              className="entry-overlay-readonly-block"
            >
              <ul className="entry-overlay-pill-list">
                {(deckReference?.effectiveReadings && deckReference.effectiveReadings.length > 0
                  ? deckReference.effectiveReadings.map((r) => ({
                      key: readingNaturalKey(r),
                      label: formatReadingWithOkuriganaPreview(r.reading, r.okurigana),
                    }))
                  : canonicalReadings
                      .filter((r) =>
                        isReadingSelected(r, draft.readingSelectionMode, readingRuleKeys),
                      )
                      .map((r) => ({
                        key: readingNaturalKey(r),
                        label: formatReadingDisplay(r),
                      }))
                ).map((item) => (
                  <li key={item.key}>
                    <span className="chip" lang="ja">
                      {item.label}
                    </span>
                  </li>
                ))}
              </ul>
            </Surface>
          ) : (
            <>
              {canonicalReadings.length > 0 && (
                <>
                  <div className="entry-overlay-mode-bar">
                    <SegmentedControl
                      size="sm"
                      mode="radio"
                      ariaLabel={t("overlays:editor.selection_mode_label")}
                      value={draft.readingSelectionMode}
                      options={[
                        {
                          value: "all_except_hidden",
                          label: t("overlays:editor.selection_all_except_hidden"),
                        },
                        {
                          value: "selected_only",
                          label: t("overlays:editor.selection_selected_only"),
                        },
                      ]}
                      disabled={isSaving}
                      onChange={handleChangeReadingMode}
                    />
                    <div className="entry-overlay-quick-actions">
                      <Button
                        variant="ghost"
                        className="entry-overlay-quick-btn"
                        disabled={isSaving}
                        onClick={() => handleQuickReadings("all")}
                      >
                        {t("overlays:editor.quick_all")}
                      </Button>
                      <Button
                        variant="ghost"
                        className="entry-overlay-quick-btn"
                        disabled={isSaving || !canonicalReadings.some((r) => r.isPrimary)}
                        onClick={() => handleQuickReadings("primary")}
                      >
                        {t("overlays:editor.quick_primary")}
                      </Button>
                    </div>
                  </div>

                  <div className="entry-overlay-groups">
                    {readingGroups.map((group) =>
                      group.items.length > 0 ? (
                        <div key={group.type} className="entry-overlay-group">
                          <span className="field-kicker">{group.label}</span>
                          <ul className="entry-overlay-pill-list" aria-label={group.label}>
                            {group.items.map((reading) => {
                              const key = readingNaturalKey(reading);
                              const active = isReadingSelected(
                                reading,
                                draft.readingSelectionMode,
                                readingRuleKeys,
                              );
                              return (
                                <li key={key}>
                                  <button
                                    type="button"
                                    className="entry-overlay-toggle-pill"
                                    aria-pressed={active}
                                    disabled={isSaving}
                                    lang="ja"
                                    onClick={() => handleToggleCanonicalReading(reading)}
                                  >
                                    {formatReadingDisplay(reading)}
                                  </button>
                                </li>
                              );
                            })}
                          </ul>
                        </div>
                      ) : null,
                    )}
                  </div>
                </>
              )}

              {draft.customReadings.length > 0 && (
                <div className="entry-overlay-group">
                  <span className="field-kicker">
                    {t("overlays:editor.custom_readings_heading")}
                  </span>
                  <ul
                    className="entry-overlay-pill-list"
                    aria-label={t("overlays:editor.custom_readings_heading")}
                  >
                    {draft.customReadings.map((cr, index) => {
                      const preview = formatReadingWithOkuriganaPreview(cr.reading, cr.okurigana);
                      return (
                        <li key={readingNaturalKey(cr)} className="entry-overlay-custom-pill">
                          <span lang="ja">{preview}</span>
                          <span className="entry-overlay-custom-type">
                            {readingTypeLabels[cr.type]}
                          </span>
                          <button
                            type="button"
                            className="entry-overlay-custom-remove"
                            disabled={isSaving}
                            aria-label={t("overlays:editor.remove_custom_reading_aria", {
                              reading: preview,
                            })}
                            onClick={() => handleRemoveCustomReading(index)}
                          >
                            <Icon name="close" className="icon-sm" />
                          </button>
                        </li>
                      );
                    })}
                  </ul>
                </div>
              )}

              {composerOpen ? (
                <Surface
                  variant="well"
                  tone={wellTone}
                  padding="sm"
                  radius="squircle-sm"
                  className="entry-overlay-composer"
                >
                  <SegmentedControl
                    size="sm"
                    mode="radio"
                    ariaLabel={t("overlays:editor.reading_type_label")}
                    value={customType}
                    options={[
                      { value: "kun", label: t("overlays:editor.group_kun") },
                      { value: "on", label: t("overlays:editor.group_on") },
                      { value: "nanori", label: t("overlays:editor.group_nanori") },
                    ]}
                    disabled={isSaving}
                    onChange={setCustomType}
                  />
                  <div className="entry-overlay-composer-row">
                    <FormField
                      className="entry-overlay-composer-field"
                      error={customError}
                      disabled={isSaving}
                    >
                      <FormField.Label>{t("overlays:editor.reading_input_label")}</FormField.Label>
                      <FormField.Input
                        type="text"
                        value={customDotInput}
                        placeholder={t("overlays:editor.reading_input_placeholder")}
                        onChange={(event) => {
                          setCustomError(null);
                          setCustomDotInput(event.target.value);
                        }}
                        onClear={() => {
                          setCustomError(null);
                          setCustomDotInput("");
                        }}
                        onKeyDown={handleComposerKeyDown}
                      />
                      <FormField.Error />
                    </FormField>

                    <div className="entry-overlay-composer-actions">
                      <Button
                        variant="secondary"
                        disabled={isSaving || customDotInput.trim().length === 0}
                        onClick={handleAddCustomReading}
                      >
                        {t("overlays:editor.reading_add_confirm")}
                      </Button>
                      <Button
                        variant="ghost"
                        disabled={isSaving}
                        onClick={() => {
                          setCustomError(null);
                          setCustomDotInput("");
                          setComposerOpen(false);
                        }}
                      >
                        {t("overlays:editor.reading_cancel")}
                      </Button>
                    </div>
                  </div>
                  {parsedPreview && (
                    <p className="entry-overlay-composer-preview">
                      <span>{t("overlays:editor.reading_preview_label")}</span>
                      <strong lang="ja">{parsedPreview}</strong>
                    </p>
                  )}
                </Surface>
              ) : (
                <div>
                  <button
                    type="button"
                    className="token-suggest-btn"
                    disabled={isSaving || draft.customReadings.length >= MAX_CUSTOM_READINGS}
                    onClick={() => {
                      setCustomError(null);
                      setComposerOpen(true);
                    }}
                  >
                    <Icon name="plus" className="icon-sm" />
                    <span>{t("overlays:editor.add_custom_reading")}</span>
                  </button>
                </div>
              )}
            </>
          )}
        </section>
      )}

      {entryKind === "kanji" && <Divider variant="inset" spacing="none" />}

      <section className="entry-overlay-section" aria-labelledby={meaningsHeadingId}>
        <div className="entry-overlay-section-head">
          <h3 id={meaningsHeadingId} className="entry-overlay-section-title">
            {t("overlays:editor.meanings_heading")}
          </h3>
          {meaningsLocked && <LockedBadge deckTitle={deckReference?.lockedByDeckTitle} t={t} />}
        </div>

        {meaningsLocked ? (
          <Surface
            variant="well"
            tone={wellTone}
            padding="sm"
            radius="squircle-sm"
            className="entry-overlay-readonly-block"
          >
            <ul className="entry-overlay-pill-list">
              {(deckReference?.effectiveMeanings && deckReference.effectiveMeanings.length > 0
                ? deckReference.effectiveMeanings
                : [
                    ...sortedMeanings
                      .filter((m) =>
                        isMeaningSelected(m.text, draft.meaningSelectionMode, meaningRuleNorms),
                      )
                      .map((m) => m.text),
                    ...draft.synonyms,
                  ]
              ).map((meaning) => (
                <li key={meaning}>
                  <span className="chip">{meaning}</span>
                </li>
              ))}
            </ul>
          </Surface>
        ) : (
          <>
            {sortedMeanings.length > 0 && (
              <>
                <div className="entry-overlay-mode-bar">
                  <SegmentedControl
                    size="sm"
                    mode="radio"
                    ariaLabel={t("overlays:editor.meaning_selection_label")}
                    value={draft.meaningSelectionMode}
                    options={[
                      {
                        value: "all_except_hidden",
                        label: t("overlays:editor.selection_all_except_hidden"),
                      },
                      {
                        value: "selected_only",
                        label: t("overlays:editor.selection_selected_only"),
                      },
                    ]}
                    disabled={isSaving}
                    onChange={handleChangeMeaningMode}
                  />
                  <div className="entry-overlay-quick-actions">
                    <Button
                      variant="ghost"
                      className="entry-overlay-quick-btn"
                      disabled={isSaving}
                      onClick={() => handleQuickMeanings("all")}
                    >
                      {t("overlays:editor.quick_all")}
                    </Button>
                    <Button
                      variant="ghost"
                      className="entry-overlay-quick-btn"
                      disabled={isSaving || !sortedMeanings.some((m) => m.isPrimary)}
                      onClick={() => handleQuickMeanings("primary")}
                    >
                      {t("overlays:editor.quick_primary")}
                    </Button>
                  </div>
                </div>

                <div className="entry-overlay-group">
                  <span className="field-kicker">
                    {t("overlays:editor.canonical_meanings_label")}
                  </span>
                  <ul
                    className="entry-overlay-pill-list"
                    aria-label={t("overlays:editor.canonical_meanings_label")}
                  >
                    {sortedMeanings.map((meaning) => {
                      const active = isMeaningSelected(
                        meaning.text,
                        draft.meaningSelectionMode,
                        meaningRuleNorms,
                      );
                      return (
                        <li key={`${meaning.sortOrder}-${meaning.text}`}>
                          <button
                            type="button"
                            className="entry-overlay-toggle-pill"
                            aria-pressed={active}
                            disabled={isSaving}
                            onClick={() => handleToggleCanonicalMeaning(meaning)}
                          >
                            {meaning.text}
                          </button>
                        </li>
                      );
                    })}
                  </ul>
                </div>
              </>
            )}

            <TokenChipInput
              label={t("overlays:editor.custom_meanings_label")}
              placeholder={t("overlays:editor.custom_meanings_placeholder")}
              addLabel={t("overlays:editor.custom_meanings_add")}
              clearAllLabel={t("overlays:notes.clear_field")}
              tokens={draft.synonyms}
              maxTokens={OVERLAY_LIMITS.maxSynonyms}
              maxLength={OVERLAY_LIMITS.maxSynonymLength}
              formatRemoveLabel={(synonym) =>
                t("overlays:editor.custom_meanings_remove_aria", { value: synonym })
              }
              disabled={isSaving}
              onChange={(nextSynonyms) =>
                updateDraft((prev) => ({ ...prev, synonyms: nextSynonyms }))
              }
            />
          </>
        )}
      </section>

      <Divider variant="inset" spacing="none" />

      <section className="entry-overlay-section" aria-labelledby={mnemonicsHeadingId}>
        <div className="entry-overlay-section-head">
          <h3 id={mnemonicsHeadingId} className="entry-overlay-section-title">
            {t("overlays:editor.mnemonics_heading")}
          </h3>
          {mnemonicsLocked && <LockedBadge deckTitle={deckReference?.lockedByDeckTitle} t={t} />}
        </div>

        {hasDeckReferenceText && (
          <Surface
            variant="well"
            tone={wellTone}
            padding="sm"
            radius="squircle-sm"
            className="entry-overlay-reference-block"
          >
            <div className="entry-overlay-reference-header">
              <span className="field-kicker">
                {referenceDeckTitle
                  ? t("overlays:editor.deck_reference_named", {
                      title: referenceDeckTitle,
                    })
                  : t("overlays:editor.deck_reference_heading")}
              </span>
            </div>
            <dl className="entry-overlay-reference-list">
              {deckReference?.meaningMnemonic?.trim() && (
                <div className="entry-overlay-reference-item">
                  <dt>{t("overlays:editor.meaning_mnemonic")}</dt>
                  <dd className="prose">{deckReference.meaningMnemonic}</dd>
                </div>
              )}
              {entryKind === "kanji" && deckReference?.readingMnemonic?.trim() && (
                <div className="entry-overlay-reference-item">
                  <dt>{t("overlays:editor.reading_mnemonic")}</dt>
                  <dd className="prose">{deckReference.readingMnemonic}</dd>
                </div>
              )}
              {deckReference?.note?.trim() && (
                <div className="entry-overlay-reference-item">
                  <dt>{t("overlays:editor.study_note")}</dt>
                  <dd className="prose">{deckReference.note}</dd>
                </div>
              )}
            </dl>
          </Surface>
        )}

        {mnemonicsLocked ? (
          !hasDeckReferenceText && (
            <p className="entry-overlay-muted-copy">{t("overlays:editor.no_custom_values")}</p>
          )
        ) : (
          <div className="entry-overlay-fields">
            <FormField disabled={isSaving}>
              <FormField.Label>{t("overlays:editor.meaning_mnemonic")}</FormField.Label>
              <FormField.Textarea
                className="entry-overlay-textarea"
                maxLength={OVERLAY_LIMITS.meaningMnemonic}
                value={draft.meaningMnemonic}
                onChange={(event) =>
                  updateDraft((prev) => ({ ...prev, meaningMnemonic: event.target.value }))
                }
                onClear={() => updateDraft((prev) => ({ ...prev, meaningMnemonic: "" }))}
                clearLabel={t("overlays:editor.clear_meaning_mnemonic")}
              />
            </FormField>

            {entryKind === "kanji" && (
              <FormField disabled={isSaving}>
                <FormField.Label>{t("overlays:editor.reading_mnemonic")}</FormField.Label>
                <FormField.Textarea
                  className="entry-overlay-textarea"
                  maxLength={OVERLAY_LIMITS.readingMnemonic}
                  value={draft.readingMnemonic}
                  onChange={(event) =>
                    updateDraft((prev) => ({ ...prev, readingMnemonic: event.target.value }))
                  }
                  onClear={() => updateDraft((prev) => ({ ...prev, readingMnemonic: "" }))}
                  clearLabel={t("overlays:editor.clear_reading_mnemonic")}
                />
              </FormField>
            )}

            <FormField disabled={isSaving}>
              <FormField.Label>{t("overlays:editor.study_note")}</FormField.Label>
              <FormField.Textarea
                className="entry-overlay-textarea"
                maxLength={OVERLAY_LIMITS.note}
                value={draft.note}
                onChange={(event) => updateDraft((prev) => ({ ...prev, note: event.target.value }))}
                onClear={() => updateDraft((prev) => ({ ...prev, note: "" }))}
                clearLabel={t("overlays:editor.clear_study_note")}
              />
            </FormField>
          </div>
        )}
      </section>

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
    <form className={classes} onSubmit={handleSubmit}>
      {editorBody}

      <Divider variant="inset" spacing="none" />

      <div className="entry-overlay-editor-footer">
        {hasAnyResettableUnlock ? (
          <Button variant="ghost" disabled={isSaving} onClick={handleResetPersonal}>
            {deckReference
              ? t("overlays:editor.reset_to_deck")
              : t("overlays:editor.reset_to_base")}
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
