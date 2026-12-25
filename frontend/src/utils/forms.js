import { SERVICE_TEMPLATES, getServiceTemplateGroupKey } from "./constants";

export function emptyServiceForm() {
  return {
    id: "",
    type: "nginx",
    name: "",
    version: "",
    icon: "nginx",
    portsText: "",
    path: "",
    startCommand: "",
    statusCommand: "",
    stopCommand: "",
    workingDir: "",
    args: "",
    logPath: "",
    isService: false,
    serviceName: "",
    notes: "",
  };
}

export function emptyDefaultsForm(type) {
  return {
    type,
    label: "",
    version: "",
    icon: type,
    portsText: "",
    path: "",
    startCommand: "",
    statusCommand: "",
    stopCommand: "",
    workingDir: "",
    args: "",
    logPath: "",
    isService: false,
    serviceName: "",
    notes: "",
  };
}

export function createDefaultsRecord(type) {
  const template = SERVICE_TEMPLATES.find((item) => item.key === type);
  return {
    type,
    label: template?.label || type,
    version: "",
    icon: template?.icon || type,
    ports: [],
    path: "",
    startCommand: "",
    statusCommand: "",
    stopCommand: "",
    workingDir: "",
    args: "",
    logPath: "",
    isService: false,
    serviceName: "",
    notes: "",
    enabled: template?.enabled || false,
  };
}

export function makeServiceFormFromDefaults(defaults) {
  const record = defaults ?? createDefaultsRecord("nginx");
  return {
    ...emptyServiceForm(),
    type: record.type,
    version: record.version || "",
    icon: record.icon || record.type,
    portsText: (record.ports || []).join(", "),
    path: installDirValue(record),
    startCommand: record.startCommand || "",
    statusCommand: record.statusCommand || "",
    stopCommand: record.stopCommand || "",
    workingDir: installDirValue(record),
    args: record.args || "",
    logPath: record.logPath || "",
    isService: Boolean(record.isService),
    serviceName: record.serviceName || "",
    notes: record.notes || "",
  };
}

export function applyDefaultsToServiceForm(current, defaults, extra = {}) {
  const next = makeServiceFormFromDefaults(defaults);
  return {
    ...next,
    ...extra,
    id: current.id,
    name: current.name,
  };
}

export function toServiceForm(item) {
  return {
    id: item.id || "",
    type: item.type || item.icon || "nginx",
    name: item.name || "",
    version: item.version || "",
    icon: item.icon || item.type || "nginx",
    portsText: (item.ports || []).join(", "),
    path: installDirValue(item),
    startCommand: item.startCommand || "",
    statusCommand: item.statusCommand || "",
    stopCommand: item.stopCommand || "",
    workingDir: installDirValue(item),
    args: item.args || "",
    logPath: item.logPath || "",
    isService: Boolean(item.isService),
    serviceName: item.serviceName || "",
    notes: item.notes || "",
  };
}

export function toServicePayload(form) {
  return {
    id: form.id,
    type: form.type,
    name: form.name.trim(),
    version: String(form.version || "").trim(),
    icon: form.icon,
    ports: splitPorts(form.portsText),
    path: form.path.trim(),
    startCommand: form.startCommand.trim(),
    statusCommand: form.statusCommand.trim(),
    stopCommand: form.stopCommand.trim(),
    workingDir: form.path.trim(),
    args: form.args.trim(),
    logPath: form.logPath.trim(),
    isService: Boolean(form.isService),
    serviceName: form.isService ? form.serviceName.trim() : "",
    notes: form.notes.trim(),
  };
}

export function toDefaultsForm(item) {
  return {
    type: item.type,
    label: item.label || "",
    version: item.version || "",
    icon: item.icon || item.type,
    portsText: (item.ports || []).join(", "),
    path: installDirValue(item),
    startCommand: item.startCommand || "",
    statusCommand: item.statusCommand || "",
    stopCommand: item.stopCommand || "",
    workingDir: installDirValue(item),
    args: item.args || "",
    logPath: item.logPath || "",
    isService: Boolean(item.isService),
    serviceName: item.serviceName || "",
    notes: item.notes || "",
  };
}

export function toDefaultsPayload(form, enabled) {
  return {
    type: form.type,
    label: form.label.trim(),
    version: String(form.version || "").trim(),
    icon: form.icon.trim(),
    ports: splitPorts(form.portsText),
    path: form.path.trim(),
    startCommand: form.startCommand.trim(),
    statusCommand: form.statusCommand.trim(),
    stopCommand: form.stopCommand.trim(),
    workingDir: form.path.trim(),
    args: form.args.trim(),
    logPath: form.logPath.trim(),
    isService: Boolean(form.isService),
    serviceName: form.isService ? form.serviceName.trim() : "",
    notes: form.notes.trim(),
    enabled,
  };
}

export function splitPorts(value) {
  return value.split(",").map((part) => part.trim()).filter(Boolean);
}

export function syncInstallDir(value) {
  return { path: value, workingDir: value };
}

export function installDirValue(record) {
  return record.workingDir || record.path || "";
}

export function getPreferredCreateType(defaults) {
  const enabledTypes = new Set(defaults.filter((item) => item.enabled).map((item) => item.type));
  const firstDatabase = SERVICE_TEMPLATES.find(
    (item) => item.enabled && getServiceTemplateGroupKey(item.key) === "database" && enabledTypes.has(item.key),
  );
  if (firstDatabase) return firstDatabase.key;
  const firstDatabaseTemplate = SERVICE_TEMPLATES.find(
    (item) => item.enabled && getServiceTemplateGroupKey(item.key) === "database",
  );
  if (firstDatabaseTemplate) return firstDatabaseTemplate.key;
  return defaults.find((item) => item.enabled)?.type || "nginx";
}

export function isDockerCommandLocked(platform, type) {
  return platform === "windows" && type === "docker";
}
