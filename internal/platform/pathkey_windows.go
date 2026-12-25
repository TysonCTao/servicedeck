//go:build windows

package platform

import "strings"

// PathKey normalizes a filesystem path for equality checks. Windows compares
// paths case-insensitively and accepts both separators, and the process probe
// returns whatever form the executable was started with.
func PathKey(value string) string {
	value = strings.TrimSpace(value)
	value = strings.Trim(value, `"`)
	value = strings.ReplaceAll(value, "/", `\`)
	value = strings.TrimRight(value, `\`)
	return strings.ToLower(value)
}
