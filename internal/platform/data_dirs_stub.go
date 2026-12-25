//go:build !windows && !darwin && !linux

package platform

import "os"

// userDataBaseDirs returns the platform config directory on builds that do not
// have a dedicated implementation yet.
func userDataBaseDirs() []string {
	if dir, err := os.UserConfigDir(); err == nil {
		return []string{dir}
	}
	return nil
}
