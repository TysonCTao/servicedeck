package app

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"servicedeck/internal/domain"
)

const linuxOverviewScript = `echo "hostname=$(hostname 2>/dev/null)"
echo "os=$(. /etc/os-release 2>/dev/null; printf '%s' "$PRETTY_NAME")"
echo "kernel=$(uname -r 2>/dev/null)"
echo "arch=$(uname -m 2>/dev/null)"
echo "uptime=$(cut -d. -f1 /proc/uptime 2>/dev/null)"
echo "cpus=$(nproc 2>/dev/null || getconf _NPROCESSORS_ONLN 2>/dev/null)"
echo "load=$(cut -d' ' -f1-3 /proc/loadavg 2>/dev/null)"
echo "memtotal=$(awk '/MemTotal/ {print $2}' /proc/meminfo 2>/dev/null)"
echo "memavail=$(awk '/MemAvailable/ {print $2}' /proc/meminfo 2>/dev/null)"
echo "disk_total=$(df -Pk / 2>/dev/null | awk 'NR==2 {print $2}')"
echo "disk_used=$(df -Pk / 2>/dev/null | awk 'NR==2 {print $3}')"
echo "ips=$(hostname -I 2>/dev/null | tr ' ' ',')"
echo "systemd=$(command -v systemctl >/dev/null 2>&1 && echo true || echo false)"
echo "docker=$(command -v docker >/dev/null 2>&1 && echo true || echo false)"`

const windowsOverviewScript = `$ErrorActionPreference='SilentlyContinue'
$os = Get-CimInstance Win32_OperatingSystem
$cs = Get-CimInstance Win32_ComputerSystem
$cpu = Get-CimInstance Win32_Processor | Select-Object -First 1
$disk = Get-CimInstance Win32_LogicalDisk -Filter "DeviceID='C:'"
$uptimeSeconds = 0
if ($os.LastBootUpTime) { $uptimeSeconds = [int64]((Get-Date) - $os.LastBootUpTime).TotalSeconds }
$ips = @(Get-CimInstance Win32_NetworkAdapterConfiguration | Where-Object { $_.IPEnabled } | ForEach-Object { $_.IPAddress } | Where-Object { $_ -match '^\d{1,3}(\.\d{1,3}){3}$' })
$diskTotalGB = 0.0
$diskUsedGB = 0.0
if ($disk) {
  $diskTotalGB = [math]::Round($disk.Size/1GB,2)
  $diskUsedGB = [math]::Round(($disk.Size-$disk.FreeSpace)/1GB,2)
}
$dockerAvailable = [bool](Get-Command docker -ErrorAction SilentlyContinue)
$data = [pscustomobject]@{
  hostname = $env:COMPUTERNAME
  os = $os.Caption
  version = $os.Version
  arch = $os.OSArchitecture
  uptimeSeconds = $uptimeSeconds
  cpuCores = [int]$cs.NumberOfLogicalProcessors
  cpuUsagePercent = [double]$cpu.LoadPercentage
  memoryTotalMB = [int64]($os.TotalVisibleMemorySize/1024)
  memoryFreeMB = [int64]($os.FreePhysicalMemory/1024)
  diskTotalGB = $diskTotalGB
  diskUsedGB = $diskUsedGB
  ips = @($ips)
  dockerAvailable = $dockerAvailable
  systemdAvailable = $false
}
$data | ConvertTo-Json -Compress -Depth 3`

const linuxLiveOverviewScript = `echo "uptime=$(cut -d. -f1 /proc/uptime 2>/dev/null)"
echo "load=$(cut -d' ' -f1-3 /proc/loadavg 2>/dev/null)"
echo "memtotal=$(awk '/MemTotal/ {print $2}' /proc/meminfo 2>/dev/null)"
echo "memavail=$(awk '/MemAvailable/ {print $2}' /proc/meminfo 2>/dev/null)"
echo "disk_used=$(df -Pk / 2>/dev/null | awk 'NR==2 {print $3}')"
echo "ips=$(hostname -I 2>/dev/null | tr ' ' ',')"`

