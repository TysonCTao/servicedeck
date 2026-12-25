package app

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"servicedeck/internal/domain"
	"servicedeck/internal/i18n"
	"servicedeck/internal/integration"
	"servicedeck/internal/platform"
)

func sanitizeVirtualMachines(machines []domain.VirtualMachine) []domain.VirtualMachine {
	result := make([]domain.VirtualMachine, 0, len(machines))
	for _, machine := range machines {
		result = append(result, sanitizeVirtualMachine(machine))
	}
	return result
}

func sanitizeVirtualMachine(machine domain.VirtualMachine) domain.VirtualMachine {
	machine.HasCredential = strings.TrimSpace(machine.CredentialCipher) != ""
	machine.CredentialCipher = ""
	return machine
}

func (a *App) virtualMachinesSliceLocked() []domain.VirtualMachine {
	machines := make([]domain.VirtualMachine, 0, len(a.virtualMachines))
	for _, machine := range a.virtualMachines {
		machines = append(machines, machine)
	}
	sort.SliceStable(machines, func(i, j int) bool {
		if machines[i].Pinned != machines[j].Pinned {
			return machines[i].Pinned
		}
		if machines[i].Status != machines[j].Status {
			return statusPriority(machines[i].Status) < statusPriority(machines[j].Status)
		}
		return strings.ToLower(machines[i].Name) < strings.ToLower(machines[j].Name)
	})
	return machines
}

func (a *App) requireVirtualMachineLocked(id string) (domain.VirtualMachine, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return domain.VirtualMachine{}, errors.New(i18n.Tf(i18n.KeyVMIDRequired))
	}
	machine, ok := a.virtualMachines[id]
	if !ok {
		return domain.VirtualMachine{}, errors.New(i18n.Tf(i18n.KeyVMNotFound, id))
	}
	return machine, nil
}

func (a *App) ListVirtualMachines() []domain.VirtualMachine {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return sanitizeVirtualMachines(a.virtualMachinesSliceLocked())
}

func (a *App) GetVirtualMachine(id string) (domain.VirtualMachine, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	machine, err := a.requireVirtualMachineLocked(id)
	if err != nil {
		return domain.VirtualMachine{}, err
	}
	return sanitizeVirtualMachine(machine), nil
}

func (a *App) SaveVirtualMachine(input domain.VirtualMachineInput) (domain.VirtualMachine, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return domain.VirtualMachine{}, errors.New(i18n.Tf(i18n.KeyVMNameRequired))
	}
	provider := domain.NormalizeVMProvider(input.Provider)
	if provider == "" {
		provider = domain.VMProviderCustom
	}
	protocol := domain.NormalizeVMProtocol(input.Protocol)
	guestOS := domain.NormalizeVMGuestOS(input.GuestOS)
	if guestOS == "" {
		guestOS = domain.VMGuestUnknown
	}
	authMethod := strings.ToLower(strings.TrimSpace(input.AuthMethod))
	if authMethod == "" {
		if strings.TrimSpace(input.KeyPath) != "" {
			authMethod = domain.VMAuthKey
		} else {
			authMethod = domain.VMAuthPassword
		}
	}
	if protocol != domain.VMProtocolSSH && protocol != domain.VMProtocolWinRM {
		protocol = ""
	}
	if protocol == domain.VMProtocolWinRM {
		authMethod = domain.VMAuthPassword
	}

	port := input.Port
	if port <= 0 {
		switch protocol {
		case domain.VMProtocolSSH:
			port = 22
		case domain.VMProtocolWinRM:
			if input.UseTLS {
				port = 5986
			} else {
				port = 5985
			}
		}
	}

	providerRef := strings.TrimSpace(input.ProviderRef)
	if providerRef == "" && provider != domain.VMProviderCustom {
		providerRef = name
	}
	cloudProvider := strings.ToLower(strings.TrimSpace(input.CloudProvider))
	if provider != domain.VMProviderCustom {
		cloudProvider = ""
	}

	id := strings.TrimSpace(input.ID)
	a.mu.Lock()
	defer a.mu.Unlock()

	machine, exists := a.virtualMachines[id]
	if id == "" {
		id = domain.Slugify("vm-" + name)
		if _, exists := a.virtualMachines[id]; exists {
			id = fmt.Sprintf("%s-%d", id, time.Now().UnixNano())
		}
		machine = domain.VirtualMachine{
			CreatedAt: a.nowTimestamp(),
			Status:    domain.VMStatusUnknown,
		}
		exists = false
	} else if !exists {
		machine = domain.VirtualMachine{
			CreatedAt: a.nowTimestamp(),
			Status:    domain.VMStatusUnknown,
		}
	}

	machine.ID = id
	machine.Name = name
	machine.Provider = provider
	machine.ProviderRef = providerRef
	machine.CloudProvider = cloudProvider
	machine.GuestOS = guestOS
	machine.IP = strings.TrimSpace(input.IP)
	machine.Description = strings.TrimSpace(input.Description)
	machine.Notes = strings.TrimSpace(input.Notes)
	machine.Protocol = protocol
	machine.Host = strings.TrimSpace(input.Host)
	machine.Port = port
	machine.Username = strings.TrimSpace(input.Username)
	machine.AuthMethod = authMethod
	machine.KeyPath = strings.TrimSpace(input.KeyPath)
	machine.UseTLS = input.UseTLS

	if input.ClearCredential {
		machine.CredentialCipher = ""
	}
	if input.Password != "" {
		cipher, err := platform.ProtectSecret("vm:"+id, input.Password)
		if err != nil {
			return domain.VirtualMachine{}, fmt.Errorf("%s: %w", i18n.Tf(i18n.KeyVMCredentialSaveFailed), err)
		}
		machine.CredentialCipher = cipher
	}
	if strings.TrimSpace(machine.Host) == "" && strings.TrimSpace(input.IP) != "" {
		machine.Host = strings.TrimSpace(input.IP)
	}
	machine.LastUpdated = a.nowTimestamp()
	a.virtualMachines[id] = machine
	if err := a.saveLocked(); err != nil {
		return domain.VirtualMachine{}, err
	}
	return sanitizeVirtualMachine(machine), nil
}

