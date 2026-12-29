(function () {
  "use strict";

  const M = window.MOMIJI_SRS_MOCK;
  if (!M) return;

  const init = M.getInitialParams();
  const el = M.el;
  const icon = M.icon;

  // Deep clone mutable demo state so interactions stay local to Variant C
  const state = {
    surface: ["dashboard", "prelesson", "intro", "review"].includes(init.surface)
      ? init.surface
      : "dashboard",
    theme: init.theme === "dark" ? "dark" : "light",
    deckView: Boolean(init.deckView),
    deckEnrolled: true,

    // Surface 1 deck rows
    decks: M.ENROLLED_DECKS.map((d) => ({
      enrollment: {
        ...d.enrollment,
        enabledCardTypes: [...d.enrollment.enabledCardTypes],
        effectiveCardTypes: [...d.enrollment.effectiveCardTypes]
      },
      coverage: { ...d.coverage }
    })),

    // Surface 2 pre-lesson triage & picker
    budget: M.DEFAULT_SETTINGS.defaultLessonFacetBudget,
    savedBudget: M.DEFAULT_SETTINGS.defaultLessonFacetBudget,
    pickerMode: Boolean(init.picker),
    includeLocked: Boolean(init.includeLocked),
    pickerQuery: "",
    pickerKind: "all",
    focusIndex: 0,
    decisions: {}, // entryId -> "learn" | "known" | "skip"
    history: [], // [{ entryId, prev }]
    bypassed: {}, // entryId -> boolean

    // Surface 3 monograph intro & learn-check
    introEntryId: M.INTRO_ENTRIES.some((e) => e.entryId === init.introEntry)
      ? init.introEntry
      : M.INTRO_ENTRIES[0].entryId,
    introPhase: init.introPhase === "quiz"
      ? "quiz"
      : init.introPhase === "ready"
        ? "ready"
        : "intro",
    visitedIntro: new Set([
      M.INTRO_ENTRIES.some((e) => e.entryId === init.introEntry)
        ? init.introEntry
        : M.INTRO_ENTRIES[0].entryId
    ]),
    addedSynonyms: {}, // entryId -> string[]
    quizChecked: false,
    quizAnswer: "",

    // Surface 4 review
    reviewState: M.REVIEW_SCENARIOS[init.reviewState] ? init.reviewState : "typed-correct",
    showGradeTuning: Boolean(init.showTuning),
    flipFourButtons: Boolean(init.flip4),
    delayActive: true,
    selectedRating: null, // overrides autoRating when user picks in tray
    synonymAdded: false,
    flipRevealed: true
  };

  const appRoot = document.getElementById("vc-app");
  const contextBar = document.getElementById("vc-context-controls");
  const toastEl = document.getElementById("vc-toast");
  let toastTimer = null;
  let sectionObserver = null;

  function showToast(msg) {
    toastEl.textContent = msg;
    toastEl.hidden = false;
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => {
      toastEl.hidden = true;
    }, 2400);
  }

  const unenrollDialog = M.createUnenrollDialog((deckItem, suspendUnique) => {
    const title = deckItem.enrollment.accessible
      ? deckItem.enrollment.title
      : "Revoked shared deck";
    showToast(
      "Un-enrolled “" + title + "”" +
      (suspendUnique ? " · suspended " + deckItem.coverage.uniqueActiveCardCount + " unique cards" : " · kept learned cards")
    );
  });
  document.body.appendChild(unenrollDialog.element);

  function syncToolbar() {
    document.body.dataset.surface = state.surface;
    document.querySelectorAll("[data-vc-surface]").forEach((btn) => {
      btn.setAttribute("aria-pressed", btn.dataset.vcSurface === state.surface ? "true" : "false");
    });
    document.querySelectorAll("[data-vc-theme]").forEach((btn) => {
      btn.setAttribute("aria-pressed", btn.dataset.vcTheme === state.theme ? "true" : "false");
    });

    contextBar.textContent = "";
    const makePill = (label, active, onClick) =>
      el("button", {
        type: "button",
        class: "mock-pill",
        "aria-pressed": active ? "true" : "false",
        onClick
      }, label);

    if (state.surface === "dashboard") {
      contextBar.append(
        el("span", { class: "mock-toolbar-label" }, "View"),
        makePill("Queue Ledger", !state.deckView, () => { state.deckView = false; render(); }),
        makePill("Deck Page", state.deckView, () => { state.deckView = true; render(); })
      );
    } else if (state.surface === "prelesson") {
      contextBar.append(
        el("span", { class: "mock-toolbar-label" }, "Mode"),
        makePill("Auto-batch", !state.pickerMode, () => { state.pickerMode = false; render(); }),
        makePill("Picker", state.pickerMode, () => { state.pickerMode = true; render(); }),
        makePill("Include locked", state.includeLocked, () => { state.includeLocked = !state.includeLocked; render(); })
      );
    } else if (state.surface === "intro") {
      contextBar.append(el("span", { class: "mock-toolbar-label" }, "Queue"));
      M.INTRO_ENTRIES.forEach((it) => {
        const label = it.payload.character || it.payload.displayForm;
        contextBar.append(
          makePill(label, state.introPhase === "intro" && state.introEntryId === it.entryId, () => {
            state.introPhase = "intro";
            state.introEntryId = it.entryId;
            state.visitedIntro.add(it.entryId);
            render();
          })
        );
      });
      contextBar.append(
        makePill("Ready?", state.introPhase === "ready", () => {
          state.introPhase = "ready";
          render();
        }),
        makePill("Quiz", state.introPhase === "quiz", () => {
          state.introPhase = "quiz";
          render();
        })
      );
    } else if (state.surface === "review") {
      contextBar.append(el("span", { class: "mock-toolbar-label" }, "Card"));
      Object.values(M.REVIEW_SCENARIOS).forEach((sc) => {
        contextBar.append(
          makePill(
            sc.id === "typed-correct" ? "Pass"
              : sc.id === "typed-wrong" ? "Wrong"
              : sc.id === "writing-misses" ? "Writing"
              : "Flip",
            state.reviewState === sc.id,
            () => {
              state.reviewState = sc.id;
              state.selectedRating = null;
              state.synonymAdded = false;
              state.delayActive = Boolean(sc.mistakeDelayActive);
              state.flipRevealed = true;
              render();
            }
          )
        );
      });
      if (state.reviewState === "typed-wrong") {
        contextBar.append(
          makePill(state.delayActive ? "Delay: On" : "Delay: Off", state.delayActive, () => {
            state.delayActive = !state.delayActive;
            render();
          })
        );
      }
      contextBar.append(
        makePill("Tuning", state.showGradeTuning, () => {
          state.showGradeTuning = !state.showGradeTuning;
          render();
        }),
        makePill("Flip 4-btn", state.flipFourButtons, () => {
          state.flipFourButtons = !state.flipFourButtons;
          render();
        })
      );
    }
  }

  function renderAppHeader() {
    const isStudy = state.surface === "dashboard";
    const isLessons = state.surface === "prelesson" || state.surface === "intro";
    const isReview = state.surface === "review";

    return el("header", { class: "srs-app-header" },
      el("div", { class: "srs-app-header-inner" },
        el("a", {
          class: "srs-brand",
          href: "#dashboard",
          onClick: (e) => {
            e.preventDefault();
            state.surface = "dashboard";
            state.deckView = false;
            render();
          }
        },
          icon("momiji-mark", "srs-brand-icon"),
          "Momiji",
          el("span", { class: "brand-kanji", lang: "ja" }, "紅葉")
        ),
        el("nav", { class: "mode-tabs", "aria-label": "Primary navigation" },
          el("a", {
            href: "#dashboard",
            class: "mode-tab",
            "aria-current": isStudy ? "page" : undefined,
            onClick: (e) => { e.preventDefault(); state.surface = "dashboard"; state.deckView = false; render(); }
          }, "Study"),
          el("a", {
            href: "#lessons",
            class: "mode-tab",
            "aria-current": isLessons ? "page" : undefined,
            onClick: (e) => { e.preventDefault(); state.surface = "prelesson"; render(); }
          }, "Lessons"),
          el("a", {
            href: "#review",
            class: "mode-tab",
            "aria-current": isReview ? "page" : undefined,
            onClick: (e) => { e.preventDefault(); state.surface = "review"; render(); }
          }, "Review")
        )
      )
    );
  }

  function renderCoverageBar(cov) {
    const total = Math.max(1, cov.totalEntries || 1);
    const knownPct = (cov.knownEntries / total) * 100;
    const learnPct = ((cov.learnedEntries + cov.inProgressEntries) / total) * 100;
    const suspPct = (cov.suspendedEntries / total) * 100;
    return el("div", { class: "srs-cov-bar", role: "img", "aria-label": cov.knownEntries + " known, " + (cov.learnedEntries + cov.inProgressEntries) + " learned, " + cov.newEntries + " new of " + cov.totalEntries + " entries" },
      knownPct > 0 ? el("span", { class: "srs-cov-seg", dataset: { kind: "known" }, style: "inline-size:" + knownPct.toFixed(1) + "%" }) : null,
      learnPct > 0 ? el("span", { class: "srs-cov-seg", dataset: { kind: "learning" }, style: "inline-size:" + learnPct.toFixed(1) + "%" }) : null,
      suspPct > 0 ? el("span", { class: "srs-cov-seg", dataset: { kind: "suspended" }, style: "inline-size:" + suspPct.toFixed(1) + "%" }) : null
    );
  }

  // =========================================================================
  // Surface 1 — Dashboard Command Strip + Enrolled Deck Coverage Matrix
  // =========================================================================
  function renderDashboard() {
    const g = M.GLOBAL_SUMMARY;
    const activePreview = g.activeLessonPreview;

    if (state.deckView) {
      return renderDeckPage();
    }

    const cmdStrip = el("section", { class: "vc-cmd-strip", "aria-label": "Study command strip" },
      el("div", { class: "vc-cmd-actions" },
        el("button", {
          type: "button",
          class: "btn btn-primary btn-sm",
          onClick: () => { state.surface = "review"; render(); }
        }, "Review", el("span", { class: "vc-cmd-btn-count" }, String(g.dueReviewsCount)), icon("arrow-right", "icon-sm")),
        el("button", {
          type: "button",
          class: "btn btn-secondary btn-sm",
          onClick: () => { state.surface = "prelesson"; render(); }
        }, "Learn", el("span", { class: "vc-cmd-btn-count" }, String(g.availableLessonsCount))),
        activePreview ? el("button", {
          type: "button",
          class: "vc-cmd-resume",
          onClick: () => {
            state.surface = "intro";
            state.introPhase = "intro";
            state.introEntryId = "kan_mei";
            render();
          }
        },
          icon("play", "icon-sm"),
          "Resume active (" + activePreview.clearedCards + "/" + activePreview.totalCards + ")"
        ) : null
      ),
      el("div", { class: "vc-cmd-meta" },
        el("span", null, "Next " + g.nextReviewDueAt),
        el("span", { class: "vc-cmd-dot", "aria-hidden": "true" }, "·"),
        el("span", null, g.reviewsTodayCount + " today")
      )
    );

    const matrix = el("div", { class: "vc-matrix", role: "region", "aria-label": "Enrolled deck coverage matrix" },
      el("div", { class: "vc-matrix-head", "aria-hidden": "true" },
        el("span", null, "Deck"),
        el("span", null, "Coverage"),
        el("span", null, "Card Facets"),
        el("span", null, "Cap"),
        el("span", null, "")
      )
    );

    state.decks.forEach((item) => {
      const en = item.enrollment;
      const cov = item.coverage;
      const isRevoked = !en.accessible;
      const statusChip = isRevoked
        ? el("span", { class: "srs-chip srs-chip-warn" }, icon("alert", "icon-sm"), "Revoked")
        : en.status === "paused"
          ? el("span", { class: "srs-chip" }, icon("pause", "icon-sm"), "Paused")
          : el("span", { class: "srs-chip srs-chip-success" }, "Active");

      const facetStrip = el("div", { class: "vc-facet-strip", role: "group", "aria-label": "Toggle card types for " + (isRevoked ? "revoked deck" : en.title) });
      M.CARD_TYPE_ORDER.forEach((typeKey) => {
        const meta = M.CARD_TYPE_META[typeKey];
        const active = en.effectiveCardTypes.includes(typeKey);
        facetStrip.appendChild(
          el("button", {
            type: "button",
            class: "vc-facet-btn",
            dataset: { entity: meta.entity },
            "aria-pressed": active ? "true" : "false",
            "aria-label": meta.label + " (" + (active ? "on" : "off") + ")",
            disabled: isRevoked,
            onClick: () => {
              const set = new Set(en.effectiveCardTypes);
              if (set.has(typeKey)) {
                if (set.size === 1) {
                  showToast("Keep at least one active facet enabled.");
                  return;
                }
                set.delete(typeKey);
              } else {
                set.add(typeKey);
              }
              en.overrideCardTypes = true;
              en.effectiveCardTypes = M.CARD_TYPE_ORDER.filter((k) => set.has(k));
              en.enabledCardTypes = [...en.effectiveCardTypes];
              render();
              showToast(en.title + " · " + meta.label + (set.has(typeKey) ? " ON" : " OFF"));
            }
          }, meta.short)
        );
      });

      const capText = cov.dailyNewFacetsLimit === null
        ? "∞"
        : cov.dailyNewFacetsUsed + "/" + cov.dailyNewFacetsLimit;

      const row = el("article", {
        class: "vc-matrix-row",
        dataset: { status: en.status, revoked: isRevoked ? "true" : "false" }
      },
        el("div", { class: "vc-cell-deck" },
          el("div", { class: "vc-deck-title-line" },
            el("span", { class: isRevoked ? "vc-deck-title vc-deck-title-muted" : "vc-deck-title" },
              isRevoked ? "Revoked shared deck" : en.title
            ),
            statusChip
          ),
          el("p", { class: "vc-deck-sub" },
            isRevoked
              ? cov.uniqueActiveCardCount + " personal cards retained"
              : cov.dueReviewFacets + " due · " + cov.newFacets + " new"
          )
        ),
        el("div", { class: "vc-cell-cov" },
          renderCoverageBar(cov),
          el("div", { class: "vc-cov-numbers" },
            el("span", null, el("strong", { class: "vc-cov-num-strong" }, String(cov.knownEntries)), " known"),
            el("span", null, el("strong", { class: "vc-cov-num-strong" }, String(cov.learnedEntries + cov.inProgressEntries)), " learned"),
            el("span", null, el("strong", { class: "vc-cov-num-strong" }, String(cov.newEntries)), " new")
          )
        ),
        el("div", { class: "vc-cell-facets" },
          facetStrip
        ),
        el("div", { class: "vc-cell-cap" }, capText),
        el("div", { class: "vc-cell-act" },
          el("button", {
            type: "button",
            class: "btn btn-danger-ghost btn-sm vc-unenroll-btn",
            "aria-label": "Un-enroll " + (isRevoked ? "revoked shared deck" : en.title),
            onClick: () => unenrollDialog.open(item)
          }, icon("trash", "icon-sm"), "Un-enroll")
        )
      );
      matrix.appendChild(row);
    });

    const main = el("main", { class: "vc-main" },
      el("div", { class: "vc-heading-row" },
        el("h1", { class: "srs-page-title" }, "Study Ledger"),
        el("p", { class: "vc-submeta" },
          g.totalLearnedCards + " learned · " + g.knownCards + " known · " + g.suspendedCards + " suspended"
        )
      ),
      cmdStrip,
      el("section", { class: "vc-section", "aria-labelledby": "vc-matrix-heading" },
        el("div", { class: "vc-heading-row" },
          el("h2", { id: "vc-matrix-heading", class: "srs-section-title" }, "Enrolled Deck Coverage Matrix"),
          el("div", { class: "vc-legend-row" },
            el("span", { class: "vc-legend-item" }, el("span", { class: "vc-legend-swatch", dataset: { kind: "known" } }), "Known"),
            el("span", { class: "vc-legend-item" }, el("span", { class: "vc-legend-swatch", dataset: { kind: "learning" } }), "Learned"),
            el("span", { class: "vc-legend-item" }, el("span", { class: "vc-legend-swatch", dataset: { kind: "suspended" } }), "Suspended"),
            el("span", { class: "vc-legend-item" }, el("span", { class: "vc-legend-swatch" }), "New")
          )
        ),
        matrix,
        el("p", { class: "vc-facet-key", "aria-label": "Facet abbreviation key" },
          M.CARD_TYPE_ORDER.map((k) => {
            const m = M.CARD_TYPE_META[k];
            return el("span", { class: "vc-facet-key-item" },
              el("span", { class: "vc-facet-key-code" }, m.short),
              m.label
            );
          })
        )
      )
    );

    return [renderAppHeader(), main];
  }

  function renderDeckPage() {
    const deck = state.decks[0];
    const cov = deck.coverage;
    const en = deck.enrollment;
    const sampleEntries = M.LESSON_POOL.slice(0, 5);

    const banner = el("section", { class: "vc-deck-banner", "aria-label": "Deck enrollment and launch controls" },
      el("div", { class: "vc-deck-banner-top" },
        el("div", null,
          el("h1", { class: "srs-page-title" }, en.title),
          el("p", { class: "vc-submeta" },
            state.deckEnrolled ? "Enrolled" : "Not enrolled"
          )
        ),
        el("div", { class: "vc-deck-banner-actions" },
          state.deckEnrolled
            ? [
                el("button", { type: "button", class: "btn btn-primary btn-sm", onClick: () => { state.surface = "review"; render(); } }, "Review this deck", icon("arrow-right", "icon-sm")),
                el("button", { type: "button", class: "btn btn-secondary btn-sm", onClick: () => { state.surface = "prelesson"; render(); } }, "Learn this deck"),
                el("button", { type: "button", class: "btn btn-ghost btn-sm", onClick: () => showToast("Practice mode launches an ungraded cram session.") }, "Practice deck"),
                el("button", { type: "button", class: "btn btn-danger btn-sm", onClick: () => unenrollDialog.open(deck) }, icon("trash", "icon-sm"), "Un-enroll")
              ]
            : [
                el("button", { type: "button", class: "btn btn-primary btn-sm", onClick: () => { state.deckEnrolled = true; render(); showToast("Enrolled in " + en.title); } }, icon("plus", "icon-sm"), "Enroll deck"),
                el("button", { type: "button", class: "btn btn-secondary btn-sm", onClick: () => showToast("Practice mode previews this deck without SRS.") }, "Practice deck")
              ]
        )
      ),
      renderCoverageBar(cov),
      el("div", { class: "vc-deck-stats" },
        el("div", { class: "vc-stat-cell" }, el("span", { class: "vc-stat-val" }, String(cov.dueReviewFacets)), el("span", { class: "vc-stat-lbl" }, "Due facets")),
        el("div", { class: "vc-stat-cell" }, el("span", { class: "vc-stat-val" }, String(cov.newFacets)), el("span", { class: "vc-stat-lbl" }, "New facets")),
        el("div", { class: "vc-stat-cell" }, el("span", { class: "vc-stat-val" }, cov.knownEntries + "/" + cov.totalEntries), el("span", { class: "vc-stat-lbl" }, "Known entries")),
        el("div", { class: "vc-stat-cell" }, el("span", { class: "vc-stat-val" }, cov.dailyNewFacetsUsed + "/" + cov.dailyNewFacetsLimit), el("span", { class: "vc-stat-lbl" }, "Daily cap used"))
      )
    );

    const ledger = el("div", { class: "vc-entry-ledger" });
    sampleEntries.forEach((entry) => {
      ledger.appendChild(
        el("div", { class: "vc-entry-row", dataset: { entity: entry.entryKind } },
          el("span", { class: "srs-specimen-sm", dataset: { entity: entry.entryKind }, lang: "ja" }, entry.display),
          el("div", { class: "vc-entry-main" },
            el("span", { class: "vc-entry-meaning" }, entry.primaryMeaning),
            el("div", { class: "vc-entry-meta" },
              entry.facets.map((f) =>
                el("span", { class: "srs-chip srs-chip-entity", dataset: { entity: M.CARD_TYPE_META[f.cardType].entity } },
                  M.CARD_TYPE_META[f.cardType].short
                )
              )
            )
          ),
          el("button", {
            type: "button",
            class: "btn btn-ghost btn-sm",
            onClick: () => {
              state.surface = "intro";
              state.introPhase = "intro";
              state.introEntryId = M.INTRO_ENTRIES.some((i) => i.entryId === entry.entryId) ? entry.entryId : "kan_mei";
              render();
            }
          }, "Inspect")
        )
      );
    });

    const main = el("main", { class: "vc-main vc-main-narrow" },
      banner,
      el("section", { class: "vc-section" },
        el("h2", { class: "srs-section-title" }, "Deck Entry Index"),
        ledger
      )
    );

    return [renderAppHeader("Deck view preview"), main];
  }

  // =========================================================================
  // Surface 2 — Proportional Facet-Block Budget Meter + Focus Card-Stack
  // =========================================================================
  function computePackedBatch() {
    const packed = [];
    let used = 0;
    const pool = state.pickerMode
      ? [...M.LESSON_POOL, ...M.LOCKED_ENTRIES.filter((e) => state.bypassed[e.entryId])]
      : M.LESSON_POOL;

    for (const entry of pool) {
      const dec = state.decisions[entry.entryId];
      if (dec === "known" || dec === "skip") continue;
      if (state.pickerMode && state.bypassed[entry.entryId] === false && entry.locked) continue;
      const cost = entry.facets.length;
      if (used + cost <= state.budget) {
        packed.push(entry);
        used += cost;
      }
    }
    return { packed, used, free: Math.max(0, state.budget - used) };
  }

  function triageEntry(entryId, decision) {
    const prev = state.decisions[entryId] || null;
    state.history.push({ entryId, prev });
    state.decisions[entryId] = decision;
    const nextIdx = M.LESSON_POOL.findIndex((e, i) => i > state.focusIndex && !state.decisions[e.entryId]);
    if (nextIdx !== -1) state.focusIndex = nextIdx;
    else if (state.focusIndex < M.LESSON_POOL.length - 1) state.focusIndex += 1;
    render();
  }

  function undoTriage() {
    const last = state.history.pop();
    if (!last) return;
    if (last.prev) state.decisions[last.entryId] = last.prev;
    else delete state.decisions[last.entryId];
    const idx = M.LESSON_POOL.findIndex((e) => e.entryId === last.entryId);
    if (idx !== -1) state.focusIndex = idx;
    render();
  }

  function renderPreLesson() {
    const { packed, used, free } = computePackedBatch();

    const meterTrack = el("div", {
      class: "vc-meter-track",
      role: "img",
      "aria-label": used + " of " + state.budget + " facets packed across " + packed.length + " entries"
    });
    const meterChips = el("div", { class: "vc-meter-chips", "aria-label": "Packed entries breakdown" });
    packed.forEach((entry) => {
      const count = entry.facets.length;
      meterTrack.appendChild(
        el("div", {
          class: "vc-meter-seg",
          dataset: { entity: entry.entryKind },
          style: "flex:" + count + " 1 0%",
          title: entry.display + " · " + count + " facet" + (count === 1 ? "" : "s")
        })
      );
      meterChips.appendChild(
        el("span", { class: "vc-meter-chip", dataset: { entity: entry.entryKind } },
          el("span", { class: "vc-meter-chip-glyph", lang: "ja" }, entry.display),
          el("span", null, "· " + count)
        )
      );
    });
    if (free > 0) {
      meterTrack.appendChild(
        el("div", {
          class: "vc-meter-free",
          style: "flex:" + free + " 1 0%"
        })
      );
      meterChips.appendChild(
        el("span", { class: "vc-meter-chip-free" }, free + " free")
      );
    }

    const budgetPanel = el("section", { class: "vc-budget-panel", "aria-label": "Lesson facet budget meter" },
      el("div", { class: "vc-budget-top" },
        el("div", { class: "vc-budget-title" },
          el("span", { class: "vc-budget-ratio" }, used + " / " + state.budget + " facets"),
          el("span", { class: "srs-muted" }, packed.length + " whole entries packed")
        ),
        el("div", { class: "vc-budget-controls" },
          el("div", { class: "btn-strip", role: "group", "aria-label": "Batch selection mode" },
            el("button", {
              type: "button",
              class: "btn-strip-item",
              "aria-pressed": !state.pickerMode ? "true" : "false",
              onClick: () => { state.pickerMode = false; render(); }
            }, "Auto-batch"),
            el("button", {
              type: "button",
              class: "btn-strip-item",
              "aria-pressed": state.pickerMode ? "true" : "false",
              onClick: () => { state.pickerMode = true; render(); }
            }, "Picker")
          ),
          el("div", { class: "vc-stepper", role: "group", "aria-label": "Facet budget" },
            el("button", {
              type: "button",
              class: "vc-stepper-btn",
              "aria-label": "Decrease budget",
              disabled: state.budget <= 4,
              onClick: () => { state.budget = Math.max(4, state.budget - 1); render(); }
            }, icon("minus", "icon-sm")),
            el("span", { class: "vc-stepper-val" }, String(state.budget)),
            el("button", {
              type: "button",
              class: "vc-stepper-btn",
              "aria-label": "Increase budget",
              disabled: state.budget >= 20,
              onClick: () => { state.budget = Math.min(20, state.budget + 1); render(); }
            }, icon("plus", "icon-sm"))
          ),
          el("button", {
            type: "button",
            class: "btn btn-ghost btn-sm",
            disabled: state.budget === state.savedBudget,
            onClick: () => {
              state.savedBudget = state.budget;
              render();
              showToast("Saved default lesson budget: " + state.savedBudget + " facets");
            }
          }, state.budget === state.savedBudget ? "Saved" : "Save as default")
        )
      ),
      meterTrack,
      meterChips
    );

    const bodySection = state.pickerMode ? renderPickerMatrix() : renderFocusTriage(packed);

    const launchBar = el("div", { class: "vc-launch-bar" },
      el("button", {
        type: "button",
        class: "btn btn-primary btn-sm",
        disabled: packed.length === 0,
        onClick: () => {
          state.surface = "intro";
          state.introPhase = "intro";
          state.introEntryId = "kan_mei";
          render();
        }
      }, "Launch Lesson (" + packed.length + " entries · " + used + " facets)", icon("arrow-right", "icon-sm"))
    );

    const main = el("main", { class: "vc-main vc-main-narrow" },
      el("div", { class: "vc-heading-row" },
        el("h1", { class: "srs-page-title" }, "Prepare Lesson Batch")
      ),
      budgetPanel,
      bodySection,
      launchBar
    );

    return [renderAppHeader(), main];
  }

  function renderFocusTriage(packed) {
    const entry = M.LESSON_POOL[state.focusIndex] || M.LESSON_POOL[0];
    const currentDec = state.decisions[entry.entryId] || null;
    const hankoName = "entity-" + entry.entryKind + "-hanko";

    const stack = el("section", { class: "vc-stack-stage", "aria-label": "Focused candidate triage card" },
      el("article", { class: "vc-stack-layer", dataset: { entity: entry.entryKind } },
        el("div", { class: "vc-triage-cap" },
          el("div", { class: "vc-triage-cap-top" },
            el("span", { style: "display:inline-flex;align-items:center;gap:0.4rem" },
              icon(hankoName, "entity-hanko-flat"),
              (state.focusIndex + 1) + " / " + M.LESSON_POOL.length
            ),
            el("span", null, entry.facets.length + " facet" + (entry.facets.length === 1 ? "" : "s"))
          ),
          el("div", { class: "vc-triage-glyph", lang: "ja", dataset: { vocab: entry.entryKind === "vocab" ? "true" : "false" } }, entry.display),
          el("p", { class: "vc-triage-meaning" }, entry.primaryMeaning),
          el("div", { class: "vc-triage-facets" },
            entry.facets.map((f) =>
              el("span", { class: "srs-chip srs-chip-entity", dataset: { entity: M.CARD_TYPE_META[f.cardType].entity } },
                M.CARD_TYPE_META[f.cardType].label
              )
            ),
            entry.coveredByIdenticalKanji
              ? el("span", { class: "srs-chip" }, "Identical kanji covered")
              : null
          )
        ),
        el("div", { class: "vc-triage-bar", role: "group", "aria-label": "Triage actions" },
          el("button", {
            type: "button",
            class: "vc-triage-btn",
            "aria-pressed": currentDec === "learn" ? "true" : "false",
            onClick: () => triageEntry(entry.entryId, "learn")
          }, el("span", { class: "kbd-pill" }, "L"), "Learn"),
          el("button", {
            type: "button",
            class: "vc-triage-btn",
            "aria-pressed": currentDec === "known" ? "true" : "false",
            onClick: () => triageEntry(entry.entryId, "known")
          }, el("span", { class: "kbd-pill" }, "K"), "Already know"),
          el("button", {
            type: "button",
            class: "vc-triage-btn",
            "aria-pressed": currentDec === "skip" ? "true" : "false",
            onClick: () => triageEntry(entry.entryId, "skip")
          }, el("span", { class: "kbd-pill" }, "S"), "Skip")
        ),
        el("div", { class: "vc-triage-foot", style: "justify-content:flex-end" },
          el("button", {
            type: "button",
            class: "btn btn-ghost btn-sm",
            disabled: state.history.length === 0,
            onClick: undoTriage
          }, icon("undo", "icon-sm"), "Undo")
        )
      )
    );

    const queue = el("section", { class: "vc-queue-strip", "aria-label": "Upcoming candidate queue" },
      el("h2", { class: "srs-sub-title" }, "Queue"),
      el("div", { class: "vc-queue-list" },
        M.LESSON_POOL.map((item, idx) => {
          const dec = state.decisions[item.entryId];
          const inBatch = packed.some((p) => p.entryId === item.entryId);
          const statusTxt = dec === "known" ? "Already know"
            : dec === "skip" ? "Skipped"
            : inBatch ? "Packed · " + item.facets.length + "f"
            : "Queued · " + item.facets.length + "f";
          return el("button", {
            type: "button",
            class: "vc-queue-item",
            dataset: { entity: item.entryKind, decision: dec || "" },
            "aria-current": idx === state.focusIndex ? "true" : "false",
            onClick: () => { state.focusIndex = idx; render(); }
          },
            el("span", { class: "srs-specimen-xs", dataset: { entity: item.entryKind }, lang: "ja" }, item.display),
            el("span", { class: "vc-queue-text" },
              el("span", { class: "vc-queue-name" }, item.primaryMeaning),
              el("span", { class: "vc-queue-state" }, statusTxt)
            )
          );
        })
      )
    );

    return el("div", { class: "vc-section" }, stack, queue);
  }

  function renderPickerMatrix() {
    const q = state.pickerQuery.trim().toLowerCase();
    const basePool = state.includeLocked
      ? [...M.LESSON_POOL, ...M.LOCKED_ENTRIES]
      : M.LESSON_POOL;
    const filtered = basePool.filter((e) => {
      if (state.pickerKind !== "all" && e.entryKind !== state.pickerKind) return false;
      if (!q) return true;
      return e.display.toLowerCase().includes(q) || e.primaryMeaning.toLowerCase().includes(q);
    });

    const toolbar = el("div", { class: "vc-picker-toolbar" },
      el("div", { class: "vc-cmd-actions" },
        el("input", {
          type: "search",
          class: "srs-input vc-picker-search",
          placeholder: "Filter glyph or meaning…",
          value: state.pickerQuery,
          "aria-label": "Filter lesson candidates",
          onInput: (ev) => {
            state.pickerQuery = ev.target.value;
            render();
            const inp = document.querySelector(".vc-picker-search");
            if (inp) {
              inp.focus();
              inp.setSelectionRange(state.pickerQuery.length, state.pickerQuery.length);
            }
          }
        }),
        el("div", { class: "btn-strip", role: "group", "aria-label": "Filter by entity kind" },
          ["all", "radical", "kanji", "vocab"].map((k) =>
            el("button", {
              type: "button",
              class: "btn-strip-item",
              "aria-pressed": state.pickerKind === k ? "true" : "false",
              onClick: () => { state.pickerKind = k; render(); }
            }, k === "all" ? "All" : k[0].toUpperCase() + k.slice(1))
          )
        )
      ),
      el("button", {
        type: "button",
        class: "btn btn-secondary btn-sm",
        "aria-pressed": state.includeLocked ? "true" : "false",
        onClick: () => { state.includeLocked = !state.includeLocked; render(); }
      }, icon("lock", "icon-sm"), state.includeLocked ? "Locked shown" : "Include locked")
    );

    const list = el("div", { class: "vc-picker-list" });
    filtered.forEach((entry) => {
      const dec = state.decisions[entry.entryId];
      const bypassed = Boolean(state.bypassed[entry.entryId]);
      const prereqs = entry.missingPrerequisites && entry.missingPrerequisites.length > 0
        ? el("div", { class: "vc-prereq-list" },
            entry.missingPrerequisites.map((pr) => {
              if (pr.reason === "below_stability") {
                const pct = Math.min(100, (pr.currentStability / pr.requiredStability) * 100);
                return el("span", { class: "vc-prereq-pill" },
                  el("span", { lang: "ja" }, pr.display),
                  el("span", { class: "vc-stab-bar", "aria-hidden": "true" },
                    el("span", { class: "vc-stab-fill", style: "inline-size:" + pct.toFixed(0) + "%" })
                  ),
                  pr.currentStability.toFixed(1) + "d / " + pr.requiredStability.toFixed(1) + "d"
                );
              }
              return el("span", { class: "vc-prereq-pill" },
                icon("lock", "icon-sm"),
                el("span", { lang: "ja" }, pr.display),
                "unlearned"
              );
            })
          )
        : null;

      list.appendChild(
        el("div", { class: "vc-picker-row", dataset: { entity: entry.entryKind, locked: entry.locked && !bypassed ? "true" : "false" } },
          el("span", { class: "srs-specimen-sm", dataset: { entity: entry.entryKind }, lang: "ja" }, entry.display),
          el("div", { class: "vc-picker-info" },
            el("div", { class: "vc-picker-title-line" },
              el("strong", null, entry.primaryMeaning),
              el("span", { class: "srs-mono", style: "font-size:0.75rem;color:var(--color-text-secondary)" }, entry.facets.length + "f"),
              entry.locked && !bypassed ? el("span", { class: "srs-chip" }, icon("lock", "icon-sm"), "Locked") : null,
              bypassed ? el("span", { class: "srs-chip vc-chip-primary" }, icon("unlock", "icon-sm"), "Bypassed") : null
            ),
            prereqs
          ),
          el("div", { class: "vc-picker-action" },
            entry.locked
              ? el("button", {
                  type: "button",
                  class: "btn btn-secondary btn-sm",
                  "aria-pressed": bypassed ? "true" : "false",
                  onClick: () => { state.bypassed[entry.entryId] = !bypassed; render(); }
                }, icon("unlock", "icon-sm"), bypassed ? "Re-lock" : "Bypass lock")
              : el("button", {
                  type: "button",
                  class: "btn btn-secondary btn-sm",
                  "aria-pressed": dec !== "skip" && dec !== "known" ? "true" : "false",
                  onClick: () => {
                    state.decisions[entry.entryId] = dec === "skip" ? "learn" : "skip";
                    render();
                  }
                }, dec === "skip" ? "Add back" : "Included")
          )
        )
      );
    });

    return el("section", { class: "vc-section" }, toolbar, list);
  }

  // =========================================================================
  // Surface 3 — Interleaved Open Monograph Scroll + Sticky Left Outline Rail
  // =========================================================================
  function goToIntroIndex(idx) {
    const entries = M.INTRO_ENTRIES;
    if (idx < 0) return;
    if (idx >= entries.length) {
      state.introPhase = "ready";
      render();
      window.scrollTo({ top: 0, behavior: "smooth" });
      return;
    }
    const target = entries[idx];
    state.introPhase = "intro";
    state.introEntryId = target.entryId;
    state.visitedIntro.add(target.entryId);
    render();
    window.scrollTo({ top: 0, behavior: "smooth" });
  }

  function buildIntroRail(activeEntryId, anchors, isQuizSlot) {
    const entries = M.INTRO_ENTRIES;
    return el("nav", { class: "vc-outline-rail", "aria-label": "Lesson queue and outline" },
      el("div", { class: "vc-rail-items", role: "group", "aria-label": "Interleaved lesson queue" },
        entries.map((it, idx) => {
          const isCurrent = !isQuizSlot && it.entryId === activeEntryId;
          const seen = state.visitedIntro.has(it.entryId);
          return el("button", {
            type: "button",
            class: "vc-rail-item-btn",
            dataset: { entity: it.entryKind },
            "aria-current": isCurrent ? "true" : "false",
            onClick: () => goToIntroIndex(idx)
          },
            icon("entity-" + it.entryKind + "-seal-sm", "entity-seal-sm"),
            el("span", { lang: "ja" }, it.payload.character || it.payload.displayForm),
            seen && !isCurrent
              ? el("span", { class: "vc-rail-visited", "aria-label": "visited" }, icon("check", "icon-sm"))
              : null
          );
        }),
        el("button", {
          type: "button",
          class: "vc-rail-item-btn vc-rail-item-btn-quiz",
          "aria-current": isQuizSlot ? "true" : "false",
          onClick: () => {
            state.introPhase = "ready";
            render();
            window.scrollTo({ top: 0, behavior: "smooth" });
          }
        },
          icon("check", "icon-sm"),
          "Quiz"
        )
      ),
      anchors && anchors.length > 0 ? el("hr", { class: "vc-rail-divider", "aria-hidden": "true" }) : null,
      anchors && anchors.length > 0
        ? el("div", { class: "vc-rail-group" },
            anchors.map((a, idx) =>
              el("a", {
                href: "#" + a.id,
                class: "vc-rail-anchor",
                dataset: { anchor: a.id },
                "aria-current": idx === 0 ? "location" : "false"
              }, a.label)
            )
          )
        : null
    );
  }

  function renderIntro() {
    if (state.introPhase === "quiz") {
      return renderLearnCheckQuiz();
    }
    if (state.introPhase === "ready") {
      return renderIntroReadySlide();
    }

    const entries = M.INTRO_ENTRIES;
    let entryIdx = entries.findIndex((e) => e.entryId === state.introEntryId);
    if (entryIdx === -1) entryIdx = 0;
    const entry = entries[entryIdx];
    state.visitedIntro.add(entry.entryId);

    const p = entry.payload;
    const isKanji = p.entryKind === "kanji";
    const isVocab = p.entryKind === "vocab";
    const isRadical = p.entryKind === "radical";

    const anchors = [
      { id: "sec-specimen", label: "Specimen" },
      { id: "sec-meaning", label: "Components & Meaning" }
    ];
    if (p.readings || p.readingMnemonic || p.primaryReading) {
      anchors.push({ id: "sec-reading", label: "Reading" });
    }
    if (isKanji && p.strokePaths) {
      anchors.push({ id: "sec-strokes", label: "Strokes & Vocab" });
    }

    const rail = buildIntroRail(entry.entryId, anchors, false);

    const mono = el("article", { class: "vc-monograph", dataset: { entity: p.entryKind } });

    // 1. Specimen & Meanings (drop duplicate primaryReading chip beside <ruby> hero)
    const specimenSec = el("section", { id: "sec-specimen", class: "vc-mono-section" },
      el("div", { class: "vc-specimen-card", dataset: { entity: p.entryKind } },
        el("div", { class: "vc-specimen-header", dataset: { entity: p.entryKind } },
          el("div", { class: "vc-specimen-glyph", lang: "ja", dataset: { vocab: isVocab ? "true" : "false" } },
            isVocab && p.furiganaSegments
              ? M.renderFurigana(p.furiganaSegments)
              : (p.character || p.displayForm)
          ),
          el("div", { class: "vc-specimen-body" },
            el("div", { class: "vc-chip-row" },
              icon("entity-" + p.entryKind + "-hanko", "entity-hanko-flat"),
              isVocab && !p.furiganaSegments && p.primaryReading
                ? el("span", { class: "srs-chip", lang: "ja" }, p.primaryReading)
                : null
            ),
            el("h1", { class: "vc-specimen-meaning" },
              (p.meanings.find((m) => m.isPrimary) || p.meanings[0]).text
            ),
            el("p", { class: "srs-muted" },
              "Also: " + p.meanings.filter((m) => !m.isPrimary).map((m) => m.text).join(", ")
            )
          )
        )
      )
    );
    mono.appendChild(specimenSec);

    // 2. Components & Meaning
    mono.appendChild(el("hr", { class: "srs-divider" }));
    const compSec = el("section", { id: "sec-meaning", class: "vc-mono-section" },
      el("h2", { class: "srs-section-title" }, "Components & Meaning")
    );
    if (isKanji && Array.isArray(p.components)) {
      compSec.appendChild(
        el("div", { class: "vc-component-grid" },
          p.components.map((c) =>
            el("div", { class: "vc-comp-card", dataset: { entity: c.kind } },
              el("span", { class: "vc-comp-char", lang: "ja" }, c.character),
              el("div", { class: "vc-comp-meta" },
                el("span", { class: "vc-comp-name" }, c.displayName),
                el("span", { class: "vc-comp-role", style: "display:inline-flex;align-items:center;gap:0.25rem" },
                  c.position === "hen" ? icon("position-hen", "icon-sm") : icon("position-tsukuri", "icon-sm"),
                  c.position
                )
              )
            )
          ),
          p.phoneticExample
            ? el("span", { class: "srs-chip srs-chip-phonetic" },
                icon("rikusho-phonetic", "icon-sm"),
                "Phonetic cue: ",
                el("strong", { lang: "ja" }, p.phoneticExample.character),
                " → ",
                el("strong", { lang: "ja" }, p.phoneticExample.targetKanji)
              )
            : null
        )
      );
    } else if (isVocab && Array.isArray(p.kanji)) {
      compSec.appendChild(
        el("div", { class: "vc-component-grid" },
          p.kanji.map((k) =>
            el("div", { class: "vc-comp-card", dataset: { entity: "kanji" } },
              el("span", { class: "vc-comp-char", lang: "ja" }, k.character),
              el("div", { class: "vc-comp-meta" },
                el("span", { class: "vc-comp-name" }, k.primaryMeaning),
                el("span", { class: "vc-comp-role" }, "kanji")
              )
            )
          )
        )
      );
    } else if (isRadical && p.originKanji) {
      compSec.appendChild(
        el("div", { class: "vc-chip-row" },
          el("span", { class: "srs-chip srs-chip-entity", dataset: { entity: "kanji" } },
            "Origin kanji: ", el("strong", { lang: "ja" }, p.originKanji.character), " · " + p.originKanji.primaryMeaning
          ),
          p.positions && p.positions.includes("hen")
            ? el("span", { class: "srs-chip" }, icon("position-hen", "icon-sm"), "hen position")
            : null
        )
      );
    }
    compSec.appendChild(M.renderRichDoc(p.meaningMnemonic));
    mono.appendChild(compSec);

    // 3. Reading section
    if (p.readings || p.readingMnemonic || (isVocab && p.kanjiReadingHints)) {
      mono.appendChild(el("hr", { class: "srs-divider" }));
      const readSec = el("section", { id: "sec-reading", class: "vc-mono-section" },
        el("h2", { class: "srs-section-title" }, "Reading")
      );
      if (isKanji && Array.isArray(p.readings)) {
        const formatReadingType = (t) =>
          t === "on" ? "On’yomi"
            : t === "kun" ? "Kun’yomi"
            : t === "nanori" ? "Nanori"
            : t === "vocab" ? "Vocab"
            : t;
        const tbl = el("table", { class: "vc-reading-table" },
          el("thead", null, el("tr", null, el("th", null, "Type"), el("th", null, "Reading"), el("th", null, "Status"))),
          el("tbody", null,
            p.readings.map((r) =>
              el("tr", null,
                el("td", null, formatReadingType(r.type)),
                el("td", { class: "vc-ja-cell", lang: "ja" }, r.reading + (r.okurigana || "")),
                el("td", null,
                  r.isPrimary
                    ? el("span", { class: "srs-chip vc-chip-primary" }, "Primary")
                    : r.isJoyo ? el("span", { class: "srs-chip" }, "Jōyō") : el("span", { class: "srs-chip" }, "Name")
                )
              )
            )
          )
        );
        readSec.appendChild(el("div", { class: "vc-table-wrap" }, tbl));
      }
      if (isVocab && Array.isArray(p.kanjiReadingHints)) {
        const formatReadingType = (t) =>
          t === "on" ? "On’yomi"
            : t === "kun" ? "Kun’yomi"
            : t === "nanori" ? "Nanori"
            : t === "vocab" ? "Vocab"
            : t;
        const tbl = el("table", { class: "vc-reading-table" },
          el("thead", null, el("tr", null, el("th", null, "Kanji"), el("th", null, "In word"), el("th", null, "Type"), el("th", null, "Source"))),
          el("tbody", null,
            p.kanjiReadingHints.map((h) =>
              el("tr", null,
                el("td", { class: "vc-ja-cell", lang: "ja" }, h.kanjiCharacter),
                el("td", { class: "vc-ja-cell", lang: "ja" }, h.readingKana),
                el("td", null, formatReadingType(h.readingType)),
                el("td", null,
                  h.isIrregular
                    ? el("span", { class: "srs-chip srs-chip-warn" }, "Irregular")
                    : el("span", { class: "srs-chip srs-chip-success" }, "Reused")
                )
              )
            )
          )
        );
        readSec.appendChild(el("div", { class: "vc-table-wrap" }, tbl));
      }
      if (p.readingMnemonic) readSec.appendChild(M.renderRichDoc(p.readingMnemonic));
      mono.appendChild(readSec);
    }

    // 4. Strokes & Vocab (Kanji)
    if (isKanji && Array.isArray(p.strokePaths)) {
      mono.appendChild(el("hr", { class: "srs-divider" }));
      const strokeSec = el("section", { id: "sec-strokes", class: "vc-mono-section" },
        el("h2", { class: "srs-section-title" }, "Strokes & Vocab"),
        M.createGuidedTrace(p.strokePaths, p.character, 0)
      );
      if (Array.isArray(p.attachedVocab) && p.attachedVocab.length > 0) {
        const vt = el("table", { class: "vc-reading-table" },
          el("thead", null, el("tr", null, el("th", null, "Vocab"), el("th", null, "Reading"), el("th", null, "Kanji reading"), el("th", null, "Note"))),
          el("tbody", null,
            p.attachedVocab.map((v) => {
              const hr = (v.readings || [])[0];
              return el("tr", null,
                el("td", { class: "vc-ja-cell", lang: "ja" }, v.displayForm),
                el("td", { lang: "ja" }, v.primaryReading),
                el("td", { class: "srs-mono", lang: "ja" }, hr ? hr.readingKana + " (" + hr.readingType + ")" : "—"),
                el("td", null,
                  hr && hr.isIrregular
                    ? el("span", { class: "srs-chip srs-chip-warn" }, "Irregular")
                    : el("span", { class: "srs-chip srs-chip-success" }, "Reused")
                )
              );
            })
          )
        );
        strokeSec.appendChild(el("div", { class: "vc-table-wrap" }, vt));
      }
      mono.appendChild(strokeSec);
    }

    // 5. Deck note
    if (p.deckNote) {
      mono.appendChild(el("hr", { class: "srs-divider" }));
      mono.appendChild(
        el("aside", { class: "vc-note-box", "aria-label": "Deck note" },
          el("h2", { class: "srs-sub-title" }, "Deck note"),
          M.renderRichDoc(p.deckNote)
        )
      );
    }

    // 6. Natural forward queue navigation (Next → glides across interleaved entries -> Quiz)
    const nextEntry = entries[entryIdx + 1] || null;

    mono.appendChild(el("hr", { class: "srs-divider" }));
    mono.appendChild(
      el("footer", { class: "vc-step-footer", "aria-label": "Lesson queue navigation" },
        el("span", { class: "vc-step-meta" }, (entryIdx + 1) + " / " + entries.length),
        el("div", { class: "vc-step-actions" },
          entryIdx > 0
            ? el("button", {
                type: "button",
                class: "btn btn-ghost btn-sm",
                onClick: () => goToIntroIndex(entryIdx - 1)
              }, icon("arrow-left", "icon-sm"), "Back")
            : null,
          el("button", {
            type: "button",
            class: "btn btn-primary",
            onClick: () => goToIntroIndex(entryIdx + 1)
          }, nextEntry ? "Next" : "Ready for Quiz", icon("arrow-right", "icon-sm"))
        )
      )
    );

    const main = el("main", { class: "vc-main vc-main-narrow" },
      el("div", { class: "vc-mono-layout" }, rail, mono)
    );

    queueMicrotask(wireOutlineObserver);
    return [renderAppHeader(), main];
  }

  function renderIntroReadySlide() {
    const entries = M.INTRO_ENTRIES;
    const lastEntry = entries[entries.length - 1];
    const lastLabel = lastEntry.payload.character || lastEntry.payload.displayForm;
    const totalCards = M.QUIZ_PREVIEW.progress.totalCards;

    const rail = buildIntroRail(null, [], true);

    const readyCard = el("section", { class: "vc-ready-card", "aria-labelledby": "vc-ready-title" },
      el("h1", { id: "vc-ready-title", class: "srs-page-title" }, "Ready for the quiz?"),
      el("p", { class: "srs-muted" }, totalCards + " cards · " + entries.length + " items"),
      el("div", { class: "vc-chip-row" },
        entries.map((it) =>
          el("span", { class: "srs-chip srs-chip-entity", dataset: { entity: it.entryKind } },
            icon("entity-" + it.entryKind + "-seal-sm", "entity-seal-sm"),
            el("span", { lang: "ja" }, it.payload.character || it.payload.displayForm)
          )
        )
      ),
      el("div", { class: "vc-ready-actions" },
        el("button", {
          type: "button",
          class: "btn btn-primary",
          onClick: () => {
            state.introPhase = "quiz";
            state.quizChecked = false;
            render();
          }
        }, "Start Quiz", icon("arrow-right", "icon-sm")),
        el("button", {
          type: "button",
          class: "btn btn-ghost",
          onClick: () => goToIntroIndex(entries.length - 1)
        }, icon("arrow-left", "icon-sm"), "Back to " + lastLabel)
      )
    );

    const main = el("main", { class: "vc-main vc-main-narrow" },
      el("div", { class: "vc-mono-layout" }, rail, readyCard)
    );

    return [renderAppHeader(), main];
  }

  function wireOutlineObserver() {
    if (sectionObserver) {
      sectionObserver.disconnect();
      sectionObserver = null;
    }
    const anchors = Array.from(document.querySelectorAll(".vc-rail-anchor"));
    if (!anchors.length || !("IntersectionObserver" in window)) return;
    const map = new Map(anchors.map((a) => [a.dataset.anchor, a]));
    const sections = anchors.map((a) => document.getElementById(a.dataset.anchor)).filter(Boolean);
    sectionObserver = new IntersectionObserver((entries) => {
      for (const e of entries) {
        if (e.isIntersecting) {
          anchors.forEach((a) => a.setAttribute("aria-current", "false"));
          const match = map.get(e.target.id);
          if (match) match.setAttribute("aria-current", "location");
          break;
        }
      }
    }, { rootMargin: "-20% 0px -65% 0px", threshold: 0.05 });
    sections.forEach((s) => sectionObserver.observe(s));
  }

  function renderLearnCheckQuiz() {
    const q = M.QUIZ_PREVIEW;
    const card = q.currentCard;
    const prog = q.progress;

    const inputEl = el("input", {
      type: "text",
      class: "srs-input",
      placeholder: card.placeholder,
      value: state.quizAnswer,
      "aria-label": "Reading answer",
      onInput: (e) => { state.quizAnswer = e.target.value; }
    });

    const wrap = el("main", { class: "vc-main vc-main-narrow" },
      el("div", { class: "vc-quiz-wrap" },
        el("div", { class: "vc-heading-row" },
          el("h1", { class: "srs-page-title" }, "Learn-Check Quiz"),
          el("button", {
            type: "button",
            class: "btn btn-ghost btn-sm",
            onClick: () => { state.introPhase = "ready"; render(); }
          }, icon("arrow-left", "icon-sm"), "Back to queue")
        ),
        el("div", { class: "vc-quiz-stats" },
          el("span", null, prog.clearedCards + " / " + prog.totalCards + " cleared")
        ),
        el("article", { class: "srs-card", dataset: { entity: card.entryKind } },
          el("div", { class: "srs-cap" },
            el("div", { class: "srs-cap-top" },
              icon("entity-" + card.entryKind + "-hanko", "entity-hanko-flat"),
              el("span", { class: "srs-prompt-cue" }, card.promptCue)
            ),
            el("div", { class: "srs-hero", dataset: { kind: "single" }, lang: "ja" }, card.display),
            el("div", { class: "srs-cap-meta" })
          ),
          el("div", { class: "srs-desk" },
            el("form", {
              class: "vc-quiz-input-row",
              onSubmit: (ev) => {
                ev.preventDefault();
                state.quizChecked = true;
                render();
              }
            },
              inputEl,
              el("button", { type: "submit", class: "btn btn-primary" }, "Check")
            ),
            state.quizChecked
              ? el("div", { class: "vc-note-box" },
                  el("p", { class: "srs-muted" },
                    el("strong", null, "Hint: "), card.hint
                  )
                )
              : null,
            el("div", { class: "vc-chip-row" },
              el("span", { class: "srs-muted" }, "Up next:"),
              q.upcomingCards.map((u) =>
                el("span", { class: "srs-chip srs-chip-entity", dataset: { entity: u.entryKind } },
                  el("span", { lang: "ja" }, u.display), " · " + u.label
                )
              )
            )
          )
        )
      )
    );

    return [renderAppHeader(), wrap];
  }

  // =========================================================================
  // Surface 4 — SRS Review (Locked Variant D + Minimalist Split-Commit Control)
  // =========================================================================
  function renderReview() {
    const sc = M.REVIEW_SCENARIOS[state.reviewState] || M.REVIEW_SCENARIOS["typed-correct"];
    const activeRating = state.selectedRating || sc.autoRating || "good";
    const activePreview = sc.intervalPreviews[activeRating];
    const isDelayed = sc.id === "typed-wrong" && state.delayActive;
    const isFlip = sc.modality === "flip";

    const topbar = el("header", { class: "srs-topbar" },
      el("a", {
        href: "#dashboard",
        class: "btn-icon",
        "aria-label": "Back to Study Ledger",
        onClick: (e) => {
          e.preventDefault();
          state.surface = "dashboard";
          render();
        }
      }, icon("home", "icon-sm")),
      el("span", { class: "srs-topbar-progress" }, "14 / 38"),
      el("button", {
        type: "button",
        class: "btn-icon",
        "aria-label": "Toggle rating tuning",
        onClick: () => { state.showGradeTuning = !state.showGradeTuning; render(); }
      }, icon("sliders", "icon-sm"))
    );

    // Stationary Variant D cap (clean: no raw telemetry or modality pills)
    const heroNode = sc.heroRuby
      ? M.renderFurigana(sc.heroRuby)
      : sc.heroDisplay;

    const cap = el("div", { class: "srs-cap", dataset: { entity: sc.entryKind } },
      el("div", { class: "srs-cap-top" },
        icon("entity-" + sc.entryKind + "-hanko", "entity-hanko-flat"),
        el("span", { class: "srs-prompt-cue" }, sc.promptCue)
      ),
      el("div", { class: "srs-hero", dataset: { kind: sc.heroKind }, lang: "ja" }, heroNode),
      el("div", { class: "srs-cap-meta" })
    );

    let middleControls = [];
    let deskEscapeRow = null;
    if (isFlip) {
      middleControls.push(renderFlipControls(sc));
    } else {
      const verdictLabel = sc.settledOutcome === "correct"
        ? el("span", { class: "vc-verdict-status" }, icon("check", "icon-sm"), "Correct")
        : el("span", { class: "vc-verdict-status" }, icon("x-circle", "icon-sm"), "Incorrect");

      const diffNodes = sc.diff
        ? el("ul", { class: "srs-diff-list", "aria-label": "Answer diff" },
            sc.diff.map((d) =>
              el("li", { class: "srs-diff-chip", dataset: { diff: d.status } }, d.text)
            )
          )
        : sc.settledOutcome === "incorrect" && sc.typedValue
          ? el("span", { class: "vc-verdict-typed" }, "Typed: “" + sc.typedValue + "”")
          : null;

      const missBadge = sc.summaryBadge
        ? el("span", { class: "srs-chip" }, icon("pencil", "icon-sm"), sc.summaryBadge)
        : null;

      const markIncorrectInline = sc.settledOutcome === "correct"
        ? el("button", {
            type: "button",
            class: "btn btn-ghost btn-sm",
            onClick: () => {
              state.selectedRating = "again";
              render();
              showToast("Marked incorrect · switched to Again");
            }
          }, "Mark incorrect")
        : null;

      const capRating = activeRating[0].toUpperCase() + activeRating.slice(1);
      const commitBtn = el("button", {
        type: "button",
        class: "vc-commit-main",
        dataset: { delay: isDelayed ? "true" : "false" },
        disabled: isDelayed,
        "aria-label": isDelayed
          ? "Mistake delay active before committing"
          : "Commit " + capRating + " (" + activePreview.label + ")",
        onClick: () => {
          showToast("Committed " + capRating + " · next in " + activePreview.label);
        }
      },
        isDelayed
          ? [
              "Reviewing…",
              el("span", { class: "vc-commit-interval" }, "1.5s"),
              el("span", { class: "vc-delay-sweep", "aria-hidden": "true" })
            ]
          : [
              capRating + " · ",
              el("span", { class: "vc-commit-interval" }, activePreview.label),
              el("span", { "aria-hidden": "true" }, "↵")
            ]
      );

      const tuneBtn = el("button", {
        type: "button",
        class: "vc-commit-tune",
        "aria-expanded": state.showGradeTuning ? "true" : "false",
        "aria-controls": "vc-tuning-tray",
        "aria-label": "Toggle rating tuning (T)",
        onClick: () => {
          state.showGradeTuning = !state.showGradeTuning;
          render();
        }
      }, "Tune", icon("chevron-down", "icon-sm"));

      const verdictBar = el("div", { class: "vc-verdict-bar", dataset: { outcome: sc.settledOutcome } },
        el("div", { class: "vc-verdict-info" }, verdictLabel, diffNodes, missBadge, markIncorrectInline),
        el("div", { class: "vc-split-commit", role: "group", "aria-label": "Commit review grade" },
          commitBtn,
          tuneBtn
        )
      );

      // Wrong-answer recovery actions live at the top of .srs-desk above .srs-divider-inset (no 4th strip!)
      if (sc.settledOutcome === "incorrect") {
        deskEscapeRow = el("div", { class: "vc-desk-escape", role: "group", "aria-label": "Override or add synonym" },
          el("button", {
            type: "button",
            class: "btn btn-secondary btn-sm",
            onClick: () => {
              state.selectedRating = "good";
              state.delayActive = false;
              render();
              showToast("Marked correct · switched to Good");
            }
          }, icon("undo", "icon-sm"), "Mark correct / Undo"),
          sc.synonymCandidate
            ? el("button", {
                type: "button",
                class: "token-suggest-btn",
                disabled: state.synonymAdded,
                onClick: () => {
                  state.synonymAdded = true;
                  render();
                  showToast("Added “" + sc.synonymCandidate + "” as deck synonym");
                }
              },
                state.synonymAdded ? icon("check", "icon-sm") : icon("plus", "icon-sm"),
                state.synonymAdded
                  ? "Added “" + sc.synonymCandidate + "”"
                  : "Add synonym"
              )
            : null
        );
      }

      const writingHasMisses = sc.modality === "writing" && sc.missCount > 0;
      const fsrsButtons = el("div", { class: "fsrs-strip", role: "group", "aria-label": "Optional FSRS rating tuning" },
        ["again", "hard", "good", "easy"].map((r, idx) => {
          const pv = sc.intervalPreviews[r];
          const label = r[0].toUpperCase() + r.slice(1);
          const blocked = writingHasMisses && r === "easy";
          return el("button", {
            type: "button",
            class: "fsrs-btn",
            disabled: blocked,
            title: blocked ? "Writing completed with misses cannot be rated Easy" : undefined,
            dataset: { pressed: activeRating === r ? "true" : "false" },
            onClick: () => {
              state.selectedRating = r;
              state.delayActive = false;
              render();
              showToast("Rating set to " + label + " (" + pv.label + ")");
            }
          },
            el("span", { class: "fsrs-title-row" },
              el("span", { class: "kbd-pill" }, String(idx + 1)),
              label
            ),
            el("span", { class: "fsrs-interval" }, blocked ? "capped" : pv.label)
          );
        })
      );

      const tray = el("div", {
        id: "vc-tuning-tray",
        class: "vc-tuning-collapse",
        dataset: { open: state.showGradeTuning ? "true" : "false" },
        "aria-hidden": state.showGradeTuning ? "false" : "true"
      },
        el("div", { class: "vc-tuning-inner" },
          el("div", { class: "vc-tuning-pad" }, fsrsButtons)
        )
      );

      middleControls.push(verdictBar, tray);
    }

    // Desk reference columns
    const leftCol = el("div", { class: "srs-desk-col" },
      el("div", null,
        el("p", { class: "srs-answer-primary" }, sc.primaryAnswer),
        sc.secondaryAnswers && sc.secondaryAnswers.length > 0
          ? el("p", { class: "srs-muted" }, "Also: " + sc.secondaryAnswers.join(" · "))
          : null
      ),
      sc.readings && sc.readings.length > 0
        ? el("div", { class: "srs-ref-chips" },
            sc.readings.map((r) =>
              el("span", { class: "srs-chip", lang: "ja" }, r.type + ": " + r.value)
            )
          )
        : null,
      sc.strokePaths ? M.createStrokeOrderStrip(sc.strokePaths, sc.heroDisplay) : null
    );

    const rightCol = el("div", { class: "srs-desk-col" },
      sc.components && sc.components.length > 0
        ? el("div", { class: "srs-ref-chips" },
            sc.components.map((c) =>
              el("span", { class: "srs-chip srs-chip-entity", dataset: { entity: c.kind } },
                el("strong", { lang: "ja" }, c.char), " " + c.name
              )
            )
          )
        : null,
      el("p", { class: "prose", style: "margin:0;font-size:0.9375rem;line-height:1.55" }, sc.mnemonic),
      sc.deckNote ? el("p", { class: "srs-muted" }, sc.deckNote) : null
    );

    const card = el("article", { class: "srs-card", dataset: { entity: sc.entryKind } },
      cap,
      ...middleControls,
      el("div", { class: "srs-desk" },
        deskEscapeRow,
        deskEscapeRow ? el("hr", { class: "srs-divider srs-divider-inset" }) : null,
        el("div", { class: "srs-desk-grid" }, leftCol, rightCol)
      )
    );

    return el("div", { class: "srs-study-shell" },
      topbar,
      el("main", { class: "srs-study-stage" }, card)
    );
  }

  function renderFlipControls(sc) {
    if (state.flipFourButtons) {
      return el("div", { class: "vc-flip-bar" },
        el("div", { class: "fsrs-strip", role: "group", "aria-label": "Self-grade rating" },
          ["again", "hard", "good", "easy"].map((r, idx) => {
            const pv = sc.intervalPreviews[r];
            const label = r[0].toUpperCase() + r.slice(1);
            return el("button", {
              type: "button",
              class: "fsrs-btn",
              onClick: () => showToast("Flip graded: " + label + " (" + pv.label + ")")
            },
              el("span", { class: "fsrs-title-row" },
                el("span", { class: "kbd-pill" }, String(idx + 1)),
                label
              ),
              el("span", { class: "fsrs-interval" }, pv.label)
            );
          })
        )
      );
    }

    return el("div", { class: "vc-flip-bar" },
      el("div", { class: "vc-flip-two", role: "group", "aria-label": "Self-grade rating" },
        el("button", {
          type: "button",
          class: "btn btn-secondary vc-flip-btn",
          onClick: () => showToast("Missed it · scheduled in " + sc.intervalPreviews.again.label)
        },
          el("span", null, "Missed it"),
          el("span", { class: "fsrs-interval" }, sc.intervalPreviews.again.label)
        ),
        el("button", {
          type: "button",
          class: "btn btn-primary vc-flip-btn",
          onClick: () => showToast("Got it · scheduled in " + sc.intervalPreviews.good.label)
        },
          el("span", null, "Got it"),
          el("span", { class: "fsrs-interval" }, sc.intervalPreviews.good.label)
        )
      )
    );
  }

  // =========================================================================
  // Master Render & Events
  // =========================================================================
  function render() {
    syncToolbar();
    appRoot.textContent = "";
    const out = state.surface === "dashboard"
      ? renderDashboard()
      : state.surface === "prelesson"
        ? renderPreLesson()
        : state.surface === "intro"
          ? renderIntro()
          : renderReview();

    if (Array.isArray(out)) out.forEach((n) => n && appRoot.appendChild(n));
    else if (out) appRoot.appendChild(out);
  }

  document.querySelectorAll("[data-vc-surface]").forEach((btn) => {
    btn.addEventListener("click", () => {
      state.surface = btn.dataset.vcSurface;
      render();
    });
  });

  document.querySelectorAll("[data-vc-theme]").forEach((btn) => {
    btn.addEventListener("click", () => {
      state.theme = btn.dataset.vcTheme;
      M.applyTheme(state.theme);
      syncToolbar();
    });
  });

  document.addEventListener("keydown", (ev) => {
    const tag = (ev.target && ev.target.tagName) || "";
    if (tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT" || ev.metaKey || ev.ctrlKey || ev.altKey) {
      return;
    }
    const key = ev.key.toLowerCase();
    if (state.surface === "dashboard" && !state.deckView) {
      if (key === "r") { ev.preventDefault(); state.surface = "review"; render(); }
      else if (key === "l") { ev.preventDefault(); state.surface = "prelesson"; render(); }
    } else if (state.surface === "prelesson" && !state.pickerMode) {
      const entry = M.LESSON_POOL[state.focusIndex];
      if (!entry) return;
      if (key === "l") { ev.preventDefault(); triageEntry(entry.entryId, "learn"); }
      else if (key === "k") { ev.preventDefault(); triageEntry(entry.entryId, "known"); }
      else if (key === "s") { ev.preventDefault(); triageEntry(entry.entryId, "skip"); }
      else if (key === "z") { ev.preventDefault(); undoTriage(); }
    } else if (state.surface === "intro") {
      if (state.introPhase === "intro") {
        const idx = M.INTRO_ENTRIES.findIndex((e) => e.entryId === state.introEntryId);
        if (ev.key === "ArrowRight") {
          ev.preventDefault();
          goToIntroIndex(idx + 1);
        } else if (ev.key === "ArrowLeft" && idx > 0) {
          ev.preventDefault();
          goToIntroIndex(idx - 1);
        }
      } else if (state.introPhase === "ready") {
        if (ev.key === "ArrowLeft") {
          ev.preventDefault();
          goToIntroIndex(M.INTRO_ENTRIES.length - 1);
        } else if (ev.key === "Enter") {
          ev.preventDefault();
          state.introPhase = "quiz";
          state.quizChecked = false;
          render();
        }
      }
    } else if (state.surface === "review") {
      const sc = M.REVIEW_SCENARIOS[state.reviewState];
      if (key === "t" && sc.modality !== "flip") {
        ev.preventDefault();
        state.showGradeTuning = !state.showGradeTuning;
        render();
      } else if ((state.showGradeTuning || state.flipFourButtons) && ["1", "2", "3", "4"].includes(key)) {
        const ratings = ["again", "hard", "good", "easy"];
        const r = ratings[Number(key) - 1];
        if (sc.modality === "writing" && sc.missCount > 0 && r === "easy") {
          showToast("Writing with misses cannot be rated Easy.");
          return;
        }
        state.selectedRating = r;
        state.delayActive = false;
        render();
        showToast("Rating set to " + r[0].toUpperCase() + r.slice(1));
      } else if (key === "enter" && sc.modality !== "flip" && !(sc.id === "typed-wrong" && state.delayActive)) {
        ev.preventDefault();
        const r = state.selectedRating || sc.autoRating || "good";
        showToast("Committed " + r[0].toUpperCase() + r.slice(1) + " · next in " + sc.intervalPreviews[r].label);
      }
    }
  });

  M.listenThemeMessages((data) => {
    if (data && data.type === "momiji-mock-theme" && (data.theme === "light" || data.theme === "dark")) {
      state.theme = data.theme;
      syncToolbar();
    }
  });

  if (init.dialog && state.surface === "dashboard") {
    queueMicrotask(() => unenrollDialog.open(state.decks[0]));
  }

  render();
})();
