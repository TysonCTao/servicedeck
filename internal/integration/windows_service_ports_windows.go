//go:build windows

package integration

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"servicedeck/internal/command"
)

const windowsServicePortsScript = `
$ErrorActionPreference = 'Stop'
$services = @(Get-CimInstance Win32_Service -Property Name,ProcessId)
$processes = @(Get-CimInstance Win32_Process -Property ProcessId,ParentProcessId)
$listeners = @(Get-NetTCPConnection -State Listen | Select-Object OwningProcess,LocalPort)
$children = @{}
foreach ($proc in $processes) {
    $parent = [int]$proc.ParentProcessId
    if (-not $children.ContainsKey($parent)) { $children[$parent] = @() }
    $children[$parent] += [int]$proc.ProcessId
}
$portsByPid = @{}
foreach ($listener in $listeners) {
    $owner = [int]$listener.OwningProcess
    if (-not $portsByPid.ContainsKey($owner)) { $portsByPid[$owner] = @() }
    $portsByPid[$owner] += [int]$listener.LocalPort
}
$result = foreach ($svc in $services) {
    $root = [int]$svc.ProcessId
    $ports = ''
    if ($root -gt 0) {
        $queue = New-Object System.Collections.Queue
        $visited = @{}
        $queue.Enqueue($root)
        $visited[$root] = $true
        $found = @{}
        while ($queue.Count -gt 0) {
            $current = [int]$queue.Dequeue()
            if ($portsByPid.ContainsKey($current)) {
                foreach ($port in $portsByPid[$current]) { $found[$port] = $true }
            }
            if ($children.ContainsKey($current)) {
                foreach ($child in $children[$current]) {
                    if (-not $visited.ContainsKey($child)) {
                        $visited[$child] = $true
                        $queue.Enqueue($child)
                    }
                }
            }
        }
        $ports = (@($found.Keys) | ForEach-Object { [int]$_ } | Sort-Object -Unique) -join ','
    }
    [pscustomobject]@{ name = $svc.Name; ports = $ports }
}
ConvertTo-Json -InputObject @($result) -Depth 4 -Compress
`

type windowsServicePortRecord struct {
	Name  string `json:"name"`
	Ports string `json:"ports"`
}

// ListWindowsServiceListeningPorts maps each Windows service name to the TCP
// ports listened to by its process tree. It includes stopped services with an
// empty port list so callers can distinguish "not listening" from query gaps.
func ListWindowsServiceListeningPorts(r *command.Runner) (map[string][]string, error) {
	encoded := encodePowerShellCommand(windowsServicePortsScript)
	output, err := r.RunRaw(`powershell -NoProfile -EncodedCommand `+encoded, "", 25*time.Second)
	if err != nil {
		return nil, err
	}
	records, err := decodeWindowsServicePortRecords(output)
	if err != nil {
		return nil, err
	}

	result := make(map[string][]string, len(records))
	for _, record := range records {
		name := strings.ToLower(strings.TrimSpace(record.Name))
		if name == "" {
			continue
		}
		result[name] = parseWindowsServicePortList(record.Ports)
	}
	return result, nil
}

func decodeWindowsServicePortRecords(output string) ([]windowsServicePortRecord, error) {
	trimmed := strings.TrimSpace(output)
	if trimmed == "" {
		return nil, nil
	}
	if start := strings.Index(trimmed, "["); start >= 0 {
		trimmed = trimmed[start:]
		if end := strings.LastIndex(trimmed, "]"); end >= 0 {
			trimmed = trimmed[:end+1]
		}
		var records []windowsServicePortRecord
		if err := json.Unmarshal([]byte(trimmed), &records); err != nil {
			return nil, fmt.Errorf("decode Windows service ports: %w", err)
		}
		return records, nil
	}
	if start := strings.Index(trimmed, "{"); start >= 0 {
		trimmed = trimmed[start:]
		if end := strings.LastIndex(trimmed, "}"); end >= 0 {
			trimmed = trimmed[:end+1]
		}
		var record windowsServicePortRecord
		if err := json.Unmarshal([]byte(trimmed), &record); err != nil {
			return nil, fmt.Errorf("decode Windows service ports: %w", err)
		}
		return []windowsServicePortRecord{record}, nil
	}
	return nil, fmt.Errorf("decode Windows service ports: no JSON payload")
}

func parseWindowsServicePortList(value string) []string {
	parts := strings.Split(value, ",")
	ports := make([]int, 0, len(parts))
	seen := make(map[int]struct{}, len(parts))
	for _, part := range parts {
		number, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil || number < 1 || number > 65535 {
			continue
		}
		if _, exists := seen[number]; exists {
			continue
		}
		seen[number] = struct{}{}
		ports = append(ports, number)
	}
	sort.Ints(ports)
	result := make([]string, len(ports))
	for index, port := range ports {
		result[index] = strconv.Itoa(port)
	}
	return result
}