func (a *App) ToggleVirtualMachinePinned(id string) (domain.VirtualMachine, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	machine, err := a.requireVirtualMachineLocked(id)
	if err != nil {
		return domain.VirtualMachine{}, err
	}
	machine.Pinned = !machine.Pinned
	a.virtualMachines[machine.ID] = machine
	if err := a.saveLocked(); err != nil {
		return domain.VirtualMachine{}, err
	}
	return sanitizeVirtualMachine(machine), nil
}

func (a *App) DeleteVirtualMachine(id string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	id = strings.TrimSpace(id)
	if _, ok := a.virtualMachines[id]; !ok {
		return errors.New(i18n.Tf(i18n.KeyVMNotFound, id))
	}
	delete(a.virtualMachines, id)
	return a.saveLocked()
}

func (a *App) ScanVirtualMachines() ([]domain.VirtualMachineScanCandidate, error) {
	scanCommand := "Hyper-V / VirtualBox / VMware Workstation / WSL"
	candidates, err := integration.ScanVirtualMachines(a.runner)
	if err != nil {
		a.appendServerSystemLog(domain.LogActionServerScanLocal, scanCommand, "", err)
		return nil, err
	}

	a.mu.RLock()
	added := make(map[string]struct{}, len(a.virtualMachines))
	for _, machine := range a.virtualMachines {
		added[virtualMachineIdentity(machine.Provider, machine.ProviderRef)] = struct{}{}
	}
	a.mu.RUnlock()

	names := make([]string, 0, len(candidates))
	for index := range candidates {
		_, candidates[index].Added = added[virtualMachineIdentity(candidates[index].Provider, candidates[index].ProviderRef)]
		if len(names) < 20 {
			names = append(names, candidates[index].Name)
		}
	}
	summary := fmt.Sprintf("发现 %d 台本地虚拟服务器", len(candidates))
	if len(names) > 0 {
		summary += "：" + strings.Join(names, "、")
		if len(candidates) > len(names) {
			summary += " 等"
		}
	}
	a.appendServerSystemLog(domain.LogActionServerScanLocal, scanCommand, summary, nil)
	return candidates, nil
}

func virtualMachineIdentity(provider, ref string) string {
	return strings.ToLower(strings.TrimSpace(provider)) + "|" + strings.ToLower(strings.TrimSpace(ref))
}

