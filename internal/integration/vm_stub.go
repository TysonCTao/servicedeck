//go:build !windows

package integration

import (
	"errors"

	"servicedeck/internal/command"
	"servicedeck/internal/domain"
	"servicedeck/internal/i18n"
)

func ScanVirtualMachines(r *command.Runner) ([]domain.VirtualMachineScanCandidate, error) {
	return nil, errors.New(i18n.Tf(i18n.KeyVMScanPlatformUnsupported))
}

func GetVirtualMachineState(r *command.Runner, provider, ref string) (string, string, error) {
	return domain.VMStatusUnknown, "", errors.New(i18n.Tf(i18n.KeyVMStatusProbePlatformUnsupported))
}

func StartVirtualMachine(r *command.Runner, provider, ref string) error {
	return errors.New(i18n.Tf(i18n.KeyVMStartPlatformUnsupported))
}

func StopVirtualMachine(r *command.Runner, provider, ref string) error {
	return errors.New(i18n.Tf(i18n.KeyVMStopPlatformUnsupported))
}

func OpenVirtualMachineConsole(provider, ref string) error {
	return errors.New(i18n.Tf(i18n.KeyVMConsolePlatformUnsupported))
}

func VirtualMachineProviderSupportsControl(provider string) bool {
	return false
}
