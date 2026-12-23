import type { CollectionItemDTO } from "@momiji/core/api";
import {
  formatDeckVocabReading,
  formatKanjiPlainReadings,
  getDeckItemDisplayName,
  getDeckVocabGloss,
  getEntryLexiconPath,
} from "@momiji/core/collections";
import type { LocaleCode } from "@momiji/core/i18n";
import type { KanjiReadingPatchPayload } from "@momiji/core/overlays";
import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { Button, EntitySpecimen, EntityStamp, Icon } from "../../ui";
import { DeckRowActionMenu } from "./DeckRowActionMenu";
import { type KanjiReadingPatchCallbacks, KanjiReadingsPopover } from "./KanjiReadingsPopover";

function getEntryLabel(item: CollectionItemDTO): string {
  return (
    item.entry.vocab?.displayForm?.trim() ||
    item.entry.character?.trim() ||
    getDeckItemDisplayName(item)
  );
}

function getVocabSpecimenText(item: CollectionItemDTO): string {
  return item.entry.vocab?.displayForm ?? item.entry.character ?? "";
}

export interface DeckRadicalRowProps {
  item: CollectionItemDTO;
  collectionId: string;
  showSeal: boolean;
  editable?: boolean;
  leadingSlot?: ReactNode;
  parentKanjiChar?: string | null;
  disabled?: boolean;
  onEditOverlay?: () => void;
  onMoveToDeck?: () => void;
  onRemove?: () => void;
}

export function DeckRadicalRow({
  item,
  collectionId,
  showSeal,
  editable = false,
  leadingSlot,
  parentKanjiChar,
  disabled = false,
  onEditOverlay,
  onMoveToDeck,
  onRemove,
}: DeckRadicalRowProps) {
  const { t } = useTranslation("collections");
  const radicalSlug =
    !item.entry.character?.trim() && (item.entry.slug || item.entry.id)
      ? (item.entry.slug ?? item.entry.id)
      : "";
  const entryLabel = getEntryLabel(item);
  const specimen = showSeal ? (
    <span className="deck-flat-lead">
      <span className="deck-rail-spacer" aria-hidden="true" />
      <EntitySpecimen kind="radical" character={item.entry.character} size="sm" />
    </span>
  ) : (
    <EntitySpecimen kind="radical" character={item.entry.character} size="sm" />
  );
  const inner = (
    <>
      {specimen}
      <div className="deck-row-text">
        <div className="deck-row-title-line">
          <span className="deck-row-title">{getDeckItemDisplayName(item)}</span>
          {parentKanjiChar && (
            <span className="chip deck-entity-chip" data-entity="kanji">
              {t("items.in_kanji", { kanji: parentKanjiChar })}
            </span>
          )}
        </div>
        {radicalSlug && (
          <div className="deck-row-sub">
            <span className="collection-radical-slug">{radicalSlug}</span>
          </div>
        )}
      </div>
    </>
  );

  return (
    <div className="deck-flat-row" data-entity="radical">
      {leadingSlot}
      {editable ? (
        onEditOverlay ? (
          <button
            type="button"
            className="deck-flat-row-main"
            disabled={disabled}
            aria-haspopup="dialog"
            aria-label={t("row_menu.edit_card_overlay_for", { item: entryLabel })}
            onClick={onEditOverlay}
          >
            {inner}
          </button>
        ) : (
          <div className="deck-flat-row-main">{inner}</div>
        )
      ) : (
        <Link className="deck-flat-row-link" to={getEntryLexiconPath(item.entry, collectionId)}>
          {inner}
        </Link>
      )}
      {(editable || showSeal) && (
        <div className="deck-row-tail">
          {editable && onEditOverlay && onMoveToDeck && onRemove && (
            <DeckRowActionMenu
              kind="radical"
              item={item}
              collectionId={collectionId}
              entryLabel={entryLabel}
              disabled={disabled}
              onEditOverlay={onEditOverlay}
              onMoveToDeck={onMoveToDeck}
              onRemove={onRemove}
            />
          )}
          {showSeal && (
            <span className="deck-trail-seal">
              <EntityStamp kind="radical" size="sm" />
            </span>
          )}
        </div>
      )}
    </div>
  );
}

