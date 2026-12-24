import { useState } from "react";
import Modal from "./common/Modal";
import FormField from "./common/FormField";
import InputWithAction from "./common/InputWithAction";
import Icon from "./Icon";
import { chooseEnvironmentExecutable, createEnvironment, updateEnvironment } from "../api/backend";
import { ENVIRONMENT_TYPES } from "../utils/constants";

const DEFAULT_ENVIRONMENT_NAMES = new Set([
  ...ENVIRONMENT_TYPES.map((item) => item.label),
  "Java JDK",
  "Java JRE",
]);

function environmentTypeLabel(type) {
  return ENVIRONMENT_TYPES.find((item) => item.key === type)?.label || "其他";
}

export default function EnvironmentFormModal({ entry, onClose, onSaved }) {
  const editing = Boolean(entry?.id);
  const initialType = entry?.type || "git";
  const [form, setForm] = useState({
    id: entry?.id || "",
    name: entry?.name || environmentTypeLabel(initialType),
    type: initialType,
    version: entry?.version || "",
    executable: entry?.executable || "",
    installPath: entry?.installPath || "",
    notes: entry?.notes || "",
  });
  const [saving, setSaving] = useState(false);
  const [picking, setPicking] = useState(false);
  const [error, setError] = useState("");

  function changeType(nextType) {
    const nextLabel = environmentTypeLabel(nextType);
    setForm((current) => {
      const currentName = current.name.trim();
      const shouldRename = currentName === "" || DEFAULT_ENVIRONMENT_NAMES.has(currentName);
      return {
        ...current,
        type: nextType,
        name: shouldRename ? nextLabel : current.name,
      };
    });
  }

  async function pickExecutable() {
    setPicking(true);
    setError("");
    try {
      const selected = await chooseEnvironmentExecutable(form.executable);
      if (selected) {
        setForm((current) => ({ ...current, executable: selected }));
      }
    } catch (pickError) {
      setError(pickError.message || "选择可执行文件失败");
    } finally {
      setPicking(false);
    }
  }

  async function handleSubmit(event) {
    event.preventDefault();
    if (!form.name.trim()) {
      setError("请填写名称");
      return;
    }
    if (!form.executable.trim()) {
      setError("请填写可执行文件路径");
      return;
    }
    setSaving(true);
    setError("");
    try {
      const payload = {
        id: form.id,
        name: form.name,
        type: form.type,
        version: form.version,
        executable: form.executable,
        installPath: form.installPath,
        notes: form.notes,
      };
      const next = editing ? await updateEnvironment(payload) : await createEnvironment(payload);
      onSaved?.(next);
    } catch (submitError) {
      setError(submitError.message || "保存环境失败");
    } finally {
      setSaving(false);
    }
  }

  return (
    <Modal title={editing ? "编辑环境" : "手动添加环境"} onClose={onClose} panelClassName="environment-form-panel" showClose={false}>
      <form className="modal-form-shell" onSubmit={handleSubmit} noValidate>
        <div className="modal-form-scroll">
          <section className="form-section">
            {error ? <div className="environment-error" role="alert">{error}</div> : null}
            <FormField label={<>名称<span className="required-mark" aria-hidden="true">*</span></>}>
              <input
                type="text"
                value={form.name}
                onChange={(event) => setForm((current) => ({ ...current, name: event.target.value }))}
                placeholder="例如：本地 Git"
                aria-required="true"
              />
            </FormField>
            <FormField label="类型 *">
              <div className="environment-type-picker" role="radiogroup" aria-label="环境类型">
                {ENVIRONMENT_TYPES.map((type) => (
                  <button
                    key={type.key}
                    type="button"
                    role="radio"
                    aria-checked={form.type === type.key}
                    className={`environment-type-option ${form.type === type.key ? "active" : ""}`}
                    onClick={() => changeType(type.key)}
                  >
                    <Icon type={type.icon} className="environment-type-icon" />
                    <span>{type.label}</span>
                  </button>
                ))}
              </div>
            </FormField>
            <FormField label="版本">
              <input
                type="text"
                value={form.version}
                onChange={(event) => setForm((current) => ({ ...current, version: event.target.value }))}
                placeholder="例如：3.12.4，留空会尝试自动检测"
              />
            </FormField>
            <FormField label={<>可执行文件<span className="required-mark" aria-hidden="true">*</span></>}>
              <InputWithAction>
                <input
                  type="text"
                  value={form.executable}
                  onChange={(event) => setForm((current) => ({ ...current, executable: event.target.value }))}
                  placeholder="例如：C:\Program Files\Git\cmd\git.exe"
                  aria-required="true"
                />
                <button type="button" className="ghost-button input-action-button" onClick={pickExecutable} disabled={picking}>
                  {picking ? "选择中..." : "选择"}
                </button>
              </InputWithAction>
            </FormField>
            <FormField label="安装目录">
              <input
                type="text"
                value={form.installPath}
                onChange={(event) => setForm((current) => ({ ...current, installPath: event.target.value }))}
                placeholder="留空则根据可执行文件推断"
              />
            </FormField>
            <FormField label="备注">
              <textarea
                rows="3"
                value={form.notes}
                onChange={(event) => setForm((current) => ({ ...current, notes: event.target.value }))}
                placeholder="可选：补充说明"
              />
            </FormField>
            <p className="environment-form-hint">
              版本为空时，仅会对 Git、Node.js、Python、Java 的已知可执行文件尝试读取版本；这里只登记信息，不修改系统 PATH 或 JAVA_HOME。
            </p>
          </section>
        </div>
        <div className="form-actions modal-form-actions">
          <button type="button" className="ghost-button" onClick={onClose} disabled={saving}>取消</button>
          <button type="submit" className="primary-button" disabled={saving}>{saving ? "保存中..." : "保存"}</button>
        </div>
      </form>
    </Modal>
  );
}
