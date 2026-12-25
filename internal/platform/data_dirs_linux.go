//go:build linux

package platform

import (
	"os"
	"path/filepath"
	"strings"
)

// userDataBaseDirs follows the XDG base directory spec for data: $XDG_DATA_HOME
// when it is set, otherwise ~/.local/share. ~/.config is the config directory
// and intentionally not used for the state file.
func userDataBaseDirs() []string {
	if dir := strings.TrimSpace(os.Getenv("XDG_DATA_HOME")); dir != "" {
		return []string{dir}
	}
	home, err := os.UserHomeDir()
	if err != nil || strings.TrimSpace(home) == "" {
		return nil
	}
	return []string{filepath.Join(home, ".local", "share")}
}
