import { useEffect, useRef } from "react";
import { LOG_REFRESH_INTERVAL_MS } from "../utils/constants";

export default function LogViewerPanel({ item, viewer, onRefresh, autoRefresh = true, onToggleAutoRefresh }) {
  const bodyRef = useRef(null);

  useEffect(() => {
    if (!bodyRef.current) return;
    const { scrollHeight, clientHeight } = bodyRef.current;
    if (scrollHeight > clientHeight) {
      bodyRef.current.scrollTop = scrollHeight;
    }
  }, [viewer.content]);

  return (
    <div className="log-viewer-shell">
      <div className="log-viewer-toolbar">
        <div>
          <strong>{item?.name || "日志查看"}</strong>
          <p>{viewer.logPath || item?.logPath || "未配置日志文件路径"}</p>
        </div>
        <div className="log-viewer-actions">
          <button type="button" className="ghost-button small-button" onClick={onRefresh} disabled={viewer.loading}>立即刷新</button>
          {onToggleAutoRefresh ? (
            <button type="button" className="ghost-button small-button" onClick={onToggleAutoRefresh}>
              {autoRefresh ? "暂停自动刷新" : "继续自动刷新"}
            </button>
          ) : null}
        </div>
      </div>
      <div className="log-viewer-meta">
        <span>{autoRefresh ? `自动刷新：每 ${LOG_REFRESH_INTERVAL_MS / 1000} 秒` : "自动刷新：已暂停"}</span>
        <span>{viewer.updatedAt ? `最后更新时间 ${viewer.updatedAt}` : "等待日志数据"}</span>
      </div>
      {viewer.error ? <div className="feedback-banner">{viewer.error}</div> : null}
      <div ref={bodyRef} className="log-viewer-body">
        {viewer.content ? <pre>{viewer.content}</pre> : <div className="empty-state compact">{viewer.loading ? "正在读取日志..." : "日志文件暂无内容"}</div>}
      </div>
    </div>
  );
}
