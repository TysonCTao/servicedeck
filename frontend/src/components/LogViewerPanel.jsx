import { useEffect, useRef } from "react";
import { LOG_REFRESH_INTERVAL_MS } from "../utils/constants";
import { t } from "../i18n";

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
          <strong>{item?.name || t("logs.viewer.title")}</strong>
          <p>{viewer.logPath || item?.logPath || t("logs.viewer.noPath")}</p>
        </div>
        <div className="log-viewer-actions">
          <button type="button" className="ghost-button small-button" onClick={onRefresh} disabled={viewer.loading}>{t("logs.viewer.refreshNow")}</button>
          {onToggleAutoRefresh ? (
            <button type="button" className="ghost-button small-button" onClick={onToggleAutoRefresh}>
              {autoRefresh ? t("logs.viewer.pauseAuto") : t("logs.viewer.resumeAuto")}
            </button>
          ) : null}
        </div>
      </div>
      <div className="log-viewer-meta">
        <span>{autoRefresh ? t("logs.viewer.autoEvery", { seconds: LOG_REFRESH_INTERVAL_MS / 1000 }) : t("logs.viewer.autoPaused")}</span>
        <span>{viewer.updatedAt ? t("logs.viewer.updatedAt", { time: viewer.updatedAt }) : t("logs.viewer.waiting")}</span>
      </div>
      {viewer.error ? <div className="feedback-banner">{viewer.error}</div> : null}
      <div ref={bodyRef} className="log-viewer-body">
        {viewer.content ? <pre>{viewer.content}</pre> : <div className="empty-state compact">{viewer.loading ? t("logs.viewer.loading") : t("logs.viewer.empty")}</div>}
      </div>
    </div>
  );
}
