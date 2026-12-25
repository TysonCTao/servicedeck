import { useState } from "react";
import Modal from "./common/Modal";
import FormField from "./common/FormField";
import Select from "./common/Select";
import { saveVirtualMachine } from "../api/backend";
import { CLOUD_PROVIDER_GROUPS } from "../utils/serverProviders";
import { t } from "../i18n";

// Group and option labels resolve per render so they follow the active language.
function providerGroups() {
  return [
    {
      label: t("vm.category.local"),
      options: [
        { value: "hyperv", label: "Hyper-V", icon: "hyperv" },
        { value: "virtualbox", label: "VirtualBox", icon: "virtualbox" },
        { value: "vmware", label: "VMware Workstation", icon: "vmware" },
        { value: "wsl", label: "WSL", icon: "wsl" },
      ],
    },
    {
      label: t("vm.category.custom"),
      options: [
        { value: "custom", label: t("vm.form.provider.custom"), icon: "server" },
      ],
    },
  ];
}

function protocolOptions() {
  return [
    { value: "", label: t("vm.form.protocol.none") },
    { value: "ssh", label: "SSH" },
    { value: "winrm", label: "WinRM" },
  ];
}

function guestOSOptions() {
  return [
    { value: "unknown", label: t("vm.form.guest.auto") },
    { value: "linux", label: "Linux" },
    { value: "windows", label: "Windows" },
  ];
}

function buildInitialForm(machine) {
  const protocol = machine && machine.protocol !== undefined
    ? machine.protocol
    : machine?.provider === "wsl" ? "" : "ssh";
  const defaultPort = protocol === "winrm" ? 5985 : protocol === "ssh" ? 22 : 0;
  return {
    id: machine?.id || "",
    name: machine?.name || "",
    provider: machine?.provider || "custom",
    providerRef: machine?.providerRef || "",
    cloudProvider: machine?.cloudProvider || "other",
    guestOS: machine?.guestOS || (machine?.provider === "wsl" ? "linux" : "unknown"),
    ip: machine?.ip || "",
    description: machine?.description || "",
    notes: machine?.notes || "",
    protocol,
    host: machine?.host || machine?.ip || "",
    port: machine?.port || defaultPort,
    username: machine?.username || "",
    authMethod: machine?.authMethod || "password",
    password: "",
    keyPath: machine?.keyPath || "",
    useTLS: Boolean(machine?.useTLS),
    clearCredential: false,
  };
}

