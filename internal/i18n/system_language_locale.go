//go:build darwin || linux

package i18n

import "strings"

// normalizeLocaleOutput turns the "zh_CN.UTF-8" and "zh_CN" forms that macOS
// and Linux report into the "zh-CN" form Resolve expects, and strips an
// encoding or modifier suffix.
func normalizeLocaleOutput(value string) string {
	value = strings.TrimSpace(value)
	value = strings.Trim(value, `"`)
	if index := strings.IndexAny(value, ".@"); index >= 0 {
		value = value[:index]
	}
	return strings.ReplaceAll(strings.TrimSpace(value), "_", "-")
}