func (a *App) updateVirtualMachine(id string, mutate func(*domain.VirtualMachine)) (domain.VirtualMachine, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	machine, ok := a.virtualMachines[id]
	if !ok {
		return domain.VirtualMachine{}, errors.New(i18n.Tf(i18n.KeyVMNotFound, id))
	}
	mutate(&machine)
	machine.LastUpdated = a.nowTimestamp()
	a.virtualMachines[id] = machine
	if err := a.saveLocked(); err != nil {
		return domain.VirtualMachine{}, err
	}
	return sanitizeVirtualMachine(machine), nil
}

// RefreshVirtualMachine updates the provider state. Manually added servers use
// a lightweight SSH/WinRM hostname probe as their "running" signal.
func (a *App) RefreshVirtualMachine(id string) (result domain.VirtualMachine, resultErr error) {
	id = strings.TrimSpace(id)
	a.mu.RLock()
	machine, err := a.requireVirtualMachineLocked(id)
	a.mu.RUnlock()
	if err != nil {
		return domain.VirtualMachine{}, err
	}
	defer func() {
		a.appendVirtualMachineLog(machine, domain.LogActionServerRefresh, "", "", "", virtualMachineRefreshSummary(result, resultErr), resultErr)
	}()

	check := &domain.StatusCheck{CheckedAt: a.nowTimestamp(), Result: domain.CheckResultSuccess}
	if machine.Provider == domain.VMProviderCustom {
		if strings.TrimSpace(machine.Protocol) == "" || strings.TrimSpace(machine.Host) == "" {
			missingConnection := i18n.T(a.currentLang(), i18n.KeyVMConnectionNotConfigured)
			check.Result = domain.CheckResultError
			check.Error = missingConnection
			updated, saveErr := a.updateVirtualMachine(id, func(vm *domain.VirtualMachine) {
				vm.StatusCheck = check
			})
			if saveErr != nil {
				return updated, saveErr
			}
			return updated, errors.New(missingConnection)
		}
		if _, probeErr := a.testVMConnection(machine); probeErr != nil {
			check.Result = domain.CheckResultError
			check.Error = probeErr.Error()
			updated, saveErr := a.updateVirtualMachine(id, func(vm *domain.VirtualMachine) {
				vm.Status = domain.VMStatusUnknown
				vm.StatusDetail = "Unreachable"
				vm.StatusCheck = check
			})
			if saveErr != nil {
				return updated, saveErr
			}
			return updated, probeErr
		}
		updated, saveErr := a.updateVirtualMachine(id, func(vm *domain.VirtualMachine) {
			vm.Status = domain.VMStatusRunning
			vm.StatusDetail = "Connected"
			vm.StatusCheck = check
		})
		if saveErr != nil {
			return updated, saveErr
		}
		return updated, nil
	}

	status, detail, stateErr := integration.GetVirtualMachineState(a.runner, machine.Provider, machine.ProviderRef)
	if stateErr != nil {
		check.Result = domain.CheckResultError
		check.Error = stateErr.Error()
	} else {
		status = domain.NormalizeVMStatus(status)
		if status == "" {
			status = domain.VMStatusUnknown
		}
	}
	updated, saveErr := a.updateVirtualMachine(id, func(vm *domain.VirtualMachine) {
		if stateErr == nil {
			vm.Status = status
			vm.StatusDetail = detail
		}
		vm.StatusCheck = check
	})
	if saveErr != nil {
		return updated, saveErr
	}
	if stateErr != nil {
		return updated, stateErr
	}
	return updated, nil
}

func (a *App) StartVirtualMachine(id string) (result domain.VirtualMachine, resultErr error) {
	id = strings.TrimSpace(id)
	a.mu.RLock()
	machine, err := a.requireVirtualMachineLocked(id)
	a.mu.RUnlock()
	if err != nil {
		return domain.VirtualMachine{}, err
	}
	defer func() {
		a.appendVirtualMachineLog(machine, domain.LogActionServerPowerOn, "", "", "", virtualMachineRefreshSummary(result, resultErr), resultErr)
	}()
	if err := integration.StartVirtualMachine(a.runner, machine.Provider, machine.ProviderRef); err != nil {
		return sanitizeVirtualMachine(machine), err
	}
	updated, updateErr := a.updateVirtualMachine(id, func(vm *domain.VirtualMachine) {
		vm.Status = domain.VMStatusStarting
		vm.StatusDetail = "Starting"
	})
	if updateErr != nil {
		return updated, updateErr
	}
	refreshed, _ := a.RefreshVirtualMachine(id)
	return refreshed, nil
}

