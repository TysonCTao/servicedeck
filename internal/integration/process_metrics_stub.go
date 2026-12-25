//go:build !windows && !darwin && !linux

package integration

import (
	"fmt"

	"servicedeck/internal/command"
)

// CollectProcessSnapshot is only implemented for Windows.
func CollectProcessSnapshot(r *command.Runner) (ProcessSnapshot, error) {
	return ProcessSnapshot{}, fmt.Errorf("process resource metrics are only supported on Windows")
}
