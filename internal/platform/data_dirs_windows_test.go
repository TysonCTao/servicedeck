//go:build windows

package platform

import (
	"os"
	"strings"
	"testing"
)

// Existing installations resolve their data directory from %LOCALAPPDATA%
// first. The order must not change, or an upgrade would look like data loss.
func TestUserDataBaseDirsKeepsWindowsOrder(t *testing.T) {
	localAppData := strings.TrimSpace(os.Getenv("LOCALAPPDATA"))
	if localAppData == "" {
		t.Skip("LOCALAPPDATA is not set")
	}

	dirs := UserDataBaseDirs()
	if len(dirs) == 0 {
		t.Fatal("UserDataBaseDirs returned no candidates")
	}
	if !strings.EqualFold(strings.TrimSpace(dirs[0]), localAppData) {
		t.Fatalf("first candidate = %q, want %q", dirs[0], localAppData)
	}

	roaming, err := os.UserConfigDir()
	if err != nil || strings.TrimSpace(roaming) == "" {
		return
	}
	if len(dirs) < 2 || !strings.EqualFold(strings.TrimSpace(dirs[1]), roaming) {
		t.Fatalf("second candidate = %v, want %q", dirs, roaming)
	}
}
