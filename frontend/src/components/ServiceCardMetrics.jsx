import { useServiceMetricDisplay } from "../hooks/useServiceMetricDisplay";

export default function ServiceCardMetrics({ metrics }) {
  const display = useServiceMetricDisplay(metrics);
  const classes = ["service-metric-strip", display.running ? "active" : "empty"].join(" ");

  return (
    <div className={classes} title={display.tooltip}>
      <div className="service-metric-cell">
        <span className="service-metric-label">运行</span>
        <strong className="service-metric-value">{display.uptimeLabel}</strong>
      </div>
      <div className="service-metric-cell">
        <span className="service-metric-label">CPU</span>
        <strong className="service-metric-value">{display.cpuLabel}</strong>
      </div>
      <div className="service-metric-cell">
        <span className="service-metric-label">内存</span>
        <strong className="service-metric-value">{display.memoryLabel}</strong>
      </div>
    </div>
  );
}
