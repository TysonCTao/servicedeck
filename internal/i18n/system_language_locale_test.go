//go:build darwin || linux

package i18n

import "testing"

func TestNormalizeLocaleOutput(t *testing.T) {
	tests := map[string]string{
		"zh_CN":        "zh-CN",
		"zh_CN.UTF-8":  "zh-CN",
		"en_US.UTF-8":  "en-US",
		`"zh-Hans-CN"`: "zh-Hans-CN",
		"de_DE@euro":   "de-DE",
		"  en_GB  ":    "en-GB",
		"":             "",
	}
	for input, want := range tests {
		if got := normalizeLocaleOutput(input); got != want {
			t.Errorf("normalizeLocaleOutput(%q) = %q, want %q", input, got, want)
		}
	}
}
