import FormField from "./common/FormField";
import {
  THEME_PRESETS,
  deriveThemeCssVariables,
  normalizeThemeSettings,
  themePresetMatches,
} from "../utils/theme";

const THEME_FIELDS = [
  { key: "accentColor", label: "主题主色" },
  { key: "backgroundColor", label: "页面底色" },
  { key: "iconColor", label: "图标颜色" },
  { key: "badgeColor", label: "徽标颜色" },
];

export default function ThemeSettingsPanel({ form, onChange, onSubmit, onReset }) {
  const theme = normalizeThemeSettings(form);
  const previewStyle = deriveThemeCssVariables(theme);

  return (
    <section className="panel settings-card">
      <form className="form-body settings-form" onSubmit={onSubmit}>
        <section className="form-section">
          <h3>主题配色</h3>
          <div className="theme-preset-row" role="group" aria-label="内置主题配色">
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
          <h3>外观效果</h3>
          <FormField label="玻璃质感" settingsAligned>
            <label className="settings-switch" aria-label="玻璃质感">
              <input
                type="checkbox"
                checked={theme.style === "glass"}
                onChange={(event) => onChange({ style: event.target.checked ? "glass" : "classic" })}
              />
              <span className="settings-switch-slider" aria-hidden="true" />
            </label>
          </FormField>
          <p className="template-hint theme-effect-hint">开启后，任意配色都会使用半透明玻璃质感与背景模糊效果。</p>
        </section>

        <section className="form-section">
          <h3>自定义颜色</h3>
          {THEME_FIELDS.map((field) => (
            <div key={field.key} className="theme-color-field">
              <FormField label={field.label}>
                <div className="theme-color-control">
                  <input
                    type="color"
                    value={theme[field.key]}
                    onChange={(event) => onChange({ [field.key]: event.target.value })}
                    aria-label={`选择${field.label}`}
                  />
                  <span className="theme-color-value">{theme[field.key]}</span>
                </div>
              </FormField>
            </div>
          ))}
        </section>

        <section className="form-section">
          <h3>效果预览</h3>
          <div className="theme-preview" style={previewStyle}>
            <div className="theme-preview-card">
              <span className="theme-preview-brand" aria-hidden="true" />
              <div className="theme-preview-copy">
                <strong>ServiceDeck</strong>
                <span>主题配色预览</span>
              </div>
              <span className="theme-preview-chip">运行中</span>
              <span className="theme-preview-button">主按钮</span>
            </div>
            <div className="theme-preview-swatches" aria-label="当前选择颜色">
              <span className="theme-preview-swatch" style={{ background: theme.accentColor }} title="主题主色" />
              <span className="theme-preview-swatch" style={{ background: theme.backgroundColor }} title="页面底色" />
              <span className="theme-preview-swatch" style={{ background: theme.iconColor }} title="图标颜色" />
              <span className="theme-preview-swatch" style={{ background: theme.badgeColor }} title="徽标颜色" />
            </div>
          </div>
        </section>

        <div className="form-actions form-actions-end">
          <div className="theme-actions">
            <button type="button" className="ghost-button" onClick={onReset}>恢复默认</button>
            <button type="submit" className="primary-button">保存主题</button>
          </div>
        </div>
      </form>
    </section>
  );
}
