//go:build !windows && !darwin && !linux

package integration

import (
	"fmt"

	"servicedeck/internal/domain"
)

func DetectEnvironments() ([]domain.EnvironmentEntry, error) {
	return nil, fmt.Errorf("environment detection is only supported on Windows")
}

func DetectEnvironmentVersion(kind, executable string) (string, error) {
	_, _ = kind, executable
	return "", fmt.Errorf("environment detection is only supported on Windows")
}
