//go:build darwin

package main

import "github.com/wailsapp/wails/v3/pkg/application"

// macMainWindowChrome keeps AppKit's standard window. The window is frameless,
// so the app already draws its own title bar.
func macMainWindowChrome() application.MacWindow {
	return application.MacWindow{}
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
