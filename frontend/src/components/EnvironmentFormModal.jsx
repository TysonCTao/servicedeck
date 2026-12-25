import { useState } from "react";
import Modal from "./common/Modal";
import FormField from "./common/FormField";
import InputWithAction from "./common/InputWithAction";
import Icon from "./Icon";
import { chooseEnvironmentExecutable, createEnvironment, updateEnvironment } from "../api/backend";
import { ENVIRONMENT_TYPES } from "../utils/constants";
import { t } from "../i18n";

// Built per call so the type names follow the active language.
function defaultEnvironmentNames() {
  return new Set([
    ...ENVIRONMENT_TYPES.map((item) => item.label),
    "Java JDK",
    "Java JRE",
  ]);
}

function environmentTypeLabel(type) {
  return ENVIRONMENT_TYPES.find((item) => item.key === type)?.label || t("environment.type.other");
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
      const shouldRename = currentName === "" || defaultEnvironmentNames().has(currentName);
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
      setError(pickError.message || t("environment.form.pickFailed"));
    } finally {
      setPicking(false);
    }
  }

  async function handleSubmit(event) {
    event.preventDefault();
    if (!form.name.trim()) {
      setError(t("environment.form.nameRequired"));
      return;
    }
    if (!form.executable.trim()) {
      setError(t("vm.env.error.nameRequired"));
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
      setError(submitError.message || t("vm.env.error.saveFailed"));
    } finally {
      setSaving(false);
    }
  }

  return (
    <Modal title={editing ? t("environment.form.editTitle") : t("environment.form.createTitle")} onClose={onClose} panelClassName="environment-form-panel" showClose={false}>
      <form className="modal-form-shell" onSubmit={handleSubmit} noValidate>
        <div className="modal-form-scroll">
          <section className="form-section">
            {error ? <div className="environment-error" role="alert">{error}</div> : null}
            <FormField label={<>{t("vm.services.form.name")}<span className="required-mark" aria-hidden="true">*</span></>}>
              <input
                type="text"
                value={form.name}
                onChange={(event) => setForm((current) => ({ ...current, name: event.target.value }))}
                placeholder={t("environment.form.namePlaceholder")}
                aria-required="true"
              />
            </FormField>
            <FormField label={`${t("vm.env.form.type")} *`}>
              <div className="environment-type-picker" role="radiogroup" aria-label={t("environment.form.typeAria")}>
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
            <FormField label={t("vm.env.form.version")}>
              <input
                type="text"
                value={form.version}
                onChange={(event) => setForm((current) => ({ ...current, version: event.target.value }))}
                placeholder={t("environment.form.versionPlaceholder")}
              />
            </FormField>
            <FormField label={<>{t("environment.field.executable")}<span className="required-mark" aria-hidden="true">*</span></>}>
              <InputWithAction>
                <input
                  type="text"
                  value={form.executable}
                  onChange={(event) => setForm((current) => ({ ...current, executable: event.target.value }))}
                  placeholder={t("environment.form.executablePlaceholder")}
                  aria-required="true"
                />
                <button type="button" className="ghost-button input-action-button" onClick={pickExecutable} disabled={picking}>
                  {picking ? t("environment.form.picking") : t("settings.defaults.choose")}
                </button>
              </InputWithAction>
            </FormField>
            <FormField label={t("settings.defaults.installDir")}>
              <input
                type="text"
                value={form.installPath}
                onChange={(event) => setForm((current) => ({ ...current, installPath: event.target.value }))}
                placeholder={t("environment.form.installDirPlaceholder")}
              />
            </FormField>
            <FormField label={t("settings.defaults.notes")}>
              <textarea
                rows="3"
                value={form.notes}
                onChange={(event) => setForm((current) => ({ ...current, notes: event.target.value }))}
                placeholder={t("common.notesPlaceholder")}
              />
            </FormField>
            <p className="environment-form-hint">
              {t("environment.form.hint")}
            </p>
          </section>
        </div>
        <div className="form-actions modal-form-actions">
          <button type="button" className="ghost-button" onClick={onClose} disabled={saving}>{t("common.cancel")}</button>
          <button type="submit" className="primary-button" disabled={saving}>{saving ? t("vm.services.form.saving") : t("common.save")}</button>
        </div>
      </form>
    </Modal>
  );
}
