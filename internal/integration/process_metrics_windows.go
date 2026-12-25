//go:build windows

package integration

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode/utf16"

	"servicedeck/internal/command"
)

// windowsCPUTickSeconds converts KernelModeTime/UserModeTime, which Windows
// reports in 100ns units, into seconds.
const windowsCPUTickSeconds = 1e-7

const processSnapshotScript = `
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
$WarningPreference = 'SilentlyContinue'
$processes = @(Get-CimInstance Win32_Process -Property ProcessId,ParentProcessId,Name,ExecutablePath,CreationDate,WorkingSetSize,KernelModeTime,UserModeTime | ForEach-Object {
  [pscustomobject]@{
    pid = [int]$_.ProcessId
    parentPid = [int]$_.ParentProcessId
    name = $_.Name
    path = $_.ExecutablePath
    createdAt = $(if ($_.CreationDate) { $_.CreationDate.ToUniversalTime().ToString('o') } else { $null })
    workingSet = [uint64]$_.WorkingSetSize
    cpuTicks = ([uint64]$_.KernelModeTime) + ([uint64]$_.UserModeTime)
  }
})
$stopwatch = [System.Diagnostics.Stopwatch]::StartNew()
Start-Sleep -Milliseconds 800
$samples = @(Get-CimInstance Win32_Process -Property ProcessId,WorkingSetSize,KernelModeTime,UserModeTime | ForEach-Object {
  [pscustomobject]@{
    pid = [int]$_.ProcessId
    workingSet = [uint64]$_.WorkingSetSize
    cpuTicks = ([uint64]$_.KernelModeTime) + ([uint64]$_.UserModeTime)
  }
})
$stopwatch.Stop()
$services = @(Get-CimInstance Win32_Service -Property Name,State,ProcessId | Where-Object { $_.State -eq 'Running' -and $_.ProcessId -gt 0 } | ForEach-Object {
  [pscustomobject]@{
    name = $_.Name
    processId = [int]$_.ProcessId
    state = $_.State
  }
})
$os = Get-CimInstance Win32_OperatingSystem -Property TotalVisibleMemorySize
$totalMemoryBytes = [uint64]$os.TotalVisibleMemorySize * 1024
[pscustomobject]@{
  processes = $processes
  samples = $samples
  services = $services
  elapsedSeconds = [double]$stopwatch.Elapsed.TotalSeconds
  totalMemoryBytes = $totalMemoryBytes
  logicalProcessors = [int][Environment]::ProcessorCount
} | ConvertTo-Json -Depth 4 -Compress
`

type processSnapshotPayload struct {
	Processes []struct {
		PID             int    `json:"pid"`
		ParentPID       int    `json:"parentPid"`
		Name            string `json:"name"`
		Path            string `json:"path"`
		CreatedAt       string `json:"createdAt"`
		WorkingSetBytes uint64 `json:"workingSet"`
		CPUTicks        uint64 `json:"cpuTicks"`
	} `json:"processes"`
	Samples []struct {
		PID             int    `json:"pid"`
		WorkingSetBytes uint64 `json:"workingSet"`
		CPUTicks        uint64 `json:"cpuTicks"`
	} `json:"samples"`
	Services []struct {
		Name      string `json:"name"`
		ProcessID int    `json:"processId"`
	} `json:"services"`
	ElapsedSeconds    float64 `json:"elapsedSeconds"`
	TotalMemoryBytes  uint64  `json:"totalMemoryBytes"`
	LogicalProcessors int     `json:"logicalProcessors"`
}

// CollectProcessSnapshot enumerates processes twice over a short interval so
// callers can compute CPU usage for Windows services and generic processes.
func CollectProcessSnapshot(r *command.Runner) (ProcessSnapshot, error) {
	// EncodedCommand avoids cmd.exe splitting the multi-line PowerShell script.
	encoded := encodePowerShellCommand(processSnapshotScript)
	output, err := r.RunRaw(`powershell -NoProfile -EncodedCommand `+encoded, "", 20*time.Second)
	if err != nil {
		return ProcessSnapshot{}, err
	}

	trimmed := strings.TrimSpace(output)
	if trimmed == "" {
		return ProcessSnapshot{}, fmt.Errorf("process snapshot returned no data")
	}
	start := strings.Index(trimmed, "{")
	end := strings.LastIndex(trimmed, "}")
	if start >= 0 && end > start {
		trimmed = trimmed[start : end+1]
	}

	var payload processSnapshotPayload
	if err := json.Unmarshal([]byte(trimmed), &payload); err != nil {
		return ProcessSnapshot{}, fmt.Errorf("decode process snapshot: %w", err)
	}

	snapshot := ProcessSnapshot{
		Processes:         make([]ProcessSample, 0, len(payload.Processes)),
		Samples:           make([]ProcessCPUSample, 0, len(payload.Samples)),
		Services:          make([]WindowsServiceProcess, 0, len(payload.Services)),
		ElapsedSeconds:    payload.ElapsedSeconds,
		TotalMemoryBytes:  payload.TotalMemoryBytes,
		LogicalProcessors: payload.LogicalProcessors,
		CPUTickSeconds:    windowsCPUTickSeconds,
	}

	for _, record := range payload.Processes {
		createdAt := time.Time{}
		if record.CreatedAt != "" {
			parsed, parseErr := time.Parse(time.RFC3339Nano, record.CreatedAt)
			if parseErr == nil {
				createdAt = parsed
			}
		}
		snapshot.Processes = append(snapshot.Processes, ProcessSample{
			PID:             record.PID,
			ParentPID:       record.ParentPID,
			Name:            record.Name,
			Path:            record.Path,
			CreatedAt:       createdAt,
			WorkingSetBytes: record.WorkingSetBytes,
			CPUTicks:        record.CPUTicks,
		})
	}
	for _, record := range payload.Samples {
		snapshot.Samples = append(snapshot.Samples, ProcessCPUSample{
			PID:             record.PID,
			WorkingSetBytes: record.WorkingSetBytes,
			CPUTicks:        record.CPUTicks,
		})
	}
	for _, record := range payload.Services {
		snapshot.Services = append(snapshot.Services, WindowsServiceProcess{
			Name:      record.Name,
			ProcessID: record.ProcessID,
		})
	}
	return snapshot, nil
}

func encodePowerShellCommand(script string) string {
	units := utf16.Encode([]rune(script))
	data := make([]byte, len(units)*2)
	for index, unit := range units {
		data[index*2] = byte(unit)
		data[index*2+1] = byte(unit >> 8)
	}
	return base64.StdEncoding.EncodeToString(data)
}
