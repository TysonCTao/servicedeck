import * as Backend from "../../bindings/servicedeck/internal/app/app.js";

export async function loadState() {
  return Backend.ListManagedServices();
}

export async function loadSettings() {
  return Backend.GetSettings();
}

export async function getServiceResourceMetrics() {
  return Backend.GetServiceResourceMetrics();
}

export async function saveDefaults(input) {
  return Backend.SaveDefaults(input);
}

export async function saveBasicSettings(input) {
  return Backend.SaveBasicSettings(input);
}

export async function saveThemeSettings(input) {
  return Backend.SaveThemeSettings(input);
}

export async function clearLogs() {
  return Backend.ClearLogs();
}

export async function exportLogs() {
  return Backend.ExportLogs();
}

export async function createService(input) {
  return Backend.CreateManagedService(input);
}

export async function importOllamaService() {
  return Backend.ImportOllamaManagedService();
}

export async function createServiceFromDockerContainer(ref) {
  return Backend.CreateManagedServiceFromDockerContainer(ref);
}

export async function listWindowsServiceCandidates() {
  return Backend.ListWindowsServiceCandidates();
}

export async function createServiceFromWindowsService(name) {
  return Backend.CreateManagedServiceFromWindowsService(name);
}

export async function updateService(input) {
  return Backend.UpdateManagedService(input);
}

export async function deleteService(id) {
  return Backend.DeleteManagedService(id);
}

export async function startService(id) {
  return Backend.StartManagedService(id);
}

export async function stopService(id) {
  return Backend.StopManagedService(id);
}

export async function refreshServiceStatus(id) {
  return Backend.RefreshManagedServiceStatus(id);
}

export async function refreshAllServiceStatuses() {
  return Backend.RefreshAllManagedServicesStatuses();
}

export async function refreshServiceStatusSilent(id) {
  return Backend.RefreshManagedServiceStatusSilent(id);
}

export async function reloadService(id) {
  return Backend.ReloadManagedService(id);
}

export async function togglePinned(id) {
  return Backend.TogglePinned(id);
}

export async function openServiceDirectory(id) {
  return Backend.OpenManagedServiceDirectory(id);
}

export async function getServiceLog(id) {
  return Backend.GetManagedServiceLog(id);
}

export async function minimizeToTray() {
  return Backend.MinimizeToTray();
}

export async function minimizeCompactToTray() {
  return Backend.MinimizeCompactToTray();
}

export async function quitServiceDeck() {
  return Backend.QuitServiceDeck();
}

export async function refreshCompactWindowLayout() {
  return Backend.RefreshCompactWindowLayout();
}

export async function setCompactViewCounts(serviceCount, environmentGroupCount) {
  return Backend.SetCompactViewCounts(serviceCount, environmentGroupCount);
}

export async function getAppVersion() {
  return Backend.GetAppVersion();
}

export async function getUpdateStatus() {
  return Backend.GetUpdateStatus();
}

export async function getUpdateProgress() {
  return Backend.GetUpdateProgress();
}

export async function checkForUpdates() {
  return Backend.CheckForUpdates();
}

export async function downloadAndInstallUpdate() {
  return Backend.DownloadAndInstallUpdate();
}

export async function restoreMainWindow() {
  return Backend.RestoreMainWindow();
}

export async function getMainWindowPlacement() {
  return Backend.GetMainWindowPlacement();
}

export async function getCompactWindowBounds() {
  return Backend.GetCompactWindowBounds();
}

export async function chooseInstallDirectory(current = "") {
  return Backend.ChooseInstallDirectory(current);
}

export async function persistCompactWindowBounds() {
  return Backend.PersistCompactWindowBounds();
}

export async function listDockerContainers() {
  return Backend.ListDockerContainers();
}

export async function getEnvironmentState() {
  return Backend.GetEnvironmentState();
}

export async function detectEnvironments() {
  return Backend.DetectEnvironments();
}

export async function createEnvironment(input) {
  return Backend.CreateEnvironment(input);
}

export async function updateEnvironment(input) {
  return Backend.UpdateEnvironment(input);
}

export async function deleteEnvironment(id) {
  return Backend.DeleteEnvironment(id);
}

export async function openEnvironmentDirectory(id) {
  return Backend.OpenEnvironmentDirectory(id);
}

export async function chooseEnvironmentExecutable(current = "") {
  return Backend.ChooseEnvironmentExecutable(current);
}

export async function listVirtualMachines() {
  return Backend.ListVirtualMachines();
}

export async function getVirtualMachine(id) {
  return Backend.GetVirtualMachine(id);
}

export async function saveVirtualMachine(input) {
  return Backend.SaveVirtualMachine(input);
}

export async function deleteVirtualMachine(id) {
  return Backend.DeleteVirtualMachine(id);
}

export async function toggleVirtualMachinePinned(id) {
  return Backend.ToggleVirtualMachinePinned(id);
}

export async function scanVirtualMachines() {
  return Backend.ScanVirtualMachines();
}

export async function refreshVirtualMachine(id) {
  return Backend.RefreshVirtualMachine(id);
}

export async function startVirtualMachine(id) {
  return Backend.StartVirtualMachine(id);
}

export async function stopVirtualMachine(id) {
  return Backend.StopVirtualMachine(id);
}

export async function restartVirtualMachine(id) {
  return Backend.RestartVirtualMachine(id);
}

export async function openVirtualMachineConsole(id) {
  return Backend.OpenVirtualMachineConsole(id);
}

export async function testVirtualMachineConnection(id) {
  return Backend.TestVirtualMachineConnection(id);
}

export async function getVirtualMachineOverview(id) {
  return Backend.GetVirtualMachineOverview(id);
}

export async function getVirtualMachineLiveOverview(id) {
  return Backend.GetVirtualMachineLiveOverview(id);
}

export async function scanVirtualMachineServices(vmId) {
  return Backend.ScanVirtualMachineServices(vmId);
}

export async function saveVirtualMachineService(vmId, input) {
  return Backend.SaveVirtualMachineService(vmId, input);
}

export async function deleteVirtualMachineService(vmId, serviceId) {
  return Backend.DeleteVirtualMachineService(vmId, serviceId);
}

export async function saveVirtualMachineServiceFromCandidate(vmId, candidate) {
  return Backend.SaveVirtualMachineServiceFromCandidate(vmId, candidate);
}

export async function virtualMachineServiceAction(vmId, serviceId, action) {
  return Backend.VirtualMachineServiceAction(vmId, serviceId, action);
}

export async function scanVirtualMachineEnvironments(vmId) {
  return Backend.ScanVirtualMachineEnvironments(vmId);
}

export async function saveVirtualMachineEnvironment(vmId, input) {
  return Backend.SaveVirtualMachineEnvironment(vmId, input);
}

export async function deleteVirtualMachineEnvironment(vmId, environmentId) {
  return Backend.DeleteVirtualMachineEnvironment(vmId, environmentId);
}
