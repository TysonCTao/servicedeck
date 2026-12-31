//go:build darwin

package main

import "github.com/wailsapp/wails/v3/pkg/application"

// macMainWindowChrome keeps AppKit's standard window and lets the content run
// under a transparent title bar, which is how native macOS apps look. The
// backdrop supplies the vibrancy the glass theme shows through.
func macMainWindowChrome() application.MacWindow {
	return application.MacWindow{
		// A transparent window lets the glass theme's own tint layer decide how
		// much of the desktop shows through; the system materials (Liquid Glass,
		// vibrancy) paint their own backdrop that the opacity setting cannot
		// control.
		Backdrop: application.MacBackdropTransparent,
		// A transparent window keeps AppKit's drop shadow, which reads as a dark
		// rim around the whole window once the glass tint gets close to zero.
		// The theme draws its own border, so the system shadow is disabled.
		DisableShadow: true,
		TitleBar: application.MacTitleBar{
			AppearsTransparent: true,
			HideTitle:          true,
			FullSizeContent:    true,
		},
	}
}

// macCompactWindowChrome keeps the overlay visible on every Space and above
// full-screen apps, which is what "always available on the desktop" means on
// macOS.
func macCompactWindowChrome() application.MacWindow {
	return application.MacWindow{
		// The overlay gets the same transparent window as the main one; without a
		// backdrop the compact window keeps an opaque webview.
		Backdrop: application.MacBackdropTransparent,
		DisableShadow: true,
		CollectionBehavior: application.MacWindowCollectionBehaviorCanJoinAllSpaces |
			application.MacWindowCollectionBehaviorStationary |
			application.MacWindowCollectionBehaviorFullScreenAuxiliary,
	}
}
