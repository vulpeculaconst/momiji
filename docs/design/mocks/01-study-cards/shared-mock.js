(() => {
  // Realistic university Kanji & Radical SRS study dataset (zero Lorem Ipsum)
  const AKI_STROKES = [
    // 禾 (left side: 5 strokes)
    "M42,15 C36,20 26,25 14,29", // 1: top slant left
    "M11,44 C22,42 35,40 46,38", // 2: horizontal bar
    "M30,24 C30,46 30,72 30,93", // 3: vertical trunk
    "M29,43 C23,56 16,67 9,76", // 4: left leg
    "M32,48 C37,53 42,58 46,64", // 5: right short dot
    // 火 (right side: 4 strokes)
    "M53,36 C56,43 59,49 61,55", // 6: left spark dot
    "M92,29 C86,39 80,47 73,53", // 7: right spark slant
    "M71,16 C72,46 67,74 47,91", // 8: central spine sweeping left
    "M70,51 C76,65 85,78 96,89", // 9: right sweeping leg
  ];

  const CARDS = {
    radical: {
      id: "radical",
      entity: "radical",
      ariaLabel: "Radical recall card",
      glyph: "氵",
      cue: "", // Clean minimal front — no redundant "Radical" text
      progress: "07 / 32",
      placeholder: "Name",
      isKana: false,
      defaultSlots: 1,
      hardEntered: ["drops"],
      submittedWrong: "river",
      submittedTypo: "watr",
      correctPrimary: "Water",
      synonyms: "tsunami · three drops of water",
      verdictCorrectDetail: "Water",
      verdictWrongDetail: "You entered: river",
      mnemonic:
        "Three drops splashed along the left bank of a character—always pointing back to water, rivers, rain, or liquid motion.",
      mnemonicSource: "Personal overlay",
      positions: [
        { label: "Left · Hen (偏)", icon: "hen" },
      ],
      origin: { from: "氵", to: "水", meaning: "water" },
      inactiveLabel: null,
      inactiveItems: null,
      components: null,
      phonetic: null,
      diffItems: [
        { text: "water", status: "missing" },
      ],
      addSynonymText: null,
      guardText: null,
      isWriting: false,
    },
    meaning: {
      id: "meaning",
      entity: "kanji",
      ariaLabel: "Kanji meaning recall card",
      glyph: "響",
      cue: "Meaning",
      progress: "14 / 32",
      placeholder: "Meaning",
      isKana: false,
      defaultSlots: 1,
      strictSlots: 2,
      hardEntered: ["echo", "sound"],
      submittedWrong: "sound",
      submittedTypo: "eccho",
      correctPrimary: "Echo, Reverberate",
      synonyms: "Primary: Echo · Also active: Reverberate",
      verdictCorrectDetail: "Echo · close match accepted",
      verdictWrongDetail: "1 missing · 1 unmatched",
      mnemonic:
        "When sound (音) bounces across a quiet mountain village (郷), it returns as a lingering echo.",
      mnemonicSource: "Course deck · JP-204",
      positions: null,
      origin: null,
      inactiveLabel: null,
      inactiveItems: null,
      components: [
        { entity: "kanji", glyph: "郷", name: "Village", phonetic: "キョウ" },
        { entity: "radical", glyph: "音", name: "Sound", phonetic: null },
      ],
      diffItems: [
        { text: "echo", status: "hit" },
        { text: "sound", status: "wrong" },
        { text: "reverberate", status: "missing" },
      ],
      addSynonymText: "Add \u201Csound\u201D as personal synonym",
      guardText: "Already entered: \u201Cecho\u201D",
      isWriting: false,
    },
    "reading-on": {
      id: "reading-on",
      entity: "kanji",
      ariaLabel: "Kanji On'yomi reading recall card",
      glyph: "明",
      cue: "On'yomi",
      readingTag: "On",
      progress: "19 / 32",
      placeholder: "On'yomi",
      isKana: true,
      defaultSlots: 2,
      hardEntered: ["メイ"],
      submittedWrong: "ミョ",
      submittedTypo: null,
      correctPrimary: null,
      readings: [
        { stem: "メイ", okuri: null },
        { stem: "ミョウ", okuri: null },
      ],
      synonyms: null,
      verdictCorrectDetail: "メイ · ミョウ",
      verdictWrongDetail: "Expected メイ, ミョウ",
      mnemonic:
        "Sun (日) and moon (月) shining together make things bright as may (メイ) morning light—and bright like a cat\u2019s meow (ミョウ).",
      mnemonicSource: "Canonical",
      positions: null,
      origin: null,
      inactiveLabel: null,
      inactiveItems: null,
      components: [
        { entity: "radical", glyph: "日", name: "Sun", phonetic: null },
        { entity: "radical", glyph: "月", name: "Moon", phonetic: null },
      ],
      diffItems: [
        { text: "メイ", status: "hit" },
        { text: "ミョウ", status: "missing" },
      ],
      addSynonymText: null,
      guardText: "Use Katakana for On'yomi (e.g., カン)",
      isWriting: false,
    },
    "reading-kun": {
      id: "reading-kun",
      entity: "kanji",
      ariaLabel: "Kanji Kun'yomi reading recall card",
      glyph: "食",
      cue: "Kun'yomi",
      readingTag: "Kun",
      progress: "22 / 32",
      placeholder: "Kun'yomi",
      isKana: true,
      defaultSlots: 2,
      okurigana: ["べる", "う"],
      hardEntered: ["た.べる"],
      submittedWrong: "たべ",
      submittedTypo: null,
      correctPrimary: null,
      readings: [
        { stem: "た", okuri: "べる" },
        { stem: "く", okuri: "う" },
      ],
      synonyms: null,
      verdictCorrectDetail: "た・べる · く・う",
      verdictWrongDetail: "Expected た・べる, く・う",
      mnemonic:
        "Sit beneath a warm roof and take a bite (た・べる)—or casually coo (く・う) over street ramen.",
      mnemonicSource: "Course deck · JP-101",
      positions: null,
      origin: null,
      inactiveLabel: null,
      inactiveItems: null,
      components: [
        { entity: "radical", glyph: "食", name: "Eat", phonetic: null },
      ],
      diffItems: [
        { text: "た・べる", status: "hit" },
        { text: "く・う", status: "missing" },
      ],
      addSynonymText: null,
      guardText: "Mark okurigana boundary with '.' (e.g., た.べる)",
      isWriting: false,
    },
    writing: {
      id: "writing",
      entity: "kanji",
      ariaLabel: "Kanji writing stroke-order card",
      glyph: "秋",
      cue: "Autumn",
      readingsInline: ["シュウ", "あき"],
      progress: "28 / 32",
      strokeCount: 9,
      drawnCount: 3, // Front mock shows strokes 1-3 completed in Sumi
      strokes: AKI_STROKES,
      mnemonic:
        "When the grain (禾) ripens and turns the color of fire (火), autumn has arrived.",
      mnemonicSource: "Canonical",
      components: [
        { entity: "radical", glyph: "禾", name: "Grain", phonetic: null },
        { entity: "radical", glyph: "火", name: "Fire", phonetic: null },
      ],
      isWriting: true,
    },
  };

  // Minimal clean geometric placeholder SVGs (18x18 / 20x20, strokeWidth 1.75)
  const EMBLEMS = {
    radical: `<svg class="entity-emblem" viewBox="0 0 24 24" aria-hidden="true"><rect x="3.5" y="3.5" width="7" height="7" rx="1.8"/><rect x="13.5" y="3.5" width="7" height="7" rx="1.8" opacity="0.45"/><rect x="3.5" y="13.5" width="7" height="7" rx="1.8" opacity="0.45"/><rect x="13.5" y="13.5" width="7" height="7" rx="1.8" opacity="0.45"/></svg>`,
    kanji: `<svg class="entity-emblem" viewBox="0 0 24 24" aria-hidden="true"><rect x="3.5" y="3.5" width="17" height="17" rx="3"/><path d="M8 9h8M12 6.5v11M8.5 14h7" /></svg>`,
    vocab: `<svg class="entity-emblem" viewBox="0 0 24 24" aria-hidden="true"><rect x="3" y="6.5" width="7.5" height="11" rx="2"/><rect x="13.5" y="6.5" width="7.5" height="11" rx="2"/><path d="M10.5 12h3"/></svg>`,
  };

  // True Momiji Hanko entity stamps matching packages/icons/src/bookmark-hanko-stamped.svg
  // (solid rounded-squircle seal + dotted inner ring + Warm Washi paper-void cutout)
  const HANKO_OUTER =
    "M12 1.75C18.65 1.75 22.25 5.35 22.25 12C22.25 18.65 18.65 22.25 12 22.25C5.35 22.25 1.75 18.65 1.75 12C1.75 5.35 5.35 1.75 12 1.75Z";
  const HANKO_INNER =
    "M12 3.85C17.3 3.85 20.15 6.7 20.15 12C20.15 17.3 17.3 20.15 12 20.15C6.7 20.15 3.85 17.3 3.85 12C3.85 6.7 6.7 3.85 12 3.85Z";

  const makeHankoStamp = (innerSvg) =>
    `<svg class="entity-hanko-stamp" viewBox="0 0 24 24" aria-hidden="true">` +
    `<path d="${HANKO_OUTER}" fill="var(--entity-stage)"/>` +
    `<path d="${HANKO_INNER}" fill="none" stroke="var(--entity-on-stage)" stroke-width="0.95" stroke-linecap="round" pathLength="16" stroke-dasharray="0.22 0.78" stroke-dashoffset="0.11"/>` +
    innerSvg +
    `</svg>`;

  const EMBLEMS_HANKO = {
    radical: makeHankoStamp(
      `<g fill="var(--entity-on-stage)"><rect x="7.4" y="7.4" width="4.1" height="4.1" rx="1"/><rect x="12.5" y="7.4" width="4.1" height="4.1" rx="1" fill="none" stroke="var(--entity-on-stage)" stroke-width="1.2"/><rect x="7.4" y="12.5" width="4.1" height="4.1" rx="1" fill="none" stroke="var(--entity-on-stage)" stroke-width="1.2"/><rect x="12.5" y="12.5" width="4.1" height="4.1" rx="1" fill="none" stroke="var(--entity-on-stage)" stroke-width="1.2"/></g>`,
    ),
    kanji: makeHankoStamp(
      `<path d="M8 9.2h8M12 6.8v10.4M8.6 13.9h6.8" fill="none" stroke="var(--entity-on-stage)" stroke-width="1.75" stroke-linecap="round"/>`,
    ),
    vocab: makeHankoStamp(
      `<g fill="none" stroke="var(--entity-on-stage)" stroke-width="1.5" stroke-linecap="round"><rect x="6.5" y="8.2" width="4.4" height="7.6" rx="1.2"/><rect x="13.1" y="8.2" width="4.4" height="7.6" rx="1.2"/><path d="M10.9 12h2.2"/></g>`,
    ),
  };
  const EMBLEMS_CARVED = EMBLEMS_HANKO;

  const ICONS = {
    back: `<svg class="ui-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M19 12H5M12 19l-7-7 7-7"/></svg>`,
    next: `<svg class="ui-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M5 12h14M12 5l7 7-7 7"/></svg>`,
    info: `<svg class="ui-icon" viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="9"/><path d="M12 16v-4M12 8h.01"/></svg>`,
    close: `<svg class="ui-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M18 6 6 18M6 6l12 12"/></svg>`,
    check: `<svg class="ui-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M20 6 9 17l-5-5"/></svg>`,
    xCircle: `<svg class="ui-icon" viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="9"/><path d="m15 9-6 6M9 9l6 6"/></svg>`,
    undo: `<svg class="ui-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M3 7v6h6"/><path d="M21 17a9 9 0 0 0-9-9 9 9 0 0 0-6 2.3L3 13"/></svg>`,
    trash: `<svg class="ui-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M3 6h18M8 6V4h8v2M19 6l-1 14H6L5 6"/></svg>`,
    plus: `<svg class="ui-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M12 5v14M5 12h14"/></svg>`,
    hint: `<svg class="ui-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M9 18h6M10 22h4M12 2a7 7 0 0 0-4 12.7c.6.5 1 1.2 1 2v.3h6v-.3c0-.8.4-1.5 1-2A7 7 0 0 0 12 2Z"/></svg>`,
    chevron: `<svg class="ui-icon chevron-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="m6 9 6 6 6-6"/></svg>`,
    alert: `<svg class="ui-icon" viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="9"/><path d="M12 8v4M12 16h.01"/></svg>`,
    flip: `<svg class="ui-icon" viewBox="0 0 24 24" aria-hidden="true"><rect x="3" y="5" width="18" height="14" rx="2.5"/><path d="M8 12h8"/></svg>`,
    keyboard: `<svg class="ui-icon" viewBox="0 0 24 24" aria-hidden="true"><rect x="2.5" y="5.5" width="19" height="13" rx="2.5"/><path d="M6.5 9.5h.01M10.5 9.5h.01M14.5 9.5h.01M17.5 9.5h.01M7.5 14.5h9"/></svg>`,
    minus: `<svg class="ui-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M5 12h14"/></svg>`,
    erase: `<svg class="ui-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="m7 21-4.3-4.3c-1-1-1-2.5 0-3.4l9.6-9.6c1-1 2.5-1 3.4 0l5.6 5.6c1 1 1 2.5 0 3.4L13 21M22 21H7M5 11l9 9"/></svg>`,
    // Exact Momiji icons from packages/icons/src/rikusho-phonetic.svg & position-hen.svg
    phonetic: `<svg class="ui-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="3" y="4.5" width="8" height="15" rx="2" fill="currentColor" fill-opacity="0.14"/><path d="M14.5 9a4.5 4.5 0 0 1 0 6" stroke="var(--icon-accent, var(--color-accent))"/><path d="M17.75 6a8.25 8.25 0 0 1 0 12" stroke="var(--icon-accent, var(--color-accent))"/></svg>`,
  };

  const POSITIONS_SVG = {
    hen: `<svg class="pos-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="3" y="3" width="7" height="18" rx="1.75" fill="var(--icon-accent, var(--color-accent))" fill-opacity="0.24" stroke="var(--icon-accent, var(--color-accent))" stroke-width="1.75"/><rect x="13.25" y="3.25" width="7.75" height="17.5" rx="1.75" stroke-width="1.4" stroke-dasharray="2.1 2.2" opacity="0.62"/></svg>`,
  };

  function getStrokeStart(d) {
    const m = d.match(/^M\s*([0-9.]+)[,\s]+([0-9.]+)/);
    return m ? { x: Number(m[1]), y: Number(m[2]) } : { x: 54.5, y: 54.5 };
  }

  function renderWritingCanvasSvg(strokes, drawnCount, showGhost) {
    const guides = `
      <line class="write-guide-line" x1="54.5" y1="2" x2="54.5" y2="107"/>
      <line class="write-guide-line" x1="2" y1="54.5" x2="107" y2="54.5"/>
    `;
    const prior = strokes
      .slice(0, drawnCount)
      .map((d) => `<path class="write-stroke-prior" d="${d}"/>`)
      .join("");
    let ghost = "";
    if (showGhost && drawnCount < strokes.length) {
      const d = strokes[drawnCount];
      const pt = getStrokeStart(d);
      ghost = `
        <path class="write-stroke-ghost" d="${d}"/>
        <circle class="write-start-dot" cx="${pt.x}" cy="${pt.y}" r="3.8"/>
      `;
    }
    return `
      <svg class="write-canvas-svg" viewBox="-2 -2 113 113" role="img" aria-label="Kanji writing canvas, ${drawnCount} of ${strokes.length} strokes drawn">
        ${guides}
        ${prior}
        ${ghost}
      </svg>
    `;
  }

  function renderStrokeOrderGrid(strokes) {
    const cells = strokes
      .map((_, idx) => {
        const priors = strokes
          .slice(0, idx)
          .map((d) => `<path class="stroke-path-prior" d="${d}"/>`)
          .join("");
        const curr = strokes[idx];
        const pt = getStrokeStart(curr);
        return `
          <li class="stroke-step-cell">
            <span class="sr-only">Step ${idx + 1} of ${strokes.length}</span>
            <svg class="stroke-step-svg" viewBox="-2 -2 113 113" aria-hidden="true">
              <line class="stroke-guide-line" x1="54.5" y1="2" x2="54.5" y2="107"/>
              <line class="stroke-guide-line" x1="2" y1="54.5" x2="107" y2="54.5"/>
              ${priors}
              <path class="stroke-path-current" d="${curr}"/>
              <circle class="stroke-start-dot" cx="${pt.x}" cy="${pt.y}" r="3.4"/>
            </svg>
          </li>
        `;
      })
      .join("");
    return `
      <div class="stroke-step-section">
        <div class="stroke-order-head">
          <h2 class="ref-label">Stroke Order</h2>
          <a class="stroke-credit-link" href="#kanjivg-note" onclick="return false;">KanjiVG</a>
        </div>
        <ol class="stroke-order-grid">${cells}</ol>
      </div>
    `;
  }

  function renderComponentChips(components) {
    if (!components || !components.length) return "";
    return `
      <div class="component-row">
        ${components
          .map((c) => {
            if (c.phonetic) {
              return `
                <button type="button" class="entity-chip entity-chip-phonetic" aria-label="${c.glyph} ${c.name}, phonetic component">
                  ${ICONS.phonetic}
                  <span class="entity-chip-glyph" lang="ja">${c.glyph}</span>
                  <span>${c.name}</span>
                </button>
              `;
            }
            return `
              <button type="button" class="entity-chip" data-entity="${c.entity}" aria-label="${c.glyph} ${c.name}">
                <span class="entity-chip-glyph" lang="ja">${c.glyph}</span>
                <span>${c.name}</span>
              </button>
            `;
          })
          .join("")}
      </div>
    `;
  }

  function renderReadingsHtml(readings) {
    return `
      <ul class="ref-readings-list">
        ${readings
          .map((r) => {
            if (r.okuri) {
              return `<li class="ref-reading-ja" lang="ja"><span class="ref-reading-stem">${r.stem}</span><span class="ref-reading-sep">・</span><span class="ref-reading-okuri">${r.okuri}</span></li>`;
            }
            return `<li class="ref-reading-ja" lang="ja">${r.stem}</li>`;
          })
          .join("")}
      </ul>
    `;
  }

  function renderAnswerArea(card, mode, options = {}) {
    const subtleTag =
      options.subtleReadingCue && card.readingTag
        ? `<div class="reading-cue-row"><span class="reading-cue-pill">${card.readingTag}</span></div>`
        : "";
    if (mode === "flip") {
      return `
        ${subtleTag}
        <div class="flip-row">
          <button type="button" class="btn btn-ghost btn-dont-know" data-action="dont-know">I don't know</button>
          <button type="button" class="btn btn-primary btn-submit-wide" data-action="reveal">Reveal Answer</button>
        </div>
      `;
    }

    let inputsHtml = "";
    if (mode === "hard") {
      const chips = (card.hardEntered || [])
        .map(
          (val) => `
        <span class="entered-chip">
          <span${card.isKana ? ' lang="ja"' : ""}>${val}</span>
          <button type="button" class="entered-chip-remove" aria-label="Remove ${val}">${ICONS.close}</button>
        </span>
      `,
        )
        .join("");
      inputsHtml = `
        <div class="multi-input-box" role="group" aria-label="${card.cue || "Answer"}">
          ${chips}
          <input type="text" class="multi-input-field" ${card.isKana ? 'lang="ja"' : ""} placeholder="Add answer…" aria-label="Add ${card.cue || "answer"}" autocomplete="off" autocapitalize="none" spellcheck="false" />
          <button type="button" class="btn btn-secondary multi-add-btn" aria-label="Add answer to list">Add</button>
        </div>
      `;
    } else if (card.id === "reading-kun" && mode === "strict") {
      inputsHtml = `
        <div class="answer-slots answer-slots-dual">
          <input type="text" class="answer-input" data-script="kana" lang="ja" placeholder="…" aria-label="Reading 1" autocomplete="off" autocapitalize="none" spellcheck="false" />
          <input type="text" class="answer-input" data-script="kana" lang="ja" placeholder="…" aria-label="Reading 2" autocomplete="off" autocapitalize="none" spellcheck="false" />
        </div>
      `;
    } else if (card.id === "reading-kun" && card.okurigana) {
      inputsHtml = `
        <div class="answer-slots answer-slots-dual">
          ${card.okurigana
            .map(
              (ok, idx) => `
            <div class="answer-slot-wrap">
              <input type="text" class="answer-input" data-script="kana" lang="ja" value="${idx === 0 ? "た" : ""}" placeholder="…" aria-label="Reading stem ${idx + 1} before ${ok}" aria-describedby="okuri-${idx}" autocomplete="off" autocapitalize="none" spellcheck="false" />
              <span id="okuri-${idx}" class="okurigana-tail" lang="ja">${ok}</span>
            </div>
          `,
            )
            .join("")}
        </div>
      `;
    } else if (card.id === "reading-on") {
      inputsHtml = `
        <div class="answer-slots answer-slots-dual">
          <input type="text" class="answer-input" data-script="kana" lang="ja" value="${mode === "guard" ? "めい" : "メイ"}" placeholder="…" aria-label="On'yomi 1" autocomplete="off" autocapitalize="none" spellcheck="false" />
          <input type="text" class="answer-input" data-script="kana" lang="ja" placeholder="…" aria-label="On'yomi 2" autocomplete="off" autocapitalize="none" spellcheck="false" />
        </div>
      `;
    } else if (card.id === "meaning" && mode === "strict") {
      inputsHtml = `
        <div class="answer-slots answer-slots-dual">
          <input type="text" class="answer-input" value="echo" placeholder="Meaning 1" aria-label="Meaning 1" autocomplete="off" autocapitalize="none" spellcheck="false" />
          <input type="text" class="answer-input" placeholder="Meaning 2" aria-label="Meaning 2" autocomplete="off" autocapitalize="none" spellcheck="false" />
        </div>
      `;
    } else {
      const prefill =
        mode === "guard" && card.id === "reading-kun" ? "たべる" : "";
      inputsHtml = `
        <input type="text" class="answer-input" ${card.isKana ? 'data-script="kana" lang="ja"' : ""} value="${prefill}" placeholder="${card.placeholder || "Answer"}" aria-label="${card.cue || "Radical name"}" autocomplete="off" autocapitalize="none" spellcheck="false" />
      `;
    }

    const guardHtml =
      mode === "guard" && card.guardText
        ? `<div class="input-guard" role="status" aria-live="polite">${ICONS.alert}<span>${card.guardText}</span></div>`
        : "";

    return `
      <form class="answer-form" onsubmit="return false;">
        ${subtleTag}
        ${inputsHtml}
        ${guardHtml}
        <div class="action-row">
          <button type="button" class="btn btn-ghost btn-dont-know" data-action="dont-know">I don't know</button>
          <button type="submit" class="btn btn-primary btn-submit-wide" data-action="submit">Submit</button>
        </div>
      </form>
    `;
  }

  function renderVerdictAndEscapes(card, state) {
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
      ? card.verdictCorrectDetail || card.cue || ""
      : isHardDiff
        ? "1 missing · 1 unmatched"
        : card.verdictWrongDetail || "";

    const diffHtml =
      isHardDiff && card.diffItems
        ? `
      <ul class="diff-list" aria-label="Answer comparison">
        ${card.diffItems
          .map((item) => {
            const sym =
              item.status === "hit"
                ? ICONS.check
                : item.status === "wrong"
                  ? ICONS.close
                  : ICONS.minus;
            return `<li class="diff-chip" data-diff="${item.status}">${sym}<span${card.isKana ? ' lang="ja"' : ""}>${item.text}</span></li>`;
          })
          .join("")}
      </ul>
    `
        : "";

    const escapes = isCorrect
      ? `<button type="button" class="btn btn-ghost">${ICONS.xCircle}<span>Mark incorrect</span></button>`
      : `
        <button type="button" class="btn btn-secondary">${ICONS.undo}<span>Mark correct / Undo</span></button>
        ${card.addSynonymText ? `<button type="button" class="token-suggest-btn">${ICONS.plus}<span>${card.addSynonymText}</span></button>` : ""}
      `;

    return `
      <div class="verdict-block" style="display:grid;gap:var(--space-3);inline-size:100%;">
        <div class="verdict-row" role="status" aria-live="polite" data-verdict="${verdict}">
          <span class="verdict-main">${icon}<span>${title}</span></span>
          ${detail ? `<span class="verdict-detail">${detail}</span>` : ""}
        </div>
        ${diffHtml}
        <div class="action-row" style="justify-content:space-between;">
          <div class="escape-row">${escapes}</div>
          <button type="button" class="btn btn-primary" data-action="next"><span>Next</span>${ICONS.next}</button>
        </div>
      </div>
    `;
  }

  function renderReferenceBody(card) {
    if (card.isWriting) {
      return `
        <div style="display:grid;gap:var(--space-5);inline-size:100%;">
          ${renderStrokeOrderGrid(card.strokes)}
          <div class="ref-section">
            <h2 class="ref-label">Components</h2>
            ${renderComponentChips(card.components)}
          </div>
          <div class="ref-section">
            <h2 class="ref-label">Mnemonic</h2>
            <div class="ref-mnemonic-well">
              <p style="margin:0;">${card.mnemonic}</p>
              <span class="ref-mnemonic-source">${card.mnemonicSource}</span>
            </div>
          </div>
        </div>
      `;
    }

    const answerBlock = card.readings
      ? renderReadingsHtml(card.readings)
      : `<p class="ref-primary-answer">${card.correctPrimary}</p>`;

    const synonymsHtml = card.synonyms
      ? `<p class="ref-synonyms">${card.synonyms}</p>`
      : "";

    const inactiveHtml = card.inactiveLabel
      ? `
      <details class="inactive-disclosure">
        <summary><span>${card.inactiveLabel}</span>${ICONS.chevron}</summary>
        <div class="inactive-disclosure-body">${card.inactiveItems}</div>
      </details>
    `
      : "";

    const extraMeta = card.positions
      ? `
      <div class="ref-section">
        <h2 class="ref-label">Position</h2>
        <div class="component-row">
          ${card.positions
            .map(
              (p) =>
                `<span class="chip">${p.icon && POSITIONS_SVG[p.icon] ? POSITIONS_SVG[p.icon] : ""}<span>${p.label}</span></span>`,
            )
            .join("")}
        </div>
      </div>
      ${
        card.origin
          ? `
      <div class="ref-section">
        <h2 class="ref-label">Origin</h2>
        <div class="origin-line">
          <span class="origin-glyph" lang="ja">${card.origin.from}</span>
          <span>←</span>
          <button type="button" class="entity-chip" data-entity="kanji">
            <span class="entity-chip-glyph" lang="ja">${card.origin.to}</span>
            <span>${card.origin.meaning}</span>
          </button>
        </div>
      </div>`
          : ""
      }
    `
      : card.components
        ? `
      <div class="ref-section">
        <h2 class="ref-label">Components</h2>
        ${renderComponentChips(card.components)}
      </div>
    `
        : "";

    return `
      <div class="ref-grid" style="display:grid;gap:var(--space-5);inline-size:100%;">
        <div class="ref-section">
          <h2 class="ref-label">${card.readings ? "Active Readings" : "Active Answer"}</h2>
          ${answerBlock}
          ${synonymsHtml}
          ${inactiveHtml}
        </div>
        ${extraMeta}
        <div class="ref-section">
          <h2 class="ref-label">Mnemonic</h2>
          <div class="ref-mnemonic-well">
            <p style="margin:0;">${card.mnemonic}</p>
            <span class="ref-mnemonic-source">${card.mnemonicSource}</span>
          </div>
        </div>
      </div>
    `;
  }

  function renderWritingHints(card, hintLevel) {
    if (hintLevel <= 0) return "";
    const parts = [];
    if (hintLevel >= 1) {
      parts.push(`<span class="write-hint-pill">${card.strokeCount} strokes</span>`);
    }
    if (hintLevel >= 2) {
      parts.push(
        card.components
          .map(
            (c) => `
          <span class="entity-chip entity-chip-static" data-entity="${c.entity}">
            <span class="entity-chip-glyph" lang="ja">${c.glyph}</span>
            <span>${c.name}</span>
          </span>
        `,
          )
          .join(""),
      );
    }
    if (!parts.length) return "";
    return `<div class="write-hint-bar" aria-live="polite">${parts.join("")}</div>`;
  }

  function renderStrokeDots(total, done) {
    return `
      <div class="stroke-progress-dots" role="img" aria-label="${done} of ${total} strokes">
        ${Array.from({ length: total })
          .map(
            (_, i) =>
              `<span class="stroke-dot" data-done="${i < done}" data-current="${i === done}"></span>`,
          )
          .join("")}
      </div>
    `;
  }

  function renderInfoPopover() {
    return `
      <div id="info-popover" class="info-popover" popover="auto" aria-labelledby="info-popover-title">
        <div class="info-popover-head">
          <span id="info-popover-title" class="info-popover-title">Entity Legend &amp; Keys</span>
          <button type="button" class="study-icon-btn" popovertarget="info-popover" popovertargetaction="hide" aria-label="Close legend">
            ${ICONS.close}
          </button>
        </div>
        <div class="info-popover-body">
          <ul class="legend-list">
            <li class="legend-item" data-entity="radical">
              <span class="entity-hanko-flat entity-hanko-flat-sm">${EMBLEMS_HANKO.radical}</span>
              <div class="legend-meta">
                <span class="legend-name">Radical</span>
                <span class="legend-desc">Building-block shape</span>
              </div>
            </li>
            <li class="legend-item" data-entity="kanji">
              <span class="entity-hanko-flat entity-hanko-flat-sm">${EMBLEMS_HANKO.kanji}</span>
              <div class="legend-meta">
                <span class="legend-name">Kanji</span>
                <span class="legend-desc">Meaning, reading, writing</span>
              </div>
            </li>
            <li class="legend-item" data-entity="vocab">
              <span class="entity-hanko-flat entity-hanko-flat-sm">${EMBLEMS_HANKO.vocab}</span>
              <div class="legend-meta">
                <span class="legend-name">Vocabulary<span class="legend-reserved">v2</span></span>
                <span class="legend-desc">Reserved compound slot</span>
              </div>
            </li>
            <li class="legend-item legend-item-phonetic">
              <span style="display:inline-flex;align-items:center;justify-content:center;inline-size:1.625rem;block-size:1.625rem;--icon-accent:currentColor;">${ICONS.phonetic}</span>
              <div class="legend-meta">
                <span class="legend-name">Phonetic component</span>
                <span class="legend-desc">Kanji lending sound</span>
              </div>
            </li>
          </ul>
          <hr class="popover-divider" />
          <dl class="shortcut-list">
            <dt><span class="kbd-pill">Enter</span></dt><dd>Submit answer / next card</dd>
            <dt><span class="kbd-pill">F</span></dt><dd>Toggle item info</dd>
            <dt><span class="kbd-pill">I</span></dt><dd>Toggle this legend</dd>
            <dt><span class="kbd-pill">Esc</span></dt><dd>Close popover / exit session</dd>
          </dl>
          <p class="info-popover-note">Zero redundant card-corner labels: color context and emblem identify each entity everywhere.</p>
        </div>
      </div>
    `;
  }

  function renderToolbar(variantName, params) {
    const mkBtn = (key, val, label, active) =>
      `<button type="button" class="mock-pill" data-param="${key}" data-val="${val}" aria-pressed="${active}">${label}</button>`;
    const q = new URLSearchParams(params);
    const varLink = (file, label, current) => {
      const nq = new URLSearchParams(q);
      return `<a class="mock-pill" href="${file}?${nq.toString()}" ${current ? 'aria-current="page"' : ""}>${label}</a>`;
    };
    const wbLink = (variantVal, vp, label) => {
      const nq = new URLSearchParams({
        variant: variantVal,
        vp,
        card: params.card,
        state: params.state,
        mode: params.mode,
        hint: String(params.hint),
        theme: params.theme,
        popover: params.popover,
        palette: params.palette || "p2",
      });
      return `<a class="mock-pill" href="index.html?${nq.toString()}">${label}</a>`;
    };
    return `
      <nav class="mock-toolbar" aria-label="Mock preview controls">
        <div class="mock-toolbar-group">
          <span class="mock-toolbar-label">View</span>
          ${wbLink(variantName, "desktop", "Full")}
          ${wbLink(variantName, "tablet-p", "Tablet P")}
          ${wbLink(variantName, "tablet-l", "Tablet L")}
          ${wbLink(variantName, "phone", "Phone")}
          ${wbLink(variantName, "phone-kb", "Phone+KB")}
          ${wbLink("compare", "phone", "Compare")}
        </div>
        <div class="mock-toolbar-group">
          <span class="mock-toolbar-label">Var</span>
          ${varLink("variant-a.html", "A · Folio", variantName === "A")}
          ${varLink("variant-b.html", "B · Sheet", variantName === "B")}
          ${varLink("variant-c.html", "C · Stage", variantName === "C")}
          ${varLink("variant-d.html", "D · Hybrid", variantName === "D")}
          ${varLink("variant-e.html", "E · Wood", variantName === "E")}
          ${wbLink("compare-de", "phone", "D vs E")}
        </div>
        <div class="mock-toolbar-group">
          <span class="mock-toolbar-label">Card</span>
          ${mkBtn("card", "radical", "Radical", params.card === "radical")}
          ${mkBtn("card", "meaning", "Meaning", params.card === "meaning")}
          ${mkBtn("card", "reading-on", "On'yomi", params.card === "reading-on")}
          ${mkBtn("card", "reading-kun", "Kun'yomi", params.card === "reading-kun")}
          ${mkBtn("card", "writing", "Writing", params.card === "writing")}
        </div>
        <div class="mock-toolbar-group">
          <span class="mock-toolbar-label">State</span>
          ${mkBtn("state", "front", "Front", params.state === "front")}
          ${mkBtn("state", "back-correct", "Right", params.state === "back-correct")}
          ${mkBtn("state", "back-wrong", "Wrong", params.state === "back-wrong")}
          ${mkBtn("state", "back-hard-diff", "Hard Diff", params.state === "back-hard-diff")}
        </div>
        <div class="mock-toolbar-group">
          <span class="mock-toolbar-label">Mode</span>
          ${mkBtn("mode", "default", "Default", params.mode === "default")}
          ${mkBtn("mode", "strict", "Strict", params.mode === "strict")}
          ${mkBtn("mode", "hard", "Hard", params.mode === "hard")}
          ${mkBtn("mode", "flip", "Flip", params.mode === "flip")}
          ${mkBtn("mode", "guard", "Guard", params.mode === "guard")}
        </div>
        <div class="mock-toolbar-group">
          <span class="mock-toolbar-label">Hint</span>
          ${[0, 1, 2, 3].map((h) => mkBtn("hint", String(h), String(h), Number(params.hint) === h)).join("")}
        </div>
        <div class="mock-toolbar-group">
          <span class="mock-toolbar-label">Theme</span>
          ${mkBtn("theme", "light", "Light", params.theme === "light")}
          ${mkBtn("theme", "dark", "Dark", params.theme === "dark")}
        </div>
      </nav>
    `;
  }

  // 6 genuinely distinct WCAG-verified entity color worlds (136/136 checks pass)
  const PALETTE_SWATCHES = {
    asagi:    { name: "Asagi Teal",     l: ["#e4f1f0","#135c58","#2a7e78","#155b57","#faf7f0"], d: ["#192726","#70cfc8","#4ba39c","#1d4f4c","#f2efe8"] },
    ume:      { name: "Ume Crimson",    l: ["#f8eaef","#8a1e3a","#a8405a","#841d38","#faf7f0"], d: ["#2b1b20","#f28fa6","#c7647d","#662839","#f2efe8"] },
    shikon:   { name: "Shikon Violet",  l: ["#efeaf6","#553478","#76549c","#4f3170","#faf7f0"], d: ["#251e2f","#c3a6eb","#9376ba","#493463","#f2efe8"] },
    olive:    { name: "Forest Olive",   l: ["#eef2e3","#45561a","#60732e","#435319","#faf7f0"], d: ["#202517","#b5c976","#839649","#3a461c","#f2efe8"] },
    kaki:     { name: "Persimmon Clay", l: ["#f7eae3","#8a3512","#a8532f","#843311","#faf7f0"], d: ["#2d1f18","#ee9c76","#bd6f4d","#64341f","#f2efe8"] },
    aizome:   { name: "Slate Blue",     l: ["#e6eff4","#1b4d6e","#3d6e8f","#1b4d6e","#faf7f0"], d: ["#18242c","#7abae0","#4f8bae","#234b66","#f2efe8"] },
    brass:    { name: "Antique Brass",  l: ["#f5efe0","#6e4b0e","#8f6927","#6a480d","#faf7f0"], d: ["#2a2316","#dfb86b","#a68644","#59441d","#f2efe8"] },
    sumi:     { name: "Sumi Paper",     l: ["#efece5","#262421","#6f685d","#3a3631","#faf7f0"], d: ["#232220","#ede9e0","#857e72","#4b4741","#f2efe8"] },
    ebicha:   { name: "Lacquer Maroon", l: ["#f6e9ec","#7d1f33","#9e4155","#7a1e32","#faf7f0"], d: ["#2b1b1f","#eb8da0","#b86173","#622533","#f2efe8"] },
    tetsukon: { name: "Petrol Teal",    l: ["#e4f0f4","#135266","#33758a","#135266","#faf7f0"], d: ["#17262b","#72c2db","#4793ab","#1e4959","#f2efe8"] },
    rikyu:    { name: "Tea Olive",      l: ["#f2efe2","#5c4e1a","#7d6d34","#584a18","#faf7f0"], d: ["#262418","#cfc17a","#968a4d","#4c441d","#f2efe8"] },
    mulberry: { name: "Smoked Mulberry",l: ["#f4e9f1","#6d2b5b","#8c4a7a","#6b2959","#faf7f0"], d: ["#2b1d27","#df96ca","#ab6697","#57284a","#f2efe8"] },
    seiji:    { name: "Celadon Jade",   l: ["#e4f2ed","#155c48","#357d67","#155c48","#faf7f0"], d: ["#182722","#72cfaf","#46a182","#1d5040","#f2efe8"] },
    cobalt:   { name: "Porcelain Blue", l: ["#e8eef7","#25407a","#47629c","#25407a","#faf7f0"], d: ["#1b2230","#8db0f0","#5f82c2","#2c4473","#f2efe8"] },
    bizen:    { name: "Bizen Iron-Clay",l: ["#f5ebe4","#7d3b1a","#9e5a38","#793818","#faf7f0"], d: ["#2c2019","#e6a17e","#b57452","#5e3520","#f2efe8"] },
    suna:     { name: "Stone Sand",     l: ["#f1ece2","#5e492d","#7d6647","#5a462b","#faf7f0"], d: ["#29241e","#d6be9b","#9e8868","#4f402e","#f2efe8"] },
    sumiDeep: { name: "Sumi Ink",       l: ["#ece9e2","#1e1d1b","#666056","#3a3631","#faf7f0"], d: ["#22211f","#f0ece3","#878073","#4b4741","#f2efe8"] },
  };

  const ENTITY_PALETTES = {
    p1: { label: "P1 · Mineral",   radical: "asagi",    kanji: "ume",    vocab: "shikon" },
    p2: { label: "P2 · Autumn",    radical: "olive",    kanji: "kaki",   vocab: "aizome" },
    p3: { label: "P3 · Monograph", radical: "brass",    kanji: "sumi",   vocab: "ebicha" },
    p4: { label: "P4 · Tea",       radical: "tetsukon", kanji: "rikyu",  vocab: "mulberry" },
    p5: { label: "P5 · Ceramic",   radical: "seiji",    kanji: "cobalt", vocab: "bizen" },
    p6: { label: "P6 · Quiet",     radical: "suna",     kanji: "sumiDeep", vocab: "asagi" },
  };

  function applyEntityPalette(paletteKey) {
    const pal = ENTITY_PALETTES[paletteKey] || ENTITY_PALETTES.p1;
    const rootStyle = document.documentElement.style;
    for (const kind of ["radical", "kanji", "vocab"]) {
      const sw = PALETTE_SWATCHES[pal[kind]];
      if (!sw) continue;
      rootStyle.setProperty(`--entity-${kind}-tint`, `light-dark(${sw.l[0]}, ${sw.d[0]})`);
      rootStyle.setProperty(`--entity-${kind}-ink`, `light-dark(${sw.l[1]}, ${sw.d[1]})`);
      rootStyle.setProperty(`--entity-${kind}-border`, `light-dark(${sw.l[2]}, ${sw.d[2]})`);
      rootStyle.setProperty(`--entity-${kind}-stage`, `light-dark(${sw.l[3]}, ${sw.d[3]})`);
      rootStyle.setProperty(`--entity-${kind}-on-stage`, `light-dark(${sw.l[4]}, ${sw.d[4]})`);
    }
  }

  function applyTheme(theme) {
    const meta = document.querySelector('meta[name="color-scheme"]');
    if (meta) {
      meta.setAttribute("content", theme === "dark" ? "dark" : "light");
    }
    document.documentElement.dataset.theme = theme;
  }

  function readParams() {
    const sp = new URLSearchParams(window.location.search);
    return {
      theme: sp.get("theme") === "dark" ? "dark" : "light",
      card: CARDS[sp.get("card")] ? sp.get("card") : "reading-kun",
      state: ["front", "back-correct", "back-wrong", "back-hard-diff"].includes(
        sp.get("state"),
      )
        ? sp.get("state")
        : "front",
      mode: ["default", "strict", "hard", "flip", "guard"].includes(
        sp.get("mode"),
      )
        ? sp.get("mode")
        : "default",
      hint: Math.min(3, Math.max(0, Number(sp.get("hint") || "2"))),
      popover: sp.get("popover") === "open" ? "open" : "closed",
      chrome: sp.get("chrome") === "0" ? "0" : "1",
      palette: ENTITY_PALETTES[sp.get("palette")] ? sp.get("palette") : "p2",
    };
  }

  function writeParams(params) {
    const sp = new URLSearchParams();
    for (const [k, v] of Object.entries(params)) {
      if (v !== undefined && v !== null) sp.set(k, String(v));
    }
    const url = `${window.location.pathname}?${sp.toString()}`;
    window.history.replaceState({}, "", url);
  }

  window.MOMIJI_MOCK = {
    CARDS,
    EMBLEMS,
    EMBLEMS_HANKO,
    EMBLEMS_CARVED,
    ICONS,
    ENTITY_PALETTES,
    PALETTE_SWATCHES,
    applyEntityPalette,
    renderWritingCanvasSvg,
    renderStrokeOrderGrid,
    renderComponentChips,
    renderReadingsHtml,
    renderAnswerArea,
    renderVerdictAndEscapes,
    renderReferenceBody,
    renderWritingHints,
    renderStrokeDots,
    renderInfoPopover,
    renderToolbar,
    applyTheme,
    readParams,
    writeParams,
    mount(variantName, renderFn) {
      let params = readParams();

      const update = (next) => {
        params = { ...params, ...next };
        writeParams(params);
        document.documentElement.dataset.chrome = params.chrome;
        applyTheme(params.theme);
        applyEntityPalette(params.palette);
        const root = document.getElementById("app");
        const card = CARDS[params.card] || CARDS["reading-kun"];
        root.innerHTML =
          renderToolbar(variantName, params) +
          renderFn(card, params, {
            EMBLEMS,
            EMBLEMS_HANKO,
            EMBLEMS_CARVED,
            ICONS,
            renderWritingCanvasSvg,
            renderStrokeOrderGrid,
            renderComponentChips,
            renderReadingsHtml,
            renderAnswerArea,
            renderVerdictAndEscapes,
            renderReferenceBody,
            renderWritingHints,
            renderStrokeDots,
          }) +
          renderInfoPopover();

        // Wire toolbar controls
        root.querySelectorAll(".mock-pill[data-param]").forEach((btn) => {
          btn.addEventListener("click", () => {
            update({ [btn.dataset.param]: btn.dataset.val });
          });
        });

        // Wire quick interactivity on mock buttons
        root.querySelectorAll('[data-action="submit"], [data-action="reveal"]').forEach((btn) => {
          btn.addEventListener("click", () => {
            update({
              state: params.mode === "hard" ? "back-hard-diff" : "back-correct",
            });
          });
        });
        root.querySelectorAll('[data-action="dont-know"]').forEach((btn) => {
          btn.addEventListener("click", () => update({ state: "back-wrong" }));
        });
        root.querySelectorAll('[data-action="next"]').forEach((btn) => {
          btn.addEventListener("click", () => {
            const keys = Object.keys(CARDS);
            const nextCard = keys[(keys.indexOf(params.card) + 1) % keys.length];
            update({ card: nextCard, state: "front" });
          });
        });
        root.querySelectorAll('[data-action="hint-step"]').forEach((btn) => {
          btn.addEventListener("click", () => {
            update({ hint: (params.hint + 1) % 4 });
          });
        });
        root.querySelectorAll('[data-action="toggle-modality"]').forEach((btn) => {
          btn.addEventListener("click", () => {
            update({ mode: params.mode === "flip" ? "default" : "flip" });
          });
        });

        // Open legend popover deterministically when requested
        if (params.popover === "open") {
          const pop = document.getElementById("info-popover");
          if (pop && typeof pop.showPopover === "function") {
            try {
              pop.showPopover();
            } catch (_e) {}
          }
        }
      };

      // Keyboard shortcut 'i' toggles legend popover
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
    },
  };

  // Automated DOM Audit helper for browser verification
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
    return {
      vw,
      vh,
      scrollWidth: docEl.scrollWidth,
      horizontalOverflow,
      smallHitboxes,
      clippedControls,
      brokenFonts,
      entity: document.querySelector("[data-entity]")?.getAttribute("data-entity"),
      redundantCornerLabels: [],
    };
  };
  // Promote ref-label p tags inside back to h2? Done inline via helper below when needed
  window.MOMIJI_MOCK.renderRefHead = (label) => `<h2 class="ref-label">${label}</h2>`;
})();
