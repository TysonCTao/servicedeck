import { useEffect, useMemo, useRef, useState } from "react";
import "./App.css";
import { Events, System, Window } from "@wailsio/runtime";
import CompactOverlay from "./components/CompactOverlay";
import Icon from "./components/Icon";
import ThemedAppIcon from "./components/ThemedAppIcon";
import ThemeIconFilter from "./components/ThemeIconFilter";
import SettingsView from "./components/SettingsView";
import EnvironmentView from "./components/EnvironmentView";
import VirtualMachinesView from "./components/VirtualMachinesView";
import LogsView from "./components/LogsView";
import ServiceToolbar from "./components/ServiceToolbar";
import ServiceOverview from "./components/ServiceOverview";
import ServiceCheckNotice from "./components/ServiceCheckNotice";
import ServiceGrid from "./components/ServiceGrid";
import ServiceListView from "./components/ServiceListView";
import ServiceDrawer from "./components/ServiceDrawer";
import WindowControls from "./components/WindowControls";
import LogViewerPanel from "./components/LogViewerPanel";
import DockerContainersPanel from "./components/DockerContainersPanel";
import WindowsServicesPanel from "./components/WindowsServicesPanel";
import CreateServiceModal from "./components/CreateServiceModal";
import EditServiceModal from "./components/EditServiceModal";
import Modal from "./components/common/Modal";
import MessageToast from "./components/common/MessageToast";
import { useInterval } from "./hooks/useInterval";
import "./theme-glass.css";

import { useWindowMode } from "./hooks/useWindowMode";
import { LOG_REFRESH_INTERVAL_MS, METRICS_REFRESH_INTERVAL_MS, NAVIGATE_VIEW_EVENT, NAV_ITEMS, SERVICE_TEMPLATES } from "./utils/constants";
import { nowLabel, resolveFrontendServerUrl } from "./utils/format";
import { isRunningService, serviceStatusView, summarizeServiceStatuses } from "./utils/status";
import {
  DEFAULT_THEME_SETTINGS,
  applyThemeSettings,
  getInitialThemeSettings,
  normalizeThemeSettings,
  persistThemeSettings,
} from "./utils/theme";
import {
  defaultBasicSettingsFormValue,
  emptyBasicSettingsForm,
  getInitialBasicSettings,
  persistBasicSettings,
  toBasicSettingsForm,
  toBasicSettingsPayload,
} from "./utils/settings";
import {
  applyDefaultsToServiceForm,
  createDefaultsRecord,
  emptyDefaultsForm,
  emptyServiceForm,
  getPreferredCreateType,
  makeServiceFormFromDefaults,
  syncInstallDir,
  toDefaultsForm,
  toDefaultsPayload,
  toServiceForm,
  toServicePayload,
} from "./utils/forms";
import {
  chooseInstallDirectory,
  clearLogs,
  createService,
  createServiceFromDockerContainer,
  createServiceFromWindowsService,
  deleteService,
  detectEnvironments,
  exportLogs,
  getServiceLog,
  getServiceResourceMetrics,
  importOllamaService,
  listDockerContainers,
  listWindowsServiceCandidates,
  loadSettings,
  loadState,
  minimizeToTray,
  openServiceDirectory,
  refreshAllServiceStatuses,
  refreshCompactWindowLayout,
  refreshServiceStatus,
  refreshServiceStatusSilent,
  reloadService,
  restoreMainWindow,
  saveBasicSettings,
  saveDefaults,
  saveThemeSettings,
  startService,
  stopService,
  togglePinned,
  updateService,
} from "./api/backend";

const SERVICE_VIEW_STORAGE_KEY = "servicedeck.service-view";
const FIRST_SERVICE_TYPE = SERVICE_TEMPLATES.find((item) => item.enabled)?.key || "mysql";

function getInitialServiceView() {
  if (typeof window === "undefined" || !window.localStorage) return "card";
  try {
    return window.localStorage.getItem(SERVICE_VIEW_STORAGE_KEY) === "list" ? "list" : "card";
  } catch (error) {
    return "card";
  }
}

