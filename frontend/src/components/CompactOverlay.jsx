import { useEffect, useLayoutEffect, useRef, useState } from "react";
import { Clipboard, Events, Window as WailsWindow } from "@wailsio/runtime";
import Icon from "./Icon";
import CompactContextMenu from "./CompactContextMenu";
import Select from "./common/Select";
import ThemedAppIcon from "./ThemedAppIcon";
import ServiceResourceLine from "./ServiceResourceLine";
import { minimizeCompactToTray, persistCompactWindowBounds, quitServiceDeck, setCompactViewCounts } from "../api/backend";
import { isRunningService, serviceStatusView } from "../utils/status";
import { splitDisplayName } from "../utils/format";
import { ENVIRONMENT_TYPES, NAVIGATE_VIEW_EVENT } from "../utils/constants";
import { serverProviderIcon } from "../utils/serverProviders";
import { t } from "../i18n";
import "./CompactOverlay.css";

const LOCK_UNLOCK_HOLD_MS = 800;
const UNLOCK_HINT_DURATION_MS = 1600;
const COLLAPSED_ENVIRONMENT_THRESHOLD = 4;
const VERSION_POPOVER_MAX_HEIGHT = 160;
const VERSION_POPOVER_GAP = 6;
const VERSION_POPOVER_EDGE_MARGIN = 20;
const COMPACT_TARGET_STORAGE_KEY = "servicedeck.compact-target";
const EMPTY_LIST = [];
// Keep in sync with domain.CompactMinWidth and domain.CompactMaxWidth in
// internal/domain/types.go.
const COMPACT_MIN_WIDTH = 360;
const COMPACT_MAX_WIDTH = 720;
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
  return String(version || "").trim().replace(/^v/i, "") || t("vm.env.versionUnknown");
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

function CopyIcon() {
  return (
    <svg viewBox="0 0 16 16" aria-hidden="true">
      <rect x="5.5" y="5.5" width="8" height="8" rx="1.8" />
      <path d="M3.5 10.5H3A1.5 1.5 0 0 1 1.5 9V3A1.5 1.5 0 0 1 3 1.5h6A1.5 1.5 0 0 1 10.5 3v.5" />
    </svg>
  );
}

function PowerIcon() {
  return (
    <svg viewBox="0 0 16 16" aria-hidden="true">
      <path d="M8 1.8v5.4" />
      <path d="M4.4 4.3a5 5 0 1 0 7.2 0" />
    </svg>
  );
}

function readCompactTarget() {
  if (typeof window === "undefined") return "local";
  try {
    return window.localStorage.getItem(COMPACT_TARGET_STORAGE_KEY) || "local";
  } catch (error) {
    return "local";
  }
}

