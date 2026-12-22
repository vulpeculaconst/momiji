(() => {
  // =========================================================================
  // Exact production SVGs from packages/icons/src/*.svg (zero CDN, zero emoji)
  // =========================================================================
  const HANKO_SVGS = {
    radical: `<svg viewBox="0 0 24 24" fill="none" aria-hidden="true"><g><path d="M12 1.75C18.65 1.75 22.25 5.35 22.25 12C22.25 18.65 18.65 22.25 12 22.25C5.35 22.25 1.75 18.65 1.75 12C1.75 5.35 5.35 1.75 12 1.75Z" fill="var(--entity-seal, currentColor)"/></g><g class="hanko-ring"><path d="M12 3.85C17.3 3.85 20.15 6.7 20.15 12C20.15 17.3 17.3 20.15 12 20.15C6.7 20.15 3.85 17.3 3.85 12C3.85 6.7 6.7 3.85 12 3.85Z" stroke="var(--entity-on-seal, var(--color-bg))" stroke-width="0.95" stroke-linecap="round" pathLength="16" stroke-dasharray="0.22 0.78" stroke-dashoffset="0.11"/></g><g transform="translate(12 12) scale(0.62) translate(-12 -12)"><path d="M12 19.8V9.2" stroke="var(--entity-on-seal, var(--color-bg))" stroke-width="2.29" stroke-linecap="round"/><path d="M11.8 12.2C11.2 8.4 8.4 6.2 4.5 6.8C5.1 10.5 8.1 12.6 11.8 12.2Z" fill="var(--entity-on-seal, var(--color-bg))"/><path d="M12.2 9.8C12.8 6 15.6 3.8 19.5 4.4C18.9 8.1 15.9 10.2 12.2 9.8Z" fill="var(--entity-on-seal, var(--color-bg))"/><path d="M6.4 19.8C8.1 17.4 10 16.4 12 16.4C14 16.4 15.9 17.4 17.6 19.8" stroke="var(--entity-on-seal, var(--color-bg))" stroke-width="2.29" stroke-linecap="round"/></g></svg>`,
    kanji: `<svg viewBox="0 0 24 24" fill="none" aria-hidden="true"><g><path d="M12 1.75C18.65 1.75 22.25 5.35 22.25 12C22.25 18.65 18.65 22.25 12 22.25C5.35 22.25 1.75 18.65 1.75 12C1.75 5.35 5.35 1.75 12 1.75Z" fill="var(--entity-seal, currentColor)"/></g><g class="hanko-ring"><path d="M12 3.85C17.3 3.85 20.15 6.7 20.15 12C20.15 17.3 17.3 20.15 12 20.15C6.7 20.15 3.85 17.3 3.85 12C3.85 6.7 6.7 3.85 12 3.85Z" stroke="var(--entity-on-seal, var(--color-bg))" stroke-width="0.95" stroke-linecap="round" pathLength="16" stroke-dasharray="0.22 0.78" stroke-dashoffset="0.11"/></g><g transform="translate(12 12) scale(0.62) translate(-12 -12)"><path d="M11.6 3.7C12 4.6 12.2 5.4 12.3 6.2" stroke="var(--entity-on-seal, var(--color-bg))" stroke-width="2.42" stroke-linecap="round"/><path d="M4.2 8.5C9 8.2 15 7.9 19.8 8.1" stroke="var(--entity-on-seal, var(--color-bg))" stroke-width="2.42" stroke-linecap="round"/><path d="M15.6 8.3C14.5 13.4 10.6 17.5 4.6 19.9" stroke="var(--entity-on-seal, var(--color-bg))" stroke-width="2.42" stroke-linecap="round"/><path d="M8.2 9.6C9.6 13.8 13.2 17.4 19.4 19.9" stroke="var(--entity-on-seal, var(--color-bg))" stroke-width="2.42" stroke-linecap="round"/></g></svg>`,
    vocab: `<svg viewBox="0 0 24 24" fill="none" aria-hidden="true"><g><path d="M12 1.75C18.65 1.75 22.25 5.35 22.25 12C22.25 18.65 18.65 22.25 12 22.25C5.35 22.25 1.75 18.65 1.75 12C1.75 5.35 5.35 1.75 12 1.75Z" fill="var(--entity-seal, currentColor)"/></g><g class="hanko-ring"><path d="M12 3.85C17.3 3.85 20.15 6.7 20.15 12C20.15 17.3 17.3 20.15 12 20.15C6.7 20.15 3.85 17.3 3.85 12C3.85 6.7 6.7 3.85 12 3.85Z" stroke="var(--entity-on-seal, var(--color-bg))" stroke-width="0.95" stroke-linecap="round" pathLength="16" stroke-dasharray="0.22 0.78" stroke-dashoffset="0.11"/></g><g transform="translate(12 12) scale(0.62) translate(-12 -12)"><g transform="rotate(11 12 12)"><rect x="6.1" y="4.2" width="11.8" height="15.4" rx="2.3" stroke="var(--entity-on-seal, var(--color-bg))" stroke-width="2.23"/><circle cx="12" cy="7.4" r="1.35" fill="var(--entity-on-seal, var(--color-bg))"/><path d="M12 10.6V15.3" stroke="var(--entity-on-seal, var(--color-bg))" stroke-width="2.48" stroke-linecap="round"/></g></g></svg>`,
  };

  const SEAL_SM_SVGS = {
    radical: `<svg viewBox="0 0 24 24" fill="none" aria-hidden="true"><g><path d="M12 1.75C18.65 1.75 22.25 5.35 22.25 12C22.25 18.65 18.65 22.25 12 22.25C5.35 22.25 1.75 18.65 1.75 12C1.75 5.35 5.35 1.75 12 1.75Z" fill="var(--entity-seal, currentColor)" stroke="none"/></g><g transform="translate(12 12) scale(0.76) translate(-12 -12)"><path d="M12 19.8V9.2" stroke="var(--entity-on-seal, var(--color-bg))" stroke-width="2.07" stroke-linecap="round"/><path d="M11.8 12.2C11.2 8.4 8.4 6.2 4.5 6.8C5.1 10.5 8.1 12.6 11.8 12.2Z" fill="var(--entity-on-seal, var(--color-bg))"/><path d="M12.2 9.8C12.8 6 15.6 3.8 19.5 4.4C18.9 8.1 15.9 10.2 12.2 9.8Z" fill="var(--entity-on-seal, var(--color-bg))"/><path d="M6.4 19.8C8.1 17.4 10 16.4 12 16.4C14 16.4 15.9 17.4 17.6 19.8" stroke="var(--entity-on-seal, var(--color-bg))" stroke-width="2.07" stroke-linecap="round"/></g></svg>`,
    kanji: `<svg viewBox="0 0 24 24" fill="none" aria-hidden="true"><g><path d="M12 1.75C18.65 1.75 22.25 5.35 22.25 12C22.25 18.65 18.65 22.25 12 22.25C5.35 22.25 1.75 18.65 1.75 12C1.75 5.35 5.35 1.75 12 1.75Z" fill="var(--entity-seal, currentColor)" stroke="none"/></g><g transform="translate(12 12) scale(0.76) translate(-12 -12)"><path d="M11.6 3.7C12 4.6 12.2 5.4 12.3 6.2" stroke="var(--entity-on-seal, var(--color-bg))" stroke-width="2.18" stroke-linecap="round"/><path d="M4.2 8.5C9 8.2 15 7.9 19.8 8.1" stroke="var(--entity-on-seal, var(--color-bg))" stroke-width="2.18" stroke-linecap="round"/><path d="M15.6 8.3C14.5 13.4 10.6 17.5 4.6 19.9" stroke="var(--entity-on-seal, var(--color-bg))" stroke-width="2.18" stroke-linecap="round"/><path d="M8.2 9.6C9.6 13.8 13.2 17.4 19.4 19.9" stroke="var(--entity-on-seal, var(--color-bg))" stroke-width="2.18" stroke-linecap="round"/></g></svg>`,
    vocab: `<svg viewBox="0 0 24 24" fill="none" aria-hidden="true"><g><path d="M12 1.75C18.65 1.75 22.25 5.35 22.25 12C22.25 18.65 18.65 22.25 12 22.25C5.35 22.25 1.75 18.65 1.75 12C1.75 5.35 5.35 1.75 12 1.75Z" fill="var(--entity-seal, currentColor)" stroke="none"/></g><g transform="translate(12 12) scale(0.76) translate(-12 -12)"><g transform="rotate(11 12 12)"><rect x="6.1" y="4.2" width="11.8" height="15.4" rx="2.3" stroke="var(--entity-on-seal, var(--color-bg))" stroke-width="2.02"/><circle cx="12" cy="7.4" r="1.35" fill="var(--entity-on-seal, var(--color-bg))"/><path d="M12 10.6V15.3" stroke="var(--entity-on-seal, var(--color-bg))" stroke-width="2.24" stroke-linecap="round"/></g></g></svg>`,
  };

  const ICONS = {
    // Exact path from packages/icons/src/home.svg
    home: `<svg class="ui-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M3 10.5 12 3l9 7.5"/><path d="M5 9.5V20h14V9.5"/></svg>`,
    next: `<svg class="ui-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M5 12h14M12 5l7 7-7 7"/></svg>`,
    info: `<svg class="ui-icon" viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="9"/><path d="M12 16v-4M12 8h.01"/></svg>`,
    close: `<svg class="ui-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M18 6 6 18M6 6l12 12"/></svg>`,
    check: `<svg class="ui-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M20 6 9 17l-5-5"/></svg>`,
    xCircle: `<svg class="ui-icon" viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="9"/><path d="m15 9-6 6M9 9l6 6"/></svg>`,
    undo: `<svg class="ui-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M3 7v6h6"/><path d="M21 17a9 9 0 0 0-9-9 9 9 0 0 0-6 2.3L3 13"/></svg>`,
    plus: `<svg class="ui-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M12 5v14M5 12h14"/></svg>`,
    alert: `<svg class="ui-icon" viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="9"/><path d="M12 8v4M12 16h.01"/></svg>`,
    flip: `<svg class="ui-icon" viewBox="0 0 24 24" aria-hidden="true"><rect x="3" y="5" width="18" height="14" rx="2"/><path d="M8 12h8"/></svg>`,
    keyboard: `<svg class="ui-icon" viewBox="0 0 24 24" aria-hidden="true"><rect x="2.5" y="5.5" width="19" height="13" rx="2"/><path d="M6.5 9.5h.01M10.5 9.5h.01M14.5 9.5h.01M17.5 9.5h.01M7.5 14.5h9"/></svg>`,
    minus: `<svg class="ui-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M5 12h14"/></svg>`,
  };

  // =========================================================================
  // Realistic Japanese Vocabulary Dataset (5 representative items, zero Lorem)
  // =========================================================================
  const VOCAB_ITEMS = {
    gakusei: {
      id: "gakusei",
      shortLabel: "学生",
      displayForm: "学生",
      lenClass: "short",
      readingText: "がくせい",
      rubyHtml: "<ruby>学<rt>がく</rt></ruby><ruby>生<rt>せい</rt></ruby>",
      isJukujikun: false,
      isPureKana: false,
      facets: ["reading", "meaning"],
      progress: "04 / 18",
      deckName: "JP-101 · Week 3",
      coarsePos: ["Noun"],
      senses: [
        {
          pos: ["Noun"],
          glosses: "student (esp. a university student)",
        },
      ],
      extraDeckSynonyms: "college student",
      constituentKanji: [
        { glyph: "学", meaning: "Study", reading: "ガク", isParent: false },
        { glyph: "生", meaning: "Life", reading: "セイ", isParent: true },
      ],
      mnemonic:
        "Someone whose life (生) is devoted to study (学) is a student—combining the anchor on'yomi ガク + セイ straight into がくせい.",
      mnemonicSource: "Deck · JP-101 (EN)",
      localeFallback: false,
      deckNote:
        "Attached under 生 — both kanji keep their standard on'yomi readings.",
      reading: {
        answer: "がくせい",
        prefillGuard: "gakusei",
        guardText: "Finish converting romaji to Hiragana (e.g., がくせい)",
        verdictCorrectDetail: "がくせい",
        verdictWrongDetail: "You entered: がくしょう",
        hardEntered: ["がくせい"],
        diffItems: [
          { text: "がくせい", status: "hit" },
        ],
      },
      meaning: {
        answer: "student",
        prefillGuard: "student",
        guardText: "Already entered: “student”",
        verdictCorrectDetail: "student · close match accepted",
        verdictWrongDetail: "You entered: scholar",
        addSynonymText: "Add “scholar” as deck synonym",
        addSynonymHardText: "Add “pupil” as deck synonym",
        hardEntered: ["student", "pupil"],
        diffItems: [
          { text: "student", status: "hit" },
          { text: "pupil", status: "wrong" },
          { text: "university student", status: "missing" },
        ],
      },
    },
    umareru: {
      id: "umareru",
      shortLabel: "生まれる",
      displayForm: "生まれる",
      lenClass: "medium",
      readingText: "うまれる",
      rubyHtml: "<ruby>生<rt>う</rt></ruby>まれる",
      isJukujikun: false,
      isPureKana: false,
      facets: ["reading", "meaning"],
      progress: "09 / 18",
      deckName: "JP-101 · Week 3",
      coarsePos: ["ru-verb (Ichidan)", "Intransitive"],
      senses: [
        {
          pos: ["ru-verb (Ichidan)", "Intransitive"],
          glosses: "to be born",
        },
        {
          pos: ["ru-verb (Ichidan)", "Intransitive"],
          glosses: "to come into being; to arise; to originate",
        },
      ],
      extraDeckSynonyms: null,
      constituentKanji: [
        { glyph: "生", meaning: "Life", reading: "う.まれる", isParent: true },
      ],
      mnemonic:
        "When a new life (生) arrives, you let out an amazed “oooh” (う) as it is born—an intransitive ichidan verb ending in まれる.",
      mnemonicSource: "Deck · JP-101 (EN)",
      localeFallback: false,
      deckNote:
        "Introduces the kun'yomi stem う beyond 生’s anchor reading セイ. Contrast with transitive 生む (うむ, to give birth).",
      reading: {
        answer: "うまれる",
        prefillGuard: "umareru",
        guardText: "Enter Hiragana only — finish converting romaji (うまれる)",
        verdictCorrectDetail: "うまれる",
        verdictWrongDetail: "You entered: せいまれる",
        hardEntered: ["うまれる"],
        diffItems: [
          { text: "うまれる", status: "hit" },
        ],
      },
      meaning: {
        answer: "to be born",
        prefillGuard: "to be born",
        guardText: "Already entered: “to be born”",
        verdictCorrectDetail: "to be born",
        verdictWrongDetail: "You entered: to give birth",
        addSynonymText: "Add “to give birth” as deck synonym",
        addSynonymHardText: "Add “arise” as deck synonym",
        hardEntered: ["to be born", "arise"],
        diffItems: [
          { text: "to be born", status: "hit" },
          { text: "arise", status: "wrong" },
          { text: "to come into being", status: "missing" },
        ],
      },
    },
    kyou: {
      id: "kyou",
      shortLabel: "今日",
      displayForm: "今日",
      lenClass: "short",
      readingText: "きょう",
      rubyHtml: "<ruby>今日<rt>きょう</rt></ruby>",
      isJukujikun: true,
      isPureKana: false,
      facets: ["reading", "meaning"],
      progress: "12 / 18",
      deckName: "JP-101 · Week 3",
      coarsePos: ["Noun", "Adverbial"],
      senses: [
        {
          pos: ["Noun", "Adverbial"],
          glosses: "today; this day",
        },
      ],
      extraDeckSynonyms: null,
      constituentKanji: [
        { glyph: "今", meaning: "Now", reading: "コン", isParent: false },
        { glyph: "日", meaning: "Day", reading: "ニチ", isParent: false },
      ],
      mnemonic:
        "Now (今) + day (日) means today, but its reading きょう is a whole-word jukujikun—picture starting today on a fresh piano key (きょ).",
      mnemonicSource: "Canonical",
      localeFallback: true,
      deckNote:
        "Standalone jukujikun entry — neither 今 nor 日 carries きょう individually; read across the full two-kanji span.",
      reading: {
        answer: "きょう",
        prefillGuard: "キョウ",
        guardText: "Use Hiragana for vocabulary readings (きょう)",
        verdictCorrectDetail: "きょう",
        verdictWrongDetail: "You entered: こんにち",
        hardEntered: ["きょう"],
        diffItems: [
          { text: "きょう", status: "hit" },
        ],
      },
      meaning: {
        answer: "today",
        prefillGuard: "today",
        guardText: "Already entered: “today”",
        verdictCorrectDetail: "today",
        verdictWrongDetail: "You entered: this morning",
        addSynonymText: "Add “this morning” as deck synonym",
        addSynonymHardText: "Add “now” as deck synonym",
        hardEntered: ["today", "now"],
        diffItems: [
          { text: "today", status: "hit" },
          { text: "now", status: "wrong" },
          { text: "this day", status: "missing" },
        ],
      },
    },
    jidouhanbaiki: {
      id: "jidouhanbaiki",
      shortLabel: "自動販売機",
      displayForm: "自動販売機",
      lenClass: "long",
      readingText: "じどうはんばいき",
      rubyHtml:
        "<ruby>自<rt>じ</rt></ruby><ruby>動<rt>どう</rt></ruby><ruby>販<rt>はん</rt></ruby><ruby>売<rt>ばい</rt></ruby><ruby>機<rt>き</rt></ruby>",
      isJukujikun: false,
      isPureKana: false,
      facets: ["reading", "meaning"],
      progress: "15 / 18",
      deckName: "JP-204 · Compounds",
      coarsePos: ["Noun"],
      senses: [
        {
          pos: ["Noun"],
          glosses: "vending machine; automatic dispenser",
        },
      ],
      extraDeckSynonyms: null,
      constituentKanji: [
        { glyph: "自", meaning: "Self", reading: "ジ", isParent: false },
        { glyph: "動", meaning: "Move", reading: "ドウ", isParent: false },
        { glyph: "販", meaning: "Marketing", reading: "ハン", isParent: false },
        { glyph: "売", meaning: "Sell", reading: "バイ", isParent: false },
        { glyph: "機", meaning: "Machine", reading: "キ", isParent: true },
      ],
      mnemonic:
        "A self-moving (自動) selling (販売) machine (機)—stack all five standard on'yomi straight through: じ・どう・はん・ばい・き.",
      mnemonicSource: "Deck · JP-204 (EN)",
      localeFallback: false,
      deckNote:
        "Every constituent kanji uses its primary on'yomi. Often abbreviated in everyday speech as 自販機 (じはんき).",
      reading: {
        answer: "じどうはんばいき",
        prefillGuard: "jidou",
        guardText: "Finish converting romaji to Hiragana (じどうはんばいき)",
        verdictCorrectDetail: "じどうはんばいき",
        verdictWrongDetail: "You entered: じどうはんまいき",
        hardEntered: ["じどうはんばいき"],
        diffItems: [
          { text: "じどうはんばいき", status: "hit" },
        ],
      },
      meaning: {
        answer: "vending machine",
        prefillGuard: "vending machine",
        guardText: "Already entered: “vending machine”",
        verdictCorrectDetail: "vending machine",
        verdictWrongDetail: "You entered: ticket machine",
        addSynonymText: "Add “ticket machine” as deck synonym",
        addSynonymHardText: "Add “dispenser” as deck synonym",
        hardEntered: ["vending machine", "dispenser"],
        diffItems: [
          { text: "vending machine", status: "hit" },
          { text: "dispenser", status: "wrong" },
          { text: "automatic dispenser", status: "missing" },
        ],
      },
    },
    arigatou: {
      id: "arigatou",
      shortLabel: "ありがとう",
      displayForm: "ありがとう",
      lenClass: "long",
      readingText: "ありがとう",
      rubyHtml: null,
      isJukujikun: false,
      isPureKana: true,
      facets: ["meaning"],
      progress: "18 / 18",
      deckName: "JP-101 · Week 3",
      coarsePos: ["Expression"],
      senses: [
        {
          pos: ["Expression"],
          glosses: "thank you; thanks",
        },
      ],
      extraDeckSynonyms: null,
      constituentKanji: [],
      mnemonic:
        "Originally 有り難う (“hard to exist / rare”)—expressing gratitude for something precious and not to be taken for granted.",
      mnemonicSource: "Canonical (EN)",
      localeFallback: false,
      deckNote:
        "Pure-kana entry: Momiji skips the Reading card automatically because the displayed headword already reveals the reading.",
      meaning: {
        answer: "thank you",
        prefillGuard: "thank you",
        guardText: "Already entered: “thank you”",
        verdictCorrectDetail: "thank you",
        verdictWrongDetail: "You entered: excuse me",
        addSynonymText: "Add “excuse me” as deck synonym",
        addSynonymHardText: "Add “cheers” as deck synonym",
        hardEntered: ["thank you", "cheers"],
        diffItems: [
          { text: "thank you", status: "hit" },
          { text: "cheers", status: "wrong" },
          { text: "thanks", status: "missing" },
        ],
      },
    },
    "kanji-mei": {
      id: "kanji-mei",
      entity: "kanji",
      shortLabel: "明 (Kanji)",
      displayForm: "明",
      lenClass: "short",
      readingText: "メイ・ミョウ",
      rubyHtml: null,
      isKanjiPreview: true,
      isJukujikun: false,
      isPureKana: false,
      facets: ["reading"],
      progress: "06 / 18",
      deckName: "JP-101 · Week 3",
      coarsePos: ["8 strokes", "Grade 2"],
      kanjiReadings: ["メイ", "ミョウ"],
      kanjiMeanings: "Bright, Light",
      senses: [
        {
          pos: ["On'yomi"],
          glosses: "メイ · ミョウ",
        },
      ],
      extraDeckSynonyms: null,
      constituentKanji: [
        { entity: "radical", glyph: "日", meaning: "Sun", reading: "", isParent: false },
        { entity: "radical", glyph: "月", meaning: "Moon", reading: "", isParent: false },
      ],
      mnemonic:
        "Sun (日) and moon (月) shining together make things bright as may (メイ) morning light—and bright like a cat’s meow (ミョウ).",
      mnemonicSource: "Deck · JP-101 (EN)",
      localeFallback: false,
      deckNote:
        "Anchor reading メイ is active by default; ミョウ enabled for compounds like 明日 (みょうにち).",
      reading: {
        answer: "メイ",
        typedCorrect: "メイ・ミョウ",
        typedWrong: "ミョ",
        prefillGuard: "めい",
        guardText: "Use Katakana for On'yomi (e.g., メイ)",
        verdictCorrectDetail: "メイ · ミョウ",
        verdictWrongDetail: "You entered: ミョ",
        hardEntered: ["メイ"],
        diffItems: [
          { text: "メイ", status: "hit" },
          { text: "ミョウ", status: "missing" },
        ],
      },
      meaning: {
        answer: "bright",
        typedCorrect: "bright",
        typedWrong: "clear",
        prefillGuard: "bright",
        guardText: "Already entered: “bright”",
        verdictCorrectDetail: "bright",
        verdictWrongDetail: "You entered: clear",
        addSynonymText: "Add “clear” as deck synonym",
        addSynonymHardText: "Add “clear” as deck synonym",
        hardEntered: ["bright"],
        diffItems: [
          { text: "bright", status: "hit" },
          { text: "light", status: "missing" },
        ],
      },
    },
  };

  // =========================================================================
  // Shared Rendering Helpers
  // =========================================================================
  function getEffectiveFacet(item, requestedFacet) {
    if (item.isKanjiPreview) return "reading";
    if (item.isPureKana) return "meaning";
    return requestedFacet === "meaning" ? "meaning" : "reading";
  }

  function getEntityKind(item) {
    return item.entity || "vocab";
  }

  function getPromptCueLabel(item, facet) {
    if (item.isKanjiPreview) return "On'yomi";
    return facet === "reading" ? "Reading" : "Meaning";
  }

  function renderTopbar(item, params) {
    const modeIcon = params.mode === "flip" ? ICONS.flip : ICONS.keyboard;
    const modeLabel = params.mode === "flip" ? "Flip" : "Typed";
    const progressText = params.state === "summary" ? "18 / 18" : item.progress;
    return `
      <header class="study-topbar">
        <div class="study-topbar-start">
          <button type="button" class="study-icon-btn" data-action="home" aria-label="Return to deck (exit practice)" title="Return to deck">${ICONS.home}</button>
        </div>
        <div class="study-topbar-center">
          <span class="study-progress-count"><span class="sr-only">Practice progress: </span>${progressText}</span>
        </div>
        <div class="study-topbar-end">
          <button type="button" class="study-modality-btn" data-action="toggle-modality" aria-pressed="${params.mode === "flip"}">${modeIcon}<span>${modeLabel}</span></button>
          <button type="button" id="legend-trigger" class="study-icon-btn" popovertarget="info-popover" aria-label="Practice legend and keyboard shortcuts" title="Practice legend & shortcuts">${ICONS.info}</button>
        </div>
      </header>
    `;
  }

  function renderFront(item, facet, mode) {
    const isReading = facet === "reading";
    const facetLabel = isReading ? "Reading" : "Meaning";
    const facetData = item[facet];
    const ariaLabel = `Vocabulary ${facetLabel.toLowerCase()} card: ${item.displayForm}`;

    let bodyContent = "";
    if (mode === "flip") {
      bodyContent = `
        <div class="facet-cue-row"><span class="facet-cue-pill">${facetLabel}</span></div>
        <div class="flip-row">
          <button type="button" class="btn btn-ghost btn-dont-know" data-action="dont-know">I don't know</button>
          <button type="button" class="btn btn-primary btn-submit-wide" data-action="reveal">Reveal Answer</button>
        </div>
      `;
    } else {
      let inputHtml = "";
      if (mode === "hard") {
        const chips = (facetData.hardEntered || [])
          .map(
            (val) => `
            <span class="entered-chip">
              <span${isReading ? ' lang="ja"' : ""}>${val}</span>
              <button type="button" class="entered-chip-remove" aria-label="Remove ${val}">${ICONS.close}</button>
            </span>
          `,
          )
          .join("");
        inputHtml = `
          <div class="multi-input-box" role="group" aria-label="${facetLabel} answers">
            ${chips}
            <input type="text" class="multi-input-field" ${isReading ? 'data-script="kana" lang="ja"' : ""} placeholder="Add ${facetLabel.toLowerCase()}…" aria-label="Add ${facetLabel.toLowerCase()}" autocomplete="off" autocapitalize="none" spellcheck="false" />
            <button type="button" class="btn btn-secondary multi-add-btn" aria-label="Add answer to list">Add</button>
          </div>
        `;
      } else {
        const prefill = mode === "guard" ? facetData.prefillGuard : "";
        const placeholder = isReading ? "かな" : "Answer";
        inputHtml = `
          <input type="text" class="answer-input" ${isReading ? 'data-script="kana" lang="ja"' : ""} value="${prefill}" placeholder="${placeholder}" aria-label="${facetLabel}" autocomplete="off" autocapitalize="none" spellcheck="false" />
        `;
      }

      const guardHtml =
        mode === "guard" && facetData.guardText
          ? `<div class="input-guard" role="status" aria-live="polite">${ICONS.alert}<span>${facetData.guardText}</span></div>`
          : "";

      bodyContent = `
        <form class="answer-form" data-mock-form="true">
          <div class="facet-cue-row"><span class="facet-cue-pill">${facetLabel}</span></div>
          ${inputHtml}
          ${guardHtml}
          <div class="action-row">
            <button type="button" class="btn btn-ghost btn-dont-know" data-action="dont-know">I don't know</button>
            <button type="submit" class="btn btn-primary btn-submit-wide" data-action="submit">Submit</button>
          </div>
        </form>
      `;
    }

    return `
      <article class="vocab-front-card" aria-label="${ariaLabel}">
        <div class="vocab-front-cap">
          <span class="vocab-cap-hanko" aria-hidden="true">
            <span class="entity-hanko-flat">${HANKO_SVGS.vocab}</span>
          </span>
          <span class="vocab-headword" data-len="${item.lenClass}" lang="ja">${item.displayForm}</span>
          <h1 class="sr-only">${ariaLabel}</h1>
        </div>
        <div class="vocab-front-body">
          ${bodyContent}
        </div>
      </article>
    `;
  }

  function renderVerdictAndEscapes(item, facet, state) {
    const isReading = facet === "reading";
    const facetData = item[facet];
    const isCorrect = state === "back-correct";
    const isHardDiff = state === "back-hard-diff";
    const verdict = isCorrect ? "correct" : "wrong";
    const icon = isCorrect ? ICONS.check : ICONS.xCircle;
    const title = isCorrect
      ? "Correct"
      : isHardDiff
        ? "Incomplete"
        : "Missed";
    const detail = isCorrect
      ? facetData.verdictCorrectDetail
      : isHardDiff
        ? isReading
          ? "Check reading"
          : "1 missing · 1 unmatched"
        : facetData.verdictWrongDetail;

    const diffHtml =
      isHardDiff && facetData.diffItems
        ? `
      <ul class="diff-list" aria-label="Answer comparison">
        ${facetData.diffItems
          .map((d) => {
            const sym =
              d.status === "hit"
                ? ICONS.check
                : d.status === "wrong"
                  ? ICONS.close
                  : ICONS.minus;
            return `<li class="diff-chip" data-diff="${d.status}">${sym}<span${isReading ? ' lang="ja"' : ""}>${d.text}</span></li>`;
          })
          .join("")}
      </ul>
    `
        : "";

    const synText = isHardDiff
      ? facetData.addSynonymHardText || facetData.addSynonymText
      : facetData.addSynonymText;

    const escapes = isCorrect
      ? `<button type="button" class="btn btn-ghost">${ICONS.xCircle}<span>Mark incorrect</span></button>`
      : `
        <button type="button" class="btn btn-secondary">${ICONS.undo}<span>Mark correct / Undo</span></button>
        ${!isReading && synText ? `<button type="button" class="token-suggest-btn">${ICONS.plus}<span>${synText}</span></button>` : ""}
      `;

    return `
      <div class="verdict-block">
        <div class="verdict-row" role="status" aria-live="polite" data-verdict="${verdict}">
          <span class="verdict-main">${icon}<span>${title}</span></span>
          ${detail ? `<span class="verdict-detail"${isReading ? ' lang="ja"' : ""}>${detail}</span>` : ""}
        </div>
        ${diffHtml}
        <div class="action-row action-row-spread">
          <div class="escape-row">${escapes}</div>
          <button type="button" class="btn btn-primary" data-action="next"><span>Next</span>${ICONS.next}</button>
        </div>
      </div>
    `;
  }

  function renderRubyHeadword(item, extraClass = "") {
    const content = item.rubyHtml || item.displayForm;
    const hasRuby = Boolean(item.rubyHtml);
    return `<p class="vocab-ruby-hero ${extraClass}" data-len="${item.lenClass}" data-has-ruby="${hasRuby}" lang="ja">${content}</p>`;
  }

  function renderSenses(item, options = {}) {
    const heroPosKey = item.coarsePos.join("|");
    const extraSynHtml = item.extraDeckSynonyms
      ? `<p class="vocab-active-synonyms">Deck synonyms: ${item.extraDeckSynonyms}</p>`
      : "";
    return `
      <ol class="vocab-senses-list">
        ${item.senses
          .map((s, idx) => {
            const sameAsHero =
              Boolean(options.dedupeHeroPos) && s.pos.join("|") === heroPosKey;
            const sameAsPrev =
              idx > 0 && s.pos.join("|") === item.senses[idx - 1].pos.join("|");
            const showBadges = !sameAsHero && !sameAsPrev;
            return `
          <li class="vocab-sense-item">
            <span class="vocab-sense-index">${idx + 1}.</span>
            <div class="vocab-sense-body">
              <p class="vocab-sense-glosses">${s.glosses}</p>
              ${
                showBadges
                  ? `<div class="vocab-sense-badges">${s.pos.map((p) => `<span class="vocab-pos-chip">${p}</span>`).join("")}</div>`
                  : ""
              }
            </div>
          </li>
        `;
          })
          .join("")}
      </ol>
      ${extraSynHtml}
    `;
  }

  function renderConstituentKanji(item, options = {}) {
    if (!item.constituentKanji || item.constituentKanji.length === 0) return "";
    const omitReading = Boolean(options.omitReading);
    const listLabel = item.isKanjiPreview ? "Component radicals" : "Constituent kanji";
    return `
      <div class="kanji-chip-rail" role="list" aria-label="${listLabel}">
        ${item.constituentKanji
          .map((k) => {
            const chipEntity = k.entity || "kanji";
            const sealSvg =
              chipEntity === "radical" ? SEAL_SM_SVGS.radical : SEAL_SM_SVGS.kanji;
            const showReading = !omitReading && k.reading;
            return `
          <button type="button" class="kanji-chip" role="listitem" data-entity="${chipEntity}" aria-label="${chipEntity === "radical" ? "Radical" : "Kanji"} ${k.glyph}, ${k.meaning}${showReading ? `, ${k.reading}` : ""}${k.isParent ? ", parent kanji in deck" : ""}">
            <span class="entity-seal-sm" aria-hidden="true">${sealSvg}</span>
            <span class="kanji-chip-glyph" lang="ja">${k.glyph}</span>
            <span class="kanji-chip-meta">
              <span>${k.meaning}</span>
              ${showReading ? `<span class="kanji-chip-reading" lang="ja">${k.reading}</span>` : ""}
            </span>
            ${k.isParent ? `<span class="kanji-parent-tag">Parent</span>` : ""}
          </button>
        `;
          })
          .join("")}
      </div>
    `;
  }

  function renderNotesWell(item) {
    const fallbackBadge = item.localeFallback
      ? `<span class="notes-fallback-pill">EN fallback</span>`
      : "";
    const deckNoteHtml = item.deckNote
      ? `
      <hr class="sumi-divider" />
      <div class="deck-note-block">
        <span class="deck-note-label">Deck Note</span>
        <p class="deck-note-text">${item.deckNote}</p>
      </div>
    `
      : "";
    return `
      <div class="notes-well">
        <p>${item.mnemonic}</p>
        <div class="notes-meta-row">
          <span class="notes-source-tag">${item.mnemonicSource}</span>
          ${fallbackBadge}
        </div>
        ${deckNoteHtml}
      </div>
    `;
  }

  function renderSummaryCard(item) {
    return `
      <article class="practice-summary-card" aria-label="Practice session complete">
        <div class="practice-summary-cap">
          <span class="entity-hanko-flat">${HANKO_SVGS.vocab}</span>
          <div class="practice-summary-heading">
            <h1 class="practice-summary-title">Practice complete</h1>
            <p class="practice-summary-sub">${item.deckName}</p>
          </div>
        </div>
        <div class="practice-summary-body">
          <dl class="practice-summary-stats">
            <div class="practice-stat-item">
              <dt>Cards practiced</dt>
              <dd>18</dd>
            </div>
            <div class="practice-stat-item">
              <dt>First-try recall</dt>
              <dd>15 / 18</dd>
            </div>
          </dl>
          <div class="action-row action-row-spread">
            <button type="button" class="btn btn-secondary" data-action="home">Back to deck</button>
            <button type="button" class="btn btn-primary" data-action="practice-again">Practice again</button>
          </div>
        </div>
      </article>
    `;
  }

  function renderInfoPopover() {
    return `
      <div id="info-popover" class="info-popover" popover="auto" aria-labelledby="info-popover-title">
        <div class="info-popover-head">
          <span id="info-popover-title" class="info-popover-title">Practice Legend &amp; Keys</span>
          <button type="button" class="study-icon-btn" popovertarget="info-popover" popovertargetaction="hide" aria-label="Close legend">
            ${ICONS.close}
          </button>
        </div>
        <div class="info-popover-body">
          <ul class="legend-list">
            <li class="legend-item" data-entity="radical">
              <span class="entity-hanko-flat entity-hanko-flat-sm">${HANKO_SVGS.radical}</span>
              <div class="legend-meta">
                <span class="legend-name">Radical</span>
                <span class="legend-desc">Building-block shape</span>
              </div>
            </li>
            <li class="legend-item" data-entity="kanji">
              <span class="entity-hanko-flat entity-hanko-flat-sm">${HANKO_SVGS.kanji}</span>
              <div class="legend-meta">
                <span class="legend-name">Kanji</span>
                <span class="legend-desc">Meaning, reading, writing</span>
              </div>
            </li>
            <li class="legend-item" data-entity="vocab">
              <span class="entity-hanko-flat entity-hanko-flat-sm">${HANKO_SVGS.vocab}</span>
              <div class="legend-meta">
                <span class="legend-name">Vocabulary</span>
                <span class="legend-desc">Word reading &amp; meaning</span>
              </div>
            </li>
          </ul>
          <hr class="sumi-divider" />
          <dl class="shortcut-list">
            <dt><span class="kbd-pill">Enter</span></dt><dd>Submit answer / next card</dd>
            <dt><span class="kbd-pill">I</span></dt><dd>Toggle this legend</dd>
            <dt><span class="kbd-pill">Esc</span></dt><dd>Close popover / exit practice</dd>
          </dl>
          <p class="info-popover-note">Practice deck sessions are ad-hoc and never alter SRS intervals. Exit anytime and Resume practice from the deck view.</p>
        </div>
      </div>
    `;
  }

  // =========================================================================
  // Variant Back Renderers (3 Genuinely Distinct Architectures)
  // =========================================================================
  function renderVariantABack(item, facet, state) {
    const facetLabel = facet === "reading" ? "Vocab Reading" : "Vocab Meaning";
    const hasKanji = item.constituentKanji.length > 0;
    const kanjiSection = hasKanji
      ? `
        <section class="ref-section" aria-labelledby="va-kanji-h">
          <h2 id="va-kanji-h" class="ref-label">Constituent Kanji</h2>
          ${renderConstituentKanji(item)}
        </section>
      `
      : "";

    return `
      <article class="va-card-back" aria-label="Vocabulary ${facet} answer for ${item.displayForm}">
        <div class="va-back-head">
          <div class="va-back-head-top">
            <div class="va-mini-specimen">
              <span class="va-mini-word" data-len="${item.lenClass}" lang="ja">${item.displayForm}</span>
            </div>
            <div class="va-back-head-meta">
              <div class="va-head-title-row">
                <span class="entity-hanko-flat entity-hanko-flat-sm" aria-hidden="true">${HANKO_SVGS.vocab}</span>
                <h1 class="va-facet-heading">${facetLabel}</h1>
              </div>
              <div class="vocab-sense-badges">
                ${item.coarsePos.map((p) => `<span class="vocab-pos-chip">${p}</span>`).join("")}
                ${item.isJukujikun ? `<span class="vocab-pos-chip">Jukujikun</span>` : ""}
                ${item.isPureKana ? `<span class="vocab-pos-chip">Pure kana</span>` : ""}
              </div>
            </div>
          </div>
          ${renderVerdictAndEscapes(item, facet, state)}
        </div>

        <div class="va-back-desk">
          <div class="va-pane-primary">
            <section class="ref-section" aria-labelledby="va-reading-h">
              <h2 id="va-reading-h" class="ref-label">${item.isPureKana ? "Word" : "Reading"}</h2>
              ${renderRubyHeadword(item)}
              ${
                item.alternateReadings && item.alternateReadings.length > 0
                  ? `<p class="vocab-reading-subline" lang="ja">Also: ${item.alternateReadings.join(" · ")}</p>`
                  : ""
              }
            </section>
            <section class="ref-section" aria-labelledby="va-senses-h">
              <h2 id="va-senses-h" class="ref-label">Active Senses</h2>
              ${renderSenses(item, { dedupeHeroPos: true })}
            </section>
          </div>

          <div class="va-pane-secondary">
            ${kanjiSection}
            <section class="ref-section" aria-labelledby="va-notes-h">
              <h2 id="va-notes-h" class="ref-label">Mnemonic &amp; Notes</h2>
              ${renderNotesWell(item)}
            </section>
          </div>
        </div>
      </article>
    `;
  }

  function renderVariantBBack(item, facet, state) {
    const facetLabel = facet === "reading" ? "Vocab Reading" : "Vocab Meaning";
    const hasKanji = item.constituentKanji.length > 0;
    const kanjiSection = hasKanji
      ? `
        <section class="ref-section" aria-labelledby="vb-kanji-h">
          <h2 id="vb-kanji-h" class="ref-label">Constituent Kanji</h2>
          ${renderConstituentKanji(item)}
        </section>
      `
      : "";

    return `
      <article class="vb-card-back" aria-label="Vocabulary ${facet} answer for ${item.displayForm}">
        <div class="vb-verdict-band">
          ${renderVerdictAndEscapes(item, facet, state)}
        </div>

        <div class="vb-ruby-cap">
          <span class="vocab-cap-hanko" aria-hidden="true">
            <span class="entity-hanko-flat">${HANKO_SVGS.vocab}</span>
          </span>
          <h1 class="sr-only">${facetLabel}: ${item.displayForm} (${item.readingText})</h1>
          ${renderRubyHeadword(item, "vb-cap-ruby")}
          <div class="vb-cap-meta">
            ${item.isPureKana ? `<span class="vb-cap-chip">Pure kana</span>` : ""}
            ${item.isJukujikun ? `<span class="vb-cap-chip">Jukujikun</span>` : ""}
            ${item.coarsePos.map((p) => `<span class="vb-cap-chip">${p}</span>`).join("")}
          </div>
          ${
            item.alternateReadings && item.alternateReadings.length > 0
              ? `<p class="vb-cap-reading" lang="ja">Also: ${item.alternateReadings.join(" · ")}</p>`
              : ""
          }
        </div>

        <div class="vb-back-desk">
          <div class="vb-col-senses">
            <section class="ref-section" aria-labelledby="vb-senses-h">
              <h2 id="vb-senses-h" class="ref-label">Active Senses</h2>
              ${renderSenses(item, { dedupeHeroPos: true })}
            </section>
          </div>

          <div class="vb-col-context">
            ${kanjiSection}
            <section class="ref-section" aria-labelledby="vb-notes-h">
              <h2 id="vb-notes-h" class="ref-label">Mnemonic &amp; Notes</h2>
              ${renderNotesWell(item)}
            </section>
          </div>
        </div>
      </article>
    `;
  }

  function renderVariantCBack(item, facet, state) {
    const facetLabel = facet === "reading" ? "Vocab Reading" : "Vocab Meaning";
    const hasKanji = item.constituentKanji.length > 0;

    return `
      <article class="vc-card-back" aria-label="Vocabulary ${facet} answer for ${item.displayForm}">
        <div class="vc-verdict-band">
          ${renderVerdictAndEscapes(item, facet, state)}
        </div>

        <div class="vc-sheet-body">
          <header class="vc-hero-row">
            <span class="entity-hanko-flat" aria-hidden="true">${HANKO_SVGS.vocab}</span>
            <div class="vc-hero-content">
              <h1 class="sr-only">${facetLabel}: ${item.displayForm} (${item.readingText})</h1>
              ${renderRubyHeadword(item, "vc-hero-ruby")}
              <div class="vc-hero-meta">
                ${item.isPureKana ? `<span class="vocab-pos-chip">Pure kana</span>` : ""}
                ${item.isJukujikun ? `<span class="vocab-pos-chip">Jukujikun</span>` : ""}
                ${item.coarsePos.map((p) => `<span class="vocab-pos-chip">${p}</span>`).join("")}
              </div>
              ${
                item.alternateReadings && item.alternateReadings.length > 0
                  ? `<p class="vc-reading-inline" lang="ja">Also: ${item.alternateReadings.join(" · ")}</p>`
                  : ""
              }
            </div>
          </header>

          <hr class="sumi-divider" />

          <section class="ref-section" aria-labelledby="vc-senses-h">
            <h2 id="vc-senses-h" class="ref-label">Active Senses</h2>
            ${renderSenses(item, { dedupeHeroPos: true })}
          </section>

          ${
            hasKanji
              ? `
            <section class="ref-section" aria-labelledby="vc-kanji-h">
              <h2 id="vc-kanji-h" class="ref-label">Constituent Kanji</h2>
              ${renderConstituentKanji(item)}
            </section>
          `
              : ""
          }

          <section class="ref-section" aria-labelledby="vc-notes-h">
            <h2 id="vc-notes-h" class="ref-label">Mnemonic &amp; Notes</h2>
            ${renderNotesWell(item)}
          </section>
        </div>
      </article>
    `;
  }

  // =========================================================================
  // Variant D — Stationary Cap + In-Place Verdict Bar (Vocab & Kanji Unified)
  // =========================================================================
  function renderVariantDFront(item, facet, mode) {
    const entity = getEntityKind(item);
    const isReading = facet === "reading";
    const cueLabel = getPromptCueLabel(item, facet);
    const facetData = item[facet];
    const hankoSvg = entity === "kanji" ? HANKO_SVGS.kanji : HANKO_SVGS.vocab;
    const ariaLabel = item.isKanjiPreview
      ? `Kanji On'yomi card: ${item.displayForm}`
      : `Vocabulary ${cueLabel.toLowerCase()} card: ${item.displayForm}`;

    let bodyContent = "";
    if (mode === "flip") {
      bodyContent = `
        <div class="flip-row">
          <button type="button" class="btn btn-ghost btn-dont-know" data-action="dont-know">I don't know</button>
          <button type="button" class="btn btn-primary btn-submit-wide" data-action="reveal">Reveal Answer</button>
        </div>
      `;
    } else {
      let inputHtml = "";
      if (mode === "hard") {
        const chips = (facetData.hardEntered || [])
          .map(
            (val) => `
            <span class="entered-chip">
              <span${isReading ? ' lang="ja"' : ""}>${val}</span>
              <button type="button" class="entered-chip-remove" aria-label="Remove ${val}">${ICONS.close}</button>
            </span>
          `,
          )
          .join("");
        inputHtml = `
          <div class="multi-input-box" role="group" aria-label="${cueLabel} answers">
            ${chips}
            <input type="text" class="multi-input-field" ${isReading ? 'data-script="kana" lang="ja"' : ""} placeholder="Add ${cueLabel.toLowerCase()}…" aria-label="Add ${cueLabel.toLowerCase()}" autocomplete="off" autocapitalize="none" spellcheck="false" />
            <button type="button" class="btn btn-secondary multi-add-btn" aria-label="Add answer to list">Add</button>
          </div>
        `;
      } else {
        const prefill = mode === "guard" ? facetData.prefillGuard : "";
        const placeholder = item.isKanjiPreview
          ? "カタカナ"
          : isReading
            ? "かな"
            : "Answer";
        inputHtml = `
          <input type="text" class="answer-input" ${isReading ? 'data-script="kana" lang="ja"' : ""} value="${prefill}" placeholder="${placeholder}" aria-label="${cueLabel}" autocomplete="off" autocapitalize="none" spellcheck="false" />
        `;
      }

      const guardHtml =
        mode === "guard" && facetData.guardText
          ? `<div class="input-guard" role="status" aria-live="polite">${ICONS.alert}<span>${facetData.guardText}</span></div>`
          : "";

      bodyContent = `
        <form class="answer-form" data-mock-form="true">
          ${inputHtml}
          ${guardHtml}
          <div class="action-row">
            <button type="button" class="btn btn-ghost btn-dont-know" data-action="dont-know">I don't know</button>
            <button type="submit" class="btn btn-primary btn-submit-wide" data-action="submit">Submit</button>
          </div>
        </form>
      `;
    }

    const heroMarkup = item.isKanjiPreview
      ? `<span class="vd-kanji-glyph" lang="ja">${item.displayForm}</span>`
      : `<span class="vocab-headword" data-len="${item.lenClass}" lang="ja">${item.displayForm}</span>`;

    return `
      <article class="vd-card" aria-label="${ariaLabel}">
        <div class="vd-cap">
          <span class="vd-cap-hanko" aria-hidden="true">
            <span class="entity-hanko-flat">${hankoSvg}</span>
          </span>
          <span class="vd-cap-cue">${cueLabel}</span>
          ${heroMarkup}
          <h1 class="sr-only">${ariaLabel}</h1>
        </div>
        <div class="vd-front-body">
          ${bodyContent}
        </div>
      </article>
    `;
  }

  function renderVariantDBack(item, facet, state) {
    const entity = getEntityKind(item);
    const isReading = facet === "reading";
    const cueLabel = getPromptCueLabel(item, facet);
    const facetData = item[facet];
    const hankoSvg = entity === "kanji" ? HANKO_SVGS.kanji : HANKO_SVGS.vocab;
    const isFlip = state === "back-flip";
    const isCorrect = state === "back-correct";
    const isHardDiff = state === "back-hard-diff";

    // Zone 1: Stationary Cap reveals <ruby> + POS in place (ZERO duplicate reading lines)
    let capBody = "";
    if (item.isKanjiPreview) {
      capBody = `
        <span class="vd-kanji-glyph" lang="ja">${item.displayForm}</span>
        <div class="vd-cap-meta">
          ${item.coarsePos.map((p) => `<span class="vd-cap-chip">${p}</span>`).join("")}
        </div>
      `;
    } else {
      const altReadingsHtml =
        item.alternateReadings && item.alternateReadings.length > 0
          ? `<p class="vd-cap-alt-readings" lang="ja">Also: ${item.alternateReadings.join(" · ")}</p>`
          : "";
      capBody = `
        ${renderRubyHeadword(item, "vd-cap-ruby")}
        <div class="vd-cap-meta">
          ${item.isPureKana ? `<span class="vd-cap-chip">Pure kana</span>` : ""}
          ${item.isJukujikun ? `<span class="vd-cap-chip">Jukujikun</span>` : ""}
          ${item.coarsePos.map((p) => `<span class="vd-cap-chip">${p}</span>`).join("")}
        </div>
        ${altReadingsHtml}
      `;
    }

    // Zone 2: In-Place Flush Verdict Bar + Quiet Escape Strip directly below cap
    let gradedSection = "";
    if (isFlip) {
      gradedSection = `
        <div class="vd-verdict-bar" data-verdict="flip" role="group" aria-label="Self-grade recall">
          <div class="vd-flip-grade-row">
            <button type="button" class="btn btn-secondary" data-action="next">${ICONS.xCircle}<span>Missed</span></button>
            <button type="button" class="btn btn-primary" data-action="next">${ICONS.check}<span>Got it</span></button>
          </div>
        </div>
      `;
    } else if (isCorrect) {
      const typedText = facetData.typedCorrect || facetData.answer;
      const isCloseMatch =
        facetData.verdictCorrectDetail &&
        facetData.verdictCorrectDetail.toLowerCase().includes("close match");
      gradedSection = `
        <div class="vd-verdict-bar" data-verdict="correct" role="status" aria-live="polite">
          <div class="vd-verdict-line">
            <div class="vd-verdict-summary">
              <span class="vd-verdict-answer"${isReading ? ' data-script="kana" lang="ja"' : ""}>${ICONS.check}<span>${typedText}</span></span>
              ${isCloseMatch ? `<span class="vd-verdict-sub">Close match</span>` : ""}
            </div>
            <button type="button" class="btn btn-primary" data-action="next"><span>Next</span>${ICONS.next}</button>
          </div>
        </div>
        <div class="vd-escape-strip">
          <button type="button" class="btn btn-ghost">${ICONS.xCircle}<span>Mark incorrect</span></button>
        </div>
      `;
    } else {
      const wrongTyped =
        facetData.typedWrong ||
        (facetData.verdictWrongDetail || "").replace(/^You entered:\s*/i, "") ||
        "Skipped";
      const mainLabel = isHardDiff
        ? isReading
          ? "Incomplete reading"
          : "Incomplete · 1 missing, 1 unmatched"
        : wrongTyped;
      const diffHtml =
        isHardDiff && facetData.diffItems
          ? `
          <ul class="diff-list" aria-label="Answer comparison">
            ${facetData.diffItems
              .map((d) => {
                const sym =
                  d.status === "hit"
                    ? ICONS.check
                    : d.status === "wrong"
                      ? ICONS.close
                      : ICONS.minus;
                return `<li class="diff-chip" data-diff="${d.status}">${sym}<span${isReading ? ' lang="ja"' : ""}>${d.text}</span></li>`;
              })
              .join("")}
          </ul>
        `
          : "";
      const synText = isHardDiff
        ? facetData.addSynonymHardText || facetData.addSynonymText
        : facetData.addSynonymText;

      gradedSection = `
        <div class="vd-verdict-bar" data-verdict="wrong" role="status" aria-live="polite">
          <div class="vd-verdict-line">
            <div class="vd-verdict-summary">
              <span class="vd-verdict-answer"${!isHardDiff && isReading ? ' data-script="kana" lang="ja"' : ""}>${ICONS.xCircle}<span>${mainLabel}</span></span>
              ${!isHardDiff && wrongTyped !== "Skipped" ? `<span class="vd-verdict-typed-label">Missed</span>` : ""}
            </div>
            <button type="button" class="btn btn-primary" data-action="next"><span>Next</span>${ICONS.next}</button>
          </div>
          ${diffHtml}
        </div>
        <div class="vd-escape-strip">
          <button type="button" class="btn btn-secondary">${ICONS.undo}<span>Mark correct / Undo</span></button>
          ${!isReading && synText ? `<button type="button" class="token-suggest-btn">${ICONS.plus}<span>${synText}</span></button>` : ""}
        </div>
      `;
    }

    // Zone 3: Clean 2-Column Reference Desk below graded bar
    const hasChips = item.constituentKanji.length > 0;
    const primaryCol = item.isKanjiPreview
      ? `
        <section class="ref-section" aria-labelledby="vd-readings-h">
          <h2 id="vd-readings-h" class="ref-label">Active On'yomi</h2>
          <ul class="vd-kanji-readings-list">
            ${item.kanjiReadings.map((r) => `<li class="vd-kanji-reading-item" lang="ja">${r}</li>`).join("")}
          </ul>
        </section>
        <section class="ref-section" aria-labelledby="vd-meanings-h">
          <h2 id="vd-meanings-h" class="ref-label">Active Meanings</h2>
          <p class="vd-kanji-meaning-text">${item.kanjiMeanings}</p>
        </section>
      `
      : `
        <section class="ref-section" aria-labelledby="vd-senses-h">
          <h2 id="vd-senses-h" class="ref-label">Active Senses</h2>
          ${renderSenses(item, { dedupeHeroPos: true })}
        </section>
      `;

    const chipsHeading = item.isKanjiPreview ? "Components" : "Constituent Kanji";
    const secondaryCol = `
      ${
        hasChips
          ? `
        <section class="ref-section" aria-labelledby="vd-chips-h">
          <h2 id="vd-chips-h" class="ref-label">${chipsHeading}</h2>
          ${renderConstituentKanji(item, { omitReading: true })}
        </section>
      `
          : ""
      }
      <section class="ref-section" aria-labelledby="vd-notes-h">
        <h2 id="vd-notes-h" class="ref-label">Mnemonic &amp; Notes</h2>
        ${renderNotesWell(item)}
      </section>
    `;

    return `
      <article class="vd-card vd-card-back" aria-label="${cueLabel} answer for ${item.displayForm}">
        <div class="vd-cap vd-cap-back">
          <span class="vd-cap-hanko" aria-hidden="true">
            <span class="entity-hanko-flat">${hankoSvg}</span>
          </span>
          <span class="vd-cap-cue">${cueLabel}</span>
          <h1 class="sr-only">${cueLabel}: ${item.displayForm}</h1>
          ${capBody}
        </div>
        ${gradedSection}
        <div class="vd-desk">
          <div class="vd-col-primary">${primaryCol}</div>
          <div class="vd-col-secondary">${secondaryCol}</div>
        </div>
      </article>
    `;
  }

  // =========================================================================
  // Standalone Mock Toolbar & URL State
  // =========================================================================
  function applyTheme(theme) {
    const meta = document.querySelector('meta[name="color-scheme"]');
    if (meta) {
      meta.setAttribute("content", theme === "dark" ? "dark" : "light");
    }
    document.documentElement.dataset.theme = theme;
  }

  function readParams() {
    const sp = new URLSearchParams(window.location.search);
    const card = VOCAB_ITEMS[sp.get("card")] ? sp.get("card") : "umareru";
    const facet = sp.get("facet") === "meaning" ? "meaning" : "reading";
    const state = [
      "front",
      "back-correct",
      "back-wrong",
      "back-hard-diff",
      "back-flip",
      "summary",
    ].includes(sp.get("state"))
      ? sp.get("state")
      : "back-correct";
    const mode = ["default", "hard", "flip", "guard"].includes(sp.get("mode"))
      ? sp.get("mode")
      : "default";
    return {
      card,
      facet,
      state,
      mode,
      theme: sp.get("theme") === "dark" ? "dark" : "light",
      popover: sp.get("popover") === "open" ? "open" : "closed",
      chrome: sp.get("chrome") === "0" ? "0" : "1",
    };
  }

  function writeParams(params) {
    const sp = new URLSearchParams();
    for (const [k, v] of Object.entries(params)) {
      if (v !== undefined && v !== null) sp.set(k, String(v));
    }
    window.history.replaceState({}, "", `${window.location.pathname}?${sp}`);
  }

  function renderToolbar(variantName, params, item) {
    const mkBtn = (key, val, label, active, disabled = false) =>
      `<button type="button" class="mock-pill" data-param="${key}" data-val="${val}" aria-pressed="${active}"${disabled ? ' disabled title="Pure-kana words skip Reading cards"' : ""}>${label}</button>`;
    const q = new URLSearchParams(params);
    const varLink = (file, label, current) =>
      `<a class="mock-pill" href="${file}?${q}" ${current ? 'aria-current="page"' : ""}>${label}</a>`;
    const wbLink = (variantVal, vp, label) => {
      const nq = new URLSearchParams({
        variant: variantVal,
        vp,
        card: params.card,
        facet: params.facet,
        state: params.state,
        mode: params.mode,
        theme: params.theme,
        popover: params.popover,
      });
      return `<a class="mock-pill" href="index.html?${nq}">${label}</a>`;
    };
    const effectiveFacet = getEffectiveFacet(item, params.facet);
    return `
      <nav class="mock-toolbar" aria-label="Vocab mock preview controls">
        <div class="mock-toolbar-group">
          <span class="mock-toolbar-label">View</span>
          ${wbLink(variantName, "desktop", "Gallery")}
          ${wbLink(variantName, "phone", "Phone")}
          ${wbLink(variantName, "phone-kb", "Phone+KB")}
          ${wbLink("compare", "phone", "Compare")}
        </div>
        <div class="mock-toolbar-group">
          <span class="mock-toolbar-label">Var</span>
          ${varLink("variant-a.html", "A · 2-Pane", variantName === "A")}
          ${varLink("variant-b.html", "B · Ruby Cap", variantName === "B")}
          ${varLink("variant-c.html", "C · Editorial", variantName === "C")}
          ${varLink("variant-d.html", "D · Stationary", variantName === "D")}
        </div>
        <div class="mock-toolbar-group">
          <span class="mock-toolbar-label">Word</span>
          ${Object.values(VOCAB_ITEMS)
            .map((v) => mkBtn("card", v.id, v.shortLabel, params.card === v.id))
            .join("")}
        </div>
        <div class="mock-toolbar-group">
          <span class="mock-toolbar-label">Facet</span>
          ${mkBtn("facet", "reading", item.isKanjiPreview ? "On'yomi" : "Reading", effectiveFacet === "reading", item.isPureKana)}
          ${mkBtn("facet", "meaning", "Meaning", effectiveFacet === "meaning", item.isKanjiPreview)}
        </div>
        <div class="mock-toolbar-group">
          <span class="mock-toolbar-label">State</span>
          ${mkBtn("state", "front", "Front", params.state === "front")}
          ${mkBtn("state", "back-correct", "Right", params.state === "back-correct")}
          ${mkBtn("state", "back-wrong", "Wrong", params.state === "back-wrong")}
          ${mkBtn("state", "back-hard-diff", "Hard Diff", params.state === "back-hard-diff")}
          ${mkBtn("state", "back-flip", "Flip Back", params.state === "back-flip")}
          ${mkBtn("state", "summary", "Done", params.state === "summary")}
        </div>
        <div class="mock-toolbar-group">
          <span class="mock-toolbar-label">Mode</span>
          ${mkBtn("mode", "default", "Default", params.mode === "default")}
          ${mkBtn("mode", "hard", "Hard", params.mode === "hard")}
          ${mkBtn("mode", "flip", "Flip", params.mode === "flip")}
          ${mkBtn("mode", "guard", "Guard", params.mode === "guard")}
        </div>
        <div class="mock-toolbar-group">
          <span class="mock-toolbar-label">Theme</span>
          ${mkBtn("theme", "light", "Light", params.theme === "light")}
          ${mkBtn("theme", "dark", "Dark", params.theme === "dark")}
        </div>
      </nav>
    `;
  }

  function mountVariant(variantName) {
    let params = readParams();

    const update = (next) => {
      params = { ...params, ...next };
      const item = VOCAB_ITEMS[params.card] || VOCAB_ITEMS.umareru;
      const facet = getEffectiveFacet(item, params.facet);
      writeParams(params);
      document.documentElement.dataset.chrome = params.chrome;
      applyTheme(params.theme);

      let mainCard = "";
      if (params.state === "front") {
        mainCard =
          variantName === "D"
            ? renderVariantDFront(item, facet, params.mode)
            : renderFront(item, facet, params.mode);
      } else if (params.state === "summary") {
        mainCard = renderSummaryCard(item);
      } else if (variantName === "D") {
        mainCard = renderVariantDBack(item, facet, params.state);
      } else if (variantName === "A") {
        mainCard = renderVariantABack(item, facet, params.state);
      } else if (variantName === "B") {
        mainCard = renderVariantBBack(item, facet, params.state);
      } else {
        mainCard = renderVariantCBack(item, facet, params.state);
      }

      const entity = getEntityKind(item);
      const root = document.getElementById("app");
      root.innerHTML =
        renderToolbar(variantName, params, item) +
        `
        <div class="study-shell" data-entity="${entity}">
          ${renderTopbar(item, params)}
          <main class="study-main">
            ${mainCard}
          </main>
        </div>
        ` +
        renderInfoPopover();

      // Wire mock toolbar buttons
      root.querySelectorAll(".mock-pill[data-param]").forEach((btn) => {
        btn.addEventListener("click", () => {
          update({ [btn.dataset.param]: btn.dataset.val });
        });
      });

      // Prevent native form navigation
      root.querySelectorAll('[data-mock-form="true"]').forEach((form) => {
        form.addEventListener("submit", (e) => {
          e.preventDefault();
          update({
            state: params.mode === "hard" ? "back-hard-diff" : "back-correct",
          });
        });
      });

      root.querySelectorAll('[data-action="reveal"]').forEach((btn) => {
        btn.addEventListener("click", () =>
          update({ state: variantName === "D" ? "back-flip" : "back-correct" }),
        );
      });
      root.querySelectorAll('[data-action="dont-know"]').forEach((btn) => {
        btn.addEventListener("click", () => update({ state: "back-wrong" }));
      });
      root.querySelectorAll('[data-action="next"]').forEach((btn) => {
        btn.addEventListener("click", () => {
          const keys = Object.keys(VOCAB_ITEMS);
          const nextCard = keys[(keys.indexOf(params.card) + 1) % keys.length];
          update({ card: nextCard, state: "front" });
        });
      });
      root.querySelectorAll('[data-action="toggle-modality"]').forEach((btn) => {
        btn.addEventListener("click", () => {
          update({ mode: params.mode === "flip" ? "default" : "flip" });
        });
      });
      root.querySelectorAll('[data-action="practice-again"]').forEach((btn) => {
        btn.addEventListener("click", () => {
          update({ card: "gakusei", facet: "reading", state: "front" });
        });
      });

      if (params.popover === "open") {
        const pop = document.getElementById("info-popover");
        if (pop && typeof pop.showPopover === "function") {
          try {
            pop.showPopover();
          } catch (_e) {}
        }
      }
    };

    document.addEventListener("keydown", (e) => {
      if (
        e.target &&
        (e.target.tagName === "INPUT" || e.target.tagName === "TEXTAREA")
      ) {
        return;
      }
      if (e.key === "i" || e.key === "I") {
        const pop = document.getElementById("info-popover");
        if (pop && typeof pop.togglePopover === "function") {
          pop.togglePopover();
        }
      }
    });

    update({});
  }

  // =========================================================================
  // Gallery / Device Preview Workbench (index.html — zero inline script)
  // =========================================================================
  function mountWorkbench() {
    const VARIANTS = {
      A: { file: "variant-a.html", label: "A · 2-Pane Desk" },
      B: { file: "variant-b.html", label: "B · Ruby Cap Back" },
      C: { file: "variant-c.html", label: "C · Editorial Sheet" },
      D: { file: "variant-d.html", label: "D · Stationary Cap" },
    };

    const VIEWPORTS = {
      desktop: { label: "Desktop", w: 0, h: 0, kb: false },
      phone: { label: "Phone", w: 390, h: 844, kb: false },
      "phone-kb": { label: "Phone + KB", w: 390, h: 480, kb: true },
    };

    const STATES = [
      ["front", "Front"],
      ["back-correct", "Right"],
      ["back-wrong", "Wrong"],
      ["back-hard-diff", "Hard Diff"],
      ["back-flip", "Flip Back"],
      ["summary", "Done"],
    ];

    const MODES = [
      ["default", "Default"],
      ["hard", "Hard"],
      ["flip", "Flip"],
      ["guard", "Guard"],
    ];

    function readWbParams() {
      const sp = new URLSearchParams(window.location.search);
      const rawVar = (sp.get("variant") || "D").toUpperCase();
      const variant =
        rawVar === "COMPARE"
          ? "compare"
          : VARIANTS[rawVar]
            ? rawVar
            : "D";
      const rawVp = sp.get("vp") || "desktop";
      const vp = VIEWPORTS[rawVp] ? rawVp : "desktop";
      const card = VOCAB_ITEMS[sp.get("card")] ? sp.get("card") : "umareru";
      return {
        variant,
        vp,
        card,
        facet: sp.get("facet") === "meaning" ? "meaning" : "reading",
        state: STATES.some(([k]) => k === sp.get("state"))
          ? sp.get("state")
          : "back-correct",
        mode: MODES.some(([k]) => k === sp.get("mode"))
          ? sp.get("mode")
          : "default",
        theme: sp.get("theme") === "dark" ? "dark" : "light",
        popover: sp.get("popover") === "open" ? "open" : "closed",
        rawFit: sp.get("fit") === "0" ? "0" : "1",
      };
    }

    function writeWbParams(p) {
      const sp = new URLSearchParams({
        variant: p.variant,
        vp: p.vp,
        card: p.card,
        facet: p.facet,
        state: p.state,
        mode: p.mode,
        theme: p.theme,
        popover: p.popover,
        fit: p.rawFit,
      });
      window.history.replaceState({}, "", `${window.location.pathname}?${sp}`);
    }

    function keyboardHtml() {
      const r1 = ["Q", "W", "E", "R", "T", "Y", "U", "I", "O", "P"];
      const r2 = ["A", "S", "D", "F", "G", "H", "J", "K", "L"];
      const r3 = ["Z", "X", "C", "V", "B", "N", "M"];
      const key = (t, kind = "") =>
        `<span class="wb-kb-key"${kind ? ` data-kind="${kind}"` : ""}>${t}</span>`;
      return `
        <div class="wb-keyboard" aria-hidden="true">
          <div class="wb-kb-bar">
            <span>VIRTUAL KEYBOARD · 300px</span>
            <span>CLEARANCE MOCK</span>
          </div>
          <div class="wb-kb-row">${r1.map((k) => key(k)).join("")}</div>
          <div class="wb-kb-row">${r2.map((k) => key(k)).join("")}</div>
          <div class="wb-kb-row">${key("⇧", "mod")}${r3.map((k) => key(k)).join("")}${key("⌫", "mod")}</div>
          <div class="wb-kb-row">${key("123", "mod")}${key("space", "space")}${key("Enter", "enter")}</div>
        </div>
      `;
    }

    function mkPill(key, val, label, active, disabled = false) {
      return `<button type="button" class="mock-pill" data-param="${key}" data-val="${val}" aria-pressed="${active}"${disabled ? ' disabled title="Pure-kana words skip Reading cards"' : ""}>${label}</button>`;
    }

    function buildIframeUrl(variantKey, p) {
      const sp = new URLSearchParams({
        chrome: "0",
        card: p.card,
        facet: p.facet,
        state: p.state,
        mode: p.mode,
        theme: p.theme,
        popover: p.popover,
      });
      return `${VARIANTS[variantKey].file}?${sp}`;
    }

    let state = readWbParams();

    function render() {
      const root = document.getElementById("wb-root");
      const p = state;
      const item = VOCAB_ITEMS[p.card] || VOCAB_ITEMS.umareru;
      const effectiveFacet = getEffectiveFacet(item, p.facet);
      applyTheme(p.theme);
      writeWbParams(p);

      const isCompare = p.variant === "compare";
      const effectiveVpKey = isCompare && p.vp === "desktop" ? "phone" : p.vp;
      const vpMeta = VIEWPORTS[effectiveVpKey];
      const bezelW = vpMeta.w + 26;
      const bezelH = vpMeta.h + (vpMeta.kb ? 300 : 0) + 26;

      const availW = window.innerWidth - 48;
      const availH = Math.max(360, window.innerHeight - 170);
      const variantKeys = isCompare ? ["B", "C", "D"] : [p.variant];

      let scale = 1;
      if (effectiveVpKey !== "desktop" && p.rawFit === "1") {
        const perSlotW =
          variantKeys.length >= 2
            ? (availW - (variantKeys.length - 1) * 24) / variantKeys.length
            : availW;
        scale = Math.min(1, perSlotW / bezelW, availH / bezelH);
        scale = Math.max(0.35, Math.round(scale * 100) / 100);
      }

      const framesHtml = variantKeys
        .map((vk) => {
          const url = buildIframeUrl(vk, p);
          const openUrl = url.replace("chrome=0", "chrome=1");
          if (effectiveVpKey === "desktop") {
            return `
              <div class="wb-frame-group" data-full="true">
                <div class="wb-bezel" data-device="desktop">
                  <iframe class="wb-screen" src="${url}" title="${VARIANTS[vk].label} desktop preview"></iframe>
                </div>
              </div>
            `;
          }
          const scaledW = Math.round(bezelW * scale);
          const scaledH = Math.round(bezelH * scale);
          const sizeText = vpMeta.kb
            ? `${vpMeta.w}×${vpMeta.h} + 300px KB`
            : `${vpMeta.w}×${vpMeta.h}`;
          const pct = scale < 1 ? ` · ${Math.round(scale * 100)}%` : "";
          return `
            <div class="wb-frame-group">
              <div class="wb-frame-caption">
                <strong>${VARIANTS[vk].label}</strong>
                <span>${sizeText}${pct}</span>
                <a class="wb-open-link" href="${openUrl}">Open raw</a>
              </div>
              <div class="wb-zoom-box" data-zoom-w="${scaledW}" data-zoom-h="${scaledH}">
                <div class="wb-bezel" data-device="${effectiveVpKey}" data-bezel-w="${bezelW}" data-bezel-h="${bezelH}" data-scale="${scale}">
                  <iframe class="wb-screen" src="${url}" data-screen-w="${vpMeta.w}" data-screen-h="${vpMeta.h}" title="${VARIANTS[vk].label} ${vpMeta.label} preview"></iframe>
                  ${vpMeta.kb ? keyboardHtml() : ""}
                </div>
              </div>
            </div>
          `;
        })
        .join("");

      root.innerHTML = `
        <nav class="wb-toolbar" aria-label="Vocab study card workbench controls">
          <div class="mock-toolbar-group">
            <span class="mock-toolbar-label">Var</span>
            ${mkPill("variant", "A", "A · 2-Pane", p.variant === "A")}
            ${mkPill("variant", "B", "B · Ruby Cap", p.variant === "B")}
            ${mkPill("variant", "C", "C · Editorial", p.variant === "C")}
            ${mkPill("variant", "D", "D · Stationary", p.variant === "D")}
            ${mkPill("variant", "compare", "Compare B/C/D", p.variant === "compare")}
          </div>
          <div class="mock-toolbar-group">
            <span class="mock-toolbar-label">Device</span>
            ${Object.entries(VIEWPORTS)
              .map(([k, v]) => mkPill("vp", k, v.label, p.vp === k))
              .join("")}
          </div>
          <div class="mock-toolbar-group">
            <span class="mock-toolbar-label">Word</span>
            ${Object.values(VOCAB_ITEMS)
              .map((v) => mkPill("card", v.id, v.shortLabel, p.card === v.id))
              .join("")}
          </div>
          <div class="mock-toolbar-group">
            <span class="mock-toolbar-label">Facet</span>
            ${mkPill("facet", "reading", item.isKanjiPreview ? "On'yomi" : "Reading", effectiveFacet === "reading", item.isPureKana)}
            ${mkPill("facet", "meaning", "Meaning", effectiveFacet === "meaning", item.isKanjiPreview)}
          </div>
          <div class="mock-toolbar-group">
            <span class="mock-toolbar-label">State</span>
            ${STATES.map(([k, l]) => mkPill("state", k, l, p.state === k)).join("")}
          </div>
          <div class="mock-toolbar-group">
            <span class="mock-toolbar-label">Mode</span>
            ${MODES.map(([k, l]) => mkPill("mode", k, l, p.mode === k)).join("")}
          </div>
          <div class="mock-toolbar-group">
            <span class="mock-toolbar-label">Theme</span>
            ${mkPill("theme", "light", "Light", p.theme === "light")}
            ${mkPill("theme", "dark", "Dark", p.theme === "dark")}
          </div>
          <div class="mock-toolbar-group">
            <span class="mock-toolbar-label">More</span>
            ${mkPill("popover", p.popover === "open" ? "closed" : "open", "(i) Legend", p.popover === "open")}
            ${mkPill("rawFit", p.rawFit === "1" ? "0" : "1", p.rawFit === "1" ? "Fit: On" : "Fit: 100%", p.rawFit === "1")}
          </div>
        </nav>
        <main class="wb-stage" data-vp="${effectiveVpKey}">
          ${framesHtml}
        </main>
      `;

      // Apply computed pixel frame dimensions via CSSOM (zero inline style attributes)
      root.querySelectorAll(".wb-zoom-box[data-zoom-w]").forEach((el) => {
        el.style.inlineSize = `${el.dataset.zoomW}px`;
        el.style.blockSize = `${el.dataset.zoomH}px`;
      });
      root.querySelectorAll(".wb-bezel[data-bezel-w]").forEach((el) => {
        el.style.inlineSize = `${el.dataset.bezelW}px`;
        el.style.blockSize = `${el.dataset.bezelH}px`;
        el.style.transform = `scale(${el.dataset.scale})`;
      });
      root.querySelectorAll(".wb-screen[data-screen-w]").forEach((el) => {
        el.style.inlineSize = `${el.dataset.screenW}px`;
        el.style.blockSize = `${el.dataset.screenH}px`;
      });

      root.querySelectorAll(".mock-pill[data-param]").forEach((btn) => {
        btn.addEventListener("click", () => {
          state = { ...state, [btn.dataset.param]: btn.dataset.val };
          render();
        });
      });
    }

    render();
    let resizeTimer = null;
    window.addEventListener("resize", () => {
      clearTimeout(resizeTimer);
      resizeTimer = setTimeout(() => {
        if (state.rawFit === "1" && state.vp !== "desktop") render();
      }, 120);
    });
  }

  // =========================================================================
  // Automated DOM Audit Helper (for Chromium verification)
  // =========================================================================
  window.__MOMIJI_AUDIT__ = () => {
    const docEl = document.documentElement;
    const vw = window.innerWidth;
    const vh = window.innerHeight;
    const horizontalOverflow = docEl.scrollWidth > vw + 1;
    const smallHitboxes = [];
    const clippedControls = [];
    const interactive = document.querySelectorAll(
      'a, button, input, select, textarea, summary, [role="button"]',
    );
    interactive.forEach((el) => {
      const style = window.getComputedStyle(el);
      if (style.display === "none" || style.visibility === "hidden") return;
      if (el.closest(".mock-toolbar") && docEl.dataset.chrome === "0") return;
      const rect = el.getBoundingClientRect();
      if (rect.width === 0 || rect.height === 0) return;
      const label =
        el.getAttribute("aria-label") ||
        el.textContent.trim().slice(0, 32) ||
        el.tagName;
      if (rect.width < 43.5 || rect.height < 43.5) {
        smallHitboxes.push({
          tag: el.tagName,
          label,
          w: Math.round(rect.width * 10) / 10,
          h: Math.round(rect.height * 10) / 10,
        });
      }
      if (rect.right > vw + 1 || rect.left < -1) {
        clippedControls.push({
          tag: el.tagName,
          label,
          left: Math.round(rect.left),
          right: Math.round(rect.right),
          vw,
        });
      }
    });
    const brokenFonts = [];
    if (document.fonts) {
      document.fonts.forEach((f) => {
        if (f.status === "error") brokenFonts.push(f.family);
      });
    }
    const headword = document.querySelector(".vocab-headword, .vocab-ruby-hero");
    const headwordRect = headword ? headword.getBoundingClientRect() : null;
    const cardEl = document.querySelector(
      ".vocab-front-card, .va-card-back, .vb-card-back, .vc-card-back, .vd-card, .practice-summary-card",
    );
    const cardRect = cardEl ? cardEl.getBoundingClientRect() : null;
    return {
      vw,
      vh,
      scrollWidth: docEl.scrollWidth,
      scrollHeight: docEl.scrollHeight,
      horizontalOverflow,
      smallHitboxes,
      clippedControls,
      brokenFonts,
      headwordHeight: headwordRect ? Math.round(headwordRect.height) : null,
      cardFitsViewportHeight: cardRect ? cardRect.bottom <= vh + 2 : null,
    };
  };

  // Auto-boot based on root element (zero inline scripts needed)
  document.addEventListener("DOMContentLoaded", () => {
    const app = document.getElementById("app");
    if (app && app.dataset.variant) {
      mountVariant(app.dataset.variant);
      return;
    }
    if (document.getElementById("wb-root")) {
      mountWorkbench();
    }
  });
})();
