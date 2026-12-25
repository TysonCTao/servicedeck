//go:build !windows

package main

import (
	"github.com/wailsapp/wails/v3/pkg/application"

	appservice "servicedeck/internal/app"
)

// windowsAppOptions is empty elsewhere: those builds configure macOS and Linux
// options instead of the Windows message hook.
func windowsAppOptions(_ *appservice.App) application.WindowsOptions {
	return application.WindowsOptions{}
}
