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
	command := fmt.Sprintf("/bin/launchctl print %s", launchdTargetFor(item))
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
	target := launchdTargetFor(item)
	plist := strings.TrimSpace(item.SourceRef)
	if plist == "" {
		return launchdEscalate(item, fmt.Sprintf("/bin/launchctl kickstart -k %s", target)), ""
	}
	command := fmt.Sprintf(
		`if /bin/launchctl print %s >/dev/null 2>&1; then /bin/launchctl kickstart -k %s; else /bin/launchctl bootstrap %s %s && /bin/launchctl kickstart -k %s; fi`,
		target, target, launchdDomainFor(item), shellSingleQuote(plist), target,
	)
	return launchdEscalate(item, command), ""
}

// StopSpec unloads the job. Unloading is the launchd equivalent of stopping a
// registered service: the process exits and the job stays on disk, so starting
// it again re-bootstraps the same plist.
func (launchdManager) StopSpec(item domain.ManagedService) (string, string) {
	command := fmt.Sprintf("/bin/launchctl bootout %s", launchdTargetFor(item))
	return launchdEscalate(item, command), ""
}

// launchdDomainFor returns the launchd domain a job lives in: system daemons
// under /Library/LaunchDaemons run in the system domain, everything imported
// from the agent directories runs in the current user's GUI domain.
func launchdDomainFor(item domain.ManagedService) string {
	if strings.HasPrefix(strings.TrimSpace(item.SourceRef), "/Library/LaunchDaemons/") {
		return "system"
	}
	return "gui/" + strconv.Itoa(os.Getuid())
}

// launchdTargetFor builds "<domain>/<label>", quoting the label for the shell.
func launchdTargetFor(item domain.ManagedService) string {
	return launchdDomainFor(item) + "/" + shellSingleQuote(strings.TrimSpace(item.ServiceName))
}

// launchdEscalate wraps a command for the system domain in the standard macOS
// authorisation dialog: a GUI app cannot gain root on its own, and osascript is
// what every non-privileged mac app uses for this.
func launchdEscalate(item domain.ManagedService, command string) string {
	if launchdDomainFor(item) != "system" {
		return command
	}
	escaped := strings.ReplaceAll(command, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `"`, `\"`)
	return fmt.Sprintf(`/usr/bin/osascript -e 'do shell script "%s" with administrator privileges'`, escaped)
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
