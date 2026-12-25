import { t } from "../i18n";

export function statusLabel(status) {
  if (status === "running") return t("status.running");
  if (status === "starting") return t("status.starting");
  return t("status.stopped");
}

export function statusTone(status) {
  if (status === "running") return "green";
  if (status === "starting") return "orange";
  return "gray";
}

export function toWindowsServiceStatus(state) {
  const normalized = String(state || "").trim().toLowerCase();
  if (normalized === "running") return "running";
  if (normalized.includes("pending")) return "starting";
  return "stopped";
}

// Derives what the interface should show from the service's recorded status and
// its latest status probe. A failed or missing probe is displayed as
// "待确认" / "待检查" instead of pretending the service is stopped.
export function serviceStatusView(service) {
  const check = service?.statusCheck;
  if (!check) {
    return {
      key: "unknown",
      label: t("status.unchecked"),
      tone: "unknown",
      confirmed: false,
      checkFailed: false,
      checkedAt: "",
      error: "",
    };
  }
  if (check.result === "error") {
    return {
      key: "unknown",
      label: t("status.failedCheck"),
      tone: "unknown",
      confirmed: false,
      checkFailed: true,
      checkedAt: check.checkedAt || "",
      error: check.error || "",
    };
  }
  return {
    key: service.status,
    label: statusLabel(service.status),
    tone: statusTone(service.status),
    confirmed: true,
    checkFailed: false,
    checkedAt: check.checkedAt || "",
    error: "",
  };
}

export function isRunningService(service) {
  const view = serviceStatusView(service);
  return view.confirmed && view.key === "running";
}

export function summarizeServiceStatuses(services) {
  const counts = {
    all: services.length,
    running: 0,
    starting: 0,
    stopped: 0,
    unknown: 0,
    failedChecks: 0,
    unchecked: 0,
  };

  services.forEach((service) => {
    const view = serviceStatusView(service);
    if (!view.confirmed) {
      counts.unknown += 1;
      if (view.checkFailed) counts.failedChecks += 1;
      else counts.unchecked += 1;
      return;
    }
    if (service.status === "running") counts.running += 1;
    else if (service.status === "starting") counts.starting += 1;
    else counts.stopped += 1;
  });

  return counts;
}
