import { useResourceUptime } from "../hooks/useResourceUptime";
import { formatMetricPercent, formatUptime } from "../utils/format";
import { t } from "../i18n";

export default function ServiceResourceLine({ metrics, className = "" }) {
  const running = Boolean(metrics?.running);
  const uptimeSeconds = useResourceUptime(metrics);
  const title = running
    ? t("services.metrics.cpuTooltip")
    : (metrics?.error || (metrics ? t("services.metrics.stopped") : t("services.metrics.loading")));
  const classes = ["resource-line", running ? "active" : "empty", className].filter(Boolean).join(" ");

  return (
    <div className={classes} title={title}>
      <span>{t("services.metrics.uptime", { value: running ? formatUptime(uptimeSeconds) : "—" })}</span>
      <span className="resource-sep" aria-hidden="true">·</span>
      <span>CPU {running ? formatMetricPercent(metrics.cpuPercent) : "—"}</span>
      <span className="resource-sep" aria-hidden="true">·</span>
      <span>{t("services.metrics.memory", { value: running ? formatMetricPercent(metrics.memoryPercent) : "—" })}</span>
    </div>
  );
}
