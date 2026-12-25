import { useEffect, useMemo, useRef, useState } from "react";
import { Clipboard } from "@wailsio/runtime";
import Select from "./common/Select";
import { t } from "../i18n";
import { logActionText, logServiceName, logTypeText } from "../utils/logText";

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
        logActionText(log),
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

  // Rebuilt on every render so the fallback label follows the active language.
  const serviceOptions = (() => {
    const options = new Map();
    entries.forEach(({ log, serviceKey }) => {
      if (!options.has(serviceKey)) {
        options.set(serviceKey, logServiceName(log));
      }
    });
    if (serviceFilter !== "all" && !options.has(serviceFilter)) {
      options.set(serviceFilter, presetServiceLabel || serviceFilter);
    }
    return Array.from(options, ([value, label]) => ({ value, label }));
  })();

  const filteredEntries = useMemo(() => {
    const keyword = query.trim().toLowerCase();
    return entries.filter(({ log, serviceKey }) => {
      if (serviceFilter !== "all" && serviceKey !== serviceFilter) return false;
      if (resultFilter === "success" && !log.success) return false;
      if (resultFilter === "error" && log.success) return false;
      if (!keyword) return true;
      const haystack = [
        logServiceName(log),
        log.serviceId,
        logTypeText(log),
        logActionText(log),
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
          <h1>{t("logs.title")}</h1>
          <p className="toolbar-subtitle">{t("logs.subtitle")}</p>
        </div>
        <div className="log-toolbar">
          <button type="button" className="ghost-button small-button" onClick={onExportLogs}>{t("logs.export")}</button>
          <button type="button" className="ghost-button small-button" onClick={onClearLogs}>{t("logs.clear")}</button>
        </div>
      </div>

      <div className="log-filter-bar">
        <Select
          className="log-filter-select"
          value={serviceFilter}
          onChange={(event) => setServiceFilter(event.target.value)}
          aria-label={t("logs.filter.serviceAria")}
        >
          <option value="all">{t("logs.filter.allServices")}</option>
          {serviceOptions.map((option) => (
            <option key={option.value} value={option.value}>{option.label}</option>
          ))}
        </Select>
        <Select
          className="log-filter-select"
          value={resultFilter}
          onChange={(event) => setResultFilter(event.target.value)}
          aria-label={t("logs.filter.resultAria")}
        >
          <option value="all">{t("logs.filter.allResults")}</option>
          <option value="success">{t("logs.filter.successOnly")}</option>
          <option value="error">{t("logs.filter.errorOnly")}</option>
        </Select>
        <input
          className="log-filter-input"
          type="text"
          value={query}
          onChange={(event) => setQuery(event.target.value)}
          placeholder={t("logs.searchPlaceholder")}
          aria-label={t("logs.searchAria")}
        />
        <span className="log-count">{t("logs.count", { shown: filteredEntries.length, total: entries.length })}</span>
      </div>

      <div className="log-list">
        {filteredEntries.length ? filteredEntries.map((entry) => {
          const { log, key } = entry;
          const showDetails = isExpanded(entry);
          const typeText = logTypeText(log);
          return (
            <article key={key} className="log-item">
              <div className="log-head">
                <div>
                  <strong>{logServiceName(log)}</strong>
                  <span>{typeText ? ` · ${typeText}` : ""}</span>
                </div>
                <span className={`log-status ${log.success ? "success" : "error"}`}>{log.success ? t("common.success") : t("common.failure")}</span>
              </div>
              <div className="log-meta">{log.time} · {logActionText(log)}</div>
              <div className="log-actions">
                <button type="button" className="mini-action" onClick={() => toggleExpanded(entry)}>
                  {showDetails ? t("logs.collapse") : t("logs.expand")}
                </button>
                <button
                  type="button"
                  className="mini-action"
                  onClick={() => handleCopy(entry)}
                  disabled={!log.command}
                >
                  {copiedKey === key ? t("logs.copied") : t("logs.copyCommand")}
                </button>
                {!showDetails && log.error ? <span className="log-error-preview">{log.error}</span> : null}
              </div>
              {showDetails ? (
                <>
                  <div className="log-block"><label>{t("logs.field.command")}</label><code>{log.command || "-"}</code></div>
                  <div className="log-block"><label>{t("logs.field.workdir")}</label><code>{log.workdir || "-"}</code></div>
                  <div className="log-block"><label>{t("logs.field.output")}</label><pre>{log.output || "-"}</pre></div>
                  {log.error ? <div className="log-block"><label>{t("logs.field.error")}</label><pre>{log.error}</pre></div> : null}
                </>
              ) : null}
            </article>
          );
        }) : (
          <div className="empty-state">
            {hasLogs
              ? t("logs.emptyFiltered")
              : t("logs.empty")}
          </div>
        )}
      </div>
    </section>
  );
}
