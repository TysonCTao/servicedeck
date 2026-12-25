//go:build windows

package platform

// AcquireInstanceLock is a no-op on Windows: AcquireSingleInstance already
// guarantees a single process through a named mutex, and the state file is
// only ever written by that process.
func AcquireInstanceLock(_ string) bool { return false }

// ReleaseInstanceLock is a no-op on Windows.
func ReleaseInstanceLock() {}
