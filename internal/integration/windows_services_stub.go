//go:build !windows && !darwin && !linux

package integration

import (
	"fmt"

	"servicedeck/internal/command"
	"servicedeck/internal/domain"
)

func ListWindowsServiceCandidates(r *command.Runner) ([]domain.WindowsServiceCandidate, error) {
	_ = r
	return nil, fmt.Errorf("windows service scan is only supported on Windows")
}
