import { useMemo, useState } from "react";
import Icon from "./Icon";
import Modal from "./common/Modal";
import FormField from "./common/FormField";
import Select from "./common/Select";
import { ENVIRONMENT_TYPES } from "../utils/constants";
import { getEnvironmentIconType } from "../utils/environmentIcons";
import { t } from "../i18n";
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

// Resolved per call: the type labels are translated, so caching them at module
// load would keep the startup language after a switch.
function environmentLabel(type) {
  return ENVIRONMENT_TYPES.find((item) => item.key === type)?.label || "";
}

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
      onNotice?.(t("vm.env.notice.detected"));
    } catch (detectError) {
      setError(detectError?.message || t("vm.env.error.detectFailed"));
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
      setFormState((current) => ({ ...current, error: t("vm.env.error.nameRequired") }));
      return;
    }
    setFormState((current) => ({ ...current, busy: true, error: "" }));
    try {
      const updated = await saveVirtualMachineEnvironment(machine.id, form);
      changeMachine(updated);
      setFormState({ open: false, item: null, busy: false, error: "" });
      onNotice?.(form.id ? t("vm.env.notice.updated") : t("vm.env.notice.added"));
    } catch (saveError) {
      setFormState((current) => ({ ...current, busy: false, error: saveError?.message || t("vm.env.error.saveFailed") }));
    }
  }

  async function confirmDelete() {
    if (!deleteItem) return;
    setDeleteBusy(true);
    try {
      const updated = await deleteVirtualMachineEnvironment(machine.id, deleteItem.id);
      changeMachine(updated);
      onNotice?.(t("vm.env.notice.deleted", { name: deleteItem.name }));
      setDeleteItem(null);
    } catch (deleteError) {
      setError(deleteError?.message || t("vm.env.error.deleteFailed"));
    } finally {
      setDeleteBusy(false);
    }
  }

  return (
    <div className="vm-panel">
      <div className="vm-panel-toolbar">
        <div>
          <strong>{t("vm.tab.environments")}</strong>
          <span className="vm-panel-meta">
            {machine?.environmentLastScannedAt
              ? t("vm.env.metaScanned", { count: environments.length, time: machine.environmentLastScannedAt })
              : t("vm.env.meta", { count: environments.length })}
          </span>
        </div>
        <div className="vm-panel-actions">
          <button
            type="button"
            className={`toolbar-icon-button${detecting ? " refreshing" : ""}`}
            onClick={() => { void handleDetect(); }}
            disabled={detecting}
            aria-label={t("common.refresh")}
            data-tooltip={t("common.refresh")}
          >
            <Icon type="refresh" className="button-icon" />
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

      {sorted.length === 0 ? (
        <div className="vm-empty">
          <strong>{t("vm.env.empty.title")}</strong>
          <p>{t("vm.env.empty.body")}</p>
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
                      <strong>{item.name || environmentLabel(item.type) || t("vm.env.unnamed")}</strong>
                      <span className="vm-env-version">{item.version || t("vm.env.versionUnknown")}</span>
                    </div>
                    <span className="vm-env-source">{manual ? t("vm.env.source.manual") : t("vm.env.source.detected")}</span>
                    <span className="vm-env-path" title={item.executable || undefined}>{item.executable || "—"}</span>
                    {item.installPath ? <span className="vm-env-path" title={item.installPath}>{t("vm.env.directory", { path: item.installPath })}</span> : null}
                  </div>
                </div>
                {manual ? (
                  <div className="vm-service-actions">
                    <button type="button" className="mini-action" onClick={() => openEditForm(item)}>{t("vm.services.action.edit")}</button>
                    <button type="button" className="mini-action" onClick={() => setDeleteItem(item)}>{t("vm.services.action.delete")}</button>
                  </div>
                ) : null}
              </article>
            );
          })}
        </div>
      )}

      {formState.open ? (
        <Modal title={formState.item ? t("vm.env.form.editTitle", { name: formState.item.name }) : t("vm.env.form.createTitle")} onClose={() => !formState.busy && setFormState((current) => ({ ...current, open: false }))} wide>
          <form className="vm-form" onSubmit={handleSave} noValidate>
            <div className="vm-form-scroll">
              <section className="form-section">
                <h3>{t("vm.env.form.section")}</h3>
                <p className="vm-form-hint">{t("vm.env.form.hint")}</p>
                <FormField label={t("vm.services.form.name")}>
                  <input type="text" value={form.name} onChange={(event) => setForm((state) => ({ ...state, name: event.target.value }))} placeholder={t("vm.env.form.namePlaceholder")} />
                </FormField>
                <FormField label={t("vm.env.form.type")}>
                  <Select value={form.type} onChange={(event) => setForm((state) => ({ ...state, type: event.target.value }))}>
                    {ENVIRONMENT_TYPES.map((item) => <option key={item.key} value={item.key}>{item.label}</option>)}
                  </Select>
                </FormField>
                <FormField label={t("vm.env.form.version")}>
                  <input type="text" value={form.version} onChange={(event) => setForm((state) => ({ ...state, version: event.target.value }))} placeholder={t("vm.env.form.versionPlaceholder")} />
                </FormField>
                <FormField label={<>{t("vm.env.form.executable")}<span className="required-mark" aria-hidden="true">*</span></>}>
                  <input type="text" value={form.executable} onChange={(event) => setForm((state) => ({ ...state, executable: event.target.value }))} placeholder={t("vm.env.form.executablePlaceholder")} aria-required="true" />
                </FormField>
                <FormField label={t("settings.defaults.installDir")}>
                  <input type="text" value={form.installPath} onChange={(event) => setForm((state) => ({ ...state, installPath: event.target.value }))} placeholder={t("vm.env.form.optional")} />
                </FormField>
                <FormField label={t("vm.services.form.notes")}>
                  <textarea rows="2" value={form.notes} onChange={(event) => setForm((state) => ({ ...state, notes: event.target.value }))} placeholder={t("vm.env.form.optional")} />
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
        <Modal title={t("vm.env.delete.title")} onClose={() => !deleteBusy && setDeleteItem(null)} showClose={false}>
          <div className="confirm-dialog-body">
            <p>{t("vm.env.delete.confirmLead")} <strong>{deleteItem.name}</strong> {t("vm.env.delete.confirmTail")}</p>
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
