import { useState } from "react";
import Modal from "./common/Modal";
import FormField from "./common/FormField";
import InputWithAction from "./common/InputWithAction";
import SelectedIcon from "./SelectedIcon";
import SelectedTemplate from "./SelectedTemplate";
import { isDockerCommandLocked, syncInstallDir, toServiceForm } from "../utils/forms";
import { statusLabel, statusTone } from "../utils/status";
import { t } from "../i18n";

export default function EditServiceModal({
  form,
  setForm,
  selectedService,
  platform,
  onClose,
  onSubmit,
  onDelete,
  onToggleStatus,
  onPickInstallDir,
}) {
  const dockerLocked = isDockerCommandLocked(platform, form.type);
  const serviceLocked = Boolean(form.isService) && !dockerLocked;
  const [validationError, setValidationError] = useState("");

  function validateForm() {
    const missing = [];
    if (!form.name.trim()) missing.push(t("services.form.name"));
    if (form.type !== "docker" && !form.portsText.trim()) missing.push(t("vm.services.form.ports"));
    if (form.isService && !form.serviceName.trim()) missing.push(t("settings.defaults.serviceName"));
    return missing.length ? t("services.form.missingFields", { fields: missing.join("、") }) : "";
  }

  function handleSubmit(event) {
    event.preventDefault();
    if (!selectedService) return;
    const message = validateForm();
    if (message) {
      setValidationError(message);
      return;
    }
    setValidationError("");
    onSubmit(event);
  }

  function handleReset() {
    setValidationError("");
    setForm(toServiceForm(selectedService));
  }

  return (
    <Modal title={selectedService ? t("services.form.editTitle", { name: selectedService.name }) : t("services.form.edit")} onClose={onClose} panelClassName="service-form-panel" showClose={false}>
      <form id="edit-service-form" className="modal-form-shell" onSubmit={handleSubmit} noValidate>
        <div className="modal-form-scroll">
          <section className="form-section">
            <h3>{t("services.form.type")}</h3>
            <SelectedTemplate type={form.type} />
            <p className="template-hint">{t("services.form.editTypeLocked")}</p>
          </section>
          <section className="form-section">
            <h3>{t("services.form.basic")}</h3>
            {selectedService ? (
              <>
                <FormField label={<>{t("services.form.name")}<span className="required-mark" aria-hidden="true">*</span></>}><input type="text" value={form.name} onChange={(event) => setForm((state) => ({ ...state, name: event.target.value }))} aria-required="true" /></FormField>
                <FormField label={t("settings.defaults.icon")}><SelectedIcon type={form.icon} /></FormField>
                <FormField label={form.type === "docker" ? t("vm.services.form.ports") : <>{t("vm.services.form.ports")}<span className="required-mark" aria-hidden="true">*</span></>}><input type="text" value={form.portsText} onChange={(event) => setForm((state) => ({ ...state, portsText: event.target.value }))} placeholder={form.type === "docker" ? t("settings.defaults.portsPlaceholderDocker") : t("settings.defaults.portsPlaceholder")} aria-required={form.type !== "docker" ? "true" : undefined} /></FormField>
                <FormField label={t("vm.env.form.version")}><input type="text" value={form.version || ""} onChange={(event) => setForm((state) => ({ ...state, version: event.target.value }))} placeholder={t("services.form.versionPlaceholder")} /></FormField>
                <FormField label={t("services.form.status")}>
                  <div className="editor-status-row">
                    <span className={`status-pill ${statusTone(selectedService.status)}`}><span className="status-dot" />{statusLabel(selectedService.status)}</span>
                    <button type="button" className="mini-action" onClick={() => onToggleStatus(selectedService)}>{selectedService.status === "running" ? t("services.action.stopService") : t("services.action.startService")}</button>
                  </div>
                </FormField>
              </>
            ) : <div className="empty-state compact">{t("services.form.selectServiceFirst")}</div>}
          </section>
          {selectedService ? (
            <>
              <section className="form-section">
                <h3>{t("services.form.startup")}</h3>
                <FormField label={t("settings.defaults.installDir")}><InputWithAction><input type="text" value={form.path} onChange={(event) => setForm((state) => ({ ...state, ...syncInstallDir(event.target.value) }))} /><button type="button" className="ghost-button input-action-button" onClick={() => onPickInstallDir(form, setForm)}>{t("settings.defaults.choose")}</button></InputWithAction></FormField>
                <FormField label={t("settings.defaults.startCommand")}><input type="text" value={form.startCommand} onChange={(event) => setForm((state) => ({ ...state, startCommand: event.target.value }))} disabled={dockerLocked || serviceLocked} /></FormField>
                <FormField label={t("settings.defaults.statusCommand")}><input type="text" value={form.statusCommand} onChange={(event) => setForm((state) => ({ ...state, statusCommand: event.target.value }))} disabled={dockerLocked || serviceLocked} /></FormField>
                <FormField label={t("settings.defaults.stopCommand")}><textarea rows="5" value={form.stopCommand} onChange={(event) => setForm((state) => ({ ...state, stopCommand: event.target.value }))} disabled={dockerLocked || serviceLocked} /></FormField>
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
                  <FormField label={<>{t("settings.defaults.serviceName")}<span className="required-mark" aria-hidden="true">*</span></>}><input type="text" value={form.serviceName} onChange={(event) => setForm((state) => ({ ...state, serviceName: event.target.value }))} aria-required="true" /></FormField>
                ) : null}
                {form.isService ? <p className="template-hint">{t("services.form.serviceHint")}</p> : null}
              </section>
              <section className="form-section">
                <h3>{t("services.form.other")}</h3>
                <FormField label={t("settings.defaults.args")}><input type="text" value={form.args} onChange={(event) => setForm((state) => ({ ...state, args: event.target.value }))} /></FormField>
                <FormField label={t("settings.defaults.logFile")}><input type="text" value={form.logPath} onChange={(event) => setForm((state) => ({ ...state, logPath: event.target.value }))} /></FormField>
                <FormField label={t("settings.defaults.notes")}><textarea rows="3" value={form.notes} onChange={(event) => setForm((state) => ({ ...state, notes: event.target.value }))} /></FormField>
              </section>
            </>
          ) : null}
        </div>
        {validationError ? <div className="form-validation-error" role="alert">{validationError}</div> : null}
        {selectedService ? (
          <div className="form-actions modal-form-actions">
            <button type="button" className="danger-button" onClick={onDelete}>{t("common.delete")}</button>
            <div className="editor-actions-right">
              <button type="button" className="ghost-button" onClick={handleReset}>{t("common.reset")}</button>
              <button type="button" className="ghost-button" onClick={onClose}>{t("common.cancel")}</button>
              <button type="submit" className="primary-button">{t("services.form.saveChanges")}</button>
            </div>
          </div>
        ) : null}
      </form>
    </Modal>
  );
}
