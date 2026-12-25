package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"servicedeck/internal/domain"
	"servicedeck/internal/i18n"
	"servicedeck/internal/integration"
)

func virtualMachineEffectiveGuestOS(machine domain.VirtualMachine) string {
	guestOS := domain.NormalizeVMGuestOS(machine.GuestOS)
	if guestOS != domain.VMGuestUnknown {
		return guestOS
	}
	if domain.NormalizeVMProtocol(machine.Protocol) == domain.VMProtocolWinRM {
		return domain.VMGuestWindows
	}
	return domain.VMGuestLinux
}

func systemdStatus(activeState, subState string) string {
	switch strings.ToLower(strings.TrimSpace(activeState)) {
	case "active":
		if strings.EqualFold(strings.TrimSpace(subState), "running") {
			return "running"
		}
		return "running"
	case "activating", "deactivating", "reloading":
		return "starting"
	default:
		return "stopped"
	}
}

func (a *App) scanLinuxSystemdServices(machine domain.VirtualMachine) ([]domain.VMServiceCandidate, error) {
	output, err := a.runVMCommandWithLog(machine, domain.LogActionServerScanServices, "",
		"LC_ALL=C systemctl list-units --type=service --all --plain --no-legend --no-pager",
		"LC_ALL=C systemctl list-units --type=service --all --plain --no-legend --no-pager 2>/dev/null || true",
		"", 20*time.Second)
	if err != nil {
		return nil, err
	}
	candidates := make([]domain.VMServiceCandidate, 0, 32)
	for _, line := range strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) > 0 && strings.HasPrefix(fields[0], "●") {
			fields[0] = strings.TrimPrefix(fields[0], "●")
		}
		if len(fields) > 0 && fields[0] == "●" {
			fields = fields[1:]
		}
		if len(fields) < 4 {
			continue
		}
		unit := strings.TrimSpace(fields[0])
		if !strings.HasSuffix(unit, ".service") {
			continue
		}
		activeState := fields[2]
		subState := fields[3]
		description := ""
		if len(fields) > 4 {
			description = strings.Join(fields[4:], " ")
		}
		serviceType := domain.DetectServiceType(unit + " " + description)
		if serviceType == "" || serviceType == "generic" {
			continue
		}
		displayName := strings.TrimSuffix(unit, ".service")
		if description != "" {
			displayName = description
		}
		quotedUnit := shellSingleQuote(unit)
		startScript := fmt.Sprintf(`if [ "$(id -u)" -eq 0 ]; then systemctl start %s; else sudo -n systemctl start %s; fi`, quotedUnit, quotedUnit)
		stopScript := fmt.Sprintf(`if [ "$(id -u)" -eq 0 ]; then systemctl stop %s; else sudo -n systemctl stop %s; fi`, quotedUnit, quotedUnit)
		candidates = append(candidates, domain.VMServiceCandidate{
			Source:        domain.SourceSystemdService,
			SourceRef:     unit,
			Name:          displayName,
			DisplayName:   displayName,
			Type:          serviceType,
			Icon:          serviceType,
			State:         activeState,
			Status:        systemdStatus(activeState, subState),
			StartCommand:  startScript,
			StatusCommand: fmt.Sprintf("systemctl is-active %s 2>/dev/null || true", quotedUnit),
			StopCommand:   stopScript,
			IsService:     true,
			ServiceName:   unit,
			Description:   description,
		})
	}
	return candidates, nil
}

type vmRemoteDockerRecord struct {
	ID     string
	Names  string
	Image  string
	State  string
	Status string
	Ports  string
}

func (a *App) scanRemoteDockerContainers(machine domain.VirtualMachine) ([]domain.VMServiceCandidate, error) {
	format := `'{{.ID}}|{{.Names}}|{{.Image}}|{{.State}}|{{.Status}}|{{.Ports}}'`
	commandText := "docker ps -a --format " + format + " 2>/dev/null || true"
	if virtualMachineEffectiveGuestOS(machine) == domain.VMGuestWindows {
		commandText = "docker ps -a --format " + format
	}
	output, err := a.runVMCommandWithLog(machine, domain.LogActionServerScanServices, "", commandText, commandText, "", 20*time.Second)
	if err != nil {
		return nil, err
	}
	candidates := make([]domain.VMServiceCandidate, 0, 8)
	for _, line := range strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Split(line, "|")
		if len(parts) < 4 {
			continue
		}
		record := vmRemoteDockerRecord{
			ID:    strings.TrimSpace(parts[0]),
			Names: strings.TrimSpace(parts[1]),
			Image: strings.TrimSpace(parts[2]),
			State: strings.TrimSpace(parts[3]),
		}
		if len(parts) > 4 {
			record.Status = strings.TrimSpace(parts[4])
		}
		if len(parts) > 5 {
			record.Ports = strings.TrimSpace(parts[5])
		}
		name := record.Names
		if name == "" {
			continue
		}
		containerName := strings.Split(name, ",")[0]
		status := "stopped"
		switch strings.ToLower(record.State) {
		case "running":
			status = "running"
		case "restarting", "removing":
			status = "starting"
		}
		candidates = append(candidates, domain.VMServiceCandidate{
			Source:        domain.SourceDockerContainer,
			SourceRef:     containerName,
			Name:          containerName,
			DisplayName:   containerName,
			Type:          domain.TypeDockerApp,
			Icon:          "docker",
			State:         record.State,
			Status:        status,
			StartCommand:  "docker start " + containerName,
			StatusCommand: `docker inspect -f "{{.State.Running}}" ` + containerName,
			StopCommand:   "docker stop " + containerName,
			Ports:         integration.ParseDockerPorts(record.Ports),
			IsService:     false,
			Description:   record.Image,
		})
	}
	return candidates, nil
}

