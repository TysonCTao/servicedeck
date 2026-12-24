import { useEffect, useMemo, useState } from "react";
import Icon from "./Icon";
import pinIcon from "../assets/icons/ui/pin.svg";
import pinFillIcon from "../assets/icons/ui/pin-fill.svg";
import Modal from "./common/Modal";
import Select from "./common/Select";
import VirtualMachineFormModal from "./VirtualMachineFormModal";
import VirtualMachineServicesPanel from "./VirtualMachineServicesPanel";
import VirtualMachineEnvironmentsPanel from "./VirtualMachineEnvironmentsPanel";
import {
  deleteVirtualMachine,
  getVirtualMachine,
  getVirtualMachineLiveOverview,
  getVirtualMachineOverview,
  listVirtualMachines,
  openVirtualMachineConsole,
  refreshVirtualMachine,
  restartVirtualMachine,
  scanVirtualMachines,
  startVirtualMachine,
  stopVirtualMachine,
  testVirtualMachineConnection,
  toggleVirtualMachinePinned,
} from "../api/backend";
import { cloudProviderLabel, serverProviderIcon } from "../utils/serverProviders";
import "./VirtualMachinesView.css";

const PROVIDER_LABELS = {
  hyperv: "Hyper-V",
  virtualbox: "VirtualBox",
  vmware: "VMware",
  wsl: "WSL",
  custom: "云服务器",
};

const GUEST_LABELS = {
  windows: "Windows",
  linux: "Linux",
  unknown: "系统未确定",
};

const VM_STATUS_LABELS = {
  running: "运行中",
  starting: "启动中",
  stopped: "已停止",
  paused: "已暂停",
  unknown: "未知",
};

function vmStatusView(machine) {
  if (machine?.statusCheck?.result === "error") {
    return { label: "待确认", tone: "unknown", title: machine.statusCheck.error || "" };
  }
  if (machine?.status === "running") return { label: "运行中", tone: "green", title: machine.statusDetail || "" };
  if (machine?.status === "starting") return { label: "启动中", tone: "orange", title: machine.statusDetail || "" };
  if (machine?.status === "paused") return { label: "已暂停", tone: "orange", title: machine.statusDetail || "" };
  if (machine?.status === "stopped") return { label: "已停止", tone: "gray", title: machine.statusDetail || "" };
  return { label: "未知", tone: "unknown", title: machine?.statusDetail || "" };
}

function providerLabel(provider) {
  return PROVIDER_LABELS[provider] || provider || "云服务器";
}

function serverStatusFilterKey(machine) {
  if (machine?.statusCheck?.result === "error") return "error";
  return ["running", "starting", "paused", "stopped"].includes(machine?.status) ? machine.status : "unknown";
}

function isLocalServerProvider(provider) {
  return provider !== "custom";
}

function serverCategoryLabel(provider) {
  return isLocalServerProvider(provider) ? "本地虚拟服务器" : "云服务器";
}

function serverTypeSummary(machine) {
  const provider = machine?.provider;
  if (isLocalServerProvider(provider)) {
    return `${serverCategoryLabel(provider)} · ${providerLabel(provider)}`;
  }
  const cloud = cloudProviderLabel(machine?.cloudProvider);
  return cloud ? `${serverCategoryLabel(provider)} · ${cloud}` : serverCategoryLabel(provider);
}

function guestLabel(guestOS) {
  return GUEST_LABELS[guestOS] || guestOS || "系统未确定";
}

function formatUptime(seconds) {
  const value = Math.max(0, Number(seconds) || 0);
  if (!value) return "—";
  const days = Math.floor(value / 86400);
  const hours = Math.floor((value % 86400) / 3600);
  const minutes = Math.floor((value % 3600) / 60);
  if (days) return `${days} 天 ${hours} 小时`;
  if (hours) return `${hours} 小时 ${minutes} 分钟`;
  return `${minutes} 分钟`;
}

function formatBytesMB(mb) {
  const value = Number(mb) || 0;
  if (!value) return "—";
  if (value >= 1024) return `${(value / 1024).toFixed(1)} GB`;
  return `${Math.round(value)} MB`;
}

function formatGB(value) {
  const number = Number(value);
  if (!number) return "—";
  return `${number.toFixed(1)} GB`;
}

const EMPTY_OVERVIEW = {
  machineId: "",
  loading: false,
  refreshing: false,
  error: "",
  data: null,
  unconfigured: false,
};

function overviewCacheKey(machineId) {
  return `servicedeck.vm-overview.v1:${machineId}`;
}

function overviewCacheSignature(machine) {
  if (!machine) return "";
  return [
    machine.provider || "",
    machine.providerRef || "",
    machine.guestOS || "",
    machine.protocol || "",
    machine.host || "",
    machine.port || "",
    machine.username || "",
    machine.keyPath || "",
    machine.useTLS ? "1" : "0",
  ].join("|");
}

function hasStaticOverview(data) {
  return Boolean(data && (data.hostname || data.os || data.kernel || data.arch || data.cpuCores || data.memoryTotalMB || data.diskTotalGB));
}

