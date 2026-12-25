//go:build linux

package platform

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"servicedeck/internal/i18n"
)

// SyncLaunchAtStartup writes or removes an XDG autostart entry. The desktop
// environment reads these files at login, so no daemon call is needed.
func SyncLaunchAtStartup(enabled bool, launchCompact bool) error {
	path, err := linuxAutostartPath()
	if err != nil {
		return err
	}
	if !enabled {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("%s%w", i18n.Tf(i18n.KeyStartupDisableFailed), err)
		}
		return nil
	}

	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("%s%w", i18n.Tf(i18n.KeyStartupReadExecutableFailed), err)
	}
	executable, err = filepath.Abs(executable)
	if err != nil {
		return fmt.Errorf("%s%w", i18n.Tf(i18n.KeyStartupReadExecutableFailed), err)
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("%s%w", i18n.Tf(i18n.KeyStartupSaveFailed), err)
	}
	command := desktopExecQuote(executable)
	if launchCompact {
		command += " --compact-window"
	}
	if err := os.WriteFile(path, []byte(linuxAutostartEntry(command)), 0o644); err != nil {
		return fmt.Errorf("%s%w", i18n.Tf(i18n.KeyStartupSaveFailed), err)
	}
	return nil
}

func linuxAutostartPath() (string, error) {
	base := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME"))
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil || strings.TrimSpace(home) == "" {
			if err == nil {
				err = errors.New("the home directory is not set")
			}
			return "", fmt.Errorf("%s%w", i18n.Tf(i18n.KeyStartupReadExecutableFailed), err)
		}
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "autostart", "servicedeck.desktop"), nil
}

// desktopExecQuote quotes an Exec value as the desktop entry spec requires:
// double quotes around the whole argument, with reserved characters escaped.
func desktopExecQuote(value string) string {
	escaped := strings.NewReplacer(
		`\`, `\\`,
		`"`, `\"`,
		"`", "\\`",
		`$`, `\$`,
	).Replace(value)
	return `"` + escaped + `"`
}

func linuxAutostartEntry(execCommand string) string {
	return "[Desktop Entry]\n" +
		"Type=Application\n" +
		"Name=ServiceDeck\n" +
		"Comment=Local service desk\n" +
		"Exec=" + execCommand + "\n" +
		"Terminal=false\n" +
		"X-GNOME-Autostart-enabled=true\n"
}
