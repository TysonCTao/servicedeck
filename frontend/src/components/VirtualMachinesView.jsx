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
import { t } from "../i18n";
import "./VirtualMachinesView.css";

const PROVIDER_LABELS = {
  hyperv: "Hyper-V",
  virtualbox: "VirtualBox",
  vmware: "VMware",
  wsl: "WSL",
};

function vmStatusLabel(status) {
  switch (status) {
    case "running":
      return t("status.running");
    case "starting":
      return t("status.starting");
    case "stopped":
      return t("status.stopped");
    case "paused":
      return t("vm.status.paused");
    default:
      return t("vm.status.unknown");
  }
}

function vmStatusView(machine) {
  if (machine?.statusCheck?.result === "error") {
    return { label: t("status.failedCheck"), tone: "unknown", title: machine.statusCheck.error || "" };
  }
  if (machine?.status === "running") return { label: t("status.running"), tone: "green", title: machine.statusDetail || "" };
  if (machine?.status === "starting") return { label: t("status.starting"), tone: "orange", title: machine.statusDetail || "" };
  if (machine?.status === "paused") return { label: t("vm.status.paused"), tone: "orange", title: machine.statusDetail || "" };
  if (machine?.status === "stopped") return { label: t("status.stopped"), tone: "gray", title: machine.statusDetail || "" };
  return { label: t("vm.status.unknown"), tone: "unknown", title: machine?.statusDetail || "" };
}

function providerLabel(provider) {
  if (provider === "custom") return t("vm.category.custom");
  return PROVIDER_LABELS[provider] || provider || t("vm.category.custom");
}

function serverStatusFilterKey(machine) {
  if (machine?.statusCheck?.result === "error") return "error";
  return ["running", "starting", "paused", "stopped"].includes(machine?.status) ? machine.status : "unknown";
}

function isLocalServerProvider(provider) {
  return provider !== "custom";
}

function serverCategoryLabel(provider) {
  return isLocalServerProvider(provider) ? t("vm.category.local") : t("vm.category.custom");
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
  if (guestOS === "windows") return "Windows";
  if (guestOS === "linux") return "Linux";
  return guestOS || t("vm.guest.unknown");
}

