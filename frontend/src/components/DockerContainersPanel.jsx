import Icon from "./Icon";
import { statusTone } from "../utils/status";

export default function DockerContainersPanel({ viewer, onAdd, onRetry }) {
  return (
    <div className="docker-panel-body docker-modal-body">
      {viewer.error ? (
        <div className="docker-error-state">
          <div className="empty-state">{viewer.error}</div>
          {onRetry ? (
            <button type="button" className="ghost-button small-button" onClick={onRetry} disabled={viewer.loading}>
              <Icon type="refresh" className="button-icon" />
              <span>重新检测</span>
            </button>
          ) : null}
        </div>
      ) : null}
      {!viewer.error && viewer.loading ? <div className="empty-state">正在读取 Docker 容器...</div> : null}
      {!viewer.error && !viewer.loading ? (
        viewer.items.length ? (
          <div className="docker-panel-list">
            {viewer.items.map((item) => (
              <article key={item.id || item.name} className="docker-panel-item">
                <div className="docker-panel-head">
                  <strong>{item.programName || item.name}</strong>
                  <div className="docker-panel-actions">
                    <span className={`status-pill ${statusTone(item.state === "running" ? "running" : "stopped")}`}><span className="status-dot" />{item.state === "running" ? "运行中" : "未运行"}</span>
                    {onAdd ? (
                      <button
                        type="button"
                        className="ghost-button small-button"
                        onClick={() => onAdd(item)}
                        disabled={item.added || viewer.adding === item.name}
                      >
                        <Icon type="plus" className="button-icon" />
                        <span>{item.added ? "已添加" : viewer.adding === item.name ? "添加中..." : "一键新增"}</span>
                      </button>
                    ) : null}
                  </div>
                </div>
                <div className="docker-panel-meta">
                  <span>容器名：{item.name}</span>
                  <span>镜像：{item.image || "-"}</span>
                  <span>类型：{item.type || "-"}</span>
                  <span>端口：{item.ports?.length ? item.ports.join(", ") : "未暴露"}</span>
                </div>
              </article>
            ))}
          </div>
        ) : <div className="empty-state">当前未检测到 Docker 容器</div>
      ) : null}
    </div>
  );
}
