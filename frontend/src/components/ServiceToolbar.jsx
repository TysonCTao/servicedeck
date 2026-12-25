import { useEffect, useState } from "react";
import Icon from "./Icon";
import { t } from "../i18n";

export default function ServiceToolbar({
  counts,
  statusFilter,
  onStatusFilterChange,
  search,
  onSearchChange,
  viewMode,
  onViewModeChange,
  onRefresh,
  refreshing = false,
  onAddService,
  onScanWindows,
  onOpenDocker,
  onAddOllama,
  platform,
}) {
  const [addMenuOpen, setAddMenuOpen] = useState(false);

  useEffect(() => {
    if (!addMenuOpen) return undefined;

    function handleKeyDown(event) {
      if (event.key === "Escape") {
        setAddMenuOpen(false);
      }
    }

    document.addEventListener("keydown", handleKeyDown);
    return () => {
      document.removeEventListener("keydown", handleKeyDown);
    };
  }, [addMenuOpen]);

  const chips = [
    { key: "all", label: t("services.filter.all"), count: counts.all },
    { key: "running", label: t("status.running"), count: counts.running },
  ];
  if (counts.starting > 0) {
    chips.push({ key: "starting", label: t("status.starting"), count: counts.starting });
  }
  chips.push({ key: "stopped", label: t("status.stopped"), count: counts.stopped });
  chips.push({ key: "unknown", label: t("status.failedCheck"), count: counts.unknown });

  function runAddAction(callback) {
    return () => {
      setAddMenuOpen(false);
      callback();
    };
  }

  return (
    <div className="services-toolbar">
      <div className="services-toolbar-top">
        <div className="services-heading">
          <h1>{t("services.title")}</h1>
          <span>{t("services.count", { count: counts.all })}</span>
        </div>
        <div className="services-toolbar-actions">
          <button
            type="button"
            className={`toolbar-icon-button${refreshing ? " refreshing" : ""}`}
            onClick={onRefresh}
            disabled={refreshing}
            aria-label={t("common.refresh")}
            aria-busy={refreshing}
            data-tooltip={t("common.refresh")}
          >
            <Icon type="refresh" className="button-icon" />
          </button>
          <div className="add-menu">
            <button
              type="button"
              className="toolbar-icon-button add-menu-toggle"
              aria-label={t("services.action.add")}
              aria-haspopup="menu"
              aria-expanded={addMenuOpen}
              data-tooltip={t("services.action.add")}
              onClick={() => setAddMenuOpen((current) => !current)}
            >
              <Icon type="plus" className="button-icon" />
            </button>
            {addMenuOpen ? (
              <div className="add-menu-panel" role="menu">
                <button type="button" role="menuitem" className="add-menu-item" onClick={runAddAction(onAddService)}>
                  <Icon type="plus" className="add-menu-icon" mono />
                  <span>{t("services.menu.create")}</span>
                </button>
                {onScanWindows ? (
                  <button type="button" role="menuitem" className="add-menu-item" onClick={runAddAction(onScanWindows)}>
                    <Icon type="windows" className="add-menu-icon" mono />
                      <span>{platform === "windows" ? t("services.menu.scanWindows") : t("services.menu.scanSystem")}</span>
                  </button>
                ) : null}
                {onOpenDocker ? (
                  <button type="button" role="menuitem" className="add-menu-item" onClick={runAddAction(onOpenDocker)}>
                    <Icon type="docker" className="add-menu-icon" mono />
                    <span>{t("services.menu.docker")}</span>
                  </button>
                ) : null}
                {onAddOllama ? (
                  <button type="button" role="menuitem" className="add-menu-item" onClick={runAddAction(onAddOllama)}>
                    <Icon type="ollama" className="add-menu-icon" mono />
                    <span>{t("services.menu.ollama")}</span>
                  </button>
                ) : null}
              </div>
            ) : null}
          </div>
        </div>
      </div>

      <div className="services-toolbar-filters">
        <div className="status-filter-row" role="group" aria-label={t("services.filter.aria")}>
          {chips.map((chip) => (
            <button
              key={chip.key}
              type="button"
              className={`status-filter-chip ${statusFilter === chip.key ? "active" : ""}`}
              aria-pressed={statusFilter === chip.key}
              onClick={() => onStatusFilterChange(chip.key)}
            >
              <span>{chip.label}</span>
              <strong>{chip.count}</strong>
            </button>
          ))}
        </div>
        <div className="services-toolbar-tools">
          <label className="search-box services-search">
            <Icon type="search" className="search-icon" />
            <input
              type="text"
              value={search}
              onChange={(event) => onSearchChange(event.target.value)}
              placeholder={t("services.search.placeholder")}
              aria-label={t("services.search.aria")}
            />
          </label>
          <div className="view-toggle" role="group" aria-label={t("services.view.aria")}>
            <button
              type="button"
              className={`view-toggle-button ${viewMode === "card" ? "active" : ""}`}
              aria-pressed={viewMode === "card"}
              onClick={() => onViewModeChange("card")}
            >
              {t("services.view.card")}
            </button>
            <button
              type="button"
              className={`view-toggle-button ${viewMode === "list" ? "active" : ""}`}
              aria-pressed={viewMode === "list"}
              onClick={() => onViewModeChange("list")}
            >
              {t("services.view.list")}
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}
