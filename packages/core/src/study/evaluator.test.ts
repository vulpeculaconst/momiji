import { describe, expect, it } from "vitest";
import type {
  KanjiMeaningCardDTO,
  KanjiReadingCardDTO,
  KanjiWritingCardDTO,
  MeaningItemDTO,
  RadicalNamingCardDTO,
  ReadingItemDTO,
  VocabMeaningCardDTO,
  VocabReadingCardDTO,
} from "../api/client.js";
import {
  evaluateDontKnowPartial,
  evaluateMeaningAnswer,
  evaluateReadingAnswer,
  evaluateStudyCard,
  evaluateWritingCompletion,
  formatAccuracyPercent,
  formatStudyProgress,
  getRequiredMeaningTargets,
  levenshteinDistance,
  normalizeMeaning,
  resolveKanaInputMode,
} from "./evaluator.js";

const BASE_CARD_FIELDS = {
  id: "crd_1",
  entryId: "ent_1",
  status: "pending" as const,
  attemptCount: 0,
  wrongCount: 0,
  lastOutcome: null,
  lastOverridden: false,
};

function makeKanjiMeaningCard(
  meanings: MeaningItemDTO[],
  userSynonyms: string[] = [],
): KanjiMeaningCardDTO {
  return {
    ...BASE_CARD_FIELDS,
    cardType: "kanji_meaning",
    facetKey: "meaning",
    entryKind: "kanji",
    payload: {
      character: "海",
      activeLocale: "en",
      resolvedMeaningLocale: "en",
      meanings,
      userSynonyms,
      meaningMnemonic: null,
      meaningMnemonicLocale: "en",
      meaningMnemonicSource: "base",
      userMeaningMnemonic: null,
      deckNote: null,
      components: [],
      strokeCount: 9,
      jlptLevel: 4,
      joyoGrade: 2,
    },
  };
}

function makeVocabMeaningCard(
  meanings: MeaningItemDTO[],
  userSynonyms: string[] = [],
): VocabMeaningCardDTO {
  return {
    ...BASE_CARD_FIELDS,
    cardType: "vocab_meaning",
    facetKey: "meaning",
    entryKind: "vocab",
    payload: {
      displayForm: "学生",
      primaryReading: "がくせい",
      furiganaSegments: [
        { text: "学", ruby: "がく" },
        { text: "生", ruby: "せい" },
      ],
      usuallyKana: false,
      activeLocale: "en",
      resolvedMeaningLocale: "en",
      meanings,
      userSynonyms,
      senses: [],
      meaningMnemonic: null,
      meaningMnemonicLocale: "en",
      meaningMnemonicSource: "base",
      userMeaningMnemonic: null,
      deckNote: null,
      kanji: [],
    },
  };
}

function makeKanjiReadingCard(
  readingType: "on" | "kun" | "nanori",
  readings: ReadingItemDTO[],
): KanjiReadingCardDTO {
  return {
    ...BASE_CARD_FIELDS,
    cardType: "kanji_reading",
    facetKey: `reading:${readingType}`,
    entryKind: "kanji",
    payload: {
      character: "食",
      readingType,
      activeLocale: "en",
      readings,
      readingMnemonic: null,
      readingMnemonicLocale: "en",
      readingMnemonicSource: "base",
      userReadingMnemonic: null,
      deckNote: null,
      meanings: ["eat"],
      components: [],
    },
  };
}

function makeVocabReadingCard(readings: ReadingItemDTO[]): VocabReadingCardDTO {
  return {
    ...BASE_CARD_FIELDS,
    cardType: "vocab_reading",
    facetKey: "reading:vocab",
    entryKind: "vocab",
    payload: {
      displayForm: "学生",
      primaryReading: readings[0]?.reading ?? "",
      furiganaSegments: [],
      activeLocale: "en",
      readings,
      readingMnemonic: null,
      readingMnemonicLocale: "en",
      readingMnemonicSource: "base",
      userReadingMnemonic: null,
      deckNote: null,
      meanings: ["student"],
      senses: [],
      kanji: [],
    },
  };
}

describe("meaning normalization and Levenshtein", () => {
  it("normalizes NFKC, case, punctuation, and whitespace", () => {
    expect(normalizeMeaning("  Ｆｏｏ,   (bar) — baz!  ")).toBe("foo bar baz");
    expect(normalizeMeaning("well-known / classic;")).toBe("wellknown classic");
    expect(normalizeMeaning("   ...---   ")).toBe("");
  });

  it("computes Levenshtein distances accurately", () => {
    expect(levenshteinDistance("", "")).toBe(0);
    expect(levenshteinDistance("ocean", "ocean")).toBe(0);
    expect(levenshteinDistance("ocean", "ocena")).toBe(2);
    expect(levenshteinDistance("ocean", "ocen")).toBe(1);
    expect(levenshteinDistance("water", "watre")).toBe(2);
    expect(levenshteinDistance("water", "watar")).toBe(1);
    expect(levenshteinDistance("student", "studnt")).toBe(1);
  });

  it("deduplicates base targets and falls back to collection meanings when no base exists", () => {
    expect(
      getRequiredMeaningTargets([
        { text: "Sea", isPrimary: true, source: "base" },
        { text: "sea!", isPrimary: false, source: "base" },
        { text: "Ocean", isPrimary: false, source: "base" },
        { text: "Brine", isPrimary: false, source: "collection" },
      ]).map((t) => t.normalized),
    ).toEqual(["sea", "ocean"]);

    expect(
      getRequiredMeaningTargets([
        { text: "Brine", isPrimary: false, source: "collection" },
        { text: "brine", isPrimary: false, source: "collection" },
        { text: "Saltwater", isPrimary: false, source: "collection" },
      ]).map((t) => t.normalized),
    ).toEqual(["brine", "saltwater"]);
  });
});

