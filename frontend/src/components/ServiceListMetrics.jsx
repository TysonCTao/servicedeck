import { useServiceMetricDisplay } from "../hooks/useServiceMetricDisplay";
import { t } from "../i18n";

export default function ServiceListMetrics({ metrics }) {
  const display = useServiceMetricDisplay(metrics);
  const className = `service-row-metric${display.running ? "" : " empty"}`;

  return (
    <>
      <span className={className} title={t("vm.overview.uptime")}>{display.uptimeLabel}</span>
      <span className={className} title={display.tooltip}>{display.cpuLabel}</span>
      <span className={className} title={display.tooltip}>{display.memoryLabel}</span>
    </>
  );
}
