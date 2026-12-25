import { formatMetricPercent } from "../utils/format";
import { t } from "../i18n";

export default function ServiceOverview({ counts, metrics }) {
  const runningMetrics = Object.values(metrics || {}).filter((item) => item?.running);
  const cpuValues = runningMetrics.filter((item) => Number.isFinite(item.cpuPercent));
  const memoryValues = runningMetrics.filter((item) => Number.isFinite(item.memoryPercent));
  const averageCpu = cpuValues.length
    ? cpuValues.reduce((total, item) => total + item.cpuPercent, 0) / cpuValues.length
    : null;
  const totalMemory = memoryValues.length
    ? memoryValues.reduce((total, item) => total + item.memoryPercent, 0)
    : null;
  const total = Math.max(1, counts.all);
  const cards = [
    {
      key: "running",
      label: t("status.running"),
      value: `${counts.running} / ${counts.all}`,
      ratio: counts.running / total,
    },
    {
      key: "stopped",
      label: t("status.stopped"),
      value: `${counts.stopped} / ${counts.all}`,
      ratio: counts.stopped / total,
    },
    {
      key: "unknown",
      label: t("status.failedCheck"),
      value: `${counts.unknown} / ${counts.all}`,
      ratio: counts.unknown / total,
    },
    {
      key: "cpu",
      label: t("services.overview.avgCpu"),
      value: averageCpu === null ? "—" : formatMetricPercent(averageCpu),
      ratio: averageCpu === null ? 0 : averageCpu / 100,
    },
    {
      key: "memory",
      label: t("services.overview.memory"),
      value: totalMemory === null ? "—" : formatMetricPercent(totalMemory),
      ratio: totalMemory === null ? 0 : totalMemory / 100,
    },
  ];

  return (
    <section className="service-overview" aria-label={t("services.overview.aria")}>
      {cards.map((card) => (
        <div key={card.key} className={`overview-card overview-${card.key}`}>
          <div className="overview-card-top">
            <span className="overview-label">{card.label}</span>
            <strong className="overview-value">{card.value}</strong>
          </div>
          <span className="overview-track" aria-hidden="true">
            <span
              className="overview-fill"
              style={{ width: `${Math.min(100, Math.max(0, card.ratio * 100))}%` }}
            />
          </span>
        </div>
      ))}
    </section>
  );
}
