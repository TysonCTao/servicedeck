const STORAGE_KEY = "servicedeck.basic-settings";
const LANGUAGE_VALUES = ["system", "zh-CN", "en-US"];

// Language is stored as "system" until the backend resolves it to a concrete
// locale, so every form/payload conversion keeps the raw selector value.
function normalizeLanguage(language) {
  return LANGUAGE_VALUES.includes(language) ? language : "system";
}

export function defaultBasicSettingsFormValue() {
  return {
    statusRefreshDelaySeconds: 3,
    launchAtStartup: false,
    launchCompactOnStartup: false,
    autoCheckUpdates: false,
    language: "system",
  };
}

export function getInitialBasicSettings() {
  return readPersistedBasicSettings() ?? defaultBasicSettingsFormValue();
}

export function emptyBasicSettingsForm() {
  return {
    statusRefreshDelaySeconds: "3",
    launchAtStartup: false,
    launchCompactOnStartup: false,
    autoCheckUpdates: false,
    language: "system",
  };
}

export function toBasicSettingsForm(settings) {
  const next = settings ?? defaultBasicSettingsFormValue();
  return {
    statusRefreshDelaySeconds: String(next.statusRefreshDelaySeconds ?? 3),
    launchAtStartup: Boolean(next.launchAtStartup),
    launchCompactOnStartup: Boolean(next.launchCompactOnStartup),
    autoCheckUpdates: Boolean(next.autoCheckUpdates),
    language: normalizeLanguage(next.language),
  };
}

export function toBasicSettingsPayload(form) {
  const parsed = Number.parseInt(form.statusRefreshDelaySeconds, 10);
  return {
    statusRefreshDelaySeconds: Number.isFinite(parsed) ? parsed : 3,
    launchAtStartup: Boolean(form.launchAtStartup),
    launchCompactOnStartup: Boolean(form.launchCompactOnStartup),
    autoCheckUpdates: Boolean(form.autoCheckUpdates),
    language: normalizeLanguage(form.language),
  };
}

export function readPersistedBasicSettings() {
  if (typeof window === "undefined" || !window.localStorage) {
    return null;
  }
  try {
    const raw = window.localStorage.getItem(STORAGE_KEY);
    if (!raw) return null;
    const parsed = JSON.parse(raw);
    const defaults = defaultBasicSettingsFormValue();
    return {
      statusRefreshDelaySeconds: parsed.statusRefreshDelaySeconds ?? defaults.statusRefreshDelaySeconds,
      launchAtStartup: Boolean(parsed.launchAtStartup),
      launchCompactOnStartup: Boolean(parsed.launchCompactOnStartup),
      autoCheckUpdates: Boolean(parsed.autoCheckUpdates),
      language: normalizeLanguage(parsed.language),
    };
  } catch (error) {
    return null;
  }
}

export function persistBasicSettings(settings) {
  if (typeof window === "undefined" || !window.localStorage) {
    return;
  }
  try {
    window.localStorage.setItem(STORAGE_KEY, JSON.stringify(settings));
  } catch (error) {
    // Ignore local persistence failures and keep using the backend state.
  }
}
