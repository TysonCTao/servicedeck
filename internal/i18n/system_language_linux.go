//go:build linux

package i18n

import (
	"os"
	"strings"
)

// systemLanguage returns the locale the desktop session exports. LC_ALL wins
// over LC_MESSAGES, which wins over LANG, matching the libc lookup order. An
// empty result leaves the caller's "en-US" default in place.
func systemLanguage() string {
	for _, name := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if value := strings.TrimSpace(os.Getenv(name)); value != "" {
			return normalizeLocaleOutput(value)
		}
	}
	return "en-US"
}
