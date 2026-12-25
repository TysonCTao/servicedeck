import Icon from "./Icon";
import { statusTone } from "../utils/status";
import { t } from "../i18n";

export default function DockerContainersPanel({ viewer, onAdd, onRetry }) {
  return (
    <div className="docker-panel-body docker-modal-body">
      {viewer.error ? (
        <div className="docker-error-state">
          <div className="empty-state">{viewer.error}</div>
          {onRetry ? (
            <button type="button" className="ghost-button small-button" onClick={onRetry} disabled={viewer.loading}>
              <Icon type="refresh" className="button-icon" />
              <span>{t("scan.docker.retry")}</span>
            </button>
          ) : null}
        </div>
      ) : null}
      {!viewer.error && viewer.loading ? <div className="empty-state">{t("scan.docker.loading")}</div> : null}
      {!viewer.error && !viewer.loading ? (
        viewer.items.length ? (
          <div className="docker-panel-list">
            {viewer.items.map((item) => (
              <article key={item.id || item.name} className="docker-panel-item">
                <div className="docker-panel-head">
                  <strong>{item.programName || item.name}</strong>
                  <div className="docker-panel-actions">
                    <span className={`status-pill ${statusTone(item.state === "running" ? "running" : "stopped")}`}><span className="status-dot" />{item.state === "running" ? t("status.running") : t("scan.docker.notRunning")}</span>
                    {onAdd ? (
                      <button
                        type="button"
                        className="ghost-button small-button"
                        onClick={() => onAdd(item)}
                        disabled={item.added || viewer.adding === item.name}
                      >
                        <Icon type="plus" className="button-icon" />
                        <span>{item.added ? t("vm.scan.added") : viewer.adding === item.name ? t("vm.services.scan.adding") : t("scan.addOne")}</span>
                      </button>
                    ) : null}
                  </div>
                </div>
                <div className="docker-panel-meta">
                  <span>{t("scan.docker.name", { name: item.name })}</span>
                  <span>{t("scan.docker.image", { image: item.image || "-" })}</span>
                  <span>{t("scan.type", { type: item.type || "-" })}</span>
                  <span>{t("scan.docker.ports", { ports: item.ports?.length ? item.ports.join(", ") : t("scan.docker.notExposed") })}</span>
                </div>
              </article>
            ))}
          </div>
        ) : <div className="empty-state">{t("scan.docker.empty")}</div>
      ) : null}
    </div>
  );
}
