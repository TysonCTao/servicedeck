import FormField from "./common/FormField";
import { t } from "../i18n";
import {
  THEME_PRESETS,
  deriveThemeCssVariables,
  normalizeThemeSettings,
  themePresetMatches,
} from "../utils/theme";

// Field labels resolve per render so they follow the active language.
function themeFields() {
  return [
    { key: "accentColor", label: t("theme.field.accent") },
    { key: "backgroundColor", label: t("theme.field.background") },
    { key: "iconColor", label: t("theme.field.icon") },
    { key: "badgeColor", label: t("theme.field.badge") },
  ];
}

export default function ThemeSettingsPanel({ form, capabilities, onChange, onSubmit, onReset }) {
  const theme = normalizeThemeSettings(form);
  const previewStyle = deriveThemeCssVariables(theme);
  // The native translucent backdrop only exists on Windows today; elsewhere the
  // glass switch would produce a flat, misleading result.
  const glassSupported = capabilities ? capabilities.glass !== false : true;

  return (
    <section className="panel settings-card">
      <form className="form-body settings-form" onSubmit={onSubmit}>
        <section className="form-section">
          <h3>{t("settings.menu.theme")}</h3>
          <div className="theme-preset-row" role="group" aria-label={t("theme.builtinAria")}>
            {THEME_PRESETS.map((preset) => {
              const active = themePresetMatches(theme, preset);
              return (
                <button
                  key={preset.id}
                  type="button"
                  className={`theme-preset ${active ? "active" : ""}`}
                  aria-pressed={active}
                  onClick={() => onChange({ ...preset.colors })}
                >
                  <span className="theme-preset-swatch" style={{ background: preset.colors.backgroundColor }}>
                    <span style={{ background: preset.colors.accentColor }} />
                    <span style={{ background: preset.colors.iconColor }} />
                  </span>
                  <span className="theme-preset-label">{preset.label}</span>
                </button>
              );
            })}
          </div>
        </section>

        <section className="form-section">
          <h3>{t("theme.effects")}</h3>
          <FormField label={t("theme.glass")} settingsAligned>
            <label className="settings-switch" aria-label={t("theme.glass")}>
              <input
                type="checkbox"
                checked={theme.style === "glass"}
                disabled={!glassSupported}
                onChange={(event) => onChange({ style: event.target.checked ? "glass" : "classic" })}
              />
              <span className="settings-switch-slider" aria-hidden="true" />
            </label>
          </FormField>
          <p className="template-hint theme-effect-hint">{t("theme.glassHint")}</p>
          {glassSupported ? null : (
            <p className="template-hint theme-effect-hint">{t("theme.glassUnsupported")}</p>
          )}
        </section>

        <section className="form-section">
          <h3>{t("theme.customColors")}</h3>
          {themeFields().map((field) => (
            <div key={field.key} className="theme-color-field">
              <FormField label={field.label}>
                <div className="theme-color-control">
                  <input
                    type="color"
                    value={theme[field.key]}
                    onChange={(event) => onChange({ [field.key]: event.target.value })}
                    aria-label={t("theme.pickColor", { label: field.label })}
                  />
                  <span className="theme-color-value">{theme[field.key]}</span>
                </div>
              </FormField>
            </div>
          ))}
        </section>

        <section className="form-section">
          <h3>{t("theme.preview")}</h3>
          <div className="theme-preview" style={previewStyle}>
            <div className="theme-preview-card">
              <span className="theme-preview-brand" aria-hidden="true" />
              <div className="theme-preview-copy">
                <strong>ServiceDeck</strong>
                <span>{t("theme.previewCopy")}</span>
              </div>
              <span className="theme-preview-chip">{t("status.running")}</span>
              <span className="theme-preview-button">{t("theme.previewButton")}</span>
            </div>
            <div className="theme-preview-swatches" aria-label={t("theme.currentColorsAria")}>
              <span className="theme-preview-swatch" style={{ background: theme.accentColor }} title={t("theme.field.accent")} />
              <span className="theme-preview-swatch" style={{ background: theme.backgroundColor }} title={t("theme.field.background")} />
              <span className="theme-preview-swatch" style={{ background: theme.iconColor }} title={t("theme.field.icon")} />
              <span className="theme-preview-swatch" style={{ background: theme.badgeColor }} title={t("theme.field.badge")} />
            </div>
          </div>
        </section>

        <div className="form-actions form-actions-end">
          <div className="theme-actions">
            <button type="button" className="ghost-button" onClick={onReset}>{t("theme.restoreDefault")}</button>
            <button type="submit" className="primary-button">{t("theme.save")}</button>
          </div>
        </div>
      </form>
    </section>
  );
}
