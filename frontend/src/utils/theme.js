import { t } from "../i18n";

export const DEFAULT_THEME_SETTINGS = Object.freeze({
  accentColor: "#526642",
  backgroundColor: "#F4F6F3",
  iconColor: "#3F5232",
  badgeColor: "#526642",
  style: "classic",
  glassOpacity: 30,
});

export const THEME_STORAGE_KEY = "servicedeck.theme-settings";

// design/2.md: ice-blue canvas with a technology-blue accent. It is a regular
// palette now; glass is an independent style option that any palette can use.
const ICE_BLUE_THEME_COLORS = Object.freeze({
  accentColor: "#247BEB",
  backgroundColor: "#DCEBFF",
  iconColor: "#247BEB",
});

export const THEME_PRESETS = [
  {
    id: "moss",
    labelKey: "theme.preset.moss",
    colors: { accentColor: "#526642", backgroundColor: "#F4F6F3", iconColor: "#3F5232" },
  },
  {
    id: "frost-white",
    labelKey: "theme.preset.frostWhite",
    colors: { accentColor: "#1F7A4D", backgroundColor: "#F5F7F9", iconColor: "#1C5D3C" },
  },
  {
    id: "mist-blue",
    labelKey: "theme.preset.mistBlue",
    colors: { accentColor: "#3F6C86", backgroundColor: "#F2F6F8", iconColor: "#35586E" },
  },
  {
    id: "clay",
    labelKey: "theme.preset.clay",
    colors: { accentColor: "#8A4F3A", backgroundColor: "#F7F3EE", iconColor: "#6F4030" },
  },
  {
    id: "wisteria",
    labelKey: "theme.preset.wisteria",
    colors: { accentColor: "#5E4B8B", backgroundColor: "#F5F3F8", iconColor: "#4A3A72" },
  },
  {
    id: "amber",
    labelKey: "theme.preset.amber",
    colors: { accentColor: "#7A5A14", backgroundColor: "#F8F5EC", iconColor: "#624A10" },
  },
  {
    id: "sea-salt",
    labelKey: "theme.preset.seaSalt",
    colors: { accentColor: "#2E6F93", backgroundColor: "#F1F7FA", iconColor: "#23546E" },
  },
  {
    id: "aurora",
    labelKey: "theme.preset.aurora",
    colors: { accentColor: "#1F7F78", backgroundColor: "#EFFAF8", iconColor: "#16605B" },
  },
  {
    id: "lime",
    labelKey: "theme.preset.lime",
    colors: { accentColor: "#4E7C2E", backgroundColor: "#F5FAEF", iconColor: "#385D21" },
  },
  {
    id: "coral",
    labelKey: "theme.preset.coral",
    colors: { accentColor: "#B3544B", backgroundColor: "#FCF3F1", iconColor: "#873C36" },
  },
  {
    id: "sunset",
    labelKey: "theme.preset.sunset",
    colors: { accentColor: "#A85B1E", backgroundColor: "#FDF5EC", iconColor: "#7C4214" },
  },
  {
    id: "graphite",
    labelKey: "theme.preset.graphite",
    colors: { accentColor: "#4D5A65", backgroundColor: "#F4F5F6", iconColor: "#343E47" },
  },
  {
    id: "ice-blue",
    labelKey: "theme.preset.iceBlue",
    colors: ICE_BLUE_THEME_COLORS,
  },
].map((preset) => ({
  ...preset,
  // Resolved per render so preset names follow the active language.
  get label() { return t(preset.labelKey); },
  colors: { badgeColor: preset.colors.accentColor, ...preset.colors },
}));

const WHITE = "#FFFFFF";

function normalizeHexColor(value, fallback) {
  if (typeof value !== "string") return fallback;
  let raw = value.trim();
  if (raw.startsWith("#")) raw = raw.slice(1);
  if (/^[0-9a-fA-F]{3}$/.test(raw)) {
    raw = raw.split("").map((char) => char + char).join("");
  }
  if (!/^[0-9a-fA-F]{6}$/.test(raw)) return fallback;
  return `#${raw.toUpperCase()}`;
}

function normalizeThemeStyle(style, colors) {
  const value = typeof style === "string" ? style.trim().toLowerCase() : "";
  if (value === "glass" || value === "classic") return value;
  if (!value
    && colors.accentColor === ICE_BLUE_THEME_COLORS.accentColor
    && colors.backgroundColor === ICE_BLUE_THEME_COLORS.backgroundColor
    && colors.iconColor === ICE_BLUE_THEME_COLORS.iconColor) {
    return "glass";
  }
  return "classic";
}

export function normalizeThemeSettings(input) {
  const source = input && typeof input === "object" ? input : {};
  const accentColor = normalizeHexColor(source.accentColor, DEFAULT_THEME_SETTINGS.accentColor);
  const colors = {
    accentColor,
    backgroundColor: normalizeHexColor(source.backgroundColor, DEFAULT_THEME_SETTINGS.backgroundColor),
    iconColor: normalizeHexColor(source.iconColor, DEFAULT_THEME_SETTINGS.iconColor),
    badgeColor: normalizeHexColor(source.badgeColor, accentColor),
  };
  return {
    ...colors,
    style: normalizeThemeStyle(source.style, colors),
    glassOpacity: normalizeGlassOpacity(source.glassOpacity),
  };
}

const GLASS_OPACITY_MIN = 5;
const GLASS_OPACITY_MAX = 100;

function normalizeGlassOpacity(value) {
  const numeric = Number(value);
  if (!Number.isFinite(numeric) || numeric < GLASS_OPACITY_MIN || numeric > GLASS_OPACITY_MAX) {
    return DEFAULT_THEME_SETTINGS.glassOpacity;
  }
  return Math.round(numeric);
}

