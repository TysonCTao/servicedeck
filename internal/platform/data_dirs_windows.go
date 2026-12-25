//go:build windows

package platform

import "os"

// userDataBaseDirs keeps the exact order earlier Windows builds probed:
// %LOCALAPPDATA% first, then the roaming profile and the local cache.
func userDataBaseDirs() []string {
	dirs := make([]string, 0, 3)
	if dir := os.Getenv("LOCALAPPDATA"); dir != "" {
		dirs = append(dirs, dir)
	}
	if dir, err := os.UserConfigDir(); err == nil {
		dirs = append(dirs, dir)
	}
	if dir, err := os.UserCacheDir(); err == nil {
		dirs = append(dirs, dir)
	}
	return dirs
}
