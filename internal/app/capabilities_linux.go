//go:build linux

package app

import "servicedeck/internal/domain"

// capabilities reports the features this Linux build provides. systemd control,
// /proc metrics and the XDG autostart entry are available; the in-place updater
// and the native blurred backdrop are not.
func capabilities() domain.Capabilities {
	return domain.Capabilities{
		NativeServiceControl: true,
		NativeServiceScan:    true,
		AutoStart:            true,
	}
}
