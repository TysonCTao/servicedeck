//go:build !windows

package app

import (
	"errors"
	"time"

	"servicedeck/internal/domain"
	"servicedeck/internal/i18n"
)

func (a *App) runWinRMCommand(vm domain.VirtualMachine, password, commandText string, timeout time.Duration) (string, error) {
	return "", errors.New(i18n.Tf(i18n.KeyVMWinRMUnsupported))
}
