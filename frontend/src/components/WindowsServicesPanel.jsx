import Icon from "./Icon";
import { statusTone, toWindowsServiceStatus } from "../utils/status";

export default function WindowsServicesPanel({ viewer, onAdd }) {
  const availableCount = viewer.items.filter((item) => !item.added).length;

  return (
    <div className="docker-panel-body windows-scan-body">
      {viewer.error ? <div className="empty-state">{viewer.error}</div> : null}
      {!viewer.error && viewer.loading ? <div className="empty-state">正在扫描 Windows 服务...</div> : null}
      {!viewer.error && !viewer.loading ? (
        viewer.items.length ? (
          <>
            <div className="service-scan-summary">共发现 {viewer.items.length} 个候选服务，可新增 {availableCount} 个</div>
            <div className="docker-panel-list">
              {viewer.items.map((item) => (
                <article key={item.name} className="docker-panel-item">
                  <div className="docker-panel-head">
                    <strong>{item.programName || item.displayName || item.name}</strong>
                    <div className="service-scan-actions">
                      <span className={`status-pill ${statusTone(toWindowsServiceStatus(item.state))}`}><span className="status-dot" />{item.state || "未知"}</span>
                      <button type="button" className="ghost-button small-button" onClick={() => onAdd(item)} disabled={item.added || viewer.adding === item.name}>
                        <Icon type="plus" className="button-icon" />
                        <span>{item.added ? "已新增" : viewer.adding === item.name ? "新增中..." : "一键新增"}</span>
                      </button>
                    </div>
                  </div>
                  <div className="docker-panel-meta">
                    <span>服务名：{item.name}</span>
                    <span>类型：{item.type || "generic"}</span>
                    <span>部署位置：{item.installPath || "-"}</span>
                    <span>程序路径：{item.executable || "-"}</span>
                    <span>监听端口：{item.ports?.length ? item.ports.join(", ") : "未监听"}</span>
                  </div>
                  {item.description ? <div className="service-scan-description">{item.description}</div> : null}
                </article>
              ))}
            </div>
          </>
        ) : <div className="empty-state">未发现命中服务关键字且可识别的 Windows 服务</div>
      ) : null}
    </div>
  );
}
