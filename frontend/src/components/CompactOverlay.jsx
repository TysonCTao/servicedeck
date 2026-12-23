import { useEffect, useRef, useState } from "react";
import { Events } from "@wailsio/runtime";
import Icon from "./Icon";
import appIcon from "../assets/images/app-icon.png";
import ServiceResourceLine from "./ServiceResourceLine";
import { minimizeCompactToTray } from "../api/backend";
import { isRunningService, serviceStatusView } from "../utils/status";
import { splitDisplayName } from "../utils/format";
import { ENVIRONMENT_TYPES, NAVIGATE_VIEW_EVENT } from "../utils/constants";
import "./CompactOverlay.css";

const LOCK_UNLOCK_HOLD_MS = 800;
const UNLOCK_HINT_DURATION_MS = 1600;
const COLLAPSED_ENVIRONMENT_THRESHOLD = 4;
const ENVIRONMENT_TYPE_BY_KEY = new Map(ENVIRONMENT_TYPES.map((type) => [type.key, type]));
const ENVIRONMENT_TYPE_ORDER = new Map(ENVIRONMENT_TYPES.map((type, index) => [type.key, index]));

function compactEnvironmentLabel(typeKey) {
  const type = ENVIRONMENT_TYPE_BY_KEY.get(typeKey);
  if (!type) return typeKey || "";
  if (type.key === "cpp") return "C++";
  return type.label;
}

function compactEnvironmentVersion(version) {
  const cleaned = String(version || "").trim().replace(/^v/i, "");
  if (!cleaned) return "";
  const base = cleaned.split("+")[0].split("_")[0].split("-")[0];
  const parts = base.split(".").filter(Boolean);
  return parts.length > 1 ? parts.slice(0, 2).join(".") : (parts[0] || "");
}

function fullEnvironmentVersion(version) {
  return String(version || "").trim().replace(/^v/i, "") || "版本未知";
}

function MinimiseIcon() {
  return (
    <svg viewBox="0 0 16 16" aria-hidden="true">
      <path d="M3 8h10" />
    </svg>
  );
}

function ExpandIcon() {
  return (
    <svg viewBox="0 0 16 16" aria-hidden="true">
      <path d="M9.5 2.5h4v4" />
      <path d="M13.5 2.5L8.6 7.4" />
      <path d="M6.5 13.5h-4v-4" />
      <path d="M2.5 13.5l4.9-4.9" />
    </svg>
  );
}

function LockIcon({ unlocked = false }) {
  return (
    <svg viewBox="0 0 16 16" aria-hidden="true">
      <rect x="3.2" y="7" width="9.6" height="6.8" rx="1.8" />
      {unlocked
        ? <path d="M5.3 7V5.2a2.7 2.7 0 0 1 5.1-1.2" />
        : <path d="M5.3 7V5.2a2.7 2.7 0 0 1 5.4 0V7" />}
    </svg>
  );
}

function ChevronDownIcon() {
  return (
    <svg viewBox="0 0 16 16" aria-hidden="true">
      <path d="M4 6.2l4 4 4-4" />
    </svg>
  );
}

function ChevronRightIcon() {
  return (
    <svg viewBox="0 0 16 16" aria-hidden="true">
      <path d="M6 3.2l4.8 4.8L6 12.8" />
    </svg>
  );
}

