//go:build !windows && !darwin && !linux

package syssvc

import (
	"errors"
	"time"

	"servicedeck/internal/domain"
	"servicedeck/internal/i18n"
)

type unsupportedManager struct{}

// Current returns the service manager for this build.
func Current() Manager { return unsupportedManager{} }

func (unsupportedManager) Kind() Kind { return KindNone }

func (unsupportedManager) Handles(domain.ManagedService) bool { return false }

func (unsupportedManager) Status(_ Runner, _ domain.ManagedService, _ bool, _ time.Duration) (string, error) {
	return "stopped", errors.New(i18n.Tf(i18n.KeyServiceControlUnsupported))
}

func (unsupportedManager) StartSpec(domain.ManagedService) (string, string) {
	return "", ""
}

func (unsupportedManager) StopSpec(domain.ManagedService) (string, string) {
	return "", ""
}
