(function () {
  "use strict";

  // Reflect the pointer only on devices that hover. Touch scrolling and reduced
  // motion/transparency never animate highlights. At most one surface is updated
  // per frame, with no background loop when the pointer is idle.
  const finePointer = window.matchMedia("(hover: hover) and (pointer: fine)");
  const reducedMotion = window.matchMedia("(prefers-reduced-motion: reduce)");
  const reducedTransparency = window.matchMedia("(prefers-reduced-transparency: reduce)");
  const surfaces = ".header, .sections, .calendar-panel, .add-form, .chart-panel, .stat-card, .analytics-day-dialog, .item";
  let active = null;
  let pending = null;
  let frame = null;

  function clearSurface(surface) {
    if (!surface) return;
    surface.style.removeProperty("--glass-light-x");
    surface.style.removeProperty("--glass-light-y");
  }

  function reset() {
    if (frame !== null) window.cancelAnimationFrame(frame);
    frame = null;
    pending = null;
    clearSurface(active);
    active = null;
  }

  function enabled() {
    return document.body.dataset.theme === "liquid" && finePointer.matches && !reducedMotion.matches && !reducedTransparency.matches;
  }

  function paint() {
    frame = null;
    const hit = pending;
    if (!enabled() || !hit || !hit.surface.isConnected) { reset(); return; }
    if (active !== hit.surface) clearSurface(active);
    active = hit.surface;
    const rect = active.getBoundingClientRect();
    if (!rect.width || !rect.height) { reset(); return; }
    const x = Math.max(0, Math.min(100, (hit.x - rect.left) / rect.width * 100));
    const y = Math.max(0, Math.min(100, (hit.y - rect.top) / rect.height * 100));
    active.style.setProperty("--glass-light-x", x.toFixed(1) + "%");
    active.style.setProperty("--glass-light-y", y.toFixed(1) + "%");
  }

  document.addEventListener("pointermove", function (event) {
    if (!enabled() || event.pointerType === "touch") { reset(); return; }
    const surface = event.target instanceof Element ? event.target.closest(surfaces) : null;
    if (!surface) { reset(); return; }
    pending = { surface: surface, x: event.clientX, y: event.clientY };
    if (frame === null) frame = window.requestAnimationFrame(paint);
  }, { passive: true });

  document.addEventListener("pointerleave", reset, { passive: true });
  window.addEventListener("blur", reset);
  window.addEventListener("scroll", reset, { passive: true, capture: true });
  [finePointer, reducedMotion, reducedTransparency].forEach(function (query) {
    query.addEventListener("change", reset);
  });
  new MutationObserver(function () { if (!enabled()) reset(); }).observe(document.body, { attributes: true, attributeFilter: ["data-theme"] });
})();
