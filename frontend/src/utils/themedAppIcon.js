import appIconSource from "../assets/images/app-icon.png";
import { t } from "../i18n";

// Keep in sync with defaultThemeIconAccent in internal/app/theme_icon.go. The
// app icon artwork is colored for the default moss accent; tinting maps its
// hue/saturation/lightness onto the active theme accent while preserving the
// alpha channel and near-white highlights.
const DEFAULT_ACCENT = "#526642";
const NEUTRAL_SATURATION_THRESHOLD = 0.05;

const tintCache = new Map();
const pendingTints = new Map();
let sourceImagePromise = null;

function clampUnit(value) {
  return Math.max(0, Math.min(1, value));
}

function normalizeHexColor(value) {
  const raw = String(value || "").trim().replace(/^#/, "");
  if (/^[0-9a-fA-F]{6}$/.test(raw)) return `#${raw.toUpperCase()}`;
  if (/^[0-9a-fA-F]{3}$/.test(raw)) {
    return `#${raw.split("").map((char) => char + char).join("").toUpperCase()}`;
  }
  return DEFAULT_ACCENT;
}

function hexToRgb(value) {
  const raw = normalizeHexColor(value).slice(1);
  return [
    Number.parseInt(raw.slice(0, 2), 16),
    Number.parseInt(raw.slice(2, 4), 16),
    Number.parseInt(raw.slice(4, 6), 16),
  ];
}

function rgbToHsl(red, green, blue) {
  const r = red / 255;
  const g = green / 255;
  const b = blue / 255;
  const maximum = Math.max(r, g, b);
  const minimum = Math.min(r, g, b);
  const lightness = (maximum + minimum) / 2;
  if (maximum === minimum) {
    return { hue: 0, saturation: 0, lightness };
  }
  const delta = maximum - minimum;
  const saturation = delta / (1 - Math.abs(2 * lightness - 1));
  let hue;
  if (maximum === r) {
    hue = ((g - b) / delta) % 6;
  } else if (maximum === g) {
    hue = (b - r) / delta + 2;
  } else {
    hue = (r - g) / delta + 4;
  }
  hue *= 60;
  if (hue < 0) hue += 360;
  return { hue, saturation, lightness };
}

function hslToRgb(hue, saturation, lightness) {
  const chroma = (1 - Math.abs(2 * lightness - 1)) * saturation;
  const segment = ((hue / 60) % 6 + 6) % 6;
  const secondary = chroma * (1 - Math.abs((segment % 2) - 1));
  let red = 0;
  let green = 0;
  let blue = 0;
  if (segment < 1) {
    red = chroma;
    green = secondary;
  } else if (segment < 2) {
    red = secondary;
    green = chroma;
  } else if (segment < 3) {
    green = chroma;
    blue = secondary;
  } else if (segment < 4) {
    green = secondary;
    blue = chroma;
  } else if (segment < 5) {
    red = secondary;
    blue = chroma;
  } else {
    red = chroma;
    blue = secondary;
  }
  const match = lightness - chroma / 2;
  return [red, green, blue].map((value) => Math.round(clampUnit(value + match) * 255));
}

function loadSourceImage() {
  if (!sourceImagePromise) {
    sourceImagePromise = new Promise((resolve, reject) => {
      const image = new Image();
      image.onload = () => resolve(image);
      image.onerror = () => reject(new Error(t("theme.iconLoadFailed")));
      image.src = appIconSource;
    });
  }
  return sourceImagePromise;
}

async function renderTintedIcon(accentHex) {
  const image = await loadSourceImage();
  const width = image.naturalWidth || image.width;
  const height = image.naturalHeight || image.height;
  const canvas = document.createElement("canvas");
  canvas.width = width;
  canvas.height = height;
  const context = canvas.getContext("2d", { willReadFrequently: true });
  if (!context) throw new Error(t("theme.iconCanvasFailed"));
  context.drawImage(image, 0, 0, width, height);

  const imageData = context.getImageData(0, 0, width, height);
  const pixels = imageData.data;
  const base = rgbToHsl(...hexToRgb(DEFAULT_ACCENT));
  const accent = rgbToHsl(...hexToRgb(accentHex));
  for (let index = 0; index < pixels.length; index += 4) {
    const alpha = pixels[index + 3];
    if (alpha === 0) continue;
    const source = rgbToHsl(pixels[index], pixels[index + 1], pixels[index + 2]);
    if (source.saturation < NEUTRAL_SATURATION_THRESHOLD) continue;
    const hue = ((source.hue + accent.hue - base.hue) % 360 + 360) % 360;
    const saturation = clampUnit(source.saturation * accent.saturation / base.saturation);
    const lightness = clampUnit(source.lightness + accent.lightness - base.lightness);
    const [red, green, blue] = hslToRgb(hue, saturation, lightness);
    pixels[index] = red;
    pixels[index + 1] = green;
    pixels[index + 2] = blue;
  }
  context.putImageData(imageData, 0, 0);
  return canvas.toDataURL("image/png");
}

export function getCachedThemedAppIcon(accentColor) {
  return tintCache.get(normalizeHexColor(accentColor)) || "";
}

export function getThemedAppIcon(accentColor) {
  const accent = normalizeHexColor(accentColor);
  const cached = tintCache.get(accent);
  if (cached) return Promise.resolve(cached);
  const pending = pendingTints.get(accent);
  if (pending) return pending;
  const request = renderTintedIcon(accent)
    .then((url) => {
      tintCache.set(accent, url);
      return url;
    })
    .finally(() => {
      pendingTints.delete(accent);
    });
  pendingTints.set(accent, request);
  return request;
}
