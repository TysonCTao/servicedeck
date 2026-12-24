//go:build !windows

package app

import (
	"fmt"
	"time"

	"servicedeck/internal/domain"
)

func (a *App) runWinRMCommand(vm domain.VirtualMachine, password, commandText string, timeout time.Duration) (string, error) {
	return "", fmt.Errorf("WinRM 远程执行仅在 Windows 上可用")
}
