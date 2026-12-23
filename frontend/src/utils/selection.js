export function hasActiveTextSelection() {
  if (typeof window === "undefined" || !window.getSelection) return false;
  return Boolean(window.getSelection()?.toString().trim());
}