export default function VirtualMachineFormModal({ machine, onClose, onSaved }) {
  const [form, setForm] = useState(() => buildInitialForm(machine));
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const hasCredential = Boolean(machine?.hasCredential);
  const isEdit = Boolean(machine?.id);
  const protocol = form.protocol;
  const showPasswordField = protocol === "winrm" || (protocol === "ssh" && form.authMethod !== "key");
  const showKeyField = protocol === "ssh" && form.authMethod === "key";

  function update(patch) {
    setForm((current) => ({ ...current, ...patch }));
  }

  function handleProtocolChange(nextProtocol) {
    const previousDefault = protocol === "winrm" ? 5985 : protocol === "ssh" ? 22 : 0;
    setForm((current) => {
      let nextPort = current.port;
      if (!nextPort || Number(nextPort) === previousDefault) {
        nextPort = nextProtocol === "winrm" ? (current.useTLS ? 5986 : 5985) : nextProtocol === "ssh" ? 22 : 0;
      }
      return {
        ...current,
        protocol: nextProtocol,
        port: nextPort,
        authMethod: nextProtocol === "winrm" ? "password" : current.authMethod,
      };
    });
  }

  async function handleSubmit(event) {
    event.preventDefault();
    if (!form.name.trim()) {
      setError(t("vm.form.error.name"));
      return;
    }
    if (protocol && !form.host.trim()) {
      setError(t("vm.form.error.host"));
      return;
    }
    const portValue = Number(form.port);
    if (protocol && form.port !== "" && (!Number.isFinite(portValue) || portValue < 1 || portValue > 65535)) {
      setError(t("vm.form.error.port"));
      return;
    }
    setBusy(true);
    setError("");
    try {
      const payload = {
        ...form,
        port: Number(form.port) || 0,
      };
      const saved = await saveVirtualMachine(payload);
      onSaved(saved);
    } catch (saveError) {
      setError(saveError?.message || t("vm.form.error.saveFailed"));
    } finally {
      setBusy(false);
    }
  }

  return (
    <Modal title={isEdit ? t("vm.form.editTitle", { name: machine?.name || "" }) : t("vm.form.createTitle")} onClose={() => !busy && onClose()} wide>
      <form className="vm-form" onSubmit={handleSubmit} noValidate>
        <div className="vm-form-scroll">
          <section className="form-section">
            <h3>{t("vm.form.section.basic")}</h3>
            <FormField label={<>{t("vm.services.form.name")}<span className="required-mark" aria-hidden="true">*</span></>}>
              <input type="text" value={form.name} onChange={(event) => update({ name: event.target.value })} placeholder={t("vm.form.namePlaceholder")} aria-required="true" />
            </FormField>
            <FormField label={t("vm.form.serverType")}>
              <Select
                value={form.provider}
                onChange={(event) => {
                  const nextProvider = event.target.value;
                  setForm((current) => {
                    if (nextProvider === "wsl") {
                      return { ...current, provider: nextProvider, guestOS: "linux", protocol: "", port: 0 };
                    }
                    const leavingWSL = current.provider === "wsl";
                    return {
                      ...current,
                      provider: nextProvider,
                      protocol: leavingWSL && !current.protocol ? "ssh" : current.protocol,
                      port: leavingWSL && !current.port ? 22 : current.port,
                    };
                  });
                }}
              >
                {providerGroups().map((group) => (
                  <optgroup key={group.label} label={group.label}>
                    {group.options.map((item) => <option key={item.value} value={item.value} data-icon={item.icon}>{item.label}</option>)}
                  </optgroup>
                ))}
              </Select>
            </FormField>
            {form.provider === "custom" ? (
              <FormField label={t("vm.form.cloudProvider")}>
                <Select
                  value={form.cloudProvider}
                  onChange={(event) => update({ cloudProvider: event.target.value })}
                  aria-label={t("vm.form.cloudProviderAria")}
                >
                  {CLOUD_PROVIDER_GROUPS.map((group) => (
                    <optgroup key={group.label} label={group.label}>
                      {group.options.map((item) => <option key={item.value} value={item.value} data-icon={item.icon}>{item.label}</option>)}
                    </optgroup>
                  ))}
                </Select>
              </FormField>
            ) : null}
            {form.provider !== "custom" ? (
              <FormField label={t("vm.form.platformRef")}>
                <input type="text" value={form.providerRef} onChange={(event) => update({ providerRef: event.target.value })} placeholder={t("vm.form.platformRefPlaceholder")} />
              </FormField>
            ) : null}
            <FormField label={t("vm.form.guestOS")}>
              <Select value={form.guestOS} onChange={(event) => update({ guestOS: event.target.value })}>
                {guestOSOptions().map((item) => <option key={item.value} value={item.value}>{item.label}</option>)}
              </Select>
            </FormField>
            <FormField label={t("vm.overview.ip")}>
              <input type="text" value={form.ip} onChange={(event) => update({ ip: event.target.value, host: form.host || event.target.value })} placeholder={t("vm.form.ipPlaceholder")} />
            </FormField>
            <FormField label={t("vm.form.description")}>
              <textarea rows="2" value={form.description} onChange={(event) => update({ description: event.target.value })} placeholder={t("vm.form.descriptionPlaceholder")} />
            </FormField>
          </section>

          <section className="form-section">
            <h3>{t("vm.form.section.remote")}</h3>
            <p className="vm-form-hint">{t("vm.form.remoteHint")}</p>
            <FormField label={t("vm.form.protocol")}>
              <Select value={form.protocol} onChange={(event) => handleProtocolChange(event.target.value)}>
                {protocolOptions().map((item) => <option key={item.value} value={item.value}>{item.label}</option>)}
              </Select>
            </FormField>
            {protocol ? (
              <>
                <div className="vm-form-row">
                  <FormField label={<>{t("vm.form.address")}<span className="required-mark" aria-hidden="true">*</span></>}>
                    <input type="text" value={form.host} onChange={(event) => update({ host: event.target.value })} placeholder={t("vm.form.addressPlaceholder")} aria-required="true" />
                  </FormField>
                  <FormField label={t("vm.services.form.ports")}>
                    <input type="number" min="1" max="65535" value={form.port} onChange={(event) => update({ port: event.target.value })} />
                  </FormField>
                </div>
                <FormField label={t("vm.form.username")}>
                  <input type="text" value={form.username} onChange={(event) => update({ username: event.target.value })} placeholder={protocol === "winrm" ? t("vm.form.usernamePlaceholderWinRM") : t("vm.form.usernamePlaceholderSSH")} />
                </FormField>
                {protocol === "ssh" ? (
                  <FormField label={t("vm.form.auth")}>
                    <Select value={form.authMethod} onChange={(event) => update({ authMethod: event.target.value })}>
                      <option value="password">{t("vm.form.auth.password")}</option>
                      <option value="key">{t("vm.form.auth.key")}</option>
                    </Select>
                  </FormField>
                ) : null}
                {showKeyField ? (
                  <FormField label={t("vm.form.keyPath")}>
                    <input type="text" value={form.keyPath} onChange={(event) => update({ keyPath: event.target.value })} placeholder={t("vm.form.keyPathPlaceholder")} />
                  </FormField>
                ) : null}
                {showPasswordField ? (
                  <FormField label={t("vm.form.password")}>
                    <input
                      type="password"
                      value={form.password}
                      onChange={(event) => update({ password: event.target.value, clearCredential: false })}
                      placeholder={hasCredential ? t("vm.form.passwordSaved") : t("vm.form.passwordNew")}
                      autoComplete="new-password"
                    />
                  </FormField>
                ) : null}
                {showKeyField ? (
                  <FormField label={t("vm.form.passphrase")}>
                    <input
                      type="password"
                      value={form.password}
                      onChange={(event) => update({ password: event.target.value, clearCredential: false })}
                      placeholder={hasCredential ? t("vm.form.passwordSaved") : t("vm.form.passphrasePlaceholder")}
                      autoComplete="new-password"
                    />
                  </FormField>
                ) : null}
                {protocol === "winrm" ? (
                  <label className="vm-checkbox-line">
                    <input type="checkbox" checked={form.useTLS} onChange={(event) => update({ useTLS: event.target.checked, port: form.port === "5985" || form.port === 5985 ? (event.target.checked ? 5986 : 5985) : form.port })} />
                    <span>{t("vm.form.tls")}</span>
                  </label>
                ) : null}
                {hasCredential ? (
                  <label className="vm-checkbox-line">
                    <input type="checkbox" checked={form.clearCredential} onChange={(event) => update({ clearCredential: event.target.checked, password: "" })} />
                    <span>{t("vm.form.clearCredential")}</span>
                  </label>
                ) : null}
                <p className="vm-form-hint">{t("vm.form.remoteHintAuth")}</p>
              </>
            ) : null}
          </section>
        </div>
        {error ? <div className="vm-error" role="alert">{error}</div> : null}
        <div className="form-actions modal-form-actions">
          <button type="button" className="ghost-button" onClick={onClose} disabled={busy}>{t("common.cancel")}</button>
          <button type="submit" className="primary-button" disabled={busy}>{busy ? t("vm.services.form.saving") : t("common.save")}</button>
        </div>
      </form>
    </Modal>
  );
}
