import { useState } from "react";
import Modal from "./common/Modal";
import FormField from "./common/FormField";
import InputWithAction from "./common/InputWithAction";
import SelectedIcon from "./SelectedIcon";
import TemplatePicker from "./TemplatePicker";
import Icon from "./Icon";
import { isDockerCommandLocked, makeServiceFormFromDefaults, syncInstallDir } from "../utils/forms";
import { SERVICE_TEMPLATES, getServiceTemplateGroupKey, groupServiceTemplates } from "../utils/constants";
import { t } from "../i18n";

export default function CreateServiceModal({
  form,
  setForm,
  defaultsMap,
  platform,
  onClose,
  onSubmit,
  onTypeChange,
  onPickInstallDir,
}) {
  const [step, setStep] = useState("type");
  const [typeGroup, setTypeGroup] = useState(() => getServiceTemplateGroupKey(form.type));
  const [validationError, setValidationError] = useState("");
  const dockerLocked = isDockerCommandLocked(platform, form.type);
  const serviceLocked = Boolean(form.isService) && !dockerLocked;
  const templateGroups = groupServiceTemplates(SERVICE_TEMPLATES);
  const selectedTemplate = SERVICE_TEMPLATES.find((item) => item.key === form.type);
  const selectedTypeLabel = selectedTemplate?.label || form.type;
  const selectedTypeIcon = selectedTemplate?.icon || form.icon || form.type;

  function goToTypeStep() {
    setTypeGroup(getServiceTemplateGroupKey(form.type));
    setValidationError("");
    setStep("type");
  }

  function validateForm() {
    const missing = [];
    if (!form.name.trim()) missing.push(t("services.form.name"));
    if (form.type !== "docker" && !form.portsText.trim()) missing.push(t("vm.services.form.ports"));
    if (!form.path.trim()) missing.push(t("settings.defaults.installDir"));
    if (!form.startCommand.trim() && !dockerLocked && !serviceLocked) missing.push(t("settings.defaults.startCommand"));
    if (form.isService && !form.serviceName.trim()) missing.push(t("settings.defaults.serviceName"));
    return missing.length ? t("services.form.missingFields", { fields: missing.join("、") }) : "";
  }

  function handleSubmit(event) {
    event.preventDefault();
    if (step !== "details") return;
    const message = validateForm();
    if (message) {
      setValidationError(message);
      return;
    }
    setValidationError("");
    onSubmit(event);
  }

  return (
    <Modal title={t("services.menu.create")} onClose={onClose} panelClassName="service-form-panel" showClose={false}>
      <form
        id="create-service-form"
        className="modal-form-shell"
        onSubmit={handleSubmit}
        noValidate
      >
        {step === "type" ? (
          <>
            <div className="modal-form-scroll">
              <section className="form-section create-type-step">
                <h3>{t("services.form.selectType")}</h3>
                <p className="template-hint create-type-intro">{t("services.form.selectTypeIntro")}</p>
                <div className="create-type-tabs" role="tablist" aria-label={t("services.form.typeGroupAria")}>
                  {templateGroups.map((group) => (
                    <button
                      key={group.key}
                      type="button"
                      role="tab"
                      aria-selected={typeGroup === group.key}
                      className={`create-type-tab${typeGroup === group.key ? " active" : ""}`}
                      onClick={() => setTypeGroup(group.key)}
                    >
                      <span>{group.label}</span>
                      <strong>{group.items.length}</strong>
                    </button>
                  ))}
                </div>
                <TemplatePicker value={form.type} onChange={onTypeChange} groupKey={typeGroup} />
                <p className="template-hint create-type-hint">{t("services.form.templateHint", { count: SERVICE_TEMPLATES.length })}</p>
              </section>
            </div>
            <div className="form-actions modal-form-actions">
              <button type="button" className="ghost-button" onClick={onClose}>{t("common.cancel")}</button>
              <button type="button" className="primary-button" onClick={() => setStep("details")}>{t("common.next")}</button>
            </div>
          </>
        ) : (
          <>
            <div className="modal-form-scroll">
              <div className="create-selected-type">
                <span className={`service-icon compact ${selectedTypeIcon}`}>
                  <Icon type={selectedTypeIcon} className="service-icon-svg" />
                </span>
                <div className="create-selected-type-copy">
                  <span>{t("services.form.type")}</span>
                  <strong>{selectedTypeLabel}</strong>
                </div>
              </div>
              <section className="form-section">
                <h3>{t("services.form.basic")}</h3>
                <FormField label={<>{t("services.form.name")}<span className="required-mark" aria-hidden="true">*</span></>}><input type="text" value={form.name} onChange={(event) => setForm((state) => ({ ...state, name: event.target.value }))} placeholder={t("services.form.namePlaceholder")} aria-required="true" /></FormField>
                <FormField label={t("settings.defaults.icon")}><SelectedIcon type={form.icon} /></FormField>
                <FormField label={form.type === "docker" ? t("vm.services.form.ports") : <>{t("vm.services.form.ports")}<span className="required-mark" aria-hidden="true">*</span></>}><input type="text" value={form.portsText} onChange={(event) => setForm((state) => ({ ...state, portsText: event.target.value }))} placeholder={form.type === "docker" ? t("settings.defaults.portsPlaceholderDocker") : t("settings.defaults.portsPlaceholder")} aria-required={form.type !== "docker" ? "true" : undefined} /></FormField>
                <FormField label={t("vm.env.form.version")}><input type="text" value={form.version || ""} onChange={(event) => setForm((state) => ({ ...state, version: event.target.value }))} placeholder={t("services.form.versionPlaceholder")} /></FormField>
              </section>
              <section className="form-section">
                <h3>{t("services.form.startup")}</h3>
                <FormField label={<>{t("settings.defaults.installDir")}<span className="required-mark" aria-hidden="true">*</span></>}><InputWithAction><input type="text" value={form.path} onChange={(event) => setForm((state) => ({ ...state, ...syncInstallDir(event.target.value) }))} placeholder={t("services.form.installDirPlaceholder")} aria-required="true" /><button type="button" className="ghost-button input-action-button" onClick={() => onPickInstallDir(form, setForm)}>{t("settings.defaults.choose")}</button></InputWithAction></FormField>
                <FormField label={<>{t("settings.defaults.startCommand")}<span className="required-mark" aria-hidden="true">*</span></>}><input type="text" value={form.startCommand} onChange={(event) => setForm((state) => ({ ...state, startCommand: event.target.value }))} placeholder={t("services.form.startCommandPlaceholder")} aria-required="true" disabled={dockerLocked || serviceLocked} /></FormField>
                <FormField label={t("settings.defaults.statusCommand")}><input type="text" value={form.statusCommand} onChange={(event) => setForm((state) => ({ ...state, statusCommand: event.target.value }))} placeholder={t("services.form.statusCommandPlaceholder")} disabled={dockerLocked || serviceLocked} /></FormField>
                <FormField label={t("settings.defaults.stopCommand")}><textarea rows="5" value={form.stopCommand} onChange={(event) => setForm((state) => ({ ...state, stopCommand: event.target.value }))} placeholder={t("services.form.stopCommandPlaceholder")} disabled={dockerLocked || serviceLocked} /></FormField>
                {dockerLocked ? <p className="template-hint">{t("services.form.dockerLocked")}</p> : null}
                {serviceLocked ? <p className="template-hint">{t("services.form.serviceLocked")}</p> : null}
                <FormField label={t("settings.defaults.registerService")} settingsAligned>
                  <label className="settings-switch" aria-label={t("services.form.registeredAria")}>
                    <input
                      type="checkbox"
                      checked={Boolean(form.isService)}
                      onChange={(event) => setForm((state) => ({ ...state, isService: event.target.checked, serviceName: event.target.checked ? state.serviceName : "" }))}
                    />
                    <span className="settings-switch-slider" aria-hidden="true" />
                  </label>
                </FormField>
                {form.isService ? (
                  <FormField label={<>{t("settings.defaults.serviceName")}<span className="required-mark" aria-hidden="true">*</span></>}><input type="text" value={form.serviceName} onChange={(event) => setForm((state) => ({ ...state, serviceName: event.target.value }))} placeholder={t("settings.defaults.serviceNamePlaceholder")} aria-required="true" /></FormField>
                ) : null}
                {form.isService ? <p className="template-hint">{t("services.form.serviceHint")}</p> : null}
              </section>
              <section className="form-section">
                <h3>{t("services.form.other")}</h3>
                <FormField label={t("settings.defaults.args")}><input type="text" value={form.args} onChange={(event) => setForm((state) => ({ ...state, args: event.target.value }))} placeholder={t("services.form.argsPlaceholder")} /></FormField>
                <FormField label={t("settings.defaults.logFile")}><input type="text" value={form.logPath} onChange={(event) => setForm((state) => ({ ...state, logPath: event.target.value }))} placeholder={t("services.form.logPathPlaceholder")} /></FormField>
                <FormField label={t("settings.defaults.notes")}><textarea rows="3" value={form.notes} onChange={(event) => setForm((state) => ({ ...state, notes: event.target.value }))} placeholder={t("common.notesPlaceholder")} /></FormField>
              </section>
            </div>
            {validationError ? <div className="form-validation-error" role="alert">{validationError}</div> : null}
            <div className="form-actions modal-form-actions">
              <button type="button" className="ghost-button" onClick={goToTypeStep}>{t("common.back")}</button>
              <div className="modal-form-actions-end">
                <button type="button" className="ghost-button" onClick={onClose}>{t("common.cancel")}</button>
                <button type="button" className="ghost-button" onClick={() => setForm(makeServiceFormFromDefaults(defaultsMap[form.type]))}>{t("common.reset")}</button>
                <button type="submit" className="primary-button">{t("common.save")}</button>
              </div>
            </div>
          </>
        )}
      </form>
    </Modal>
  );
}