func (a *App) StopVirtualMachine(id string) (result domain.VirtualMachine, resultErr error) {
	id = strings.TrimSpace(id)
	a.mu.RLock()
	machine, err := a.requireVirtualMachineLocked(id)
	a.mu.RUnlock()
	if err != nil {
		return domain.VirtualMachine{}, err
	}
	defer func() {
		a.appendVirtualMachineLog(machine, domain.LogActionServerPowerOff, "", "", "", virtualMachineRefreshSummary(result, resultErr), resultErr)
	}()
	if err := integration.StopVirtualMachine(a.runner, machine.Provider, machine.ProviderRef); err != nil {
		return sanitizeVirtualMachine(machine), err
	}
	updated, updateErr := a.updateVirtualMachine(id, func(vm *domain.VirtualMachine) {
		vm.Status = domain.VMStatusStopped
		vm.StatusDetail = "Stopped"
	})
	if updateErr != nil {
		return updated, updateErr
	}
	refreshed, _ := a.RefreshVirtualMachine(id)
	return refreshed, nil
}

func (a *App) RestartVirtualMachine(id string) (domain.VirtualMachine, error) {
	if _, err := a.StopVirtualMachine(id); err != nil {
		return domain.VirtualMachine{}, err
	}
	return a.StartVirtualMachine(id)
}

func (a *App) OpenVirtualMachineConsole(id string) (resultErr error) {
	a.mu.RLock()
	machine, err := a.requireVirtualMachineLocked(id)
	a.mu.RUnlock()
	if err != nil {
		return err
	}
	defer func() {
		a.appendVirtualMachineLog(machine, domain.LogActionServerOpenConsole, "", "", "", "", resultErr)
	}()
	return integration.OpenVirtualMachineConsole(machine.Provider, machine.ProviderRef)
}

func (a *App) testVMConnection(machine domain.VirtualMachine) (string, error) {
	guestOS := domain.NormalizeVMGuestOS(machine.GuestOS)
	if guestOS == domain.VMGuestWindows {
		probeCommand := `powershell -NoProfile -Command "$env:COMPUTERNAME"`
		output, err := a.runVMCommandWithLog(machine, domain.LogActionServerConnectTest, "", `$env:COMPUTERNAME`, probeCommand, "", 15*time.Second)
		return strings.TrimSpace(output), err
	}
	output, err := a.runVMCommandWithLog(machine, domain.LogActionServerConnectTest, "", "hostname", "hostname", "", 15*time.Second)
	if err == nil {
		return strings.TrimSpace(output), nil
	}
	if guestOS == domain.VMGuestUnknown {
		probeCommand := `powershell -NoProfile -Command "$env:COMPUTERNAME"`
		windowsOutput, windowsErr := a.runVMCommandWithLog(machine, domain.LogActionServerConnectTest, "", `$env:COMPUTERNAME`, probeCommand, "", 15*time.Second)
		if windowsErr == nil {
			return strings.TrimSpace(windowsOutput), nil
		}
	}
	return strings.TrimSpace(output), err
}

func (a *App) TestVirtualMachineConnection(id string) (string, error) {
	a.mu.RLock()
	machine, err := a.requireVirtualMachineLocked(strings.TrimSpace(id))
	a.mu.RUnlock()
	if err != nil {
		return "", err
	}
	output, probeErr := a.testVMConnection(machine)
	if probeErr != nil {
		return "", probeErr
	}
	if output == "" {
		output = "连接成功"
	}
	return output, nil
}

