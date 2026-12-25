import { useResourceUptime } from "./useResourceUptime";
import { formatMetricPercent, formatUptime } from "../utils/format";
import { t } from "../i18n";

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
      ? t("services.metrics.cpuTooltip")
      : (metrics?.error || (metrics ? t("services.metrics.stopped") : t("services.metrics.loading"))),
  };
}
