package platform

import "strings"

// ServiceShellName escapes a Windows service name for use inside a
// single-quoted PowerShell string literal.
func ServiceShellName(name string) string {
	return strings.ReplaceAll(strings.TrimSpace(name), `'`, `''`)
}
