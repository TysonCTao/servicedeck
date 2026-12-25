import pinFillIcon from "../assets/icons/ui/pin-fill.svg";
import Icon from "./Icon";
import ServiceActions from "./ServiceActions";
import ServiceListMetrics from "./ServiceListMetrics";
import { hasActiveTextSelection } from "../utils/selection";
import { splitDisplayName } from "../utils/format";
import { serviceStatusView } from "../utils/status";
import { t } from "../i18n";

export default function ServiceListView({
  services,
  metrics,
  selectedServiceId,
  pendingServiceId,
  onOpenDetails,
  onToggleStatus,
  onRefreshStatus,
}) {
  if (!services.length) return null;

  return (
    <div className="service-list" role="table" aria-label={t("services.listAria")}>
      <div className="service-list-header" role="row">
        <span>{t("nav.services")}</span>
        <span>{t("vm.env.form.type")}</span>
        <span>{t("vm.services.form.ports")}</span>
        <span>{t("services.form.status")}</span>
        <span>{t("vm.overview.uptime")}</span>
        <span>CPU</span>
        <span>{t("services.metrics.memoryLabel")}</span>
        <span>{t("vm.actionFallback")}</span>
      </div>
      {services.map((service) => {
        const view = serviceStatusView(service);
        const identity = splitDisplayName(service.name);
        return (
          <div
            key={service.id}
            role="row"
            className={`service-row ${selectedServiceId === service.id ? "selected" : ""}`}
            onClick={() => {
              if (!hasActiveTextSelection()) onOpenDetails(service);
            }}
          >
            <div className="service-row-name">
              <div className="service-row-identity">
                <span className={`service-icon compact ${service.icon}`}>
                  <Icon type={service.icon} className="service-icon-svg" />
                </span>
                <span className="service-row-title" title={service.name}>{identity.title}</span>
                {service.version ? (
                  <span className="service-row-version" title={t("services.versionTitle", { version: service.version })}>{service.version}</span>
                ) : null}
                {service.pinned ? <img className="row-pin-img" src={pinFillIcon} alt="" aria-label={t("services.pinned")} title={t("services.pinned")} /> : null}
              </div>
              {identity.detail ? (
                <span className="service-row-instance" title={service.name}>{identity.detail}</span>
              ) : null}
            </div>
            <span className="service-row-type">{service.type.toUpperCase()}</span>
            <span className="service-row-ports" title={service.ports?.join(", ") || ""}>
              {service.ports?.length
                ? service.ports.join(", ")
                : (service.source === "windows-service" ? t("services.ports.notListening") : "—")}
            </span>
            <span className={`status-pill ${view.tone}`} title={view.error || undefined}>
              <span className="status-dot" />
              {view.label}
            </span>
            <ServiceListMetrics metrics={metrics?.[service.id] || null} />
            <ServiceActions
              variant="row"
              service={service}
              busy={pendingServiceId === service.id}
              onToggleStatus={onToggleStatus}
              onOpenDetails={onOpenDetails}
              onRefreshStatus={onRefreshStatus}
            />
          </div>
        );
      })}
    </div>
  );
}
