//go:build !windows && !darwin && !linux

package platform

// SyncLaunchAtStartup reports that this build has no launch-at-startup
// implementation yet. Returning an error keeps the settings UI honest instead
// of reporting a switch that does nothing.
func SyncLaunchAtStartup(enabled bool, launchCompact bool) error {
	_ = enabled
	_ = launchCompact
	return ErrAutostartUnsupported
}
