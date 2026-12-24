//go:build !windows

package integration

import (
	"fmt"

	"servicedeck/internal/command"
	"servicedeck/internal/domain"
)

func ScanVirtualMachines(r *command.Runner) ([]domain.VirtualMachineScanCandidate, error) {
	return nil, fmt.Errorf("服务器扫描仅在 Windows 上可用")
}

func GetVirtualMachineState(r *command.Runner, provider, ref string) (string, string, error) {
	return domain.VMStatusUnknown, "", fmt.Errorf("服务器状态探测仅在 Windows 上可用")
}

func StartVirtualMachine(r *command.Runner, provider, ref string) error {
	return fmt.Errorf("服务器启动仅在 Windows 上可用")
}

func StopVirtualMachine(r *command.Runner, provider, ref string) error {
	return fmt.Errorf("服务器关机仅在 Windows 上可用")
}

func OpenVirtualMachineConsole(provider, ref string) error {
	return fmt.Errorf("服务器控制台仅在 Windows 上可用")
}

func VirtualMachineProviderSupportsControl(provider string) bool {
	return false
}
