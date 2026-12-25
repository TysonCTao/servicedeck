import { useEffect, useRef } from "react";
import Icon from "./Icon";
import { useResourceUptime } from "../hooks/useResourceUptime";
import { formatMetricPercent, formatUptime } from "../utils/format";
import { serviceStatusView } from "../utils/status";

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
    ? "执行中..."
    : isUnknown
      ? (view.checkFailed ? "重试检查" : "检查状态")
      : canStop ? "停止服务" : "启动服务";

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
        aria-label={`${service.name} 详情`}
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
          <button type="button" className="ghost-button small-button modal-close-button" onClick={onClose} aria-label="关闭" title="关闭">
            <Icon type="close" className="button-icon" />
          </button>
        </header>

        <div className="drawer-body">
          <div className="drawer-status-row">
            <span className={`status-pill ${view.tone}`}>
              <span className="status-dot" />
              {view.label}
            </span>
            <span className="drawer-check-time">{view.checkedAt ? `最近检查 ${view.checkedAt}` : "尚无检查记录"}</span>
          </div>

          {view.checkFailed ? (
            <div className="drawer-alert">
              <strong>状态检查失败</strong>
              <p>{view.error || "无法确认当前运行状态。"}</p>
            </div>
          ) : null}
          {!service.statusCheck ? (
            <div className="drawer-alert subtle">
              <p>尚未检查运行状态，点击“检查状态”确认当前状态。</p>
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
              <span>编辑</span>
            </button>
            <button type="button" className="ghost-button" disabled={busy} onClick={() => onRefreshStatus(service)}>
              <Icon type="refresh" className="button-icon" />
              <span>刷新状态</span>
            </button>
            <button
              type="button"
              className="ghost-button"
              disabled={!service.logPath}
              title={service.logPath ? "查看服务日志文件" : "未配置日志文件"}
              onClick={() => onShowLogs(service)}
            >
              <Icon type="log" className="button-icon" />
              <span>查看服务日志</span>
            </button>
            {service.source !== "docker-container" ? (
              <button type="button" className="ghost-button" disabled={busy} onClick={() => onOpenDirectory(service)}>
                <Icon type="fileOpen" className="button-icon" />
                <span>打开目录</span>
              </button>
            ) : null}
          </div>

          {service.type === "nginx" || service.type === "docker" ? (
            <section className="drawer-more">
              <h3>更多操作</h3>
              <div className="drawer-more-actions">
                {service.type === "nginx" ? (
                  <button type="button" className="ghost-button" disabled={busy} onClick={() => onReload(service)}>
                    <Icon type="reload" className="button-icon" />
                    <span>重载配置</span>
                  </button>
                ) : null}
                {service.type === "docker" ? (
                  <button type="button" className="ghost-button" disabled={busy} onClick={() => onShowDocker(service)}>
                    <Icon type="docker" className="button-icon" mono />
                    <span>容器列表</span>
                  </button>
                ) : null}
              </div>
            </section>
          ) : null}

          <dl className="drawer-facts">
            <div title={!metricsRunning ? (metrics?.error || "服务未运行，暂无资源数据") : undefined}>
              <dt>运行时长</dt>
              <dd>{metricsRunning ? formatUptime(uptimeSeconds) : "—"}</dd>
            </div>
            <div title={metricsRunning ? "CPU 占比按整机 CPU 计算" : undefined}>
              <dt>CPU 占比</dt>
              <dd>{metricsRunning ? formatMetricPercent(metrics.cpuPercent) : "—"}</dd>
            </div>
            <div title={!metricsRunning ? (metrics?.error || "服务未运行，暂无资源数据") : undefined}>
              <dt>内存占比</dt>
              <dd>{metricsRunning ? formatMetricPercent(metrics.memoryPercent) : "—"}</dd>
            </div>
            <div>
              <dt>端口</dt>
              <dd>{service.ports?.length
                ? service.ports.join(", ")
                : (service.source === "windows-service" ? "未监听" : "未配置")}</dd>
            </div>
            <div>
              <dt>版本</dt>
              <dd>{service.version || "—"}</dd>
            </div>
            <div>
              <dt>安装目录</dt>
              <dd title={service.path || service.workingDir || ""}>{service.path || service.workingDir || "—"}</dd>
            </div>
            {service.isService && service.serviceName ? (
              <div>
                <dt>Windows 服务</dt>
                <dd>{service.serviceName}</dd>
              </div>
            ) : null}
            <div>
              <dt>日志文件</dt>
              <dd title={service.logPath || ""}>{service.logPath || "—"}</dd>
            </div>
            <div>
              <dt>备注</dt>
              <dd>{service.notes || "—"}</dd>
            </div>
          </dl>

          <section className="drawer-events">
            <div className="drawer-events-head">
              <h3>最近事件</h3>
              <button type="button" className="link-button" onClick={() => onOpenExecutionLogs(service)}>
                查看执行日志
              </button>
            </div>
            {latestLog ? (
              <div className="drawer-event">
                <div className="drawer-event-meta">
                  <span>{latestLog.time}</span>
                  <span>{latestLog.action}</span>
                  <span className={`log-status ${latestLog.success ? "success" : "error"}`}>
                    {latestLog.success ? "成功" : "失败"}
                  </span>
                </div>
                {latestLog.error ? (
                  <p className="drawer-event-error">{latestLog.error}</p>
                ) : (
                  <p className="drawer-event-output">{latestLog.output || "无输出"}</p>
                )}
              </div>
            ) : (
              <p className="drawer-event-empty">暂无执行日志</p>
            )}
          </section>
        </div>
      </aside>
    </div>
  );
}
