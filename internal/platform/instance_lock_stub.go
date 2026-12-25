//go:build !windows && !darwin && !linux

package platform

// AcquireInstanceLock is a no-op on platforms without a supported lock
// primitive. A broken lock must never block startup.
func AcquireInstanceLock(_ string) bool { return false }

// ReleaseInstanceLock is a no-op on unsupported platforms.
func ReleaseInstanceLock() {}
