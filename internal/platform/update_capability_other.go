//go:build !windows && !darwin

package platform

// SelfUpdateSupported reports whether the running build can replace its own
// executable and restart. macOS runs from a signed .app bundle and Linux
// installs come from several package formats, so these builds hand the update
// back to the user instead of replacing files in place.
func SelfUpdateSupported() bool { return false }