function App() {
  const [services, setServices] = useState([]);
  const [resourceMetrics, setResourceMetrics] = useState({});
  const [defaults, setDefaults] = useState([]);
  const [logs, setLogs] = useState([]);
  const [environmentItems, setEnvironmentItems] = useState([]);
  const [environmentScannedAt, setEnvironmentScannedAt] = useState("");
  const [serverCount, setServerCount] = useState(0);
  const [virtualMachines, setVirtualMachines] = useState([]);
  const [search, setSearch] = useState("");
  const [statusFilter, setStatusFilter] = useState("all");
  const [serviceView, setServiceView] = useState(getInitialServiceView);
  const [activeView, setActiveView] = useState("all");
  const [selectedId, setSelectedId] = useState("");
  const [activeSettingsSection, setActiveSettingsSection] = useState("basic");
  const [selectedSettingType, setSelectedSettingType] = useState(FIRST_SERVICE_TYPE);
  const [showCreatePanel, setShowCreatePanel] = useState(false);
  const [showEditPanel, setShowEditPanel] = useState(false);
  const [showDeleteConfirm, setShowDeleteConfirm] = useState(false);
  const [showDetailDrawer, setShowDetailDrawer] = useState(false);
  const [showLogPanel, setShowLogPanel] = useState(false);
  const [showDockerPanel, setShowDockerPanel] = useState(false);
  const [showServiceScanPanel, setShowServiceScanPanel] = useState(false);
  const [createForm, setCreateForm] = useState(emptyServiceForm());
  const [editForm, setEditForm] = useState(emptyServiceForm());
  const [settingsForm, setSettingsForm] = useState(emptyDefaultsForm(FIRST_SERVICE_TYPE));
  const [basicSettingsForm, setBasicSettingsForm] = useState(emptyBasicSettingsForm());
  const [themeSettings, setThemeSettings] = useState(() => getInitialThemeSettings());
  const [themeForm, setThemeForm] = useState(() => getInitialThemeSettings());
  const [settingsDataFile, setSettingsDataFile] = useState("");
  const [frontendServerUrl, setFrontendServerUrl] = useState("");
  const [activeLogItem, setActiveLogItem] = useState(null);
  const [logAutoRefresh, setLogAutoRefresh] = useState(true);
  const [logFilterPreset, setLogFilterPreset] = useState(null);
  const [activeDockerItem, setActiveDockerItem] = useState(null);
  const [logViewer, setLogViewer] = useState({ content: "", logPath: "", updatedAt: "", loading: false, error: "" });
  const [dockerViewer, setDockerViewer] = useState({ items: [], loading: false, error: "", adding: "" });
  const [serviceScanViewer, setServiceScanViewer] = useState({ items: [], loading: false, error: "", adding: "" });
  const windowMode = useWindowMode();
  const [platform, setPlatform] = useState("");
  const [basicSettings, setBasicSettings] = useState(getInitialBasicSettings());
  const servicesRef = useRef(services);
  const lastHydratedBasicSettingsRef = useRef("");
  const lastHydratedThemeRef = useRef("");
  const isStatusPollingRef = useRef(false);
  const hasBootstrappedStatusRefreshRef = useRef(false);
  const environmentScanRequestedRef = useRef(false);
  const lastCompactLayoutSignatureRef = useRef("");
  const [feedback, setFeedback] = useState("");
  const [lastUpdated, setLastUpdated] = useState("");
  const [settingsUpdated, setSettingsUpdated] = useState("");
  const [loading, setLoading] = useState(true);
  const [isRefreshing, setIsRefreshing] = useState(false);
  const [pendingServiceId, setPendingServiceId] = useState("");

  const previewingTheme = activeView === "settings" && activeSettingsSection === "theme";
  const appliedTheme = previewingTheme ? normalizeThemeSettings(themeForm) : themeSettings;

  const defaultsMap = useMemo(
    () => Object.fromEntries(defaults.map((item) => [item.type, item])),
    [defaults],
  );

  const visibleServices = useMemo(() => {
    const query = search.trim().toLowerCase();
    return services.filter((item) => {
      const view = serviceStatusView(item);
      if (statusFilter === "running" && !(view.confirmed && item.status === "running")) return false;
      if (statusFilter === "starting" && !(view.confirmed && item.status === "starting")) return false;
      if (statusFilter === "stopped" && !(view.confirmed && item.status !== "running" && item.status !== "starting")) return false;
      if (statusFilter === "unknown" && view.confirmed) return false;
      if (!query) return true;
      return [item.name, item.type, item.notes, (item.ports || []).join(","), view.label].join(" ").toLowerCase().includes(query);
    });
  }, [services, search, statusFilter]);

  const selectedService = useMemo(
    () => services.find((item) => item.id === selectedId) ?? visibleServices[0] ?? services[0] ?? null,
    [services, selectedId, visibleServices],
  );
  const selectedDefaults = defaultsMap[selectedSettingType] ?? createDefaultsRecord(selectedSettingType);
  const statusCounts = useMemo(() => summarizeServiceStatuses(services), [services]);
  const compactRunningServiceCount = useMemo(() => services.filter(isRunningService).length, [services]);
  const compactEnvironmentGroupCount = useMemo(() => {
    const types = new Set();
    environmentItems.forEach((item) => types.add(item.type));
    return types.size;
  }, [environmentItems]);
  const compactLayoutSignature = `${compactRunningServiceCount}:${compactEnvironmentGroupCount}`;
  const pinnedCount = services.filter((item) => item.pinned).length;
  const statusRefreshDelayMs = Math.max(Number(basicSettings.statusRefreshDelaySeconds) || 0, 0) * 1000;

  useEffect(() => {
    hydrate();
    void System.Environment().then((info) => {
      setPlatform((info?.OS || "").toLowerCase());
    }).catch(() => {});
    setFrontendServerUrl(resolveFrontendServerUrl());
  }, []);

  useEffect(() => {
    if (activeView === "logs") {
      void hydrate();
    }
  }, [activeView]);

  useEffect(() => {
    servicesRef.current = services;
  }, [services]);

  useEffect(() => {
    try {
      window.localStorage?.setItem(SERVICE_VIEW_STORAGE_KEY, serviceView);
    } catch (error) {
      // Ignore local persistence failures and keep using the in-memory choice.
    }
  }, [serviceView]);

  useEffect(() => {
    if (selectedService) {
      setSelectedId(selectedService.id);
    }
  }, [selectedService]);

  const selectedDefaultsSignature = useMemo(() => JSON.stringify(selectedDefaults), [selectedDefaults]);

  useEffect(() => {
    setSettingsForm(toDefaultsForm(selectedDefaults));
  }, [selectedSettingType, selectedDefaultsSignature]);

  async function hydrate(message = "") {
    setLoading(true);
    try {
      const [state, settings] = await Promise.all([loadState(), loadSettings()]);
      const nextServices = state.items ?? [];
      const nextDefaults = settings.defaults?.length ? settings.defaults : state.defaults ?? [];
      const nextLogs = settings.logs?.length ? settings.logs : state.logs ?? [];
      const nextBasicSettings = settings.basicSettings ?? state.basicSettings ?? defaultBasicSettingsFormValue();
      const rawTheme = settings.theme ?? state.theme ?? DEFAULT_THEME_SETTINGS;
      const nextThemeSettings = normalizeThemeSettings(rawTheme);
      const nextThemeSignature = JSON.stringify(nextThemeSettings);
      setServices(nextServices);
      setDefaults(nextDefaults);
      setLogs(nextLogs);
      setEnvironmentItems(Array.isArray(state.environments) ? state.environments : []);
      setEnvironmentScannedAt(state.environmentLastScannedAt || "");
      const nextVirtualMachines = Array.isArray(state.virtualMachines) ? state.virtualMachines : [];
      setVirtualMachines(nextVirtualMachines);
      setServerCount(nextVirtualMachines.length);
      const nextBasicSettingsSignature = JSON.stringify(nextBasicSettings);
      if (lastHydratedBasicSettingsRef.current !== nextBasicSettingsSignature) {
        lastHydratedBasicSettingsRef.current = nextBasicSettingsSignature;
        setBasicSettings(nextBasicSettings);
        persistBasicSettings(nextBasicSettings);
        setBasicSettingsForm(toBasicSettingsForm(nextBasicSettings));
      }
      if (lastHydratedThemeRef.current !== nextThemeSignature) {
        lastHydratedThemeRef.current = nextThemeSignature;
        setThemeSettings(nextThemeSettings);
        setThemeForm(nextThemeSettings);
        persistThemeSettings(nextThemeSettings);
      }
      setSettingsDataFile(settings.dataFile || "");
      setLastUpdated(state.lastUpdated ?? nowLabel());
      setSettingsUpdated(settings.lastUpdated ?? nowLabel());
      setSelectedId((current) => current || nextServices[0]?.id || "");
      setSelectedSettingType((current) => current || nextDefaults[0]?.type || FIRST_SERVICE_TYPE);
      if (message) setFeedback(message);
    } catch (error) {
      setFeedback(error.message || "加载数据失败");
    } finally {
      setLoading(false);
    }
  }

  async function loadResourceMetrics() {
    if (typeof document !== "undefined" && document.visibilityState === "hidden") return;
    try {
      const items = await getServiceResourceMetrics();
      const next = {};
      (Array.isArray(items) ? items : []).forEach((item) => {
        if (item?.serviceId) next[item.serviceId] = item;
      });
      setResourceMetrics(next);
    } catch (error) {
      // Keep the last known resource values if a collection pass fails.
    }
  }

  async function runAction(task, fallbackMessage, options = {}) {
    const { refreshOnError = false } = options;
    try {
      await task();
    } catch (error) {
      const message = error.message || fallbackMessage;
      if (refreshOnError) {
        await hydrate(message);
        return;
      }
      setFeedback(message);
    }
  }

  async function loadServiceLog(item, { keepOpen = false } = {}) {
    setLogViewer((current) => ({
      ...current,
      loading: true,
      error: "",
      ...(keepOpen ? {} : { content: "", logPath: item.logPath || "", updatedAt: "" }),
    }));

    try {
      const snapshot = await getServiceLog(item.id);
      setLogViewer({
        content: snapshot.content || "",
        logPath: snapshot.logPath || item.logPath || "",
        updatedAt: snapshot.updatedAt || "",
        loading: false,
        error: "",
      });
    } catch (error) {
      setLogViewer((current) => ({
        ...current,
        loading: false,
        error: error.message || "读取日志失败",
      }));
    }
  }

  function openLogPanel(item) {
    if (!item?.logPath?.trim()) {
      setFeedback(`${item?.name || "该服务"} 未配置日志文件`);
      return;
    }
    setActiveLogItem(item);
    setLogAutoRefresh(true);
    setShowLogPanel(true);
    void loadServiceLog(item);
  }

  function openDetails(item) {
    setSelectedId(item.id);
    setShowDetailDrawer(true);
  }

  function openExecutionLogs(item) {
    setShowDetailDrawer(false);
    setLogFilterPreset({
      serviceId: item.id,
      serviceLabel: item.name,
      result: "all",
      nonce: Date.now(),
    });
    setActiveView("logs");
  }

  async function loadDockerContainers() {
    setDockerViewer((current) => ({ ...current, loading: true, error: "" }));
    try {
      const items = await listDockerContainers();
      setDockerViewer({ items: Array.isArray(items) ? items : [], loading: false, error: "", adding: "" });
    } catch (error) {
      setDockerViewer((current) => ({ ...current, loading: false, error: error.message || "读取 Docker 容器失败", adding: "" }));
    }
  }

  function openDockerPanel(item) {
    setActiveDockerItem(item);
    setShowDockerPanel(true);
    setDockerViewer({ items: [], loading: true, error: "", adding: "" });
    void loadDockerContainers();
  }

  async function loadWindowsServiceCandidates({ keepOpen = false } = {}) {
    setServiceScanViewer((current) => ({
      items: keepOpen ? current.items : [],
      loading: true,
      error: "",
      adding: current.adding || "",
    }));
    try {
      const items = await listWindowsServiceCandidates();
      setServiceScanViewer({ items: Array.isArray(items) ? items : [], loading: false, error: "", adding: "" });
    } catch (error) {
      setServiceScanViewer((current) => ({
        ...current,
        loading: false,
        error: error.message || "扫描 Windows 服务失败",
        adding: "",
      }));
    }
  }

  function openServiceScanPanel() {
    setShowServiceScanPanel(true);
    void loadWindowsServiceCandidates();
  }

  function openEditPanel(item) {
    setSelectedId(item.id);
    setEditForm(toServiceForm(item));
    setShowEditPanel(true);
  }

  function scheduleStatusRefresh(item, actionLabel, delayMs = 0) {
    const refresh = async () => {
      try {
        await refreshServiceStatusSilent(item.id);
        await hydrate(`${item.name} ${actionLabel}后状态已刷新`);
      } catch (error) {
        setFeedback(error.message || `${item.name} 延迟刷新状态失败`);
      }
    };

    if (delayMs > 0) {
      window.setTimeout(refresh, delayMs);
      return;
    }
    void refresh();
  }

  async function refreshAllStatuses(options = {}) {
    const { silent = false, feedbackMessage = "" } = options;
    if (isStatusPollingRef.current) return;

    if (!servicesRef.current.length) return;

    const manual = !silent;
    isStatusPollingRef.current = true;
    if (manual) setIsRefreshing(true);
    let firstError = "";

    try {
      try {
        await refreshAllServiceStatuses();
      } catch (error) {
        firstError = error.message || "状态刷新失败";
      }

      await hydrate(silent ? "" : (feedbackMessage || "全部服务状态已刷新"));
      if (!silent && firstError) {
        setFeedback(firstError);
      }
    } finally {
      isStatusPollingRef.current = false;
      if (manual) setIsRefreshing(false);
    }
  }

  function openCreatePanel() {
    const nextType = getPreferredCreateType(defaults);
    setCreateForm(makeServiceFormFromDefaults(defaultsMap[nextType]));
    setShowCreatePanel(true);
  }

  async function handlePickInstallDir(form, setForm) {
    const picked = await chooseInstallDirectory(form.path || form.workingDir || "").catch(() => "");
    if (!picked) return;
    setForm((state) => ({ ...state, ...syncInstallDir(picked) }));
  }

  async function handleCreate(event) {
    event.preventDefault();
    await runAction(async () => {
      const payload = toServicePayload(createForm);
      await createService(payload);
      setShowCreatePanel(false);
      setCreateForm(emptyServiceForm());
      await hydrate(`已新增 ${payload.name}`);
    }, "新增失败");
  }

  async function handleUpdate(event) {
    event.preventDefault();
    if (!selectedService) return;
    await runAction(async () => {
      const payload = { ...toServicePayload(editForm), id: selectedService.id };
      await updateService(payload);
      setShowEditPanel(false);
      await hydrate(`已更新 ${payload.name}`);
    }, "更新失败");
  }

  function requestDelete() {
    if (!selectedService) return;
    setShowDeleteConfirm(true);
  }

  async function handleDelete() {
    if (!selectedService) return;
    await runAction(async () => {
      await deleteService(selectedService.id);
      setSelectedId("");
      setShowEditPanel(false);
      setShowDeleteConfirm(false);
      setShowDetailDrawer(false);
      await hydrate(`已删除 ${selectedService.name}`);
    }, "删除失败");
  }

  async function handleToggleStatus(item) {
    setPendingServiceId(item.id);
    try {
      await runAction(async () => {
        if (item.status === "running") {
        await stopService(item.id);
        await hydrate(
          statusRefreshDelayMs > 0
            ? `${item.name} 停止命令已执行，${statusRefreshDelayMs / 1000} 秒后刷新状态`
            : `${item.name} 停止命令已执行，正在刷新状态`,
        );
        scheduleStatusRefresh(item, "停止", statusRefreshDelayMs);
        return;
      }
      await startService(item.id);
      const startRefreshDelayMs = item.type === "generic" ? Math.max(statusRefreshDelayMs, 3000) : statusRefreshDelayMs;
      await hydrate(
        startRefreshDelayMs > 0
          ? `${item.name} 启动命令已执行，${startRefreshDelayMs / 1000} 秒后刷新状态`
          : `${item.name} 启动命令已执行，正在刷新状态`,
      );
      scheduleStatusRefresh(item, "启动", startRefreshDelayMs);
      }, "状态切换失败", { refreshOnError: true });
    } finally {
      setPendingServiceId((current) => (current === item.id ? "" : current));
    }
  }

  async function handleRefreshStatus(item) {
    setPendingServiceId(item.id);
    try {
      await runAction(async () => {
        await refreshServiceStatus(item.id);
        await hydrate(`${item.name} 状态已刷新`);
      }, "刷新状态失败", { refreshOnError: true });
    } finally {
      setPendingServiceId((current) => (current === item.id ? "" : current));
    }
  }

  async function handleReload(item) {
    setPendingServiceId(item.id);
    try {
      await runAction(async () => {
        await reloadService(item.id);
        await hydrate(`${item.name} 已重载`);
        scheduleStatusRefresh(item, "重载", statusRefreshDelayMs);
      }, "重载失败", { refreshOnError: true });
    } finally {
      setPendingServiceId((current) => (current === item.id ? "" : current));
    }
  }

  async function handleOpenDirectory(item) {
    await runAction(async () => {
      await openServiceDirectory(item.id);
      setFeedback(`${item.name} 部署目录已打开`);
    }, "打开部署目录失败");
  }

  async function handleCreateFromWindowsService(service) {
    await runAction(async () => {
      setServiceScanViewer((current) => ({ ...current, adding: service.name }));
      try {
        await createServiceFromWindowsService(service.name);
        setServiceScanViewer((current) => ({
          ...current,
          adding: "",
          items: current.items.map((item) => (
            item.name === service.name ? { ...item, added: true } : item
          )),
        }));
        await hydrate(`已从 Windows 服务新增 ${service.programName || service.displayName || service.name}`);
      } catch (error) {
        setServiceScanViewer((current) => ({ ...current, adding: "" }));
        throw error;
      }
    }, "从 Windows 服务新增失败");
  }

  async function handleCreateFromDockerContainer(container) {
    await runAction(async () => {
      setDockerViewer((current) => ({ ...current, adding: container.name }));
      try {
        await createServiceFromDockerContainer(container.name);
        setDockerViewer((current) => ({
          ...current,
          adding: "",
          items: current.items.map((item) => (
            item.name === container.name ? { ...item, added: true } : item
          )),
        }));
        await hydrate(`已从 Docker 容器新增 ${container.programName || container.name}`);
      } catch (error) {
        setDockerViewer((current) => ({ ...current, adding: "" }));
        throw error;
      }
    }, "从 Docker 容器新增失败");
  }

  async function handleImportOllama() {
    await runAction(async () => {
      const item = await importOllamaService();
      await hydrate(`已导入 ${item?.name || "Ollama"} 服务并更新模型列表`);
    }, "导入 Ollama 服务失败");
  }

  async function handleTogglePinned(id) {
    await runAction(async () => {
      await togglePinned(id);
      await hydrate("置顶状态已更新");
    }, "置顶操作失败");
  }

  async function handleSaveDefaults(event) {
    event.preventDefault();
    await runAction(async () => {
      const payload = toDefaultsPayload(settingsForm, selectedDefaults.enabled);
      await saveDefaults(payload);
      await hydrate(`已保存 ${selectedDefaults.label} 默认值`);
    }, "保存默认值失败");
  }

  async function handleSaveBasicSettings(event) {
    event.preventDefault();
    await runAction(async () => {
      const payload = toBasicSettingsPayload(basicSettingsForm);
      const saved = await saveBasicSettings(payload);
      setBasicSettings(saved);
      persistBasicSettings(saved);
      setBasicSettingsForm(toBasicSettingsForm(saved));
      await hydrate("已保存基础参数设置");
    }, "保存基础参数设置失败");
  }

  async function handleAutoCheckUpdatesChange(enabled) {
    await runAction(async () => {
      const nextValue = Boolean(enabled);
      const saved = await saveBasicSettings({ ...basicSettings, autoCheckUpdates: nextValue });
      const nextBasicSettings = saved ?? { ...basicSettings, autoCheckUpdates: nextValue };
      lastHydratedBasicSettingsRef.current = JSON.stringify(nextBasicSettings);
      setBasicSettings(nextBasicSettings);
      persistBasicSettings(nextBasicSettings);
      setBasicSettingsForm(toBasicSettingsForm(nextBasicSettings));
      setFeedback(nextValue ? "已开启自动检查更新" : "已关闭自动检查更新");
    }, "保存自动检查更新设置失败");
  }

  function handleThemeChange(patch) {
    setThemeForm((current) => {
      const currentTheme = normalizeThemeSettings(current);
      const nextPatch = { ...patch };
      if (
        Object.prototype.hasOwnProperty.call(nextPatch, "accentColor") &&
        !Object.prototype.hasOwnProperty.call(nextPatch, "badgeColor") &&
        currentTheme.badgeColor === currentTheme.accentColor
      ) {
        nextPatch.badgeColor = nextPatch.accentColor;
      }
      return normalizeThemeSettings({ ...current, ...nextPatch });
    });
  }

  async function saveThemeDraft(theme) {
    await runAction(async () => {
      const saved = await saveThemeSettings(normalizeThemeSettings(theme));
      const nextTheme = normalizeThemeSettings(saved);
      lastHydratedThemeRef.current = JSON.stringify(nextTheme);
      setThemeSettings(nextTheme);
      setThemeForm(nextTheme);
      persistThemeSettings(nextTheme);
      setSettingsUpdated(nowLabel());
      setFeedback("主题设置已保存");
    }, "保存主题配色失败");
  }

  async function handleThemeSubmit(event) {
    event.preventDefault();
    await saveThemeDraft(themeForm);
  }

  async function handleThemeReset() {
    await saveThemeDraft(DEFAULT_THEME_SETTINGS);
  }

  async function handleClearLogs() {
    await runAction(async () => {
      await clearLogs();
      await hydrate("日志已清空");
    }, "清空日志失败");
  }

  async function handleExportLogs() {
    await runAction(async () => {
      const path = await exportLogs();
      await hydrate(`日志已导出到 ${path}`);
    }, "导出日志失败");
  }

  function handleCreateTypeChange(type) {
    setCreateForm((current) => applyDefaultsToServiceForm(current, defaultsMap[type], { type, icon: defaultsMap[type]?.icon || type }));
  }

  async function handleEnterCompactMode() {
    await runAction(async () => {
      await minimizeToTray();
    }, "切换悬浮窗失败");
  }

  async function handleRestoreMainWindow() {
    await runAction(async () => {
      await restoreMainWindow();
    }, "恢复主窗口失败");
  }

  function handleTitleBarDoubleClick(event) {
    if (event.target?.closest?.(".no-drag")) return;
    void Window.ToggleMaximise();
  }

  useInterval(() => {
    if (activeLogItem) {
      void loadServiceLog(activeLogItem, { keepOpen: true });
    }
  }, LOG_REFRESH_INTERVAL_MS, showLogPanel && Boolean(activeLogItem) && logAutoRefresh);

  useEffect(() => {
    if (loading || windowMode === "compact" || hasBootstrappedStatusRefreshRef.current) return;
    hasBootstrappedStatusRefreshRef.current = true;
    void refreshAllStatuses({ silent: true });
  }, [loading, windowMode]);

  useEffect(() => {
    if (windowMode !== "compact" || loading || environmentScannedAt || environmentScanRequestedRef.current) return;
    environmentScanRequestedRef.current = true;
    void detectEnvironments()
      .then((next) => {
        setEnvironmentItems(Array.isArray(next?.items) ? next.items : []);
        setEnvironmentScannedAt(next?.lastScannedAt || "");
      })
      .catch(() => {});
  }, [environmentScannedAt, loading, windowMode]);

  useInterval(() => {
    void refreshAllStatuses({ silent: true });
  }, statusRefreshDelayMs, !loading && windowMode !== "compact");

  useInterval(() => {
    void hydrate();
  }, LOG_REFRESH_INTERVAL_MS, windowMode === "compact");

  useEffect(() => {
    if (windowMode !== "compact" || loading) return;
    if (lastCompactLayoutSignatureRef.current === compactLayoutSignature) return;
    lastCompactLayoutSignatureRef.current = compactLayoutSignature;
    void refreshCompactWindowLayout().catch(() => {
      lastCompactLayoutSignatureRef.current = "";
    });
  }, [windowMode, loading, compactLayoutSignature]);

  useEffect(() => {
    void loadResourceMetrics();
    function handleVisibilityChange() {
      if (document.visibilityState === "visible") {
        void loadResourceMetrics();
      }
    }
    document.addEventListener("visibilitychange", handleVisibilityChange);
    return () => document.removeEventListener("visibilitychange", handleVisibilityChange);
  }, []);

  useInterval(() => {
    void loadResourceMetrics();
  }, METRICS_REFRESH_INTERVAL_MS, true);

  useEffect(() => {
    applyThemeSettings(appliedTheme);
  }, [appliedTheme.accentColor, appliedTheme.backgroundColor, appliedTheme.iconColor, appliedTheme.style]);

  useEffect(() => {
    if (!feedback) return undefined;
    const timer = window.setTimeout(() => {
      setFeedback("");
    }, 2400);
    return () => window.clearTimeout(timer);
  }, [feedback]);

  useEffect(() => {
    if (windowMode === "compact") return undefined;
    return Events.On(NAVIGATE_VIEW_EVENT, (event) => {
      const view = typeof event.data === "string" ? event.data : "";
      if (view === "settings" || view === "environments") {
        setActiveView(view);
      }
    });
  }, [windowMode]);

  return (
    <div className={`page-shell ${windowMode === "compact" ? "compact-mode" : ""}`}>
      <ThemeIconFilter iconColor={appliedTheme.iconColor} />
      {feedback ? <MessageToast message={feedback} /> : null}
        {windowMode === "compact" ? (
          <CompactOverlay
            services={services}
            metrics={resourceMetrics}
            environments={environmentItems}
            servers={virtualMachines}
            accentColor={appliedTheme.accentColor}
            onRestore={handleRestoreMainWindow}
          />
        ) : null}

      {windowMode !== "compact" ? (
      <main className="workspace enhanced">
        <section className="panel dashboard-panel">
          <div className="panel-header app-titlebar drag-region" onDoubleClick={handleTitleBarDoubleClick}>
            <div className="brand">
              <div className="brand-mark">
                <ThemedAppIcon accentColor={appliedTheme.accentColor} className="brand-mark-icon" />
              </div>
              <div>
                <span>ServiceDeck</span>
              </div>
            </div>
            <div className="no-drag">
              <WindowControls onShrinkToCompact={handleEnterCompactMode} />
            </div>
          </div>

          <div className="dashboard-body">
            <aside className="sidebar">
              <div className="sidebar-main">
                <button type="button" className={`nav-item ${activeView === "all" ? "active" : ""}`} onClick={() => setActiveView("all")}>
                  <Icon type="program" className="nav-icon" mono />
                  <span>服务</span>
                  {services.length > 0 ? <span className="nav-count">{services.length}</span> : null}
                </button>
                <nav className="nav-list">
                  {NAV_ITEMS.map((item) => (
                    <button
                      key={item.key}
                      type="button"
                      className={`nav-item ${activeView === item.key ? "active" : ""}`}
                      onClick={() => setActiveView(item.key)}
                    >
                      <Icon type={item.icon} className="nav-icon" />
                      <span>{item.label}</span>
                      {item.key === "environments" && environmentItems.length > 0 ? (
                        <span className="nav-count">{environmentItems.length}</span>
                      ) : null}
                      {item.key === "virtualmachines" && serverCount > 0 ? (
                        <span className="nav-count">{serverCount}</span>
                      ) : null}
                    </button>
                  ))}
                </nav>
              </div>
            </aside>

            <div className={`content-area ${activeView === "settings" ? "settings-mode" : ""} ${activeView === "all" ? "services-mode" : ""} ${activeView === "environments" ? "environments-mode" : ""}`}>
              {activeView === "environments" ? <EnvironmentView /> : null}
              {activeView === "virtualmachines" ? <VirtualMachinesView onCountChange={setServerCount} /> : null}
              {activeView === "all" ? (
                <div className="services-view">
                  <div className="services-top">
                    <ServiceToolbar
                      counts={statusCounts}
                      statusFilter={statusFilter}
                      onStatusFilterChange={setStatusFilter}
                      search={search}
                      onSearchChange={setSearch}
                      viewMode={serviceView}
                      onViewModeChange={setServiceView}
                      onRefresh={() => {
                        void refreshAllStatuses({ silent: false, feedbackMessage: "服务状态已刷新" });
                      }}
                      refreshing={isRefreshing}
                      onAddService={openCreatePanel}
                      onScanWindows={platform === "windows" ? openServiceScanPanel : undefined}
                      onOpenDocker={() => openDockerPanel(null)}
                      onAddOllama={platform === "windows" ? handleImportOllama : undefined}
                    />

                    {services.length ? (
                      <ServiceOverview counts={statusCounts} metrics={resourceMetrics} />
                    ) : null}

                    <ServiceCheckNotice
                      failedChecks={statusCounts.failedChecks}
                      unchecked={statusCounts.unchecked}
                      onView={() => setStatusFilter("unknown")}
                    />
                  </div>

                  <div className="services-scroll">
                    {loading && services.length === 0 ? (
                      <div className="service-grid skeleton-grid" aria-hidden="true">
                        {[0, 1, 2].map((index) => <div key={index} className="service-card skeleton-card" />)}
                      </div>
                    ) : null}

                    {serviceView === "list" ? (
                      <ServiceListView
                        services={visibleServices}
                        metrics={resourceMetrics}
                        selectedServiceId={showDetailDrawer ? selectedId : ""}
                        pendingServiceId={pendingServiceId}
                        onOpenDetails={openDetails}
                        onToggleStatus={handleToggleStatus}
                        onRefreshStatus={handleRefreshStatus}
                      />
                    ) : (
                      <ServiceGrid
                        services={visibleServices}
                        metrics={resourceMetrics}
                        selectedServiceId={showDetailDrawer ? selectedId : ""}
                        pendingServiceId={pendingServiceId}
                        onOpenDetails={openDetails}
                        onToggleStatus={handleToggleStatus}
                        onTogglePinned={handleTogglePinned}
                        onRefreshStatus={handleRefreshStatus}
                      />
                    )}

                    {!loading && visibleServices.length === 0 ? (
                      services.length === 0 ? (
                        <div className="empty-state service-empty-state">
                          <strong>还没有接入任何服务</strong>
                          <p>可以新增服务手动接入，也可以扫描本地已安装的 Windows 服务或 Docker 容器。</p>
                          <div className="service-empty-actions">
                            <button type="button" className="primary-button" onClick={openCreatePanel}>
                              <Icon type="plus" className="button-icon" />
                              <span>新增服务</span>
                            </button>
                            {platform === "windows" ? (
                              <button type="button" className="ghost-button" onClick={openServiceScanPanel}>
                                <Icon type="windows" className="button-icon" />
                                <span>扫描 Windows 服务</span>
                              </button>
                            ) : null}
                            <button type="button" className="ghost-button" onClick={() => openDockerPanel(null)}>
                              <Icon type="docker" className="button-icon" />
                              <span>扫描 Docker 容器</span>
                            </button>
                          </div>
                        </div>
                      ) : (
                        <div className="empty-state">没有符合筛选条件的服务，试试调整筛选或搜索条件。</div>
                      )
                    ) : null}
                  </div>

                  <p className="service-auto-refresh">
                    自动刷新：{basicSettings.statusRefreshDelaySeconds > 0 ? `${basicSettings.statusRefreshDelaySeconds} 秒` : "已关闭"} · 最近更新 {lastUpdated || nowLabel()} · 状态检查时间见服务详情
                  </p>
                </div>
              ) : null}

              {activeView === "settings" ? (
                <SettingsView
                  activeSection={activeSettingsSection}
                  defaults={defaults}
                  basicSettingsForm={basicSettingsForm}
                  dataFile={settingsDataFile}
                  frontendServerUrl={frontendServerUrl}
                  selectedType={selectedSettingType}
                  form={settingsForm}
                  settingsUpdated={settingsUpdated}
                  themeForm={themeForm}
                  platform={platform}
                  about={{ total: services.length, running: statusCounts.running, pinned: pinnedCount }}
                  autoCheckUpdates={Boolean(basicSettings.autoCheckUpdates)}
                  onAutoCheckUpdatesChange={handleAutoCheckUpdatesChange}
                  onSelectSection={setActiveSettingsSection}
                  onPickInstallDir={handlePickInstallDir}
                  onBasicSettingsChange={(patch) => setBasicSettingsForm((current) => ({ ...current, ...patch }))}
                  onBasicSettingsSubmit={handleSaveBasicSettings}
                  onThemeChange={handleThemeChange}
                  onThemeSubmit={handleThemeSubmit}
                  onThemeReset={handleThemeReset}
                  onSelectType={setSelectedSettingType}
                  onChange={setSettingsForm}
                  onSubmit={handleSaveDefaults}
                />
              ) : null}

              {activeView === "logs" ? (
                <LogsView
                  logs={logs}
                  onClearLogs={handleClearLogs}
                  onExportLogs={handleExportLogs}
                  filterPreset={logFilterPreset}
                />
              ) : null}
            </div>
          </div>
        </section>
      </main>
      ) : null}

      {showDetailDrawer && selectedService ? (
        <ServiceDrawer
          service={selectedService}
          metrics={resourceMetrics[selectedService.id] || null}
          busy={pendingServiceId === selectedService.id}
          logs={logs}
          onClose={() => setShowDetailDrawer(false)}
          onToggleStatus={handleToggleStatus}
          onRefreshStatus={handleRefreshStatus}
          onEdit={openEditPanel}
          onReload={handleReload}
          onOpenDirectory={handleOpenDirectory}
          onShowLogs={openLogPanel}
          onShowDocker={openDockerPanel}
          onOpenExecutionLogs={openExecutionLogs}
        />
      ) : null}

      {showCreatePanel ? (
        <CreateServiceModal
          form={createForm}
          setForm={setCreateForm}
          defaultsMap={defaultsMap}
          platform={platform}
          onClose={() => setShowCreatePanel(false)}
          onSubmit={handleCreate}
          onTypeChange={handleCreateTypeChange}
          onPickInstallDir={handlePickInstallDir}
        />
      ) : null}

      {showEditPanel ? (
        <EditServiceModal
          form={editForm}
          setForm={setEditForm}
          selectedService={selectedService}
          platform={platform}
          onClose={() => setShowEditPanel(false)}
          onSubmit={handleUpdate}
          onDelete={requestDelete}
          onToggleStatus={handleToggleStatus}
          onPickInstallDir={handlePickInstallDir}
        />
      ) : null}

      {showDeleteConfirm && selectedService ? (
        <Modal title="删除服务" onClose={() => setShowDeleteConfirm(false)} showClose={false}>
          <div className="confirm-dialog-body">
            <p>确定要删除服务 <strong>{selectedService.name}</strong> 吗？删除后无法恢复。</p>
          </div>
          <div className="form-actions modal-form-actions">
            <button type="button" className="ghost-button" onClick={() => setShowDeleteConfirm(false)}>取消</button>
            <button type="button" className="danger-button" onClick={handleDelete}>确认删除</button>
          </div>
        </Modal>
      ) : null}

      {showLogPanel ? (
        <Modal title={activeLogItem ? `${activeLogItem.name} 日志` : "服务日志"} onClose={() => setShowLogPanel(false)} wide>
          <LogViewerPanel
            item={activeLogItem}
            viewer={logViewer}
            autoRefresh={logAutoRefresh}
            onToggleAutoRefresh={() => setLogAutoRefresh((current) => !current)}
            onRefresh={() => activeLogItem && loadServiceLog(activeLogItem, { keepOpen: true })}
          />
        </Modal>
      ) : null}

      {showDockerPanel ? (
        <Modal title={activeDockerItem ? `${activeDockerItem.name} 容器列表` : "Docker 容器"} onClose={() => setShowDockerPanel(false)} wide centered>
          <DockerContainersPanel viewer={dockerViewer} onAdd={handleCreateFromDockerContainer} onRetry={loadDockerContainers} />
        </Modal>
      ) : null}

      {showServiceScanPanel ? (
        <Modal
          title="扫描 Windows 服务"
          onClose={() => setShowServiceScanPanel(false)}
          wide
          centered
          headerActions={(
            <button type="button" className="ghost-button small-button" onClick={() => loadWindowsServiceCandidates({ keepOpen: true })} disabled={serviceScanViewer.loading}>
              <Icon type="refresh" className="button-icon" />
              <span>重新扫描</span>
            </button>
          )}
        >
          <WindowsServicesPanel
            viewer={serviceScanViewer}
            onAdd={handleCreateFromWindowsService}
          />
        </Modal>
      ) : null}
    </div>
  );
}

export default App;
