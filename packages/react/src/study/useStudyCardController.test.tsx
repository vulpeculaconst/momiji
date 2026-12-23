import type {
  KanjiMeaningCardDTO,
  KanjiReadingCardDTO,
  KanjiWritingCardDTO,
  RadicalNamingCardDTO,
  StudyCardDTO,
} from "@momiji/core/api";
import { toApiRichDoc } from "@momiji/core/overlays";
import { plainTextToRichDoc } from "@momiji/core/richtext";
import { act, cleanup, renderHook } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { type StudyCardEvalSettings, useStudyCardController } from "./index.js";

function rt(text: string) {
  return toApiRichDoc(plainTextToRichDoc(text));
}

const DEFAULT_SETTINGS: StudyCardEvalSettings = {
  meaningStrictness: "any_one",
  readingStrictness: "count_shown",
  okuriganaMode: "guided",
};

function makeMeaningCard(overrides: Partial<KanjiMeaningCardDTO> = {}): KanjiMeaningCardDTO {
  return {
    id: "card_m_1",
    cardType: "kanji_meaning",
    entryId: "entry_life",
    entryKind: "kanji",
    facetKey: "meaning",
    status: "pending",
    attemptCount: 0,
    wrongCount: 0,
    lastOverridden: false,
    payload: {
      activeLocale: "en",
      resolvedMeaningLocale: "en",
      character: "生",
      strokeCount: 5,
      meaningMnemonic: rt("A sprout growing from the ground."),
      meaningMnemonicLocale: "en",
      meaningMnemonicSource: "base",
      userMeaningMnemonic: null,
      deckNote: null,
      components: [],
      meanings: [
        { text: "life", isPrimary: true, source: "base" },
        { text: "birth", isPrimary: false, source: "base" },
        { text: "existence", isPrimary: false, source: "collection" },
      ],
      userSynonyms: [],
    },
    ...overrides,
  };
}

function makeKunReadingCard(overrides: Partial<KanjiReadingCardDTO> = {}): KanjiReadingCardDTO {
  return {
    id: "card_r_1",
    cardType: "kanji_reading",
    entryId: "entry_eat",
    entryKind: "kanji",
    facetKey: "reading:kun",
    status: "pending",
    attemptCount: 0,
    wrongCount: 0,
    lastOverridden: false,
    payload: {
      activeLocale: "en",
      character: "食",
      readingType: "kun",
      readings: [
        { reading: "た", okurigana: "べる", isPrimary: true, isJoyo: true, source: "base" },
        { reading: "く", okurigana: "う", isPrimary: false, isJoyo: true, source: "base" },
      ],
      readingMnemonic: null,
      readingMnemonicLocale: "en",
      readingMnemonicSource: "base",
      userReadingMnemonic: null,
      deckNote: null,
      components: [],
      meanings: ["eat"],
    },
    ...overrides,
  };
}

