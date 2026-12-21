import { describe, expect, it } from "vitest";
import type { VocabSuggestionDTO } from "../api/client.js";
import {
  buildAtomicAddVocabEntries,
  partitionMissingKanji,
  sortVocabSuggestionsForCuration,
  VOCAB_PICKER_SCOPES,
} from "./vocabPicker.js";

function makeSuggestion(
  entryId: string,
  overrides: Partial<VocabSuggestionDTO> = {},
): VocabSuggestionDTO {
  return {
    entryId,
    displayForm: entryId,
    primaryReading: "よみ",
    furiganaSegments: [{ text: entryId, ruby: "よみ" }],
    glosses: ["meaning"],
    pos: ["n"],
    isCommon: true,
    frequencySortKey: 100,
    usuallyKana: false,
    matchedKanjiReadings: [{ reading: "セイ", isIrregular: false }],
    missingKanji: [],
    alreadyInDeck: false,
    attachedUnderKanjiId: null,
    ...overrides,
  };
}

describe("@momiji/core/collections/vocabPicker", () => {
  it("exposes the 3 locked picker scopes", () => {
    expect(VOCAB_PICKER_SCOPES).toEqual(["deck", "learned", "all"]);
  });

  it("stably sinks in-deck and earlier-deck-covered words below addable suggestions", () => {
    const sorted = sortVocabSuggestionsForCuration([
      makeSuggestion("v_in_deck", { alreadyInDeck: true, frequencySortKey: 10 }),
      makeSuggestion("v_add_1", { frequencySortKey: 20 }),
      makeSuggestion("v_covered", {
        coveredByEarlier: { id: "col_1", title: "Lesson 1", depth: 1, position: 0 },
        frequencySortKey: 30,
      }),
      makeSuggestion("v_add_2", { frequencySortKey: 40 }),
    ]);

    expect(sorted.map((s) => s.entryId)).toEqual(["v_add_1", "v_add_2", "v_in_deck", "v_covered"]);
  });

  it("partitions missing kanji into external learned vs truly unlearned", () => {
    const partitioned = partitionMissingKanji([
      { entryId: "k_sen", literal: "先", primaryMeaning: "before", inLearnedSet: true },
      { entryId: "k_katsu", literal: "活", primaryMeaning: "active", inLearnedSet: false },
    ]);

    expect(partitioned.externalLearned.map((k) => k.literal)).toEqual(["先"]);
    expect(partitioned.trulyUnlearned.map((k) => k.literal)).toEqual(["活"]);
  });

  it("builds atomic add entries placing missing kanji before parent kanji", () => {
    expect(
      buildAtomicAddVocabEntries({
        vocabEntryId: "v_seikatsu",
        parentKanjiId: "k_sei",
        missingKanjiIds: ["k_katsu", "k_katsu", "k_sei"],
      }),
    ).toEqual([
      {
        entryId: "k_katsu",
        includeComponents: "none",
        insertBeforeEntryId: "k_sei",
      },
      {
        entryId: "v_seikatsu",
        includeComponents: "none",
        parentEntryId: "k_sei",
      },
    ]);

    expect(
      buildAtomicAddVocabEntries({
        vocabEntryId: "v_ikiru",
        parentKanjiId: "k_sei",
      }),
    ).toEqual([
      {
        entryId: "v_ikiru",
        includeComponents: "none",
        parentEntryId: "k_sei",
      },
    ]);
  });
});
