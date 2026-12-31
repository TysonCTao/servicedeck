//go:build darwin

package integration

import (
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"servicedeck/internal/command"
	"servicedeck/internal/domain"
)

// launchdDir is one directory of job definitions and the domain its jobs run in.
type launchdDir struct {
	path  string
	scope string
}

// launchdDirs lists the launchd directories ServiceDeck can inspect. The
// per-user and /Library agents run in the GUI domain; /Library daemons run in
// the system domain. /System/Library is deliberately left out: those jobs
// belong to macOS, and importing them would only produce read-only rows.
func launchdDirs() []launchdDir {
	dirs := make([]launchdDir, 0, 3)
	if home, err := os.UserHomeDir(); err == nil && strings.TrimSpace(home) != "" {
		dirs = append(dirs, launchdDir{filepath.Join(home, "Library", "LaunchAgents"), launchdScopeGUI})
	}
	return append(dirs,
		launchdDir{"/Library/LaunchAgents", launchdScopeGUI},
		launchdDir{"/Library/LaunchDaemons", launchdScopeSystem},
	)
}

// launchdIsSystemUtility reports whether the job only invokes a low-level
// system command. Those plists (shell wrappers, the graphics driver's shutdown
// helper) carry no service of their own; listing them produced rows named "sh"
// and "shutdown".
func launchdIsSystemUtility(program string) bool {
	cleaned := path.Clean(strings.TrimSpace(program))
	if strings.HasPrefix(cleaned, "/bin/") || strings.HasPrefix(cleaned, "/sbin/") {
		return true
	}
	switch path.Base(cleaned) {
	case "sh", "bash", "zsh", "dash", "ksh", "shutdown", "reboot", "halt", "pmset", "launchctl":
		return true
	}
	return false
}

// listLaunchdJobs merges the GUI-domain jobs reported by `launchctl list` with
// the system daemons under /Library/LaunchDaemons. `launchctl list` only covers
// the current user's domain, so a daemon such as mysqld would otherwise have no
// PID, and therefore no metrics and no ports.
func listLaunchdJobs(r *command.Runner) []launchdJob {
	output, err := r.RunRaw("/bin/launchctl list", "", 15*time.Second)
	if err != nil {
		return nil
	}
	jobs := parseLaunchctlList(output)
	known := make(map[string]struct{}, len(jobs))
	for _, job := range jobs {
		known[strings.ToLower(job.Label)] = struct{}{}
	}

	const systemDir = "/Library/LaunchDaemons"
	entries, err := os.ReadDir(systemDir)
	if err != nil {
		return jobs
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".plist") {
			continue
		}
		definition, err := readLaunchdDefinition(filepath.Join(systemDir, entry.Name()))
		if err != nil {
			continue
		}
		label := strings.TrimSpace(definition.Label)
		if label == "" {
			continue
		}
		if _, ok := known[strings.ToLower(label)]; ok {
			continue
		}
		printed, err := r.RunRaw("/bin/launchctl print system/"+shellQuoteLabel(label), "", 10*time.Second)
		if err != nil {
			continue
		}
		running, pid := parseLaunchctlPrintState(printed)
		if !running || pid <= 0 {
			continue
		}
		jobs = append(jobs, launchdJob{Label: label, PID: pid})
	}
	return jobs
}

// shellQuoteLabel wraps a launchd label for the shell.
func shellQuoteLabel(label string) string {
	return "'" + strings.ReplaceAll(label, "'", `'\''`) + "'"
}

// readLaunchdDefinition converts a plist to JSON with plutil, which ships with
// macOS, instead of depending on a plist decoder.
func readLaunchdDefinition(path string) (launchdDefinition, error) {
	output, err := exec.Command("/usr/bin/plutil", "-convert", "json", "-o", "-", path).Output()
	if err != nil {
		return launchdDefinition{}, err
	}
	definition, err := parseLaunchdPlistJSON(output)
	if err != nil {
		return launchdDefinition{}, err
	}
	if definition.Label == "" {
		definition.Label = launchdLabelFromPath(path)
	}
	return definition, nil
}

// ListLaunchdServiceCandidates lists the launchd agents that start an
// executable and could be imported. Jobs without a plist are skipped because a
// later start needs the plist path to bootstrap them.
func ListLaunchdServiceCandidates(r *command.Runner) ([]domain.WindowsServiceCandidate, error) {
	output, err := r.RunRaw("/bin/launchctl list", "", 15*time.Second)
	if err != nil {
		return nil, err
	}
	jobsByLabel := make(map[string]launchdJob, 32)
	for _, job := range parseLaunchctlList(output) {
		jobsByLabel[job.Label] = job
	}

	candidates := make([]domain.WindowsServiceCandidate, 0, 32)
	seen := make(map[string]struct{}, 32)
	for _, dir := range launchdDirs() {
		entries, err := os.ReadDir(dir.path)
		if err != nil {
			continue
		}
		names := make([]string, 0, len(entries))
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".plist") {
				continue
			}
			names = append(names, entry.Name())
		}
		sort.Strings(names)

		for _, name := range names {
			plistPath := filepath.Join(dir.path, name)
			if _, ok := seen[plistPath]; ok {
				continue
			}
			seen[plistPath] = struct{}{}

			definition, err := readLaunchdDefinition(plistPath)
			if err != nil {
				continue
			}
			program := launchdProgram(definition)
			if program == "" || launchdIsSystemUtility(program) {
				continue
			}

			label := strings.TrimSpace(definition.Label)
			job, loaded := jobsByLabel[label]
			if !loaded {
				job = launchdJob{Label: label, PID: -1}
			}
			job.Label = label

			candidates = append(candidates, buildLaunchdCandidate(job, definition, plistPath, dir.scope))
		}
	}

	sort.SliceStable(candidates, func(i, j int) bool {
		if candidates[i].State != candidates[j].State {
			return candidates[i].State == "running"
		}
		return strings.ToLower(candidates[i].Name) < strings.ToLower(candidates[j].Name)
	})
	return candidates, nil
}
