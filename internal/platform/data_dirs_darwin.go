//go:build darwin

package platform

import (
	"os"
	"path/filepath"
	"strings"
)

// userDataBaseDirs returns the macOS application support directory, which is
// where per-user application data belongs. Writing next to the executable would
// land inside the .app bundle and break its signature.
func userDataBaseDirs() []string {
	home, err := os.UserHomeDir()
	if err != nil || strings.TrimSpace(home) == "" {
		if dir, configErr := os.UserConfigDir(); configErr == nil {
			return []string{dir}
		}
		return nil
	}
	return []string{filepath.Join(home, "Library", "Application Support")}
}
