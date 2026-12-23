import type { OverlayEntryKind } from "@momiji/core/api";
import {
  type EntryOverlayDeckReference,
  type EntryOverlayEditorMode,
  entryKindSupportsReadings,
  OVERLAY_LIMITS,
} from "@momiji/core/overlays";
import { isEmptyRichDoc, type RichDoc } from "@momiji/core/richtext";
import { useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { FormField, Icon, RichTextEditor, RichTextRenderer, Surface } from "../../ui";
import { OverlayLockedBadge } from "./OverlayLockedBadge";

export type OverlayMnemonicField = "meaningMnemonic" | "readingMnemonic" | "note";

interface OverlayMnemonicsSectionProps {
  mode: EntryOverlayEditorMode;
  entryKind: OverlayEntryKind;
  meaningMnemonic: RichDoc | null;
  readingMnemonic: RichDoc | null;
  note: RichDoc | null;
  isLocked: boolean;
  deckReference?: EntryOverlayDeckReference;
  wellTone: "default" | "recessed";
  isSaving: boolean;
  disclosureResetCount: number;
  onChangeField: (field: OverlayMnemonicField, nextValue: RichDoc | null) => void;
}

export function OverlayMnemonicsSection({
  mode,
  entryKind,
  meaningMnemonic,
  readingMnemonic,
  note,
  isLocked,
  deckReference,
  wellTone,
  isSaving,
  disclosureResetCount,
  onChangeField,
}: OverlayMnemonicsSectionProps) {
  const { t } = useTranslation("overlays");
  const headingId = useId();

  const supportsReadings = entryKindSupportsReadings(entryKind);

  const hasDeckReferenceText =
    mode === "personal" &&
    Boolean(
      !isEmptyRichDoc(deckReference?.meaningMnemonic) ||
        (supportsReadings && !isEmptyRichDoc(deckReference?.readingMnemonic)) ||
        !isEmptyRichDoc(deckReference?.note),
    );

  const filledCount =
    (!isEmptyRichDoc(meaningMnemonic) ? 1 : 0) +
    (supportsReadings && !isEmptyRichDoc(readingMnemonic) ? 1 : 0) +
    (!isEmptyRichDoc(note) ? 1 : 0);

  const shouldDefaultOpen = filledCount > 0 || hasDeckReferenceText;
  const [isOpen, setIsOpen] = useState(shouldDefaultOpen);
  const [prevResetCount, setPrevResetCount] = useState(disclosureResetCount);

  if (prevResetCount !== disclosureResetCount) {
    setPrevResetCount(disclosureResetCount);
    setIsOpen(shouldDefaultOpen);
  }

  const referenceDeckTitle = deckReference?.deckTitle ?? deckReference?.lockedByDeckTitle;

  return (
    <section className="entry-overlay-section" aria-labelledby={headingId}>
      <details
        className="entry-overlay-disclosure"
        open={isOpen}
        onToggle={(event) => setIsOpen(event.currentTarget.open)}
      >
        <summary className="entry-overlay-disclosure-summary">
          <span className="entry-overlay-disclosure-label">
            <Icon name="chevron-down" className="icon-sm entry-overlay-disclosure-chevron" />
            <span id={headingId} className="entry-overlay-section-title">
              {t("overlays:editor.mnemonics_heading")}
            </span>
          </span>
          {isLocked ? (
            <OverlayLockedBadge deckTitle={deckReference?.lockedByDeckTitle} />
          ) : (
            <span
              className="entry-overlay-count-badge"
              data-active={filledCount > 0 ? "true" : undefined}
            >
              {filledCount > 0
                ? t("overlays:editor.filled_count", { count: filledCount })
                : t("overlays:editor.optional_badge")}
            </span>
          )}
        </summary>

        <div className="entry-overlay-disclosure-body">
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
                {!isEmptyRichDoc(deckReference?.meaningMnemonic) && (
                  <div className="entry-overlay-reference-item">
                    <dt>{t("overlays:editor.meaning_mnemonic")}</dt>
                    <dd className="prose">
                      <RichTextRenderer
                        doc={deckReference?.meaningMnemonic}
                        headingLevelOffset={2}
                      />
                    </dd>
                  </div>
                )}
                {supportsReadings && !isEmptyRichDoc(deckReference?.readingMnemonic) && (
                  <div className="entry-overlay-reference-item">
                    <dt>{t("overlays:editor.reading_mnemonic")}</dt>
                    <dd className="prose">
                      <RichTextRenderer
                        doc={deckReference?.readingMnemonic}
                        headingLevelOffset={2}
                      />
                    </dd>
                  </div>
                )}
                {!isEmptyRichDoc(deckReference?.note) && (
                  <div className="entry-overlay-reference-item">
                    <dt>{t("overlays:editor.study_note")}</dt>
                    <dd className="prose">
                      <RichTextRenderer doc={deckReference?.note} headingLevelOffset={2} />
                    </dd>
                  </div>
                )}
              </dl>
            </Surface>
          )}

          {isLocked ? (
            !hasDeckReferenceText && (
              <p className="entry-overlay-muted-copy">{t("overlays:editor.no_custom_values")}</p>
            )
          ) : (
            <div className="entry-overlay-fields">
              <FormField disabled={isSaving}>
                <FormField.Label>{t("overlays:editor.meaning_mnemonic")}</FormField.Label>
                <RichTextEditor
                  variant="full"
                  maxRunes={OVERLAY_LIMITS.meaningMnemonic}
                  value={meaningMnemonic}
                  onChange={(next) => onChangeField("meaningMnemonic", next)}
                  onClear={() => onChangeField("meaningMnemonic", null)}
                  clearLabel={t("overlays:editor.clear_meaning_mnemonic")}
                />
              </FormField>

              {supportsReadings && (
                <FormField disabled={isSaving}>
                  <FormField.Label>{t("overlays:editor.reading_mnemonic")}</FormField.Label>
                  <RichTextEditor
                    variant="full"
                    maxRunes={OVERLAY_LIMITS.readingMnemonic}
                    value={readingMnemonic}
                    onChange={(next) => onChangeField("readingMnemonic", next)}
                    onClear={() => onChangeField("readingMnemonic", null)}
                    clearLabel={t("overlays:editor.clear_reading_mnemonic")}
                  />
                </FormField>
              )}

              <FormField disabled={isSaving}>
                <FormField.Label>{t("overlays:editor.study_note")}</FormField.Label>
                <RichTextEditor
                  variant="full"
                  maxRunes={OVERLAY_LIMITS.note}
                  value={note}
                  onChange={(next) => onChangeField("note", next)}
                  onClear={() => onChangeField("note", null)}
                  clearLabel={t("overlays:editor.clear_study_note")}
                />
              </FormField>
            </div>
          )}
        </div>
      </details>
    </section>
  );
}
