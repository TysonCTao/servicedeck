package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"regexp"
	"strings"
	"time"

	"servicedeck/internal/domain"
	"servicedeck/internal/i18n"
)

var vmEnvironmentVersionPattern = regexp.MustCompile(`[0-9]+(?:\.[0-9A-Za-z]+)+`)

func extractVMEnvironmentVersion(text string) string {
	match := vmEnvironmentVersionPattern.FindString(text)
	return strings.TrimSpace(match)
}

func remoteParentDir(path string) string {
	value := strings.TrimRight(strings.TrimSpace(path), `/\`)
	index := strings.LastIndexAny(value, `/\`)
	if index <= 0 {
		return ""
	}
	return value[:index]
}

func vmEnvironmentID(kind, executable, version string) string {
	hasher := fnv.New32a()
	_, _ = hasher.Write([]byte(kind + "|" + executable + "|" + version))
	return fmt.Sprintf("env-%s-%08x", kind, hasher.Sum32())
}

func prettyLinuxEnvironmentName(kind string) string {
	return domain.EnvironmentTypeLabel(kind)
}

func parseRemoteEnvironmentLines(output string) []domain.EnvironmentEntry {
	entries := make([]domain.EnvironmentEntry, 0, 16)
	for _, line := range strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 3)
		if len(parts) < 2 {
			continue
		}
		kind := domain.NormalizeEnvironmentType(parts[0])
		executable := strings.TrimSpace(parts[1])
		if kind == "" || executable == "" {
			continue
		}
		versionText := ""
		if len(parts) > 2 {
			versionText = parts[2]
		}
		version := extractVMEnvironmentVersion(versionText)
		entries = append(entries, domain.EnvironmentEntry{
			ID:               vmEnvironmentID(kind, executable, version),
			Name:             prettyLinuxEnvironmentName(kind),
			Type:             kind,
			Version:          version,
			Executable:       executable,
			InstallPath:      remoteParentDir(executable),
			Source:           domain.EnvironmentSourceDetected,
			SourceDetail:     "远程检测",
			SourceDetailKind: domain.SourceDetailRemoteScan,
			Active:           true,
			Available:        true,
		})
	}
	return entries
}

const linuxEnvironmentDetectScript = `export LC_ALL=C
emit() {
  type="$1"; shift
  path=$(command -v "$1" 2>/dev/null) || return 0
  shift
  version=$("$@" 2>&1 | head -n 1 | tr -d '\r')
  printf '%s\t%s\t%s\n' "$type" "$path" "$version"
}
emit git git git --version
emit node node node --version
emit python python3 python3 --version
emit java java java -version
emit go go go version
emit rust rustc rustc --version
emit dotnet dotnet dotnet --version
emit ruby ruby ruby --version
emit php php php --version
emit deno deno deno --version
emit bun bun bun --version
emit kotlin kotlinc kotlinc -version
emit scala scala scala -version
emit cpp g++ g++ --version
emit r Rscript Rscript --version
emit dart dart dart --version
emit lua lua lua -v
emit perl perl perl -v
emit elixir elixir elixir --version
emit maven mvn mvn -version
emit gradle gradle gradle -version`

type vmRemoteEnvironmentRecord struct {
	Type       string `json:"type"`
	Executable string `json:"executable"`
	Version    string `json:"version"`
}

const windowsEnvironmentDetectScript = `$ErrorActionPreference='SilentlyContinue'
$specs = @(
  @{ type='git'; name='git'; args=@('--version') },
  @{ type='node'; name='node'; args=@('--version') },
  @{ type='python'; name='python'; args=@('--version') },
  @{ type='python'; name='python3'; args=@('--version') },
  @{ type='java'; name='java'; args=@('-version') },
  @{ type='go'; name='go'; args=@('version') },
  @{ type='rust'; name='rustc'; args=@('--version') },
  @{ type='dotnet'; name='dotnet'; args=@('--version') },
  @{ type='ruby'; name='ruby'; args=@('--version') },
  @{ type='php'; name='php'; args=@('--version') },
  @{ type='deno'; name='deno'; args=@('--version') },
  @{ type='bun'; name='bun'; args=@('--version') },
  @{ type='kotlin'; name='kotlinc'; args=@('-version') },
  @{ type='scala'; name='scala'; args=@('-version') },
  @{ type='cpp'; name='g++'; args=@('--version') },
  @{ type='r'; name='Rscript'; args=@('--version') },
  @{ type='dart'; name='dart'; args=@('--version') },
  @{ type='lua'; name='lua'; args=@('-v') },
  @{ type='perl'; name='perl'; args=@('-v') },
  @{ type='elixir'; name='elixir'; args=@('--version') },
  @{ type='maven'; name='mvn'; args=@('-version') },
  @{ type='gradle'; name='gradle'; args=@('-version') }
)
$result = @()
foreach ($spec in $specs) {
  $command = Get-Command $spec.name -ErrorAction SilentlyContinue | Select-Object -First 1
  if ($null -eq $command) { continue }
  $text = ''
  try { $text = (& $command.Source @($spec.args) 2>&1 | Out-String) } catch {}
  $firstLine = ($text -split '\r?\n' | Where-Object { $_.Trim() -ne '' } | Select-Object -First 1)
  if ($null -eq $firstLine) { $firstLine = '' }
  $result += [pscustomobject]@{ type=$spec.type; executable=$command.Source; version=([string]$firstLine).Trim() }
}
if ($result.Count -eq 0) { '[]' } else { ConvertTo-Json -InputObject $result -Compress }`

func parseRemoteEnvironmentJSON(output string) []domain.EnvironmentEntry {
	trimmed := strings.TrimSpace(output)
	if trimmed == "" || trimmed == "null" {
		return nil
	}
	records := make([]vmRemoteEnvironmentRecord, 0, 16)
	if strings.HasPrefix(trimmed, "[") {
		if err := json.Unmarshal([]byte(trimmed), &records); err != nil {
			return nil
		}
	} else {
		var single vmRemoteEnvironmentRecord
		if err := json.Unmarshal([]byte(trimmed), &single); err != nil {
			return nil
		}
		records = append(records, single)
	}
	entries := make([]domain.EnvironmentEntry, 0, len(records))
	for _, record := range records {
		kind := domain.NormalizeEnvironmentType(record.Type)
		executable := strings.TrimSpace(record.Executable)
		if kind == "" || executable == "" {
			continue
		}
		version := extractVMEnvironmentVersion(record.Version)
		entries = append(entries, domain.EnvironmentEntry{
			ID:               vmEnvironmentID(kind, executable, version),
			Name:             domain.EnvironmentTypeLabel(kind),
			Type:             kind,
			Version:          version,
			Executable:       executable,
			InstallPath:      remoteParentDir(executable),
			Source:           domain.EnvironmentSourceDetected,
			SourceDetail:     "远程检测",
			SourceDetailKind: domain.SourceDetailRemoteScan,
			Active:           true,
			Available:        true,
		})
	}
	return entries
}

func (a *App) detectRemoteEnvironments(machine domain.VirtualMachine) ([]domain.EnvironmentEntry, error) {
	guestOS := virtualMachineEffectiveGuestOS(machine)
	if guestOS == domain.VMGuestWindows {
		output, err := a.runVMCommandWithLog(machine, domain.LogActionServerScanEnvs, "", "PowerShell · 检测已安装工具链", vmPowerShellCommand(machine, windowsEnvironmentDetectScript), "", 30*time.Second)
		if err != nil {
			return nil, err
		}
		return parseRemoteEnvironmentJSON(output), nil
	}
	output, err := a.runVMCommandWithLog(machine, domain.LogActionServerScanEnvs, "", "Shell · 检测已安装工具链", linuxEnvironmentDetectScript, "", 30*time.Second)
	if err != nil {
		return nil, err
	}
	return parseRemoteEnvironmentLines(output), nil
}

func (a *App) ScanVirtualMachineEnvironments(vmID string) (domain.VirtualMachine, error) {
	vmID = strings.TrimSpace(vmID)
	a.mu.RLock()
	machine, err := a.requireVirtualMachineLocked(vmID)
	a.mu.RUnlock()
	if err != nil {
		return domain.VirtualMachine{}, err
	}
	detected, detectErr := a.detectRemoteEnvironments(machine)
	if detectErr != nil {
		return sanitizeVirtualMachine(machine), detectErr
	}

	manual := make([]domain.EnvironmentEntry, 0)
	manualKeys := make(map[string]struct{})
	for _, item := range machine.Environments {
		if item.Source != domain.EnvironmentSourceManual {
			continue
		}
		manual = append(manual, item)
		manualKeys[environmentIdentity(item.Type, item.Executable)] = struct{}{}
	}
	merged := make([]domain.EnvironmentEntry, 0, len(detected)+len(manual))
	for _, item := range detected {
		if _, exists := manualKeys[environmentIdentity(item.Type, item.Executable)]; exists {
			continue
		}
		merged = append(merged, item)
	}
	merged = append(merged, manual...)

	updated, saveErr := a.updateVirtualMachine(vmID, func(vm *domain.VirtualMachine) {
		vm.Environments = merged
		vm.EnvironmentLastScannedAt = a.nowTimestamp()
	})
	if saveErr != nil {
		return updated, saveErr
	}
	return updated, nil
}

func buildVirtualMachineEnvironment(input domain.EnvironmentInput, existingID string, items []domain.EnvironmentEntry) (domain.EnvironmentEntry, error) {
	kind := domain.NormalizeEnvironmentType(input.Type)
	name := strings.TrimSpace(input.Name)
	if name == "" {
		name = domain.EnvironmentTypeLabel(kind)
	}
	executable := strings.TrimSpace(input.Executable)
	if executable == "" {
		return domain.EnvironmentEntry{}, errors.New(i18n.Tf(i18n.KeyEnvironmentExecutablePathRequired))
	}
	installPath := strings.TrimSpace(input.InstallPath)
	if installPath == "" {
		installPath = remoteParentDir(executable)
	}
	id := existingID
	if id == "" {
		id = uniqueManualEnvironmentID(items, kind, name)
	}
	return domain.EnvironmentEntry{
		ID:          id,
		Name:        name,
		Type:        kind,
		Version:     strings.TrimSpace(input.Version),
		Executable:  executable,
		InstallPath: installPath,
		Source:      domain.EnvironmentSourceManual,
		Available:   true,
		Notes:       strings.TrimSpace(input.Notes),
	}, nil
}

func (a *App) SaveVirtualMachineEnvironment(vmID string, input domain.EnvironmentInput) (domain.VirtualMachine, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	machine, err := a.requireVirtualMachineLocked(strings.TrimSpace(vmID))
	if err != nil {
		return domain.VirtualMachine{}, err
	}
	entryID := strings.TrimSpace(input.ID)
	if entryID != "" {
		index := -1
		for i := range machine.Environments {
			if machine.Environments[i].ID == entryID {
				index = i
				break
			}
		}
		if index < 0 {
			return domain.VirtualMachine{}, errors.New(i18n.Tf(i18n.KeyVMEnvironmentNotFound, entryID))
		}
		if machine.Environments[index].Source != domain.EnvironmentSourceManual {
			return domain.VirtualMachine{}, errors.New(i18n.Tf(i18n.KeyVMEnvironmentAutoDetectedReadonly))
		}
		entry, buildErr := buildVirtualMachineEnvironment(input, entryID, machine.Environments)
		if buildErr != nil {
			return domain.VirtualMachine{}, buildErr
		}
		if dupErr := ensureEnvironmentNotDuplicate(machine.Environments, entry, entryID); dupErr != nil {
			return domain.VirtualMachine{}, dupErr
		}
		machine.Environments[index] = entry
	} else {
		entry, buildErr := buildVirtualMachineEnvironment(input, "", machine.Environments)
		if buildErr != nil {
			return domain.VirtualMachine{}, buildErr
		}
		if dupErr := ensureEnvironmentNotDuplicate(machine.Environments, entry, ""); dupErr != nil {
			return domain.VirtualMachine{}, dupErr
		}
		machine.Environments = append(machine.Environments, entry)
	}
	machine.LastUpdated = a.nowTimestamp()
	a.virtualMachines[machine.ID] = machine
	if err := a.saveLocked(); err != nil {
		return domain.VirtualMachine{}, err
	}
	return sanitizeVirtualMachine(machine), nil
}

func (a *App) DeleteVirtualMachineEnvironment(vmID, environmentID string) (domain.VirtualMachine, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	machine, err := a.requireVirtualMachineLocked(strings.TrimSpace(vmID))
	if err != nil {
		return domain.VirtualMachine{}, err
	}
	environmentID = strings.TrimSpace(environmentID)
	next := make([]domain.EnvironmentEntry, 0, len(machine.Environments))
	found := false
	for _, item := range machine.Environments {
		if item.ID == environmentID {
			if item.Source != domain.EnvironmentSourceManual {
				return domain.VirtualMachine{}, errors.New(i18n.Tf(i18n.KeyVMEnvironmentAutoDetectedNotDeletable))
			}
			found = true
			continue
		}
		next = append(next, item)
	}
	if !found {
		return domain.VirtualMachine{}, errors.New(i18n.Tf(i18n.KeyVMEnvironmentNotFound, environmentID))
	}
	machine.Environments = next
	machine.LastUpdated = a.nowTimestamp()
	a.virtualMachines[machine.ID] = machine
	if err := a.saveLocked(); err != nil {
		return domain.VirtualMachine{}, err
	}
	return sanitizeVirtualMachine(machine), nil
}