type vmRemoteWindowsServiceRecord struct {
	Name        string `json:"Name"`
	DisplayName string `json:"DisplayName"`
	State       string `json:"State"`
	PathName    string `json:"PathName"`
	Description string `json:"Description"`
}

func (a *App) scanRemoteWindowsServices(machine domain.VirtualMachine) ([]domain.VMServiceCandidate, error) {
	script := `[Console]::OutputEncoding=[System.Text.Encoding]::UTF8
$services = @(Get-CimInstance Win32_Service | Select-Object Name,DisplayName,State,PathName,Description)
if ($services.Count -eq 0) { '[]' } else { ConvertTo-Json -InputObject $services -Depth 2 -Compress }`
	output, err := a.runVMCommandWithLog(machine, domain.LogActionServerScanServices, "", "PowerShell · 枚举 Windows 服务", vmPowerShellCommand(machine, script), "", 25*time.Second)
	if err != nil {
		return nil, err
	}
	trimmed := strings.TrimSpace(output)
	if trimmed == "" || trimmed == "null" {
		return nil, nil
	}
	records := make([]vmRemoteWindowsServiceRecord, 0, 32)
	if strings.HasPrefix(trimmed, "[") {
		if err := json.Unmarshal([]byte(trimmed), &records); err != nil {
			return nil, fmt.Errorf("%s: %w", i18n.Tf(i18n.KeyVMServiceListParseFailed), err)
		}
	} else {
		var single vmRemoteWindowsServiceRecord
		if err := json.Unmarshal([]byte(trimmed), &single); err != nil {
			return nil, fmt.Errorf("%s: %w", i18n.Tf(i18n.KeyVMServiceListParseFailed), err)
		}
		records = append(records, single)
	}
	candidates := make([]domain.VMServiceCandidate, 0, len(records))
	for _, record := range records {
		serviceName := strings.TrimSpace(record.Name)
		if serviceName == "" {
			continue
		}
		serviceType := domain.DetectServiceType(strings.Join([]string{serviceName, record.DisplayName, record.PathName, record.Description}, " "))
		if serviceType == "" || serviceType == "generic" {
			continue
		}
		displayName := strings.TrimSpace(record.DisplayName)
		if displayName == "" {
			displayName = serviceName
		}
		quotedName := "'" + powershellSingleQuote(serviceName) + "'"
		candidates = append(candidates, domain.VMServiceCandidate{
			Source:        domain.SourceWindowsService,
			SourceRef:     serviceName,
			Name:          displayName,
			DisplayName:   displayName,
			Type:          serviceType,
			Icon:          serviceType,
			State:         strings.TrimSpace(record.State),
			Status:        integration.NormalizeWindowsServiceState(record.State),
			StartCommand:  `powershell -NoProfile -Command "Start-Service -Name ` + quotedName + ` -ErrorAction Stop"`,
			StatusCommand: `powershell -NoProfile -Command "(Get-Service -Name ` + quotedName + `).Status"`,
			StopCommand:   `powershell -NoProfile -Command "Stop-Service -Name ` + quotedName + ` -ErrorAction Stop"`,
			IsService:     true,
			ServiceName:   serviceName,
			Description:   strings.TrimSpace(record.Description),
		})
	}
	return candidates, nil
}

func (a *App) ScanVirtualMachineServices(vmID string) ([]domain.VMServiceCandidate, error) {
	vmID = strings.TrimSpace(vmID)
	a.mu.RLock()
	machine, err := a.requireVirtualMachineLocked(vmID)
	a.mu.RUnlock()
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(machine.Protocol) == "" && machine.Provider != domain.VMProviderWSL {
		return nil, errors.New(i18n.Tf(i18n.KeyVMConnectionAccountRequired))
	}

	guestOS := virtualMachineEffectiveGuestOS(machine)
	var candidates []domain.VMServiceCandidate
	var scanErrors []string

	if guestOS == domain.VMGuestWindows {
		items, scanErr := a.scanRemoteWindowsServices(machine)
		if scanErr != nil {
			scanErrors = append(scanErrors, i18n.Tf(i18n.KeyScanWindowsServiceLabel)+": "+scanErr.Error())
		} else {
			candidates = append(candidates, items...)
		}
	} else {
		items, scanErr := a.scanLinuxSystemdServices(machine)
		if scanErr != nil {
			scanErrors = append(scanErrors, i18n.Tf(i18n.KeyScanSystemdServiceLabel)+": "+scanErr.Error())
		} else {
			candidates = append(candidates, items...)
		}
	}

	containers, containerErr := a.scanRemoteDockerContainers(machine)
	if containerErr != nil {
		scanErrors = append(scanErrors, i18n.Tf(i18n.KeyScanDockerContainerLabel)+": "+containerErr.Error())
	} else {
		candidates = append(candidates, containers...)
	}

	if len(candidates) == 0 && len(scanErrors) > 0 {
		return nil, fmt.Errorf("%s", strings.Join(scanErrors, i18n.Tf(i18n.KeyScanErrorSeparator)))
	}

	a.mu.RLock()
	existing := make(map[string]struct{})
	for _, item := range machine.Services {
		existing[strings.ToLower(strings.TrimSpace(item.Source))+"|"+strings.ToLower(strings.TrimSpace(item.SourceRef))] = struct{}{}
	}
	a.mu.RUnlock()
	for index := range candidates {
		key := strings.ToLower(strings.TrimSpace(candidates[index].Source)) + "|" + strings.ToLower(strings.TrimSpace(candidates[index].SourceRef))
		_, candidates[index].Added = existing[key]
	}
	return candidates, nil
}
