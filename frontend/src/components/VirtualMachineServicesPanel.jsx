import { useState } from "react";
import Icon from "./Icon";
import Modal from "./common/Modal";
import FormField from "./common/FormField";
import Select from "./common/Select";
import { SERVICE_TEMPLATES } from "../utils/constants";
import { serviceStatusView } from "../utils/status";
import { t } from "../i18n";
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
  // Built per render so translated template labels follow the active language.
  const options = serviceTypeOptions();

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
      setFormState((current) => ({ ...current, error: t("vm.services.error.nameRequired") }));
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
      onNotice?.(form.id ? t("vm.services.notice.updated") : t("vm.services.notice.added"));
      setError("");
    } catch (saveError) {
      setFormState((current) => ({ ...current, busy: false, error: saveError?.message || t("vm.services.error.saveFailed") }));
    }
  }

  async function runAction(item, action) {
    setBusyId(item.id);
    setError("");
    try {
      const updated = await virtualMachineServiceAction(machine.id, item.id, action);
      changeMachine(updated);
    } catch (actionError) {
      setError(actionError?.message || t("vm.services.error.actionFailed"));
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
      setScanState({ open: true, loading: false, error: scanError?.message || t("vm.services.error.scanFailed"), items: [], adding: "" });
    }
  }

  async function rescan() {
    setScanState((current) => ({ ...current, loading: true, error: "" }));
    try {
      const items = await scanVirtualMachineServices(machine.id);
      setScanState((current) => ({ ...current, loading: false, error: "", items: Array.isArray(items) ? items : [] }));
    } catch (scanError) {
      setScanState((current) => ({ ...current, loading: false, error: scanError?.message || t("vm.services.error.scanFailed") }));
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
      onNotice?.(t("vm.services.notice.addedNamed", { name: candidate.name }));
    } catch (addError) {
      setScanState((current) => ({ ...current, adding: "", error: addError?.message || t("vm.services.error.addFailed") }));
    }
  }

  async function confirmDelete() {
    if (!deleteItem) return;
    setDeleteBusy(true);
    try {
      const updated = await deleteVirtualMachineService(machine.id, deleteItem.id);
      changeMachine(updated);
      setDeleteItem(null);
      onNotice?.(t("vm.services.notice.deleted", { name: deleteItem.name }));
    } catch (deleteError) {
      setError(deleteError?.message || t("vm.services.error.deleteFailed"));
    } finally {
      setDeleteBusy(false);
    }
  }

  return (
    <div className="vm-panel">
      <div className="vm-panel-toolbar">
        <div>
          <strong>{t("vm.tab.services")}</strong>
          <span className="vm-panel-meta">{t("vm.services.meta", { count: services.length })}</span>
        </div>
        <div className="vm-panel-actions">
          <button
            type="button"
            className="toolbar-icon-button"
            onClick={openScan}
            aria-label={t("vm.action.scan")}
            data-tooltip={t("vm.action.scan")}
          >
            <Icon type="scan" className="button-icon" />
          </button>
          <button
            type="button"
            className="toolbar-icon-button"
            onClick={openCreateForm}
            aria-label={t("services.action.add")}
            data-tooltip={t("services.action.add")}
          >
            <Icon type="plus" className="button-icon" />
          </button>
        </div>
      </div>

      {error ? <div className="vm-error" role="alert">{error}</div> : null}

      {services.length === 0 ? (
        <div className="vm-empty">
          <strong>{t("vm.services.empty.title")}</strong>
          <p>{t("vm.services.empty.body")}</p>
        </div>
      ) : (
        <div className="vm-service-list">
          {services.map((item) => {
            const view = serviceStatusView(item);
            const isUnknown = !view.confirmed;
            const canStop = item.status === "running" || item.status === "starting";
            const primaryAction = isUnknown ? "refresh" : canStop ? "stop" : "start";
            const primaryLabel = isUnknown ? t("vm.services.action.checkStatus") : canStop ? t("actions.stop") : t("actions.start");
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
                      {item.ports?.length ? t("vm.services.ports", { ports: item.ports.join(", ") }) : ""}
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
                    {busyId === item.id ? t("vm.services.action.running") : primaryLabel}
                  </button>
                  <button type="button" className="mini-action" disabled={busyId === item.id} onClick={() => { void runAction(item, "refresh"); }}>
                    {t("common.refresh")}
                  </button>
                  <button type="button" className="mini-action" onClick={() => openEditForm(item)}>{t("vm.services.action.edit")}</button>
                  <button type="button" className="mini-action" onClick={() => setDeleteItem(item)}>{t("vm.services.action.delete")}</button>
                </div>
              </article>
            );
          })}
        </div>
      )}

      {scanState.open ? (
        <Modal
          title={t("vm.services.scan.title", { name: machine.name })}
          onClose={() => setScanState((current) => ({ ...current, open: false }))}
          wide
          centered
          headerActions={(
            <button type="button" className="ghost-button small-button" onClick={() => { void rescan(); }} disabled={scanState.loading}>
              <Icon type="refresh" className="button-icon" />
              <span>{t("vm.scan.rescan")}</span>
            </button>
          )}
        >
          <div className="vm-scan-panel">
            {scanState.error ? <div className="vm-error" role="alert">{scanState.error}</div> : null}
            {scanState.loading ? <div className="vm-empty"><strong>{t("vm.services.scan.scanning")}</strong><p>{t("vm.services.scan.scanningHint")}</p></div> : null}
            {!scanState.loading && scanState.items.length === 0 ? (
              <div className="vm-empty"><strong>{t("vm.services.scan.empty")}</strong><p>{t("vm.services.scan.emptyHint")}</p></div>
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
                        {item.added ? t("vm.scan.added") : scanState.adding === key ? t("vm.services.scan.adding") : t("vm.scan.add")}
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
        <Modal title={formState.item ? t("vm.services.form.editTitle", { name: formState.item.name }) : t("vm.services.form.createTitle")} onClose={() => !formState.busy && setFormState((current) => ({ ...current, open: false }))} wide>
          <form className="vm-form" onSubmit={handleSaveService} noValidate>
            <div className="vm-form-scroll">
              <section className="form-section">
                <h3>{t("vm.services.form.section.basic")}</h3>
                <FormField label={<>{t("vm.services.form.name")}<span className="required-mark" aria-hidden="true">*</span></>}>
                  <input type="text" value={form.name} onChange={(event) => setForm((state) => ({ ...state, name: event.target.value }))} placeholder={t("vm.services.form.namePlaceholder")} aria-required="true" />
                </FormField>
                <FormField label={t("vm.services.form.type")}>
                  <Select value={form.type} onChange={(event) => handleTypeChange(event.target.value)}>
                    {options.map((option) => <option key={option.value} value={option.value}>{option.label}</option>)}
                  </Select>
                </FormField>
                <FormField label={t("vm.services.form.ports")}>
                  <input type="text" value={form.portsText} onChange={(event) => setForm((state) => ({ ...state, portsText: event.target.value }))} placeholder={t("vm.services.form.portsPlaceholder")} />
                </FormField>
              </section>
              <section className="form-section">
                <h3>{t("vm.services.form.section.remote")}</h3>
                <p className="vm-form-hint">{t("vm.services.form.remoteHint")}</p>
                <FormField label={t("vm.services.form.startCommand")}>
                  <input type="text" value={form.startCommand} onChange={(event) => setForm((state) => ({ ...state, startCommand: event.target.value }))} placeholder={t("vm.services.form.startPlaceholder")} />
                </FormField>
                <FormField label={t("vm.services.form.statusCommand")}>
                  <input type="text" value={form.statusCommand} onChange={(event) => setForm((state) => ({ ...state, statusCommand: event.target.value }))} placeholder={t("vm.services.form.statusPlaceholder")} />
                </FormField>
                <FormField label={t("vm.services.form.stopCommand")}>
                  <input type="text" value={form.stopCommand} onChange={(event) => setForm((state) => ({ ...state, stopCommand: event.target.value }))} placeholder={t("vm.services.form.stopPlaceholder")} />
                </FormField>
                <FormField label={t("vm.services.form.workingDir")}>
                  <input type="text" value={form.workingDir} onChange={(event) => setForm((state) => ({ ...state, workingDir: event.target.value }))} placeholder={t("vm.services.form.workingDirPlaceholder")} />
                </FormField>
                <FormField label={t("vm.services.form.notes")}>
                  <textarea rows="2" value={form.notes} onChange={(event) => setForm((state) => ({ ...state, notes: event.target.value }))} placeholder={t("vm.services.form.notesPlaceholder")} />
                </FormField>
              </section>
            </div>
            {formState.error ? <div className="vm-error" role="alert">{formState.error}</div> : null}
            <div className="form-actions modal-form-actions">
              <button type="button" className="ghost-button" onClick={() => setFormState((current) => ({ ...current, open: false }))} disabled={formState.busy}>{t("common.cancel")}</button>
              <button type="submit" className="primary-button" disabled={formState.busy}>{formState.busy ? t("vm.services.form.saving") : t("common.save")}</button>
            </div>
          </form>
        </Modal>
      ) : null}

      {deleteItem ? (
        <Modal title={t("vm.services.delete.title")} onClose={() => !deleteBusy && setDeleteItem(null)} showClose={false}>
          <div className="confirm-dialog-body">
            <p>{t("vm.services.delete.confirmLead")} <strong>{deleteItem.name}</strong> {t("vm.services.delete.confirmTail")}</p>
          </div>
          <div className="form-actions modal-form-actions">
            <button type="button" className="ghost-button" onClick={() => setDeleteItem(null)} disabled={deleteBusy}>{t("common.cancel")}</button>
            <button type="button" className="danger-button" onClick={() => { void confirmDelete(); }} disabled={deleteBusy}>{deleteBusy ? t("vm.deleting") : t("app.confirmDelete")}</button>
          </div>
        </Modal>
      ) : null}
    </div>
  );
}
