//go:build darwin

package i18n

import (
	"os/exec"
)

// systemLanguage returns the user's preferred macOS locale, such as "zh-Hans-CN"
// or "en-US". AppleLocale is the value the Language & Region pane writes, and
// "defaults" reads it without a GUI session.
func systemLanguage() string {
	output, err := exec.Command("/usr/bin/defaults", "read", "-g", "AppleLocale").Output()
	if err != nil {
		return "en-US"
	}
	return normalizeLocaleOutput(string(output))
}
