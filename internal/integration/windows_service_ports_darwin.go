//go:build darwin

package integration

import (
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"servicedeck/internal/command"
)

// launchdDefaultPorts lists the port a service executable usually listens on.
// lsof cannot inspect jobs owned by another user (system daemons run as _mysql,
// for example), so the port is only reported when netstat confirms it is really
// listening.
var launchdDefaultPorts = map[string][]string{
	"mysqld":       {"3306"},
	"postgres":     {"5432"},
	"redis-server": {"6379"},
	"mongod":       {"27017"},
	"memcached":    {"11211"},
	"nginx":        {"80", "8080"},
	"httpd":        {"80"},
}

// ListWindowsServiceListeningPorts maps each launchd job label to the TCP ports
// its process tree listens on. The name is historical: Windows needs the same
// data for its services, and the interface is shared.
func ListWindowsServiceListeningPorts(r *command.Runner) (map[string][]string, error) {
	lsofOutput, err := r.RunRaw("/usr/sbin/lsof -nP -iTCP -sTCP:LISTEN -F pcn", "", 20*time.Second)
	if err != nil {
		return nil, err
	}
	psOutput, err := r.RunRaw("/bin/ps -A -o pid=,ppid=", "", 10*time.Second)
	if err != nil {
		return nil, err
	}
	netstatOutput, _ := r.RunRaw("/usr/sbin/netstat -an -p tcp", "", 10*time.Second)

	portsByPID := parseLsofListeningPorts(lsofOutput)
	parents := parseProcessParents(psOutput)
	listening := parseNetstatListeningPorts(netstatOutput)
	programs := launchdProgramsByLabel()

	result := make(map[string][]string, 32)
	for _, job := range listLaunchdJobs(r) {
		label := strings.ToLower(strings.TrimSpace(job.Label))
		if label == "" || job.PID <= 0 {
			continue
		}
		ports := processTreePorts(job.PID, parents, portsByPID)
		if len(ports) == 0 {
			ports = confirmedDefaultPorts(programs[label], listening)
		}
		if len(ports) > 0 {
			result[label] = ports
		}
	}
	return result, nil
}

// launchdProgramsByLabel reads the executable of every job definition, keyed by
// the lowercase label, so a job lsof cannot inspect still gets a port candidate.
func launchdProgramsByLabel() map[string]string {
	programs := make(map[string]string, 32)
	for _, dir := range launchdDirs() {
		entries, err := os.ReadDir(dir.path)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".plist") {
				continue
			}
			definition, err := readLaunchdDefinition(filepath.Join(dir.path, entry.Name()))
			if err != nil {
				continue
			}
			label := strings.ToLower(strings.TrimSpace(definition.Label))
			if label == "" {
				continue
			}
			programs[label] = path.Base(launchdProgram(definition))
		}
	}
	return programs
}

// confirmedDefaultPorts keeps only the well-known ports of the program that are
// actually listening, so a stopped or reconfigured service reports nothing.
func confirmedDefaultPorts(program string, listening map[string]struct{}) []string {
	ports := make([]string, 0, 2)
	for _, port := range launchdDefaultPorts[program] {
		if _, ok := listening[port]; ok {
			ports = append(ports, port)
		}
	}
	return ports
}
