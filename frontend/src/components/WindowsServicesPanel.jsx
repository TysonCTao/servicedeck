import Icon from "./Icon";
import { statusTone, toWindowsServiceStatus } from "../utils/status";
import { t } from "../i18n";

export default function WindowsServicesPanel({ viewer, onAdd }) {
  const availableCount = viewer.items.filter((item) => !item.added).length;

  return (
    <div className="docker-panel-body windows-scan-body">
      {viewer.error ? <div className="empty-state">{viewer.error}</div> : null}
      {!viewer.error && viewer.loading ? <div className="empty-state">{t("scan.windows.loading")}</div> : null}
      {!viewer.error && !viewer.loading ? (
        viewer.items.length ? (
          <>
            <div className="service-scan-summary">{t("scan.windows.summary", { total: viewer.items.length, available: availableCount })}</div>
            <div className="docker-panel-list">
              {viewer.items.map((item) => (
                <article key={item.name} className="docker-panel-item">
                  <div className="docker-panel-head">
                    <strong>{item.programName || item.displayName || item.name}</strong>
                    <div className="service-scan-actions">
                      <span className={`status-pill ${statusTone(toWindowsServiceStatus(item.state))}`}><span className="status-dot" />{item.state || t("vm.status.unknown")}</span>
                      <button type="button" className="ghost-button small-button" onClick={() => onAdd(item)} disabled={item.added || viewer.adding === item.name}>
                        <Icon type="plus" className="button-icon" />
                        <span>{item.added ? t("scan.windows.added") : viewer.adding === item.name ? t("scan.windows.adding") : t("scan.addOne")}</span>
                      </button>
                    </div>
                  </div>
                  <div className="docker-panel-meta">
                    <span>{t("scan.windows.serviceName", { name: item.name })}</span>
                    <span>{t("scan.type", { type: item.type || "generic" })}</span>
                    <span>{t("scan.windows.installPath", { path: item.installPath || "-" })}</span>
                    <span>{t("scan.windows.executable", { path: item.executable || "-" })}</span>
                    <span>{t("scan.windows.ports", { ports: item.ports?.length ? item.ports.join(", ") : t("services.ports.notListening") })}</span>
                  </div>
                  {item.description ? <div className="service-scan-description">{item.description}</div> : null}
                </article>
              ))}
            </div>
          </>
        ) : <div className="empty-state">{t("scan.windows.empty")}</div>
      ) : null}
    </div>
  );
}