describe("evaluateMeaningAnswer", () => {
  const seaCard = makeKanjiMeaningCard([
    { text: "sea", isPrimary: true, source: "base" },
    { text: "ocean", isPrimary: false, source: "base" },
    { text: "brine", isPrimary: false, source: "collection" },
  ]);

  it("guards empty input and handles typo tolerance in any_one mode", () => {
    expect(evaluateMeaningAnswer(seaCard, ["   "], "any_one")).toEqual({
      status: "guard",
      guard: { code: "empty_input", index: 0 },
    });

    expect(evaluateMeaningAnswer(seaCard, ["Sea!"], "any_one")).toEqual({
      status: "graded",
      outcome: "correct",
      closeMatch: false,
      normalizedEntries: ["sea"],
    });

    expect(evaluateMeaningAnswer(seaCard, ["BRINE"], "any_one")).toEqual({
      status: "graded",
      outcome: "correct",
      closeMatch: false,
      normalizedEntries: ["brine"],
    });

    // Length >= 5 and distance === 1 -> close match
    expect(evaluateMeaningAnswer(seaCard, ["ocen"], "any_one")).toEqual({
      status: "graded",
      outcome: "incorrect",
      closeMatch: false,
      normalizedEntries: ["ocen"],
    });
    expect(evaluateMeaningAnswer(seaCard, ["oceans"], "any_one")).toEqual({
      status: "graded",
      outcome: "correct",
      closeMatch: true,
      normalizedEntries: ["oceans"],
    });

    // Short words (< 5) have zero typo tolerance
    expect(evaluateMeaningAnswer(seaCard, ["see"], "any_one")).toEqual({
      status: "graded",
      outcome: "incorrect",
      closeMatch: false,
      normalizedEntries: ["see"],
    });
  });

  it("handles all_shown with base slot count, synonym hits, duplicates, and empty guards", () => {
    expect(evaluateMeaningAnswer(seaCard, ["sea", ""], "all_shown")).toEqual({
      status: "guard",
      guard: { code: "empty_input", index: 1 },
    });

    expect(evaluateMeaningAnswer(seaCard, ["Sea", "sea!"], "all_shown")).toEqual({
      status: "guard",
      guard: { code: "duplicate_entry", index: 1 },
    });

    // Order-independent exact match
    expect(evaluateMeaningAnswer(seaCard, ["ocean", "sea"], "all_shown")).toEqual({
      status: "graded",
      outcome: "correct",
      closeMatch: false,
      normalizedEntries: ["ocean", "sea"],
      diff: [
        { text: "ocean", status: "hit" },
        { text: "sea", status: "hit" },
      ],
    });

    // Deck collection synonym counts as a valid hit in slot count without requiring all 3
    expect(evaluateMeaningAnswer(seaCard, ["sea", "brine"], "all_shown")).toEqual({
      status: "graded",
      outcome: "correct",
      closeMatch: false,
      normalizedEntries: ["sea", "brine"],
      diff: [
        { text: "sea", status: "hit" },
        { text: "brine", status: "hit" },
      ],
    });

    // Wrong entry surfaces unmatched required target as missing
    expect(evaluateMeaningAnswer(seaCard, ["sea", "mountain"], "all_shown")).toEqual({
      status: "graded",
      outcome: "incorrect",
      closeMatch: false,
      normalizedEntries: ["sea", "mountain"],
      diff: [
        { text: "sea", status: "hit" },
        { text: "mountain", status: "wrong" },
        { text: "ocean", status: "missing" },
      ],
    });

    // Prefer exact matches before fuzzy matches so earlier typo cannot steal a later exact target
    const studentCard = makeVocabMeaningCard([
      { text: "student", isPrimary: true, source: "base" },
      { text: "students", isPrimary: false, source: "base" },
    ]);
    expect(evaluateMeaningAnswer(studentCard, ["student", "students"], "all_shown")).toEqual({
      status: "graded",
      outcome: "correct",
      closeMatch: false,
      normalizedEntries: ["student", "students"],
      diff: [
        { text: "student", status: "hit" },
        { text: "students", status: "hit" },
      ],
    });
  });

  it("handles all_hidden (Hard) strictly on submit with hit/wrong/missing diff", () => {
    expect(evaluateMeaningAnswer(seaCard, [], "all_hidden")).toEqual({
      status: "guard",
      guard: { code: "empty_input", index: 0 },
    });

    expect(evaluateMeaningAnswer(seaCard, ["sea", "SEA"], "all_hidden")).toEqual({
      status: "guard",
      guard: { code: "duplicate_entry", index: 1 },
    });

    // Missing one required meaning fails strictly
    expect(evaluateMeaningAnswer(seaCard, ["sea"], "all_hidden")).toEqual({
      status: "graded",
      outcome: "incorrect",
      closeMatch: false,
      normalizedEntries: ["sea"],
      diff: [
        { text: "sea", status: "hit" },
        { text: "ocean", status: "missing" },
      ],
    });

    // Optional synonym is not required, but extra wrong entry fails
    expect(evaluateMeaningAnswer(seaCard, ["sea", "oceans", "river"], "all_hidden")).toEqual({
      status: "graded",
      outcome: "incorrect",
      closeMatch: true,
      normalizedEntries: ["sea", "oceans", "river"],
      diff: [
        { text: "sea", status: "hit" },
        { text: "oceans", status: "hit", closeMatch: true },
        { text: "river", status: "wrong" },
      ],
    });

    // All required meanings present with optional synonym passes
    expect(evaluateMeaningAnswer(seaCard, ["ocean", "sea", "brine"], "all_hidden")).toEqual({
      status: "graded",
      outcome: "correct",
      closeMatch: false,
      normalizedEntries: ["ocean", "sea", "brine"],
      diff: [
        { text: "ocean", status: "hit" },
        { text: "sea", status: "hit" },
        { text: "brine", status: "hit" },
      ],
    });

    // Close-match-only passes with closeMatch: true
    expect(evaluateMeaningAnswer(seaCard, ["sea", "oceans"], "all_hidden")).toEqual({
      status: "graded",
      outcome: "correct",
      closeMatch: true,
      normalizedEntries: ["sea", "oceans"],
      diff: [
        { text: "sea", status: "hit" },
        { text: "oceans", status: "hit", closeMatch: true },
      ],
    });

    // Base+collection with missing 2nd base fails with missing diff item
    expect(evaluateMeaningAnswer(seaCard, ["sea", "brine"], "all_hidden")).toEqual({
      status: "graded",
      outcome: "incorrect",
      closeMatch: false,
      normalizedEntries: ["sea", "brine"],
      diff: [
        { text: "sea", status: "hit" },
        { text: "brine", status: "hit" },
        { text: "ocean", status: "missing" },
      ],
    });
  });
});

