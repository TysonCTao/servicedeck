import { useMemo, useState } from "react";
import Icon from "./Icon";
import Modal from "./common/Modal";
import FormField from "./common/FormField";
import Select from "./common/Select";
import { SERVICE_TEMPLATES } from "../utils/constants";
import { serviceStatusView } from "../utils/status";
import {
  deleteVirtualMachineService,
  saveVirtualMachineService,
  saveVirtualMachineServiceFromCandidate,
  scanVirtualMachineServices,
  virtualMachineServiceAction,
} from "../api/backend";

function serviceFormFromItem(item) {
  return {
    id: item?.id || "",
    name: item?.name || "",
    type: item?.type || "nginx",
    portsText: Array.isArray(item?.ports) ? item.ports.join(", ") : "",
    startCommand: item?.startCommand || "",
    statusCommand: item?.statusCommand || "",
    stopCommand: item?.stopCommand || "",
    workingDir: item?.workingDir || "",
    notes: item?.notes || "",
  };
}

function parsePortsText(value) {
  return String(value || "")
    .split(/[\s,，;；]+/)
    .map((item) => item.trim())
    .filter(Boolean);
}

function serviceTypeOptions() {
  return SERVICE_TEMPLATES.map((item) => ({ value: item.key, label: item.label, icon: item.icon }));
}

