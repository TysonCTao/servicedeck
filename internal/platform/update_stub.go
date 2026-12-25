//go:build !windows

package platform

import (
	"errors"

	"servicedeck/internal/i18n"
)

// LaunchUpdateReplacement is only supported on Windows.
func LaunchUpdateReplacement(targetPID int, newFile, targetFile, workingDir string) error {
	return errors.New(i18n.Tf(i18n.KeyUpdatePlatformUnsupported))
}
