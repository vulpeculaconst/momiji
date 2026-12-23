import "../../study/study.css";
import type {
  KanjiMeaningCardDTO,
  KanjiReadingCardDTO,
  KanjiWritingCardDTO,
  RadicalNamingCardDTO,
  StudyCardDTO,
  StudyModality,
  StudySessionSettingsDTO,
  VocabMeaningCardDTO,
  VocabReadingCardDTO,
} from "@momiji/core/api";
import type { LocaleCode } from "@momiji/core/i18n";
import { toApiRichDoc } from "@momiji/core/overlays";
import { plainTextToRichDoc, type RichDoc } from "@momiji/core/richtext";
import { applyUserOverlayToStudyCard, type StudyGradedResult } from "@momiji/core/study";
import { useLocale } from "@momiji/react";
import { useStudyCardController } from "@momiji/react/study";
import { useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { SegmentedControl, type SegmentedControlOption } from "../../../ui";
import { StudyKanjiCard } from "../../study/StudyKanjiCardBack";
import { StudyRadicalCard } from "../../study/StudyRadicalCard";
import { StudyVocabCard } from "../../study/StudyVocabCard";
import { StudyWritingCard } from "../../study/StudyWritingCard";
import { GuideDemoFrame } from "../GuideDemoFrame";

type DemoFacetId =
  | "radical"
  | "kanji_meaning"
  | "kanji_on"
  | "kanji_kun"
  | "kanji_writing"
  | "vocab_meaning"
  | "vocab_reading";

const TEN_STROKES = ["M19.5,39.86L87.12,36.65", "M51.75,10.5L53.5,98.75"];

function rt(text: string) {
  return toApiRichDoc(plainTextToRichDoc(text));
}

function createFixtureCard(
  facet: DemoFacetId,
  locale: LocaleCode,
  t: (key: string) => string,
): StudyCardDTO {
  const activeLocale = locale;

  if (facet === "radical") {
    const card: RadicalNamingCardDTO = {
      id: "guide-rad-tree",
      entryId: "guide-entry-rad-tree",
      entryKind: "radical",
      cardType: "radical_naming",
      facetKey: "name",
      sourceCollectionId: null,
      status: "pending",
      attemptCount: 0,
      wrongCount: 0,
      lastOutcome: null,
      lastOverridden: false,
      payload: {
        activeLocale,
        resolvedMeaningLocale: activeLocale,
        character: "木",
        slug: "ki",
        japaneseName: "き",
        kangxiNumber: 75,
        strokeCount: 4,
        positions: ["standalone", "hen"],
        originKanji: {
          entryId: "guide-entry-k-tree",
          character: "木",
          primaryMeaning: t("demos.study_cards.sample_rad_name"),
        },
        meanings: [
          { text: t("demos.study_cards.sample_rad_name"), isPrimary: true, source: "base" },
          { text: t("demos.study_cards.sample_rad_alt"), isPrimary: false, source: "base" },
        ],
        userSynonyms: [],
        meaningMnemonic: rt(t("demos.study_cards.sample_rad_mnemonic")),
        meaningMnemonicLocale: activeLocale,
        meaningMnemonicSource: "base",
        userMeaningMnemonic: null,
        deckNote: null,
      },
    };
    return card;
  }

  if (facet === "kanji_meaning") {
    const card: KanjiMeaningCardDTO = {
      id: "guide-k-life-meaning",
      entryId: "guide-entry-k-life",
      entryKind: "kanji",
      cardType: "kanji_meaning",
      facetKey: "meaning",
      sourceCollectionId: null,
      status: "pending",
      attemptCount: 0,
      wrongCount: 0,
      lastOutcome: null,
      lastOverridden: false,
      payload: {
        activeLocale,
        resolvedMeaningLocale: activeLocale,
        character: "生",
        jlptLevel: 5,
        joyoGrade: 1,
        strokeCount: 5,
        components: [
          {
            componentId: "guide-rad-life",
            kind: "radical",
            character: "生",
            displayName: t("demos.study_cards.sample_kanji_meanings.life"),
            role: "semantic",
            sortOrder: 0,
          },
        ],
        meanings: [
          {
            text: t("demos.study_cards.sample_kanji_meanings.life"),
            isPrimary: true,
            source: "base",
          },
          {
            text: t("demos.study_cards.sample_kanji_meanings.birth"),
            isPrimary: false,
            source: "base",
          },
        ],
        userSynonyms: [],
        meaningMnemonic: rt(t("demos.study_cards.sample_kanji_meaning_mnemonic")),
        meaningMnemonicLocale: activeLocale,
        meaningMnemonicSource: "base",
        userMeaningMnemonic: null,
        deckNote: null,
      },
    };
    return card;
  }

  if (facet === "kanji_on") {
    const card: KanjiReadingCardDTO = {
      id: "guide-k-life-on",
      entryId: "guide-entry-k-life",
      entryKind: "kanji",
      cardType: "kanji_reading",
      facetKey: "reading:on",
      sourceCollectionId: null,
      status: "pending",
      attemptCount: 0,
      wrongCount: 0,
      lastOutcome: null,
      lastOverridden: false,
      payload: {
        activeLocale,
        character: "生",
        readingType: "on",
        meanings: [
          t("demos.study_cards.sample_kanji_meanings.life"),
          t("demos.study_cards.sample_kanji_meanings.birth"),
        ],
        readings: [
          {
            reading: "セイ",
            okurigana: "",
            isPrimary: true,
            isJoyo: true,
            source: "base",
          },
        ],
        components: [],
        readingMnemonic: rt(t("demos.study_cards.sample_kanji_on_mnemonic")),
        readingMnemonicLocale: activeLocale,
        readingMnemonicSource: "base",
        userReadingMnemonic: null,
        deckNote: null,
      },
    };
    return card;
  }

  if (facet === "kanji_kun") {
    const card: KanjiReadingCardDTO = {
      id: "guide-k-life-kun",
      entryId: "guide-entry-k-life",
      entryKind: "kanji",
      cardType: "kanji_reading",
      facetKey: "reading:kun",
      sourceCollectionId: null,
      status: "pending",
      attemptCount: 0,
      wrongCount: 0,
      lastOutcome: null,
      lastOverridden: false,
      payload: {
        activeLocale,
        character: "生",
        readingType: "kun",
        meanings: [
          t("demos.study_cards.sample_kanji_meanings.life"),
          t("demos.study_cards.sample_kanji_meanings.birth"),
        ],
        readings: [
          {
            reading: "い",
            okurigana: "きる",
            isPrimary: true,
            isJoyo: true,
            source: "base",
          },
        ],
        components: [],
        readingMnemonic: rt(t("demos.study_cards.sample_kanji_kun_mnemonic")),
        readingMnemonicLocale: activeLocale,
        readingMnemonicSource: "base",
        userReadingMnemonic: null,
        deckNote: null,
      },
    };
    return card;
  }

  if (facet === "kanji_writing") {
    const card: KanjiWritingCardDTO = {
      id: "guide-k-ten-writing",
      entryId: "guide-entry-k-ten",
      entryKind: "kanji",
      cardType: "kanji_writing",
      facetKey: "writing",
      sourceCollectionId: null,
      status: "pending",
      attemptCount: 0,
      wrongCount: 0,
      lastOutcome: null,
      lastOverridden: false,
      payload: {
        activeLocale,
        resolvedMeaningLocale: activeLocale,
        character: "十",
        jlptLevel: 5,
        joyoGrade: 1,
        strokeCount: 2,
        strokePaths: TEN_STROKES,
        meanings: [t("demos.study_cards.sample_writing_meaning")],
        readings: [
          { reading: "ジュウ", okurigana: "", readingType: "on" },
          { reading: "とお", okurigana: "", readingType: "kun" },
        ],
        components: [],
        meaningMnemonic: null,
        meaningMnemonicLocale: activeLocale,
        meaningMnemonicSource: "base",
        userMeaningMnemonic: null,
        deckNote: null,
      },
    };
    return card;
  }

  if (facet === "vocab_meaning") {
    const card: VocabMeaningCardDTO = {
      id: "guide-v-gakusei-meaning",
      entryId: "guide-entry-v-gakusei",
      entryKind: "vocab",
      cardType: "vocab_meaning",
      facetKey: "meaning",
      sourceCollectionId: null,
      status: "pending",
      attemptCount: 0,
      wrongCount: 0,
      lastOutcome: null,
      lastOverridden: false,
      payload: {
        activeLocale,
        resolvedMeaningLocale: activeLocale,
        displayForm: "学生",
        primaryReading: "がくせい",
        usuallyKana: false,
        furiganaSegments: [
          { text: "学", ruby: "がく" },
          { text: "生", ruby: "せい" },
        ],
        kanji: [
          {
            entryId: "guide-entry-k-study",
            character: "学",
            primaryMeaning: t("demos.study_cards.sample_kanji_meanings.study"),
          },
          {
            entryId: "guide-entry-k-life",
            character: "生",
            primaryMeaning: t("demos.study_cards.sample_kanji_meanings.life"),
          },
        ],
        meanings: [
          {
            text: t("demos.study_cards.sample_vocab_meaning"),
            isPrimary: true,
            source: "base",
          },
        ],
        senses: [
          {
            sortOrder: 0,
            pos: ["n"],
            glosses: [t("demos.study_cards.sample_vocab_meaning")],
          },
        ],
        userSynonyms: [],
        meaningMnemonic: rt(t("demos.study_cards.sample_vocab_meaning_mnemonic")),
        meaningMnemonicLocale: activeLocale,
        meaningMnemonicSource: "base",
        userMeaningMnemonic: null,
        deckNote: null,
      },
    };
    return card;
  }

  const card: VocabReadingCardDTO = {
    id: "guide-v-gakusei-reading",
    entryId: "guide-entry-v-gakusei",
    entryKind: "vocab",
    cardType: "vocab_reading",
    facetKey: "reading:vocab",
    sourceCollectionId: null,
    status: "pending",
    attemptCount: 0,
    wrongCount: 0,
    lastOutcome: null,
    lastOverridden: false,
    payload: {
      activeLocale,
      displayForm: "学生",
      primaryReading: "がくせい",
      furiganaSegments: [
        { text: "学", ruby: "がく" },
        { text: "生", ruby: "せい" },
      ],
      kanji: [
        {
          entryId: "guide-entry-k-study",
          character: "学",
          primaryMeaning: t("demos.study_cards.sample_kanji_meanings.study"),
        },
        {
          entryId: "guide-entry-k-life",
          character: "生",
          primaryMeaning: t("demos.study_cards.sample_kanji_meanings.life"),
        },
      ],
      meanings: [t("demos.study_cards.sample_vocab_meaning")],
      readings: [
        {
          reading: "がくせい",
          okurigana: "",
          isPrimary: true,
          isJoyo: false,
          source: "base",
        },
      ],
      senses: [
        {
          sortOrder: 0,
          pos: ["n"],
          glosses: [t("demos.study_cards.sample_vocab_meaning")],
        },
      ],
      readingMnemonic: rt(t("demos.study_cards.sample_vocab_reading_mnemonic")),
      readingMnemonicLocale: activeLocale,
      readingMnemonicSource: "base",
      userReadingMnemonic: null,
      deckNote: null,
    },
  };
  return card;
}

function getCurrentOverlay(card: StudyCardDTO) {
  const synonyms =
    card.cardType === "radical_naming" ||
    card.cardType === "kanji_meaning" ||
    card.cardType === "vocab_meaning"
      ? card.payload.userSynonyms
      : [];
  const meaningMnemonic =
    card.cardType === "radical_naming" ||
    card.cardType === "kanji_meaning" ||
    card.cardType === "kanji_writing" ||
    card.cardType === "vocab_meaning"
      ? card.payload.userMeaningMnemonic
      : null;
  const readingMnemonic =
    card.cardType === "kanji_reading" || card.cardType === "vocab_reading"
      ? card.payload.userReadingMnemonic
      : null;
  return { synonyms, meaningMnemonic, readingMnemonic };
}

function SandboxCardRunner({
  initialCard,
  modality,
  settings,
  onReset,
}: {
  initialCard: StudyCardDTO;
  modality: StudyModality;
  settings: StudySessionSettingsDTO;
  onReset: () => void;
}) {
  const [card, setCard] = useState<StudyCardDTO>(initialCard);
  const controller = useStudyCardController({ card, settings });

  const synonymCandidate =
    (card.cardType === "radical_naming" ||
      card.cardType === "kanji_meaning" ||
      card.cardType === "vocab_meaning") &&
    controller.evaluation?.outcome === "incorrect" &&
    controller.singleValue.trim()
      ? controller.singleValue.trim()
      : null;

  const handleAddUserSynonym = async (synonym: string) => {
    const trimmed = synonym.trim();
    if (!trimmed) {
      return;
    }
    const overlay = getCurrentOverlay(card);
    if (!overlay.synonyms.includes(trimmed)) {
      setCard(
        applyUserOverlayToStudyCard(card, {
          ...overlay,
          synonyms: [...overlay.synonyms, trimmed],
        }),
      );
    }
  };

  const handleRemoveUserSynonym = async (_synonym: string, index: number) => {
    const overlay = getCurrentOverlay(card);
    setCard(
      applyUserOverlayToStudyCard(card, {
        ...overlay,
        synonyms: overlay.synonyms.filter((_item, idx) => idx !== index),
      }),
    );
  };

  const handleSaveUserMnemonic = async (nextValue: RichDoc | null) => {
    const overlay = getCurrentOverlay(card);
    const apiValue = toApiRichDoc(nextValue);
    if (card.cardType === "kanji_reading" || card.cardType === "vocab_reading") {
      setCard(
        applyUserOverlayToStudyCard(card, {
          ...overlay,
          readingMnemonic: apiValue,
        }),
      );
    } else {
      setCard(
        applyUserOverlayToStudyCard(card, {
          ...overlay,
          meaningMnemonic: apiValue,
        }),
      );
    }
  };

  const handleAddSynonym = synonymCandidate
    ? () => {
        void handleAddUserSynonym(synonymCandidate);
        controller.markSynonymAdded(synonymCandidate);
      }
    : undefined;

  const commonTypedProps = {
    phase: controller.phase,
    modality,
    settings,
    sourceCollectionId: null,
    disableReferenceLinks: true,
    retryMissed: false,
    submitting: false,
    singleValue: controller.singleValue,
    slotValues: controller.slotValues,
    chipEntries: controller.chipEntries,
    chipDraft: controller.chipDraft,
    guard: controller.guard,
    autoFocus: false,
    evaluation: controller.evaluation,
    settledOutcome: controller.settledOutcome,
    overridden: controller.overridden,
    synonymCandidate,
    synonymAdded: controller.synonymAdded,
    addingSynonym: false,
    savingUserOverlay: false,
    onSingleValueChange: controller.setSingleValue,
    onSlotValueChange: controller.setSlotValue,
    onChipDraftChange: controller.setChipDraft,
    onAddChipEntry: () => controller.addChipEntry(),
    onRemoveChipEntry: controller.removeChipEntry,
    onSubmitTyped: () => {
      controller.submitTyped();
    },
    onDontKnow: controller.submitDontKnow,
    onRevealFlip: controller.revealFlip,
    onGradeFlip: controller.gradeFlip,
    onToggleOverride: controller.toggleOverride,
    onNextCard: onReset,
    onAddSynonym: handleAddSynonym,
    onAddUserSynonym: handleAddUserSynonym,
    onRemoveUserSynonym: handleRemoveUserSynonym,
    onSaveUserMnemonic: handleSaveUserMnemonic,
  };

  switch (card.cardType) {
    case "radical_naming":
      return <StudyRadicalCard card={card} {...commonTypedProps} />;
    case "kanji_meaning":
    case "kanji_reading":
      return <StudyKanjiCard card={card} {...commonTypedProps} />;
    case "vocab_meaning":
    case "vocab_reading":
      return <StudyVocabCard card={card} {...commonTypedProps} />;
    case "kanji_writing":
      return (
        <StudyWritingCard
          card={card}
          phase={controller.phase}
          modality={modality}
          sourceCollectionId={null}
          retryMissed={false}
          submitting={false}
          evaluation={controller.evaluation}
          settledOutcome={controller.settledOutcome}
          overridden={controller.overridden}
          savingUserOverlay={false}
          shortcutsBlocked
          onCompleteWriting={(outcome, evaluation: StudyGradedResult) => {
            controller.completeWriting(outcome, evaluation);
          }}
          onDontKnow={controller.submitDontKnow}
          onRevealFlip={controller.revealFlip}
          onGradeFlip={controller.gradeFlip}
          onToggleOverride={controller.toggleOverride}
          onNextCard={onReset}
          onSaveUserMnemonic={handleSaveUserMnemonic}
        />
      );
  }
}

const HINT_KEY_BY_FACET: Record<DemoFacetId, string> = {
  radical: "demos.study_cards.hint_radical",
  kanji_meaning: "demos.study_cards.hint_kanji_meaning",
  kanji_on: "demos.study_cards.hint_kanji_on",
  kanji_kun: "demos.study_cards.hint_kanji_kun",
  kanji_writing: "demos.study_cards.hint_kanji_writing",
  vocab_meaning: "demos.study_cards.hint_vocab_meaning",
  vocab_reading: "demos.study_cards.hint_vocab_reading",
};

export function StudyCardMiniDemo() {
  const { t } = useTranslation("guides");
  const locale = useLocale();
  const [facet, setFacet] = useState<DemoFacetId>("kanji_on");
  const [modality, setModality] = useState<StudyModality>("typed");
  const [resetCount, setResetCount] = useState(0);

  const settings = useMemo<StudySessionSettingsDTO>(
    () => ({
      modality,
      meaningStrictness: "any_one",
      readingStrictness: "count_shown",
      okuriganaMode: "guided",
    }),
    [modality],
  );

  const fixtureCard = useMemo(() => createFixtureCard(facet, locale, t), [facet, locale, t]);

  const modalityOptions: readonly SegmentedControlOption<StudyModality>[] = [
    { value: "typed", label: t("demos.study_cards.modality_typed") },
    { value: "flip", label: t("demos.study_cards.modality_flip") },
  ];

  const facetOptions: readonly { id: DemoFacetId; labelKey: string }[] = [
    { id: "radical", labelKey: "demos.study_cards.facet_radical" },
    { id: "kanji_meaning", labelKey: "demos.study_cards.facet_kanji_meaning" },
    { id: "kanji_on", labelKey: "demos.study_cards.facet_kanji_on" },
    { id: "kanji_kun", labelKey: "demos.study_cards.facet_kanji_kun" },
    { id: "kanji_writing", labelKey: "demos.study_cards.facet_kanji_writing" },
    { id: "vocab_meaning", labelKey: "demos.study_cards.facet_vocab_meaning" },
    { id: "vocab_reading", labelKey: "demos.study_cards.facet_vocab_reading" },
  ];

  const handleReset = () => {
    setResetCount((prev) => prev + 1);
  };

  return (
    <GuideDemoFrame
      title={t("demos.study_cards.title")}
      caption={t("demos.study_cards.caption")}
      onReset={handleReset}
      toolbar={
        <div className="guide-study-toolbar">
          <fieldset
            className="guide-study-facet-strip"
            aria-label={t("demos.study_cards.facet_label")}
          >
            {facetOptions.map((item) => {
              const isSelected = facet === item.id;
              return (
                <button
                  key={item.id}
                  type="button"
                  className={isSelected ? "guide-facet-pill is-selected" : "guide-facet-pill"}
                  aria-pressed={isSelected}
                  onClick={() => setFacet(item.id)}
                >
                  {t(item.labelKey)}
                </button>
              );
            })}
          </fieldset>
          <SegmentedControl
            size="sm"
            ariaLabel={t("demos.study_cards.modality_label")}
            value={modality}
            onChange={setModality}
            options={modalityOptions}
          />
        </div>
      }
    >
      <div className="guide-study-sandbox">
        <p className="guide-study-hint">{t(HINT_KEY_BY_FACET[facet])}</p>
        <div className="guide-study-card-host">
          <SandboxCardRunner
            key={`${locale}:${facet}:${modality}:${String(resetCount)}`}
            initialCard={fixtureCard}
            modality={modality}
            settings={settings}
            onReset={handleReset}
          />
        </div>
      </div>
    </GuideDemoFrame>
  );
}
