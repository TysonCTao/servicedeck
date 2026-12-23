import { useEffect, useRef, useState } from "react";
import Icon from "./Icon";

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
}) {
  const [addMenuOpen, setAddMenuOpen] = useState(false);
  const addMenuRef = useRef(null);

  useEffect(() => {
    if (!addMenuOpen) return undefined;

    function handlePointerDown(event) {
      if (addMenuRef.current && !addMenuRef.current.contains(event.target)) {
        setAddMenuOpen(false);
      }
    }

    function handleKeyDown(event) {
      if (event.key === "Escape") {
        setAddMenuOpen(false);
      }
    }

    document.addEventListener("mousedown", handlePointerDown);
    document.addEventListener("keydown", handleKeyDown);
    return () => {
      document.removeEventListener("mousedown", handlePointerDown);
      document.removeEventListener("keydown", handleKeyDown);
    };
  }, [addMenuOpen]);

  const chips = [
    { key: "all", label: "全部", count: counts.all },
    { key: "running", label: "运行中", count: counts.running },
  ];
  if (counts.starting > 0) {
    chips.push({ key: "starting", label: "启动中", count: counts.starting });
  }
  chips.push({ key: "stopped", label: "已停止", count: counts.stopped });
  chips.push({ key: "unknown", label: "待确认", count: counts.unknown });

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
          <h1>服务</h1>
          <span>{counts.all} 个服务</span>
        </div>
        <div className="services-toolbar-actions">
          <button
            type="button"
            className={`toolbar-icon-button${refreshing ? " refreshing" : ""}`}
            onClick={onRefresh}
            disabled={refreshing}
            aria-label={refreshing ? "正在刷新状态" : "刷新状态"}
            aria-busy={refreshing}
            data-tooltip={refreshing ? "正在刷新状态" : "刷新状态"}
          >
            <Icon type="refresh" className="button-icon" />
          </button>
          <div className="add-menu" ref={addMenuRef}>
            <button
              type="button"
              className="toolbar-icon-button add-menu-toggle"
              aria-label="添加服务"
              aria-haspopup="menu"
              aria-expanded={addMenuOpen}
              data-tooltip="添加服务"
              onClick={() => setAddMenuOpen((current) => !current)}
            >
              <Icon type="plus" className="button-icon" />
            </button>
            {addMenuOpen ? (
              <div className="add-menu-panel" role="menu">
                <button type="button" role="menuitem" className="add-menu-item" onClick={runAddAction(onAddService)}>
                  <Icon type="plus" className="add-menu-icon" mono />
                  <span>新增服务</span>
                </button>
                {onScanWindows ? (
                  <button type="button" role="menuitem" className="add-menu-item" onClick={runAddAction(onScanWindows)}>
                    <Icon type="windows" className="add-menu-icon" mono />
                    <span>扫描 Windows 服务</span>
                  </button>
                ) : null}
                {onOpenDocker ? (
                  <button type="button" role="menuitem" className="add-menu-item" onClick={runAddAction(onOpenDocker)}>
                    <Icon type="docker" className="add-menu-icon" mono />
                    <span>Docker 容器</span>
                  </button>
                ) : null}
              </div>
            ) : null}
          </div>
        </div>
      </div>

      <div className="services-toolbar-filters">
        <div className="status-filter-row" role="group" aria-label="按状态筛选">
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
              placeholder="搜索名称、端口或备注..."
              aria-label="搜索服务"
            />
          </label>
          <div className="view-toggle" role="group" aria-label="视图切换">
            <button
              type="button"
              className={`view-toggle-button ${viewMode === "card" ? "active" : ""}`}
              aria-pressed={viewMode === "card"}
              onClick={() => onViewModeChange("card")}
            >
              卡片
            </button>
            <button
              type="button"
              className={`view-toggle-button ${viewMode === "list" ? "active" : ""}`}
              aria-pressed={viewMode === "list"}
              onClick={() => onViewModeChange("list")}
            >
              列表
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}
