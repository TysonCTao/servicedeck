//go:build !windows && !darwin

package integration

import (
	"fmt"

	"servicedeck/internal/command"
)

func ListWindowsServiceListeningPorts(r *command.Runner) (map[string][]string, error) {
	_ = r
	return nil, fmt.Errorf("windows service port scan is only supported on Windows")
}