export interface DeckVocabRowProps {
  item: CollectionItemDTO;
  collectionId: string;
  showSeal?: boolean;
  editable?: boolean;
  leadingSlot?: ReactNode;
  parentKanjiChar?: string | null;
  validParents?: readonly CollectionItemDTO[];
  disabled?: boolean;
  onEditOverlay?: () => void;
  onAttachUnder?: (parentKanjiId: string) => void;
  onMoveToDeck?: () => void;
  onRemove?: () => void;
}

export function DeckStandaloneVocabRow({
  item,
  collectionId,
  showSeal = false,
  editable = false,
  leadingSlot,
  parentKanjiChar,
  validParents = [],
  disabled = false,
  onEditOverlay,
  onAttachUnder,
  onMoveToDeck,
  onRemove,
}: DeckVocabRowProps) {
  const { t } = useTranslation("collections");
  const reading = formatDeckVocabReading(item);
  const gloss = getDeckVocabGloss(item);
  const entryLabel = getEntryLabel(item);
  const specimen = showSeal ? (
    <span className="deck-flat-lead">
      <span className="deck-rail-spacer" aria-hidden="true" />
      <EntitySpecimen kind="vocab" character={getVocabSpecimenText(item)} size="sm" compact />
    </span>
  ) : (
    <EntitySpecimen kind="vocab" character={getVocabSpecimenText(item)} size="sm" compact />
  );
  const inner = (
    <>
      {specimen}
      <div className="deck-row-text">
        <div className="deck-row-title-line">
          <span className="deck-row-title">{gloss}</span>
          {parentKanjiChar && (
            <span className="chip deck-entity-chip" data-entity="kanji">
              {t("items.under_kanji", { kanji: parentKanjiChar })}
            </span>
          )}
        </div>
        {reading && (
          <div className="deck-row-sub">
            <span className="deck-vocab-reading-plain" lang="ja">
              {reading}
            </span>
          </div>
        )}
      </div>
    </>
  );

  return (
    <div className="deck-flat-row" data-entity="vocab">
      {leadingSlot}
      {editable ? (
        onEditOverlay ? (
          <button
            type="button"
            className="deck-flat-row-main"
            disabled={disabled}
            aria-haspopup="dialog"
            aria-label={t("row_menu.edit_card_overlay_for", { item: entryLabel })}
            onClick={onEditOverlay}
          >
            {inner}
          </button>
        ) : (
          <div className="deck-flat-row-main">{inner}</div>
        )
      ) : (
        <Link className="deck-flat-row-link" to={getEntryLexiconPath(item.entry, collectionId)}>
          {inner}
        </Link>
      )}
      {(editable || showSeal) && (
        <div className="deck-row-tail">
          {editable && onEditOverlay && onMoveToDeck && onRemove && (
            <DeckRowActionMenu
              kind="vocab"
              item={item}
              collectionId={collectionId}
              entryLabel={entryLabel}
              validParents={validParents}
              disabled={disabled}
              onEditOverlay={onEditOverlay}
              onAttachUnder={onAttachUnder}
              onMoveToDeck={onMoveToDeck}
              onRemove={onRemove}
            />
          )}
          {showSeal && (
            <span className="deck-trail-seal">
              <EntityStamp kind="vocab" size="sm" />
            </span>
          )}
        </div>
      )}
    </div>
  );
}

export interface DeckAttachedComponentSubrowProps {
  item: CollectionItemDTO;
  collectionId: string;
  editable?: boolean;
  disabled?: boolean;
  onEditOverlay?: () => void;
  onDetach?: () => void;
  onMoveToDeck?: () => void;
  onRemove?: () => void;
}

