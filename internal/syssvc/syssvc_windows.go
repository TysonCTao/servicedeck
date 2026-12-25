//go:build windows

package syssvc

import (
	"fmt"
	"strings"
	"time"

	"servicedeck/internal/domain"
	"servicedeck/internal/platform"
)

// isElevated decides whether a service command must be wrapped in an elevated
// PowerShell process. It is a variable so tests can exercise both branches
// without depending on how the test runner was started.
var isElevated = platform.ShouldElevateServiceCommand

type windowsManager struct{}

// Current returns the service manager for this build.
func Current() Manager { return windowsManager{} }

func (windowsManager) Kind() Kind { return KindWindowsService }

func (windowsManager) Handles(item domain.ManagedService) bool {
	return domain.UsesWindowsServiceControl(item)
}

func (windowsManager) Status(r Runner, item domain.ManagedService, writeLog bool, timeout time.Duration) (string, error) {
	command := fmt.Sprintf(`powershell -NoProfile -Command "$svc = Get-Service -Name '%s' -ErrorAction Stop; $svc.Status"`, platform.ServiceShellName(item.ServiceName))
	var (
		statusOutput string
		err          error
	)
	if writeLog {
		statusOutput, err = r.Run(item, command, "", timeout)
	} else {
		statusOutput, err = r.RunSilent(item, command, "", timeout)
	}
	if err != nil {
		return "stopped", err
	}

	switch strings.ToLower(strings.TrimSpace(statusOutput)) {
	case "running":
		return "running", nil
	case "startpending", "stoppending", "continuepending", "pausepending":
		return "starting", nil
	case "stopped", "paused":
		return "stopped", nil
	default:
		return "stopped", fmt.Errorf("%s service status output unexpected: %s", item.Name, statusOutput)
	}
}

func (windowsManager) StartSpec(item domain.ManagedService) (string, string) {
	script := fmt.Sprintf(`Start-Service -Name '%s' -ErrorAction Stop`, platform.ServiceShellName(item.ServiceName))
	return windowsServiceCommand(script), ""
}

func (windowsManager) StopSpec(item domain.ManagedService) (string, string) {
	script := fmt.Sprintf(`Stop-Service -Name '%s' -ErrorAction Stop`, platform.ServiceShellName(item.ServiceName))
	return windowsServiceCommand(script), ""
}

// windowsServiceCommand wraps a service script in an elevated process when the
// current process cannot reach the Service Control Manager, and otherwise runs
// it inline. The two strings are the ones earlier builds produced.
func windowsServiceCommand(script string) string {
	if isElevated() {
		return platform.BuildElevatedPowerShellCommand(script)
	}
	return fmt.Sprintf(`powershell -NoProfile -Command "%s"`, script)
}