describe("useStudyCardController", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("handles null card safely with no-op actions and null commit input", () => {
    const { result } = renderHook(() =>
      useStudyCardController({ card: null, settings: DEFAULT_SETTINGS }),
    );

    expect(result.current.phase).toBe("front");
    expect(result.current.slotValues).toEqual([]);
    expect(result.current.chipEntries).toEqual([]);
    expect(result.current.attemptKey).toBe("");
    expect(result.current.buildCommitInput()).toBeNull();

    act(() => {
      expect(result.current.addChipEntry("life")).toBe(false);
      expect(result.current.submitTyped()).toBeNull();
      result.current.submitDontKnow();
      result.current.revealFlip();
      result.current.gradeFlip("correct");
      result.current.toggleOverride();
      result.current.markSynonymAdded("living");
    });

    expect(result.current.phase).toBe("front");
    expect(result.current.synonymAdded).toBe(false);
    expect(result.current.buildCommitInput()).toBeNull();
  });

  it("grades single meaning input, clears non-penalizing guard on input change, and toggles override", () => {
    let clock = 1000;
    const card = makeMeaningCard();
    const { result } = renderHook(() =>
      useStudyCardController({ card, settings: DEFAULT_SETTINGS, now: () => clock }),
    );

    act(() => {
      const res = result.current.submitTyped();
      expect(res).toEqual({ status: "guard", guard: { code: "empty_input", index: 0 } });
    });
    expect(result.current.phase).toBe("front");
    expect(result.current.guard).toEqual({ code: "empty_input", index: 0 });

    act(() => result.current.setSingleValue("wrong answer"));
    expect(result.current.guard).toBeNull();

    clock = 3450;
    act(() => {
      const res = result.current.submitTyped();
      expect(res?.status).toBe("graded");
    });
    expect(result.current.phase).toBe("revealed");
    expect(result.current.settledOutcome).toBe("incorrect");
    expect(result.current.overridden).toBe(false);

    // Override incorrect -> correct, then undo back to incorrect.
    act(() => result.current.toggleOverride());
    expect(result.current.overridden).toBe(true);
    expect(result.current.settledOutcome).toBe("correct");

    expect(result.current.buildCommitInput()).toEqual({
      outcome: "correct",
      overridden: true,
      durationMs: 2450,
      attemptKey: result.current.attemptKey,
    });

    act(() => result.current.toggleOverride());
    expect(result.current.overridden).toBe(false);
    expect(result.current.settledOutcome).toBe("incorrect");
  });

  it("sizes all_shown meaning slots to unique base targets and resizes dynamically on settings change", () => {
    const card = makeMeaningCard();
    const { result, rerender } = renderHook(
      ({ settings }: { settings: StudyCardEvalSettings }) =>
        useStudyCardController({ card, settings }),
      {
        initialProps: {
          settings: { ...DEFAULT_SETTINGS, meaningStrictness: "all_shown" },
        },
      },
    );

    // 2 base meanings (life, birth); collection synonym (existence) is optional.
    expect(result.current.slotValues).toEqual(["", ""]);

    act(() => result.current.setSlotValue(0, "life"));
    act(() => result.current.setSlotValue(1, "life"));
    act(() => {
      const res = result.current.submitTyped();
      expect(res).toEqual({ status: "guard", guard: { code: "duplicate_entry", index: 1 } });
    });

    act(() => result.current.setSlotValue(1, "existence"));
    expect(result.current.guard).toBeNull();
    act(() => {
      const res = result.current.submitTyped();
      expect(res?.status).toBe("graded");
      if (res?.status === "graded") {
        expect(res.outcome).toBe("correct");
      }
    });

    // Switch back to any_one -> slots collapse cleanly.
    rerender({ settings: { ...DEFAULT_SETTINGS, meaningStrictness: "any_one" } });
    expect(result.current.slotValues).toEqual([]);
  });

  it("supports Hard-mode meaning chip add/remove/dedupe and submits trailing draft", () => {
    const card = makeMeaningCard();
    const { result } = renderHook(() =>
      useStudyCardController({
        card,
        settings: { ...DEFAULT_SETTINGS, meaningStrictness: "all_hidden" },
      }),
    );

    act(() => result.current.setChipDraft("   "));
    act(() => expect(result.current.addChipEntry()).toBe(false));
    expect(result.current.guard).toEqual({ code: "empty_input", index: 0 });

    act(() => result.current.setChipDraft("  Life "));
    act(() => expect(result.current.addChipEntry()).toBe(true));
    expect(result.current.chipEntries).toEqual(["Life"]);
    expect(result.current.chipDraft).toBe("");
    expect(result.current.guard).toBeNull();

    // Case-insensitive duplicate is rejected non-penalizingly.
    act(() => expect(result.current.addChipEntry("life")).toBe(false));
    expect(result.current.guard).toEqual({ code: "duplicate_entry", index: 1 });
    expect(result.current.chipEntries).toEqual(["Life"]);

    // Add a temporary chip and remove it.
    act(() => expect(result.current.addChipEntry("mistake")).toBe(true));
    expect(result.current.chipEntries).toEqual(["Life", "mistake"]);
    act(() => result.current.removeChipEntry(1));
    expect(result.current.chipEntries).toEqual(["Life"]);
    expect(result.current.guard).toBeNull();

    // Leave final target in draft and submit directly.
    act(() => result.current.setChipDraft("birth"));
    act(() => {
      const res = result.current.submitTyped();
      expect(res?.status).toBe("graded");
      if (res?.status === "graded") {
        expect(res.outcome).toBe("correct");
      }
    });
    expect(result.current.chipEntries).toEqual(["Life", "birth"]);
    expect(result.current.chipDraft).toBe("");
  });

  it("enforces reading guards when adding Hard-mode reading chips and normalizes romaji/dots", () => {
    const card = makeKunReadingCard();
    const { result } = renderHook(() =>
      useStudyCardController({
        card,
        settings: {
          ...DEFAULT_SETTINGS,
          readingStrictness: "count_hidden",
          okuriganaMode: "strict",
        },
      }),
    );

    // Katakana on a kun card triggers wrong_script_hiragana guard.
    act(() => expect(result.current.addChipEntry("タ.ベル")).toBe(false));
    expect(result.current.guard?.code).toBe("wrong_script_hiragana");
    expect(result.current.chipEntries).toEqual([]);

    // Missing okurigana dot triggers missing_okurigana_dot guard.
    act(() => expect(result.current.addChipEntry("たべる")).toBe(false));
    expect(result.current.guard?.code).toBe("missing_okurigana_dot");
    expect(result.current.chipEntries).toEqual([]);

    // Middle-dot ・ normalizes to ASCII dot and romaji converts to hiragana.
    act(() => expect(result.current.addChipEntry("ta・beru")).toBe(true));
    expect(result.current.chipEntries).toEqual(["た.べる"]);
    expect(result.current.guard).toBeNull();

    // Submit remaining reading from draft as romaji; finalized kana is committed to chips.
    act(() => result.current.setChipDraft("ku.u"));
    act(() => {
      const res = result.current.submitTyped();
      expect(res?.status).toBe("graded");
      if (res?.status === "graded") {
        expect(res.outcome).toBe("correct");
      }
    });
    expect(result.current.chipEntries).toEqual(["た.べる", "く.う"]);
  });

  it("supports Flip reveal leaving settledOutcome null until graded, plus dont_know override", () => {
    const card = makeMeaningCard();
    const { result } = renderHook(() =>
      useStudyCardController({ card, settings: DEFAULT_SETTINGS }),
    );

    act(() => result.current.revealFlip());
    expect(result.current.phase).toBe("revealed");
    expect(result.current.settledOutcome).toBeNull();
    expect(result.current.buildCommitInput()).toBeNull();

    act(() => result.current.gradeFlip("incorrect"));
    expect(result.current.settledOutcome).toBe("incorrect");
    expect(result.current.overridden).toBe(false);

    // Learner can re-grade before committing.
    act(() => result.current.gradeFlip("correct"));
    expect(result.current.settledOutcome).toBe("correct");
    act(() => result.current.toggleOverride());
    expect(result.current.overridden).toBe(true);
    expect(result.current.settledOutcome).toBe("incorrect");

    // Verify submitDontKnow on fresh card.
    const { result: dk } = renderHook(() =>
      useStudyCardController({ card, settings: DEFAULT_SETTINGS }),
    );
    act(() => dk.current.submitDontKnow());
    expect(dk.current.phase).toBe("revealed");
    expect(dk.current.evaluation).toBeNull();
    expect(dk.current.settledOutcome).toBe("dont_know");
    act(() => dk.current.toggleOverride());
    expect(dk.current.settledOutcome).toBe("correct");
    expect(dk.current.overridden).toBe(true);
    act(() => dk.current.toggleOverride());
    expect(dk.current.settledOutcome).toBe("dont_know");
    expect(dk.current.overridden).toBe(false);
  });

  it("tracks synonymAdded and keeps attemptKey stable until card id or attemptCount changes", () => {
    let clock = 5000;
    const card1 = makeMeaningCard({ id: "c1", attemptCount: 0 });
    const { result, rerender } = renderHook(
      ({ card }: { card: StudyCardDTO | null }) =>
        useStudyCardController({ card, settings: DEFAULT_SETTINGS, now: () => clock }),
      { initialProps: { card: card1 as StudyCardDTO | null } },
    );

    const firstKey = result.current.attemptKey;
    expect(firstKey.length).toBeGreaterThan(0);

    act(() => result.current.setSingleValue("life"));
    act(() => {
      result.current.submitTyped();
      result.current.markSynonymAdded("  living  ");
    });
    expect(result.current.synonymAdded).toBe(true);
    expect(result.current.addedSynonymText).toBe("living");
    expect(result.current.attemptKey).toBe(firstKey);

    // Same card & attemptCount on rerender preserves key and state.
    rerender({ card: makeMeaningCard({ id: "c1", attemptCount: 0 }) });
    expect(result.current.phase).toBe("revealed");
    expect(result.current.attemptKey).toBe(firstKey);

    // Backwards clock clamps durationMs to 0.
    clock = 4000;
    expect(result.current.buildCommitInput()?.durationMs).toBe(0);

    // Extremely long idle time clamps durationMs to backend MaxDurationMs (86_400_000).
    clock = 5000 + 99_999_999;
    expect(result.current.buildCommitInput()?.durationMs).toBe(86_400_000);

    // Incrementing attemptCount fully resets state and generates a fresh attemptKey.
    clock = 9000;
    rerender({ card: makeMeaningCard({ id: "c1", attemptCount: 1 }) });
    expect(result.current.phase).toBe("front");
    expect(result.current.singleValue).toBe("");
    expect(result.current.evaluation).toBeNull();
    expect(result.current.settledOutcome).toBeNull();
    expect(result.current.overridden).toBe(false);
    expect(result.current.synonymAdded).toBe(false);
    expect(result.current.addedSynonymText).toBeNull();
    expect(result.current.startedAtMs).toBe(9000);
    expect(result.current.attemptKey).not.toBe(firstKey);
  });

  it("triggers I don't know on double-Enter across single, multi-slot, and empty Hard mode", () => {
    const meaningCard = makeMeaningCard();

    // Single input
    const single = renderHook(() =>
      useStudyCardController({ card: meaningCard, settings: DEFAULT_SETTINGS }),
    );
    act(() => {
      expect(single.result.current.submitTyped()).toEqual({
        status: "guard",
        guard: { code: "empty_input", index: 0 },
      });
    });
    expect(single.result.current.phase).toBe("front");
    act(() => {
      expect(single.result.current.submitTyped()).toBeNull();
    });
    expect(single.result.current.phase).toBe("revealed");
    expect(single.result.current.settledOutcome).toBe("dont_know");
    expect(single.result.current.evaluation).toBeNull();

    // Multi-slot reading with slot 0 filled and slot 1 empty -> partial diff on 2nd Enter
    const kunCard = makeKunReadingCard();
    const multi = renderHook(() =>
      useStudyCardController({
        card: kunCard,
        settings: { ...DEFAULT_SETTINGS, readingStrictness: "count_shown" },
      }),
    );
    act(() => multi.result.current.setSlotValue(0, "ta.beru"));
    act(() => {
      expect(multi.result.current.submitTyped()).toEqual({
        status: "guard",
        guard: { code: "empty_input", index: 1 },
      });
    });
    act(() => {
      multi.result.current.submitTyped();
    });
    expect(multi.result.current.phase).toBe("revealed");
    expect(multi.result.current.settledOutcome).toBe("dont_know");
    expect(multi.result.current.evaluation?.diff).toEqual([
      { text: "た.べる", status: "hit" },
      { text: "く.う", status: "missing" },
    ]);

    // Empty Hard mode (0 chips + empty draft) -> 2nd Enter triggers dont_know with null eval
    const hard = renderHook(() =>
      useStudyCardController({
        card: meaningCard,
        settings: { ...DEFAULT_SETTINGS, meaningStrictness: "all_hidden" },
      }),
    );
    act(() => {
      expect(hard.result.current.submitTyped()).toEqual({
        status: "guard",
        guard: { code: "empty_input", index: 0 },
      });
    });
    act(() => {
      hard.result.current.submitTyped();
    });
    expect(hard.result.current.phase).toBe("revealed");
    expect(hard.result.current.settledOutcome).toBe("dont_know");
    expect(hard.result.current.evaluation).toBeNull();
  });

  it("scores partial non-empty chipDraft on Hard-mode I don't know and skips punctuation-only draft on submit", () => {
    const card = makeMeaningCard();
    const { result } = renderHook(() =>
      useStudyCardController({
        card,
        settings: { ...DEFAULT_SETTINGS, meaningStrictness: "all_hidden" },
      }),
    );

    act(() => expect(result.current.addChipEntry("life")).toBe(true));
    act(() => result.current.setChipDraft("wrongword"));
    act(() => result.current.submitDontKnow());
    expect(result.current.settledOutcome).toBe("dont_know");
    expect(result.current.evaluation?.diff).toEqual([
      { text: "life", status: "hit" },
      { text: "wrongword", status: "wrong" },
      { text: "birth", status: "missing" },
    ]);

    // Punctuation-only chipDraft is skipped when submitting with valid chip
    const punc = renderHook(() =>
      useStudyCardController({
        card,
        settings: { ...DEFAULT_SETTINGS, meaningStrictness: "all_hidden" },
      }),
    );
    act(() => expect(punc.result.current.addChipEntry("life")).toBe(true));
    act(() => punc.result.current.setChipDraft("!!!"));
    act(() => {
      punc.result.current.submitTyped();
    });
    expect(punc.result.current.chipEntries).toEqual(["life"]);
    expect(punc.result.current.chipDraft).toBe("");
  });

  it("supports radical_naming typed/hard-chip/synonym flows and kanji_writing completion with override", () => {
    let clock = 5000;
    const radicalCard: RadicalNamingCardDTO = {
      id: "card_rad_1",
      cardType: "radical_naming",
      entryId: "entry_water_rad",
      entryKind: "radical",
      facetKey: "name",
      status: "pending",
      attemptCount: 0,
      wrongCount: 0,
      lastOverridden: false,
      payload: {
        activeLocale: "en",
        resolvedMeaningLocale: "en",
        character: "氵",
        slug: "water-left",
        positions: ["hen"],
        strokeCount: 3,
        meaningMnemonic: rt("Three drops of water."),
        meaningMnemonicLocale: "en",
        meaningMnemonicSource: "base",
        userMeaningMnemonic: null,
        deckNote: null,
        meanings: [
          { text: "water", isPrimary: true, source: "base" },
          { text: "liquid", isPrimary: false, source: "base" },
        ],
        userSynonyms: [],
      },
    };

    const radHook = renderHook(() =>
      useStudyCardController({
        card: radicalCard,
        settings: { ...DEFAULT_SETTINGS, meaningStrictness: "all_hidden" },
        now: () => clock,
      }),
    );
    act(() => expect(radHook.result.current.addChipEntry("water")).toBe(true));
    act(() => expect(radHook.result.current.addChipEntry("water")).toBe(false));
    expect(radHook.result.current.guard).toEqual({ code: "duplicate_entry", index: 1 });
    act(() => expect(radHook.result.current.addChipEntry("liquid")).toBe(true));
    act(() => {
      clock = 6200;
      const res = radHook.result.current.submitTyped();
      expect(res?.status).toBe("graded");
      if (res?.status === "graded") {
        expect(res.outcome).toBe("correct");
      }
    });
    expect(radHook.result.current.buildCommitInput()?.outcome).toBe("correct");

    const writingCard: KanjiWritingCardDTO = {
      id: "card_w_1",
      cardType: "kanji_writing",
      entryId: "entry_water",
      entryKind: "kanji",
      facetKey: "writing",
      status: "pending",
      attemptCount: 0,
      wrongCount: 0,
      lastOverridden: false,
      payload: {
        activeLocale: "en",
        resolvedMeaningLocale: "en",
        character: "水",
        meanings: ["water"],
        readings: [{ reading: "みず", okurigana: "", readingType: "kun" }],
        meaningMnemonic: null,
        meaningMnemonicLocale: "en",
        meaningMnemonicSource: "base",
        userMeaningMnemonic: null,
        deckNote: null,
        components: [],
        strokeCount: 4,
        strokePaths: ["M50,10L50,90"],
      },
    };

    const writeHook = renderHook(() =>
      useStudyCardController({ card: writingCard, settings: DEFAULT_SETTINGS, now: () => clock }),
    );
    expect(writeHook.result.current.slotValues).toEqual([]);
    act(() => expect(writeHook.result.current.submitTyped()).toBeNull());
    act(() => expect(writeHook.result.current.addChipEntry("water")).toBe(false));

    act(() => {
      clock = 8000;
      writeHook.result.current.completeWriting("incorrect", {
        status: "graded",
        outcome: "incorrect",
        closeMatch: false,
        normalizedEntries: [],
      });
    });
    expect(writeHook.result.current.phase).toBe("revealed");
    expect(writeHook.result.current.settledOutcome).toBe("incorrect");
    expect(writeHook.result.current.overridden).toBe(false);

    // Second completeWriting call after reveal is ignored.
    act(() => writeHook.result.current.completeWriting("correct"));
    expect(writeHook.result.current.settledOutcome).toBe("incorrect");

    act(() => writeHook.result.current.toggleOverride());
    expect(writeHook.result.current.overridden).toBe(true);
    expect(writeHook.result.current.settledOutcome).toBe("correct");
    expect(writeHook.result.current.buildCommitInput()).toMatchObject({
      outcome: "correct",
      overridden: true,
      durationMs: 1800,
    });
  });

  it("falls back cleanly when globalThis.crypto.randomUUID is unavailable and caps key length at 64", () => {
    const originalCrypto = globalThis.crypto;
    Object.defineProperty(globalThis, "crypto", { value: undefined, configurable: true });
    try {
      const card = makeMeaningCard({ id: "fallback_card_".repeat(6), attemptCount: 2 });
      const { result } = renderHook(() =>
        useStudyCardController({ card, settings: DEFAULT_SETTINGS }),
      );
      expect(result.current.attemptKey.length).toBeLessThanOrEqual(64);
      expect(result.current.attemptKey).toContain("fallback_card_");
    } finally {
      Object.defineProperty(globalThis, "crypto", { value: originalCrypto, configurable: true });
    }
  });
});
