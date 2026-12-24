import { useState } from "react";
import Modal from "./common/Modal";
import FormField from "./common/FormField";
import Select from "./common/Select";
import { saveVirtualMachine } from "../api/backend";
import { CLOUD_PROVIDER_GROUPS } from "../utils/serverProviders";

const PROVIDER_GROUPS = [
  {
    label: "本地虚拟服务器",
    options: [
      { value: "hyperv", label: "Hyper-V", icon: "hyperv" },
      { value: "virtualbox", label: "VirtualBox", icon: "virtualbox" },
      { value: "vmware", label: "VMware Workstation", icon: "vmware" },
      { value: "wsl", label: "WSL", icon: "wsl" },
    ],
  },
  {
    label: "云服务器",
    options: [
      { value: "custom", label: "云服务器 / 远程服务器（SSH · WinRM）", icon: "server" },
    ],
  },
];

const PROTOCOL_OPTIONS = [
  { value: "", label: "暂不配置" },
  { value: "ssh", label: "SSH" },
  { value: "winrm", label: "WinRM" },
];

const GUEST_OS_OPTIONS = [
  { value: "unknown", label: "未确定（按连接方式推断）" },
  { value: "linux", label: "Linux" },
  { value: "windows", label: "Windows" },
];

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
      setError("请填写名称");
      return;
    }
    if (protocol && !form.host.trim()) {
      setError("请填写服务器地址");
      return;
    }
    const portValue = Number(form.port);
    if (protocol && form.port !== "" && (!Number.isFinite(portValue) || portValue < 1 || portValue > 65535)) {
      setError("端口需在 1 - 65535 之间");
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
      setError(saveError?.message || "保存服务器失败");
    } finally {
      setBusy(false);
    }
  }

  return (
    <Modal title={isEdit ? `编辑服务器 · ${machine?.name || ""}` : "添加服务器"} onClose={() => !busy && onClose()} wide>
      <form className="vm-form" onSubmit={handleSubmit} noValidate>
        <div className="vm-form-scroll">
          <section className="form-section">
            <h3>基本信息</h3>
            <FormField label={<>名称<span className="required-mark" aria-hidden="true">*</span></>}>
              <input type="text" value={form.name} onChange={(event) => update({ name: event.target.value })} placeholder="例如：Ubuntu 开发机 / 测试服务器" aria-required="true" />
            </FormField>
            <FormField label="服务器类型">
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
                {PROVIDER_GROUPS.map((group) => (
                  <optgroup key={group.label} label={group.label}>
                    {group.options.map((item) => <option key={item.value} value={item.value} data-icon={item.icon}>{item.label}</option>)}
                  </optgroup>
                ))}
              </Select>
            </FormField>
            {form.provider === "custom" ? (
              <FormField label="云服务商">
                <Select
                  value={form.cloudProvider}
                  onChange={(event) => update({ cloudProvider: event.target.value })}
                  aria-label="选择云服务商"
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
              <FormField label="平台标识 / 路径">
                <input type="text" value={form.providerRef} onChange={(event) => update({ providerRef: event.target.value })} placeholder="扫描添加时自动填写，一般无需修改" />
              </FormField>
            ) : null}
            <FormField label="操作系统">
              <Select value={form.guestOS} onChange={(event) => update({ guestOS: event.target.value })}>
                {GUEST_OS_OPTIONS.map((item) => <option key={item.value} value={item.value}>{item.label}</option>)}
              </Select>
            </FormField>
            <FormField label="IP 地址">
              <input type="text" value={form.ip} onChange={(event) => update({ ip: event.target.value, host: form.host || event.target.value })} placeholder="可选：192.168.1.20" />
            </FormField>
            <FormField label="描述 / 备注">
              <textarea rows="2" value={form.description} onChange={(event) => update({ description: event.target.value })} placeholder="可选：用途说明" />
            </FormField>
          </section>

          <section className="form-section">
            <h3>远程连接</h3>
            <p className="vm-form-hint">配置服务器账号后，可以查看系统信息、扫描并管理服务器内的服务和环境。暂不配置也可以先管理服务器本身。</p>
            <FormField label="连接方式">
              <Select value={form.protocol} onChange={(event) => handleProtocolChange(event.target.value)}>
                {PROTOCOL_OPTIONS.map((item) => <option key={item.value} value={item.value}>{item.label}</option>)}
              </Select>
            </FormField>
            {protocol ? (
              <>
                <div className="vm-form-row">
                  <FormField label={<>地址<span className="required-mark" aria-hidden="true">*</span></>}>
                    <input type="text" value={form.host} onChange={(event) => update({ host: event.target.value })} placeholder="IP 或主机名" aria-required="true" />
                  </FormField>
                  <FormField label="端口">
                    <input type="number" min="1" max="65535" value={form.port} onChange={(event) => update({ port: event.target.value })} />
                  </FormField>
                </div>
                <FormField label="用户名">
                  <input type="text" value={form.username} onChange={(event) => update({ username: event.target.value })} placeholder={protocol === "winrm" ? "例如：Administrator" : "例如：root / ubuntu"} />
                </FormField>
                {protocol === "ssh" ? (
                  <FormField label="认证方式">
                    <Select value={form.authMethod} onChange={(event) => update({ authMethod: event.target.value })}>
                      <option value="password">密码</option>
                      <option value="key">私钥</option>
                    </Select>
                  </FormField>
                ) : null}
                {showKeyField ? (
                  <FormField label="私钥路径">
                    <input type="text" value={form.keyPath} onChange={(event) => update({ keyPath: event.target.value })} placeholder="例如：C:\Users\me\.ssh\id_ed25519" />
                  </FormField>
                ) : null}
                {showPasswordField ? (
                  <FormField label="密码">
                    <input
                      type="password"
                      value={form.password}
                      onChange={(event) => update({ password: event.target.value, clearCredential: false })}
                      placeholder={hasCredential ? "已保存，留空则保持不变" : "仅加密后保存在本机 Windows 凭据中"}
                      autoComplete="new-password"
                    />
                  </FormField>
                ) : null}
                {showKeyField ? (
                  <FormField label="私钥口令（可选）">
                    <input
                      type="password"
                      value={form.password}
                      onChange={(event) => update({ password: event.target.value, clearCredential: false })}
                      placeholder={hasCredential ? "已保存，留空则保持不变" : "可选：加密私钥的口令"}
                      autoComplete="new-password"
                    />
                  </FormField>
                ) : null}
                {protocol === "winrm" ? (
                  <label className="vm-checkbox-line">
                    <input type="checkbox" checked={form.useTLS} onChange={(event) => update({ useTLS: event.target.checked, port: form.port === "5985" || form.port === 5985 ? (event.target.checked ? 5986 : 5985) : form.port })} />
                    <span>使用 HTTPS（默认端口 5986）</span>
                  </label>
                ) : null}
                {hasCredential ? (
                  <label className="vm-checkbox-line">
                    <input type="checkbox" checked={form.clearCredential} onChange={(event) => update({ clearCredential: event.target.checked, password: "" })} />
                    <span>清除已保存的凭据</span>
                  </label>
                ) : null}
                <p className="vm-form-hint">SSH 需要服务器已安装并启动 OpenSSH Server；WinRM 需要服务器启用 PowerShell 远程管理。密码或私钥口令使用 Windows DPAPI 加密保存。</p>
              </>
            ) : null}
          </section>
        </div>
        {error ? <div className="vm-error" role="alert">{error}</div> : null}
        <div className="form-actions modal-form-actions">
          <button type="button" className="ghost-button" onClick={onClose} disabled={busy}>取消</button>
          <button type="submit" className="primary-button" disabled={busy}>{busy ? "保存中..." : "保存"}</button>
        </div>
      </form>
    </Modal>
  );
}