export function DeckAttachedComponentSubrow({
  item,
  collectionId,
  editable = false,
  disabled = false,
  onEditOverlay,
  onDetach,
  onMoveToDeck,
  onRemove,
}: DeckAttachedComponentSubrowProps) {
  const { t } = useTranslation("collections");
  const radicalSlug =
    item.entry.kind === "radical" &&
    !item.entry.character?.trim() &&
    (item.entry.slug || item.entry.id)
      ? (item.entry.slug ?? item.entry.id)
      : "";
  const entryLabel = getEntryLabel(item);
  const inner = (
    <>
      <EntitySpecimen kind={item.entry.kind} character={item.entry.character} size="sm" compact />
      <div className="deck-row-text">
        <span className="deck-row-title">{getDeckItemDisplayName(item)}</span>
        {radicalSlug && (
          <div className="deck-row-sub">
            <span className="collection-radical-slug">{radicalSlug}</span>
          </div>
        )}
      </div>
    </>
  );

  return (
    <div className="deck-component-subrow" data-entity={item.entry.kind}>
      {editable ? (
        onEditOverlay ? (
          <button
            type="button"
            className="deck-component-subrow-main"
            disabled={disabled}
            aria-haspopup="dialog"
            aria-label={t("row_menu.edit_card_overlay_for", { item: entryLabel })}
            onClick={onEditOverlay}
          >
            {inner}
          </button>
        ) : (
          <div className="deck-component-subrow-main">{inner}</div>
        )
      ) : (
        <Link className="deck-flat-row-link" to={getEntryLexiconPath(item.entry, collectionId)}>
          {inner}
        </Link>
      )}
      {editable && onEditOverlay && onMoveToDeck && onRemove && (
        <div className="deck-row-tail">
          <DeckRowActionMenu
            kind="attached-component"
            item={item}
            collectionId={collectionId}
            entryLabel={entryLabel}
            disabled={disabled}
            onEditOverlay={onEditOverlay}
            onDetach={onDetach}
            onMoveToDeck={onMoveToDeck}
            onRemove={onRemove}
          />
        </div>
      )}
    </div>
  );
}

export interface DeckAttachedVocabSubrowProps {
  item: CollectionItemDTO;
  collectionId: string;
  editable?: boolean;
  dragHandleSlot?: ReactNode;
  validParents?: readonly CollectionItemDTO[];
  disabled?: boolean;
  onEditOverlay?: () => void;
  onAttachUnder?: (parentKanjiId: string) => void;
  onDetach?: () => void;
  onMoveToDeck?: () => void;
  onRemove?: () => void;
}

export function DeckAttachedVocabSubrow({
  item,
  collectionId,
  editable = false,
  dragHandleSlot,
  validParents = [],
  disabled = false,
  onEditOverlay,
  onAttachUnder,
  onDetach,
  onMoveToDeck,
  onRemove,
}: DeckAttachedVocabSubrowProps) {
  const { t } = useTranslation("collections");
  const reading = formatDeckVocabReading(item);
  const gloss = getDeckVocabGloss(item);
  const entryLabel = getEntryLabel(item);
  const inner = (
    <>
      <EntitySpecimen kind="vocab" character={getVocabSpecimenText(item)} size="sm" compact />
      <div className="deck-row-text">
        <span className="deck-row-title">{gloss}</span>
        {reading && (
          <div className="deck-row-sub">
            <span className="deck-vocab-reading-plain" lang="ja">
              {reading}
            </span>
          </div>
        )}
      </div>
    </>
  );

  return (
    <div className="deck-vocab-subrow" data-entity="vocab">
      {dragHandleSlot}
      {editable ? (
        onEditOverlay ? (
          <button
            type="button"
            className="deck-vocab-subrow-main"
            disabled={disabled}
            aria-haspopup="dialog"
            aria-label={t("row_menu.edit_card_overlay_for", { item: entryLabel })}
            onClick={onEditOverlay}
          >
            {inner}
          </button>
        ) : (
          <div className="deck-vocab-subrow-main">{inner}</div>
        )
      ) : (
        <Link className="deck-flat-row-link" to={getEntryLexiconPath(item.entry, collectionId)}>
          {inner}
        </Link>
      )}
      {editable && onEditOverlay && onMoveToDeck && onRemove && (
        <div className="deck-row-tail">
          <DeckRowActionMenu
            kind="attached"
            item={item}
            collectionId={collectionId}
            entryLabel={entryLabel}
            validParents={validParents}
            disabled={disabled}
            onEditOverlay={onEditOverlay}
            onAttachUnder={onAttachUnder}
            onDetach={onDetach}
            onMoveToDeck={onMoveToDeck}
            onRemove={onRemove}
          />
        </div>
      )}
    </div>
  );
}

