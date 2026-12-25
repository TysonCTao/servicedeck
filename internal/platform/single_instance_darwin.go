//go:build darwin

package platform

import "os/exec"

// AcquireSingleInstance is a no-op on macOS: AcquireInstanceLock already guards
// the data directory, and it also protects the state file.
func AcquireSingleInstance(_ string) bool { return false }

// FocusExistingWindow asks LaunchServices to bring the running instance to the
// front. A development build that was never registered fails silently, which is
// acceptable for the second-launch case.
func FocusExistingWindow() {
	_ = exec.Command(
		"/usr/bin/osascript", "-e",
		`tell application id "`+AppBundleIdentifier+`" to activate`,
	).Run()
}

// ReleaseSingleInstance is a no-op on macOS.
func ReleaseSingleInstance() {}
