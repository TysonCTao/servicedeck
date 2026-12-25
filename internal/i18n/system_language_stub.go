//go:build !windows

package i18n

// systemLanguage reports the interface language for non-Windows builds. The
// application ships for Windows only, so the stub is a fixed value.
func systemLanguage() string {
	return "en-US"
}
