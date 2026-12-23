import { useEffect, useState } from "react";

// Uptime counts locally every second. CPU and memory are still refreshed when
// the backend metrics samples arrive.
export function useResourceUptime(metrics) {
  const running = Boolean(metrics?.running);
  const startedAt = Date.parse(metrics?.startedAt || "");
  const sampledAt = Date.parse(metrics?.sampledAt || "");
  const sampled = Number.isFinite(sampledAt);
  const baseUptime = Number.isFinite(metrics?.uptimeSeconds) ? metrics.uptimeSeconds : 0;
  const [now, setNow] = useState(() => Date.now());

  useEffect(() => {
    if (!running) return undefined;
    setNow(Date.now());
    const timer = window.setInterval(() => setNow(Date.now()), 1000);
    return () => window.clearInterval(timer);
  }, [running, metrics?.sampledAt, metrics?.uptimeSeconds]);

  if (!running) return 0;
  if (Number.isFinite(startedAt)) return Math.max(0, (now - startedAt) / 1000);
  if (!sampled) return baseUptime;
  return Math.max(0, baseUptime + (now - sampledAt) / 1000);
}
