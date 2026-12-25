import { useServiceMetricDisplay } from "../hooks/useServiceMetricDisplay";
import { t } from "../i18n";

export default function ServiceCardMetrics({ metrics }) {
  const display = useServiceMetricDisplay(metrics);
  const classes = ["service-metric-strip", display.running ? "active" : "empty"].join(" ");

  return (
    <div className={classes}>
      <div className="service-metric-cell">
        <span className="service-metric-label">{t("services.metrics.uptimeLabel")}</span>
        <strong className="service-metric-value">{display.uptimeLabel}</strong>
      </div>
      <div className="service-metric-cell">
        <span className="service-metric-label">CPU</span>
        <strong className="service-metric-value">{display.cpuLabel}</strong>
      </div>
      <div className="service-metric-cell">
        <span className="service-metric-label">{t("services.metrics.memoryLabel")}</span>
        <strong className="service-metric-value">{display.memoryLabel}</strong>
      </div>
    </div>
  );
}
