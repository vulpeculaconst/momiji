(function () {
  "use strict";

  const M = window.MOMIJI_SRS_MOCK;
  if (!M) return;

  const { el, icon } = M;
  const init = M.getInitialParams();

  // Clone enrolled decks so inline overrides & toggles stay interactive
  const deckState = M.ENROLLED_DECKS.map((d) => ({
    enrollment: {
      ...d.enrollment,
      enabledCardTypes: [...d.enrollment.enabledCardTypes],
      effectiveCardTypes: [...d.enrollment.effectiveCardTypes]
    },
    coverage: { ...d.coverage }
  }));

  const state = {
    surface: ["dashboard", "prelesson", "intro", "review"].includes(init.surface) ? init.surface : "dashboard",
    theme: init.theme || "light",
    deckView: init.deckView,
    // Surface 2
    facetBudget: M.DEFAULT_SETTINGS.defaultLessonFacetBudget,
    budgetSaved: false,
    pickerMode: init.picker,
    includeLocked: init.includeLocked,
    triageChoices: {}, // entryId -> "learn" | "known" | "skip"
    pickerSelected: new Set(["rad_oto", "kan_mei", "voc_tokei", "voc_momiji"]),
    entryFacetOverrides: {}, // entryId -> Set of enabled cardTypes
    // Surface 3 (interleaved queue + adaptive step index)
    introEntryId: M.INTRO_ENTRIES.some((e) => e.entryId === init.introEntry) ? init.introEntry : M.INTRO_ENTRIES[0].entryId,
    introStepIndex: 0,
    introVisited: new Set([M.INTRO_ENTRIES.some((e) => e.entryId === init.introEntry) ? init.introEntry : M.INTRO_ENTRIES[0].entryId]),
    introPhase: init.introPhase === "quiz" ? "quiz" : init.introPhase === "ready" ? "ready" : "intro",
    quizInput: "",
    quizVerdict: null, // null | "pass" | "fail"
    // Surface 4
    reviewState: M.REVIEW_SCENARIOS[init.reviewState] ? init.reviewState : "typed-correct",
    showTuning: init.showTuning,
    flip4: init.flip4,
    tunedRating: null,
    delayLocked: true,
    synonymAdded: false,
    flippedOutcome: null,
    undoMessage: null
  };

  const toolbarEl = document.getElementById("mock-toolbar");
  const rootEl = document.getElementById("va-root");

  const unenrollDialog = M.createUnenrollDialog((deckItem, suspendUnique) => {
    const title = deckItem.enrollment.accessible ? deckItem.enrollment.title : "Revoked shared deck";
    state.undoMessage = "Preview: un-enrolled " + title + (suspendUnique ? " and suspended unique cards." : " (learned cards kept).");
    render();
  });
  document.body.appendChild(unenrollDialog.element);

  if (init.dialog) {
    setTimeout(() => unenrollDialog.open(deckState[0]), 60);
  }

  M.listenThemeMessages((msg) => {
    if (msg.type === "momiji-mock-theme" && (msg.theme === "light" || msg.theme === "dark")) {
      state.theme = msg.theme;
      renderToolbar();
    } else if (msg.type === "momiji-mock-surface" && msg.surface) {
      state.surface = msg.surface;
      render();
    }
  });

  function setSurface(surface) {
    state.surface = surface;
    state.undoMessage = null;
    if (surface === "review") {
      state.tunedRating = null;
      state.synonymAdded = false;
      state.flippedOutcome = null;
    }
    render();
  }

  function setTheme(theme) {
    state.theme = theme;
    M.applyTheme(theme);
    renderToolbar();
  }

  function entitySealIcon(kind) {
    return icon("entity-" + kind + "-seal-sm", "entity-seal-sm");
  }

  function entityHankoIcon(kind) {
    return icon("entity-" + kind + "-hanko", "entity-hanko-flat");
  }

  function coverageSegments(cov) {
    const total = Math.max(1, cov.totalEntries);
    const knownPct = (cov.knownEntries / total) * 100;
    const learnPct = ((cov.learnedEntries + cov.inProgressEntries) / total) * 100;
    const suspPct = (cov.suspendedEntries / total) * 100;
    return el("div", { class: "srs-cov-bar", role: "img", "aria-label": cov.knownEntries + " known, " + cov.learnedEntries + " learned, " + cov.newEntries + " new of " + cov.totalEntries + " entries" },
      knownPct > 0 ? el("span", { class: "srs-cov-seg", dataset: { kind: "known" }, style: "inline-size:" + knownPct.toFixed(1) + "%" }) : null,
      learnPct > 0 ? el("span", { class: "srs-cov-seg", dataset: { kind: "learning" }, style: "inline-size:" + learnPct.toFixed(1) + "%" }) : null,
      suspPct > 0 ? el("span", { class: "srs-cov-seg", dataset: { kind: "suspended" }, style: "inline-size:" + suspPct.toFixed(1) + "%" }) : null
    );
  }

  function renderToolbar() {
    toolbarEl.textContent = "";

    const surfaceGroup = el("div", { class: "mock-toolbar-group", role: "group", "aria-label": "Surface" },
      el("span", { class: "mock-toolbar-label" }, "Surface"),
      [
        ["dashboard", "Dashboard"],
        ["prelesson", "Pre-Lesson"],
        ["intro", "Lesson Intro"],
        ["review", "Review"]
      ].map(([key, label]) =>
        el("button", {
          type: "button",
          class: "mock-pill",
          "aria-pressed": state.surface === key ? "true" : "false",
          onClick: () => setSurface(key)
        }, label)
      )
    );

    const themeGroup = el("div", { class: "mock-toolbar-group", role: "group", "aria-label": "Theme" },
      el("span", { class: "mock-toolbar-label" }, "Theme"),
      el("button", {
        type: "button",
        class: "mock-pill",
        "aria-pressed": state.theme === "light" ? "true" : "false",
        onClick: () => setTheme("light")
      }, icon("sun", "icon-sm"), "Light"),
      el("button", {
        type: "button",
        class: "mock-pill",
        "aria-pressed": state.theme === "dark" ? "true" : "false",
        onClick: () => setTheme("dark")
      }, icon("moon", "icon-sm"), "Dark")
    );

    let ctxGroup = null;
    if (state.surface === "dashboard") {
      ctxGroup = el("div", { class: "mock-toolbar-group", role: "group", "aria-label": "Dashboard view" },
        el("span", { class: "mock-toolbar-label" }, "View"),
        el("button", {
          type: "button",
          class: "mock-pill",
          "aria-pressed": !state.deckView ? "true" : "false",
          onClick: () => { state.deckView = false; render(); }
        }, "Study Home"),
        el("button", {
          type: "button",
          class: "mock-pill",
          "aria-pressed": state.deckView ? "true" : "false",
          onClick: () => { state.deckView = true; render(); }
        }, "Deck Preview")
      );
    } else if (state.surface === "prelesson") {
      ctxGroup = el("div", { class: "mock-toolbar-group", role: "group", "aria-label": "Pre-lesson controls" },
        el("span", { class: "mock-toolbar-label" }, "Mode"),
        el("button", {
          type: "button",
          class: "mock-pill",
          "aria-pressed": !state.pickerMode ? "true" : "false",
          onClick: () => { state.pickerMode = false; render(); }
        }, "Auto-batch"),
        el("button", {
          type: "button",
          class: "mock-pill",
          "aria-pressed": state.pickerMode ? "true" : "false",
          onClick: () => { state.pickerMode = true; render(); }
        }, "Picker"),
        el("button", {
          type: "button",
          class: "mock-pill",
          "aria-pressed": state.includeLocked ? "true" : "false",
          onClick: () => { state.includeLocked = !state.includeLocked; render(); }
        }, "Locked")
      );
    } else if (state.surface === "intro") {
      ctxGroup = el("div", { class: "mock-toolbar-group", role: "group", "aria-label": "Intro queue" },
        el("span", { class: "mock-toolbar-label" }, "Queue"),
        M.INTRO_ENTRIES.map((it) => {
          const label = it.entryKind === "vocab" ? it.payload.displayForm : it.payload.character;
          return el("button", {
            type: "button",
            class: "mock-pill",
            "aria-pressed": state.introPhase === "intro" && state.introEntryId === it.entryId ? "true" : "false",
            onClick: () => jumpToIntroEntry(it.entryId)
          }, label);
        }),
        el("button", {
          type: "button",
          class: "mock-pill",
          "aria-pressed": state.introPhase === "ready" ? "true" : "false",
          onClick: () => { state.introPhase = "ready"; render(); }
        }, "Ready"),
        el("button", {
          type: "button",
          class: "mock-pill",
          "aria-pressed": state.introPhase === "quiz" ? "true" : "false",
          onClick: () => { state.introPhase = "quiz"; render(); }
        }, "Quiz")
      );
    } else if (state.surface === "review") {
      ctxGroup = el("div", { class: "mock-toolbar-group", role: "group", "aria-label": "Review scenario" },
        el("span", { class: "mock-toolbar-label" }, "Scenario"),
        Object.values(M.REVIEW_SCENARIOS).map((sc) =>
          el("button", {
            type: "button",
            class: "mock-pill",
            "aria-pressed": state.reviewState === sc.id ? "true" : "false",
            onClick: () => {
              state.reviewState = sc.id;
              state.tunedRating = null;
              state.delayLocked = sc.mistakeDelayActive;
              state.synonymAdded = false;
              state.flippedOutcome = null;
              state.undoMessage = null;
              render();
            }
          }, sc.id === "typed-correct" ? "Typed Pass" : sc.id === "typed-wrong" ? "Typed Wrong" : sc.id === "writing-misses" ? "Writing" : "Flip")
        ),
        el("button", {
          type: "button",
          class: "mock-pill",
          "aria-pressed": state.showTuning ? "true" : "false",
          onClick: () => { state.showTuning = !state.showTuning; render(); }
        }, "Grade tuning"),
        el("button", {
          type: "button",
          class: "mock-pill",
          "aria-pressed": state.flip4 ? "true" : "false",
          onClick: () => { state.flip4 = !state.flip4; render(); }
        }, "4-button self-grade")
      );
    }

    toolbarEl.append(surfaceGroup, themeGroup);
    if (ctxGroup) toolbarEl.appendChild(ctxGroup);
  }

  function renderAppHeader() {
    return el("header", { class: "srs-app-header" },
      el("div", { class: "srs-app-header-inner" },
        el("a", {
          href: "#study",
          class: "srs-brand",
          onClick: (e) => { e.preventDefault(); state.deckView = false; setSurface("dashboard"); }
        },
          icon("momiji-mark", "srs-brand-icon"),
          "Momiji",
          el("span", { class: "brand-kanji", lang: "ja" }, "紅葉")
        ),
        el("nav", { class: "va-header-nav", "aria-label": "Study navigation" },
          el("button", {
            type: "button",
            class: "va-nav-link",
            "aria-current": state.surface === "dashboard" ? "page" : undefined,
            onClick: () => { state.deckView = false; setSurface("dashboard"); }
          }, "Study"),
          el("button", {
            type: "button",
            class: "va-nav-link",
            "aria-current": state.surface === "prelesson" || state.surface === "intro" ? "page" : undefined,
            onClick: () => setSurface("prelesson")
          }, "Lessons"),
          el("button", {
            type: "button",
            class: "va-nav-link",
            onClick: () => setSurface("review")
          }, "Review")
        )
      )
    );
  }

  /* =========================================================================
   * Surface 1: Dashboard & Deck Page Preview
   * ========================================================================= */
  function renderDeckRow(deckItem, idx) {
    const enr = deckItem.enrollment;
    const cov = deckItem.coverage;
    const isRevoked = !enr.accessible;
    const isPaused = enr.status === "paused";
    const displayTitle = isRevoked ? "Revoked shared deck" : enr.title;

    const dueText = isRevoked
      ? "Access removed"
      : isPaused
        ? "Paused"
        : cov.dueReviewFacets > 0
          ? cov.dueReviewFacets + " due"
          : "All caught up";

    const capText = enr.dailyNewFacetsLimit === null
      ? "No cap"
      : cov.dailyNewFacetsUsed + "/" + enr.dailyNewFacetsLimit + " today";

    const facetButtons = M.CARD_TYPE_ORDER.map((ct) => {
      const meta = M.CARD_TYPE_META[ct];
      const active = enr.effectiveCardTypes.includes(ct);
      return el("button", {
        type: "button",
        class: "va-facet-btn",
        dataset: { entity: meta.entity },
        disabled: isRevoked,
        "aria-pressed": active ? "true" : "false",
        onClick: () => {
          if (active) {
            enr.effectiveCardTypes = enr.effectiveCardTypes.filter((x) => x !== ct);
          } else {
            enr.effectiveCardTypes = [...enr.effectiveCardTypes, ct];
          }
          enr.overrideCardTypes = true;
          render();
        }
      }, active ? icon("check", "icon-sm") : null, meta.label);
    });

    const drawer = el("details", { class: "va-disclosure" },
      el("summary", { class: "va-disclosure-summary" },
        icon("sliders", "icon-sm"),
        isRevoked ? "Manage revoked enrollment" : "Deck overrides",
        icon("chevron-down", "icon-sm va-chevron")
      ),
      el("div", { class: "va-drawer-body" },
        el("div", null,
          el("p", { class: "srs-sub-title" }, "Active card types"),
          isRevoked ? el("p", { class: "srs-muted" }, "Source deck is no longer shared with your account.") : null
        ),
        el("div", { class: "va-facet-pills", role: "group", "aria-label": "Card type overrides for " + displayTitle }, facetButtons),
        el("div", { class: "va-drawer-controls" },
          el("div", { class: "btn-strip", role: "group", "aria-label": "Enrollment status" },
            el("button", {
              type: "button",
              class: "btn-strip-item",
              disabled: isRevoked,
              "aria-pressed": enr.status === "active" ? "true" : "false",
              onClick: () => { enr.status = "active"; cov.enrollmentStatus = "active"; render(); }
            }, icon("play", "icon-sm"), "Active"),
            el("button", {
              type: "button",
              class: "btn-strip-item",
              disabled: isRevoked,
              "aria-pressed": enr.status === "paused" ? "true" : "false",
              onClick: () => { enr.status = "paused"; cov.enrollmentStatus = "paused"; render(); }
            }, icon("pause", "icon-sm"), "Paused")
          ),
          el("button", {
            type: "button",
            class: "btn btn-danger btn-sm",
            onClick: () => unenrollDialog.open(deckItem)
          }, icon("trash", "icon-sm"), "Un-enroll")
        ),
        el("div", { class: "va-drawer-meta" },
          el("span", null, "Daily new facets ", el("strong", null, capText))
        )
      )
    );

    const row = el("article", { class: "va-deck-row", dataset: { paused: isPaused || isRevoked ? "true" : "false" } },
      el("div", { class: "va-deck-row-top" },
        el("div", { class: "va-deck-title-wrap" },
          isRevoked
            ? el("span", { class: "va-deck-title-revoked" }, icon("lock", "icon-sm"), displayTitle)
            : el("button", {
                type: "button",
                class: "va-deck-title-btn",
                onClick: () => { state.deckView = true; render(); }
              }, displayTitle)
        ),
        el("span", { class: "va-deck-due", dataset: { hasDue: !isPaused && !isRevoked && cov.dueReviewFacets > 0 ? "true" : "false" } }, dueText)
      ),
      coverageSegments(cov),
      el("p", { class: "va-deck-stats" },
        el("span", null, cov.knownEntries + " known · " + cov.learnedEntries + " learned · " + cov.newEntries + " new")
      ),
      drawer
    );

    if (idx < deckState.length - 1) {
      return el("div", null, row, el("hr", { class: "va-deck-sep" }));
    }
    return row;
  }

  function renderDashboardPage() {
    const sum = M.GLOBAL_SUMMARY;
    const activeLesson = sum.activeLessonPreview;

    if (state.deckView) {
      const target = deckState[0];
      return el("main", { class: "srs-main" },
        el("div", { class: "va-deck-page" },
          el("button", {
            type: "button",
            class: "va-back-btn",
            onClick: () => { state.deckView = false; render(); }
          }, icon("arrow-left", "icon-sm"), "Back to Study"),
          el("div", { class: "va-hero-block" },
            el("h1", { class: "srs-page-title" }, target.enrollment.title),
            el("div", { class: "va-action-row" },
              el("button", {
                type: "button",
                class: "btn btn-primary",
                onClick: () => setSurface("review")
              }, "Review this deck (" + target.coverage.dueReviewFacets + ")"),
              el("button", {
                type: "button",
                class: "btn btn-secondary",
                onClick: () => setSurface("prelesson")
              }, "Learn this deck"),
              el("button", {
                type: "button",
                class: "btn btn-secondary",
                onClick: () => setSurface("review")
              }, "Practice deck")
            )
          ),
          el("div", { class: "va-deck-cov-block" },
            coverageSegments(target.coverage),
            el("p", { class: "srs-muted" },
              target.coverage.knownEntries + " known · " +
              target.coverage.learnedEntries + " learned · " +
              target.coverage.inProgressEntries + " in progress · " +
              target.coverage.newEntries + " new"
            )
          ),
          el("hr", { class: "srs-divider" }),
          el("div", { class: "va-enroll-row" },
            el("div", null,
              el("p", { class: "srs-sub-title" }, "Enrolled · Active"),
              el("p", { class: "srs-muted" }, "Daily new facets: 10/20 used today")
            ),
            el("button", {
              type: "button",
              class: "btn btn-danger btn-sm",
              onClick: () => unenrollDialog.open(target)
            }, icon("trash", "icon-sm"), "Un-enroll")
          ),
          el("dl", { class: "va-ledger" },
            [
              ["Due review facets", String(target.coverage.dueReviewFacets)],
              ["Learning queue", String(target.coverage.learningFacets)],
              ["Relearning queue", String(target.coverage.relearningFacets)],
              ["Known facets", String(target.coverage.knownFacets)],
              ["Suspended facets", String(target.coverage.suspendedFacets)],
              ["Total active facets", String(target.coverage.totalActiveFacets)]
            ].map(([k, v]) => el("div", { class: "va-ledger-row" }, el("dt", null, k), el("dd", null, v)))
          ),
          state.undoMessage ? el("p", { class: "va-status-note", role: "status" }, state.undoMessage) : null
        )
      );
    }

    return el("main", { class: "srs-main" },
      el("div", { class: "va-folio-grid" },
        el("section", { class: "va-folio-main", "aria-labelledby": "va-study-heading" },
          el("div", { class: "va-hero-block" },
            el("h1", { id: "va-study-heading", class: "srs-page-title" }, "Study"),
            el("div", { class: "va-action-row" },
              el("button", {
                type: "button",
                class: "btn btn-primary",
                onClick: () => setSurface("review")
              }, "Review " + sum.dueReviewsCount + " due"),
              el("button", {
                type: "button",
                class: "btn btn-secondary",
                onClick: () => setSurface("prelesson")
              }, "Learn " + sum.availableLessonsCount + " ready")
            )
          ),
          activeLesson ? el("button", {
            type: "button",
            class: "va-resume-strip",
            onClick: () => {
              state.introPhase = "intro";
              state.introEntryId = M.INTRO_ENTRIES[0].entryId;
              state.introStepIndex = 0;
              state.introVisited.add(state.introEntryId);
              setSurface("intro");
            }
          },
            el("span", { class: "va-resume-left" },
              icon("book-open", "icon-sm"),
              "Resume Genki I lesson"
            ),
            el("span", { class: "va-resume-meta" }, activeLesson.clearedCards + "/" + activeLesson.totalCards + " ", icon("arrow-right", "icon-sm"))
          ) : null,
          state.undoMessage ? el("p", { class: "va-status-note", role: "status" }, state.undoMessage) : null,
          el("hr", { class: "srs-divider" }),
          el("section", { "aria-labelledby": "va-decks-heading" },
            el("div", { class: "va-section-head" },
              el("h2", { id: "va-decks-heading", class: "srs-section-title" }, "Enrolled decks")
            ),
            el("div", { class: "va-deck-list" },
              deckState.map((d, i) => renderDeckRow(d, i))
            )
          )
        ),
        el("aside", { class: "va-aside", "aria-labelledby": "va-ledger-heading" },
          el("h2", { id: "va-ledger-heading", class: "srs-section-title" }, "Today’s Ledger"),
          el("dl", { class: "va-ledger" },
            [
              ["Reviews today", String(sum.reviewsTodayCount)],
              ["Lessons today", String(sum.lessonsTodayCount)],
              ["Learned cards", String(sum.totalLearnedCards)],
              ["Known cards", String(sum.knownCards)],
              ["Next due", sum.nextReviewDueAt]
            ].map(([k, v]) => el("div", { class: "va-ledger-row" }, el("dt", null, k), el("dd", null, v)))
          )
        )
      )
    );
  }

  /* =========================================================================
   * Surface 2: Pre-Lesson & Triage (42rem Structured Checklist Sheet)
   * ========================================================================= */
  function getEntryActiveFacets(entry) {
    if (!state.entryFacetOverrides[entry.entryId]) {
      return entry.facets.map((f) => f.cardType);
    }
    return entry.facets
      .map((f) => f.cardType)
      .filter((ct) => state.entryFacetOverrides[entry.entryId].has(ct));
  }

  function renderPreLessonPage() {
    const entries = state.pickerMode ? M.LESSON_POOL : M.LESSON_POOL.slice(0, 5);

    let activeFacetTotal = 0;
    let activeEntryCount = 0;
    for (const entry of entries) {
      const choice = state.triageChoices[entry.entryId] || (state.pickerMode ? (state.pickerSelected.has(entry.entryId) ? "learn" : "skip") : "learn");
      if (choice === "learn") {
        const count = getEntryActiveFacets(entry).length;
        if (count > 0) {
          activeFacetTotal += count;
          activeEntryCount += 1;
        }
      }
    }
    if (state.includeLocked) {
      for (const le of M.LOCKED_ENTRIES) {
        activeFacetTotal += le.facets.length;
        activeEntryCount += 1;
      }
    }

    const rowNodes = entries.map((entry, idx) => {
      const choice = state.triageChoices[entry.entryId] || (state.pickerMode ? (state.pickerSelected.has(entry.entryId) ? "learn" : "skip") : "learn");
      const enabledFacets = getEntryActiveFacets(entry);

      const setChoice = (next) => {
        state.triageChoices[entry.entryId] = next;
        if (state.pickerMode) {
          if (next === "learn") state.pickerSelected.add(entry.entryId);
          else state.pickerSelected.delete(entry.entryId);
        }
        render();
      };

      const facetToggle = entry.facets.length > 1
        ? el("details", { class: "va-disclosure" },
            el("summary", { class: "va-disclosure-summary" },
              "Select facets (" + enabledFacets.length + "/" + entry.facets.length + ")",
              icon("chevron-down", "icon-sm va-chevron")
            ),
            el("div", { class: "va-facet-pills" },
              entry.facets.map((f) => {
                const meta = M.CARD_TYPE_META[f.cardType];
                const isOn = enabledFacets.includes(f.cardType);
                return el("button", {
                  type: "button",
                  class: "va-facet-btn",
                  dataset: { entity: meta.entity },
                  "aria-pressed": isOn ? "true" : "false",
                  onClick: () => {
                    if (!state.entryFacetOverrides[entry.entryId]) {
                      state.entryFacetOverrides[entry.entryId] = new Set(entry.facets.map((x) => x.cardType));
                    }
                    const s = state.entryFacetOverrides[entry.entryId];
                    if (s.has(f.cardType)) s.delete(f.cardType);
                    else s.add(f.cardType);
                    render();
                  }
                }, isOn ? icon("check", "icon-sm") : null, meta.label);
              })
            )
          )
        : null;

      const row = el("article", { class: "va-triage-row", dataset: { state: choice } },
        el("div", { class: "va-triage-main" },
          el("span", { class: "srs-specimen-sm", dataset: { entity: entry.entryKind } }, entry.display),
          el("div", { class: "va-triage-info" },
            el("p", { class: "va-triage-title" },
              el("span", null, entry.primaryMeaning),
              entry.coveredByIdenticalKanji ? el("span", { class: "srs-chip" }, "Covered by kanji 日") : null
            ),
            el("div", { class: "va-triage-facets" },
              entry.facets.map((f) => {
                const meta = M.CARD_TYPE_META[f.cardType];
                const on = enabledFacets.includes(f.cardType);
                return el("span", { class: on ? "srs-chip srs-chip-entity" : "srs-chip", dataset: { entity: meta.entity } }, meta.label);
              })
            ),
            facetToggle
          )
        ),
        el("div", { class: "va-triage-actions", role: "group", "aria-label": "Triage action for " + entry.display },
          el("button", {
            type: "button",
            class: "va-triage-btn",
            dataset: { choice: "learn" },
            "aria-pressed": choice === "learn" ? "true" : "false",
            onClick: () => setChoice("learn")
          }, "Learn"),
          el("button", {
            type: "button",
            class: "va-triage-btn",
            dataset: { choice: "known" },
            "aria-pressed": choice === "known" ? "true" : "false",
            onClick: () => setChoice("known")
          }, choice === "known" ? "Undo known" : "Already know"),
          el("button", {
            type: "button",
            class: "va-triage-btn",
            dataset: { choice: "skip" },
            "aria-pressed": choice === "skip" ? "true" : "false",
            onClick: () => setChoice("skip")
          }, choice === "skip" ? "Undo skip" : "Skip")
        )
      );

      if (idx < entries.length - 1) {
        return el("div", null, row, el("hr", { class: "va-deck-sep" }));
      }
      return row;
    });

    const bypassCb = el("input", {
      type: "checkbox",
      id: "va-bypass-locked",
      class: "check-input",
      checked: state.includeLocked,
      onChange: (e) => { state.includeLocked = e.target.checked; render(); }
    });

    const lockedSection = el("details", { class: "va-disclosure", open: state.includeLocked ? true : undefined },
      el("summary", { class: "va-disclosure-summary" },
        icon("lock", "icon-sm"),
        "Locked prerequisites (" + M.LOCKED_ENTRIES.length + ")",
        icon("chevron-down", "icon-sm va-chevron")
      ),
      el("div", { class: "va-locked-body" },
        el("label", { class: "check-row", for: "va-bypass-locked" },
          bypassCb,
          el("span", null, "Bypass prerequisite locks and include in this batch")
        ),
        M.LOCKED_ENTRIES.map((le) =>
          el("div", { class: "va-locked-item" },
            el("span", { class: "srs-specimen-sm", dataset: { entity: le.entryKind } }, le.display),
            el("div", { class: "va-triage-info" },
              el("p", { class: "va-triage-title" },
                le.primaryMeaning,
                el("span", { class: "srs-chip" }, le.facets.length + " facets")
              ),
              el("div", { class: "va-locked-prereqs" },
                le.missingPrerequisites.map((mp) => {
                  const text = mp.reason === "below_stability"
                    ? mp.display + " · " + mp.currentStability.toFixed(1) + "d / " + mp.requiredStability.toFixed(1) + "d stability"
                    : mp.display + " · unlearned";
                  return el("span", { class: "srs-chip srs-chip-warn" }, text);
                })
              )
            )
          )
        )
      )
    );

    return el("main", { class: "srs-main" },
      el("div", { class: "va-sheet" },
        el("div", { class: "va-hero-block" },
          el("h1", { class: "srs-page-title" }, "Prepare lesson"),
          el("p", { class: "srs-muted" },
            el("span", { class: "srs-mono" }, activeFacetTotal + " active facets"),
            " across " + activeEntryCount + " entries"
          )
        ),
        el("div", { class: "va-prelesson-bar" },
          el("div", { class: "va-stepper", role: "group", "aria-label": "Facet budget" },
            el("button", {
              type: "button",
              class: "btn btn-secondary btn-icon",
              "aria-label": "Decrease facet budget",
              onClick: () => { state.facetBudget = Math.max(2, state.facetBudget - 2); state.budgetSaved = false; render(); }
            }, icon("minus", "icon-sm")),
            el("span", { class: "va-stepper-value", "aria-live": "polite" }, state.facetBudget + " facets"),
            el("button", {
              type: "button",
              class: "btn btn-secondary btn-icon",
              "aria-label": "Increase facet budget",
              onClick: () => { state.facetBudget = Math.min(30, state.facetBudget + 2); state.budgetSaved = false; render(); }
            }, icon("plus", "icon-sm")),
            el("button", {
              type: "button",
              class: "btn btn-ghost btn-sm",
              onClick: () => { state.budgetSaved = true; render(); }
            }, state.budgetSaved ? "Saved" : "Save as default")
          ),
          el("div", { class: "btn-strip", role: "group", "aria-label": "Selection mode" },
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
        el("div", { class: "va-triage-list" }, rowNodes),
        el("hr", { class: "srs-divider" }),
        lockedSection,
        el("div", { class: "va-prelesson-foot" },
          el("button", {
            type: "button",
            class: "btn btn-primary",
            disabled: activeFacetTotal === 0,
            onClick: () => {
              state.introPhase = "intro";
              state.introEntryId = M.INTRO_ENTRIES[0].entryId;
              state.introStepIndex = 0;
              state.introVisited = new Set([state.introEntryId]);
              setSurface("intro");
            }
          }, "Start lesson (" + activeFacetTotal + " facets)", icon("arrow-right", "icon-sm"))
        )
      )
    );
  }

  /* =========================================================================
   * Surface 3: Lesson Intro & Interactive Learn-Check Quiz (44rem Tab Folio)
   * ========================================================================= */
  function entryDisplayLabel(entry) {
    return entry.entryKind === "vocab" ? entry.payload.displayForm : entry.payload.character;
  }

  function jumpToIntroEntry(entryId) {
    state.introPhase = "intro";
    state.introEntryId = entryId;
    state.introStepIndex = 0;
    state.introVisited.add(entryId);
    render();
  }

  function syncActiveStepFromDOM() {
    const tabs = Array.from(rootEl.querySelectorAll('[role="tab"]'));
    const activeTabIdx = tabs.findIndex((t) => t.getAttribute("aria-selected") === "true");
    if (activeTabIdx >= 0) state.introStepIndex = activeTabIdx;
  }

  function goIntroNext() {
    if (state.introPhase === "ready") {
      state.introPhase = "quiz";
      state.quizVerdict = null;
      render();
      return;
    }
    if (state.introPhase !== "intro") return;
    syncActiveStepFromDOM();
    const idx = Math.max(0, M.INTRO_ENTRIES.findIndex((e) => e.entryId === state.introEntryId));
    const entry = M.INTRO_ENTRIES[idx];
    state.introVisited.add(entry.entryId);
    if (state.introStepIndex < entry.steps.length - 1) {
      state.introStepIndex += 1;
    } else if (idx < M.INTRO_ENTRIES.length - 1) {
      const next = M.INTRO_ENTRIES[idx + 1];
      state.introEntryId = next.entryId;
      state.introStepIndex = 0;
      state.introVisited.add(next.entryId);
    } else {
      state.introPhase = "ready";
    }
    render();
  }

  function goIntroPrev() {
    if (state.introPhase === "ready") {
      const last = M.INTRO_ENTRIES[M.INTRO_ENTRIES.length - 1];
      state.introPhase = "intro";
      state.introEntryId = last.entryId;
      state.introStepIndex = last.steps.length - 1;
      render();
      return;
    }
    if (state.introPhase !== "intro") return;
    syncActiveStepFromDOM();
    const idx = Math.max(0, M.INTRO_ENTRIES.findIndex((e) => e.entryId === state.introEntryId));
    if (state.introStepIndex > 0) {
      state.introStepIndex -= 1;
    } else if (idx > 0) {
      const prev = M.INTRO_ENTRIES[idx - 1];
      state.introEntryId = prev.entryId;
      state.introStepIndex = prev.steps.length - 1;
    } else {
      return;
    }
    render();
  }

  function buildTabs(steps, panelBuilders, idPrefix, activeIdx, onSelect) {
    const safeIdx = Math.max(0, Math.min(steps.length - 1, activeIdx || 0));
    const wrap = el("div", { class: "va-tabs-wrap" });
    const tablist = el("div", {
      class: "srs-tablist",
      role: "tablist",
      focusgroup: "tablist nomemory",
      "aria-label": "Lesson steps"
    });
    const panels = [];

    steps.forEach((step, idx) => {
      const tabId = idPrefix + "-tab-" + step.id;
      const panelId = idPrefix + "-panel-" + step.id;
      const isSelected = idx === safeIdx;
      const tabBtn = el("button", {
        type: "button",
        role: "tab",
        id: tabId,
        class: "srs-tab",
        "aria-selected": isSelected ? "true" : "false",
        "aria-controls": panelId,
        focusgroupstart: isSelected ? true : undefined,
        tabindex: isSelected ? "0" : "-1",
        onClick: () => { if (typeof onSelect === "function") onSelect(idx); }
      }, step.label);
      tablist.appendChild(tabBtn);

      const panelAttrs = {
        role: "tabpanel",
        id: panelId,
        "aria-labelledby": tabId
      };
      if (isSelected) panelAttrs.tabindex = "0";
      else panelAttrs.hidden = "until-found";

      panels.push(el("div", panelAttrs,
        el("div", { class: "srs-tabpanel-inner" }, panelBuilders[idx]())
      ));
    });

    wrap.append(tablist, ...panels);
    M.wireTablist(tablist);
    return wrap;
  }

  function renderIntroEntryContent(entry, activeStepIdx, onStepChange) {
    const p = entry.payload;
    const prefix = "va-" + entry.entryId;

    if (entry.entryKind === "radical") {
      return buildTabs(entry.steps, [
        () => el("div", { class: "va-panel-stack" },
          el("dl", { class: "va-meta-dl" },
            el("div", null, el("dt", null, "Japanese name"), el("dd", { lang: "ja" }, p.japaneseName)),
            el("div", null, el("dt", null, "Origin kanji"), el("dd", null,
              el("span", { class: "srs-chip srs-chip-entity", dataset: { entity: "kanji" } }, p.originKanji.character + " · " + p.originKanji.primaryMeaning)
            ))
          ),
          el("div", { class: "srs-ref-chips" },
            el("span", { class: "srs-chip srs-chip-entity", dataset: { entity: "radical" } }, icon("position-hen", "icon-sm"), "Left · hen")
          ),
          M.renderRichDoc(p.meaningMnemonic),
          el("div", { class: "va-note-box" },
            el("h3", { class: "srs-sub-title" }, "Deck note"),
            M.renderRichDoc(p.deckNote)
          )
        )
      ], prefix, activeStepIdx, onStepChange);
    }

    if (entry.entryKind === "kanji") {
      const onList = p.readings.filter((r) => r.type === "on");
      const kunList = p.readings.filter((r) => r.type === "kun");
      const nanoriList = p.readings.filter((r) => r.type === "nanori");

      return buildTabs(entry.steps, [
        () => el("div", { class: "va-panel-stack" },
          el("div", { class: "srs-ref-chips" },
            p.components.map((c) =>
              el("span", { class: "srs-chip srs-chip-entity", dataset: { entity: c.kind } },
                icon(c.position === "hen" ? "position-hen" : "position-tsukuri", "icon-sm"),
                c.character + " · " + c.displayName
              )
            )
          ),
          M.renderRichDoc(p.meaningMnemonic),
          el("div", { class: "va-note-box" },
            el("h3", { class: "srs-sub-title" }, "Deck note"),
            M.renderRichDoc(p.deckNote)
          )
        ),
        () => el("div", { class: "va-panel-stack" },
          el("ul", { class: "va-reading-list" },
            [
              ["On’yomi", onList],
              ["Kun’yomi", kunList],
              ["Nanori", nanoriList]
            ].map(([label, items]) =>
              el("li", { class: "va-reading-row" },
                el("span", { class: "va-reading-type" }, label),
                el("span", { class: "va-reading-kana", lang: "ja" },
                  items.map((r) => r.reading + r.okurigana).join(" · ")
                ),
                items.some((r) => r.isPrimary) ? el("span", { class: "srs-chip" }, "Primary") : null
              )
            )
          ),
          M.renderRichDoc(p.readingMnemonic)
        ),
        () => el("div", { class: "va-panel-stack" },
          M.createGuidedTrace(M.STROKES_MEI, "明", 0),
          el("hr", { class: "srs-divider srs-divider-inset" }),
          el("h3", { class: "srs-sub-title" }, "Attached vocabulary"),
          el("div", { class: "va-vocab-grid" },
            p.attachedVocab.map((v) => {
              const r = v.readings[0];
              return el("div", { class: "va-vocab-card" },
                el("div", { class: "va-vocab-head" },
                  el("span", { class: "va-vocab-word", lang: "ja" }, v.displayForm + " · " + v.primaryReading),
                  el("span", { class: "va-vocab-gloss" }, v.primaryMeaning)
                ),
                r.reusedFromKanji
                  ? el("span", { class: "srs-chip srs-chip-success" }, "Reused · " + r.readingKana)
                  : el("span", { class: "srs-chip srs-chip-warn" }, "Irregular · " + r.readingKana)
              );
            })
          )
        )
      ], prefix, activeStepIdx, onStepChange);
    }

    // Vocab
    return buildTabs(entry.steps, [
      () => el("div", { class: "va-panel-stack" },
        el("div", { class: "srs-ref-chips" },
          p.kanji.map((k) =>
            el("span", { class: "srs-chip srs-chip-entity", dataset: { entity: "kanji" } }, k.character + " · " + k.primaryMeaning)
          )
        ),
        el("div", { class: "srs-ref-chips" },
          p.senses.map((s) =>
            el("span", { class: "srs-chip" }, s.pos.join(", "))
          )
        ),
        M.renderRichDoc(p.meaningMnemonic),
        el("div", { class: "va-note-box" },
          el("h3", { class: "srs-sub-title" }, "Deck note"),
          M.renderRichDoc(p.deckNote)
        )
      ),
      () => el("div", { class: "va-panel-stack" },
        el("div", { class: "va-vocab-grid" },
          p.kanjiReadingHints.map((h) =>
            el("div", { class: "va-vocab-card" },
              el("span", { class: "va-vocab-word", lang: "ja" }, h.kanjiCharacter + " → " + h.readingKana),
              h.reusedFromKanji
                ? el("span", { class: "srs-chip srs-chip-success" }, "Reused from kanji")
                : el("span", { class: "srs-chip srs-chip-warn" }, "Irregular / new")
            )
          )
        ),
        M.renderRichDoc(p.readingMnemonic)
      )
    ], prefix, activeStepIdx, onStepChange);
  }

  function renderQueueRail() {
    const isQuizSlotActive = state.introPhase === "ready" || state.introPhase === "quiz";
    return el("nav", { class: "va-wk-rail", "aria-label": "Lesson queue" },
      M.INTRO_ENTRIES.map((it) => {
        const label = entryDisplayLabel(it);
        const isCurrent = state.introPhase === "intro" && it.entryId === state.introEntryId;
        const isVisited = state.introVisited.has(it.entryId);
        return el("button", {
          type: "button",
          class: "va-wk-item",
          dataset: { entity: it.entryKind },
          "aria-current": isCurrent ? "step" : undefined,
          "aria-label": label + (isVisited ? " (visited)" : ""),
          onClick: () => jumpToIntroEntry(it.entryId)
        },
          label,
          isVisited && !isCurrent ? el("span", { class: "va-wk-check", "aria-hidden": "true" }, icon("check", "icon-sm")) : null
        );
      }),
      el("span", { class: "va-wk-sep", "aria-hidden": "true" }),
      el("button", {
        type: "button",
        class: "va-wk-item va-wk-quiz",
        "aria-current": isQuizSlotActive ? "step" : undefined,
        onClick: () => { state.introPhase = "ready"; render(); }
      }, "Quiz")
    );
  }

  function renderReadySlide() {
    const totalCards = M.QUIZ_PREVIEW.progress.totalCards;
    return el("main", { class: "srs-main" },
      el("div", { class: "va-intro-folio" },
        el("section", { class: "va-ready-slide", "aria-labelledby": "va-ready-heading" },
          el("h1", { id: "va-ready-heading", class: "srs-page-title" }, "Ready for the quiz?"),
          el("p", { class: "va-ready-summary" },
            el("strong", null, totalCards + " cards"),
            " · " + M.INTRO_ENTRIES.length + " items"
          ),
          el("div", { class: "va-ready-actions" },
            el("button", {
              type: "button",
              class: "btn btn-ghost",
              onClick: () => {
                state.introPhase = "intro";
                state.introEntryId = M.INTRO_ENTRIES[0].entryId;
                state.introStepIndex = 0;
                render();
              }
            }, icon("arrow-left", "icon-sm"), "Back to lessons"),
            el("button", {
              type: "button",
              class: "btn btn-primary",
              onClick: () => { state.introPhase = "quiz"; state.quizVerdict = null; render(); }
            }, "Start Quiz", icon("arrow-right", "icon-sm"))
          )
        ),
        renderQueueRail()
      )
    );
  }

  function renderQuizPreview() {
    const q = M.QUIZ_PREVIEW;
    const c = q.currentCard;
    const pct = (q.progress.clearedCards / q.progress.totalCards) * 100;

    const inputEl = el("input", {
      type: "text",
      class: "srs-input",
      placeholder: c.placeholder,
      value: state.quizInput,
      "aria-label": c.promptCue + " reading for " + c.display,
      onInput: (e) => { state.quizInput = e.target.value; }
    });

    const handleSubmit = (e) => {
      e.preventDefault();
      const val = state.quizInput.trim();
      if (!val) return;
      const ok = c.expectedAll.includes(val) || val === "めい" || val === "mei";
      state.quizVerdict = ok ? "pass" : "fail";
      render();
    };

    return el("main", { class: "srs-main" },
      el("div", { class: "va-intro-folio" },
        el("div", { class: "va-batch-rail" },
          el("button", {
            type: "button",
            class: "va-back-btn",
            onClick: () => { state.introPhase = "ready"; state.quizVerdict = null; render(); }
          }, icon("arrow-left", "icon-sm"), "Back to lessons"),
          el("h1", { class: "va-batch-pos" }, "Learn-Check")
        ),
        el("div", { class: "va-quiz-progress" },
          el("div", { class: "va-quiz-progress-row" },
            el("span", null, q.progress.clearedCards + "/" + q.progress.totalCards + " cleared")
          ),
          el("div", { class: "srs-cov-bar" },
            el("span", { class: "srs-cov-seg", dataset: { kind: "known" }, style: "inline-size:" + pct.toFixed(1) + "%" })
          )
        ),
        el("section", { class: "srs-card", dataset: { entity: c.entryKind }, "aria-label": "Learn-Check card" },
          el("div", { class: "srs-cap" },
            el("div", { class: "srs-cap-top" },
              entityHankoIcon(c.entryKind),
              el("span", { class: "srs-prompt-cue" }, c.promptCue)
            ),
            el("div", { class: "srs-hero", dataset: { kind: "single" }, lang: "ja" }, c.display),
            el("div", { class: "srs-cap-meta" })
          ),
          state.quizVerdict ? el("div", { class: "va-verdict-bar", dataset: { outcome: state.quizVerdict } },
            el("div", { class: "va-verdict-main" },
              el("span", { class: "va-verdict-lead" },
                icon(state.quizVerdict === "pass" ? "check" : "x-circle", "icon-sm"),
                state.quizVerdict === "pass" ? "Cleared · " + c.expectedPrimary : "Try again · Expected " + c.expectedAll.join(" / ")
              ),
              el("button", {
                type: "button",
                class: "btn btn-secondary btn-sm",
                onClick: () => { state.quizVerdict = null; state.quizInput = ""; render(); }
              }, "Reset")
            )
          ) : null,
          el("div", { class: "srs-desk" },
            el("form", { class: "va-quiz-form", onSubmit: handleSubmit },
              inputEl,
              el("div", { class: "va-quiz-actions" },
                el("button", { type: "submit", class: "btn btn-primary" }, "Check answer")
              )
            ),
            el("details", { class: "va-disclosure" },
              el("summary", { class: "va-disclosure-summary" },
                icon("info", "icon-sm"),
                "Show mnemonic hint",
                icon("chevron-down", "icon-sm va-chevron")
              ),
              el("p", { class: "srs-muted" }, c.hint)
            )
          )
        ),
        el("div", null,
          el("p", { class: "va-ref-heading" }, "Up next"),
          el("div", { class: "va-lookahead" },
            q.upcomingCards.map((uc) =>
              el("span", { class: "srs-chip srs-chip-entity", dataset: { entity: uc.entryKind } }, uc.display + " · " + uc.label)
            )
          )
        )
      )
    );
  }

  function renderIntroPage() {
    if (state.introPhase === "quiz") return renderQuizPreview();
    if (state.introPhase === "ready") return renderReadySlide();

    const idx = Math.max(0, M.INTRO_ENTRIES.findIndex((e) => e.entryId === state.introEntryId));
    const entry = M.INTRO_ENTRIES[idx];
    const p = entry.payload;
    state.introVisited.add(entry.entryId);
    state.introStepIndex = Math.max(0, Math.min(entry.steps.length - 1, state.introStepIndex));
    const isVeryStart = idx === 0 && state.introStepIndex === 0;
    const glyphText = entryDisplayLabel(entry);
    const kindLabel = entry.entryKind === "radical" ? "Radical" : entry.entryKind === "kanji" ? "Kanji" : "Vocabulary";

    const capHero = entry.entryKind === "vocab"
      ? el("div", { class: "srs-hero", dataset: { kind: "vocab" } }, M.renderFurigana(p.furiganaSegments))
      : el("div", { class: "srs-hero", dataset: { kind: "single" }, lang: "ja" }, glyphText);

    return el("main", { class: "srs-main" },
      el("div", { class: "va-intro-folio" },
        el("section", { class: "va-intro-cap", dataset: { entity: entry.entryKind } },
          el("div", { class: "va-intro-cap-top" },
            el("span", { class: "va-entity-label" }, entitySealIcon(entry.entryKind), kindLabel)
          ),
          capHero,
          el("h1", { class: "va-intro-meaning" }, p.meanings[0].text),
          p.meanings.length > 1
            ? el("p", { class: "va-intro-sub" }, p.meanings.slice(1).map((m) => m.text).join(" · "))
            : null
        ),
        renderIntroEntryContent(entry, state.introStepIndex, (newStepIdx) => { state.introStepIndex = newStepIdx; }),
        el("div", { class: "va-intro-nav" },
          el("button", {
            type: "button",
            class: "btn btn-secondary",
            disabled: isVeryStart,
            onClick: goIntroPrev
          }, icon("arrow-left", "icon-sm"), "Previous"),
          el("button", {
            type: "button",
            class: "btn btn-primary",
            onClick: goIntroNext
          }, "Next", icon("arrow-right", "icon-sm"))
        ),
        renderQueueRail()
      )
    );
  }

  /* =========================================================================
   * Surface 4: SRS Review — Flush In-Place Verdict Bar
   * ========================================================================= */
  function renderReviewPage() {
    const sc = M.REVIEW_SCENARIOS[state.reviewState] || M.REVIEW_SCENARIOS["typed-correct"];
    const capHero = sc.heroRuby
      ? el("div", { class: "srs-hero", dataset: { kind: sc.heroKind } }, M.renderFurigana(sc.heroRuby))
      : el("div", { class: "srs-hero", dataset: { kind: sc.heroKind }, lang: "ja" }, sc.heroDisplay);

    let verdictBand = null;
    if (sc.id === "typed-correct") {
      const activeRating = state.tunedRating || "good";
      const activeInterval = sc.intervalPreviews[activeRating].label;
      const capRating = activeRating.charAt(0).toUpperCase() + activeRating.slice(1);

      verdictBand = el("div", { class: "va-verdict-bar", dataset: { outcome: "pass" } },
        el("div", { class: "va-verdict-main" },
          el("span", { class: "va-verdict-lead" },
            icon("check", "icon-sm"),
            "Correct",
            el("span", { class: "va-verdict-schedule" }, "· " + capRating + " · " + activeInterval)
          ),
          el("div", { class: "va-verdict-actions" },
            el("button", {
              type: "button",
              class: "btn btn-ghost btn-sm",
              onClick: () => { state.undoMessage = "Preview: overridden to Incorrect (Again · 15m)."; render(); }
            }, "Mark incorrect"),
            el("button", {
              type: "button",
              class: "btn btn-primary btn-sm",
              onClick: () => { state.reviewState = "typed-wrong"; state.delayLocked = true; state.tunedRating = null; state.undoMessage = null; render(); }
            }, "Next card", icon("arrow-right", "icon-sm"), el("span", { class: "va-enter-glyph", "aria-hidden": "true" }, "↵"))
          )
        ),
        state.showTuning ? el("div", { class: "va-tune-row", role: "group", "aria-label": "Optional grade tuning" },
          el("span", { class: "va-tune-label" }, "Tune:"),
          el("button", {
            type: "button",
            class: "va-tune-pill",
            "aria-pressed": state.tunedRating === "hard" ? "true" : "false",
            onClick: () => { state.tunedRating = state.tunedRating === "hard" ? null : "hard"; render(); }
          }, "Hard · " + sc.intervalPreviews.hard.label),
          el("button", {
            type: "button",
            class: "va-tune-pill",
            "aria-pressed": state.tunedRating === "easy" ? "true" : "false",
            onClick: () => { state.tunedRating = state.tunedRating === "easy" ? null : "easy"; render(); }
          }, "Easy · " + sc.intervalPreviews.easy.label)
        ) : null
      );
    } else if (sc.id === "typed-wrong") {
      verdictBand = el("div", { class: "va-verdict-bar", dataset: { outcome: "fail" } },
        el("div", { class: "va-verdict-main" },
          el("span", { class: "va-verdict-lead" },
            icon("x-circle", "icon-sm"),
            "Incorrect",
            el("span", { class: "va-verdict-schedule" }, "· Again · " + sc.intervalPreviews.again.label)
          ),
          el("div", { class: "va-verdict-actions" },
            el("button", {
              type: "button",
              class: "va-delay-btn",
              "aria-pressed": state.delayLocked ? "true" : "false",
              onClick: () => { state.delayLocked = !state.delayLocked; render(); }
            }, icon(state.delayLocked ? "lock" : "unlock", "icon-sm"), state.delayLocked ? "Wait 1.5s" : "Unlocked"),
            el("button", {
              type: "button",
              class: "btn btn-primary btn-sm",
              disabled: state.delayLocked,
              onClick: () => { state.reviewState = "writing-misses"; state.tunedRating = null; state.undoMessage = null; render(); }
            }, "Next card", icon("arrow-right", "icon-sm"))
          )
        )
      );
    } else if (sc.id === "writing-misses") {
      const activeRating = state.tunedRating || "good";
      const activeInterval = sc.intervalPreviews[activeRating].label;
      const capRating = activeRating.charAt(0).toUpperCase() + activeRating.slice(1);

      verdictBand = el("div", { class: "va-verdict-bar", dataset: { outcome: "pass" } },
        el("div", { class: "va-verdict-main" },
          el("span", { class: "va-verdict-lead" },
            icon("check", "icon-sm"),
            "Correct",
            el("span", { class: "srs-chip" }, sc.summaryBadge),
            el("span", { class: "va-verdict-schedule" }, "· " + capRating + " · " + activeInterval)
          ),
          el("div", { class: "va-verdict-actions" },
            el("button", {
              type: "button",
              class: "btn btn-primary btn-sm",
              onClick: () => { state.reviewState = "flip"; state.tunedRating = null; state.undoMessage = null; render(); }
            }, "Next card", icon("arrow-right", "icon-sm"))
          )
        ),
        state.showTuning ? el("div", { class: "va-tune-row", role: "group", "aria-label": "Optional writing grade tuning" },
          el("span", { class: "va-tune-label" }, "Tune:"),
          el("button", {
            type: "button",
            class: "va-tune-pill",
            "aria-pressed": state.tunedRating === "hard" ? "true" : "false",
            onClick: () => { state.tunedRating = state.tunedRating === "hard" ? null : "hard"; render(); }
          }, "Hard · " + sc.intervalPreviews.hard.label)
        ) : null
      );
    } else {
      // Flip self-grade
      const rateClick = (key, label) => {
        state.flippedOutcome = key + " · " + label;
        render();
      };

      verdictBand = el("div", { class: "va-flip-area" },
        state.flip4
          ? el("div", { class: "fsrs-strip", role: "group", "aria-label": "FSRS rating" },
              [
                ["1", "Again", sc.intervalPreviews.again.label],
                ["2", "Hard", sc.intervalPreviews.hard.label],
                ["3", "Good", sc.intervalPreviews.good.label],
                ["4", "Easy", sc.intervalPreviews.easy.label]
              ].map(([num, label, iv]) =>
                el("button", {
                  type: "button",
                  class: "fsrs-btn",
                  "data-pressed": state.flippedOutcome === label + " · " + iv ? "true" : undefined,
                  onClick: () => rateClick(label, iv)
                },
                  el("span", { class: "fsrs-title-row" }, el("span", { class: "kbd-pill" }, num), label),
                  el("span", { class: "fsrs-interval" }, iv)
                )
              )
            )
          : el("div", { class: "va-two-btn-strip", role: "group", "aria-label": "Self-grade rating" },
              el("button", {
                type: "button",
                class: "btn btn-secondary",
                "aria-pressed": state.flippedOutcome === "Missed it · " + sc.intervalPreviews.again.label ? "true" : "false",
                onClick: () => rateClick("Missed it", sc.intervalPreviews.again.label)
              },
                el("span", { class: "fsrs-title-row" }, "Missed it"),
                el("span", { class: "fsrs-interval" }, sc.intervalPreviews.again.label)
              ),
              el("button", {
                type: "button",
                class: "btn btn-primary",
                "aria-pressed": state.flippedOutcome === "Got it · " + sc.intervalPreviews.good.label ? "true" : "false",
                onClick: () => rateClick("Got it", sc.intervalPreviews.good.label)
              },
                el("span", { class: "fsrs-title-row" }, "Got it"),
                el("span", { class: "fsrs-interval" }, sc.intervalPreviews.good.label)
              )
            ),
        state.flippedOutcome ? el("p", { class: "srs-muted srs-mono", role: "status" }, "Scheduled: " + state.flippedOutcome) : null
      );
    }

    const deskTop = [];
    if (sc.id === "typed-wrong") {
      deskTop.push(
        el("div", { class: "srs-desk-col" },
          el("p", { class: "va-typed-echo" }, "You typed: ", el("strong", null, sc.typedValue)),
          el("ul", { class: "srs-diff-list", "aria-label": "Answer comparison" },
            sc.diff.map((d) => {
              const iconName = d.status === "hit" ? "check" : d.status === "wrong" ? "close" : "plus";
              return el("li", { class: "srs-diff-chip", dataset: { diff: d.status } },
                icon(iconName, "icon-sm"),
                d.text
              );
            })
          ),
          el("div", { class: "srs-escape-row" },
            el("button", {
              type: "button",
              class: "btn btn-secondary btn-sm",
              onClick: () => { state.undoMessage = "Preview: undone — marked correct (Good · " + sc.intervalPreviews.good.label + ")."; render(); }
            }, icon("undo", "icon-sm"), "Mark correct / Undo"),
            el("button", {
              type: "button",
              class: "token-suggest-btn",
              disabled: state.synonymAdded,
              onClick: () => { state.synonymAdded = true; render(); }
            }, state.synonymAdded ? icon("check", "icon-sm") : icon("plus", "icon-sm"), state.synonymAdded ? "Added to deck synonyms" : "Add “" + sc.synonymCandidate + "” as deck synonym")
          )
        ),
        el("hr", { class: "srs-divider srs-divider-inset" })
      );
    } else if (sc.id === "writing-misses") {
      deskTop.push(
        el("div", { class: "va-mini-writing-block" },
          M.createStrokeOrderStrip(sc.strokePaths || M.STROKES_MEI, sc.heroDisplay)
        ),
        el("hr", { class: "srs-divider srs-divider-inset" })
      );
    }

    return el("div", { class: "srs-study-shell" },
      el("header", { class: "srs-topbar" },
        el("button", {
          type: "button",
          class: "btn-icon",
          "aria-label": "Exit review to Study dashboard",
          onClick: () => setSurface("dashboard")
        }, icon("home", "icon-md")),
        el("span", { class: "srs-topbar-progress" }, "14 / 38"),
        el("button", {
          type: "button",
          class: "btn-icon",
          "aria-label": "Toggle grade tuning",
          onClick: () => { state.showTuning = !state.showTuning; render(); }
        }, icon("settings", "icon-md"))
      ),
      el("main", { class: "srs-study-stage" },
        el("article", { class: "srs-card", dataset: { entity: sc.entryKind } },
          el("div", { class: "srs-cap" },
            el("div", { class: "srs-cap-top" },
              entityHankoIcon(sc.entryKind),
              el("span", { class: "srs-prompt-cue" }, sc.promptCue)
            ),
            capHero,
            el("div", { class: "srs-cap-meta" })
          ),
          verdictBand,
          el("div", { class: "srs-desk" },
            ...deskTop,
            state.undoMessage ? el("p", { class: "va-status-note", role: "status" }, state.undoMessage) : null,
            el("div", { class: "srs-desk-grid" },
              el("div", { class: "srs-desk-col" },
                el("div", null,
                  el("p", { class: "srs-answer-primary" }, sc.primaryAnswer),
                  el("p", { class: "srs-muted" }, sc.secondaryAnswers.join(" · "))
                ),
                el("div", null,
                  sc.readings.map((r) =>
                    el("p", { class: "srs-muted" },
                      el("strong", null, r.type + ": "),
                      el("span", { lang: "ja" }, r.value)
                    )
                  )
                )
              ),
              el("div", { class: "srs-desk-col" },
                el("div", { class: "srs-ref-chips" },
                  sc.components.map((c) =>
                    el("span", { class: "srs-chip srs-chip-entity", dataset: { entity: c.kind } }, c.char + " · " + c.name)
                  )
                ),
                el("p", { class: "srs-muted" }, sc.mnemonic),
                el("p", { class: "srs-muted" }, el("strong", null, "Deck note: "), sc.deckNote)
              )
            )
          )
        )
      )
    );
  }

  function render() {
    document.body.dataset.surface = state.surface;
    renderToolbar();
    rootEl.textContent = "";

    if (state.surface === "review") {
      rootEl.appendChild(renderReviewPage());
    } else {
      rootEl.appendChild(renderAppHeader());
      if (state.surface === "prelesson") rootEl.appendChild(renderPreLessonPage());
      else if (state.surface === "intro") rootEl.appendChild(renderIntroPage());
      else rootEl.appendChild(renderDashboardPage());
    }
  }

  document.addEventListener("keydown", (e) => {
    if (state.surface !== "intro") return;
    const t = e.target;
    if (t && (t.tagName === "INPUT" || t.tagName === "TEXTAREA" || t.tagName === "SELECT" || t.isContentEditable)) return;
    if (t && t.closest && t.closest('[role="tablist"]')) return;

    if (e.key === "ArrowRight" && state.introPhase === "intro") {
      e.preventDefault();
      goIntroNext();
    } else if (e.key === "ArrowLeft" && (state.introPhase === "intro" || state.introPhase === "ready")) {
      e.preventDefault();
      goIntroPrev();
    } else if (e.key === "Enter" && state.introPhase === "ready" && (!t || (t.tagName !== "BUTTON" && t.tagName !== "A"))) {
      e.preventDefault();
      state.introPhase = "quiz";
      state.quizVerdict = null;
      render();
    }
  });

  render();
})();
