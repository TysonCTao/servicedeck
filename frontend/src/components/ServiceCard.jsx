import pinIcon from "../assets/icons/ui/pin.svg";
import pinFillIcon from "../assets/icons/ui/pin-fill.svg";
import Icon from "./Icon";
import ServiceActions from "./ServiceActions";
import ServiceCardMetrics from "./ServiceCardMetrics";
import { hasActiveTextSelection } from "../utils/selection";
import { splitDisplayName } from "../utils/format";
import { serviceStatusView } from "../utils/status";
import { t } from "../i18n";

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
    : (service.source === "windows-service" ? t("services.ports.notListening") : t("services.ports.notConfiguredPort"));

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
              <span className="card-version" title={t("services.versionTitle", { version: service.version })}>{service.version}</span>
            ) : null}
          </div>
        </div>
        <button
          type="button"
          className={`pin-button ${service.pinned ? "active" : ""}`}
          aria-label={service.pinned ? t("vm.card.unpin") : t("vm.card.pin")}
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
            <p className="card-check-error">{t("services.card.checkFailed", { error: view.error || t("services.card.checkUnknown") })}</p>
          ) : (
            <p className="card-check-hint">{t("services.card.unchecked")}</p>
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