func buildVirtualMachineService(input domain.ManagedServiceInput, fallbackID string) (domain.ManagedService, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return domain.ManagedService{}, errors.New(i18n.Tf(i18n.KeyVMServiceNameRequired))
	}
	serviceType := domain.NormalizeType(input.Type)
	if serviceType == "" {
		serviceType = domain.NormalizeType(input.Icon)
	}
	if serviceType == "" {
		serviceType = "generic"
	}
	icon := strings.TrimSpace(input.Icon)
	if icon == "" {
		icon = serviceType
	}
	id := strings.TrimSpace(input.ID)
	if id == "" {
		id = fallbackID
	}
	if id == "" {
		id = domain.Slugify(name)
	}
	serviceName := strings.TrimSpace(input.ServiceName)
	if !input.IsService {
		serviceName = ""
	}
	return domain.ManagedService{
		ID:            id,
		Type:          serviceType,
		Name:          name,
		Icon:          icon,
		Source:        strings.TrimSpace(input.Source),
		SourceRef:     strings.TrimSpace(input.SourceRef),
		Ports:         domain.CleanPorts(input.Ports),
		Path:          strings.TrimSpace(input.Path),
		StartCommand:  strings.TrimSpace(input.StartCommand),
		StatusCommand: strings.TrimSpace(input.StatusCommand),
		StopCommand:   strings.TrimSpace(input.StopCommand),
		WorkingDir:    strings.TrimSpace(input.WorkingDir),
		Args:          strings.TrimSpace(input.Args),
		LogPath:       "",
		IsService:     input.IsService,
		ServiceName:   serviceName,
		Notes:         strings.TrimSpace(input.Notes),
	}, nil
}

func (a *App) SaveVirtualMachineService(vmID string, input domain.ManagedServiceInput) (domain.VirtualMachine, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	machine, err := a.requireVirtualMachineLocked(vmID)
	if err != nil {
		return domain.VirtualMachine{}, err
	}
	serviceID := strings.TrimSpace(input.ID)
	if serviceID != "" {
		index := -1
		for i := range machine.Services {
			if machine.Services[i].ID == serviceID {
				index = i
				break
			}
		}
		if index < 0 {
			return domain.VirtualMachine{}, errors.New(i18n.Tf(i18n.KeyVMServiceNotFound, serviceID))
		}
		item, buildErr := buildVirtualMachineService(input, serviceID)
		if buildErr != nil {
			return domain.VirtualMachine{}, buildErr
		}
		existing := machine.Services[index]
		item.ID = existing.ID
		item.Pinned = existing.Pinned
		item.Status = existing.Status
		item.StatusCheck = existing.StatusCheck
		if item.Source == "" {
			item.Source = existing.Source
			item.SourceRef = existing.SourceRef
		}
		item.LastUpdated = a.nowTimestamp()
		machine.Services[index] = item
	} else {
		item, buildErr := buildVirtualMachineService(input, "")
		if buildErr != nil {
			return domain.VirtualMachine{}, buildErr
		}
		if item.ID == "" {
			item.ID = domain.Slugify("vm-service-" + item.Name)
		}
		for _, existing := range machine.Services {
			if existing.ID == item.ID {
				return domain.VirtualMachine{}, errors.New(i18n.Tf(i18n.KeyVMServiceAlreadyExists, item.Name))
			}
		}
		item.Status = "stopped"
		item.LastUpdated = a.nowTimestamp()
		machine.Services = append(machine.Services, item)
	}

	machine.LastUpdated = a.nowTimestamp()
	a.virtualMachines[machine.ID] = machine
	if err := a.saveLocked(); err != nil {
		return domain.VirtualMachine{}, err
	}
	return sanitizeVirtualMachine(machine), nil
}

func (a *App) DeleteVirtualMachineService(vmID, serviceID string) (domain.VirtualMachine, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	machine, err := a.requireVirtualMachineLocked(vmID)
	if err != nil {
		return domain.VirtualMachine{}, err
	}
	serviceID = strings.TrimSpace(serviceID)
	next := make([]domain.ManagedService, 0, len(machine.Services))
	found := false
	for _, item := range machine.Services {
		if item.ID == serviceID {
			found = true
			continue
		}
		next = append(next, item)
	}
	if !found {
		return domain.VirtualMachine{}, errors.New(i18n.Tf(i18n.KeyVMServiceNotFound, serviceID))
	}
	machine.Services = next
	machine.LastUpdated = a.nowTimestamp()
	a.virtualMachines[machine.ID] = machine
	if err := a.saveLocked(); err != nil {
		return domain.VirtualMachine{}, err
	}
	return sanitizeVirtualMachine(machine), nil
}

