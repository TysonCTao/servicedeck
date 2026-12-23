import { useResourceUptime } from "../hooks/useResourceUptime";
import { formatMetricPercent, formatUptime } from "../utils/format";

export default function ServiceResourceLine({ metrics, className = "" }) {
  const running = Boolean(metrics?.running);
  const uptimeSeconds = useResourceUptime(metrics);
  const title = running
    ? "CPU 占比按整机 CPU 计算"
    : (metrics?.error || (metrics ? "服务未运行，暂无资源数据" : "正在采集资源数据"));
  const classes = ["resource-line", running ? "active" : "empty", className].filter(Boolean).join(" ");

  return (
    <div className={classes} title={title}>
      <span>运行 {running ? formatUptime(uptimeSeconds) : "—"}</span>
      <span className="resource-sep" aria-hidden="true">·</span>
      <span>CPU {running ? formatMetricPercent(metrics.cpuPercent) : "—"}</span>
      <span className="resource-sep" aria-hidden="true">·</span>
      <span>内存 {running ? formatMetricPercent(metrics.memoryPercent) : "—"}</span>
    </div>
  );
}
