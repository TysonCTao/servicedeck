//go:build linux

package integration

import (
	"sort"
	"strings"
	"time"

	"servicedeck/internal/command"
	"servicedeck/internal/domain"
)

// ListSystemdServiceCandidates lists system and user service units. A machine
// without a user manager (a headless server, for example) simply contributes no
// user units.
func ListSystemdServiceCandidates(r *command.Runner) ([]domain.WindowsServiceCandidate, error) {
	scopes := []struct {
		scope   string
		command string
	}{
		{"system", "systemctl list-units --type=service --all --plain --no-legend --no-pager"},
		{"user", "systemctl --user list-units --type=service --all --plain --no-legend --no-pager"},
	}

	candidates := make([]domain.WindowsServiceCandidate, 0, 64)
	seen := make(map[string]struct{}, 64)
	for index, entry := range scopes {
		output, err := r.RunRaw(entry.command, "", 20*time.Second)
		if err != nil {
			// A missing user manager is normal; a broken system manager is not.
			if index == 0 {
				return nil, err
			}
			continue
		}
		for _, unit := range parseSystemctlUnits(output) {
			if _, duplicate := seen[unit.Unit]; duplicate {
				continue
			}
			seen[unit.Unit] = struct{}{}
			candidates = append(candidates, buildSystemdCandidate(unit, entry.scope))
		}
	}

	sort.SliceStable(candidates, func(i, j int) bool {
		if candidates[i].State != candidates[j].State {
			return candidates[i].State == "active"
		}
		return strings.ToLower(candidates[i].Name) < strings.ToLower(candidates[j].Name)
	})
	return candidates, nil
}
