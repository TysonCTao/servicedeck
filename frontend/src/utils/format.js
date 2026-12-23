export function nowLabel() {
  return new Date().toTimeString().slice(0, 8);
}

export function formatUptime(seconds) {
  if (!Number.isFinite(seconds) || seconds < 0) return "—";
  const total = Math.floor(seconds);
  const days = Math.floor(total / 86400);
  if (days > 0) return `${days} 天 ${Math.floor((total % 86400) / 3600)} 小时`;
  const hours = Math.floor(total / 3600);
  if (hours > 0) return `${hours} 小时 ${Math.floor((total % 3600) / 60)} 分`;
  const minutes = Math.floor(total / 60);
  if (minutes > 0) return `${minutes} 分 ${total % 60} 秒`;
  return `${total} 秒`;
}

export function formatMetricPercent(value) {
  if (!Number.isFinite(value)) return "—";
  const clamped = Math.max(0, value);
  if (clamped > 0 && clamped < 0.1) return "<0.1%";
  return `${clamped.toFixed(1)}%`;
}

// Some imported services keep their instance name in a trailing parenthesis,
// for example "Elasticsearch 7.15.0 (elasticsearch-9200)". Splitting it lets
// cards and rows show the primary name without losing the instance identifier.
export function splitDisplayName(value) {
  const name = String(value || "").trim();
  const match = name.match(/^(.*?)\s*\(([^()]*)\)\s*$/);
  if (!match) return { title: name, detail: "" };
  const title = match[1].trim();
  const detail = match[2].trim();
  if (!title || !detail) return { title: name, detail: "" };
  return { title, detail };
}

export function resolveFrontendServerUrl() {
  if (typeof window === "undefined" || !window.location) {
    return "";
  }

  const { protocol, origin } = window.location;
  if (/^https?:$/i.test(protocol)) {
    return origin;
  }
  return "内置桌面资源";
}
