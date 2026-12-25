import { useState } from "react";
import Modal from "./common/Modal";
import FormField from "./common/FormField";
import InputWithAction from "./common/InputWithAction";
import SelectedIcon from "./SelectedIcon";
import SelectedTemplate from "./SelectedTemplate";
import { isDockerCommandLocked, syncInstallDir, toServiceForm } from "../utils/forms";
import { statusLabel, statusTone } from "../utils/status";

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
    if (!form.name.trim()) missing.push("名称");
    if (form.type !== "docker" && !form.portsText.trim()) missing.push("端口");
    if (form.isService && !form.serviceName.trim()) missing.push("服务名称");
    return missing.length ? `请填写：${missing.join("、")}` : "";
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
    <Modal title={selectedService ? `编辑服务 - ${selectedService.name}` : "编辑服务"} onClose={onClose} panelClassName="service-form-panel" showClose={false}>
      <form id="edit-service-form" className="modal-form-shell" onSubmit={handleSubmit} noValidate>
        <div className="modal-form-scroll">
          <section className="form-section">
            <h3>服务类型</h3>
            <SelectedTemplate type={form.type} />
            <p className="template-hint">编辑时不允许修改服务类型，如需更换类型，请新建一个服务</p>
          </section>
          <section className="form-section">
            <h3>基本信息</h3>
            {selectedService ? (
              <>
                <FormField label={<>名称<span className="required-mark" aria-hidden="true">*</span></>}><input type="text" value={form.name} onChange={(event) => setForm((state) => ({ ...state, name: event.target.value }))} aria-required="true" /></FormField>
                <FormField label="图标"><SelectedIcon type={form.icon} /></FormField>
                <FormField label={form.type === "docker" ? "端口" : <>端口<span className="required-mark" aria-hidden="true">*</span></>}><input type="text" value={form.portsText} onChange={(event) => setForm((state) => ({ ...state, portsText: event.target.value }))} placeholder={form.type === "docker" ? "默认无，可按需填写" : "例如：80, 443"} aria-required={form.type !== "docker" ? "true" : undefined} /></FormField>
                <FormField label="版本"><input type="text" value={form.version || ""} onChange={(event) => setForm((state) => ({ ...state, version: event.target.value }))} placeholder="可选：例如 8.0.36" /></FormField>
                <FormField label="状态">
                  <div className="editor-status-row">
                    <span className={`status-pill ${statusTone(selectedService.status)}`}><span className="status-dot" />{statusLabel(selectedService.status)}</span>
                    <button type="button" className="mini-action" onClick={() => onToggleStatus(selectedService)}>{selectedService.status === "running" ? "停止服务" : "启动服务"}</button>
                  </div>
                </FormField>
              </>
            ) : <div className="empty-state compact">请先选择一个服务</div>}
          </section>
          {selectedService ? (
            <>
              <section className="form-section">
                <h3>启动设置</h3>
                <FormField label="安装目录"><InputWithAction><input type="text" value={form.path} onChange={(event) => setForm((state) => ({ ...state, ...syncInstallDir(event.target.value) }))} /><button type="button" className="ghost-button input-action-button" onClick={() => onPickInstallDir(form, setForm)}>选择</button></InputWithAction></FormField>
                <FormField label="启动命令"><input type="text" value={form.startCommand} onChange={(event) => setForm((state) => ({ ...state, startCommand: event.target.value }))} disabled={dockerLocked || serviceLocked} /></FormField>
                <FormField label="状态命令"><input type="text" value={form.statusCommand} onChange={(event) => setForm((state) => ({ ...state, statusCommand: event.target.value }))} disabled={dockerLocked || serviceLocked} /></FormField>
                <FormField label="停止命令"><textarea rows="5" value={form.stopCommand} onChange={(event) => setForm((state) => ({ ...state, stopCommand: event.target.value }))} disabled={dockerLocked || serviceLocked} /></FormField>
                {dockerLocked ? <p className="template-hint">Windows 下 Docker 的启动、状态和关闭命令使用系统默认指令，不能修改</p> : null}
                {serviceLocked ? <p className="template-hint">已注册为服务后，启动 / 停止 / 状态判断将由服务名称接管，这里的命令模板不会生效</p> : null}
                <FormField label="注册服务" settingsAligned>
                  <label className="settings-switch" aria-label="已注册为服务">
                    <input
                      type="checkbox"
                      checked={Boolean(form.isService)}
                      onChange={(event) => setForm((state) => ({ ...state, isService: event.target.checked, serviceName: event.target.checked ? state.serviceName : "" }))}
                    />
                    <span className="settings-switch-slider" aria-hidden="true" />
                  </label>
                </FormField>
                {form.isService ? (
                  <FormField label={<>服务名称<span className="required-mark" aria-hidden="true">*</span></>}><input type="text" value={form.serviceName} onChange={(event) => setForm((state) => ({ ...state, serviceName: event.target.value }))} aria-required="true" /></FormField>
                ) : null}
                {form.isService ? <p className="template-hint">勾选后将优先根据服务名称判断状态，并使用系统服务方式执行启停</p> : null}
              </section>
              <section className="form-section">
                <h3>其他设置</h3>
                <FormField label="启动参数"><input type="text" value={form.args} onChange={(event) => setForm((state) => ({ ...state, args: event.target.value }))} /></FormField>
                <FormField label="日志文件"><input type="text" value={form.logPath} onChange={(event) => setForm((state) => ({ ...state, logPath: event.target.value }))} /></FormField>
                <FormField label="备注"><textarea rows="3" value={form.notes} onChange={(event) => setForm((state) => ({ ...state, notes: event.target.value }))} /></FormField>
              </section>
            </>
          ) : null}
        </div>
        {validationError ? <div className="form-validation-error" role="alert">{validationError}</div> : null}
        {selectedService ? (
          <div className="form-actions modal-form-actions">
            <button type="button" className="danger-button" onClick={onDelete}>删除</button>
            <div className="editor-actions-right">
              <button type="button" className="ghost-button" onClick={handleReset}>重置</button>
              <button type="button" className="ghost-button" onClick={onClose}>取消</button>
              <button type="submit" className="primary-button">保存修改</button>
            </div>
          </div>
        ) : null}
      </form>
    </Modal>
  );
}
