package app

import (
	"strings"
	"time"

	"servicedeck/internal/domain"
)

const (
	vmLogCommandLimit = 2000
	vmLogOutputLimit  = 4000
	vmLogErrorLimit   = 2000
)

func virtualMachineLogType(machine domain.VirtualMachine) string {
	if domain.NormalizeVMProvider(machine.Provider) == domain.VMProviderCustom {
		return "云服务器"
	}
	label := domain.VMProviderLabel(machine.Provider)
	if strings.TrimSpace(label) == "" {
		return "本地虚拟服务器"
	}
	return "本地虚拟服务器（" + label + "）"
}

// virtualMachineLogTypeKey returns the translation key and arguments describing
// the kind of machine. ServiceType stays rendered text for logs written before
// keys existed; new entries persist both so the interface can re-translate.
func virtualMachineLogTypeKey(machine domain.VirtualMachine) (string, map[string]string) {
	if domain.NormalizeVMProvider(machine.Provider) == domain.VMProviderCustom {
		return "logs.type.cloud", nil
	}
	if label := strings.TrimSpace(domain.VMProviderLabel(machine.Provider)); label != "" {
		return "logs.type.localVMWith", map[string]string{"provider": label}
	}
	return "logs.type.localVM", nil
}

func truncateVMText(value string, limit int) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	runes := []rune(value)
	if limit <= 0 || len(runes) <= limit {
		return value
	}
	return string(runes[:limit]) + "\n…（已截断）"
}

func (a *App) appendVirtualMachineLog(machine domain.VirtualMachine, action domain.LogActionKey, actionName, command, workdir, output string, runErr error) {
	errorText := ""
	if runErr != nil {
		errorText = runErr.Error()
	}
	serviceTypeKey, serviceTypeArgs := virtualMachineLogTypeKey(machine)
	entry := domain.ExecutionLog{
		Time:            a.nowTimestamp(),
		ServiceID:       machine.ID,
		ServiceName:     machine.Name,
		ServiceType:     virtualMachineLogType(machine),
		ServiceTypeKey:  serviceTypeKey,
		ServiceTypeArgs: serviceTypeArgs,
		Action:          domain.LogActionText(action, actionName),
		ActionKey:       string(action),
		Command:         truncateVMText(command, vmLogCommandLimit),
		Workdir:         strings.TrimSpace(workdir),
		Success:         runErr == nil,
		Output:          truncateVMText(output, vmLogOutputLimit),
		Error:           truncateVMText(errorText, vmLogErrorLimit),
	}
	if name := strings.TrimSpace(actionName); name != "" {
		entry.ActionArgs = map[string]string{"name": name}
	}
	a.appendLog(entry)
	a.persistLogs()
}

func (a *App) appendServerSystemLog(action domain.LogActionKey, command, output string, runErr error) {
	errorText := ""
	if runErr != nil {
		errorText = runErr.Error()
	}
	entry := domain.ExecutionLog{
		Time:           a.nowTimestamp(),
		ServiceID:      "servers",
		ServiceName:    "服务器",
		ServiceType:    "服务器",
		ServiceTypeKey: "logs.type.servers",
		Action:         domain.LogActionText(action, ""),
		ActionKey:      string(action),
		Command:        truncateVMText(command, vmLogCommandLimit),
		Success:        runErr == nil,
		Output:         truncateVMText(output, vmLogOutputLimit),
		Error:          truncateVMText(errorText, vmLogErrorLimit),
	}
	a.appendLog(entry)
	a.persistLogs()
}

func (a *App) persistLogs() {
	a.mu.Lock()
	defer a.mu.Unlock()
	_ = a.saveLocked()
}

func (a *App) runVMCommandWithLog(vm domain.VirtualMachine, action domain.LogActionKey, actionName, logCommand, command, workdir string, timeout time.Duration) (string, error) {
	output, err := a.runVMCommandRaw(vm, command, workdir, timeout)
	if strings.TrimSpace(logCommand) == "" {
		logCommand = command
	}
	a.appendVirtualMachineLog(vm, action, actionName, logCommand, workdir, output, err)
	return output, err
}

func virtualMachineRefreshSummary(machine domain.VirtualMachine, runErr error) string {
	parts := make([]string, 0, 2)
	if status := strings.TrimSpace(machine.Status); status != "" {
		parts = append(parts, status)
	}
	if detail := strings.TrimSpace(machine.StatusDetail); detail != "" {
		parts = append(parts, detail)
	}
	if len(parts) == 0 && runErr != nil {
		return ""
	}
	return strings.Join(parts, " · ")
}
