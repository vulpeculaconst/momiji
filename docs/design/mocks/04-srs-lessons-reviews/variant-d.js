(function () {
  "use strict";

  const M = window.MOMIJI_SRS_MOCK;
  if (!M) return;

  const { el, icon } = M;
  const init = M.getInitialParams();
  const qs = new URLSearchParams(window.location.search);

  // Clone enrolled decks so inline Writing & Configure popover edits are live
  const deckState = M.ENROLLED_DECKS.map((d) => ({
    enrollment: {
      ...d.enrollment,
      enabledCardTypes: [...d.enrollment.enabledCardTypes],
      effectiveCardTypes: [...d.enrollment.effectiveCardTypes]
    },
    coverage: { ...d.coverage }
  }));

  const VALID_SURFACES = ["dashboard", "prelesson", "intro", "review"];
  const VALID_INTRO_PHASES = ["intro", "ready", "quiz", "graduated"];

  const state = {
    surface: VALID_SURFACES.includes(init.surface) ? init.surface : "dashboard",
    theme: init.theme || "light",
    caughtUp: qs.get("caughtUp") === "1",
    deckView: init.deckView,
    notice: null,
    // Surface 2 — Pre-Lesson
    facetBudget: M.DEFAULT_SETTINGS.defaultLessonFacetBudget,
    budgetSaved: false,
    plMode: init.picker ? "picker" : "checklist", // "checklist" | "focus" | "picker"
    includeLocked: init.includeLocked,
    pickerFilter: "",
    triageChoices: {}, // entryId -> "learn" | "known" | "skip"
    triageOrder: [], // ordered list of triaged entryIds for undo drawer
    pickerSelected: new Set(["rad_oto", "kan_mei", "voc_tokei", "voc_momiji"]),
    entryFacetOverrides: {}, // entryId -> Set of enabled cardTypes
    bypassedIds: new Set(),
    // Surface 3 — Lesson Intro (interleaved batch: 明 -> 時計 -> 音 -> 紅葉)
    introEntryId: M.INTRO_ENTRIES.some((e) => e.entryId === init.introEntry)
      ? init.introEntry
      : M.INTRO_ENTRIES[0].entryId,
    introPhase: VALID_INTRO_PHASES.includes(init.introPhase) ? init.introPhase : "intro",
    visitedIntroIds: new Set([M.INTRO_ENTRIES[0].entryId]),
    quizInput: "",
    quizVerdict: null, // null | "pass" | "fail"
    quizHintOpen: false,
    // Surface 4 — Review
    reviewState: M.REVIEW_SCENARIOS[init.reviewState] ? init.reviewState : "typed-correct",
    showTuning: init.showTuning,
    flip4: init.flip4,
    burySiblings: M.DEFAULT_SETTINGS.burySiblings,
    outcomeOverride: null, // null | "correct" | "incorrect"
    tunedRating: null, // null | "again" | "hard" | "good" | "easy"
    synonymAdded: false,
    delayRemaining: 0,
    flipRevealed: true,
    flipSelectedRating: null
  };

  let delayTimer = null;

  const toolbarEl = document.getElementById("mock-toolbar");
  const rootEl = document.getElementById("vd-root");

  const unenrollDialog = M.createUnenrollDialog((deckItem, suspendUnique) => {
    const title = deckItem.enrollment.accessible ? deckItem.enrollment.title : "Revoked shared deck";
    state.notice =
      "Un-enrolled " +
      title +
      (suspendUnique ? " and suspended unique cards." : " (learned cards kept in queue).");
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
    } else if (msg.type === "momiji-mock-surface" && VALID_SURFACES.includes(msg.surface)) {
      setSurface(msg.surface);
    }
  });

  function clearDelayTimer() {
    if (delayTimer) {
      clearInterval(delayTimer);
      delayTimer = null;
    }
  }

  function startMistakeDelayIfNeeded() {
    clearDelayTimer();
    const sc = M.REVIEW_SCENARIOS[state.reviewState];
    if (state.surface === "review" && sc && sc.mistakeDelayActive && state.outcomeOverride === null) {
      state.delayRemaining = 1.5;
      delayTimer = setInterval(() => {
        state.delayRemaining = Math.max(0, Number((state.delayRemaining - 0.5).toFixed(1)));
        if (state.delayRemaining <= 0) clearDelayTimer();
        updateDelayUI();
      }, 500);
    } else {
      state.delayRemaining = 0;
    }
  }

  function updateDelayUI() {
    const pill = rootEl.querySelector("[data-vd-delay-pill]");
    const nextBtn = rootEl.querySelector("[data-vd-next-btn]");
    if (pill) {
      if (state.delayRemaining > 0) {
        pill.textContent = "Next in " + state.delayRemaining.toFixed(1) + "s";
        pill.hidden = false;
      } else {
        pill.hidden = true;
      }
    }
    if (nextBtn) {
      nextBtn.disabled = state.delayRemaining > 0;
    }
  }

  function setSurface(surface) {
    state.surface = surface;
    state.notice = null;
    if (surface === "review") {
      resetReviewInteraction();
    } else {
      clearDelayTimer();
    }
    if (surface === "intro") {
      state.visitedIntroIds.add(state.introEntryId);
    }
    render();
  }

  function resetReviewInteraction() {
    state.outcomeOverride = null;
    state.tunedRating = null;
    state.synonymAdded = false;
    state.flipSelectedRating = null;
    state.flipRevealed = state.reviewState !== "flip";
    startMistakeDelayIfNeeded();
  }

  function setTheme(theme) {
    state.theme = theme;
    M.applyTheme(theme);
    renderToolbar();
  }

  function entityHanko(kind) {
    return icon("entity-" + kind + "-hanko", "entity-hanko-flat");
  }

  function cardTypeLabel(key) {
    const meta = M.CARD_TYPE_META[key];
    return meta ? meta.label : key;
  }

  function activeFacetKeys(entry) {
    const set = state.entryFacetOverrides[entry.entryId];
    if (!set) return entry.facets.map((f) => f.cardType);
    return entry.facets.map((f) => f.cardType).filter((ct) => set.has(ct));
  }

  function getActiveDeckName(collectionId) {
    const d = deckState.find((item) => item.enrollment.rootCollectionId === collectionId);
    if (!d) return "Enrolled deck";
    return d.enrollment.accessible ? d.enrollment.title : "Revoked shared deck";
  }

  function coverageBar(cov) {
    const total = Math.max(1, cov.totalEntries);
    const knownPct = (cov.knownEntries / total) * 100;
    const learnPct = ((cov.learnedEntries + cov.inProgressEntries) / total) * 100;
    const suspPct = (cov.suspendedEntries / total) * 100;
    return el(
      "div",
      {
        class: "srs-cov-bar",
        role: "img",
        "aria-label":
          cov.knownEntries +
          " known, " +
          cov.learnedEntries +
          " learned, " +
          cov.newEntries +
          " new of " +
          cov.totalEntries +
          " entries"
      },
      knownPct > 0
        ? el("span", {
            class: "srs-cov-seg",
            dataset: { kind: "known" },
            style: "inline-size:" + knownPct.toFixed(1) + "%"
          })
        : null,
      learnPct > 0
        ? el("span", {
            class: "srs-cov-seg",
            dataset: { kind: "learning" },
            style: "inline-size:" + learnPct.toFixed(1) + "%"
          })
        : null,
      suspPct > 0
        ? el("span", {
            class: "srs-cov-seg",
            dataset: { kind: "suspended" },
            style: "inline-size:" + suspPct.toFixed(1) + "%"
          })
        : null
    );
  }

  function noticeBanner() {
    if (!state.notice) return null;
    return el(
      "div",
      { class: "vd-notice", role: "status", "aria-live": "polite" },
      el("span", null, state.notice),
      el(
        "button",
        {
          type: "button",
          class: "btn btn-ghost btn-sm",
          onClick: () => {
            state.notice = null;
            render();
          }
        },
        icon("close", "icon-sm"),
        "Dismiss"
      )
    );
  }

  // =========================================================================
  // Global Mock Preview Toolbar (hidden under html[data-chrome="0"])
  // =========================================================================
  function renderToolbar() {
    toolbarEl.textContent = "";

    const surfaceGroup = el(
      "div",
      { class: "mock-toolbar-group", role: "group", "aria-label": "Surface" },
      el("span", { class: "mock-toolbar-label" }, "Surface"),
      [
        ["dashboard", "Home"],
        ["prelesson", "Pre-Lesson"],
        ["intro", "Lesson Intro"],
        ["review", "Review"]
      ].map(([key, label]) =>
        el(
          "button",
          {
            type: "button",
            class: "mock-pill",
            "aria-pressed": state.surface === key ? "true" : "false",
            onClick: () => setSurface(key)
          },
          label
        )
      )
    );

    const themeGroup = el(
      "div",
      { class: "mock-toolbar-group", role: "group", "aria-label": "Theme" },
      el("span", { class: "mock-toolbar-label" }, "Theme"),
      el(
        "button",
        {
          type: "button",
          class: "mock-pill",
          "aria-pressed": state.theme === "light" ? "true" : "false",
          onClick: () => setTheme("light")
        },
        icon("sun", "icon-sm"),
        "Light"
      ),
      el(
        "button",
        {
          type: "button",
          class: "mock-pill",
          "aria-pressed": state.theme === "dark" ? "true" : "false",
          onClick: () => setTheme("dark")
        },
        icon("moon", "icon-sm"),
        "Dark"
      )
    );

    let ctxGroup = null;
    if (state.surface === "dashboard") {
      ctxGroup = el(
        "div",
        { class: "mock-toolbar-group", role: "group", "aria-label": "Home view" },
        el("span", { class: "mock-toolbar-label" }, "View"),
        el(
          "button",
          {
            type: "button",
            class: "mock-pill",
            "aria-pressed": state.caughtUp ? "true" : "false",
            onClick: () => {
              state.caughtUp = !state.caughtUp;
              state.deckView = false;
              render();
            }
          },
          "All caught up"
        ),
        el(
          "button",
          {
            type: "button",
            class: "mock-pill",
            "aria-pressed": state.deckView ? "true" : "false",
            onClick: () => {
              state.deckView = !state.deckView;
              render();
            }
          },
          "Deck page"
        )
      );
    } else if (state.surface === "prelesson") {
      ctxGroup = el(
        "div",
        { class: "mock-toolbar-group", role: "group", "aria-label": "Pre-lesson mode" },
        el("span", { class: "mock-toolbar-label" }, "Mode"),
        [
          ["checklist", "Checklist"],
          ["focus", "Focus stack"],
          ["picker", "Picker"]
        ].map(([k, lbl]) =>
          el(
            "button",
            {
              type: "button",
              class: "mock-pill",
              "aria-pressed": state.plMode === k ? "true" : "false",
              onClick: () => {
                state.plMode = k;
                render();
              }
            },
            lbl
          )
        ),
        el(
          "button",
          {
            type: "button",
            class: "mock-pill",
            "aria-pressed": state.includeLocked ? "true" : "false",
            onClick: () => {
              state.includeLocked = !state.includeLocked;
              if (state.includeLocked) state.plMode = "picker";
              render();
            }
          },
          "Locked"
        )
      );
    } else if (state.surface === "intro") {
      ctxGroup = el(
        "div",
        { class: "mock-toolbar-group", role: "group", "aria-label": "Intro phase" },
        el("span", { class: "mock-toolbar-label" }, "Phase"),
        [
          ["intro", "Intro"],
          ["ready", "Ready"],
          ["quiz", "Quiz"],
          ["graduated", "Graduated"]
        ].map(([k, lbl]) =>
          el(
            "button",
            {
              type: "button",
              class: "mock-pill",
              "aria-pressed": state.introPhase === k ? "true" : "false",
              onClick: () => {
                state.introPhase = k;
                render();
              }
            },
            lbl
          )
        )
      );
    } else if (state.surface === "review") {
      ctxGroup = el(
        "div",
        { class: "mock-toolbar-group", role: "group", "aria-label": "Review scenario" },
        el("span", { class: "mock-toolbar-label" }, "Scenario"),
        [
          ["typed-correct", "Pass"],
          ["typed-wrong", "Wrong"],
          ["writing-misses", "2 misses"],
          ["flip", "Flip"]
        ].map(([k, lbl]) =>
          el(
            "button",
            {
              type: "button",
              class: "mock-pill",
              "aria-pressed": state.reviewState === k ? "true" : "false",
              onClick: () => {
                state.reviewState = k;
                resetReviewInteraction();
                render();
              }
            },
            lbl
          )
        ),
        el(
          "button",
          {
            type: "button",
            class: "mock-pill",
            "aria-pressed": state.showTuning ? "true" : "false",
            onClick: () => {
              state.showTuning = !state.showTuning;
              render();
            }
          },
          "Grade tuning"
        ),
        el(
          "button",
          {
            type: "button",
            class: "mock-pill",
            "aria-pressed": state.flip4 ? "true" : "false",
            onClick: () => {
              state.flip4 = !state.flip4;
              render();
            }
          },
          "4-button self-grade"
        )
      );
    }

    toolbarEl.append(surfaceGroup, themeGroup);
    if (ctxGroup) toolbarEl.append(ctxGroup);
  }

  // =========================================================================
  // Shared App Header (Surfaces 1–3)
  // =========================================================================
  function renderAppHeader(activeNav) {
    return el(
      "header",
      { class: "srs-app-header" },
      el(
        "div",
        { class: "srs-app-header-inner" },
        el(
          "a",
          {
            href: "#study",
            class: "srs-brand",
            onClick: (ev) => {
              ev.preventDefault();
              state.deckView = false;
              setSurface("dashboard");
            }
          },
          icon("momiji-mark", "srs-brand-icon"),
          el("span", null, "Momiji"),
          el("span", { class: "brand-kanji", lang: "ja" }, "紅葉")
        ),
        el(
          "nav",
          { class: "mode-tabs vd-nav", "aria-label": "Primary" },
          el(
            "button",
            {
              type: "button",
              class: "mode-tab vd-nav-link",
              "aria-current": activeNav === "study" ? "page" : undefined,
              onClick: () => {
                state.deckView = false;
                setSurface("dashboard");
              }
            },
            "Study"
          ),
          el(
            "button",
            {
              type: "button",
              class: "mode-tab vd-nav-link",
              "aria-current": activeNav === "lessons" || activeNav === "intro" ? "page" : undefined,
              onClick: () => setSurface("prelesson")
            },
            "Lessons"
          ),
          el(
            "button",
            {
              type: "button",
              class: "mode-tab vd-nav-link",
              "aria-current": activeNav === "review" ? "page" : undefined,
              onClick: () => setSurface("review")
            },
            "Review"
          )
        )
      )
    );
  }

  // =========================================================================
  // Deck Configure Popover (Native top-layer [popover="auto"])
  // =========================================================================
  function buildDeckPopover(deckItem, popId) {
    const enr = deckItem.enrollment;
    const isRevoked = !enr.accessible;
    const popTitleId = popId + "-title";

    const facetChecks = M.CARD_TYPE_ORDER.map((ct) => {
      const checked = enr.effectiveCardTypes.includes(ct);
      const cbId = popId + "-ct-" + ct;
      return el(
        "label",
        { class: "check-row", for: cbId },
        el("input", {
          id: cbId,
          type: "checkbox",
          class: "check-input",
          checked,
          disabled: isRevoked,
          onChange: (ev) => {
            const set = new Set(enr.effectiveCardTypes);
            if (ev.target.checked) set.add(ct);
            else if (set.size > 1) set.delete(ct);
            else {
              ev.target.checked = true;
              return;
            }
            enr.effectiveCardTypes = M.CARD_TYPE_ORDER.filter((k) => set.has(k));
            enr.overrideCardTypes = true;
            enr.enabledCardTypes = [...enr.effectiveCardTypes];
            render();
          }
        }),
        el("span", null, cardTypeLabel(ct))
      );
    });

    const limitLabel = enr.dailyNewFacetsLimit === null ? "∞" : String(enr.dailyNewFacetsLimit);

    return el(
      "div",
      { id: popId, class: "srs-popover", popover: "auto", "aria-labelledby": popTitleId },
      el(
        "div",
        { class: "vd-pop-content" },
        el(
          "div",
          { class: "vd-pop-head" },
          el(
            "h3",
            { id: popTitleId, class: "vd-pop-title" },
            isRevoked ? "Revoked shared deck" : enr.title
          ),
          el(
            "button",
            {
              type: "button",
              class: "btn-icon",
              popovertarget: popId,
              popovertargetaction: "hide",
              "aria-label": "Close deck configuration"
            },
            icon("close", "icon-sm")
          )
        ),
        el(
          "div",
          { class: "vd-pop-group" },
          el("span", { class: "vd-pop-label" }, "Deck status"),
          el(
            "div",
            { class: "btn-strip", role: "group", "aria-label": "Enrollment status" },
            el(
              "button",
              {
                type: "button",
                class: "btn-strip-item",
                disabled: isRevoked,
                "aria-pressed": enr.status === "active" ? "true" : "false",
                onClick: () => {
                  enr.status = "active";
                  deckItem.coverage.enrollmentStatus = "active";
                  render();
                }
              },
              icon("play", "icon-sm"),
              "Active"
            ),
            el(
              "button",
              {
                type: "button",
                class: "btn-strip-item",
                disabled: isRevoked,
                "aria-pressed": enr.status === "paused" ? "true" : "false",
                onClick: () => {
                  enr.status = "paused";
                  deckItem.coverage.enrollmentStatus = "paused";
                  render();
                }
              },
              icon("pause", "icon-sm"),
              "Paused"
            )
          )
        ),
        el(
          "div",
          { class: "vd-pop-row" },
          el("span", { class: "vd-pop-label" }, "Priority"),
          el(
            "div",
            { class: "vd-mini-stepper" },
            el(
              "button",
              {
                type: "button",
                class: "btn-icon",
                disabled: isRevoked || enr.priority <= 10,
                "aria-label": "Raise priority",
                onClick: () => {
                  enr.priority = Math.max(10, enr.priority - 10);
                  render();
                }
              },
              icon("minus", "icon-sm")
            ),
            el("span", { class: "vd-mini-stepper-val" }, "#" + enr.priority),
            el(
              "button",
              {
                type: "button",
                class: "btn-icon",
                disabled: isRevoked,
                "aria-label": "Lower priority",
                onClick: () => {
                  enr.priority += 10;
                  render();
                }
              },
              icon("plus", "icon-sm")
            )
          )
        ),
        el(
          "div",
          { class: "vd-pop-row" },
          el("span", { class: "vd-pop-label" }, "Daily new cap"),
          el(
            "div",
            { class: "vd-mini-stepper" },
            el(
              "button",
              {
                type: "button",
                class: "btn-icon",
                disabled: isRevoked,
                "aria-label": "Decrease daily new cap",
                onClick: () => {
                  if (enr.dailyNewFacetsLimit === null) enr.dailyNewFacetsLimit = 20;
                  else enr.dailyNewFacetsLimit = Math.max(5, enr.dailyNewFacetsLimit - 5);
                  deckItem.coverage.dailyNewFacetsLimit = enr.dailyNewFacetsLimit;
                  render();
                }
              },
              icon("minus", "icon-sm")
            ),
            el("span", { class: "vd-mini-stepper-val" }, limitLabel),
            el(
              "button",
              {
                type: "button",
                class: "btn-icon",
                disabled: isRevoked,
                "aria-label": "Increase daily new cap",
                onClick: () => {
                  if (enr.dailyNewFacetsLimit === null) enr.dailyNewFacetsLimit = 5;
                  else if (enr.dailyNewFacetsLimit >= 50) enr.dailyNewFacetsLimit = null;
                  else enr.dailyNewFacetsLimit += 5;
                  deckItem.coverage.dailyNewFacetsLimit = enr.dailyNewFacetsLimit;
                  render();
                }
              },
              icon("plus", "icon-sm")
            )
          )
        ),
        el(
          "div",
          { class: "vd-pop-group" },
          el("span", { class: "vd-pop-label" }, "Enabled card types"),
          el("div", { class: "vd-facet-checks" }, facetChecks)
        ),
        el(
          "button",
          {
            type: "button",
            class: "btn btn-danger btn-sm",
            onClick: () => {
              const pop = document.getElementById(popId);
              if (pop && typeof pop.hidePopover === "function" && pop.matches(":popover-open")) {
                pop.hidePopover();
              }
              unenrollDialog.open(deckItem);
            }
          },
          icon("trash", "icon-sm"),
          "Un-enroll"
        )
      )
    );
  }

  // =========================================================================
  // Surface 1 — Study Home (+ All Caught Up + Deck Preview Page)
  // =========================================================================
  function renderDeckPage() {
    const deckItem = deckState[0];
    const enr = deckItem.enrollment;
    const cov = deckItem.coverage;
    const popId = "vd-deck-page-pop";
    const writingOn = enr.effectiveCardTypes.includes("kanji_writing");

    return el(
      "main",
      { class: "srs-main" },
      noticeBanner(),
      el(
        "div",
        { class: "vd-deck-page" },
        el(
          "div",
          null,
          el(
            "button",
            {
              type: "button",
              class: "btn btn-ghost btn-sm",
              onClick: () => {
                state.deckView = false;
                render();
              }
            },
            icon("arrow-left", "icon-sm"),
            "All decks"
          )
        ),
        el(
          "section",
          { class: "vd-deck-page-head" },
          el("h1", { class: "srs-page-title" }, enr.title),
          el(
            "p",
            { class: "srs-muted" },
            cov.knownEntries +
              " known · " +
              cov.learnedEntries +
              " learned · " +
              cov.inProgressEntries +
              " in progress · " +
              cov.newEntries +
              " new"
          ),
          coverageBar(cov),
          el(
            "div",
            { class: "vd-deck-page-actions" },
            el(
              "button",
              {
                type: "button",
                class: "btn btn-primary",
                onClick: () => setSurface("review")
              },
              "Review this deck (" + cov.dueReviewFacets + ")"
            ),
            el(
              "button",
              {
                type: "button",
                class: "btn btn-secondary",
                onClick: () => setSurface("prelesson")
              },
              "Learn this deck"
            ),
            el(
              "button",
              {
                type: "button",
                class: "btn btn-ghost",
                onClick: () => {
                  state.notice = "Preview: starting ad-hoc practice session for " + enr.title + ".";
                  render();
                }
              },
              "Practice deck"
            ),
            el(
              "button",
              {
                type: "button",
                class: "vd-writing-pill",
                "aria-pressed": writingOn ? "true" : "false",
                onClick: () => {
                  const set = new Set(enr.effectiveCardTypes);
                  if (writingOn) set.delete("kanji_writing");
                  else set.add("kanji_writing");
                  enr.effectiveCardTypes = M.CARD_TYPE_ORDER.filter((k) => set.has(k));
                  enr.overrideCardTypes = true;
                  enr.enabledCardTypes = [...enr.effectiveCardTypes];
                  render();
                }
              },
              el("span", { class: "vd-writing-dot", "aria-hidden": "true" }),
              writingOn ? "Writing: ON" : "Writing: OFF"
            ),
            el(
              "button",
              {
                type: "button",
                class: "btn btn-secondary btn-sm",
                popovertarget: popId
              },
              icon("sliders", "icon-sm"),
              "Configure"
            ),
            el(
              "button",
              {
                type: "button",
                class: "btn btn-danger btn-sm",
                onClick: () => unenrollDialog.open(deckItem)
              },
              icon("trash", "icon-sm"),
              "Un-enroll"
            )
          ),
          buildDeckPopover(deckItem, popId)
        ),
        el("hr", { class: "srs-divider" }),
        el(
          "dl",
          { class: "vd-deck-stats-grid" },
          [
            ["Status", enr.status === "active" ? "Enrolled · Active" : "Enrolled · Paused"],
            ["Total entries", String(cov.totalEntries)],
            ["Active facets", String(cov.totalActiveFacets)],
            ["New today", cov.dailyNewFacetsUsed + " / " + (cov.dailyNewFacetsLimit ?? "∞")]
          ].map(([k, v]) => el("div", { class: "vd-stat-item" }, el("dt", null, k), el("dd", null, v)))
        )
      )
    );
  }

  function renderDashboard() {
    const g = M.GLOBAL_SUMMARY;
    if (state.deckView) {
      return el("div", { class: "vd-root" }, renderAppHeader("study"), renderDeckPage());
    }

    const frontispiece = state.caughtUp
      ? el(
          "section",
          { class: "vd-caught-up", "aria-label": "All caught up" },
          icon("momiji-fallen-leaves", "vd-leaves-art"),
          el("h1", { class: "vd-hero-title" }, "All caught up"),
          el("p", { class: "vd-hero-summary" }, "Next review at " + g.nextReviewDueAt),
          el(
            "div",
            { class: "vd-hero-actions" },
            el(
              "button",
              {
                type: "button",
                class: "btn btn-secondary vd-cta-btn",
                onClick: () => setSurface("prelesson")
              },
              "Learn " + g.availableLessonsCount + " ready",
              el("span", { class: "kbd-pill" }, "L")
            )
          )
        )
      : el(
          "section",
          { class: "vd-hero", "aria-label": "Study overview" },
          el(
            "div",
            { class: "vd-hero-copy" },
            el(
              "div",
              { class: "vd-hero-heading" },
              el("h1", { class: "vd-hero-title" }, "Study")
            ),
            el(
              "div",
              { class: "vd-hero-actions" },
              el(
                "button",
                {
                  type: "button",
                  class: "btn btn-primary vd-cta-btn",
                  onClick: () => setSurface("review")
                },
                "Review " + g.dueReviewsCount + " due",
                el("span", { class: "kbd-pill" }, "R")
              ),
              el(
                "button",
                {
                  type: "button",
                  class: "btn btn-secondary vd-cta-btn",
                  onClick: () => setSurface("prelesson")
                },
                "Learn " + g.availableLessonsCount + " ready",
                el("span", { class: "kbd-pill" }, "L")
              )
            ),
            g.activeLessonPreview
              ? el(
                  "button",
                  {
                    type: "button",
                    class: "vd-resume-strip",
                    onClick: () => {
                      state.introPhase = "intro";
                      setSurface("intro");
                    }
                  },
                  el("span", { class: "vd-resume-dot", "aria-hidden": "true" }),
                  el("span", null, "Resume Genki I lesson"),
                  el(
                    "span",
                    { class: "vd-resume-meta" },
                    g.activeLessonPreview.clearedCards + "/8"
                  ),
                  icon("arrow-right", "icon-sm")
                )
              : null
          ),
          el(
            "div",
            { class: "vd-hero-art-stage", "aria-hidden": "true" },
            el("img", {
              src: "../../guide/illustrations/tatsutagawa-example.png",
              alt: "",
              class: "vd-hero-art"
            })
          )
        );

    const deckRows = deckState.map((item) => {
      const enr = item.enrollment;
      const cov = item.coverage;
      const isRevoked = !enr.accessible;
      const isPaused = enr.status === "paused";
      const writingOn = enr.effectiveCardTypes.includes("kanji_writing");
      const popId = "vd-deck-pop-" + enr.rootCollectionId;

      const capText =
        cov.dailyNewFacetsLimit !== null
          ? cov.dailyNewFacetsUsed + "/" + cov.dailyNewFacetsLimit + " new today"
          : "No daily cap";

      return el(
        "li",
        { class: "vd-deck-row", dataset: { paused: isPaused ? "true" : "false" } },
        el(
          "div",
          { class: "vd-deck-main" },
          el(
            "div",
            { class: "vd-deck-title-row" },
            isRevoked
              ? el(
                  "span",
                  { class: "vd-deck-title" },
                  icon("lock", "icon-sm"),
                  " Revoked shared deck"
                )
              : el(
                  "button",
                  {
                    type: "button",
                    class: "vd-deck-title-btn vd-deck-title",
                    onClick: () => {
                      state.deckView = true;
                      render();
                    }
                  },
                  enr.title
                ),
            isRevoked || isPaused
              ? el("span", { class: "srs-chip" }, isRevoked ? "Access revoked" : "Paused")
              : null
          ),
          coverageBar(cov),
          el(
            "div",
            { class: "vd-deck-meta" },
            el(
              "span",
              null,
              cov.knownEntries + " known · " + cov.learnedEntries + " learned · " + cov.newEntries + " new"
            ),
            el("span", null, cov.dueReviewFacets + " due · " + capText)
          )
        ),
        el(
          "div",
          { class: "vd-deck-controls" },
          el(
            "button",
            {
              type: "button",
              class: "vd-writing-pill",
              disabled: isRevoked,
              "aria-pressed": writingOn ? "true" : "false",
              onClick: () => {
                const set = new Set(enr.effectiveCardTypes);
                if (writingOn) set.delete("kanji_writing");
                else set.add("kanji_writing");
                enr.effectiveCardTypes = M.CARD_TYPE_ORDER.filter((k) => set.has(k));
                enr.overrideCardTypes = true;
                enr.enabledCardTypes = [...enr.effectiveCardTypes];
                render();
              }
            },
            el("span", { class: "vd-writing-dot", "aria-hidden": "true" }),
            writingOn ? "Writing: ON" : "Writing: OFF"
          ),
          el(
            "button",
            {
              type: "button",
              class: "btn btn-secondary btn-sm",
              popovertarget: popId,
              "aria-label": "Configure " + (isRevoked ? "revoked shared deck" : enr.title)
            },
            icon("sliders", "icon-sm"),
            "Configure"
          ),
          buildDeckPopover(item, popId)
        )
      );
    });

    const ledgerRows = [
      ["Reviews today", String(g.reviewsTodayCount)],
      ["Lessons today", String(g.lessonsTodayCount)],
      ["Learned cards", String(g.totalLearnedCards)],
      ["Known cards", String(g.knownCards)],
      ["Next due", g.nextReviewDueAt]
    ];

    return el(
      "div",
      { class: "vd-root" },
      renderAppHeader("study"),
      el(
        "main",
        { class: "srs-main" },
        noticeBanner(),
        frontispiece,
        el("hr", { class: "srs-divider" }),
        el(
          "div",
          { class: "vd-home-grid" },
          el(
            "section",
            { class: "vd-decks-col", "aria-labelledby": "vd-decks-h" },
            el(
              "div",
              { class: "vd-section-head" },
              el("h2", { id: "vd-decks-h", class: "srs-section-title" }, "Enrolled decks")
            ),
            el("ul", { class: "vd-deck-list" }, deckRows)
          ),
          el(
            "aside",
            { class: "vd-ledger-col", "aria-labelledby": "vd-ledger-h" },
            el(
              "div",
              { class: "vd-section-head" },
              el("h2", { id: "vd-ledger-h", class: "srs-section-title" }, "Today’s Ledger")
            ),
            el(
              "dl",
              { class: "vd-ledger" },
              ledgerRows.map(([k, v]) =>
                el("div", { class: "vd-ledger-row" }, el("dt", null, k), el("dd", null, v))
              )
            )
          )
        )
      )
    );
  }

  // =========================================================================
  // Surface 2 — Pre-Lesson Hybrid (Checklist + Focus Stack + Picker + Undo)
  // =========================================================================
  function recordTriage(entryId, choice) {
    if (choice === null) {
      delete state.triageChoices[entryId];
      state.triageOrder = state.triageOrder.filter((id) => id !== entryId);
    } else {
      state.triageChoices[entryId] = choice;
      state.triageOrder = [entryId, ...state.triageOrder.filter((id) => id !== entryId)];
    }
    render();
  }

  function undoLastTriage() {
    const lastId = state.triageOrder.shift();
    if (!lastId) return;
    delete state.triageChoices[lastId];
    render();
  }

  function computeQueuedBatch() {
    const pool = [...M.LESSON_POOL];
    for (const lk of M.LOCKED_ENTRIES) {
      if (state.bypassedIds.has(lk.entryId)) pool.push(lk);
    }
    if (state.plMode === "picker") {
      return pool.filter((e) => state.pickerSelected.has(e.entryId));
    }
    const queued = [];
    let used = 0;
    for (const e of pool) {
      const choice = state.triageChoices[e.entryId];
      if (choice === "known" || choice === "skip") continue;
      const count = activeFacetKeys(e).length;
      if (count === 0) continue;
      if (choice === "learn" || used + count <= state.facetBudget) {
        queued.push(e);
        used += count;
      }
    }
    return queued;
  }

  function renderFacetMeter(queued) {
    const usedFacets = queued.reduce((acc, e) => acc + activeFacetKeys(e).length, 0);
    const remaining = Math.max(0, state.facetBudget - usedFacets);

    const blocks = queued.map((e) => {
      const count = activeFacetKeys(e).length;
      return el("span", {
        class: "vd-meter-seg",
        dataset: { entity: e.entryKind },
        style: "flex-grow:" + count,
        title: e.display + " · " + count + (count === 1 ? " facet" : " facets")
      });
    });

    if (remaining > 0) {
      blocks.push(
        el("span", {
          class: "vd-meter-seg",
          dataset: { empty: "true" },
          style: "flex-grow:" + remaining,
          title: remaining + " facets remaining"
        })
      );
    }

    const chips = queued.map((e) => {
      const count = activeFacetKeys(e).length;
      return el(
        "span",
        { class: "vd-entity-chip", dataset: { entity: e.entryKind } },
        el("span", { class: "vd-entity-chip-ja", lang: "ja" }, e.display),
        el("span", { class: "srs-mono" }, "· " + count)
      );
    });

    return el(
      "section",
      { class: "vd-meter-panel", "aria-label": "Lesson facet budget allocation" },
      el(
        "div",
        { class: "vd-meter-top" },
        el(
          "span",
          { class: "srs-sub-title" },
          usedFacets + " of " + state.facetBudget + " facets queued"
        ),
        el(
          "span",
          { class: "srs-muted srs-mono" },
          queued.length + (queued.length === 1 ? " item" : " items")
        )
      ),
      el("div", { class: "vd-meter-track", "aria-hidden": "true" }, blocks),
      chips.length > 0
        ? el("div", { class: "vd-meter-chips" }, chips)
        : el("p", { class: "srs-muted" }, "No items queued yet. Choose Learn on any item below.")
    );
  }

  function renderFacetDetails(entry) {
    const enabled = activeFacetKeys(entry);
    return el(
      "details",
      { class: "vd-facet-details" },
      el(
        "summary",
        { class: "vd-facet-summary" },
        icon("chevron-down", "icon-sm"),
        "Customize facets (" + enabled.length + "/" + entry.facets.length + ")"
      ),
      el(
        "div",
        { class: "vd-facet-options" },
        entry.facets.map((f) => {
          const cbId = "vd-fc-" + entry.entryId + "-" + f.cardType;
          const isChecked = enabled.includes(f.cardType);
          return el(
            "label",
            { class: "check-row", for: cbId },
            el("input", {
              id: cbId,
              type: "checkbox",
              class: "check-input",
              checked: isChecked,
              onChange: (ev) => {
                const next = new Set(enabled);
                if (ev.target.checked) next.add(f.cardType);
                else if (next.size > 1) next.delete(f.cardType);
                else {
                  ev.target.checked = true;
                  return;
                }
                state.entryFacetOverrides[entry.entryId] = next;
                render();
              }
            }),
            el("span", null, cardTypeLabel(f.cardType))
          );
        })
      )
    );
  }

  function renderChecklist() {
    const candidates = [...M.LESSON_POOL];
    for (const lk of M.LOCKED_ENTRIES) {
      if (state.bypassedIds.has(lk.entryId)) candidates.push(lk);
    }

    const visible = candidates.filter((e) => {
      const ch = state.triageChoices[e.entryId];
      return ch !== "known" && ch !== "skip";
    });

    if (visible.length === 0) {
      return el(
        "p",
        { class: "srs-muted" },
        "All candidates triaged. Undo any item in the drawer below to bring it back."
      );
    }

    return el(
      "ul",
      { class: "vd-pl-list" },
      visible.map((entry) => {
        const ch = state.triageChoices[entry.entryId] || null;
        const count = activeFacetKeys(entry).length;
        return el(
          "li",
          { class: "vd-pl-row" },
          el(
            "div",
            { class: "vd-pl-row-top" },
            el(
              "span",
              { class: "srs-specimen-sm", dataset: { entity: entry.entryKind }, lang: "ja" },
              entry.display
            ),
            el(
              "div",
              { class: "vd-pl-info" },
              el("p", { class: "vd-pl-meaning" }, entry.primaryMeaning),
              el(
                "div",
                { class: "vd-pl-sub" },
                el("span", { class: "srs-mono" }, count + (count === 1 ? " facet" : " facets")),
                entry.coveredByIdenticalKanji
                  ? el("span", { class: "srs-chip" }, "Covered by kanji")
                  : null
              )
            ),
            el(
              "div",
              { class: "vd-triage-strip", role: "group", "aria-label": "Triage " + entry.display },
              [
                ["learn", "Learn"],
                ["known", "Already know"],
                ["skip", "Skip"]
              ].map(([key, label]) =>
                el(
                  "button",
                  {
                    type: "button",
                    class: "vd-triage-btn",
                    "aria-pressed": ch === key ? "true" : "false",
                    onClick: () => recordTriage(entry.entryId, ch === key ? null : key)
                  },
                  label
                )
              )
            )
          ),
          entry.facets.length > 1 ? renderFacetDetails(entry) : null
        );
      })
    );
  }

  function renderFocusStack() {
    const remaining = M.LESSON_POOL.filter((e) => !state.triageChoices[e.entryId]);
    if (remaining.length === 0) {
      return el(
        "div",
        { class: "vd-focus-stage" },
        el("h2", { class: "srs-section-title" }, "Queue triaged"),
        el("p", { class: "srs-muted" }, "Undo any decision below or start your lesson batch."),
        state.triageOrder.length > 0
          ? el(
              "button",
              { type: "button", class: "btn btn-secondary", onClick: undoLastTriage },
              icon("undo", "icon-sm"),
              "Undo last"
            )
          : null
      );
    }

    const current = remaining[0];
    const count = activeFacetKeys(current).length;

    return el(
      "div",
      { class: "vd-focus-stage" },
      el(
        "p",
        { class: "srs-muted srs-mono" },
        remaining.length + (remaining.length === 1 ? " candidate left" : " candidates left")
      ),
      el(
        "article",
        { class: "vd-focus-card", dataset: { entity: current.entryKind } },
        el(
          "div",
          { class: "vd-focus-cap" },
          el(
            "div",
            { class: "vd-focus-cap-top" },
            entityHanko(current.entryKind),
            el(
              "span",
              { class: "srs-prompt-cue" },
              current.entryKind + " · " + count + (count === 1 ? " facet" : " facets")
            )
          ),
          el("div", { class: "vd-focus-glyph", lang: "ja" }, current.display)
        ),
        el(
          "div",
          { class: "vd-focus-body" },
          el("h2", { class: "vd-focus-meaning" }, current.primaryMeaning),
          el(
            "div",
            { class: "srs-ref-chips" },
            current.facets.map((f) => el("span", { class: "srs-chip" }, cardTypeLabel(f.cardType)))
          )
        )
      ),
      el(
        "div",
        { class: "vd-focus-actions" },
        el(
          "button",
          {
            type: "button",
            class: "btn btn-secondary",
            onClick: () => recordTriage(current.entryId, "learn")
          },
          el("span", { class: "kbd-pill" }, "L"),
          "Learn"
        ),
        el(
          "button",
          {
            type: "button",
            class: "btn btn-secondary",
            onClick: () => recordTriage(current.entryId, "known")
          },
          el("span", { class: "kbd-pill" }, "K"),
          "Already know"
        ),
        el(
          "button",
          {
            type: "button",
            class: "btn btn-secondary",
            onClick: () => recordTriage(current.entryId, "skip")
          },
          el("span", { class: "kbd-pill" }, "S"),
          "Skip"
        ),
        el(
          "button",
          {
            type: "button",
            class: "btn btn-ghost",
            disabled: state.triageOrder.length === 0,
            onClick: undoLastTriage
          },
          el("span", { class: "kbd-pill" }, "Z"),
          "Undo"
        )
      )
    );
  }

  function renderPicker() {
    const q = state.pickerFilter.trim().toLowerCase();
    const list = state.includeLocked ? [...M.LESSON_POOL, ...M.LOCKED_ENTRIES] : [...M.LESSON_POOL];
    const filtered = list.filter((e) => {
      if (!q) return true;
      return (
        e.display.toLowerCase().includes(q) ||
        e.primaryMeaning.toLowerCase().includes(q) ||
        getActiveDeckName(e.originCollectionId).toLowerCase().includes(q)
      );
    });

    const lockCbId = "vd-show-locked";

    return el(
      "div",
      { class: "vd-pl-shell" },
      el(
        "div",
        { class: "vd-picker-bar" },
        el("input", {
          type: "search",
          class: "srs-input",
          placeholder: "Filter by kanji, meaning, or deck…",
          "aria-label": "Filter lesson candidates",
          value: state.pickerFilter,
          onInput: (ev) => {
            state.pickerFilter = ev.target.value;
            const pos = ev.target.selectionStart;
            render();
            const inp = rootEl.querySelector('input[type="search"]');
            if (inp) {
              inp.focus();
              inp.setSelectionRange(pos, pos);
            }
          }
        }),
        el(
          "label",
          { class: "check-row", for: lockCbId },
          el("input", {
            id: lockCbId,
            type: "checkbox",
            class: "check-input",
            checked: state.includeLocked,
            onChange: (ev) => {
              state.includeLocked = ev.target.checked;
              render();
            }
          }),
          el("span", null, "Show prerequisite-locked (" + M.LOCKED_ENTRIES.length + ")")
        )
      ),
      el(
        "ul",
        { class: "vd-pl-list" },
        filtered.map((entry) => {
          const isLocked = entry.locked && !state.bypassedIds.has(entry.entryId);
          const isSelected = state.pickerSelected.has(entry.entryId);
          const cbId = "vd-pick-" + entry.entryId;

          const prereqRow =
            entry.missingPrerequisites && entry.missingPrerequisites.length > 0
              ? el(
                  "div",
                  { class: "vd-prereq-list" },
                  entry.missingPrerequisites.map((p) => {
                    if (p.reason === "below_stability" && p.requiredStability) {
                      const pct = Math.min(100, (p.currentStability / p.requiredStability) * 100);
                      return el(
                        "span",
                        { class: "vd-stab-pill", dataset: { entity: p.entryKind } },
                        el("span", { lang: "ja" }, p.display),
                        el(
                          "span",
                          { class: "srs-mono" },
                          p.currentStability.toFixed(1) + "d / " + p.requiredStability.toFixed(1) + "d"
                        ),
                        el(
                          "span",
                          { class: "vd-stab-bar", "aria-hidden": "true" },
                          el("span", {
                            class: "vd-stab-fill",
                            style: "inline-size:" + pct.toFixed(0) + "%"
                          })
                        )
                      );
                    }
                    return el(
                      "span",
                      { class: "srs-chip srs-chip-entity", dataset: { entity: p.entryKind } },
                      icon("lock", "icon-sm"),
                      el("span", { lang: "ja" }, p.display),
                      " · unlearned"
                    );
                  })
                )
              : null;

          return el(
            "li",
            { class: "vd-pl-row" },
            el(
              "div",
              { class: "vd-pl-row-top" },
              el(
                "label",
                { class: "check-row", for: cbId, "aria-label": "Select " + entry.display },
                el("input", {
                  id: cbId,
                  type: "checkbox",
                  class: "check-input",
                  checked: isSelected,
                  disabled: isLocked,
                  onChange: (ev) => {
                    if (ev.target.checked) state.pickerSelected.add(entry.entryId);
                    else state.pickerSelected.delete(entry.entryId);
                    render();
                  }
                }),
                el(
                  "span",
                  { class: "srs-specimen-sm", dataset: { entity: entry.entryKind }, lang: "ja" },
                  entry.display
                )
              ),
              el(
                "div",
                { class: "vd-pl-info" },
                el("p", { class: "vd-pl-meaning" }, entry.primaryMeaning),
                el(
                  "div",
                  { class: "vd-pl-sub" },
                  el("span", { class: "srs-mono" }, entry.facets.length + " facets")
                ),
                prereqRow
              ),
              isLocked
                ? el(
                    "button",
                    {
                      type: "button",
                      class: "btn btn-secondary btn-sm",
                      onClick: () => {
                        state.bypassedIds.add(entry.entryId);
                        state.pickerSelected.add(entry.entryId);
                        state.notice = "Bypassed prerequisites for " + entry.display + ".";
                        render();
                      }
                    },
                    icon("unlock", "icon-sm"),
                    "Bypass lock"
                  )
                : el(
                    "span",
                    { class: "srs-chip" },
                    isSelected ? "Queued" : "Available"
                  )
            )
          );
        })
      )
    );
  }

  function renderTriagedDrawer() {
    const count = state.triageOrder.length;
    const labelMap = { learn: "Learn", known: "Already know", skip: "Skip" };

    return el(
      "details",
      { class: "vd-triaged-drawer", open: count > 0 },
      el(
        "summary",
        { class: "vd-triaged-summary" },
        el("span", null, "Triaged this session (" + count + ")"),
        icon("chevron-down", "icon-sm")
      ),
      count === 0
        ? el("p", { class: "srs-muted", style: "padding:0 var(--space-3) var(--space-3)" }, "No items triaged yet.")
        : el(
            "ul",
            { class: "vd-triaged-list" },
            state.triageOrder.map((id) => {
              const entry =
                M.LESSON_POOL.find((e) => e.entryId === id) ||
                M.LOCKED_ENTRIES.find((e) => e.entryId === id);
              if (!entry) return null;
              const choice = state.triageChoices[id];
              return el(
                "li",
                { class: "vd-triaged-item" },
                el(
                  "span",
                  { style: "display:inline-flex;align-items:center;gap:var(--space-2)" },
                  el(
                    "span",
                    { class: "srs-specimen-xs", dataset: { entity: entry.entryKind }, lang: "ja" },
                    entry.display
                  ),
                  el("span", null, entry.primaryMeaning),
                  el("span", { class: "srs-chip" }, labelMap[choice] || choice)
                ),
                el(
                  "button",
                  {
                    type: "button",
                    class: "btn btn-ghost btn-sm",
                    onClick: () => recordTriage(id, null)
                  },
                  icon("undo", "icon-sm"),
                  "Undo"
                )
              );
            })
          )
    );
  }

  function renderPreLesson() {
    const queued = computeQueuedBatch();
    const totalFacets = queued.reduce((acc, e) => acc + activeFacetKeys(e).length, 0);

    return el(
      "div",
      { class: "vd-root" },
      renderAppHeader("lessons"),
      el(
        "main",
        { class: "srs-main" },
        noticeBanner(),
        el(
          "div",
          { class: "vd-pl-shell" },
          el(
            "div",
            { class: "vd-pl-header" },
            el("h1", { class: "srs-page-title" }, "Prepare lesson")
          ),
          el(
            "div",
            { class: "vd-pl-controls" },
            el(
              "div",
              { class: "vd-budget-group" },
              el(
                "button",
                {
                  type: "button",
                  class: "btn-icon",
                  "aria-label": "Decrease facet budget",
                  disabled: state.facetBudget <= 4,
                  onClick: () => {
                    state.facetBudget = Math.max(4, state.facetBudget - 2);
                    state.budgetSaved = false;
                    render();
                  }
                },
                icon("minus", "icon-sm")
              ),
              el("span", { class: "vd-budget-val" }, state.facetBudget + " facets"),
              el(
                "button",
                {
                  type: "button",
                  class: "btn-icon",
                  "aria-label": "Increase facet budget",
                  disabled: state.facetBudget >= 24,
                  onClick: () => {
                    state.facetBudget = Math.min(24, state.facetBudget + 2);
                    state.budgetSaved = false;
                    render();
                  }
                },
                icon("plus", "icon-sm")
              ),
              el(
                "button",
                {
                  type: "button",
                  class: "btn btn-ghost btn-sm",
                  onClick: () => {
                    state.budgetSaved = true;
                    state.notice = "Saved " + state.facetBudget + " facets as your default batch budget.";
                    render();
                  }
                },
                state.budgetSaved ? icon("check", "icon-sm") : null,
                state.budgetSaved ? "Saved" : "Save as default"
              )
            ),
            el(
              "div",
              { class: "btn-strip vd-mode-switch", role: "group", "aria-label": "Pre-lesson view mode" },
              [
                ["checklist", "Checklist"],
                ["focus", "Focus stack"],
                ["picker", "Lesson picker"]
              ].map(([key, label]) =>
                el(
                  "button",
                  {
                    type: "button",
                    class: "btn-strip-item",
                    "aria-pressed": state.plMode === key ? "true" : "false",
                    onClick: () => {
                      state.plMode = key;
                      render();
                    }
                  },
                  label
                )
              )
            )
          ),
          renderFacetMeter(queued),
          state.plMode === "checklist"
            ? renderChecklist()
            : state.plMode === "focus"
              ? renderFocusStack()
              : renderPicker(),
          renderTriagedDrawer(),
          el(
            "div",
            { class: "vd-pl-footer" },
            el(
              "button",
              {
                type: "button",
                class: "btn btn-primary",
                disabled: queued.length === 0,
                onClick: () => {
                  state.introEntryId = M.INTRO_ENTRIES[0].entryId;
                  state.introPhase = "intro";
                  setSurface("intro");
                }
              },
              "Start lesson (" + totalFacets + (totalFacets === 1 ? " facet)" : " facets)"),
              icon("arrow-right", "icon-sm")
            )
          )
        )
      )
    );
  }

  // =========================================================================
  // Surface 3 — Continuous Monograph + WaniKani Docked Rail + Graduation
  // =========================================================================
  function introIndex() {
    const idx = M.INTRO_ENTRIES.findIndex((e) => e.entryId === state.introEntryId);
    return idx >= 0 ? idx : 0;
  }

  function stepIntro(dir) {
    if (state.introPhase === "intro") {
      const idx = introIndex();
      const next = idx + dir;
      if (next >= 0 && next < M.INTRO_ENTRIES.length) {
        state.introEntryId = M.INTRO_ENTRIES[next].entryId;
        state.visitedIntroIds.add(state.introEntryId);
        render();
        window.scrollTo({ top: 0, behavior: "smooth" });
      } else if (dir > 0 && next >= M.INTRO_ENTRIES.length) {
        state.introPhase = "ready";
        render();
        window.scrollTo({ top: 0, behavior: "smooth" });
      }
    } else if (state.introPhase === "ready") {
      if (dir < 0) {
        state.introPhase = "intro";
        state.introEntryId = M.INTRO_ENTRIES[M.INTRO_ENTRIES.length - 1].entryId;
        render();
      } else {
        state.introPhase = "quiz";
        render();
      }
    } else if (state.introPhase === "quiz" && dir < 0) {
      state.introPhase = "ready";
      render();
    } else if (state.introPhase === "graduated" && dir < 0) {
      state.introPhase = "quiz";
      render();
    }
  }

  function renderMonographEntry(entry) {
    const p = entry.payload;
    const isKanji = entry.entryKind === "kanji";
    const isVocab = entry.entryKind === "vocab";
    const isRadical = entry.entryKind === "radical";

    const anchors = [
      ["#sec-specimen", "Specimen"],
      ["#sec-meaning", "Meaning"]
    ];
    if (isKanji || isVocab) anchors.push(["#sec-reading", "Reading"]);
    if (isKanji) anchors.push(["#sec-strokes", "Strokes & Vocab"]);
    else anchors.push(["#sec-notes", "Notes"]);

    const primaryMeaning = p.meanings.find((m) => m.isPrimary)?.text || p.meanings[0].text;
    const altMeanings = p.meanings.filter((m) => !m.isPrimary).map((m) => m.text);

    const glyphNode =
      isVocab && p.furiganaSegments
        ? M.renderFurigana(p.furiganaSegments)
        : p.character || p.displayForm;

    const hero = el(
      "section",
      { id: "sec-specimen", class: "vd-mono-hero", dataset: { entity: entry.entryKind } },
      el(
        "div",
        {
          class: "vd-mono-glyph",
          dataset: { kind: isVocab ? "vocab" : "single" },
          lang: "ja"
        },
        glyphNode
      ),
      el(
        "div",
        { class: "vd-mono-hero-info" },
        el("div", { class: "vd-mono-top-row" }, entityHanko(entry.entryKind)),
        el("h1", { class: "vd-mono-title" }, primaryMeaning),
        altMeanings.length > 0
          ? el("p", { class: "srs-muted" }, "Also: " + altMeanings.join(" · "))
          : null
      )
    );

    // Parts / Constituents
    let partsBlock = null;
    if (isKanji && p.components) {
      partsBlock = el(
        "div",
        { class: "vd-parts-grid" },
        p.components.map((c) =>
          el(
            "span",
            { class: "vd-part-chip", dataset: { entity: c.kind } },
            c.position === "hen" ? icon("position-hen", "icon-sm") : icon("position-tsukuri", "icon-sm"),
            el("span", { class: "vd-part-char", lang: "ja" }, c.character),
            el("span", null, c.displayName)
          )
        )
      );
    } else if (isVocab && p.kanji) {
      partsBlock = el(
        "div",
        { class: "vd-parts-grid" },
        p.kanji.map((k) =>
          el(
            "span",
            { class: "vd-part-chip", dataset: { entity: "kanji" } },
            el("span", { class: "vd-part-char", lang: "ja" }, k.character),
            el("span", null, k.primaryMeaning)
          )
        )
      );
    } else if (isRadical && p.originKanji) {
      partsBlock = el(
        "div",
        { class: "vd-parts-grid" },
        el(
          "span",
          { class: "vd-part-chip", dataset: { entity: "kanji" } },
          el("span", { class: "vd-part-char", lang: "ja" }, p.originKanji.character),
          el("span", null, "Origin kanji · " + p.originKanji.primaryMeaning)
        )
      );
    }

    const meaningSection = el(
      "section",
      { id: "sec-meaning", class: "vd-mono-section" },
      el("h2", { class: "srs-section-title" }, "Meaning"),
      partsBlock,
      M.renderRichDoc(p.meaningMnemonic)
    );

    // Reading Section (Kanji & Vocab)
    let readingSection = null;
    if (isKanji && p.readings) {
      const groups = [
        ["On’yomi", p.readings.filter((r) => r.type === "on")],
        ["Kun’yomi", p.readings.filter((r) => r.type === "kun")],
        ["Nanori", p.readings.filter((r) => r.type === "nanori")]
      ].filter(([, arr]) => arr.length > 0);

      readingSection = el(
        "section",
        { id: "sec-reading", class: "vd-mono-section" },
        el("h2", { class: "srs-section-title" }, "Reading"),
        el(
          "div",
          { class: "vd-readings-row" },
          groups.map(([lbl, items]) =>
            el(
              "div",
              { class: "vd-reading-group" },
              el("h3", { class: "srs-sub-title" }, lbl),
              el(
                "div",
                { class: "vd-reading-chips" },
                items.map((r) =>
                  el(
                    "span",
                    {
                      class: "vd-reading-chip",
                      dataset: { entity: entry.entryKind, primary: r.isPrimary ? "true" : "false" },
                      lang: "ja"
                    },
                    r.reading + (r.okurigana || "")
                  )
                )
              )
            )
          )
        ),
        M.renderRichDoc(p.readingMnemonic)
      );
    } else if (isVocab) {
      readingSection = el(
        "section",
        { id: "sec-reading", class: "vd-mono-section" },
        el("h2", { class: "srs-section-title" }, "Reading"),
        el(
          "div",
          { class: "vd-parts-grid" },
          el(
            "span",
            { class: "vd-reading-chip", dataset: { entity: "vocab", primary: "true" }, lang: "ja" },
            p.primaryReading
          ),
          (p.kanjiReadingHints || []).map((h) =>
            el(
              "span",
              {
                class: h.isIrregular ? "srs-chip srs-chip-warn" : "srs-chip srs-chip-success"
              },
              el("span", { lang: "ja" }, h.kanjiCharacter + " → " + h.readingKana),
              h.isIrregular ? " · Irregular" : " · Reused"
            )
          )
        ),
        M.renderRichDoc(p.readingMnemonic)
      );
    }

    // Strokes & Attached Vocab (Kanji)
    let strokesSection = null;
    if (isKanji && p.strokePaths) {
      const vocabTable =
        p.attachedVocab && p.attachedVocab.length > 0
          ? el(
              "div",
              { class: "vd-table-wrap" },
              el(
                "table",
                { class: "vd-table" },
                el(
                  "thead",
                  null,
                  el(
                    "tr",
                    null,
                    el("th", { scope: "col" }, "Word"),
                    el("th", { scope: "col" }, "Reading"),
                    el("th", { scope: "col" }, "Meaning"),
                    el("th", { scope: "col" }, "Status")
                  )
                ),
                el(
                  "tbody",
                  null,
                  p.attachedVocab.map((v) => {
                    const hr = v.readings && v.readings[0];
                    const isIrreg = hr && hr.isIrregular;
                    return el(
                      "tr",
                      null,
                      el("td", { class: "vd-table-ja", lang: "ja" }, v.displayForm),
                      el("td", { lang: "ja" }, v.primaryReading),
                      el("td", null, v.primaryMeaning),
                      el(
                        "td",
                        null,
                        el(
                          "span",
                          { class: isIrreg ? "srs-chip srs-chip-warn" : "srs-chip srs-chip-success" },
                          isIrreg ? "Irregular" : "Reused"
                        )
                      )
                    );
                  })
                )
              )
            )
          : null;

      strokesSection = el(
        "section",
        { id: "sec-strokes", class: "vd-mono-section" },
        el("h2", { class: "srs-section-title" }, "Strokes & Vocab"),
        el(
          "div",
          { class: "vd-trace-vocab-grid" },
          M.createGuidedTrace(p.strokePaths, p.character, 0),
          el("div", { class: "vd-mono-section" }, el("h3", { class: "srs-sub-title" }, "Attached vocabulary"), vocabTable)
        )
      );
    }

    const deckNoteSection = p.deckNote
      ? el(
          "section",
          { id: "sec-notes", class: "vd-mono-section" },
          el("h2", { class: "srs-section-title" }, "Deck note"),
          M.renderRichDoc(p.deckNote)
        )
      : null;

    return el(
      "div",
      { class: "vd-intro-main" },
      el(
        "nav",
        { class: "vd-anchor-bar", "aria-label": "Entry sections" },
        anchors.map(([href, lbl]) => el("a", { href, class: "vd-anchor-link" }, lbl))
      ),
      hero,
      el("hr", { class: "srs-divider" }),
      meaningSection,
      readingSection ? el("hr", { class: "srs-divider" }) : null,
      readingSection,
      strokesSection ? el("hr", { class: "srs-divider" }) : null,
      strokesSection,
      deckNoteSection ? el("hr", { class: "srs-divider" }) : null,
      deckNoteSection
    );
  }

  function renderReadySlide() {
    return el(
      "div",
      { class: "vd-intro-main" },
      el(
        "section",
        { class: "vd-transition-panel" },
        el("h1", { class: "srs-page-title" }, "Ready for the quiz?"),
        el("p", { class: "srs-muted" }, "8 cards · 4 items"),
        el(
          "div",
          { class: "vd-meter-chips" },
          M.INTRO_ENTRIES.map((e) =>
            el(
              "span",
              { class: "vd-entity-chip", dataset: { entity: e.entryKind } },
              el("span", { class: "vd-entity-chip-ja", lang: "ja" }, e.payload.character || e.payload.displayForm),
              el("span", null, e.entryKind)
            )
          )
        ),
        el(
          "div",
          { class: "vd-hero-actions" },
          el(
            "button",
            {
              type: "button",
              class: "btn btn-primary vd-cta-btn",
              onClick: () => {
                state.introPhase = "quiz";
                state.quizVerdict = null;
                render();
              }
            },
            "Start Quiz",
            icon("arrow-right", "icon-sm")
          ),
          el(
            "button",
            {
              type: "button",
              class: "btn btn-ghost",
              onClick: () => {
                state.introEntryId = M.INTRO_ENTRIES[M.INTRO_ENTRIES.length - 1].entryId;
                state.introPhase = "intro";
                render();
              }
            },
            icon("arrow-left", "icon-sm"),
            "Back to " + (M.INTRO_ENTRIES[M.INTRO_ENTRIES.length - 1].payload.displayForm || "last item")
          )
        )
      )
    );
  }

  function renderQuizSlide() {
    const q = M.QUIZ_PREVIEW;
    const card = q.currentCard;
    const cleared = q.progress.clearedCards + (state.quizVerdict === "pass" ? 1 : 0);

    return el(
      "div",
      { class: "vd-intro-main" },
      el(
        "div",
        { class: "vd-quiz-wrap" },
        el(
          "div",
          { class: "vd-quiz-head" },
          el("h1", { class: "srs-section-title" }, "Learn-Check Quiz"),
          el("span", { class: "srs-mono srs-muted" }, cleared + "/" + q.progress.totalCards + " cleared")
        ),
        el(
          "div",
          { class: "vd-lookahead", "aria-label": "Upcoming quiz cards" },
          el("span", { class: "srs-muted" }, "Up next:"),
          q.upcomingCards.map((u) =>
            el(
              "span",
              { class: "vd-entity-chip", dataset: { entity: u.entryKind } },
              el("span", { class: "vd-entity-chip-ja", lang: "ja" }, u.display),
              el("span", null, "· " + u.label)
            )
          )
        ),
        el(
          "article",
          { class: "srs-card", dataset: { entity: card.entryKind } },
          el(
            "div",
            { class: "srs-cap" },
            el(
              "div",
              { class: "srs-cap-top" },
              entityHanko(card.entryKind),
              el("span", { class: "srs-prompt-cue" }, card.promptCue)
            ),
            el("div", { class: "srs-hero", dataset: { kind: "single" }, lang: "ja" }, card.display),
            el("div", { class: "srs-cap-meta" })
          ),
          el(
            "div",
            { class: "srs-desk" },
            el(
              "form",
              {
                class: "vd-quiz-form",
                onSubmit: (ev) => {
                  ev.preventDefault();
                  const val = state.quizInput.trim();
                  const accepted = ["メイ", "めい", "ミョウ", "みょう", "mei", "myou"];
                  state.quizVerdict = accepted.includes(val.toLowerCase()) ? "pass" : "fail";
                  render();
                }
              },
              el(
                "div",
                { class: "vd-quiz-input-row" },
                el("input", {
                  type: "text",
                  class: "srs-input",
                  placeholder: card.placeholder,
                  "aria-label": "Type reading for " + card.display,
                  value: state.quizInput,
                  onInput: (ev) => {
                    state.quizInput = ev.target.value;
                  }
                }),
                el("button", { type: "submit", class: "btn btn-primary" }, "Check")
              )
            ),
            state.quizVerdict === "pass"
              ? el(
                  "div",
                  { class: "srs-chip srs-chip-success", role: "status" },
                  icon("check", "icon-sm"),
                  "Correct — accepted readings: " + card.expectedAll.join(" · ")
                )
              : state.quizVerdict === "fail"
                ? el(
                    "div",
                    { class: "srs-chip srs-chip-warn", role: "status" },
                    icon("alert", "icon-sm"),
                    "Expected " + card.expectedAll.join(" · ")
                  )
                : null,
            el(
              "div",
              { class: "srs-escape-row" },
              el(
                "button",
                {
                  type: "button",
                  class: "btn btn-ghost btn-sm",
                  onClick: () => {
                    state.quizHintOpen = !state.quizHintOpen;
                    render();
                  }
                },
                state.quizHintOpen ? "Hide hint" : "Show hint"
              )
            ),
            state.quizHintOpen ? el("p", { class: "srs-muted" }, card.hint) : null
          )
        )
      )
    );
  }

  function renderGraduationSlide() {
    const grad = M.GRADUATION_PREVIEW;
    return el(
      "div",
      { class: "vd-intro-main" },
      el(
        "section",
        { class: "vd-transition-panel" },
        icon("momiji-fallen-leaves", "vd-leaves-grad"),
        el("h1", { class: "srs-page-title" }, "Lesson graduated"),
        el(
          "p",
          { class: "srs-muted" },
          grad.graduatedCount + " cards graduated · First review " + grad.firstDueAt
        ),
        el(
          "ul",
          { class: "vd-grad-grid" },
          grad.cards.map((c) =>
            el(
              "li",
              { class: "vd-grad-item" },
              el(
                "span",
                { class: "srs-specimen-xs", dataset: { entity: c.entryKind }, lang: "ja" },
                c.display
              ),
              el(
                "div",
                { class: "vd-grad-item-info" },
                el("span", { class: "vd-grad-item-type" }, cardTypeLabel(c.cardType))
              )
            )
          )
        ),
        el(
          "div",
          { class: "vd-hero-actions" },
          el(
            "button",
            {
              type: "button",
              class: "btn btn-primary",
              onClick: () => {
                state.deckView = false;
                setSurface("dashboard");
              }
            },
            "Return to Study"
          ),
          el(
            "button",
            {
              type: "button",
              class: "btn btn-secondary",
              onClick: () => {
                state.introEntryId = M.INTRO_ENTRIES[0].entryId;
                state.introPhase = "intro";
                render();
              }
            },
            "Restart intro"
          )
        )
      )
    );
  }

  function renderWaniKaniRail() {
    const idx = introIndex();
    const isIntro = state.introPhase === "intro";
    const isReady = state.introPhase === "ready";
    const isQuiz = state.introPhase === "quiz";
    const isGrad = state.introPhase === "graduated";

    const nextLabel = isIntro && idx === M.INTRO_ENTRIES.length - 1
      ? "Quiz"
      : isReady
        ? "Start Quiz"
        : "Next";

    return el(
      "footer",
      { class: "vd-wk-rail", "aria-label": "Lesson queue navigation" },
      el(
        "div",
        { class: "vd-wk-rail-inner" },
        el(
          "div",
          { class: "vd-wk-items", role: "group", "aria-label": "Lesson batch items" },
          M.INTRO_ENTRIES.map((e) => {
            const label = e.payload.character || e.payload.displayForm;
            const active = isIntro && state.introEntryId === e.entryId;
            return el(
              "button",
              {
                type: "button",
                class: "vd-wk-chip",
                dataset: { entity: e.entryKind },
                "aria-current": active ? "step" : undefined,
                onClick: () => {
                  state.introEntryId = e.entryId;
                  state.introPhase = "intro";
                  state.visitedIntroIds.add(e.entryId);
                  render();
                  window.scrollTo({ top: 0, behavior: "smooth" });
                }
              },
              state.visitedIntroIds.has(e.entryId) && !active ? icon("check", "icon-sm") : null,
              el("span", { lang: "ja" }, label)
            );
          }),
          el("span", { class: "vd-wk-sep", "aria-hidden": "true" }),
          el(
            "button",
            {
              type: "button",
              class: "vd-wk-chip vd-wk-chip-quiz",
              "aria-current": isReady || isQuiz || isGrad ? "step" : undefined,
              onClick: () => {
                state.introPhase = isQuiz ? "quiz" : "ready";
                render();
                window.scrollTo({ top: 0, behavior: "smooth" });
              }
            },
            "Quiz"
          )
        ),
        el(
          "div",
          { class: "vd-wk-nav" },
          el(
            "button",
            {
              type: "button",
              class: "btn btn-secondary btn-sm",
              disabled: isIntro && idx === 0,
              onClick: () => stepIntro(-1)
            },
            icon("arrow-left", "icon-sm"),
            "Prev"
          ),
          el(
            "button",
            {
              type: "button",
              class: "btn btn-primary btn-sm",
              disabled: isQuiz || isGrad,
              onClick: () => stepIntro(1)
            },
            nextLabel,
            icon("arrow-right", "icon-sm")
          )
        )
      )
    );
  }

  function renderIntro() {
    const entry = M.INTRO_ENTRIES[introIndex()];
    let content;
    if (state.introPhase === "ready") content = renderReadySlide();
    else if (state.introPhase === "quiz") content = renderQuizSlide();
    else if (state.introPhase === "graduated") content = renderGraduationSlide();
    else content = renderMonographEntry(entry);

    return el(
      "div",
      { class: "vd-root" },
      renderAppHeader("intro"),
      el("div", { class: "vd-intro-shell" }, content, renderWaniKaniRail())
    );
  }

  // =========================================================================
  // Surface 4 — Distraction-Free Review + Locked 3-Zone Stack (cap → verdict → desk)
  // =========================================================================
  function buildFsrsStrip(sc, activeRating, isCappedWriting, onSelect) {
    const keys = [
      ["again", "1", "Again"],
      ["hard", "2", "Hard"],
      ["good", "3", "Good"],
      ["easy", "4", "Easy"]
    ];
    return el(
      "div",
      { class: "fsrs-strip", role: "group", "aria-label": "Grade rating" },
      keys.map(([key, kbd, lbl]) => {
        const preview = sc.intervalPreviews[key];
        const disabled = isCappedWriting && key === "easy";
        return el(
          "button",
          {
            type: "button",
            class: "fsrs-btn",
            disabled,
            dataset: { pressed: activeRating === key ? "true" : "false" },
            onClick: () => {
              if (!disabled) onSelect(key);
            }
          },
          el(
            "span",
            { class: "fsrs-title-row" },
            el("span", { class: "kbd-pill" }, kbd),
            el("span", null, lbl)
          ),
          el("span", { class: "fsrs-interval" }, disabled ? "capped" : preview.label)
        );
      })
    );
  }

  function renderStudySettingsPopover() {
    const popId = "vd-study-settings";
    const tuneId = "vd-opt-tune";
    const flip4Id = "vd-opt-flip4";
    const buryId = "vd-opt-bury";
    return el(
      "div",
      { id: popId, class: "srs-popover", popover: "auto", "aria-labelledby": "vd-ss-title" },
      el(
        "div",
        { class: "vd-pop-content" },
        el(
          "div",
          { class: "vd-pop-head" },
          el("h2", { id: "vd-ss-title", class: "vd-pop-title" }, "Study options"),
          el(
            "button",
            {
              type: "button",
              class: "btn-icon",
              popovertarget: popId,
              popovertargetaction: "hide",
              "aria-label": "Close study options"
            },
            icon("close", "icon-sm")
          )
        ),
        el(
          "div",
          { class: "vd-facet-checks" },
          el(
            "label",
            { class: "check-row", for: tuneId },
            el("input", {
              id: tuneId,
              type: "checkbox",
              class: "check-input",
              checked: state.showTuning,
              onChange: (ev) => {
                state.showTuning = ev.target.checked;
                render();
              }
            }),
            el("span", null, "Show grade tuning")
          ),
          el(
            "label",
            { class: "check-row", for: flip4Id },
            el("input", {
              id: flip4Id,
              type: "checkbox",
              class: "check-input",
              checked: state.flip4,
              onChange: (ev) => {
                state.flip4 = ev.target.checked;
                render();
              }
            }),
            el("span", null, "4-button self-grade")
          ),
          el(
            "label",
            { class: "check-row", for: buryId },
            el("input", {
              id: buryId,
              type: "checkbox",
              class: "check-input",
              checked: state.burySiblings,
              onChange: (ev) => {
                state.burySiblings = ev.target.checked;
                render();
              }
            }),
            el("span", null, "Bury siblings")
          )
        ),
        el(
          "p",
          { class: "dialog-muted" },
          "Shortcuts: Space to flip, T to toggle tuning tray, 1–4 to grade."
        )
      )
    );
  }

  function renderReview() {
    const sc = M.REVIEW_SCENARIOS[state.reviewState] || M.REVIEW_SCENARIOS["typed-correct"];
    const isFlip = sc.modality === "flip";
    const isWrongScenario = sc.id === "typed-wrong";
    const isWritingMisses = sc.id === "writing-misses";

    const effectiveOutcome = state.outcomeOverride || sc.settledOutcome;
    const baseRating =
      effectiveOutcome === "incorrect"
        ? "again"
        : effectiveOutcome === "correct"
          ? "good"
          : sc.autoRating;
    const activeRating = state.tunedRating || baseRating || "good";
    const previewLabel = sc.intervalPreviews[activeRating]?.label || "4d";
    const ratingTitle = activeRating.charAt(0).toUpperCase() + activeRating.slice(1);

    const heroNode =
      sc.heroRuby && sc.heroRuby.length && (!isFlip || state.flipRevealed)
        ? M.renderFurigana(sc.heroRuby)
        : sc.heroDisplay;

    // Stationary Variant D Card Cap (hanko left, tracked cue right, zero corner modality pill, zero S/D/reps, zero front ruby leak)
    const cap = el(
      "div",
      { class: "srs-cap" },
      el(
        "div",
        { class: "srs-cap-top" },
        entityHanko(sc.entryKind),
        el("span", { class: "srs-prompt-cue" }, sc.promptCue)
      ),
      el("div", { class: "srs-hero", dataset: { kind: sc.heroKind }, lang: "ja" }, heroNode),
      el("div", { class: "srs-cap-meta" })
    );

    const isPass = effectiveOutcome === "correct";

    // Middle Verdict / Flip Rating Bar (locked 3-zone stack: cap → bottomBar → desk)
    let bottomBar = null;
    if (isFlip && state.flipRevealed) {
      bottomBar = el(
        "div",
        { class: "vd-flip-bar" },
        state.flip4
          ? buildFsrsStrip(sc, state.flipSelectedRating, false, (rating) => {
              state.flipSelectedRating = rating;
              state.notice = "Rated " + rating + " (" + sc.intervalPreviews[rating].label + ").";
              render();
            })
          : el(
              "div",
              { class: "vd-flip-pair" },
              el(
                "button",
                {
                  type: "button",
                  class: "btn btn-secondary vd-flip-btn",
                  onClick: () => {
                    state.flipSelectedRating = "again";
                    state.notice = "Rated Missed it · scheduled in " + sc.intervalPreviews.again.label + ".";
                    render();
                  }
                },
                "Missed it",
                el("span", { class: "srs-mono srs-muted" }, sc.intervalPreviews.again.label)
              ),
              el(
                "button",
                {
                  type: "button",
                  class: "btn btn-primary vd-flip-btn",
                  onClick: () => {
                    state.flipSelectedRating = "good";
                    state.notice = "Rated Got it · scheduled in " + sc.intervalPreviews.good.label + ".";
                    render();
                  }
                },
                "Got it",
                el("span", { class: "srs-mono" }, sc.intervalPreviews.good.label)
              )
            )
      );
    } else if (!isFlip) {
      const verdictText = isPass ? "Correct" : "Incorrect";

      bottomBar = el(
        "div",
        { class: "vd-verdict-bar", dataset: { outcome: isPass ? "correct" : "incorrect" } },
        el(
          "div",
          { class: "vd-verdict-main" },
          el(
            "div",
            { class: "vd-verdict-status", role: "status", "aria-live": "polite" },
            icon(isPass ? "check" : "x-circle", "icon-md"),
            el("span", null, verdictText + " · " + ratingTitle),
            el("span", { class: "vd-verdict-interval" }, "· " + previewLabel),
            isWritingMisses
              ? el("span", { class: "srs-cap-chip srs-mono" }, sc.summaryBadge || "2 misses")
              : null,
            el(
              "span",
              {
                class: "srs-delay-pill",
                "data-vd-delay-pill": "true",
                hidden: state.delayRemaining <= 0
              },
              "Next in " + state.delayRemaining.toFixed(1) + "s"
            )
          ),
          el(
            "div",
            { class: "vd-verdict-actions" },
            isPass
              ? el(
                  "button",
                  {
                    type: "button",
                    class: "btn btn-ghost btn-sm",
                    onClick: () => {
                      state.outcomeOverride = "incorrect";
                      state.tunedRating = null;
                      clearDelayTimer();
                      state.delayRemaining = 0;
                      render();
                    }
                  },
                  "Mark incorrect"
                )
              : null,
            el(
              "button",
              {
                type: "button",
                class: "btn btn-secondary btn-sm",
                "aria-expanded": state.showTuning ? "true" : "false",
                onClick: () => {
                  state.showTuning = !state.showTuning;
                  render();
                }
              },
              "Tune",
              el("span", { class: "kbd-pill" }, "T"),
              icon("chevron-down", "icon-sm")
            ),
            el(
              "button",
              {
                type: "button",
                class: "btn btn-primary btn-sm",
                "data-vd-next-btn": "true",
                disabled: state.delayRemaining > 0,
                onClick: () => {
                  const order = ["typed-correct", "typed-wrong", "writing-misses", "flip"];
                  const nextKey = order[(order.indexOf(state.reviewState) + 1) % order.length];
                  state.reviewState = nextKey;
                  resetReviewInteraction();
                  render();
                }
              },
              "Next",
              icon("arrow-right", "icon-sm")
            )
          )
        ),
        el(
          "div",
          { class: "vd-tuning-collapse", dataset: { open: state.showTuning ? "true" : "false" } },
          el(
            "div",
            { class: "vd-tuning-inner" },
            el(
              "div",
              { class: "vd-tuning-pad" },
              buildFsrsStrip(sc, activeRating, isWritingMisses, (rating) => {
                state.tunedRating = rating;
                render();
              })
            )
          )
        )
      );
    }

    // Desk back content
    let desk;
    if (isFlip && !state.flipRevealed) {
      desk = el(
        "div",
        { class: "srs-desk", style: "justify-items:center;padding-block:var(--space-8)" },
        el(
          "button",
          {
            type: "button",
            class: "btn btn-primary vd-cta-btn",
            onClick: () => {
              state.flipRevealed = true;
              render();
            }
          },
          icon("flip-card", "icon-sm"),
          "Reveal Answer",
          el("span", { class: "kbd-pill" }, "Space")
        )
      );
    } else {
      const wrongRecovery =
        !isFlip && !isPass
          ? el(
              "div",
              null,
              el(
                "div",
                { class: "srs-escape-row" },
                el(
                  "button",
                  {
                    type: "button",
                    class: "btn btn-secondary btn-sm",
                    onClick: () => {
                      state.outcomeOverride = "correct";
                      state.tunedRating = null;
                      clearDelayTimer();
                      state.delayRemaining = 0;
                      render();
                    }
                  },
                  "Mark correct / Undo"
                ),
                sc.synonymCandidate
                  ? el(
                      "button",
                      {
                        type: "button",
                        class: "token-suggest-btn",
                        disabled: state.synonymAdded,
                        onClick: () => {
                          state.synonymAdded = true;
                          render();
                        }
                      },
                      state.synonymAdded ? icon("check", "icon-sm") : icon("plus", "icon-sm"),
                      state.synonymAdded
                        ? "Added “" + sc.synonymCandidate + "”"
                        : "Add synonym"
                    )
                  : null
              ),
              el("hr", { class: "srs-divider srs-divider-inset" })
            )
          : null;

      const diffBlock =
        isWrongScenario && sc.diff
          ? el(
              "ul",
              { class: "srs-diff-list", "aria-label": "Answer comparison" },
              sc.diff.map((d) =>
                el("li", { class: "srs-diff-chip", dataset: { diff: d.status } }, d.text)
              )
            )
          : null;

      desk = el(
        "div",
        { class: "srs-desk" },
        wrongRecovery,
        diffBlock,
        el(
          "div",
          { class: "srs-desk-grid" },
          el(
            "div",
            { class: "srs-desk-col" },
            el("p", { class: "srs-answer-primary" }, sc.primaryAnswer),
            sc.secondaryAnswers && sc.secondaryAnswers.length
              ? el("p", { class: "srs-muted" }, "Also: " + sc.secondaryAnswers.join(" · "))
              : null,
            el(
              "dl",
              { class: "vd-reading-dl" },
              sc.readings.map((r) =>
                el(
                  "div",
                  { class: "vd-reading-dl-row" },
                  el("dt", null, r.type),
                  el("dd", { lang: "ja" }, r.value)
                )
              )
            ),
            el(
              "div",
              { class: "srs-ref-chips" },
              sc.components.map((c) =>
                el(
                  "span",
                  { class: "srs-chip srs-chip-entity", dataset: { entity: c.kind } },
                  el("span", { lang: "ja" }, c.char),
                  " · " + c.name
                )
              )
            )
          ),
          el(
            "div",
            { class: "srs-desk-col" },
            el("p", { class: "srs-muted" }, sc.mnemonic),
            sc.deckNote ? el("p", { class: "srs-muted" }, sc.deckNote) : null
          )
        ),
        isWritingMisses && sc.strokePaths
          ? M.createStrokeOrderStrip(sc.strokePaths, sc.heroDisplay)
          : null
      );
    }

    return el(
      "div",
      { class: "srs-study-shell" },
      el(
        "header",
        { class: "srs-topbar" },
        el(
          "button",
          {
            type: "button",
            class: "btn-icon",
            "aria-label": "Back to Study home",
            onClick: () => setSurface("dashboard")
          },
          icon("home", "icon-md")
        ),
        el("div", { class: "srs-topbar-progress" }, "14 / 38"),
        el(
          "button",
          {
            type: "button",
            class: "btn-icon",
            popovertarget: "vd-study-settings",
            "aria-label": "Study options"
          },
          icon("settings", "icon-md")
        )
      ),
      renderStudySettingsPopover(),
      el(
        "main",
        { class: "srs-study-stage" },
        noticeBanner(),
        el("article", { class: "srs-card", dataset: { entity: sc.entryKind } }, cap, bottomBar, desk)
      )
    );
  }

  // =========================================================================
  // Keyboard Shortcuts (Focus-safe)
  // =========================================================================
  window.addEventListener("keydown", (ev) => {
    const tag = ev.target && ev.target.tagName;
    if (tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT") return;
    if (ev.metaKey || ev.ctrlKey || ev.altKey) return;

    if (state.surface === "dashboard") {
      if (ev.key === "r" || ev.key === "R") {
        setSurface("review");
      } else if (ev.key === "l" || ev.key === "L") {
        setSurface("prelesson");
      }
      return;
    }

    if (state.surface === "prelesson" && state.plMode === "focus") {
      const remaining = M.LESSON_POOL.filter((e) => !state.triageChoices[e.entryId]);
      const current = remaining[0];
      if ((ev.key === "l" || ev.key === "L") && current) recordTriage(current.entryId, "learn");
      else if ((ev.key === "k" || ev.key === "K") && current) recordTriage(current.entryId, "known");
      else if ((ev.key === "s" || ev.key === "S") && current) recordTriage(current.entryId, "skip");
      else if (ev.key === "z" || ev.key === "Z") undoLastTriage();
      return;
    }

    if (state.surface === "intro") {
      if (ev.key === "ArrowRight") {
        ev.preventDefault();
        stepIntro(1);
      } else if (ev.key === "ArrowLeft") {
        ev.preventDefault();
        stepIntro(-1);
      }
      return;
    }

    if (state.surface === "review") {
      const sc = M.REVIEW_SCENARIOS[state.reviewState];
      if (ev.key === "t" || ev.key === "T") {
        state.showTuning = !state.showTuning;
        render();
      } else if (ev.key === " " && sc && sc.modality === "flip" && !state.flipRevealed) {
        ev.preventDefault();
        state.flipRevealed = true;
        render();
      } else if (["1", "2", "3", "4"].includes(ev.key) && sc) {
        const map = { 1: "again", 2: "hard", 3: "good", 4: "easy" };
        const rating = map[ev.key];
        if (sc.id === "writing-misses" && rating === "easy") return;
        if (sc.modality === "flip" && state.flipRevealed) {
          state.flipSelectedRating = rating;
          render();
        } else if (sc.modality !== "flip" && state.showTuning) {
          state.tunedRating = rating;
          render();
        }
      }
    }
  });

  function render() {
    let reopenPopId = null;
    try {
      const openPop = rootEl.querySelector("[popover]:popover-open");
      if (openPop && openPop.id) reopenPopId = openPop.id;
    } catch {
      reopenPopId = null;
    }

    document.body.dataset.surface = state.surface;
    renderToolbar();
    rootEl.textContent = "";
    let view;
    if (state.surface === "prelesson") view = renderPreLesson();
    else if (state.surface === "intro") view = renderIntro();
    else if (state.surface === "review") view = renderReview();
    else view = renderDashboard();
    rootEl.appendChild(view);

    if (reopenPopId) {
      const nextPop = document.getElementById(reopenPopId);
      const trigger = rootEl.querySelector('[popovertarget="' + reopenPopId + '"]');
      if (nextPop && typeof nextPop.showPopover === "function") {
        try {
          nextPop.showPopover(trigger ? { source: trigger } : undefined);
        } catch {
          try {
            nextPop.showPopover();
          } catch {
            // ignore if target detached or unsupported
          }
        }
      }
    }
  }

  startMistakeDelayIfNeeded();
  render();
})();
