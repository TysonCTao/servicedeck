import { useEffect, useRef } from "react";
import Icon from "./Icon";
import { useResourceUptime } from "../hooks/useResourceUptime";
import { formatMetricPercent, formatUptime } from "../utils/format";
import { serviceStatusView } from "../utils/status";
import { logActionText } from "../utils/logText";
import { t } from "../i18n";

// Native services report their real listening ports; plain command services
// keep the ports the user configured.
const NATIVE_SERVICE_SOURCES = new Set(["windows-service", "launchd-service", "systemd-service"]);

function hasNativeServiceScan(source) {
  return NATIVE_SERVICE_SOURCES.has(source);
}

// serviceSourceLabelKey names the service manager behind an imported service, so
// a launchd job is not labelled as a Windows service.
function serviceSourceLabelKey(source) {
  if (source === "launchd-service") {
    return "services.drawer.launchdService";
  }
  if (source === "systemd-service") {
    return "services.drawer.systemdService";
  }
  return "services.drawer.windowsService";
}

export default function ServiceDrawer({
  service,
  metrics = null,
  busy = false,
  logs = [],
  onClose,
  onToggleStatus,
  onRefreshStatus,
  onEdit,
  onReload,
  onOpenDirectory,
  onShowLogs,
  onShowDocker,
  onOpenExecutionLogs,
}) {
  const panelRef = useRef(null);
  const onCloseRef = useRef(onClose);
  onCloseRef.current = onClose;
  const view = serviceStatusView(service);
  const metricsRunning = Boolean(metrics?.running);
  const uptimeSeconds = useResourceUptime(metrics);
  const latestLog = logs.find((log) => log.serviceId === service.id) || null;
  const canStop = service.status === "running" || service.status === "starting";
  const isUnknown = !view.confirmed;
  const primaryIcon = isUnknown ? "refresh" : canStop ? "stop" : "play";
  const primaryLabel = busy
    ? t("vm.services.action.running")
    : isUnknown
      ? (view.checkFailed ? t("services.action.retryCheck") : t("vm.services.action.checkStatus"))
      : canStop ? t("services.action.stopService") : t("services.action.startService");

  useEffect(() => {
    const previous = document.activeElement;
    const panel = panelRef.current;
    if (panel) {
      const firstFocusable = panel.querySelector("button:not([disabled])");
      if (firstFocusable) {
        firstFocusable.focus();
      } else {
        panel.focus();
      }
    }

    function handleKeyDown(event) {
      if (document.querySelector(".modal-shell")) {
        return;
      }
      if (event.key === "Escape") {
        event.preventDefault();
        onCloseRef.current?.();
        return;
      }
      if (event.key !== "Tab" || !panel) return;

      const focusables = Array.from(
        panel.querySelectorAll(
          'button:not([disabled]), [href], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])',
        ),
      ).filter((element) => element.offsetParent !== null);
      if (!focusables.length) return;

      const first = focusables[0];
      const last = focusables[focusables.length - 1];
      if (event.shiftKey && document.activeElement === first) {
        event.preventDefault();
        last.focus();
      } else if (!event.shiftKey && document.activeElement === last) {
        event.preventDefault();
        first.focus();
      }
    }

    document.addEventListener("keydown", handleKeyDown);
    return () => {
      document.removeEventListener("keydown", handleKeyDown);
      if (previous instanceof HTMLElement && document.contains(previous)) {
        previous.focus();
      }
    };
  }, []);

  function handlePrimary() {
    if (isUnknown) {
      onRefreshStatus(service);
    } else {
      onToggleStatus(service);
    }
  }

  return (
    <div
      className="drawer-shell"
      onMouseDown={(event) => {
        if (event.button === 0 && event.target === event.currentTarget) {
          event.preventDefault();
          onCloseRef.current?.();
        }
      }}
    >
      <aside
        ref={panelRef}
        className="service-drawer"
        role="dialog"
        aria-modal="true"
        aria-label={t("services.drawer.titleAria", { name: service.name })}
        tabIndex={-1}
        onClick={(event) => event.stopPropagation()}
      >
        <header className="drawer-header">
          <div className="drawer-heading">
            <span className={`service-icon compact ${service.icon}`}>
              <Icon type={service.icon} className="service-icon-svg" />
            </span>
            <div className="drawer-title">
              <h2 title={service.name}>{service.name}</h2>
            </div>
          </div>
          <button type="button" className="ghost-button small-button modal-close-button" onClick={onClose} aria-label={t("common.close")} title={t("common.close")}>
            <Icon type="close" className="button-icon" />
          </button>
        </header>

        <div className="drawer-body">
          <div className="drawer-status-row">
            <span className={`status-pill ${view.tone}`}>
              <span className="status-dot" />
              {view.label}
            </span>
            <span className="drawer-check-time">{view.checkedAt ? t("services.drawer.lastChecked", { time: view.checkedAt }) : t("services.drawer.noCheckRecord")}</span>
          </div>

          {view.checkFailed ? (
            <div className="drawer-alert">
              <strong>{t("services.drawer.checkFailed")}</strong>
              <p>{view.error || t("services.drawer.checkErrorFallback")}</p>
            </div>
          ) : null}
          {!service.statusCheck ? (
            <div className="drawer-alert subtle">
              <p>{t("services.drawer.uncheckedHint")}</p>
            </div>
          ) : null}

          <div className="drawer-actions">
            <button
              type="button"
              className={`primary-button${primaryIcon === "stop" ? " stop-button" : primaryIcon === "play" ? " start-button" : ""}`}
              disabled={busy}
              onClick={handlePrimary}
            >
              <Icon type={primaryIcon} className="button-icon" />
              <span>{primaryLabel}</span>
            </button>
            <button type="button" className="ghost-button" onClick={() => onEdit(service)}>
              <Icon type="edit" className="button-icon" />
              <span>{t("vm.services.action.edit")}</span>
            </button>
            <button type="button" className="ghost-button" disabled={busy} onClick={() => onRefreshStatus(service)}>
              <Icon type="refresh" className="button-icon" />
              <span>{t("services.action.refreshStatus")}</span>
            </button>
            <button
              type="button"
              className="ghost-button"
              disabled={!service.logPath}
              title={service.logPath ? t("services.drawer.logFileTitle") : t("services.drawer.noLogFile")}
              onClick={() => onShowLogs(service)}
            >
              <Icon type="log" className="button-icon" />
              <span>{t("services.drawer.viewLogs")}</span>
            </button>
            {service.source !== "docker-container" ? (
              <button type="button" className="ghost-button" disabled={busy} onClick={() => onOpenDirectory(service)}>
                <Icon type="fileOpen" className="button-icon" />
                <span>{t("common.openDirectory")}</span>
              </button>
            ) : null}
          </div>

          {service.type === "nginx" || service.type === "docker" ? (
            <section className="drawer-more">
              <h3>{t("services.drawer.moreActions")}</h3>
              <div className="drawer-more-actions">
                {service.type === "nginx" ? (
                  <button type="button" className="ghost-button" disabled={busy} onClick={() => onReload(service)}>
                    <Icon type="reload" className="button-icon" />
                    <span>{t("services.drawer.reloadConfig")}</span>
                  </button>
                ) : null}
                {service.type === "docker" ? (
                  <button type="button" className="ghost-button" disabled={busy} onClick={() => onShowDocker(service)}>
                    <Icon type="docker" className="button-icon" mono />
                    <span>{t("services.drawer.containerList")}</span>
                  </button>
                ) : null}
              </div>
            </section>
          ) : null}

          <dl className="drawer-facts">
            <div title={!metricsRunning ? (metrics?.error || t("services.metrics.stopped")) : undefined}>
              <dt>{t("vm.overview.uptime")}</dt>
              <dd>{metricsRunning ? formatUptime(uptimeSeconds) : "—"}</dd>
            </div>
            <div title={metricsRunning ? t("services.metrics.cpuTooltip") : undefined}>
              <dt>{t("services.metrics.cpuShare")}</dt>
              <dd>{metricsRunning ? formatMetricPercent(metrics.cpuPercent) : "—"}</dd>
            </div>
            <div title={!metricsRunning ? (metrics?.error || t("services.metrics.stopped")) : undefined}>
              <dt>{t("services.metrics.memoryShare")}</dt>
              <dd>{metricsRunning ? formatMetricPercent(metrics.memoryPercent) : "—"}</dd>
            </div>
            <div>
              <dt>{t("vm.services.form.ports")}</dt>
              <dd>{service.ports?.length
                ? service.ports.join(", ")
                : (hasNativeServiceScan(service.source) ? t("services.ports.notListening") : t("services.ports.notConfigured"))}</dd>
            </div>
            <div>
              <dt>{t("vm.env.form.version")}</dt>
              <dd>{service.version || "—"}</dd>
            </div>
            <div>
              <dt>{t("settings.defaults.installDir")}</dt>
              <dd title={service.path || service.workingDir || ""}>{service.path || service.workingDir || "—"}</dd>
            </div>
            {service.isService && service.serviceName ? (
              <div>
                <dt>{t(serviceSourceLabelKey(service.source))}</dt>
                <dd>{service.serviceName}</dd>
              </div>
            ) : null}
            <div>
              <dt>{t("settings.defaults.logFile")}</dt>
              <dd title={service.logPath || ""}>{service.logPath || "—"}</dd>
            </div>
            <div>
              <dt>{t("settings.defaults.notes")}</dt>
              <dd>{service.notes || "—"}</dd>
            </div>
          </dl>

          <section className="drawer-events">
            <div className="drawer-events-head">
              <h3>{t("services.drawer.recentEvents")}</h3>
              <button type="button" className="link-button" onClick={() => onOpenExecutionLogs(service)}>
                {t("services.drawer.viewExecutionLogs")}
              </button>
            </div>
            {latestLog ? (
              <div className="drawer-event">
                <div className="drawer-event-meta">
                  <span>{latestLog.time}</span>
                  <span>{logActionText(latestLog)}</span>
                  <span className={`log-status ${latestLog.success ? "success" : "error"}`}>
                    {latestLog.success ? t("common.success") : t("common.failure")}
                  </span>
                </div>
                {latestLog.error ? (
                  <p className="drawer-event-error">{latestLog.error}</p>
                ) : (
                  <p className="drawer-event-output">{latestLog.output || t("services.drawer.noOutput")}</p>
                )}
              </div>
            ) : (
              <p className="drawer-event-empty">{t("services.drawer.noEvents")}</p>
            )}
          </section>
        </div>
      </aside>
    </div>
  );
}