export default function VirtualMachineServicesPanel({ machine, onMachineChange, onNotice }) {
  const [error, setError] = useState("");
  const [busyId, setBusyId] = useState("");
  const [scanState, setScanState] = useState({ open: false, loading: false, error: "", items: [], adding: "" });
  const [formState, setFormState] = useState({ open: false, item: null, busy: false, error: "" });
  const [form, setForm] = useState(() => serviceFormFromItem(null));
  const [deleteItem, setDeleteItem] = useState(null);
  const [deleteBusy, setDeleteBusy] = useState(false);

  const services = machine?.services || [];
  const options = useMemo(serviceTypeOptions, []);

  function changeMachine(updated) {
    if (updated) onMachineChange?.(updated);
  }

  function handleTypeChange(nextType) {
    const option = options.find((item) => item.value === nextType);
    if (!form.name) {
      setForm((current) => ({ ...current, type: nextType, name: option?.label || nextType }));
      return;
    }
    setForm((current) => ({ ...current, type: nextType }));
  }

  function openCreateForm() {
    const guestOS = machine?.guestOS;
    const defaultType = guestOS === "windows" ? "generic" : "nginx";
    setForm(serviceFormFromItem({ type: defaultType }));
    setFormState({ open: true, item: null, busy: false, error: "" });
  }

  function openEditForm(item) {
    setForm(serviceFormFromItem(item));
    setFormState({ open: true, item, busy: false, error: "" });
  }

  async function handleSaveService(event) {
    event.preventDefault();
    if (!form.name.trim()) {
      setFormState((current) => ({ ...current, error: "请填写服务名称" }));
      return;
    }
    setFormState((current) => ({ ...current, busy: true, error: "" }));
    try {
      const input = {
        id: form.id,
        name: form.name,
        type: form.type,
        icon: form.type,
        ports: parsePortsText(form.portsText),
        startCommand: form.startCommand,
        statusCommand: form.statusCommand,
        stopCommand: form.stopCommand,
        workingDir: form.workingDir,
        notes: form.notes,
      };
      const updated = await saveVirtualMachineService(machine.id, input);
      changeMachine(updated);
      setFormState({ open: false, item: null, busy: false, error: "" });
      onNotice?.(form.id ? "服务已更新" : "服务已添加");
      setError("");
    } catch (saveError) {
      setFormState((current) => ({ ...current, busy: false, error: saveError?.message || "保存服务失败" }));
    }
  }

  async function runAction(item, action) {
    setBusyId(item.id);
    setError("");
    try {
      const updated = await virtualMachineServiceAction(machine.id, item.id, action);
      changeMachine(updated);
    } catch (actionError) {
      setError(actionError?.message || "远程服务操作失败");
    } finally {
      setBusyId("");
    }
  }

  async function openScan() {
    setScanState({ open: true, loading: true, error: "", items: [], adding: "" });
    try {
      const items = await scanVirtualMachineServices(machine.id);
      setScanState({ open: true, loading: false, error: "", items: Array.isArray(items) ? items : [], adding: "" });
    } catch (scanError) {
      setScanState({ open: true, loading: false, error: scanError?.message || "扫描远程服务失败", items: [], adding: "" });
    }
  }

  async function rescan() {
    setScanState((current) => ({ ...current, loading: true, error: "" }));
    try {
      const items = await scanVirtualMachineServices(machine.id);
      setScanState((current) => ({ ...current, loading: false, error: "", items: Array.isArray(items) ? items : [] }));
    } catch (scanError) {
      setScanState((current) => ({ ...current, loading: false, error: scanError?.message || "扫描远程服务失败" }));
    }
  }

  async function addCandidate(candidate) {
    const key = `${candidate.source || ""}|${candidate.sourceRef || ""}`;
    setScanState((current) => ({ ...current, adding: key }));
    try {
      const updated = await saveVirtualMachineServiceFromCandidate(machine.id, candidate);
      changeMachine(updated);
      setScanState((current) => ({
        ...current,
        adding: "",
        items: current.items.map((item) => (
          `${item.source || ""}|${item.sourceRef || ""}` === key ? { ...item, added: true } : item
        )),
      }));
      onNotice?.(`已添加 ${candidate.name}`);
    } catch (addError) {
      setScanState((current) => ({ ...current, adding: "", error: addError?.message || "添加服务失败" }));
    }
  }

  async function confirmDelete() {
    if (!deleteItem) return;
    setDeleteBusy(true);
    try {
      const updated = await deleteVirtualMachineService(machine.id, deleteItem.id);
      changeMachine(updated);
      setDeleteItem(null);
      onNotice?.(`已删除 ${deleteItem.name}`);
    } catch (deleteError) {
      setError(deleteError?.message || "删除服务失败");
    } finally {
      setDeleteBusy(false);
    }
  }

  return (
    <div className="vm-panel">
      <div className="vm-panel-toolbar">
        <div>
          <strong>服务</strong>
          <span className="vm-panel-meta">{services.length} 个服务 · 通过 SSH / WinRM 管理，不读取远程日志文件</span>
        </div>
        <div className="vm-panel-actions">
          <button
            type="button"
            className="toolbar-icon-button"
            onClick={openScan}
            aria-label="扫描"
            data-tooltip="扫描"
          >
            <Icon type="scan" className="button-icon" />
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

      {services.length === 0 ? (
        <div className="vm-empty">
          <strong>这台服务器还没有纳管服务</strong>
          <p>先配置好连接信息，再点击右上角的扫描按钮扫描 systemd / Windows 服务 / Docker 容器，或点击 + 手动新增一个服务。</p>
        </div>
      ) : (
        <div className="vm-service-list">
          {services.map((item) => {
            const view = serviceStatusView(item);
            const isUnknown = !view.confirmed;
            const canStop = item.status === "running" || item.status === "starting";
            const primaryAction = isUnknown ? "refresh" : canStop ? "stop" : "start";
            const primaryLabel = isUnknown ? "检查状态" : canStop ? "停止" : "启动";
            return (
              <article key={item.id} className="vm-service-card">
                <div className="vm-service-main">
                  <span className={`service-icon compact ${item.icon || item.type}`}>
                    <Icon type={item.icon || item.type} className="service-icon-svg" />
                  </span>
                  <div className="vm-service-copy">
                    <div className="vm-service-title-row">
                      <strong>{item.name}</strong>
                      <span className={`status-pill ${view.tone}`} title={view.error || undefined}>
                        <span className="status-dot" />
                        {view.label}
                      </span>
                    </div>
                    <span className="vm-service-meta">
                      {(item.type || "generic").toUpperCase()}
                      {item.ports?.length ? ` · 端口 ${item.ports.join(", ")}` : ""}
                      {item.source ? ` · ${item.source}` : ""}
                    </span>
                    {view.error ? <span className="vm-service-error" title={view.error}>{view.error}</span> : null}
                  </div>
                </div>
                <div className="vm-service-actions">
                  <button
                    type="button"
                    className={`mini-action ${canStop && !isUnknown ? "danger" : ""}`}
                    disabled={busyId === item.id}
                    onClick={() => { void runAction(item, primaryAction); }}
                  >
                    {busyId === item.id ? "执行中..." : primaryLabel}
                  </button>
                  <button type="button" className="mini-action" disabled={busyId === item.id} onClick={() => { void runAction(item, "refresh"); }}>
                    刷新
                  </button>
                  <button type="button" className="mini-action" onClick={() => openEditForm(item)}>编辑</button>
                  <button type="button" className="mini-action" onClick={() => setDeleteItem(item)}>删除</button>
                </div>
              </article>
            );
          })}
        </div>
      )}

      {scanState.open ? (
        <Modal
          title={`扫描 ${machine.name} 的服务`}
          onClose={() => setScanState((current) => ({ ...current, open: false }))}
          wide
          centered
          headerActions={(
            <button type="button" className="ghost-button small-button" onClick={() => { void rescan(); }} disabled={scanState.loading}>
              <Icon type="refresh" className="button-icon" />
              <span>重新扫描</span>
            </button>
          )}
        >
          <div className="vm-scan-panel">
            {scanState.error ? <div className="vm-error" role="alert">{scanState.error}</div> : null}
            {scanState.loading ? <div className="vm-empty"><strong>正在扫描...</strong><p>正在读取 systemd / Windows 服务和 Docker 容器。</p></div> : null}
            {!scanState.loading && scanState.items.length === 0 ? (
              <div className="vm-empty"><strong>没有发现可纳管服务</strong><p>请确认账号权限、系统服务和 Docker 状态，或关闭后手动新增服务。</p></div>
            ) : null}
            {!scanState.loading && scanState.items.length ? (
              <div className="vm-scan-list">
                {scanState.items.map((item) => {
                  const key = `${item.source || ""}|${item.sourceRef || ""}`;
                  return (
                    <div key={key} className="vm-scan-row">
                      <div className="vm-scan-main">
                        <strong>{item.name}</strong>
                        <span>{item.type?.toUpperCase() || "GENERIC"} · {item.sourceRef || item.serviceName || ""} · {item.status || item.state || "unknown"}</span>
                      </div>
                      <button
                        type="button"
                        className={item.added ? "ghost-button small-button" : "primary-button small-button"}
                        disabled={item.added || scanState.adding === key}
                        onClick={() => { void addCandidate(item); }}
                      >
                        {item.added ? "已添加" : scanState.adding === key ? "添加中..." : "添加"}
                      </button>
                    </div>
                  );
                })}
              </div>
            ) : null}
          </div>
        </Modal>
      ) : null}

      {formState.open ? (
        <Modal title={formState.item ? `编辑服务 · ${formState.item.name}` : "新增服务器服务"} onClose={() => !formState.busy && setFormState((current) => ({ ...current, open: false }))} wide>
          <form className="vm-form" onSubmit={handleSaveService} noValidate>
            <div className="vm-form-scroll">
              <section className="form-section">
                <h3>基本信息</h3>
                <FormField label={<>名称<span className="required-mark" aria-hidden="true">*</span></>}>
                  <input type="text" value={form.name} onChange={(event) => setForm((state) => ({ ...state, name: event.target.value }))} placeholder="例如：Nginx / MySQL" aria-required="true" />
                </FormField>
                <FormField label="服务类型">
                  <Select value={form.type} onChange={(event) => handleTypeChange(event.target.value)}>
                    {options.map((option) => <option key={option.value} value={option.value}>{option.label}</option>)}
                  </Select>
                </FormField>
                <FormField label="端口">
                  <input type="text" value={form.portsText} onChange={(event) => setForm((state) => ({ ...state, portsText: event.target.value }))} placeholder="例如：80, 443（可留空）" />
                </FormField>
              </section>
              <section className="form-section">
                <h3>远程命令</h3>
                <p className="vm-form-hint">这些命令会在虚机内通过已配置的 SSH / WinRM 执行。Linux 常驻服务通常需要 root 或免密 sudo。</p>
                <FormField label="启动命令">
                  <input type="text" value={form.startCommand} onChange={(event) => setForm((state) => ({ ...state, startCommand: event.target.value }))} placeholder="例如：systemctl start nginx" />
                </FormField>
                <FormField label="状态检查命令">
                  <input type="text" value={form.statusCommand} onChange={(event) => setForm((state) => ({ ...state, statusCommand: event.target.value }))} placeholder="输出 active / running / true 表示运行中" />
                </FormField>
                <FormField label="停止命令">
                  <input type="text" value={form.stopCommand} onChange={(event) => setForm((state) => ({ ...state, stopCommand: event.target.value }))} placeholder="例如：systemctl stop nginx" />
                </FormField>
                <FormField label="工作目录">
                  <input type="text" value={form.workingDir} onChange={(event) => setForm((state) => ({ ...state, workingDir: event.target.value }))} placeholder="可选：远程目录" />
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
        <Modal title="删除服务器服务" onClose={() => !deleteBusy && setDeleteItem(null)} showClose={false}>
          <div className="confirm-dialog-body">
            <p>确定要从这台机器移除 <strong>{deleteItem.name}</strong> 吗？这只会删除 ServiceDeck 中的登记，不会卸载或停止虚机里的程序。</p>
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
