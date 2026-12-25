//go:build !darwin

package main

import "github.com/wailsapp/wails/v3/pkg/application"

// macMainWindowChrome has no effect outside macOS.
func macMainWindowChrome() application.MacWindow {
	return application.MacWindow{}
}

// macCompactWindowChrome has no effect outside macOS.
func macCompactWindowChrome() application.MacWindow {
	return application.MacWindow{}
}
