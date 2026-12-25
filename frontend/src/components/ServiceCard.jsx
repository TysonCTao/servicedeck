import pinIcon from "../assets/icons/ui/pin.svg";
import pinFillIcon from "../assets/icons/ui/pin-fill.svg";
import Icon from "./Icon";
import ServiceActions from "./ServiceActions";
import ServiceCardMetrics from "./ServiceCardMetrics";
import { hasActiveTextSelection } from "../utils/selection";
import { splitDisplayName } from "../utils/format";
import { serviceStatusView } from "../utils/status";

export default function ServiceCard({
  service,
  metrics = null,
  busy = false,
  selected = false,
  onOpenDetails,
  onToggleStatus,
  onTogglePinned,
  onRefreshStatus,
}) {
  const view = serviceStatusView(service);
  const identity = splitDisplayName(service.name);
  const ports = service.ports?.length
    ? service.ports.join(" / ")
    : (service.source === "windows-service" ? "未监听" : "未配置端口");

  return (
    <article
      className={`service-card ${selected ? "selected" : ""}`}
      onClick={() => {
        if (!hasActiveTextSelection()) onOpenDetails(service);
      }}
    >
      <div className="service-card-head">
        <div className={`service-icon ${service.icon}`}>
          <Icon type={service.icon} className="service-icon-svg" />
        </div>
        <div className="service-card-summary">
          <div className="card-title-row">
            <h2>{identity.title}</h2>
          </div>
          {identity.detail ? (
            <span className="service-instance">{identity.detail}</span>
          ) : null}
          <div className="card-meta-row">
            <span className={`status-pill ${view.tone}`}>
              <span className="status-dot" />
              {view.label}
            </span>
            <span className="card-ports">{ports}</span>
            {service.version ? (
              <span className="card-version" title={`版本 ${service.version}`}>{service.version}</span>
            ) : null}
          </div>
        </div>
        <button
          type="button"
          className={`pin-button ${service.pinned ? "active" : ""}`}
          aria-label={service.pinned ? "取消置顶" : "置顶"}
          onClick={(event) => {
            event.stopPropagation();
            onTogglePinned(service.id);
          }}
        >
          <img className="pin-icon-image" src={service.pinned ? pinFillIcon : pinIcon} alt="" aria-hidden="true" />
        </button>
      </div>
      {view.checkFailed || !service.statusCheck ? (
        <div className="card-check-slot">
          {view.checkFailed ? (
            <p className="card-check-error">检查失败：{view.error || "无法确认当前状态"}</p>
          ) : (
            <p className="card-check-hint">尚未检查运行状态</p>
          )}
        </div>
      ) : null}
      <ServiceCardMetrics metrics={metrics} />
      <ServiceActions
        variant="card"
        service={service}
        busy={busy}
        onToggleStatus={onToggleStatus}
        onOpenDetails={onOpenDetails}
        onRefreshStatus={onRefreshStatus}
      />
    </article>
  );
}
