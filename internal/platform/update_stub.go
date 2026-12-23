//go:build !windows

package platform

import "errors"

// LaunchUpdateReplacement is only supported on Windows.
func LaunchUpdateReplacement(targetPID int, newFile, targetFile, workingDir string) error {
	return errors.New("当前平台不支持自动更新")
}