function parseHexColor(value) {
  const normalized = normalizeHexColor(value, null);
  if (!normalized) return null;
  const raw = normalized.slice(1);
  return {
    r: Number.parseInt(raw.slice(0, 2), 16),
    g: Number.parseInt(raw.slice(2, 4), 16),
    b: Number.parseInt(raw.slice(4, 6), 16),
  };
}

function toHexComponent(value) {
  return Math.round(Math.max(0, Math.min(255, value))).toString(16).padStart(2, "0").toUpperCase();
}

export function mixHexColors(left, right, rightWeight) {
  const a = parseHexColor(left);
  const b = parseHexColor(right);
  if (!a || !b) return left;
  const ratio = Math.max(0, Math.min(1, rightWeight));
  return `#${toHexComponent(a.r + (b.r - a.r) * ratio)}${toHexComponent(a.g + (b.g - a.g) * ratio)}${toHexComponent(a.b + (b.b - a.b) * ratio)}`;
}

function badgeTextColor(value) {
  const rgb = parseHexColor(value);
  if (!rgb) return "#FFFFFF";
  const brightness = (rgb.r * 299 + rgb.g * 587 + rgb.b * 114) / 1000;
  return brightness >= 165 ? "#1F2923" : "#FFFFFF";
}

export function deriveThemeCssVariables(input) {
  const theme = normalizeThemeSettings(input);
  const accentRgb = parseHexColor(theme.accentColor);
  const badgeRgb = parseHexColor(theme.badgeColor);
  const backgroundRgb = parseHexColor(theme.backgroundColor);
  const isDefaultAccent = theme.accentColor === DEFAULT_THEME_SETTINGS.accentColor;
  const isDefaultBackground = theme.backgroundColor === DEFAULT_THEME_SETTINGS.backgroundColor;
  const accentStrong = isDefaultAccent ? "#3F5232" : mixHexColors(theme.accentColor, "#000000", 0.22);
  const accentSoft = isDefaultAccent ? "#E8EFE3" : mixHexColors(theme.accentColor, WHITE, 0.88);
  const canvasTop = isDefaultBackground ? "#F6F7F5" : mixHexColors(theme.backgroundColor, WHITE, 0.4);
  const canvasDeep = isDefaultBackground ? "#EEF1ED" : mixHexColors(theme.backgroundColor, "#000000", 0.035);
  const strongRgb = parseHexColor(accentStrong);
  const accentRgbString = `${accentRgb.r}, ${accentRgb.g}, ${accentRgb.b}`;
  const backgroundRgbString = `${backgroundRgb.r}, ${backgroundRgb.g}, ${backgroundRgb.b}`;

  return {
    "--accent": theme.accentColor,
    "--accent-color": `rgb(${accentRgbString})`,
    "--accent-strong": accentStrong,
    "--accent-soft": accentSoft,
    "--accent-rgb": accentRgbString,
    "--accent-shadow": `rgba(${strongRgb.r}, ${strongRgb.g}, ${strongRgb.b}, 0.2)`,
    "--badge-color": theme.badgeColor,
    "--badge-rgb": `${badgeRgb.r}, ${badgeRgb.g}, ${badgeRgb.b}`,
    "--badge-text": badgeTextColor(theme.badgeColor),
    "--control-bg": `rgba(${accentRgbString}, 0.08)`,
    "--control-bg-hover": `rgba(${accentRgbString}, 0.13)`,
    "--focus-ring": `0 0 0 3px rgba(${accentRgbString}, 0.36)`,
    "--canvas": theme.backgroundColor,
    "--canvas-top": canvasTop,
    "--canvas-deep": canvasDeep,
    "--compact-bg": theme.backgroundColor,
    "--compact-bg-rgb": backgroundRgbString,
    "--compact-bg-strong": accentSoft,
    "--icon-color": theme.iconColor,
    "--glass-tint-alpha": String(theme.glassOpacity / 100),
  };
}

export function applyThemeSettings(input) {
  if (typeof document === "undefined") return;
  const theme = normalizeThemeSettings(input);
  const variables = deriveThemeCssVariables(theme);
  const root = document.documentElement;
  root.dataset.themeStyle = theme.style;
  Object.entries(variables).forEach(([name, value]) => root.style.setProperty(name, value));
}

export function readPersistedThemeSettings() {
  if (typeof window === "undefined" || !window.localStorage) return null;
  try {
    const raw = window.localStorage.getItem(THEME_STORAGE_KEY);
    if (!raw) return null;
    return normalizeThemeSettings(JSON.parse(raw));
  } catch (error) {
    return null;
  }
}

export function persistThemeSettings(input) {
  if (typeof window === "undefined" || !window.localStorage) return;
  try {
    window.localStorage.setItem(THEME_STORAGE_KEY, JSON.stringify(normalizeThemeSettings(input)));
  } catch (error) {
    // Keep the backend value even when local cache is unavailable.
  }
}

export function getInitialThemeSettings() {
  return readPersistedThemeSettings() || normalizeThemeSettings(DEFAULT_THEME_SETTINGS);
}

const THEME_COLOR_KEYS = ["accentColor", "backgroundColor", "iconColor", "badgeColor"];

// Presets only describe colors, so the active preset stays highlighted no
// matter which appearance style (classic or glass) is selected.
export function themePresetMatches(theme, preset) {
  const current = normalizeThemeSettings(theme);
  const presetColors = normalizeThemeSettings(preset.colors || {});
  return THEME_COLOR_KEYS.every((key) => current[key] === presetColors[key]);
}