function formatUptime(seconds) {
  const value = Math.max(0, Number(seconds) || 0);
  if (!value) return "—";
  const days = Math.floor(value / 86400);
  const hours = Math.floor((value % 86400) / 3600);
  const minutes = Math.floor((value % 3600) / 60);
  if (days) return t("vm.uptime.days", { days, hours });
  if (hours) return t("vm.uptime.hours", { hours, minutes });
  return t("vm.uptime.minutes", { minutes });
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
        if (active) setError(loadError?.message || t("vm.error.loadFailed"));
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
          error: overviewError?.message || t("vm.error.overviewFailed"),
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
      if (notify) setNotice(t("vm.notice.refreshedNone"));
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
      if (failed) setNotice(t("vm.notice.refreshedWithFailed", { count: refreshed.length, failed }));
      else setNotice(t("vm.notice.refreshed", { count: refreshed.length }));
    }
  }

  async function refreshAllServers() {
    if (refreshingServers) return;
    setRefreshingServers(true);
    setError("");
    setNotice(t("vm.notice.refreshing"));
    try {
      const items = await listVirtualMachines();
      const list = Array.isArray(items) ? items : [];
      setMachines(list);
      await refreshMachineStatusesByIds(list, { notify: list.length > 0 });
      if (!list.length) setNotice(t("vm.notice.refreshedNone"));
    } catch (refreshError) {
      setError(refreshError?.message || t("vm.error.refreshFailed"));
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
      setNotice(t("vm.notice.saved", { name: saved.name }));
      return;
    }
    setNotice(t("vm.notice.savedProbing", { name: saved.name }));
    setBusyAction(`refresh:${saved.id}`);
    try {
      const updated = await refreshVirtualMachine(saved.id);
      upsertMachine(updated);
      setOverviewNonce((value) => value + 1);
      setNotice(t("vm.notice.probed", { name: saved.name, status: vmStatusView(updated).label }));
    } catch (refreshError) {
      try {
        const latest = await getVirtualMachine(saved.id);
        upsertMachine(latest);
        setNotice(t("vm.notice.probed", { name: saved.name, status: vmStatusView(latest).label }));
      } catch (fetchError) {
        setNotice(t("vm.notice.savedUnverified", { name: saved.name }));
      }
      setError(refreshError?.message || t("vm.error.refreshFailed"));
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
      setScanState({ open: true, loading: false, error: scanError?.message || t("vm.error.scanFailed"), items: [], adding: "" });
    }
  }

  async function rescanVirtualMachines() {
    setScanState((current) => ({ ...current, loading: true, error: "" }));
    try {
      const items = await scanVirtualMachines();
      setScanState((current) => ({ ...current, loading: false, error: "", items: Array.isArray(items) ? items : [] }));
    } catch (scanError) {
      setScanState((current) => ({ ...current, loading: false, error: scanError?.message || t("vm.error.scanFailed") }));
    }
  }

  function addFromCandidate(candidate) {
    setScanState((current) => ({ ...current, open: false }));
    openCreateForm(candidateToMachine(candidate));
  }

  async function runMachineAction(machine, action, label) {
    setBusyAction(`${action}:${machine.id}`);
    setError("");
    if (action === "refresh") setNotice(t("vm.notice.refreshing"));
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
      setError(actionError?.message || t("vm.error.actionFailed", { action: label || t("vm.actionFallback") }));
    } finally {
      setBusyAction("");
    }
  }

  async function handleConsole(machine) {
    setError("");
    try {
      await openVirtualMachineConsole(machine.id);
    } catch (consoleError) {
      setError(consoleError?.message || t("vm.error.consoleFailed"));
    }
  }

  async function handleTestConnection(machine) {
    setBusyAction(`test:${machine.id}`);
    setError("");
    try {
      const output = await testVirtualMachineConnection(machine.id);
      setNotice(t("vm.notice.connected", { target: output || machine.name }));
    } catch (testError) {
      setError(testError?.message || t("vm.error.testFailed"));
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
      setNotice(machine.pinned ? t("vm.notice.unpinned", { name: machine.name }) : t("vm.notice.pinned", { name: machine.name }));
    } catch (pinError) {
      setError(pinError?.message || t("vm.error.pinFailed"));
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
      setNotice(t("vm.notice.deleted", { name: deleteTarget.name }));
      setDeleteTarget(null);
    } catch (deleteError) {
      setError(deleteError?.message || t("vm.error.deleteFailed"));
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
        <div className="vm-empty vm-empty-page"><strong>{t("vm.loading")}</strong></div>
      </div>
    );
  }

  if (!selectedMachine) {
    return (
      <div className="virtual-machines-view">
        <header className="vm-page-header">
          <div>
            <h1>{t("vm.title")}</h1>
            <p className="vm-page-subtitle">
              {t("vm.subtitle", { total: machines.length, local: localServerCount, cloud: machines.length - localServerCount })}
            </p>
          </div>
          <div className="vm-panel-actions">
            <button
              type="button"
              className={`toolbar-icon-button${refreshingServers ? " refreshing" : ""}`}
              onClick={() => { void refreshAllServers(); }}
              aria-label={t("common.refresh")}
              data-tooltip={t("common.refresh")}
              aria-busy={refreshingServers}
              disabled={loading || refreshingServers}
            >
              <Icon type="refresh" className="button-icon" />
            </button>
            <button
              type="button"
              className="toolbar-icon-button"
              onClick={() => { void handleScan(); }}
              aria-label={t("vm.action.scan")}
              data-tooltip={t("vm.action.scan")}
            >
              <Icon type="scan" className="button-icon" />
            </button>
            <button
              type="button"
              className="toolbar-icon-button"
              onClick={() => openCreateForm(null)}
              aria-label={t("services.action.add")}
              data-tooltip={t("services.action.add")}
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
            aria-label={t("vm.filter.typeAria")}
          >
            <option value="all">{t("vm.filter.type.all")}</option>
            <option value="local">{t("vm.category.local")}</option>
            <option value="custom">{t("vm.category.custom")}</option>
            <optgroup label={t("vm.filter.platformGroup")}>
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
            aria-label={t("vm.filter.statusAria")}
          >
            <option value="all">{t("vm.filter.status.all")}</option>
            <option value="running">{t("status.running")}</option>
            <option value="starting">{t("status.starting")}</option>
            <option value="paused">{t("vm.status.paused")}</option>
            <option value="stopped">{t("status.stopped")}</option>
            <option value="error">{t("status.failedCheck")}</option>
            <option value="unknown">{t("vm.status.unknown")}</option>
          </Select>
          {hasActiveFilters ? (
            <button type="button" className="ghost-button small-button" onClick={clearServerFilters}>{t("vm.filter.clear")}</button>
          ) : null}
          <span className="vm-filter-count">{t("vm.filter.count", { shown: filteredMachines.length, total: machines.length })}</span>
        </div>

        {error ? <div className="vm-error" role="alert">{error}</div> : null}
        {notice ? <div className="vm-notice" role="status">{notice}</div> : null}

        {machines.length === 0 ? (
          <div className="vm-empty vm-empty-page">
            <strong>{t("vm.empty.title")}</strong>
            <p>{t("vm.empty.body")}</p>
          </div>
        ) : filteredMachines.length === 0 ? (
          <div className="vm-empty vm-empty-page">
            <strong>{t("vm.filterEmpty.title")}</strong>
            <p>{t("vm.filterEmpty.body")}</p>
            <button type="button" className="ghost-button small-button" onClick={clearServerFilters}>{t("vm.filter.clear")}</button>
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
                  aria-label={t("vm.card.enterAria", { name: machine.name })}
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
                      aria-label={machine.pinned ? t("vm.card.unpin") : t("vm.card.pin")}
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
                        ? t("vm.card.wslDirect")
                        : machine.protocol
                          ? t("vm.card.remote", {
                              protocol: machine.protocol.toUpperCase(),
                              username: machine.username || t("vm.card.usernameFallback"),
                              host: machine.host || t("vm.card.hostFallback"),
                            })
                          : t("vm.card.notConfigured")}
                    </span>
                    <span>{t("vm.card.counts", { services: (machine.services || []).length, environments: (machine.environments || []).length })}</span>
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
            title={t("vm.scan.title")}
            onClose={() => setScanState((current) => ({ ...current, open: false }))}
            wide
            centered
            headerActions={(
              <button type="button" className="ghost-button small-button" onClick={() => { void rescanVirtualMachines(); }} disabled={scanState.loading}>
                <Icon type="refresh" className="button-icon" />
                <span>{t("vm.scan.rescan")}</span>
              </button>
            )}
          >
            <div className="vm-scan-panel">
              {scanState.error ? <div className="vm-error" role="alert">{scanState.error}</div> : null}
              {scanState.loading ? <div className="vm-empty"><strong>{t("vm.scan.scanning")}</strong><p>{t("vm.scan.scanningHint")}</p></div> : null}
              {!scanState.loading && scanState.items.length === 0 ? (
                <div className="vm-empty"><strong>{t("vm.scan.empty")}</strong><p>{t("vm.scan.emptyHint")}</p></div>
              ) : null}
              {!scanState.loading && scanState.items.length ? (
                <div className="vm-scan-list">
                  {scanState.items.map((item) => (
                    <div key={`${item.provider}|${item.providerRef}`} className="vm-scan-row">
                      <div className="vm-scan-main">
                        <strong>{item.name}</strong>
                        <span>{providerLabel(item.provider)} · {guestLabel(item.guestOS)} · {vmStatusLabel(item.status)} · {item.providerRef}</span>
                      </div>
                      <button type="button" className={item.added ? "ghost-button small-button" : "primary-button small-button"} disabled={item.added} onClick={() => addFromCandidate(item)}>
                        {item.added ? t("vm.scan.added") : t("vm.scan.add")}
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
          <Modal title={t("vm.delete.title")} onClose={() => !deleteBusy && setDeleteTarget(null)} showClose={false}>
            <div className="confirm-dialog-body">
              <p>{t("vm.delete.confirmLead")} <strong>{deleteTarget.name}</strong> {t("vm.delete.confirmTail")}</p>
            </div>
            <div className="form-actions modal-form-actions">
              <button type="button" className="ghost-button" onClick={() => setDeleteTarget(null)} disabled={deleteBusy}>{t("common.cancel")}</button>
              <button type="button" className="danger-button" onClick={() => { void confirmDelete(); }} disabled={deleteBusy}>{deleteBusy ? t("vm.deleting") : t("app.confirmDelete")}</button>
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
            aria-label={t("vm.detail.backAria")}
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
            onClick={() => { void runMachineAction(selectedMachine, "refresh", t("vm.notice.statusRefreshed")); }}
            aria-label={t("common.refresh")}
            aria-busy={busyAction === `refresh:${selectedMachine.id}`}
            data-tooltip={t("common.refresh")}
          >
            <Icon type="refresh" className="button-icon" />
          </button>
          {providerControls && !isRunning ? (
            <button type="button" className="primary-button small-button" disabled={busyAction === `start:${selectedMachine.id}`} onClick={() => { void runMachineAction(selectedMachine, "start", t("vm.notice.powerOnSent")); }}>{t("vm.action.powerOn")}</button>
          ) : null}
          {providerControls && isRunning ? (
            <>
              <button type="button" className="ghost-button small-button" disabled={busyAction === `stop:${selectedMachine.id}`} onClick={() => { void runMachineAction(selectedMachine, "stop", t("vm.notice.powerOffSent")); }}>{t("vm.action.powerOff")}</button>
              <button type="button" className="ghost-button small-button" disabled={busyAction === `restart:${selectedMachine.id}`} onClick={() => { void runMachineAction(selectedMachine, "restart", t("vm.notice.restartSent")); }}>{t("vm.action.restart")}</button>
            </>
          ) : null}
          {providerControls && selectedMachine.provider !== "wsl" ? (
            <button type="button" className="ghost-button small-button" onClick={() => { void handleConsole(selectedMachine); }}>{t("vm.action.console")}</button>
          ) : null}
          {remoteReady ? (
            <button
              type="button"
              className={`toolbar-icon-button${busyAction === `test:${selectedMachine.id}` ? " refreshing" : ""}`}
              disabled={busyAction === `test:${selectedMachine.id}`}
              onClick={() => { void handleTestConnection(selectedMachine); }}
              aria-label={t("vm.detail.testAria")}
              aria-busy={busyAction === `test:${selectedMachine.id}`}
              data-tooltip={t("vm.detail.testAria")}
            >
              <Icon type="plug" className="button-icon" />
            </button>
          ) : null}
          <button
            type="button"
            className="toolbar-icon-button"
            onClick={() => openCreateForm(selectedMachine)}
            aria-label={t("vm.detail.editAria")}
            data-tooltip={t("vm.detail.editAria")}
          >
            <Icon type="edit" className="button-icon" />
          </button>
          <button
            type="button"
            className="toolbar-icon-button"
            onClick={() => setDeleteTarget(selectedMachine)}
            aria-label={t("vm.detail.deleteAria")}
            data-tooltip={t("vm.detail.deleteAria")}
          >
            <Icon type="trash" className="button-icon" />
          </button>
        </div>
      </header>

      {error ? <div className="vm-error" role="alert">{error}</div> : null}
      {notice ? <div className="vm-notice" role="status">{notice}</div> : null}

      <div className="vm-tabs" role="tablist" aria-label={t("vm.tabs.aria")}>
        {[
          { key: "overview", label: t("vm.tab.overview") },
          { key: "services", label: t("vm.tab.services") },
          { key: "environments", label: t("vm.tab.environments") },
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
              <strong>{t("vm.overview.title")}</strong>
              <span className="vm-panel-meta">
                {selectedMachine.provider === "wsl"
                  ? t("vm.card.wslDirect")
                  : selectedMachine.protocol
                    ? `${t("vm.card.remote", {
                        protocol: selectedMachine.protocol.toUpperCase(),
                        username: selectedMachine.username || t("vm.card.usernameFallback"),
                        host: selectedMachine.host || t("vm.card.hostFallback"),
                      })}:${selectedMachine.port || ""}`
                    : t("vm.card.notConfigured")}
                {overview.refreshing ? t("vm.overview.cached") : ""}
              </span>
            </div>
          </div>

          {overview.unconfigured ? (
            <div className="vm-empty">
              <strong>{t("vm.overview.unconfiguredTitle")}</strong>
              <p>{t("vm.overview.unconfiguredBody")}</p>
              <div className="vm-panel-actions">
                <button type="button" className="primary-button small-button" onClick={() => openCreateForm(selectedMachine)}>{t("vm.overview.configure")}</button>
              </div>
            </div>
          ) : overview.loading ? (
            <div className="vm-empty"><strong>{t("vm.overview.loadingTitle")}</strong><p>{t("vm.overview.loadingBody")}</p></div>
          ) : overview.error && !overview.data ? (
            <div className="vm-error-block">
              <div className="vm-error" role="alert">{overview.error}</div>
              <p className="vm-form-hint">{t("vm.overview.errorHint")}</p>
              <div className="vm-panel-actions">
                <button type="button" className="ghost-button small-button" onClick={() => { void handleTestConnection(selectedMachine); }}>{t("vm.overview.test")}</button>
                <button type="button" className="ghost-button small-button" onClick={() => openCreateForm(selectedMachine)}>{t("vm.overview.edit")}</button>
              </div>
            </div>
          ) : overview.data ? (
            <>
              {overview.error ? (
                <div className="vm-error-block">
                  <div className="vm-error" role="alert">{overview.error}</div>
                  <p className="vm-form-hint">{t("vm.overview.staleHint")}</p>
                </div>
              ) : null}
              <div className="vm-overview-grid">
                <div className="vm-overview-item"><span>{t("vm.overview.hostname")}</span><strong>{overview.data.hostname || "—"}</strong></div>
                <div className="vm-overview-item"><span>{t("vm.overview.os")}</span><strong>{overview.data.os || "—"}</strong></div>
                <div className="vm-overview-item"><span>{t("vm.overview.kernel")}</span><strong>{overview.data.kernel || "—"}</strong></div>
                <div className="vm-overview-item"><span>{t("vm.overview.arch")}</span><strong>{overview.data.arch || "—"}</strong></div>
                <div className="vm-overview-item"><span>{t("vm.overview.uptime")}</span><strong>{overview.refreshing ? t("vm.overview.reading") : formatUptime(overview.data.uptimeSeconds)}</strong></div>
                <div className="vm-overview-item">
                  <span>{t("vm.overview.cpu")}</span>
                  <strong>
                    {overview.data.cpuCores ? t("vm.overview.cores", { count: overview.data.cpuCores }) : "—"}
                    {overview.refreshing
                      ? ` · ${t("vm.overview.reading")}`
                      : overview.data.cpuUsagePercent
                        ? ` · ${Math.round(overview.data.cpuUsagePercent)}%`
                        : ""}
                  </strong>
                </div>
                <div className="vm-overview-item">
                  <span>{t("vm.overview.memory")}</span>
                  <strong>
                    {overview.refreshing
                      ? (overview.data.memoryTotalMB ? `${t("vm.overview.reading")} / ${formatBytesMB(overview.data.memoryTotalMB)}` : t("vm.overview.reading"))
                      : overview.data.memoryTotalMB
                        ? `${formatBytesMB(overview.data.memoryUsedMB)} / ${formatBytesMB(overview.data.memoryTotalMB)}`
                        : "—"}
                  </strong>
                </div>
                <div className="vm-overview-item">
                  <span>{t("vm.overview.disk")}</span>
                  <strong>
                    {overview.refreshing
                      ? (overview.data.diskTotalGB ? `${t("vm.overview.reading")} / ${formatGB(overview.data.diskTotalGB)}` : t("vm.overview.reading"))
                      : overview.data.diskTotalGB
                        ? `${formatGB(overview.data.diskUsedGB)} / ${formatGB(overview.data.diskTotalGB)}`
                        : "—"}
                  </strong>
                </div>
                <div className="vm-overview-item"><span>{t("vm.overview.ip")}</span><strong>{overview.data.ips?.length ? overview.data.ips.join(", ") : "—"}</strong></div>
                <div className="vm-overview-item"><span>{t("vm.overview.load")}</span><strong>{overview.refreshing ? t("vm.overview.reading") : overview.data.loadAverage || "—"}</strong></div>
                <div className="vm-overview-item"><span>systemd</span><strong>{overview.data.systemdAvailable ? t("vm.overview.available") : t("vm.overview.unavailable")}</strong></div>
                <div className="vm-overview-item"><span>Docker</span><strong>{overview.data.dockerAvailable ? t("vm.overview.available") : t("vm.overview.notDetected")}</strong></div>
                <div className="vm-overview-item"><span>{t("vm.overview.collectedAt")}</span><strong>{overview.refreshing ? t("vm.overview.updating") : overview.data.collectedAt || "—"}</strong></div>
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
        <Modal title={t("vm.delete.title")} onClose={() => !deleteBusy && setDeleteTarget(null)} showClose={false}>
          <div className="confirm-dialog-body">
            <p>{t("vm.delete.confirmLead")} <strong>{deleteTarget.name}</strong> {t("vm.delete.confirmTail")}</p>
          </div>
          <div className="form-actions modal-form-actions">
            <button type="button" className="ghost-button" onClick={() => setDeleteTarget(null)} disabled={deleteBusy}>{t("common.cancel")}</button>
            <button type="button" className="danger-button" onClick={() => { void confirmDelete(); }} disabled={deleteBusy}>{deleteBusy ? t("vm.deleting") : t("app.confirmDelete")}</button>
          </div>
        </Modal>
      ) : null}
    </div>
  );
}