const windowsLiveOverviewScript = `$ErrorActionPreference='SilentlyContinue'
$os = Get-CimInstance Win32_OperatingSystem
$cpu = Get-CimInstance Win32_Processor | Select-Object -First 1
$disk = Get-CimInstance Win32_LogicalDisk -Filter "DeviceID='C:'"
$uptimeSeconds = 0
if ($os.LastBootUpTime) { $uptimeSeconds = [int64]((Get-Date) - $os.LastBootUpTime).TotalSeconds }
$ips = @(Get-CimInstance Win32_NetworkAdapterConfiguration | Where-Object { $_.IPEnabled } | ForEach-Object { $_.IPAddress } | Where-Object { $_ -match '^\d{1,3}(\.\d{1,3}){3}$' })
$diskUsedGB = 0.0
if ($disk) { $diskUsedGB = [math]::Round(($disk.Size-$disk.FreeSpace)/1GB,2) }
$data = [pscustomobject]@{
  uptimeSeconds = $uptimeSeconds
  cpuUsagePercent = [double]$cpu.LoadPercentage
  memoryTotalMB = [int64]($os.TotalVisibleMemorySize/1024)
  memoryFreeMB = [int64]($os.FreePhysicalMemory/1024)
  diskUsedGB = $diskUsedGB
  ips = @($ips)
}
$data | ConvertTo-Json -Compress -Depth 3`

type vmWindowsOverviewJSON struct {
	Hostname        string  `json:"hostname"`
	OS              string  `json:"os"`
	Version         string  `json:"version"`
	Arch            string  `json:"arch"`
	UptimeSeconds   int64   `json:"uptimeSeconds"`
	CPUCores        int     `json:"cpuCores"`
	CPUUsagePercent float64 `json:"cpuUsagePercent"`
	MemoryTotalMB   int64   `json:"memoryTotalMB"`
	MemoryFreeMB    int64   `json:"memoryFreeMB"`
	DiskTotalGB     float64 `json:"diskTotalGB"`
	DiskUsedGB      float64 `json:"diskUsedGB"`
	IPs             any     `json:"ips"`
	DockerAvailable bool    `json:"dockerAvailable"`
}

func overviewStrings(value any) []string {
	switch typed := value.(type) {
	case []any:
		result := make([]string, 0, len(typed))
		for _, item := range typed {
			if text, ok := item.(string); ok && strings.TrimSpace(text) != "" {
				result = append(result, strings.TrimSpace(text))
			}
		}
		return result
	case string:
		return domain.UniqueNonEmpty(strings.Split(typed, ","))
	default:
		return nil
	}
}

func parseVMInt64(value string) int64 {
	parsed, _ := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
	return parsed
}

func parseVMFloat(value string) float64 {
	parsed, _ := strconv.ParseFloat(strings.TrimSpace(value), 64)
	return parsed
}

func parseLinuxOverview(output string, overview *domain.VirtualMachineOverview) {
	values := make(map[string]string)
	for _, line := range strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n") {
		index := strings.Index(line, "=")
		if index <= 0 {
			continue
		}
		values[strings.TrimSpace(line[:index])] = strings.TrimSpace(line[index+1:])
	}
	overview.Hostname = values["hostname"]
	overview.OS = values["os"]
	overview.Kernel = values["kernel"]
	overview.Arch = values["arch"]
	overview.UptimeSeconds = parseVMInt64(values["uptime"])
	overview.CPUCores = int(parseVMInt64(values["cpus"]))
	overview.LoadAverage = values["load"]
	memoryTotalKB := parseVMInt64(values["memtotal"])
	memoryAvailableKB := parseVMInt64(values["memavail"])
	overview.MemoryTotalMB = memoryTotalKB / 1024
	if memoryTotalKB > memoryAvailableKB && overview.MemoryTotalMB > 0 {
		overview.MemoryUsedMB = (memoryTotalKB - memoryAvailableKB) / 1024
	}
	overview.DiskTotalGB = float64(parseVMInt64(values["disk_total"])) / (1024 * 1024)
	overview.DiskUsedGB = float64(parseVMInt64(values["disk_used"])) / (1024 * 1024)
	overview.IPs = domain.UniqueNonEmpty(strings.Split(values["ips"], ","))
	overview.SystemdAvailable = strings.EqualFold(values["systemd"], "true")
	overview.DockerAvailable = strings.EqualFold(values["docker"], "true")
}

func virtualMachineOverviewGuestOS(machine domain.VirtualMachine) string {
	guestOS := domain.NormalizeVMGuestOS(machine.GuestOS)
	if guestOS == domain.VMGuestUnknown {
		if domain.NormalizeVMProtocol(machine.Protocol) == domain.VMProtocolWinRM {
			return domain.VMGuestWindows
		}
		return domain.VMGuestLinux
	}
	return guestOS
}

