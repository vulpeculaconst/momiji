(function () {
  "use strict";

  const M = window.MOMIJI_SRS_MOCK;
  if (!M) return;

  const { el, icon } = M;
  const init = M.getInitialParams();

  // Deep-clone enrolled decks so interactive toggles mutate mock state cleanly
  const decks = M.ENROLLED_DECKS.map((d) => ({
    enrollment: {
      ...d.enrollment,
      enabledCardTypes: [...d.enrollment.enabledCardTypes],
      effectiveCardTypes: [...d.enrollment.effectiveCardTypes]
    },
    coverage: { ...d.coverage }
  }));

  const state = {
    surface: init.surface,
    theme: init.theme,
    // Surface 1
    deckView: init.deckView,
    selectedDeckId: decks[0].enrollment.rootCollectionId,
    // Surface 2
    batchBudget: M.DEFAULT_SETTINGS.defaultLessonFacetBudget,
    savedDefaultBudget: M.DEFAULT_SETTINGS.defaultLessonFacetBudget,
    pickerMode: init.picker,
    includeLocked: init.includeLocked,
    bypassedLocked: new Set(),
    triaged: [], // { entry, action: "known"|"skip" }
    pickerSelected: new Set(["rad_oto", "kan_mei", "voc_tokei", "voc_momiji"]),
    // Surface 3
    introEntryId: M.INTRO_ENTRIES.some((e) => e.entryId === init.introEntry) ? init.introEntry : M.INTRO_ENTRIES[0].entryId,
    introTabIndex: 0,
    visitedIntro: new Set(),
    introPhase: init.introPhase === "quiz" || init.introPhase === "ready" ? init.introPhase : "intro",
    quizInput: "",
    quizResult: null, // null | "pass" | "fail" | "revealed"
    quizHintOpen: false,
    // Surface 4
    reviewState: init.reviewState || "typed-correct",
    showGradeTuning: init.showTuning,
    flipFourButtons: init.flip4,
    flipRevealed: init.reviewState !== "flip",
    delayActive: true,
    overrideOutcome: null, // null | "correct" | "incorrect"
    synonymAdded: false,
    committedRating: null, // null | { label, interval, key }
    // Global status toast
    toast: null // { text, tone? }
  };

  let unenrollTargetIdx = -1;
  const unenrollDialog = M.createUnenrollDialog((deckItem, suspendUnique) => {
    if (unenrollTargetIdx >= 0 && decks[unenrollTargetIdx]) {
      const removed = decks[unenrollTargetIdx];
      removed.enrollment.status = "paused";
      removed.coverage.enrolled = false;
      removed.coverage.enrollmentStatus = "paused";
      const name = removed.enrollment.accessible ? removed.enrollment.title : "Revoked shared deck";
      setToast(
        suspendUnique
          ? "Un-enrolled " + name + " and suspended " + removed.coverage.uniqueActiveCardCount + " unique cards."
          : "Un-enrolled " + name + " (learned cards kept in queue).",
        "neutral"
      );
      render();
    }
  });

  const dialogMount = document.getElementById("vb-dialog-mount");
  if (dialogMount) dialogMount.appendChild(unenrollDialog.element);

  function setToast(text, tone) {
    state.toast = text ? { text, tone: tone || "neutral" } : null;
  }

  function entityIcon(kind, sizeClass) {
    const map = {
      radical: "entity-radical-seal-sm",
      kanji: "entity-kanji-seal-sm",
      vocab: "entity-vocab-seal-sm"
    };
    return icon(map[kind] || "entity-kanji-seal-sm", sizeClass || "entity-seal-sm");
  }

  function setSurface(surface) {
    state.surface = surface;
    state.toast = null;
    if (surface === "review") {
      state.committedRating = null;
      state.overrideOutcome = null;
      state.delayActive = state.reviewState === "typed-wrong";
      if (state.reviewState === "flip") state.flipRevealed = false;
    }
    render();
    window.scrollTo({ top: 0, behavior: "instant" });
  }

  function renderToast() {
    if (!state.toast) return null;
    return el("div", {
      class: "vb-toast",
      role: "status",
      "aria-live": "polite",
      dataset: { tone: state.toast.tone }
    },
      el("span", null, state.toast.text),
      el("button", {
        type: "button",
        class: "btn-icon",
        "aria-label": "Dismiss notice",
        onClick: () => { setToast(null); render(); }
      }, icon("close", "icon-sm"))
    );
  }

  function buildCoverageBar(cov) {
    const total = Math.max(1, cov.totalEntries);
    const knownPct = (cov.knownEntries / total) * 100;
    const learningPct = ((cov.learnedEntries + cov.inProgressEntries) / total) * 100;
    const suspPct = (cov.suspendedEntries / total) * 100;
    const bar = el("div", { class: "srs-cov-bar", role: "img", "aria-label": cov.knownEntries + " known, " + cov.learnedEntries + " learned, " + cov.newEntries + " new" });
    if (knownPct > 0) {
      const s = el("span", { class: "srs-cov-seg", dataset: { kind: "known" } });
      s.style.inlineSize = knownPct.toFixed(1) + "%";
      bar.appendChild(s);
    }
    if (learningPct > 0) {
      const s = el("span", { class: "srs-cov-seg", dataset: { kind: "learning" } });
      s.style.inlineSize = learningPct.toFixed(1) + "%";
      bar.appendChild(s);
    }
    if (suspPct > 0) {
      const s = el("span", { class: "srs-cov-seg", dataset: { kind: "suspended" } });
      s.style.inlineSize = suspPct.toFixed(1) + "%";
      bar.appendChild(s);
    }
    return bar;
  }

  // =========================================================================
  // Mock Preview Toolbar (auto-hidden under html[data-chrome="0"])
  // =========================================================================
  function renderToolbar() {
    const mount = document.getElementById("vb-toolbar-mount");
    if (!mount) return;
    mount.textContent = "";

    const pill = (label, pressed, onClick) =>
      el("button", {
        type: "button",
        class: "mock-pill",
        "aria-pressed": pressed ? "true" : "false",
        onClick
      }, label);

    mount.append(
      el("div", { class: "mock-toolbar-group", role: "group", "aria-label": "Surface" },
        el("span", { class: "mock-toolbar-label" }, "Surface"),
        pill("Dashboard", state.surface === "dashboard", () => setSurface("dashboard")),
        pill("Pre-Lesson", state.surface === "prelesson", () => setSurface("prelesson")),
        pill("Lesson Intro", state.surface === "intro", () => setSurface("intro")),
        pill("Review", state.surface === "review", () => setSurface("review"))
      ),
      el("span", { class: "vb-toolbar-sep", "aria-hidden": "true" }),
      el("div", { class: "mock-toolbar-group", role: "group", "aria-label": "Theme" },
        el("span", { class: "mock-toolbar-label" }, "Theme"),
        pill("Light", state.theme === "light", () => { state.theme = "light"; M.applyTheme("light"); renderToolbar(); }),
        pill("Dark", state.theme === "dark", () => { state.theme = "dark"; M.applyTheme("dark"); renderToolbar(); })
      ),
      el("span", { class: "vb-toolbar-sep", "aria-hidden": "true" })
    );

    if (state.surface === "dashboard") {
      mount.appendChild(
        el("div", { class: "mock-toolbar-group", role: "group", "aria-label": "Dashboard view" },
          el("span", { class: "mock-toolbar-label" }, "View"),
          pill("Home", !state.deckView, () => { state.deckView = false; render(); }),
          pill("Deck view", state.deckView, () => { state.deckView = true; render(); })
        )
      );
    } else if (state.surface === "prelesson") {
      mount.appendChild(
        el("div", { class: "mock-toolbar-group", role: "group", "aria-label": "Pre-lesson controls" },
          el("span", { class: "mock-toolbar-label" }, "Queue"),
          pill("Picker", state.pickerMode, () => { state.pickerMode = !state.pickerMode; render(); }),
          pill("Locked (" + M.LOCKED_ENTRIES.length + ")", state.includeLocked, () => { state.includeLocked = !state.includeLocked; render(); })
        )
      );
    } else if (state.surface === "intro") {
      mount.appendChild(
        el("div", { class: "mock-toolbar-group", role: "group", "aria-label": "Lesson entry" },
          el("span", { class: "mock-toolbar-label" }, "Queue"),
          ...M.INTRO_ENTRIES.map((item) => {
            const p = item.payload;
            const kindLbl = p.entryKind[0].toUpperCase() + p.entryKind.slice(1);
            const glyph = p.character || p.displayForm;
            return pill(glyph + " " + kindLbl,
              state.introPhase === "intro" && state.introEntryId === item.entryId,
              () => { state.introPhase = "intro"; state.introEntryId = item.entryId; state.introTabIndex = 0; render(); }
            );
          }),
          pill("Ready", state.introPhase === "ready", () => { state.introPhase = "ready"; render(); }),
          pill("Quiz", state.introPhase === "quiz", () => { state.introPhase = "quiz"; render(); })
        )
      );
    } else if (state.surface === "review") {
      mount.appendChild(
        el("div", { class: "mock-toolbar-group", role: "group", "aria-label": "Review scenario" },
          el("span", { class: "mock-toolbar-label" }, "Card"),
          ...Object.values(M.REVIEW_SCENARIOS).map((sc) =>
            pill(sc.id === "typed-correct" ? "Pass" : sc.id === "typed-wrong" ? "Wrong+Delay" : sc.id === "writing-misses" ? "Writing" : "Flip",
              state.reviewState === sc.id,
              () => selectReviewScenario(sc.id)
            )
          ),
          pill("Grade tuning (1–4)", state.showGradeTuning, () => { state.showGradeTuning = !state.showGradeTuning; render(); }),
          pill("4-button self-grade", state.flipFourButtons, () => { state.flipFourButtons = !state.flipFourButtons; render(); })
        )
      );
    }
  }

  function selectReviewScenario(id) {
    state.reviewState = id;
    state.overrideOutcome = null;
    state.committedRating = null;
    state.synonymAdded = false;
    state.delayActive = id === "typed-wrong";
    state.flipRevealed = id !== "flip";
    render();
  }

  // =========================================================================
  // Shared App Header (Surfaces 1–3)
  // =========================================================================
  function renderAppHeader() {
    const navBtn = (label, targetSurface, iconName) =>
      el("button", {
        type: "button",
        class: "mode-tab vb-nav-btn",
        "aria-current": state.surface === targetSurface ? "page" : undefined,
        onClick: () => setSurface(targetSurface)
      }, icon(iconName, "icon-sm"), el("span", null, label));

    return el("header", { class: "srs-app-header" },
      el("div", { class: "srs-app-header-inner" },
        el("a", {
          href: "#dashboard",
          class: "srs-brand",
          onClick: (e) => { e.preventDefault(); state.deckView = false; setSurface("dashboard"); }
        },
          M.icon("momiji-mark", "srs-brand-icon"),
          el("span", null, "Momiji"),
          el("span", { class: "brand-kanji", lang: "ja" }, "紅葉")
        ),
        el("nav", { class: "mode-tabs vb-nav-group", "aria-label": "Study Studio navigation" },
          navBtn("Study", "dashboard", "home"),
          navBtn("Lessons", "prelesson", "layers"),
          navBtn("Review", "review", "play")
        )
      )
    );
  }

  // =========================================================================
  // Surface 1 — Dashboard & Deck View
  // =========================================================================
  function toggleFacetOnDeck(deckItem, facetKey) {
    if (!deckItem.enrollment.accessible) return;
    const set = new Set(deckItem.enrollment.effectiveCardTypes);
    if (set.has(facetKey)) {
      if (set.size <= 1) {
        setToast("At least one card type must remain enabled for this deck.", "neutral");
        render();
        return;
      }
      set.delete(facetKey);
    } else {
      set.add(facetKey);
    }
    const next = M.CARD_TYPE_ORDER.filter((k) => set.has(k));
    deckItem.enrollment.overrideCardTypes = true;
    deckItem.enrollment.enabledCardTypes = next;
    deckItem.enrollment.effectiveCardTypes = next;
  }

  function renderConfigurePopover(deckItem, idx) {
    const enr = deckItem.enrollment;
    const isRevoked = !enr.accessible;
    const popId = "vb-cfg-" + idx;
    const displayTitle = isRevoked ? "Revoked shared deck" : enr.title;

    const facetBtns = M.CARD_TYPE_ORDER.map((fk) => {
      const meta = M.CARD_TYPE_META[fk];
      const on = enr.effectiveCardTypes.includes(fk);
      return el("button", {
        type: "button",
        class: "vb-facet-toggle",
        "aria-pressed": on ? "true" : "false",
        disabled: isRevoked,
        onClick: () => {
          toggleFacetOnDeck(deckItem, fk);
          renderAndReopenPopover(popId);
        }
      },
        el("span", { class: "vb-row" }, entityIcon(meta.entity, "entity-seal-sm"), meta.label),
        el("span", { class: "srs-mono" }, on ? "ON" : "OFF")
      );
    });

    return el("div", {
      id: popId,
      popover: "auto",
      class: "srs-popover vb-cfg-popover vb-pop-" + idx
    },
      el("div", { class: "vb-cfg-inner" },
        el("div", { class: "vb-cfg-head" },
          el("h4", { class: "vb-cfg-title" }, displayTitle),
          el("button", {
            type: "button",
            class: "btn-icon",
            popovertarget: popId,
            popovertargetaction: "hide",
            "aria-label": "Close configure menu"
          }, icon("close", "icon-sm"))
        ),
        el("div", { class: "vb-row-between" },
          el("span", { class: "srs-sub-title" }, "Status"),
          el("div", { class: "btn-strip", role: "group", "aria-label": "Deck status" },
            el("button", {
              type: "button",
              class: "btn-strip-item",
              "aria-pressed": enr.status === "active" ? "true" : "false",
              disabled: isRevoked,
              onClick: () => {
                enr.status = "active";
                deckItem.coverage.enrollmentStatus = "active";
                renderAndReopenPopover(popId);
              }
            }, "Active"),
            el("button", {
              type: "button",
              class: "btn-strip-item",
              "aria-pressed": enr.status === "paused" ? "true" : "false",
              disabled: isRevoked,
              onClick: () => {
                enr.status = "paused";
                deckItem.coverage.enrollmentStatus = "paused";
                renderAndReopenPopover(popId);
              }
            }, "Paused")
          )
        ),
        el("div", { class: "vb-row-between" },
          el("span", { class: "srs-sub-title" }, "Priority"),
          el("div", { class: "vb-stepper-inline" },
            el("button", {
              type: "button",
              class: "btn btn-secondary btn-sm",
              "aria-label": "Raise priority",
              disabled: isRevoked || enr.priority <= 5,
              onClick: () => { enr.priority = Math.max(5, enr.priority - 5); renderAndReopenPopover(popId); }
            }, icon("minus", "icon-sm")),
            el("span", { class: "vb-stepper-val" }, "#" + enr.priority),
            el("button", {
              type: "button",
              class: "btn btn-secondary btn-sm",
              "aria-label": "Lower priority",
              disabled: isRevoked,
              onClick: () => { enr.priority += 5; renderAndReopenPopover(popId); }
            }, icon("plus", "icon-sm"))
          )
        ),
        el("div", { class: "vb-stack-sm" },
          el("span", { class: "srs-sub-title" }, "Enabled card facets"),
          el("div", { class: "vb-cfg-facets" }, ...facetBtns)
        ),
        el("hr", { class: "srs-divider srs-divider-inset" }),
        el("button", {
          type: "button",
          class: "btn btn-danger btn-sm",
          onClick: () => {
            const pop = document.getElementById(popId);
            if (pop && pop.matches(":popover-open")) pop.hidePopover();
            unenrollTargetIdx = idx;
            unenrollDialog.open(deckItem);
          }
        }, icon("trash", "icon-sm"), "Un-enroll")
      )
    );
  }

  function renderAndReopenPopover(popId) {
    render();
    const pop = document.getElementById(popId);
    if (pop && typeof pop.showPopover === "function") {
      try { pop.showPopover(); } catch (_err) { /* ignore if not supported */ }
    }
  }

  function renderDashboardView() {
    const g = M.GLOBAL_SUMMARY;
    const totalDue = Math.max(1, g.dueReviewsCount);
    const lPct = (g.dueLearningCount / totalDue) * 100;
    const rPct = (g.dueRelearningCount / totalDue) * 100;
    const vPct = (g.dueReviewCount / totalDue) * 100;

    const segBar = el("div", { class: "vb-seg-bar", role: "img", "aria-label": g.dueLearningCount + " learning, " + g.dueRelearningCount + " relearning, " + g.dueReviewCount + " review" },
      el("span", { class: "vb-seg", dataset: { kind: "learning" } }),
      el("span", { class: "vb-seg", dataset: { kind: "relearning" } }),
      el("span", { class: "vb-seg", dataset: { kind: "review" } })
    );
    segBar.children[0].style.inlineSize = lPct.toFixed(1) + "%";
    segBar.children[1].style.inlineSize = rPct.toFixed(1) + "%";
    segBar.children[2].style.inlineSize = vPct.toFixed(1) + "%";

    const reviewSlab = el("article", { class: "vb-slab" },
      el("div", { class: "vb-slab-top" },
        el("h2", { class: "vb-slab-title" }, "Reviews"),
        el("span", { class: "srs-chip srs-mono" }, "Next " + g.nextReviewDueAt)
      ),
      el("div", { class: "vb-slab-body" },
        el("div", { class: "vb-metric-row" },
          el("span", { class: "vb-metric-num" }, String(g.dueReviewsCount)),
          el("span", { class: "vb-metric-unit" }, "cards due now")
        ),
        segBar,
        el("p", { class: "vb-breakdown-line" },
          el("span", null, el("span", { class: "vb-legend-dot", dataset: { kind: "learning" } }), g.dueLearningCount + " learning"),
          el("span", null, el("span", { class: "vb-legend-dot", dataset: { kind: "relearning" } }), g.dueRelearningCount + " relearning"),
          el("span", null, el("span", { class: "vb-legend-dot", dataset: { kind: "review" } }), g.dueReviewCount + " review")
        )
      ),
      el("div", { class: "vb-slab-actions" },
        el("button", {
          type: "button",
          class: "btn btn-primary vb-slab-cta",
          onClick: () => setSurface("review")
        }, "Start reviews", icon("arrow-right", "icon-sm"))
      )
    );

    const preview = g.activeLessonPreview;
    const lessonSlab = el("article", { class: "vb-slab" },
      el("div", { class: "vb-slab-top" },
        el("h2", { class: "vb-slab-title" }, "Lessons")
      ),
      el("div", { class: "vb-slab-body" },
        el("div", { class: "vb-metric-row" },
          el("span", { class: "vb-metric-num" }, String(g.availableLessonsCount)),
          el("span", { class: "vb-metric-unit" }, "entries ready")
        ),
        el("button", {
          type: "button",
          class: "vb-resume-chip",
          onClick: () => { state.introPhase = "intro"; setSurface("intro"); }
        },
          el("span", { class: "vb-row" },
            icon("play", "icon-sm"),
            "Resume Genki I · " + preview.clearedCards + "/" + preview.totalCards
          ),
          icon("arrow-right", "icon-sm")
        )
      ),
      el("div", { class: "vb-slab-actions" },
        el("button", {
          type: "button",
          class: "btn btn-secondary vb-slab-cta",
          onClick: () => setSurface("prelesson")
        }, "Start lessons", icon("arrow-right", "icon-sm"))
      )
    );

    const todayStrip = el("div", { class: "vb-today-strip", role: "region", "aria-label": "Today and cumulative stats" },
      el("span", { class: "vb-today-item" }, el("strong", null, String(g.reviewsTodayCount)), "reviewed today"),
      el("span", { class: "vb-today-item" }, el("strong", null, String(g.lessonsTodayCount)), "learned today"),
      el("span", { class: "vb-today-item" }, el("strong", null, String(g.totalLearnedCards)), "total learned"),
      el("span", { class: "vb-today-item" }, el("strong", null, String(g.knownCards)), "known")
    );

    const deckCards = decks.map((deckItem, idx) => {
      const enr = deckItem.enrollment;
      const cov = deckItem.coverage;
      const isRevoked = !enr.accessible;
      const isPaused = enr.status !== "active" || !cov.enrolled;
      const titleText = isRevoked ? "Revoked shared deck" : enr.title;
      const writingOn = enr.effectiveCardTypes.includes("kanji_writing");
      const capLabel = cov.dailyNewFacetsLimit === null
        ? "Unlimited new"
        : cov.dailyNewFacetsUsed + "/" + cov.dailyNewFacetsLimit + " new";

      const popId = "vb-cfg-" + idx;
      const pop = renderConfigurePopover(deckItem, idx);

      const card = el("article", {
        class: "vb-deck-card",
        dataset: { status: isPaused ? "paused" : "active" }
      },
        el("div", { class: "vb-deck-head" },
          el("div", { class: "vb-deck-title-group" },
            isRevoked
              ? el("h3", { class: "vb-deck-title-static" }, titleText)
              : el("button", {
                  type: "button",
                  class: "vb-deck-title-btn",
                  onClick: () => {
                    state.selectedDeckId = enr.rootCollectionId;
                    state.deckView = true;
                    render();
                  }
                }, titleText),
            el("div", { class: "vb-deck-meta-row" },
              el("span", {
                class: "srs-chip " + (isRevoked ? "srs-chip-warn" : isPaused ? "" : "srs-chip-success")
              }, isRevoked ? icon("lock", "icon-sm") : icon(isPaused ? "pause" : "play", "icon-sm"),
                isRevoked ? "Access revoked" : isPaused ? "Paused" : "Active")
            )
          ),
          el("button", {
            type: "button",
            class: "vb-cfg-btn vb-anchor-" + idx,
            popovertarget: popId,
            "aria-label": "Configure " + titleText
          }, icon("sliders", "icon-sm"), "Config")
        ),
        el("div", { class: "vb-stack-sm" },
          buildCoverageBar(cov),
          el("p", { class: "vb-deck-cov-text" },
            cov.knownEntries + " known · " + cov.learnedEntries + " learned · " + cov.newEntries + " new"
          )
        ),
        el("div", { class: "vb-controls-row" },
          el("span", { class: "srs-chip srs-mono" }, capLabel),
          el("button", {
            type: "button",
            class: "vb-writing-toggle",
            "aria-pressed": writingOn ? "true" : "false",
            disabled: isRevoked,
            onClick: () => {
              toggleFacetOnDeck(deckItem, "kanji_writing");
              render();
            }
          }, icon("pencil", "icon-sm"), writingOn ? "Writing: ON" : "Writing: OFF")
        ),
        el("div", { class: "vb-deck-foot" },
          el("div", { class: "vb-deck-actions" },
            el("button", {
              type: "button",
              class: "btn btn-secondary btn-sm",
              disabled: isRevoked || isPaused,
              onClick: () => setSurface("prelesson")
            }, "Learn"),
            el("button", {
              type: "button",
              class: "btn btn-secondary btn-sm",
              disabled: isRevoked || isPaused || cov.dueReviewFacets === 0,
              onClick: () => setSurface("review")
            }, cov.dueReviewFacets > 0 ? "Review (" + cov.dueReviewFacets + ")" : "Review")
          )
        ),
        pop
      );

      return card;
    });

    return el("main", { class: "srs-main vb-stack" },
      renderToast(),
      el("div", { class: "vb-page-head" },
        el("h1", { class: "srs-page-title" }, "Study Studio")
      ),
      el("section", { "aria-label": "Study runway" },
        el("div", { class: "vb-runway" }, reviewSlab, lessonSlab),
        todayStrip
      ),
      el("hr", { class: "srs-divider" }),
      el("section", { "aria-label": "Enrolled decks" },
        el("div", { class: "vb-section-head" },
          el("h2", { class: "srs-section-title" }, "Enrolled decks")
        ),
        el("div", { class: "vb-deck-grid" }, ...deckCards)
      )
    );
  }

  function renderDeckPageView() {
    const idx = Math.max(0, decks.findIndex((d) => d.enrollment.rootCollectionId === state.selectedDeckId && d.enrollment.accessible));
    const deckItem = decks[idx] || decks[0];
    const enr = deckItem.enrollment;
    const cov = deckItem.coverage;

    const facetCards = M.CARD_TYPE_ORDER.map((fk) => {
      const meta = M.CARD_TYPE_META[fk];
      const on = enr.effectiveCardTypes.includes(fk);
      return el("button", {
        type: "button",
        class: "vb-facet-toggle",
        "aria-pressed": on ? "true" : "false",
        onClick: () => { toggleFacetOnDeck(deckItem, fk); render(); }
      },
        el("span", { class: "vb-row" }, entityIcon(meta.entity, "entity-seal-sm"), meta.label),
        el("span", { class: "srs-mono" }, on ? "ON" : "OFF")
      );
    });

    return el("main", { class: "srs-main vb-stack" },
      renderToast(),
      el("div", { class: "vb-row" },
        el("button", {
          type: "button",
          class: "btn btn-ghost btn-sm",
          onClick: () => { state.deckView = false; render(); }
        }, icon("arrow-left", "icon-sm"), "Back to dashboard")
      ),
      el("section", { class: "vb-deck-ribbon", "aria-label": "Deck header ribbon" },
        el("div", { class: "vb-row-between" },
          el("div", { class: "vb-stack-sm" },
            el("h1", { class: "srs-page-title" }, enr.title),
            el("div", { class: "vb-deck-meta-row" },
              el("span", { class: "srs-chip " + (cov.enrolled && enr.status === "active" ? "srs-chip-success" : "") },
                cov.enrolled ? (enr.status === "active" ? "Enrolled · Active" : "Enrolled · Paused") : "Not enrolled")
            )
          ),
          cov.enrolled
            ? el("button", {
                type: "button",
                class: "btn btn-danger btn-sm",
                onClick: () => { unenrollTargetIdx = idx; unenrollDialog.open(deckItem); }
              }, icon("trash", "icon-sm"), "Un-enroll")
            : el("button", {
                type: "button",
                class: "btn btn-primary btn-sm",
                onClick: () => {
                  cov.enrolled = true;
                  enr.status = "active";
                  cov.enrollmentStatus = "active";
                  setToast("Re-enrolled " + enr.title + ".", "pass");
                  render();
                }
              }, icon("plus", "icon-sm"), "Enroll")
        ),
        buildCoverageBar(cov),
        el("div", { class: "vb-ribbon-stats" },
          statCell(cov.knownEntries, "Known entries", "known"),
          statCell(cov.learnedEntries, "Learned", "learning"),
          statCell(cov.inProgressEntries, "In progress"),
          statCell(cov.newEntries, "New", "new"),
          statCell(cov.suspendedEntries, "Suspended", "suspended")
        ),
        el("div", { class: "vb-row" },
          el("button", {
            type: "button",
            class: "btn btn-primary",
            disabled: !cov.enrolled || enr.status !== "active" || cov.dueReviewFacets === 0,
            onClick: () => setSurface("review")
          }, icon("play", "icon-sm"), "Review this deck (" + cov.dueReviewFacets + ")"),
          el("button", {
            type: "button",
            class: "btn btn-secondary",
            disabled: !cov.enrolled || enr.status !== "active",
            onClick: () => setSurface("prelesson")
          }, icon("layers", "icon-sm"), "Learn this deck"),
          el("button", {
            type: "button",
            class: "btn btn-secondary",
            onClick: () => { setToast("Practice session preview launched (ad-hoc, no FSRS update).", "neutral"); render(); }
          }, icon("book-open", "icon-sm"), "Practice deck")
        )
      ),
      el("div", { class: "vb-deck-studio-grid" },
        el("section", { class: "vb-panel" },
          el("h2", { class: "srs-section-title" }, "Active card facets"),
          el("div", { class: "vb-cfg-facets" }, ...facetCards)
        ),
        el("section", { class: "vb-panel" },
          el("h2", { class: "srs-section-title" }, "Daily new facet budget"),
          el("p", { class: "srs-muted srs-mono" },
            cov.dailyNewFacetsLimit === null
              ? "No cap"
              : cov.dailyNewFacetsUsed + " / " + cov.dailyNewFacetsLimit + " today"
          ),
          el("div", { class: "vb-stepper-inline" },
            el("button", {
              type: "button",
              class: "btn btn-secondary btn-sm",
              "aria-label": "Decrease daily cap",
              onClick: () => {
                const cur = cov.dailyNewFacetsLimit ?? 20;
                cov.dailyNewFacetsLimit = Math.max(5, cur - 5);
                cov.dailyNewFacetsRemaining = Math.max(0, cov.dailyNewFacetsLimit - cov.dailyNewFacetsUsed);
                render();
              }
            }, icon("minus", "icon-sm")),
            el("span", { class: "vb-stepper-val" }, cov.dailyNewFacetsLimit === null ? "∞" : String(cov.dailyNewFacetsLimit)),
            el("button", {
              type: "button",
              class: "btn btn-secondary btn-sm",
              "aria-label": "Increase daily cap",
              onClick: () => {
                const cur = cov.dailyNewFacetsLimit ?? 15;
                cov.dailyNewFacetsLimit = cur + 5;
                cov.dailyNewFacetsRemaining = Math.max(0, cov.dailyNewFacetsLimit - cov.dailyNewFacetsUsed);
                render();
              }
            }, icon("plus", "icon-sm"))
          )
        )
      )
    );
  }

  function statCell(value, label, dotKind) {
    return el("div", { class: "vb-stat-cell" },
      el("span", { class: "vb-stat-num" }, String(value)),
      el("span", { class: "vb-stat-lbl" },
        dotKind ? el("span", { class: "vb-legend-dot", dataset: { kind: dotKind } }) : null,
        label
      )
    );
  }

  // =========================================================================
  // Surface 2 — Pre-Lesson & Triage Split Workbench
  // =========================================================================
  function getTriagedIds() {
    return new Set(state.triaged.map((t) => t.entry.entryId));
  }

  function computeActiveBatch() {
    const triagedIds = getTriagedIds();
    const eligible = M.LESSON_POOL.filter((e) => !triagedIds.has(e.entryId));

    if (state.pickerMode) {
      return eligible.filter((e) => state.pickerSelected.has(e.entryId));
    }

    const batch = [];
    let usedFacets = 0;
    for (const entry of eligible) {
      const fCount = entry.facets.length;
      if (batch.length > 0 && usedFacets + fCount > state.batchBudget) continue;
      batch.push(entry);
      usedFacets += fCount;
      if (usedFacets >= state.batchBudget) break;
    }
    return batch;
  }

  function triageEntry(entry, action) {
    if (action === "learn") {
      if (state.pickerMode) state.pickerSelected.add(entry.entryId);
      state.triaged = state.triaged.filter((t) => t.entry.entryId !== entry.entryId);
      render();
      return;
    }
    state.pickerSelected.delete(entry.entryId);
    state.triaged = [{ entry, action }, ...state.triaged.filter((t) => t.entry.entryId !== entry.entryId)];
    render();
  }

  function undoTriaged(entryId) {
    state.triaged = state.triaged.filter((t) => t.entry.entryId !== entryId);
    if (state.pickerMode) state.pickerSelected.add(entryId);
    render();
  }

  function renderPreLessonView() {
    const triagedIds = getTriagedIds();
    const eligiblePool = M.LESSON_POOL.filter((e) => !triagedIds.has(e.entryId));
    const activeBatch = computeActiveBatch();
    const activeIds = new Set(activeBatch.map((e) => e.entryId));
    const bypassedActive = M.LOCKED_ENTRIES.filter((e) => state.bypassedLocked.has(e.entryId) && !triagedIds.has(e.entryId));
    const totalFacets = [...activeBatch, ...bypassedActive].reduce((acc, e) => acc + e.facets.length, 0);
    const totalEntries = activeBatch.length + bypassedActive.length;
    const budgetPct = Math.min(100, (totalFacets / Math.max(1, state.batchBudget)) * 100);
    const dailyRem = 10;
    const dailyTotal = 20;

    const presets = [6, 10, 15, 20];
    const presetStrip = el("div", { class: "vb-preset-strip", role: "group", "aria-label": "Batch size presets" },
      ...presets.map((n) =>
        el("button", {
          type: "button",
          class: "btn-strip-item",
          "aria-pressed": state.batchBudget === n ? "true" : "false",
          onClick: () => { state.batchBudget = n; render(); }
        }, String(n))
      )
    );

    const budgetFill = el("span", { class: "vb-meter-fill" });
    budgetFill.style.inlineSize = budgetPct.toFixed(0) + "%";

    const dailyFill = el("span", { class: "vb-meter-fill", dataset: { tone: "neutral" } });
    dailyFill.style.inlineSize = ((dailyRem / dailyTotal) * 100).toFixed(0) + "%";

    const rail = el("aside", { class: "vb-rail", "aria-label": "Batch controls" },
      el("div", { class: "vb-rail-block" },
        el("span", { class: "srs-sub-title" }, "Facet budget"),
        presetStrip,
        el("div", { class: "vb-row-between" },
          el("div", { class: "vb-stepper-inline" },
            el("button", {
              type: "button",
              class: "btn btn-secondary btn-sm",
              "aria-label": "Decrease batch facet budget",
              onClick: () => { state.batchBudget = Math.max(2, state.batchBudget - 1); render(); }
            }, icon("minus", "icon-sm")),
            el("span", { class: "vb-stepper-val" }, String(state.batchBudget)),
            el("button", {
              type: "button",
              class: "btn btn-secondary btn-sm",
              "aria-label": "Increase batch facet budget",
              onClick: () => { state.batchBudget = Math.min(30, state.batchBudget + 1); render(); }
            }, icon("plus", "icon-sm"))
          ),
          el("button", {
            type: "button",
            class: "btn btn-ghost btn-sm",
            disabled: state.savedDefaultBudget === state.batchBudget,
            onClick: () => {
              state.savedDefaultBudget = state.batchBudget;
              setToast("Saved " + state.batchBudget + " facets as default lesson batch.", "pass");
              render();
            }
          }, state.savedDefaultBudget === state.batchBudget ? "Saved default" : "Save as default")
        )
      ),
      el("hr", { class: "srs-divider srs-divider-inset" }),
      el("div", { class: "vb-rail-block" },
        el("span", { class: "srs-sub-title" }, "Queue mode"),
        el("div", { class: "vb-mode-strip", role: "group", "aria-label": "Queue selection mode" },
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
          }, "Lesson picker")
        )
      ),
      el("div", { class: "vb-rail-block" },
        el("div", { class: "vb-row-between" },
          el("span", { class: "srs-sub-title" }, "Daily limit"),
          el("span", { class: "srs-mono srs-muted" }, dailyRem + " remaining today")
        ),
        el("div", { class: "vb-meter", "aria-hidden": "true" }, dailyFill)
      ),
      el("button", {
        type: "button",
        role: "switch",
        class: "vb-switch-btn",
        "aria-checked": state.includeLocked ? "true" : "false",
        onClick: () => { state.includeLocked = !state.includeLocked; render(); }
      },
        el("span", null, "Show prerequisite-locked (" + M.LOCKED_ENTRIES.length + ")"),
        el("span", { class: "vb-switch-track", "aria-hidden": "true" },
          el("span", { class: "vb-switch-thumb" })
        )
      ),
      el("hr", { class: "srs-divider srs-divider-inset" }),
      el("div", { class: "vb-rail-block" },
        el("span", { class: "srs-mono srs-muted" }, totalFacets + " / " + state.batchBudget + " facets"),
        el("div", { class: "vb-meter", "aria-hidden": "true" }, budgetFill),
        el("button", {
          type: "button",
          class: "btn btn-primary",
          disabled: totalEntries === 0,
          onClick: () => { state.introPhase = "intro"; setSurface("intro"); }
        }, "Start " + totalEntries + "-entry lesson", icon("arrow-right", "icon-sm"))
      )
    );

    const visibleItems = state.pickerMode ? eligiblePool : activeBatch;

    const queueCards = visibleItems.map((entry) => {
      const queued = activeIds.has(entry.entryId);
      const facetChips = entry.facets.map((f) => {
        const meta = M.CARD_TYPE_META[f.cardType];
        return el("span", { class: "srs-chip srs-chip-entity", dataset: { entity: entry.entryKind } }, meta ? meta.short : f.cardType);
      });

      return el("li", {
        class: "vb-queue-card",
        dataset: { entity: entry.entryKind, queued: queued ? "true" : "false" }
      },
        el("div", { class: "vb-queue-main" },
          el("div", { class: "srs-specimen-sm", dataset: { entity: entry.entryKind }, lang: "ja" }, entry.display),
          el("div", { class: "vb-queue-info" },
            el("p", { class: "vb-queue-meaning" }, entry.primaryMeaning),
            el("div", { class: "vb-row" },
              ...facetChips,
              entry.coveredByIdenticalKanji
                ? el("span", { class: "srs-chip" }, "Covered by kanji")
                : null
            )
          )
        ),
        el("div", { class: "vb-triage-strip", role: "group", "aria-label": "Triage " + entry.primaryMeaning },
          el("button", {
            type: "button",
            class: "vb-triage-btn",
            dataset: { action: "learn" },
            "aria-pressed": queued ? "true" : "false",
            onClick: () => triageEntry(entry, "learn")
          }, "Learn"),
          el("button", {
            type: "button",
            class: "vb-triage-btn",
            dataset: { action: "known" },
            "aria-pressed": "false",
            onClick: () => triageEntry(entry, "known")
          }, "Known"),
          el("button", {
            type: "button",
            class: "vb-triage-btn",
            dataset: { action: "skip" },
            "aria-pressed": "false",
            onClick: () => triageEntry(entry, "skip")
          }, "Skip")
        )
      );
    });

    const lockedCards = state.includeLocked
      ? M.LOCKED_ENTRIES.filter((e) => !triagedIds.has(e.entryId)).map((entry) => {
          const bypassed = state.bypassedLocked.has(entry.entryId);
          const prereqChips = entry.missingPrerequisites.map((pr) => {
            const label = pr.reason === "unlearned"
              ? pr.display + " unlearned"
              : pr.display + " " + pr.currentStability.toFixed(1) + "d / " + pr.requiredStability.toFixed(1) + "d";
            return el("span", { class: "srs-chip srs-chip-warn srs-mono" }, label);
          });

          return el("li", {
            class: "vb-queue-card",
            dataset: { entity: entry.entryKind, locked: bypassed ? "false" : "true" }
          },
            el("div", { class: "vb-queue-main" },
              el("div", { class: "srs-specimen-sm", dataset: { entity: entry.entryKind }, lang: "ja" }, entry.display),
              el("div", { class: "vb-queue-info" },
                el("div", { class: "vb-row" },
                  icon(bypassed ? "unlock" : "lock", "icon-sm"),
                  el("p", { class: "vb-queue-meaning" }, entry.primaryMeaning)
                ),
                el("div", { class: "vb-prereq-list" }, ...prereqChips)
              )
            ),
            el("button", {
              type: "button",
              class: "btn btn-secondary btn-sm",
              "aria-pressed": bypassed ? "true" : "false",
              onClick: () => {
                if (bypassed) state.bypassedLocked.delete(entry.entryId);
                else state.bypassedLocked.add(entry.entryId);
                render();
              }
            }, icon("unlock", "icon-sm"), bypassed ? "Bypassed" : "Bypass")
          );
        })
      : [];

    const triagedDrawer = el("details", {
      class: "vb-triaged-drawer",
      open: state.triaged.length > 0 ? true : undefined
    },
      el("summary", { class: "vb-triaged-summary" },
        el("span", { class: "vb-row" },
          "Triaged this session",
          el("span", { class: "srs-chip srs-mono" }, String(state.triaged.length))
        ),
        icon("chevron-down", "icon-sm")
      ),
      el("div", { class: "vb-triaged-body" },
        state.triaged.length === 0
          ? null
          : state.triaged.map((item) =>
              el("div", { class: "vb-triaged-item" },
                el("div", { class: "vb-row" },
                  el("div", { class: "srs-specimen-xs", dataset: { entity: item.entry.entryKind }, lang: "ja" }, item.entry.display),
                  el("strong", null, item.entry.primaryMeaning),
                  el("span", { class: "srs-chip " + (item.action === "known" ? "srs-chip-success" : "") },
                    item.action === "known" ? "Known" : "Skipped")
                ),
                el("button", {
                  type: "button",
                  class: "btn btn-ghost btn-sm",
                  onClick: () => undoTriaged(item.entry.entryId)
                }, icon("undo", "icon-sm"), "Undo")
              )
            )
      )
    );

    return el("main", { class: "srs-main vb-stack" },
      renderToast(),
      el("div", { class: "vb-page-head" },
        el("h1", { class: "srs-page-title" }, "Prepare lesson batch")
      ),
      el("div", { class: "vb-prelesson-split" },
        rail,
        el("section", { class: "vb-queue-pane", "aria-label": "Live lesson queue" },
          el("div", { class: "vb-row-between" },
            el("h2", { class: "srs-section-title" }, state.pickerMode ? "Lesson picker pool" : "Active auto-batch")
          ),
          queueCards.length > 0
            ? el("ul", { class: "vb-queue-list" }, ...queueCards)
            : el("p", { class: "srs-muted" }, "All eligible items have been triaged. Use Undo below to restore items."),
          lockedCards.length > 0
            ? el("div", { class: "vb-stack-sm" },
                el("h3", { class: "srs-sub-title" }, "Prerequisite-locked"),
                el("ul", { class: "vb-queue-list" }, ...lockedCards)
              )
            : null,
          triagedDrawer
        )
      )
    );
  }

  // =========================================================================
  // Surface 3 — Interleaved Lesson Queue, Intro Studio & Quiz Transition
  // =========================================================================
  function getIntroIndex() {
    const idx = M.INTRO_ENTRIES.findIndex((e) => e.entryId === state.introEntryId);
    return idx >= 0 ? idx : 0;
  }

  function getIntroTabs(entry) {
    const kind = entry.payload.entryKind;
    if (kind === "kanji") {
      return [
        { id: "meaning", label: "Meaning" },
        { id: "reading", label: "Reading" },
        { id: "notes", label: "Vocab & Notes" }
      ];
    }
    if (kind === "vocab") {
      return [
        { id: "meaning", label: "Meaning" },
        { id: "reading", label: "Reading" },
        { id: "notes", label: "Notes" }
      ];
    }
    return [
      { id: "meaning", label: "Meaning" },
      { id: "notes", label: "Notes" }
    ];
  }

  function entryGlyph(entry) {
    return entry.payload.character || entry.payload.displayForm || "";
  }

  function entryShortLabel(entry) {
    const k = entry.payload.entryKind;
    return entryGlyph(entry) + " " + k[0].toUpperCase() + k.slice(1);
  }

  function advanceIntro() {
    if (state.introPhase === "ready") {
      state.introPhase = "quiz";
      render();
      return;
    }
    if (state.introPhase !== "intro") return;

    const idx = getIntroIndex();
    const entry = M.INTRO_ENTRIES[idx];
    const tabs = getIntroTabs(entry);
    if (state.introTabIndex < tabs.length - 1) {
      state.introTabIndex += 1;
      render();
      return;
    }
    state.visitedIntro.add(entry.entryId);
    if (idx < M.INTRO_ENTRIES.length - 1) {
      state.introEntryId = M.INTRO_ENTRIES[idx + 1].entryId;
      state.introTabIndex = 0;
    } else {
      state.introPhase = "ready";
    }
    render();
  }

  function retreatIntro() {
    if (state.introPhase === "ready") {
      const last = M.INTRO_ENTRIES[M.INTRO_ENTRIES.length - 1];
      state.introPhase = "intro";
      state.introEntryId = last.entryId;
      state.introTabIndex = getIntroTabs(last).length - 1;
      render();
      return;
    }
    if (state.introPhase !== "intro") return;

    if (state.introTabIndex > 0) {
      state.introTabIndex -= 1;
      render();
      return;
    }
    const idx = getIntroIndex();
    if (idx > 0) {
      const prev = M.INTRO_ENTRIES[idx - 1];
      state.introEntryId = prev.entryId;
      state.introTabIndex = getIntroTabs(prev).length - 1;
      render();
    }
  }

  function renderBatchStrip() {
    const items = M.INTRO_ENTRIES;
    const nodes = [];
    items.forEach((item) => {
      const p = item.payload;
      const isCurrent = state.introPhase === "intro" && state.introEntryId === item.entryId;
      const isVisited = state.visitedIntro.has(item.entryId);
      nodes.push(
        el("button", {
          type: "button",
          class: "vb-batch-pill",
          dataset: { entity: p.entryKind, visited: isVisited ? "true" : "false" },
          "aria-current": isCurrent ? "step" : undefined,
          onClick: () => {
            state.introPhase = "intro";
            state.introEntryId = item.entryId;
            state.introTabIndex = 0;
            render();
          }
        },
          entityIcon(p.entryKind, "entity-seal-sm"),
          entryShortLabel(item),
          isVisited && !isCurrent
            ? el("span", { class: "vb-batch-check", "aria-label": "visited" }, icon("check", "icon-sm"))
            : null
        )
      );
      nodes.push(el("span", { class: "vb-batch-arrow", "aria-hidden": "true" }, icon("arrow-right", "icon-sm")));
    });
    const onQuizOrReady = state.introPhase === "ready" || state.introPhase === "quiz";
    nodes.push(
      el("button", {
        type: "button",
        class: "vb-batch-pill",
        "aria-current": onQuizOrReady ? "step" : undefined,
        onClick: () => {
          state.introPhase = state.introPhase === "quiz" ? "quiz" : "ready";
          render();
        }
      }, icon("book-open", "icon-sm"), "Quiz")
    );
    return el("nav", { class: "vb-batch-strip", "aria-label": "Lesson batch sequence" }, ...nodes);
  }

  function renderReadyView() {
    const totalCards = M.QUIZ_PREVIEW.progress.totalCards;
    const itemCount = M.INTRO_ENTRIES.length;
    return el("main", { class: "srs-main vb-stack" },
      renderBatchStrip(),
      el("section", { class: "vb-ready-card", "aria-label": "Ready for quiz" },
        el("h1", { class: "srs-page-title" }, "Ready for the quiz?"),
        el("p", { class: "vb-ready-summary" }, totalCards + " cards across " + itemCount + " items"),
        el("ul", { class: "vb-ready-items", "aria-label": "Items in this quiz" },
          ...M.INTRO_ENTRIES.map((item) => {
            const p = item.payload;
            const primary = (p.meanings.find((m) => m.isPrimary) || p.meanings[0]).text;
            return el("li", { class: "srs-chip srs-chip-entity", dataset: { entity: p.entryKind } },
              entityIcon(p.entryKind, "entity-seal-sm"),
              entryGlyph(item) + " · " + primary
            );
          })
        ),
        el("div", { class: "vb-ready-actions" },
          el("button", {
            type: "button",
            class: "btn btn-ghost",
            onClick: () => {
              state.introPhase = "intro";
              state.introEntryId = M.INTRO_ENTRIES[0].entryId;
              state.introTabIndex = 0;
              render();
            }
          }, icon("arrow-left", "icon-sm"), "Review items again"),
          el("button", {
            type: "button",
            class: "btn btn-primary",
            onClick: () => { state.introPhase = "quiz"; render(); }
          }, "Start Quiz", icon("arrow-right", "icon-sm"))
        )
      )
    );
  }

  function renderIntroView() {
    if (state.introPhase === "quiz") return renderQuizView();
    if (state.introPhase === "ready") return renderReadyView();

    const idx = getIntroIndex();
    const entry = M.INTRO_ENTRIES[idx];
    const p = entry.payload;
    const kind = p.entryKind;
    const tabs = getIntroTabs(entry);
    const activeTabIdx = Math.min(Math.max(0, state.introTabIndex), tabs.length - 1);
    state.introTabIndex = activeTabIdx;
    const primaryMeaning = (p.meanings.find((m) => m.isPrimary) || p.meanings[0]).text;
    const secondaryMeanings = p.meanings.filter((m) => !m.isPrimary).map((m) => m.text);

    // Left sticky visual specimen card
    const glyphNode = kind === "vocab"
      ? el("div", { class: "vb-specimen-glyph", dataset: { kind: "vocab" } }, M.renderFurigana(p.furiganaSegments))
      : el("div", { class: "vb-specimen-glyph", dataset: { kind: "single" }, lang: "ja" }, p.character);

    const specimenCard = el("div", { class: "vb-specimen-card", dataset: { entity: kind } },
      el("div", { class: "vb-specimen-head" },
        el("span", { class: "srs-chip srs-chip-entity", dataset: { entity: kind } },
          entityIcon(kind, "entity-seal-sm"), kind[0].toUpperCase() + kind.slice(1))
      ),
      glyphNode,
      el("h1", { class: "vb-specimen-meaning" }, primaryMeaning),
      secondaryMeanings.length > 0
        ? el("div", { class: "vb-row" },
            ...secondaryMeanings.map((m) => el("span", { class: "srs-chip" }, m))
          )
        : null
    );

    // Left pinned interactive / structural addon
    let addon = null;
    if (kind === "kanji") {
      addon = el("div", { class: "vb-visual-addon" },
        el("h2", { class: "srs-sub-title" }, "Guided stroke trace"),
        M.createGuidedTrace(p.strokePaths, p.character, 0)
      );
    } else if (kind === "vocab") {
      addon = el("div", { class: "vb-visual-addon" },
        el("h2", { class: "srs-sub-title" }, "Constituent kanji"),
        el("div", { class: "vb-constituent-grid" },
          ...p.kanji.map((k, ki) => {
            const hint = p.kanjiReadingHints && p.kanjiReadingHints[ki];
            return el("div", { class: "vb-constituent-card", dataset: { entity: "kanji" } },
              el("span", { class: "vb-vocab-word", lang: "ja" }, k.character),
              el("strong", null, k.primaryMeaning),
              hint
                ? el("span", { class: "srs-chip " + (hint.isIrregular ? "srs-chip-warn" : "srs-chip-success") },
                    hint.readingKana + " · " + (hint.isIrregular ? "Irregular" : "Reused"))
                : null
            );
          })
        )
      );
    } else if (kind === "radical") {
      addon = el("div", { class: "vb-visual-addon" },
        el("h2", { class: "srs-sub-title" }, "Position"),
        el("div", { class: "vb-pos-diagram" },
          icon("position-hen", "icon-md"),
          el("strong", null, "Left side (hen · へん)")
        ),
        el("div", { class: "vb-row" },
          el("span", { class: "srs-chip" }, "Japanese: " + p.japaneseName),
          el("span", { class: "srs-chip srs-chip-entity", dataset: { entity: "kanji" } },
            "Origin kanji: " + p.originKanji.character + " (" + p.originKanji.primaryMeaning + ")")
        )
      );
    }

    const isAtVeryStart = idx === 0 && activeTabIdx === 0;
    const computeNextHint = (tabIdx) => {
      if (tabIdx < tabs.length - 1) return tabs[tabIdx + 1].label;
      if (idx < M.INTRO_ENTRIES.length - 1) return entryShortLabel(M.INTRO_ENTRIES[idx + 1]);
      return "Quiz";
    };
    const nextHintEl = el("span", { class: "vb-next-meta" }, "Up next: " + computeNextHint(activeTabIdx));

    // Right tabbed study column (driven dynamically by item's applicable tabs)
    const tabPrefix = "vb-intro-tab-" + entry.entryId + "-";
    const tablist = el("div", { class: "srs-tablist", role: "tablist", "aria-label": "Entry study details" },
      ...tabs.map((t, ti) =>
        el("button", {
          type: "button",
          id: tabPrefix + t.id,
          class: "srs-tab",
          role: "tab",
          "aria-selected": ti === activeTabIdx ? "true" : "false",
          tabindex: ti === activeTabIdx ? "0" : "-1",
          onClick: () => {
            state.introTabIndex = ti;
            nextHintEl.textContent = "Up next: " + computeNextHint(ti);
          }
        }, t.label)
      )
    );

    // Tab 1: Meaning
    const meaningPanelContent = el("div", { class: "srs-tabpanel-inner" },
      p.components && p.components.length
        ? el("div", { class: "vb-row" },
            ...p.components.map((c) =>
              el("span", { class: "srs-chip srs-chip-entity", dataset: { entity: c.kind } },
                icon(c.position === "hen" ? "position-hen" : "position-tsukuri", "icon-sm"),
                c.character + " " + c.displayName + " (" + c.position + ")")
            ),
            p.phoneticExample
              ? el("span", { class: "srs-chip srs-chip-phonetic" },
                  icon("rikusho-phonetic", "icon-sm"),
                  "Phonetic: " + p.phoneticExample.character + " → " + p.phoneticExample.targetKanji)
              : null
          )
        : null,
      el("div", { class: "vb-stack-sm" },
        el("h3", { class: "srs-sub-title" }, "Meaning mnemonic"),
        M.renderRichDoc(p.meaningMnemonic)
      )
    );

    // Tab 2: Reading
    let readingPanelContent;
    if (kind === "kanji") {
      readingPanelContent = el("div", { class: "srs-tabpanel-inner" },
        el("ul", { class: "vb-reading-list" },
          ...p.readings.map((r) =>
            el("li", { class: "vb-reading-row" },
              el("span", { class: "vb-reading-ja", lang: "ja" }, r.reading + (r.okurigana || "")),
              el("div", { class: "vb-row" },
                el("span", { class: "srs-chip" }, r.type.toUpperCase()),
                r.isPrimary ? el("span", { class: "srs-chip" }, "Primary") : null,
                r.isJoyo ? el("span", { class: "srs-chip" }, "Jōyō") : null
              )
            )
          )
        ),
        el("div", { class: "vb-stack-sm" },
          el("h3", { class: "srs-sub-title" }, "Reading mnemonic"),
          M.renderRichDoc(p.readingMnemonic)
        )
      );
    } else if (kind === "vocab") {
      readingPanelContent = el("div", { class: "srs-tabpanel-inner" },
        el("div", { class: "vb-reading-row" },
          el("span", { class: "vb-reading-ja", lang: "ja" }, p.primaryReading),
          el("span", { class: "srs-chip" }, "Primary reading")
        ),
        el("ul", { class: "vb-reading-list" },
          ...p.kanjiReadingHints.map((h) =>
            el("li", { class: "vb-reading-row" },
              el("span", { class: "vb-row" },
                el("span", { class: "srs-specimen-xs", dataset: { entity: "kanji" }, lang: "ja" }, h.kanjiCharacter),
                el("span", { class: "vb-reading-ja", lang: "ja" }, h.readingKana)
              ),
              el("span", { class: "srs-chip " + (h.isIrregular ? "srs-chip-warn" : "srs-chip-success") },
                h.isIrregular ? "Irregular" : "Reused")
            )
          )
        ),
        el("div", { class: "vb-stack-sm" },
          el("h3", { class: "srs-sub-title" }, "Reading mnemonic"),
          M.renderRichDoc(p.readingMnemonic)
        )
      );
    } else {
      readingPanelContent = el("div", { class: "srs-tabpanel-inner" },
        el("div", { class: "vb-reading-row" },
          el("span", { class: "vb-reading-ja", lang: "ja" }, p.japaneseName),
          el("span", { class: "srs-chip" }, "Radical name")
        )
      );
    }

    // Tab 3: Vocab & Notes
    const vocabListNodes = [];
    if (kind === "kanji" && p.attachedVocab) {
      vocabListNodes.push(
        el("div", { class: "vb-stack-sm" },
          el("h3", { class: "srs-sub-title" }, "Attached vocabulary & reading alignment"),
          el("ul", { class: "vb-vocab-list" },
            ...p.attachedVocab.map((v) => {
              const rMeta = v.readings && v.readings[0];
              return el("li", { class: "vb-vocab-item" },
                el("div", { class: "vb-row" },
                  el("span", { class: "vb-vocab-word", lang: "ja" }, v.displayForm),
                  el("span", { class: "srs-muted", lang: "ja" }, v.primaryReading),
                  el("span", null, "— " + v.primaryMeaning)
                ),
                rMeta
                  ? el("span", { class: "srs-chip " + (rMeta.isIrregular ? "srs-chip-warn" : "srs-chip-success") },
                      rMeta.isIrregular ? "Irregular" : "Reused · " + rMeta.readingType)
                  : null
              );
            })
          )
        )
      );
    } else if (kind === "vocab" && p.senses) {
      vocabListNodes.push(
        el("div", { class: "vb-stack-sm" },
          el("h3", { class: "srs-sub-title" }, "Dictionary senses"),
          ...p.senses.map((s) =>
            el("div", { class: "vb-reading-row" },
              el("span", null, s.glosses.join(", ")),
              el("span", { class: "srs-chip" }, s.pos.join(" · "))
            )
          )
        )
      );
    }

    const notesPanelContent = el("div", { class: "srs-tabpanel-inner" },
      p.deckNote
        ? el("div", { class: "vb-note-box" },
            el("h3", { class: "srs-sub-title" }, "Deck note"),
            M.renderRichDoc(p.deckNote)
          )
        : null,
      ...vocabListNodes
    );

    const panelNodes = tabs.map((t, ti) => {
      const content = t.id === "meaning" ? meaningPanelContent : t.id === "reading" ? readingPanelContent : notesPanelContent;
      const attrs = { role: "tabpanel", "aria-labelledby": tabPrefix + t.id };
      if (ti === activeTabIdx) attrs.tabindex = "0";
      else attrs.hidden = "until-found";
      return el("div", attrs, content);
    });

    const studyCol = el("section", { class: "vb-intro-study", "aria-label": "Study notes and tabs" },
      el("div", null, tablist, ...panelNodes),
      el("div", { class: "vb-intro-footer" },
        el("button", {
          type: "button",
          class: "btn btn-secondary btn-sm",
          disabled: isAtVeryStart,
          onClick: retreatIntro
        }, icon("arrow-left", "icon-sm"), "Previous"),
        el("div", { class: "vb-row" },
          nextHintEl,
          el("button", {
            type: "button",
            class: "btn btn-primary btn-sm",
            onClick: advanceIntro
          }, "Next", icon("arrow-right", "icon-sm"))
        )
      )
    );

    M.wireTablist(tablist);

    return el("main", { class: "srs-main" },
      renderBatchStrip(),
      el("div", { class: "vb-intro-studio" },
        el("div", { class: "vb-intro-visual" }, specimenCard, addon),
        studyCol
      )
    );
  }

  function renderQuizView() {
    const q = M.QUIZ_PREVIEW;
    const c = q.currentCard;
    const prog = q.progress;
    const pct = (prog.clearedCards / prog.totalCards) * 100;
    const fill = el("span", { class: "vb-meter-fill" });
    fill.style.inlineSize = pct.toFixed(0) + "%";

    const inputEl = el("input", {
      type: "text",
      class: "srs-input",
      value: state.quizInput,
      placeholder: c.placeholder,
      "aria-label": "Enter " + c.promptCue,
      onInput: (e) => { state.quizInput = e.target.value; }
    });

    function checkAnswer(e) {
      e.preventDefault();
      const val = state.quizInput.trim();
      const ok = val === "メイ" || val === "ミョウ" || val === "めい" || val === "みょう";
      state.quizResult = ok ? "pass" : "fail";
      render();
    }

    return el("main", { class: "srs-main vb-stack" },
      renderBatchStrip(),
      el("article", { class: "vb-quiz-card", dataset: { entity: c.entryKind } },
        el("div", { class: "srs-cap" },
          el("div", { class: "srs-cap-top" },
            entityHanko(c.entryKind),
            el("span", { class: "srs-prompt-cue" }, c.promptCue)
          ),
          el("div", { class: "srs-hero", dataset: { kind: "single" }, lang: "ja" }, c.display),
          el("div", { class: "srs-cap-meta" })
        ),
        el("div", { class: "srs-desk" },
          el("div", { class: "vb-row-between" },
            el("span", { class: "srs-muted srs-mono" }, prog.clearedCards + "/" + prog.totalCards + " cleared")
          ),
          el("div", { class: "vb-meter", "aria-hidden": "true" }, fill),
          el("form", { class: "vb-quiz-form", onSubmit: checkAnswer },
            inputEl,
            el("button", { type: "submit", class: "btn btn-primary" }, "Check", icon("arrow-right", "icon-sm"))
          ),
          state.quizResult === "pass"
            ? el("div", { class: "vb-toast", dataset: { tone: "pass" }, role: "status" },
                el("span", { class: "vb-row" }, icon("check", "icon-sm"), "Correct! Expected: " + c.expectedAll.join(" · ")))
            : state.quizResult === "fail"
              ? el("div", { class: "vb-toast", role: "status" },
                  el("span", { class: "vb-row" }, icon("x-circle", "icon-sm"), "Try again — accepts メイ or ミョウ (めい / みょう)."))
              : state.quizResult === "revealed"
                ? el("div", { class: "vb-toast", role: "status" },
                    el("span", null, "Answer: " + c.expectedAll.join(" · ")))
                : null,
          state.quizHintOpen ? el("p", { class: "vb-desk-note" }, c.hint) : null,
          el("div", { class: "vb-row-between" },
            el("div", { class: "vb-row" },
              el("button", {
                type: "button",
                class: "btn btn-ghost btn-sm",
                onClick: () => { state.quizHintOpen = !state.quizHintOpen; render(); }
              }, icon("info", "icon-sm"), state.quizHintOpen ? "Hide hint" : "Hint"),
              el("button", {
                type: "button",
                class: "btn btn-secondary btn-sm",
                onClick: () => { state.quizResult = "revealed"; state.quizInput = c.expectedPrimary; render(); }
              }, icon("eye", "icon-sm"), "Reveal Answer")
            ),
            el("button", {
              type: "button",
              class: "btn btn-ghost btn-sm",
              onClick: () => { state.introPhase = "intro"; render(); }
            }, icon("arrow-left", "icon-sm"), "Back to intro")
          ),
          el("hr", { class: "srs-divider srs-divider-inset" }),
          el("div", { class: "vb-stack-sm" },
            el("span", { class: "vb-desk-label" }, "Up next"),
            el("div", { class: "vb-upcoming-row" },
              ...q.upcomingCards.map((u) =>
                el("span", { class: "srs-chip srs-chip-entity", dataset: { entity: u.entryKind } },
                  entityIcon(u.entryKind, "entity-seal-sm"), u.display + " · " + u.label)
              )
            )
          )
        )
      )
    );
  }

  // =========================================================================
  // Surface 4 — SRS Review (WaniKani-Style Unified Rating Ribbon)
  // =========================================================================
  function getActiveScenario() {
    return M.REVIEW_SCENARIOS[state.reviewState] || M.REVIEW_SCENARIOS["typed-correct"];
  }

  function entityHanko(kind) {
    const map = {
      radical: "entity-radical-hanko",
      kanji: "entity-kanji-hanko",
      vocab: "entity-vocab-hanko"
    };
    return icon(map[kind] || "entity-kanji-hanko", "entity-hanko-flat");
  }

  function commitReviewRating(ratingKey, label, intervalLabel) {
    state.committedRating = { key: ratingKey, label, interval: intervalLabel };
    render();
  }

  function renderReviewView() {
    const sc = getActiveScenario();
    const isFlip = sc.modality === "flip";
    const effectiveOutcome = isFlip
      ? null
      : (state.overrideOutcome || sc.settledOutcome);
    const effectiveAuto = isFlip
      ? null
      : (effectiveOutcome === "incorrect" ? "again" : "good");
    const lockedByDelay = !isFlip && sc.mistakeDelayActive && state.delayActive;
    const useFourCols = isFlip ? state.flipFourButtons : state.showGradeTuning;

    // Locked Variant D Stationary Cap (Option A: entity hanko left, tracked cue right)
    const heroNode = sc.heroRuby && (!isFlip || state.flipRevealed)
      ? el("div", { class: "srs-hero", dataset: { kind: sc.heroKind } }, M.renderFurigana(sc.heroRuby))
      : el("div", { class: "srs-hero", dataset: { kind: sc.heroKind }, lang: "ja" }, sc.heroDisplay);

    const cap = el("div", { class: "srs-cap" },
      el("div", { class: "srs-cap-top" },
        entityHanko(sc.entryKind),
        el("span", { class: "srs-prompt-cue" }, sc.promptCue)
      ),
      heroNode,
      el("div", { class: "srs-cap-meta" })
    );

    // Verdict Status Stripe
    let verdictStripe = null;
    if (!isFlip) {
      const isPass = effectiveOutcome === "correct";
      const mainParts = [
        icon(isPass ? "check" : "x-circle", "icon-sm"),
        el("span", null, isPass ? (sc.modality === "writing" ? "Writing pass" : "Correct") : "Incorrect")
      ];
      if (sc.typedValue && !isPass) {
        mainParts.push(el("span", { class: "vb-typed-echo" }, sc.typedValue));
      }
      if (sc.summaryBadge) {
        mainParts.push(el("span", { class: "srs-chip srs-mono" }, sc.summaryBadge));
      }
      if (sc.diff && !isPass) {
        mainParts.push(
          el("ul", { class: "srs-diff-list", "aria-label": "Answer diff" },
            ...sc.diff.map((d) =>
              el("li", { class: "srs-diff-chip", dataset: { diff: d.status } }, d.text)
            )
          )
        );
      }

      const rightParts = [];
      if (sc.mistakeDelayActive) {
        rightParts.push(
          el("span", { class: "srs-delay-pill" }, icon("lock", "icon-sm"), lockedByDelay ? "Delay 1.5s" : "Unlocked")
        );
        rightParts.push(
          el("button", {
            type: "button",
            class: "btn btn-secondary btn-sm",
            onClick: () => { state.delayActive = !state.delayActive; render(); }
          }, lockedByDelay ? "Skip delay" : "Wait 1.5s")
        );
      }
      if (isPass) {
        rightParts.push(
          el("button", {
            type: "button",
            class: "btn btn-ghost btn-sm",
            onClick: () => { state.overrideOutcome = "incorrect"; state.committedRating = null; render(); }
          }, "Mark incorrect")
        );
      } else {
        rightParts.push(
          el("button", {
            type: "button",
            class: "btn btn-secondary btn-sm",
            onClick: () => { state.overrideOutcome = "correct"; state.delayActive = false; state.committedRating = null; render(); }
          }, icon("undo", "icon-sm"), "Mark correct / Undo")
        );
        if (sc.synonymCandidate) {
          rightParts.push(
            el("button", {
              type: "button",
              class: "token-suggest-btn",
              disabled: state.synonymAdded,
              onClick: () => { state.synonymAdded = true; render(); }
            }, state.synonymAdded ? icon("check", "icon-sm") : icon("plus", "icon-sm"),
              state.synonymAdded
                ? "Added \"" + sc.synonymCandidate + "\""
                : "Add \"" + sc.synonymCandidate + "\" as deck synonym")
          );
        }
      }

      verdictStripe = el("div", {
        class: "vb-verdict-stripe",
        dataset: { verdict: isPass ? "pass" : "fail" }
      },
        el("div", { class: "vb-verdict-main" }, ...mainParts),
        el("div", { class: "srs-escape-row" }, ...rightParts)
      );
    } else {
      verdictStripe = state.flipRevealed
        ? el("div", { class: "vb-verdict-stripe" },
            el("div", { class: "vb-verdict-main" },
              icon("flip-card", "icon-sm")
            ),
            el("button", {
              type: "button",
              class: "btn btn-ghost btn-sm",
              onClick: () => { state.flipRevealed = false; state.committedRating = null; render(); }
            }, icon("eye-off", "icon-sm"), "Hide answer")
          )
        : null;
    }

    // Unified WaniKani-Style Rating Ribbon
    const ribbonWrap = el("div", { class: "vb-ribbon-wrap" });

    if (isFlip && !state.flipRevealed) {
      ribbonWrap.appendChild(
        el("div", { class: "vb-reveal-box" },
          el("button", {
            type: "button",
            class: "btn btn-primary vb-reveal-btn",
            onClick: () => { state.flipRevealed = true; render(); }
          }, "Reveal Answer", el("span", { class: "vb-enter-badge" }, "Space"))
        )
      );
    } else {
      const p = sc.intervalPreviews;
      const items = useFourCols
        ? [
            { key: "again", num: "1", label: "Again", interval: p.again.label },
            { key: "hard", num: "2", label: "Hard", interval: p.hard.label },
            { key: "good", num: "3", label: "Good", interval: p.good.label },
            { key: "easy", num: "4", label: "Easy", interval: p.easy.label }
          ]
        : isFlip
          ? [
              { key: "again", num: "1", label: "Missed it", interval: p.again.label },
              { key: "good", num: "2", label: "Got it", interval: p.good.label }
            ]
          : [
              { key: "again", num: "1", label: "Again", interval: p.again.label },
              { key: "good", num: "2", label: "Good", interval: p.good.label }
            ];

      const strip = el("div", {
        class: "fsrs-strip vb-fsrs-ribbon",
        role: "group",
        "aria-label": "Rate review",
        dataset: { cols: useFourCols ? "4" : "2" }
      },
        ...items.map((it) => {
          const isAuto = effectiveAuto === it.key;
          return el("button", {
            type: "button",
            class: "fsrs-btn" + (isAuto ? " vb-fsrs-auto" : ""),
            disabled: lockedByDelay,
            dataset: { rating: it.key, auto: isAuto ? "true" : "false" },
            onClick: () => commitReviewRating(it.key, it.label, it.interval)
          },
            el("span", { class: "fsrs-title-row" },
              el("span", { class: isAuto ? "vb-enter-badge" : "vb-key-badge" }, isAuto ? "↵" : it.num),
              el("span", null, it.label)
            ),
            el("span", { class: "fsrs-interval" }, it.interval)
          );
        })
      );
      ribbonWrap.appendChild(strip);
    }

    // Reference desk below ribbon
    const desk = el("div", { class: "srs-desk" });
    if (state.committedRating) {
      desk.appendChild(
        el("div", { class: "vb-toast", dataset: { tone: "pass" }, role: "status" },
          el("span", { class: "vb-row" }, icon("check", "icon-sm"),
            "Committed: " + state.committedRating.label + " (" + state.committedRating.interval + ") — advancing queue."),
          el("button", {
            type: "button",
            class: "btn btn-ghost btn-sm",
            onClick: () => { state.committedRating = null; render(); }
          }, icon("undo", "icon-sm"), "Undo")
        )
      );
    }

    if (!isFlip || state.flipRevealed) {
      desk.appendChild(
        el("div", { class: "srs-desk-grid" },
          el("div", { class: "srs-desk-col" },
            el("p", { class: "srs-answer-primary" }, sc.primaryAnswer),
            el("div", { class: "vb-row" },
              ...sc.secondaryAnswers.map((s) => el("span", { class: "srs-chip" }, s))
            ),
            ...sc.readings.map((r) =>
              el("p", { class: "vb-desk-text", lang: "ja" },
                el("strong", null, r.type + ": "), r.value)
            ),
            sc.strokePaths
              ? M.createStrokeOrderStrip(sc.strokePaths, sc.heroDisplay)
              : null
          ),
          el("div", { class: "srs-desk-col" },
            el("div", { class: "srs-ref-chips" },
              ...sc.components.map((cp) =>
                el("span", { class: "srs-chip srs-chip-entity", dataset: { entity: cp.kind } },
                  cp.char + " " + cp.name)
              )
            ),
            el("p", { class: "vb-desk-text" }, sc.mnemonic),
            el("p", { class: "vb-desk-note" }, sc.deckNote)
          )
        )
      );
    }

    return el("div", { class: "srs-study-shell" },
      el("header", { class: "srs-topbar" },
        el("button", {
          type: "button",
          class: "btn-icon",
          "aria-label": "Back to Study Studio",
          onClick: () => setSurface("dashboard")
        }, icon("home", "icon-sm")),
        el("span", { class: "srs-topbar-progress" }, "14 / 38"),
        el("button", {
          type: "button",
          class: "btn-icon",
          "aria-label": "Toggle grade tuning",
          onClick: () => {
            if (isFlip) state.flipFourButtons = !state.flipFourButtons;
            else state.showGradeTuning = !state.showGradeTuning;
            render();
          }
        }, icon("sliders", "icon-sm"))
      ),
      el("main", { class: "srs-study-stage" },
        el("article", { class: "srs-card", dataset: { entity: sc.entryKind } },
          cap,
          verdictStripe,
          ribbonWrap,
          desk
        )
      )
    );
  }

  // Keyboard shortcuts for Surface 3 intro progression & Surface 4 review ribbon
  document.addEventListener("keydown", (e) => {
    const tag = e.target && e.target.tagName;
    if (tag === "INPUT" || tag === "TEXTAREA") return;

    if (state.surface === "intro") {
      if (e.target && e.target.closest && e.target.closest('[role="tablist"]')) return;
      if (state.introPhase === "intro" || state.introPhase === "ready") {
        if (e.key === "ArrowRight") {
          e.preventDefault();
          advanceIntro();
        } else if (e.key === "ArrowLeft") {
          e.preventDefault();
          retreatIntro();
        }
      }
      return;
    }

    if (state.surface !== "review") return;
    const sc = getActiveScenario();
    const isFlip = sc.modality === "flip";
    if (isFlip && !state.flipRevealed && (e.key === " " || e.key === "Enter")) {
      e.preventDefault();
      state.flipRevealed = true;
      render();
      return;
    }
    const lockedByDelay = !isFlip && sc.mistakeDelayActive && state.delayActive;
    if (lockedByDelay) return;

    const useFourCols = isFlip ? state.flipFourButtons : state.showGradeTuning;
    const p = sc.intervalPreviews;
    if (e.key === "Enter" && !isFlip) {
      e.preventDefault();
      const outcome = state.overrideOutcome || sc.settledOutcome;
      const auto = outcome === "incorrect" ? "again" : "good";
      commitReviewRating(auto, auto === "again" ? "Again" : "Good", p[auto].label);
    } else if (e.key === "1") {
      commitReviewRating("again", isFlip && !useFourCols ? "Missed it" : "Again", p.again.label);
    } else if (e.key === "2") {
      if (useFourCols) commitReviewRating("hard", "Hard", p.hard.label);
      else commitReviewRating("good", isFlip ? "Got it" : "Good", p.good.label);
    } else if (e.key === "3" && useFourCols) {
      commitReviewRating("good", "Good", p.good.label);
    } else if (e.key === "4" && useFourCols) {
      commitReviewRating("easy", "Easy", p.easy.label);
    }
  });

  // =========================================================================
  // Root Render
  // =========================================================================
  function render() {
    document.body.dataset.surface = state.surface;
    renderToolbar();

    const app = document.getElementById("vb-app");
    if (!app) return;
    app.textContent = "";

    if (state.surface === "dashboard") {
      app.appendChild(renderAppHeader());
      app.appendChild(state.deckView ? renderDeckPageView() : renderDashboardView());
    } else if (state.surface === "prelesson") {
      app.appendChild(renderAppHeader());
      app.appendChild(renderPreLessonView());
    } else if (state.surface === "intro") {
      app.appendChild(renderAppHeader());
      app.appendChild(renderIntroView());
    } else if (state.surface === "review") {
      app.appendChild(renderReviewView());
    }
  }

  M.listenThemeMessages((msg) => {
    if (msg && msg.type === "momiji-mock-theme") {
      state.theme = msg.theme;
      renderToolbar();
    }
  });

  render();

  if (init.dialog) {
    unenrollTargetIdx = 0;
    unenrollDialog.open(decks[0]);
  }
})();