describe("resolveKanaInputMode", () => {
  it("resolves mode for kanji and vocab cards", () => {
    expect(
      resolveKanaInputMode(
        makeKanjiReadingCard("on", [
          { reading: "ショク", okurigana: "", isPrimary: true, isJoyo: true, source: "base" },
        ]),
      ),
    ).toBe("katakana");
    expect(
      resolveKanaInputMode(
        makeKanjiReadingCard("kun", [
          { reading: "た", okurigana: "べる", isPrimary: true, isJoyo: true, source: "base" },
        ]),
      ),
    ).toBe("hiragana");
    expect(
      resolveKanaInputMode(
        makeKanjiReadingCard("nanori", [
          { reading: "じき", okurigana: "", isPrimary: true, isJoyo: false, source: "collection" },
        ]),
      ),
    ).toBe("hiragana");
    expect(
      resolveKanaInputMode(
        makeVocabReadingCard([
          { reading: "コーヒー", okurigana: "", isPrimary: true, isJoyo: true, source: "base" },
        ]),
      ),
    ).toBe("katakana");
    expect(
      resolveKanaInputMode(
        makeVocabReadingCard([
          { reading: "がくせい", okurigana: "", isPrimary: true, isJoyo: true, source: "base" },
        ]),
      ),
    ).toBe("hiragana");
    expect(
      resolveKanaInputMode(
        makeVocabReadingCard([
          { reading: "らーめん", okurigana: "", isPrimary: true, isJoyo: true, source: "base" },
          {
            reading: "ラーメン",
            okurigana: "",
            isPrimary: false,
            isJoyo: true,
            source: "collection",
          },
        ]),
      ),
    ).toBe("auto");
    expect(resolveKanaInputMode(makeKanjiMeaningCard([]))).toBe("auto");
  });
});

