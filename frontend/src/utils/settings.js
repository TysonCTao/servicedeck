const STORAGE_KEY = "servicedeck.basic-settings";

export function defaultBasicSettingsFormValue() {
  return {
    statusRefreshDelaySeconds: 3,
    launchAtStartup: false,
    launchCompactOnStartup: false,
    autoCheckUpdates: false,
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
  };
}

export function toBasicSettingsForm(settings) {
  const next = settings ?? defaultBasicSettingsFormValue();
  return {
    statusRefreshDelaySeconds: String(next.statusRefreshDelaySeconds ?? 3),
    launchAtStartup: Boolean(next.launchAtStartup),
    launchCompactOnStartup: Boolean(next.launchCompactOnStartup),
    autoCheckUpdates: Boolean(next.autoCheckUpdates),
  };
}

export function toBasicSettingsPayload(form) {
  const parsed = Number.parseInt(form.statusRefreshDelaySeconds, 10);
  return {
    statusRefreshDelaySeconds: Number.isFinite(parsed) ? parsed : 3,
    launchAtStartup: Boolean(form.launchAtStartup),
    launchCompactOnStartup: Boolean(form.launchCompactOnStartup),
    autoCheckUpdates: Boolean(form.autoCheckUpdates),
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
