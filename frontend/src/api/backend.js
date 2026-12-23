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

export async function refreshCompactWindowLayout() {
  return Backend.RefreshCompactWindowLayout();
}

export async function getAppVersion() {
  return Backend.GetAppVersion();
}

export async function getUpdateStatus() {
  return Backend.GetUpdateStatus();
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