describe("evaluateReadingAnswer", () => {
  const onCard = makeKanjiReadingCard("on", [
    { reading: "ショク", okurigana: "", isPrimary: true, isJoyo: true, source: "base" },
    { reading: "ジキ", okurigana: "", isPrimary: false, isJoyo: false, source: "base" },
  ]);

  const kunCard = makeKanjiReadingCard("kun", [
    { reading: "た", okurigana: "べる", isPrimary: true, isJoyo: true, source: "base" },
    { reading: "く", okurigana: "う", isPrimary: false, isJoyo: true, source: "base" },
  ]);

  it("finalizes romaji and enforces katakana script guards on on'yomi cards", () => {
    // Valid romaji converts via finalizeKanaInput to Katakana
    expect(evaluateReadingAnswer(onCard, ["jiki", "shoku"], "count_shown", "guided")).toEqual({
      status: "graded",
      outcome: "correct",
      closeMatch: false,
      normalizedEntries: ["ジキ", "ショク"],
      diff: [
        { text: "ジキ", status: "hit" },
        { text: "ショク", status: "hit" },
      ],
    });

    // Actual hiragana triggers guard
    expect(evaluateReadingAnswer(onCard, ["しょく", "ジキ"], "count_shown", "guided")).toEqual({
      status: "guard",
      guard: { code: "wrong_script_katakana", index: 0 },
    });

    // Unconverted ASCII triggers guard
    expect(evaluateReadingAnswer(onCard, ["shokx", "ジキ"], "count_shown", "guided")).toEqual({
      status: "guard",
      guard: { code: "wrong_script_katakana", index: 0 },
    });

    // Duplicate guard
    expect(evaluateReadingAnswer(onCard, ["ショク", "ショク"], "count_shown", "guided")).toEqual({
      status: "guard",
      guard: { code: "duplicate_entry", index: 1 },
    });

    // No typo tolerance on kana
    expect(evaluateReadingAnswer(onCard, ["ショク", "ジク"], "count_shown", "guided")).toEqual({
      status: "graded",
      outcome: "incorrect",
      closeMatch: false,
      normalizedEntries: ["ショク", "ジク"],
      diff: [
        { text: "ショク", status: "hit" },
        { text: "ジク", status: "wrong" },
        { text: "ジキ", status: "missing" },
      ],
    });
  });

  it("enforces hiragana script and okurigana dot rules on kun'yomi cards", () => {
    // Guided mode accepts stem, full word, or dotted
    expect(evaluateReadingAnswer(kunCard, ["ta", "kuu"], "count_shown", "guided")).toEqual({
      status: "graded",
      outcome: "correct",
      closeMatch: false,
      normalizedEntries: ["た", "くう"],
      diff: [
        { text: "た", status: "hit" },
        { text: "くう", status: "hit" },
      ],
    });

    // Katakana triggers hiragana guard
    expect(evaluateReadingAnswer(kunCard, ["タ.ベル", "く.う"], "count_shown", "guided")).toEqual({
      status: "guard",
      guard: { code: "wrong_script_hiragana", index: 0 },
    });

    // Strict mode rejects missing dot when input matches stem+okurigana
    expect(evaluateReadingAnswer(kunCard, ["たべる", "く.う"], "count_shown", "strict")).toEqual({
      status: "guard",
      guard: { code: "missing_okurigana_dot", index: 0 },
    });

    // Hard mode (count_hidden) implies strict dot even if okuriganaMode is guided
    expect(evaluateReadingAnswer(kunCard, ["たべる", "く.う"], "count_hidden", "guided")).toEqual({
      status: "guard",
      guard: { code: "missing_okurigana_dot", index: 0 },
    });

    // Normalizes middle dot ・ -> .
    expect(evaluateReadingAnswer(kunCard, ["た・べる", "く・う"], "count_shown", "strict")).toEqual(
      {
        status: "graded",
        outcome: "correct",
        closeMatch: false,
        normalizedEntries: ["た.べる", "く.う"],
        diff: [
          { text: "た.べる", status: "hit" },
          { text: "く.う", status: "hit" },
        ],
      },
    );

    // Guided mode allows shared stem across distinct readings with different okurigana
    const sharedStemCard = makeKanjiReadingCard("kun", [
      { reading: "い", okurigana: "きる", isPrimary: true, isJoyo: true, source: "base" },
      { reading: "い", okurigana: "かす", isPrimary: false, isJoyo: true, source: "base" },
    ]);
    expect(evaluateReadingAnswer(sharedStemCard, ["い", "い"], "count_shown", "guided")).toEqual({
      status: "graded",
      outcome: "correct",
      closeMatch: false,
      normalizedEntries: ["い", "い"],
      diff: [
        { text: "い", status: "hit" },
        { text: "い", status: "hit" },
      ],
    });
  });

  it("enforces vocab_reading kana guards without okurigana dots", () => {
    const hiraVocab = makeVocabReadingCard([
      { reading: "がくせい", okurigana: "", isPrimary: true, isJoyo: true, source: "base" },
    ]);
    const kataVocab = makeVocabReadingCard([
      { reading: "スーパー", okurigana: "", isPrimary: true, isJoyo: true, source: "base" },
    ]);

    expect(evaluateReadingAnswer(hiraVocab, ["gakusei"], "count_shown", "guided")).toEqual({
      status: "graded",
      outcome: "correct",
      closeMatch: false,
      normalizedEntries: ["がくせい"],
      diff: [{ text: "がくせい", status: "hit" }],
    });

    // Okurigana dot rejected on vocab reading
    expect(evaluateReadingAnswer(hiraVocab, ["がく.せい"], "count_shown", "guided")).toEqual({
      status: "guard",
      guard: { code: "invalid_vocab_kana", index: 0 },
    });

    // Unconverted ASCII rejected on vocab reading
    expect(evaluateReadingAnswer(hiraVocab, ["gakux"], "count_shown", "guided")).toEqual({
      status: "guard",
      guard: { code: "invalid_vocab_kana", index: 0 },
    });

    // Wrong script guards when all target readings share one script
    expect(evaluateReadingAnswer(hiraVocab, ["ガクセイ"], "count_shown", "guided")).toEqual({
      status: "guard",
      guard: { code: "wrong_script_hiragana", index: 0 },
    });
    expect(evaluateReadingAnswer(kataVocab, ["すーぱー"], "count_shown", "guided")).toEqual({
      status: "guard",
      guard: { code: "wrong_script_katakana", index: 0 },
    });

    // Prolongation mark ー is valid in Katakana vocab readings
    expect(evaluateReadingAnswer(kataVocab, ["スーパー"], "count_shown", "guided")).toEqual({
      status: "graded",
      outcome: "correct",
      closeMatch: false,
      normalizedEntries: ["スーパー"],
      diff: [{ text: "スーパー", status: "hit" }],
    });

    // Dispatcher works seamlessly
    expect(
      evaluateStudyCard(hiraVocab, ["がくせい"], {
        meaningStrictness: "any_one",
        readingStrictness: "count_shown",
        okuriganaMode: "guided",
      }),
    ).toMatchObject({ status: "graded", outcome: "correct" });

    // Middle dot ・ (\u30FB) is allowed in foreign-compound vocab readings
    const middleDotVocab = makeVocabReadingCard([
      {
        reading: "サン・フランシスコ",
        okurigana: "",
        isPrimary: true,
        isJoyo: true,
        source: "base",
      },
    ]);
    expect(
      evaluateReadingAnswer(middleDotVocab, ["サン・フランシスコ"], "count_shown", "guided"),
    ).toEqual({
      status: "graded",
      outcome: "correct",
      closeMatch: false,
      normalizedEntries: ["サン・フランシスコ"],
      diff: [{ text: "サン・フランシスコ", status: "hit" }],
    });
    // Halfwidth ･ normalizes via NFKC -> ・
    expect(
      evaluateReadingAnswer(middleDotVocab, ["サン･フランシスコ"], "count_shown", "guided"),
    ).toMatchObject({ status: "graded", outcome: "correct" });

    // Mixed Hiragana+Katakana vocab allows both scripts in auto mode
    const mixedVocab = makeVocabReadingCard([
      { reading: "けしゴム", okurigana: "", isPrimary: true, isJoyo: true, source: "base" },
    ]);
    expect(evaluateReadingAnswer(mixedVocab, ["けしゴム"], "count_shown", "guided")).toMatchObject({
      status: "graded",
      outcome: "correct",
    });

    // Dual-script vocab (hiragana + katakana)
    const dualScriptVocab = makeVocabReadingCard([
      { reading: "らーめん", okurigana: "", isPrimary: true, isJoyo: true, source: "base" },
      { reading: "ラーメン", okurigana: "", isPrimary: false, isJoyo: true, source: "base" },
    ]);
    expect(
      evaluateReadingAnswer(dualScriptVocab, ["らーめん", "ラーメン"], "count_shown", "guided"),
    ).toMatchObject({ status: "graded", outcome: "correct" });

    // Katakana loanword romaji + trailing 'n' finalization
    expect(evaluateReadingAnswer(kataVocab, ["su-pa-"], "count_shown", "guided")).toMatchObject({
      status: "graded",
      outcome: "correct",
    });
    const honVocab = makeVocabReadingCard([
      { reading: "ほん", okurigana: "", isPrimary: true, isJoyo: true, source: "base" },
    ]);
    expect(evaluateReadingAnswer(honVocab, ["hon"], "count_shown", "guided")).toMatchObject({
      status: "graded",
      outcome: "correct",
    });
  });

  it("handles kun strict/guided edge cases and Kuhn bipartite matching across shared stems", () => {
    // Guided dotted + duplicate romaji dot triggers duplicate_entry guard
    expect(evaluateReadingAnswer(kunCard, ["た.べる", "ta.beru"], "count_shown", "guided")).toEqual(
      {
        status: "guard",
        guard: { code: "duplicate_entry", index: 1 },
      },
    );
    expect(
      evaluateReadingAnswer(kunCard, ["ta.beru", "ku.u"], "count_shown", "guided"),
    ).toMatchObject({ status: "graded", outcome: "correct" });

    // Fullwidth ． and halfwidth ･ normalize to .
    expect(
      evaluateReadingAnswer(kunCard, ["た．べる", "く･う"], "count_shown", "strict"),
    ).toMatchObject({ status: "graded", outcome: "correct" });

    // Strict mode: stem-only is incorrect, wrong dot position is incorrect
    expect(evaluateReadingAnswer(kunCard, ["た", "く.う"], "count_shown", "strict")).toMatchObject({
      status: "graded",
      outcome: "incorrect",
    });
    expect(
      evaluateReadingAnswer(kunCard, ["たべ.る", "く.う"], "count_shown", "strict"),
    ).toMatchObject({ status: "graded", outcome: "incorrect" });

    // Okurigana-less kun in strict mode passes without dot
    const plainKun = makeKanjiReadingCard("kun", [
      { reading: "ひと", okurigana: "", isPrimary: true, isJoyo: true, source: "base" },
    ]);
    expect(evaluateReadingAnswer(plainKun, ["ひと"], "count_shown", "strict")).toMatchObject({
      status: "graded",
      outcome: "correct",
    });

    // Kuhn bipartite matching matches complex shared-stem assignments in polynomial time
    const complexKun = makeKanjiReadingCard("kun", [
      { reading: "い", okurigana: "きる", isPrimary: true, isJoyo: true, source: "base" },
      { reading: "い", okurigana: "かす", isPrimary: false, isJoyo: true, source: "base" },
      { reading: "い", okurigana: "ける", isPrimary: false, isJoyo: true, source: "base" },
      { reading: "う", okurigana: "まれる", isPrimary: false, isJoyo: true, source: "base" },
      { reading: "う", okurigana: "む", isPrimary: false, isJoyo: true, source: "base" },
    ]);
    expect(
      evaluateReadingAnswer(
        complexKun,
        ["い", "い.かす", "い.きる", "う", "う.まれる"],
        "count_shown",
        "guided",
      ),
    ).toMatchObject({ status: "graded", outcome: "correct" });
  });

  it("computes partial diffs via evaluateDontKnowPartial without failing on empty/missing count", () => {
    const seaCard = makeKanjiMeaningCard([
      { text: "sea", isPrimary: true, source: "base" },
      { text: "ocean", isPrimary: false, source: "base" },
      { text: "brine", isPrimary: false, source: "collection" },
    ]);

    // Single-answer modes return null
    expect(
      evaluateDontKnowPartial(
        seaCard,
        { meaningStrictness: "any_one", readingStrictness: "count_shown", okuriganaMode: "guided" },
        ["sea"],
      ),
    ).toBeNull();

    // Empty / punctuation-only entries return null
    expect(
      evaluateDontKnowPartial(
        seaCard,
        {
          meaningStrictness: "all_hidden",
          readingStrictness: "count_shown",
          okuriganaMode: "guided",
        },
        ["", "!!!"],
      ),
    ).toBeNull();

    // Partial meaning diff with hit + wrong + closeMatch + missing
    expect(
      evaluateDontKnowPartial(
        seaCard,
        {
          meaningStrictness: "all_hidden",
          readingStrictness: "count_shown",
          okuriganaMode: "guided",
        },
        ["oceans", "river", ""],
      ),
    ).toEqual({
      status: "graded",
      outcome: "incorrect",
      closeMatch: true,
      normalizedEntries: ["oceans", "river"],
      diff: [
        { text: "oceans", status: "hit", closeMatch: true },
        { text: "river", status: "wrong" },
        { text: "sea", status: "missing" },
      ],
    });

    // Partial multi-slot reading diff finalizes romaji kana
    expect(
      evaluateDontKnowPartial(
        kunCard,
        { meaningStrictness: "any_one", readingStrictness: "count_shown", okuriganaMode: "guided" },
        ["ta.beru", ""],
      ),
    ).toEqual({
      status: "graded",
      outcome: "incorrect",
      closeMatch: false,
      normalizedEntries: ["た.べる"],
      diff: [
        { text: "た.べる", status: "hit" },
        { text: "く.う", status: "missing" },
      ],
    });

    // Single-slot count_shown reading returns null
    const singleReading = makeVocabReadingCard([
      { reading: "がくせい", okurigana: "", isPrimary: true, isJoyo: true, source: "base" },
    ]);
    expect(
      evaluateDontKnowPartial(
        singleReading,
        { meaningStrictness: "any_one", readingStrictness: "count_shown", okuriganaMode: "guided" },
        ["がくせい"],
      ),
    ).toBeNull();

    // count_hidden single reading IS a multi-answer mode
    expect(
      evaluateDontKnowPartial(
        singleReading,
        {
          meaningStrictness: "any_one",
          readingStrictness: "count_hidden",
          okuriganaMode: "guided",
        },
        ["gakusei"],
      ),
    ).toEqual({
      status: "graded",
      outcome: "incorrect",
      closeMatch: false,
      normalizedEntries: ["がくせい"],
      diff: [{ text: "がくせい", status: "hit" }],
    });
  });

  it("accepts personal userSynonyms across all meaning modes without inflating required counts", () => {
    const seaCard = makeKanjiMeaningCard(
      [
        { text: "sea", isPrimary: true, source: "base" },
        { text: "ocean", isPrimary: false, source: "base" },
        { text: "brine", isPrimary: false, source: "collection" },
      ],
      ["Big Blue", "Sea", "brine"],
    );

    // Required count stays strictly base meanings (2), unaffected by userSynonyms.
    expect(getRequiredMeaningTargets(seaCard.payload.meanings)).toHaveLength(2);

    // any_one accepts exact and fuzzy personal synonym matches.
    expect(evaluateMeaningAnswer(seaCard, ["big blue"], "any_one")).toEqual({
      status: "graded",
      outcome: "correct",
      closeMatch: false,
      normalizedEntries: ["big blue"],
    });
    expect(evaluateMeaningAnswer(seaCard, ["big bluu"], "any_one")).toEqual({
      status: "graded",
      outcome: "correct",
      closeMatch: true,
      normalizedEntries: ["big bluu"],
    });

    // all_shown allows personal synonyms to satisfy slots without inflating slot count.
    expect(evaluateMeaningAnswer(seaCard, ["sea", "big blue"], "all_shown")).toEqual({
      status: "graded",
      outcome: "correct",
      closeMatch: false,
      normalizedEntries: ["sea", "big blue"],
      diff: [
        { text: "sea", status: "hit" },
        { text: "big blue", status: "hit" },
      ],
    });

    // all_hidden requires base meanings (2) and accepts personal synonym as bonus/optional hit.
    expect(evaluateMeaningAnswer(seaCard, ["sea", "ocean", "big blue"], "all_hidden")).toEqual({
      status: "graded",
      outcome: "correct",
      closeMatch: false,
      normalizedEntries: ["sea", "ocean", "big blue"],
      diff: [
        { text: "sea", status: "hit" },
        { text: "ocean", status: "hit" },
        { text: "big blue", status: "hit" },
      ],
    });

    // all_hidden fails if a personal synonym substitutes for a missing required base meaning.
    expect(evaluateMeaningAnswer(seaCard, ["sea", "big blue"], "all_hidden")).toEqual({
      status: "graded",
      outcome: "incorrect",
      closeMatch: false,
      normalizedEntries: ["sea", "big blue"],
      diff: [
        { text: "sea", status: "hit" },
        { text: "big blue", status: "hit" },
        { text: "ocean", status: "missing" },
      ],
    });

    // Duplicate/blank/punctuation-variant userSynonyms are cleanly ignored on vocab_meaning too.
    const vocabCard = makeVocabMeaningCard(
      [{ text: "student", isPrimary: true, source: "base" }],
      ["", "  ", "Student!", "learner", "LEARNER"],
    );
    expect(evaluateMeaningAnswer(vocabCard, ["learner"], "any_one")).toEqual({
      status: "graded",
      outcome: "correct",
      closeMatch: false,
      normalizedEntries: ["learner"],
    });

    // evaluateDontKnowPartial recognizes userSynonyms as hit without adding them as missing.
    expect(
      evaluateDontKnowPartial(
        seaCard,
        {
          meaningStrictness: "all_hidden",
          readingStrictness: "count_shown",
          okuriganaMode: "guided",
        },
        ["big blue"],
      ),
    ).toEqual({
      status: "graded",
      outcome: "incorrect",
      closeMatch: false,
      normalizedEntries: ["big blue"],
      diff: [
        { text: "big blue", status: "hit" },
        { text: "sea", status: "missing" },
        { text: "ocean", status: "missing" },
      ],
    });
  });

  it("accepts parenthetical-stripped glosses alongside full strings across all meaning modes", () => {
    const gakuseiCard = makeVocabMeaningCard(
      [{ text: "student (esp. a university student)", isPrimary: true, source: "base" }],
      ["learner (adult)"],
    );

    expect(
      getRequiredMeaningTargets([
        { text: "student (esp. a university student)", isPrimary: true, source: "base" },
        { text: "Student（bes. Universitätsstudent）", isPrimary: false, source: "base" },
        { text: "(esp. formal)", isPrimary: false, source: "base" },
        {
          text: "  (arch.) high school (secondary)  student (pupil)  ",
          isPrimary: false,
          source: "base",
        },
        { text: "nested (outer (inner) detail)", isPrimary: false, source: "base" },
        { text: "unbalanced (open", isPrimary: false, source: "base" },
        { text: "unbalanced close)", isPrimary: false, source: "base" },
        { text: "(...)", isPrimary: false, source: "base" },
      ]).map((t) => ({ normalized: t.normalized, acceptedNormalized: t.acceptedNormalized })),
    ).toEqual([
      {
        normalized: "student esp a university student",
        acceptedNormalized: ["student esp a university student", "student"],
      },
      {
        normalized: "studentbes universitätsstudent",
        acceptedNormalized: ["studentbes universitätsstudent", "student"],
      },
      {
        normalized: "esp formal",
        acceptedNormalized: ["esp formal"],
      },
      {
        normalized: "arch high school secondary student pupil",
        acceptedNormalized: ["arch high school secondary student pupil", "high school student"],
      },
      {
        normalized: "nested outer inner detail",
        acceptedNormalized: ["nested outer inner detail", "nested"],
      },
      {
        normalized: "unbalanced open",
        acceptedNormalized: ["unbalanced open"],
      },
      {
        normalized: "unbalanced close",
        acceptedNormalized: ["unbalanced close"],
      },
    ]);

    // any_one accepts stripped ASCII qualifier, full gloss, user synonym stripped, and fair typo
    expect(evaluateMeaningAnswer(gakuseiCard, ["student"], "any_one")).toEqual({
      status: "graded",
      outcome: "correct",
      closeMatch: false,
      normalizedEntries: ["student"],
    });
    expect(
      evaluateMeaningAnswer(gakuseiCard, ["student (esp. a university student)"], "any_one"),
    ).toEqual({
      status: "graded",
      outcome: "correct",
      closeMatch: false,
      normalizedEntries: ["student esp a university student"],
    });
    expect(evaluateMeaningAnswer(gakuseiCard, ["learner"], "any_one")).toEqual({
      status: "graded",
      outcome: "correct",
      closeMatch: false,
      normalizedEntries: ["learner"],
    });
    expect(evaluateMeaningAnswer(gakuseiCard, ["studnt"], "any_one")).toEqual({
      status: "graded",
      outcome: "correct",
      closeMatch: true,
      normalizedEntries: ["studnt"],
    });
    // Parenthetical-only fragment, too-short typo, and wrong user parenthetical are rejected
    expect(evaluateMeaningAnswer(gakuseiCard, ["university"], "any_one")).toEqual({
      status: "graded",
      outcome: "incorrect",
      closeMatch: false,
      normalizedEntries: ["university"],
    });
    expect(evaluateMeaningAnswer(gakuseiCard, ["stud"], "any_one")).toEqual({
      status: "graded",
      outcome: "incorrect",
      closeMatch: false,
      normalizedEntries: ["stud"],
    });
    expect(evaluateMeaningAnswer(gakuseiCard, ["student (wrong guess)"], "any_one")).toEqual({
      status: "graded",
      outcome: "incorrect",
      closeMatch: false,
      normalizedEntries: ["student wrong guess"],
    });

    // Fullwidth Japanese/German parentheticals (with and without adjacent spaces)
    const deCard = makeVocabMeaningCard([
      { text: "（umg.）Schüler（an der Schule）", isPrimary: true, source: "base" },
    ]);
    expect(evaluateMeaningAnswer(deCard, ["Schüler"], "any_one")).toEqual({
      status: "graded",
      outcome: "correct",
      closeMatch: false,
      normalizedEntries: ["schüler"],
    });
    expect(evaluateMeaningAnswer(deCard, ["(umg.)Schüler(an der Schule)"], "any_one")).toEqual({
      status: "graded",
      outcome: "correct",
      closeMatch: false,
      normalizedEntries: ["umgschüleran der schule"],
    });

    // Entirely-parenthetical gloss never collapses to empty
    const parenOnlyCard = makeVocabMeaningCard([
      { text: "(esp. polite)", isPrimary: true, source: "base" },
      { text: "（特に大学生）", isPrimary: false, source: "base" },
    ]);
    expect(evaluateMeaningAnswer(parenOnlyCard, [""], "any_one")).toEqual({
      status: "guard",
      guard: { code: "empty_input", index: 0 },
    });
    expect(evaluateMeaningAnswer(parenOnlyCard, ["(esp. polite)"], "any_one")).toEqual({
      status: "graded",
      outcome: "correct",
      closeMatch: false,
      normalizedEntries: ["esp polite"],
    });
    expect(evaluateMeaningAnswer(parenOnlyCard, ["特に大学生"], "any_one")).toEqual({
      status: "graded",
      outcome: "correct",
      closeMatch: false,
      normalizedEntries: ["特に大学生"],
    });

    // Short stripped fragments accept exact match but have zero Levenshtein typo tolerance
    const shortStrippedCard = makeKanjiMeaningCard([
      { text: "cat (domestic feline)", isPrimary: true, source: "base" },
      { text: "in (the sense of)", isPrimary: false, source: "base" },
    ]);
    expect(evaluateMeaningAnswer(shortStrippedCard, ["cat"], "any_one")).toMatchObject({
      status: "graded",
      outcome: "correct",
      closeMatch: false,
    });
    expect(evaluateMeaningAnswer(shortStrippedCard, ["bat"], "any_one")).toMatchObject({
      status: "graded",
      outcome: "incorrect",
      closeMatch: false,
    });
    expect(evaluateMeaningAnswer(shortStrippedCard, ["cats"], "any_one")).toMatchObject({
      status: "graded",
      outcome: "incorrect",
      closeMatch: false,
    });
    expect(evaluateMeaningAnswer(shortStrippedCard, ["on"], "any_one")).toMatchObject({
      status: "graded",
      outcome: "incorrect",
      closeMatch: false,
    });

    // all_shown, all_hidden, and evaluateDontKnowPartial share identical parenthetical matching
    const multiCard = makeKanjiMeaningCard([
      { text: "student (esp. a university student)", isPrimary: true, source: "base" },
      { text: "scholar (learned person)", isPrimary: false, source: "base" },
      { text: "student", isPrimary: false, source: "collection" },
    ]);
    expect(evaluateMeaningAnswer(multiCard, ["student", "scholar"], "all_shown")).toEqual({
      status: "graded",
      outcome: "correct",
      closeMatch: false,
      normalizedEntries: ["student", "scholar"],
      diff: [
        { text: "student", status: "hit" },
        { text: "scholar", status: "hit" },
      ],
    });
    // Collection synonym matching a stripped base gloss cannot double-credit a second slot
    expect(
      evaluateMeaningAnswer(
        multiCard,
        ["student", "student (esp. a university student)"],
        "all_shown",
      ),
    ).toEqual({
      status: "graded",
      outcome: "incorrect",
      closeMatch: false,
      normalizedEntries: ["student", "student esp a university student"],
      diff: [
        { text: "student", status: "wrong" },
        { text: "student (esp. a university student)", status: "hit" },
        { text: "scholar (learned person)", status: "missing" },
      ],
    });
    expect(evaluateMeaningAnswer(multiCard, ["student"], "all_hidden")).toEqual({
      status: "graded",
      outcome: "incorrect",
      closeMatch: false,
      normalizedEntries: ["student"],
      diff: [
        { text: "student", status: "hit" },
        { text: "scholar (learned person)", status: "missing" },
      ],
    });
    expect(
      evaluateDontKnowPartial(
        multiCard,
        {
          meaningStrictness: "all_hidden",
          readingStrictness: "count_shown",
          okuriganaMode: "guided",
        },
        ["student"],
      ),
    ).toEqual({
      status: "graded",
      outcome: "incorrect",
      closeMatch: false,
      normalizedEntries: ["student"],
      diff: [
        { text: "student", status: "hit" },
        { text: "scholar (learned person)", status: "missing" },
      ],
    });

    // Exact full gloss matches before stripped variants so earlier stripped entry cannot steal it
    const fullAndBareCard = makeVocabMeaningCard([
      { text: "student (university)", isPrimary: true, source: "base" },
      { text: "student", isPrimary: false, source: "base" },
    ]);
    expect(
      evaluateMeaningAnswer(fullAndBareCard, ["student", "student (university)"], "all_shown"),
    ).toEqual({
      status: "graded",
      outcome: "correct",
      closeMatch: false,
      normalizedEntries: ["student", "student university"],
      diff: [
        { text: "student", status: "hit" },
        { text: "student (university)", status: "hit" },
      ],
    });
  });
});

