//go:build !windows && !darwin

package main

import "github.com/wailsapp/wails/v3/pkg/application"

// mainWindowFrameless lets the app draw its own title bar, which is what the
// Windows and Linux builds expect.
func mainWindowFrameless() bool { return true }

// mainWindowChrome has no Windows-specific behavior to carry on other
// platforms; the macOS and Linux options cover their own chrome.
func mainWindowChrome() application.WindowsWindow {
	return application.WindowsWindow{}
}

// compactWindowChrome is empty on other platforms for the same reason.
func compactWindowChrome() application.WindowsWindow {
	return application.WindowsWindow{}
}

// windowBackground paints the default theme background. There is no native
// blurred backdrop outside Windows, and the glass switch is hidden by the
// capability flag, so the window itself must be opaque.
func windowBackground() (application.BackgroundType, application.RGBA) {
	return application.BackgroundTypeSolid, application.NewRGBA(0xf4, 0xf6, 0xf3, 0xff)
}
