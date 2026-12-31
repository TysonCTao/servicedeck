import { useEffect, useRef } from "react";
import FormField from "./common/FormField";
import { t } from "../i18n";
import {
  THEME_PRESETS,
  deriveThemeCssVariables,
  normalizeThemeSettings,
  themePresetMatches,
} from "../utils/theme";

const GLASS_OPACITY_MIN = 5;
const GLASS_OPACITY_MAX = 100;
const GLASS_OPACITY_STEP = 5;

// The fill width only needs the percentage of the value range.
function glassOpacityPercent(value) {
  const numeric = Number(value);
  const clamped = Math.min(GLASS_OPACITY_MAX, Math.max(GLASS_OPACITY_MIN, Number.isFinite(numeric) ? numeric : GLASS_OPACITY_MIN));
  return ((clamped - GLASS_OPACITY_MIN) / (GLASS_OPACITY_MAX - GLASS_OPACITY_MIN)) * 100;
}

function clampGlassOpacity(value) {
  const numeric = Number(value);
  if (!Number.isFinite(numeric)) return GLASS_OPACITY_MIN;
  return Math.min(GLASS_OPACITY_MAX, Math.max(GLASS_OPACITY_MIN, Math.round(numeric)));
}

// The native range input owns the drag (the only reliable drag surface in this
// WebView); the rail and fill are painted imperatively so a drag step only
// touches the DOM and the tint variable, without re-rendering the app.
function GlassOpacitySlider({ value, onChange }) {
  const inputRef = useRef(null);
  const fillRef = useRef(null);
  const liveRef = useRef(clampGlassOpacity(value));
  const frameRef = useRef(0);
  const onChangeRef = useRef(onChange);
  onChangeRef.current = onChange;

  function paint(next) {
    if (fillRef.current) {
      fillRef.current.style.width = `${glassOpacityPercent(next)}%`;
    }
    document.documentElement.style.setProperty("--glass-tint-alpha", String(next / 100));
  }

  function handleInput(event) {
    const next = clampGlassOpacity(event.target.value);
    liveRef.current = next;
    // Mouse move events can arrive faster than the screen refreshes; one paint
    // per animation frame keeps the transparent window from queueing repaints.
    if (frameRef.current) return;
    frameRef.current = requestAnimationFrame(() => {
      frameRef.current = 0;
      paint(liveRef.current);
    });
  }

  function commit() {
    if (frameRef.current) {
      cancelAnimationFrame(frameRef.current);
      frameRef.current = 0;
    }
    paint(liveRef.current);
    onChangeRef.current({ glassOpacity: liveRef.current });
  }

  // Follow external updates (preset, reset, language switch).
  useEffect(() => {
    const next = clampGlassOpacity(value);
    liveRef.current = next;
    if (inputRef.current && Number(inputRef.current.value) !== next) {
      inputRef.current.value = String(next);
    }
    paint(next);
  }, [value]);

  return (
    <div className="theme-opacity-slider">
      <span className="theme-opacity-rail" aria-hidden="true">
        <span
          className="theme-opacity-fill"
          ref={fillRef}
          style={{ width: `${glassOpacityPercent(value)}%` }}
        />
      </span>
      <input
        className="theme-opacity-input"
        ref={inputRef}
        type="range"
        min={GLASS_OPACITY_MIN}
        max={GLASS_OPACITY_MAX}
        step={GLASS_OPACITY_STEP}
        defaultValue={clampGlassOpacity(value)}
        aria-label={t("theme.glassOpacity")}
        onChange={handleInput}
        onPointerUp={commit}
        onMouseUp={commit}
        onKeyUp={commit}
        onBlur={commit}
      />
    </div>
  );
}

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
          {glassSupported && theme.style === "glass" ? (
            <>
              {/* The slider spans the whole card width instead of the narrow
                  form column: its right end is the panel edge users aim at. */}
              <div className="theme-opacity-field">
                <label>{`${t("theme.glassOpacity")} · ${theme.glassOpacity}%`}</label>
                <div className="theme-opacity-control">
                  <GlassOpacitySlider
                    value={theme.glassOpacity}
                    onChange={(patch) => onChange(patch)}
                  />
                </div>
              </div>
              <p className="template-hint theme-effect-hint">{t("theme.glassOpacityHint")}</p>
            </>
          ) : null}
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
