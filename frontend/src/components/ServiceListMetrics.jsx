import { useServiceMetricDisplay } from "../hooks/useServiceMetricDisplay";

export default function ServiceListMetrics({ metrics }) {
  const display = useServiceMetricDisplay(metrics);
  const className = `service-row-metric${display.running ? "" : " empty"}`;

  return (
    <>
      <span className={className} title="运行时长">{display.uptimeLabel}</span>
      <span className={className} title={display.tooltip}>{display.cpuLabel}</span>
      <span className={className} title={display.tooltip}>{display.memoryLabel}</span>
    </>
  );
}
