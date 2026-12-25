//go:build darwin

package integration

import (
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"servicedeck/internal/command"
	"servicedeck/internal/domain"
)

// launchdAgentDirs lists the launchd directories ServiceDeck can inspect
// without root. /System/Library/LaunchAgents is deliberately left out: those
// jobs belong to macOS, and importing them would only produce read-only rows.
func launchdAgentDirs() []string {
	dirs := make([]string, 0, 2)
	if home, err := os.UserHomeDir(); err == nil && strings.TrimSpace(home) != "" {
		dirs = append(dirs, filepath.Join(home, "Library", "LaunchAgents"))
	}
	return append(dirs, "/Library/LaunchAgents")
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
	for _, dir := range launchdAgentDirs() {
		entries, err := os.ReadDir(dir)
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
			path := filepath.Join(dir, name)
			if _, ok := seen[path]; ok {
				continue
			}
			seen[path] = struct{}{}

			definition, err := readLaunchdDefinition(path)
			if err != nil {
				continue
			}
			if launchdProgram(definition) == "" {
				continue
			}

			label := strings.TrimSpace(definition.Label)
			job, loaded := jobsByLabel[label]
			if !loaded {
				job = launchdJob{Label: label, PID: -1}
			}
			job.Label = label

			candidates = append(candidates, buildLaunchdCandidate(job, definition, path))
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
