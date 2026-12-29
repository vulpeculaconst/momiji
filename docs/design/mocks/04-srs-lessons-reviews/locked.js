(function () {
  "use strict";

  const M = window.MOMIJI_SRS_MOCK;
  const { el, icon, divider } = M;

  const root = document.getElementById("lk-root");
  const mockToolbar = document.getElementById("mock-toolbar");

  const init = M.getInitialParams();
  const normalizeSurface = (s) => (s === "prelesson" ? "picker" : s);

  const p = new URLSearchParams(window.location.search);
  const state = {
    surface: normalizeSurface(init.surface),
    homeMode: p.get("homeMode") || "active", // active | caughtup | empty | deck
    theme: init.theme,
    // Surface 1 deck state
    decks: JSON.parse(JSON.stringify(M.ENROLLED_DECKS)),
    activeDeckId: "col_genki1_c36",
    // Surface 2 Lesson Picker state
    pickerSearch: "",
    pickerFilter: "all", // all | radical | kanji | vocab
    showLocked: init.includeLocked,
    facetBudget: M.DEFAULT_SETTINGS.defaultLessonFacetBudget,
    savedBudget: M.DEFAULT_SETTINGS.defaultLessonFacetBudget,
    pickerPool: [...M.LESSON_POOL],
    pickerLocked: [...M.LOCKED_ENTRIES],
    selectedIds: new Set(["kan_mei", "voc_tokei", "rad_oto", "voc_momiji"]),
    lastTriage: null, // { action, items }
    // Surface 3 Intro state
    introMode: p.get("introMode") || "standard", // standard | incremental
    introPhase: init.introPhase === "quiz" || init.introPhase === "graduated" ? init.introPhase : "intro",
    introIdx: Math.max(0, M.INTRO_ENTRIES.findIndex((e) => e.entryId === init.introEntry)),
    introTabId: null, // resolved per entry when null
    quizInput: "",
    quizOutcome: null, // null | correct | incorrect
    // Surface 4 Review state
    reviewState: init.reviewState || "typed-correct",
    reviewTabId: null,
    reviewPracticeStrokes: false,
    showGradeTuning: init.showTuning,
    flipFourButtons: init.flip4,
    burySiblings: false,
    stagedRating: null, // null | again | hard | good | easy
    overriddenOutcome: null, // null | correct | incorrect
    synonymAdded: false,
    delayRemainingMs: 0,
    flipRevealed: p.get("flipRevealed") === "1"
  };

  let delayTimerId = null;
  let toastTimerId = null;
  let activeTunePopover = null;
  let activeSettingsPopover = null;

  function clearDelayTimer() {
    if (delayTimerId !== null) {
      window.clearInterval(delayTimerId);
      delayTimerId = null;
    }
  }

  function startDelayIfNeeded(sc) {
    clearDelayTimer();
    if (!sc || !sc.mistakeDelayActive || state.overriddenOutcome === "correct") {
      state.delayRemainingMs = 0;
      return;
    }
    state.delayRemainingMs = sc.mistakeDelayMs || 1500;
    delayTimerId = window.setInterval(() => {
      state.delayRemainingMs = Math.max(0, state.delayRemainingMs - 100);
      updateDelayUI();
      if (state.delayRemainingMs <= 0) {
        clearDelayTimer();
      }
    }, 100);
  }

  function updateDelayUI() {
    const pill = document.getElementById("lk-delay-pill");
    const nextBtn = document.getElementById("lk-next-card-btn");
    if (pill) {
      if (state.delayRemainingMs > 0) {
        pill.textContent = "Reviewing\u2026 " + (state.delayRemainingMs / 1000).toFixed(1) + "s";
        pill.hidden = false;
      } else {
        pill.hidden = true;
      }
    }
    if (nextBtn) {
      nextBtn.disabled = state.delayRemainingMs > 0;
    }
  }

  function syncUrl() {
    const u = new URL(window.location.href);
    u.searchParams.set("surface", state.surface);
    u.searchParams.set("theme", state.theme);
    if (state.surface === "dashboard" && state.homeMode !== "active") {
      u.searchParams.set("homeMode", state.homeMode);
    } else {
      u.searchParams.delete("homeMode");
    }
    if (state.surface === "intro") {
      u.searchParams.set("introPhase", state.introPhase);
      u.searchParams.set("introMode", state.introMode);
    } else {
      u.searchParams.delete("introPhase");
      u.searchParams.delete("introMode");
    }
    if (state.surface === "review") {
      u.searchParams.set("reviewState", state.reviewState);
      if (state.showGradeTuning) u.searchParams.set("showTuning", "1");
      else u.searchParams.delete("showTuning");
      if (state.flipFourButtons) u.searchParams.set("flip4", "1");
      else u.searchParams.delete("flip4");
    } else {
      u.searchParams.delete("reviewState");
      u.searchParams.delete("showTuning");
      u.searchParams.delete("flip4");
    }
    window.history.replaceState(null, "", u.toString());
  }

  function setSurface(next, opts) {
    clearDelayTimer();
    activeTunePopover = null;
    activeSettingsPopover = null;
    state.surface = normalizeSurface(next);
    if (opts && opts.homeMode) state.homeMode = opts.homeMode;
    if (opts && opts.introPhase) state.introPhase = opts.introPhase;
    if (opts && opts.introMode) {
      state.introMode = opts.introMode;
      state.introIdx = 0;
      state.introTabId = null;
    }
    if (opts && opts.resetIntro) {
      state.introPhase = "intro";
      state.introIdx = 0;
      state.introTabId = null;
      state.quizInput = "";
      state.quizOutcome = null;
    }
    if (opts && opts.reviewState) {
      state.reviewState = opts.reviewState;
      state.reviewTabId = null;
      state.reviewPracticeStrokes = false;
      state.stagedRating = null;
      state.overriddenOutcome = null;
      state.synonymAdded = false;
      state.flipRevealed = false;
    }
    if (state.surface === "review") {
      const sc = M.REVIEW_SCENARIOS[state.reviewState] || M.REVIEW_SCENARIOS["typed-correct"];
      if (state.reviewState === "typed-wrong" && state.overriddenOutcome !== "correct") {
        startDelayIfNeeded(sc);
      } else {
        state.delayRemainingMs = 0;
      }
    }
    document.body.dataset.surface = state.surface;
    syncUrl();
    renderAll();
  }

  function toggleTheme() {
    state.theme = state.theme === "dark" ? "light" : "dark";
    M.applyTheme(state.theme);
    syncUrl();
    renderMockToolbar();
  }

  function attachAnchor(triggerBtn, popoverEl, anchorName) {
    const id = popoverEl.id;
    triggerBtn.setAttribute("popovertarget", id);
    triggerBtn.style.anchorName = "--" + anchorName;
    popoverEl.style.positionAnchor = "--" + anchorName;
  }

  function showToast(message, undoFn) {
    const prev = document.getElementById("lk-active-toast");
    if (prev) prev.remove();
    if (toastTimerId !== null) window.clearTimeout(toastTimerId);

    const toast = el("div", { id: "lk-active-toast", class: "lk-toast", role: "status", "aria-live": "polite" },
      el("span", null, message),
      undoFn ? el("button", {
        type: "button",
        class: "btn btn-ghost btn-sm",
        onClick: () => {
          toast.remove();
          undoFn();
        }
      }, icon("undo", "icon-sm"), "Undo") : null
    );
    document.body.appendChild(toast);
    toastTimerId = window.setTimeout(() => {
      if (toast.parentNode) toast.remove();
    }, 6000);
  }

  // Shared dialogs
  const unenrollDialog = M.createUnenrollDialog((deckItem, suspendUnique) => {
    const name = deckItem.enrollment.accessible ? deckItem.enrollment.title : "Revoked shared deck";
    state.decks = state.decks.filter((d) => d.enrollment.rootCollectionId !== deckItem.enrollment.rootCollectionId);
    showToast(
      "Un-enrolled " + name + (suspendUnique ? " \u00b7 suspended unique cards" : ""),
      () => {
        state.decks = JSON.parse(JSON.stringify(M.ENROLLED_DECKS));
        renderAll();
      }
    );
    if (state.homeMode === "deck") state.homeMode = "active";
    renderAll();
  });
  document.body.appendChild(unenrollDialog.element);

  let lockedDialogItem = null;
  const lockedDialogTitleId = "lk-locked-dialog-title";
  const lockedDialogBody = el("div", { class: "srs-dialog-body" });
  const lockedDialogBypassBtn = el("button", {
    type: "submit",
    value: "bypass",
    class: "btn btn-primary",
    onClick: () => {
      if (!lockedDialogItem) return;
      state.selectedIds.add(lockedDialogItem.entryId);
      showToast("Added " + lockedDialogItem.display + " (prerequisite bypassed)");
      renderAll();
    }
  }, icon("unlock", "icon-sm"), "Add to selection (bypass lock)");

  const lockedDialog = el("dialog", {
    class: "srs-dialog",
    closedby: "any",
    "aria-labelledby": lockedDialogTitleId
  },
    el("form", { method: "dialog", class: "srs-dialog-form" },
      el("div", { class: "srs-dialog-head" },
        el("h1", { id: lockedDialogTitleId, class: "srs-dialog-title" }, "Locked prerequisites"),
        el("button", { type: "submit", value: "cancel", class: "btn-icon", "aria-label": "Close dialog" }, icon("close", "icon-sm"))
      ),
      lockedDialogBody,
      el("div", { class: "srs-dialog-foot" },
        el("button", { type: "submit", value: "cancel", class: "btn btn-ghost", autofocus: true }, "Cancel"),
        lockedDialogBypassBtn
      )
    )
  );
  M.wireDialog(lockedDialog);
  document.body.appendChild(lockedDialog);

  function openLockedDialog(item) {
    lockedDialogItem = item;
    lockedDialogBody.textContent = "";
    lockedDialogBody.append(
      el("p", { class: "srs-muted" },
        el("strong", { lang: "ja" }, item.display),
        " (" + item.primaryMeaning + ") recommends completing these items first:"
      ),
      el("ul", { class: "lk-prereq-list" },
        item.missingPrerequisites.map((pr) => {
          const isStab = pr.reason === "below_stability" && pr.requiredStability;
          const pct = isStab ? Math.min(100, Math.round((pr.currentStability / pr.requiredStability) * 100)) : 0;
          return el("li", { class: "lk-prereq-row", dataset: { entity: pr.entryKind } },
            el("span", { class: "srs-specimen-xs", lang: "ja", dataset: { entity: pr.entryKind } }, pr.display),
            el("div", { class: "lk-prereq-info" },
              el("strong", { class: "srs-sub-title" },
                pr.entryKind === "radical" ? "Radical" : pr.entryKind === "kanji" ? "Kanji" : "Vocabulary"
              ),
              el("span", { class: "srs-muted srs-mono" },
                isStab
                  ? "Stability " + pr.currentStability.toFixed(1) + "d / " + pr.requiredStability.toFixed(1) + "d"
                  : "Not learned yet"
              ),
              isStab ? el("div", { class: "lk-prereq-bar", "aria-hidden": "true" },
                el("div", { class: "lk-prereq-bar-fill", style: "inline-size: " + pct + "%" })
              ) : null
            )
          );
        })
      )
    );
    lockedDialog.showModal();
  }

  // =========================================================================
  // Mock Preview Toolbar (hidden cleanly when ?chrome=0)
  // =========================================================================
  function renderMockToolbar() {
    mockToolbar.textContent = "";

    const surfGroup = el("div", { class: "mock-toolbar-group", role: "group", "aria-label": "Surface" },
      el("span", { class: "mock-toolbar-label" }, "Surface"),
      [
        ["dashboard", "1 \u00b7 Home"],
        ["picker", "2 \u00b7 Lesson Picker"],
        ["intro", "3 \u00b7 Intro"],
        ["review", "4 \u00b7 Review"]
      ].map(([key, lbl]) =>
        el("button", {
          type: "button",
          class: "mock-pill",
          "aria-pressed": state.surface === key ? "true" : "false",
          onClick: () => setSurface(key, key === "intro" ? { resetIntro: true } : undefined)
        }, lbl)
      )
    );
    mockToolbar.appendChild(surfGroup);

    if (state.surface === "dashboard") {
      mockToolbar.appendChild(el("div", { class: "mock-toolbar-group", role: "group", "aria-label": "Home state" },
        el("span", { class: "mock-toolbar-label" }, "State"),
        [
          ["active", "Active"],
          ["caughtup", "All caught up"],
          ["empty", "Empty (0 decks)"],
          ["deck", "Deck page"]
        ].map(([key, lbl]) =>
          el("button", {
            type: "button",
            class: "mock-pill",
            "aria-pressed": state.homeMode === key ? "true" : "false",
            onClick: () => { state.homeMode = key; syncUrl(); renderAll(); }
          }, lbl)
        )
      ));
    } else if (state.surface === "intro") {
      mockToolbar.appendChild(el("div", { class: "mock-toolbar-group", role: "group", "aria-label": "Intro scenario" },
        el("span", { class: "mock-toolbar-label" }, "Scenario"),
        [
          ["standard", "Standard batch", "intro"],
          ["incremental", "Incremental: \u660e Writing-only", "intro"],
          ["quiz", "Quiz", "quiz"],
          ["graduated", "Graduated", "graduated"]
        ].map(([key, lbl, phase]) => {
          const active = key === "quiz" || key === "graduated"
            ? state.introPhase === phase
            : state.introPhase === "intro" && state.introMode === key;
          return el("button", {
            type: "button",
            class: "mock-pill",
            "aria-pressed": active ? "true" : "false",
            onClick: () => {
              state.introPhase = phase;
              if (phase === "intro") {
                state.introMode = key;
                state.introIdx = 0;
                state.introTabId = null;
              }
              syncUrl();
              renderAll();
            }
          }, lbl);
        })
      ));
    } else if (state.surface === "review") {
      mockToolbar.appendChild(el("div", { class: "mock-toolbar-group", role: "group", "aria-label": "Review scenario" },
        el("span", { class: "mock-toolbar-label" }, "Scenario"),
        [
          ["typed-correct", "Typed \u00b7 Pass"],
          ["typed-wrong", "Typed \u00b7 Wrong"],
          ["writing-misses", "Writing \u00b7 Pass (2 misses)"],
          ["flip", "Flip"]
        ].map(([key, lbl]) =>
          el("button", {
            type: "button",
            class: "mock-pill",
            "aria-pressed": state.reviewState === key ? "true" : "false",
            onClick: () => setSurface("review", { reviewState: key })
          }, lbl)
        )
      ));
    }

    mockToolbar.appendChild(el("div", { class: "mock-toolbar-group" },
      el("button", {
        type: "button",
        class: "mock-pill",
        "aria-pressed": state.theme === "dark" ? "true" : "false",
        onClick: toggleTheme
      }, icon(state.theme === "dark" ? "sun" : "moon", "icon-sm"), state.theme === "dark" ? "Light" : "Dark")
    ));
  }

  // =========================================================================
  // Headers (App Header for Home / Picker, Distraction-Free for Intro / Review)
  // =========================================================================
  function renderAppHeader() {
    const navItems = [
      ["dashboard", "Study"],
      ["picker", "Picker"],
      ["intro", "Intro"],
      ["review", "Review"]
    ];
    return el("header", { class: "srs-app-header" },
      el("div", { class: "srs-app-header-inner lk-header-inner" },
        el("div", { class: "lk-header-left" },
          el("a", {
            href: "#study",
            class: "srs-brand",
            onClick: (e) => { e.preventDefault(); setSurface("dashboard", { homeMode: "active" }); }
          },
            icon("momiji-mark", "srs-brand-icon"),
            el("span", { class: "lk-brand-text" }, "Momiji ", el("span", { class: "brand-kanji", lang: "ja" }, "\u7d05\u8449"))
          ),
          el("nav", { class: "mode-tabs lk-nav", "aria-label": "Primary navigation" },
            navItems.map(([key, lbl]) =>
              el("a", {
                href: "#" + key,
                class: "mode-tab",
                "aria-current": state.surface === key ? "page" : undefined,
                onClick: (e) => { e.preventDefault(); setSurface(key); }
              }, lbl)
            )
          )
        ),
        el("button", {
          type: "button",
          class: "btn-icon",
          "aria-label": "Toggle color theme",
          onClick: toggleTheme
        }, icon(state.theme === "dark" ? "sun" : "moon"))
      )
    );
  }

  function renderStudyTopbar(progressText, pct, settingsOpts) {
    const popId = "lk-study-settings-pop";
    const pop = el("div", { id: popId, class: "lk-popover-panel", popover: "auto" },
      el("div", { class: "lk-pop-head" },
        el("h2", { class: "lk-pop-title" }, "Study options"),
        el("button", {
          type: "button",
          class: "btn-icon",
          "aria-label": "Close options",
          onClick: () => pop.hidePopover()
        }, icon("close", "icon-sm"))
      ),
      settingsOpts.showPickerLink ? el("a", {
        href: "#picker",
        class: "lk-pop-link",
        onClick: (e) => {
          e.preventDefault();
          pop.hidePopover();
          setSurface("picker");
        }
      }, "Lesson picker", icon("arrow-right", "icon-sm")) : null,
      settingsOpts.showReviewOptions ? el("div", { class: "lk-pop-section" },
        el("label", { class: "lk-check-item" },
          el("input", {
            type: "checkbox",
            checked: state.showGradeTuning,
            onChange: (e) => {
              state.showGradeTuning = e.target.checked;
              syncUrl();
              renderAll(popId);
            }
          }),
          el("span", null, "Always show rating buttons")
        ),
        el("label", { class: "lk-check-item" },
          el("input", {
            type: "checkbox",
            checked: state.flipFourButtons,
            onChange: (e) => {
              state.flipFourButtons = e.target.checked;
              syncUrl();
              renderAll(popId);
            }
          }),
          el("span", null, "4-button self-grade on Flip")
        ),
        el("label", { class: "lk-check-item" },
          el("input", {
            type: "checkbox",
            checked: state.burySiblings,
            onChange: (e) => { state.burySiblings = e.target.checked; }
          }),
          el("span", null, "Bury siblings until rollover")
        )
      ) : null,
      el("button", {
        type: "button",
        class: "lk-pop-link",
        style: "border:0;background:transparent;inline-size:100%;text-align:start",
        onClick: () => { pop.hidePopover(); toggleTheme(); }
      }, state.theme === "dark" ? "Switch to Warm Washi Light" : "Switch to Charcoal Dark", icon(state.theme === "dark" ? "sun" : "moon", "icon-sm"))
    );

    const trigger = el("button", {
      type: "button",
      class: "btn-icon",
      "aria-label": "Study options"
    }, icon("settings"));
    attachAnchor(trigger, pop, "lk-study-settings");
    activeSettingsPopover = pop;

    return el("header", { class: "srs-topbar" },
      el("a", {
        href: "#study",
        class: "btn-icon",
        "aria-label": "Back to Study Home",
        onClick: (e) => { e.preventDefault(); setSurface("dashboard", { homeMode: "active" }); }
      }, icon("home")),
      el("div", { class: "lk-topbar-center" },
        el("span", { class: "srs-topbar-progress" }, progressText),
        el("div", { class: "lk-progress-track", "aria-hidden": "true" },
          el("div", { class: "lk-progress-fill", style: "inline-size: " + Math.max(0, Math.min(100, pct)) + "%" })
        )
      ),
      trigger,
      pop
    );
  }

  // =========================================================================
  // Deck Configure Popover (top-layer anchored, Writing at top, Un-enroll dialog)
  // =========================================================================
  function buildDeckConfigurePopover(deckItem, triggerBtn) {
    const enr = deckItem.enrollment;
    const cov = deckItem.coverage;
    const popId = "lk-cfg-" + enr.rootCollectionId;
    const anchorName = "lk-cfg-btn-" + enr.rootCollectionId;

    // Put Writing first per Senior Web Designer spec
    const orderedTypes = [
      "kanji_writing",
      "radical_naming",
      "kanji_meaning",
      "kanji_reading",
      "vocab_meaning",
      "vocab_reading"
    ];

    const pop = el("div", { id: popId, class: "lk-popover-panel", popover: "auto" },
      el("div", { class: "lk-pop-head" },
        el("h2", { class: "lk-pop-title" }, enr.accessible ? enr.title : "Revoked shared deck"),
        el("button", {
          type: "button",
          class: "btn-icon",
          "aria-label": "Close configure menu",
          onClick: () => pop.hidePopover()
        }, icon("close", "icon-sm"))
      ),
      el("div", { class: "lk-pop-section" },
        el("span", { class: "lk-pop-label" }, "Status"),
        el("div", { class: "btn-strip", role: "group", "aria-label": "Deck status" },
          el("button", {
            type: "button",
            class: "btn-strip-item",
            disabled: !enr.accessible,
            "aria-pressed": enr.status === "active" ? "true" : "false",
            onClick: () => { enr.status = "active"; cov.enrollmentStatus = "active"; renderAll(popId); }
          }, icon("play", "icon-sm"), "Active"),
          el("button", {
            type: "button",
            class: "btn-strip-item",
            disabled: !enr.accessible,
            "aria-pressed": enr.status === "paused" ? "true" : "false",
            onClick: () => { enr.status = "paused"; cov.enrollmentStatus = "paused"; renderAll(popId); }
          }, icon("pause", "icon-sm"), "Paused")
        )
      ),
      el("div", { class: "lk-pop-section" },
        el("div", { class: "lk-pop-row" },
          el("span", null, "Priority"),
          el("div", { class: "lk-stepper" },
            el("button", {
              type: "button", class: "btn btn-secondary btn-sm", "aria-label": "Decrease priority",
              disabled: !enr.accessible,
              onClick: () => { enr.priority = Math.max(0, enr.priority - 5); renderAll(popId); }
            }, icon("minus", "icon-sm")),
            el("span", { class: "lk-stepper-val" }, String(enr.priority)),
            el("button", {
              type: "button", class: "btn btn-secondary btn-sm", "aria-label": "Increase priority",
              disabled: !enr.accessible,
              onClick: () => { enr.priority += 5; renderAll(popId); }
            }, icon("plus", "icon-sm"))
          )
        ),
        el("div", { class: "lk-pop-row" },
          el("span", null, "Daily new cap"),
          el("div", { class: "lk-stepper" },
            el("button", {
              type: "button", class: "btn btn-secondary btn-sm", "aria-label": "Decrease daily cap",
              disabled: !enr.accessible,
              onClick: () => {
                const cur = enr.dailyNewFacetsLimit === null ? 20 : enr.dailyNewFacetsLimit;
                enr.dailyNewFacetsLimit = Math.max(0, cur - 5);
                cov.dailyNewFacetsLimit = enr.dailyNewFacetsLimit;
                renderAll(popId);
              }
            }, icon("minus", "icon-sm")),
            el("span", { class: "lk-stepper-val" }, enr.dailyNewFacetsLimit === null ? "\u221e" : String(enr.dailyNewFacetsLimit)),
            el("button", {
              type: "button", class: "btn btn-secondary btn-sm", "aria-label": "Increase daily cap",
              disabled: !enr.accessible,
              onClick: () => {
                const cur = enr.dailyNewFacetsLimit === null ? 0 : enr.dailyNewFacetsLimit;
                enr.dailyNewFacetsLimit = cur + 5;
                cov.dailyNewFacetsLimit = enr.dailyNewFacetsLimit;
                renderAll(popId);
              }
            }, icon("plus", "icon-sm"))
          )
        )
      ),
      enr.accessible ? el("div", { class: "lk-pop-section" },
        el("span", { class: "lk-pop-label" }, "Card types"),
        el("div", { class: "lk-facet-list" },
          orderedTypes.map((ct) => {
            const meta = M.CARD_TYPE_META[ct];
            const checked = enr.effectiveCardTypes.includes(ct);
            return el("label", { class: "lk-check-item" },
              el("input", {
                type: "checkbox",
                checked,
                onChange: (e) => {
                  const set = new Set(enr.effectiveCardTypes);
                  if (e.target.checked) set.add(ct);
                  else if (set.size > 1) set.delete(ct);
                  enr.overrideCardTypes = true;
                  enr.effectiveCardTypes = Array.from(set);
                  enr.enabledCardTypes = Array.from(set);
                  renderAll(popId);
                }
              }),
              el("span", null, meta.label)
            );
          })
        )
      ) : null,
      el("button", {
        type: "button",
        class: "btn btn-danger btn-sm",
        onClick: () => {
          pop.hidePopover();
          unenrollDialog.open(deckItem);
        }
      }, icon("trash", "icon-sm"), "Un-enroll deck")
    );

    attachAnchor(triggerBtn, pop, anchorName);
    return pop;
  }

  function buildCoverageBar(cov) {
    const total = Math.max(1, cov.totalEntries);
    const knownPct = Math.round(((cov.knownEntries + cov.learnedEntries) / total) * 100);
    const learningPct = Math.round((cov.inProgressEntries / total) * 100);
    const suspPct = Math.round((cov.suspendedEntries / total) * 100);
    return el("div", {
      class: "srs-cov-bar",
      role: "img",
      "aria-label": (cov.knownEntries + cov.learnedEntries) + " known or learned, " + cov.inProgressEntries + " in progress, " + cov.newEntries + " new"
    },
      knownPct > 0 ? el("span", { class: "srs-cov-seg", dataset: { kind: "known" }, style: "inline-size:" + knownPct + "%" }) : null,
      learningPct > 0 ? el("span", { class: "srs-cov-seg", dataset: { kind: "learning" }, style: "inline-size:" + learningPct + "%" }) : null,
      suspPct > 0 ? el("span", { class: "srs-cov-seg", dataset: { kind: "suspended" }, style: "inline-size:" + suspPct + "%" }) : null
    );
  }

  // =========================================================================
  // Surface 1 — Home Editorial Folio & Deck Page
  // =========================================================================
  function renderDashboard() {
    const main = el("main", { class: "srs-main" });

    if (state.homeMode === "empty") {
      main.appendChild(
        el("section", { class: "lk-empty-grid", "aria-labelledby": "lk-empty-title" },
          el("div", { class: "lk-empty-copy" },
            el("h1", { id: "lk-empty-title", class: "srs-page-title" }, "Begin your study shelf"),
            el("p", { class: "srs-muted" }, "Enroll a kanji, radical, or vocabulary deck to build a calm daily review queue scheduled with FSRS-6."),
            el("div", { class: "lk-hero-actions" },
              el("button", {
                type: "button",
                class: "btn btn-primary",
                onClick: () => { state.homeMode = "active"; syncUrl(); renderAll(); }
              }, icon("book-open", "icon-sm"), "Browse decks")
            )
          ),
          el("div", { class: "lk-empty-art", "aria-hidden": "true" },
            el("img", {
              src: "../../guide/illustrations/tatsutagawa-example.png",
              alt: "",
              width: "420",
              height: "320"
            })
          )
        )
      );
      return el("div", null, renderAppHeader(), main);
    }

    if (state.homeMode === "deck") {
      const deckItem = state.decks.find((d) => d.enrollment.rootCollectionId === state.activeDeckId) || state.decks[0];
      const cov = deckItem.coverage;
      const enr = deckItem.enrollment;
      const cfgBtn = el("button", { type: "button", class: "btn btn-ghost btn-sm" }, icon("sliders", "icon-sm"), "Configure");
      const cfgPop = buildDeckConfigurePopover(deckItem, cfgBtn);
      main.appendChild(
        el("section", { class: "lk-deck-hero" },
          el("button", {
            type: "button",
            class: "lk-back-link",
            onClick: () => { state.homeMode = "active"; syncUrl(); renderAll(); }
          }, icon("arrow-left", "icon-sm"), "Back to Study"),
          el("h1", { class: "srs-page-title" }, enr.accessible ? enr.title : "Revoked shared deck"),
          buildCoverageBar(cov),
          el("div", { class: "lk-deck-stat-row" },
            el("div", { class: "lk-deck-stat" }, el("span", { class: "lk-deck-stat-num" }, String(cov.dueReviewFacets)), el("span", { class: "lk-deck-stat-lbl" }, "Due reviews")),
            el("div", { class: "lk-deck-stat" }, el("span", { class: "lk-deck-stat-num" }, String(cov.newFacets)), el("span", { class: "lk-deck-stat-lbl" }, "New facets")),
            el("div", { class: "lk-deck-stat" }, el("span", { class: "lk-deck-stat-num" }, String(cov.learnedEntries + cov.knownEntries)), el("span", { class: "lk-deck-stat-lbl" }, "Learned & known")),
            el("div", { class: "lk-deck-stat" }, el("span", { class: "lk-deck-stat-num" }, String(cov.totalEntries)), el("span", { class: "lk-deck-stat-lbl" }, "Total entries"))
          ),
          el("div", { class: "lk-hero-actions" },
            el("button", { type: "button", class: "btn btn-primary", onClick: () => setSurface("review") }, "Review this deck"),
            el("button", { type: "button", class: "btn btn-secondary", onClick: () => setSurface("intro", { resetIntro: true }) }, "Learn this deck"),
            el("button", { type: "button", class: "btn btn-ghost", onClick: () => setSurface("picker") }, "Lesson picker"),
            el("button", { type: "button", class: "btn btn-ghost", onClick: () => showToast("Practice mode launches ad-hoc study without affecting FSRS intervals") }, "Practice deck"),
            cfgBtn,
            cfgPop
          )
        )
      );
      return el("div", null, renderAppHeader(), main);
    }

    const sum = M.GLOBAL_SUMMARY;
    const isCaughtUp = state.homeMode === "caughtup";

    const heroBlock = isCaughtUp
      ? el("section", { class: "lk-calm-state", "aria-labelledby": "lk-study-title" },
          icon("momiji-fallen-leaves", "lk-fallen-leaves"),
          el("h1", { id: "lk-study-title", class: "srs-page-title" }, "All caught up"),
          el("p", { class: "srs-muted" },
            "Next review at ",
            el("strong", { class: "srs-mono" }, sum.nextReviewDueAt),
            "."
          ),
          el("div", { class: "lk-hero-actions" },
            el("button", {
              type: "button",
              class: "btn btn-secondary",
              onClick: () => setSurface("intro", { resetIntro: true })
            }, "Learn ", String(sum.availableLessonsCount), " ready"),
            el("button", {
              type: "button",
              class: "btn btn-ghost",
              onClick: () => setSurface("picker")
            }, "Lesson picker")
          )
        )
      : el("section", { class: "lk-hero-block", "aria-labelledby": "lk-study-title" },
          el("h1", { id: "lk-study-title", class: "srs-page-title" }, "Study"),
          el("div", { class: "lk-hero-actions" },
            el("button", {
              type: "button",
              class: "btn btn-primary",
              onClick: () => setSurface("review")
            }, "Review ", String(sum.dueReviewsCount), " due", el("span", { class: "lk-kbd-desktop", "aria-hidden": "true" }, "R")),
            el("button", {
              type: "button",
              class: "btn btn-secondary",
              onClick: () => setSurface("intro", { resetIntro: true })
            }, "Learn ", String(sum.availableLessonsCount), " ready", el("span", { class: "lk-kbd-desktop", "aria-hidden": "true" }, "L")),
            el("button", {
              type: "button",
              class: "btn btn-ghost",
              onClick: () => setSurface("picker")
            }, "Lesson picker")
          )
        );

    const resumeStrip = !isCaughtUp && sum.activeLessonSessionCount > 0
      ? el("div", { class: "lk-resume-strip" },
          el("div", { class: "lk-resume-copy" },
            el("p", { class: "lk-resume-title" }, "Resume active lesson"),
            el("p", { class: "lk-resume-meta" }, sum.activeLessonPreview.sourceCollectionTitle + " \u00b7 " + sum.activeLessonPreview.entryCount + " entries")
          ),
          el("button", {
            type: "button",
            class: "btn btn-secondary btn-sm",
            onClick: () => setSurface("intro")
          }, icon("play", "icon-sm"), "Resume")
        )
      : null;

    const deckList = el("ul", { class: "lk-deck-list" },
      state.decks.map((deckItem) => {
        const enr = deckItem.enrollment;
        const cov = deckItem.coverage;
        const isRevoked = !enr.accessible;
        const cfgBtn = el("button", {
          type: "button",
          class: "btn btn-ghost btn-sm",
          "aria-label": "Configure " + (isRevoked ? "Revoked shared deck" : enr.title)
        }, icon("sliders", "icon-sm"), "Configure");
        const cfgPop = buildDeckConfigurePopover(deckItem, cfgBtn);

        return el("li", { class: "lk-deck-row" },
          el("div", { class: "lk-deck-row-top" },
            el("div", { class: "lk-deck-title-wrap" },
              el("h3", { class: "lk-deck-title" },
                el("button", {
                  type: "button",
                  class: isRevoked ? "lk-deck-title-btn lk-deck-title-revoked" : "lk-deck-title-btn",
                  onClick: () => {
                    state.activeDeckId = enr.rootCollectionId;
                    state.homeMode = "deck";
                    syncUrl();
                    renderAll();
                  }
                }, isRevoked ? "Revoked shared deck" : enr.title)
              ),
              enr.status === "paused" ? el("span", { class: "srs-chip" }, "Paused") : null
            ),
            cfgBtn,
            cfgPop
          ),
          buildCoverageBar(cov),
          el("div", { class: "lk-deck-meta-row" },
            el("span", { class: "lk-deck-counts" },
              (cov.knownEntries + cov.learnedEntries) + " known \u00b7 " + cov.inProgressEntries + " learning \u00b7 " + cov.newEntries + " new"
            ),
            el("span", { class: "lk-deck-due" },
              cov.dueReviewFacets > 0 ? cov.dueReviewFacets + " due" : "0 due"
            )
          )
        );
      })
    );

    const ledgerAside = el("aside", { class: "lk-ledger-aside", "aria-labelledby": "lk-ledger-title" },
      el("h2", { id: "lk-ledger-title", class: "srs-section-title" }, "Today\u2019s Ledger"),
      el("dl", { class: "lk-ledger-dl" },
        el("div", { class: "lk-ledger-item" }, el("dt", null, "Reviewed today"), el("dd", null, String(sum.reviewsTodayCount))),
        el("div", { class: "lk-ledger-item" }, el("dt", null, "Learned today"), el("dd", null, String(sum.lessonsTodayCount))),
        el("div", { class: "lk-ledger-item" }, el("dt", null, "Total learned"), el("dd", null, String(sum.totalLearnedCards))),
        el("div", { class: "lk-ledger-item" }, el("dt", null, "Next review"), el("dd", null, sum.nextReviewDueAt))
      )
    );

    main.appendChild(
      el("div", { class: "lk-folio-grid" },
        el("div", { class: "lk-folio-main" },
          heroBlock,
          resumeStrip,
          divider("subtle"),
          el("section", { class: "lk-deck-section", "aria-labelledby": "lk-decks-title" },
            el("h2", { id: "lk-decks-title", class: "srs-section-title" }, "Enrolled decks"),
            deckList
          )
        ),
        ledgerAside
      )
    );

    return el("div", null, renderAppHeader(), main);
  }

  // =========================================================================
  // Surface 2 — Optional WaniKani-Style Lesson Picker
  // =========================================================================
  function getPickerVisibleEntries() {
    const q = state.pickerSearch.trim().toLowerCase();
    const base = state.showLocked ? [...state.pickerPool, ...state.pickerLocked] : [...state.pickerPool];
    return base.filter((it) => {
      if (state.pickerFilter !== "all" && it.entryKind !== state.pickerFilter) return false;
      if (q) {
        const hay = (it.display + " " + it.primaryMeaning).toLowerCase();
        if (!hay.includes(q)) return false;
      }
      return true;
    });
  }

  function renderLessonPicker() {
    const main = el("main", { class: "srs-main lk-picker-shell" });
    const visible = getPickerVisibleEntries();

    const groups = [
      ["radical", "Radicals"],
      ["kanji", "Kanji"],
      ["vocab", "Vocabulary"]
    ];

    const searchInput = el("input", {
      type: "search",
      class: "srs-input lk-picker-search",
      placeholder: "Filter glyph or meaning\u2026",
      "aria-label": "Filter lesson items",
      value: state.pickerSearch,
      onInput: (e) => {
        state.pickerSearch = e.target.value;
        const pos = e.target.selectionStart;
        renderAll();
        const fresh = document.querySelector(".lk-picker-search");
        if (fresh) { fresh.focus(); if (pos !== null) fresh.setSelectionRange(pos, pos); }
      }
    });

    const filterStrip = el("div", { class: "btn-strip", role: "group", "aria-label": "Filter by type" },
      [
        ["all", "All"],
        ["radical", "Radicals"],
        ["kanji", "Kanji"],
        ["vocab", "Vocab"]
      ].map(([k, lbl]) =>
        el("button", {
          type: "button",
          class: "btn-strip-item",
          "aria-pressed": state.pickerFilter === k ? "true" : "false",
          onClick: () => { state.pickerFilter = k; renderAll(); }
        }, lbl)
      )
    );

    const budgetDirty = state.facetBudget !== state.savedBudget;
    const budgetControl = el("div", { class: "lk-picker-budget" },
      el("span", { class: "srs-muted" }, "Batch size"),
      el("div", { class: "lk-stepper" },
        el("button", {
          type: "button", class: "btn btn-secondary btn-sm", "aria-label": "Decrease batch size",
          onClick: () => { state.facetBudget = Math.max(4, state.facetBudget - 2); renderAll(); }
        }, icon("minus", "icon-sm")),
        el("span", { class: "lk-stepper-val" }, state.facetBudget + "f"),
        el("button", {
          type: "button", class: "btn btn-secondary btn-sm", "aria-label": "Increase batch size",
          onClick: () => { state.facetBudget = Math.min(30, state.facetBudget + 2); renderAll(); }
        }, icon("plus", "icon-sm"))
      ),
      budgetDirty ? el("button", {
        type: "button", class: "btn btn-ghost btn-sm",
        onClick: () => { state.savedBudget = state.facetBudget; showToast("Saved " + state.facetBudget + " facets as default batch size"); renderAll(); }
      }, "Save as default") : null
    );

    const headerBlock = el("section", { class: "lk-picker-header" },
      el("div", { class: "lk-picker-head-row" },
        el("h1", { class: "srs-page-title" }, "Lesson picker"),
        budgetControl
      ),
      el("div", { class: "lk-picker-controls" },
        searchInput,
        filterStrip,
        el("label", { class: "lk-check-item" },
          el("input", {
            type: "checkbox",
            checked: state.showLocked,
            onChange: (e) => { state.showLocked = e.target.checked; renderAll(); }
          }),
          el("span", null, "Show locked (" + state.pickerLocked.length + ")")
        )
      )
    );

    const groupEls = [];
    for (const [kind, label] of groups) {
      const items = visible.filter((it) => it.entryKind === kind);
      if (items.length === 0) continue;
      const unlocked = items.filter((it) => !it.locked);
      const allSel = unlocked.length > 0 && unlocked.every((it) => state.selectedIds.has(it.entryId));

      groupEls.push(
        el("section", { class: "lk-picker-group", dataset: { entity: kind } },
          el("div", { class: "lk-picker-group-head" },
            el("h2", { class: "lk-picker-group-title" },
              icon("entity-" + kind + "-seal-sm", "entity-seal-sm"),
              label
            ),
            unlocked.length > 0 ? el("button", {
              type: "button",
              class: "btn btn-ghost btn-sm",
              onClick: () => {
                if (allSel) unlocked.forEach((it) => state.selectedIds.delete(it.entryId));
                else unlocked.forEach((it) => state.selectedIds.add(it.entryId));
                renderAll();
              }
            }, allSel ? "Clear group" : "Select all") : null
          ),
          el("div", { class: "lk-tile-grid" },
            items.map((it) => {
              const selected = state.selectedIds.has(it.entryId);
              const fCount = it.facets.length;
              return el("button", {
                type: "button",
                class: "lk-tile",
                dataset: { entity: it.entryKind, locked: it.locked ? "true" : "false" },
                "aria-pressed": selected ? "true" : "false",
                "aria-label": it.display + " — " + it.primaryMeaning + (it.locked ? " (locked)" : ""),
                onClick: () => {
                  if (it.locked && !selected) {
                    openLockedDialog(it);
                    return;
                  }
                  if (state.selectedIds.has(it.entryId)) state.selectedIds.delete(it.entryId);
                  else state.selectedIds.add(it.entryId);
                  renderAll();
                }
              },
                selected ? el("span", { class: "lk-tile-check", "aria-hidden": "true" }, icon("check", "icon-sm")) : null,
                it.locked ? el("span", { class: "lk-tile-lock", "aria-hidden": "true" }, icon("lock", "icon-sm")) : null,
                !it.locked && fCount > 1 ? el("span", { class: "lk-tile-badge", "aria-hidden": "true" }, fCount + "f") : null,
                el("span", { class: "lk-tile-glyph", lang: "ja" }, it.display),
                el("span", { class: "lk-tile-gloss" }, it.primaryMeaning)
              );
            })
          )
        )
      );
    }

    main.append(headerBlock, ...groupEls);
    if (groupEls.length === 0) {
      main.appendChild(el("p", { class: "srs-muted" }, "No items match your current filter."));
    }

    // Sticky bottom action bar
    const allKnownPool = [...state.pickerPool, ...state.pickerLocked];
    const selectedItems = allKnownPool.filter((it) => state.selectedIds.has(it.entryId));
    const selectedFacets = selectedItems.reduce((acc, it) => acc + it.facets.length, 0);

    const meterSegs = [];
    for (const it of selectedItems) {
      for (let i = 0; i < it.facets.length; i++) {
        meterSegs.push(el("span", { class: "lk-meter-seg", dataset: { entity: it.entryKind } }));
      }
    }
    while (meterSegs.length < state.facetBudget) {
      meterSegs.push(el("span", { class: "lk-meter-seg", dataset: { empty: "true" } }));
    }

    function applyTriage(action) {
      if (selectedItems.length === 0) return;
      const ids = new Set(selectedItems.map((it) => it.entryId));
      const removedPool = state.pickerPool.filter((it) => ids.has(it.entryId));
      const removedLocked = state.pickerLocked.filter((it) => ids.has(it.entryId));
      state.pickerPool = state.pickerPool.filter((it) => !ids.has(it.entryId));
      state.pickerLocked = state.pickerLocked.filter((it) => !ids.has(it.entryId));
      state.selectedIds.clear();
      state.lastTriage = { action, removedPool, removedLocked, removedIds: Array.from(ids) };
      const label = action === "mark_known" ? "Marked " + selectedItems.length + " known" : "Skipped " + selectedItems.length + " items";
      showToast(label, () => {
        if (!state.lastTriage) return;
        state.pickerPool = [...state.lastTriage.removedPool, ...state.pickerPool];
        state.pickerLocked = [...state.lastTriage.removedLocked, ...state.pickerLocked];
        for (const id of state.lastTriage.removedIds || []) state.selectedIds.add(id);
        state.lastTriage = null;
        renderAll();
      });
      renderAll();
    }

    const stickyBar = el("div", { class: "lk-picker-bar", role: "region", "aria-label": "Selected lesson batch actions" },
      el("div", { class: "lk-picker-bar-inner" },
        el("div", { class: "lk-picker-summary" },
          el("p", { class: "lk-picker-count srs-mono" },
            selectedItems.length + " selected \u00b7 " + selectedFacets + " / " + state.facetBudget + " facets"
          ),
          el("div", { class: "lk-facet-meter", "aria-hidden": "true" }, meterSegs)
        ),
        el("div", { class: "lk-picker-actions" },
          el("button", {
            type: "button",
            class: "btn btn-primary btn-sm",
            disabled: selectedItems.length === 0,
            onClick: () => setSurface("intro", { resetIntro: true })
          }, "Start lesson (" + selectedFacets + " facets)"),
          el("button", {
            type: "button",
            class: "btn btn-secondary btn-sm",
            disabled: selectedItems.length === 0,
            onClick: () => applyTriage("mark_known")
          }, "Already know"),
          el("button", {
            type: "button",
            class: "btn btn-ghost btn-sm",
            disabled: selectedItems.length === 0,
            onClick: () => applyTriage("suspend")
          }, "Skip"),
          selectedItems.length > 0 ? el("button", {
            type: "button",
            class: "btn btn-ghost btn-sm",
            onClick: () => { state.selectedIds.clear(); renderAll(); }
          }, "Clear") : null
        )
      )
    );

    return el("div", null, renderAppHeader(), main, stickyBar);
  }

  // =========================================================================
  // Shared EntryInfoTabs (reused identically across Surface 3 Intro & Surface 4 Review Back)
  // =========================================================================
  function getEntryTabsMeta(entry) {
    const pld = entry.payload || {};
    if (entry.entryKind === "kanji") {
      const tabs = [
        { id: "meaning", label: "Meaning" },
        { id: "reading", label: "Reading" }
      ];
      if (pld.strokePaths && pld.strokePaths.length > 0) {
        tabs.push({ id: "strokes", label: "Strokes" });
      }
      if (pld.attachedVocab && pld.attachedVocab.length > 0) {
        tabs.push({ id: "vocab", label: "Vocab", optional: true });
      }
      return tabs;
    }
    if (entry.entryKind === "vocab") {
      return [
        { id: "meaning", label: "Meaning" },
        { id: "reading", label: "Reading" }
      ];
    }
    return [{ id: "meaning", label: "Name & Meaning" }];
  }

  function buildRadicalFacts(payload) {
    const posChips = (payload.positions || []).map((pos) =>
      el("span", { class: "badge study-position-chip" },
        icon(M.getPositionIconName(pos), "lk-pos-icon"),
        M.getPositionLabel(pos)
      )
    );
    return el("div", { class: "lk-radical-facts" },
      posChips,
      payload.japaneseName ? el("span", { class: "lk-fact-pair" }, "Japanese name ", el("strong", { lang: "ja" }, payload.japaneseName)) : null,
      payload.originKanji ? el("span", { class: "lk-fact-pair" }, "Origin kanji ", el("strong", { lang: "ja" }, payload.originKanji.character)) : null
    );
  }

  function buildMeaningPanelContent(entry) {
    const pld = entry.payload;
    const primary = (pld.meanings || []).find((m) => m.isPrimary) || (pld.meanings || [])[0];
    const others = (pld.meanings || []).filter((m) => !m.isPrimary).map((m) => m.text);
    const wrap = el("div", { class: "srs-tabpanel-inner" });

    wrap.append(
      el("div", null,
        el("h3", { class: "lk-meaning-primary" }, primary ? primary.text : ""),
        others.length > 0 ? el("p", { class: "lk-meaning-secondary" }, "Also: " + others.join(", ")) : null
      )
    );

    if (entry.entryKind === "kanji" && pld.components && pld.components.length > 0) {
      wrap.append(
        el("div", { class: "lk-comp-row" },
          pld.components.map((c) =>
            el("span", { class: "lk-comp-chip", dataset: { entity: c.kind || "radical" } },
              el("span", { class: "lk-comp-char", lang: "ja" }, c.character),
              el("span", null, c.displayName),
              c.position ? icon(M.getPositionIconName(c.position), "lk-comp-pos") : null
            )
          )
        )
      );
    }

    if (entry.entryKind === "vocab" && pld.kanji && pld.kanji.length > 0) {
      wrap.append(
        el("div", { class: "lk-comp-row" },
          pld.kanji.map((k) =>
            el("span", { class: "lk-comp-chip", dataset: { entity: "kanji" } },
              el("span", { class: "lk-comp-char", lang: "ja" }, k.character),
              el("span", null, k.primaryMeaning)
            )
          )
        )
      );
    }

    if (pld.meaningMnemonic) {
      wrap.append(M.renderRichDoc(pld.meaningMnemonic));
    }
    return wrap;
  }

  function buildReadingPanelContent(entry, opts) {
    const pld = entry.payload;
    const hideRubyLead = Boolean(opts && opts.hideRubyLead);
    const wrap = el("div", { class: "srs-tabpanel-inner" });

    if (entry.entryKind === "kanji") {
      const groups = [
        ["on", "On\u2019yomi"],
        ["kun", "Kun\u2019yomi"],
        ["nanori", "Nanori"]
      ];
      const rows = el("div", { class: "lk-reading-groups" });
      for (const [type, label] of groups) {
        const list = (pld.readings || []).filter((r) => r.type === type);
        if (list.length === 0) continue;
        rows.appendChild(
          el("div", { class: "lk-reading-row" },
            el("span", { class: "lk-reading-label" }, label),
            el("div", { class: "lk-reading-values", lang: "ja" },
              list.map((r) =>
                el("span", { class: "lk-reading-pill", dataset: { primary: r.isPrimary ? "true" : "false" } },
                  r.reading + (r.okurigana || "")
                )
              )
            )
          )
        );
      }
      wrap.appendChild(rows);
    } else if (entry.entryKind === "vocab") {
      if (!hideRubyLead) {
        wrap.appendChild(
          el("div", { class: "lk-ruby-lead" }, M.renderFurigana(pld.furiganaSegments || [{ text: pld.displayForm, ruby: pld.primaryReading }]))
        );
      }
      if (pld.kanjiReadingHints && pld.kanjiReadingHints.length > 0) {
        wrap.appendChild(
          el("ul", { class: "lk-hint-list" },
            pld.kanjiReadingHints.map((h) =>
              el("li", { class: "lk-hint-row" },
                el("span", { class: "lk-hint-kanji", lang: "ja" }, h.kanjiCharacter),
                el("span", { class: "lk-hint-kana", lang: "ja" }, h.readingKana),
                el("span", { class: h.isIrregular ? "srs-chip srs-chip-warn" : "srs-chip srs-chip-success" },
                  h.isIrregular ? "Irregular" : (h.reusedFromKanji ? "Reused reading" : "New reading")
                )
              )
            )
          )
        );
      }
    }

    if (pld.readingMnemonic) {
      wrap.appendChild(M.renderRichDoc(pld.readingMnemonic));
    }
    return wrap;
  }

  function buildStrokesPanelContent(entry, mode) {
    const pld = entry.payload;
    const wrap = el("div", { class: "srs-tabpanel-inner" });

    if (pld.strokePaths && pld.strokePaths.length > 0) {
      if (mode === "intro") {
        wrap.appendChild(M.createGuidedTrace(pld.strokePaths, pld.character, 0, { compactSelector: true }));
      } else if (state.reviewPracticeStrokes) {
        wrap.appendChild(M.createGuidedTrace(pld.strokePaths, pld.character, 0, { compactSelector: true }));
        wrap.appendChild(
          el("div", { class: "lk-stroke-toggle-row" },
            el("button", {
              type: "button",
              class: "btn btn-ghost btn-sm",
              onClick: () => { state.reviewPracticeStrokes = false; renderAll(); }
            }, icon("arrow-left", "icon-sm"), "Stroke order")
          )
        );
      } else {
        wrap.appendChild(M.createStrokeOrderStrip(pld.strokePaths, pld.character));
        wrap.appendChild(
          el("div", { class: "lk-stroke-toggle-row" },
            el("button", {
              type: "button",
              class: "btn btn-secondary btn-sm",
              onClick: () => { state.reviewPracticeStrokes = true; renderAll(); }
            }, icon("pencil", "icon-sm"), "Practice strokes")
          )
        );
      }
    }
    return wrap;
  }

  function buildVocabPanelContent(entry) {
    const pld = entry.payload;
    const wrap = el("div", { class: "srs-tabpanel-inner" });

    if (pld.attachedVocab && pld.attachedVocab.length > 0) {
      wrap.appendChild(
        el("ul", { class: "lk-attached-list" },
          pld.attachedVocab.map((v) => {
            const firstHint = v.readings && v.readings[0];
            return el("li", { class: "lk-attached-row" },
              el("div", { class: "lk-deck-title-wrap" },
                el("span", { class: "lk-attached-word", lang: "ja" }, v.displayForm),
                el("span", { class: "lk-attached-reading", lang: "ja" }, v.primaryReading),
                el("span", { class: "srs-muted" }, v.primaryMeaning)
              ),
              firstHint ? el("span", { class: firstHint.isIrregular ? "srs-chip srs-chip-warn" : "srs-chip" },
                firstHint.isIrregular ? "Irregular" : firstHint.readingKana
              ) : null
            );
          })
        )
      );
    }
    return wrap;
  }

  function buildEntryInfoTabs(entry, opts) {
    const tabsMeta = getEntryTabsMeta(entry);
    const activeId = tabsMeta.some((t) => t.id === opts.activeTabId) ? opts.activeTabId : tabsMeta[0].id;
    const prefix = opts.prefix || "lk-tabs";
    const container = el("div", { class: "lk-entry-tabs" });

    if (tabsMeta.length === 1) {
      // Radical single-sheet flow (no redundant single-tab bar)
      container.appendChild(buildMeaningPanelContent(entry));
    } else {
      const tablist = el("div", { class: "srs-tablist", role: "tablist", "aria-label": "Entry details" });
      tabsMeta.forEach((t) => {
        const isSel = t.id === activeId;
        const isNew = opts.newTabIds && opts.newTabIds.has(t.id);
        const btn = el("button", {
          type: "button",
          role: "tab",
          id: prefix + "-tab-" + t.id,
          class: "srs-tab",
          "aria-selected": isSel ? "true" : "false",
          tabindex: isSel ? "0" : "-1",
          onClick: () => {
            if (typeof opts.onTabChange === "function") opts.onTabChange(t.id);
          }
        }, t.label, isNew ? el("span", { class: "lk-tab-badge" }, "New") : null);
        tablist.appendChild(btn);
      });
      container.appendChild(tablist);

      tabsMeta.forEach((t) => {
        const isSel = t.id === activeId;
        const content = t.id === "meaning"
          ? buildMeaningPanelContent(entry)
          : t.id === "reading"
            ? buildReadingPanelContent(entry, { hideRubyLead: opts.hideRubyLead })
            : t.id === "vocab"
              ? buildVocabPanelContent(entry)
              : buildStrokesPanelContent(entry, opts.mode || "intro");
        const panel = el("div", {
          role: "tabpanel",
          id: prefix + "-panel-" + t.id,
          "aria-labelledby": prefix + "-tab-" + t.id,
          hidden: isSel ? false : "until-found",
          tabindex: isSel ? "0" : undefined
        }, content);
        container.appendChild(panel);
      });

      M.wireTablist(tablist);
    }

    // Single quiet deck_note well rendered once beneath the active tab panel
    if (entry.payload.deckNote) {
      container.appendChild(
        el("div", { class: "lk-deck-note", style: "margin-block-start: var(--space-4)" },
          el("span", { class: "lk-deck-note-label" }, "Deck note"),
          M.renderRichDoc(entry.payload.deckNote)
        )
      );
    }

    return container;
  }

  // =========================================================================
  // Surface 3 — Lesson Intro (Variant A 44rem, zero rail, no interstitial)
  // =========================================================================
  function getActiveIntroEntries() {
    if (state.introMode === "incremental") {
      const mei = M.INTRO_ENTRIES.find((e) => e.entryId === "kan_mei");
      return mei ? [Object.assign({}, mei, { targetFacets: [{ cardType: "kanji_writing", facetKey: "writing" }] })] : [M.INTRO_ENTRIES[0]];
    }
    return M.INTRO_ENTRIES;
  }

  function renderIntro() {
    const shell = el("div", { class: "srs-study-shell" });
    const stage = el("main", { class: "srs-study-stage" });

    if (state.introPhase === "graduated") {
      const grad = M.GRADUATION_PREVIEW;
      shell.append(
        renderStudyTopbar("Complete", 100, { showPickerLink: false, showReviewOptions: false }),
        el("main", { class: "srs-study-stage" },
          el("section", { class: "srs-card lk-grad-card" },
            icon("momiji-fallen-leaves", "lk-fallen-leaves"),
            el("h1", { class: "srs-page-title" }, "Lesson graduated"),
            el("p", { class: "srs-muted" }, grad.graduatedCount + " cards graduated \u00b7 First review " + grad.firstDueAt),
            el("ul", { class: "lk-grad-grid" },
              grad.cards.map((c) =>
                el("li", { class: "lk-grad-item", dataset: { entity: c.entryKind } },
                  el("span", { class: "lk-grad-glyph", lang: "ja" }, c.display),
                  el("span", { class: "srs-muted" }, M.CARD_TYPE_META[c.cardType].label)
                )
              )
            ),
            el("button", {
              type: "button",
              class: "btn btn-primary",
              onClick: () => setSurface("dashboard", { homeMode: "active" })
            }, "Back to Study")
          )
        )
      );
      return shell;
    }

    if (state.introPhase === "quiz") {
      const qz = M.QUIZ_PREVIEW;
      const cur = qz.currentCard;
      const pct = Math.round((qz.progress.clearedCards / qz.progress.totalCards) * 100);
      const inputEl = el("input", {
        type: "text",
        class: "srs-input",
        placeholder: cur.placeholder,
        value: state.quizInput,
        "aria-label": cur.promptCue + " answer",
        onInput: (e) => { state.quizInput = e.target.value; }
      });

      const quizCard = el("article", { class: "srs-card", dataset: { entity: cur.entryKind } },
        el("div", { class: "srs-cap" },
          el("div", { class: "srs-cap-top" },
            icon("entity-" + cur.entryKind + "-hanko", "entity-hanko-flat"),
            el("span", { class: "srs-prompt-cue" }, cur.promptCue)
          ),
          el("div", { class: "srs-hero", dataset: { kind: "single" }, lang: "ja" }, cur.display),
          el("div", { class: "srs-cap-meta" })
        ),
        state.quizOutcome
          ? el("div", { class: "lk-verdict-bar", dataset: { outcome: state.quizOutcome } },
              el("span", { class: "lk-verdict-label" },
                icon(state.quizOutcome === "correct" ? "check" : "x-circle", "icon-sm"),
                state.quizOutcome === "correct" ? "Correct" : "Expected: " + cur.expectedPrimary
              ),
              el("button", {
                type: "button",
                class: "btn btn-secondary btn-sm",
                onClick: () => { state.introPhase = "graduated"; state.quizOutcome = null; syncUrl(); renderAll(); }
              }, "Finish quiz", icon("arrow-right", "icon-sm"))
            )
          : null,
        el("form", {
          class: "lk-quiz-form",
          onSubmit: (e) => {
            e.preventDefault();
            const val = state.quizInput.trim();
            state.quizOutcome = val === "メイ" || val === "めい" || val === "mei" ? "correct" : "incorrect";
            renderAll();
          }
        },
          inputEl,
          el("div", { class: "lk-quiz-actions" },
            el("button", {
              type: "button",
              class: "btn btn-ghost btn-sm",
              onClick: () => { state.introPhase = "intro"; state.quizOutcome = null; syncUrl(); renderAll(); }
            }, icon("arrow-left", "icon-sm"), "Back to intro"),
            el("button", { type: "submit", class: "btn btn-primary btn-sm" }, "Check answer")
          )
        )
      );

      shell.append(
        renderStudyTopbar(qz.progress.clearedCards + " / " + qz.progress.totalCards, pct, { showPickerLink: false, showReviewOptions: false }),
        el("main", { class: "srs-study-stage" }, quizCard)
      );
      return shell;
    }

    // Standard or Incremental Intro
    const entries = getActiveIntroEntries();
    if (state.introIdx >= entries.length) state.introIdx = 0;
    const entry = entries[state.introIdx];
    const pld = entry.payload;
    const tabsMeta = getEntryTabsMeta(entry);

    // Facet-aware default tab (incremental writing-only opens straight on Strokes & Vocab!)
    const newTabIds = new Set();
    let defaultTabId = tabsMeta[0].id;
    if (state.introMode === "incremental") {
      defaultTabId = "strokes";
      newTabIds.add("strokes");
    }
    const activeTabId = tabsMeta.some((t) => t.id === state.introTabId) ? state.introTabId : defaultTabId;
    state.introTabId = activeTabId;

    const tabIdx = Math.max(0, tabsMeta.findIndex((t) => t.id === activeTabId));
    const isFirstStep = state.introIdx === 0 && tabIdx === 0;
    const isLastStep = state.introIdx === entries.length - 1 && tabIdx === tabsMeta.length - 1;
    const entityLabel = entry.entryKind === "radical" ? "Radical" : entry.entryKind === "kanji" ? "Kanji" : "Vocabulary";

    const capHero = entry.entryKind === "vocab" ? pld.displayForm : pld.character;

    const introCard = el("article", { class: "lk-intro-card", dataset: { entity: entry.entryKind } },
      el("div", { class: "srs-cap" },
        el("div", { class: "srs-cap-top" },
          icon("entity-" + entry.entryKind + "-hanko", "entity-hanko-flat"),
          el("span", { class: "srs-prompt-cue" }, entityLabel)
        ),
        el("div", { class: "srs-hero", dataset: { kind: entry.entryKind === "vocab" ? "vocab" : "single" }, lang: "ja" }, capHero),
        el("div", { class: "srs-cap-meta" })
      ),
      el("div", { class: "lk-intro-body" },
        entry.entryKind === "radical" ? buildRadicalFacts(pld) : null,
        buildEntryInfoTabs(entry, {
          prefix: "lk-intro",
          mode: "intro",
          activeTabId,
          newTabIds,
          onTabChange: (tid) => {
            state.introTabId = tid;
            updateIntroFooter();
          }
        })
      ),
      el("div", { class: "lk-intro-foot" },
        divider("subtle"),
        el("div", { id: "lk-intro-nav", class: "lk-intro-nav" })
      )
    );

    // Required step tabs (optional tabs like Vocab are 1-click reference, not forced in Next flow)
    const requiredTabs = state.introMode === "incremental"
      ? tabsMeta.filter((t) => t.id === "strokes")
      : tabsMeta.filter((t) => !t.optional);
    const stepList = requiredTabs.length > 0 ? requiredTabs : tabsMeta;

    function getStepNavState() {
      const curId = state.introTabId;
      const curReqIdx = stepList.findIndex((t) => t.id === curId);
      const isOptionalActive = curReqIdx === -1;
      const isFirst = state.introIdx === 0 && (curReqIdx === 0 || (isOptionalActive && tabsMeta[0].id === curId));
      const isLastTab = isOptionalActive || curReqIdx >= stepList.length - 1;
      const isLast = state.introIdx === entries.length - 1 && isLastTab;
      return { curReqIdx, isOptionalActive, isFirst, isLastTab, isLast };
    }

    function stepBack() {
      const navSt = getStepNavState();
      if (navSt.isOptionalActive) {
        state.introTabId = stepList[stepList.length - 1].id;
      } else if (navSt.curReqIdx > 0) {
        state.introTabId = stepList[navSt.curReqIdx - 1].id;
      } else if (state.introIdx > 0) {
        state.introIdx -= 1;
        const prevTabs = getEntryTabsMeta(entries[state.introIdx]).filter((t) => !t.optional);
        state.introTabId = (prevTabs.length > 0 ? prevTabs : getEntryTabsMeta(entries[state.introIdx])).slice(-1)[0].id;
      }
      renderAll();
    }

    function stepForward() {
      const navSt = getStepNavState();
      if (!navSt.isLastTab && navSt.curReqIdx < stepList.length - 1) {
        state.introTabId = stepList[navSt.curReqIdx + 1].id;
        renderAll();
      } else if (state.introIdx < entries.length - 1) {
        state.introIdx += 1;
        state.introTabId = null;
        renderAll();
      } else {
        // ZERO interstitial screen: launch Learn-Check quiz directly!
        state.introPhase = "quiz";
        state.quizInput = "";
        state.quizOutcome = null;
        syncUrl();
        renderAll();
      }
    }

    function updateIntroFooter() {
      const nav = introCard.querySelector("#lk-intro-nav");
      if (!nav) return;
      const navSt = getStepNavState();
      nav.textContent = "";
      if (!navSt.isFirst) {
        nav.appendChild(
          el("button", {
            type: "button",
            class: "btn btn-ghost",
            onClick: stepBack
          }, icon("arrow-left", "icon-sm"), "Back")
        );
      }
      nav.appendChild(
        el("button", {
          type: "button",
          class: "btn btn-primary lk-intro-nav-next",
          onClick: stepForward
        }, navSt.isLast ? "Start quiz" : "Next", icon("arrow-right", "icon-sm"))
      );
    }

    updateIntroFooter();
    stage.appendChild(el("div", { class: "lk-intro-wrap" }, introCard));

    const pct = Math.round(((state.introIdx + 1) / entries.length) * 100);
    shell.append(
      renderStudyTopbar((state.introIdx + 1) + " / " + entries.length, pct, { showPickerLink: true, showReviewOptions: false }),
      stage
    );
    return shell;
  }

  // =========================================================================
  // Surface 4 — SRS Review (Locked 3-Zone Stack: Cap → Verdict Bar → Desk)
  // =========================================================================
  function getEffectiveOutcome(sc) {
    if (state.overriddenOutcome) return state.overriddenOutcome;
    return sc.settledOutcome;
  }

  function getEffectiveRating(sc) {
    if (state.stagedRating) return state.stagedRating;
    if (state.overriddenOutcome === "correct") return "good";
    if (state.overriddenOutcome === "incorrect") return "again";
    return sc.autoRating || "good";
  }

  function isEasyCapped(sc) {
    return sc.id === "writing-misses" || sc.modality === "writing" && (sc.missCount || 0) > 0;
  }

  function buildTunePopover(sc, triggerBtn) {
    const popId = "lk-tune-pop";
    const curRating = getEffectiveRating(sc);
    const ratings = [
      ["again", "1", "Again"],
      ["hard", "2", "Hard"],
      ["good", "3", "Good"],
      ["easy", "4", "Easy"]
    ];

    const pop = el("div", { id: popId, class: "lk-popover-panel lk-tune-menu", popover: "auto", role: "menu", "aria-label": "Override grade" },
      ratings.map(([rKey, kNum, label]) => {
        const capped = rKey === "easy" && isEasyCapped(sc);
        const iv = sc.intervalPreviews[rKey].label;
        const checked = curRating === rKey && !capped;
        return el("button", {
          type: "button",
          role: "menuitemradio",
          class: "lk-tune-item",
          "aria-checked": checked ? "true" : "false",
          disabled: capped,
          onClick: () => {
            if (capped) return;
            // IMPORTANT: Do NOT clear Mistake Delay when picking a rating in Tune!
            state.stagedRating = rKey;
            pop.hidePopover();
            renderAll();
          }
        },
          el("span", { class: "lk-tune-key", "aria-hidden": "true" }, kNum),
          el("span", null, label),
          el("span", { class: "lk-tune-iv" }, capped ? "capped" : iv),
          checked ? icon("check", "icon-sm") : el("span", { style: "inline-size:1rem" })
        );
      })
    );

    attachAnchor(triggerBtn, pop, "lk-tune-btn");
    activeTunePopover = pop;
    return pop;
  }

  function buildInlineFsrsStrip(sc, cols) {
    const curRating = getEffectiveRating(sc);
    const items = cols === 2
      ? [
          ["again", "Missed it"],
          ["good", "Got it"]
        ]
      : [
          ["again", "Again"],
          ["hard", "Hard"],
          ["good", "Good"],
          ["easy", "Easy"]
        ];
    return el("div", { class: "lk-fsrs-strip", dataset: { cols: String(cols) }, role: "group", "aria-label": "Grade options" },
      items.map(([rKey, label]) => {
        const capped = rKey === "easy" && isEasyCapped(sc);
        const iv = sc.intervalPreviews[rKey].label;
        return el("button", {
          type: "button",
          class: "lk-fsrs-btn",
          disabled: capped,
          "aria-pressed": sc.modality !== "flip" && curRating === rKey && !capped ? "true" : "false",
          onClick: () => {
            if (capped) return;
            if (sc.modality === "flip") {
              showToast("Graded " + label + " \u00b7 " + iv);
              state.flipRevealed = false;
              renderAll();
            } else {
              // Do NOT bypass Mistake Delay
              state.stagedRating = rKey;
              renderAll();
            }
          }
        },
          el("span", null, label),
          el("span", { class: "lk-fsrs-iv" }, capped ? "capped" : iv)
        );
      })
    );
  }

  function renderReview() {
    const sc = M.REVIEW_SCENARIOS[state.reviewState] || M.REVIEW_SCENARIOS["typed-correct"];
    const introEntry = M.INTRO_ENTRIES.find((e) => e.entryId === sc.introEntryId) || M.INTRO_ENTRIES[0];
    const isFlip = sc.modality === "flip";
    const isUnrevealedFlip = isFlip && !state.flipRevealed;
    const outcome = getEffectiveOutcome(sc);
    const rating = getEffectiveRating(sc);
    const ratingIv = sc.intervalPreviews[rating] ? sc.intervalPreviews[rating].label : "4d";
    const autoRating = state.overriddenOutcome === "correct" ? "good" : state.overriddenOutcome === "incorrect" ? "again" : sc.autoRating;
    const tuned = Boolean(state.stagedRating && autoRating && state.stagedRating !== autoRating);
    const capName = { again: "Again", hard: "Hard", good: "Good", easy: "Easy" };

    // Zone 1: Stationary Hero Cap (Option A: hanko left, cue right; ZERO <rt> when unrevealed Flip!)
    const heroContent = sc.heroRuby && !isUnrevealedFlip
      ? M.renderFurigana(sc.heroRuby)
      : sc.heroDisplay;

    const cap = el("div", { class: "srs-cap" },
      el("div", { class: "srs-cap-top" },
        icon("entity-" + sc.entryKind + "-hanko", "entity-hanko-flat"),
        el("span", { class: "srs-prompt-cue" }, sc.promptCue)
      ),
      el("div", { class: "srs-hero", dataset: { kind: sc.heroKind }, lang: "ja" }, heroContent),
      el("div", { class: "srs-cap-meta" })
    );

    const card = el("article", { class: "srs-card", dataset: { entity: sc.entryKind } }, cap);

    if (isUnrevealedFlip) {
      card.appendChild(
        el("div", { class: "lk-flip-front-bar" },
          el("button", {
            type: "button",
            class: "btn btn-primary",
            onClick: () => { state.flipRevealed = true; renderAll(); }
          }, "Reveal Answer")
        )
      );
    } else if (isFlip) {
      // Flip Back: equal neutral carved detent buttons (2 default, 4 when flipFourButtons ON)
      card.appendChild(buildInlineFsrsStrip(sc, state.flipFourButtons ? 4 : 2));
    } else {
      // Zone 2: Flush Tonal Verdict Bar (zero 1px inner borders)
      const isPass = outcome === "correct";
      const verdictText = isPass
        ? (tuned ? "Correct \u2192 " + capName[rating] : "Correct")
        : (tuned ? "Incorrect \u2192 " + capName[rating] : "Incorrect");

      const delayPill = el("span", {
        id: "lk-delay-pill",
        class: "srs-delay-pill",
        hidden: state.delayRemainingMs <= 0
      }, "Reviewing\u2026 " + (state.delayRemainingMs / 1000).toFixed(1) + "s");

      const nextBtn = el("button", {
        id: "lk-next-card-btn",
        type: "button",
        class: "lk-split-main",
        disabled: state.delayRemainingMs > 0,
        onClick: () => {
          showToast("Submitted " + capName[rating] + " \u00b7 " + ratingIv);
        }
      }, "Next card", el("span", { class: "lk-kbd-desktop", "aria-hidden": "true" }, "\u21b5"));

      const tuneBtn = el("button", {
        type: "button",
        class: "lk-split-tune",
        "aria-label": "Tune grade"
      }, "Tune", icon("chevron-down", "icon-sm"));
      const tunePop = buildTunePopover(sc, tuneBtn);

      card.appendChild(
        el("div", { class: "lk-verdict-bar", dataset: { outcome: isPass ? "correct" : "incorrect" } },
          el("div", { class: "lk-verdict-left" },
            el("span", { class: "lk-verdict-label" },
              icon(isPass ? "check" : "x-circle", "icon-sm"),
              verdictText,
              el("span", { class: "lk-verdict-interval" }, "\u00b7 " + ratingIv)
            ),
            sc.summaryBadge ? el("span", { class: "srs-cap-chip" }, sc.summaryBadge) : null,
            !isPass ? delayPill : null,
            isPass ? el("button", {
              type: "button",
              class: "lk-verdict-inline-btn",
              onClick: () => {
                state.overriddenOutcome = "incorrect";
                state.stagedRating = "again";
                renderAll();
              }
            }, icon("undo", "icon-sm"), "Mark incorrect") : null
          ),
          el("div", { class: "lk-split-btn" }, nextBtn, tuneBtn),
          tunePop
        )
      );

      // Opt-in persistent rating strip (only when showGradeTuning = true)
      card.appendChild(
        el("div", { class: "lk-tray-collapse", dataset: { open: state.showGradeTuning ? "true" : "false" } },
          el("div", { class: "lk-tray-inner" },
            state.showGradeTuning ? buildInlineFsrsStrip(sc, 4) : null
          )
        )
      );
    }

    // Zone 3: Desk (pinned recovery on Wrong above inset divider + shared EntryInfoTabs)
    if (!isUnrevealedFlip) {
      const desk = el("div", { class: "srs-desk" });

      if (!isFlip && outcome === "incorrect") {
        desk.append(
          el("div", { class: "lk-recovery-block" },
            sc.diff ? el("ul", { class: "srs-diff-list", "aria-label": "Answer comparison" },
              sc.diff.map((d) => el("li", { class: "srs-diff-chip", dataset: { diff: d.status } }, d.text))
            ) : null,
            el("div", { class: "lk-recovery-row" },
              el("button", {
                type: "button",
                class: "btn btn-ghost btn-sm",
                onClick: () => {
                  clearDelayTimer();
                  state.delayRemainingMs = 0;
                  state.overriddenOutcome = "correct";
                  state.stagedRating = "good";
                  renderAll();
                }
              }, icon("undo", "icon-sm"), "Mark correct / Undo"),
              sc.synonymCandidate ? el("button", {
                type: "button",
                class: "token-suggest-btn",
                disabled: state.synonymAdded,
                onClick: () => {
                  state.synonymAdded = true;
                  showToast("Added \u201c" + sc.synonymCandidate + "\u201d as personal synonym");
                  renderAll();
                }
              }, icon(state.synonymAdded ? "check" : "plus", "icon-sm"), state.synonymAdded ? "Added personal synonym" : "Add personal synonym") : null
            )
          ),
          divider("inset")
        );
      }

      // Auto-open the tested facet inside shared EntryInfoTabs based on cardType / facetKey
      let autoTab = "meaning";
      if (sc.cardType === "kanji_writing" || sc.facetKey === "writing") autoTab = "strokes";
      else if (
        sc.cardType === "kanji_reading" ||
        sc.cardType === "vocab_reading" ||
        String(sc.facetKey || "").startsWith("reading:")
      ) autoTab = "reading";
      const activeTabId = state.reviewTabId || autoTab;
      state.reviewTabId = activeTabId;

      desk.appendChild(
        buildEntryInfoTabs(introEntry, {
          prefix: "lk-review",
          mode: "review",
          activeTabId,
          hideRubyLead: Boolean(sc.heroRuby),
          onTabChange: (tid) => { state.reviewTabId = tid; }
        })
      );

      card.appendChild(desk);
    }

    const shell = el("div", { class: "srs-study-shell" });
    shell.append(
      renderStudyTopbar("14 / 38", 37, { showPickerLink: false, showReviewOptions: true }),
      el("main", { class: "srs-study-stage" }, card)
    );
    return shell;
  }

  // Global keyboard shortcuts (1-4 active ONLY while Tune popover is open OR persistent strip/4-btn flip is ON)
  document.addEventListener("keydown", (ev) => {
    const tag = (ev.target && ev.target.tagName) ? ev.target.tagName.toLowerCase() : "";
    if (tag === "input" || tag === "textarea") return;

    if (state.surface === "dashboard" && state.homeMode === "active") {
      if (ev.key === "r" || ev.key === "R") setSurface("review");
      if (ev.key === "l" || ev.key === "L") setSurface("intro", { resetIntro: true });
      return;
    }

    if (state.surface === "review") {
      const sc = M.REVIEW_SCENARIOS[state.reviewState] || M.REVIEW_SCENARIOS["typed-correct"];
      if (sc.modality === "flip" && !state.flipRevealed && (ev.key === " " || ev.key === "Enter")) {
        ev.preventDefault();
        state.flipRevealed = true;
        renderAll();
        return;
      }
      if (sc.modality !== "flip" && ev.key === "Enter" && tag !== "button" && state.delayRemainingMs <= 0) {
        const nextBtn = document.getElementById("lk-next-card-btn");
        if (nextBtn && !nextBtn.disabled) {
          ev.preventDefault();
          nextBtn.click();
          return;
        }
      }
      if (ev.key === "t" || ev.key === "T") {
        if (activeTunePopover && typeof activeTunePopover.togglePopover === "function") {
          ev.preventDefault();
          activeTunePopover.togglePopover();
        }
        return;
      }
      const tuneOpen = activeTunePopover && activeTunePopover.matches(":popover-open");
      const digitsAllowed = tuneOpen || state.showGradeTuning || (sc.modality === "flip" && state.flipFourButtons && state.flipRevealed);
      if (digitsAllowed && ["1", "2", "3", "4"].includes(ev.key)) {
        const map = { "1": "again", "2": "hard", "3": "good", "4": "easy" };
        const chosen = map[ev.key];
        if (chosen === "easy" && isEasyCapped(sc)) return;
        ev.preventDefault();
        state.stagedRating = chosen;
        if (tuneOpen) activeTunePopover.hidePopover();
        renderAll();
      }
    }
  });

  function renderAll(reopenPopId) {
    document.body.dataset.surface = state.surface;
    renderMockToolbar();
    root.textContent = "";
    if (state.surface === "dashboard") root.appendChild(renderDashboard());
    else if (state.surface === "picker") root.appendChild(renderLessonPicker());
    else if (state.surface === "intro") root.appendChild(renderIntro());
    else root.appendChild(renderReview());

    if (reopenPopId) {
      const freshPop = document.getElementById(reopenPopId);
      if (freshPop && typeof freshPop.showPopover === "function") {
        freshPop.showPopover();
      }
    }
  }

  M.listenThemeMessages((data) => {
    if (data && data.type === "momiji-mock-theme") {
      state.theme = data.theme;
      renderMockToolbar();
    }
  });

  if (state.surface === "review" && state.reviewState === "typed-wrong") {
    startDelayIfNeeded(M.REVIEW_SCENARIOS["typed-wrong"]);
  }
  renderAll();
})();
