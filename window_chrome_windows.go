//go:build windows

package main

import "github.com/wailsapp/wails/v3/pkg/application"

// mainWindowFrameless lets the app draw its own title bar and window buttons.
func mainWindowFrameless() bool { return true }

// mainWindowChrome keeps the Windows-only window behavior: the acrylic backdrop
// supplies the real desktop blur that the glass theme shows through.
func mainWindowChrome() application.WindowsWindow {
	return application.WindowsWindow{
		BackdropType: application.Acrylic,
	}
}

// compactWindowChrome keeps the overlay out of the taskbar, hides the frameless
// close glyph and debounces move events so snapping does not thrash.
func compactWindowChrome() application.WindowsWindow {
	return application.WindowsWindow{
		BackdropType:            application.Acrylic,
		DisableIcon:             true,
		HiddenOnTaskbar:         true,
		WindowDidMoveDebounceMS: 60,
	}
}

// windowBackground returns a translucent canvas that lets the acrylic backdrop
// show through.
func windowBackground() (application.BackgroundType, application.RGBA) {
	return application.BackgroundTypeTranslucent, application.NewRGBA(0, 0, 0, 0)
}
