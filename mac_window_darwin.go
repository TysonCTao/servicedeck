//go:build darwin

package main

import "github.com/wailsapp/wails/v3/pkg/application"

// macMainWindowChrome keeps AppKit's standard window and lets the content run
// under a transparent title bar, which is how native macOS apps look. The
// backdrop supplies the vibrancy the glass theme shows through.
func macMainWindowChrome() application.MacWindow {
	return application.MacWindow{
		// macOS 26 gets Apple's Liquid Glass material; older systems fall back to
		// the translucent vibrancy backdrop inside Wails.
		Backdrop: application.MacBackdropLiquidGlass,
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
		CollectionBehavior: application.MacWindowCollectionBehaviorCanJoinAllSpaces |
			application.MacWindowCollectionBehaviorStationary |
			application.MacWindowCollectionBehaviorFullScreenAuxiliary,
	}
}
