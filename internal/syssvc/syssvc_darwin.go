//go:build darwin

package syssvc

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"servicedeck/internal/domain"
)

type launchdManager struct{}

// Current returns the service manager for this build.
func Current() Manager { return launchdManager{} }

func (launchdManager) Kind() Kind { return KindLaunchd }

// Handles reports whether the item is a launchd job imported from a plist. A
// service marked as "service mode" but without the launchd source keeps using
// its configured commands.
func (launchdManager) Handles(item domain.ManagedService) bool {
	return item.Source == domain.SourceLaunchdService && strings.TrimSpace(item.ServiceName) != ""
}

// Status asks launchd for the job state. A job that is not loaded is a normal
// "stopped", not an error: only a timeout or a launchctl that cannot start
// leaves the state unknown.
func (launchdManager) Status(r Runner, item domain.ManagedService, writeLog bool, timeout time.Duration) (string, error) {
	command := fmt.Sprintf("/bin/launchctl print %s", launchdTarget(item.ServiceName))
	var (
		output string
		err    error
	)
	if writeLog {
		output, err = r.Run(item, command, "", timeout)
	} else {
		output, err = r.RunSilent(item, command, "", timeout)
	}
	if err != nil {
		if strings.Contains(output, "Could not find service") ||
			strings.Contains(output, "Bad request") ||
			strings.Contains(output, "No such process") ||
			strings.Contains(output, "service not found") {
			return "stopped", nil
		}
		// A timeout leaves the state unknown so the interface does not report a
		// confirmed stop; any other failure is treated as not running.
		return "stopped", err
	}
	running, _ := parseLaunchdStatus(output)
	if running {
		return "running", nil
	}
	return "stopped", nil
}

// StartSpec kickstarts the job, bootstrapping its plist first when launchd does
// not know the label yet.
func (launchdManager) StartSpec(item domain.ManagedService) (string, string) {
	target := launchdTarget(item.ServiceName)
	plist := strings.TrimSpace(item.SourceRef)
	if plist == "" {
		return fmt.Sprintf("/bin/launchctl kickstart -k %s", target), ""
	}
	return fmt.Sprintf(
		`if /bin/launchctl print %s >/dev/null 2>&1; then /bin/launchctl kickstart -k %s; else /bin/launchctl bootstrap %s %s && /bin/launchctl kickstart -k %s; fi`,
		target, target, launchdDomain(), shellSingleQuote(plist), target,
	), ""
}

// StopSpec unloads the job. Unloading is the launchd equivalent of stopping a
// registered service: the process exits and the job stays on disk, so starting
// it again re-bootstraps the same plist.
func (launchdManager) StopSpec(item domain.ManagedService) (string, string) {
	return fmt.Sprintf("/bin/launchctl bootout %s", launchdTarget(item.ServiceName)), ""
}

// launchdDomain returns the per-user GUI domain of the current session.
func launchdDomain() string {
	return "gui/" + strconv.Itoa(os.Getuid())
}

// launchdTarget builds "<domain>/<label>", quoting the label for the shell.
func launchdTarget(label string) string {
	return launchdDomain() + "/" + shellSingleQuote(strings.TrimSpace(label))
}

// parseLaunchdStatus mirrors parseLaunchctlPrint in the integration package
// without importing it: syssvc must stay a leaf package.
func parseLaunchdStatus(output string) (running bool, pid int) {
	pid = -1
	for _, line := range strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n") {
		key, value, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok {
			continue
		}
		switch strings.TrimSpace(key) {
		case "state":
			if strings.EqualFold(strings.TrimSpace(value), "running") {
				running = true
			}
		case "pid":
			if parsed, err := strconv.Atoi(strings.TrimSpace(value)); err == nil {
				pid = parsed
				running = true
			}
		}
	}
	return running, pid
}

// shellSingleQuote wraps a value for safe use inside a POSIX shell command.
func shellSingleQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}