// GetVirtualMachineOverview collects basic guest information with one remote
// command. Remote log-file viewing is intentionally not part of this feature.
func (a *App) GetVirtualMachineOverview(id string) (domain.VirtualMachineOverview, error) {
	a.mu.RLock()
	machine, err := a.requireVirtualMachineLocked(strings.TrimSpace(id))
	a.mu.RUnlock()
	overview := domain.VirtualMachineOverview{CollectedAt: a.nowTimestamp()}
	if err != nil {
		overview.Error = err.Error()
		return overview, err
	}

	guestOS := virtualMachineOverviewGuestOS(machine)

	if guestOS == domain.VMGuestWindows {
		output, runErr := a.runVMCommandWithLog(machine, domain.LogActionServerOverview, "", "PowerShell · 采集系统信息（完整）", vmPowerShellCommand(machine, windowsOverviewScript), "", 25*time.Second)
		if runErr != nil {
			overview.Error = runErr.Error()
			return overview, runErr
		}
		trimmed := strings.TrimSpace(output)
		var record vmWindowsOverviewJSON
		if err := json.Unmarshal([]byte(trimmed), &record); err != nil {
			overview.Error = fmt.Sprintf("解析 Windows 概览失败: %v", err)
			return overview, fmt.Errorf("%s", overview.Error)
		}
		overview.Hostname = strings.TrimSpace(record.Hostname)
		overview.OS = strings.TrimSpace(record.OS)
		overview.Kernel = strings.TrimSpace(record.Version)
		overview.Arch = strings.TrimSpace(record.Arch)
		overview.UptimeSeconds = record.UptimeSeconds
		overview.CPUCores = record.CPUCores
		overview.CPUUsagePercent = record.CPUUsagePercent
		overview.MemoryTotalMB = record.MemoryTotalMB
		if record.MemoryTotalMB > record.MemoryFreeMB {
			overview.MemoryUsedMB = record.MemoryTotalMB - record.MemoryFreeMB
		}
		overview.DiskTotalGB = record.DiskTotalGB
		overview.DiskUsedGB = record.DiskUsedGB
		overview.IPs = overviewStrings(record.IPs)
		overview.DockerAvailable = record.DockerAvailable
		overview.SystemdAvailable = false
		return overview, nil
	}

	output, runErr := a.runVMCommandWithLog(machine, domain.LogActionServerOverview, "", "Shell · 采集系统信息（完整）", linuxOverviewScript, "", 25*time.Second)
	if runErr != nil {
		overview.Error = runErr.Error()
		return overview, runErr
	}
	parseLinuxOverview(output, &overview)
	return overview, nil
}

// GetVirtualMachineLiveOverview refreshes only volatile values. Static system
// details (hostname, OS, kernel, architecture, CPU cores and total capacity)
// can then be shown immediately from the client's previous snapshot while this
// smaller command is running.
func (a *App) GetVirtualMachineLiveOverview(id string) (domain.VirtualMachineOverview, error) {
	a.mu.RLock()
	machine, err := a.requireVirtualMachineLocked(strings.TrimSpace(id))
	a.mu.RUnlock()
	overview := domain.VirtualMachineOverview{CollectedAt: a.nowTimestamp()}
	if err != nil {
		overview.Error = err.Error()
		return overview, err
	}

	guestOS := virtualMachineOverviewGuestOS(machine)
	if guestOS == domain.VMGuestWindows {
		output, runErr := a.runVMCommandWithLog(machine, domain.LogActionServerLiveStats, "", "PowerShell · 采集实时信息", vmPowerShellCommand(machine, windowsLiveOverviewScript), "", 25*time.Second)
		if runErr != nil {
			overview.Error = runErr.Error()
			return overview, runErr
		}
		var record vmWindowsOverviewJSON
		if err := json.Unmarshal([]byte(strings.TrimSpace(output)), &record); err != nil {
			overview.Error = fmt.Sprintf("解析 Windows 实时状态失败: %v", err)
			return overview, fmt.Errorf("%s", overview.Error)
		}
		overview.UptimeSeconds = record.UptimeSeconds
		overview.CPUUsagePercent = record.CPUUsagePercent
		overview.MemoryTotalMB = record.MemoryTotalMB
		if record.MemoryTotalMB > record.MemoryFreeMB {
			overview.MemoryUsedMB = record.MemoryTotalMB - record.MemoryFreeMB
		}
		overview.DiskUsedGB = record.DiskUsedGB
		overview.IPs = overviewStrings(record.IPs)
		return overview, nil
	}

	output, runErr := a.runVMCommandWithLog(machine, domain.LogActionServerLiveStats, "", "Shell · 采集实时信息", linuxLiveOverviewScript, "", 25*time.Second)
	if runErr != nil {
		overview.Error = runErr.Error()
		return overview, runErr
	}
	parseLinuxOverview(output, &overview)
	return overview, nil
}
