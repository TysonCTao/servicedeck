//go:build windows

package platform

// SelfUpdateSupported reports whether the running build can replace its own
// executable and restart. Windows can overwrite the exe once the process exits,
// so the updater helper handles it.
func SelfUpdateSupported() bool { return true }
