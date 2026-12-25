//go:build !windows

package platform

// SystemLanguage reports the interface language for non-Windows builds. The
// application ships for Windows only, so the stub is a fixed value.
func SystemLanguage() string {
	return "en-US"
}