export default function CompactOverlay({ services, metrics, environments = [], onRestore }) {
  const [selectionMode, setSelectionMode] = useState(false);
  const [locked, setLocked] = useState(false);
  const [unlockHolding, setUnlockHolding] = useState(false);
  const [unlockHintVisible, setUnlockHintVisible] = useState(false);
  const [unlockHintKey, setUnlockHintKey] = useState(0);
  const [unlockPulse, setUnlockPulse] = useState(false);
  const [openEnvironmentGroup, setOpenEnvironmentGroup] = useState("");
  const unlockTimerRef = useRef(null);
  const unlockHintTimerRef = useRef(null);
  const unlockPulseTimerRef = useRef(null);

  useEffect(() => {
    return () => {
      if (unlockTimerRef.current) {
        window.clearTimeout(unlockTimerRef.current);
        unlockTimerRef.current = null;
      }
      if (unlockHintTimerRef.current) {
        window.clearTimeout(unlockHintTimerRef.current);
        unlockHintTimerRef.current = null;
      }
      if (unlockPulseTimerRef.current) {
        window.clearTimeout(unlockPulseTimerRef.current);
        unlockPulseTimerRef.current = null;
      }
    };
  }, []);

  useEffect(() => {
    function syncShiftKey(event) {
      if (event.key !== "Shift") return;
      setSelectionMode(event.type === "keydown");
    }

    function syncPointer(event) {
      setSelectionMode(Boolean(event.shiftKey));
    }

    function clearSelectionMode() {
      setSelectionMode(false);
    }

    window.addEventListener("keydown", syncShiftKey);
    window.addEventListener("keyup", syncShiftKey);
    window.addEventListener("mousemove", syncPointer);
    window.addEventListener("blur", clearSelectionMode);
    return () => {
      window.removeEventListener("keydown", syncShiftKey);
      window.removeEventListener("keyup", syncShiftKey);
      window.removeEventListener("mousemove", syncPointer);
      window.removeEventListener("blur", clearSelectionMode);
    };
  }, []);

  useEffect(() => {
    if (!openEnvironmentGroup) return undefined;

    function closePopover(event) {
      const target = event.target;
      if (target instanceof Element && target.closest(".compact-version-toggle, .compact-version-popover")) {
        return;
      }
      setOpenEnvironmentGroup("");
    }

    function closeOnEscape(event) {
      if (event.key === "Escape") setOpenEnvironmentGroup("");
    }

    document.addEventListener("pointerdown", closePopover, true);
    document.addEventListener("keydown", closeOnEscape);
    return () => {
      document.removeEventListener("pointerdown", closePopover, true);
      document.removeEventListener("keydown", closeOnEscape);
    };
  }, [openEnvironmentGroup]);

  useEffect(() => {
    if (!openEnvironmentGroup) return;
    const group = environments.reduce((count, item) => count + (item.type === openEnvironmentGroup ? 1 : 0), 0);
    if (group < COLLAPSED_ENVIRONMENT_THRESHOLD) {
      setOpenEnvironmentGroup("");
    }
  }, [environments, openEnvironmentGroup]);

  const sortedItems = services
    .filter(isRunningService)
    .sort((left, right) => left.name.localeCompare(right.name, "zh-CN"));

  const sortedEnvironments = [...environments].sort((left, right) => {
    const leftOrder = ENVIRONMENT_TYPE_ORDER.get(left.type) ?? ENVIRONMENT_TYPES.length;
    const rightOrder = ENVIRONMENT_TYPE_ORDER.get(right.type) ?? ENVIRONMENT_TYPES.length;
    if (leftOrder !== rightOrder) return leftOrder - rightOrder;
    if (Boolean(left.active) !== Boolean(right.active)) return left.active ? -1 : 1;
    return String(right.version || "").localeCompare(String(left.version || ""), "zh-CN", { numeric: true });
  });

  const environmentGroups = [];
  const environmentGroupMap = new Map();
  sortedEnvironments.forEach((item) => {
    let group = environmentGroupMap.get(item.type);
    if (!group) {
      const type = ENVIRONMENT_TYPE_BY_KEY.get(item.type);
      group = {
        key: item.type,
        label: compactEnvironmentLabel(item.type),
        icon: type?.icon || "program",
        entries: [],
        versions: [],
        versionMap: new Map(),
      };
      environmentGroupMap.set(item.type, group);
      environmentGroups.push(group);
    }
    group.entries.push(item);
    const version = compactEnvironmentVersion(item.version);
    if (version) {
      let versionInfo = group.versionMap.get(version);
      if (!versionInfo) {
        versionInfo = { key: version, label: version, active: false };
        group.versionMap.set(version, versionInfo);
        group.versions.push(versionInfo);
      }
      if (item.active) versionInfo.active = true;
    }
  });

  async function openMainView(view) {
    setOpenEnvironmentGroup("");
    try {
      await Events.Emit(NAVIGATE_VIEW_EVENT, view);
    } catch {
      // Navigation is best-effort; the window switch below still has to happen.
    }
    await onRestore?.();
  }

  function clearUnlockHint() {
    if (unlockHintTimerRef.current) {
      window.clearTimeout(unlockHintTimerRef.current);
      unlockHintTimerRef.current = null;
    }
    setUnlockHintVisible(false);
  }

  function showUnlockHint() {
    setUnlockHintKey((value) => value + 1);
    setUnlockHintVisible(true);
    if (unlockHintTimerRef.current) {
      window.clearTimeout(unlockHintTimerRef.current);
      unlockHintTimerRef.current = null;
    }
    unlockHintTimerRef.current = window.setTimeout(() => {
      unlockHintTimerRef.current = null;
      setUnlockHintVisible(false);
    }, UNLOCK_HINT_DURATION_MS);
  }

  function clearUnlockPulse() {
    if (unlockPulseTimerRef.current) {
      window.clearTimeout(unlockPulseTimerRef.current);
      unlockPulseTimerRef.current = null;
    }
    setUnlockPulse(false);
  }

  function triggerUnlockPulse() {
    setUnlockPulse(true);
    if (unlockPulseTimerRef.current) {
      window.clearTimeout(unlockPulseTimerRef.current);
    }
    unlockPulseTimerRef.current = window.setTimeout(() => {
      unlockPulseTimerRef.current = null;
      setUnlockPulse(false);
    }, 380);
  }

  function cancelUnlockHold() {
    if (unlockTimerRef.current) {
      window.clearTimeout(unlockTimerRef.current);
      unlockTimerRef.current = null;
    }
    setUnlockHolding(false);
  }

  function handleLockPressStart(event) {
    if (event.pointerType === "mouse" && event.button !== 0) return;
    clearUnlockPulse();
    if (!locked) {
      clearUnlockHint();
      setLocked(true);
      return;
    }
    showUnlockHint();
    if (unlockTimerRef.current) return;
    setUnlockHolding(true);
    unlockTimerRef.current = window.setTimeout(() => {
      unlockTimerRef.current = null;
      setUnlockHolding(false);
      setLocked(false);
      clearUnlockHint();
      triggerUnlockPulse();
    }, LOCK_UNLOCK_HOLD_MS);
  }

  function handleLockPressEnd() {
    if (unlockTimerRef.current) {
      window.clearTimeout(unlockTimerRef.current);
      unlockTimerRef.current = null;
    }
    setUnlockHolding(false);
  }

  const environmentCount = environmentGroups.length;
  const lastEnvironmentRowStart = Math.max(0, environmentCount - (environmentCount % 2 || 2));

  return (
    <main className="compact-shell">
      <section className={`compact-card${selectionMode ? " selecting" : ""}${locked ? " locked" : ""}`}>
        <header className="compact-header">
          <div className="compact-identity">
            <img className="compact-app-icon" src={appIcon} alt="" draggable={false} />
            <div className="compact-identity-text">
              <strong>ServiceDeck</strong>
              <span>{services.length} 个服务 · {environmentCount} 个环境</span>
            </div>
          </div>
          <div className="compact-header-actions">
            <button
              type="button"
              className="compact-header-button"
              aria-label="最小化到托盘"
              title="最小化到托盘"
              onClick={() => { void minimizeCompactToTray().catch(() => {}); }}
            >
              <MinimiseIcon />
            </button>
            <button
              type="button"
              className="compact-header-button"
              aria-label="放大到主窗口"
              title="放大到主窗口"
              onClick={onRestore}
            >
              <ExpandIcon />
            </button>
            <span className="compact-lock-control">
              <button
                type="button"
                className={`compact-header-button${locked ? " active" : ""}${unlockHolding ? " holding" : ""}${unlockPulse ? " unlocked" : ""}`}
                aria-label={locked ? "已锁定位置，长按解锁" : "锁定位置"}
                aria-pressed={locked}
                title={locked ? "长按解锁" : "锁定位置"}
                onPointerDown={handleLockPressStart}
                onPointerUp={handleLockPressEnd}
                onPointerCancel={cancelUnlockHold}
                onPointerLeave={cancelUnlockHold}
                onBlur={cancelUnlockHold}
              >
                <LockIcon unlocked={!locked} />
                {unlockHolding ? (
                  <svg className="compact-lock-progress" viewBox="0 0 24 24" aria-hidden="true">
                    <circle cx="12" cy="12" r="10.1" pathLength="100" />
                  </svg>
                ) : null}
              </button>
              {unlockHintVisible ? (
                <span key={unlockHintKey} className="compact-unlock-hint" role="status" aria-live="polite">
                  长按解锁
                </span>
              ) : null}
            </span>
            <button
              type="button"
              className="compact-header-button"
              aria-label="打开设置"
              title="打开设置"
              onClick={() => { void openMainView("settings"); }}
            >
              <Icon type="gear" className="compact-header-icon" />
            </button>
          </div>
        </header>

        <section className="compact-section compact-services-section">
          <div className="compact-section-head">
            <div className="compact-section-title">
              <span className="compact-running-dot" aria-hidden="true" />
              <span>运行中的服务</span>
            </div>
            <span className="compact-section-count">{sortedItems.length} 个运行中</span>
          </div>
          <div className="compact-list">
            {sortedItems.length ? sortedItems.map((item) => {
              const view = serviceStatusView(item);
              const identity = splitDisplayName(item.name);
              const compactName = identity.detail || identity.title;
              return (
                <div key={item.id} className="compact-item" title={view.error || undefined}>
                  <div className="compact-item-main">
                    <span className="compact-name" title={item.name} aria-label={item.name}>{compactName}</span>
                    <span className={`status-pill ${view.tone}`}>
                      <span className="status-dot" />
                      {view.label}
                    </span>
                  </div>
                  <ServiceResourceLine metrics={metrics?.[item.id] || null} className="compact-metrics" />
                </div>
              );
            }) : <div className="compact-empty">暂无运行中的服务</div>}
          </div>
        </section>

        <section className="compact-section compact-environment-section">
          <div className="compact-section-head">
            <div className="compact-section-title">
              <Icon type="environment" className="compact-section-icon" />
              <span>开发环境</span>
            </div>
            <button
              type="button"
              className="compact-section-link"
              aria-label="查看全部开发环境"
              onClick={() => { void openMainView("environments"); }}
            >
              <span>{environmentCount} 个已安装</span>
              <ChevronRightIcon />
            </button>
          </div>
          <div className="compact-environment-grid">
            {environmentGroups.length ? environmentGroups.map((group, index) => {
              const collapsed = group.entries.length >= COLLAPSED_ENVIRONMENT_THRESHOLD;
              const open = collapsed && openEnvironmentGroup === group.key;
              const alignRight = index % 2 === 1;
              const placeAbove = index >= lastEnvironmentRowStart;
              const popoverId = `compact-environment-versions-${group.key}`;
              return (
                <div
                  key={group.key}
                  className={`compact-environment-card${open ? " open" : ""}${alignRight ? " align-right" : ""}${placeAbove ? " popover-above" : ""}`}
                >
                  <span className="compact-environment-icon">
                    <Icon type={group.icon} className="compact-environment-icon-img" />
                  </span>
                  <span className="compact-environment-name">{group.label}</span>
                  {collapsed ? (
                    <button
                      type="button"
                      className={`compact-version-toggle${open ? " open" : ""}`}
                      aria-expanded={open}
                      aria-haspopup="dialog"
                      aria-controls={popoverId}
                      title={`查看 ${group.label} 的全部版本`}
                      onClick={() => setOpenEnvironmentGroup(open ? "" : group.key)}
                    >
                      <span>{group.entries.length} 个版本</span>
                      <ChevronDownIcon />
                    </button>
                  ) : (
                    <span className="compact-environment-versions">
                      {group.versions.length ? group.versions.map((version) => (
                        <span
                          key={version.key}
                          className={`compact-version-tag${version.active ? " active" : ""}`}
                          title={version.active ? `${version.label}（当前默认版本）` : version.label}
                        >
                          {version.active ? <span className="compact-version-dot" aria-hidden="true" /> : null}
                          {version.label}
                        </span>
                      )) : <span className="compact-version-tag">未知</span>}
                    </span>
                  )}
                  {open ? (
                    <div id={popoverId} className="compact-version-popover" role="dialog" aria-label={`${group.label} 版本`}>
                      <strong className="compact-version-popover-title">{group.label} 版本</strong>
                      <div className="compact-version-list">
                        {group.entries.map((entry) => (
                          <div key={entry.id} className={`compact-version-row${entry.active ? " active" : ""}`}>
                            <span className={`compact-version-dot${entry.active ? "" : " placeholder"}`} aria-hidden="true" />
                            <span className="compact-version-value">{fullEnvironmentVersion(entry.version)}</span>
                            {entry.variant ? <span className="compact-version-variant">{entry.variant}</span> : null}
                            {entry.active ? <span className="compact-version-default">默认</span> : null}
                          </div>
                        ))}
                      </div>
                    </div>
                  ) : null}
                </div>
              );
            }) : <div className="compact-environment-empty">暂无环境</div>}
          </div>
        </section>
      </section>
    </main>
  );
}