export default function CompactOverlay({ services, metrics, environments = [], servers = [], accentColor = "", onRestore }) {
  const [targetId, setTargetId] = useState(readCompactTarget);
  const [selectionMode, setSelectionMode] = useState(false);
  const [locked, setLocked] = useState(false);
  const [alwaysOnTop, setAlwaysOnTop] = useState(false);
  const [unlockHolding, setUnlockHolding] = useState(false);
  const [unlockHintVisible, setUnlockHintVisible] = useState(false);
  const [unlockHintKey, setUnlockHintKey] = useState(0);
  const [unlockPulse, setUnlockPulse] = useState(false);
  const [openEnvironmentGroup, setOpenEnvironmentGroup] = useState("");
  const [contextMenu, setContextMenu] = useState(null);
  const [popoverLayout, setPopoverLayout] = useState({ key: "", above: false, maxHeight: VERSION_POPOVER_MAX_HEIGHT });
  const [resizingSide, setResizingSide] = useState("");
  const popoverRef = useRef(null);
  const resizeSessionRef = useRef(null);
  const unlockTimerRef = useRef(null);
  const unlockHintTimerRef = useRef(null);
  const unlockPulseTimerRef = useRef(null);
  const lastCompactViewCountsRef = useRef("");

  const targetServer = targetId !== "local" ? servers.find((item) => item.id === targetId) : null;
  const viewingLocal = targetId === "local" || !targetServer;
  const activeServices = viewingLocal ? services : (targetServer?.services || EMPTY_LIST);
  const activeEnvironments = viewingLocal ? environments : (targetServer?.environments || EMPTY_LIST);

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

  useEffect(() => () => {
    const session = resizeSessionRef.current;
    if (session?.frame) window.cancelAnimationFrame(session.frame);
    resizeSessionRef.current = null;
    document.body.classList.remove("compact-resizing");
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

    function closeOnEscape(event) {
      if (event.key === "Escape") setOpenEnvironmentGroup("");
    }

    document.addEventListener("keydown", closeOnEscape);
    return () => {
      document.removeEventListener("keydown", closeOnEscape);
    };
  }, [openEnvironmentGroup]);

  useEffect(() => {
    if (!openEnvironmentGroup) return;
    const group = activeEnvironments.reduce((count, item) => count + (item.type === openEnvironmentGroup ? 1 : 0), 0);
    if (group < COLLAPSED_ENVIRONMENT_THRESHOLD) {
      setOpenEnvironmentGroup("");
    }
  }, [activeEnvironments, openEnvironmentGroup]);

  useEffect(() => {
    if (targetId === "local" || !servers.length) return;
    if (!servers.some((item) => item.id === targetId)) {
      setTargetId("local");
      try {
        window.localStorage.removeItem(COMPACT_TARGET_STORAGE_KEY);
      } catch (error) {
        // Ignore local persistence failures.
      }
    }
  }, [servers, targetId]);

  const activeRunningServiceCount = activeServices.filter(isRunningService).length;
  const activeEnvironmentGroupCount = new Set(activeEnvironments.map((item) => item.type)).size;
  useEffect(() => {
    const signature = `${activeRunningServiceCount}:${activeEnvironmentGroupCount}`;
    if (lastCompactViewCountsRef.current === signature) return;
    lastCompactViewCountsRef.current = signature;
    void setCompactViewCounts(activeRunningServiceCount, activeEnvironmentGroupCount).catch(() => {
      lastCompactViewCountsRef.current = "";
    });
  }, [activeRunningServiceCount, activeEnvironmentGroupCount]);

  function handleTargetChange(nextId) {
    setTargetId(nextId);
    setOpenEnvironmentGroup("");
    try {
      window.localStorage.setItem(COMPACT_TARGET_STORAGE_KEY, nextId);
    } catch (error) {
      // Ignore local persistence failures.
    }
  }

  function handleContextMenu(event) {
    event.preventDefault();
    event.stopPropagation();
    const selection = window.getSelection?.()?.toString().trim() || "";
    setOpenEnvironmentGroup("");
    setContextMenu({ x: event.clientX, y: event.clientY, selection });
  }

  function toggleLockFromMenu() {
    clearUnlockPulse();
    clearUnlockHint();
    cancelUnlockHold();
    setOpenEnvironmentGroup("");
    setLocked((value) => !value);
  }

  const sortedItems = activeServices
    .filter(isRunningService)
    .sort((left, right) => left.name.localeCompare(right.name, "zh-CN"));

  const sortedEnvironments = [...activeEnvironments].sort((left, right) => {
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

  useLayoutEffect(() => {
    if (!openEnvironmentGroup) {
      setPopoverLayout((current) => (
        current.key ? { key: "", above: false, maxHeight: VERSION_POPOVER_MAX_HEIGHT } : current
      ));
      return undefined;
    }

    function updatePopoverLayout() {
      const popover = popoverRef.current;
      const card = popover?.closest(".compact-environment-card");
      if (!card) return;

      const cardRect = card.getBoundingClientRect();
      const spaceBelow = window.innerHeight - cardRect.bottom - VERSION_POPOVER_GAP - VERSION_POPOVER_EDGE_MARGIN;
      const spaceAbove = cardRect.top - VERSION_POPOVER_GAP - VERSION_POPOVER_EDGE_MARGIN;
      const fitsBelow = spaceBelow >= VERSION_POPOVER_MAX_HEIGHT;
      const fitsAbove = spaceAbove >= VERSION_POPOVER_MAX_HEIGHT;
      const above = !fitsBelow && (fitsAbove || spaceAbove > spaceBelow);
      const available = Math.max(0, above ? spaceAbove : spaceBelow);
      const maxHeight = Math.max(0, Math.min(VERSION_POPOVER_MAX_HEIGHT, Math.floor(available)));

      setPopoverLayout((current) => (
        current.key === openEnvironmentGroup && current.above === above && current.maxHeight === maxHeight
          ? current
          : { key: openEnvironmentGroup, above, maxHeight }
      ));
    }

    updatePopoverLayout();
    window.addEventListener("resize", updatePopoverLayout);
    return () => window.removeEventListener("resize", updatePopoverLayout);
  }, [openEnvironmentGroup, environmentGroups.length]);

  async function toggleAlwaysOnTop() {
    const next = !alwaysOnTop;
    setAlwaysOnTop(next);
    try {
      await WailsWindow.SetAlwaysOnTop(next);
    } catch {
      setAlwaysOnTop(!next);
    }
  }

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
      setOpenEnvironmentGroup("");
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

  function resizeLimits() {
    const screen = window.screen;
    const availWidth = Number.isFinite(screen?.availWidth) && screen.availWidth > 0
      ? Math.round(screen.availWidth)
      : Math.round(window.innerWidth);
    const availLeft = Number.isFinite(screen?.availLeft) ? Math.round(screen.availLeft) : 0;
    return {
      left: availLeft,
      right: availLeft + availWidth,
      maxWidth: Math.max(COMPACT_MIN_WIDTH, Math.min(COMPACT_MAX_WIDTH, availWidth)),
    };
  }

  function resizeTarget(session, pointerScreenX) {
    const limits = session.limits;
    const deltaX = pointerScreenX - session.startScreenX;
    if (session.side === "left") {
      const rightEdge = session.startX + session.startWidth;
      let width = Math.round(session.startWidth - deltaX);
      width = Math.max(COMPACT_MIN_WIDTH, Math.min(limits.maxWidth, width));
      width = Math.min(width, rightEdge - limits.left);
      width = Math.max(COMPACT_MIN_WIDTH, width);
      return { x: rightEdge - width, width };
    }
    let width = Math.round(session.startWidth + deltaX);
    width = Math.max(COMPACT_MIN_WIDTH, Math.min(limits.maxWidth, width));
    width = Math.min(width, limits.right - session.startX);
    width = Math.max(COMPACT_MIN_WIDTH, width);
    return { x: session.startX, width };
  }

  function pushResize(session) {
    session.queue = session.queue.then(async () => {
      const targetX = session.targetX;
      const targetWidth = session.targetWidth;
      if (targetX !== session.appliedX) {
        await WailsWindow.SetPosition(targetX, session.startY);
        session.appliedX = targetX;
      }
      if (targetWidth !== session.appliedWidth) {
        await WailsWindow.SetSize(targetWidth, session.startHeight);
        session.appliedWidth = targetWidth;
      }
    }).catch(() => {});
    return session.queue;
  }

  function handleResizePointerDown(side, event) {
    if (event.button !== 0 || locked) return;
    event.preventDefault();
    const startWidth = Math.round(window.innerWidth);
    const startHeight = Math.round(window.innerHeight);
    const startX = Math.round(window.screenX);
    const startY = Math.round(window.screenY);
    resizeSessionRef.current = {
      side,
      pointerId: event.pointerId,
      startScreenX: event.screenX,
      startWidth,
      startHeight,
      startX,
      startY,
      targetX: startX,
      targetWidth: startWidth,
      appliedX: startX,
      appliedWidth: startWidth,
      limits: resizeLimits(),
      frame: 0,
      queue: Promise.resolve(),
    };
    event.currentTarget.setPointerCapture?.(event.pointerId);
    document.body.classList.add("compact-resizing");
    setResizingSide(side);
  }

  function handleResizePointerMove(event) {
    const session = resizeSessionRef.current;
    if (!session || session.pointerId !== event.pointerId) return;
    event.preventDefault();
    const target = resizeTarget(session, event.screenX);
    session.targetX = target.x;
    session.targetWidth = target.width;
    if (session.frame) return;
    session.frame = window.requestAnimationFrame(() => {
      session.frame = 0;
      if (resizeSessionRef.current === session) pushResize(session);
    });
  }

  function endResize(event, updateTarget = true) {
    const session = resizeSessionRef.current;
    if (!session || session.pointerId !== event.pointerId) return;
    if (updateTarget) {
      const target = resizeTarget(session, event.screenX);
      session.targetX = target.x;
      session.targetWidth = target.width;
    }
    if (session.frame) window.cancelAnimationFrame(session.frame);
    session.frame = 0;
    resizeSessionRef.current = null;
    document.body.classList.remove("compact-resizing");
    setResizingSide("");
    if (event.currentTarget?.hasPointerCapture?.(event.pointerId)) {
      event.currentTarget.releasePointerCapture(event.pointerId);
    }
    const changed = session.targetWidth !== session.startWidth || session.targetX !== session.startX;
    void pushResize(session)
      .then(() => (changed ? persistCompactWindowBounds() : undefined))
      .catch(() => {});
  }

  const environmentCount = environmentGroups.length;
  const contextMenuItems = [];
  if (contextMenu?.selection) {
    contextMenuItems.push(
      {
        key: "copy",
        label: t("compact.copySelection"),
        icon: <CopyIcon />,
        onSelect: () => { void Clipboard.SetText(contextMenu.selection).catch(() => {}); },
      },
      { key: "copy-separator", separator: true },
    );
  }
  contextMenuItems.push(
    {
      key: "restore",
      label: t("compact.restoreToMain"),
      icon: <ExpandIcon />,
      onSelect: () => { void onRestore?.(); },
    },
    {
      key: "settings",
      label: t("compact.openSettings"),
      icon: <Icon type="gear" className="compact-context-menu-image" />,
      onSelect: () => { void openMainView("settings"); },
    },
    { key: "window-separator", separator: true },
    {
      key: "always-on-top",
      label: t("compact.alwaysOnTop"),
      icon: <Icon type="pin" className="compact-context-menu-image" />,
      checked: alwaysOnTop,
      onSelect: () => { void toggleAlwaysOnTop(); },
    },
    {
      key: "lock",
      label: t("compact.lockAria"),
      icon: <LockIcon unlocked={!locked} />,
      checked: locked,
      onSelect: toggleLockFromMenu,
    },
    {
      key: "minimize",
      label: t("compact.minimizeToTray"),
      icon: <MinimiseIcon />,
      onSelect: () => { void minimizeCompactToTray().catch(() => {}); },
    },
    { key: "exit-separator", separator: true },
    {
      key: "quit",
      label: t("compact.quitApp"),
      icon: <PowerIcon />,
      danger: true,
      onSelect: () => { void quitServiceDeck().catch(() => {}); },
    },
  );

  return (
    <main className="compact-shell" onContextMenu={handleContextMenu}>
      <section className={`compact-card${selectionMode ? " selecting" : ""}${locked ? " locked" : ""}`}>
        <header className="compact-header">
          <div className="compact-identity">
            <ThemedAppIcon accentColor={accentColor} className="compact-app-icon" />
            <div className="compact-identity-text">
              <strong>ServiceDeck</strong>
              <span>{t("compact.summary", { services: activeServices.length, environments: environmentCount })}</span>
            </div>
          </div>
          <div className="compact-header-actions">
            <button
              type="button"
              className="compact-header-button"
              aria-label={t("compact.minimizeToTray")}
              title={t("compact.minimizeToTray")}
              onClick={() => { void minimizeCompactToTray().catch(() => {}); }}
            >
              <MinimiseIcon />
            </button>
            <button
              type="button"
              className="compact-header-button"
              aria-label={t("compact.restoreToMain")}
              title={t("compact.restoreToMain")}
              onClick={onRestore}
            >
              <ExpandIcon />
            </button>
            <span className="compact-lock-control">
              <button
                type="button"
                className={`compact-header-button${locked ? " active" : ""}${unlockHolding ? " holding" : ""}${unlockPulse ? " unlocked" : ""}`}
                aria-label={locked ? t("compact.lockedAria") : t("compact.lockAria")}
                aria-pressed={locked}
                title={locked ? t("compact.unlockHint") : t("compact.lockAria")}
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
                  {t("compact.unlockHint")}
                </span>
              ) : null}
            </span>
            <button
              type="button"
              className={`compact-header-button${alwaysOnTop ? " active" : ""}`}
              aria-label={alwaysOnTop ? t("vm.card.unpin") : t("compact.alwaysOnTop")}
              aria-pressed={alwaysOnTop}
              title={alwaysOnTop ? t("vm.card.unpin") : t("compact.alwaysOnTop")}
              onClick={() => { void toggleAlwaysOnTop(); }}
            >
              <Icon type="pin" className="compact-header-icon" />
            </button>
            <button
              type="button"
              className="compact-header-button"
              aria-label={t("compact.openSettings")}
              title={t("compact.openSettings")}
              onClick={() => { void openMainView("settings"); }}
            >
              <Icon type="gear" className="compact-header-icon" />
            </button>
          </div>
        </header>

        <div className="compact-target-bar">
          <Select
            className="compact-target-select"
            value={viewingLocal ? "local" : targetId}
            onChange={(event) => handleTargetChange(event.target.value)}
            aria-label={t("compact.targetAria")}
            disabled={locked}
          >
            <option value="local" data-icon="server">{t("compact.local")}</option>
            {servers.map((server) => (
              <option key={server.id} value={server.id} data-icon={serverProviderIcon(server)}>
                {server.name}
              </option>
            ))}
          </Select>
        </div>

        <div
          className={`compact-resize-handle compact-resize-handle-left${resizingSide === "left" ? " active" : ""}`}
          role="separator"
          aria-orientation="vertical"
          aria-label={t("compact.resizeAria")}
          title={t("compact.resizeTitle")}
          onPointerDown={(event) => handleResizePointerDown("left", event)}
          onPointerMove={handleResizePointerMove}
          onPointerUp={endResize}
          onPointerCancel={(event) => endResize(event, false)}
          onLostPointerCapture={(event) => endResize(event, false)}
        />
        <div
          className={`compact-resize-handle compact-resize-handle-right${resizingSide === "right" ? " active" : ""}`}
          role="separator"
          aria-orientation="vertical"
          aria-label={t("compact.resizeAria")}
          title={t("compact.resizeTitle")}
          onPointerDown={(event) => handleResizePointerDown("right", event)}
          onPointerMove={handleResizePointerMove}
          onPointerUp={endResize}
          onPointerCancel={(event) => endResize(event, false)}
          onLostPointerCapture={(event) => endResize(event, false)}
        />

        <section className="compact-section compact-services-section">
          <div className="compact-section-head">
            <div className="compact-section-title">
              <span className="compact-running-dot" aria-hidden="true" />
              <span>{t("compact.runningServices")}</span>
            </div>
            <span className="compact-section-count">{t("compact.runningCount", { count: sortedItems.length })}</span>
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
                  {viewingLocal ? (
                    <ServiceResourceLine metrics={metrics?.[item.id] || null} className="compact-metrics" />
                  ) : null}
                </div>
              );
            }) : <div className="compact-empty">{t("compact.noRunningServices")}</div>}
          </div>
        </section>

        <section className="compact-section compact-environment-section">
          <div className="compact-section-head">
            <div className="compact-section-title">
              <Icon type="environment" className="compact-section-icon" />
              <span>{t("compact.environments")}</span>
            </div>
          </div>
          <div className="compact-environment-grid">
            {environmentGroups.length ? environmentGroups.map((group, index) => {
              const collapsed = group.entries.length >= COLLAPSED_ENVIRONMENT_THRESHOLD;
              const open = collapsed && openEnvironmentGroup === group.key;
              const alignRight = index % 2 === 1;
              const layout = open && popoverLayout.key === group.key ? popoverLayout : null;
              const placeAbove = Boolean(layout?.above);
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
                      title={t("compact.viewAllVersions", { label: group.label })}
                      onClick={() => setOpenEnvironmentGroup(open ? "" : group.key)}
                    >
                      <span>{t("compact.versionCount", { count: group.entries.length })}</span>
                      <ChevronDownIcon />
                    </button>
                  ) : (
                    <span className="compact-environment-versions">
                      {group.versions.length ? group.versions.map((version) => (
                        <span
                          key={version.key}
                          className={`compact-version-tag${version.active ? " active" : ""}`}
                          title={version.active ? t("compact.defaultVersionTitle", { version: version.label }) : version.label}
                        >
                          {version.active ? <span className="compact-version-dot" aria-hidden="true" /> : null}
                          {version.label}
                        </span>
                      )) : <span className="compact-version-tag">{t("vm.status.unknown")}</span>}
                    </span>
                  )}
                  {open ? (
                    <div
                      ref={popoverRef}
                      id={popoverId}
                      className="compact-version-popover"
                      style={{ maxHeight: layout?.maxHeight ?? VERSION_POPOVER_MAX_HEIGHT }}
                      role="dialog"
                      aria-label={t("compact.versionPopoverAria", { label: group.label })}
                    >
                      <strong className="compact-version-popover-title">{t("compact.versionPopoverAria", { label: group.label })}</strong>
                      <div className="compact-version-list">
                        {group.entries.map((entry) => (
                          <div key={entry.id} className={`compact-version-row${entry.active ? " active" : ""}`}>
                            <span className={`compact-version-dot${entry.active ? "" : " placeholder"}`} aria-hidden="true" />
                            <span className="compact-version-value">{fullEnvironmentVersion(entry.version)}</span>
                            {entry.variant ? <span className="compact-version-variant">{entry.variant}</span> : null}
                            {entry.active ? <span className="compact-version-default">{t("compact.defaultBadge")}</span> : null}
                          </div>
                        ))}
                      </div>
                    </div>
                  ) : null}
                </div>
              );
            }) : <div className="compact-environment-empty">{t("compact.noEnvironments")}</div>}
          </div>
        </section>
      </section>
      {contextMenu ? (
        <CompactContextMenu
          x={contextMenu.x}
          y={contextMenu.y}
          items={contextMenuItems}
          ariaLabel={t("compact.contextMenuAria")}
          onClose={() => setContextMenu(null)}
        />
      ) : null}
    </main>
  );
}
