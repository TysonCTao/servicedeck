//go:build linux

package app

import "servicedeck/internal/domain"

// capabilities reports the features this Linux build provides. systemd control
// and /proc metrics land in the Linux phase, so the entry points stay hidden.
func capabilities() domain.Capabilities {
	return domain.Capabilities{}
}
