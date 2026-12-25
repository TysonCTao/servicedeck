//go:build darwin

package integration

import (
	"servicedeck/internal/command"
	"servicedeck/internal/domain"
)

// ListWindowsServiceCandidates is the platform entry point the existing scan
// and import flow calls. On macOS it lists launchd agents; the name is kept so
// the Wails binding and the interface do not change in the same step.
func ListWindowsServiceCandidates(r *command.Runner) ([]domain.WindowsServiceCandidate, error) {
	return ListLaunchdServiceCandidates(r)
}