function mergeLiveOverview(cached, live) {
  return {
    ...cached,
    uptimeSeconds: live.uptimeSeconds || cached.uptimeSeconds,
    cpuUsagePercent: live.cpuUsagePercent ?? cached.cpuUsagePercent,
    loadAverage: live.loadAverage || cached.loadAverage,
    memoryUsedMB: live.memoryUsedMB || cached.memoryUsedMB,
    diskUsedGB: live.diskUsedGB || cached.diskUsedGB,
    ips: live.ips?.length ? live.ips : cached.ips,
    collectedAt: live.collectedAt || cached.collectedAt,
  };
}

function readCachedOverview(machine) {
  if (!machine?.id || typeof window === "undefined") return null;
  try {
    const raw = window.localStorage.getItem(overviewCacheKey(machine.id));
    if (!raw) return null;
    const cached = JSON.parse(raw);
    if (!cached?.data || cached.signature !== overviewCacheSignature(machine)) {
      window.localStorage.removeItem(overviewCacheKey(machine.id));
      return null;
    }
    return cached.data;
  } catch (cacheError) {
    return null;
  }
}

function writeCachedOverview(machine, data) {
  if (!machine?.id || !data || typeof window === "undefined") return;
  try {
    window.localStorage.setItem(overviewCacheKey(machine.id), JSON.stringify({
      signature: overviewCacheSignature(machine),
      data,
    }));
  } catch (cacheError) {
    // localStorage can be unavailable or full; the overview still works without cache.
  }
}

function clearCachedOverview(machineId) {
  if (!machineId || typeof window === "undefined") return;
  try {
    window.localStorage.removeItem(overviewCacheKey(machineId));
  } catch (cacheError) {
    // Ignore storage cleanup failures.
  }
}

function candidateToMachine(candidate) {
  return {
    id: "",
    name: candidate.name,
    provider: candidate.provider,
    providerRef: candidate.providerRef,
    guestOS: candidate.guestOS || "unknown",
    protocol: candidate.provider === "wsl" ? "" : "ssh",
    port: candidate.provider === "wsl" ? 0 : 22,
    authMethod: "password",
    host: "",
    username: "",
    keyPath: "",
    useTLS: false,
    hasCredential: false,
  };
}

