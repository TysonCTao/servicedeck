import { useState } from "react";
import Modal from "./common/Modal";
import FormField from "./common/FormField";
import InputWithAction from "./common/InputWithAction";
import SelectedIcon from "./SelectedIcon";
import TemplatePicker from "./TemplatePicker";
import Icon from "./Icon";
import { isDockerCommandLocked, makeServiceFormFromDefaults, syncInstallDir } from "../utils/forms";
import { SERVICE_TEMPLATES, getServiceTemplateGroupKey, groupServiceTemplates } from "../utils/constants";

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
    if (!form.name.trim()) missing.push("名称");
    if (form.type !== "docker" && !form.portsText.trim()) missing.push("端口");
    if (!form.path.trim()) missing.push("安装目录");
    if (!form.startCommand.trim() && !dockerLocked && !serviceLocked) missing.push("启动命令");
    if (form.isService && !form.serviceName.trim()) missing.push("服务名称");
    return missing.length ? `请填写：${missing.join("、")}` : "";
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
    <Modal title="新增服务" onClose={onClose} panelClassName="service-form-panel" showClose={false}>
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
                <h3>选择服务类型</h3>
                <p className="template-hint create-type-intro">先选择服务类型，下一步再填写服务名称、安装目录和启动命令。</p>
                <div className="create-type-tabs" role="tablist" aria-label="服务类型分类">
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
                <p className="template-hint create-type-hint">已内置 {SERVICE_TEMPLATES.length} 个常用数据库、中间件与 AI 服务模板；默认命令和路径为示例，请按本机实际安装调整。</p>
              </section>
            </div>
            <div className="form-actions modal-form-actions">
              <button type="button" className="ghost-button" onClick={onClose}>取消</button>
              <button type="button" className="primary-button" onClick={() => setStep("details")}>下一步</button>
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
                  <span>服务类型</span>
                  <strong>{selectedTypeLabel}</strong>
                </div>
              </div>
              <section className="form-section">
                <h3>基本信息</h3>
                <FormField label={<>名称<span className="required-mark" aria-hidden="true">*</span></>}><input type="text" value={form.name} onChange={(event) => setForm((state) => ({ ...state, name: event.target.value }))} placeholder="请输入服务名称" aria-required="true" /></FormField>
                <FormField label="图标"><SelectedIcon type={form.icon} /></FormField>
                <FormField label={form.type === "docker" ? "端口" : <>端口<span className="required-mark" aria-hidden="true">*</span></>}><input type="text" value={form.portsText} onChange={(event) => setForm((state) => ({ ...state, portsText: event.target.value }))} placeholder={form.type === "docker" ? "默认无，可按需填写" : "例如：80, 443"} aria-required={form.type !== "docker" ? "true" : undefined} /></FormField>
                <FormField label="版本"><input type="text" value={form.version || ""} onChange={(event) => setForm((state) => ({ ...state, version: event.target.value }))} placeholder="可选：例如 8.0.36" /></FormField>
              </section>
              <section className="form-section">
                <h3>启动设置</h3>
                <FormField label={<>安装目录<span className="required-mark" aria-hidden="true">*</span></>}><InputWithAction><input type="text" value={form.path} onChange={(event) => setForm((state) => ({ ...state, ...syncInstallDir(event.target.value) }))} placeholder="请选择安装目录" aria-required="true" /><button type="button" className="ghost-button input-action-button" onClick={() => onPickInstallDir(form, setForm)}>选择</button></InputWithAction></FormField>
                <FormField label={<>启动命令<span className="required-mark" aria-hidden="true">*</span></>}><input type="text" value={form.startCommand} onChange={(event) => setForm((state) => ({ ...state, startCommand: event.target.value }))} placeholder="例如：nginx.exe" aria-required="true" disabled={dockerLocked || serviceLocked} /></FormField>
                <FormField label="状态命令"><input type="text" value={form.statusCommand} onChange={(event) => setForm((state) => ({ ...state, statusCommand: event.target.value }))} placeholder="例如：nginx -t" disabled={dockerLocked || serviceLocked} /></FormField>
                <FormField label="停止命令"><textarea rows="5" value={form.stopCommand} onChange={(event) => setForm((state) => ({ ...state, stopCommand: event.target.value }))} placeholder="例如：nginx -s stop" disabled={dockerLocked || serviceLocked} /></FormField>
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
                  <FormField label={<>服务名称<span className="required-mark" aria-hidden="true">*</span></>}><input type="text" value={form.serviceName} onChange={(event) => setForm((state) => ({ ...state, serviceName: event.target.value }))} placeholder="例如：nginx" aria-required="true" /></FormField>
                ) : null}
                {form.isService ? <p className="template-hint">勾选后将优先根据服务名称判断状态，并使用系统服务方式执行启停</p> : null}
              </section>
              <section className="form-section">
                <h3>其他设置</h3>
                <FormField label="启动参数"><input type="text" value={form.args} onChange={(event) => setForm((state) => ({ ...state, args: event.target.value }))} placeholder="可选：额外启动参数" /></FormField>
                <FormField label="日志文件"><input type="text" value={form.logPath} onChange={(event) => setForm((state) => ({ ...state, logPath: event.target.value }))} placeholder="例如：logs/error.log" /></FormField>
                <FormField label="备注"><textarea rows="3" value={form.notes} onChange={(event) => setForm((state) => ({ ...state, notes: event.target.value }))} placeholder="可选：补充说明" /></FormField>
              </section>
            </div>
            {validationError ? <div className="form-validation-error" role="alert">{validationError}</div> : null}
            <div className="form-actions modal-form-actions">
              <button type="button" className="ghost-button" onClick={goToTypeStep}>上一步</button>
              <div className="modal-form-actions-end">
                <button type="button" className="ghost-button" onClick={onClose}>取消</button>
                <button type="button" className="ghost-button" onClick={() => setForm(makeServiceFormFromDefaults(defaultsMap[form.type]))}>重置</button>
                <button type="submit" className="primary-button">保存</button>
              </div>
            </div>
          </>
        )}
      </form>
    </Modal>
  );
}