func classifyRemoteServiceStatus(output string) string {
	text := strings.ToLower(strings.TrimSpace(output))
	text = strings.Trim(text, `"'`)
	switch text {
	case "running", "active", "true", "1", "up", "started", "online":
		return "running"
	case "stopped", "inactive", "false", "0", "exited", "dead", "failed", "off", "not running", "notrunning":
		return "stopped"
	}
	lower := strings.ToLower(output)
	switch {
	case strings.Contains(lower, "activating"), strings.Contains(lower, "start pending"), strings.Contains(lower, "start_pending"):
		return "starting"
	case strings.Contains(lower, "not running"), strings.Contains(lower, "inactive"),
		strings.Contains(lower, "stopped"), strings.Contains(lower, "failed"),
		strings.Contains(lower, "exited"), strings.Contains(lower, "dead"):
		return "stopped"
	case strings.Contains(lower, "running"), strings.Contains(lower, "active"):
		return "running"
	default:
		// Like local command services, a zero-exit status command or a non-zero
		// exit both map to running/stopped respectively in the caller.
		return "running"
	}
}

func (a *App) probeVirtualMachineService(machine domain.VirtualMachine, item domain.ManagedService) (string, *domain.StatusCheck, error) {
	check := &domain.StatusCheck{CheckedAt: a.nowTimestamp(), Result: domain.CheckResultSuccess}
	if strings.TrimSpace(item.StatusCommand) == "" {
		err := errors.New(i18n.Tf(i18n.KeyVMStatusCommandMissing, item.Name))
		check.Result = domain.CheckResultError
		check.Error = err.Error()
		return item.Status, check, err
	}
	output, err := a.runVMCommandWithLog(machine, domain.LogActionServerServiceCheck, item.Name, item.StatusCommand, item.StatusCommand, item.WorkingDir, 15*time.Second)
	if err != nil {
		if isVMTransportError(err) {
			check.Result = domain.CheckResultError
			check.Error = err.Error()
			return item.Status, check, err
		}
		// A non-zero exit from a remote status command is the normal "not
		// running" signal, just like on the local machine.
		return "stopped", check, nil
	}
	return classifyRemoteServiceStatus(output), check, nil
}

func (a *App) RefreshVirtualMachineServiceStatus(vmID, serviceID string) (domain.VirtualMachine, error) {
	vmID = strings.TrimSpace(vmID)
	a.mu.RLock()
	machine, err := a.requireVirtualMachineLocked(vmID)
	a.mu.RUnlock()
	if err != nil {
		return domain.VirtualMachine{}, err
	}
	serviceID = strings.TrimSpace(serviceID)
	index := -1
	for i := range machine.Services {
		if machine.Services[i].ID == serviceID {
			index = i
			break
		}
	}
	if index < 0 {
		return domain.VirtualMachine{}, errors.New(i18n.Tf(i18n.KeyVMServiceNotFound, serviceID))
	}
	item := machine.Services[index]
	status, check, probeErr := a.probeVirtualMachineService(machine, item)

	updated, updateErr := a.updateVirtualMachine(vmID, func(vm *domain.VirtualMachine) {
		for i := range vm.Services {
			if vm.Services[i].ID == serviceID {
				if probeErr == nil || check.Result == domain.CheckResultSuccess {
					vm.Services[i].Status = status
				}
				vm.Services[i].StatusCheck = check
				vm.Services[i].LastUpdated = a.nowTimestamp()
				break
			}
		}
	})
	if updateErr != nil {
		return updated, updateErr
	}
	if probeErr != nil {
		return updated, probeErr
	}
	return updated, nil
}

