//go:build windows

package main

import (
	"github.com/wailsapp/wails/v3/pkg/application"

	appservice "servicedeck/internal/app"
)

const (
	wmDisplayChange = 0x007e
	wmSettingChange = 0x001a
	spiSetWorkArea  = 0x002f
)

// windowsAppOptions keeps the Windows-only message hook that recalculates the
// compact overlay when the monitor layout or work area changes.
func windowsAppOptions(appService *appservice.App) application.WindowsOptions {
	return application.WindowsOptions{
		WebviewUserDataPath:           appservice.WebviewDataDir(),
		DisableQuitOnLastWindowClosed: true,
		WndProcInterceptor: func(_ uintptr, msg uint32, wParam, _ uintptr) (uintptr, bool) {
			if msg == wmDisplayChange || (msg == wmSettingChange && wParam == spiSetWorkArea) {
				appService.ScheduleCompactWindowBoundsRecovery()
			}
			return 0, false
		},
	}
}
