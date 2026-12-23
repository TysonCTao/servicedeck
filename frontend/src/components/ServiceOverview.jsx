import { formatMetricPercent } from "../utils/format";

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
      label: "运行中",
      value: `${counts.running} / ${counts.all}`,
      ratio: counts.running / total,
    },
    {
      key: "stopped",
      label: "已停止",
      value: `${counts.stopped} / ${counts.all}`,
      ratio: counts.stopped / total,
    },
    {
      key: "unknown",
      label: "待确认",
      value: `${counts.unknown} / ${counts.all}`,
      ratio: counts.unknown / total,
    },
    {
      key: "cpu",
      label: "平均 CPU 占用",
      value: averageCpu === null ? "—" : formatMetricPercent(averageCpu),
      ratio: averageCpu === null ? 0 : averageCpu / 100,
    },
    {
      key: "memory",
      label: "服务内存占用",
      value: totalMemory === null ? "—" : formatMetricPercent(totalMemory),
      ratio: totalMemory === null ? 0 : totalMemory / 100,
    },
  ];

  return (
    <section className="service-overview" aria-label="服务概览">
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
