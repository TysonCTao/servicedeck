//go:build linux

package integration

import (
	"servicedeck/internal/command"
	"servicedeck/internal/domain"
)

// ListWindowsServiceCandidates is the platform entry point the scan and import
// flow calls. On Linux it lists systemd units.
func ListWindowsServiceCandidates(r *command.Runner) ([]domain.WindowsServiceCandidate, error) {
	return ListSystemdServiceCandidates(r)
}
