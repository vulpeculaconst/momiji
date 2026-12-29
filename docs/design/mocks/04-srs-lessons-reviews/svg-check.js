(function () {
  "use strict";
  const M = window.MOMIJI_SRS_MOCK;
  const root = document.getElementById("svgc-root");

  const specs = [
    { name: "momiji-mark (existing)", icon: "momiji-mark" },
    { name: "play (new, rounded)", icon: "play" },
    { name: "pause (new, rx=1.75)", icon: "pause" },
    { name: "skip-forward (new)", icon: "skip-forward" },
    { name: "lock (existing)", icon: "lock" },
    { name: "unlock (new, parity)", icon: "unlock" },
    { name: "pencil (replaces pen-line)", icon: "pencil" },
    { name: "entity-radical-hanko", icon: "entity-radical-hanko", entity: "radical" },
    { name: "entity-kanji-hanko", icon: "entity-kanji-hanko", entity: "kanji" },
    { name: "entity-vocab-hanko", icon: "entity-vocab-hanko", entity: "vocab" },
    { name: "entity-radical-seal-sm", icon: "entity-radical-seal-sm", entity: "radical" },
    { name: "entity-kanji-seal-sm", icon: "entity-kanji-seal-sm", entity: "kanji" },
    { name: "entity-vocab-seal-sm", icon: "entity-vocab-seal-sm", entity: "vocab" },
    { name: "rikusho-phonetic", icon: "rikusho-phonetic" },
    { name: "position-hen", icon: "position-hen" }
  ];

  for (const scheme of ["light", "dark"]) {
    const panel = M.el("section", { class: "svgc-panel", dataset: { scheme }, "aria-label": scheme + " mode SVGs" });
    panel.appendChild(M.el("h2", { class: "srs-section-title" }, scheme === "light" ? "Warm Washi Light" : "Charcoal Dark"));

    const head = M.el("div", { class: "svgc-row" },
      M.el("span", { class: "svgc-head", style: "text-align:start" }, "Asset"),
      M.el("span", { class: "svgc-head" }, "16px"),
      M.el("span", { class: "svgc-head" }, "18px"),
      M.el("span", { class: "svgc-head" }, "48px")
    );
    panel.appendChild(head);

    for (const item of specs) {
      const row = M.el("div", { class: "svgc-row", dataset: item.entity ? { entity: item.entity } : undefined },
        M.el("span", { class: "svgc-name" }, item.name),
        M.el("div", { class: "svgc-cell" }, M.icon(item.icon, "svgc-box-16")),
        M.el("div", { class: "svgc-cell" }, M.icon(item.icon, "svgc-box-18")),
        M.el("div", { class: "svgc-cell" }, M.icon(item.icon, "svgc-box-48"))
      );
      panel.appendChild(row);
    }

    root.appendChild(panel);
  }

  const illusRoot = document.getElementById("svgc-illus");
  if (illusRoot) {
    for (const scheme of ["light", "dark"]) {
      const panel = M.el("section", { class: "svgc-panel", dataset: { scheme }, "aria-label": scheme + " illustration check" });
      panel.appendChild(M.el("h3", { class: "srs-sub-title" }, scheme === "light" ? "Warm Washi Light (#FAF7F0)" : "Charcoal Dark (#141413)"));
      panel.appendChild(M.el("div", { class: "svgc-illus-stage" },
        M.el("div", { class: "svgc-illus-mist" },
          M.el("img", { src: "../../guide/illustrations/tatsutagawa-example.png", alt: "Tatsutagawa maple branch and river vignette", class: "svgc-illus-img" })
        )
      ));
      panel.appendChild(M.el("div", { class: "svgc-illus-stage" },
        M.icon("momiji-fallen-leaves", "svgc-leaves")
      ));
      illusRoot.appendChild(panel);
    }
  }
})();
