import { useState } from "react";
import Icon from "./Icon";
import SelectedIcon from "./SelectedIcon";
import AboutView from "./AboutView";
import ThemeSettingsPanel from "./ThemeSettingsPanel";
import FormField from "./common/FormField";
import InputWithAction from "./common/InputWithAction";
import Select from "./common/Select";
import { isDockerCommandLocked, syncInstallDir } from "../utils/forms";
import { groupServiceTemplates } from "../utils/constants";
import { t } from "../i18n";

export default function SettingsView({
  activeSection,
  defaults,
  basicSettingsForm,
  themeForm,
  dataFile,
  frontendServerUrl,
  selectedType,
  form,
  settingsUpdated,
  platform,
  capabilities,
  about,
  autoCheckUpdates,
  onAutoCheckUpdatesChange,
  onSelectSection,
  onPickInstallDir,
  onBasicSettingsChange,
  onBasicSettingsSubmit,
  onLanguageChange,
  onThemeChange,
  onThemeSubmit,
  onThemeReset,
  onSelectType,
  onChange,
  onSubmit,
}) {
  const dockerLocked = isDockerCommandLocked(platform, selectedType);
  // Missing capabilities means an older backend, which only ships Windows; keep
  // the switches enabled instead of hiding features that work.
  const autoStartSupported = capabilities ? capabilities.autoStart !== false : true;
  const serviceLocked = Boolean(form.isService);
  const [showUnavailableTemplates, setShowUnavailableTemplates] = useState(false);
  const enabledDefaults = defaults.filter((item) => item.enabled);
  const disabledDefaults = defaults.filter((item) => !item.enabled);
  const visibleDefaults = showUnavailableTemplates || !enabledDefaults.length ? defaults : enabledDefaults;
  const groupedDefaults = groupServiceTemplates(visibleDefaults);

  return (
    <div className="settings-layout">
      <div className="settings-header">
        <div>
          <h1>{t("settings.title")}</h1>
          {settingsUpdated ? <p className="toolbar-subtitle">{t("settings.updatedAt", { time: settingsUpdated })}</p> : null}
        </div>
      </div>

      <div className="settings-shell">
        <aside className="settings-menu">
          <button type="button" className={`settings-menu-item ${activeSection === "basic" ? "active" : ""}`} onClick={() => onSelectSection("basic")}>
            <span className="settings-section-icon"><Icon type="gear" className="settings-section-icon-img" /></span>
            <span className="settings-menu-copy">
              <strong>{t("settings.menu.basic")}</strong>
              <small>{t("settings.menu.basicHint")}</small>
            </span>
          </button>
          <button type="button" className={`settings-menu-item ${activeSection === "defaults" ? "active" : ""}`} onClick={() => onSelectSection("defaults")}>
            <span className="settings-section-icon"><Icon type="program" className="settings-section-icon-img" mono /></span>
            <span className="settings-menu-copy">
              <strong>{t("settings.menu.defaults")}</strong>
              <small>{t("settings.menu.defaultsHint")}</small>
            </span>
          </button>
          <button type="button" className={`settings-menu-item ${activeSection === "theme" ? "active" : ""}`} onClick={() => onSelectSection("theme")}>
            <span className="settings-section-icon"><Icon type="palette" className="settings-section-icon-img" /></span>
            <span className="settings-menu-copy">
              <strong>{t("settings.menu.theme")}</strong>
              <small>{t("settings.menu.themeHint")}</small>
            </span>
          </button>
          <button type="button" className={`settings-menu-item ${activeSection === "about" ? "active" : ""}`} onClick={() => onSelectSection("about")}>
            <span className="settings-section-icon"><Icon type="info" className="settings-section-icon-img" /></span>
            <span className="settings-menu-copy">
              <strong>{t("settings.menu.about")}</strong>
              <small>{t("settings.menu.aboutHint")}</small>
            </span>
          </button>
        </aside>

        {activeSection === "basic" ? (
          <section className="panel settings-card">
            <form className="form-body settings-form" onSubmit={onBasicSettingsSubmit}>
              <section className="form-section">
                <h3>{t("settings.basic.section.startup")}</h3>
                <FormField label={t("settings.basic.launchAtStartup")} settingsAligned>
                  <label className="settings-switch" aria-label={t("settings.basic.launchAtStartup")}>
                    <input
                      type="checkbox"
                      checked={Boolean(basicSettingsForm.launchAtStartup)}
                      disabled={!autoStartSupported}
                      onChange={(event) => onBasicSettingsChange({ launchAtStartup: event.target.checked })}
                    />
                    <span className="settings-switch-slider" aria-hidden="true" />
                  </label>
                </FormField>
                {autoStartSupported ? null : (
                  <p className="template-hint">{t("settings.basic.launchAtStartupUnsupported")}</p>
                )}
                <FormField label={t("settings.basic.launchCompact")} settingsAligned>
                  <label className="settings-switch" aria-label={t("settings.basic.launchCompact")}>
                    <input
                      type="checkbox"
                      checked={Boolean(basicSettingsForm.launchCompactOnStartup)}
                      onChange={(event) => onBasicSettingsChange({ launchCompactOnStartup: event.target.checked })}
                    />
                    <span className="settings-switch-slider" aria-hidden="true" />
                  </label>
                </FormField>
                <FormField label={t("settings.basic.language")} settingsAligned>
                  <Select
                    value={basicSettingsForm.language ?? "system"}
                    aria-label={t("settings.basic.language")}
                    onChange={(event) => onLanguageChange(event.target.value)}
                  >
                    <option value="system">{t("settings.language.system")}</option>
                    <option value="zh-CN">{t("settings.language.zhCN")}</option>
                    <option value="en-US">{t("settings.language.enUS")}</option>
                  </Select>
                </FormField>
              </section>

              <section className="form-section">
                <h3>{t("settings.basic.section.detection")}</h3>
                <FormField label={t("settings.basic.polling")} settingsAligned>
                  <div className="settings-inline-field">
                    <input
                      type="number"
                      min="0"
                      max="600"
                      step="1"
                      value={basicSettingsForm.statusRefreshDelaySeconds}
                      onChange={(event) => onBasicSettingsChange({ statusRefreshDelaySeconds: event.target.value })}
                    />
                    <span className="settings-inline-suffix">{t("settings.basic.seconds")}</span>
                  </div>
                </FormField>
                <p className="template-hint">{t("settings.basic.pollingHint")}</p>
              </section>

              <section className="form-section">
                <h3>{t("settings.basic.section.storage")}</h3>
                <FormField label={t("settings.basic.dataFile")} settingsAligned>
                  <input type="text" value={dataFile} readOnly />
                </FormField>
                <FormField label={t("settings.basic.frontendUrl")} settingsAligned>
                  <input type="text" value={frontendServerUrl} readOnly />
                </FormField>
              </section>

              <div className="form-actions form-actions-end">
                <button type="submit" className="primary-button">{t("settings.basic.save")}</button>
              </div>
            </form>
          </section>
        ) : activeSection === "defaults" ? (
          <section className="settings-subshell">
            <aside className="settings-menu settings-submenu">
              {groupedDefaults.map((group) => (
                group.items.length ? (
                  <div className="settings-template-group" key={group.key}>
                    <p className="settings-template-group-title">{group.label}</p>
                    {group.items.map((item) => (
                      <button key={item.type} type="button" className={`settings-menu-item ${selectedType === item.type ? "active" : ""}`} onClick={() => onSelectType(item.type)}>
                        <span className={`service-icon compact ${item.icon}`}><Icon type={item.icon} className="service-icon-svg" /></span>
                        <span className="settings-menu-copy">
                          <strong>{item.label}</strong>
                          {item.enabled ? null : <small>{t("settings.defaults.soon")}</small>}
                        </span>
                      </button>
                    ))}
                  </div>
                ) : null
              ))}
              {disabledDefaults.length ? (
                <button
                  type="button"
                  className="settings-menu-more"
                  onClick={() => setShowUnavailableTemplates((current) => !current)}
                >
                  {showUnavailableTemplates ? t("settings.defaults.hideSoon") : t("settings.defaults.showMore", { count: disabledDefaults.length })}
                </button>
              ) : null}
            </aside>

            <section className="panel settings-card">
              <form className="form-body settings-form" onSubmit={onSubmit}>
                <section className="form-section">
                  <FormField label={t("settings.defaults.name")}><input type="text" value={form.label} onChange={(event) => onChange((state) => ({ ...state, label: event.target.value }))} /></FormField>
                  <FormField label={t("settings.defaults.icon")}>
                    <div className="icon-picker-row">
                      <SelectedIcon type={form.icon} />
                      <span className="template-hint">{t("settings.defaults.iconHint")}</span>
                    </div>
                  </FormField>
                  <FormField label={t("settings.defaults.ports")}><input type="text" value={form.portsText} onChange={(event) => onChange((state) => ({ ...state, portsText: event.target.value }))} placeholder={form.type === "docker" ? t("settings.defaults.portsPlaceholderDocker") : t("settings.defaults.portsPlaceholder")} /></FormField>
                  <FormField label={t("settings.defaults.version")}><input type="text" value={form.version || ""} onChange={(event) => onChange((state) => ({ ...state, version: event.target.value }))} placeholder={t("settings.defaults.versionPlaceholder")} /></FormField>
                </section>
                <section className="form-section">
                  <h3>{t("settings.defaults.section.commands")}</h3>
                  <FormField label={t("settings.defaults.installDir")}><InputWithAction><input type="text" value={form.path} onChange={(event) => onChange((state) => ({ ...state, ...syncInstallDir(event.target.value) }))} /><button type="button" className="ghost-button input-action-button" onClick={() => onPickInstallDir(form, onChange)}>{t("settings.defaults.choose")}</button></InputWithAction></FormField>
                  <FormField label={t("settings.defaults.startCommand")}><input type="text" value={form.startCommand} onChange={(event) => onChange((state) => ({ ...state, startCommand: event.target.value }))} disabled={dockerLocked || serviceLocked} /></FormField>
                  <FormField label={t("settings.defaults.statusCommand")}><input type="text" value={form.statusCommand} onChange={(event) => onChange((state) => ({ ...state, statusCommand: event.target.value }))} disabled={dockerLocked || serviceLocked} /></FormField>
                  <FormField label={t("settings.defaults.stopCommand")}><textarea rows="5" value={form.stopCommand} onChange={(event) => onChange((state) => ({ ...state, stopCommand: event.target.value }))} disabled={dockerLocked || serviceLocked} /></FormField>
                  {dockerLocked ? <p className="template-hint">{t("settings.defaults.dockerLocked")}</p> : null}
                  {serviceLocked ? <p className="template-hint">{t("settings.defaults.serviceLocked")}</p> : null}
                  <FormField label={t("settings.defaults.registerService")} settingsAligned>
                    <label className="settings-switch" aria-label={t("settings.defaults.registerAria")}>
                      <input
                        type="checkbox"
                        checked={Boolean(form.isService)}
                        onChange={(event) => onChange((state) => ({ ...state, isService: event.target.checked, serviceName: event.target.checked ? state.serviceName : "" }))}
                      />
                      <span className="settings-switch-slider" aria-hidden="true" />
                    </label>
                  </FormField>
                  {form.isService ? (
                    <FormField label={t("settings.defaults.serviceName")}><input type="text" value={form.serviceName} onChange={(event) => onChange((state) => ({ ...state, serviceName: event.target.value }))} placeholder={t("settings.defaults.serviceNamePlaceholder")} /></FormField>
                  ) : null}
                </section>
                <section className="form-section">
                  <h3>{t("settings.defaults.section.extra")}</h3>
                  <FormField label={t("settings.defaults.args")}><input type="text" value={form.args} onChange={(event) => onChange((state) => ({ ...state, args: event.target.value }))} /></FormField>
                  <FormField label={t("settings.defaults.logFile")}><input type="text" value={form.logPath} onChange={(event) => onChange((state) => ({ ...state, logPath: event.target.value }))} /></FormField>
                  <FormField label={t("settings.defaults.notes")}><textarea rows="3" value={form.notes} onChange={(event) => onChange((state) => ({ ...state, notes: event.target.value }))} /></FormField>
                </section>
                <div className="form-actions form-actions-end">
                  <button type="submit" className="primary-button">{t("settings.defaults.save")}</button>
                </div>
              </form>
            </section>
          </section>
        ) : activeSection === "theme" ? (
          <ThemeSettingsPanel
            form={themeForm}
            capabilities={capabilities}
            onChange={onThemeChange}
            onSubmit={onThemeSubmit}
            onReset={onThemeReset}
          />
        ) : (
          <section className="panel settings-card settings-about-card">
            <AboutView
              total={about?.total ?? 0}
              running={about?.running ?? 0}
              pinned={about?.pinned ?? 0}
              capabilities={capabilities}
              autoCheckUpdates={Boolean(autoCheckUpdates)}
              onAutoCheckUpdatesChange={onAutoCheckUpdatesChange}
            />
          </section>
        )}
      </div>
    </div>
  );
}
