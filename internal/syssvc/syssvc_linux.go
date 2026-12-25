//go:build linux

package syssvc

import (
	"fmt"
	"strings"
	"time"

	"servicedeck/internal/domain"
)

// systemdScopeUser is the SourceRef value of a `systemctl --user` unit. An empty
// scope means a system unit.
const systemdScopeUser = "user"

type systemdManager struct{}

// Current returns the service manager for this build.
func Current() Manager { return systemdManager{} }

func (systemdManager) Kind() Kind { return KindSystemd }

func (systemdManager) Handles(item domain.ManagedService) bool {
	return item.Source == domain.SourceSystemdService && strings.TrimSpace(item.ServiceName) != ""
}

// Status runs `systemctl is-active`. An inactive unit exits non-zero but still
// prints its state, so the text decides the result and errors only matter when
// there is no recognisable state.
func (systemdManager) Status(r Runner, item domain.ManagedService, writeLog bool, timeout time.Duration) (string, error) {
	command := systemdCommand(item, "is-active", item.ServiceName)
	var (
		output string
		err    error
	)
	if writeLog {
		output, err = r.Run(item, command, "", timeout)
	} else {
		output, err = r.RunSilent(item, command, "", timeout)
	}
	switch strings.ToLower(strings.TrimSpace(firstLine(output))) {
	case "active":
		return "running", nil
	case "activating", "reloading", "deactivating":
		return "starting", nil
	case "inactive", "failed", "unknown", "not-found":
		return "stopped", nil
	}
	if err != nil {
		return "stopped", err
	}
	return "stopped", nil
}

func (systemdManager) StartSpec(item domain.ManagedService) (string, string) {
	return systemdCommand(item, "start", item.ServiceName), ""
}

func (systemdManager) StopSpec(item domain.ManagedService) (string, string) {
	return systemdCommand(item, "stop", item.ServiceName), ""
}

// systemdCommand builds `systemctl [--user] <verb> <unit>`. System units are
// started as the current user and left to polkit for authorization, which shows
// the desktop password prompt instead of failing on a missing sudo ticket.
func systemdCommand(item domain.ManagedService, verb, unit string) string {
	flags := ""
	if strings.EqualFold(strings.TrimSpace(item.SourceRef), systemdScopeUser) {
		flags = "--user "
	}
	return fmt.Sprintf("systemctl %s%s %s", flags, verb, shellSingleQuote(strings.TrimSpace(unit)))
}

func firstLine(value string) string {
	if index := strings.IndexByte(value, '\n'); index >= 0 {
		return value[:index]
	}
	return value
}
