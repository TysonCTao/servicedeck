import { useEffect, useMemo, useRef, useState } from "react";
import { Clipboard } from "@wailsio/runtime";
import Select from "./common/Select";

export default function LogsView({ logs, onClearLogs, onExportLogs, filterPreset = null }) {
  const [serviceFilter, setServiceFilter] = useState("all");
  const [resultFilter, setResultFilter] = useState("all");
  const [query, setQuery] = useState("");
  const [presetServiceLabel, setPresetServiceLabel] = useState("");
  const [expandedKeys, setExpandedKeys] = useState({});
  const [copiedKey, setCopiedKey] = useState("");
  const copyTimerRef = useRef(null);

  useEffect(() => {
    if (!filterPreset) return;
    setServiceFilter(filterPreset.serviceId || "all");
    setResultFilter(filterPreset.result || "all");
    setQuery("");
    setPresetServiceLabel(filterPreset.serviceLabel || "");
  }, [filterPreset]);

  useEffect(() => () => {
    if (copyTimerRef.current) {
      window.clearTimeout(copyTimerRef.current);
    }
  }, []);

  const entries = useMemo(() => {
    const seen = new Map();
    return logs.map((log) => {
      const serviceKey = log.serviceId || "system";
      const base = [
        log.time,
        serviceKey,
        log.action,
        log.command,
        log.success ? "ok" : "error",
        log.output,
        log.error,
      ].join("|");
      const count = seen.get(base) || 0;
      seen.set(base, count + 1);
      return { log, key: `${base}#${count}`, serviceKey };
    });
  }, [logs]);

  const serviceOptions = useMemo(() => {
    const options = new Map();
    entries.forEach(({ log, serviceKey }) => {
      if (!options.has(serviceKey)) {
        options.set(serviceKey, log.serviceName || log.serviceId || "系统日志");
      }
    });
    if (serviceFilter !== "all" && !options.has(serviceFilter)) {
      options.set(serviceFilter, presetServiceLabel || serviceFilter);
    }
    return Array.from(options, ([value, label]) => ({ value, label }));
  }, [entries, presetServiceLabel, serviceFilter]);

  const filteredEntries = useMemo(() => {
    const keyword = query.trim().toLowerCase();
    return entries.filter(({ log, serviceKey }) => {
      if (serviceFilter !== "all" && serviceKey !== serviceFilter) return false;
      if (resultFilter === "success" && !log.success) return false;
      if (resultFilter === "error" && log.success) return false;
      if (!keyword) return true;
      const haystack = [
        log.serviceName,
        log.serviceId,
        log.serviceType,
        log.action,
        log.command,
        log.workdir,
        log.output,
        log.error,
      ].filter(Boolean).join(" ").toLowerCase();
      return haystack.includes(keyword);
    });
  }, [entries, query, resultFilter, serviceFilter]);

  function isExpanded(entry) {
    if (Object.prototype.hasOwnProperty.call(expandedKeys, entry.key)) {
      return expandedKeys[entry.key];
    }
    return Boolean(entry.log.error);
  }

  function toggleExpanded(entry) {
    setExpandedKeys((current) => {
      const currentValue = Object.prototype.hasOwnProperty.call(current, entry.key)
        ? current[entry.key]
        : Boolean(entry.log.error);
      return { ...current, [entry.key]: !currentValue };
    });
  }

  async function handleCopy(entry) {
    const text = entry.log.command || "";
    if (!text) return;
    try {
      await Clipboard.SetText(text);
      setCopiedKey(entry.key);
      if (copyTimerRef.current) {
        window.clearTimeout(copyTimerRef.current);
      }
      copyTimerRef.current = window.setTimeout(() => setCopiedKey(""), 1600);
    } catch (error) {
      // Clipboard failures should not break the log view.
    }
  }

  const hasLogs = entries.length > 0;

  return (
    <section className="panel settings-card log-card">
      <div className="panel-header">
        <div>
          <h1>执行日志</h1>
          <p className="toolbar-subtitle">查看本机与服务器的操作、连接和脚本执行日志</p>
        </div>
        <div className="log-toolbar">
          <button type="button" className="ghost-button small-button" onClick={onExportLogs}>导出日志</button>
          <button type="button" className="ghost-button small-button" onClick={onClearLogs}>清空日志</button>
        </div>
      </div>

      <div className="log-filter-bar">
        <Select
          className="log-filter-select"
          value={serviceFilter}
          onChange={(event) => setServiceFilter(event.target.value)}
          aria-label="按服务筛选"
        >
          <option value="all">全部服务</option>
          {serviceOptions.map((option) => (
            <option key={option.value} value={option.value}>{option.label}</option>
          ))}
        </Select>
        <Select
          className="log-filter-select"
          value={resultFilter}
          onChange={(event) => setResultFilter(event.target.value)}
          aria-label="按结果筛选"
        >
          <option value="all">全部结果</option>
          <option value="success">仅成功</option>
          <option value="error">仅失败</option>
        </Select>
        <input
          className="log-filter-input"
          type="text"
          value={query}
          onChange={(event) => setQuery(event.target.value)}
          placeholder="搜索动作、命令或输出..."
          aria-label="搜索日志"
        />
        <span className="log-count">显示 {filteredEntries.length} / {entries.length} 条</span>
      </div>

      <div className="log-list">
        {filteredEntries.length ? filteredEntries.map((entry) => {
          const { log, key } = entry;
          const showDetails = isExpanded(entry);
          return (
            <article key={key} className="log-item">
              <div className="log-head">
                <div>
                  <strong>{log.serviceName || log.serviceId || "系统日志"}</strong>
                  <span>{log.serviceType ? ` · ${log.serviceType}` : ""}</span>
                </div>
                <span className={`log-status ${log.success ? "success" : "error"}`}>{log.success ? "成功" : "失败"}</span>
              </div>
              <div className="log-meta">{log.time} · {log.action}</div>
              <div className="log-actions">
                <button type="button" className="mini-action" onClick={() => toggleExpanded(entry)}>
                  {showDetails ? "收起详情" : "展开详情"}
                </button>
                <button
                  type="button"
                  className="mini-action"
                  onClick={() => handleCopy(entry)}
                  disabled={!log.command}
                >
                  {copiedKey === key ? "已复制" : "复制命令"}
                </button>
                {!showDetails && log.error ? <span className="log-error-preview">{log.error}</span> : null}
              </div>
              {showDetails ? (
                <>
                  <div className="log-block"><label>命令</label><code>{log.command || "-"}</code></div>
                  <div className="log-block"><label>目录</label><code>{log.workdir || "-"}</code></div>
                  <div className="log-block"><label>输出</label><pre>{log.output || "-"}</pre></div>
                  {log.error ? <div className="log-block"><label>错误</label><pre>{log.error}</pre></div> : null}
                </>
              ) : null}
            </article>
          );
        }) : (
          <div className="empty-state">
            {hasLogs
              ? "没有符合筛选条件的日志，试试调整筛选或搜索条件。"
              : "暂无执行日志。执行启动、停止、刷新状态或连接服务器后，会在这里看到完整记录。"}
          </div>
        )}
      </div>
    </section>
  );
}