export interface DeckKanjiGroupRowProps {
  item: CollectionItemDTO;
  attachedComponents?: readonly CollectionItemDTO[];
  attachedVocab: readonly CollectionItemDTO[];
  collectionId: string;
  locale: LocaleCode;
  panelId: string;
  isOpen: boolean;
  editable?: boolean;
  showSeal?: boolean;
  isPicking?: boolean;
  isDropValid?: boolean;
  isDropDim?: boolean;
  draggedVocabLabel?: string;
  readingsOpen?: boolean;
  onReadingsOpenChange?: (open: boolean) => void;
  leadingSlot?: ReactNode;
  disabled?: boolean;
  onToggleOpen: () => void;
  onOpenPicker?: () => void;
  onPatchReadings?: (
    entryId: string,
    patch: KanjiReadingPatchPayload,
    callbacks?: KanjiReadingPatchCallbacks,
  ) => void;
  onEditOverlay?: () => void;
  onMoveToDeck?: () => void;
  onRemove?: () => void;
  renderAttachedComponent?: (componentItem: CollectionItemDTO) => ReactNode;
  renderAttachedItem?: (vocabItem: CollectionItemDTO) => ReactNode;
}

/**
 * Expandable Kanji group row with **zero nested interactive elements**:
 * sibling chevron disclosure button, direct kanji specimen `<Link>` to the lexicon,
 * sibling title button (opens the card overlay editor when editable; toggles the panel
 * and shows counts + readings when read-only), sibling reading trigger (when editable),
 * `+ Vocab` / `Picking` + `⋮` menu + trailing `EntityStamp`.
 */
