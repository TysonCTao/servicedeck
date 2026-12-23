export function getInitialWindowMode() {
  if (typeof window === "undefined") {
    return "main";
  }
  const mode = new URLSearchParams(window.location.search).get("window");
  if (mode === "compact") return "compact";
  if (mode === "main") return "main";
  return window.innerWidth <= 420 && window.innerHeight <= 360 ? "compact" : "main";
}
