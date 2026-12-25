//go:build darwin

package platform

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"servicedeck/internal/i18n"
)

// SyncLaunchAtStartup registers or removes a per-user LaunchAgent so ServiceDeck
// starts with the login session. The system-wide LaunchDaemons directory is
// never touched: it needs root and would run outside the user session.
func SyncLaunchAtStartup(enabled bool, launchCompact bool) error {
	path, err := launchAgentPath()
	if err != nil {
		return err
	}
	if !enabled {
		return removeLaunchAgent(path)
	}
	return installLaunchAgent(path, launchCompact)
}

func launchAgentPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil || strings.TrimSpace(home) == "" {
		if err == nil {
			err = errors.New("the home directory is not set")
		}
		return "", fmt.Errorf("%s%w", i18n.Tf(i18n.KeyStartupReadExecutableFailed), err)
	}
	return filepath.Join(home, "Library", "LaunchAgents", AppBundleIdentifier+".plist"), nil
}

func installLaunchAgent(path string, launchCompact bool) error {
	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("%s%w", i18n.Tf(i18n.KeyStartupReadExecutableFailed), err)
	}
	executable, err = filepath.Abs(executable)
	if err != nil {
		return fmt.Errorf("%s%w", i18n.Tf(i18n.KeyStartupReadExecutableFailed), err)
	}

	arguments := []string{executable}
	if launchCompact {
		arguments = append(arguments, "--compact-window")
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("%s%w", i18n.Tf(i18n.KeyStartupSaveFailed), err)
	}
	if err := os.WriteFile(path, []byte(launchAgentPlist(arguments)), 0o644); err != nil {
		return fmt.Errorf("%s%w", i18n.Tf(i18n.KeyStartupSaveFailed), err)
	}

	// Reload so a changed executable path or compact flag takes effect. The
	// bootout may legitimately fail when the job was never loaded.
	_ = exec.Command("/bin/launchctl", "bootout", launchAgentTarget()).Run()
	if output, err := exec.Command("/bin/launchctl", "bootstrap", launchAgentDomain(), path).CombinedOutput(); err != nil {
		detail := strings.TrimSpace(string(output))
		if detail == "" {
			return fmt.Errorf("%s%w", i18n.Tf(i18n.KeyStartupSaveFailed), err)
		}
		return fmt.Errorf("%s%w: %s", i18n.Tf(i18n.KeyStartupSaveFailed), err, detail)
	}
	return nil
}

func removeLaunchAgent(path string) error {
	_ = exec.Command("/bin/launchctl", "bootout", launchAgentTarget()).Run()
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("%s%w", i18n.Tf(i18n.KeyStartupDisableFailed), err)
	}
	return nil
}

func launchAgentDomain() string {
	return "gui/" + strconv.Itoa(os.Getuid())
}

func launchAgentTarget() string {
	return launchAgentDomain() + "/" + AppBundleIdentifier
}

// launchAgentPlist renders the login item. RunAtLoad starts the app with the
// session; KeepAlive stays false so quitting the app does not relaunch it.
func launchAgentPlist(arguments []string) string {
	var builder strings.Builder
	builder.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
	builder.WriteString("<!DOCTYPE plist PUBLIC \"-//Apple//DTD PLIST 1.0//EN\" \"http://www.apple.com/DTDs/PropertyList-1.0.dtd\">\n")
	builder.WriteString("<plist version=\"1.0\">\n<dict>\n")
	builder.WriteString("\t<key>Label</key>\n\t<string>")
	builder.WriteString(xmlEscape(AppBundleIdentifier))
	builder.WriteString("</string>\n")
	builder.WriteString("\t<key>ProgramArguments</key>\n\t<array>\n")
	for _, argument := range arguments {
		builder.WriteString("\t\t<string>")
		builder.WriteString(xmlEscape(argument))
		builder.WriteString("</string>\n")
	}
	builder.WriteString("\t</array>\n")
	builder.WriteString("\t<key>RunAtLoad</key>\n\t<true/>\n")
	builder.WriteString("\t<key>KeepAlive</key>\n\t<false/>\n")
	builder.WriteString("</dict>\n</plist>\n")
	return builder.String()
}

func xmlEscape(value string) string {
	replacer := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	return replacer.Replace(value)
}
