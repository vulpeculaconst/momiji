(function () {
  "use strict";

  const p = new URLSearchParams(window.location.search);
  const state = {
    variant: p.get("variant") || "locked",
    surface: p.get("surface") || "dashboard",
    vp: p.get("vp") || "desktop",
    theme: p.get("theme") || (window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light")
  };

  const stage = document.getElementById("wb-stage");

  function setPressed(selector, attr, val) {
    document.querySelectorAll(selector).forEach((el) => {
      el.setAttribute("aria-pressed", el.getAttribute(attr) === val ? "true" : "false");
    });
  }

  function applyWorkbenchTheme() {
    const meta = document.querySelector('meta[name="color-scheme"]');
    if (meta) meta.setAttribute("content", state.theme);
    document.documentElement.dataset.theme = state.theme;
    document.querySelectorAll("iframe").forEach((fr) => {
      if (fr.contentWindow) {
        fr.contentWindow.postMessage({ type: "momiji-mock-theme", theme: state.theme }, "*");
      }
    });
  }

  function buildSrc(variant) {
    const q = new URLSearchParams({
      chrome: "0",
      surface: state.surface,
      theme: state.theme
    });
    const page = variant === "locked" ? "locked.html" : "variant-" + variant + ".html";
    return page + "?" + q.toString();
  }

  function makeFrame(variant, label, width, height, full) {
    const group = document.createElement("div");
    group.className = "wb-frame-group";
    if (full) group.dataset.full = "true";

    const bezel = document.createElement("div");
    bezel.className = "wb-bezel";
    bezel.dataset.device = full ? "desktop" : "phone";

    const iframe = document.createElement("iframe");
    iframe.className = "wb-screen";
    iframe.title = "Variant " + variant.toUpperCase() + " — " + label;
    iframe.src = buildSrc(variant);
    if (!full) {
      iframe.width = String(width);
      iframe.height = String(height);
    }

    bezel.appendChild(iframe);
    group.appendChild(bezel);

    if (!full) {
      const cap = document.createElement("p");
      cap.className = "wb-caption";
      const strong = document.createElement("strong");
      strong.textContent = label + " ";
      cap.append(strong, document.createTextNode(width + "×" + height));
      group.appendChild(cap);
    }
    return group;
  }

  function render() {
    setPressed("[data-variant]", "data-variant", state.variant);
    setPressed("[data-surface]", "data-surface", state.surface);
    setPressed("[data-vp]", "data-vp", state.vp);
    setPressed("[data-theme]", "data-theme", state.theme);
    stage.dataset.vp = state.vp;
    stage.textContent = "";

    const url = new URL(window.location.href);
    url.searchParams.set("variant", state.variant);
    url.searchParams.set("surface", state.surface);
    url.searchParams.set("vp", state.vp);
    url.searchParams.set("theme", state.theme);
    window.history.replaceState(null, "", url.toString());

    if (state.vp === "desktop") {
      const lbl = state.variant === "locked" ? "Locked Candidate" : "Variant " + state.variant.toUpperCase();
      stage.appendChild(makeFrame(state.variant, lbl, 1280, 860, true));
    } else if (state.vp === "mobile") {
      const lbl = state.variant === "locked" ? "Locked Candidate Mobile" : "Variant " + state.variant.toUpperCase() + " Mobile";
      stage.appendChild(makeFrame(state.variant, lbl, 390, 844, false));
    } else {
      stage.appendChild(makeFrame("locked", "Locked Candidate", 390, 800, false));
      stage.appendChild(makeFrame("a", "A · Editorial Folio", 390, 800, false));
      stage.appendChild(makeFrame("b", "B · Study Studio", 390, 800, false));
      stage.appendChild(makeFrame("c", "C · Scholar Ledger", 390, 800, false));
      stage.appendChild(makeFrame("d", "D · Illustrated Hybrid", 390, 800, false));
    }
    applyWorkbenchTheme();
  }

  document.querySelectorAll("[data-variant]").forEach((b) => {
    b.addEventListener("click", () => { state.variant = b.dataset.variant; render(); });
  });
  document.querySelectorAll("[data-surface]").forEach((b) => {
    b.addEventListener("click", () => { state.surface = b.dataset.surface; render(); });
  });
  document.querySelectorAll("[data-vp]").forEach((b) => {
    b.addEventListener("click", () => { state.vp = b.dataset.vp; render(); });
  });
  document.querySelectorAll("[data-theme]").forEach((b) => {
    b.addEventListener("click", () => {
      state.theme = b.dataset.theme;
      setPressed("[data-theme]", "data-theme", state.theme);
      applyWorkbenchTheme();
    });
  });

  render();
})();