function makeRadicalNamingCard(
  meanings: MeaningItemDTO[],
  userSynonyms: string[] = [],
): RadicalNamingCardDTO {
  return {
    ...BASE_CARD_FIELDS,
    cardType: "radical_naming",
    facetKey: "name",
    entryKind: "radical",
    payload: {
      character: "氵",
      slug: "water-left",
      activeLocale: "en",
      resolvedMeaningLocale: "en",
      meanings,
      userSynonyms,
      meaningMnemonic: null,
      meaningMnemonicLocale: "en",
      meaningMnemonicSource: "base",
      userMeaningMnemonic: null,
      deckNote: null,
      positions: ["hen"],
      strokeCount: 3,
      kangxiNumber: 85,
      japaneseName: "さんずい",
    },
  };
}

function makeKanjiWritingCard(): KanjiWritingCardDTO {
  return {
    ...BASE_CARD_FIELDS,
    cardType: "kanji_writing",
    facetKey: "writing",
    entryKind: "kanji",
    payload: {
      character: "水",
      activeLocale: "en",
      resolvedMeaningLocale: "en",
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
}

describe("radical_naming and kanji_writing evaluation", () => {
  const defaultSettings = {
    meaningStrictness: "any_one" as const,
    readingStrictness: "count_shown" as const,
    okuriganaMode: "guided" as const,
  };

  it("evaluates radical_naming across any_one, typo, all_shown, all_hidden, duplicate, and dont_know partial", () => {
    const card = makeRadicalNamingCard(
      [
        { text: "water", isPrimary: true, source: "base" },
        { text: "liquid", isPrimary: false, source: "base" },
        { text: "splash", isPrimary: false, source: "collection" },
      ],
      ["drops"],
    );

    expect(evaluateStudyCard(card, ["Water"], defaultSettings)).toEqual({
      status: "graded",
      outcome: "correct",
      closeMatch: false,
      normalizedEntries: ["water"],
    });
    expect(evaluateStudyCard(card, ["watre"], defaultSettings)).toEqual({
      status: "graded",
      outcome: "incorrect",
      closeMatch: false,
      normalizedEntries: ["watre"],
    });
    expect(evaluateStudyCard(card, ["watet"], defaultSettings)).toEqual({
      status: "graded",
      outcome: "correct",
      closeMatch: true,
      normalizedEntries: ["watet"],
    });
    expect(evaluateStudyCard(card, ["drops"], defaultSettings)).toEqual({
      status: "graded",
      outcome: "correct",
      closeMatch: false,
      normalizedEntries: ["drops"],
    });
    expect(
      evaluateStudyCard(card, ["water", "water"], {
        ...defaultSettings,
        meaningStrictness: "all_shown",
      }),
    ).toEqual({
      status: "guard",
      guard: { code: "duplicate_entry", index: 1 },
    });
    expect(
      evaluateStudyCard(card, ["water"], {
        ...defaultSettings,
        meaningStrictness: "all_hidden",
      }),
    ).toEqual({
      status: "graded",
      outcome: "incorrect",
      closeMatch: false,
      normalizedEntries: ["water"],
      diff: [
        { text: "water", status: "hit" },
        { text: "liquid", status: "missing" },
      ],
    });
    expect(
      evaluateDontKnowPartial(card, { ...defaultSettings, meaningStrictness: "all_hidden" }, [
        "splash",
      ]),
    ).toEqual({
      status: "graded",
      outcome: "incorrect",
      closeMatch: false,
      normalizedEntries: ["splash"],
      diff: [
        { text: "splash", status: "hit" },
        { text: "water", status: "missing" },
        { text: "liquid", status: "missing" },
      ],
    });
  });

  it("evaluates kanji_writing completion and guards non-writing evaluators cleanly", () => {
    expect(evaluateWritingCompletion({ totalMisses: 0, assisted: false })).toEqual({
      status: "graded",
      outcome: "correct",
      closeMatch: false,
      normalizedEntries: [],
    });
    expect(evaluateWritingCompletion({ totalMisses: 3, assisted: false })).toEqual({
      status: "graded",
      outcome: "correct",
      closeMatch: false,
      normalizedEntries: [],
    });
    expect(evaluateWritingCompletion({ totalMisses: 0, assisted: true })).toEqual({
      status: "graded",
      outcome: "incorrect",
      closeMatch: false,
      normalizedEntries: [],
    });

    const writingCard = makeKanjiWritingCard();
    expect(resolveKanaInputMode(writingCard)).toBe("auto");
    expect(resolveKanaInputMode(makeRadicalNamingCard([]))).toBe("auto");
    expect(evaluateStudyCard(writingCard, ["water"], defaultSettings)).toEqual({
      status: "graded",
      outcome: "incorrect",
      closeMatch: false,
      normalizedEntries: [],
    });
    expect(evaluateDontKnowPartial(writingCard, defaultSettings, ["water"])).toBeNull();
  });
});

describe("formatStudyProgress and formatAccuracyPercent", () => {
  it("zero-pads progress to at least 2 digits or total digit count", () => {
    expect(formatStudyProgress({ clearedCards: 7, failedCards: 0, totalCards: 32 })).toBe(
      "07 / 32",
    );
    expect(formatStudyProgress({ clearedCards: 2, failedCards: 1, totalCards: 5 })).toBe("03 / 05");
    expect(formatStudyProgress({ clearedCards: 7, failedCards: 0, totalCards: 120 })).toBe(
      "007 / 120",
    );
    expect(formatStudyProgress({ clearedCards: 15, failedCards: 0, totalCards: 10 })).toBe(
      "10 / 10",
    );
  });

  it("formats accuracy ratios safely", () => {
    expect(formatAccuracyPercent(null)).toBe("—");
    expect(formatAccuracyPercent(Number.NaN)).toBe("—");
    expect(formatAccuracyPercent(0)).toBe("0%");
    expect(formatAccuracyPercent(0.836)).toBe("84%");
    expect(formatAccuracyPercent(1)).toBe("100%");
    expect(formatAccuracyPercent(1.4)).toBe("100%");
  });
});
