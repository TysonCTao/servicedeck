const SCROLLBAR_HIDE_DELAY_MS = 900;
const SCROLLING_CLASS = "is-scrolling";
const INSTALL_FLAG = "__servicedeckAutoHideScrollbarsInstalled";

function resolveScrollTarget(target) {
  if (target === document || target === window) {
    return document.scrollingElement || document.documentElement;
  }
  return target instanceof Element ? target : null;
}

// Scrollbars stay transparent until a scroll happens, then hide again after the
// scrolling stops. Scroll events do not bubble, so listen in the capture phase
// to cover every scroll container in both windows from one place.
export function installAutoHideScrollbars() {
  if (typeof window === "undefined" || window[INSTALL_FLAG]) return;
  window[INSTALL_FLAG] = true;

  const hideTimers = new WeakMap();

  function showScrollbar(event) {
    const target = resolveScrollTarget(event.target);
    if (!target) return;
    target.classList.add(SCROLLING_CLASS);
    const previousTimer = hideTimers.get(target);
    if (previousTimer) window.clearTimeout(previousTimer);
    hideTimers.set(target, window.setTimeout(() => {
      hideTimers.delete(target);
      target.classList.remove(SCROLLING_CLASS);
    }, SCROLLBAR_HIDE_DELAY_MS));
  }

  window.addEventListener("scroll", showScrollbar, { capture: true, passive: true });
}
