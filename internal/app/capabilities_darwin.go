//go:build darwin

package app

import "servicedeck/internal/domain"

// capabilities reports the features this macOS build provides. launchd control
// and scanning work; startup items, the in-place updater and the native blurred
// backdrop land in later steps.
func capabilities() domain.Capabilities {
	return domain.Capabilities{
		NativeServiceControl: true,
		NativeServiceScan:    true,
		AutoStart:            true,
		SelfUpdate:           true,
		Glass:                true,
	}
}