export default function VirtualMachinesView({ onCountChange } = {}) {
  const [machines, setMachines] = useState([]);
  const [loading, setLoading] = useState(true);
  const [refreshingServers, setRefreshingServers] = useState(false);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [selectedId, setSelectedId] = useState("");
  const [activeTab, setActiveTab] = useState("overview");
  const [typeFilter, setTypeFilter] = useState("all");
  const [statusFilter, setStatusFilter] = useState("all");
  const [pinBusyId, setPinBusyId] = useState("");
  const [busyAction, setBusyAction] = useState("");
  const [showForm, setShowForm] = useState(false);
  const [editingMachine, setEditingMachine] = useState(null);
  const [deleteTarget, setDeleteTarget] = useState(null);
  const [deleteBusy, setDeleteBusy] = useState(false);
  const [scanState, setScanState] = useState({ open: false, loading: false, error: "", items: [], adding: "" });
  const [overviewState, setOverviewState] = useState(EMPTY_OVERVIEW);
  const [overviewNonce, setOverviewNonce] = useState(0);
  const [overviewRefreshAll, setOverviewRefreshAll] = useState(false);

  const selectedMachine = useMemo(
    () => machines.find((item) => item.id === selectedId) || null,
    [machines, selectedId],
  );
  const selectedOverviewSignature = selectedMachine ? overviewCacheSignature(selectedMachine) : "";
  const overview = selectedMachine
    ? (overviewState.machineId === selectedMachine.id ? overviewState : { ...EMPTY_OVERVIEW, loading: true })
    : EMPTY_OVERVIEW;
  const localServerCount = useMemo(
    () => machines.filter((item) => isLocalServerProvider(item.provider)).length,
    [machines],
  );
  const filteredMachines = useMemo(() => machines.filter((machine) => {
    if (typeFilter === "local" && !isLocalServerProvider(machine.provider)) return false;
    if (typeFilter === "custom" && machine.provider !== "custom") return false;
    if (typeFilter !== "all" && typeFilter !== "local" && typeFilter !== "custom" && machine.provider !== typeFilter) return false;
    if (statusFilter !== "all" && serverStatusFilterKey(machine) !== statusFilter) return false;
    return true;
  }), [machines, typeFilter, statusFilter]);
  const hasActiveFilters = typeFilter !== "all" || statusFilter !== "all";

  useEffect(() => {
    let active = true;
    async function load() {
      setLoading(true);
      setError("");
      try {
        const items = await listVirtualMachines();
        if (!active) return;
        const list = Array.isArray(items) ? items : [];
        setMachines(list);
        setLoading(false);
        const unknownMachines = list.filter((machine) => machine.status === "unknown");
        if (unknownMachines.length) {
          setRefreshingServers(true);
          try {
            await refreshMachineStatusesByIds(unknownMachines, { notify: false });
          } finally {
            if (active) setRefreshingServers(false);
          }
        }
      } catch (loadError) {
        if (active) setError(loadError?.message || "加载服务器列表失败");
      } finally {
        if (active) setLoading(false);
      }
    }
    void load();
    return () => {
      active = false;
    };
  }, []);

  useEffect(() => {
    if (!notice) return undefined;
    const timer = window.setTimeout(() => setNotice(""), 4000);
    return () => window.clearTimeout(timer);
  }, [notice]);

  useEffect(() => {
    onCountChange?.(machines.length);
  }, [machines.length, onCountChange]);

  useEffect(() => {
    if (!selectedMachine || activeTab !== "overview") return undefined;
    const machineId = selectedMachine.id;
    const wslDirect = selectedMachine.provider === "wsl";
    if (!wslDirect && (!selectedMachine.protocol || !selectedMachine.host)) {
      setOverviewState({ machineId, loading: false, refreshing: false, error: "", data: null, unconfigured: true });
      return undefined;
    }
    let active = true;
    const cached = readCachedOverview(selectedMachine);
    const forceFull = overviewRefreshAll;
    const useFull = forceFull || !cached || !hasStaticOverview(cached);
    if (forceFull) setOverviewRefreshAll(false);
    setOverviewState((current) => {
      const keep = current.machineId === machineId && current.data ? current.data : cached;
      if (keep) {
        return { machineId, loading: false, refreshing: true, error: "", data: keep, unconfigured: false };
      }
      return { machineId, loading: true, refreshing: false, error: "", data: null, unconfigured: false };
    });
    const request = useFull
      ? getVirtualMachineOverview(machineId).then((data) => ({ data }))
      : getVirtualMachineLiveOverview(machineId).then((live) => ({ data: mergeLiveOverview(cached, live) }));
    request
      .then(({ data }) => {
        if (!active) return;
        writeCachedOverview(selectedMachine, data);
        setOverviewState((current) => ({
          ...(current.machineId === machineId ? current : EMPTY_OVERVIEW),
          machineId,
          loading: false,
          refreshing: false,
          error: "",
          data,
          unconfigured: false,
        }));
      })
      .catch((overviewError) => {
        if (!active) return;
        setOverviewState((current) => ({
          ...(current.machineId === machineId ? current : EMPTY_OVERVIEW),
          machineId,
          loading: false,
          refreshing: false,
          error: overviewError?.message || "获取系统信息失败",
          unconfigured: false,
        }));
      });
    return () => {
      active = false;
    };
  }, [selectedMachine?.id, selectedOverviewSignature, activeTab, overviewNonce]);

  useEffect(() => {
    if (!selectedId) return;
    if (!machines.some((item) => item.id === selectedId)) {
      setSelectedId("");
    }
  }, [machines, selectedId]);

  function upsertMachine(updated) {
    if (!updated?.id) return;
    setMachines((current) => {
      const exists = current.some((item) => item.id === updated.id);
      if (!exists) return [...current, updated];
      return current.map((item) => (item.id === updated.id ? { ...item, ...updated } : item));
    });
  }

  async function refreshMachineStatusesByIds(machinesToRefresh, { notify = true } = {}) {
    const list = Array.isArray(machinesToRefresh) ? machinesToRefresh : [];
    if (!list.length) {
      if (notify) setNotice("已刷新，当前没有服务器");
      return;
    }
    const results = await Promise.allSettled(list.map((machine) => refreshVirtualMachine(machine.id)));
    const refreshed = await Promise.all(list.map(async (machine, index) => {
      const result = results[index];
      if (result.status === "fulfilled" && result.value?.id) return result.value;
      try {
        return await getVirtualMachine(machine.id);
      } catch (fetchError) {
        return machine;
      }
    }));
    const updates = new Map(refreshed.map((machine) => [machine.id, machine]));
    setMachines((current) => current.map((machine) => updates.get(machine.id) || machine));
    if (notify) {
      const failed = refreshed.filter((machine) => machine.statusCheck?.result === "error").length;
      if (failed) setNotice(`刷新完成：已刷新 ${refreshed.length} 个服务器，其中 ${failed} 个待确认`);
      else setNotice(`刷新完成：已刷新 ${refreshed.length} 个服务器`);
    }
  }

  async function refreshAllServers() {
    if (refreshingServers) return;
    setRefreshingServers(true);
    setError("");
    setNotice("正在刷新服务器状态...");
    try {
      const items = await listVirtualMachines();
      const list = Array.isArray(items) ? items : [];
      setMachines(list);
      await refreshMachineStatusesByIds(list, { notify: list.length > 0 });
      if (!list.length) setNotice("已刷新，当前没有服务器");
    } catch (refreshError) {
      setError(refreshError?.message || "刷新服务器状态失败");
      setNotice("");
    } finally {
      setRefreshingServers(false);
    }
  }

  function openCreateForm(machine = null) {
    setEditingMachine(machine);
    setShowForm(true);
  }

  async function handleFormSaved(saved) {
    setError("");
    upsertMachine(saved);
    setShowForm(false);
    setEditingMachine(null);
    if (!selectedId) {
      setSelectedId(saved.id);
      setActiveTab("overview");
    }
    const canProbe = saved.provider === "wsl" || Boolean(saved.protocol && saved.host);
    if (!canProbe) {
      setNotice(`已保存 ${saved.name}`);
      return;
    }
    setNotice(`已保存 ${saved.name}，正在检测状态...`);
    setBusyAction(`refresh:${saved.id}`);
    try {
      const updated = await refreshVirtualMachine(saved.id);
      upsertMachine(updated);
      setOverviewNonce((value) => value + 1);
      setNotice(`${saved.name} 检测完成：${vmStatusView(updated).label}`);
    } catch (refreshError) {
      try {
        const latest = await getVirtualMachine(saved.id);
        upsertMachine(latest);
        setNotice(`${saved.name} 检测完成：${vmStatusView(latest).label}`);
      } catch (fetchError) {
        setNotice(`${saved.name} 已保存，但状态检测未通过`);
      }
      setError(refreshError?.message || "刷新服务器状态失败");
    } finally {
      setBusyAction("");
    }
  }

  async function handleScan() {
    setScanState({ open: true, loading: true, error: "", items: [], adding: "" });
    try {
      const items = await scanVirtualMachines();
      setScanState({ open: true, loading: false, error: "", items: Array.isArray(items) ? items : [], adding: "" });
    } catch (scanError) {
      setScanState({ open: true, loading: false, error: scanError?.message || "扫描本地虚拟服务器失败", items: [], adding: "" });
    }
  }

  async function rescanVirtualMachines() {
    setScanState((current) => ({ ...current, loading: true, error: "" }));
    try {
      const items = await scanVirtualMachines();
      setScanState((current) => ({ ...current, loading: false, error: "", items: Array.isArray(items) ? items : [] }));
    } catch (scanError) {
      setScanState((current) => ({ ...current, loading: false, error: scanError?.message || "扫描本地虚拟服务器失败" }));
    }
  }

  function addFromCandidate(candidate) {
    setScanState((current) => ({ ...current, open: false }));
    openCreateForm(candidateToMachine(candidate));
  }

  async function runMachineAction(machine, action, label) {
    setBusyAction(`${action}:${machine.id}`);
    setError("");
    if (action === "refresh") setNotice("正在刷新服务器状态...");
    try {
      let updated = machine;
      if (action === "refresh") updated = await refreshVirtualMachine(machine.id);
      else if (action === "start") updated = await startVirtualMachine(machine.id);
      else if (action === "stop") updated = await stopVirtualMachine(machine.id);
      else if (action === "restart") updated = await restartVirtualMachine(machine.id);
      upsertMachine(updated);
      if (label) setNotice(label);
      if (action === "refresh") {
        setOverviewRefreshAll(true);
        setOverviewNonce((value) => value + 1);
      } else if (action === "start" || action === "stop" || action === "restart") {
        setOverviewNonce((value) => value + 1);
      }
    } catch (actionError) {
      setError(actionError?.message || `${label || "操作"}失败`);
    } finally {
      setBusyAction("");
    }
  }

  async function handleConsole(machine) {
    setError("");
    try {
      await openVirtualMachineConsole(machine.id);
    } catch (consoleError) {
      setError(consoleError?.message || "打开控制台失败");
    }
  }

  async function handleTestConnection(machine) {
    setBusyAction(`test:${machine.id}`);
    setError("");
    try {
      const output = await testVirtualMachineConnection(machine.id);
      setNotice(`连接成功：${output || machine.name}`);
    } catch (testError) {
      setError(testError?.message || "连接测试失败");
    } finally {
      setBusyAction("");
    }
  }

  async function handleTogglePin(machine) {
    setPinBusyId(machine.id);
    setError("");
    try {
      await toggleVirtualMachinePinned(machine.id);
      const items = await listVirtualMachines();
      setMachines(Array.isArray(items) ? items : []);
      setNotice(machine.pinned ? `已取消置顶 ${machine.name}` : `已置顶 ${machine.name}`);
    } catch (pinError) {
      setError(pinError?.message || "置顶操作失败");
    } finally {
      setPinBusyId("");
    }
  }

  function clearServerFilters() {
    setTypeFilter("all");
    setStatusFilter("all");
  }

  async function confirmDelete() {
    if (!deleteTarget) return;
    setDeleteBusy(true);
    setError("");
    try {
      await deleteVirtualMachine(deleteTarget.id);
      clearCachedOverview(deleteTarget.id);
      setMachines((current) => current.filter((item) => item.id !== deleteTarget.id));
      if (selectedId === deleteTarget.id) setSelectedId("");
      setNotice(`已删除 ${deleteTarget.name}`);
      setDeleteTarget(null);
    } catch (deleteError) {
      setError(deleteError?.message || "删除服务器失败");
    } finally {
      setDeleteBusy(false);
    }
  }

  function openDetail(machine) {
    setSelectedId(machine.id);
    setActiveTab("overview");
    setError("");
  }

  if (loading && machines.length === 0) {
    return (
      <div className="virtual-machines-view">
        <div className="vm-empty vm-empty-page"><strong>正在读取服务器...</strong></div>
      </div>
    );
  }

  if (!selectedMachine) {
    return (
      <div className="virtual-machines-view">
        <header className="vm-page-header">
          <div>
            <h1>服务器</h1>
            <p className="vm-page-subtitle">
              共 {machines.length} 个服务器 · 本地虚拟服务器 {localServerCount} · 云服务器 {machines.length - localServerCount}
            </p>
          </div>
          <div className="vm-panel-actions">
            <button
              type="button"
              className={`toolbar-icon-button${refreshingServers ? " refreshing" : ""}`}
              onClick={() => { void refreshAllServers(); }}
              aria-label="刷新"
              data-tooltip="刷新"
              aria-busy={refreshingServers}
              disabled={loading || refreshingServers}
            >
              <Icon type="refresh" className="button-icon" />
            </button>
            <button
              type="button"
              className="toolbar-icon-button"
              onClick={() => { void handleScan(); }}
              aria-label="扫描"
              data-tooltip="扫描"
            >
              <Icon type="scan" className="button-icon" />
            </button>
            <button
              type="button"
              className="toolbar-icon-button"
              onClick={() => openCreateForm(null)}
              aria-label="新增"
              data-tooltip="新增"
            >
              <Icon type="plus" className="button-icon" />
            </button>
          </div>
        </header>

        <div className="vm-filter-bar">
          <Select
            className="vm-filter-select"
            value={typeFilter}
            onChange={(event) => setTypeFilter(event.target.value)}
            aria-label="按类型筛选"
          >
            <option value="all">全部类型</option>
            <option value="local">本地虚拟服务器</option>
            <option value="custom">云服务器</option>
            <optgroup label="本地虚拟化平台">
              <option value="hyperv">Hyper-V</option>
              <option value="virtualbox">VirtualBox</option>
              <option value="vmware">VMware Workstation</option>
              <option value="wsl">WSL</option>
            </optgroup>
          </Select>
          <Select
            className="vm-filter-select"
            value={statusFilter}
            onChange={(event) => setStatusFilter(event.target.value)}
            aria-label="按状态筛选"
          >
            <option value="all">全部状态</option>
            <option value="running">运行中</option>
            <option value="starting">启动中</option>
            <option value="paused">已暂停</option>
            <option value="stopped">已停止</option>
            <option value="error">待确认</option>
            <option value="unknown">未知</option>
          </Select>
          {hasActiveFilters ? (
            <button type="button" className="ghost-button small-button" onClick={clearServerFilters}>清除筛选</button>
          ) : null}
          <span className="vm-filter-count">显示 {filteredMachines.length} / {machines.length} 个服务器</span>
        </div>

        {error ? <div className="vm-error" role="alert">{error}</div> : null}
        {notice ? <div className="vm-notice" role="status">{notice}</div> : null}

        {machines.length === 0 ? (
          <div className="vm-empty vm-empty-page">
            <strong>还没有服务器</strong>
            <p>点击右上角的扫描按钮可以发现本机 Hyper-V、VirtualBox、VMware Workstation、WSL 中的本地虚拟服务器；点击 + 可以手动添加带 SSH / WinRM 账号的云服务器。</p>
          </div>
        ) : filteredMachines.length === 0 ? (
          <div className="vm-empty vm-empty-page">
            <strong>没有符合条件的服务器</strong>
            <p>当前筛选条件下没有服务器，试试调整类型或状态。</p>
            <button type="button" className="ghost-button small-button" onClick={clearServerFilters}>清除筛选</button>
          </div>
        ) : (
          <div className="vm-card-grid">
            {filteredMachines.map((machine) => {
              const status = vmStatusView(machine);
              return (
                <article
                  key={machine.id}
                  className={`vm-machine-card${machine.pinned ? " pinned" : ""}`}
                  role="button"
                  tabIndex={0}
                  aria-label={`进入 ${machine.name} 管理`}
                  onClick={() => openDetail(machine)}
                  onKeyDown={(event) => {
                    if (event.target !== event.currentTarget) return;
                    if (event.key === "Enter" || event.key === " ") {
                      event.preventDefault();
                      openDetail(machine);
                    }
                  }}
                >
                  <div className="vm-machine-card-head">
                    <span className="vm-machine-icon"><Icon type={serverProviderIcon(machine)} className="vm-machine-icon-img" /></span>
                    <div className="vm-machine-card-title">
                      <strong>{machine.name}</strong>
                      <span>{serverTypeSummary(machine)} · {guestLabel(machine.guestOS)}</span>
                    </div>
                    <span className={`status-pill ${status.tone}`} title={status.title || undefined}>
                      <span className="status-dot" />
                      {status.label}
                    </span>
                    <button
                      type="button"
                      className={`pin-button${machine.pinned ? " active" : ""}`}
                      aria-label={machine.pinned ? "取消置顶" : "置顶"}
                      disabled={pinBusyId === machine.id}
                      onClick={(event) => {
                        event.stopPropagation();
                        void handleTogglePin(machine);
                      }}
                    >
                      <img className="pin-icon-image" src={machine.pinned ? pinFillIcon : pinIcon} alt="" aria-hidden="true" />
                    </button>
                  </div>
                  <div className="vm-machine-card-meta">
                    <span>
                      {machine.provider === "wsl"
                        ? "WSL 本地直连"
                        : machine.protocol
                          ? `${machine.protocol.toUpperCase()} · ${machine.username || "未填用户名"}@${machine.host || "未填地址"}`
                          : "未配置远程连接"}
                    </span>
                    <span>{(machine.services || []).length} 个服务 · {(machine.environments || []).length} 个环境</span>
                  </div>
                  {machine.description ? <p className="vm-machine-desc">{machine.description}</p> : null}
                  <span className="vm-machine-enter" aria-hidden="true">
                    <Icon type="arrowRight" className="vm-machine-enter-icon" />
                  </span>
                </article>
              );
            })}
          </div>
        )}

        {scanState.open ? (
          <Modal
            title="扫描本地虚拟服务器"
            onClose={() => setScanState((current) => ({ ...current, open: false }))}
            wide
            centered
            headerActions={(
              <button type="button" className="ghost-button small-button" onClick={() => { void rescanVirtualMachines(); }} disabled={scanState.loading}>
                <Icon type="refresh" className="button-icon" />
                <span>重新扫描</span>
              </button>
            )}
          >
            <div className="vm-scan-panel">
              {scanState.error ? <div className="vm-error" role="alert">{scanState.error}</div> : null}
              {scanState.loading ? <div className="vm-empty"><strong>正在扫描本地虚拟服务器...</strong><p>正在检测 Hyper-V、VirtualBox、VMware Workstation 与 WSL。</p></div> : null}
              {!scanState.loading && scanState.items.length === 0 ? (
                <div className="vm-empty"><strong>没有发现本地虚拟服务器</strong><p>请确认对应虚拟化平台已安装，也可以关闭后手动添加云服务器。</p></div>
              ) : null}
              {!scanState.loading && scanState.items.length ? (
                <div className="vm-scan-list">
                  {scanState.items.map((item) => (
                    <div key={`${item.provider}|${item.providerRef}`} className="vm-scan-row">
                      <div className="vm-scan-main">
                        <strong>{item.name}</strong>
                        <span>{providerLabel(item.provider)} · {guestLabel(item.guestOS)} · {VM_STATUS_LABELS[item.status] || item.status} · {item.providerRef}</span>
                      </div>
                      <button type="button" className={item.added ? "ghost-button small-button" : "primary-button small-button"} disabled={item.added} onClick={() => addFromCandidate(item)}>
                        {item.added ? "已添加" : "添加"}
                      </button>
                    </div>
                  ))}
                </div>
              ) : null}
            </div>
          </Modal>
        ) : null}

        {showForm ? (
          <VirtualMachineFormModal
            key={editingMachine?.id || editingMachine?.providerRef || "new-vm"}
            machine={editingMachine}
            onClose={() => { setShowForm(false); setEditingMachine(null); }}
            onSaved={handleFormSaved}
          />
        ) : null}

        {deleteTarget ? (
          <Modal title="删除服务器" onClose={() => !deleteBusy && setDeleteTarget(null)} showClose={false}>
            <div className="confirm-dialog-body">
              <p>确定要删除 <strong>{deleteTarget.name}</strong> 吗？它在 ServiceDeck 中登记的服务和环境也会一起移除；服务器本身不会被删除。</p>
            </div>
            <div className="form-actions modal-form-actions">
              <button type="button" className="ghost-button" onClick={() => setDeleteTarget(null)} disabled={deleteBusy}>取消</button>
              <button type="button" className="danger-button" onClick={() => { void confirmDelete(); }} disabled={deleteBusy}>{deleteBusy ? "删除中..." : "确认删除"}</button>
            </div>
          </Modal>
        ) : null}
      </div>
    );
  }

  const status = vmStatusView(selectedMachine);
  const providerControls = selectedMachine.provider !== "custom";
  const isRunning = selectedMachine.status === "running" || selectedMachine.status === "starting";
  const remoteReady = selectedMachine.provider === "wsl" || Boolean(selectedMachine.protocol && selectedMachine.host);

  return (
    <div className="virtual-machines-view">
      <header className="vm-detail-header">
        <div className="vm-detail-title">
          <button
            type="button"
            className="toolbar-icon-button"
            onClick={() => setSelectedId("")}
            aria-label="返回列表"
          >
            <Icon type="arrowLeft" className="button-icon" />
          </button>
          <span className="vm-machine-icon vm-detail-icon">
            <Icon type={serverProviderIcon(selectedMachine)} className="vm-machine-icon-img" />
          </span>
          <div>
            <h1>{selectedMachine.name}</h1>
            <p className="vm-page-subtitle">
              {serverTypeSummary(selectedMachine)} · {guestLabel(selectedMachine.guestOS)}
              {selectedMachine.description ? ` · ${selectedMachine.description}` : ""}
            </p>
          </div>
          <span className={`status-pill ${status.tone}`} title={status.title || undefined}>
            <span className="status-dot" />
            {status.label}
          </span>
        </div>
        <div className="vm-panel-actions">
          <button
            type="button"
            className={`toolbar-icon-button${busyAction === `refresh:${selectedMachine.id}` ? " refreshing" : ""}`}
            disabled={busyAction === `refresh:${selectedMachine.id}`}
            onClick={() => { void runMachineAction(selectedMachine, "refresh", "服务器状态已刷新"); }}
            aria-label="刷新"
            aria-busy={busyAction === `refresh:${selectedMachine.id}`}
            data-tooltip="刷新"
          >
            <Icon type="refresh" className="button-icon" />
          </button>
          {providerControls && !isRunning ? (
            <button type="button" className="primary-button small-button" disabled={busyAction === `start:${selectedMachine.id}`} onClick={() => { void runMachineAction(selectedMachine, "start", "启动指令已发送"); }}>开机</button>
          ) : null}
          {providerControls && isRunning ? (
            <>
              <button type="button" className="ghost-button small-button" disabled={busyAction === `stop:${selectedMachine.id}`} onClick={() => { void runMachineAction(selectedMachine, "stop", "关机指令已发送"); }}>关机</button>
              <button type="button" className="ghost-button small-button" disabled={busyAction === `restart:${selectedMachine.id}`} onClick={() => { void runMachineAction(selectedMachine, "restart", "重启指令已发送"); }}>重启</button>
            </>
          ) : null}
          {providerControls && selectedMachine.provider !== "wsl" ? (
            <button type="button" className="ghost-button small-button" onClick={() => { void handleConsole(selectedMachine); }}>打开控制台</button>
          ) : null}
          {remoteReady ? (
            <button
              type="button"
              className={`toolbar-icon-button${busyAction === `test:${selectedMachine.id}` ? " refreshing" : ""}`}
              disabled={busyAction === `test:${selectedMachine.id}`}
              onClick={() => { void handleTestConnection(selectedMachine); }}
              aria-label="测试连接"
              aria-busy={busyAction === `test:${selectedMachine.id}`}
              data-tooltip="测试连接"
            >
              <Icon type="plug" className="button-icon" />
            </button>
          ) : null}
          <button
            type="button"
            className="toolbar-icon-button"
            onClick={() => openCreateForm(selectedMachine)}
            aria-label="编辑"
            data-tooltip="编辑"
          >
            <Icon type="edit" className="button-icon" />
          </button>
          <button
            type="button"
            className="toolbar-icon-button"
            onClick={() => setDeleteTarget(selectedMachine)}
            aria-label="删除"
            data-tooltip="删除"
          >
            <Icon type="trash" className="button-icon" />
          </button>
        </div>
      </header>

      {error ? <div className="vm-error" role="alert">{error}</div> : null}
      {notice ? <div className="vm-notice" role="status">{notice}</div> : null}

      <div className="vm-tabs" role="tablist" aria-label="服务器管理">
        {[
          { key: "overview", label: "概览" },
          { key: "services", label: "服务" },
          { key: "environments", label: "环境" },
        ].map((tab) => (
          <button
            key={tab.key}
            type="button"
            role="tab"
            aria-selected={activeTab === tab.key}
            className={`vm-tab${activeTab === tab.key ? " active" : ""}`}
            onClick={() => setActiveTab(tab.key)}
          >
            {tab.label}
          </button>
        ))}
      </div>

      {activeTab === "overview" ? (
        <section className="vm-panel vm-overview-panel">
          <div className="vm-panel-toolbar">
            <div>
              <strong>系统信息</strong>
              <span className="vm-panel-meta">
                {selectedMachine.provider === "wsl"
                  ? "WSL 本地直连"
                  : selectedMachine.protocol
                    ? `${selectedMachine.protocol.toUpperCase()} · ${selectedMachine.username || "未填用户名"}@${selectedMachine.host || "未填地址"}:${selectedMachine.port || ""}`
                    : "未配置远程连接"}
                {overview.refreshing ? " · 已显示缓存信息，正在后台更新..." : ""}
              </span>
            </div>
          </div>

          {overview.unconfigured ? (
            <div className="vm-empty">
              <strong>还没有配置远程连接</strong>
              <p>配置 SSH 或 WinRM 账号后，可以查看系统概览、服务器内的服务和环境。服务器本身的开机、关机不需要它。</p>
              <div className="vm-panel-actions">
                <button type="button" className="primary-button small-button" onClick={() => openCreateForm(selectedMachine)}>配置连接</button>
              </div>
            </div>
          ) : overview.loading ? (
            <div className="vm-empty"><strong>正在读取系统信息...</strong><p>通过已配置的远程连接采集，不需要远程日志。</p></div>
          ) : overview.error && !overview.data ? (
            <div className="vm-error-block">
              <div className="vm-error" role="alert">{overview.error}</div>
              <p className="vm-form-hint">请确认账号、密码 / 私钥、网络可达，以及客户机已启动 SSH 或 WinRM 服务。</p>
              <div className="vm-panel-actions">
                <button type="button" className="ghost-button small-button" onClick={() => { void handleTestConnection(selectedMachine); }}>测试连接</button>
                <button type="button" className="ghost-button small-button" onClick={() => openCreateForm(selectedMachine)}>编辑连接</button>
              </div>
            </div>
          ) : overview.data ? (
            <>
              {overview.error ? (
                <div className="vm-error-block">
                  <div className="vm-error" role="alert">{overview.error}</div>
                  <p className="vm-form-hint">当前保留上次采集的系统信息，动态指标可能不是最新。</p>
                </div>
              ) : null}
              <div className="vm-overview-grid">
                <div className="vm-overview-item"><span>主机名</span><strong>{overview.data.hostname || "—"}</strong></div>
                <div className="vm-overview-item"><span>操作系统</span><strong>{overview.data.os || "—"}</strong></div>
                <div className="vm-overview-item"><span>内核 / 版本</span><strong>{overview.data.kernel || "—"}</strong></div>
                <div className="vm-overview-item"><span>架构</span><strong>{overview.data.arch || "—"}</strong></div>
                <div className="vm-overview-item"><span>运行时长</span><strong>{overview.refreshing ? "读取中..." : formatUptime(overview.data.uptimeSeconds)}</strong></div>
                <div className="vm-overview-item">
                  <span>CPU</span>
                  <strong>
                    {overview.data.cpuCores ? `${overview.data.cpuCores} 核` : "—"}
                    {overview.refreshing
                      ? " · 读取中..."
                      : overview.data.cpuUsagePercent
                        ? ` · ${Math.round(overview.data.cpuUsagePercent)}%`
                        : ""}
                  </strong>
                </div>
                <div className="vm-overview-item">
                  <span>内存</span>
                  <strong>
                    {overview.refreshing
                      ? (overview.data.memoryTotalMB ? `读取中... / ${formatBytesMB(overview.data.memoryTotalMB)}` : "读取中...")
                      : overview.data.memoryTotalMB
                        ? `${formatBytesMB(overview.data.memoryUsedMB)} / ${formatBytesMB(overview.data.memoryTotalMB)}`
                        : "—"}
                  </strong>
                </div>
                <div className="vm-overview-item">
                  <span>磁盘</span>
                  <strong>
                    {overview.refreshing
                      ? (overview.data.diskTotalGB ? `读取中... / ${formatGB(overview.data.diskTotalGB)}` : "读取中...")
                      : overview.data.diskTotalGB
                        ? `${formatGB(overview.data.diskUsedGB)} / ${formatGB(overview.data.diskTotalGB)}`
                        : "—"}
                  </strong>
                </div>
                <div className="vm-overview-item"><span>IP 地址</span><strong>{overview.data.ips?.length ? overview.data.ips.join(", ") : "—"}</strong></div>
                <div className="vm-overview-item"><span>负载</span><strong>{overview.refreshing ? "读取中..." : overview.data.loadAverage || "—"}</strong></div>
                <div className="vm-overview-item"><span>systemd</span><strong>{overview.data.systemdAvailable ? "可用" : "不可用 / 未知"}</strong></div>
                <div className="vm-overview-item"><span>Docker</span><strong>{overview.data.dockerAvailable ? "可用" : "未检测到"}</strong></div>
                <div className="vm-overview-item"><span>采集时间</span><strong>{overview.refreshing ? "正在更新..." : overview.data.collectedAt || "—"}</strong></div>
              </div>
            </>
          ) : null}
        </section>
      ) : null}

      {activeTab === "services" ? (
        <VirtualMachineServicesPanel
          machine={selectedMachine}
          onMachineChange={upsertMachine}
          onNotice={setNotice}
        />
      ) : null}

      {activeTab === "environments" ? (
        <VirtualMachineEnvironmentsPanel
          machine={selectedMachine}
          onMachineChange={upsertMachine}
          onNotice={setNotice}
        />
      ) : null}

      {showForm ? (
        <VirtualMachineFormModal
          key={editingMachine?.id || "edit-vm"}
          machine={editingMachine}
          onClose={() => { setShowForm(false); setEditingMachine(null); }}
          onSaved={handleFormSaved}
        />
      ) : null}

      {deleteTarget ? (
        <Modal title="删除服务器" onClose={() => !deleteBusy && setDeleteTarget(null)} showClose={false}>
          <div className="confirm-dialog-body">
            <p>确定要删除 <strong>{deleteTarget.name}</strong> 吗？它在 ServiceDeck 中登记的服务和环境也会一起移除；服务器本身不会被删除。</p>
          </div>
          <div className="form-actions modal-form-actions">
            <button type="button" className="ghost-button" onClick={() => setDeleteTarget(null)} disabled={deleteBusy}>取消</button>
            <button type="button" className="danger-button" onClick={() => { void confirmDelete(); }} disabled={deleteBusy}>{deleteBusy ? "删除中..." : "确认删除"}</button>
          </div>
        </Modal>
      ) : null}
    </div>
  );
}
