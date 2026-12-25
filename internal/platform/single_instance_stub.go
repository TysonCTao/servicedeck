//go:build !windows && !darwin

package platform

// AcquireSingleInstance is a no-op outside Windows: platforms without a
// Windows mutex always report that no other instance is running.
func AcquireSingleInstance(_ string) bool {
	return false
}

// FocusExistingWindow is a no-op outside Windows.
func FocusExistingWindow() {}

// ReleaseSingleInstance is a no-op outside Windows.
func ReleaseSingleInstance() {}
