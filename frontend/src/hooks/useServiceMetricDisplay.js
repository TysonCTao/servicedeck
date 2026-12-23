import { useResourceUptime } from "./useResourceUptime";
import { formatMetricPercent, formatUptime } from "../utils/format";

// Shared display values for card and list metric groups.
export function useServiceMetricDisplay(metrics) {
  const running = Boolean(metrics?.running);
  const uptimeSeconds = useResourceUptime(metrics);
  return {
    running,
    uptimeLabel: running ? formatUptime(uptimeSeconds) : "—",
    cpuLabel: running ? formatMetricPercent(metrics.cpuPercent) : "—",
    memoryLabel: running ? formatMetricPercent(metrics.memoryPercent) : "—",
    tooltip: running
      ? "CPU 占比按整机 CPU 计算"
      : (metrics?.error || (metrics ? "服务未运行，暂无资源数据" : "正在采集资源数据")),
  };
}
