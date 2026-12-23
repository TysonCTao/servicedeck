//go:build !windows

package platform

func SyncLaunchAtStartup(enabled bool, launchCompact bool) error {
	_ = enabled
	_ = launchCompact
	return nil
}