func (a *App) VirtualMachineServiceAction(vmID, serviceID, action string) (domain.VirtualMachine, error) {
	action = strings.ToLower(strings.TrimSpace(action))
	if action == "refresh" || action == "status" {
		return a.RefreshVirtualMachineServiceStatus(vmID, serviceID)
	}
	vmID = strings.TrimSpace(vmID)
	serviceID = strings.TrimSpace(serviceID)
	a.mu.RLock()
	machine, err := a.requireVirtualMachineLocked(vmID)
	a.mu.RUnlock()
	if err != nil {
		return domain.VirtualMachine{}, err
	}
	index := -1
	for i := range machine.Services {
		if machine.Services[i].ID == serviceID {
			index = i
			break
		}
	}
	if index < 0 {
		return domain.VirtualMachine{}, errors.New(i18n.Tf(i18n.KeyVMServiceNotFound, serviceID))
	}
	item := machine.Services[index]

	var commandText string
	var timeout time.Duration
	var nextStatus string
	actionKey := domain.LogActionServerServiceStart
	switch action {
	case "start":
		commandText = strings.TrimSpace(item.StartCommand)
		timeout = 60 * time.Second
		nextStatus = "running"
		actionKey = domain.LogActionServerServiceStart
	case "stop":
		commandText = strings.TrimSpace(item.StopCommand)
		timeout = 60 * time.Second
		nextStatus = "stopped"
		actionKey = domain.LogActionServerServiceStop
	default:
		return domain.VirtualMachine{}, errors.New(i18n.Tf(i18n.KeyVMOperationUnsupported, action))
	}
	if commandText == "" {
		missingKey := i18n.KeyVMStartCommandMissing
		if action == "stop" {
			missingKey = i18n.KeyVMStopCommandMissing
		}
		return domain.VirtualMachine{}, errors.New(i18n.Tf(missingKey, item.Name))
	}

	_, execErr := a.runVMCommandWithLog(machine, actionKey, item.Name, commandText, commandText, item.WorkingDir, timeout)
	check := &domain.StatusCheck{CheckedAt: a.nowTimestamp(), Result: domain.CheckResultSuccess}
	if execErr != nil {
		check.Result = domain.CheckResultError
		check.Error = execErr.Error()
	} else {
		check.Result = domain.CheckResultSuccess
	}
	updated, updateErr := a.updateVirtualMachine(vmID, func(vm *domain.VirtualMachine) {
		for i := range vm.Services {
			if vm.Services[i].ID != serviceID {
				continue
			}
			if execErr == nil {
				vm.Services[i].Status = nextStatus
			}
			vm.Services[i].StatusCheck = check
			vm.Services[i].LastUpdated = a.nowTimestamp()
			break
		}
	})
	if updateErr != nil {
		return updated, updateErr
	}
	if execErr != nil {
		return updated, execErr
	}
	return updated, nil
}

func (a *App) SaveVirtualMachineServiceFromCandidate(vmID string, candidate domain.VMServiceCandidate) (domain.VirtualMachine, error) {
	input := domain.ManagedServiceInput{
		Type:          candidate.Type,
		Name:          candidate.Name,
		Icon:          candidate.Icon,
		Source:        candidate.Source,
		SourceRef:     candidate.SourceRef,
		Ports:         append([]string(nil), candidate.Ports...),
		StartCommand:  candidate.StartCommand,
		StatusCommand: candidate.StatusCommand,
		StopCommand:   candidate.StopCommand,
		WorkingDir:    candidate.WorkingDir,
		IsService:     candidate.IsService,
		ServiceName:   candidate.ServiceName,
		Notes:         candidate.Description,
	}
	a.mu.RLock()
	vm, err := a.requireVirtualMachineLocked(strings.TrimSpace(vmID))
	if err == nil {
		for _, existing := range vm.Services {
			if strings.EqualFold(strings.TrimSpace(existing.Source), strings.TrimSpace(candidate.Source)) &&
				strings.EqualFold(strings.TrimSpace(existing.SourceRef), strings.TrimSpace(candidate.SourceRef)) {
				err = errors.New(i18n.Tf(i18n.KeyVMAlreadyManaged, candidate.Name))
				break
			}
		}
	}
	a.mu.RUnlock()
	if err != nil {
		return domain.VirtualMachine{}, err
	}
	saved, saveErr := a.SaveVirtualMachineService(vmID, input)
	if saveErr != nil || strings.TrimSpace(candidate.Status) == "" {
		return saved, saveErr
	}
	updated, updateErr := a.updateVirtualMachine(vmID, func(vm *domain.VirtualMachine) {
		for i := range vm.Services {
			item := &vm.Services[i]
			if !strings.EqualFold(strings.TrimSpace(item.Source), strings.TrimSpace(candidate.Source)) ||
				!strings.EqualFold(strings.TrimSpace(item.SourceRef), strings.TrimSpace(candidate.SourceRef)) {
				continue
			}
			item.Status = candidate.Status
			item.StatusCheck = &domain.StatusCheck{CheckedAt: a.nowTimestamp(), Result: domain.CheckResultSuccess}
			item.LastUpdated = a.nowTimestamp()
			break
		}
	})
	if updateErr != nil {
		return updated, updateErr
	}
	return updated, nil
}
