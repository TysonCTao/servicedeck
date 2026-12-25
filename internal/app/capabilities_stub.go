//go:build !windows && !darwin && !linux

package app

import "servicedeck/internal/domain"

// capabilities reports no optional features on builds without a platform
// implementation.
func capabilities() domain.Capabilities {
	return domain.Capabilities{}
}
