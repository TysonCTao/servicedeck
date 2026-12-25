//go:build windows

package app

import "servicedeck/internal/domain"

// capabilities reports the features this Windows build provides.
func capabilities() domain.Capabilities {
	return domain.Capabilities{
		NativeServiceControl: true,
		AutoStart:            true,
		SelfUpdate:           true,
		Glass:                true,
		NativeServiceScan:    true,
	}
}
