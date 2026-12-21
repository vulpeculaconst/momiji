/* Interactive state & realistic university Kanji/Vocab dataset
 * shared across Variants A, B, and C (02-kanji-vocab-authoring).
 * Zero external dependencies, zero CDN calls.
 */
(() => {
  const ICONS = {
    chevronDown: `<svg class="mock-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m6 9 6 6 6-6"/></svg>`,
    plus: `<svg class="mock-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 12h14"/><path d="M12 5v14"/></svg>`,
    search: `<svg class="mock-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/></svg>`,
    check: `<svg class="mock-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M20 6 9 17l-5-5"/></svg>`,
    x: `<svg class="mock-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M18 6 6 18"/><path d="m6 6 12 12"/></svg>`,
    trash: `<svg class="mock-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M3 6h18"/><path d="M19 6v14c0 1-1 2-2 2H7c-1 0-2-1-2-2V6"/><path d="M8 6V4c0-1 1-2 2-2h4c1 0 2 1 2 2v2"/></svg>`,
    alert: `<svg class="mock-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="10"/><line x1="12" x2="12" y1="8" y2="12"/><line x1="12" x2="12.01" y1="16" y2="16"/></svg>`,
    more: `<svg class="mock-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="1"/><circle cx="19" cy="12" r="1"/><circle cx="5" cy="12" r="1"/></svg>`,
    pencil: `<svg class="mock-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M17 3a2.85 2.83 0 1 1 4 4L7.5 20.5 2 22l1.5-5.5Z"/><path d="m15 5 4 4"/></svg>`,
    grip: `<svg class="mock-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="9" cy="5" r="1"/><circle cx="9" cy="12" r="1"/><circle cx="9" cy="19" r="1"/><circle cx="15" cy="5" r="1"/><circle cx="15" cy="12" r="1"/><circle cx="15" cy="19" r="1"/></svg>`,
    sun: `<svg class="mock-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M6.34 17.66l-1.41 1.41M19.07 4.93l-1.41 1.41"/></svg>`,
    moon: `<svg class="mock-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9Z"/></svg>`,
    link: `<svg class="mock-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/></svg>`,
    detach: `<svg class="mock-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m18.84 12.25 1.72-1.71a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="m5.17 11.75-1.71 1.71a5 5 0 0 0 7.07 7.07l1.71-1.71"/><line x1="2" x2="22" y1="2" y2="22"/></svg>`,
    kanjiSealSm: `<svg viewBox="0 0 24 24" width="16" height="16" fill="none" aria-hidden="true"><path d="M12 1.75C18.65 1.75 22.25 5.35 22.25 12C22.25 18.65 18.65 22.25 12 22.25C5.35 22.25 1.75 18.65 1.75 12C1.75 5.35 5.35 1.75 12 1.75Z" fill="var(--entity-kanji-seal)"/><g transform="translate(12 12) scale(0.76) translate(-12 -12)"><path d="M11.6 3.7C12 4.6 12.2 5.4 12.3 6.2" stroke="var(--entity-kanji-on-seal)" stroke-width="2.18" stroke-linecap="round"/><path d="M4.2 8.5C9 8.2 15 7.9 19.8 8.1" stroke="var(--entity-kanji-on-seal)" stroke-width="2.18" stroke-linecap="round"/><path d="M15.6 8.3C14.5 13.4 10.6 17.5 4.6 19.9" stroke="var(--entity-kanji-on-seal)" stroke-width="2.18" stroke-linecap="round"/><path d="M8.2 9.6C9.6 13.8 13.2 17.4 19.4 19.9" stroke="var(--entity-kanji-on-seal)" stroke-width="2.18" stroke-linecap="round"/></g></svg>`,
    vocabSealSm: `<svg viewBox="0 0 24 24" width="16" height="16" fill="none" aria-hidden="true"><path d="M12 1.75C18.65 1.75 22.25 5.35 22.25 12C22.25 18.65 18.65 22.25 12 22.25C5.35 22.25 1.75 18.65 1.75 12C1.75 5.35 5.35 1.75 12 1.75Z" fill="var(--entity-vocab-seal)"/><g transform="translate(12 12) scale(0.76) translate(-12 -12)"><g transform="rotate(11 12 12)"><rect x="6.1" y="4.2" width="11.8" height="15.4" rx="2.3" stroke="var(--entity-vocab-on-seal)" stroke-width="2.02"/><circle cx="12" cy="7.4" r="1.35" fill="var(--entity-vocab-on-seal)"/><path d="M12 10.6V15.3" stroke="var(--entity-vocab-on-seal)" stroke-width="2.24" stroke-linecap="round"/></g></g></svg>`,
    kanjiHanko: `<svg viewBox="0 0 24 24" width="28" height="28" fill="none" aria-hidden="true"><path d="M12 1.75C18.65 1.75 22.25 5.35 22.25 12C22.25 18.65 18.65 22.25 12 22.25C5.35 22.25 1.75 18.65 1.75 12C1.75 5.35 5.35 1.75 12 1.75Z" fill="var(--entity-kanji-seal)"/><path d="M12 3.85C17.3 3.85 20.15 6.7 20.15 12C20.15 17.3 17.3 20.15 12 20.15C6.7 20.15 3.85 17.3 3.85 12C3.85 6.7 6.7 3.85 12 3.85Z" stroke="var(--entity-kanji-on-seal)" stroke-width="0.95" stroke-linecap="round" pathLength="16" stroke-dasharray="0.22 0.78" stroke-dashoffset="0.11"/><g transform="translate(12 12) scale(0.62) translate(-12 -12)"><path d="M11.6 3.7C12 4.6 12.2 5.4 12.3 6.2" stroke="var(--entity-kanji-on-seal)" stroke-width="2.42" stroke-linecap="round"/><path d="M4.2 8.5C9 8.2 15 7.9 19.8 8.1" stroke="var(--entity-kanji-on-seal)" stroke-width="2.42" stroke-linecap="round"/><path d="M15.6 8.3C14.5 13.4 10.6 17.5 4.6 19.9" stroke="var(--entity-kanji-on-seal)" stroke-width="2.42" stroke-linecap="round"/><path d="M8.2 9.6C9.6 13.8 13.2 17.4 19.4 19.9" stroke="var(--entity-kanji-on-seal)" stroke-width="2.42" stroke-linecap="round"/></g></svg>`,
    vocabHanko: `<svg viewBox="0 0 24 24" width="28" height="28" fill="none" aria-hidden="true"><path d="M12 1.75C18.65 1.75 22.25 5.35 22.25 12C22.25 18.65 18.65 22.25 12 22.25C5.35 22.25 1.75 18.65 1.75 12C1.75 5.35 5.35 1.75 12 1.75Z" fill="var(--entity-vocab-seal)"/><path d="M12 3.85C17.3 3.85 20.15 6.7 20.15 12C20.15 17.3 17.3 20.15 12 20.15C6.7 20.15 3.85 17.3 3.85 12C3.85 6.7 6.7 3.85 12 3.85Z" stroke="var(--entity-vocab-on-seal)" stroke-width="0.95" stroke-linecap="round" pathLength="16" stroke-dasharray="0.22 0.78" stroke-dashoffset="0.11"/><g transform="translate(12 12) scale(0.62) translate(-12 -12)"><g transform="rotate(11 12 12)"><rect x="6.1" y="4.2" width="11.8" height="15.4" rx="2.3" stroke="var(--entity-vocab-on-seal)" stroke-width="2.23"/><circle cx="12" cy="7.4" r="1.35" fill="var(--entity-vocab-on-seal)"/><path d="M12 10.6V15.3" stroke="var(--entity-vocab-on-seal)" stroke-width="2.48" stroke-linecap="round"/></g></g></svg>`,
    radicalSealSm: `<svg viewBox="0 0 24 24" width="16" height="16" fill="none" aria-hidden="true"><path d="M12 1.75C18.65 1.75 22.25 5.35 22.25 12C22.25 18.65 18.65 22.25 12 22.25C5.35 22.25 1.75 18.65 1.75 12C1.75 5.35 5.35 1.75 12 1.75Z" fill="var(--entity-radical-seal)"/><g transform="translate(12 12) scale(0.76) translate(-12 -12)"><path d="M12 19.8V9.2" stroke="var(--entity-radical-on-seal)" stroke-width="2.07" stroke-linecap="round"/><path d="M11.8 12.2C11.2 8.4 8.4 6.2 4.5 6.8C5.1 10.5 8.1 12.6 11.8 12.2Z" fill="var(--entity-radical-on-seal)"/><path d="M12.2 9.8C12.8 6 15.6 3.8 19.5 4.4C18.9 8.1 15.9 10.2 12.2 9.8Z" fill="var(--entity-radical-on-seal)"/><path d="M6.4 19.8C8.1 17.4 10 16.4 12 16.4C14 16.4 15.9 17.4 17.6 19.8" stroke="var(--entity-radical-on-seal)" stroke-width="2.07" stroke-linecap="round"/></g></svg>`,
  };

  // Earlier lessons (Lesson 1) provide known kanji for deck-scoped suggestions.
  const EARLIER_KANJI = ["学", "校", "食", "水", "一"];
  // Simulated SRS kanji learned in a different deck (surfaced under "Learned" scope).
  const LEARNED_EXTERNAL_KANJI = new Set(["先"]);

  const INITIAL_KANJI = [
    {
      id: "k-sei",
      char: "生",
      meanings: "life, birth, genuine",
      anchorReading: "セイ",
      totalReadings: 14,
      jlpt: "N5",
      readings: ["セイ", "ショウ", "い.きる", "う.まれる", "なま"],
      components: [{ char: "生", name: "Life / Birth (standalone)" }],
      mnemonic: "A young shoot breaking up through the earth — the core idea of life, birth, and growth.",
      attached: [
        {
          id: "v-gakusei",
          form: "学生",
          reading: "がくせい",
          ruby: `<ruby>学<rt>がく</rt></ruby><ruby>生<rt>せい</rt></ruby>`,
          gloss: "student",
          pos: "Noun",
          freq: "#142",
          readingTag: "セイ",
          kanji: ["学", "生"],
        },
        {
          id: "v-ikiru",
          form: "生きる",
          reading: "いきる",
          ruby: `<ruby>生<rt>い</rt></ruby>きる`,
          gloss: "to live, to exist",
          pos: "ru-verb",
          freq: "#310",
          readingTag: "い.きる",
          kanji: ["生"],
        },
        {
          id: "v-umareru",
          form: "生まれる",
          reading: "うまれる",
          ruby: `<ruby>生<rt>う</rt></ruby>まれる`,
          gloss: "to be born",
          pos: "ru-verb",
          freq: "#465",
          readingTag: "う.まれる",
          kanji: ["生"],
        },
      ],
    },
    {
      id: "k-校",
      char: "校",
      meanings: "school, exam, proof",
      anchorReading: "コウ",
      totalReadings: 3,
      jlpt: "N5",
      readings: ["コウ"],
      components: [
        { char: "木", name: "Tree" },
        { char: "交", name: "Mix" },
      ],
      mnemonic: "Wooden beams crossed together form the schoolhouse.",
      attached: [],
    },
    {
      id: "k-食",
      char: "食",
      meanings: "eat, food",
      anchorReading: "ショク",
      totalReadings: 6,
      jlpt: "N5",
      readings: ["ショク", "た.べる"],
      components: [{ char: "食", name: "Eat / Food" }],
      mnemonic: "A roof over a bowl of grain ready to be eaten.",
      attached: [
        {
          id: "v-taberu",
          form: "食べる",
          reading: "たべる",
          ruby: `<ruby>食<rt>た</rt></ruby>べる`,
          gloss: "to eat",
          pos: "ru-verb",
          freq: "#89",
          readingTag: "た.べる",
          kanji: ["食"],
        },
      ],
    },
  ];

  // Standalone top-level vocab (demonstrates coexistence + attach-under-kanji)
  const INITIAL_STANDALONE = [
    {
      id: "v-gakkou",
      form: "学校",
      reading: "がっこう",
      ruby: `<ruby>学<rt>がっ</rt></ruby><ruby>校<rt>こう</rt></ruby>`,
      gloss: "school",
      pos: "Noun",
      freq: "#118",
      kanji: ["学", "校"],
      note: "Can be attached under 校 or kept standalone",
    },
    {
      id: "v-kyou",
      form: "今日",
      reading: "きょう",
      ruby: `<ruby>今日<rt>きょう</rt></ruby>`,
      gloss: "today, this day",
      pos: "Noun",
      freq: "#74",
      irregular: true,
      kanji: ["今", "日"],
      note: "Irregular reading (jukujikun)",
    },
    {
      id: "v-arigatou",
      form: "ありがとう",
      reading: "ありがとう",
      ruby: `ありがとう`,
      gloss: "thank you",
      pos: "Expression",
      freq: "#205",
      usuallyKana: true,
      kanji: [],
      note: "Kana-only · reading card auto-skipped",
    },
  ];

  function escapeHtml(s) {
    return String(s ?? "")
      .replaceAll("&", "&amp;")
      .replaceAll("<", "&lt;")
      .replaceAll(">", "&gt;")
      .replaceAll('"', "&quot;")
      .replaceAll("'", "&#39;");
  }

  // Smart picker candidate database for 生
  const SUGGESTIONS_BY_KANJI = {
    "k-sei": [
      {
        id: "v-nama",
        form: "生",
        reading: "なま",
        ruby: `<ruby>生<rt>なま</rt></ruby>`,
        gloss: "raw, fresh, draft",
        pos: "Noun / Prefix",
        freq: "#520",
        readingType: "なま",
        kanji: ["生"],
        usuallyKana: false,
      },
      {
        id: "v-umare",
        form: "生まれ",
        reading: "うまれ",
        ruby: `<ruby>生<rt>う</rt></ruby>まれ`,
        gloss: "birth, origin",
        pos: "Noun",
        freq: "#1280",
        readingType: "う.まれる",
        kanji: ["生"],
        usuallyKana: false,
      },
      {
        id: "v-gakusei",
        form: "学生",
        reading: "がくせい",
        ruby: `<ruby>学<rt>がく</rt></ruby><ruby>生<rt>せい</rt></ruby>`,
        gloss: "student",
        pos: "Noun",
        freq: "#142",
        readingType: "セイ",
        kanji: ["学", "生"],
        usuallyKana: false,
      },
      {
        id: "v-ikiru",
        form: "生きる",
        reading: "いきる",
        ruby: `<ruby>生<rt>い</rt></ruby>きる`,
        gloss: "to live, to exist",
        pos: "ru-verb",
        freq: "#310",
        readingType: "い.きる",
        kanji: ["生"],
        usuallyKana: false,
      },
      {
        id: "v-umareru",
        form: "生まれる",
        reading: "うまれる",
        ruby: `<ruby>生<rt>う</rt></ruby>まれる`,
        gloss: "to be born",
        pos: "ru-verb",
        freq: "#465",
        readingType: "う.まれる",
        kanji: ["生"],
        usuallyKana: false,
      },
      {
        id: "v-isshou",
        form: "一生",
        reading: "いっしょう",
        ruby: `<ruby>一<rt>いっ</rt></ruby><ruby>生<rt>しょう</rt></ruby>`,
        gloss: "whole life, a lifetime",
        pos: "Noun",
        freq: "#890",
        readingType: "ショウ",
        kanji: ["一", "生"],
        usuallyKana: false,
        coveredIn: "Lesson 1",
      },
      {
        id: "v-shokuji-nama",
        form: "生食",
        reading: "なましょく",
        ruby: `<ruby>生<rt>なま</rt></ruby><ruby>食<rt>しょく</rt></ruby>`,
        gloss: "eating raw food",
        pos: "Noun",
        freq: "#11420",
        readingType: "なま",
        kanji: ["生", "食"],
        usuallyKana: false,
      },
      {
        id: "v-sensei",
        form: "先生",
        reading: "せんせい",
        ruby: `<ruby>先<rt>せん</rt></ruby><ruby>生<rt>せい</rt></ruby>`,
        gloss: "teacher, doctor",
        pos: "Noun",
        freq: "#63",
        readingType: "セイ",
        kanji: ["先", "生"],
        usuallyKana: false,
      },
      {
        id: "v-seikatsu",
        form: "生活",
        reading: "せいかつ",
        ruby: `<ruby>生<rt>せい</rt></ruby><ruby>活<rt>かつ</rt></ruby>`,
        gloss: "living, daily life",
        pos: "Noun / suru-verb",
        freq: "#195",
        readingType: "セイ",
        kanji: ["生", "活"],
        usuallyKana: false,
      },
      {
        id: "v-nama-beer",
        form: "生ビール",
        reading: "なまびーる",
        ruby: `<ruby>生<rt>なま</rt></ruby>ビール`,
        gloss: "draft beer",
        pos: "Noun",
        freq: "#2310",
        readingType: "なま",
        kanji: ["生"],
        usuallyKana: false,
      },
      {
        id: "v-shouji",
        form: "生じる",
        reading: "しょうじる",
        ruby: `<ruby>生<rt>しょう</rt></ruby>じる`,
        gloss: "to occur, to arise",
        pos: "ru-verb",
        freq: "#1420",
        readingType: "ショウ",
        kanji: ["生"],
        usuallyKana: false,
      },
      {
        id: "v-yayoi",
        form: "弥生",
        reading: "やよい",
        ruby: `<ruby>弥生<rt>やよい</rt></ruby>`,
        gloss: "third lunar month (March)",
        pos: "Noun",
        freq: "#8450",
        readingType: "Irregular",
        kanji: ["弥", "生"],
        usuallyKana: false,
      },
      {
        id: "v-nama-kana",
        form: "生じ",
        reading: "なまじ",
        ruby: `<ruby>生<rt>なま</rt></ruby>じ`,
        gloss: "rashly, half-heartedly",
        pos: "Adverb",
        freq: "#9100",
        readingType: "なま",
        kanji: ["生"],
        usuallyKana: true,
      },
    ],
    "k-校": [
      {
        id: "v-gakkou",
        form: "学校",
        reading: "がっこう",
        ruby: `<ruby>学<rt>がっ</rt></ruby><ruby>校<rt>こう</rt></ruby>`,
        gloss: "school",
        pos: "Noun",
        freq: "#118",
        readingType: "コウ",
        kanji: ["学", "校"],
        usuallyKana: false,
      },
      {
        id: "v-koukou",
        form: "高校",
        reading: "こうこう",
        ruby: `<ruby>高<rt>こう</rt></ruby><ruby>校<rt>こう</rt></ruby>`,
        gloss: "high school",
        pos: "Noun",
        freq: "#322",
        readingType: "コウ",
        kanji: ["高", "校"],
        usuallyKana: false,
      },
    ],
    "k-食": [
      {
        id: "v-taberu",
        form: "食べる",
        reading: "たべる",
        ruby: `<ruby>食<rt>た</rt></ruby>べる`,
        gloss: "to eat",
        pos: "ru-verb",
        freq: "#89",
        readingType: "た.べる",
        kanji: ["食"],
        usuallyKana: false,
      },
      {
        id: "v-shokuji",
        form: "食事",
        reading: "しょくじ",
        ruby: `<ruby>食<rt>しょく</rt></ruby><ruby>事<rt>じ</rt></ruby>`,
        gloss: "meal",
        pos: "Noun / suru-verb",
        freq: "#540",
        readingType: "ショク",
        kanji: ["食", "事"],
        usuallyKana: false,
      },
    ],
  };

  function renderThemeToggle() {
    const meta = document.querySelector('meta[name="color-scheme"]');
    const btn = document.getElementById("theme-toggle");
    if (!meta || !btn) return;
    const isDark = () => {
      if (meta.content === "dark") return true;
      if (meta.content === "light") return false;
      return window.matchMedia("(prefers-color-scheme: dark)").matches;
    };
    const sync = () => {
      const dark = isDark();
      btn.innerHTML = dark ? `${ICONS.sun}<span>Light</span>` : `${ICONS.moon}<span>Dark</span>`;
      btn.setAttribute("aria-pressed", String(dark));
    };
    btn.addEventListener("click", () => {
      meta.content = isDark() ? "light" : "dark";
      sync();
    });
    sync();
  }

  function buildIntroStepsHtml(state) {
    const kStep = state.introKanjiStep || "meaning";
    const vStep = state.introVocabStep || "reading";

    const kPanels = {
      components: `
        <div class="intro-well">
          <span class="deck-section-label">Component Radicals</span>
          <div style="display:flex;flex-wrap:wrap;gap:0.5rem;align-items:center;">
            <span class="mock-chip mock-chip--entity" data-entity="radical">${ICONS.radicalSealSm}<span lang="ja">生</span> Life / Sprout (standalone)</span>
          </div>
          <p style="margin:0;font-size:0.875rem;color:var(--color-text-secondary);">Example composite kanji (<span lang="ja">校</span>) show <span lang="ja">木</span> Tree + <span lang="ja">交</span> Mix so the meaning mnemonic can link them directly.</p>
        </div>`,
      meaning: `
        <div class="intro-well">
          <span class="deck-section-label">Meaning Mnemonic · Whole Kanji</span>
          <p style="margin:0;font-size:0.95rem;color:var(--color-text);line-height:1.55;">Picture a young sprout pushing straight out of the soil — that single image carries the kanji's core concept of <strong>life</strong>, <strong>birth</strong>, and something fresh and <strong>genuine</strong>.</p>
          <p style="margin:0;font-size:0.8125rem;color:var(--color-text-secondary);">Covers the whole kanji; shared across every reading and attached vocabulary word.</p>
        </div>`,
      reading: `
        <div class="intro-well">
          <span class="deck-section-label">Anchor Reading Mnemonic · セイ only</span>
          <div style="display:flex;flex-wrap:wrap;align-items:center;gap:0.5rem;">
            <span class="mock-chip mock-chip--anchor" style="font-size:1rem;padding:0.25rem 0.65rem;" lang="ja">セイ</span>
            <span class="deck-count">On'yomi · 1 of 14 active</span>
          </div>
          <p style="margin:0;font-size:0.95rem;color:var(--color-text);line-height:1.55;">As the sprout breaks into the sunlight, you <strong>say</strong> (<em>sei</em>) hello to its new life. Other readings aren't crammed here — they arrive through attached vocabulary.</p>
          <p style="margin:0;font-size:0.8125rem;color:var(--color-text-secondary);">Omitted automatically when an author sets isolated kanji readings to 0.</p>
        </div>`,
      vocab: `
        <div class="intro-well">
          <span class="deck-section-label">Attached Vocabulary in This Lesson (3)</span>
          <div class="intro-vocab-strip">
            <div class="intro-vocab-chip" data-entity="vocab">
              <span style="display:flex;align-items:center;gap:0.5rem;">${ICONS.vocabSealSm}<strong lang="ja"><ruby>学<rt>がく</rt></ruby><ruby>生<rt>せい</rt></ruby></strong></span>
              <span class="deck-count">reuses セイ</span>
              <span style="font-size:0.875rem;color:var(--color-text-secondary);">student</span>
            </div>
            <div class="intro-vocab-chip" data-entity="vocab">
              <span style="display:flex;align-items:center;gap:0.5rem;">${ICONS.vocabSealSm}<strong lang="ja"><ruby>生<rt>い</rt></ruby>きる</strong></span>
              <span class="deck-count">new: い.きる</span>
              <span style="font-size:0.875rem;color:var(--color-text-secondary);">to live, to exist</span>
            </div>
            <div class="intro-vocab-chip" data-entity="vocab">
              <span style="display:flex;align-items:center;gap:0.5rem;">${ICONS.vocabSealSm}<strong lang="ja"><ruby>生<rt>う</rt></ruby>まれる</strong></span>
              <span class="deck-count">new: う.まれる</span>
              <span style="font-size:0.875rem;color:var(--color-text-secondary);">to be born</span>
            </div>
          </div>
        </div>`,
    };

    const kOrder = ["components", "meaning", "reading", "vocab"];
    const kLabels = { components: "Components", meaning: "Meaning", reading: "Reading", vocab: "Vocab (3)" };
    const kIdx = kOrder.indexOf(kStep);
    const kNext = kOrder[kIdx + 1];
    const kPrev = kOrder[kIdx - 1];

    const vPanels = {
      kanji: `
        <div class="intro-well">
          <span class="deck-section-label">Constituent Kanji</span>
          <div style="display:flex;flex-wrap:wrap;gap:0.5rem;align-items:center;">
            <span class="mock-chip mock-chip--entity" data-entity="kanji">${ICONS.kanjiSealSm}<span lang="ja">生</span> life, birth · Primary kanji</span>
          </div>
          <p style="margin:0;font-size:0.875rem;color:var(--color-text-secondary);">Paired with okurigana <span lang="ja">まれる</span> to mark an intransitive Ichidan verb.</p>
        </div>`,
      meaning: `
        <div class="intro-well">
          <span class="deck-section-label">Meaning Explanation</span>
          <p style="margin:0;font-size:0.95rem;color:var(--color-text);line-height:1.55;"><strong>to be born</strong> (ru-verb, Ichidan, Intransitive) — combines the core kanji meaning <em>birth / life</em> with the passive-feeling ending <span lang="ja">まれる</span>.</p>
        </div>`,
      reading: `
        <div class="intro-well">
          <span class="deck-section-label">Vocab Reading Mnemonic · New Reading: う</span>
          <div style="display:flex;flex-wrap:wrap;align-items:center;gap:0.5rem;">
            <span class="mock-chip mock-chip--entity" data-entity="vocab" style="font-size:1rem;padding:0.25rem 0.65rem;" lang="ja">うまれる</span>
            <span class="mock-chip">Non-anchor reading</span>
          </div>
          <p style="margin:0;font-size:0.95rem;color:var(--color-text);line-height:1.55;">Because <span lang="ja">生</span> uses <strong>う</strong> here instead of your anchor reading <span lang="ja">セイ</span>, this vocab carries its own hook: the first sound you make when you're born is <strong>“ooh!”</strong> (<em>u</em>).</p>
          <div style="display:flex;flex-wrap:wrap;align-items:center;gap:0.5rem;padding-top:0.25rem;">
            <span class="mock-chip" data-entity="vocab"><span lang="ja">学生</span> (がくせい)</span>
            <span style="font-size:0.8125rem;color:var(--color-text-secondary);">By contrast, <span lang="ja">学生</span> reuses known anchors <span lang="ja">ガク + セイ</span> — no extra reading mnemonic needed.</span>
          </div>
        </div>`,
    };

    const vOrder = ["kanji", "meaning", "reading"];
    const vLabels = { kanji: "Kanji", meaning: "Meaning", reading: "Reading" };
    const vIdx = vOrder.indexOf(vStep);
    const vNext = vOrder[vIdx + 1];
    const vPrev = vOrder[vIdx - 1];

    return `
      <div class="intro-sheets-grid">
        <section class="intro-sheet" aria-label="Kanji Intro Sheet Preview">
          <div style="display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:0.75rem;margin-block-end:0.75rem;">
            <h2 style="font-family:var(--font-display);font-size:1.2rem;margin:0;">Kanji Intro · Stepped Sheet</h2>
            <span class="mock-chip mock-chip--mono">Step ${kIdx + 1} / 4 · Kanji</span>
          </div>
          <article class="study-card" data-entity="kanji">
            <div class="study-cap" style="padding-block:1.6rem;">
              <span class="study-cap-stamp" title="Kanji">${ICONS.kanjiHanko}</span>
              <span class="study-headword" style="font-size:3.6rem;line-height:1.1;" lang="ja">生</span>
              <span style="font-size:1.125rem;font-weight:600;color:var(--color-text);">life, birth, genuine</span>
            </div>
            <div class="study-body">
              <div class="intro-step-tabs" role="tablist" aria-label="Kanji intro steps">
                ${kOrder
                  .map(
                    (s) =>
                      `<button type="button" role="tab" class="mock-tab" data-action="intro-kanji-step" data-step="${s}" aria-selected="${kStep === s}">${kLabels[s]}</button>`,
                  )
                  .join("")}
              </div>
              ${kPanels[kStep]}
              <div class="study-actions">
                ${
                  kPrev
                    ? `<button type="button" class="mock-btn mock-btn--ghost" data-action="intro-kanji-step" data-step="${kPrev}">Back: ${kLabels[kPrev]}</button>`
                    : `<span></span>`
                }
                ${
                  kNext
                    ? `<button type="button" class="mock-btn mock-btn--primary" data-action="intro-kanji-step" data-step="${kNext}">Next: ${kLabels[kNext]}</button>`
                    : `<button type="button" class="mock-btn mock-btn--primary" data-action="intro-vocab-step" data-step="kanji">Start Vocab Intro</button>`
                }
              </div>
            </div>
          </article>
        </section>

        <section class="intro-sheet" aria-label="Vocab Intro Sheet Preview">
          <div style="display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:0.75rem;margin-block-end:0.75rem;">
            <h2 style="font-family:var(--font-display);font-size:1.2rem;margin:0;">Vocab Intro · Non-Anchor Reading Hook</h2>
            <span class="mock-chip mock-chip--mono">Step ${vIdx + 1} / 3 · Vocab</span>
          </div>
          <article class="study-card" data-entity="vocab">
            <div class="study-cap" style="padding-block:1.6rem;">
              <span class="study-cap-stamp" title="Vocabulary">${ICONS.vocabHanko}</span>
              <span class="study-headword study-headword--ruby" style="font-size:2.6rem;" lang="ja"><ruby>生<rt>う</rt></ruby>まれる</span>
              <span style="font-size:1.05rem;font-weight:600;color:var(--color-text);">to be born</span>
            </div>
            <div class="study-body">
              <div class="intro-step-tabs" role="tablist" aria-label="Vocab intro steps">
                ${vOrder
                  .map(
                    (s) =>
                      `<button type="button" role="tab" class="mock-tab" data-action="intro-vocab-step" data-step="${s}" aria-selected="${vStep === s}">${vLabels[s]}</button>`,
                  )
                  .join("")}
              </div>
              ${vPanels[vStep]}
              <div class="study-actions">
                ${
                  vPrev
                    ? `<button type="button" class="mock-btn mock-btn--ghost" data-action="intro-vocab-step" data-step="${vPrev}">Back: ${vLabels[vPrev]}</button>`
                    : `<span></span>`
                }
                ${
                  vNext
                    ? `<button type="button" class="mock-btn mock-btn--primary" data-action="intro-vocab-step" data-step="${vNext}">Next: ${vLabels[vNext]}</button>`
                    : `<button type="button" class="mock-btn mock-btn--primary" data-action="switch-tab" data-tab="cards">Start Quiz</button>`
                }
              </div>
            </div>
          </article>
        </section>
      </div>
    `;
  }

  function buildCardPreviewsHtml(state) {
    return `
      <div class="cards-grid">
        <!-- 1. vocab_reading front -->
        <div>
          <div class="card-preview-caption"><span>Reading recall · Front</span><span class="freq-text">vocab_reading</span></div>
          <article class="study-card" data-entity="vocab">
            <div class="study-cap">
              <span class="study-cap-stamp" title="Vocabulary">${ICONS.vocabHanko}</span>
              <span class="study-headword" lang="ja">学生</span>
            </div>
            <div class="study-body">
              <div class="study-prompt-row">
                <span class="mock-chip mock-chip--entity">Reading</span>
              </div>
              <input class="mock-input" type="text" lang="ja" placeholder="Type reading in hiragana…" aria-label="Vocab reading answer" value="がくせい" />
              <div class="study-actions">
                <button type="button" class="mock-btn mock-btn--ghost">I don't know</button>
                <button type="button" class="mock-btn mock-btn--primary">Submit</button>
              </div>
            </div>
          </article>
        </div>

        <!-- 2. vocab_reading back -->
        <div>
          <div class="card-preview-caption"><span>Reading recall · Revealed back</span><span class="freq-text">vocab_reading</span></div>
          <article class="study-card" data-entity="vocab">
            <div class="study-verdict">
              <span style="display:inline-flex;align-items:center;gap:0.35rem;">${ICONS.check}<span>Correct · がくせい</span></span>
              <button type="button" class="mock-btn mock-btn--ghost">Mark incorrect</button>
            </div>
            <div class="study-cap" style="padding-block:2rem 1.5rem;">
              <span class="study-cap-stamp" title="Vocabulary">${ICONS.vocabHanko}</span>
              <span class="study-headword study-headword--ruby" lang="ja"><ruby>学<rt>がく</rt></ruby><ruby>生<rt>せい</rt></ruby></span>
            </div>
            <div class="study-body">
              <ol class="sense-list">
                <li class="sense-item">
                  <span><strong>student</strong> (esp. university student)</span>
                  <div><span class="mock-chip">Noun</span> <span class="mock-chip mock-chip--mono">N5</span></div>
                </li>
              </ol>
              <div style="display:flex;flex-wrap:wrap;gap:0.5rem;align-items:center;">
                <span class="deck-section-label">Kanji</span>
                <span class="mock-chip mock-chip--entity" data-entity="kanji"><span lang="ja">学</span> study</span>
                <span class="mock-chip mock-chip--entity" data-entity="kanji"><span lang="ja">生</span> life · Primary kanji</span>
              </div>
              <div class="intro-well" style="padding:0.75rem 1rem;">
                <span class="deck-section-label">Deck note</span>
                <span style="font-size:0.875rem;color:var(--color-text-secondary);">Attached under 生 · reuses anchor readings ガク + セイ.</span>
              </div>
            </div>
          </article>
        </div>

        <!-- 3. vocab_meaning front -->
        <div>
          <div class="card-preview-caption"><span>Meaning recall · Front</span><span class="freq-text">vocab_meaning</span></div>
          <article class="study-card" data-entity="vocab">
            <div class="study-cap">
              <span class="study-cap-stamp" title="Vocabulary">${ICONS.vocabHanko}</span>
              <span class="study-headword" lang="ja">生まれる</span>
            </div>
            <div class="study-body">
              <div class="study-prompt-row">
                <span class="mock-chip mock-chip--entity">Meaning</span>
              </div>
              <input class="mock-input" type="text" placeholder="Type meaning (any 1)…" aria-label="Vocab meaning answer" />
              <div class="study-actions">
                <button type="button" class="mock-btn mock-btn--ghost">I don't know</button>
                <button type="button" class="mock-btn mock-btn--primary">Submit</button>
              </div>
            </div>
          </article>
        </div>

        <!-- 4. vocab_meaning back -->
        <div>
          <div class="card-preview-caption"><span>Meaning recall · Revealed back</span><span class="freq-text">vocab_meaning</span></div>
          <article class="study-card" data-entity="vocab">
            <div class="study-verdict">
              <span style="display:inline-flex;align-items:center;gap:0.35rem;">${ICONS.check}<span>Correct · to be born</span></span>
              <button type="button" class="mock-btn mock-btn--ghost">Mark incorrect</button>
            </div>
            <div class="study-cap" style="padding-block:2rem 1.5rem;">
              <span class="study-cap-stamp" title="Vocabulary">${ICONS.vocabHanko}</span>
              <span class="study-headword study-headword--ruby" lang="ja"><ruby>生<rt>う</rt></ruby>まれる</span>
            </div>
            <div class="study-body">
              <ol class="sense-list">
                <li class="sense-item">
                  <span><strong>to be born</strong></span>
                  <div><span class="mock-chip">ru-verb (Ichidan)</span> <span class="mock-chip">Intransitive</span></div>
                </li>
                <li class="sense-item">
                  <span>to come into being, to emerge</span>
                </li>
              </ol>
              <div style="display:flex;flex-wrap:wrap;gap:0.5rem;align-items:center;">
                <span class="deck-section-label">Kanji</span>
                <span class="mock-chip mock-chip--entity" data-entity="kanji"><span lang="ja">生</span> life · Primary kanji</span>
              </div>
            </div>
          </article>
        </div>
      </div>

      <hr class="mock-divider" style="margin-block:2rem;" />
      <p style="margin:0 0 1rem;font-size:0.875rem;color:var(--color-text-secondary);"><strong>Deferred to SRS / Lesson slice:</strong> Untimed stepped intro sheets shown before quizzing new items (click each step tab below).</p>
      ${buildIntroStepsHtml(state || {})}
    `;
  }

  function createState() {
    const kanjiList = structuredClone(INITIAL_KANJI);
    const standalone = structuredClone(INITIAL_STANDALONE);
    const knownKanji = new Set([...EARLIER_KANJI, ...kanjiList.map((k) => k.char)]);
    return {
      kanjiList,
      standalone,
      knownKanji,
      activeTab: "creator", // creator | learner | cards
      introKanjiStep: "meaning",
      introVocabStep: "reading",
      vocabReadingStyle: "plain", // locked: plain subline matching VocabResultList.tsx
      dragDemo: false,
      picker: {
        kanjiId: null,
        reading: "All",
        scope: "known_kanji", // known_kanji | learned | all
        includeUsuallyKana: false,
        query: "",
        warningVocabId: null,
      },
      toastMsg: "",
    };
  }

  function isVocabInDeck(state, vocabId) {
    if (state.standalone.some((v) => v.id === vocabId)) return { where: "standalone" };
    for (const k of state.kanjiList) {
      if (k.attached.some((v) => v.id === vocabId)) return { where: "attached", parent: k.char };
    }
    return null;
  }

  function getMissingKanji(state, vocab) {
    return (vocab.kanji || []).filter((ch) => !state.knownKanji.has(ch));
  }

  function getUnlearnedKanji(state, vocab) {
    return (vocab.kanji || []).filter(
      (ch) => !state.knownKanji.has(ch) && !LEARNED_EXTERNAL_KANJI.has(ch),
    );
  }

  function getFilteredSuggestions(state, kanjiId) {
    const raw = SUGGESTIONS_BY_KANJI[kanjiId] || [];
    const { reading, scope, includeUsuallyKana, query } = state.picker;
    const q = query.trim().toLowerCase();
    return raw.filter((item) => {
      if (!includeUsuallyKana && item.usuallyKana) return false;
      if (reading !== "All" && item.readingType !== reading) return false;
      if (scope === "known_kanji" && getMissingKanji(state, item).length > 0) return false;
      if (scope === "learned" && getUnlearnedKanji(state, item).length > 0) return false;
      if (q) {
        const hay = `${item.form} ${item.reading} ${item.gloss}`.toLowerCase();
        if (!hay.includes(q)) return false;
      }
      return true;
    });
  }

  function attachVocabToKanji(state, kanjiId, vocabItem, addMissingKanji) {
    const kanji = state.kanjiList.find((k) => k.id === kanjiId);
    if (!kanji) return;
    if (addMissingKanji) {
      for (const ch of getMissingKanji(state, vocabItem)) {
        state.knownKanji.add(ch);
        state.kanjiList.push({
          id: `k-${ch}`,
          char: ch,
          meanings: ch === "活" ? "lively, active" : ch === "先" ? "before, ahead" : "new kanji",
          anchorReading: ch === "活" ? "カツ" : ch === "先" ? "セン" : "—",
          totalReadings: 4,
          jlpt: "N4",
          readings: [],
          components: [{ char: ch, name: "Added from warning" }],
          mnemonic: "Auto-added with 1 anchor reading + all canonical meanings.",
          attached: [],
        });
      }
    }
    // Remove from standalone if moving
    state.standalone = state.standalone.filter((v) => v.id !== vocabItem.id);
    if (!kanji.attached.some((v) => v.id === vocabItem.id)) {
      kanji.attached.push({
        id: vocabItem.id,
        form: vocabItem.form,
        reading: vocabItem.reading,
        ruby: vocabItem.ruby,
        gloss: vocabItem.gloss,
        pos: vocabItem.pos,
        freq: vocabItem.freq,
        readingTag: vocabItem.readingType,
        kanji: vocabItem.kanji,
      });
    }
    state.picker.warningVocabId = null;
  }

  function detachVocab(state, kanjiId, vocabId) {
    const kanji = state.kanjiList.find((k) => k.id === kanjiId);
    if (!kanji) return;
    const item = kanji.attached.find((v) => v.id === vocabId);
    if (!item) return;
    kanji.attached = kanji.attached.filter((v) => v.id !== vocabId);
    state.standalone.unshift({
      ...item,
      note: `Detached from ${kanji.char}`,
    });
  }

  function removeVocab(state, kanjiId, vocabId) {
    if (kanjiId) {
      const kanji = state.kanjiList.find((k) => k.id === kanjiId);
      if (kanji) kanji.attached = kanji.attached.filter((v) => v.id !== vocabId);
    } else {
      state.standalone = state.standalone.filter((v) => v.id !== vocabId);
    }
  }

  function formatVocabSpecimenAndReading(item, style) {
    const mode = style || "pill";
    const distinct = item.reading && item.reading !== item.form;
    if (mode === "ruby") {
      return {
        specimenClass: "specimen specimen--sm-vocab",
        specimenHtml: item.ruby || escapeHtml(item.form),
        readingHtml: "",
      };
    }
    if (mode === "plain") {
      return {
        specimenClass: "specimen specimen--sm-vocab specimen--sm-vocab--tight",
        specimenHtml: escapeHtml(item.form),
        readingHtml: distinct
          ? `<span class="vocab-reading-plain" lang="ja">${escapeHtml(item.reading)}</span>`
          : "",
      };
    }
    return {
      specimenClass: "specimen specimen--sm-vocab specimen--sm-vocab--tight",
      specimenHtml: escapeHtml(item.form),
      readingHtml: distinct
        ? `<span class="mock-chip vocab-reading-pill" lang="ja">${escapeHtml(item.reading)}</span>`
        : "",
    };
  }

  function buildPickerResultsHtml(state, kanjiId) {
    const results = getFilteredSuggestions(state, kanjiId);
    // Sink already-in-deck items below addable suggestions for faster curation.
    const sorted = [...results].sort((a, b) => {
      const aDone = isVocabInDeck(state, a.id) || a.coveredIn ? 1 : 0;
      const bDone = isVocabInDeck(state, b.id) || b.coveredIn ? 1 : 0;
      return aDone - bDone;
    });
    if (sorted.length === 0) {
      return `<div class="picker-empty">
        <p style="margin:0;font-weight:600;">No matching words in this scope</p>
        <p style="margin:0;font-size:0.875rem;color:var(--color-text-secondary);">Reading <strong>${escapeHtml(state.picker.reading)}</strong> may only appear in words containing kanji outside this scope.</p>
        <button type="button" class="mock-btn" data-action="widen-scope">Show all words for this reading</button>
      </div>`;
    }
    return sorted
      .map((item) => {
        const present = isVocabInDeck(state, item.id);
        const missing = getMissingKanji(state, item);
        const externalLearned = missing.filter((ch) => LEARNED_EXTERNAL_KANJI.has(ch));
        const trulyUnlearned = missing.filter((ch) => !LEARNED_EXTERNAL_KANJI.has(ch));
        const showWarn = state.picker.warningVocabId === item.id && missing.length > 0;
        let actionHtml = "";
        if (present) {
          const label = present.where === "attached" ? `Under ${present.parent}` : "In deck";
          actionHtml = `<span class="mock-chip mock-chip--success">${ICONS.check}<span>${label}</span></span>`;
        } else if (item.coveredIn) {
          actionHtml = `<span class="mock-chip">In ${item.coveredIn}</span>`;
        } else {
          actionHtml = `<button type="button" class="mock-btn mock-btn--sm" data-action="pick-add" data-vocab-id="${item.id}">${ICONS.plus}<span>Add</span></button>`;
        }

        const display = formatVocabSpecimenAndReading(item, state.vocabReadingStyle);
        return `
          <div class="${showWarn ? "picker-row--warning" : "picker-row"}" data-entity="vocab">
            <div style="display:flex;flex-wrap:wrap;align-items:center;gap:0.75rem;inline-size:100%;">
              <div class="picker-row-main">
                <span class="${display.specimenClass}" lang="ja">${display.specimenHtml}</span>
                <div class="row-text">
                  <div class="row-title-line">
                    <strong style="color:var(--color-text);">${escapeHtml(item.gloss)}</strong>
                    <span class="freq-text">${item.freq}</span>
                  </div>
                  <div class="row-sub">
                    ${display.readingHtml}
                    ${display.readingHtml ? `<span>·</span>` : ""}
                    <span>${escapeHtml(item.pos)}</span>
                    ${state.picker.includeUsuallyKana && item.usuallyKana ? `<span class="mock-chip">Usually kana</span>` : ""}
                    ${
                      externalLearned.length > 0
                        ? `<span class="mock-chip">Learned outside deck: <span lang="ja">${externalLearned.join(", ")}</span></span>`
                        : ""
                    }
                    ${
                      trulyUnlearned.length > 0
                        ? `<span class="mock-chip mock-chip--warn">Missing: <span lang="ja">${trulyUnlearned.join(", ")}</span></span>`
                        : ""
                    }
                  </div>
                </div>
              </div>
              <div class="row-actions">${actionHtml}</div>
            </div>
            ${
              showWarn
                ? `<div class="picker-warning-box" role="alert">
                     <div class="picker-warning-head">${ICONS.alert}<span>${
                       trulyUnlearned.length === 0
                         ? `Learned outside this deck: <strong lang="ja">${externalLearned.join("、")}</strong> — sharing will warn if omitted.`
                         : `Uses kanji not yet in this deck: <strong lang="ja">${missing.join("、")}</strong>`
                     }</span></div>
                     <div class="picker-warning-actions">
                       <button type="button" class="mock-btn mock-btn--primary mock-btn--sm mock-btn--wrap" data-action="confirm-add-both" data-vocab-id="${item.id}">Add word + ${missing.join(", ")}</button>
                       <button type="button" class="mock-btn mock-btn--sm mock-btn--wrap" data-action="confirm-add-only" data-vocab-id="${item.id}">Add word only</button>
                       <button type="button" class="mock-btn mock-btn--ghost mock-btn--sm" data-action="cancel-warn">Cancel</button>
                     </div>
                   </div>`
                : ""
            }
          </div>
        `;
      })
      .join("");
  }

  function buildPickerInnerHtml(state, kanjiId, opts = {}) {
    const kanji = state.kanjiList.find((k) => k.id === kanjiId);
    if (!kanji) return "";
    const results = getFilteredSuggestions(state, kanjiId);
    const chips = ["All", ...kanji.readings, "Irregular"];
    const titleId = opts.titleId || "picker-dialog-title";
    const closeBtn = opts.showClose
      ? `<button type="button" class="mock-icon-btn mock-icon-btn--bordered" data-action="close-picker" aria-label="Close picker">${ICONS.x}</button>`
      : "";

    const scopeLabel =
      state.picker.scope === "known_kanji"
        ? `Deck scope · ${state.knownKanji.size} kanji (incl. Lesson 1)`
        : state.picker.scope === "learned"
          ? `Deck + learned (+${LEARNED_EXTERNAL_KANJI.size} outside deck)`
          : `All words matching ${kanji.char}`;

    const rowsHtml = buildPickerResultsHtml(state, kanjiId);

    return `
      <div class="picker-header">
        <div class="picker-title-row">
          <span class="specimen specimen--sm" data-entity="kanji" lang="ja">${kanji.char}</span>
          <div>
            <h2 class="picker-title" id="${titleId}">Add vocab for <span lang="ja">${kanji.char}</span></h2>
            <p class="picker-subtitle">Frequency-sorted · ${kanji.attached.length} attached · ${scopeLabel}</p>
          </div>
        </div>
        ${closeBtn}
      </div>
      <div class="picker-body">
        <div class="picker-controls">
          <div class="reading-chip-bar" role="group" aria-label="Filter by reading">
            ${chips
              .map(
                (r) =>
                  `<button type="button" class="mock-chip-btn ${r === "All" || r === "Irregular" ? "mock-chip-btn--sans" : ""}" data-action="filter-reading" data-reading="${escapeHtml(r)}" aria-pressed="${state.picker.reading === r}">${escapeHtml(r)}</button>`,
              )
              .join("")}
          </div>
          <div class="picker-search-row">
            <div class="mock-search-wrap">
              ${ICONS.search}
              <input class="mock-input" type="search" data-action="picker-search" placeholder="Search word, kana, or meaning…" value="${escapeHtml(state.picker.query)}" aria-label="Search vocabulary" />
            </div>
          </div>
          <div class="picker-filter-row">
            <div class="mock-seg" role="group" aria-label="Known kanji scope">
              <button type="button" class="mock-seg-btn" data-action="filter-scope" data-scope="known_kanji" aria-pressed="${state.picker.scope === "known_kanji"}">Deck</button>
              <button type="button" class="mock-seg-btn" data-action="filter-scope" data-scope="learned" aria-pressed="${state.picker.scope === "learned"}">Learned</button>
              <button type="button" class="mock-seg-btn" data-action="filter-scope" data-scope="all" aria-pressed="${state.picker.scope === "all"}">All</button>
            </div>
            <label class="check-row">
              <input type="checkbox" data-action="toggle-kana" ${state.picker.includeUsuallyKana ? "checked" : ""} />
              <span>Usually kana</span>
            </label>
          </div>
        </div>
        <hr class="mock-divider" style="margin-block:0;" />
        <div class="picker-results">${rowsHtml}</div>
      </div>
      <div class="picker-footer">
        <span data-picker-count>Showing ${results.length} word${results.length === 1 ? "" : "s"}${
          state.picker.scope === "learned"
            ? " · External learned kanji trigger a share warning if published"
            : " · Rapid multi-add keeps picker open"
        }</span>
        ${opts.footerDone ? `<button type="button" class="mock-btn mock-btn--sm" data-action="close-picker">Done</button>` : ""}
      </div>
    `;
  }

  window.MomijiAuthoringMock = {
    ICONS,
    escapeHtml,
    formatVocabSpecimenAndReading,
    createState,
    buildCardPreviewsHtml,
    buildPickerInnerHtml,
    buildPickerResultsHtml,
    getFilteredSuggestions,
    attachVocabToKanji,
    detachVocab,
    removeVocab,
    getMissingKanji,
    isVocabInDeck,
    SUGGESTIONS_BY_KANJI,
    renderThemeToggle,
  };
})();