export function DeckKanjiGroupRow({
  item,
  attachedComponents = [],
  attachedVocab,
  collectionId,
  locale,
  panelId,
  isOpen,
  editable = false,
  showSeal = true,
  isPicking = false,
  isDropValid = false,
  isDropDim = false,
  draggedVocabLabel,
  readingsOpen = false,
  onReadingsOpenChange,
  leadingSlot,
  disabled = false,
  onToggleOpen,
  onOpenPicker,
  onPatchReadings,
  onEditOverlay,
  onMoveToDeck,
  onRemove,
  renderAttachedComponent,
  renderAttachedItem,
}: DeckKanjiGroupRowProps) {
  const { t } = useTranslation("collections");
  const kanjiChar = item.entry.character?.trim() || item.entry.displayName;
  const readingSummary = formatKanjiPlainReadings(item);
  const toggleLabel = isOpen
    ? t("items.collapse_kanji", { kanji: kanjiChar })
    : t("items.expand_kanji", { kanji: kanjiChar });

  return (
    <div
      className="deck-kanji-group"
      data-open={isOpen ? "true" : "false"}
      data-drop-valid={isDropValid ? "true" : undefined}
      data-drop-dim={isDropDim ? "true" : undefined}
    >
      <div className={isPicking ? "deck-kanji-head deck-kanji-head--active" : "deck-kanji-head"}>
        {leadingSlot}

        <span className="deck-kanji-lead">
          <button
            type="button"
            className="deck-kanji-chevron-btn"
            aria-expanded={isOpen}
            aria-controls={panelId}
            aria-label={toggleLabel}
            onClick={onToggleOpen}
          >
            <span className="deck-disclosure-chevron" aria-hidden="true">
              <Icon name="chevron-down" className="icon-sm" />
            </span>
          </button>
          <Link
            className="deck-kanji-specimen-link"
            to={getEntryLexiconPath(item.entry, collectionId)}
            aria-label={t("items.open_kanji_lexicon", { kanji: kanjiChar })}
          >
            <EntitySpecimen kind="kanji" character={item.entry.character} size="sm" />
          </Link>
        </span>

        <div className="deck-kanji-main-col">
          {editable && onReadingsOpenChange && onPatchReadings && onEditOverlay ? (
            <>
              <button
                type="button"
                className="deck-kanji-title-btn"
                disabled={disabled}
                aria-haspopup="dialog"
                aria-label={t("row_menu.edit_card_overlay_for", { item: kanjiChar })}
                onClick={onEditOverlay}
              >
                <span className="deck-row-title">{getDeckItemDisplayName(item)}</span>
                {attachedComponents.length > 0 && (
                  <span className="chip deck-chip-mono deck-entity-chip" data-entity="radical">
                    {t("items.components_count", { count: attachedComponents.length })}
                  </span>
                )}
                {attachedVocab.length > 0 && (
                  <span className="chip deck-chip-mono deck-entity-chip" data-entity="vocab">
                    {t("items.attached_count", { count: attachedVocab.length })}
                  </span>
                )}
              </button>

              <KanjiReadingsPopover
                item={item}
                collectionId={collectionId}
                locale={locale}
                open={readingsOpen}
                onOpenChange={onReadingsOpenChange}
                disabled={disabled}
                onPatchReadings={onPatchReadings}
                onOpenFullOverlay={onEditOverlay}
              />
            </>
          ) : (
            <button
              type="button"
              className="deck-kanji-title-btn deck-kanji-row-toggle"
              aria-expanded={isOpen}
              aria-controls={panelId}
              onClick={onToggleOpen}
            >
              <span className="deck-kanji-title-line">
                <span className="deck-row-title">{getDeckItemDisplayName(item)}</span>
                {attachedComponents.length > 0 && (
                  <span className="chip deck-chip-mono deck-entity-chip" data-entity="radical">
                    {t("items.components_count", { count: attachedComponents.length })}
                  </span>
                )}
                {attachedVocab.length > 0 && (
                  <span className="chip deck-chip-mono deck-entity-chip" data-entity="vocab">
                    {t("items.attached_count", { count: attachedVocab.length })}
                  </span>
                )}
              </span>
              <span className="deck-kanji-readings-line">
                {readingSummary.isViaVocabOnly ? (
                  <span className="deck-reading-empty">{t("items.via_vocab_only")}</span>
                ) : (
                  <>
                    <span className="deck-kanji-reading-plain" lang="ja">
                      {readingSummary.text}
                    </span>
                    {readingSummary.overflowCount > 0 && (
                      <span className="deck-counts">
                        {t("items.readings_overflow", { count: readingSummary.overflowCount })}
                      </span>
                    )}
                  </>
                )}
              </span>
            </button>
          )}

          {isDropValid && draggedVocabLabel && (
            <span className="chip deck-entity-chip" data-entity="vocab">
              {t("items.valid_drop_target", { word: draggedVocabLabel })}
            </span>
          )}
        </div>

        {(editable || showSeal) && (
          <div className="deck-row-tail">
            {editable && onOpenPicker && (
              <Button
                variant={isPicking ? "secondary" : "suggest"}
                size="sm"
                data-entity="vocab"
                leadingIcon={isPicking ? undefined : "plus"}
                aria-pressed={isPicking}
                disabled={disabled}
                onClick={onOpenPicker}
              >
                {isPicking ? t("items.picking_button") : t("items.add_vocab_button")}
              </Button>
            )}
            {editable && onEditOverlay && onMoveToDeck && onRemove && (
              <DeckRowActionMenu
                kind="kanji"
                item={item}
                collectionId={collectionId}
                entryLabel={kanjiChar}
                disabled={disabled}
                onEditActiveReadings={
                  onReadingsOpenChange ? () => onReadingsOpenChange(true) : undefined
                }
                onEditOverlay={onEditOverlay}
                onMoveToDeck={onMoveToDeck}
                onRemove={onRemove}
              />
            )}
            {showSeal && (
              <span className="deck-trail-seal">
                <EntityStamp kind="kanji" size="sm" />
              </span>
            )}
          </div>
        )}
      </div>

      <div id={panelId} className="deck-kanji-panel" hidden={!isOpen}>
        {attachedComponents.length > 0 && (
          <div className="deck-subband" data-entity="radical">
            <span className="deck-subband-label">{t("items.components_section_label")}</span>
            <ul className="deck-attached-list deck-attached-list--components">
              {attachedComponents.map((componentItem) => (
                <li key={componentItem.entry.id}>
                  {renderAttachedComponent ? (
                    renderAttachedComponent(componentItem)
                  ) : (
                    <DeckAttachedComponentSubrow item={componentItem} collectionId={collectionId} />
                  )}
                </li>
              ))}
            </ul>
          </div>
        )}

        <div className="deck-subband" data-entity="vocab">
          {attachedComponents.length > 0 && (
            <span className="deck-subband-label">{t("items.vocab_section_label")}</span>
          )}
          <ul className="deck-attached-list">
            {attachedVocab.length === 0 ? (
              <li className="deck-attached-empty">
                <span>{t("items.attached_empty")}</span>
                {editable && onOpenPicker && (
                  <Button
                    variant="suggest"
                    size="sm"
                    data-entity="vocab"
                    leadingIcon="plus"
                    disabled={disabled}
                    onClick={onOpenPicker}
                  >
                    {t("items.add_vocab_for", { kanji: kanjiChar })}
                  </Button>
                )}
              </li>
            ) : (
              attachedVocab.map((vocabItem) => (
                <li key={vocabItem.entry.id}>
                  {renderAttachedItem ? (
                    renderAttachedItem(vocabItem)
                  ) : (
                    <DeckAttachedVocabSubrow item={vocabItem} collectionId={collectionId} />
                  )}
                </li>
              ))
            )}
          </ul>
        </div>
      </div>
    </div>
  );
}

