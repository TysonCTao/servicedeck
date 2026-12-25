//go:build !windows

package platform

import (
	"path/filepath"
	"strings"
)

// PathKey normalizes a filesystem path for equality checks. Unix paths are
// case-sensitive and only "/" separates components, so the value is cleaned and
// stripped of quotes but never lowercased.
func PathKey(value string) string {
	value = strings.TrimSpace(value)
	value = strings.Trim(value, `"`)
	if value == "" {
		return ""
	}
	return filepath.Clean(value)
}
