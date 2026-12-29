//go:build darwin

package main

import "github.com/wailsapp/wails/v3/pkg/application"

// mainWindowChrome has no Windows-specific behavior to carry on macOS.
func mainWindowChrome() application.WindowsWindow { return application.WindowsWindow{} }

// compactWindowChrome keeps the overlay's macOS behavior in MacWindow options.
func compactWindowChrome() application.WindowsWindow { return application.WindowsWindow{} }

// mainWindowFrameless keeps AppKit's standard window frame on macOS: traffic
// lights, rounded corners and the system shadow. The Windows build draws its
// own title bar, so only that build is frameless.
func mainWindowFrameless() bool { return false }

// windowBackground is transparent so the vibrancy backdrop shows through
// wherever the glass theme leaves the page translucent.
func windowBackground() (application.BackgroundType, application.RGBA) {
	return application.BackgroundTypeTranslucent, application.NewRGBA(0, 0, 0, 0)
}
