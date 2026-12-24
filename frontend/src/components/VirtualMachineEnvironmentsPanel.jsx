import { useMemo, useState } from "react";
import Icon from "./Icon";
import Modal from "./common/Modal";
import FormField from "./common/FormField";
import Select from "./common/Select";
import { ENVIRONMENT_TYPES } from "../utils/constants";
import { getEnvironmentIconType } from "../utils/environmentIcons";
import {
  deleteVirtualMachineEnvironment,
  saveVirtualMachineEnvironment,
  scanVirtualMachineEnvironments,
} from "../api/backend";

function environmentFormFromItem(item) {
  return {
    id: item?.id || "",
    name: item?.name || "",
    type: item?.type || "git",
    version: item?.version || "",
    executable: item?.executable || "",
    installPath: item?.installPath || "",
    notes: item?.notes || "",
  };
}

const ENVIRONMENT_ORDER = new Map(ENVIRONMENT_TYPES.map((item, index) => [item.key, index]));
const ENVIRONMENT_LABEL = new Map(ENVIRONMENT_TYPES.map((item) => [item.key, item.label]));

export default function VirtualMachineEnvironmentsPanel({ machine, onMachineChange, onNotice }) {
  const [detecting, setDetecting] = useState(false);
  const [error, setError] = useState("");
  const [formState, setFormState] = useState({ open: false, item: null, busy: false, error: "" });
  const [form, setForm] = useState(() => environmentFormFromItem(null));
  const [deleteItem, setDeleteItem] = useState(null);
  const [deleteBusy, setDeleteBusy] = useState(false);

  const environments = machine?.environments || [];
  const sorted = useMemo(() => {
    return [...environments].sort((left, right) => {
      const leftOrder = ENVIRONMENT_ORDER.get(left.type) ?? ENVIRONMENT_TYPES.length;
      const rightOrder = ENVIRONMENT_ORDER.get(right.type) ?? ENVIRONMENT_TYPES.length;
      if (leftOrder !== rightOrder) return leftOrder - rightOrder;
      return String(left.name || "").localeCompare(String(right.name || ""), "zh-CN");
    });
  }, [environments]);

  function changeMachine(updated) {
    if (updated) onMachineChange?.(updated);
  }

  async function handleDetect() {
    setDetecting(true);
    setError("");
    try {
      const updated = await scanVirtualMachineEnvironments(machine.id);
      changeMachine(updated);
      onNotice?.("环境检测完成");
    } catch (detectError) {
      setError(detectError?.message || "检测服务器环境失败");
    } finally {
      setDetecting(false);
    }
  }

  function openCreateForm() {
    setForm(environmentFormFromItem(null));
    setFormState({ open: true, item: null, busy: false, error: "" });
  }

  function openEditForm(item) {
    setForm(environmentFormFromItem(item));
    setFormState({ open: true, item, busy: false, error: "" });
  }

  async function handleSave(event) {
    event.preventDefault();
    if (!form.executable.trim()) {
      setFormState((current) => ({ ...current, error: "请填写可执行文件路径" }));
      return;
    }
    setFormState((current) => ({ ...current, busy: true, error: "" }));
    try {
      const updated = await saveVirtualMachineEnvironment(machine.id, form);
      changeMachine(updated);
      setFormState({ open: false, item: null, busy: false, error: "" });
      onNotice?.(form.id ? "环境已更新" : "环境已添加");
    } catch (saveError) {
      setFormState((current) => ({ ...current, busy: false, error: saveError?.message || "保存环境失败" }));
    }
  }

  async function confirmDelete() {
    if (!deleteItem) return;
    setDeleteBusy(true);
    try {
      const updated = await deleteVirtualMachineEnvironment(machine.id, deleteItem.id);
      changeMachine(updated);
      onNotice?.(`已删除 ${deleteItem.name}`);
      setDeleteItem(null);
    } catch (deleteError) {
      setError(deleteError?.message || "删除环境失败");
    } finally {
      setDeleteBusy(false);
    }
  }

  return (
    <div className="vm-panel">
      <div className="vm-panel-toolbar">
        <div>
          <strong>环境</strong>
          <span className="vm-panel-meta">
            {environments.length} 个环境{machine?.environmentLastScannedAt ? ` · 上次检测 ${machine.environmentLastScannedAt}` : ""} · 自动检测与手动添加
          </span>
        </div>
        <div className="vm-panel-actions">
          <button
            type="button"
            className={`toolbar-icon-button${detecting ? " refreshing" : ""}`}
            onClick={() => { void handleDetect(); }}
            disabled={detecting}
            aria-label="刷新"
            data-tooltip="刷新"
          >
            <Icon type="refresh" className="button-icon" />
          </button>
          <button
            type="button"
            className="toolbar-icon-button"
            onClick={openCreateForm}
            aria-label="新增"
            data-tooltip="新增"
          >
            <Icon type="plus" className="button-icon" />
          </button>
        </div>
      </div>

      {error ? <div className="vm-error" role="alert">{error}</div> : null}

      {sorted.length === 0 ? (
        <div className="vm-empty">
          <strong>还没有环境信息</strong>
          <p>点击右上角的检测按钮，通过 SSH / WinRM 扫描服务器内的 Git、Node.js、Python 等工具链；也可以点击 + 手动登记一个远程环境。</p>
        </div>
      ) : (
        <div className="vm-env-grid">
          {sorted.map((item) => {
            const manual = item.source === "manual";
            const iconType = getEnvironmentIconType(item);
            return (
              <article key={item.id} className={`vm-env-card${manual ? " manual" : ""}`}>
                <div className="vm-env-main">
                  <span className={`environment-card-icon ${item.type}`}>
                    <Icon type={iconType} className="environment-tool-icon" />
                  </span>
                  <div className="vm-env-copy">
                    <div className="vm-env-title-row">
                      <strong>{item.name || ENVIRONMENT_LABEL.get(item.type) || "未命名环境"}</strong>
                      <span className="vm-env-version">{item.version || "版本未知"}</span>
                    </div>
                    <span className="vm-env-source">{manual ? "手动添加" : "自动检测"}</span>
                    <span className="vm-env-path" title={item.executable || undefined}>{item.executable || "—"}</span>
                    {item.installPath ? <span className="vm-env-path" title={item.installPath}>目录：{item.installPath}</span> : null}
                  </div>
                </div>
                {manual ? (
                  <div className="vm-service-actions">
                    <button type="button" className="mini-action" onClick={() => openEditForm(item)}>编辑</button>
                    <button type="button" className="mini-action" onClick={() => setDeleteItem(item)}>删除</button>
                  </div>
                ) : null}
              </article>
            );
          })}
        </div>
      )}

      {formState.open ? (
        <Modal title={formState.item ? `编辑服务器环境 · ${formState.item.name}` : "手动添加服务器环境"} onClose={() => !formState.busy && setFormState((current) => ({ ...current, open: false }))} wide>
          <form className="vm-form" onSubmit={handleSave} noValidate>
            <div className="vm-form-scroll">
              <section className="form-section">
                <h3>环境信息</h3>
                <p className="vm-form-hint">路径填写虚机内的路径（例如 /usr/bin/python3 或 C:\Program Files\nodejs\node.exe），不会在本机验证文件。</p>
                <FormField label="名称">
                  <input type="text" value={form.name} onChange={(event) => setForm((state) => ({ ...state, name: event.target.value }))} placeholder="留空则使用类型名称" />
                </FormField>
                <FormField label="类型">
                  <Select value={form.type} onChange={(event) => setForm((state) => ({ ...state, type: event.target.value }))}>
                    {ENVIRONMENT_TYPES.map((item) => <option key={item.key} value={item.key}>{item.label}</option>)}
                  </Select>
                </FormField>
                <FormField label="版本">
                  <input type="text" value={form.version} onChange={(event) => setForm((state) => ({ ...state, version: event.target.value }))} placeholder="例如：3.12.4" />
                </FormField>
                <FormField label={<>可执行文件路径<span className="required-mark" aria-hidden="true">*</span></>}>
                  <input type="text" value={form.executable} onChange={(event) => setForm((state) => ({ ...state, executable: event.target.value }))} placeholder="虚机内路径" aria-required="true" />
                </FormField>
                <FormField label="安装目录">
                  <input type="text" value={form.installPath} onChange={(event) => setForm((state) => ({ ...state, installPath: event.target.value }))} placeholder="可选" />
                </FormField>
                <FormField label="备注">
                  <textarea rows="2" value={form.notes} onChange={(event) => setForm((state) => ({ ...state, notes: event.target.value }))} placeholder="可选" />
                </FormField>
              </section>
            </div>
            {formState.error ? <div className="vm-error" role="alert">{formState.error}</div> : null}
            <div className="form-actions modal-form-actions">
              <button type="button" className="ghost-button" onClick={() => setFormState((current) => ({ ...current, open: false }))} disabled={formState.busy}>取消</button>
              <button type="submit" className="primary-button" disabled={formState.busy}>{formState.busy ? "保存中..." : "保存"}</button>
            </div>
          </form>
        </Modal>
      ) : null}

      {deleteItem ? (
        <Modal title="删除服务器环境" onClose={() => !deleteBusy && setDeleteItem(null)} showClose={false}>
          <div className="confirm-dialog-body">
            <p>确定要删除手动添加的环境 <strong>{deleteItem.name}</strong> 吗？删除后无法恢复。</p>
          </div>
          <div className="form-actions modal-form-actions">
            <button type="button" className="ghost-button" onClick={() => setDeleteItem(null)} disabled={deleteBusy}>取消</button>
            <button type="button" className="danger-button" onClick={() => { void confirmDelete(); }} disabled={deleteBusy}>{deleteBusy ? "删除中..." : "确认删除"}</button>
          </div>
        </Modal>
      ) : null}
    </div>
  );
}
