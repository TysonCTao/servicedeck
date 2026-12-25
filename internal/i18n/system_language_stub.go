//go:build !windows && !darwin && !linux

package i18n

// systemLanguage reports the interface language for builds without a
// platform-specific implementation.
func systemLanguage() string {
	return "en-US"
}
