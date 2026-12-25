import { t } from "../i18n";

// Logs persist the text rendered when the entry was written. Newer entries also
// carry a translation key, which wins so switching language re-translates them;
// entries written before keys existed keep their stored text.
export function logActionText(log) {
  if (!log?.actionKey) return log?.action || "";
  // Labels that name a target interpolate it after a separator. An entry can
  // carry the key without the argument, so drop the dangling separator rather
  // than leaking the placeholder; anything still unresolved keeps stored text.
  const text = t(log.actionKey, log.actionArgs).replace(/\s*·\s*\{\{\w+\}\}/g, "");
  return text.includes("{{") ? log.action : text;
}

export function logTypeText(log) {
  return log?.serviceTypeKey ? t(log.serviceTypeKey, log.serviceTypeArgs) : (log?.serviceType || "");
}

export function logServiceName(log) {
  if (log?.serviceId === "servers") return t("nav.servers");
  return log?.serviceName || log?.serviceId || t("logs.systemService");
}
