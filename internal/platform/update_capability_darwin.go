//go:build darwin

package platform

// SelfUpdateSupported reports whether the running build can replace its own
// executable. macOS replaces the whole .app bundle with a helper script, so the
// build supports it even though it is not notarized yet.
func SelfUpdateSupported() bool { return true }