/** Flat read-only Kanji row for the homogeneous Learner View `Kanji` tab (no seal). */
export function DeckLearnerKanjiFlatRow({
  item,
  collectionId,
}: {
  item: CollectionItemDTO;
  collectionId: string;
}) {
  const { t } = useTranslation("collections");
  const readingSummary = formatKanjiPlainReadings(item);
  return (
    <div className="deck-flat-row" data-entity="kanji">
      <Link className="deck-flat-row-link" to={getEntryLexiconPath(item.entry, collectionId)}>
        <EntitySpecimen kind="kanji" character={item.entry.character} size="sm" />
        <div className="deck-row-text">
          <span className="deck-row-title">{getDeckItemDisplayName(item)}</span>
          <div className="deck-kanji-readings-line">
            {readingSummary.isViaVocabOnly ? (
              <span className="deck-reading-empty">{t("items.via_vocab_only")}</span>
            ) : (
              <>
                <span className="deck-kanji-reading-plain" lang="ja">
                  {readingSummary.text}
                </span>
                {readingSummary.overflowCount > 0 && (
                  <span className="deck-counts">
                    {t("items.readings_overflow", { count: readingSummary.overflowCount })}
                  </span>
                )}
              </>
            )}
          </div>
        </div>
      </Link>
    </div>
  );
}
