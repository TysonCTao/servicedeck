//go:build linux

package platform

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestUserDataBaseDirsFollowsXDGDataHome(t *testing.T) {
	xdg := filepath.Join(t.TempDir(), "xdg-data")
	t.Setenv("XDG_DATA_HOME", xdg)
	dirs := UserDataBaseDirs()
	if len(dirs) != 1 || dirs[0] != xdg {
		t.Fatalf("candidates = %v, want [%s]", dirs, xdg)
	}
}

// The state file is data, not configuration: ~/.config is the wrong place for
// it, and XDG_DATA_HOME is usually unset on a fresh desktop.
func TestUserDataBaseDirsFallsBackToLocalShare(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", "")
	home := t.TempDir()
	t.Setenv("HOME", home)

	dirs := UserDataBaseDirs()
	want := filepath.Join(home, ".local", "share")
	if len(dirs) != 1 || dirs[0] != want {
		t.Fatalf("candidates = %v, want [%s]", dirs, want)
	}
	if strings.HasPrefix(dirs[0], filepath.Join(home, ".config")) {
		t.Fatalf("candidates = %v, must not use ~/.config", dirs)
	}
}
