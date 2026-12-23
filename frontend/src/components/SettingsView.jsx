import { useState } from "react";
import Icon from "./Icon";
import SelectedIcon from "./SelectedIcon";
import AboutView from "./AboutView";
import ThemeSettingsPanel from "./ThemeSettingsPanel";
import FormField from "./common/FormField";
import InputWithAction from "./common/InputWithAction";
import { isDockerCommandLocked, syncInstallDir } from "../utils/forms";
import { SERVICE_ICON_OPTIONS, groupServiceTemplates } from "../utils/constants";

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
  about,
  autoCheckUpdates,
  onAutoCheckUpdatesChange,
  onSelectSection,
  onPickInstallDir,
  onBasicSettingsChange,
  onBasicSettingsSubmit,
  onThemeChange,
  onThemeSubmit,
  onThemeReset,
  onSelectType,
  onChange,
  onSubmit,
}) {
  const dockerLocked = isDockerCommandLocked(platform, selectedType);
  const serviceLocked = Boolean(form.isService);
  const [showUnavailableTemplates, setShowUnavailableTemplates] = useState(false);
  const enabledDefaults = defaults.filter((item) => item.enabled);
  const disabledDefaults = defaults.filter((item) => !item.enabled);
  const visibleDefaults = showUnavailableTemplates || !enabledDefaults.length ? defaults : enabledDefaults;
  const groupedDefaults = groupServiceTemplates(visibleDefaults);
  const iconOptions = SERVICE_ICON_OPTIONS.some((option) => option.key === form.icon)
    ? SERVICE_ICON_OPTIONS
    : [{ key: form.icon, label: `${form.icon}（自定义）` }, ...SERVICE_ICON_OPTIONS];

  return (
    <div className="settings-layout">
      <div className="settings-header">
        <div>
          <h1>设置中心</h1>
          {settingsUpdated ? <p className="toolbar-subtitle">最近更新于 {settingsUpdated}</p> : null}
        </div>
      </div>

      <div className="settings-shell">
        <aside className="settings-menu">
          <button type="button" className={`settings-menu-item ${activeSection === "basic" ? "active" : ""}`} onClick={() => onSelectSection("basic")}>
            <span className="settings-section-icon"><Icon type="gear" className="settings-section-icon-img" /></span>
            <span className="settings-menu-copy">
              <strong>基础参数设置</strong>
              <small>管理启动、监控与界面偏好</small>
            </span>
          </button>
          <button type="button" className={`settings-menu-item ${activeSection === "defaults" ? "active" : ""}`} onClick={() => onSelectSection("defaults")}>
            <span className="settings-section-icon"><Icon type="program" className="settings-section-icon-img" mono /></span>
            <span className="settings-menu-copy">
              <strong>服务默认设置</strong>
              <small>维护未来新增服务的默认值</small>
            </span>
          </button>
          <button type="button" className={`settings-menu-item ${activeSection === "theme" ? "active" : ""}`} onClick={() => onSelectSection("theme")}>
            <span className="settings-section-icon"><Icon type="palette" className="settings-section-icon-img" /></span>
            <span className="settings-menu-copy">
              <strong>主题配色</strong>
              <small>自定义配色、图标与玻璃质感</small>
            </span>
          </button>
          <button type="button" className={`settings-menu-item ${activeSection === "about" ? "active" : ""}`} onClick={() => onSelectSection("about")}>
            <span className="settings-section-icon"><Icon type="info" className="settings-section-icon-img" /></span>
            <span className="settings-menu-copy">
              <strong>关于</strong>
              <small>应用概览与统计</small>
            </span>
          </button>
        </aside>

        {activeSection === "basic" ? (
          <section className="panel settings-card">
            <form className="form-body settings-form" onSubmit={onBasicSettingsSubmit}>
              <section className="form-section">
                <h3>启动与界面</h3>
                <FormField label="开机自启动" settingsAligned>
                  <label className="settings-switch" aria-label="开机自启动">
                    <input
                      type="checkbox"
                      checked={Boolean(basicSettingsForm.launchAtStartup)}
                      onChange={(event) => onBasicSettingsChange({ launchAtStartup: event.target.checked })}
                    />
                    <span className="settings-switch-slider" aria-hidden="true" />
                  </label>
                </FormField>
                <FormField label="启动后显示悬浮窗" settingsAligned>
                  <label className="settings-switch" aria-label="启动后显示悬浮窗">
                    <input
                      type="checkbox"
                      checked={Boolean(basicSettingsForm.launchCompactOnStartup)}
                      onChange={(event) => onBasicSettingsChange({ launchCompactOnStartup: event.target.checked })}
                    />
                    <span className="settings-switch-slider" aria-hidden="true" />
                  </label>
                </FormField>
              </section>

              <section className="form-section">
                <h3>状态监控</h3>
                <FormField label="自动轮询间隔" settingsAligned>
                  <div className="settings-inline-field">
                    <input
                      type="number"
                      min="0"
                      max="600"
                      step="1"
                      value={basicSettingsForm.statusRefreshDelaySeconds}
                      onChange={(event) => onBasicSettingsChange({ statusRefreshDelaySeconds: event.target.value })}
                    />
                    <span className="settings-inline-suffix">秒</span>
                  </div>
                </FormField>
              </section>

              <section className="form-section">
                <h3>存储与诊断</h3>
                <FormField label="数据保存路径" settingsAligned>
                  <input type="text" value={dataFile} readOnly />
                </FormField>
                <FormField label="前端访问地址" settingsAligned>
                  <input type="text" value={frontendServerUrl} readOnly />
                </FormField>
              </section>

              <div className="form-actions form-actions-end">
                <button type="submit" className="primary-button">保存基础参数</button>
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
                          {item.enabled ? null : <small>即将支持</small>}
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
                  {showUnavailableTemplates ? "收起即将支持的模板" : `显示更多模板（${disabledDefaults.length}）`}
                </button>
              ) : null}
            </aside>

            <section className="panel settings-card">
              <form className="form-body settings-form" onSubmit={onSubmit}>
                <section className="form-section">
                  <FormField label="显示名称"><input type="text" value={form.label} onChange={(event) => onChange((state) => ({ ...state, label: event.target.value }))} /></FormField>
                  <FormField label="图标">
                    <div className="icon-picker-row">
                      <SelectedIcon type={form.icon} />
                      <select
                        className="icon-select"
                        value={form.icon}
                        onChange={(event) => onChange((state) => ({ ...state, icon: event.target.value }))}
                        aria-label="选择图标"
                      >
                        {iconOptions.map((option) => (
                          <option key={option.key} value={option.key}>{option.label}</option>
                        ))}
                      </select>
                    </div>
                  </FormField>
                  <FormField label="默认端口"><input type="text" value={form.portsText} onChange={(event) => onChange((state) => ({ ...state, portsText: event.target.value }))} placeholder={form.type === "docker" ? "默认无，可按需填写" : "例如：80, 443"} /></FormField>
                </section>
                <section className="form-section">
                  <h3>命令模板</h3>
                  <FormField label="安装目录"><InputWithAction><input type="text" value={form.path} onChange={(event) => onChange((state) => ({ ...state, ...syncInstallDir(event.target.value) }))} /><button type="button" className="ghost-button input-action-button" onClick={() => onPickInstallDir(form, onChange)}>选择</button></InputWithAction></FormField>
                  <FormField label="启动命令"><input type="text" value={form.startCommand} onChange={(event) => onChange((state) => ({ ...state, startCommand: event.target.value }))} disabled={dockerLocked || serviceLocked} /></FormField>
                  <FormField label="状态命令"><input type="text" value={form.statusCommand} onChange={(event) => onChange((state) => ({ ...state, statusCommand: event.target.value }))} disabled={dockerLocked || serviceLocked} /></FormField>
                  <FormField label="停止命令"><textarea rows="5" value={form.stopCommand} onChange={(event) => onChange((state) => ({ ...state, stopCommand: event.target.value }))} disabled={dockerLocked || serviceLocked} /></FormField>
                  {dockerLocked ? <p className="template-hint">Windows 下 Docker 命令模板固定为系统默认指令，不能修改</p> : null}
                  {serviceLocked ? <p className="template-hint">默认模板开启“注册服务”后，新增与编辑会优先按服务名称完成状态检测和启停</p> : null}
                  <FormField label="注册服务" settingsAligned>
                    <label className="settings-switch" aria-label="默认已注册为服务">
                      <input
                        type="checkbox"
                        checked={Boolean(form.isService)}
                        onChange={(event) => onChange((state) => ({ ...state, isService: event.target.checked, serviceName: event.target.checked ? state.serviceName : "" }))}
                      />
                      <span className="settings-switch-slider" aria-hidden="true" />
                    </label>
                  </FormField>
                  {form.isService ? (
                    <FormField label="服务名称"><input type="text" value={form.serviceName} onChange={(event) => onChange((state) => ({ ...state, serviceName: event.target.value }))} placeholder="例如：nginx" /></FormField>
                  ) : null}
                </section>
                <section className="form-section">
                  <h3>补充信息</h3>
                  <FormField label="启动参数"><input type="text" value={form.args} onChange={(event) => onChange((state) => ({ ...state, args: event.target.value }))} /></FormField>
                  <FormField label="日志文件"><input type="text" value={form.logPath} onChange={(event) => onChange((state) => ({ ...state, logPath: event.target.value }))} /></FormField>
                  <FormField label="备注"><textarea rows="3" value={form.notes} onChange={(event) => onChange((state) => ({ ...state, notes: event.target.value }))} /></FormField>
                </section>
                <div className="form-actions form-actions-end">
                  <button type="submit" className="primary-button">保存默认值</button>
                </div>
              </form>
            </section>
          </section>
        ) : activeSection === "theme" ? (
          <ThemeSettingsPanel
            form={themeForm}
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
              autoCheckUpdates={Boolean(autoCheckUpdates)}
              onAutoCheckUpdatesChange={onAutoCheckUpdatesChange}
            />
          </section>
        )}
      </div>
    </div>
  );
}
